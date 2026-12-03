package repo

import (
	"fmt"

	"gorm.io/gorm"
)

// EnsureAISchema adds the DeepSeek API key column used by the admin AI polish
// endpoints. The key is stored in sys_store_setting and never returned by the
// public store-setting endpoint.
func EnsureAISchema(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if err := ensureProductSkuColumn(db, "sys_store_setting", "deepseek_api_key", "VARCHAR(255) NULL"); err != nil {
		return fmt.Errorf("ensure deepseek setting: %w", err)
	}
	return nil
}
