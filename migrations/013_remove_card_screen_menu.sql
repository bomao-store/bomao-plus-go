-- 彻底移除「筛卡管理」页面及其后台菜单。
-- 应用启动时 EnsureCardScreenMenuRemoved 会自动执行同样的清理，
-- 也可在数据库工具中手动执行本文件。
DELETE FROM `sys_role_menu`
WHERE `menu_id` IN (
  SELECT `menu_id` FROM `sys_menu`
  WHERE `menu_id` = 506
     OR `path` = '/product/screen-secret-card'
     OR `component` = '/product/screen-secret-card'
);

DELETE FROM `sys_menu`
WHERE `menu_id` = 506
   OR `path` = '/product/screen-secret-card'
   OR `component` = '/product/screen-secret-card';
