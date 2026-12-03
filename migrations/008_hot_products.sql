-- 008_hot_products.sql
-- 热门商品按已支付订单数量聚合的覆盖索引。应用启动时 EnsureHotProductSchema 自动执行。
ALTER TABLE `sys_orders`
  ADD INDEX `idx_orders_hot` (`tenant_id`, `status`, `product_id`, `number`);
