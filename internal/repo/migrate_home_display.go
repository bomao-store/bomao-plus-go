package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// EnsureHomeDisplaySchema adds the storefront homepage display settings.
// Existing rows keep customer reviews visible and the image carousel mode.
func EnsureHomeDisplaySchema(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	columns := []struct {
		name       string
		definition string
	}{
		{"show_home_reviews", "INT NOT NULL DEFAULT '1' COMMENT '是否显示首页客户评价'"},
		{"home_carousel_mode", "INT NOT NULL DEFAULT '0' COMMENT '首页轮播模式：0图片轮播，1文本公告'"},
	}
	for _, column := range columns {
		if err := ensureProductSkuColumn(db, "sys_store_setting", column.name, column.definition); err != nil {
			return fmt.Errorf("ensure home display %s: %w", column.name, err)
		}
	}
	return nil
}
