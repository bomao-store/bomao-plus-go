-- Global feature switches for the storefront (additive).
-- Default 1 preserves the existing behaviour for all deployed sites.
ALTER TABLE `sys_store_setting`
  ADD COLUMN `enable_reseller` int NOT NULL DEFAULT '1' COMMENT '是否启用分销功能',
  ADD COLUMN `enable_api_integration` int NOT NULL DEFAULT '1' COMMENT '是否启用API对接',
  ADD COLUMN `enable_member` int NOT NULL DEFAULT '1' COMMENT '是否启用会员功能',
  ADD COLUMN `enable_invite_rebate` int NOT NULL DEFAULT '1' COMMENT '是否启用邀请返利';
