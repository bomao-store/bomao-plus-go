-- 007_ai.sql
-- DeepSeek AI 润色配置。应用启动时 EnsureAISchema 会自动执行。
ALTER TABLE `sys_store_setting`
  ADD COLUMN `deepseek_api_key` varchar(255) DEFAULT NULL COMMENT 'DeepSeek API Key';
