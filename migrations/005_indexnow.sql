-- IndexNow 批量收录（Go 启动时由 internal/repo/migrate_indexnow.go 自动执行）。
-- 本文件仅用于手工部署/审阅，重复执行是安全的。

CREATE TABLE IF NOT EXISTS `sys_indexnow_setting` (
  `id` INT NOT NULL AUTO_INCREMENT,
  `enabled` TINYINT NOT NULL DEFAULT 0,
  `schedule_mode` VARCHAR(16) NOT NULL DEFAULT 'daily',
  `daily_time` VARCHAR(5) NOT NULL DEFAULT '03:00',
  `interval_minutes` INT NOT NULL DEFAULT 1440,
  `include_main_site` TINYINT NOT NULL DEFAULT 1,
  `last_run_at` DATETIME NULL,
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='IndexNow 批量收录配置';

INSERT INTO `sys_indexnow_setting` (`id`)
SELECT 1 FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM `sys_indexnow_setting` WHERE `id` = 1);

CREATE TABLE IF NOT EXISTS `sys_indexnow_run` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `trigger_type` VARCHAR(16) NOT NULL,
  `status` VARCHAR(16) NOT NULL,
  `total` INT NOT NULL DEFAULT 0,
  `success` INT NOT NULL DEFAULT 0,
  `failed` INT NOT NULL DEFAULT 0,
  `started_at` DATETIME NULL,
  `finished_at` DATETIME NULL,
  `message` VARCHAR(500) NULL,
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_indexnow_run_create` (`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='IndexNow 批量提交运行记录';

CREATE TABLE IF NOT EXISTS `sys_indexnow_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `run_id` BIGINT NOT NULL,
  `domain` VARCHAR(255) NOT NULL,
  `reseller_id` INT NULL,
  `success` TINYINT NOT NULL DEFAULT 0,
  `submitted` INT NOT NULL DEFAULT 0,
  `message` VARCHAR(500) NULL,
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_indexnow_log_run` (`run_id`),
  KEY `idx_indexnow_log_create` (`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='IndexNow 域名提交明细';

-- 已存在旧表时补充 include_main_site 列
SET @main_column_exists = (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'sys_indexnow_setting'
    AND COLUMN_NAME = 'include_main_site'
);
SET @main_ddl = IF(@main_column_exists = 0,
  'ALTER TABLE `sys_indexnow_setting` ADD COLUMN `include_main_site` TINYINT NOT NULL DEFAULT 1',
  'SELECT 1');
PREPARE main_stmt FROM @main_ddl;
EXECUTE main_stmt;
DEALLOCATE PREPARE main_stmt;

-- 单分销商开关；MySQL 8 不支持 ADD COLUMN IF NOT EXISTS，使用动态 SQL 判重。
SET @column_exists = (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'sys_reseller_profile'
    AND COLUMN_NAME = 'indexnow_enabled'
);
SET @ddl = IF(@column_exists = 0,
  'ALTER TABLE `sys_reseller_profile` ADD COLUMN `indexnow_enabled` TINYINT NOT NULL DEFAULT 1',
  'SELECT 1');
PREPARE stmt FROM @ddl;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 后台菜单：网站管理 → IndexNow 收录
INSERT IGNORE INTO `sys_menu`
  (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`,
   `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`)
VALUES
  (570, 439, 'IndexNow 收录', '/settings/indexnow', '/settings/indexnow', 0, 2, '', 'GlobalOutlined', 0, '', 0, 2, NOW(), NOW()),
  (571, 570, '查询收录设置', '', '', 1, 1, 'settings:indexnow:list', '', 0, '', 0, 2, NOW(), NOW()),
  (572, 570, '修改/执行收录', '', '', 1, 2, 'settings:indexnow:update', '', 0, '', 0, 2, NOW(), NOW());

INSERT INTO `sys_role_menu` (`role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`)
SELECT r.`role_id`, m.`menu_id`, 2, NOW(), NOW()
FROM `sys_role` r
JOIN `sys_menu` m ON m.`menu_id` IN (570, 571, 572)
WHERE r.`role_code` = 'admin' AND r.`deleted` = 0
  AND NOT EXISTS (
    SELECT 1 FROM `sys_role_menu` rm
    WHERE rm.`role_id` = r.`role_id` AND rm.`menu_id` = m.`menu_id`
  );
