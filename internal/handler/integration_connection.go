package handler

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/integration"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

type integrationConnectionInput struct {
	Name               *string             `json:"name"`
	BaseUrl            *string             `json:"baseUrl"`
	ApiKey             *string             `json:"apiKey"`
	ApiSecret          *string             `json:"apiSecret"`
	Protocol           *string             `json:"protocol"`
	CallbackUrl        *string             `json:"callbackUrl"`
	RetryMax           *int                `json:"retryMax"`
	RetryIntervals     *string             `json:"retryIntervals"`
	ExchangeRate       *decimal.Decimal    `json:"exchangeRate"`
	PriceMarkupPercent *decimal.Decimal    `json:"priceMarkupPercent"`
	PriceRoundingMode  *string             `json:"priceRoundingMode"`
	CategoryMarkups    *map[string]float64 `json:"categoryMarkups"`
	AutoSyncPrice      *int                `json:"autoSyncPrice"`
}

func integrationTenant(c *gin.Context) int {
	return web.TenantOrDefault(c, 2)
}

func integrationID(c *gin.Context) (int, bool) {
	id, err := strconvAtoi(c.Param("id"))
	if err != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return 0, false
	}
	return id, true
}

// integrationConnectionForAdmin loads a connection scoped to the current
// administrator tenant.
func (h *Handler) integrationConnectionForAdmin(c *gin.Context, id int) (*model.SiteConnection, bool) {
	var conn model.SiteConnection
	err := h.Svc.Store.DB.Where("id = ? AND deleted = 0 AND tenant_id = ?", id, integrationTenant(c)).
		Take(&conn).Error
	if err != nil {
		web.WriteFail(c, "连接不存在")
		return nil, false
	}
	return &conn, true
}

func validateIntegrationBaseURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return errors.New("站点地址必须是合法的 http/https URL")
	}
	return nil
}

func normalizeIntervalText(raw string) string {
	intervals := integration.ParseRetryIntervals(raw)
	parts := make([]string, 0, len(intervals))
	for _, interval := range intervals {
		parts = append(parts, fmt.Sprint(int(interval.Seconds())))
	}
	if len(parts) == 0 {
		return "[30,60,300]"
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// IntegrationConnectionList implements GET /api/integration/admin/connections.
func (h *Handler) IntegrationConnectionList(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := integrationTenant(c)
	q := h.Svc.Store.DB.Table("sys_site_connection c").
		Select(`c.*, (SELECT COUNT(*) FROM sys_product_mapping m
			WHERE m.connection_id = c.id AND m.deleted = 0) AS product_count`).
		Where("c.deleted = 0 AND c.tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(c.name LIKE ? OR c.base_url LIKE ?)", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		q = q.Where("c.status = ?", status)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.SiteConnection, 0)
	page := q.Session(&gorm.Session{})
	page = web.ApplyOrder(page, web.OrdersFromParam(&param), web.OrderItem{Column: "c.id", Desc: true})
	page = web.Paginate(page, &param)
	if err := page.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// IntegrationConnectionGet implements GET /api/integration/admin/connections/:id.
func (h *Handler) IntegrationConnectionGet(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	var conn model.SiteConnection
	err := h.Svc.Store.DB.Table("sys_site_connection c").
		Select(`c.*, (SELECT COUNT(*) FROM sys_product_mapping m
			WHERE m.connection_id = c.id AND m.deleted = 0) AS product_count`).
		Where("c.id = ? AND c.deleted = 0 AND c.tenant_id = ?", id, integrationTenant(c)).
		Take(&conn).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		web.WriteFail(c, "连接不存在")
		return
	}
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, conn)
}

// IntegrationConnectionCreate implements POST /api/integration/admin/connections.
func (h *Handler) IntegrationConnectionCreate(c *gin.Context) {
	var input integrationConnectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	name := strings.TrimSpace(model.StringValue(input.Name))
	baseURL := strings.TrimRight(strings.TrimSpace(model.StringValue(input.BaseUrl)), "/")
	apiKey := strings.TrimSpace(model.StringValue(input.ApiKey))
	apiSecret := strings.TrimSpace(model.StringValue(input.ApiSecret))
	if name == "" || baseURL == "" || apiKey == "" || apiSecret == "" {
		web.WriteFail(c, "名称、站点地址、API Key、API Secret 不能为空")
		return
	}
	if err := validateIntegrationBaseURL(baseURL); err != nil {
		web.RespondError(c, err)
		return
	}
	encrypted, err := h.Integration.EncryptSecret(apiSecret)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	protocol := strings.TrimSpace(model.StringValue(input.Protocol))
	if protocol == "" {
		protocol = "dujiao-next"
	}
	retryMax := 5
	if input.RetryMax != nil && *input.RetryMax > 0 {
		retryMax = *input.RetryMax
	}
	intervals := "[30,60,300]"
	if input.RetryIntervals != nil && strings.TrimSpace(*input.RetryIntervals) != "" {
		intervals = normalizeIntervalText(*input.RetryIntervals)
	}
	exchange := decimal.NewFromInt(1)
	if input.ExchangeRate != nil && input.ExchangeRate.IsPositive() {
		exchange = *input.ExchangeRate
	}
	markup := decimal.Zero
	if input.PriceMarkupPercent != nil && input.PriceMarkupPercent.IsPositive() {
		markup = *input.PriceMarkupPercent
	}
	rounding := strings.TrimSpace(model.StringValue(input.PriceRoundingMode))
	if rounding == "" {
		rounding = "none"
	}
	var categoryMarkups *string
	if input.CategoryMarkups != nil {
		categoryMarkups = integration.NormalizeCategoryMarkups(*input.CategoryMarkups)
	}
	autoSync := 0
	if input.AutoSyncPrice != nil && *input.AutoSyncPrice == 1 {
		autoSync = 1
	}
	callback := strings.TrimSpace(model.StringValue(input.CallbackUrl))
	now := model.Now()
	conn := &model.SiteConnection{
		Name:               name,
		BaseUrl:            baseURL,
		ApiKey:             apiKey,
		ApiSecret:          encrypted,
		Protocol:           protocol,
		CallbackUrl:        &callback,
		Status:             integration.ConnectionStatusPending,
		LastPingOk:         web.Ptr(0),
		RetryMax:           &retryMax,
		RetryIntervals:     &intervals,
		ExchangeRate:       &exchange,
		PriceMarkupPercent: &markup,
		PriceRoundingMode:  &rounding,
		CategoryMarkups:    categoryMarkups,
		AutoSyncPrice:      &autoSync,
		TenantId:           web.Ptr(integrationTenant(c)),
		CreateTime:         now,
		UpdateTime:         now,
		Deleted:            web.Ptr(0),
	}
	if err := h.Svc.Store.DB.Table("sys_site_connection").Create(conn).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			web.WriteFail(c, "API Key 已存在")
			return
		}
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "添加成功", conn)
}

// IntegrationConnectionUpdate implements PUT /api/integration/admin/connections/:id.
func (h *Handler) IntegrationConnectionUpdate(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	conn, err := h.Integration.GetConnection(id)
	if err != nil || conn == nil || model.IntValue(conn.TenantId) != integrationTenant(c) {
		web.WriteFail(c, "连接不存在")
		return
	}
	var input integrationConnectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	prevExchange := model.DecimalValue(conn.ExchangeRate)
	prevMarkup := model.DecimalValue(conn.PriceMarkupPercent)
	prevRounding := model.StringValue(conn.PriceRoundingMode)
	prevMarkups := model.StringValue(conn.CategoryMarkups)

	if input.Name != nil && strings.TrimSpace(*input.Name) != "" {
		conn.Name = strings.TrimSpace(*input.Name)
	}
	if input.BaseUrl != nil && strings.TrimSpace(*input.BaseUrl) != "" {
		base := strings.TrimRight(strings.TrimSpace(*input.BaseUrl), "/")
		if err := validateIntegrationBaseURL(base); err != nil {
			web.RespondError(c, err)
			return
		}
		conn.BaseUrl = base
	}
	if input.ApiKey != nil && strings.TrimSpace(*input.ApiKey) != "" {
		conn.ApiKey = strings.TrimSpace(*input.ApiKey)
	}
	if input.ApiSecret != nil && strings.TrimSpace(*input.ApiSecret) != "" {
		encrypted, err := h.Integration.EncryptSecret(strings.TrimSpace(*input.ApiSecret))
		if err != nil {
			web.RespondError(c, err)
			return
		}
		conn.ApiSecret = encrypted
	}
	if input.Protocol != nil && strings.TrimSpace(*input.Protocol) != "" {
		conn.Protocol = strings.TrimSpace(*input.Protocol)
	}
	if input.CallbackUrl != nil {
		value := strings.TrimSpace(*input.CallbackUrl)
		conn.CallbackUrl = &value
	}
	if input.RetryMax != nil && *input.RetryMax > 0 {
		conn.RetryMax = input.RetryMax
	}
	if input.RetryIntervals != nil && strings.TrimSpace(*input.RetryIntervals) != "" {
		value := normalizeIntervalText(*input.RetryIntervals)
		conn.RetryIntervals = &value
	}
	if input.ExchangeRate != nil && input.ExchangeRate.IsPositive() {
		conn.ExchangeRate = input.ExchangeRate
	}
	if input.PriceMarkupPercent != nil {
		if input.PriceMarkupPercent.IsNegative() {
			web.WriteFail(c, "加价比例不能为负数")
			return
		}
		conn.PriceMarkupPercent = input.PriceMarkupPercent
	}
	if input.PriceRoundingMode != nil {
		value := strings.TrimSpace(*input.PriceRoundingMode)
		if value == "" {
			value = "none"
		}
		conn.PriceRoundingMode = &value
	}
	if input.CategoryMarkups != nil {
		conn.CategoryMarkups = integration.NormalizeCategoryMarkups(*input.CategoryMarkups)
	}
	if input.AutoSyncPrice != nil {
		conn.AutoSyncPrice = input.AutoSyncPrice
	}
	conn.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Table("sys_site_connection").Where("id = ?", id).Updates(map[string]any{
		"name":                 conn.Name,
		"base_url":             conn.BaseUrl,
		"api_key":              conn.ApiKey,
		"api_secret":           conn.ApiSecret,
		"protocol":             conn.Protocol,
		"callback_url":         model.StringValue(conn.CallbackUrl),
		"retry_max":            model.IntValue(conn.RetryMax),
		"retry_intervals":      model.StringValue(conn.RetryIntervals),
		"exchange_rate":        model.DecimalValue(conn.ExchangeRate),
		"price_markup_percent": model.DecimalValue(conn.PriceMarkupPercent),
		"price_rounding_mode":  model.StringValue(conn.PriceRoundingMode),
		"category_markups":     model.StringValue(conn.CategoryMarkups),
		"auto_sync_price":      model.IntValue(conn.AutoSyncPrice),
		"update_time":          conn.UpdateTime,
	}).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if !model.DecimalValue(conn.ExchangeRate).Equal(prevExchange) ||
		!model.DecimalValue(conn.PriceMarkupPercent).Equal(prevMarkup) ||
		model.StringValue(conn.PriceRoundingMode) != prevRounding ||
		model.StringValue(conn.CategoryMarkups) != prevMarkups {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			_, _ = h.Integration.ReapplyMarkup(ctx, id, true)
		}()
	}
	updated, _ := h.Integration.GetConnection(id)
	web.WriteOKMessage(c, "保存成功", updated)
}

// IntegrationConnectionDelete implements DELETE /api/integration/admin/connections/:id.
func (h *Handler) IntegrationConnectionDelete(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	if _, exists := h.integrationConnectionForAdmin(c, id); !exists {
		return
	}
	var count int64
	if err := h.Svc.Store.DB.Table("sys_product_mapping").
		Where("connection_id = ? AND deleted = 0", id).Count(&count).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if count > 0 {
		web.WriteFail(c, "该连接下还有商品映射，请先删除映射")
		return
	}
	var activeProcurements int64
	if err := h.Svc.Store.DB.Table("sys_procurement_order").
		Where("connection_id = ? AND deleted = 0 AND status IN ?", id, []string{
			integration.ProcurementStatusPending, integration.ProcurementStatusSubmitting,
			integration.ProcurementStatusAccepted, integration.ProcurementStatusRefundPending,
		}).Count(&activeProcurements).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if activeProcurements > 0 {
		web.WriteFail(c, "该连接还有进行中的采购单，暂不能删除")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_site_connection").Where("id = ?", id).
		Updates(map[string]any{"deleted": 1, "update_time": model.Now()}).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "删除成功", nil)
}

// IntegrationConnectionPing implements POST /api/integration/admin/connections/:id/ping.
func (h *Handler) IntegrationConnectionPing(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	conn, exists := h.integrationConnectionForAdmin(c, id)
	if !exists {
		return
	}
	client, err := h.Integration.OpenClient(conn)
	if err != nil {
		web.WriteFail(c, "连接密钥解密失败")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	result, pingErr := client.Ping(ctx)
	now := model.Now()
	updates := map[string]any{"last_ping_at": now, "last_ping_ok": 0, "update_time": now}
	if pingErr == nil {
		updates["last_ping_ok"] = 1
		if conn.Status == integration.ConnectionStatusPending {
			updates["status"] = integration.ConnectionStatusActive
		}
	}
	_ = h.Svc.Store.DB.Table("sys_site_connection").Where("id = ?", id).Updates(updates).Error
	if pingErr != nil {
		web.WriteFail(c, "连接失败："+pingErr.Error())
		return
	}
	web.WriteOKMessage(c, "连接成功", result)
}

// IntegrationConnectionStatus implements PUT /api/integration/admin/connections/:id/status.
func (h *Handler) IntegrationConnectionStatus(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	var param struct {
		Status   *string `json:"status"`
		IsActive *bool   `json:"isActive"`
	}
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	status := strings.TrimSpace(model.StringValue(param.Status))
	if param.IsActive != nil {
		if *param.IsActive {
			status = integration.ConnectionStatusActive
		} else {
			status = integration.ConnectionStatusDisabled
		}
	}
	if status != integration.ConnectionStatusActive && status != integration.ConnectionStatusDisabled &&
		status != integration.ConnectionStatusPending {
		web.WriteFail(c, "状态不正确")
		return
	}
	result := h.Svc.Store.DB.Table("sys_site_connection").
		Where("id = ? AND deleted = 0 AND tenant_id = ?", id, integrationTenant(c)).
		Updates(map[string]any{"status": status, "update_time": model.Now()})
	if result.Error != nil {
		web.RespondError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		web.WriteFail(c, "连接不存在")
		return
	}
	web.WriteOKMessage(c, "操作成功", nil)
}

// IntegrationConnectionCategories implements GET /api/integration/admin/connections/:id/categories.
func (h *Handler) IntegrationConnectionCategories(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	conn, exists := h.integrationConnectionForAdmin(c, id)
	if !exists {
		return
	}
	client, err := h.Integration.OpenClient(conn)
	if err != nil {
		web.WriteFail(c, "连接密钥解密失败")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	result, err := client.ListCategories(ctx)
	if err != nil {
		web.WriteFail(c, "获取上游分类失败："+err.Error())
		return
	}
	web.WriteOK(c, result)
}

// IntegrationUpstreamCategories implements GET /api/integration/admin/upstream-categories.
func (h *Handler) IntegrationUpstreamCategories(c *gin.Context) {
	id := resellerIntQuery(c, "connectionId")
	if id <= 0 {
		web.WriteFail(c, "请选择连接")
		return
	}
	conn, exists := h.integrationConnectionForAdmin(c, id)
	if !exists {
		return
	}
	client, err := h.Integration.OpenClient(conn)
	if err != nil {
		web.WriteFail(c, "连接密钥解密失败")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	result, err := client.ListCategories(ctx)
	if err != nil {
		web.WriteFail(c, "获取上游分类失败："+err.Error())
		return
	}
	web.WriteOK(c, result)
}

// IntegrationConnectionCategoryCounts implements GET .../category-counts.
func (h *Handler) IntegrationConnectionCategoryCounts(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	conn, exists := h.integrationConnectionForAdmin(c, id)
	if !exists {
		return
	}
	client, err := h.Integration.OpenClient(conn)
	if err != nil {
		web.WriteFail(c, "连接密钥解密失败")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 120*time.Second)
	defer cancel()
	counts := map[int]int{}
	total := 0
	for page := 1; page <= 50; page++ {
		result, err := client.ListProducts(ctx, page, 200, nil, true)
		if err != nil {
			web.WriteFail(c, "获取上游商品失败："+err.Error())
			return
		}
		for _, product := range result.Items {
			counts[product.CategoryID]++
			total++
		}
		pageSize := result.PageSize
		if pageSize <= 0 {
			pageSize = 200
		}
		if len(result.Items) < pageSize || (result.Total > 0 && page*pageSize >= result.Total) {
			break
		}
	}
	web.WriteOK(c, gin.H{"counts": counts, "total": total})
}

// IntegrationConnectionReapplyMarkup implements POST .../reapply-markup.
func (h *Handler) IntegrationConnectionReapplyMarkup(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	if _, exists := h.integrationConnectionForAdmin(c, id); !exists {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 120*time.Second)
	defer cancel()
	count, err := h.Integration.ReapplyMarkup(ctx, id, true)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "已重新应用加价", gin.H{"updated": count})
}

type adminUpstreamProduct struct {
	integration.UpstreamProduct
	Mapped bool `json:"mapped"`
}

// IntegrationUpstreamProducts implements GET /api/integration/admin/upstream-products.
func (h *Handler) IntegrationUpstreamProducts(c *gin.Context) {
	connectionID := resellerIntQuery(c, "connectionId")
	if connectionID <= 0 {
		web.WriteFail(c, "请选择连接")
		return
	}
	conn, exists := h.integrationConnectionForAdmin(c, connectionID)
	if !exists {
		return
	}
	client, err := h.Integration.OpenClient(conn)
	if err != nil {
		web.WriteFail(c, "连接密钥解密失败")
		return
	}
	page := resellerIntQuery(c, "page")
	if page <= 0 {
		page = 1
	}
	pageSize := resellerIntQuery(c, "pageSize")
	if pageSize <= 0 {
		pageSize = 50
	}
	includeInactive := strings.EqualFold(c.Query("includeInactive"), "true") || c.Query("includeInactive") == "1"
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()
	result, err := client.ListProducts(ctx, page, pageSize, nil, includeInactive)
	if err != nil {
		web.WriteFail(c, "获取上游商品失败："+err.Error())
		return
	}
	mappedIDs := map[int]bool{}
	var mappings []struct {
		UpstreamProductId int `gorm:"column:upstream_product_id"`
	}
	_ = h.Svc.Store.DB.Table("sys_product_mapping").
		Select("upstream_product_id").
		Where("connection_id = ? AND deleted = 0", connectionID).Scan(&mappings).Error
	for _, row := range mappings {
		mappedIDs[row.UpstreamProductId] = true
	}
	categoryFilter := resellerIntQuery(c, "categoryId")
	keyword := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	list := make([]adminUpstreamProduct, 0, len(result.Items))
	for _, product := range result.Items {
		if categoryFilter > 0 && product.CategoryID != categoryFilter {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(integration.PickLocalizedText(product.Title, "")), keyword) {
			continue
		}
		list = append(list, adminUpstreamProduct{UpstreamProduct: product, Mapped: mappedIDs[product.ID]})
	}
	web.WriteOK(c, gin.H{
		"list": list, "total": result.Total, "page": page, "pageSize": pageSize,
		"includesInactive": result.IncludesInactive,
	})
}
