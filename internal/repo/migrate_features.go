package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// EnsureFeatureSchema adds the global feature switches to sys_store_setting.
// Existing rows default to 1 so upgrading never turns an active feature off.
func EnsureFeatureSchema(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	columns := []struct {
		name       string
		definition string
	}{
		{"enable_reseller", "INT NOT NULL DEFAULT '1' COMMENT '是否启用分销功能'"},
		{"enable_api_integration", "INT NOT NULL DEFAULT '1' COMMENT '是否启用API对接'"},
		{"enable_member", "INT NOT NULL DEFAULT '1' COMMENT '是否启用会员功能'"},
		{"enable_invite_rebate", "INT NOT NULL DEFAULT '1' COMMENT '是否启用邀请返利'"},
		{"enable_card_exchange", "INT NOT NULL DEFAULT '1' COMMENT '是否启用卡密兑换'"},
	}
	for _, column := range columns {
		if err := ensureProductSkuColumn(db, "sys_store_setting", column.name, column.definition); err != nil {
			return fmt.Errorf("ensure store setting %s: %w", column.name, err)
		}
	}
	return nil
}
