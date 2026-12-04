-- 首页展示设置：客户评价开关、轮播图模式。
-- 应用启动时 EnsureHomeDisplaySchema 会自动执行同样的增量检查。
ALTER TABLE `sys_store_setting`
  ADD COLUMN `show_home_reviews` INT NOT NULL DEFAULT '1' COMMENT '是否显示首页客户评价' AFTER `placard`,
  ADD COLUMN `home_carousel_mode` INT NOT NULL DEFAULT '0' COMMENT '首页轮播模式：0图片轮播，1文本公告' AFTER `show_home_reviews`;
