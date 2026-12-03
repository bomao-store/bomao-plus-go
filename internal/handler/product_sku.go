package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// loadProductSkus fills SpecGroups/SkuList and derives pricing, stock and the
// legacy category projection used by older storefront clients.
func (h *Handler) loadProductSkus(products []*model.Product, member *model.Member, publicOnly bool) error {
	if len(products) == 0 {
		return nil
	}
	productIDs := make([]int, 0, len(products))
	productsByID := map[int]*model.Product{}
	for _, product := range products {
		productIDs = append(productIDs, product.ProductId)
		productsByID[product.ProductId] = product
	}

	var groups []model.ProductSpecGroup
	if err := h.Svc.Store.DB.Where("product_id IN ? AND deleted = 0", productIDs).
		Order("sort_order ASC, group_id ASC").Find(&groups).Error; err != nil {
		return err
	}
	var values []model.ProductSpecValue
	if err := h.Svc.Store.DB.Where("product_id IN ? AND deleted = 0", productIDs).
		Order("sort_order ASC, value_id ASC").Find(&values).Error; err != nil {
		return err
	}
	skuQuery := h.Svc.Store.DB.Where("product_id IN ? AND deleted = 0", productIDs)
	if publicOnly {
		skuQuery = skuQuery.Where("status = 1")
	}
	var skus []model.ProductSku
	if err := skuQuery.Order("sort_order ASC, sku_id ASC").Find(&skus).Error; err != nil {
		return err
	}

	legacyBySku := map[int]int{}
	if len(skus) > 0 {
		skuIDs := make([]int, 0, len(skus))
		for i := range skus {
			skuIDs = append(skuIDs, skus[i].SkuId)
		}
		var mappings []model.SkuMigrationMap
		if err := h.Svc.Store.DB.Where("sku_id IN ?", skuIDs).Find(&mappings).Error; err != nil {
			return err
		}
		for _, mapping := range mappings {
			legacyBySku[mapping.SkuId] = mapping.LegacyCategoryId
		}
	}

	valuesByGroup := map[int][]model.ProductSpecValue{}
	for _, value := range values {
		valuesByGroup[value.GroupId] = append(valuesByGroup[value.GroupId], value)
	}
	groupsByProduct := map[int][]model.ProductSpecGroup{}
	for _, group := range groups {
		group.Values = valuesByGroup[group.GroupId]
		groupsByProduct[group.ProductId] = append(groupsByProduct[group.ProductId], group)
	}
	skusByProduct := map[int][]model.ProductSku{}
	for _, sku := range skus {
		skusByProduct[sku.ProductId] = append(skusByProduct[sku.ProductId], sku)
	}

	cardCounts, err := h.loadSkuCardCounts(productsByID, skus)
	if err != nil {
		return err
	}

	agentPricing := false
	if member != nil && member.IsAgent != nil && *member.IsAgent == 1 {
		agentPricing = h.featureFlags().Member
	}

	for _, product := range products {
		product.SpecGroups = groupsByProduct[product.ProductId]
		product.SkuList = skusByProduct[product.ProductId]
		for i := range product.SkuList {
			sku := &product.SkuList[i]
			sku.SpecList = parseSkuSpecList(sku.SpecJson)
			sku.SpecText = buildSkuSpecText(sku)
			if legacyID, ok := legacyBySku[sku.SkuId]; ok {
				sku.LegacyCategoryId = web.Ptr(legacyID)
			}
			if agentPricing && model.IntValue(sku.IsAgentPrice) == 1 && sku.AgentPrice != nil {
				sku.Price = sku.AgentPrice
			}
			if model.IntValue(product.StockSource) == 1 {
				if counts, ok := cardCounts[sku.SkuId]; ok {
					sku.UnusedCount = web.Ptr(int(counts.Unused))
					sku.UsedCount = web.Ptr(int(counts.Used))
				} else {
					sku.UnusedCount = web.Ptr(0)
					sku.UsedCount = web.Ptr(0)
				}
			} else {
				// Unpaid orders reserve manual stock in locked_stock; show only
				// what a new order can actually buy.
				available := model.IntValue(sku.ManualStock) - model.IntValue(sku.LockedStock)
				if available < 0 {
					available = 0
				}
				sku.UnusedCount = web.Ptr(available)
				sku.UsedCount = web.Ptr(model.IntValue(sku.SalesVolume))
			}
			if sku.Name == nil || strings.TrimSpace(*sku.Name) == "" {
				if sku.SpecText != nil && strings.TrimSpace(*sku.SpecText) != "" {
					sku.Name = sku.SpecText
				} else {
					sku.Name = product.Name
				}
			}
		}
		product.DefaultSkuId = defaultSkuID(product.SkuList)
		finalizeProductSkuView(product)
	}
	return nil
}

type skuCardCount struct {
	Used   int64 `gorm:"column:used"`
	Unused int64 `gorm:"column:unused"`
}

func (h *Handler) loadSkuCardCounts(productsByID map[int]*model.Product, skus []model.ProductSku) (map[int]skuCardCount, error) {
	result := map[int]skuCardCount{}
	normalBySku := map[int]int{}   // skuId -> card_type
	reusableBySku := map[int]int{} // skuId -> card_type
	lockedBySku := map[int]int{}   // skuId -> reserved quantity
	for i := range skus {
		sku := &skus[i]
		product, ok := productsByID[sku.ProductId]
		if !ok || model.IntValue(product.StockSource) != 1 {
			continue
		}
		lockedBySku[sku.SkuId] = model.IntValue(sku.LockedStock)
		if model.IntValue(sku.CardType) == 1 {
			reusableBySku[sku.SkuId] = sku.SkuId
		} else {
			normalBySku[sku.SkuId] = sku.SkuId
		}
	}
	if len(normalBySku) > 0 {
		ids := make([]int, 0, len(normalBySku))
		for id := range normalBySku {
			ids = append(ids, id)
		}
		var rows []struct {
			SkuId  int   `gorm:"column:sku_id"`
			Used   int64 `gorm:"column:used"`
			Unused int64 `gorm:"column:unused"`
		}
		if err := h.Svc.Store.DB.Table("sys_card_secret").
			Select("sku_id, SUM(CASE WHEN status = 1 THEN 1 ELSE 0 END) AS used, SUM(CASE WHEN status = 0 THEN 1 ELSE 0 END) AS unused").
			Where("sku_id IN ? AND is_deleted = 0", ids).Group("sku_id").Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			result[row.SkuId] = skuCardCount{
				Used:   row.Used,
				Unused: nonNegativeCount(row.Unused - int64(lockedBySku[row.SkuId])),
			}
		}
	}
	if len(reusableBySku) > 0 {
		ids := make([]int, 0, len(reusableBySku))
		for id := range reusableBySku {
			ids = append(ids, id)
		}
		var rows []struct {
			SkuId  int   `gorm:"column:sku_id"`
			Used   int64 `gorm:"column:used"`
			Unused int64 `gorm:"column:unused"`
		}
		if err := h.Svc.Store.DB.Table("sys_card_secret").
			Select("sku_id, COALESCE(SUM(sold_count),0) AS used, COALESCE(SUM(total_count),0) AS unused").
			Where("sku_id IN ? AND is_deleted = 0", ids).Group("sku_id").Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			result[row.SkuId] = skuCardCount{
				Used:   row.Used,
				Unused: nonNegativeCount(row.Unused - int64(lockedBySku[row.SkuId])),
			}
		}
	}
	return result, nil
}

func nonNegativeCount(value int64) int64 {
	if value < 0 {
		return 0
	}
	return value
}

func parseSkuSpecList(raw *string) []model.SkuSpecItem {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	var items []model.SkuSpecItem
	if err := json.Unmarshal([]byte(*raw), &items); err != nil {
		return nil
	}
	return items
}

func buildSkuSpecText(sku *model.ProductSku) *string {
	if len(sku.SpecList) == 0 {
		return nil
	}
	parts := make([]string, 0, len(sku.SpecList))
	for _, item := range sku.SpecList {
		value := strings.TrimSpace(item.Value)
		if value == "" {
			continue
		}
		parts = append(parts, value)
	}
	if len(parts) == 0 {
		return nil
	}
	text := strings.Join(parts, " / ")
	return &text
}

func defaultSkuID(skus []model.ProductSku) *int {
	for i := range skus {
		if model.IntValue(skus[i].Status) == 1 && model.StringValue(skus[i].SpecKey) == "" {
			return web.Ptr(skus[i].SkuId)
		}
	}
	for i := range skus {
		if model.IntValue(skus[i].Status) == 1 {
			return web.Ptr(skus[i].SkuId)
		}
	}
	if len(skus) > 0 {
		return web.Ptr(skus[0].SkuId)
	}
	return nil
}

// finalizeProductSkuView recomputes product-level price/stock aggregates and
// builds the legacy categoryList projection from the current SKU list.
func finalizeProductSkuView(product *model.Product) {
	skus := product.SkuList
	if len(skus) == 0 {
		product.MinPrice = nil
		product.MaxPrice = nil
		product.PriceRange = nil
		product.CategoryEnabled = web.Ptr(0)
		product.CategoryList = nil
		product.CategoryCount = web.Ptr(0)
		product.CategoryPrices = nil
		product.UnusedCount = web.Ptr(0)
		product.UsedCount = web.Ptr(0)
		return
	}
	minPrice := model.DecimalValue(skus[0].Price)
	maxPrice := minPrice
	sum := minPrice
	totalUnused, totalUsed := 0, 0
	categories := make([]model.Category, 0, len(skus))
	priceRows := make([]map[string]any, 0, len(skus))
	for i := range skus {
		sku := &skus[i]
		price := model.DecimalValue(sku.Price)
		if i == 0 || price.LessThan(minPrice) {
			minPrice = price
		}
		if price.GreaterThan(maxPrice) {
			maxPrice = price
		}
		if i > 0 {
			sum = sum.Add(price)
		}
		totalUnused += model.IntValue(sku.UnusedCount)
		totalUsed += model.IntValue(sku.UsedCount)
		category := skuToLegacyCategory(sku)
		categories = append(categories, category)
		priceRows = append(priceRows, map[string]any{
			"categoryId": sku.SkuId, "skuId": sku.SkuId, "name": category.Name, "price": sku.Price,
		})
	}
	count := len(skus)
	avg := sum.Div(decimalFromInt(count)).Round(2)
	product.MinPrice = web.Ptr(minPrice)
	product.MaxPrice = web.Ptr(maxPrice)
	product.PriceRange = web.Ptr(avg)
	product.Price = web.Ptr(model.DecimalValue(skus[0].Price))
	product.UnusedCount = web.Ptr(totalUnused)
	product.UsedCount = web.Ptr(totalUsed)
	product.CategoryCount = web.Ptr(count)
	product.SkuCount = web.Ptr(count)
	product.CategoryEnabled = web.Ptr(0)
	if len(product.SpecGroups) > 0 {
		product.CategoryEnabled = web.Ptr(1)
	}
	product.CategoryList = categories
	if data, err := json.Marshal(priceRows); err == nil {
		raw := string(data)
		product.CategoryPrices = &raw
	}
	if product.DefaultSkuId == nil {
		product.DefaultSkuId = defaultSkuID(skus)
	}
}

func skuToLegacyCategory(sku *model.ProductSku) model.Category {
	name := sku.Name
	if name == nil {
		name = sku.SpecText
	}
	status := 1
	if model.IntValue(sku.Status) == 1 {
		status = 0
	}
	return model.Category{
		CategoryId:          sku.SkuId,
		ProductId:           web.Ptr(sku.ProductId),
		Name:                name,
		CoverImage:          sku.CoverImage,
		Price:               sku.Price,
		IsAgentPrice:        sku.IsAgentPrice,
		AgentPrice:          sku.AgentPrice,
		CostPrice:           sku.CostPrice,
		SortOrder:           sku.SortOrder,
		Status:              web.Ptr(status),
		WholesaleEnabled:    sku.WholesaleEnabled,
		WholesaleConfig:     sku.WholesaleConfig,
		CardType:            sku.CardType,
		MinPurchaseQuantity: sku.MinPurchaseQuantity,
		MaxPurchaseQuantity: sku.MaxPurchaseQuantity,
		ShippingType:        sku.ShippingType,
		Inventory:           sku.ManualStock,
		SalesVolume:         sku.SalesVolume,
		CustomInputEnabled:  sku.CustomInputEnabled,
		CustomInput:         sku.CustomInput,
		UsageInstructions:   sku.UsageInstructions,
		UnusedCount:         sku.UnusedCount,
		UsedCount:           sku.UsedCount,
		TenantId:            sku.TenantId,
		CreateTime:          sku.CreateTime,
		UpdateTime:          sku.UpdateTime,
	}
}

func decimalFromInt(value int) decimal.Decimal {
	return decimal.NewFromInt(int64(value))
}

// resolveProductSkuForOrder resolves a new skuId, a legacy categoryId, or the
// single/default SKU. ActiveOnly rejects disabled SKUs.
func (h *Handler) resolveProductSkuForOrder(productId int, skuId, legacyCategoryId int, activeOnly bool) (*model.ProductSku, error) {
	return resolveProductSku(h.Svc.Store.DB, productId, skuId, legacyCategoryId, activeOnly)
}

func resolveProductSku(db *gorm.DB, productId, skuId, legacyCategoryId int, activeOnly bool) (*model.ProductSku, error) {
	query := db.Where("product_id = ? AND deleted = 0", productId)
	if activeOnly {
		query = query.Where("status = 1")
	}
	var sku model.ProductSku
	if skuId > 0 {
		err := query.Where("sku_id = ?", skuId).Take(&sku).Error
		if err == nil {
			return &sku, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		// An old storefront may still send categoryId in the skuId field.
		legacyCategoryId = skuId
	}
	if legacyCategoryId > 0 {
		var mapping model.SkuMigrationMap
		if err := db.Where("legacy_category_id = ? AND product_id = ?", legacyCategoryId, productId).
			Take(&mapping).Error; err == nil {
			if err := query.Where("sku_id = ?", mapping.SkuId).Take(&sku).Error; err == nil {
				return &sku, nil
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	// No ID: use the default (no-spec) SKU when the product has one.
	if err := query.Where("spec_key = ''").Take(&sku).Error; err == nil {
		return &sku, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	var count int64
	if err := query.Session(&gorm.Session{}).Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 1 {
		var first model.ProductSku
		if err := query.Order("sort_order ASC, sku_id ASC").Take(&first).Error; err == nil {
			return &first, nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("请选择商品规格")
}

func (h *Handler) loadSkusByIDs(skuIDs []int) (map[int]model.ProductSku, error) {
	result := map[int]model.ProductSku{}
	if len(skuIDs) == 0 {
		return result, nil
	}
	var skus []model.ProductSku
	if err := h.Svc.Store.DB.Where("sku_id IN ? AND deleted = 0", skuIDs).Find(&skus).Error; err != nil {
		return nil, err
	}
	for _, sku := range skus {
		sku.SpecList = parseSkuSpecList(sku.SpecJson)
		sku.SpecText = buildSkuSpecText(&sku)
		result[sku.SkuId] = sku
	}
	return result, nil
}
