# bomaos-admin-api-go

`bomaos-admin-api`（Spring Boot 3 + MyBatis-Plus）的 Go + Gin 一比一迁移版，同时承载后台管理接口和前台会员接口。

## 迁移目标与完成度

- **368 条 HTTP 路由**按 Java 注解逐条迁移，method/path/authority 完全一致（`testdata/java_routes.json` 为基线，`internal/router/routes_generated.go` 为 Go 路由表）；另有首页轮播图等 8 条迁移后新增路由，见 `internal/router/routes_custom.go`。
- **318 条权限路由**使用与 `@PreAuthorize("hasAuthority('...')")` 相同的 authority 字符串；权限仍来自 `sys_user → sys_user_role → sys_role → sys_role_menu → sys_menu.authority`，每个请求从数据库重新加载。
- **双 Token 完全兼容**：后台 `config.token-key`，会员 `config.order-token-key`；JWT 为 HS256，`sub` 是 `{"username","tenantId"}` JSON 字符串；Java 已签发的 token 无需重新登录即可访问 Go 服务。
- 响应格式保持 `ApiResult{code,message,data,error}`、分页 `{list,count}`、业务错误/401/403 返回 HTTP 200 + body code。
- 保留租户、逻辑删除、MyBatis-Plus 风格分页/动态查询、操作日志、定时任务、Excel、邮件、自建本地文件/图片上传、OpenOffice 与 6 家支付驱动。

## 目录结构

```
cmd/server              进程入口（-env-file、-migrate）
internal/config         环境变量 / .env 配置
internal/router         路由表与路由一致性测试
internal/handler        Gin handlers（通用 CRUD + 领域自定义）
internal/service        业务逻辑与实体元数据
internal/repo           GORM 连接、分页、事务、租户
internal/model          36 张表的实体与 Java 兼容 JSON 类型
internal/web            ApiResult、分页、动态查询、binding、principal
internal/security       JWT、BCrypt、验证码
internal/middleware     双 Token 鉴权、权限、操作日志、CORS、Recovery
internal/payment        支付宝/易支付/epusdt/cryptomus/tokenpay/xunhupay
internal/storage        本地磁盘、图片校验、缩略图、OpenOffice PDF
internal/mailer         SMTP（465 SSL / STARTTLS）
internal/worker         代理套餐到期检查（每日 0 点）
internal/cache          Redis（验证码、锁）
internal/idgen          Java 兼容雪花 ID
tools                   Java 路由/实体提取与文档生成工具
testdata                Java 路由基线、JWT 向量
docs                    permissions.md、entities.md
```

## 构建与运行

需要 Go 1.27+。

```bash
cp .env.example .env
# 填写 DB_*、TOKEN_KEY、ORDER_TOKEN_KEY 等
make build
./bin/bomaos-admin-api -env-file .env
```

默认监听 `:8081`，便于与 Java 版（8080）同时运行、连接同一个 MySQL/Redis 做对比。

Docker：

```bash
cp .env.example .env
docker compose up -d --build
```

`docker-compose.yml` 会挂载仓库外的 `../buykjzh_server.sql` 初始化 MySQL；如路径不同请修改。

## 配置

配置全部来自环境变量，进程环境优先于 `.env`。必填：

| 变量 | 说明 |
|---|---|
| `DB_NAME` | 数据库名（dev/test 为 `buykjzh-server`，prod 为 `buykjzh`） |
| `TOKEN_KEY` | 后台 JWT 密钥，必须与 Java `config.token-key` 相同 |
| `ORDER_TOKEN_KEY` | 会员 JWT 密钥，必须与 Java `config.order-token-key` 相同 |

常用可选项见 `.env.example`：数据库连接池、Redis、Token 过期/刷新、默认租户 2、上传目录、图片大小/尺寸校验、`FILE_BASE_URL`、SMTP、OpenOffice、日志级别。

敏感值只放在环境变量或 `.env`，不要提交仓库。

## 与 Java 的行为对齐

| 机制 | Go 实现 |
|---|---|
| `OrderTokenFilter` + `JwtAuthenticationFilter` | `internal/middleware/auth.go`：先会员、再管理员；解析失败继续链路；会员不存在 401，会员封禁 403 |
| Token 续期 | 剩余 < 30 分钟时，两种 realm 都在响应头 `Authorization` 返回新 token；后台续期写 `login_record` type=3 |
| `@PreAuthorize` | 路由表 authority + `middleware.RequireAuthority` |
| `TenantLineInnerInterceptor` | `web.TenantOrDefault`（匿名/异步默认 2）+ 每个查询显式 `tenant_id`，忽略表 `sys_tenant`、`sys_dictionary`、`sys_dictionary_data` |
| `PageParam` 动态查询 | `web.BaseParam` + `repo.ListPage` + `web.ApplyFilters`/查询参数过滤；排序列白名单校验 |
| `@TableLogic` | 查询显式 `deleted = 0`，删除写 `deleted = 1` |
| `ApiResult`/异常 | `web.Result`、`web.BusinessError`、`web.RespondError` |
| `OperationLog` | 路由携带 module/description，`middleware.OperationLog` 异步写 `sys_operation_record` |
| Jackson 日期/空值 | `model.Timestamp/DateOnly/LocalDateTime`，实体字段使用指针保留 null |
| 雪花 ID | `internal/idgen`，epoch 2021-01-01、worker 1 |
| 邮件/定时任务 | `internal/mailer`、`internal/worker` |

### 刻意差异

- 不迁移 Druid 监控面板和 Swagger UI；保留 `GET /v3/api-docs` 之外的 API 行为，接入方无需 UI。
- 租户过滤从 MyBatis 自动 SQL 改写改为显式条件，并有针对性测试；匿名/异步仍使用默认租户 2。
- Excel 用户导入按 Java 注释的预期语义实现。Java 版本存在“构造了 User 但没有加入批量列表，实际不落库”的 bug，这里修复并保留同样的返回文案。
- 文件上传改为纯本地存储：原图保存在 `UPLOAD_BASE_DIR/upload/file/yyyyMMdd/`，图片上传时同步生成缩略图；不再依赖七牛或外部图床。`/api/file/pic_upload`、`/api/file/upload-easy` 保留为本地兼容别名。
- SVG 上传由 `UPLOAD_ALLOW_SVG=true` 开启，保存前会做元素/属性白名单清洗；支持 UTF-8 BOM、外部 DOCTYPE、XML 样式指令和 `svg:` 前缀，含脚本、外部引用或内部实体子集的 SVG 会被拒绝。
- 生产环境请设置 `FILE_BASE_URL=https://api.example.com`，上传接口会返回 `<FILE_BASE_URL>/api/file/...` 的绝对地址；反向代理需将 `/api/file/` 转发到本服务，并配置足够的 `client_max_body_size`。若由代理覆盖 `X-Forwarded-Host/Port`，可设置 `TRUST_PROXY_HEADERS=true`。
- 存量 `pic.buykjzh.vip` 外链图片未自动迁移；新上传全部落本地。
- 支付/邮件/OpenOffice 在配置缺失时返回业务错误或降级，不会阻止服务启动。
- 商品/分类/文章/支付配置的 Spring Cache 改为直接查库（不写 Redis 的 Java 序列化缓存）；数据更实时，避免跨语言反序列化与跨租户缓存键问题。
- 支付宝 PC 支付返回可直接跳转的签名 GET 地址（Java EasySDK 返回自动提交的 POST 表单）；两者签名参数一致。
- 支付回调对 `status` 的校验比 Java 更严格：只有文档声明的已支付状态才入账；已支付订单的重复回调返回失败响应（与 Java 一致）。

## 实物发货

商品和 SKU 的发货类型新增 `shippingType = 2`（实物发货），库存使用原有的 `inventory`/`salesVolume`，支付成功后订单进入“待发货”状态，不生成卡密。

- 下单：`POST /api/income/orders/create` 支持 `receiverName`、`receiverPhone`、`receiverAddress`；实物商品缺少任一字段会拒绝下单。
- 后台发货：`POST /api/income/orders/delivery` 支持 `shippedTime`、`shippingCompany`、`trackingNumber`，状态更新为已发货。
- 订单响应/会员订单接口新增收货和物流字段。
- `sys_orders` 增量列由服务启动时自动、幂等地创建；手工 SQL 见 `migrations/001_physical_shipping.sql`，同步更新了根目录 `buykjzh_server.sql`。


## 分销商白标站点

新增的 Go 扩展功能，与 Java 迁移基线隔离，路由定义在 `internal/router/routes_reseller.go`。

- **数据表**：`sys_reseller_profile/domain/site_config/product_setting/order_snapshot/ledger_entry/balance_account/withdraw_request`，启动时由 `repo.EnsureResellerSchema` 幂等创建，并写入后台「分销管理」菜单；手工 SQL 见 `migrations/003_reseller.sql`。
- **后台接口**：`/api/reseller/admin/*`，权限前缀 `reseller:*`，已自动授予 `role_code=admin` 的角色。
- **会员接口**：`/api/reseller/*`，使用会员 Token；前台入口为 `/user/reseller`。
- **站点识别**：前台请求通过 `X-Site-Host` 携带当前访问域名，后端按 `sys_reseller_domain` 中 `active + verified` 的域名解析分销商；主站和未知域名保持原行为。
- **定价优先级**：规格（商品分类）配置 → 商品配置 → 分销商默认加价 → 平台价；分销订单不叠加优惠券、会员折扣和批发价。分销价不得低于平台价/成本价，且不得超过分销商最大加价比例。
- **账务**：支付成功写入订单利润流水；退款按比例扣减（未确认利润直接冲减，已入账利润生成负流水）；提现申请锁定可用流水，后台打款/拒绝后结算。
- **配置**：`RESELLER_ENABLED`、`RESELLER_SELF_APPLY_ENABLED`、`RESELLER_SUBDOMAIN_BASE`、`RESELLER_MAIN_HOSTS`、`RESELLER_SETTLEMENT_CONFIRM_DAYS`，见 `.env.example`。

## 对接管理（上游采购 / 开放 API）

复刻 dujiao-next 的对接能力：本站既可作为下游采购上游商品，也可作为上游向持有 API 凭证的会员开放商品与下单接口。

- **数据表**：`sys_site_connection/product_mapping/sku_mapping/procurement_order/reconciliation_job/reconciliation_item/api_credential/downstream_order_ref`，启动时由 `repo.EnsureIntegrationSchema` 幂等创建，并写入后台「对接管理」菜单（550-565）；手工 SQL 见 `migrations/004_integration.sql`。
- **后台接口**：`/api/integration/admin/*`，权限前缀 `integration:*`，已自动授予 `role_code=admin` 的角色。包含连接、商品映射、采购单、对账、API 凭证五个模块。
- **会员接口**：`/api/integration/api-credential*`，使用会员 Token；会员可申请、重置、启停自己的 API 凭证，前台入口为 `/user/api`。
- **开放接口**：`/api/v1/upstream/ping|categories|products|products/:id|orders|orders/:id|orders/:id/cancel`，使用 `Dujiao-Next-Api-Key/Timestamp/Signature` 签名鉴权；回调 `/api/v1/upstream/callback` 使用站点连接的密钥验签。
- **签名算法**：`HMAC-SHA256(secret, METHOD + "\n" + PATH + "\n" + TIMESTAMP + "\n" + md5(body))`，允许 60 秒时钟偏差；回调固定按 `/api/v1/upstream/callback` 签名。
- **上游采购**：商品支付成功后创建采购单，后台 worker 自动提交/轮询/退款跟进；上游回调可推进采购单状态。上游交付内容写入 `sys_orders.card_secret_info`，订单转为已发货。
- **商品映射**：导入上游商品时在本地创建离线商品和规格（本地 `sys_category`），按「上游价 × 汇率 → 加价 → 取整」生成售价；上游 SKU 与本地规格一一映射。
- **目录库存**：开放 API 目录对卡密商品按未售卡密行/剩余数量统计库存，不依赖可能未维护的 `inventory` 字段。
- **开放 API 下单**：下游以会员钱包余额支付；`credential_id + downstream_order_no` 唯一保证幂等，重复请求返回原订单；支持可选回调地址（拒绝内网/本机地址）。
- **配置**：`INTEGRATION_SECRET_KEY` 用于 AES-GCM 加密上游/凭证密钥（留空回退 `TOKEN_KEY` 派生值）；`INTEGRATION_CALLBACK_BASE_URL` 为上游回调本平台的公网 API 地址，见 `.env.example`。

## 路由与权限校验

```bash
python3 -I tools/java_inventory.py ../bomaos-admin-api/src/main/java testdata/java_routes.json
python3 -I tools/generate_routes.py testdata/java_routes.json internal/router/routes_generated.go
python3 -I tools/generate_permissions.py testdata/java_routes.json docs/permissions.md
go test ./internal/router -run TestRouteParity -v
```

`TestRouteParity` 会逐条比较 method、path、authority、access；少一条、多一条或 authority 不一致都会失败。

## 数据库

Go 服务直接使用 Java 版数据库结构，无需建表。启动时会执行幂等的实物发货增量迁移（`internal/repo/migrate.go`）；`-migrate` 只执行迁移并退出。后续增量列/索引请在 `migrations/` 添加 SQL 并扩展迁移函数。

## 冒烟测试

1. 导入 `buykjzh_server.sql` 到 MySQL，Redis 启动。
2. 配置 `.env`，`make run`。
3. 后台：`POST /api/login`（admin/密码）→ `GET /api/auth/menu` → 用户/角色/菜单/字典 CRUD。
4. 前台：`POST /api/member/member/sendEmailVerificationCode` → `POST /api/member/member/login` → 商品列表 → 下单（余额）→ 订单/充值/提现。
5. 文件：图片上传（`type=image`）、预览、下载、缩略图、伪造图片拒绝；支付回调按驱动发送签名请求。
6. 用 Java 生成的 token 直接访问 Go 服务，验证无需重新登录。

## 备注

- 测试：`go test ./...`、`go vet ./...`。
- 本项目不修改 Java 项目；切换失败时把前端/反代指回 Java 8080 即可回滚。
