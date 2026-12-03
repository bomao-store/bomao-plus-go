-- ============================================================================
-- 干净初始化 SQL（由 bomao-server.sql 生成）
-- 包含：36 张基础表结构 + 必要种子（租户、组织、admin、角色、菜单、字典、余额支付、商店设置）
-- 不包含：商品、订单、会员、文章、卡密、支付密钥、日志、分销/对接/IndexNow 业务数据
-- 默认管理员：admin / Admin@123456
-- 首次启动请用 ADMIN_INIT_PASSWORD 覆盖默认密码；生产环境必须修改
-- 可重复执行：CREATE TABLE IF NOT EXISTS / INSERT IGNORE
-- 不要包含 CREATE DATABASE / USE / DROP TABLE
-- ============================================================================

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `sys_agent_orders` (
  `agent_order_id` bigint NOT NULL COMMENT '自增id',
  `total_amount` decimal(18,2) NOT NULL COMMENT '交易金额',
  `serial_number` varchar(255) DEFAULT NULL COMMENT '交易流水号',
  `status` int NOT NULL COMMENT '订单状态',
  `transaction_type` int NOT NULL COMMENT '交易类型(1、新订单, 2、续费订单)',
  `agent_id` int NOT NULL COMMENT '代理套餐ID',
  `member_id` int NOT NULL COMMENT '会员ID',
  `payment_type` varchar(32) NOT NULL COMMENT '支付方式',
  `payment_time` datetime DEFAULT NULL COMMENT '支付时间',
  `start_time` datetime DEFAULT NULL COMMENT '开通时间',
  `end_time` datetime DEFAULT NULL COMMENT '到期时间',
  `remark` varchar(255) DEFAULT NULL COMMENT '备注',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '订单创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`agent_order_id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  KEY `member_id` (`member_id`) USING BTREE,
  CONSTRAINT `sys_agent_orders_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_agent_orders_ibfk_2` FOREIGN KEY (`member_id`) REFERENCES `sys_member` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='代理订单';
CREATE TABLE IF NOT EXISTS `sys_agent_package` (
  `agent_id` int NOT NULL AUTO_INCREMENT COMMENT '代理套餐ID',
  `package_name` varchar(255) NOT NULL COMMENT '套餐名称',
  `description` text NOT NULL COMMENT '描述',
  `price` decimal(10,2) NOT NULL COMMENT '价格',
  `cost_price` decimal(10,2) NOT NULL COMMENT '原价',
  `commission_rate` decimal(5,2) DEFAULT NULL COMMENT '佣金比率',
  `privileges` text NOT NULL COMMENT '特权描述',
  `billing_cycle_days` int NOT NULL COMMENT '开通时间',
  `status` int NOT NULL COMMENT '状态',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`agent_id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_agent_package_ibfk_2` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='代理套餐表';
CREATE TABLE IF NOT EXISTS `sys_article` (
  `id` int NOT NULL AUTO_INCREMENT,
  `category_id` int NOT NULL COMMENT '类别ID',
  `is_pinned` int DEFAULT '0' COMMENT '文章置顶',
  `title` varchar(255) NOT NULL COMMENT '文章标题',
  `summary` longtext COMMENT '摘要',
  `content` longtext NOT NULL COMMENT '文章内容',
  `likes` int DEFAULT NULL COMMENT '点赞数',
  `see_number` int DEFAULT NULL COMMENT '查看数量',
  `cover` varchar(255) NOT NULL COMMENT '文章图片',
  `status` int NOT NULL COMMENT '文章状态',
  `is_video` int DEFAULT NULL COMMENT '是否开启视频播放',
  `video_cover` varchar(255) DEFAULT NULL COMMENT '视频封面',
  `video_url` varchar(255) DEFAULT NULL COMMENT '视频链接',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` datetime NOT NULL COMMENT '创建时间',
  `update_time` datetime NOT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_article_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='文章';
CREATE TABLE IF NOT EXISTS `sys_article_category` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `name` varchar(255) NOT NULL COMMENT '类别标题',
  `summary` varchar(255) DEFAULT NULL COMMENT '简介',
  `cover` varchar(255) DEFAULT NULL COMMENT '封面',
  `alias` varchar(32) NOT NULL COMMENT '别名',
  `status` int NOT NULL COMMENT '类别状态',
  `sort_number` int DEFAULT NULL COMMENT '排序',
  `see_number` int NOT NULL DEFAULT '0' COMMENT '访问数量',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '添加时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_article_category_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='类别';
CREATE TABLE IF NOT EXISTS `sys_card_secret` (
  `card_secret_id` int NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `product_id` int NOT NULL COMMENT '商品ID',
  `category_id` int DEFAULT NULL COMMENT '旧类别ID（历史字段）',
  `sku_id` bigint DEFAULT NULL COMMENT 'SKU ID',
  `card_secret` text NOT NULL COMMENT '卡密内容',
  `total_count` int NOT NULL DEFAULT '1' COMMENT '重复性卡密的总数',
  `sold_count` int NOT NULL DEFAULT '0' COMMENT '已售出数量',
  `status` int NOT NULL DEFAULT '0' COMMENT '分类状态',
  `sort_order` int NOT NULL DEFAULT '1000' COMMENT '分类排序',
  `is_deleted` int NOT NULL DEFAULT '0' COMMENT '标记为删除',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`card_secret_id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  KEY `product_id` (`product_id`) USING BTREE,
  KEY `category_id` (`category_id`),
  KEY `idx_card_secret_sku_status` (`tenant_id`,`sku_id`,`is_deleted`,`status`),
  CONSTRAINT `sys_card_secret_ibfk_1` FOREIGN KEY (`product_id`) REFERENCES `sys_product` (`product_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_card_secret_ibfk_3` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='卡密表';
CREATE TABLE IF NOT EXISTS `sys_carousel` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `title` varchar(255) NOT NULL COMMENT '标题',
  `subtitle` varchar(255) DEFAULT NULL COMMENT '副标题',
  `info` varchar(500) DEFAULT NULL COMMENT '描述',
  `image` varchar(500) NOT NULL COMMENT '图片',
  `link` varchar(500) DEFAULT NULL COMMENT '跳转链接',
  `sort_number` int NOT NULL DEFAULT '0' COMMENT '排序',
  `status` int NOT NULL DEFAULT '1' COMMENT '状态:1启用 0禁用',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `idx_status_sort` (`status`,`sort_number`) USING BTREE,
  KEY `idx_tenant` (`tenant_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='首页轮播图';
CREATE TABLE IF NOT EXISTS `sys_classify` (
  `classify_id` int NOT NULL AUTO_INCREMENT COMMENT '分类id',
  `name` varchar(255) NOT NULL COMMENT '分类名称',
  `icon` varchar(255) DEFAULT NULL COMMENT '分类图标，存储图标文件的路径或URL',
  `status` int NOT NULL DEFAULT '0' COMMENT '分类状态',
  `sort_order` int DEFAULT '1000' COMMENT '分类排序',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`classify_id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_classify_ibfk_2` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='分类表';
CREATE TABLE IF NOT EXISTS `sys_coupon` (
  `coupon_id` int NOT NULL AUTO_INCREMENT COMMENT '优惠券ID',
  `title` varchar(255) NOT NULL COMMENT '优惠券的名称',
  `description` text COMMENT '详细描述',
  `products` text NOT NULL COMMENT '对应商品',
  `code` varchar(255) NOT NULL COMMENT '优惠券代码',
  `discount_type` int NOT NULL COMMENT '折扣类型',
  `discount_value` decimal(10,2) NOT NULL COMMENT '折扣金额或折扣百分比',
  `coupon_type` int NOT NULL COMMENT '优惠券类型',
  `min_order_amount` decimal(10,2) NOT NULL COMMENT '最低订单金额',
  `total_quantity` int NOT NULL COMMENT '优惠券的发行总量',
  `remaining_quantity` int NOT NULL COMMENT '可用的优惠券数量',
  `status` int NOT NULL COMMENT '优惠券的状态',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL COMMENT '创建时间',
  `update_time` timestamp NOT NULL ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`coupon_id`),
  UNIQUE KEY `unique_code` (`code`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_coupon_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='优惠券';
CREATE TABLE IF NOT EXISTS `sys_dictionary` (
  `dict_id` int NOT NULL AUTO_INCREMENT COMMENT '字典id',
  `dict_code` varchar(100) NOT NULL COMMENT '字典标识',
  `dict_name` varchar(200) NOT NULL COMMENT '字典名称',
  `sort_number` int NOT NULL DEFAULT '1' COMMENT '排序号',
  `comments` varchar(400) DEFAULT NULL COMMENT '备注',
  `deleted` int NOT NULL DEFAULT '0' COMMENT '是否删除, 0否, 1是',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`dict_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='字典';
CREATE TABLE IF NOT EXISTS `sys_dictionary_data` (
  `dict_data_id` int NOT NULL AUTO_INCREMENT COMMENT '字典项id',
  `dict_id` int NOT NULL COMMENT '字典id',
  `dict_data_code` varchar(100) NOT NULL COMMENT '字典项标识',
  `dict_data_name` varchar(200) NOT NULL COMMENT '字典项名称',
  `sort_number` int NOT NULL DEFAULT '1' COMMENT '排序号',
  `comments` varchar(400) DEFAULT NULL COMMENT '备注',
  `deleted` int NOT NULL DEFAULT '0' COMMENT '是否删除, 0否, 1是',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`dict_data_id`) USING BTREE,
  KEY `dict_id` (`dict_id`) USING BTREE,
  CONSTRAINT `sys_dictionary_data_ibfk_1` FOREIGN KEY (`dict_id`) REFERENCES `sys_dictionary` (`dict_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='字典项';
CREATE TABLE IF NOT EXISTS `sys_email_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `title` varchar(200) DEFAULT NULL COMMENT '邮件标题',
  `content` text COMMENT '邮件内容',
  `receiver` varchar(200) DEFAULT NULL COMMENT '收件邮箱',
  `sender` varchar(200) DEFAULT NULL COMMENT '发件邮箱',
  `create_user_id` int DEFAULT NULL COMMENT '创建人',
  `comments` varchar(400) DEFAULT NULL COMMENT '备注',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE,
  KEY `create_user_id` (`create_user_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_email_record_ibfk_1` FOREIGN KEY (`create_user_id`) REFERENCES `sys_user` (`user_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_email_record_ibfk_2` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='邮件发送记录';
CREATE TABLE IF NOT EXISTS `sys_file_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `name` varchar(200) DEFAULT NULL COMMENT '文件名称',
  `path` varchar(400) DEFAULT NULL COMMENT '文件存储路径',
  `length` bigint DEFAULT NULL COMMENT '文件大小',
  `content_type` varchar(80) DEFAULT NULL COMMENT '文件类型',
  `comments` varchar(400) DEFAULT NULL COMMENT '备注',
  `create_user_id` int DEFAULT NULL COMMENT '创建人',
  `deleted` int NOT NULL DEFAULT '0' COMMENT '是否删除, 0否, 1是',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE,
  KEY `create_user_id` (`create_user_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_file_record_ibfk_1` FOREIGN KEY (`create_user_id`) REFERENCES `sys_user` (`user_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_file_record_ibfk_2` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='文件上传记录';
CREATE TABLE IF NOT EXISTS `sys_login_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键',
  `username` varchar(128) NOT NULL COMMENT '用户账号',
  `os` varchar(200) DEFAULT NULL COMMENT '操作系统',
  `device` varchar(200) DEFAULT NULL COMMENT '设备名',
  `browser` varchar(200) DEFAULT NULL COMMENT '浏览器类型',
  `ip` varchar(200) DEFAULT NULL COMMENT 'ip地址',
  `login_type` int NOT NULL COMMENT '操作类型, 0登录成功, 1登录失败, 2退出登录, 3续签token',
  `comments` varchar(400) DEFAULT NULL COMMENT '备注',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '操作时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_login_record_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='登录日志';
CREATE TABLE IF NOT EXISTS `sys_member` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `sid` varchar(32) DEFAULT NULL COMMENT '邀请链接',
  `nick_name` varchar(32) NOT NULL COMMENT '昵称',
  `avatar` varchar(255) DEFAULT NULL COMMENT '头像',
  `sex` int DEFAULT NULL COMMENT '性别',
  `email` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL COMMENT '邮箱',
  `password` varchar(200) DEFAULT NULL COMMENT '密码',
  `email_verified` int DEFAULT NULL COMMENT '邮箱是否验证,0否,1是',
  `state` int NOT NULL COMMENT '状态,0正常,1冻结',
  `balance` decimal(18,2) DEFAULT NULL COMMENT '余额',
  `consume_amount` decimal(10,2) NOT NULL DEFAULT '0.00' COMMENT '累计消费金额',
  `rebate_amount` decimal(18,2) DEFAULT NULL COMMENT '返利金额',
  `rebate_percentage` int DEFAULT NULL COMMENT '返利比例',
  `freeze_balance` decimal(18,2) DEFAULT NULL COMMENT '冻结余额',
  `rebate_count` int NOT NULL DEFAULT '0' COMMENT '返利次数',
  `introduction` varchar(200) DEFAULT NULL COMMENT '个人简介',
  `tags` varchar(255) DEFAULT NULL COMMENT '备注',
  `is_agent` int NOT NULL DEFAULT '0' COMMENT '是否为代理, 如 0 表示否，1 表示是',
  `agent_package_id` int DEFAULT NULL COMMENT '代理套餐ID, 关联代理套餐表, 如果不是代理则为 null',
  `agent_expire_date` datetime DEFAULT NULL COMMENT '代理到期时间',
  `deleted` int DEFAULT NULL COMMENT '是否删除,0否,1是',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '注册时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `uk_member_tenant_email` (`tenant_id`,`email`),
  UNIQUE KEY `sid` (`sid`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_member_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='会员';
CREATE TABLE IF NOT EXISTS `sys_member_relation` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `parent_id` int NOT NULL COMMENT '上级用户ID',
  `child_id` int NOT NULL COMMENT '下级用户ID',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE KEY `uk_member_relation_child` (`child_id`),
  KEY `parent_id` (`parent_id`) USING BTREE,
  KEY `child_id` (`child_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_member_relation_ibfk_1` FOREIGN KEY (`parent_id`) REFERENCES `sys_member` (`id`) ON DELETE CASCADE,
  CONSTRAINT `sys_member_relation_ibfk_2` FOREIGN KEY (`child_id`) REFERENCES `sys_member` (`id`) ON DELETE CASCADE,
  CONSTRAINT `sys_member_relation_ibfk_3` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='用户关系表';
CREATE TABLE IF NOT EXISTS `sys_menu` (
  `menu_id` int NOT NULL AUTO_INCREMENT COMMENT '菜单id',
  `parent_id` int NOT NULL DEFAULT '0' COMMENT '上级id, 0是顶级',
  `title` varchar(200) NOT NULL COMMENT '菜单名称',
  `path` varchar(200) DEFAULT NULL COMMENT '菜单路由地址',
  `component` varchar(200) DEFAULT NULL COMMENT '菜单组件地址, 目录可为空',
  `menu_type` int DEFAULT '0' COMMENT '类型, 0菜单, 1按钮',
  `sort_number` int NOT NULL DEFAULT '1' COMMENT '排序号',
  `authority` varchar(200) DEFAULT NULL COMMENT '权限标识',
  `icon` varchar(200) DEFAULT NULL COMMENT '菜单图标',
  `hide` int NOT NULL DEFAULT '0' COMMENT '是否隐藏, 0否, 1是(仅注册路由不显示在左侧菜单)',
  `meta` varchar(800) DEFAULT NULL COMMENT '其它路由元信息',
  `deleted` int NOT NULL DEFAULT '0' COMMENT '是否删除, 0否, 1是',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`menu_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_menu_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='菜单';
CREATE TABLE IF NOT EXISTS `sys_money_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `name` varchar(255) NOT NULL COMMENT '记录名称',
  `money` decimal(18,2) NOT NULL COMMENT '金额',
  `balance` decimal(18,2) NOT NULL COMMENT '余额',
  `member_id` int NOT NULL COMMENT '会员ID',
  `record_type` int DEFAULT NULL COMMENT '记录收入类型、0:充值、1、消费',
  `order_id` bigint DEFAULT NULL COMMENT '订单号',
  `payment_type` varchar(255) DEFAULT NULL COMMENT '支付方式',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  KEY `member_id` (`member_id`) USING BTREE,
  CONSTRAINT `sys_money_record_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_money_record_ibfk_2` FOREIGN KEY (`member_id`) REFERENCES `sys_member` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='余额记录';
CREATE TABLE IF NOT EXISTS `sys_operation_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键',
  `user_id` int DEFAULT NULL COMMENT '用户id',
  `module` varchar(200) DEFAULT NULL COMMENT '操作模块',
  `description` varchar(200) DEFAULT NULL COMMENT '操作功能',
  `url` varchar(200) DEFAULT NULL COMMENT '请求地址',
  `request_method` varchar(200) DEFAULT NULL COMMENT '请求方式',
  `method` varchar(200) DEFAULT NULL COMMENT '调用方法',
  `params` varchar(1000) DEFAULT NULL COMMENT '请求参数',
  `result` varchar(1000) DEFAULT NULL COMMENT '返回结果',
  `error` varchar(1000) DEFAULT NULL COMMENT '异常信息',
  `comments` varchar(400) DEFAULT NULL COMMENT '备注',
  `spend_time` int DEFAULT NULL COMMENT '消耗时间, 单位毫秒',
  `os` varchar(50) DEFAULT NULL COMMENT '操作系统',
  `device` varchar(50) DEFAULT NULL COMMENT '设备名称',
  `browser` varchar(50) DEFAULT NULL COMMENT '浏览器类型',
  `ip` varchar(200) DEFAULT NULL COMMENT 'ip地址',
  `status` int NOT NULL DEFAULT '0' COMMENT '状态, 0成功, 1异常',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '操作时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE,
  KEY `user_id` (`user_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_operation_record_ibfk_1` FOREIGN KEY (`user_id`) REFERENCES `sys_user` (`user_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_operation_record_ibfk_2` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='操作日志';
CREATE TABLE IF NOT EXISTS `sys_orders` (
  `order_id` bigint NOT NULL COMMENT '订单ID',
  `status` int NOT NULL COMMENT '订单状态',
  `number` int NOT NULL COMMENT '订单数量',
  `product_id` int NOT NULL COMMENT '商品ID',
  `category_id` int DEFAULT NULL COMMENT '旧品类ID（历史字段）',
  `sku_id` bigint DEFAULT NULL COMMENT 'SKU ID',
  `sku_name` varchar(255) DEFAULT NULL COMMENT 'SKU名称快照',
  `spec_snapshot` text COMMENT '规格快照JSON',
  `shipping_type` int NOT NULL COMMENT '发货模式',
  `payment_type` varchar(255) NOT NULL COMMENT '支付类型',
  `buyer_ip` varchar(255) DEFAULT NULL COMMENT '买家IP',
  `buy_device` varchar(255) DEFAULT NULL COMMENT '购买设备',
  `serial_number` varchar(255) DEFAULT NULL COMMENT '流水号',
  `total_amount` decimal(10,2) NOT NULL COMMENT '总金额',
  `is_coupon` int DEFAULT NULL COMMENT '是否使用优惠券',
  `coupon_id` int DEFAULT NULL COMMENT '优惠券ID',
  `card_secret_info` longtext COMMENT '卡密信息',
  `attach_info` longtext COMMENT '附加信息',
  `instructions` longtext COMMENT '使用说明',
  `receiver_name` varchar(100) DEFAULT NULL COMMENT '收货人姓名',
  `receiver_phone` varchar(30) DEFAULT NULL COMMENT '收货人手机号',
  `receiver_address` varchar(500) DEFAULT NULL COMMENT '收货地址',
  `shipping_company` varchar(100) DEFAULT NULL COMMENT '物流公司',
  `tracking_number` varchar(100) DEFAULT NULL COMMENT '物流单号',
  `shipped_time` datetime DEFAULT NULL COMMENT '发货时间',
  `remark` varchar(255) DEFAULT NULL COMMENT '订单备注',
  `member_id` int NOT NULL COMMENT '会员ID',
  `sid` varchar(32) DEFAULT NULL COMMENT '上级SID',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户ID',
  `remind_time` datetime DEFAULT NULL COMMENT '催促时间',
  `stock_locked` tinyint NOT NULL DEFAULT '0' COMMENT '是否锁定库存',
  `stock_lock_expire_time` datetime DEFAULT NULL COMMENT '库存锁定释放时间',
  `payment_time` datetime DEFAULT NULL COMMENT '支付时间',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`order_id`),
  KEY `sys_orders_ibfk_1` (`product_id`),
  KEY `sys_orders_ibfk_3` (`tenant_id`),
  KEY `sys_orders_ibfk_4` (`member_id`) USING BTREE,
  KEY `idx_orders_sku` (`sku_id`),
  KEY `idx_orders_hot` (`tenant_id`,`status`,`product_id`,`number`),
  KEY `idx_orders_stock_lock` (`status`,`stock_locked`,`stock_lock_expire_time`),
  CONSTRAINT `sys_orders_ibfk_1` FOREIGN KEY (`product_id`) REFERENCES `sys_product` (`product_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_orders_ibfk_3` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_orders_ibfk_4` FOREIGN KEY (`member_id`) REFERENCES `sys_member` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='订单表';
CREATE TABLE IF NOT EXISTS `sys_organization` (
  `organization_id` int NOT NULL AUTO_INCREMENT COMMENT '机构id',
  `parent_id` int NOT NULL DEFAULT '0' COMMENT '上级id, 0是顶级',
  `organization_name` varchar(200) NOT NULL COMMENT '机构名称',
  `organization_full_name` varchar(200) DEFAULT NULL COMMENT '机构全称',
  `organization_code` varchar(100) DEFAULT NULL COMMENT '机构代码',
  `organization_type` varchar(100) NOT NULL COMMENT '机构类型',
  `leader_id` int DEFAULT NULL COMMENT '负责人id',
  `sort_number` int NOT NULL DEFAULT '1' COMMENT '排序号',
  `comments` varchar(400) DEFAULT NULL COMMENT '备注',
  `deleted` int NOT NULL DEFAULT '0' COMMENT '是否删除, 0否, 1是',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`organization_id`) USING BTREE,
  KEY `leader_id` (`leader_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_organization_ibfk_1` FOREIGN KEY (`leader_id`) REFERENCES `sys_user` (`user_id`) ON DELETE SET NULL,
  CONSTRAINT `sys_organization_ibfk_2` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='组织机构';
CREATE TABLE IF NOT EXISTS `sys_pay_config` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `name` varchar(255) DEFAULT NULL COMMENT '名称',
  `driver` varchar(255) DEFAULT NULL COMMENT '驱动',
  `config` longtext COMMENT '配置',
  `comment` varchar(255) DEFAULT NULL COMMENT '说明',
  `sort_number` int DEFAULT NULL COMMENT '排序',
  `status` int DEFAULT '1' COMMENT '状态',
  `is_desktop` int DEFAULT '0' COMMENT '电脑端',
  `is_mobile` int DEFAULT '0' COMMENT '移动端',
  `is_product` int DEFAULT '0' COMMENT '是否开启商品',
  `is_balance` int DEFAULT '0' COMMENT '是否开启余额',
  `is_member` int DEFAULT '0' COMMENT '是否开启会员',
  `min_limit` decimal(10,2) DEFAULT NULL COMMENT '最低限额',
  `max_limit` decimal(10,2) DEFAULT NULL COMMENT '最高限额',
  `tenant_id` int DEFAULT '2' COMMENT '租户ID',
  `create_time` timestamp NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_pay_config_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='支付配置';
CREATE TABLE IF NOT EXISTS `sys_product` (
  `product_id` int NOT NULL AUTO_INCREMENT COMMENT '商品id',
  `classify_id` int NOT NULL COMMENT '分类ID',
  `name` varchar(255) NOT NULL COMMENT '商品名称',
  `price` decimal(10,2) NOT NULL COMMENT '商品价格',
  `is_agent_price` int NOT NULL DEFAULT '0' COMMENT '是否启用代理价格',
  `agent_price` decimal(10,2) DEFAULT NULL COMMENT '代理价格',
  `cost_price` decimal(10,2) NOT NULL COMMENT '成本价格',
  `description` text COMMENT '商品介绍',
  `is_placard` int NOT NULL DEFAULT '0' COMMENT '是否开启公告',
  `placard` text COMMENT '商品公告',
  `details` text COMMENT '商品详情',
  `unique_link` varchar(255) NOT NULL COMMENT '商品链接（唯一）',
  `status` int NOT NULL DEFAULT '0' COMMENT '商品状态',
  `cover_image` varchar(255) DEFAULT NULL COMMENT '商品封面图片URL',
  `card_type` int NOT NULL DEFAULT '0' COMMENT '卡密类型',
  `min_purchase_quantity` int NOT NULL DEFAULT '1' COMMENT '最低购买数量',
  `max_purchase_quantity` int DEFAULT NULL COMMENT '最大购买数量',
  `wholesale_enabled` int NOT NULL DEFAULT '0' COMMENT '是否启用批发功能',
  `wholesale_config` text COMMENT '批发配置（JSON格式或其他）',
  `shipping_type` int NOT NULL DEFAULT '0' COMMENT '发货类型',
  `inventory` int DEFAULT '0' COMMENT '商品库存',
  `stock_source` tinyint NOT NULL DEFAULT '0' COMMENT '库存来源:0手动 1卡密池',
  `sales_volume` int DEFAULT '0' COMMENT '销量',
  `custom_input_enabled` int DEFAULT '0' COMMENT '是否开启自定义输入框',
  `custom_input` text COMMENT '自定义输入框内容',
  `category_enabled` int NOT NULL DEFAULT '0' COMMENT '是否启用类别',
  `popup_notification_enabled` int DEFAULT '0' COMMENT '是否开启弹窗通知',
  `notification_content` text COMMENT '通知内容',
  `usage_instructions` text COMMENT '卡密使用说明',
  `sort_order` int NOT NULL DEFAULT '1000' COMMENT '商品排序',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '注册时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`product_id`),
  UNIQUE KEY `unique_link` (`unique_link`),
  KEY `classify_id` (`classify_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_product_ibfk_1` FOREIGN KEY (`classify_id`) REFERENCES `sys_classify` (`classify_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_product_ibfk_2` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商品表';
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
  `locked_stock` int NOT NULL DEFAULT '0' COMMENT '已锁定库存数量',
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
CREATE TABLE IF NOT EXISTS `sys_product_agent_price` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `product_id` int NOT NULL COMMENT '商品id',
  `category_id` int DEFAULT NULL COMMENT '旧品类id（历史字段）',
  `sku_id` bigint DEFAULT NULL COMMENT 'SKU ID',
  `agent_package_id` int NOT NULL COMMENT '代理套餐ID',
  `agent_price` decimal(10,2) NOT NULL COMMENT '代理价格',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE,
  KEY `product_id` (`product_id`) USING BTREE,
  KEY `agent_package_id` (`agent_package_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_product_agent_price_ibfk_1` FOREIGN KEY (`product_id`) REFERENCES `sys_product` (`product_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_product_agent_price_ibfk_2` FOREIGN KEY (`agent_package_id`) REFERENCES `sys_agent_package` (`agent_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_product_agent_price_ibfk_3` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='产品代理价格表';
CREATE TABLE IF NOT EXISTS `sys_rebate_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `product_name` text NOT NULL COMMENT '购买的产品',
  `money` decimal(18,2) NOT NULL COMMENT '订单金额',
  `brokerage` decimal(18,2) NOT NULL COMMENT '返利佣金',
  `payment_time` datetime DEFAULT NULL COMMENT '支付日期',
  `order_id` varchar(32) NOT NULL COMMENT '订单id',
  `lower_nick_name` varchar(32) NOT NULL COMMENT '上级会员昵称',
  `lower_member_id` int NOT NULL COMMENT '下级用户',
  `member_id` int NOT NULL COMMENT '返利所得会员id',
  `status` int NOT NULL COMMENT '状态',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_rebate_record_order` (`order_id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  KEY `member_id` (`member_id`) USING BTREE,
  KEY `sys_rebate_record_ibfk_3` (`lower_member_id`),
  CONSTRAINT `fk_rebate_lower_member` FOREIGN KEY (`lower_member_id`) REFERENCES `sys_member` (`id`) ON DELETE CASCADE,
  CONSTRAINT `sys_rebate_record_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_rebate_record_ibfk_2` FOREIGN KEY (`member_id`) REFERENCES `sys_member` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='返利记录';
CREATE TABLE IF NOT EXISTS `sys_recharge_record` (
  `recharge_id` bigint NOT NULL COMMENT '充值ID',
  `name` varchar(255) NOT NULL COMMENT '充值名称',
  `member_id` int NOT NULL COMMENT '会员ID',
  `total_amount` decimal(18,2) NOT NULL COMMENT '总金额',
  `status` int NOT NULL COMMENT '支付状态',
  `payment_type` varchar(255) NOT NULL COMMENT '支付类型',
  `payment_time` datetime DEFAULT NULL COMMENT '支付时间',
  `serial_number` varchar(255) DEFAULT NULL COMMENT '流水号',
  `remark` varchar(255) DEFAULT NULL COMMENT '备注',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建日期',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新日期',
  PRIMARY KEY (`recharge_id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  KEY `member_id` (`member_id`) USING BTREE,
  CONSTRAINT `sys_recharge_record_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_recharge_record_ibfk_2` FOREIGN KEY (`member_id`) REFERENCES `sys_member` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='充值记录';
CREATE TABLE IF NOT EXISTS `sys_role` (
  `role_id` int NOT NULL AUTO_INCREMENT COMMENT '角色id',
  `role_name` varchar(200) NOT NULL COMMENT '角色名称',
  `role_code` varchar(200) NOT NULL COMMENT '角色标识',
  `comments` varchar(400) DEFAULT NULL COMMENT '备注',
  `deleted` int NOT NULL DEFAULT '0' COMMENT '是否删除, 0否, 1是',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`role_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_role_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='角色';
CREATE TABLE IF NOT EXISTS `sys_role_menu` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `role_id` int NOT NULL COMMENT '角色id',
  `menu_id` int NOT NULL COMMENT '菜单id',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE,
  KEY `FK_sys_role_permission_role` (`role_id`) USING BTREE,
  KEY `menu_id` (`menu_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_role_menu_ibfk_1` FOREIGN KEY (`role_id`) REFERENCES `sys_role` (`role_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_role_menu_ibfk_2` FOREIGN KEY (`menu_id`) REFERENCES `sys_menu` (`menu_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_role_menu_ibfk_3` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='角色权限';
CREATE TABLE IF NOT EXISTS `sys_store_setting` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '唯一id',
  `website_name` varchar(255) NOT NULL COMMENT '网站名称',
  `website_domain` varchar(255) NOT NULL COMMENT '网站域名',
  `favicon` varchar(255) NOT NULL COMMENT 'Favicon',
  `keywords` varchar(255) NOT NULL COMMENT 'SEO关键词',
  `description` varchar(255) NOT NULL COMMENT '网站描述',
  `website_icon` varchar(255) NOT NULL COMMENT '网站图标',
  `introduction` text NOT NULL COMMENT '网站介绍',
  `placard` text NOT NULL COMMENT '首页公告',
  `is_dialog_message` int NOT NULL DEFAULT '0' COMMENT '是否开启弹窗通知',
  `dialog_message` text COMMENT '弹窗通知',
  `rebate_ratio` int NOT NULL COMMENT '返利比例',
  `rebate_count` int NOT NULL DEFAULT '0' COMMENT '返利次数',
  `withdraw_ratio` int NOT NULL DEFAULT '0' COMMENT '提现比例',
  `min_withdraw_amount` decimal(10,2) NOT NULL COMMENT '最低提现金额',
  `enable_crisp` int NOT NULL DEFAULT '0' COMMENT '是否启用crisp',
  `crisp_website_id` varchar(255) DEFAULT NULL COMMENT 'crisp Website ID',
  `customer_service_config` text COMMENT '客服配置',
  `work_time_config` text COMMENT '工作时间配置',
  `store_service_config` text COMMENT '商店服务配置',
  `urgent_message` text COMMENT '紧急消息',
  `rebate_announcement` text COMMENT '返利公告',
  `order_announcement` text COMMENT '订单公告',
  `privacy` text COMMENT '隐私政策',
  `user_agreement` text COMMENT '用户协议',
  `image_hosting_url` varchar(255) DEFAULT NULL COMMENT '图床域名',
  `image_hosting_token` varchar(255) DEFAULT NULL COMMENT '图床Token',
  `mail_host` varchar(255) DEFAULT NULL COMMENT '邮件服务器地址',
  `mail_username` varchar(255) DEFAULT NULL COMMENT '邮件服务器用户名',
  `mail_password` varchar(255) DEFAULT NULL COMMENT '邮件服务器密码',
  `mail_port` int DEFAULT '465' COMMENT '邮件服务器端口',
  `deepseek_api_key` varchar(255) DEFAULT NULL COMMENT 'DeepSeek API Key',
  `enable_mail` int NOT NULL DEFAULT '0' COMMENT '是否启用邮件服务',
  `recharge_notice` text COMMENT '充值注意事项',
  `member_benefits_json` json DEFAULT NULL COMMENT '会员权益JSON',
  `member_benefits_description` text COMMENT '会员权益说明',
  `help_description` text COMMENT '帮助说明',
  `card_store_url` varchar(255) DEFAULT NULL COMMENT '卡密商店',
  `is_agreement_enabled` int NOT NULL DEFAULT '0' COMMENT '是否启用售后协议',
  `agreement_content` text COMMENT '售后协议',
  `enable_reseller` int NOT NULL DEFAULT '1' COMMENT '是否启用分销功能',
  `enable_api_integration` int NOT NULL DEFAULT '1' COMMENT '是否启用API对接',
  `enable_member` int NOT NULL DEFAULT '1' COMMENT '是否启用会员功能',
  `enable_invite_rebate` int NOT NULL DEFAULT '1' COMMENT '是否启用邀请返利',
  `enable_card_exchange` int NOT NULL DEFAULT '1' COMMENT '是否启用卡密兑换',
  `stock_lock_minutes` int NOT NULL DEFAULT '15' COMMENT '未支付订单库存锁定时间（分钟，0为关闭）',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_store_setting_ibfk_2` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='商店设置';
CREATE TABLE IF NOT EXISTS `sys_tenant` (
  `tenant_id` int NOT NULL AUTO_INCREMENT COMMENT '租户id',
  `tenant_name` varchar(200) NOT NULL COMMENT '租户名称',
  `comments` varchar(400) DEFAULT NULL COMMENT '备注',
  `deleted` int NOT NULL DEFAULT '0' COMMENT '是否删除, 0否, 1是',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`tenant_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='租户';
CREATE TABLE IF NOT EXISTS `sys_user` (
  `user_id` int NOT NULL AUTO_INCREMENT COMMENT '用户id',
  `username` varchar(100) NOT NULL COMMENT '账号',
  `password` varchar(200) NOT NULL COMMENT '密码',
  `nickname` varchar(200) NOT NULL COMMENT '昵称',
  `avatar` varchar(200) DEFAULT NULL COMMENT '头像',
  `sex` int DEFAULT NULL COMMENT '性别',
  `phone` varchar(200) DEFAULT NULL COMMENT '手机号',
  `email` varchar(200) DEFAULT NULL COMMENT '邮箱',
  `email_verified` int NOT NULL DEFAULT '0' COMMENT '邮箱是否验证, 0否, 1是',
  `real_name` varchar(200) DEFAULT NULL COMMENT '真实姓名',
  `id_card` varchar(200) DEFAULT NULL COMMENT '身份证号',
  `birthday` date DEFAULT NULL COMMENT '出生日期',
  `introduction` varchar(200) DEFAULT NULL COMMENT '个人简介',
  `organization_id` int DEFAULT NULL COMMENT '机构id',
  `status` int NOT NULL DEFAULT '0' COMMENT '状态, 0正常, 1冻结',
  `deleted` int NOT NULL DEFAULT '0' COMMENT '是否删除, 0否, 1是',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '注册时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`user_id`) USING BTREE,
  KEY `organization_id` (`organization_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_user_ibfk_1` FOREIGN KEY (`organization_id`) REFERENCES `sys_organization` (`organization_id`) ON DELETE SET NULL,
  CONSTRAINT `sys_user_ibfk_2` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='用户';
CREATE TABLE IF NOT EXISTS `sys_user_file` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` int NOT NULL COMMENT '用户id',
  `name` varchar(200) DEFAULT NULL COMMENT '文件名称',
  `is_directory` int DEFAULT NULL COMMENT '是否是文件夹',
  `parent_id` int DEFAULT NULL COMMENT '上级id',
  `path` varchar(400) DEFAULT NULL COMMENT '文件路径',
  `length` int DEFAULT NULL COMMENT '文件大小',
  `content_type` varchar(80) DEFAULT NULL COMMENT '文件类型',
  `deleted` int NOT NULL DEFAULT '0' COMMENT '是否删除, 0否, 1是',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='用户文件';
CREATE TABLE IF NOT EXISTS `sys_user_role` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '主键id',
  `user_id` int NOT NULL COMMENT '用户id',
  `role_id` int NOT NULL COMMENT '角色id',
  `tenant_id` int NOT NULL DEFAULT '1' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`) USING BTREE,
  KEY `FK_sys_user_role` (`user_id`) USING BTREE,
  KEY `FK_sys_user_role_role` (`role_id`) USING BTREE,
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_user_role_ibfk_1` FOREIGN KEY (`user_id`) REFERENCES `sys_user` (`user_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_user_role_ibfk_2` FOREIGN KEY (`role_id`) REFERENCES `sys_role` (`role_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_user_role_ibfk_3` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=DYNAMIC COMMENT='用户角色';
CREATE TABLE IF NOT EXISTS `sys_voucher` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `voucher_type` int NOT NULL COMMENT '兑换类型(开通会员/充值余额)',
  `combo_id` int DEFAULT NULL COMMENT '套餐ID',
  `money` decimal(10,2) DEFAULT NULL COMMENT '兑换金额',
  `status` int NOT NULL COMMENT '兑换券状态',
  `content` longtext NOT NULL COMMENT '兑换码',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '操作时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  CONSTRAINT `sys_voucher_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='兑换码';
CREATE TABLE IF NOT EXISTS `sys_withdraw_record` (
  `id` int NOT NULL AUTO_INCREMENT COMMENT '自增ID',
  `withdraw_type` varchar(100) NOT NULL COMMENT '提现类型',
  `account` varchar(100) NOT NULL COMMENT '支付宝账号',
  `username` varchar(100) DEFAULT NULL COMMENT '支付宝姓名',
  `money` decimal(18,2) NOT NULL COMMENT '金额',
  `status` int NOT NULL COMMENT '提现状态',
  `summary` varchar(100) DEFAULT NULL COMMENT '提现说明',
  `withdraw_fee` decimal(18,2) NOT NULL DEFAULT '0.00' COMMENT '提现手续费',
  `actual_money` decimal(18,2) NOT NULL COMMENT '到账金额',
  `remark` varchar(255) DEFAULT NULL COMMENT '备注',
  `member_id` int NOT NULL COMMENT '会员ID',
  `tenant_id` int NOT NULL DEFAULT '2' COMMENT '租户id',
  `create_time` timestamp NOT NULL COMMENT '创建时间',
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `tenant_id` (`tenant_id`) USING BTREE,
  KEY `member_id` (`member_id`) USING BTREE,
  CONSTRAINT `sys_withdraw_record_ibfk_1` FOREIGN KEY (`tenant_id`) REFERENCES `sys_tenant` (`tenant_id`) ON DELETE CASCADE,
  CONSTRAINT `sys_withdraw_record_ibfk_2` FOREIGN KEY (`member_id`) REFERENCES `sys_member` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='提现记录';

-- ---------------------------- 种子数据 ----------------------------

INSERT IGNORE INTO `sys_tenant` (`tenant_id`, `tenant_name`, `comments`, `deleted`, `create_time`, `update_time`) VALUES (2, '默认租户', NULL, 0, NOW(), NOW());
INSERT IGNORE INTO `sys_organization` (`organization_id`, `parent_id`, `organization_name`, `organization_full_name`, `organization_code`, `organization_type`, `leader_id`, `sort_number`, `comments`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (11, 0, '默认组织', '默认组织', NULL, '1', NULL, 1, NULL, 0, 2, NOW(), NOW());
INSERT IGNORE INTO `sys_user` (`user_id`, `username`, `password`, `nickname`, `avatar`, `sex`, `phone`, `email`, `email_verified`, `real_name`, `id_card`, `birthday`, `introduction`, `organization_id`, `status`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (14, 'admin', '$2a$10$COWR6eGrRng65cMBWm.llOg7R3CGcDDOMxCF5NUiQdZ0h7NIn5Pm6', '管理员', '', 1, '', '', 0, NULL, NULL, NULL, '', 11, 0, 0, 2, NOW(), NOW());
INSERT IGNORE INTO `sys_role` (`role_id`, `role_name`, `role_code`, `comments`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (4, '管理员', 'admin', '管理员', 0, 2, '2020-02-27 04:18:37', '2020-03-22 03:15:54');
INSERT IGNORE INTO `sys_role` (`role_id`, `role_name`, `role_code`, `comments`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (5, '普通用户', 'user', '普通用户', 1, 2, '2020-02-27 04:18:52', '2024-12-19 14:29:08');
INSERT IGNORE INTO `sys_role` (`role_id`, `role_name`, `role_code`, `comments`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (6, '游客', 'guest', '游客', 1, 2, '2020-02-27 04:19:49', '2024-12-19 14:29:07');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (101, 0, '系统管理', '/system', NULL, 0, 92, NULL, 'setting-outlined', 0, '', 0, 2, '2020-02-27 01:51:23', '2024-12-26 01:06:50');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (102, 101, '用户管理', '/system/user', '/system/user', 0, 1, NULL, 'team-outlined', 0, NULL, 0, 2, '2020-02-27 01:51:55', '2021-11-06 05:32:50');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (103, 102, '查询用户', NULL, NULL, 1, 1, 'sys:user:list', NULL, 0, NULL, 0, 2, '2020-02-27 01:52:06', '2020-09-16 23:05:35');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (104, 102, '添加用户', NULL, NULL, 1, 2, 'sys:user:save', NULL, 0, NULL, 0, 2, '2020-02-27 01:52:26', '2020-03-22 06:45:29');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (105, 102, '修改用户', NULL, NULL, 1, 3, 'sys:user:update', NULL, 0, NULL, 0, 2, '2020-02-27 01:52:50', '2020-03-22 06:45:30');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (106, 102, '删除用户', NULL, NULL, 1, 4, 'sys:user:remove', NULL, 0, NULL, 0, 2, '2020-02-27 01:53:13', '2020-03-22 06:45:32');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (107, 101, '角色管理', '/system/role', '/system/role', 0, 2, NULL, 'idcard-outlined', 0, NULL, 0, 2, '2020-03-14 01:29:08', '2021-11-06 05:32:55');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (108, 107, '查询角色', NULL, NULL, 1, 1, 'sys:role:list', NULL, 0, NULL, 0, 2, '2020-03-14 01:30:41', '2020-03-22 06:45:34');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (109, 107, '添加角色', NULL, NULL, 1, 2, 'sys:role:save', NULL, 0, NULL, 0, 2, '2020-03-16 01:02:07', '2020-03-22 06:45:35');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (110, 107, '修改角色', NULL, NULL, 1, 3, 'sys:role:update', NULL, 0, NULL, 0, 2, '2020-03-16 01:02:49', '2020-03-22 06:45:36');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (111, 107, '删除角色', NULL, NULL, 1, 4, 'sys:role:remove', NULL, 0, NULL, 0, 2, '2020-03-21 05:58:51', '2020-03-22 06:45:38');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (112, 101, '菜单管理', '/system/menu', '/system/menu', 0, 3, NULL, 'appstore-outlined', 0, NULL, 0, 2, '2020-03-21 13:07:13', '2022-03-12 04:37:11');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (113, 112, '查询菜单', NULL, NULL, 1, 1, 'sys:menu:list', NULL, 0, NULL, 0, 2, '2020-03-22 04:43:30', '2020-03-22 06:45:40');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (114, 112, '添加菜单', NULL, NULL, 1, 2, 'sys:menu:save', NULL, 0, NULL, 0, 2, '2020-03-22 04:43:54', '2020-03-22 06:45:41');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (115, 112, '修改菜单', NULL, NULL, 1, 3, 'sys:menu:update', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:17', '2020-03-22 06:45:43');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (116, 112, '删除菜单', NULL, NULL, 1, 4, 'sys:menu:remove', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:18', '2020-03-22 06:45:44');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (117, 101, '机构管理', '/system/organization', '/system/organization', 0, 5, NULL, 'bank-outlined', 1, NULL, 0, 2, '2020-03-22 06:24:20', '2024-12-19 14:29:00');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (118, 117, '查询机构', NULL, NULL, 1, 1, 'sys:org:list', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:21', '2020-03-22 06:44:36');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (119, 117, '添加机构', NULL, NULL, 1, 2, 'sys:org:save', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:22', '2020-03-22 06:45:51');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (120, 117, '修改机构', NULL, NULL, 1, 3, 'sys:org:update', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:24', '2020-03-22 06:45:52');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (121, 117, '删除机构', NULL, NULL, 1, 4, 'sys:org:remove', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:25', '2020-03-22 06:45:54');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (122, 101, '字典管理', '/system/dictionary', '/system/dictionary', 0, 4, NULL, 'profile-outlined', 1, NULL, 0, 2, '2020-03-22 06:24:26', '2024-12-19 14:28:54');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (123, 122, '查询字典', NULL, NULL, 1, 1, 'sys:dict:list', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:27', '2020-03-22 06:44:42');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (124, 122, '添加字典', NULL, NULL, 1, 2, 'sys:dict:save', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:28', '2020-03-22 06:45:59');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (125, 122, '修改字典', NULL, NULL, 1, 3, 'sys:dict:update', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:29', '2020-03-22 06:46:01');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (126, 122, '删除字典', NULL, NULL, 1, 4, 'sys:dict:remove', NULL, 0, NULL, 0, 2, '2020-03-22 06:24:31', '2020-03-22 06:46:02');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (127, 101, '登录日志', '/system/login-record', '/system/login-record', 0, 7, '', 'calendar-outlined', 0, NULL, 0, 2, '2020-03-22 06:24:33', '2024-12-19 14:26:54');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (128, 101, '操作日志', '/system/operation-record', '/system/operation-record', 0, 8, '', 'file-search-outlined', 0, NULL, 0, 2, '2020-03-22 06:24:34', '2024-12-19 14:13:59');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (129, 101, '文件管理', '/system/file', '/system/file', 0, 6, NULL, 'folder-outlined', 0, NULL, 0, 2, '2020-09-18 11:19:43', '2022-07-21 10:27:22');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (130, 129, '上传文件', NULL, NULL, 1, 1, 'sys:file:upload', NULL, 0, NULL, 0, 2, '2020-09-18 11:21:04', '2022-07-21 05:27:58');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (131, 129, '删除文件', NULL, NULL, 1, 2, 'sys:file:remove', NULL, 0, NULL, 0, 2, '2020-09-18 11:21:53', '2022-07-21 05:27:59');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (132, 129, '查看记录', NULL, NULL, 1, 3, 'sys:file:list', NULL, 0, NULL, 0, 2, '2020-09-18 11:20:29', '2022-07-21 05:28:00');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (133, 102, '用户详情', '/system/user/details', '/system/user/details', 0, 5, NULL, 'team-outlined', 1, '{\"active\": \"/system/user\"}', 0, 2, '2021-05-21 23:07:54', '2022-07-21 11:05:19');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (134, 101, '修改个人密码', NULL, NULL, 1, 10, 'sys:auth:password', NULL, 0, NULL, 0, 2, '2020-09-18 11:22:45', '2023-04-19 20:40:56');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (135, 101, '修改个人资料', NULL, NULL, 1, 11, 'sys:auth:user', NULL, 0, NULL, 0, 2, '2020-09-18 11:23:24', '2023-04-19 20:40:57');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (136, 0, '统计面板', '/dashboard', NULL, 0, 0, NULL, 'home-outlined', 0, NULL, 1, 2, '2021-02-03 09:00:34', '2024-12-26 01:11:27');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (137, 136, '工作台', '/dashboard/workplace', '/dashboard/workplace', 0, 1, NULL, 'desktop-outlined', 0, NULL, 1, 2, '2021-02-03 09:00:37', '2023-11-25 14:57:57');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (138, 0, '统计面板', '/dashboard/analysis', '/dashboard/analysis', 0, 0, '', 'bar-chart-outlined', 0, '', 1, 2, '2021-02-03 09:00:40', '2024-12-26 01:12:07');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (139, 136, '监控页', '/dashboard/monitor', '/dashboard/monitor', 0, 3, NULL, 'dashboard-outlined', 0, NULL, 1, 2, '2021-02-03 09:03:12', '2023-11-25 14:57:56');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (140, 0, '表单页面', '/form', NULL, 0, 93, NULL, 'file-text-outlined', 1, NULL, 1, 2, '2021-02-03 09:03:28', '2023-11-25 14:57:09');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (141, 140, '基础表单', '/form/basic', '/form/basic', 0, 1, NULL, 'file-text-outlined', 0, NULL, 1, 2, '2021-02-03 09:03:51', '2023-11-25 14:57:08');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (142, 140, '复杂表单', '/form/advanced', '/form/advanced', 0, 2, NULL, 'audit-outlined', 0, NULL, 1, 2, '2021-02-03 09:03:56', '2023-11-25 14:57:07');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (143, 140, '分步表单', '/form/step', '/form/step', 0, 3, NULL, 'one-to-one-outlined', 0, NULL, 1, 2, '2021-02-03 09:04:06', '2023-11-25 14:57:06');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (144, 0, '列表页面', '/list', NULL, 0, 94, NULL, 'table-outlined', 1, NULL, 1, 2, '2021-02-03 09:05:07', '2023-11-25 14:57:04');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (145, 144, '基础列表', '/list/basic', '/list/basic', 0, 1, NULL, 'table-outlined', 0, NULL, 1, 2, '2021-02-03 09:05:10', '2023-11-25 14:57:03');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (146, 144, '复杂列表', '/list/advanced', '/list/advanced', 0, 2, NULL, 'profile-outlined', 0, NULL, 1, 2, '2021-02-03 09:05:26', '2023-11-25 14:56:55');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (147, 144, '卡片列表', '/list/card', '/list/card', 0, 3, NULL, 'appstore-outlined', 0, NULL, 1, 2, '2021-02-03 09:05:30', '2023-11-25 14:56:52');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (148, 147, '项目列表', '/list/card/project', '/list/card/project', 0, 1, NULL, 'appstore-outlined', 0, NULL, 1, 2, '2021-02-03 09:06:35', '2023-11-25 14:56:50');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (149, 147, '应用列表', '/list/card/application', '/list/card/application', 0, 2, NULL, 'appstore-outlined', 0, NULL, 1, 2, '2021-02-03 09:06:39', '2023-11-25 14:56:49');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (150, 147, '文章列表', '/list/card/article', '/list/card/article', 0, 3, NULL, 'appstore-outlined', 0, NULL, 1, 2, '2021-02-03 09:06:48', '2023-11-25 14:56:47');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (151, 145, '添加用户', '/list/basic/add', '/list/basic/add', 0, 4, NULL, 'team-outlined', 1, '{\"active\": \"/list/basic\"}', 1, 2, '2021-02-03 09:05:26', '2023-11-25 14:57:01');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (152, 145, '修改用户', '/list/basic/edit', '/list/basic/edit', 0, 4, NULL, 'team-outlined', 1, '{\"active\": \"/list/basic\"}', 1, 2, '2021-02-03 09:05:26', '2023-11-25 14:57:00');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (153, 145, '用户详情', '/list/basic/details/:id', '/list/basic/details', 0, 4, NULL, 'team-outlined', 1, '{\"active\": \"/list/basic\"}', 1, 2, '2021-02-03 09:05:26', '2023-11-25 14:56:59');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (154, 0, '结果页面', '/result', NULL, 0, 95, NULL, 'check-circle-outlined', 1, NULL, 1, 2, '2021-02-03 09:07:33', '2023-11-25 14:56:44');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (155, 154, '成功页', '/result/success', '/result/success', 0, 1, NULL, 'check-circle-outlined', 0, NULL, 1, 2, '2021-02-03 09:07:40', '2023-11-25 14:56:42');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (156, 154, '失败页', '/result/fail', '/result/fail', 0, 2, NULL, 'close-circle-outlined', 0, NULL, 1, 2, '2021-02-03 09:07:41', '2023-11-25 14:56:41');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (157, 0, '异常页面', '/exception', NULL, 0, 96, NULL, 'warning-outlined', 1, NULL, 1, 2, '2021-02-03 09:08:44', '2023-11-25 14:56:39');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (158, 157, '403', '/exception/403', '/exception/403', 0, 1, NULL, 'exclamation-circle-outlined', 0, NULL, 1, 2, '2021-02-03 09:08:47', '2023-11-25 14:56:38');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (159, 157, '404', '/exception/404', '/exception/404', 0, 2, NULL, 'question-circle-outlined', 0, NULL, 1, 2, '2021-02-03 09:08:49', '2023-11-25 14:56:36');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (160, 157, '500', '/exception/500', '/exception/500', 0, 3, NULL, 'close-circle-outlined', 0, NULL, 1, 2, '2021-02-03 09:08:52', '2023-11-25 14:56:35');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (161, 0, '个人中心', '/user', NULL, 0, 97, NULL, 'control-outlined', 1, NULL, 0, 2, '2021-02-03 09:09:54', '2023-11-25 08:52:02');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (162, 161, '我的资料', '/user/profile', '/user/profile', 0, 1, NULL, 'user-outlined', 0, NULL, 0, 2, '2021-02-03 09:09:58', '2021-11-06 05:37:17');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (163, 161, '我的消息', '/user/message', '/user/message', 0, 2, NULL, 'sound-outlined', 0, NULL, 0, 2, '2021-02-03 09:10:03', '2021-11-06 05:37:19');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (164, 0, '扩展组件', '/extension', NULL, 0, 98, NULL, 'appstore-add-outlined', 1, NULL, 1, 2, '2021-02-03 09:10:52', '2023-11-25 14:56:28');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (165, 164, '标签组件', '/extension/tag', '/extension/tag', 0, 1, NULL, 'tag-outlined', 0, NULL, 1, 2, '2021-10-05 23:13:35', '2023-11-25 14:56:26');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (166, 164, '弹窗扩展', '/extension/dialog', '/extension/dialog', 0, 2, NULL, 'block-outlined', 0, NULL, 1, 2, '2021-10-05 23:32:12', '2023-11-25 14:56:25');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (167, 164, '文件列表', '/extension/file', '/extension/file', 0, 3, NULL, 'folder-outlined', 0, NULL, 1, 2, '2021-02-03 09:10:58', '2023-11-25 14:56:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (168, 164, '图片上传', '/extension/upload', '/extension/upload', 0, 4, NULL, 'picture-outlined', 0, NULL, 1, 2, '2021-02-03 09:10:58', '2023-11-25 14:56:21');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (169, 164, '拖拽排序', '/extension/dragsort', '/extension/dragsort', 0, 5, NULL, 'drag-outlined', 0, NULL, 1, 2, '2021-02-03 09:11:48', '2023-11-25 14:56:20');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (170, 164, '颜色选择', '/extension/color-picker', '/extension/color-picker', 0, 6, NULL, 'bg-colors-outlined', 0, NULL, 1, 2, '2021-10-05 23:16:39', '2023-11-25 14:56:19');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (171, 164, '城市选择', '/extension/regions', '/extension/regions', 0, 7, NULL, 'apartment-outlined', 0, NULL, 1, 2, '2021-10-05 23:25:15', '2023-11-25 14:56:18');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (172, 164, '打印插件', '/extension/printer', '/extension/printer', 0, 8, NULL, 'printer-outlined', 0, NULL, 1, 2, '2021-02-03 09:11:00', '2023-11-25 14:56:17');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (173, 164, 'excel插件', '/extension/excel', '/extension/excel', 0, 9, NULL, 'table-outlined', 0, NULL, 1, 2, '2021-02-03 09:11:03', '2023-11-25 14:56:15');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (174, 164, '滚动数字', '/extension/count-up', '/extension/count-up', 0, 10, NULL, 'ellipsis-outlined', 0, NULL, 1, 2, '2021-10-05 23:29:03', '2023-11-25 14:56:14');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (175, 164, '无限滚动', '/extension/infinite-scroll', '/extension/infinite-scroll', 0, 11, NULL, NULL, 0, NULL, 1, 2, '2021-10-11 04:21:45', '2022-07-21 05:27:21');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (176, 164, '表格下拉', '/extension/table-select', '/extension/table-select', 0, 12, NULL, 'table-outlined', 0, NULL, 1, 2, '2021-10-11 04:21:45', '2023-11-25 14:56:12');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (177, 164, '分割布局', '/extension/split-layout', '/extension/split-layout', 0, 13, NULL, NULL, 0, NULL, 1, 2, '2021-10-11 04:21:45', '2022-07-21 05:27:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (178, 164, '视频播放', '/extension/player', '/extension/player', 0, 14, NULL, 'youtube-outlined', 0, NULL, 1, 2, '2021-02-03 09:13:49', '2023-11-25 14:56:10');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (179, 164, '地图组件', '/extension/map', '/extension/map', 0, 15, NULL, 'environment-outlined', 0, NULL, 1, 2, '2021-02-03 09:11:49', '2023-11-25 14:56:09');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (180, 164, '二维码', '/extension/qr-code', '/extension/qr-code', 0, 16, NULL, 'qrcode-outlined', 0, NULL, 1, 2, '2021-10-05 23:29:56', '2023-11-25 14:56:08');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (181, 164, '条形码', '/extension/bar-code', '/extension/bar-code', 0, 17, NULL, 'barcode-outlined', 0, NULL, 1, 2, '2021-10-05 23:29:56', '2023-11-25 14:56:07');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (182, 164, '富文本框', '/extension/editor', '/extension/editor', 0, 18, NULL, 'font-size-outlined', 0, NULL, 1, 2, '2021-02-03 09:13:57', '2023-11-25 14:56:05');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (183, 164, 'markdown', '/extension/markdown', '/extension/markdown', 0, 19, NULL, 'picLeft-outlined', 0, NULL, 1, 2, '2021-10-11 04:21:45', '2023-11-25 14:56:03');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (184, 164, '仪表盘', '/extension/dashboard', '/extension/dashboard', 0, 20, NULL, 'appstore-outlined', 0, NULL, 1, 2, '2021-10-05 23:14:28', '2023-11-25 14:56:02');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (185, 164, '引导组件', '/extension/tour', '/extension/tour', 0, 21, NULL, 'appstore-outlined', 0, NULL, 1, 2, '2021-10-05 23:18:35', '2023-11-25 14:56:01');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (186, 164, '水印组件', '/extension/watermark', '/extension/watermark', 0, 22, NULL, 'appstore-outlined', 0, NULL, 1, 2, '2021-02-03 09:10:55', '2023-11-25 14:56:00');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (187, 164, '分割面板', '/extension/split', '/extension/split', 0, 23, NULL, 'appstore-outlined', 0, NULL, 1, 2, '2021-02-03 09:10:55', '2023-11-25 14:55:58');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (188, 0, '常用实例', '/example', NULL, 0, 99, NULL, 'compass-outlined', 1, NULL, 1, 2, '2021-02-03 09:15:01', '2023-11-25 14:55:57');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (189, 188, '表格实例', '/example/table', '/example/table', 0, 1, NULL, 'table-outlined', 0, NULL, 1, 2, '2021-10-07 10:26:55', '2023-11-25 14:55:55');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (190, 188, '菜单徽章', '/example/menu-badge', '/example/menu-badge', 0, 5, NULL, 'appstore-outlined', 0, NULL, 1, 2, '2021-02-03 09:05:26', '2023-11-25 14:55:50');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (191, 188, '内嵌页面', '/example/eleadmin', 'https://www.eleadmin.com', 0, 2, NULL, 'link-outlined', 0, NULL, 1, 2, '2021-05-21 23:11:57', '2023-11-25 14:55:54');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (192, 188, '内嵌文档', '/example/eleadmin-doc', 'https://www.eleadmin.com/doc/eleadminpro/', 0, 3, NULL, 'link-outlined', 0, NULL, 1, 2, '2021-05-21 23:11:57', '2023-11-25 14:55:53');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (193, 188, '批量选择', '/example/choose', '/example/choose', 0, 4, NULL, 'check-square-outlined', 0, NULL, 1, 2, '2021-02-03 09:15:11', '2023-11-25 14:55:51');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (194, 188, '案卷调整', '/example/document', '/example/document', 0, 6, NULL, 'interaction-outlined', 0, NULL, 1, 2, '2021-02-03 09:15:03', '2023-11-25 14:55:48');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (195, 188, '预留1', NULL, NULL, 0, 7, NULL, NULL, 0, NULL, 1, 2, '2021-10-05 23:20:35', '2022-07-21 05:26:59');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (196, 188, '预留2', NULL, NULL, 0, 8, NULL, NULL, 0, NULL, 1, 2, '2021-10-11 04:21:12', '2022-07-21 05:27:01');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (197, 188, '预留3', NULL, NULL, 0, 9, NULL, NULL, 0, NULL, 1, 2, '2021-10-11 04:21:12', '2022-07-21 05:27:02');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (198, 188, '预留4', NULL, NULL, 0, 10, NULL, NULL, 0, NULL, 1, 2, '2021-10-11 04:21:12', '2022-07-21 05:27:03');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (199, 0, '获取授权', 'https://eleadmin.com/goods/9', NULL, 0, 9, NULL, 'sketch-outlined', 1, '{\"modal\": true}', 1, 2, '2021-02-03 09:15:18', '2023-11-25 08:51:50');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (400, 0, '商品管理', '/product', '', 0, 1, '', 'AppstoreOutlined', 0, '', 0, 2, '2023-11-25 04:04:59', '2023-11-25 04:04:59');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (401, 400, '商品列表', '/product/product', '/product/product', 0, 1, '', 'ProfileOutlined', 0, '', 0, 2, '2023-11-25 04:05:35', '2023-11-25 04:05:35');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (402, 401, '查询商品', '', '', 1, 1, 'product:product:list', '', 0, '', 0, 2, '2023-11-25 04:06:03', '2023-11-25 04:06:03');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (403, 401, '添加商品', '', '', 1, 2, 'product:product:save', '', 0, '', 0, 2, '2023-11-25 04:06:27', '2023-11-25 04:06:27');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (404, 401, '修改商品', '', '', 1, 3, 'product:product:update', '', 0, '', 0, 2, '2023-11-25 04:06:56', '2023-11-25 04:06:56');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (405, 401, '删除商品', '', '', 1, 4, 'product:product:remove', '', 0, '', 0, 2, '2023-11-25 04:07:12', '2023-11-25 04:07:12');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (406, 400, '分类列表', '/product/classify', '/product/classify', 0, 0, '', 'ProfileOutlined', 0, '', 0, 2, '2023-11-25 04:36:01', '2023-11-25 04:36:01');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (407, 406, '查询分类', '', '', 1, 1, 'product:classify:list', '', 0, '', 0, 2, '2023-11-25 04:36:22', '2023-11-25 04:36:22');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (408, 406, '添加分类', '', '', 1, 2, 'product:classify:save', '', 0, '', 0, 2, '2023-11-25 04:36:41', '2023-11-25 04:36:41');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (409, 406, '修改分类', '', '', 1, 3, 'product:classify:update', '', 0, '', 0, 2, '2023-11-25 04:36:56', '2023-11-25 04:36:56');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (410, 406, '删除分类', '', '', 1, 4, 'product:classify:remove', '', 0, '', 0, 2, '2023-11-25 04:37:11', '2023-11-25 04:37:11');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (411, 0, '会员管理', '/member', '', 0, 90, '', 'IdcardOutlined', 0, '', 0, 2, '2023-11-25 15:02:38', '2023-12-11 20:56:19');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (412, 411, '用户列表', '/member/member', '/member/member', 0, 1, '', 'ProfileOutlined', 0, '', 0, 2, '2023-11-25 15:03:21', '2023-11-25 15:03:21');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (413, 412, '查询用户', '', '', 1, 1, 'member:member:list', '', 0, '', 0, 2, '2023-11-25 15:03:48', '2023-11-25 15:03:48');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (414, 412, '添加用户', '', '', 1, 2, 'member:member:save', '', 0, '', 0, 2, '2023-11-25 15:04:08', '2023-11-25 15:04:08');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (415, 412, '修改用户', '', '', 1, 3, 'member:member:update', '', 0, '', 0, 2, '2023-11-25 15:04:23', '2023-11-25 15:04:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (416, 412, '删除用户', '', '', 1, 4, 'member:member:remove', '', 0, '', 0, 2, '2023-11-25 15:04:37', '2023-11-25 15:04:37');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (421, 400, '卡密管理', '/product/card-secret', '/product/card-secret', 0, 3, '', 'AppstoreAddOutlined', 0, '', 0, 2, '2023-11-28 13:29:47', '2024-12-24 04:51:31');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (422, 421, '查询卡密', '', '', 1, 1, 'product:cardSecret:list', '', 0, '', 0, 2, '2023-11-28 13:30:21', '2023-11-28 13:30:21');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (423, 421, '添加卡密', '', '', 1, 2, 'product:cardSecret:save', '', 0, '', 0, 2, '2023-11-28 13:30:39', '2023-11-28 13:30:39');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (424, 421, '修改卡密', '', '', 1, 3, 'product:cardSecret:update', '', 0, '', 0, 2, '2023-11-28 13:30:53', '2023-11-28 13:30:53');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (425, 421, '删除卡密', '', '', 1, 4, 'product:cardSecret:remove', '', 0, '', 0, 2, '2023-11-28 13:31:09', '2023-11-28 13:31:09');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (426, 0, '内容管理', '/content', '', 0, 5, '', 'PicLeftOutlined', 0, '', 0, 2, '2023-10-15 03:06:16', '2024-01-14 21:30:44');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (427, 426, '类别管理', '/content/article-category', '/content/article-category', 0, 1, '', 'ProfileOutlined', 0, '', 0, 2, '2023-10-15 03:09:46', '2023-12-07 08:00:03');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (428, 426, '文章管理', '/content/article', '/content/article', 0, 3, '', 'ProfileOutlined', 0, '', 0, 2, '2023-10-15 03:10:24', '2023-12-07 07:55:48');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (429, 426, '添加文章', '/content/article/add', '/content/article/add', 0, 2, '', 'AppstoreAddOutlined', 0, '', 1, 2, '2023-10-15 03:11:22', '2025-01-24 05:47:41');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (430, 427, '查询类别', '', '', 1, 1, 'content:articleCategory:list', '', 0, '', 0, 2, '2023-10-15 03:15:19', '2023-12-07 07:57:17');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (431, 427, '添加类别', '', '', 1, 2, 'content:articleCategory:save', '', 0, '', 0, 2, '2023-10-15 03:15:36', '2023-12-07 07:57:19');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (432, 427, '修改类别', '', '', 1, 3, 'content:articleCategory:update', '', 0, '', 0, 2, '2023-10-15 03:15:52', '2023-12-07 07:57:20');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (433, 427, '删除类别', '', '', 1, 4, 'content:articleCategory:remove', '', 0, '', 0, 2, '2023-10-15 03:16:10', '2023-12-07 07:57:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (434, 429, '添加文章', '', '', 1, 1, 'content:article:save', '', 0, '', 1, 2, '2023-10-15 03:16:28', '2025-01-24 05:47:38');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (435, 428, '查询文章', '', '', 1, 1, 'content:article:list', '', 0, '', 0, 2, '2023-10-15 03:16:42', '2023-12-07 07:56:37');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (436, 428, '添加文章', '', '', 1, 2, 'content:article:save', '', 0, '', 0, 2, '2023-10-15 03:17:08', '2023-12-07 07:56:39');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (437, 428, '修改文章', '', '', 1, 3, 'content:article:update', '', 0, '', 0, 2, '2023-10-15 03:17:22', '2023-12-07 07:56:41');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (438, 428, '删除文章', '', '', 1, 4, 'content:article:remove', '', 0, '', 0, 2, '2023-10-15 03:17:33', '2023-12-07 07:56:44');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (439, 0, '网站管理', '/settings', '', 0, 91, '', 'BankOutlined', 0, '', 0, 2, '2023-12-11 20:56:09', '2024-01-14 21:31:20');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (440, 439, '商店设置', '/settings/store-setting', '/settings/store-setting', 0, 1, '', 'ControlOutlined', 0, '', 0, 2, '2023-12-11 20:57:29', '2023-12-16 06:15:35');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (441, 440, '查询设置', '', '', 1, 1, 'settings:storeSetting:list', '', 0, '', 0, 2, '2023-12-11 20:57:54', '2023-12-25 16:59:53');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (442, 440, '添加设置', '', '', 1, 2, 'settings:storeSetting:save', '', 0, '', 0, 2, '2023-12-11 20:58:19', '2023-12-25 16:59:56');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (443, 440, '修改设置', '', '', 1, 3, 'settings:storeSetting:update', '', 0, '', 0, 2, '2023-12-11 20:58:38', '2023-12-25 17:00:05');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (444, 440, '删除设置', '', '', 1, 4, 'settings:storeSetting:remove', '', 0, '', 0, 2, '2023-12-11 20:58:55', '2023-12-25 16:59:59');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (445, 0, '收益管理', '/income', '', 0, 2, '', 'ProfileOutlined', 0, '', 0, 2, '2023-12-16 05:10:29', '2024-01-14 21:30:29');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (446, 445, '订单管理', '/income/orders', '/income/orders', 0, 1, '', 'ProfileOutlined', 0, '', 0, 2, '2023-12-16 05:11:18', '2023-12-16 05:11:18');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (447, 446, '查询订单', '', '', 1, 1, 'income:orders:list', '', 0, '', 0, 2, '2023-12-16 05:12:14', '2023-12-16 05:12:14');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (448, 446, '添加订单', '', '', 1, 2, 'income:orders:save', '', 0, '', 0, 2, '2023-12-16 05:12:31', '2023-12-16 05:12:31');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (449, 446, '修改订单', '', '', 1, 3, 'income:orders:update', '', 0, '', 0, 2, '2023-12-16 05:12:49', '2023-12-16 05:12:49');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (450, 446, '删除订单', '', '', 1, 4, 'income:orders:remove', '', 0, '', 0, 2, '2023-12-16 05:13:03', '2023-12-16 05:13:03');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (451, 439, '支付渠道', '/settings/pay-config', '/settings/pay-config', 0, 2, '', 'BlockOutlined', 0, '', 0, 2, '2023-12-16 06:16:09', '2023-12-16 06:16:09');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (452, 451, '查询支付配置', '', '', 1, 1, 'settings:payConfig:list', '', 0, '', 0, 2, '2023-12-16 06:16:50', '2023-12-16 06:16:50');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (453, 451, '添加支付配置', '', '', 1, 2, 'settings:payConfig:save', '', 0, '', 0, 2, '2023-12-16 06:17:08', '2023-12-16 06:17:08');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (454, 451, '修改支付配置', '', '', 1, 3, 'settings:payConfig:update', '', 0, '', 0, 2, '2023-12-16 06:17:46', '2023-12-16 06:17:46');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (455, 451, '删除支付配置', '', '', 1, 4, 'settings:payConfig:remove', '', 0, '', 0, 2, '2023-12-16 06:17:59', '2023-12-16 06:17:59');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (460, 0, '营销管理', '/marketing', '', 0, 3, '', 'ApartmentOutlined', 0, '', 0, 2, '2024-01-14 21:24:09', '2024-01-14 21:24:09');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (461, 460, '卡券管理', '/marketing/coupon', '/marketing/coupon', 0, 2, '', 'BlockOutlined', 0, '', 0, 2, '2024-01-14 21:24:40', '2024-01-23 15:50:52');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (462, 461, '查询优惠券', '', '', 1, 1, 'marketing:coupon:list', '', 0, '', 0, 2, '2024-01-14 21:25:11', '2024-01-14 21:25:11');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (463, 461, '添加优惠券', '', '', 1, 2, 'marketing:coupon:save', '', 0, '', 0, 2, '2024-01-14 21:25:26', '2024-01-14 21:25:26');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (464, 461, '修改优惠券', '', '', 1, 3, 'marketing:coupon:update', '', 0, '', 0, 2, '2024-01-14 21:25:43', '2024-01-14 21:25:43');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (465, 461, '删除优惠券', '', '', 1, 4, 'marketing:coupon:remove', '', 0, '', 0, 2, '2024-01-14 21:25:59', '2024-01-14 21:25:59');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (466, 411, '余额记录', '/member/money-record', '/member/money-record', 0, 2, '', 'ProfileOutlined', 0, '', 0, 2, '2023-11-25 15:03:21', '2024-01-16 11:42:19');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (467, 466, '查询余额记录', '', '', 1, 1, 'income:moneyRecord:list', '', 0, '', 0, 2, '2023-11-25 15:03:48', '2023-11-25 15:03:48');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (468, 466, '添加余额记录', '', '', 1, 2, 'income:moneyRecord:save', '', 0, '', 0, 2, '2023-11-25 15:04:08', '2023-11-25 15:04:08');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (469, 466, '修改余额记录', '', '', 1, 3, 'income:moneyRecord:update', '', 0, '', 0, 2, '2023-11-25 15:04:23', '2023-11-25 15:04:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (470, 466, '删除余额记录', '', '', 1, 4, 'income:moneyRecord:remove', '', 0, '', 0, 2, '2023-11-25 15:04:37', '2023-11-25 15:04:37');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (471, 411, '提现记录', '/member/withdraw-record', '/member/withdraw-record', 0, 3, '', 'ProfileOutlined', 0, '', 0, 2, '2023-11-25 15:03:21', '2024-01-16 11:42:26');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (472, 471, '查询提现记录', '', '', 1, 1, 'member:withdrawRecord:list', '', 0, '', 0, 2, '2023-11-25 15:03:48', '2024-01-16 11:32:42');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (473, 471, '添加提现记录', '', '', 1, 2, 'member:withdrawRecord:save', '', 0, '', 0, 2, '2023-11-25 15:04:08', '2024-01-16 11:32:46');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (474, 471, '修改提现记录', '', '', 1, 3, 'member:withdrawRecord:update', '', 0, '', 0, 2, '2023-11-25 15:04:23', '2024-01-16 11:32:49');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (475, 471, '删除提现记录', '', '', 1, 4, 'member:withdrawRecord:remove', '', 0, '', 0, 2, '2023-11-25 15:04:37', '2024-01-16 11:32:54');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (476, 445, '充值订单', '/income/recharge-record', '/income/recharge-record', 0, 2, '', 'ProfileOutlined', 0, '', 0, 2, '2023-12-16 05:11:18', '2024-01-16 11:58:18');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (477, 476, '查询充值订单', '', '', 1, 1, 'income:rechargeRecord:list', '', 0, '', 0, 2, '2023-12-16 05:12:14', '2023-12-16 05:12:14');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (478, 476, '添加充值订单', '', '', 1, 2, 'income:rechargeRecord:save', '', 0, '', 0, 2, '2023-12-16 05:12:31', '2023-12-16 05:12:31');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (479, 476, '修改充值订单', '', '', 1, 3, 'income:rechargeRecord:update', '', 0, '', 0, 2, '2023-12-16 05:12:49', '2023-12-16 05:12:49');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (480, 476, '删除充值订单', '', '', 1, 4, 'income:rechargeRecord:remove', '', 0, '', 0, 2, '2023-12-16 05:13:03', '2023-12-16 05:13:03');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (481, 460, '代理套餐', '/marketing/agent-package', '/marketing/agent-package', 0, 1, '', 'ProfileOutlined', 0, '', 0, 2, '2023-12-16 05:11:18', '2024-01-20 00:44:52');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (482, 481, '查询代理套餐', '', '', 1, 1, 'marketing:agentPackage:list', '', 0, '', 0, 2, '2023-12-16 05:12:14', '2023-12-16 05:12:14');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (483, 481, '添加代理套餐', '', '', 1, 2, 'marketing:agentPackage:save', '', 0, '', 0, 2, '2023-12-16 05:12:31', '2023-12-16 05:12:31');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (484, 481, '修改代理套餐', '', '', 1, 3, 'marketing:agentPackage:update', '', 0, '', 0, 2, '2023-12-16 05:12:49', '2023-12-16 05:12:49');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (485, 481, '删除代理套餐', '', '', 1, 4, 'marketing:agentPackage:remove', '', 0, '', 0, 2, '2023-12-16 05:13:03', '2023-12-16 05:13:03');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (486, 400, '卡密回收', '/product/card-secret-recycle', '/product/card-secret-recycle', 0, 5, '', 'BgColorsOutlined', 0, '', 0, 2, '2024-01-24 15:17:55', '2024-12-21 12:48:44');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (487, 128, '删除操作日志', '', '', 1, 2, 'sys:operation-record:remove', '', 0, '', 0, 2, '2024-12-19 14:13:23', '2024-12-19 14:13:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (488, 128, '查询操作日志', '', '', 1, 1, 'sys:operation-record:list', '', 0, '', 0, 2, '2024-12-19 14:13:44', '2024-12-19 14:13:51');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (489, 127, '查看登陆日志', '', '', 1, 1, 'sys:login-record:list', '', 0, '', 0, 2, '2024-12-19 14:26:32', '2024-12-19 14:26:32');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (490, 127, '删除登陆日志', '', '', 1, 2, 'sys:login-record:remove', '', 0, '', 0, 2, '2024-12-19 14:26:50', '2024-12-19 14:26:50');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (491, 460, '兑换码管理', '/marketing/voucher', '/marketing/voucher', 0, 3, '', 'BlockOutlined', 0, '', 0, 2, '2023-08-29 23:19:49', '2024-12-19 15:22:02');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (492, 491, '查询兑换码', '', '', 1, 1, 'marketing:voucher:list', '', 0, '', 0, 2, '2023-08-29 23:20:37', '2023-08-29 23:20:37');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (493, 491, '添加兑换码', '', '', 1, 2, 'marketing:voucher:save', '', 0, '', 0, 2, '2023-08-29 23:20:55', '2023-08-29 23:20:55');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (494, 491, '修改兑换码', '', '', 1, 3, 'marketing:voucher:update', '', 0, '', 0, 2, '2023-08-29 23:21:15', '2023-08-29 23:21:15');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (495, 491, '删除兑换码', '', '', 1, 4, 'marketing:voucher:remove', '', 0, '', 0, 2, '2023-08-29 23:21:30', '2023-08-29 23:21:30');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (496, 411, '会员订单', '/member/agent-orders', '/member/agent-orders', 0, 3, '', 'ProfileOutlined', 0, '', 0, 2, '2024-12-20 09:10:06', '2024-12-20 09:38:22');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (497, 496, '查询会员订单', '', '', 1, 1, 'income:agentOrders:list', '', 0, '', 0, 2, '2024-12-20 09:10:37', '2024-12-20 09:10:37');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (498, 496, '添加会员订单', '', '', 1, 2, 'income:agentOrders:save', '', 0, '', 0, 2, '2024-12-20 09:10:58', '2024-12-20 09:10:58');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (499, 496, '修改会员订单', '', '', 1, 3, 'income:agentOrders:update', '', 0, '', 0, 2, '2024-12-20 09:11:18', '2024-12-20 09:11:18');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (500, 496, '删除会员订单', '', '', 1, 4, 'income:agentOrders:remove', '', 0, '', 0, 2, '2024-12-20 09:11:33', '2024-12-20 09:11:33');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (501, 411, '返利管理', '/member/rebate-record', '/member/rebate-record', 0, 4, '', 'ApartmentOutlined', 0, '', 0, 2, '2024-12-20 11:43:39', '2024-12-20 11:43:39');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (502, 501, '查询返利', '', '', 1, 1, 'member:rebateRecord:list', '', 0, '', 0, 2, '2024-12-20 11:44:13', '2024-12-20 11:44:13');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (503, 501, '添加返利', '', '', 1, 2, 'member:rebateRecord:save', '', 0, '', 0, 2, '2024-12-20 11:44:33', '2024-12-20 11:44:33');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (504, 501, '修改返利', '', '', 1, 3, 'member:rebateRecord:update', '', 0, '', 0, 2, '2024-12-20 11:44:49', '2024-12-20 11:44:49');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (505, 501, '删除返利', '', '', 1, 4, 'member:rebateRecord:remove', '', 0, '', 0, 2, '2024-12-20 11:45:08', '2024-12-20 11:45:08');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (506, 400, '筛卡管理', '/product/screen-secret-card', '/product/screen-secret-card', 0, 4, '', 'QrcodeOutlined', 0, '', 0, 2, '2024-12-21 12:48:35', '2024-12-24 04:51:35');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (507, 0, '统计面板', '/dashboard/analysis', '/dashboard/analysis', 0, 0, '', 'DashboardOutlined', 0, '', 0, 2, '2024-12-26 01:12:33', '2024-12-26 01:13:05');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (508, 412, '查看邀请用户', '', '', 1, 5, 'member:memberRelation:list', '', 0, '', 0, 2, '2024-12-30 11:22:21', '2024-12-30 11:22:21');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (509, 412, '添加邀请用户', '', '', 1, 6, 'member:memberRelation:save', '', 0, '', 0, 2, '2024-12-30 11:22:37', '2024-12-30 11:22:37');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (510, 412, '修改邀请用户', '', '', 1, 7, 'member:memberRelation:update', '', 0, '', 0, 2, '2024-12-30 11:23:06', '2024-12-30 11:23:06');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (511, 412, '删除邀请用户', '', '', 1, 8, 'member:memberRelation:remove', '', 0, '', 0, 2, '2024-12-30 11:23:23', '2024-12-30 11:23:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (512, 426, '轮播图管理', '/content/carousel', '/content/carousel', 0, 2, '', 'PicLeftOutlined', 0, '', 0, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (513, 512, '查询轮播图', '', '', 1, 1, 'content:carousel:list', '', 0, '', 0, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (514, 512, '添加轮播图', '', '', 1, 2, 'content:carousel:save', '', 0, '', 0, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (515, 512, '修改轮播图', '', '', 1, 3, 'content:carousel:update', '', 0, '', 0, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_menu` (`menu_id`, `parent_id`, `title`, `path`, `component`, `menu_type`, `sort_number`, `authority`, `icon`, `hide`, `meta`, `deleted`, `tenant_id`, `create_time`, `update_time`) VALUES (516, 512, '删除轮播图', '', '', 1, 4, 'content:carousel:remove', '', 0, '', 0, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (338, 6, 140, 2, '2022-07-30 02:14:00', '2022-07-30 02:14:00');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (339, 6, 141, 2, '2022-07-30 02:14:00', '2022-07-30 02:14:00');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (340, 6, 142, 2, '2022-07-30 02:14:00', '2022-07-30 02:14:00');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (341, 6, 143, 2, '2022-07-30 02:14:00', '2022-07-30 02:14:00');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1790, 5, 137, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1791, 5, 136, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1792, 5, 138, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1793, 5, 101, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1794, 5, 102, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1795, 5, 103, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1796, 5, 104, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1797, 5, 105, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1798, 5, 106, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1799, 5, 133, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1800, 5, 107, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1801, 5, 108, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1802, 5, 109, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1803, 5, 110, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1804, 5, 111, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1805, 5, 112, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1806, 5, 113, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1807, 5, 114, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1808, 5, 115, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1809, 5, 116, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1810, 5, 122, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1811, 5, 123, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1812, 5, 124, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1813, 5, 125, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1814, 5, 126, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1815, 5, 117, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1816, 5, 118, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1817, 5, 119, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1818, 5, 120, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1819, 5, 121, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1820, 5, 129, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1821, 5, 130, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1822, 5, 131, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1823, 5, 132, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1824, 5, 127, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1825, 5, 128, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1826, 5, 134, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1827, 5, 135, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1828, 5, 191, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1829, 5, 188, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1830, 5, 192, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (1831, 5, 199, 2, '2023-06-16 23:25:12', '2023-06-16 23:25:12');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4473, 4, 507, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4474, 4, 400, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4475, 4, 406, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4476, 4, 407, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4477, 4, 408, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4478, 4, 409, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4479, 4, 410, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4480, 4, 401, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4481, 4, 402, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4482, 4, 403, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4483, 4, 404, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4484, 4, 405, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4489, 4, 421, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4490, 4, 422, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4491, 4, 423, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4492, 4, 424, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4493, 4, 425, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4494, 4, 506, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4495, 4, 486, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4496, 4, 445, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4497, 4, 446, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4498, 4, 447, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4499, 4, 448, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4500, 4, 449, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4501, 4, 450, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4502, 4, 476, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4503, 4, 477, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4504, 4, 478, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4505, 4, 479, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4506, 4, 480, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4507, 4, 460, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4508, 4, 481, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4509, 4, 482, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4510, 4, 483, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4511, 4, 484, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4512, 4, 485, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4513, 4, 461, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4514, 4, 462, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4515, 4, 463, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4516, 4, 464, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4517, 4, 465, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4518, 4, 491, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4519, 4, 492, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4520, 4, 493, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4521, 4, 494, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4522, 4, 495, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4523, 4, 426, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4524, 4, 427, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4525, 4, 430, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4526, 4, 431, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4527, 4, 432, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4528, 4, 433, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4529, 4, 429, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4530, 4, 434, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4531, 4, 428, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4532, 4, 435, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4533, 4, 436, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4534, 4, 437, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4535, 4, 438, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4536, 4, 411, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4537, 4, 412, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4538, 4, 413, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4539, 4, 414, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4540, 4, 415, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4541, 4, 416, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4542, 4, 508, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4543, 4, 509, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4544, 4, 510, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4545, 4, 511, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4546, 4, 466, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4547, 4, 467, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4548, 4, 468, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4549, 4, 469, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4550, 4, 470, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4551, 4, 471, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4552, 4, 472, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4553, 4, 473, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4554, 4, 474, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4555, 4, 475, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4556, 4, 496, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4557, 4, 497, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4558, 4, 498, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4559, 4, 499, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4560, 4, 500, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4561, 4, 501, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4562, 4, 502, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4563, 4, 503, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4564, 4, 504, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4565, 4, 505, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4566, 4, 439, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4567, 4, 440, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4568, 4, 441, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4569, 4, 442, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4570, 4, 443, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4571, 4, 444, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4576, 4, 451, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4577, 4, 452, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4578, 4, 453, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4579, 4, 454, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4580, 4, 455, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4581, 4, 101, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4582, 4, 102, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4583, 4, 103, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4584, 4, 104, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4585, 4, 105, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4586, 4, 106, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4587, 4, 133, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4588, 4, 107, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4589, 4, 108, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4590, 4, 109, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4591, 4, 110, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4592, 4, 111, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4593, 4, 112, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4594, 4, 113, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4595, 4, 114, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4596, 4, 115, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4597, 4, 116, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4598, 4, 122, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4599, 4, 123, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4600, 4, 124, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4601, 4, 125, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4602, 4, 126, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4603, 4, 117, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4604, 4, 118, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4605, 4, 119, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4606, 4, 120, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4607, 4, 121, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4608, 4, 129, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4609, 4, 130, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4610, 4, 131, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4611, 4, 132, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4612, 4, 127, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4613, 4, 489, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4614, 4, 490, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4615, 4, 128, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4616, 4, 488, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4617, 4, 487, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4618, 4, 134, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4619, 4, 135, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4620, 4, 161, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4621, 4, 162, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4622, 4, 163, 2, '2024-12-30 11:23:32', '2024-12-30 11:23:32');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4623, 4, 512, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4624, 4, 513, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4625, 4, 514, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4626, 4, 515, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_role_menu` (`id`, `role_id`, `menu_id`, `tenant_id`, `create_time`, `update_time`) VALUES (4627, 4, 516, 2, '2026-11-22 23:18:23', '2026-11-22 23:18:23');
INSERT IGNORE INTO `sys_user_role` (`id`, `user_id`, `role_id`, `tenant_id`, `create_time`, `update_time`) VALUES (14, 14, 4, 2, '2021-05-22 03:23:41', '2023-02-07 22:20:33');
INSERT IGNORE INTO `sys_dictionary` (`dict_id`, `dict_code`, `dict_name`, `sort_number`, `comments`, `deleted`, `create_time`, `update_time`) VALUES (1, 'sex', '性别', 1, NULL, 0, '2020-03-16 01:04:39', '2022-03-12 11:46:15');
INSERT IGNORE INTO `sys_dictionary` (`dict_id`, `dict_code`, `dict_name`, `sort_number`, `comments`, `deleted`, `create_time`, `update_time`) VALUES (2, 'organization_type', '机构类型', 2, NULL, 0, '2020-03-16 12:32:36', '2022-03-12 11:46:17');
INSERT IGNORE INTO `sys_dictionary_data` (`dict_data_id`, `dict_id`, `dict_data_code`, `dict_data_name`, `sort_number`, `comments`, `deleted`, `create_time`, `update_time`) VALUES (1, 1, '1', '男', 1, NULL, 0, '2020-03-16 01:07:28', '2022-03-12 11:46:24');
INSERT IGNORE INTO `sys_dictionary_data` (`dict_data_id`, `dict_id`, `dict_data_code`, `dict_data_name`, `sort_number`, `comments`, `deleted`, `create_time`, `update_time`) VALUES (2, 1, '2', '女', 2, NULL, 0, '2020-03-16 01:07:41', '2022-03-12 11:46:25');
INSERT IGNORE INTO `sys_dictionary_data` (`dict_data_id`, `dict_id`, `dict_data_code`, `dict_data_name`, `sort_number`, `comments`, `deleted`, `create_time`, `update_time`) VALUES (3, 2, '1', '公司', 1, NULL, 0, '2020-03-16 12:34:32', '2022-03-12 11:46:27');
INSERT IGNORE INTO `sys_dictionary_data` (`dict_data_id`, `dict_id`, `dict_data_code`, `dict_data_name`, `sort_number`, `comments`, `deleted`, `create_time`, `update_time`) VALUES (4, 2, '2', '子公司', 2, NULL, 0, '2020-03-16 12:35:02', '2022-03-12 11:46:28');
INSERT IGNORE INTO `sys_dictionary_data` (`dict_data_id`, `dict_id`, `dict_data_code`, `dict_data_name`, `sort_number`, `comments`, `deleted`, `create_time`, `update_time`) VALUES (5, 2, '3', '部门', 3, NULL, 0, '2020-03-16 12:35:18', '2022-03-12 11:46:30');
INSERT IGNORE INTO `sys_dictionary_data` (`dict_data_id`, `dict_id`, `dict_data_code`, `dict_data_name`, `sort_number`, `comments`, `deleted`, `create_time`, `update_time`) VALUES (6, 2, '4', '小组', 4, NULL, 0, '2020-03-16 12:35:36', '2022-03-12 11:46:31');
INSERT IGNORE INTO `sys_pay_config` (`id`, `name`, `driver`, `config`, `comment`, `sort_number`, `status`, `is_desktop`, `is_mobile`, `is_product`, `is_balance`, `is_member`, `min_limit`, `max_limit`, `tenant_id`, `create_time`, `update_time`) VALUES (1, '余额支付', 'balance', 'null', '钱包余额', 1, 1, 1, 1, 1, 0, 1, NULL, NULL, 2, '2023-09-13 18:23:29', '2023-09-13 18:23:29');
INSERT IGNORE INTO `sys_store_setting` (`id`, `website_name`, `website_domain`, `favicon`, `keywords`, `description`, `website_icon`, `introduction`, `placard`, `is_dialog_message`, `dialog_message`, `rebate_ratio`, `rebate_count`, `withdraw_ratio`, `min_withdraw_amount`, `enable_crisp`, `crisp_website_id`, `customer_service_config`, `work_time_config`, `store_service_config`, `urgent_message`, `rebate_announcement`, `order_announcement`, `privacy`, `user_agreement`, `image_hosting_url`, `image_hosting_token`, `mail_host`, `mail_username`, `mail_password`, `mail_port`, `enable_mail`, `recharge_notice`, `member_benefits_json`, `member_benefits_description`, `help_description`, `card_store_url`, `is_agreement_enabled`, `agreement_content`, `tenant_id`, `create_time`, `update_time`) VALUES (1, '我的商城', '', '', '', '', '', '', '', 0, '', 0, 0, 0, 100.00, 0, NULL, '', '', '', '', '', '', '', '', NULL, NULL, NULL, NULL, NULL, 465, 0, '', NULL, '', '', NULL, 0, '', 2, NOW(), NOW());

SET FOREIGN_KEY_CHECKS = 1;
