package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// integrationSchemaStatements create the upstream/downstream integration
// tables. They are additive and safe to run repeatedly.
var integrationSchemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS ` + "`sys_site_connection`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`name`" + ` VARCHAR(100) NOT NULL,
		` + "`base_url`" + ` VARCHAR(500) NOT NULL,
		` + "`api_key`" + ` VARCHAR(64) NOT NULL,
		` + "`api_secret`" + ` VARCHAR(512) NOT NULL,
		` + "`protocol`" + ` VARCHAR(20) NOT NULL DEFAULT 'dujiao-next',
		` + "`callback_url`" + ` VARCHAR(500) NULL,
		` + "`status`" + ` VARCHAR(20) NOT NULL DEFAULT 'pending',
		` + "`last_ping_at`" + ` DATETIME NULL,
		` + "`last_ping_ok`" + ` TINYINT NOT NULL DEFAULT 0,
		` + "`retry_max`" + ` INT NOT NULL DEFAULT 5,
		` + "`retry_intervals`" + ` VARCHAR(200) NOT NULL DEFAULT '[30,60,300]',
		` + "`exchange_rate`" + ` DECIMAL(16,6) NOT NULL DEFAULT 1.000000,
		` + "`price_markup_percent`" + ` DECIMAL(10,4) NOT NULL DEFAULT 0.0000,
		` + "`price_rounding_mode`" + ` VARCHAR(20) NOT NULL DEFAULT 'none',
		` + "`category_markups`" + ` TEXT NULL,
		` + "`auto_sync_price`" + ` TINYINT NOT NULL DEFAULT 0,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_site_connection_api_key`" + ` (` + "`api_key`" + `),
		KEY ` + "`idx_site_connection_status`" + ` (` + "`status`" + `),
		KEY ` + "`idx_site_connection_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='上游站点连接'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_product_mapping`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`connection_id`" + ` INT NOT NULL,
		` + "`local_product_id`" + ` INT NOT NULL,
		` + "`upstream_product_id`" + ` INT NOT NULL,
		` + "`upstream_category_id`" + ` INT NOT NULL DEFAULT 0,
		` + "`upstream_fulfillment_type`" + ` VARCHAR(20) NOT NULL DEFAULT 'manual',
		` + "`upstream_status`" + ` VARCHAR(16) NOT NULL DEFAULT 'active',
		` + "`is_active`" + ` TINYINT NOT NULL DEFAULT 1,
		` + "`last_synced_at`" + ` DATETIME NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_product_mapping_local_product`" + ` (` + "`local_product_id`" + `),
		UNIQUE KEY ` + "`uk_product_mapping_upstream`" + ` (` + "`connection_id`" + `, ` + "`upstream_product_id`" + `),
		KEY ` + "`idx_product_mapping_status`" + ` (` + "`upstream_status`" + `),
		KEY ` + "`idx_product_mapping_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品映射'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_sku_mapping`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`product_mapping_id`" + ` INT NOT NULL,
		` + "`local_category_id`" + ` INT NOT NULL,
		` + "`upstream_sku_id`" + ` INT NOT NULL,
		` + "`upstream_price`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`upstream_stock`" + ` INT NOT NULL DEFAULT 0,
		` + "`upstream_is_active`" + ` TINYINT NOT NULL DEFAULT 1,
		` + "`stock_synced_at`" + ` DATETIME NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_sku_mapping_upstream`" + ` (` + "`product_mapping_id`" + `, ` + "`upstream_sku_id`" + `),
		UNIQUE KEY ` + "`uk_sku_mapping_local`" + ` (` + "`product_mapping_id`" + `, ` + "`local_category_id`" + `),
		KEY ` + "`idx_sku_mapping_local_category`" + ` (` + "`local_category_id`" + `),
		KEY ` + "`idx_sku_mapping_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='SKU映射（本地商品规格）'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_procurement_order`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`connection_id`" + ` INT NOT NULL,
		` + "`local_order_id`" + ` VARCHAR(64) NOT NULL,
		` + "`local_order_no`" + ` VARCHAR(64) NOT NULL DEFAULT '',
		` + "`upstream_order_id`" + ` BIGINT NULL,
		` + "`upstream_order_no`" + ` VARCHAR(64) NULL,
		` + "`status`" + ` VARCHAR(24) NOT NULL DEFAULT 'pending',
		` + "`upstream_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`upstream_currency`" + ` VARCHAR(10) NOT NULL DEFAULT '',
		` + "`local_sell_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`currency`" + ` VARCHAR(10) NOT NULL DEFAULT 'CNY',
		` + "`error_message`" + ` TEXT NULL,
		` + "`retry_count`" + ` INT NOT NULL DEFAULT 0,
		` + "`next_retry_at`" + ` DATETIME NULL,
		` + "`upstream_payload`" + ` TEXT NULL,
		` + "`trace_id`" + ` VARCHAR(64) NOT NULL DEFAULT '',
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_procurement_local_order`" + ` (` + "`local_order_id`" + `),
		KEY ` + "`idx_procurement_status`" + ` (` + "`status`" + `),
		KEY ` + "`idx_procurement_next_retry`" + ` (` + "`next_retry_at`" + `),
		KEY ` + "`idx_procurement_connection`" + ` (` + "`connection_id`" + `),
		KEY ` + "`idx_procurement_local_order_no`" + ` (` + "`local_order_no`" + `),
		KEY ` + "`idx_procurement_upstream_order_no`" + ` (` + "`upstream_order_no`" + `),
		KEY ` + "`idx_procurement_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='采购单'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_reconciliation_job`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`connection_id`" + ` INT NOT NULL,
		` + "`type`" + ` VARCHAR(20) NOT NULL,
		` + "`status`" + ` VARCHAR(20) NOT NULL DEFAULT 'pending',
		` + "`time_range_start`" + ` DATETIME NOT NULL,
		` + "`time_range_end`" + ` DATETIME NOT NULL,
		` + "`total_count`" + ` INT NOT NULL DEFAULT 0,
		` + "`matched_count`" + ` INT NOT NULL DEFAULT 0,
		` + "`mismatched_count`" + ` INT NOT NULL DEFAULT 0,
		` + "`result_json`" + ` TEXT NULL,
		` + "`started_at`" + ` DATETIME NULL,
		` + "`finished_at`" + ` DATETIME NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		KEY ` + "`idx_reconciliation_job_connection`" + ` (` + "`connection_id`" + `),
		KEY ` + "`idx_reconciliation_job_status`" + ` (` + "`status`" + `),
		KEY ` + "`idx_reconciliation_job_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='对账任务'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_reconciliation_item`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`job_id`" + ` INT NOT NULL,
		` + "`procurement_order_id`" + ` INT NOT NULL DEFAULT 0,
		` + "`local_order_no`" + ` VARCHAR(64) NOT NULL DEFAULT '',
		` + "`upstream_order_no`" + ` VARCHAR(64) NOT NULL DEFAULT '',
		` + "`local_status`" + ` VARCHAR(24) NOT NULL DEFAULT '',
		` + "`upstream_status`" + ` VARCHAR(24) NOT NULL DEFAULT '',
		` + "`local_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`upstream_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`mismatch_type`" + ` VARCHAR(40) NULL,
		` + "`resolved`" + ` TINYINT NOT NULL DEFAULT 0,
		` + "`resolved_by`" + ` INT NULL,
		` + "`resolved_at`" + ` DATETIME NULL,
		` + "`remark`" + ` TEXT NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		KEY ` + "`idx_reconciliation_item_job`" + ` (` + "`job_id`" + `),
		KEY ` + "`idx_reconciliation_item_procurement`" + ` (` + "`procurement_order_id`" + `),
		KEY ` + "`idx_reconciliation_item_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='对账差异项'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_api_credential`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`member_id`" + ` INT NOT NULL,
		` + "`api_key`" + ` VARCHAR(64) NOT NULL,
		` + "`api_secret`" + ` VARCHAR(512) NOT NULL,
		` + "`status`" + ` VARCHAR(20) NOT NULL DEFAULT 'pending_review',
		` + "`reject_reason`" + ` VARCHAR(500) NULL,
		` + "`approved_at`" + ` DATETIME NULL,
		` + "`is_active`" + ` TINYINT NOT NULL DEFAULT 0,
		` + "`last_used_at`" + ` DATETIME NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_api_credential_member`" + ` (` + "`member_id`" + `),
		UNIQUE KEY ` + "`uk_api_credential_key`" + ` (` + "`api_key`" + `),
		KEY ` + "`idx_api_credential_status`" + ` (` + "`status`" + `),
		KEY ` + "`idx_api_credential_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='下游API凭证'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_downstream_order_ref`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`credential_id`" + ` INT NOT NULL,
		` + "`order_id`" + ` VARCHAR(64) NOT NULL,
		` + "`downstream_order_no`" + ` VARCHAR(100) NOT NULL DEFAULT '',
		` + "`callback_url`" + ` VARCHAR(500) NULL,
		` + "`trace_id`" + ` VARCHAR(64) NOT NULL DEFAULT '',
		` + "`callback_status`" + ` VARCHAR(20) NOT NULL DEFAULT 'pending',
		` + "`callback_attempts`" + ` INT NOT NULL DEFAULT 0,
		` + "`next_retry_at`" + ` DATETIME NULL,
		` + "`last_error`" + ` TEXT NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_downstream_ref_credential_no`" + ` (` + "`credential_id`" + `, ` + "`downstream_order_no`" + `),
		KEY ` + "`idx_downstream_ref_order`" + ` (` + "`order_id`" + `),
		KEY ` + "`idx_downstream_ref_callback`" + ` (` + "`callback_status`" + `, ` + "`next_retry_at`" + `),
		KEY ` + "`idx_downstream_ref_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='下游API订单引用'`,
}

type integrationMenuSeed struct {
	id        int
	parentID  int
	title     string
	path      string
	component string
	menuType  int
	sort      int
	authority string
	icon      string
}

var integrationMenus = []integrationMenuSeed{
	{550, 0, "对接管理", "/integration", "", 0, 93, "", "LinkOutlined"},
	{551, 550, "连接管理", "/integration/connection", "/integration/connection", 0, 1, "", "LinkOutlined"},
	{552, 550, "商品映射", "/integration/mapping", "/integration/mapping", 0, 2, "", "AppstoreOutlined"},
	{553, 550, "采购单管理", "/integration/procurement", "/integration/procurement", 0, 3, "", "ShoppingOutlined"},
	{554, 550, "对账中心", "/integration/reconciliation", "/integration/reconciliation", 0, 4, "", "PieChartOutlined"},
	{555, 550, "API 凭证", "/integration/api-credential", "/integration/api-credential", 0, 5, "", "LockOutlined"},
	{556, 551, "查询连接", "", "", 1, 1, "integration:connection:list", ""},
	{557, 551, "修改连接", "", "", 1, 2, "integration:connection:update", ""},
	{558, 552, "查询商品映射", "", "", 1, 1, "integration:mapping:list", ""},
	{559, 552, "修改商品映射", "", "", 1, 2, "integration:mapping:update", ""},
	{560, 553, "查询采购单", "", "", 1, 1, "integration:procurement:list", ""},
	{561, 553, "处理采购单", "", "", 1, 2, "integration:procurement:update", ""},
	{562, 554, "查询对账", "", "", 1, 1, "integration:reconciliation:list", ""},
	{563, 554, "处理对账", "", "", 1, 2, "integration:reconciliation:update", ""},
	{564, 555, "查询API凭证", "", "", 1, 1, "integration:credential:list", ""},
	{565, 555, "审核API凭证", "", "", 1, 2, "integration:credential:update", ""},
}

// EnsureIntegrationSchema creates the integration tables and seeds its admin
// menus. It never drops or rewrites existing data.
func EnsureIntegrationSchema(db *gorm.DB) error {
	for _, statement := range integrationSchemaStatements {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("create integration table: %w", err)
		}
	}
	for _, menu := range integrationMenus {
		var component any
		if menu.component != "" {
			component = menu.component
		}
		if err := db.Exec(`INSERT IGNORE INTO sys_menu
			(menu_id, parent_id, title, path, component, menu_type, sort_number,
			 authority, icon, hide, meta, deleted, tenant_id, create_time, update_time)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, '', 0, 2, NOW(), NOW())`,
			menu.id, menu.parentID, menu.title, menu.path, component, menu.menuType,
			menu.sort, menu.authority, menu.icon).Error; err != nil {
			return fmt.Errorf("seed integration menu %d: %w", menu.id, err)
		}
		var roleID int
		if err := db.Raw(`SELECT role_id FROM sys_role
			WHERE role_code = 'admin' AND deleted = 0 ORDER BY role_id LIMIT 1`).
			Scan(&roleID).Error; err != nil {
			return fmt.Errorf("load admin role for integration menu %d: %w", menu.id, err)
		}
		if roleID == 0 {
			continue
		}
		if err := db.Exec(`INSERT INTO sys_role_menu (role_id, menu_id, tenant_id, create_time, update_time)
			SELECT ?, ?, 2, NOW(), NOW() FROM DUAL
			WHERE NOT EXISTS (SELECT 1 FROM sys_role_menu WHERE role_id = ? AND menu_id = ?)`,
			roleID, menu.id, roleID, menu.id).Error; err != nil {
			return fmt.Errorf("seed integration role menu %d: %w", menu.id, err)
		}
	}
	return nil
}
