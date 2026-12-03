package repo

import (
	"log/slog"

	"gorm.io/gorm"
)

// rebateIntegrityIndexes are idempotent, additive indexes that close the
// duplicate-row holes in the Java schema. If existing data already contains
// duplicates the index is skipped and a warning is logged; the application
// still performs its own idempotency and locking checks.
var rebateIntegrityIndexes = []struct {
	table      string
	name       string
	columns    string
	duplicates string
}{
	{
		table:   "sys_rebate_record",
		name:    "uk_rebate_record_order",
		columns: "order_id",
		duplicates: `SELECT COUNT(*) FROM (
			SELECT order_id FROM sys_rebate_record
			WHERE order_id IS NOT NULL
			GROUP BY order_id HAVING COUNT(*) > 1
		) t`,
	},
	{
		table:   "sys_member_relation",
		name:    "uk_member_relation_child",
		columns: "child_id",
		duplicates: `SELECT COUNT(*) FROM (
			SELECT child_id FROM sys_member_relation
			WHERE child_id IS NOT NULL
			GROUP BY child_id HAVING COUNT(*) > 1
		) t`,
	},
	{
		table:   "sys_member",
		name:    "uk_member_tenant_email",
		columns: "tenant_id, email",
		duplicates: `SELECT COUNT(*) FROM (
			SELECT tenant_id, email FROM sys_member
			WHERE email IS NOT NULL
			GROUP BY tenant_id, email HAVING COUNT(*) > 1
		) t`,
	},
}

// EnsureRebateIntegritySchema adds the unique indexes used by rebate
// idempotency and member-relation consistency. It never removes data.
func EnsureRebateIntegritySchema(db *gorm.DB) error {
	for _, index := range rebateIntegrityIndexes {
		var exists int64
		if err := db.Raw(`SELECT COUNT(*) FROM information_schema.STATISTICS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND INDEX_NAME = ?`,
			index.table, index.name).Scan(&exists).Error; err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		var duplicates int64
		if err := db.Raw(index.duplicates).Scan(&duplicates).Error; err != nil {
			return err
		}
		if duplicates > 0 {
			slog.Warn("skip rebate integrity index because duplicate rows exist",
				"table", index.table, "index", index.name, "duplicates", duplicates)
			continue
		}
		if err := db.Exec("ALTER TABLE " + index.table + " ADD UNIQUE INDEX " + index.name +
			" (" + index.columns + ")").Error; err != nil {
			return err
		}
	}
	return nil
}
