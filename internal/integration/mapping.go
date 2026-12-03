package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ImportProduct clones an upstream product into a local bomaos product and
// creates product/SKU mappings.
func (s *Service) ImportProduct(ctx context.Context, tenantID, connectionID, upstreamProductID, localClassifyID int,
	uniqueLink string, autoCreateClassify bool) (*model.ProductMapping, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	conn, err := s.GetConnection(connectionID)
	if err != nil {
		return nil, err
	}
	if conn == nil || model.IntValue(conn.TenantId) != tenantID {
		return nil, errors.New("连接不存在")
	}
	if conn.Status == ConnectionStatusDisabled {
		return nil, errors.New("连接已停用")
	}
	var existing int64
	if err := s.DB.Table("sys_product_mapping").
		Where("connection_id = ? AND upstream_product_id = ? AND deleted = 0",
			connectionID, upstreamProductID).Count(&existing).Error; err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, errors.New("该上游商品已导入")
	}
	client, err := s.OpenClient(conn)
	if err != nil {
		return nil, err
	}
	upProduct, err := client.GetProduct(ctx, upstreamProductID)
	if errors.Is(err, ErrUpstreamProductDeleted) || errors.Is(err, ErrUpstreamProductUnavailable) {
		return nil, errors.New("上游商品已下架或不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("获取上游商品失败: %w", err)
	}
	if upProduct == nil || !upProduct.IsActive {
		return nil, errors.New("上游商品已下架")
	}

	markups := ParseCategoryMarkups(model.StringValue(conn.CategoryMarkups))
	var parents map[int]int
	var categories []UpstreamCategory
	if len(markups) > 0 {
		categoryList, err := client.ListCategories(ctx)
		if err != nil || !categoryList.Supported {
			return nil, errors.New("无法获取上游分类树，不能应用分类加价")
		}
		categories = categoryList.Categories
		parents = CategoryParents(categories)
	}

	if localClassifyID <= 0 {
		if !autoCreateClassify {
			return nil, errors.New("请选择本地商品分类")
		}
		if upProduct.CategoryID == 0 {
			return nil, errors.New("上游商品没有分类，无法自动创建本地分类")
		}
		if categories == nil {
			categoryList, err := client.ListCategories(ctx)
			if err != nil || !categoryList.Supported {
				return nil, errors.New("无法获取上游分类")
			}
			categories = categoryList.Categories
		}
		name := "上游分类"
		for _, category := range categories {
			if category.ID == upProduct.CategoryID {
				name = PickLocalizedText(category.Name, name)
				break
			}
		}
		localClassifyID, err = s.findOrCreateClassify(tenantID, name)
		if err != nil {
			return nil, err
		}
	} else {
		var count int64
		if err := s.DB.Table("sys_classify").
			Where("classify_id = ? AND tenant_id = ?", localClassifyID, tenantID).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, errors.New("本地商品分类不存在")
		}
	}
	if len(upProduct.SKUs) == 0 {
		return nil, errors.New("上游商品没有可映射的 SKU")
	}

	markupPercent := ResolveCategoryMarkup(
		model.DecimalValue(conn.PriceMarkupPercent), markups, upProduct.CategoryID, parents)
	exchangeRate := model.DecimalValue(conn.ExchangeRate)
	rounding := model.StringValue(conn.PriceRoundingMode)
	slug, err := s.pickUniqueLink(uniqueLink, upProduct.Slug, connectionID, upstreamProductID)
	if err != nil {
		return nil, err
	}
	now := model.Now()

	var created *model.ProductMapping
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		productName := PickLocalizedText(upProduct.Title, fmt.Sprintf("上游商品 %d", upProduct.ID))
		description := PickLocalizedText(upProduct.Description, "")
		details := PickLocalizedText(upProduct.Content, description)
		cover := ""
		if len(upProduct.Images) > 0 {
			cover = upProduct.Images[0]
		}
		localPrices := make([]decimal.Decimal, 0, len(upProduct.SKUs))
		costPrices := make([]decimal.Decimal, 0, len(upProduct.SKUs))
		inventory := 0
		for _, sku := range upProduct.SKUs {
			price := CalculateLocalPrice(ParsePrice(sku.PriceAmount), exchangeRate, markupPercent, rounding)
			cost := ConvertCurrency(ParsePrice(sku.PriceAmount), exchangeRate).Round(2)
			localPrices = append(localPrices, price.Round(2))
			costPrices = append(costPrices, cost)
			if sku.IsActive {
				inventory += NormalizeStock(sku.StockQuantity)
			}
		}
		if inventory > 999999 {
			inventory = 999999
		}
		minPrice := decimal.Zero
		minCost := decimal.Zero
		for i, price := range localPrices {
			if i == 0 || price.LessThan(minPrice) {
				minPrice = price
			}
			if i == 0 || costPrices[i].LessThan(minCost) {
				minCost = costPrices[i]
			}
		}
		if minCost.IsZero() {
			minCost = ConvertCurrency(ParsePrice(upProduct.PriceAmount), exchangeRate).Round(2)
		}
		product := &model.Product{
			ClassifyId:          &localClassifyID,
			Name:                &productName,
			Price:               &minPrice,
			CostPrice:           &minCost,
			Description:         &description,
			Details:             &details,
			CoverImage:          &cover,
			Status:              webPtr(0),
			CategoryEnabled:     webPtr(0),
			StockSource:         webPtr(0),
			ShippingType:        webPtr(1),
			CardType:            webPtr(0),
			Inventory:           &inventory,
			MinPurchaseQuantity: webPtr(1),
			WholesaleEnabled:    webPtr(0),
			IsAgentPrice:        webPtr(0),
			UniqueLink:          &slug,
			SortOrder:           webPtr(1000),
			TenantId:            &tenantID,
			CreateTime:          now,
			UpdateTime:          now,
		}
		if err := tx.Table("sys_product").Create(product).Error; err != nil {
			return fmt.Errorf("创建本地商品失败: %w", err)
		}
		mapping := &model.ProductMapping{
			ConnectionId:            connectionID,
			LocalProductId:          product.ProductId,
			UpstreamProductId:       upProduct.ID,
			UpstreamCategoryId:      upProduct.CategoryID,
			UpstreamFulfillmentType: webPtr(normalizeFulfillment(upProduct.FulfillmentType)),
			UpstreamStatus:          webPtr("active"),
			IsActive:                webPtr(1),
			LastSyncedAt:            now,
			TenantId:                &tenantID,
			CreateTime:              now,
			UpdateTime:              now,
			Deleted:                 webPtr(0),
		}
		if err := tx.Table("sys_product_mapping").Create(mapping).Error; err != nil {
			return fmt.Errorf("创建商品映射失败: %w", err)
		}
		for index, sku := range upProduct.SKUs {
			price := localPrices[index]
			cost := costPrices[index]
			localSku, err := createLocalSku(tx, tenantID, product.ProductId, skuDisplayName(sku, index),
				price, cost, cover, sku.IsActive, NormalizeStock(sku.StockQuantity), index)
			if err != nil {
				return err
			}
			skuMapping := &model.SkuMapping{
				ProductMappingId: mapping.Id,
				LocalSkuId:       localSku.SkuId,
				UpstreamSkuId:    sku.ID,
				UpstreamPrice:    webPtr(ParsePrice(sku.PriceAmount).Round(2)),
				UpstreamStock:    webPtr(sku.StockQuantity),
				UpstreamIsActive: webPtr(boolToInt(sku.IsActive)),
				StockSyncedAt:    now,
				TenantId:         &tenantID,
				CreateTime:       now,
				UpdateTime:       now,
				Deleted:          webPtr(0),
			}
			if err := tx.Table("sys_sku_mapping").Create(skuMapping).Error; err != nil {
				return fmt.Errorf("创建SKU映射失败: %w", err)
			}
		}
		created = mapping
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.MappingDetail(created.Id)
}

func normalizeFulfillment(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), "auto") {
		return "auto"
	}
	return "manual"
}

func skuDisplayName(sku UpstreamSKU, index int) string {
	values := make([]string, 0, len(sku.SpecValues))
	for _, raw := range sku.SpecValues {
		if value := strings.TrimSpace(fmt.Sprint(raw)); value != "" && value != "<nil>" {
			values = append(values, value)
		}
	}
	if len(values) > 0 {
		return strings.Join(values, " / ")
	}
	if strings.TrimSpace(sku.SKUCode) != "" {
		return sku.SKUCode
	}
	return fmt.Sprintf("规格 %d", index+1)
}

func ensureUpstreamSpecGroup(tx *gorm.DB, tenantID, productID int) (*model.ProductSpecGroup, error) {
	var group model.ProductSpecGroup
	err := tx.Where("product_id = ? AND name = ? AND deleted = 0", productID, "上游规格").Take(&group).Error
	if err == nil {
		return &group, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	group = model.ProductSpecGroup{
		ProductId:  productID,
		Name:       "上游规格",
		SortOrder:  webPtr(1),
		TenantId:   &tenantID,
		CreateTime: model.Now(),
		UpdateTime: model.Now(),
		Deleted:    webPtr(0),
	}
	if err := tx.Create(&group).Error; err != nil {
		return nil, fmt.Errorf("创建上游规格组失败: %w", err)
	}
	return &group, nil
}

func createLocalSku(tx *gorm.DB, tenantID, productID int, name string, price, cost decimal.Decimal,
	cover string, active bool, stock int, index int) (*model.ProductSku, error) {
	group, err := ensureUpstreamSpecGroup(tx, tenantID, productID)
	if err != nil {
		return nil, err
	}
	value := &model.ProductSpecValue{
		GroupId:    group.GroupId,
		ProductId:  productID,
		Value:      name,
		SortOrder:  webPtr(1000 + index*10),
		TenantId:   &tenantID,
		CreateTime: model.Now(),
		UpdateTime: model.Now(),
		Deleted:    webPtr(0),
	}
	if cover != "" {
		value.Image = &cover
	}
	if err := tx.Create(value).Error; err != nil {
		return nil, fmt.Errorf("创建上游规格值失败: %w", err)
	}
	specJSON, _ := json.Marshal([]model.SkuSpecItem{{
		GroupId: group.GroupId, ValueId: value.ValueId, Name: group.Name, Value: name,
	}})
	status := 1
	if !active {
		status = 0
	}
	specKey := fmt.Sprint(value.ValueId)
	sku := &model.ProductSku{
		ProductId:           productID,
		Name:                &name,
		SpecJson:            webPtr(string(specJSON)),
		SpecKey:             &specKey,
		CoverImage:          &cover,
		Price:               &price,
		CostPrice:           &cost,
		IsAgentPrice:        webPtr(0),
		ManualStock:         &stock,
		SortOrder:           webPtr(1000 + index*10),
		Status:              &status,
		WholesaleEnabled:    webPtr(0),
		CardType:            webPtr(0),
		MinPurchaseQuantity: webPtr(1),
		ShippingType:        webPtr(1),
		CustomInputEnabled:  webPtr(0),
		SalesVolume:         webPtr(0),
		TenantId:            &tenantID,
		CreateTime:          model.Now(),
		UpdateTime:          model.Now(),
		Deleted:             webPtr(0),
	}
	if err := tx.Create(sku).Error; err != nil {
		return nil, fmt.Errorf("创建本地SKU失败: %w", err)
	}
	return sku, nil
}

func (s *Service) findOrCreateClassify(tenantID int, name string) (int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "上游商品"
	}
	var classify model.Classify
	err := s.DB.Where("name = ? AND tenant_id = ?", name, tenantID).Take(&classify).Error
	if err == nil {
		return classify.ClassifyId, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}
	classify = model.Classify{
		Name:       &name,
		Status:     webPtr(1),
		SortOrder:  webPtr(1000),
		TenantId:   &tenantID,
		CreateTime: model.Now(),
		UpdateTime: model.Now(),
	}
	if err := s.DB.Table("sys_classify").Create(&classify).Error; err != nil {
		return 0, fmt.Errorf("创建本地分类失败: %w", err)
	}
	return classify.ClassifyId, nil
}

func (s *Service) pickUniqueLink(requested, upstreamSlug string, connectionID, upstreamProductID int) (string, error) {
	candidates := make([]string, 0, 3)
	if value := strings.ToLower(strings.TrimSpace(requested)); value != "" && slugPattern.MatchString(value) {
		candidates = append(candidates, value)
	}
	if value := strings.ToLower(strings.TrimSpace(upstreamSlug)); value != "" && slugPattern.MatchString(value) {
		candidates = append(candidates, value, fmt.Sprintf("%s-%d", value, upstreamProductID))
	}
	for _, candidate := range candidates {
		if len(candidate) > 100 {
			continue
		}
		var count int64
		if err := s.DB.Table("sys_product").Where("unique_link = ? AND deleted = 0", candidate).
			Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return candidate, nil
		}
	}
	return fmt.Sprintf("upstream-%d-%d-%d", connectionID, upstreamProductID, time.Now().UnixMilli()), nil
}

// MappingDetail loads a mapping with local product/classify and SKU details.
func (s *Service) MappingDetail(id int) (*model.ProductMapping, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	var mapping model.ProductMapping
	err := s.DB.Table("sys_product_mapping m").
		Select(`m.*, p.name AS local_product_name, p.price AS local_product_price,
			p.status AS local_product_status,
			p.classify_id AS local_classify_id, c.name AS local_classify_name,
			conn.name AS connection_name,
			(SELECT COUNT(*) FROM sys_sku_mapping sm WHERE sm.product_mapping_id = m.id AND sm.deleted = 0) AS sku_count`).
		Joins("LEFT JOIN sys_product p ON p.product_id = m.local_product_id").
		Joins("LEFT JOIN sys_classify c ON c.classify_id = p.classify_id").
		Joins("LEFT JOIN sys_site_connection conn ON conn.id = m.connection_id").
		Where("m.id = ? AND m.deleted = 0", id).Take(&mapping).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	skuMappings := make([]model.SkuMapping, 0)
	if err := s.DB.Table("sys_sku_mapping sm").
		Select("sm.*, s.name AS local_category_name, s.name AS local_sku_name, s.price AS local_price").
		Joins("LEFT JOIN sys_product_sku s ON s.sku_id = sm.local_sku_id").
		Where("sm.product_mapping_id = ? AND sm.deleted = 0", id).
		Order("sm.local_sku_id ASC").Find(&skuMappings).Error; err != nil {
		return nil, err
	}
	mapping.SkuMappings = skuMappings
	return &mapping, nil
}

// SyncMapping pulls the latest upstream product data and updates local prices,
// stock and status.
func (s *Service) SyncMapping(ctx context.Context, mappingID int) error {
	if err := s.available(); err != nil {
		return err
	}
	var mapping model.ProductMapping
	if err := s.DB.Where("id = ? AND deleted = 0", mappingID).Take(&mapping).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("映射不存在")
		}
		return err
	}
	conn, err := s.GetConnection(mapping.ConnectionId)
	if err != nil || conn == nil {
		return errors.New("连接不存在")
	}
	client, err := s.OpenClient(conn)
	if err != nil {
		return err
	}
	upProduct, err := client.GetProduct(ctx, mapping.UpstreamProductId)
	if errors.Is(err, ErrUpstreamProductDeleted) {
		return s.markMappingUnavailable(&mapping, "deleted")
	}
	if errors.Is(err, ErrUpstreamProductUnavailable) {
		return s.markMappingUnavailable(&mapping, "inactive")
	}
	if err != nil {
		return err
	}
	if upProduct == nil || !upProduct.IsActive {
		return s.markMappingUnavailable(&mapping, "inactive")
	}
	markups := ParseCategoryMarkups(model.StringValue(conn.CategoryMarkups))
	var parents map[int]int
	if len(markups) > 0 {
		list, err := client.ListCategories(ctx)
		if err != nil || !list.Supported {
			return errors.New("无法获取上游分类树，暂时不能同步价格")
		}
		parents = CategoryParents(list.Categories)
	}
	markupPercent := ResolveCategoryMarkup(model.DecimalValue(conn.PriceMarkupPercent),
		markups, upProduct.CategoryID, parents)
	exchangeRate := model.DecimalValue(conn.ExchangeRate)
	rounding := model.StringValue(conn.PriceRoundingMode)
	now := model.Now()
	autoSync := model.IntValue(conn.AutoSyncPrice) == 1

	err = s.DB.Transaction(func(tx *gorm.DB) error {
		skuMappings := make([]model.SkuMapping, 0)
		if err := tx.Where("product_mapping_id = ? AND deleted = 0", mapping.Id).
			Find(&skuMappings).Error; err != nil {
			return err
		}
		existing := make(map[int]*model.SkuMapping, len(skuMappings))
		for i := range skuMappings {
			existing[skuMappings[i].UpstreamSkuId] = &skuMappings[i]
		}
		seen := map[int]bool{}
		for index, sku := range upProduct.SKUs {
			seen[sku.ID] = true
			localPrice := CalculateLocalPrice(ParsePrice(sku.PriceAmount), exchangeRate, markupPercent, rounding).Round(2)
			localCost := ConvertCurrency(ParsePrice(sku.PriceAmount), exchangeRate).Round(2)
			if row, ok := existing[sku.ID]; ok {
				skuUpdates := map[string]any{
					"manual_stock": NormalizeStock(sku.StockQuantity),
					"status":       boolToInt(sku.IsActive),
					"update_time":  now,
				}
				if autoSync {
					skuUpdates["price"] = localPrice
					skuUpdates["cost_price"] = localCost
				}
				if row.LocalSkuId > 0 {
					if err := tx.Table("sys_product_sku").Where("sku_id = ?", row.LocalSkuId).
						Updates(skuUpdates).Error; err != nil {
						return err
					}
				}
				if err := tx.Table("sys_sku_mapping").Where("id = ?", row.Id).
					Updates(map[string]any{
						"upstream_price":     ParsePrice(sku.PriceAmount).Round(2),
						"upstream_stock":     sku.StockQuantity,
						"upstream_is_active": boolToInt(sku.IsActive),
						"stock_synced_at":    now,
						"update_time":        now,
					}).Error; err != nil {
					return err
				}
				continue
			}
			localSku, err := createLocalSku(tx, model.IntValue(mapping.TenantId), mapping.LocalProductId,
				skuDisplayName(sku, index), localPrice, localCost, "", sku.IsActive,
				NormalizeStock(sku.StockQuantity), index)
			if err != nil {
				return err
			}
			newMapping := &model.SkuMapping{
				ProductMappingId: mapping.Id,
				LocalSkuId:       localSku.SkuId,
				UpstreamSkuId:    sku.ID,
				UpstreamPrice:    webPtr(ParsePrice(sku.PriceAmount).Round(2)),
				UpstreamStock:    webPtr(sku.StockQuantity),
				UpstreamIsActive: webPtr(boolToInt(sku.IsActive)),
				StockSyncedAt:    now,
				TenantId:         mapping.TenantId,
				CreateTime:       now,
				UpdateTime:       now,
				Deleted:          webPtr(0),
			}
			if err := tx.Table("sys_sku_mapping").Create(newMapping).Error; err != nil {
				return err
			}
		}
		for upstreamID, row := range existing {
			if seen[upstreamID] {
				continue
			}
			if row.LocalSkuId > 0 {
				_ = tx.Table("sys_product_sku").Where("sku_id = ?", row.LocalSkuId).
					Updates(map[string]any{"status": 0, "manual_stock": 0, "update_time": now}).Error
			}
			_ = tx.Table("sys_sku_mapping").Where("id = ?", row.Id).
				Updates(map[string]any{
					"upstream_is_active": 0, "upstream_stock": 0, "stock_synced_at": now, "update_time": now,
				}).Error
		}
		if err := refreshProductPriceAndStock(tx, mapping.LocalProductId, autoSync, now); err != nil {
			return err
		}
		return tx.Table("sys_product_mapping").Where("id = ?", mapping.Id).
			Updates(map[string]any{
				"upstream_category_id":      upProduct.CategoryID,
				"upstream_fulfillment_type": normalizeFulfillment(upProduct.FulfillmentType),
				"upstream_status":           "active",
				"last_synced_at":            now,
				"update_time":               now,
			}).Error
	})
	return err
}

func (s *Service) markMappingUnavailable(mapping *model.ProductMapping, status string) error {
	now := model.Now()
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("sys_product_mapping").Where("id = ?", mapping.Id).
			Updates(map[string]any{
				"upstream_status": status, "is_active": 0, "last_synced_at": now, "update_time": now,
			}).Error; err != nil {
			return err
		}
		if err := tx.Table("sys_product").Where("product_id = ?", mapping.LocalProductId).
			Updates(map[string]any{"status": 0, "update_time": now}).Error; err != nil {
			return err
		}
		rows := make([]model.SkuMapping, 0)
		_ = tx.Where("product_mapping_id = ? AND deleted = 0", mapping.Id).Find(&rows).Error
		for _, row := range rows {
			if row.LocalSkuId > 0 {
				_ = tx.Table("sys_product_sku").Where("sku_id = ?", row.LocalSkuId).
					Updates(map[string]any{"status": 0, "manual_stock": 0, "update_time": now}).Error
			}
		}
		return tx.Table("sys_sku_mapping").Where("product_mapping_id = ? AND deleted = 0", mapping.Id).
			Updates(map[string]any{
				"upstream_is_active": 0, "upstream_stock": 0, "stock_synced_at": now, "update_time": now,
			}).Error
	})
}

// ReapplyMarkup recalculates local prices from stored upstream prices.
func (s *Service) ReapplyMarkup(ctx context.Context, connectionID int, fetchCategories bool) (int, error) {
	if err := s.available(); err != nil {
		return 0, err
	}
	conn, err := s.GetConnection(connectionID)
	if err != nil || conn == nil {
		return 0, errors.New("连接不存在")
	}
	markups := ParseCategoryMarkups(model.StringValue(conn.CategoryMarkups))
	var parents map[int]int
	if len(markups) > 0 && fetchCategories {
		client, err := s.OpenClient(conn)
		if err != nil {
			return 0, err
		}
		list, listErr := client.ListCategories(ctx)
		if listErr != nil || !list.Supported {
			return 0, errors.New("无法获取上游分类树，暂时不能重新应用加价")
		}
		parents = CategoryParents(list.Categories)
	}
	mappings := make([]model.ProductMapping, 0)
	if err := s.DB.Where("connection_id = ? AND deleted = 0 AND is_active = 1", connectionID).
		Find(&mappings).Error; err != nil {
		return 0, err
	}
	updated := 0
	for _, mapping := range mappings {
		markupPercent := ResolveCategoryMarkup(model.DecimalValue(conn.PriceMarkupPercent),
			markups, mapping.UpstreamCategoryId, parents)
		rows := make([]model.SkuMapping, 0)
		_ = s.DB.Where("product_mapping_id = ? AND deleted = 0", mapping.Id).Find(&rows).Error
		for _, row := range rows {
			price := CalculateLocalPrice(model.DecimalValue(row.UpstreamPrice),
				model.DecimalValue(conn.ExchangeRate), markupPercent,
				model.StringValue(conn.PriceRoundingMode)).Round(2)
			cost := ConvertCurrency(model.DecimalValue(row.UpstreamPrice),
				model.DecimalValue(conn.ExchangeRate)).Round(2)
			if row.LocalSkuId > 0 {
				_ = s.DB.Table("sys_product_sku").Where("sku_id = ?", row.LocalSkuId).
					Updates(map[string]any{"price": price, "cost_price": cost, "update_time": model.Now()}).Error
			}
		}
		if err := refreshProductPriceAndStock(s.DB, mapping.LocalProductId, true, model.Now()); err == nil {
			updated++
		}
	}
	return updated, nil
}

func refreshProductPriceAndStock(db *gorm.DB, productID int, syncPrice bool, now *model.Timestamp) error {
	rows := make([]model.ProductSku, 0)
	if err := db.Where("product_id = ? AND deleted = 0", productID).Find(&rows).Error; err != nil {
		return err
	}
	minPrice := decimal.Zero
	hasPrice := false
	inventory := 0
	for _, row := range rows {
		if model.IntValue(row.Status) == 1 {
			price := model.DecimalValue(row.Price)
			if !hasPrice || price.LessThan(minPrice) {
				minPrice = price
				hasPrice = true
			}
			stock := model.IntValue(row.ManualStock)
			if stock > 0 {
				inventory += stock
			}
		}
	}
	if inventory > 999999 {
		inventory = 999999
	}
	updates := map[string]any{"inventory": inventory, "update_time": now}
	if syncPrice && !minPrice.IsZero() {
		updates["price"] = minPrice
	}
	return db.Table("sys_product").Where("product_id = ?", productID).Updates(updates).Error
}

func webPtr[T any](value T) *T { return &value }

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func boolToIntValue(value bool) int {
	if value {
		return 0
	}
	return 1
}
