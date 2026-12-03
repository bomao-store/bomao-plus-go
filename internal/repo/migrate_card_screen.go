package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// EnsureCardScreenMenuRemoved deletes the retired 「筛卡管理」 menu entry from
// existing databases. The admin page and API were removed; without this
// cleanup a stale sidebar entry would link to a page that no longer exists.
func EnsureCardScreenMenuRemoved(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if err := db.Exec(`DELETE FROM sys_menu
		WHERE menu_id = 506
		   OR path = '/product/screen-secret-card'
		   OR component = '/product/screen-secret-card'`).Error; err != nil {
		return fmt.Errorf("remove card screen menu: %w", err)
	}
	return nil
}
