package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// physicalShippingColumns is additive and safe to run repeatedly. The Java
// schema predates physical-goods fulfilment, so the Go service owns this
// small compatibility migration.
var physicalShippingColumns = []struct {
	name       string
	definition string
}{
	{"receiver_name", "VARCHAR(100) NULL"},
	{"receiver_phone", "VARCHAR(30) NULL"},
	{"receiver_address", "VARCHAR(500) NULL"},
	{"shipping_company", "VARCHAR(100) NULL"},
	{"tracking_number", "VARCHAR(100) NULL"},
	{"shipped_time", "DATETIME NULL"},
}

// EnsurePhysicalShippingSchema adds the order columns used by physical-goods
// delivery. It never drops or rewrites existing columns.
func EnsurePhysicalShippingSchema(db *gorm.DB) error {
	for _, column := range physicalShippingColumns {
		var count int64
		if err := db.Raw(`SELECT COUNT(*) FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_orders' AND COLUMN_NAME = ?`,
			column.name).Scan(&count).Error; err != nil {
			return fmt.Errorf("inspect sys_orders.%s: %w", column.name, err)
		}
		if count > 0 {
			continue
		}
		if err := db.Exec("ALTER TABLE sys_orders ADD COLUMN " + column.name + " " + column.definition).Error; err != nil {
			return fmt.Errorf("add sys_orders.%s: %w", column.name, err)
		}
	}
	return nil
}
