package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// EnsureHotProductSchema adds the covering index used by the paid-order hot
// product aggregation (tenant + status + product + quantity).
func EnsureHotProductSchema(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if err := ensureProductSkuIndex(db, "sys_orders", "idx_orders_hot", "tenant_id, status, product_id, number", false); err != nil {
		return fmt.Errorf("ensure hot product index: %w", err)
	}
	return nil
}
