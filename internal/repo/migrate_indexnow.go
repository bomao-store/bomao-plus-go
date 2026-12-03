package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// indexNowSchemaStatements are additive and safe to run repeatedly. IndexNow is
// a Go-owned extension to the Java schema, so its tables and admin menu are
// created at startup just like the reseller/integration schemas. Manual SQL
// lives in migrations/005_indexnow.sql.
var indexNowSchemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS sys_indexnow_setting (
		id INT NOT NULL AUTO_INCREMENT,
		enabled TINYINT NOT NULL DEFAULT 0,
		schedule_mode VARCHAR(16) NOT NULL DEFAULT 'daily',
		daily_time VARCHAR(5) NOT NULL DEFAULT '03:00',
		interval_minutes INT NOT NULL DEFAULT 1440,
		include_main_site TINYINT NOT NULL DEFAULT 1,
		last_run_at DATETIME NULL,
		update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='IndexNow 批量收录配置'`,

	`CREATE TABLE IF NOT EXISTS sys_indexnow_run (
		id BIGINT NOT NULL AUTO_INCREMENT,
		trigger_type VARCHAR(16) NOT NULL,
		status VARCHAR(16) NOT NULL,
		total INT NOT NULL DEFAULT 0,
		success INT NOT NULL DEFAULT 0,
		failed INT NOT NULL DEFAULT 0,
		started_at DATETIME NULL,
		finished_at DATETIME NULL,
		message VARCHAR(500) NULL,
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (id),
		KEY idx_indexnow_run_create (create_time)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='IndexNow 批量提交运行记录'`,

	`CREATE TABLE IF NOT EXISTS sys_indexnow_log (
		id BIGINT NOT NULL AUTO_INCREMENT,
		run_id BIGINT NOT NULL,
		domain VARCHAR(255) NOT NULL,
		reseller_id INT NULL,
		success TINYINT NOT NULL DEFAULT 0,
		submitted INT NOT NULL DEFAULT 0,
		message VARCHAR(500) NULL,
		create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (id),
		KEY idx_indexnow_log_run (run_id),
		KEY idx_indexnow_log_create (create_time)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='IndexNow 域名提交明细'`,
}

type indexNowMenuSeed struct {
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

var indexNowMenus = []indexNowMenuSeed{
	{570, 439, "IndexNow 收录", "/settings/indexnow", "/settings/indexnow", 0, 2, "", "GlobalOutlined"},
	{571, 570, "查询收录设置", "", "", 1, 1, "settings:indexnow:list", ""},
	{572, 570, "修改/执行收录", "", "", 1, 2, "settings:indexnow:update", ""},
}

// EnsureIndexNowSchema creates the batch-submission tables, adds the per-reseller
// switch column and seeds the admin menu. It never drops or rewrites data.
func EnsureIndexNowSchema(db *gorm.DB) error {
	for _, statement := range indexNowSchemaStatements {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("create indexnow table: %w", err)
		}
	}

	var settingColumnCount int64
	if err := db.Raw(`SELECT COUNT(*) FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_indexnow_setting'
		AND COLUMN_NAME = 'include_main_site'`).Scan(&settingColumnCount).Error; err != nil {
		return fmt.Errorf("inspect sys_indexnow_setting.include_main_site: %w", err)
	}
	if settingColumnCount == 0 {
		if err := db.Exec("ALTER TABLE sys_indexnow_setting ADD COLUMN include_main_site TINYINT NOT NULL DEFAULT 1").Error; err != nil {
			return fmt.Errorf("add sys_indexnow_setting.include_main_site: %w", err)
		}
	}

	if err := db.Exec(`INSERT INTO sys_indexnow_setting (id)
		SELECT 1 FROM DUAL
		WHERE NOT EXISTS (SELECT 1 FROM sys_indexnow_setting WHERE id = 1)`).Error; err != nil {
		return fmt.Errorf("seed indexnow setting: %w", err)
	}

	var columnCount int64
	if err := db.Raw(`SELECT COUNT(*) FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_reseller_profile'
		AND COLUMN_NAME = 'indexnow_enabled'`).Scan(&columnCount).Error; err != nil {
		return fmt.Errorf("inspect sys_reseller_profile.indexnow_enabled: %w", err)
	}
	if columnCount == 0 {
		if err := db.Exec("ALTER TABLE sys_reseller_profile ADD COLUMN indexnow_enabled TINYINT NOT NULL DEFAULT 1").Error; err != nil {
			return fmt.Errorf("add sys_reseller_profile.indexnow_enabled: %w", err)
		}
	}

	var parentCount int64
	if err := db.Raw("SELECT COUNT(*) FROM sys_menu WHERE menu_id = 439 AND deleted = 0").
		Scan(&parentCount).Error; err != nil {
		return fmt.Errorf("inspect indexnow menu parent: %w", err)
	}
	if parentCount == 0 {
		return fmt.Errorf("indexnow menu parent 439 (网站管理) is missing")
	}

	for _, menu := range indexNowMenus {
		// Never grant the admin role an unrelated menu if the fixed IDs have
		// already been taken by an operator-created menu.
		var existing, match int64
		if err := db.Raw("SELECT COUNT(*) FROM sys_menu WHERE menu_id = ?", menu.id).
			Scan(&existing).Error; err != nil {
			return fmt.Errorf("inspect indexnow menu %d: %w", menu.id, err)
		}
		if existing > 0 {
			if err := db.Raw(`SELECT COUNT(*) FROM sys_menu
				WHERE menu_id = ? AND title = ? AND COALESCE(path, '') = ? AND COALESCE(authority, '') = ?`,
				menu.id, menu.title, menu.path, menu.authority).Scan(&match).Error; err != nil {
				return fmt.Errorf("verify indexnow menu %d: %w", menu.id, err)
			}
			if match == 0 {
				return fmt.Errorf("indexnow menu id %d is already used by another menu; change the seeded IDs", menu.id)
			}
		}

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
			return fmt.Errorf("seed indexnow menu %d: %w", menu.id, err)
		}

		var roleID int
		if err := db.Raw(`SELECT role_id FROM sys_role
			WHERE role_code = 'admin' AND deleted = 0 ORDER BY role_id LIMIT 1`).
			Scan(&roleID).Error; err != nil {
			return fmt.Errorf("load admin role for indexnow menu %d: %w", menu.id, err)
		}
		if roleID == 0 {
			continue
		}
		if err := db.Exec(`INSERT INTO sys_role_menu (role_id, menu_id, tenant_id, create_time, update_time)
			SELECT ?, ?, 2, NOW(), NOW() FROM DUAL
			WHERE NOT EXISTS (SELECT 1 FROM sys_role_menu WHERE role_id = ? AND menu_id = ?)`,
			roleID, menu.id, roleID, menu.id).Error; err != nil {
			return fmt.Errorf("seed indexnow role menu %d: %w", menu.id, err)
		}
	}

	return nil
}
