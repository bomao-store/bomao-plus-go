# Bomao Plus 后端服务

> `bomao-plus-go` · 数字商品 / 卡密商城后端 API

基于 **Go + Gin + GORM + MySQL + Redis** 构建，同时提供管理后台接口、商城前台（会员）接口、支付回调、分销白标站点、上游采购与开放 API 等能力。

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-1.12-008ECF)
![GORM](https://img.shields.io/badge/GORM-1.31-00ADD8)
![MySQL](https://img.shields.io/badge/MySQL-8.0-4479A1?logo=mysql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)

## 配套项目

| 项目 | 说明 |
| --- | --- |
| [bomao-plus-admin-template](https://github.com/bomao-store/bomao-plus-admin-template) | Vue 3 管理后台（构建后可内嵌进本服务） |
| [bomao-plus-nuxt4](https://github.com/bomao-store/bomao-plus-nuxt4) | Nuxt 4 商城前台（会员端 / 店铺页面） |

## 功能特性

### 商品与卡密
- 商品管理：分类、上下架、批量复制、热门推荐、唯一链接、批发/自定义输入配置
- 多规格 SKU：规格组、规格值、SKU 价格/库存/成本价，旧分类数据自动迁移
- 卡密管理：卡密池、导入导出、抛卡/回收站、批量操作、状态管理
- 自动发卡：支付成功后自动分配卡密并写入订单
- 实物发货：`shippingType=2`，下单校验收货信息，后台填写物流单号
- 商品代理价：支持为商品配置独立的代理价格

### 订单与支付
- 订单：创建、支付状态检测、发货、掉单补发、退款、催发货、清理未支付订单
- 下单锁库存：未支付订单按下单时配置的锁单时长占用库存，超时或订单删除时自动释放
- 充值：余额充值、充值记录、状态检测、清理未支付
- 会员资金：余额变动、返利记录、提现申请/审核/打款、佣金划转余额
- 6 家支付驱动：支付宝、易支付、Epusdt、Cryptomus、TokenPay、XunhuPay
- 3 类支付回调：商品订单、余额充值、代理开通；支持验签、金额校验、重复回调处理

### 会员与营销
- 会员邮箱验证码登录 / 自动注册，邀请码与邀请关系
- 返利比例、返利金额、消费金额、代理身份与套餐到期
- 代理套餐、代理订单、产品代理价格
- 优惠券、兑换码（含卡密兑换算术验证码）
- 全局功能开关：会员、邀请返利、卡密兑换、分销、开放 API

### 分销白标站点
- 分销商申请、审核、停用/恢复、运营配置
- 分销域名：系统子域 / 自定义域、审核、主域设置、验证状态
- 站点配置：站点名称、主题色等白标信息
- 商品定价策略：SKU 配置 → 商品配置 → 分销商默认加价 → 平台价
- 分销账本、余额账户、利润结算、提现申请与打款
- 前台通过 `X-Site-Host` 识别分销域名并加载对应站点配置

### 上游对接与开放 API
- 上游站点连接：Ping 测试、状态管理、加价重算
- 商品映射：单个/批量/按分类导入、同步、启停、删除
- 采购单：自动创建、提交、轮询、重试、取消、交付内容下载
- 对账：发起对账、任务与明细、差异处理
- API 凭证：会员申请、重置、启停，后台审核
- 开放上游 API：`/api/v1/upstream/*`，HMAC-SHA256 签名鉴权，支持 Ping、分类、商品、下单、查询、取消、回调
- 密钥使用 AES-256-GCM 加密存储

### 内容与运营
- 文章与文章分类、首页轮播图
- 统计面板：销售、充值、会员排行、商品排行
- AI 润色：基于 DeepSeek，支持商品与文章字段
- IndexNow：批量提交 Bing / Yandex / Naver，支持主站与分销域名、定时/间隔执行、运行记录

### 系统管理
- RBAC：用户、角色、菜单、角色菜单、组织机构、字典与字典数据
- 登录日志、操作日志（敏感字段脱敏、异步写入）
- 邮件发送（SMTP SSL/STARTTLS）、登录/订单邮件模板
- 文件管理：上传、Base64 上传、缩略图、下载、批量删除
- Excel 用户导入、卡密导出

### 基础设施能力
- 双 Token 体系：后台 Token 与会员 Token 相互独立
- JWT 自动续期：剩余有效期低于阈值时通过响应头下发新 Token
- 多租户：默认租户 2，核心查询显式租户过滤
- 逻辑删除、雪花 ID、BCrypt 密码、Redis 缓存与分布式锁
- 后台定时任务：套餐到期、分销结算、采购轮询、IndexNow 调度
- 内嵌管理后台 SPA：Go 二进制直接托管前端构建产物
- 幂等启动迁移：空库自动初始化，增量表结构自动补齐

## 技术栈

| 类别 | 技术 |
| --- | --- |
| 语言 | Go 1.27 |
| Web 框架 | Gin 1.12 |
| ORM | GORM 1.31（MySQL 驱动） |
| 数据库 | MySQL 8.0（utf8mb4） |
| 缓存 | Redis 7（验证码、计数、分布式锁） |
| 认证 | JWT HS256（后台 / 会员双 Token）、BCrypt |
| 金额 | shopspring/decimal |
| 文件 | 本地磁盘存储、imaging 缩略图、mimetype 内容探测 |
| 文档 | Excel（excelize）、SMTP 邮件 |
| 内嵌前端 | `//go:embed internal/adminui/dist` |

## 项目结构

```text
bomao-plus-go/
├── cmd/server/            # 进程入口（-env-file、-migrate）
├── internal/
│   ├── adminui/           # 内嵌管理后台 SPA（dist/）
│   ├── ai/                # DeepSeek OpenAI 兼容客户端
│   ├── app/               # 配置、基础设施、HTTP 服务装配
│   ├── cache/             # Redis 验证码、计数、SETNX 锁
│   ├── config/            # 环境变量 / .env 配置加载
│   ├── handler/           # HTTP handler（通用 CRUD + 领域接口）
│   ├── idgen/             # 雪花 ID
│   ├── indexnow/          # IndexNow 服务、调度与客户端
│   ├── integration/       # 上游采购、下游开放 API、签名与对账
│   ├── mailer/            # SMTP 发送与邮件模板
│   ├── middleware/        # 鉴权、权限、操作日志、CORS、Recovery
│   ├── model/             # GORM 实体、Java 兼容类型、常量
│   ├── payment/           # 6 家支付驱动与签名/回调
│   ├── repo/              # 数据库连接、查询、迁移、init.sql
│   ├── router/            # 路由表、路由解析与一致性测试
│   ├── security/          # JWT、BCrypt、验证码
│   ├── service/           # 业务逻辑与实体元数据
│   ├── storage/           # 本地文件、图片校验、缩略图、PDF 转换
│   ├── web/               # 统一响应、分页、动态查询、principal
│   └── worker/            # 后台定时任务
├── migrations/            # 增量迁移 SQL（供手工部署/审阅）
├── tools/                 # 路由/权限/实体文档生成脚本
├── testdata/              # Java 路由基线 java_routes.json
├── docs/                  # permissions.md、entities.md
├── upload/                # 本地上传目录（不入库）
├── .env.example           # 环境变量示例
├── .dockerignore
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

## 快速开始

### 环境要求

- Go 1.27+
- MySQL 8.0+
- Redis 7+（验证码、缓存与分布式锁依赖；启动时 Redis 不可用仅告警，不会阻止服务启动）

### 1. 准备数据库

创建数据库（默认字符集 `utf8mb4`）：

```sql
CREATE DATABASE `buykjzh-server` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

首次连接空库时，服务会自动执行内嵌的 `internal/repo/init.sql` 完成建表与种子数据初始化；已有库则只执行幂等的增量迁移。

### 2. 配置环境变量

复制 `.env.example` 为 `.env`，并按实际环境填写（至少包含以下配置）：

```dotenv
SERVER_PORT=8081
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=buykjzh-server
DB_USERNAME=root
DB_PASSWORD=your-password
REDIS_ADDR=127.0.0.1:6379

# 必填：后台 / 会员 JWT 密钥
TOKEN_KEY=change-me
ORDER_TOKEN_KEY=change-me-too

# 可选：首次初始化时覆盖 admin 密码（仅生效一次）
ADMIN_INIT_PASSWORD=your-admin-password
```

默认管理员账号为 `admin`；初始密码见 `internal/repo/init.sql` 注释，或在首次启动前通过 `ADMIN_INIT_PASSWORD` 指定。

### 3. 启动服务

```bash
# 下载依赖
go mod download

# 运行（带 .env）
go run ./cmd/server -env-file .env
# 或
make run
```

服务默认监听 `http://localhost:8081`。启动后可访问：

- API 前缀：`http://localhost:8081/api`
- 内嵌管理后台：`http://localhost:8081/`（非 `/api` 的 GET/HEAD 请求回退到 SPA）
- OpenAPI 空壳：`GET /v3/api-docs`

### 4. Docker Compose

```bash
docker compose up -d --build
```

Compose 会启动 MySQL、Redis 与应用三个服务，应用端口 `8081`，上传目录挂载到命名卷 `upload-data`。

> Compose 默认挂载 `../../buykjzh_server.sql` 作为 MySQL 初始化 SQL；若该文件不存在，请调整或删除对应挂载（应用启动时也会自动初始化空库）。同时请确保已创建 `.env`。

## 环境变量

> 进程环境变量优先于 `.env` 文件；`DB_NAME`、`TOKEN_KEY`、`ORDER_TOKEN_KEY` 为必填。

### 服务与日志

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `SERVER_PORT` | `8081` | HTTP 监听端口 |
| `SERVER_MODE` | `release` | Gin 模式：`debug` / `release` / `test` |
| `LOG_LEVEL` | `info` | 日志级别：`debug` / `info` / `warn` / `error` |
| `TRUST_PROXY_HEADERS` | `false` | 是否信任 `X-Forwarded-Host/Port` |
| `DEFAULT_TENANT_ID` | `2` | 匿名/默认租户 ID |

### 数据库

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `DB_HOST` | `127.0.0.1` | MySQL 主机 |
| `DB_PORT` | `3306` | MySQL 端口 |
| `DB_NAME` | 必填 | 数据库名 |
| `DB_USERNAME` | `root` | 数据库用户 |
| `DB_PASSWORD` | 空 | 数据库密码 |
| `DB_CHARSET` | `utf8mb4` | 连接字符集 |
| `DB_MAX_IDLE_CONNS` | `5` | 连接池空闲连接数 |
| `DB_MAX_OPEN_CONNS` | `20` | 连接池最大连接数 |
| `DB_CONN_MAX_LIFETIME` | `1800` | 连接最长存活时间（秒） |

### Redis

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `REDIS_ADDR` | `127.0.0.1:6379` | Redis 地址 |
| `REDIS_PASSWORD` | 空 | Redis 密码 |
| `REDIS_DB` | `0` | Redis 数据库编号 |

### 认证

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `TOKEN_KEY` | 必填 | 后台 JWT 密钥 |
| `ORDER_TOKEN_KEY` | 必填 | 会员 JWT 密钥 |
| `TOKEN_EXPIRE_TIME` | `86400` | 后台 Token 有效期（秒） |
| `TOKEN_REFRESH_TIME` | `30` | 剩余多少分钟时自动续期 |
| `ORDER_TOKEN_EXPIRE` | `2592000` | 会员 Token 有效期（秒） |
| `ADMIN_INIT_PASSWORD` | 空 | 首次初始化时覆盖 admin 密码，仅生效一次 |

### 文件上传

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `UPLOAD_BASE_DIR` | `.` | 上传根目录，文件保存在 `<base>/upload/file/yyyyMMdd/` |
| `UPLOAD_UUID_NAME` | `true` | 使用 UUID 作为文件名 |
| `FILE_BASE_URL` | 空 | 对外文件 URL 前缀；为空时按请求 Host 推导 |
| `FILE_MAX_UPLOAD_MB` | `4096` | 普通文件大小上限（MB） |
| `IMAGE_MAX_UPLOAD_MB` | `20` | 图片大小上限（MB） |
| `IMAGE_MAX_DIMENSION` | `8192` | 图片最大边长 |
| `IMAGE_MAX_PIXELS` | `25000000` | 图片最大像素数 |
| `THUMBNAIL_SIZE` | `60` | 缩略图目标大小（KB） |
| `UPLOAD_ALLOW_SVG` | `true` | 是否允许 SVG（保存前清洗） |
| `OPEN_OFFICE_HOME` | 空 | LibreOffice 路径；配置后支持 Office → PDF |

### 邮件

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `MAIL_HOST` | `smtp.qq.com` | SMTP 主机 |
| `MAIL_PORT` | `465` | SMTP 端口（465 使用 SSL，其他端口尝试 STARTTLS） |
| `MAIL_USERNAME` | 空 | SMTP 用户名 |
| `MAIL_PASSWORD` | 空 | SMTP 密码 |

### 分销 / 对接 / 收录

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `RESELLER_ENABLED` | `true` | 是否启用分销 |
| `RESELLER_SELF_APPLY_ENABLED` | `true` | 是否允许会员自助申请分销 |
| `RESELLER_SUBDOMAIN_BASE` | 空 | 分销子域名后缀 |
| `RESELLER_MAIN_HOSTS` | 空 | 主站域名（逗号分隔），禁止作为分销域名 |
| `RESELLER_SETTLEMENT_CONFIRM_DAYS` | `0` | 分销利润确认天数，0 表示立即入账 |
| `INTEGRATION_SECRET_KEY` | 空 | 对接密钥 AES-GCM 加密密钥；为空时从 `TOKEN_KEY` 派生 |
| `INTEGRATION_CALLBACK_BASE_URL` | 空 | 上游回调本平台的公网 API 地址 |
| `INDEXNOW_STOREFRONT_URL` | `http://127.0.0.1:3000` | 前台 Nuxt 内部地址 |
| `INDEXNOW_SECRET` | 空 | 调用前台 `/api/indexnow/submit` 的密钥 |
| `INDEXNOW_REQUEST_TIMEOUT_SECONDS` | `60` | 单域名提交超时 |
| `INDEXNOW_POLL_SECONDS` | `60` | 调度检查间隔 |

### AI

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `DEEPSEEK_BASE_URL` | `https://api.deepseek.com` | DeepSeek API 地址 |
| `DEEPSEEK_MODEL` | `deepseek-flash` | 模型名称 |

> DeepSeek API Key 不通过环境变量读取，需在后台「网站设置 → AI 模型」中保存到数据库。

## API 概览

服务共注册约 481 条路由，覆盖后台管理、会员前台、支付回调与开放 API。完整路由与权限清单见 [`docs/permissions.md`](docs/permissions.md)。

| 模块 | 路径前缀 | 主要能力 |
| --- | --- | --- |
| 登录认证 | `/api/login`、`/api/auth/*`、`/api/captcha` | 登录、验证码、当前用户、菜单、修改密码 |
| 系统管理 | `/api/system/*` | 用户、角色、菜单、机构、字典、日志、邮件、用户文件 |
| 商品 | `/api/product/*` | 商品、分类、卡密、SKU、热门商品 |
| 订单与资金 | `/api/income/*` | 订单、充值、余额记录、代理订单 |
| 会员 | `/api/member/*` | 会员、邀请关系、返利、提现 |
| 营销 | `/api/marketing/*` | 代理套餐、优惠券、兑换码、商品代理价 |
| 内容 | `/api/content/*`、`/api/carousel/list` | 文章、文章分类、轮播图 |
| 设置 | `/api/settings/*` | 支付配置、商店设置、轮播图管理 |
| 统计 | `/api/dashboard/analysis/*` | 销售、充值、会员、商品排行 |
| 文件 | `/api/file/*` | 上传、Base64 上传、预览、下载、缩略图 |
| 支付回调 | `/api/payment/{product,recharge,agent}/callback/*` | 6 家支付驱动的三类回调 |
| 分销 | `/api/reseller/*`、`/api/reseller/admin/*` | 会员分销中心与后台分销管理 |
| 上游对接 | `/api/integration/*`、`/api/v1/upstream/*` | 连接、映射、采购、对账、凭证、开放 API |
| IndexNow | `/api/indexnow/admin/*` | 收录设置、立即提交、运行记录、明细 |
| AI | `/api/ai/polish/*` | 商品/文章字段润色 |
| 管理后台 | 非 `/api` 的 GET/HEAD | 内嵌 SPA，未命中资源回退 `index.html` |

### 响应格式

业务接口统一返回：

```json
{ "code": 0, "message": "操作成功", "data": {} }
```

- `code = 0` 表示成功，`code = 1` 表示业务失败；`401` / `403` 也通过响应体 `code` 表达。
- 分页响应：`{ "code": 0, "data": { "list": [], "count": 0 } }`。
- 分页参数：`page`（默认 1）、`limit`（默认 10）、`sort`、`order`、`createTimeStart`、`createTimeEnd`。
- 支付回调按各支付商要求返回纯文本，不使用统一响应体。
- 开放上游 API 使用独立 JSON 格式与 HTTP 状态码。

## 认证与权限

- **后台 Token**：从 `Authorization` 请求头（可带 `Bearer ` 前缀）或 `access_token` 查询参数读取，默认有效期 1 天。
- **会员 Token**：从 `Token` 请求头或 `tg_access_token` 查询参数读取，默认有效期 30 天。
- 两种 Token 均为 HS256 JWT，相互独立；解析时先尝试会员 Token，再尝试后台 Token。
- 剩余有效期低于 `TOKEN_REFRESH_TIME` 时，响应头 `Authorization` 返回新 Token。
- 权限来自 `sys_user → sys_user_role → sys_role → sys_role_menu → sys_menu.authority`，每个请求实时从数据库加载。
- 按路由挂载 `Auth` / `OptionalAuth`、`RequireAuthority`、`OperationLog` 中间件。
- 操作日志异步写入，密码、密钥、Token 等敏感字段自动脱敏。
- 全局限流未启用；验证码发送与错误次数通过 Redis 控制（60 秒节流、5 次失败锁定 30 分钟）。

## 数据库与迁移

- 数据库为 MySQL 8，字符集 `utf8mb4`，时区固定 `Asia/Shanghai`。
- 共约 59 张表：36 张基础业务表 + 23 张扩展表（SKU、分销、对接、IndexNow）。
- 空库首次启动自动执行 `internal/repo/init.sql`（含默认租户、管理员、角色、菜单权限、字典、余额支付配置等种子数据）。
- 每次启动都会执行 `Ensure*Schema` 幂等迁移，自动补齐新增表、列与索引。
- 通过 `sys_schema_meta` 记录初始化与迁移状态；重复启动不会重置管理员密码。
- 手工迁移参考 `migrations/` 下的 SQL 文件；单独执行迁移：

```bash
go run ./cmd/server -env-file .env -migrate
# 或
make migrate
```

- 逻辑删除通过 `deleted = 0/1` 显式实现；不使用 GORM 软删除插件。

## 后台任务

| 任务 | 频率 | 说明 |
| --- | --- | --- |
| 代理套餐到期 | 每天 00:00 | 将到期代理会员恢复为普通会员 |
| 分销利润结算 | 启动时一次，之后每小时 | 将可结算利润转为可用余额 |
| 采购单 worker | 每 5 秒 | 提交采购、轮询状态、跟进退款、发送下游回调 |
| IndexNow 调度 | 默认每 60 秒检查 | 按 daily / interval 模式批量提交收录 |

后台任务通过 goroutine + ticker + 数据库轮询 + Redis 分布式锁实现；未使用消息队列。

## 文件存储

- 默认使用本地磁盘，无需对象存储。
- 原文件：`<UPLOAD_BASE_DIR>/upload/file/yyyyMMdd/`
- 缩略图：`<UPLOAD_BASE_DIR>/upload/thumbnail/`
- Office 转 PDF 缓存：`<UPLOAD_BASE_DIR>/upload/pdf/`
- 上传接口：`POST /api/file/upload`、`POST /api/file/pic_upload`、`POST /api/file/upload-easy`、`POST /api/file/upload/base64`
- 基于文件内容探测 MIME，不信任扩展名；限制图片尺寸与像素；SVG 保存前做白名单清洗；对 HTML/JS/XML 等主动内容强制下载。
- 生产环境建议设置 `FILE_BASE_URL`，反向代理需转发 `/api/file/` 并配置足够的 `client_max_body_size`。

## 构建与部署

```bash
# 编译到 bin/bomaos-admin-api
make build

# 运行
./bin/bomaos-admin-api -env-file .env
```

`make build` 会先执行 `sync-admin`，将管理后台构建产物复制到 `internal/adminui/dist` 后再编译。默认路径为 `../bomaos-admin-plus-template/dist`；如同级目录名为 `bomao-plus-admin-template`，可显式指定：

```bash
make build ADMIN_DIST=../bomao-plus-admin-template/dist
```

Docker 构建直接使用仓库内已提交的 `internal/adminui/dist`，不会执行 `sync-admin`。生产部署时也可仅更新内嵌 SPA：

```bash
cd ../bomao-plus-admin-template && npm run build:web
cd ../bomao-plus-go && make sync-admin && make build
```

Docker 镜像基于 `golang:1.27-alpine` 构建、`alpine:3.22` 运行，内置 `libreoffice`、`tzdata`，以非 root 用户运行，暴露 `8081`。

## 测试

```bash
go test ./...
go vet ./...
```

测试覆盖路由一致性（368 条基线逐条比对）、JWT/BCrypt、支付签名与回调、文件路径与 SVG 安全、分销定价、功能开关、SKU、IndexNow、对接签名与 worker 边界等。

## 兼容性说明

- API 路径、权限标识、响应格式、分页约定与原有 Java 版本保持一致。
- 双 Token 兼容：Java 已签发的后台/会员 Token 可直接访问本服务，无需重新登录。
- 可直接复用原有 MySQL 数据库结构；启动时自动完成增量迁移。
- 文件上传改为纯本地存储，不再依赖外部图床；`/api/file/pic_upload`、`/api/file/upload-easy` 保留为兼容别名。
- 未提供 Swagger UI，仅保留 `GET /v3/api-docs` OpenAPI 空壳与 `docs/permissions.md` 路由清单。

## 相关项目

- 管理后台：[bomao-plus-admin-template](https://github.com/bomao-store/bomao-plus-admin-template)
- 商城前台：[bomao-plus-nuxt4](https://github.com/bomao-store/bomao-plus-nuxt4)
