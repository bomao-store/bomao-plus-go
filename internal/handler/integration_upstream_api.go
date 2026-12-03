package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/idgen"
	"bomaos-admin-api-go/internal/integration"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

const (
	upstreamProtocolVersion = "1.0"
	apiOrderCurrency        = "CNY"
	upstreamCallbackPath    = "/api/v1/upstream/callback"
	// upstreamSyntheticSKUBase reserves a high id range for products without
	// variants. Variant SKUs use their local category id (auto-increment and
	// far below this base), so the two id spaces never collide.
	upstreamSyntheticSKUBase = 1_000_000_000
	// upstreamNewSKUBase offsets SKUs created after the category→SKU migration
	// so their ids never collide with legacy category ids.
	upstreamNewSKUBase = 2_000_000_000
)

var errUpstreamSKUUnavailable = errors.New("sku unavailable")

// readUpstreamBody reads the raw request body for signature verification and
// restores it so Gin can bind the payload again.
func readUpstreamBody(c *gin.Context, limit int64) ([]byte, error) {
	if c.Request.Body == nil {
		return nil, nil
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, err
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}

func upstreamError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"ok": false, "error_code": code, "error_message": message,
	})
}

// authenticateUpstream validates the dujiao-next signature headers against an
// approved API credential.
func (h *Handler) authenticateUpstream(c *gin.Context) (*model.ApiCredential, *model.Member, bool) {
	apiKey := strings.TrimSpace(c.GetHeader(integration.HeaderApiKey))
	timestampRaw := strings.TrimSpace(c.GetHeader(integration.HeaderTimestamp))
	signature := strings.TrimSpace(c.GetHeader(integration.HeaderSignature))
	if apiKey == "" || timestampRaw == "" || signature == "" {
		upstreamError(c, http.StatusUnauthorized, "missing_auth_headers", "missing authentication headers")
		return nil, nil, false
	}
	timestamp, err := integration.ParseTimestamp(timestampRaw)
	if err != nil {
		upstreamError(c, http.StatusUnauthorized, "invalid_timestamp", "invalid timestamp")
		return nil, nil, false
	}
	if !integration.TimestampValid(timestamp) {
		upstreamError(c, http.StatusUnauthorized, "timestamp_expired", "timestamp expired")
		return nil, nil, false
	}
	credential, member, err := h.Integration.AuthenticateCredential(apiKey)
	if err != nil {
		upstreamError(c, http.StatusForbidden, "invalid_api_key", "api key is invalid or disabled")
		return nil, nil, false
	}
	body, err := readUpstreamBody(c, 10<<20)
	if err != nil {
		upstreamError(c, http.StatusBadRequest, "bad_request", "failed to read request body")
		return nil, nil, false
	}
	secret, err := h.Integration.DecryptCredentialSecret(credential)
	if err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "credential secret is unavailable")
		return nil, nil, false
	}
	if !integration.Verify(secret, c.Request.Method, c.Request.URL.Path, signature, timestamp, body) {
		upstreamError(c, http.StatusUnauthorized, "invalid_signature", "signature verification failed")
		return nil, nil, false
	}
	return credential, member, true
}

func (h *Handler) upstreamTenant(credential *model.ApiCredential, member *model.Member) int {
	tenant := 0
	if credential != nil {
		tenant = model.IntValue(credential.TenantId)
	}
	if tenant == 0 && member != nil {
		tenant = model.IntValue(member.TenantId)
	}
	if tenant == 0 {
		tenant = h.defaultTenantID()
	}
	return tenant
}

// UpstreamPing implements POST /api/v1/upstream/ping.
func (h *Handler) UpstreamPing(c *gin.Context) {
	_, member, ok := h.authenticateUpstream(c)
	if !ok {
		return
	}
	siteName := ""
	if setting, err := h.storeSetting(); err == nil && setting != nil {
		siteName = model.StringValue(setting.WebsiteName)
	}
	c.JSON(http.StatusOK, integration.PingResult{
		OK:              true,
		SiteName:        siteName,
		ProtocolVersion: upstreamProtocolVersion,
		UserID:          int64(member.Id),
		Balance:         model.DecimalValue(member.Balance).StringFixed(2),
		Currency:        apiOrderCurrency,
	})
}

// UpstreamCategories implements GET /api/v1/upstream/categories.
func (h *Handler) UpstreamCategories(c *gin.Context) {
	credential, member, ok := h.authenticateUpstream(c)
	if !ok {
		return
	}
	tenant := h.upstreamTenant(credential, member)
	categories := make([]model.Classify, 0)
	if err := h.Svc.Store.DB.Where("status = 1 AND tenant_id = ?", tenant).
		Order("sort_order ASC, classify_id ASC").Find(&categories).Error; err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to list categories")
		return
	}
	items := make([]integration.UpstreamCategory, 0, len(categories))
	for _, category := range categories {
		name := model.StringValue(category.Name)
		items = append(items, integration.UpstreamCategory{
			ID:        category.ClassifyId,
			ParentID:  0,
			Slug:      fmt.Sprintf("classify-%d", category.ClassifyId),
			Name:      integration.LocalizedTextFor(name),
			Icon:      model.StringValue(category.Icon),
			SortOrder: model.IntValue(category.SortOrder),
		})
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "categories": items})
}

type upstreamPagination struct {
	page     int
	pageSize int
}

func parseUpstreamPagination(c *gin.Context) upstreamPagination {
	result := upstreamPagination{page: 1, pageSize: 50}
	if value, err := strconv.Atoi(strings.TrimSpace(c.Query("page"))); err == nil && value > 0 {
		result.page = value
	}
	if value, err := strconv.Atoi(strings.TrimSpace(c.Query("page_size"))); err == nil && value > 0 {
		result.pageSize = value
	}
	if result.pageSize > 200 {
		result.pageSize = 200
	}
	return result
}

// loadUpstreamSkus batch-loads local SKUs per product and attaches the legacy
// category id so the downstream API keeps serving the IDs existing clients
// already know.
func (h *Handler) loadUpstreamSkus(productIDs []int) (map[int][]model.ProductSku, error) {
	result := make(map[int][]model.ProductSku, len(productIDs))
	if len(productIDs) == 0 {
		return result, nil
	}
	var skus []model.ProductSku
	if err := h.Svc.Store.DB.Where("product_id IN ? AND deleted = 0", productIDs).
		Order("sort_order ASC, sku_id ASC").Find(&skus).Error; err != nil {
		return nil, err
	}
	if len(skus) == 0 {
		return result, nil
	}
	skuIDs := make([]int, 0, len(skus))
	for i := range skus {
		skuIDs = append(skuIDs, skus[i].SkuId)
	}
	var mappings []model.SkuMigrationMap
	if err := h.Svc.Store.DB.Where("sku_id IN ?", skuIDs).Find(&mappings).Error; err != nil {
		return nil, err
	}
	legacyBySku := map[int]int{}
	for _, mapping := range mappings {
		legacyBySku[mapping.SkuId] = mapping.LegacyCategoryId
	}
	for i := range skus {
		skus[i].SpecList = parseSkuSpecList(skus[i].SpecJson)
		skus[i].SpecText = buildSkuSpecText(&skus[i])
		if legacy, ok := legacyBySku[skus[i].SkuId]; ok {
			skus[i].LegacyCategoryId = web.Ptr(legacy)
		}
		result[skus[i].ProductId] = append(result[skus[i].ProductId], skus[i])
	}
	return result, nil
}

func upstreamSKUID(sku *model.ProductSku, productID int) int {
	if sku.LegacyCategoryId != nil && *sku.LegacyCategoryId > 0 {
		return *sku.LegacyCategoryId
	}
	if model.StringValue(sku.SpecKey) == "" {
		return upstreamSyntheticSKUBase + productID
	}
	return upstreamNewSKUBase + sku.SkuId
}

func upstreamSKUName(sku *model.ProductSku) string {
	if sku.SpecText != nil && strings.TrimSpace(*sku.SpecText) != "" {
		return *sku.SpecText
	}
	return model.StringValue(sku.Name)
}

func upstreamStockQuantity(inventory int) int {
	if inventory < 0 {
		return -1
	}
	return inventory
}

func upstreamStockStatus(active bool, inventory int) string {
	if !active {
		return "out_of_stock"
	}
	if inventory == 0 {
		return "out_of_stock"
	}
	return "in_stock"
}

// upstreamCardStock holds real card-secret stock for card products. The
// inventory column is often left at zero for card goods, so the API catalog
// must count unsold card rows to report an accurate stock status.
type upstreamCardStock struct {
	skuQty map[int]int
}

func (s upstreamCardStock) skuQuantity(skuID int) int {
	if s.skuQty == nil {
		return 0
	}
	return s.skuQty[skuID]
}

func (h *Handler) loadUpstreamCardStock(products []model.Product,
	skuMap map[int][]model.ProductSku, tenant int) upstreamCardStock {
	result := upstreamCardStock{skuQty: map[int]int{}}
	cardTypes := map[int]int{}
	lockedBySku := map[int]int{}
	skuIDs := make([]int, 0)
	for _, product := range products {
		if model.IntValue(product.Status) != 1 {
			continue
		}
		for _, sku := range skuMap[product.ProductId] {
			if model.IntValue(sku.Status) != 1 || model.IntValue(sku.ShippingType) != 0 {
				continue
			}
			cardTypes[sku.SkuId] = model.IntValue(sku.CardType)
			lockedBySku[sku.SkuId] = model.IntValue(sku.LockedStock)
			skuIDs = append(skuIDs, sku.SkuId)
		}
	}
	if len(skuIDs) == 0 {
		return result
	}
	type cardAggregate struct {
		SkuId      int   `gorm:"column:sku_id"`
		RowCount   int64 `gorm:"column:row_count"`
		TotalCount int64 `gorm:"column:total_count"`
	}
	rows := make([]cardAggregate, 0)
	_ = h.Svc.Store.DB.Table("sys_card_secret").
		Select("sku_id, COUNT(*) AS row_count, COALESCE(SUM(total_count),0) AS total_count").
		Where("tenant_id = ? AND is_deleted = 0 AND status = 0 AND sku_id IN ?", tenant, skuIDs).
		Group("sku_id").Scan(&rows).Error
	for _, row := range rows {
		quantity := row.RowCount
		if cardTypes[row.SkuId] == 1 {
			quantity = row.TotalCount
		}
		available := int(quantity) - lockedBySku[row.SkuId]
		if available < 0 {
			available = 0
		}
		result.skuQty[row.SkuId] = available
	}
	return result
}

// buildUpstreamProduct converts a bomaos product (and its variant rows) into
// the dujiao-next upstream catalog shape. Variants are exposed with their
// local category id as the SKU id; products without variants expose a
// synthetic SKU whose id is upstreamSyntheticSKUBase + product id.
func buildUpstreamProduct(product model.Product, localSkus []model.ProductSku,
	cardStock upstreamCardStock) integration.UpstreamProduct {
	name := model.StringValue(product.Name)
	description := model.StringValue(product.Description)
	details := model.StringValue(product.Details)
	cover := model.StringValue(product.CoverImage)
	images := make([]string, 0, 1)
	if strings.TrimSpace(cover) != "" {
		images = append(images, cover)
	}
	skus := make([]integration.UpstreamSKU, 0, len(localSkus))
	autoFulfillment := true
	sawActiveVariant := false
	for i := range localSkus {
		sku := &localSkus[i]
		skuActive := model.IntValue(product.Status) == 1 && model.IntValue(sku.Status) == 1 &&
			model.IntValue(sku.ShippingType) != 2
		if skuActive {
			sawActiveVariant = true
		}
		inventory := model.IntValue(sku.ManualStock) - model.IntValue(sku.LockedStock)
		if inventory < 0 {
			inventory = 0
		}
		if model.IntValue(sku.ShippingType) == 0 {
			inventory = cardStock.skuQuantity(sku.SkuId)
		}
		id := upstreamSKUID(sku, product.ProductId)
		code := model.StringValue(sku.SkuCode)
		if code == "" {
			code = fmt.Sprintf("sku-%d", id)
		}
		specName := upstreamSKUName(sku)
		if specName == "" {
			specName = name
		}
		skus = append(skus, integration.UpstreamSKU{
			ID:            id,
			SKUCode:       code,
			SpecValues:    integration.LocalizedText{"name": specName},
			PriceAmount:   model.DecimalValue(sku.Price).StringFixed(2),
			StockStatus:   upstreamStockStatus(skuActive, inventory),
			StockQuantity: upstreamStockQuantity(inventory),
			IsActive:      skuActive,
		})
		if model.IntValue(sku.ShippingType) != 0 {
			autoFulfillment = false
		}
	}
	price := model.DecimalValue(product.Price)
	hasPrice := false
	for _, sku := range skus {
		if !sku.IsActive {
			continue
		}
		value := integration.ParsePrice(sku.PriceAmount)
		if !hasPrice || value.LessThan(price) {
			price = value
			hasPrice = true
		}
	}
	isActive := model.IntValue(product.Status) == 1 && sawActiveVariant
	fulfillment := "manual"
	if autoFulfillment && len(skus) > 0 {
		fulfillment = "auto"
	}
	return integration.UpstreamProduct{
		ID:               product.ProductId,
		Slug:             model.StringValue(product.UniqueLink),
		SeoMeta:          integration.LocalizedText{},
		Title:            integration.LocalizedTextFor(name),
		Description:      integration.LocalizedTextFor(description),
		Content:          integration.LocalizedTextFor(details),
		Images:           images,
		Tags:             []string{},
		PriceAmount:      price.StringFixed(2),
		Currency:         apiOrderCurrency,
		FulfillmentType:  fulfillment,
		ManualFormSchema: integration.LocalizedText{},
		IsActive:         isActive,
		CategoryID:       model.IntValue(product.ClassifyId),
		SKUs:             skus,
		CreatedAt:        timestampValue(product.CreateTime),
		UpdatedAt:        timestampValue(product.UpdateTime),
	}
}

func timestampValue(value *model.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.Time
}

// UpstreamProductList implements GET /api/v1/upstream/products.
func (h *Handler) UpstreamProductList(c *gin.Context) {
	credential, member, ok := h.authenticateUpstream(c)
	if !ok {
		return
	}
	tenant := h.upstreamTenant(credential, member)
	pagination := parseUpstreamPagination(c)
	includeInactive := strings.EqualFold(strings.TrimSpace(c.Query("include_inactive")), "true")

	q := h.Svc.Store.DB.Model(&model.Product{}).Where("tenant_id = ?", tenant)
	if !includeInactive {
		q = q.Where("status = 1")
	}
	if classifyID := strings.TrimSpace(c.Query("category_id")); classifyID != "" {
		if value, err := strconv.Atoi(classifyID); err == nil {
			q = q.Where("classify_id = ?", value)
		}
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("name LIKE ?", "%"+keyword+"%")
	}
	if updatedAfter := strings.TrimSpace(c.Query("updated_after")); updatedAfter != "" {
		if parsed, err := time.Parse(time.RFC3339, updatedAfter); err == nil {
			q = q.Where("update_time >= ?", parsed)
		}
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to list products")
		return
	}
	products := make([]model.Product, 0)
	if err := q.Session(&gorm.Session{}).
		Order("product_id ASC").
		Offset((pagination.page - 1) * pagination.pageSize).
		Limit(pagination.pageSize).
		Find(&products).Error; err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to list products")
		return
	}
	productIDs := make([]int, 0, len(products))
	for _, product := range products {
		productIDs = append(productIDs, product.ProductId)
	}
	skuMap, err := h.loadUpstreamSkus(productIDs)
	if err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to load product variants")
		return
	}
	cardStock := h.loadUpstreamCardStock(products, skuMap, tenant)
	items := make([]integration.UpstreamProduct, 0, len(products))
	for _, product := range products {
		items = append(items, buildUpstreamProduct(product, skuMap[product.ProductId], cardStock))
	}
	c.JSON(http.StatusOK, integration.ProductListResult{
		OK:               true,
		Total:            int(total),
		Items:            items,
		Page:             pagination.page,
		PageSize:         pagination.pageSize,
		IncludesInactive: includeInactive,
	})
}

// UpstreamProductGet implements GET /api/v1/upstream/products/:id.
func (h *Handler) UpstreamProductGet(c *gin.Context) {
	credential, member, ok := h.authenticateUpstream(c)
	if !ok {
		return
	}
	tenant := h.upstreamTenant(credential, member)
	productID, err := strconv.Atoi(strings.TrimSpace(c.Param("id")))
	if err != nil || productID <= 0 {
		upstreamError(c, http.StatusBadRequest, "bad_request", "invalid product id")
		return
	}
	var product model.Product
	err = h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", productID, tenant).Take(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		upstreamError(c, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	if err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to get product")
		return
	}
	skuMap, err := h.loadUpstreamSkus([]int{productID})
	if err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to load product variants")
		return
	}
	products := []model.Product{product}
	cardStock := h.loadUpstreamCardStock(products, skuMap, tenant)
	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"product": buildUpstreamProduct(product, skuMap[productID], cardStock),
	})
}

// resolveUpstreamSKU maps an upstream SKU id back to a local product/SKU.
// Ids at or above upstreamSyntheticSKUBase identify the default SKU of a
// single-SKU product; smaller ids identify sys_product_sku directly, with a
// fallback to the legacy category id kept in sys_sku_migration_map.
func (h *Handler) resolveUpstreamSKU(skuID, tenant int) (*model.Product, *model.ProductSku, error) {
	if skuID <= 0 {
		return nil, nil, errUpstreamSKUUnavailable
	}
	var sku model.ProductSku
	if skuID >= upstreamNewSKUBase {
		localID := skuID - upstreamNewSKUBase
		if localID <= 0 {
			return nil, nil, errUpstreamSKUUnavailable
		}
		if err := h.Svc.Store.DB.Where("sku_id = ? AND deleted = 0", localID).Take(&sku).Error; err != nil {
			return nil, nil, errUpstreamSKUUnavailable
		}
		var product model.Product
		if err := h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", sku.ProductId, tenant).
			Take(&product).Error; err != nil {
			return nil, nil, errUpstreamSKUUnavailable
		}
		return &product, &sku, nil
	}
	if skuID >= upstreamSyntheticSKUBase {
		productID := skuID - upstreamSyntheticSKUBase
		if productID <= 0 {
			return nil, nil, errUpstreamSKUUnavailable
		}
		var product model.Product
		err := h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", productID, tenant).Take(&product).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errUpstreamSKUUnavailable
		}
		if err != nil {
			return nil, nil, err
		}
		err = h.Svc.Store.DB.Where("product_id = ? AND spec_key = '' AND deleted = 0", productID).Take(&sku).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = h.Svc.Store.DB.Where("product_id = ? AND deleted = 0", productID).
				Order("sort_order ASC, sku_id ASC").Take(&sku).Error
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errUpstreamSKUUnavailable
		}
		if err != nil {
			return nil, nil, err
		}
		return &product, &sku, nil
	}

	var mapping model.SkuMigrationMap
	err := h.Svc.Store.DB.Where("legacy_category_id = ?", skuID).Take(&mapping).Error
	if err == nil {
		err = h.Svc.Store.DB.Where("sku_id = ? AND deleted = 0", mapping.SkuId).Take(&sku).Error
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		err = h.Svc.Store.DB.Where("sku_id = ? AND deleted = 0", skuID).Take(&sku).Error
	} else {
		return nil, nil, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, errUpstreamSKUUnavailable
	}
	if err != nil {
		return nil, nil, err
	}
	var product model.Product
	if err := h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", sku.ProductId, tenant).
		Take(&product).Error; err != nil {
		return nil, nil, errUpstreamSKUUnavailable
	}
	return &product, &sku, nil
}

func upstreamOrderStatus(status int) string {
	switch status {
	case model.OrderStatusUnpaid:
		return "pending"
	case model.OrderStatusPaid:
		return "paid"
	case model.OrderStatusManual:
		return "processing"
	case model.OrderStatusDelivered:
		return "completed"
	case model.OrderStatusRefunded:
		return "refunded"
	case model.OrderStatusPartlyRefund:
		return "partially_refunded"
	default:
		return "unknown"
	}
}

func writeUpstreamOrderCreated(c *gin.Context, order *model.Orders) {
	status := upstreamOrderStatus(model.IntValue(order.Status))
	if integration.IsOrderDelivered(order) {
		status = "completed"
	}
	c.JSON(http.StatusOK, integration.CreateOrderResp{
		OK:       true,
		OrderID:  integration.ExtractOrderIDFromString(order.OrderId),
		OrderNo:  order.OrderId,
		Status:   status,
		Amount:   model.DecimalValue(order.TotalAmount).StringFixed(2),
		Currency: apiOrderCurrency,
	})
}

func upstreamManualForm(data map[string]any) *string {
	if len(data) == 0 {
		return nil
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return nil
	}
	text := string(encoded)
	return &text
}

func (h *Handler) deleteUpstreamAPIOrder(orderID string) {
	_ = h.Svc.Store.DB.Exec("DELETE FROM sys_downstream_order_ref WHERE order_id = ?", orderID).Error
	h.deleteUnpaidOrderAndReleaseStock(orderID)
}

func (h *Handler) loadMemberOrder(orderID string, memberID, tenant int) *model.Orders {
	var order model.Orders
	if err := h.Svc.Store.DB.Where("order_id = ? AND member_id = ? AND tenant_id = ?",
		orderID, memberID, tenant).Take(&order).Error; err != nil {
		return nil
	}
	return &order
}

// UpstreamOrderCreate implements POST /api/v1/upstream/orders.
func (h *Handler) UpstreamOrderCreate(c *gin.Context) {
	credential, member, ok := h.authenticateUpstream(c)
	if !ok {
		return
	}
	var param integration.CreateOrderReq
	if err := c.ShouldBindJSON(&param); err != nil || param.SKUID <= 0 || param.Quantity <= 0 {
		upstreamError(c, http.StatusBadRequest, "bad_request", "invalid request body")
		return
	}
	tenant := h.upstreamTenant(credential, member)
	downstreamNo := strings.TrimSpace(param.DownstreamOrderNo)
	if len([]rune(downstreamNo)) > 100 {
		upstreamError(c, http.StatusBadRequest, "bad_request", "downstream_order_no is too long")
		return
	}
	if runes := []rune(param.TraceID); len(runes) > 64 {
		param.TraceID = string(runes[:64])
	}
	if strings.TrimSpace(param.CallbackURL) != "" {
		if err := integration.ValidateCallbackURL(param.CallbackURL); err != nil {
			upstreamError(c, http.StatusBadRequest, "invalid_callback_url", err.Error())
			return
		}
	}

	// Idempotency: return the existing order when the same downstream order
	// number was already accepted. Refunded orders may be retried with the
	// same number; their old reference is replaced in the create transaction.
	var staleRef *model.DownstreamOrderRef
	if downstreamNo != "" {
		ref, err := h.Integration.FindDownstreamRef(credential.Id, downstreamNo)
		if err != nil {
			upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to check idempotency key")
			return
		}
		if ref != nil {
			if existing := h.loadMemberOrder(ref.OrderId, member.Id, tenant); existing != nil {
				if model.IntValue(existing.Status) != model.OrderStatusRefunded {
					writeUpstreamOrderCreated(c, existing)
					return
				}
			}
			staleRef = ref
		}
	}

	product, sku, err := h.resolveUpstreamSKU(param.SKUID, tenant)
	if err != nil {
		if errors.Is(err, errUpstreamSKUUnavailable) {
			upstreamError(c, http.StatusBadRequest, "sku_unavailable", "sku is invalid or not available")
			return
		}
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to load sku")
		return
	}
	if model.IntValue(sku.Status) != 1 {
		upstreamError(c, http.StatusBadRequest, "sku_unavailable", "sku is not active")
		return
	}
	if model.IntValue(product.Status) != 1 {
		upstreamError(c, http.StatusBadRequest, "product_unavailable", "product is not available")
		return
	}
	if model.IntValue(sku.ShippingType) == 2 {
		// The upstream order protocol has no receiver address fields, so
		// physical goods would be impossible to fulfil through this API.
		upstreamError(c, http.StatusBadRequest, "product_unavailable", "physical shipping is not supported")
		return
	}
	minQuantity := model.IntValue(sku.MinPurchaseQuantity)
	maxQuantity := model.IntValue(sku.MaxPurchaseQuantity)
	if minQuantity < 1 {
		minQuantity = 1
	}
	if param.Quantity < minQuantity {
		upstreamError(c, http.StatusBadRequest, "invalid_quantity",
			fmt.Sprintf("quantity must be at least %d", minQuantity))
		return
	}
	if maxQuantity > 0 && param.Quantity > maxQuantity {
		upstreamError(c, http.StatusBadRequest, "invalid_quantity",
			fmt.Sprintf("quantity must be at most %d", maxQuantity))
		return
	}
	if err := h.checkOrderInventory(product, sku, param.Quantity, tenant); err != nil {
		upstreamError(c, http.StatusConflict, "insufficient_stock", "product stock is insufficient")
		return
	}
	if mapping, skuMapping, mapErr := h.Integration.FindMappingForOrder(product.ProductId, sku.SkuId); mapErr == nil && mapping != nil {
		if model.IntValue(mapping.IsActive) == 0 || model.StringValue(mapping.UpstreamStatus) != "active" || skuMapping == nil {
			upstreamError(c, http.StatusBadRequest, "product_unavailable", "product is not available")
			return
		}
	} else if mapErr != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to load product mapping")
		return
	}

	total, _, _, err := h.calculateOrderTotal(product, sku, param.Quantity, nil, tenant)
	if err != nil {
		upstreamError(c, http.StatusBadRequest, "product_unavailable", err.Error())
		return
	}
	if total.IsNegative() {
		total = decimal.Zero
	}
	if model.DecimalValue(member.Balance).LessThan(total) {
		upstreamError(c, http.StatusPaymentRequired, "insufficient_balance", "wallet balance is insufficient")
		return
	}

	now := model.Now()
	order := &model.Orders{
		OrderId:      fmt.Sprint(idgen.NextID()),
		ProductId:    &product.ProductId,
		SkuId:        &sku.SkuId,
		SkuName:      sku.Name,
		SpecSnapshot: sku.SpecJson,
		MemberId:     &member.Id,
		Number:       &param.Quantity,
		Status:       web.Ptr(model.OrderStatusUnpaid),
		PaymentType:  web.Ptr("balance"),
		TotalAmount:  &total,
		IsCoupon:     web.Ptr(0),
		BuyerIp:      web.Ptr(web.ClientIP(c)),
		BuyDevice:    web.Ptr("api"),
		AttachInfo:   upstreamManualForm(param.ManualFormData),
		TenantId:     &tenant,
		CreateTime:   now,
		UpdateTime:   now,
	}
	order.ShippingType = sku.ShippingType
	order.Instructions = sku.UsageInstructions

	lockMinutes := h.stockLockMinutes()
	err = h.Svc.Store.DB.Transaction(func(tx *gorm.DB) error {
		locked, lockErr := h.lockOrderStockTx(tx, product, sku, param.Quantity, tenant, lockMinutes)
		if lockErr != nil {
			return lockErr
		}
		if locked {
			order.StockLocked = web.Ptr(1)
			order.StockLockExpire = model.NewTimestamp(
				time.Now().In(model.Location()).Add(time.Duration(lockMinutes) * time.Minute))
		}
		if err := tx.Table("sys_orders").Create(order).Error; err != nil {
			return err
		}
		if staleRef != nil {
			if err := tx.Exec("DELETE FROM sys_downstream_order_ref WHERE id = ?", staleRef.Id).Error; err != nil {
				return err
			}
		}
		_, err := h.Integration.CreateDownstreamRefTx(tx, credential.Id, order.OrderId,
			downstreamNo, param.CallbackURL, param.TraceID, tenant)
		return err
	})
	if err != nil {
		// A concurrent request may have won the idempotency key race.
		if downstreamNo != "" && strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			if ref, refErr := h.Integration.FindDownstreamRef(credential.Id, downstreamNo); refErr == nil && ref != nil {
				if existing := h.loadMemberOrder(ref.OrderId, member.Id, tenant); existing != nil {
					writeUpstreamOrderCreated(c, existing)
					return
				}
			}
		}
		if be, ok := web.AsBusiness(err); ok && strings.Contains(be.Message, "库存不足") {
			upstreamError(c, http.StatusConflict, "insufficient_stock", "product stock is insufficient")
			return
		}
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to create order")
		return
	}

	deduct := h.Svc.Store.DB.Table("sys_member").
		Where("id = ? AND deleted = 0 AND balance >= ?", member.Id, total).
		Updates(map[string]any{
			"balance":     gorm.Expr("balance - ?", total),
			"update_time": time.Now().In(model.Location()),
		})
	if deduct.Error != nil || deduct.RowsAffected == 0 {
		h.deleteUpstreamAPIOrder(order.OrderId)
		upstreamError(c, http.StatusPaymentRequired, "insufficient_balance", "wallet balance is insufficient")
		return
	}
	if err := h.processOrderPayment(order.OrderId, fmt.Sprint(time.Now().UnixMilli())); err != nil {
		_ = h.Svc.Store.DB.Table("sys_member").Where("id = ?", member.Id).
			Updates(map[string]any{
				"balance":     gorm.Expr("balance + ?", total),
				"update_time": time.Now().In(model.Location()),
			}).Error
		h.deleteUpstreamAPIOrder(order.OrderId)
		c.JSON(http.StatusOK, integration.CreateOrderResp{
			OK:           false,
			OrderID:      integration.ExtractOrderIDFromString(order.OrderId),
			OrderNo:      order.OrderId,
			Status:       "canceled",
			ErrorCode:    "payment_failed",
			ErrorMessage: "wallet payment failed: " + err.Error(),
		})
		return
	}
	var paid model.Orders
	if err := h.Svc.Store.DB.Where("order_id = ?", order.OrderId).Take(&paid).Error; err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to load order")
		return
	}
	writeUpstreamOrderCreated(c, &paid)
}

// UpstreamOrderGet implements GET /api/v1/upstream/orders/:id.
func (h *Handler) UpstreamOrderGet(c *gin.Context) {
	credential, member, ok := h.authenticateUpstream(c)
	if !ok {
		return
	}
	orderID := strings.TrimSpace(c.Param("id"))
	var order model.Orders
	err := h.Svc.Store.DB.Where("order_id = ? AND member_id = ?", orderID, member.Id).Take(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		upstreamError(c, http.StatusNotFound, "order_not_found", "order not found")
		return
	}
	if err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to get order")
		return
	}
	if ref, refErr := h.Integration.FindDownstreamRefByOrder(order.OrderId); refErr == nil && ref != nil &&
		ref.CredentialId != credential.Id {
		upstreamError(c, http.StatusNotFound, "order_not_found", "order not found")
		return
	}
	status := upstreamOrderStatus(model.IntValue(order.Status))
	if integration.IsOrderDelivered(&order) {
		status = "completed"
	}
	var procurement model.ProcurementOrder
	if procErr := h.Svc.Store.DB.Where("local_order_id = ? AND deleted = 0", order.OrderId).
		Take(&procurement).Error; procErr == nil {
		switch procurement.Status {
		case integration.ProcurementStatusRefunded:
			status = "refunded"
		case integration.ProcurementStatusPartiallyRefunded:
			status = "partially_refunded"
		}
	}
	detail := integration.UpstreamOrderDetail{
		OK:             true,
		OrderID:        integration.ExtractOrderIDFromString(order.OrderId),
		OrderNo:        order.OrderId,
		Status:         status,
		Amount:         model.DecimalValue(order.TotalAmount).StringFixed(2),
		RefundedAmount: "0.00",
		Currency:       apiOrderCurrency,
		RefundRecords:  []map[string]any{},
	}
	if integration.IsOrderDelivered(&order) {
		payload := model.StringValue(order.CardSecretInfo)
		deliveredAt := timestampValue(order.UpdateTime)
		detail.Fulfillment = &integration.UpstreamFulfillment{
			Type:         "auto",
			Status:       "delivered",
			Payload:      payload,
			DeliveryData: integration.LocalizedText{"payload": payload},
			DeliveredAt:  &deliveredAt,
		}
	}
	c.JSON(http.StatusOK, detail)
}

// reverseFullOrderRebateTx is the cancel-path counterpart of handleRebatesTx.
func reverseFullOrderRebateTx(tx *gorm.DB, orderID string, now *model.Timestamp) error {
	var rebate model.RebateRecord
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Table("sys_rebate_record").
		Where("order_id = ? AND status = 1", orderID).
		Take(&rebate).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	var parent model.Member
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Table("sys_member").Where("id = ? AND deleted = 0", model.IntValue(rebate.MemberId)).
		Take(&parent).Error; err != nil {
		return err
	}
	reverse := model.DecimalValue(rebate.Brokerage)
	if reverse.IsPositive() {
		if err := tx.Table("sys_member").Where("id = ?", parent.Id).
			Updates(map[string]any{
				"rebate_amount": gorm.Expr("GREATEST(rebate_amount - ?, 0)", reverse),
				"update_time":   now,
			}).Error; err != nil {
			return err
		}
	}
	if err := tx.Table("sys_rebate_record").Where("id = ? AND status = 1", rebate.Id).
		Update("status", 0).Error; err != nil {
		return err
	}
	if rebate.LowerMemberId != nil {
		_ = tx.Table("sys_member").Where("id = ?", *rebate.LowerMemberId).
			Update("rebate_count", gorm.Expr("rebate_count + 1")).Error
	}
	return nil
}

// UpstreamOrderCancel implements POST /api/v1/upstream/orders/:id/cancel.
func (h *Handler) UpstreamOrderCancel(c *gin.Context) {
	credential, member, ok := h.authenticateUpstream(c)
	if !ok {
		return
	}
	orderID := strings.TrimSpace(c.Param("id"))
	var order model.Orders
	err := h.Svc.Store.DB.Where("order_id = ? AND member_id = ?", orderID, member.Id).Take(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		upstreamError(c, http.StatusNotFound, "order_not_found", "order not found")
		return
	}
	if err != nil {
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to load order")
		return
	}
	if ref, refErr := h.Integration.FindDownstreamRefByOrder(order.OrderId); refErr == nil && ref != nil &&
		ref.CredentialId != credential.Id {
		upstreamError(c, http.StatusNotFound, "order_not_found", "order not found")
		return
	}
	canceledResponse := func() {
		c.JSON(http.StatusOK, gin.H{
			"ok":       true,
			"order_id": integration.ExtractOrderIDFromString(order.OrderId),
			"order_no": order.OrderId,
			"status":   "canceled",
		})
	}
	if integration.IsOrderDelivered(&order) {
		upstreamError(c, http.StatusConflict, "cancel_not_allowed", "order cannot be canceled in current status")
		return
	}
	switch model.IntValue(order.Status) {
	case model.OrderStatusRefunded:
		canceledResponse()
		return
	case model.OrderStatusDelivered, model.OrderStatusPartlyRefund:
		upstreamError(c, http.StatusConflict, "cancel_not_allowed", "order cannot be canceled in current status")
		return
	case model.OrderStatusUnpaid:
		if err := h.Svc.Store.DB.Transaction(func(tx *gorm.DB) error {
			var locked model.Orders
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Table("sys_orders").Where("order_id = ?", order.OrderId).Take(&locked).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil
				}
				return err
			}
			if model.IntValue(locked.Status) != model.OrderStatusUnpaid {
				return web.NewBusiness("order cannot be canceled in current status")
			}
			if err := h.releaseOrderStockTx(tx, &locked); err != nil {
				return err
			}
			if err := tx.Exec("DELETE FROM sys_downstream_order_ref WHERE order_id = ?", order.OrderId).Error; err != nil {
				return err
			}
			return tx.Exec("DELETE FROM sys_orders WHERE order_id = ? AND status = ?",
				order.OrderId, model.OrderStatusUnpaid).Error
		}); err != nil {
			upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to cancel order")
			return
		}
		canceledResponse()
		return
	}

	now := model.Now()
	err = h.Svc.Store.DB.Transaction(func(tx *gorm.DB) error {
		var locked model.Orders
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_id = ? AND member_id = ?", order.OrderId, member.Id).
			Take(&locked).Error; err != nil {
			return err
		}
		lockedStatus := model.IntValue(locked.Status)
		if lockedStatus != model.OrderStatusPaid && lockedStatus != model.OrderStatusManual {
			return web.NewBusiness("order cannot be canceled in current status")
		}
		var lockedMember model.Member
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted = 0 AND state = 0", member.Id).
			Take(&lockedMember).Error; err != nil {
			return err
		}
		refund := model.DecimalValue(locked.TotalAmount).Round(2)
		if refund.IsPositive() {
			if err := tx.Table("sys_member").Where("id = ?", lockedMember.Id).
				Updates(map[string]any{
					"balance":        gorm.Expr("balance + ?", refund),
					"consume_amount": gorm.Expr("GREATEST(consume_amount - ?, 0)", refund),
					"update_time":    now,
				}).Error; err != nil {
				return err
			}
		}
		result := tx.Table("sys_orders").
			Where("order_id = ? AND status IN ?", locked.OrderId,
				[]int{model.OrderStatusPaid, model.OrderStatusManual}).
			Updates(map[string]any{
				"status":       model.OrderStatusRefunded,
				"total_amount": decimal.Zero,
				"update_time":  now,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return web.NewBusiness("order status changed, please retry")
		}
		if err := h.Integration.RefundProcurementTx(tx, &locked, true); err != nil {
			return err
		}
		if err := h.postResellerRefundTx(tx, &locked, refund, true); err != nil {
			return err
		}
		if err := reverseFullOrderRebateTx(tx, locked.OrderId, now); err != nil {
			return err
		}
		if refund.IsPositive() {
			record := &model.RechargeRecord{
				RechargeId: idgen.NextID(), Status: web.Ptr(3), MemberId: web.Ptr(lockedMember.Id),
				PaymentType: web.Ptr("balance"), Name: web.Ptr("API订单取消退回"),
				TotalAmount: &refund, SerialNumber: web.Ptr(fmt.Sprint(time.Now().UnixMilli())),
				CreateTime: model.Now(), UpdateTime: model.Now(), TenantId: lockedMember.TenantId,
			}
			if err := tx.Table("sys_recharge_record").Create(record).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if _, isBusiness := web.AsBusiness(err); isBusiness {
			upstreamError(c, http.StatusConflict, "cancel_not_allowed", "order cannot be canceled in current status")
			return
		}
		upstreamError(c, http.StatusInternalServerError, "internal_error", "failed to cancel order")
		return
	}
	h.Integration.WakeDownstreamCallback(order.OrderId)
	canceledResponse()
}

// UpstreamCallback implements POST /api/v1/upstream/callback. Callbacks are
// signed with the API key/secret of the downstream site connection.
func (h *Handler) UpstreamCallback(c *gin.Context) {
	apiKey := strings.TrimSpace(c.GetHeader(integration.HeaderApiKey))
	timestampRaw := strings.TrimSpace(c.GetHeader(integration.HeaderTimestamp))
	signature := strings.TrimSpace(c.GetHeader(integration.HeaderSignature))
	if apiKey == "" || timestampRaw == "" || signature == "" {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "missing authentication headers"})
		return
	}
	timestamp, err := integration.ParseTimestamp(timestampRaw)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "invalid timestamp"})
		return
	}
	if !integration.TimestampValid(timestamp) {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "timestamp expired"})
		return
	}
	conn, err := h.Integration.AuthenticateCallbackConnection(apiKey)
	if err != nil || conn == nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "invalid api key"})
		return
	}
	body, err := readUpstreamBody(c, 1<<20)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "failed to read request body"})
		return
	}
	secret, err := h.Integration.DecryptConnectionSecret(conn)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "internal error"})
		return
	}
	if !integration.Verify(secret, http.MethodPost, upstreamCallbackPath, signature, timestamp, body) {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "signature verification failed"})
		return
	}
	var payload integration.CallbackPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "invalid request body"})
		return
	}
	if strings.TrimSpace(payload.DownstreamOrderNo) == "" || strings.TrimSpace(payload.Status) == "" {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "missing required fields"})
		return
	}
	var procurement model.ProcurementOrder
	err = h.Svc.Store.DB.Where("local_order_no = ? AND deleted = 0", payload.DownstreamOrderNo).
		Take(&procurement).Error
	if err != nil || procurement.ConnectionId != conn.Id {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "procurement order not found"})
		return
	}
	if procurement.UpstreamOrderId != nil && *procurement.UpstreamOrderId != 0 &&
		payload.OrderID != *procurement.UpstreamOrderId {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "procurement order not found"})
		return
	}
	var fulfillment *integration.UpstreamFulfillment
	if payload.Fulfillment != nil {
		fulfillment = &integration.UpstreamFulfillment{
			Type:         payload.Fulfillment.Type,
			Status:       payload.Fulfillment.Status,
			Payload:      payload.Fulfillment.Payload,
			DeliveryData: payload.Fulfillment.DeliveryData,
			DeliveredAt:  payload.Fulfillment.DeliveredAt,
		}
	}
	if err := h.Integration.ApplyUpstreamFulfillment(procurement.Id, payload.Status, fulfillment); err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "message": "callback processing failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "received"})
}
