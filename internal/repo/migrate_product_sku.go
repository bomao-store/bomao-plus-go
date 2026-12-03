package repo

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
)

const (
	productSkuMarker       = "product_sku_v1"
	productSkuLock         = "bomaos:product_sku_schema"
	productSkuSpecGroupDDL = `CREATE TABLE IF NOT EXISTS ` + "`sys_product_spec_group`" + ` (
		group_id BIGINT NOT NULL AUTO_INCREMENT,
		product_id INT NOT NULL,
		name VARCHAR(100) NOT NULL,
		sort_order INT NOT NULL DEFAULT 1000,
		tenant_id INT NOT NULL DEFAULT 2,
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		deleted TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (group_id),
		KEY idx_product_spec_group_product (product_id),
		KEY idx_product_spec_group_tenant (tenant_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品规格组'`
	productSkuSpecValueDDL = `CREATE TABLE IF NOT EXISTS ` + "`sys_product_spec_value`" + ` (
		value_id BIGINT NOT NULL AUTO_INCREMENT,
		group_id BIGINT NOT NULL,
		product_id INT NOT NULL,
		value VARCHAR(100) NOT NULL,
		image VARCHAR(500) NULL,
		sort_order INT NOT NULL DEFAULT 1000,
		tenant_id INT NOT NULL DEFAULT 2,
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		deleted TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (value_id),
		KEY idx_product_spec_value_group (group_id),
		KEY idx_product_spec_value_product (product_id),
		KEY idx_product_spec_value_tenant (tenant_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品规格值'`
	productSkuDDL = `CREATE TABLE IF NOT EXISTS ` + "`sys_product_sku`" + ` (
		sku_id BIGINT NOT NULL AUTO_INCREMENT,
		product_id INT NOT NULL,
		sku_code VARCHAR(100) NULL,
		name VARCHAR(255) NULL,
		spec_json TEXT NULL,
		spec_key VARCHAR(255) NOT NULL DEFAULT '',
		cover_image VARCHAR(500) NULL,
		price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		cost_price DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		is_agent_price TINYINT NOT NULL DEFAULT 0,
		agent_price DECIMAL(10,2) NULL,
		manual_stock INT NOT NULL DEFAULT 0,
		sort_order INT NOT NULL DEFAULT 1000,
		status TINYINT NOT NULL DEFAULT 1,
		wholesale_enabled TINYINT NOT NULL DEFAULT 0,
		wholesale_config TEXT NULL,
		card_type TINYINT NOT NULL DEFAULT 0,
		min_purchase_quantity INT NOT NULL DEFAULT 1,
		max_purchase_quantity INT NULL,
		shipping_type TINYINT NOT NULL DEFAULT 0,
		custom_input_enabled TINYINT NOT NULL DEFAULT 0,
		custom_input TEXT NULL,
		usage_instructions TEXT NULL,
		sales_volume INT NOT NULL DEFAULT 0,
		tenant_id INT NOT NULL DEFAULT 2,
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		deleted TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (sku_id),
		UNIQUE KEY uk_product_sku_spec (product_id, spec_key),
		KEY idx_product_sku_product (product_id),
		KEY idx_product_sku_tenant (tenant_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品SKU'`
	productSkuMigrationMapDDL = `CREATE TABLE IF NOT EXISTS ` + "`sys_sku_migration_map`" + ` (
		legacy_category_id INT NOT NULL,
		sku_id BIGINT NOT NULL,
		product_id INT NOT NULL,
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (legacy_category_id),
		KEY idx_sku_migration_sku (sku_id),
		KEY idx_sku_migration_product (product_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='旧分类到SKU迁移映射'`
)

// EnsureProductSkuSchema creates the SKU tables/columns and migrates the old
// sys_category variants to sys_product_sku with a stable category->sku map.
// The legacy category tables are intentionally left in place (read-only) for a
// release so a rollback is possible.
//
// The whole migration is serialized with a MySQL advisory lock because every
// application instance runs additive migrations on startup.
func EnsureProductSkuSchema(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	return db.Connection(func(conn *gorm.DB) error {
		var acquired int
		if err := conn.Raw("SELECT GET_LOCK(?, 120)", productSkuLock).Scan(&acquired).Error; err != nil {
			return fmt.Errorf("acquire product sku migration lock: %w", err)
		}
		if acquired != 1 {
			return fmt.Errorf("acquire product sku migration lock: timed out")
		}
		defer conn.Exec("SELECT RELEASE_LOCK(?)", productSkuLock)
		// db.Connection returns a clone=0 handle whose statement is reused by
		// every chained call. Start a fresh session so ORM calls inside the
		// advisory lock do not share (and corrupt) one statement.
		return ensureProductSkuSchemaLocked(conn.Session(&gorm.Session{NewDB: true}))
	})
}

func ensureProductSkuSchemaLocked(db *gorm.DB) error {
	for _, statement := range []string{
		productSkuSpecGroupDDL,
		productSkuSpecValueDDL,
		productSkuDDL,
		productSkuMigrationMapDDL,
	} {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("create product sku table: %w", err)
		}
	}

	columns := []struct {
		table      string
		name       string
		definition string
	}{
		{"sys_product", "stock_source", "TINYINT NOT NULL DEFAULT 0"},
		{"sys_orders", "sku_id", "BIGINT NULL"},
		{"sys_orders", "sku_name", "VARCHAR(255) NULL"},
		{"sys_orders", "spec_snapshot", "TEXT NULL"},
		{"sys_card_secret", "sku_id", "BIGINT NULL"},
		{"sys_reseller_product_setting", "sku_id", "BIGINT NOT NULL DEFAULT 0"},
		{"sys_reseller_order_snapshot", "sku_id", "BIGINT NOT NULL DEFAULT 0"},
		{"sys_reseller_order_snapshot", "spec_snapshot", "TEXT NULL"},
		{"sys_sku_mapping", "local_sku_id", "BIGINT NULL"},
		{"sys_product_agent_price", "sku_id", "BIGINT NULL"},
	}
	for _, column := range columns {
		if err := ensureProductSkuColumn(db, column.table, column.name, column.definition); err != nil {
			return err
		}
	}

	if err := ensureProductSkuIndex(db, "sys_orders", "idx_orders_sku", "sku_id", false); err != nil {
		return err
	}
	if err := ensureProductSkuIndex(db, "sys_card_secret", "idx_card_secret_sku", "sku_id", false); err != nil {
		return err
	}
	if err := ensureProductSkuIndex(db, "sys_card_secret", "idx_card_secret_sku_status", "tenant_id, sku_id, is_deleted, status", false); err != nil {
		return err
	}

	legacyExists, err := productSkuTableExists(db, "sys_category")
	if err != nil {
		return err
	}
	if legacyExists {
		// Parsing legacy variants also requires the product-category relation.
		if relationExists, relErr := productSkuTableExists(db, "sys_product_category"); relErr != nil {
			return relErr
		} else if !relationExists {
			legacyExists = false
		}
	}

	marked, err := metaValue(db, productSkuMarker)
	if err != nil {
		return fmt.Errorf("read product sku marker: %w", err)
	}
	if marked != "1" {
		if legacyExists {
			if err := migrateLegacyCategoriesToSku(db); err != nil {
				return err
			}
		} else if err := setMeta(db, productSkuMarker, "1"); err != nil {
			return fmt.Errorf("mark product sku initialized: %w", err)
		}
	}

	if err := ensureProductsHaveSku(db); err != nil {
		return err
	}

	// Constraints are applied after the data migration so a failed backfill can
	// be retried without partially-created unique keys.
	if err := dropProductSkuIndex(db, "sys_reseller_product_setting", "uk_reseller_product_setting_scope"); err != nil {
		return err
	}
	if err := ensureProductSkuIndex(db, "sys_reseller_product_setting", "uk_reseller_product_setting_sku", "reseller_id, product_id, sku_id", true); err != nil {
		return err
	}
	if err := dropProductSkuIndex(db, "sys_sku_mapping", "uk_sku_mapping_local"); err != nil {
		return err
	}
	if err := ensureProductSkuIndex(db, "sys_sku_mapping", "uk_sku_mapping_local_sku", "product_mapping_id, local_sku_id", true); err != nil {
		return err
	}

	if err := removeLegacyCategoryMenus(db); err != nil {
		return err
	}
	reportProductSkuMigration(db)
	return nil
}

// removeLegacyCategoryMenus drops the retired product-category button
// permissions. It is scoped to the four known ids and authority prefix so a
// customized menu table is not touched.
func removeLegacyCategoryMenus(db *gorm.DB) error {
	exists, err := productSkuTableExists(db, "sys_menu")
	if err != nil || !exists {
		return err
	}
	if hasRoles, err := productSkuTableExists(db, "sys_role_menu"); err != nil || !hasRoles {
		return err
	}
	if err := db.Exec(`DELETE rm FROM sys_role_menu rm
		JOIN sys_menu m ON m.menu_id = rm.menu_id
		WHERE m.menu_id IN (417, 418, 419, 420) AND m.authority LIKE 'product:category:%'`).Error; err != nil {
		return fmt.Errorf("remove category role menus: %w", err)
	}
	if err := db.Exec(`DELETE FROM sys_menu
		WHERE menu_id IN (417, 418, 419, 420) AND authority LIKE 'product:category:%'`).Error; err != nil {
		return fmt.Errorf("remove category menus: %w", err)
	}
	return nil
}

// ensureProductsHaveSku backfills a default SKU for products that have none.
// It covers products created by an older binary, fresh-install seed rows, and
// databases where the legacy category relation was already missing.
func ensureProductsHaveSku(db *gorm.DB) error {
	var products []model.Product
	if err := db.Model(&model.Product{}).
		Where("NOT EXISTS (SELECT 1 FROM sys_product_sku s WHERE s.product_id = sys_product.product_id)").
		Find(&products).Error; err != nil {
		return fmt.Errorf("load products without sku: %w", err)
	}
	if len(products) == 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		now := model.Now()
		for i := range products {
			tenant := model.IntValue(products[i].TenantId)
			if tenant == 0 {
				tenant = 2
			}
			if _, err := createDefaultSku(tx, &products[i], tenant, now); err != nil {
				return err
			}
		}
		slog.Info("created default SKUs for products without SKU", "products", len(products))
		return nil
	})
}

func migrateLegacyCategoriesToSku(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var products []model.Product
		if err := tx.Model(&model.Product{}).Order("product_id ASC").Find(&products).Error; err != nil {
			return fmt.Errorf("load products: %w", err)
		}
		now := model.Now()
		for i := range products {
			product := &products[i]
			tenant := model.IntValue(product.TenantId)
			if tenant == 0 {
				tenant = 2
			}
			categoryEnabled := product.CategoryEnabled != nil && *product.CategoryEnabled == 1
			categories, err := loadLegacyProductCategories(tx, product.ProductId)
			if err != nil {
				return err
			}

			activeSkus := make([]*model.ProductSku, 0, len(categories)+1)
			if categoryEnabled && len(categories) > 0 {
				if err := createSpecSkuMatrix(tx, product, categories, tenant, now, &activeSkus); err != nil {
					return err
				}
			} else {
				defaultSku, err := createDefaultSku(tx, product, tenant, now)
				if err != nil {
					return err
				}
				activeSkus = append(activeSkus, defaultSku)
				// category_enabled=0 products keep their old category rows hidden.
				// They are disabled SKUs whose only purpose is to keep old orders,
				// card secrets, reseller settings and integration mappings resolvable.
				for j := range categories {
					if err := createHiddenLegacySku(tx, product, &categories[j], tenant, now); err != nil {
						return err
					}
				}
			}

			stockSource, err := resolveStockSource(tx, product, categoryEnabled, activeSkus)
			if err != nil {
				return err
			}
			if err := tx.Table("sys_product").Where("product_id = ?", product.ProductId).
				Update("stock_source", stockSource).Error; err != nil {
				return fmt.Errorf("update stock source product %d: %w", product.ProductId, err)
			}
		}

		if err := backfillProductSkuReferences(tx); err != nil {
			return err
		}
		if err := setMeta(tx, productSkuMarker, "1"); err != nil {
			return fmt.Errorf("mark product sku migrated: %w", err)
		}
		slog.Info("product sku migration completed", "products", len(products))
		return nil
	})
}

func loadLegacyProductCategories(tx *gorm.DB, productId int) ([]model.Category, error) {
	var rows []model.Category
	if err := tx.Model(&model.Category{}).
		Select("sys_category.*").
		Joins("JOIN sys_product_category pc ON pc.category_id = sys_category.category_id").
		Where("pc.product_id = ?", productId).
		Order("sys_category.sort_order ASC, sys_category.category_id ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("load categories for product %d: %w", productId, err)
	}
	seen := map[int]struct{}{}
	deduped := make([]model.Category, 0, len(rows))
	for _, row := range rows {
		if _, ok := seen[row.CategoryId]; ok {
			continue
		}
		seen[row.CategoryId] = struct{}{}
		deduped = append(deduped, row)
	}
	sort.SliceStable(deduped, func(i, j int) bool {
		return deduped[i].CategoryId < deduped[j].CategoryId
	})
	return deduped, nil
}

func createSpecSkuMatrix(tx *gorm.DB, product *model.Product, categories []model.Category, tenant int, now *model.Timestamp, activeSkus *[]*model.ProductSku) error {
	group := &model.ProductSpecGroup{
		ProductId:  product.ProductId,
		Name:       "规格",
		SortOrder:  intPtr(1),
		TenantId:   intPtr(tenant),
		CreateTime: now,
		UpdateTime: now,
		Deleted:    intPtr(0),
	}
	if err := tx.Table("sys_product_spec_group").Create(group).Error; err != nil {
		return fmt.Errorf("create spec group product %d: %w", product.ProductId, err)
	}
	usedNames := map[string]int{}
	for i := range categories {
		category := &categories[i]
		valueName := uniqueSpecValueName(model.StringValue(category.Name), usedNames)
		value := &model.ProductSpecValue{
			GroupId:    group.GroupId,
			ProductId:  product.ProductId,
			Value:      valueName,
			Image:      category.CoverImage,
			SortOrder:  category.SortOrder,
			TenantId:   intPtr(tenant),
			CreateTime: now,
			UpdateTime: now,
			Deleted:    intPtr(0),
		}
		if err := tx.Table("sys_product_spec_value").Create(value).Error; err != nil {
			return fmt.Errorf("create spec value product %d: %w", product.ProductId, err)
		}
		specJSON, _ := json.Marshal([]model.SkuSpecItem{{
			GroupId: group.GroupId,
			ValueId: value.ValueId,
			Name:    group.Name,
			Value:   valueName,
		}})
		status := 1
		if model.IntValue(category.Status) == 1 {
			status = 0
		}
		sku := buildSkuFromCategory(product, category, tenant, now, valueName, string(specJSON), fmt.Sprint(value.ValueId), status)
		if err := tx.Table("sys_product_sku").Create(sku).Error; err != nil {
			return fmt.Errorf("create sku for category %d: %w", category.CategoryId, err)
		}
		if status == 1 {
			*activeSkus = append(*activeSkus, sku)
		}
		if err := createSkuMigrationMap(tx, category.CategoryId, sku.SkuId, product.ProductId, now); err != nil {
			return err
		}
	}
	return nil
}

func createDefaultSku(tx *gorm.DB, product *model.Product, tenant int, now *model.Timestamp) (*model.ProductSku, error) {
	sku := &model.ProductSku{
		ProductId:           product.ProductId,
		Name:                product.Name,
		SpecJson:            strPtr("[]"),
		SpecKey:             strPtr(""),
		CoverImage:          product.CoverImage,
		Price:               product.Price,
		CostPrice:           product.CostPrice,
		IsAgentPrice:        product.IsAgentPrice,
		AgentPrice:          product.AgentPrice,
		ManualStock:         product.Inventory,
		SortOrder:           product.SortOrder,
		Status:              intPtr(1),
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
		TenantId:            intPtr(tenant),
		CreateTime:          now,
		UpdateTime:          now,
		Deleted:             intPtr(0),
	}
	// The unique key includes soft-deleted rows, so revive an existing default
	// SKU instead of inserting a second one with spec_key=''.
	var existing model.ProductSku
	err := tx.Where("product_id = ? AND spec_key = ''", product.ProductId).Take(&existing).Error
	if err == nil {
		sku.SkuId = existing.SkuId
		sku.CreateTime = existing.CreateTime
		if err := tx.Save(sku).Error; err != nil {
			return nil, fmt.Errorf("revive default sku for product %d: %w", product.ProductId, err)
		}
		return sku, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := tx.Table("sys_product_sku").Create(sku).Error; err != nil {
		return nil, fmt.Errorf("create default sku for product %d: %w", product.ProductId, err)
	}
	return sku, nil
}

func createHiddenLegacySku(tx *gorm.DB, product *model.Product, category *model.Category, tenant int, now *model.Timestamp) error {
	sku := buildSkuFromCategory(product, category, tenant, now, uniqueLegacySkuName(category), "[]", fmt.Sprintf("legacy:%d", category.CategoryId), 0)
	if err := tx.Table("sys_product_sku").Create(sku).Error; err != nil {
		return fmt.Errorf("create hidden legacy sku for category %d: %w", category.CategoryId, err)
	}
	return createSkuMigrationMap(tx, category.CategoryId, sku.SkuId, product.ProductId, now)
}

func buildSkuFromCategory(product *model.Product, category *model.Category, tenant int, now *model.Timestamp, name, specJSON, specKey string, status int) *model.ProductSku {
	return &model.ProductSku{
		ProductId:           product.ProductId,
		Name:                strPtr(name),
		SpecJson:            strPtr(specJSON),
		SpecKey:             strPtr(specKey),
		CoverImage:          firstString(category.CoverImage, product.CoverImage),
		Price:               firstDecimal(category.Price, product.Price),
		CostPrice:           firstDecimal(category.CostPrice, product.CostPrice),
		IsAgentPrice:        firstInt(category.IsAgentPrice, product.IsAgentPrice),
		AgentPrice:          firstDecimal(category.AgentPrice, product.AgentPrice),
		ManualStock:         firstInt(category.Inventory, product.Inventory),
		SortOrder:           firstInt(category.SortOrder, product.SortOrder),
		Status:              intPtr(status),
		WholesaleEnabled:    firstInt(category.WholesaleEnabled, product.WholesaleEnabled),
		WholesaleConfig:     firstString(category.WholesaleConfig, product.WholesaleConfig),
		CardType:            firstInt(category.CardType, product.CardType),
		MinPurchaseQuantity: firstInt(category.MinPurchaseQuantity, product.MinPurchaseQuantity),
		MaxPurchaseQuantity: firstInt(category.MaxPurchaseQuantity, product.MaxPurchaseQuantity),
		ShippingType:        firstInt(category.ShippingType, product.ShippingType),
		CustomInputEnabled:  firstInt(category.CustomInputEnabled, product.CustomInputEnabled),
		CustomInput:         firstString(category.CustomInput, product.CustomInput),
		UsageInstructions:   firstString(category.UsageInstructions, product.UsageInstructions),
		SalesVolume:         firstInt(category.SalesVolume, product.SalesVolume),
		TenantId:            intPtr(tenant),
		CreateTime:          now,
		UpdateTime:          now,
		Deleted:             intPtr(0),
	}
}

func createSkuMigrationMap(tx *gorm.DB, legacyCategoryId, skuId, productId int, now *model.Timestamp) error {
	if err := tx.Table("sys_sku_migration_map").Create(&model.SkuMigrationMap{
		LegacyCategoryId: legacyCategoryId,
		SkuId:            skuId,
		ProductId:        productId,
		CreateTime:       now,
	}).Error; err != nil {
		return fmt.Errorf("map category %d to sku %d: %w", legacyCategoryId, skuId, err)
	}
	return nil
}

// resolveStockSource implements the product-level stock source choice:
// 1 (card pool) only when the product ships virtual goods and every enabled SKU
// is virtual and has at least one card secret. A mixed product is reported and
// falls back to manual stock to avoid showing a bogus card-pool balance.
func resolveStockSource(tx *gorm.DB, product *model.Product, categoryEnabled bool, activeSkus []*model.ProductSku) (int, error) {
	if model.IntValue(product.ShippingType) != 0 || len(activeSkus) == 0 {
		return 0, nil
	}
	for _, sku := range activeSkus {
		if model.IntValue(sku.ShippingType) != 0 {
			slog.Warn("product has mixed shipping types; defaulting to manual stock",
				"productId", product.ProductId)
			return 0, nil
		}
	}
	var cardCount int64
	var err error
	if categoryEnabled {
		err = tx.Raw(`SELECT COUNT(*) FROM sys_card_secret cs
			JOIN sys_sku_migration_map m ON m.legacy_category_id = cs.category_id
			JOIN sys_product_sku s ON s.sku_id = m.sku_id
			WHERE cs.product_id = ? AND cs.is_deleted = 0 AND s.status = 1`, product.ProductId).Scan(&cardCount).Error
	} else {
		err = tx.Raw(`SELECT COUNT(*) FROM sys_card_secret
			WHERE product_id = ? AND is_deleted = 0 AND (category_id IS NULL OR category_id = 0)`,
			product.ProductId).Scan(&cardCount).Error
	}
	if err != nil {
		return 0, fmt.Errorf("count card secrets product %d: %w", product.ProductId, err)
	}
	if cardCount > 0 {
		return 1, nil
	}
	return 0, nil
}

func backfillProductSkuReferences(tx *gorm.DB) error {
	// Orders with a legacy category.
	if err := tx.Exec(`UPDATE sys_orders o
		JOIN sys_sku_migration_map m ON m.legacy_category_id = o.category_id
		JOIN sys_product_sku s ON s.sku_id = m.sku_id
		SET o.sku_id = m.sku_id,
		    o.spec_snapshot = s.spec_json,
		    o.sku_name = s.name
		WHERE o.category_id IS NOT NULL AND o.category_id > 0 AND o.sku_id IS NULL`).Error; err != nil {
		return fmt.Errorf("backfill order sku: %w", err)
	}
	// Orders without a category on a single-SKU product map to its default SKU.
	if err := tx.Exec(`UPDATE sys_orders o
		JOIN sys_product_sku s ON s.product_id = o.product_id AND s.spec_key = '' AND s.deleted = 0
		SET o.sku_id = s.sku_id, o.spec_snapshot = s.spec_json, o.sku_name = s.name
		WHERE (o.category_id IS NULL OR o.category_id = 0) AND o.sku_id IS NULL`).Error; err != nil {
		return fmt.Errorf("backfill default-sku order: %w", err)
	}
	// Card secrets with a legacy category.
	if err := tx.Exec(`UPDATE sys_card_secret cs
		JOIN sys_sku_migration_map m ON m.legacy_category_id = cs.category_id
		SET cs.sku_id = m.sku_id
		WHERE cs.category_id IS NOT NULL AND cs.category_id > 0 AND cs.sku_id IS NULL`).Error; err != nil {
		return fmt.Errorf("backfill card secret sku: %w", err)
	}
	// Card secrets without a category on a single-SKU product.
	if err := tx.Exec(`UPDATE sys_card_secret cs
		JOIN sys_product_sku s ON s.product_id = cs.product_id AND s.spec_key = '' AND s.deleted = 0
		SET cs.sku_id = s.sku_id
		WHERE (cs.category_id IS NULL OR cs.category_id = 0) AND cs.sku_id IS NULL`).Error; err != nil {
		return fmt.Errorf("backfill default-sku card secret: %w", err)
	}
	// Reseller settings: category-level settings map to the SKU. Rows whose
	// legacy category cannot be resolved are quarantined with a negative sku_id
	// so they never collapse into (and silently overwrite) the product-level
	// setting at sku_id=0.
	if err := tx.Exec(`UPDATE sys_reseller_product_setting rs
		JOIN sys_sku_migration_map m ON m.legacy_category_id = rs.category_id
		SET rs.sku_id = m.sku_id
		WHERE rs.category_id > 0 AND rs.sku_id = 0`).Error; err != nil {
		return fmt.Errorf("backfill reseller settings: %w", err)
	}
	if err := tx.Exec(`UPDATE sys_reseller_product_setting
		SET sku_id = -category_id
		WHERE category_id > 0 AND sku_id = 0`).Error; err != nil {
		return fmt.Errorf("quarantine unmapped reseller settings: %w", err)
	}
	// Reseller order snapshots.
	if err := tx.Exec(`UPDATE sys_reseller_order_snapshot rs
		JOIN sys_sku_migration_map m ON m.legacy_category_id = rs.category_id
		JOIN sys_product_sku s ON s.sku_id = m.sku_id
		SET rs.sku_id = m.sku_id, rs.spec_snapshot = s.spec_json
		WHERE rs.category_id > 0 AND rs.sku_id = 0`).Error; err != nil {
		return fmt.Errorf("backfill reseller snapshots: %w", err)
	}
	// Integration SKU mappings.
	if err := tx.Exec(`UPDATE sys_sku_mapping sm
		JOIN sys_sku_migration_map m ON m.legacy_category_id = sm.local_category_id
		SET sm.local_sku_id = m.sku_id
		WHERE sm.local_sku_id IS NULL`).Error; err != nil {
		return fmt.Errorf("backfill integration sku mapping: %w", err)
	}
	// Product agent prices.
	if err := tx.Exec(`UPDATE sys_product_agent_price p
		JOIN sys_sku_migration_map m ON m.legacy_category_id = p.category_id
		SET p.sku_id = m.sku_id
		WHERE p.category_id IS NOT NULL AND p.sku_id IS NULL`).Error; err != nil {
		return fmt.Errorf("backfill product agent price: %w", err)
	}

	if err := backfillUnmappedOrderSpecs(tx); err != nil {
		return err
	}
	if err := backfillUnmappedResellerSnapshotSpecs(tx); err != nil {
		return err
	}
	return nil
}

func backfillUnmappedOrderSpecs(tx *gorm.DB) error {
	// Unmapped legacy category: keep a readable spec snapshot while the old
	// category table still exists.
	var orphanOrders []struct {
		OrderId      string  `gorm:"column:order_id"`
		CategoryId   int     `gorm:"column:category_id"`
		CategoryName *string `gorm:"column:category_name"`
	}
	if err := tx.Raw(`SELECT o.order_id, o.category_id, c.name AS category_name
		FROM sys_orders o LEFT JOIN sys_category c ON c.category_id = o.category_id
		WHERE o.category_id IS NOT NULL AND o.category_id > 0 AND o.sku_id IS NULL`).Scan(&orphanOrders).Error; err != nil {
		return fmt.Errorf("load unmapped orders: %w", err)
	}
	for _, row := range orphanOrders {
		name := fmt.Sprintf("旧分类 #%d", row.CategoryId)
		if row.CategoryName != nil && strings.TrimSpace(*row.CategoryName) != "" {
			name = *row.CategoryName
		}
		specJSON, _ := json.Marshal([]map[string]string{{"name": "旧分类", "value": name}})
		if err := tx.Exec(`UPDATE sys_orders SET spec_snapshot = ?, sku_name = ? WHERE order_id = ?`,
			string(specJSON), name, row.OrderId).Error; err != nil {
			return fmt.Errorf("fallback order spec %s: %w", row.OrderId, err)
		}
	}

	// A multi-SKU product has no default SKU, so orders created before SKUs
	// existed have no exact variant. Record a neutral snapshot instead of
	// guessing a variant (which would corrupt stock attribution).
	var noVariantOrders []struct {
		OrderId     string  `gorm:"column:order_id"`
		ProductName *string `gorm:"column:product_name"`
	}
	if err := tx.Raw(`SELECT o.order_id, p.name AS product_name
		FROM sys_orders o LEFT JOIN sys_product p ON p.product_id = o.product_id
		WHERE (o.category_id IS NULL OR o.category_id = 0) AND o.sku_id IS NULL`).Scan(&noVariantOrders).Error; err != nil {
		return fmt.Errorf("load no-variant orders: %w", err)
	}
	for _, row := range noVariantOrders {
		name := "默认规格"
		if row.ProductName != nil && strings.TrimSpace(*row.ProductName) != "" {
			name = *row.ProductName
		}
		specJSON, _ := json.Marshal([]map[string]string{{"name": "规格", "value": "默认"}})
		if err := tx.Exec(`UPDATE sys_orders SET sku_name = ?, spec_snapshot = ? WHERE order_id = ?`,
			name, string(specJSON), row.OrderId).Error; err != nil {
			return fmt.Errorf("fallback no-variant order %s: %w", row.OrderId, err)
		}
	}
	return nil
}

func backfillUnmappedResellerSnapshotSpecs(tx *gorm.DB) error {
	var orphanSnapshots []struct {
		Id           int     `gorm:"column:id"`
		CategoryId   int     `gorm:"column:category_id"`
		CategoryName *string `gorm:"column:category_name"`
	}
	if err := tx.Raw(`SELECT rs.id, rs.category_id, c.name AS category_name
		FROM sys_reseller_order_snapshot rs
		LEFT JOIN sys_category c ON c.category_id = rs.category_id
		WHERE rs.category_id > 0 AND rs.sku_id = 0`).Scan(&orphanSnapshots).Error; err != nil {
		return fmt.Errorf("load unmapped reseller snapshots: %w", err)
	}
	for _, row := range orphanSnapshots {
		name := fmt.Sprintf("旧分类 #%d", row.CategoryId)
		if row.CategoryName != nil && strings.TrimSpace(*row.CategoryName) != "" {
			name = *row.CategoryName
		}
		specJSON, _ := json.Marshal([]map[string]string{{"name": "旧分类", "value": name}})
		if err := tx.Exec(`UPDATE sys_reseller_order_snapshot SET spec_snapshot = ? WHERE id = ?`,
			string(specJSON), row.Id).Error; err != nil {
			return fmt.Errorf("fallback reseller snapshot %d: %w", row.Id, err)
		}
	}
	return nil
}

func reportProductSkuMigration(db *gorm.DB) {
	var unmappedOrders, unmappedSecrets, unmappedSettings, unmappedMappings int64
	_ = db.Raw(`SELECT COUNT(*) FROM sys_orders WHERE category_id IS NOT NULL AND category_id > 0 AND sku_id IS NULL`).Scan(&unmappedOrders).Error
	_ = db.Raw(`SELECT COUNT(*) FROM sys_card_secret WHERE category_id IS NOT NULL AND category_id > 0 AND sku_id IS NULL`).Scan(&unmappedSecrets).Error
	_ = db.Raw(`SELECT COUNT(*) FROM sys_reseller_product_setting WHERE sku_id < 0`).Scan(&unmappedSettings).Error
	_ = db.Raw(`SELECT COUNT(*) FROM sys_sku_mapping WHERE local_category_id > 0 AND local_sku_id IS NULL`).Scan(&unmappedMappings).Error
	if unmappedOrders+unmappedSecrets+unmappedSettings+unmappedMappings > 0 {
		slog.Warn("product sku migration has unmapped legacy rows",
			"orders", unmappedOrders, "cardSecrets", unmappedSecrets,
			"resellerSettings", unmappedSettings, "skuMappings", unmappedMappings)
	}
}

func ensureProductSkuColumn(db *gorm.DB, table, column, definition string) error {
	var count int64
	if err := db.Raw(`SELECT COUNT(*) FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`,
		table, column).Scan(&count).Error; err != nil {
		return fmt.Errorf("inspect %s.%s: %w", table, column, err)
	}
	if count > 0 {
		return nil
	}
	if err := db.Exec("ALTER TABLE `" + table + "` ADD COLUMN `" + column + "` " + definition).Error; err != nil {
		return fmt.Errorf("add %s.%s: %w", table, column, err)
	}
	return nil
}

func productSkuTableExists(db *gorm.DB, table string) (bool, error) {
	var count int64
	if err := db.Raw(`SELECT COUNT(*) FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?`, table).Scan(&count).Error; err != nil {
		return false, fmt.Errorf("inspect table %s: %w", table, err)
	}
	return count > 0, nil
}

func ensureProductSkuIndex(db *gorm.DB, table, index, columns string, unique bool) error {
	var count int64
	if err := db.Raw(`SELECT COUNT(*) FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND INDEX_NAME = ?`,
		table, index).Scan(&count).Error; err != nil {
		return fmt.Errorf("inspect index %s.%s: %w", table, index, err)
	}
	if count > 0 {
		return nil
	}
	kind := ""
	if unique {
		kind = "UNIQUE "
	}
	columnList := make([]string, 0)
	for _, column := range strings.Split(columns, ",") {
		columnList = append(columnList, "`"+strings.TrimSpace(column)+"`")
	}
	if err := db.Exec("ALTER TABLE `" + table + "` ADD " + kind + "INDEX `" + index + "` (" + strings.Join(columnList, ", ") + ")").Error; err != nil {
		return fmt.Errorf("add index %s.%s: %w", table, index, err)
	}
	return nil
}

func dropProductSkuIndex(db *gorm.DB, table, index string) error {
	var count int64
	if err := db.Raw(`SELECT COUNT(*) FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND INDEX_NAME = ?`,
		table, index).Scan(&count).Error; err != nil {
		return fmt.Errorf("inspect index %s.%s: %w", table, index, err)
	}
	if count == 0 {
		return nil
	}
	if err := db.Exec("ALTER TABLE `" + table + "` DROP INDEX `" + index + "`").Error; err != nil {
		return fmt.Errorf("drop index %s.%s: %w", table, index, err)
	}
	return nil
}

func uniqueSpecValueName(name string, used map[string]int) string {
	base := strings.TrimSpace(name)
	if base == "" {
		base = "默认"
	}
	used[base]++
	if used[base] == 1 {
		return base
	}
	return fmt.Sprintf("%s #%d", base, used[base])
}

func uniqueLegacySkuName(category *model.Category) string {
	name := strings.TrimSpace(model.StringValue(category.Name))
	if name == "" {
		return fmt.Sprintf("旧分类 #%d", category.CategoryId)
	}
	return name
}

func intPtr(value int) *int { return &value }

func strPtr(value string) *string { return &value }

func firstString(values ...*string) *string {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func firstInt(values ...*int) *int {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func firstDecimal(values ...*model.Decimal) *model.Decimal {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}
