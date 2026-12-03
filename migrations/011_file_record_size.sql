-- 允许记录大于 2GB 的视频文件（增量）。
-- 应用启动时 EnsureFileRecordSchema 会自动执行同样的检查。
ALTER TABLE `sys_file_record`
  MODIFY COLUMN `length` BIGINT NULL COMMENT '文件大小';
