package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// EnsureStockLockSchema adds the columns used by the order stock locking
// feature. Existing installations start with stock locking enabled for 15
// minutes; setting sys_store_setting.stock_lock_minutes to 0 disables it.
func EnsureStockLockSchema(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	columns := []struct {
		table      string
		name       string
		definition string
	}{
		{"sys_store_setting", "stock_lock_minutes", "INT NOT NULL DEFAULT '15' COMMENT '未支付订单库存锁定时间（分钟，0为关闭）'"},
		{"sys_product_sku", "locked_stock", "INT NOT NULL DEFAULT '0' COMMENT '已锁定库存数量'"},
		{"sys_orders", "stock_locked", "TINYINT NOT NULL DEFAULT '0' COMMENT '是否锁定库存'"},
		{"sys_orders", "stock_lock_expire_time", "DATETIME NULL COMMENT '库存锁定释放时间'"},
	}
	for _, column := range columns {
		if err := ensureProductSkuColumn(db, column.table, column.name, column.definition); err != nil {
			return fmt.Errorf("ensure stock lock %s.%s: %w", column.table, column.name, err)
		}
	}
	if err := ensureProductSkuIndex(db, "sys_orders", "idx_orders_stock_lock",
		"status,stock_locked,stock_lock_expire_time", false); err != nil {
		return fmt.Errorf("ensure stock lock index: %w", err)
	}
	return nil
}
