-- 下单锁定库存，未支付订单超过配置时间自动释放。
-- 应用启动时 EnsureStockLockSchema 会自动执行同样的增量检查。
ALTER TABLE `sys_store_setting`
  ADD COLUMN `stock_lock_minutes` INT NOT NULL DEFAULT '15' COMMENT '未支付订单库存锁定时间（分钟，0为关闭）' AFTER `enable_card_exchange`;

ALTER TABLE `sys_product_sku`
  ADD COLUMN `locked_stock` INT NOT NULL DEFAULT '0' COMMENT '已锁定库存数量' AFTER `manual_stock`;

ALTER TABLE `sys_orders`
  ADD COLUMN `stock_locked` TINYINT NOT NULL DEFAULT '0' COMMENT '是否锁定库存' AFTER `remind_time`,
  ADD COLUMN `stock_lock_expire_time` DATETIME NULL COMMENT '库存锁定释放时间' AFTER `stock_locked`,
  ADD INDEX `idx_orders_stock_lock` (`status`, `stock_locked`, `stock_lock_expire_time`);
