package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

const maxSkuCombinations = 500

type skuConfigParam struct {
	ProductId int             `json:"productId"`
	Groups    []skuGroupParam `json:"groups"`
	Skus      []skuSaveParam  `json:"skus"`
}

type skuGroupParam struct {
	GroupId   int             `json:"groupId"`
	Name      string          `json:"name"`
	SortOrder *int            `json:"sortOrder"`
	Values    []skuValueParam `json:"values"`
}

type skuValueParam struct {
	ValueId   int     `json:"valueId"`
	Value     string  `json:"value"`
	Image     *string `json:"image"`
	SortOrder *int    `json:"sortOrder"`
}

type skuSaveParam struct {
	SkuId               int                 `json:"skuId"`
	SkuCode             *string             `json:"skuCode"`
	Name                *string             `json:"name"`
	Specs               []model.SkuSpecItem `json:"specs"`
	CoverImage          *string             `json:"coverImage"`
	Price               *decimal.Decimal    `json:"price"`
	CostPrice           *decimal.Decimal    `json:"costPrice"`
	IsAgentPrice        *int                `json:"isAgentPrice"`
	AgentPrice          *decimal.Decimal    `json:"agentPrice"`
	ManualStock         *int                `json:"manualStock"`
	SortOrder           *int                `json:"sortOrder"`
	Status              *int                `json:"status"`
	WholesaleEnabled    *int                `json:"wholesaleEnabled"`
	WholesaleConfig     *string             `json:"wholesaleConfig"`
	CardType            *int                `json:"cardType"`
	MinPurchaseQuantity *int                `json:"minPurchaseQuantity"`
	MaxPurchaseQuantity *int                `json:"maxPurchaseQuantity"`
	ShippingType        *int                `json:"shippingType"`
	CustomInputEnabled  *int                `json:"customInputEnabled"`
	CustomInput         *string             `json:"customInput"`
	UsageInstructions   *string             `json:"usageInstructions"`
}

// ProductSkuConfig implements GET /api/product/sku/config.
func (h *Handler) ProductSkuConfig(c *gin.Context) {
	productID, _ := strconv.Atoi(strings.TrimSpace(c.Query("productId")))
	if productID <= 0 {
		web.WriteFail(c, "商品id不能为空")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	var product model.Product
	if err := h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", productID, tenant).Take(&product).Error; err != nil {
		web.WriteFail(c, "商品不存在")
		return
	}
	var groups []model.ProductSpecGroup
	if err := h.Svc.Store.DB.Where("product_id = ? AND deleted = 0", productID).
		Order("sort_order ASC, group_id ASC").Find(&groups).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	var values []model.ProductSpecValue
	if err := h.Svc.Store.DB.Where("product_id = ? AND deleted = 0", productID).
		Order("sort_order ASC, value_id ASC").Find(&values).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	valuesByGroup := map[int][]model.ProductSpecValue{}
	for _, value := range values {
		valuesByGroup[value.GroupId] = append(valuesByGroup[value.GroupId], value)
	}
	for i := range groups {
		groups[i].Values = valuesByGroup[groups[i].GroupId]
	}
	var skus []model.ProductSku
	if err := h.Svc.Store.DB.Where("product_id = ? AND deleted = 0 AND spec_key NOT LIKE 'legacy:%'", productID).
		Order("sort_order ASC, sku_id ASC").Find(&skus).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	products := []model.Product{product}
	byID := map[int]*model.Product{productID: &products[0]}
	counts, err := h.loadSkuCardCounts(byID, skus)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	for i := range skus {
		skus[i].SpecList = parseSkuSpecList(skus[i].SpecJson)
		skus[i].SpecText = buildSkuSpecText(&skus[i])
		if model.IntValue(product.StockSource) == 1 {
			if count, ok := counts[skus[i].SkuId]; ok {
				skus[i].UnusedCount = web.Ptr(int(count.Unused))
				skus[i].UsedCount = web.Ptr(int(count.Used))
			} else {
				skus[i].UnusedCount = web.Ptr(0)
				skus[i].UsedCount = web.Ptr(0)
			}
		} else {
			available := model.IntValue(skus[i].ManualStock) - model.IntValue(skus[i].LockedStock)
			if available < 0 {
				available = 0
			}
			skus[i].UnusedCount = web.Ptr(available)
			skus[i].UsedCount = web.Ptr(model.IntValue(skus[i].SalesVolume))
		}
		if skus[i].Name == nil || strings.TrimSpace(*skus[i].Name) == "" {
			skus[i].Name = skus[i].SpecText
		}
	}
	web.WriteOK(c, gin.H{
		"product":     products[0],
		"specGroups":  groups,
		"skuList":     skus,
		"stockSource": model.IntValue(product.StockSource),
	})
}

// ProductSkuList implements GET /api/product/sku/list.
func (h *Handler) ProductSkuList(c *gin.Context) {
	productID, _ := strconv.Atoi(strings.TrimSpace(c.Query("productId")))
	if productID <= 0 {
		web.WriteFail(c, "商品id不能为空")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	var product model.Product
	if err := h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", productID, tenant).Take(&product).Error; err != nil {
		web.WriteFail(c, "商品不存在")
		return
	}
	var skus []model.ProductSku
	if err := h.Svc.Store.DB.Where("product_id = ? AND deleted = 0 AND spec_key NOT LIKE 'legacy:%'", productID).
		Order("sort_order ASC, sku_id ASC").Find(&skus).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	products := []model.Product{product}
	byID := map[int]*model.Product{productID: &products[0]}
	counts, err := h.loadSkuCardCounts(byID, skus)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	for i := range skus {
		skus[i].SpecList = parseSkuSpecList(skus[i].SpecJson)
		skus[i].SpecText = buildSkuSpecText(&skus[i])
		if model.IntValue(product.StockSource) == 1 {
			if count, ok := counts[skus[i].SkuId]; ok {
				skus[i].UnusedCount = web.Ptr(int(count.Unused))
				skus[i].UsedCount = web.Ptr(int(count.Used))
			}
		} else {
			available := model.IntValue(skus[i].ManualStock) - model.IntValue(skus[i].LockedStock)
			if available < 0 {
				available = 0
			}
			skus[i].UnusedCount = web.Ptr(available)
			skus[i].UsedCount = web.Ptr(model.IntValue(skus[i].SalesVolume))
		}
		if skus[i].Name == nil || strings.TrimSpace(*skus[i].Name) == "" {
			skus[i].Name = skus[i].SpecText
		}
	}
	web.WriteOK(c, skus)
}

// ProductSkuConfigSave implements PUT /api/product/sku/config.
func (h *Handler) ProductSkuConfigSave(c *gin.Context) {
	var param skuConfigParam
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if param.ProductId <= 0 {
		web.WriteFail(c, "商品id不能为空")
		return
	}
	if len(param.Skus) == 0 {
		web.WriteFail(c, "至少需要一个SKU")
		return
	}
	if len(param.Skus) > maxSkuCombinations {
		web.WriteFail(c, fmt.Sprintf("SKU组合不能超过%d个", maxSkuCombinations))
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	var product model.Product
	if err := h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", param.ProductId, tenant).Take(&product).Error; err != nil {
		web.WriteFail(c, "商品不存在")
		return
	}
	if msg := validateSkuConfigParam(&param); msg != "" {
		web.WriteFail(c, msg)
		return
	}
	if model.IntValue(product.StockSource) == 1 {
		for _, sku := range param.Skus {
			if model.IntValue(sku.ShippingType) != 0 {
				web.WriteFail(c, "卡密池商品只能使用自动发货SKU")
				return
			}
		}
	}
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		groupMap, valueMap, err := saveSkuSpecGroups(tx, &product, tenant, param.Groups)
		if err != nil {
			return err
		}
		return saveSkuRows(tx, &product, tenant, param.Skus, groupMap, valueMap)
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "保存成功", nil)
}

func validateSkuConfigParam(param *skuConfigParam) string {
	seenGroupName := map[string]struct{}{}
	for _, group := range param.Groups {
		name := strings.TrimSpace(group.Name)
		if name == "" {
			return "规格名称不能为空"
		}
		if _, ok := seenGroupName[name]; ok {
			return "规格名称不能重复"
		}
		seenGroupName[name] = struct{}{}
		if len(group.Values) == 0 {
			return "规格「" + name + "」至少需要一个规格值"
		}
		seenValue := map[string]struct{}{}
		for _, value := range group.Values {
			text := strings.TrimSpace(value.Value)
			if text == "" {
				return "规格值不能为空"
			}
			if _, ok := seenValue[text]; ok {
				return "规格「" + name + "」的值不能重复"
			}
			seenValue[text] = struct{}{}
		}
	}
	imageGroups := 0
	for _, group := range param.Groups {
		hasImage := false
		for _, value := range group.Values {
			if value.Image != nil && strings.TrimSpace(*value.Image) != "" {
				hasImage = true
				break
			}
		}
		if hasImage {
			imageGroups++
		}
	}
	if imageGroups > 1 {
		return "同一商品只能为一个规格组启用规格图片"
	}
	seenKey := map[string]struct{}{}
	for _, sku := range param.Skus {
		if sku.Price == nil || sku.Price.LessThan(decimal.Zero) {
			return "SKU价格不能小于0"
		}
		if sku.CostPrice != nil && sku.CostPrice.LessThan(decimal.Zero) {
			return "SKU成本价不能小于0"
		}
		if sku.ManualStock != nil && *sku.ManualStock < 0 {
			return "SKU库存不能小于0"
		}
		if sku.MinPurchaseQuantity != nil && *sku.MinPurchaseQuantity < 1 {
			return "最小购买数量不能小于1"
		}
		if sku.MaxPurchaseQuantity != nil && *sku.MaxPurchaseQuantity > 0 &&
			sku.MinPurchaseQuantity != nil && *sku.MaxPurchaseQuantity < *sku.MinPurchaseQuantity {
			return "最大购买数量不能小于最小购买数量"
		}
		if model.IntValue(sku.WholesaleEnabled) == 1 &&
			!validWholesaleConfig(model.StringValue(sku.WholesaleConfig)) {
			return "批发价格配置不正确"
		}
		if model.IntValue(sku.CustomInputEnabled) == 1 &&
			!validCustomInput(model.StringValue(sku.CustomInput)) {
			return "自定义输入框配置不正确"
		}
		keyParts := make([]string, 0, len(sku.Specs))
		for _, spec := range sku.Specs {
			if spec.ValueId == 0 {
				return "SKU规格值不正确"
			}
			keyParts = append(keyParts, strconv.Itoa(spec.ValueId))
		}
		sort.Strings(keyParts)
		key := strings.Join(keyParts, "-")
		if _, ok := seenKey[key]; ok {
			return "SKU组合重复"
		}
		seenKey[key] = struct{}{}
		if len(param.Groups) > 0 && len(sku.Specs) != len(param.Groups) {
			return "SKU必须包含全部规格"
		}
	}
	if len(param.Groups) == 0 && len(param.Skus) != 1 {
		return "无规格商品只能有一个SKU"
	}
	return ""
}

func saveSkuSpecGroups(tx *gorm.DB, product *model.Product, tenant int,
	groups []skuGroupParam) (map[int]model.ProductSpecGroup, map[int]model.ProductSpecValue, error) {
	now := model.Now()
	var existingGroups []model.ProductSpecGroup
	if err := tx.Where("product_id = ? AND deleted = 0", product.ProductId).Find(&existingGroups).Error; err != nil {
		return nil, nil, err
	}
	existingGroupIDs := map[int]struct{}{}
	for _, group := range existingGroups {
		existingGroupIDs[group.GroupId] = struct{}{}
	}
	var existingValues []model.ProductSpecValue
	if err := tx.Where("product_id = ? AND deleted = 0", product.ProductId).Find(&existingValues).Error; err != nil {
		return nil, nil, err
	}
	existingValueIDs := map[int]struct{}{}
	for _, value := range existingValues {
		existingValueIDs[value.ValueId] = struct{}{}
	}

	groupMap := map[int]model.ProductSpecGroup{}
	valueMap := map[int]model.ProductSpecValue{}
	keptGroups := map[int]struct{}{}
	keptValues := map[int]struct{}{}
	for groupIndex, groupParam := range groups {
		group := model.ProductSpecGroup{}
		if groupParam.GroupId > 0 {
			if _, ok := existingGroupIDs[groupParam.GroupId]; !ok {
				return nil, nil, fmt.Errorf("规格不属于该商品")
			}
			if err := tx.Where("group_id = ?", groupParam.GroupId).Take(&group).Error; err != nil {
				return nil, nil, err
			}
		}
		sortOrder := groupIndex
		if groupParam.SortOrder != nil {
			sortOrder = *groupParam.SortOrder
		}
		group.ProductId = product.ProductId
		group.Name = strings.TrimSpace(groupParam.Name)
		group.SortOrder = web.Ptr(sortOrder)
		group.TenantId = web.Ptr(tenant)
		group.Deleted = web.Ptr(0)
		group.UpdateTime = now
		isNewGroup := groupParam.GroupId <= 0
		if isNewGroup {
			group.CreateTime = now
			if err := tx.Create(&group).Error; err != nil {
				return nil, nil, err
			}
		} else if err := tx.Save(&group).Error; err != nil {
			return nil, nil, err
		}
		keptGroups[group.GroupId] = struct{}{}
		groupMap[group.GroupId] = group
		// A new group is referenced by the client with a temporary negative id.
		if isNewGroup {
			groupMap[groupParam.GroupId] = group
		}

		for valueIndex, valueParam := range groupParam.Values {
			value := model.ProductSpecValue{}
			if valueParam.ValueId > 0 {
				if _, ok := existingValueIDs[valueParam.ValueId]; !ok {
					return nil, nil, fmt.Errorf("规格值不属于该商品")
				}
				if err := tx.Where("value_id = ?", valueParam.ValueId).Take(&value).Error; err != nil {
					return nil, nil, err
				}
			}
			valueSort := valueIndex
			if valueParam.SortOrder != nil {
				valueSort = *valueParam.SortOrder
			}
			value.GroupId = group.GroupId
			value.ProductId = product.ProductId
			value.Value = strings.TrimSpace(valueParam.Value)
			value.Image = valueParam.Image
			value.SortOrder = web.Ptr(valueSort)
			value.TenantId = web.Ptr(tenant)
			value.Deleted = web.Ptr(0)
			value.UpdateTime = now
			isNewValue := valueParam.ValueId <= 0
			if isNewValue {
				value.CreateTime = now
				if err := tx.Create(&value).Error; err != nil {
					return nil, nil, err
				}
			} else if err := tx.Save(&value).Error; err != nil {
				return nil, nil, err
			}
			keptValues[value.ValueId] = struct{}{}
			valueMap[value.ValueId] = value
			if isNewValue {
				valueMap[valueParam.ValueId] = value
			}
		}
	}
	for _, group := range existingGroups {
		if _, ok := keptGroups[group.GroupId]; ok {
			continue
		}
		if err := tx.Model(&model.ProductSpecGroup{}).Where("group_id = ?", group.GroupId).
			Updates(map[string]any{"deleted": 1, "update_time": now}).Error; err != nil {
			return nil, nil, err
		}
	}
	for _, value := range existingValues {
		if _, ok := keptValues[value.ValueId]; ok {
			continue
		}
		if err := tx.Model(&model.ProductSpecValue{}).Where("value_id = ?", value.ValueId).
			Updates(map[string]any{"deleted": 1, "update_time": now}).Error; err != nil {
			return nil, nil, err
		}
	}
	return groupMap, valueMap, nil
}

func saveSkuRows(tx *gorm.DB, product *model.Product, tenant int, rows []skuSaveParam,
	groupMap map[int]model.ProductSpecGroup, valueMap map[int]model.ProductSpecValue) error {
	now := model.Now()
	var existing []model.ProductSku
	if err := tx.Where("product_id = ? AND spec_key NOT LIKE 'legacy:%'", product.ProductId).Find(&existing).Error; err != nil {
		return err
	}
	existingByKey := map[string]*model.ProductSku{}
	for i := range existing {
		existingByKey[model.StringValue(existing[i].SpecKey)] = &existing[i]
	}
	kept := map[int]struct{}{}
	for index, row := range rows {
		specs := make([]model.SkuSpecItem, 0, len(row.Specs))
		keyParts := make([]string, 0, len(row.Specs))
		nameParts := make([]string, 0, len(row.Specs))
		seenGroup := map[int]struct{}{}
		for _, spec := range row.Specs {
			value, ok := valueMap[spec.ValueId]
			if !ok {
				return fmt.Errorf("SKU规格值不存在")
			}
			group, ok := groupMap[value.GroupId]
			if !ok {
				return fmt.Errorf("SKU规格组不存在")
			}
			if _, dup := seenGroup[group.GroupId]; dup {
				return fmt.Errorf("SKU同一规格组只能选择一个值")
			}
			seenGroup[group.GroupId] = struct{}{}
			specs = append(specs, model.SkuSpecItem{
				GroupId: group.GroupId, ValueId: value.ValueId, Name: group.Name, Value: value.Value,
			})
			keyParts = append(keyParts, strconv.Itoa(value.ValueId))
			nameParts = append(nameParts, value.Value)
		}
		sort.Strings(keyParts)
		specKey := strings.Join(keyParts, "-")
		specJSON, _ := json.Marshal(specs)
		name := strings.TrimSpace(model.StringValue(row.Name))
		if name == "" {
			name = strings.Join(nameParts, " / ")
		}
		if name == "" {
			name = model.StringValue(product.Name)
		}
		sortOrder := index
		if row.SortOrder != nil {
			sortOrder = *row.SortOrder
		}
		sku := existingByKey[specKey]
		if sku == nil {
			sku = &model.ProductSku{
				ProductId:  product.ProductId,
				SpecKey:    &specKey,
				CreateTime: now,
				TenantId:   web.Ptr(tenant),
			}
		}
		if sku.SkuId > 0 && row.SkuId > 0 && sku.SkuId != row.SkuId {
			return fmt.Errorf("SKU组合与已有数据冲突")
		}
		sku.Name = &name
		sku.SpecJson = web.Ptr(string(specJSON))
		sku.SkuCode = row.SkuCode
		sku.CoverImage = row.CoverImage
		sku.Price = firstNonNilDecimal(row.Price, product.Price)
		sku.CostPrice = firstNonNilDecimal(row.CostPrice, product.CostPrice)
		sku.IsAgentPrice = firstNonNilInt(row.IsAgentPrice, web.Ptr(0))
		sku.AgentPrice = row.AgentPrice
		sku.ManualStock = firstNonNilInt(row.ManualStock, web.Ptr(0))
		sku.SortOrder = web.Ptr(sortOrder)
		sku.Status = firstNonNilInt(row.Status, web.Ptr(1))
		sku.WholesaleEnabled = firstNonNilInt(row.WholesaleEnabled, web.Ptr(0))
		sku.WholesaleConfig = row.WholesaleConfig
		sku.CardType = firstNonNilInt(row.CardType, product.CardType)
		sku.MinPurchaseQuantity = firstNonNilInt(row.MinPurchaseQuantity, web.Ptr(1))
		sku.MaxPurchaseQuantity = row.MaxPurchaseQuantity
		sku.ShippingType = firstNonNilInt(row.ShippingType, product.ShippingType)
		sku.CustomInputEnabled = firstNonNilInt(row.CustomInputEnabled, web.Ptr(0))
		sku.CustomInput = row.CustomInput
		sku.UsageInstructions = row.UsageInstructions
		sku.Deleted = web.Ptr(0)
		sku.UpdateTime = now
		if sku.SkuId == 0 {
			sku.SalesVolume = web.Ptr(0)
			if err := tx.Create(sku).Error; err != nil {
				return err
			}
		} else {
			// Never write locked_stock from an admin form snapshot: unpaid
			// orders may have updated the reservation since it was loaded.
			if err := tx.Omit("locked_stock").Save(sku).Error; err != nil {
				return err
			}
		}
		kept[sku.SkuId] = struct{}{}
	}

	// Remove combinations that are no longer present. A SKU referenced by an
	// order, card secret, reseller setting or integration mapping cannot be
	// deleted; use status=0 to hide it instead.
	for i := range existing {
		sku := &existing[i]
		if _, ok := kept[sku.SkuId]; ok || model.IntValue(sku.Deleted) == 1 {
			continue
		}
		references, err := skuReferenceCount(tx, sku.SkuId)
		if err != nil {
			return err
		}
		if references > 0 {
			return fmt.Errorf("SKU「%s」已有订单/卡密/分销数据，不能删除，请改为停用", model.StringValue(sku.Name))
		}
		if err := tx.Model(&model.ProductSku{}).Where("sku_id = ?", sku.SkuId).
			Updates(map[string]any{"deleted": 1, "status": 0, "update_time": now}).Error; err != nil {
			return err
		}
	}
	return syncProductFromSkus(tx, product, now)
}

func skuReferenceCount(tx *gorm.DB, skuId int) (int64, error) {
	if skuId <= 0 {
		return 0, nil
	}
	var total int64
	queries := []struct {
		table string
		where string
		args  []any
	}{
		{"sys_orders", "sku_id = ? OR (sku_id IS NULL AND category_id IN (SELECT legacy_category_id FROM sys_sku_migration_map WHERE sku_id = ?))", []any{skuId, skuId}},
		{"sys_card_secret", "sku_id = ? OR (sku_id IS NULL AND category_id IN (SELECT legacy_category_id FROM sys_sku_migration_map WHERE sku_id = ?))", []any{skuId, skuId}},
		{"sys_reseller_product_setting", "sku_id = ?", []any{skuId}},
		{"sys_reseller_order_snapshot", "sku_id = ?", []any{skuId}},
		{"sys_sku_mapping", "local_sku_id = ?", []any{skuId}},
	}
	for _, query := range queries {
		var count int64
		if err := tx.Table(query.table).Where(query.where, query.args...).Count(&count).Error; err != nil {
			return 0, err
		}
		total += count
	}
	return total, nil
}

func syncProductFromSkus(tx *gorm.DB, product *model.Product, now *model.Timestamp) error {
	var skus []model.ProductSku
	if err := tx.Where("product_id = ? AND deleted = 0", product.ProductId).
		Order("sort_order ASC, sku_id ASC").Find(&skus).Error; err != nil {
		return err
	}
	if len(skus) == 0 {
		return nil
	}
	updates := map[string]any{"update_time": now}
	if len(skus) == 1 {
		sku := skus[0]
		updates["price"] = sku.Price
		updates["cost_price"] = sku.CostPrice
		updates["inventory"] = sku.ManualStock
		updates["card_type"] = sku.CardType
		updates["shipping_type"] = sku.ShippingType
		updates["min_purchase_quantity"] = sku.MinPurchaseQuantity
		updates["max_purchase_quantity"] = sku.MaxPurchaseQuantity
		updates["wholesale_enabled"] = sku.WholesaleEnabled
		updates["wholesale_config"] = sku.WholesaleConfig
		updates["custom_input_enabled"] = sku.CustomInputEnabled
		updates["custom_input"] = sku.CustomInput
		updates["usage_instructions"] = sku.UsageInstructions
	} else {
		minPrice := model.DecimalValue(skus[0].Price)
		inventory := 0
		for i := range skus {
			price := model.DecimalValue(skus[i].Price)
			if price.LessThan(minPrice) {
				minPrice = price
			}
			if model.IntValue(skus[i].ShippingType) != 0 {
				inventory += model.IntValue(skus[i].ManualStock)
			}
		}
		updates["price"] = minPrice
		updates["inventory"] = inventory
	}
	return tx.Table("sys_product").Where("product_id = ?", product.ProductId).Updates(updates).Error
}

func firstNonNilDecimal(values ...*decimal.Decimal) *decimal.Decimal {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func firstNonNilInt(values ...*int) *int {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func copyProductSkus(tx *gorm.DB, oldProductID, newProductID int) error {
	now := model.Now()
	var groups []model.ProductSpecGroup
	if err := tx.Where("product_id = ? AND deleted = 0", oldProductID).Find(&groups).Error; err != nil {
		return err
	}
	groupMap := map[int]int{}
	for _, group := range groups {
		newGroup := group
		newGroup.GroupId = 0
		newGroup.ProductId = newProductID
		newGroup.CreateTime = now
		newGroup.UpdateTime = now
		if err := tx.Create(&newGroup).Error; err != nil {
			return err
		}
		groupMap[group.GroupId] = newGroup.GroupId
	}
	var values []model.ProductSpecValue
	if err := tx.Where("product_id = ? AND deleted = 0", oldProductID).Find(&values).Error; err != nil {
		return err
	}
	valueMap := map[int]int{}
	for _, value := range values {
		newValue := value
		newValue.ValueId = 0
		newValue.ProductId = newProductID
		if mapped, ok := groupMap[value.GroupId]; ok {
			newValue.GroupId = mapped
		}
		newValue.CreateTime = now
		newValue.UpdateTime = now
		if err := tx.Create(&newValue).Error; err != nil {
			return err
		}
		valueMap[value.ValueId] = newValue.ValueId
	}
	var skus []model.ProductSku
	if err := tx.Where("product_id = ? AND deleted = 0", oldProductID).Find(&skus).Error; err != nil {
		return err
	}
	for _, sku := range skus {
		newSku := sku
		newSku.SkuId = 0
		newSku.ProductId = newProductID
		newSku.SalesVolume = web.Ptr(0)
		newSku.CreateTime = now
		newSku.UpdateTime = now
		specs := parseSkuSpecList(sku.SpecJson)
		if len(specs) > 0 {
			keyParts := make([]string, 0, len(specs))
			for i := range specs {
				if mapped, ok := groupMap[specs[i].GroupId]; ok {
					specs[i].GroupId = mapped
				}
				if mapped, ok := valueMap[specs[i].ValueId]; ok {
					specs[i].ValueId = mapped
				}
				keyParts = append(keyParts, strconv.Itoa(specs[i].ValueId))
			}
			sort.Strings(keyParts)
			key := strings.Join(keyParts, "-")
			newSku.SpecKey = &key
			if data, err := json.Marshal(specs); err == nil {
				newSku.SpecJson = web.Ptr(string(data))
			}
		}
		if err := tx.Create(&newSku).Error; err != nil {
			return err
		}
	}
	return nil
}

func createDefaultProductSku(tx *gorm.DB, product *model.Product) error {
	now := model.Now()
	tenant := model.IntValue(product.TenantId)
	if tenant == 0 {
		tenant = 2
	}
	sku := &model.ProductSku{
		ProductId:           product.ProductId,
		Name:                product.Name,
		SpecJson:            web.Ptr("[]"),
		SpecKey:             web.Ptr(""),
		CoverImage:          product.CoverImage,
		Price:               product.Price,
		CostPrice:           product.CostPrice,
		IsAgentPrice:        product.IsAgentPrice,
		AgentPrice:          product.AgentPrice,
		ManualStock:         product.Inventory,
		SortOrder:           product.SortOrder,
		Status:              web.Ptr(1),
		WholesaleEnabled:    product.WholesaleEnabled,
		WholesaleConfig:     product.WholesaleConfig,
		CardType:            product.CardType,
		MinPurchaseQuantity: product.MinPurchaseQuantity,
		MaxPurchaseQuantity: product.MaxPurchaseQuantity,
		ShippingType:        product.ShippingType,
		CustomInputEnabled:  product.CustomInputEnabled,
		CustomInput:         product.CustomInput,
		UsageInstructions:   product.UsageInstructions,
		SalesVolume:         product.SalesVolume,
		TenantId:            web.Ptr(tenant),
		CreateTime:          now,
		UpdateTime:          now,
		Deleted:             web.Ptr(0),
	}
	var existing model.ProductSku
	err := tx.Where("product_id = ? AND spec_key = ''", product.ProductId).Take(&existing).Error
	if err == nil {
		sku.SkuId = existing.SkuId
		sku.CreateTime = existing.CreateTime
		return tx.Omit("locked_stock").Save(sku).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return tx.Create(sku).Error
}

// syncSingleProductSku mirrors the product form fields into the default SKU
// while a product has no spec groups. Multi-SKU products are edited through the
// SKU config dialog instead.
func syncSingleProductSku(tx *gorm.DB, productID int) error {
	var groups int64
	if err := tx.Model(&model.ProductSpecGroup{}).
		Where("product_id = ? AND deleted = 0", productID).Count(&groups).Error; err != nil {
		return err
	}
	if groups > 0 {
		return nil
	}
	var product model.Product
	if err := tx.Where("product_id = ?", productID).Take(&product).Error; err != nil {
		return err
	}
	var sku model.ProductSku
	err := tx.Where("product_id = ? AND spec_key = '' AND deleted = 0", productID).Take(&sku).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return createDefaultProductSku(tx, &product)
	}
	if err != nil {
		return err
	}
	return tx.Model(&model.ProductSku{}).Where("sku_id = ?", sku.SkuId).Updates(map[string]any{
		"name":                  product.Name,
		"cover_image":           product.CoverImage,
		"price":                 product.Price,
		"cost_price":            product.CostPrice,
		"is_agent_price":        product.IsAgentPrice,
		"agent_price":           product.AgentPrice,
		"manual_stock":          product.Inventory,
		"sort_order":            product.SortOrder,
		"wholesale_enabled":     product.WholesaleEnabled,
		"wholesale_config":      product.WholesaleConfig,
		"card_type":             product.CardType,
		"min_purchase_quantity": product.MinPurchaseQuantity,
		"max_purchase_quantity": product.MaxPurchaseQuantity,
		"shipping_type":         product.ShippingType,
		"custom_input_enabled":  product.CustomInputEnabled,
		"custom_input":          product.CustomInput,
		"usage_instructions":    product.UsageInstructions,
		"update_time":           model.Now(),
	}).Error
}

// CategoryDeprecated is returned for the retired category routes. The legacy
// tables remain for one release but are no longer read or written.
func (h *Handler) CategoryDeprecated(c *gin.Context) {
	web.WriteFail(c, "分类接口已废弃，请使用规格SKU接口")
}
