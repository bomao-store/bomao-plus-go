package repo

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// EnsureFileRecordSchema widens sys_file_record.length to BIGINT so uploaded
// videos larger than 2 GiB can be recorded. The column starts as INT in the
// Java schema, whose signed range is about 2 GiB.
func EnsureFileRecordSchema(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	var column struct {
		DataType string `gorm:"column:DATA_TYPE"`
	}
	if err := db.Raw(`SELECT DATA_TYPE FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'sys_file_record' AND COLUMN_NAME = 'length'`).
		Scan(&column).Error; err != nil {
		return fmt.Errorf("inspect sys_file_record.length: %w", err)
	}
	if column.DataType == "" || strings.EqualFold(column.DataType, "bigint") {
		return nil
	}
	if err := db.Exec("ALTER TABLE `sys_file_record` MODIFY COLUMN `length` BIGINT NULL COMMENT '文件大小'").Error; err != nil {
		return fmt.Errorf("widen sys_file_record.length: %w", err)
	}
	return nil
}
