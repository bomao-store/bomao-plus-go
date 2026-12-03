-- 006_product_sku.sql
-- 多规格 SKU 数据结构。应用启动时 EnsureProductSkuSchema 会自动执行同等
-- DDL 与数据迁移；本文件用于人工审查和手工部署参考。数据回填（category →
-- SKU、订单/卡密/分销/对接引用）必须由应用迁移完成，不要只执行本文件。

CREATE TABLE IF NOT EXISTS `sys_product_spec_group` (
  `group_id` bigint NOT NULL AUTO_INCREMENT,
  `product_id` int NOT NULL,
  `name` varchar(100) NOT NULL,
  `sort_order` int NOT NULL DEFAULT '1000',
  `tenant_id` int NOT NULL DEFAULT '2',
  `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `deleted` tinyint NOT NULL DEFAULT '0',
  PRIMARY KEY (`group_id`),
  KEY `idx_product_spec_group_product` (`product_id`),
  KEY `idx_product_spec_group_tenant` (`tenant_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品规格组';

CREATE TABLE IF NOT EXISTS `sys_product_spec_value` (
  `value_id` bigint NOT NULL AUTO_INCREMENT,
  `group_id` bigint NOT NULL,
  `product_id` int NOT NULL,
  `value` varchar(100) NOT NULL,
  `image` varchar(500) DEFAULT NULL,
  `sort_order` int NOT NULL DEFAULT '1000',
  `tenant_id` int NOT NULL DEFAULT '2',
  `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `deleted` tinyint NOT NULL DEFAULT '0',
  PRIMARY KEY (`value_id`),
  KEY `idx_product_spec_value_group` (`group_id`),
  KEY `idx_product_spec_value_product` (`product_id`),
  KEY `idx_product_spec_value_tenant` (`tenant_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品规格值';

CREATE TABLE IF NOT EXISTS `sys_product_sku` (
  `sku_id` bigint NOT NULL AUTO_INCREMENT,
  `product_id` int NOT NULL,
  `sku_code` varchar(100) DEFAULT NULL,
  `name` varchar(255) DEFAULT NULL,
  `spec_json` text,
  `spec_key` varchar(255) NOT NULL DEFAULT '',
  `cover_image` varchar(500) DEFAULT NULL,
  `price` decimal(10,2) NOT NULL DEFAULT '0.00',
  `cost_price` decimal(10,2) NOT NULL DEFAULT '0.00',
  `is_agent_price` tinyint NOT NULL DEFAULT '0',
  `agent_price` decimal(10,2) DEFAULT NULL,
  `manual_stock` int NOT NULL DEFAULT '0',
  `sort_order` int NOT NULL DEFAULT '1000',
  `status` tinyint NOT NULL DEFAULT '1',
  `wholesale_enabled` tinyint NOT NULL DEFAULT '0',
  `wholesale_config` text,
  `card_type` tinyint NOT NULL DEFAULT '0',
  `min_purchase_quantity` int NOT NULL DEFAULT '1',
  `max_purchase_quantity` int DEFAULT NULL,
  `shipping_type` tinyint NOT NULL DEFAULT '0',
  `custom_input_enabled` tinyint NOT NULL DEFAULT '0',
  `custom_input` text,
  `usage_instructions` text,
  `sales_volume` int NOT NULL DEFAULT '0',
  `tenant_id` int NOT NULL DEFAULT '2',
  `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `deleted` tinyint NOT NULL DEFAULT '0',
  PRIMARY KEY (`sku_id`),
  UNIQUE KEY `uk_product_sku_spec` (`product_id`,`spec_key`),
  KEY `idx_product_sku_product` (`product_id`),
  KEY `idx_product_sku_tenant` (`tenant_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品SKU';

CREATE TABLE IF NOT EXISTS `sys_sku_migration_map` (
  `legacy_category_id` int NOT NULL,
  `sku_id` bigint NOT NULL,
  `product_id` int NOT NULL,
  `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`legacy_category_id`),
  KEY `idx_sku_migration_sku` (`sku_id`),
  KEY `idx_sku_migration_product` (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='旧分类到SKU迁移映射';

ALTER TABLE `sys_product`
  ADD COLUMN `stock_source` tinyint NOT NULL DEFAULT '0' COMMENT '库存来源:0手动 1卡密池';

ALTER TABLE `sys_orders`
  ADD COLUMN `sku_id` bigint DEFAULT NULL COMMENT 'SKU ID',
  ADD COLUMN `sku_name` varchar(255) DEFAULT NULL COMMENT 'SKU名称快照',
  ADD COLUMN `spec_snapshot` text COMMENT '规格快照JSON',
  ADD KEY `idx_orders_sku` (`sku_id`);

ALTER TABLE `sys_card_secret`
  ADD COLUMN `sku_id` bigint DEFAULT NULL COMMENT 'SKU ID',
  ADD KEY `idx_card_secret_sku` (`sku_id`),
  ADD KEY `idx_card_secret_sku_status` (`tenant_id`,`sku_id`,`is_deleted`,`status`);
-- 删除旧外键；旧 category_id 列保留为历史字段。
ALTER TABLE `sys_card_secret` DROP FOREIGN KEY `sys_card_secret_ibfk_2`;

ALTER TABLE `sys_reseller_product_setting`
  ADD COLUMN `sku_id` bigint NOT NULL DEFAULT '0' COMMENT 'SKU ID,0=商品级',
  DROP INDEX `uk_reseller_product_setting_scope`,
  ADD UNIQUE KEY `uk_reseller_product_setting_sku` (`reseller_id`,`product_id`,`sku_id`);

ALTER TABLE `sys_reseller_order_snapshot`
  ADD COLUMN `sku_id` bigint NOT NULL DEFAULT '0' COMMENT 'SKU ID',
  ADD COLUMN `spec_snapshot` text COMMENT '规格快照JSON';

ALTER TABLE `sys_sku_mapping`
  ADD COLUMN `local_sku_id` bigint DEFAULT NULL COMMENT '本地SKU ID',
  DROP INDEX `uk_sku_mapping_local`,
  ADD UNIQUE KEY `uk_sku_mapping_local_sku` (`product_mapping_id`,`local_sku_id`);

ALTER TABLE `sys_product_agent_price`
  ADD COLUMN `sku_id` bigint DEFAULT NULL COMMENT 'SKU ID';

-- 数据迁移与 `sys_schema_meta.product_sku_v1` 标记由应用启动时执行。
-- 旧表 sys_category / sys_product_category 保留一个版本，不再读写。
