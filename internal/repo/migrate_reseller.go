package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// resellerSchemaStatements are additive and safe to run repeatedly. The
// reseller feature is a Go-owned extension to the Java schema, so its tables
// and admin menus are created at startup just like the physical-shipping
// columns. Manual SQL lives in migrations/003_reseller.sql.
var resellerSchemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS ` + "`sys_reseller_profile`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`member_id`" + ` INT NOT NULL,
		` + "`status`" + ` VARCHAR(32) NOT NULL DEFAULT 'pending_review',
		` + "`apply_reason`" + ` TEXT NULL,
		` + "`reject_reason`" + ` TEXT NULL,
		` + "`default_markup_percent`" + ` DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		` + "`max_markup_percent`" + ` DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		` + "`settlement_status`" + ` VARCHAR(32) NOT NULL DEFAULT 'normal',
		` + "`reviewed_by`" + ` INT NULL,
		` + "`reviewed_at`" + ` DATETIME NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_reseller_profile_member`" + ` (` + "`member_id`" + `),
		KEY ` + "`idx_reseller_profile_status`" + ` (` + "`status`" + `),
		KEY ` + "`idx_reseller_profile_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分销商资料'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_reseller_domain`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`reseller_id`" + ` INT NOT NULL,
		` + "`domain`" + ` VARCHAR(255) NOT NULL,
		` + "`type`" + ` VARCHAR(24) NOT NULL DEFAULT 'custom',
		` + "`verification_token`" + ` VARCHAR(128) NULL,
		` + "`verification_status`" + ` VARCHAR(24) NOT NULL DEFAULT 'pending',
		` + "`status`" + ` VARCHAR(24) NOT NULL DEFAULT 'pending_review',
		` + "`is_primary`" + ` TINYINT NOT NULL DEFAULT 0,
		` + "`verified_at`" + ` DATETIME NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_reseller_domain_host`" + ` (` + "`domain`" + `),
		KEY ` + "`idx_reseller_domain_reseller`" + ` (` + "`reseller_id`" + `),
		KEY ` + "`idx_reseller_domain_status`" + ` (` + "`status`" + `),
		KEY ` + "`idx_reseller_domain_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分销商域名'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_reseller_site_config`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`reseller_id`" + ` INT NOT NULL,
		` + "`site_name`" + ` VARCHAR(120) NULL,
		` + "`logo`" + ` VARCHAR(500) NULL,
		` + "`favicon`" + ` VARCHAR(500) NULL,
		` + "`announcement_enabled`" + ` TINYINT NOT NULL DEFAULT 0,
		` + "`announcement_title`" + ` VARCHAR(200) NULL,
		` + "`announcement_content`" + ` TEXT NULL,
		` + "`urgent_message`" + ` VARCHAR(500) NULL,
		` + "`seo_keywords`" + ` VARCHAR(500) NULL,
		` + "`seo_description`" + ` VARCHAR(1000) NULL,
		` + "`introduction`" + ` TEXT NULL,
		` + "`support_config`" + ` TEXT NULL,
		` + "`work_time_config`" + ` TEXT NULL,
		` + "`footer_links`" + ` TEXT NULL,
		` + "`nav_config`" + ` TEXT NULL,
		` + "`theme_color`" + ` VARCHAR(32) NULL,
		` + "`store_service_config`" + ` TEXT NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_reseller_site_config_reseller`" + ` (` + "`reseller_id`" + `),
		KEY ` + "`idx_reseller_site_config_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分销站点配置'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_reseller_product_setting`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`reseller_id`" + ` INT NOT NULL,
		` + "`product_id`" + ` INT NOT NULL,
		` + "`category_id`" + ` INT NOT NULL DEFAULT 0,
		` + "`is_listed`" + ` TINYINT NOT NULL DEFAULT 1,
		` + "`pricing_mode`" + ` VARCHAR(32) NOT NULL DEFAULT 'inherit',
		` + "`markup_percent`" + ` DECIMAL(10,2) NOT NULL DEFAULT 0.00,
		` + "`fixed_markup_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`fixed_price_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`sort_order`" + ` INT NOT NULL DEFAULT 0,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_reseller_product_setting_scope`" + ` (` + "`reseller_id`" + `, ` + "`product_id`" + `, ` + "`category_id`" + `),
		KEY ` + "`idx_reseller_product_setting_product`" + ` (` + "`product_id`" + `),
		KEY ` + "`idx_reseller_product_setting_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分销商品配置'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_reseller_order_snapshot`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`order_id`" + ` VARCHAR(64) NOT NULL,
		` + "`reseller_id`" + ` INT NOT NULL,
		` + "`domain`" + ` VARCHAR(255) NOT NULL DEFAULT '',
		` + "`member_id`" + ` INT NOT NULL,
		` + "`buyer_member_id`" + ` INT NOT NULL DEFAULT 0,
		` + "`product_id`" + ` INT NOT NULL DEFAULT 0,
		` + "`category_id`" + ` INT NOT NULL DEFAULT 0,
		` + "`quantity`" + ` INT NOT NULL DEFAULT 1,
		` + "`base_unit_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`reseller_unit_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`base_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`reseller_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`profit_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`profit_eligible`" + ` TINYINT NOT NULL DEFAULT 1,
		` + "`profit_block_reason`" + ` VARCHAR(64) NULL,
		` + "`pricing_mode`" + ` VARCHAR(32) NULL,
		` + "`rule_source`" + ` VARCHAR(32) NULL,
		` + "`setting_id`" + ` INT NULL,
		` + "`pricing_snapshot`" + ` TEXT NULL,
		` + "`risk_snapshot`" + ` TEXT NULL,
		` + "`refund_deducted`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_reseller_order_snapshot_order`" + ` (` + "`order_id`" + `),
		KEY ` + "`idx_reseller_order_snapshot_reseller`" + ` (` + "`reseller_id`" + `),
		KEY ` + "`idx_reseller_order_snapshot_buyer`" + ` (` + "`buyer_member_id`" + `),
		KEY ` + "`idx_reseller_order_snapshot_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分销订单快照'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_reseller_ledger_entry`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`reseller_id`" + ` INT NOT NULL,
		` + "`order_id`" + ` VARCHAR(64) NULL,
		` + "`type`" + ` VARCHAR(32) NOT NULL,
		` + "`amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`status`" + ` VARCHAR(32) NOT NULL,
		` + "`idempotency_key`" + ` VARCHAR(160) NOT NULL,
		` + "`available_at`" + ` DATETIME NULL,
		` + "`withdraw_request_id`" + ` INT NULL,
		` + "`remark`" + ` TEXT NULL,
		` + "`metadata`" + ` TEXT NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_reseller_ledger_idempotency`" + ` (` + "`idempotency_key`" + `),
		KEY ` + "`idx_reseller_ledger_reseller`" + ` (` + "`reseller_id`" + `),
		KEY ` + "`idx_reseller_ledger_status`" + ` (` + "`status`" + `),
		KEY ` + "`idx_reseller_ledger_withdraw`" + ` (` + "`withdraw_request_id`" + `),
		KEY ` + "`idx_reseller_ledger_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分销资金流水'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_reseller_balance_account`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`reseller_id`" + ` INT NOT NULL,
		` + "`status`" + ` VARCHAR(32) NOT NULL DEFAULT 'normal',
		` + "`available_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`locked_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`negative_amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`last_ledger_entry_id`" + ` INT NOT NULL DEFAULT 0,
		` + "`risk_note`" + ` TEXT NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		UNIQUE KEY ` + "`uk_reseller_balance_reseller`" + ` (` + "`reseller_id`" + `),
		KEY ` + "`idx_reseller_balance_status`" + ` (` + "`status`" + `),
		KEY ` + "`idx_reseller_balance_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分销余额账户'`,

	`CREATE TABLE IF NOT EXISTS ` + "`sys_reseller_withdraw_request`" + ` (
		` + "`id`" + ` INT NOT NULL AUTO_INCREMENT,
		` + "`reseller_id`" + ` INT NOT NULL,
		` + "`amount`" + ` DECIMAL(20,2) NOT NULL DEFAULT 0.00,
		` + "`channel`" + ` VARCHAR(64) NOT NULL,
		` + "`account`" + ` VARCHAR(255) NOT NULL,
		` + "`status`" + ` VARCHAR(32) NOT NULL DEFAULT 'pending',
		` + "`reject_reason`" + ` TEXT NULL,
		` + "`processed_by`" + ` INT NULL,
		` + "`processed_at`" + ` DATETIME NULL,
		` + "`tenant_id`" + ` INT NOT NULL DEFAULT 2,
		` + "`create_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`update_time`" + ` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		` + "`deleted`" + ` TINYINT NOT NULL DEFAULT 0,
		PRIMARY KEY (` + "`id`" + `),
		KEY ` + "`idx_reseller_withdraw_reseller`" + ` (` + "`reseller_id`" + `),
		KEY ` + "`idx_reseller_withdraw_status`" + ` (` + "`status`" + `),
		KEY ` + "`idx_reseller_withdraw_tenant`" + ` (` + "`tenant_id`" + `)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分销提现申请'`,
}

type resellerMenuSeed struct {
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

var resellerMenus = []resellerMenuSeed{
	{520, 0, "分销管理", "/reseller", "", 0, 10, "", "ApartmentOutlined"},
	{521, 520, "分销概览", "/reseller/dashboard", "/reseller/dashboard", 0, 1, "", "ProfileOutlined"},
	{522, 520, "分销商审核", "/reseller/profile", "/reseller/profile", 0, 2, "", "IdcardOutlined"},
	{523, 520, "分销域名", "/reseller/domain", "/reseller/domain", 0, 3, "", "ApartmentOutlined"},
	{524, 520, "分销站点配置", "/reseller/site-config", "/reseller/site-config", 0, 4, "", "SettingOutlined"},
	{525, 520, "分销商品配置", "/reseller/product-setting", "/reseller/product-setting", 0, 5, "", "ProfileOutlined"},
	{526, 520, "分销流水", "/reseller/ledger", "/reseller/ledger", 0, 6, "", "ProfileOutlined"},
	{527, 520, "分销余额", "/reseller/balance", "/reseller/balance", 0, 7, "", "ProfileOutlined"},
	{528, 520, "分销提现", "/reseller/withdraw", "/reseller/withdraw", 0, 8, "", "ProfileOutlined"},
	{529, 521, "查询分销概览", "", "", 1, 1, "reseller:overview:list", ""},
	{530, 522, "查询分销商", "", "", 1, 1, "reseller:profile:list", ""},
	{531, 522, "审核分销商", "", "", 1, 2, "reseller:profile:update", ""},
	{532, 523, "查询分销域名", "", "", 1, 1, "reseller:domain:list", ""},
	{533, 523, "审核分销域名", "", "", 1, 2, "reseller:domain:update", ""},
	{534, 524, "查询分销站点", "", "", 1, 1, "reseller:siteConfig:list", ""},
	{535, 524, "修改分销站点", "", "", 1, 2, "reseller:siteConfig:update", ""},
	{536, 525, "查询分销商品配置", "", "", 1, 1, "reseller:productSetting:list", ""},
	{537, 525, "修改分销商品配置", "", "", 1, 2, "reseller:productSetting:update", ""},
	{538, 526, "查询分销流水", "", "", 1, 1, "reseller:ledger:list", ""},
	{539, 527, "查询分销余额", "", "", 1, 1, "reseller:balance:list", ""},
	{540, 528, "查询分销提现", "", "", 1, 1, "reseller:withdraw:list", ""},
	{541, 528, "审核分销提现", "", "", 1, 2, "reseller:withdraw:update", ""},
}

// EnsureResellerSchema creates the reseller tables and seeds the admin menus.
// It never drops or rewrites existing data.
func EnsureResellerSchema(db *gorm.DB) error {
	for _, statement := range resellerSchemaStatements {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("create reseller table: %w", err)
		}
	}
	for _, menu := range resellerMenus {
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
			return fmt.Errorf("seed reseller menu %d: %w", menu.id, err)
		}
		var roleID int
		if err := db.Raw(`SELECT role_id FROM sys_role
			WHERE role_code = 'admin' AND deleted = 0 ORDER BY role_id LIMIT 1`).
			Scan(&roleID).Error; err != nil {
			return fmt.Errorf("load admin role for reseller menu %d: %w", menu.id, err)
		}
		if roleID == 0 {
			continue
		}
		if err := db.Exec(`INSERT INTO sys_role_menu (role_id, menu_id, tenant_id, create_time, update_time)
			SELECT ?, ?, 2, NOW(), NOW() FROM DUAL
			WHERE NOT EXISTS (SELECT 1 FROM sys_role_menu WHERE role_id = ? AND menu_id = ?)`,
			roleID, menu.id, roleID, menu.id).Error; err != nil {
			return fmt.Errorf("seed reseller role menu %d: %w", menu.id, err)
		}
	}
	return nil
}
