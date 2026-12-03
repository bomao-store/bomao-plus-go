-- 卡密兑换全局开关（增量）。
-- 默认 1，升级后保持现有行为。
ALTER TABLE `sys_store_setting`
  ADD COLUMN `enable_card_exchange` int NOT NULL DEFAULT '1' COMMENT '是否启用卡密兑换';
