package repo

import (
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/security"
)

//go:embed init.sql
var initSQL embed.FS

const (
	schemaMetaTable             = "sys_schema_meta"
	schemaInitializedKey        = "schema_initialized"
	adminPasswordInitializedKey = "admin_password_initialized"
)

// coreTables is the minimum set that must exist after a successful base
// initialization. Optional/feature tables are not required for startup.
var coreTables = []string{
	"sys_tenant",
	"sys_user",
	"sys_role",
	"sys_menu",
	"sys_store_setting",
	"sys_member",
	"sys_product",
	"sys_orders",
}

// InitializeSchemaIfNeeded creates the base Java schema on a fresh database.
// Existing databases are only marked as initialized; their data is never
// rewritten. The embedded init.sql must be idempotent so a partial failure can
// be retried on the next start.
func InitializeSchemaIfNeeded(store *Store, cfg *config.Config, loc *time.Location) error {
	if store == nil || store.DB == nil {
		return errors.New("initialize schema: database is not configured")
	}
	if cfg == nil {
		return errors.New("initialize schema: config is not available")
	}
	db := store.DB

	if err := ensureSchemaMeta(db); err != nil {
		return fmt.Errorf("create schema meta table: %w", err)
	}

	initialized, err := metaValue(db, schemaInitializedKey)
	if err != nil {
		return fmt.Errorf("read schema marker: %w", err)
	}
	missing, err := missingCoreTables(db)
	if err != nil {
		return fmt.Errorf("inspect base tables: %w", err)
	}

	if initialized == "1" {
		if len(missing) > 0 {
			return fmt.Errorf("database schema is marked initialized but required tables are missing: %s",
				strings.Join(missing, ", "))
		}
		return ensureAdminPassword(db, cfg)
	}

	if len(missing) == 0 {
		// Existing database created before sys_schema_meta was introduced.
		// Never re-run init.sql against it, and never reset its admin password.
		if err := setMeta(db, schemaInitializedKey, "1"); err != nil {
			return fmt.Errorf("mark existing schema initialized: %w", err)
		}
		if err := setMeta(db, adminPasswordInitializedKey, "1"); err != nil {
			return fmt.Errorf("mark existing admin password: %w", err)
		}
		slog.Info("existing database schema detected; automatic initialization skipped")
		return nil
	}

	initBytes, err := initSQL.ReadFile("init.sql")
	if err != nil {
		return fmt.Errorf("read embedded init.sql: %w", err)
	}
	if !hasExecutableSQL(string(initBytes)) {
		return fmt.Errorf("required tables are missing (%s) and internal/repo/init.sql is still the placeholder; replace it with the clean initialization SQL and rebuild the binary",
			strings.Join(missing, ", "))
	}

	slog.Info("initializing database schema", "missing_tables", strings.Join(missing, ","))
	migrationDB, err := OpenMigration(cfg, loc)
	if err != nil {
		return fmt.Errorf("open init connection: %w", err)
	}
	execErr := migrationDB.Exec(string(initBytes)).Error
	if sqlDB, dbErr := migrationDB.DB(); dbErr == nil {
		_ = sqlDB.Close()
	}
	if execErr != nil {
		return fmt.Errorf("execute init.sql: %w", execErr)
	}

	remaining, err := missingCoreTables(db)
	if err != nil {
		return fmt.Errorf("inspect tables after initialization: %w", err)
	}
	if len(remaining) > 0 {
		return fmt.Errorf("init.sql did not create required tables: %s", strings.Join(remaining, ", "))
	}
	if err := setMeta(db, schemaInitializedKey, "1"); err != nil {
		return fmt.Errorf("mark schema initialized: %w", err)
	}
	slog.Info("database schema initialized")
	if strings.TrimSpace(cfg.App.AdminInitPassword) == "" {
		slog.Warn("ADMIN_INIT_PASSWORD is empty; set it before first start or reset the admin password manually")
	}
	return ensureAdminPassword(db, cfg)
}

func ensureSchemaMeta(db *gorm.DB) error {
	return db.Exec(`CREATE TABLE IF NOT EXISTS ` + schemaMetaTable + ` (
		meta_key VARCHAR(100) NOT NULL,
		meta_value TEXT NULL,
		update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (meta_key)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='应用初始化标记'`).Error
}

func metaValue(db *gorm.DB, key string) (string, error) {
	var row struct {
		MetaValue *string `gorm:"column:meta_value"`
	}
	// Raw keeps the advisory-lock connection path (db.Connection) away from
	// GORM's primary-key inference, which is unnecessary for a key/value row.
	err := db.Raw("SELECT meta_value FROM "+schemaMetaTable+" WHERE meta_key = ? LIMIT 1", key).
		Scan(&row).Error
	if err != nil {
		return "", err
	}
	if row.MetaValue == nil {
		return "", nil
	}
	return *row.MetaValue, nil
}

func setMeta(db *gorm.DB, key, value string) error {
	return db.Exec(`INSERT INTO `+schemaMetaTable+` (meta_key, meta_value, update_time)
		VALUES (?, ?, NOW())
		ON DUPLICATE KEY UPDATE meta_value = VALUES(meta_value), update_time = NOW()`,
		key, value).Error
}

func missingCoreTables(db *gorm.DB) ([]string, error) {
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(coreTables)), ",")
	args := make([]any, len(coreTables))
	for i, table := range coreTables {
		args[i] = table
	}
	var existing []string
	err := db.Raw(`SELECT TABLE_NAME FROM information_schema.TABLES
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME IN (`+placeholders+`)`,
		args...).Scan(&existing).Error
	if err != nil {
		return nil, err
	}
	found := make(map[string]struct{}, len(existing))
	for _, name := range existing {
		found[name] = struct{}{}
	}
	missing := make([]string, 0, len(coreTables))
	for _, name := range coreTables {
		if _, ok := found[name]; !ok {
			missing = append(missing, name)
		}
	}
	return missing, nil
}

func ensureAdminPassword(db *gorm.DB, cfg *config.Config) error {
	done, err := metaValue(db, adminPasswordInitializedKey)
	if err != nil {
		return fmt.Errorf("read admin password marker: %w", err)
	}
	if done == "1" {
		return nil
	}
	password := strings.TrimSpace(cfg.App.AdminInitPassword)
	if password == "" {
		return nil
	}
	hash, err := security.EncodePassword(password)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}
	tenant := cfg.App.DefaultTenantID
	result := db.Exec(`UPDATE sys_user SET password = ?, update_time = NOW()
		WHERE username = 'admin' AND tenant_id = ? AND deleted = 0`, hash, tenant)
	if result.Error != nil {
		return fmt.Errorf("update admin password: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		slog.Warn("ADMIN_INIT_PASSWORD was set but no admin user matched",
			"username", "admin", "tenantId", tenant)
		return nil
	}
	if err := setMeta(db, adminPasswordInitializedKey, "1"); err != nil {
		return fmt.Errorf("mark admin password initialized: %w", err)
	}
	slog.Info("admin password initialized from ADMIN_INIT_PASSWORD")
	return nil
}

// hasExecutableSQL reports whether an init file contains anything besides
// comments/whitespace. It is used to detect the placeholder file.
func hasExecutableSQL(sql string) bool {
	return strings.TrimSpace(stripSQLComments(sql)) != ""
}

func stripSQLComments(sql string) string {
	var b strings.Builder
	inLine := false
	inBlock := false
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		if inLine {
			if c == '\n' {
				inLine = false
				b.WriteByte(c)
			}
			continue
		}
		if inBlock {
			if c == '*' && i+1 < len(sql) && sql[i+1] == '/' {
				inBlock = false
				i++
			}
			continue
		}
		switch {
		case c == '-' && i+1 < len(sql) && sql[i+1] == '-':
			inLine = true
			i++
		case c == '#':
			inLine = true
		case c == '/' && i+1 < len(sql) && sql[i+1] == '*':
			inBlock = true
			i++
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
