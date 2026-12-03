# 路由与权限清单

由 `testdata/java_routes.json`（从 Java 控制器注解提取）生成。

- 路由总数：368
- 需权限路由：308
- 公开路由：37
- 仅需登录、无 authority 的路由：23
- URL 放行但仍执行 @PreAuthorize 的路由：2

## 公开路由

| 方法 | 路径 |
|---|---|
| GET | `/api/captcha` |
| GET | `/api/content/article/getById/{id}` |
| GET | `/api/content/article/list` |
| GET | `/api/file/download/{dir}/{name:.+}` |
| GET | `/api/file/thumbnail/{dir}/{name:.+}` |
| GET | `/api/file/{dir}/{name:.+}` |
| POST | `/api/login` |
| GET | `/api/marketing/agent-package/available` |
| GET | `/api/marketing/agent-package/getById/{id}` |
| POST | `/api/member/member/login` |
| POST | `/api/member/member/sendEmailVerificationCode` |
| ANY | `/api/payment/agent/callback/alipay` |
| POST | `/api/payment/agent/callback/cryptomus` |
| ANY | `/api/payment/agent/callback/epay` |
| POST | `/api/payment/agent/callback/epusdt` |
| POST | `/api/payment/agent/callback/tokenpay` |
| ANY | `/api/payment/agent/callback/xunhupay` |
| ANY | `/api/payment/callback/alipay` |
| POST | `/api/payment/callback/cryptomus` |
| ANY | `/api/payment/callback/epay` |
| POST | `/api/payment/callback/epusdt` |
| POST | `/api/payment/callback/tokenpay` |
| ANY | `/api/payment/callback/xunhupay` |
| ANY | `/api/payment/recharge/callback/alipay` |
| POST | `/api/payment/recharge/callback/cryptomus` |
| ANY | `/api/payment/recharge/callback/epay` |
| POST | `/api/payment/recharge/callback/epusdt` |
| POST | `/api/payment/recharge/callback/tokenpay` |
| ANY | `/api/payment/recharge/callback/xunhupay` |
| GET | `/api/product/classify/all-list` |
| GET | `/api/product/classify/list` |
| GET | `/api/product/product/get-hot-posts` |
| GET | `/api/product/product/getByUniqueLink/{uniqueLink}` |
| GET | `/api/product/product/list` |
| GET | `/api/product/product/listByClassifyId` |
| GET | `/api/settings/pay-config/enabled` |
| GET | `/api/settings/store-setting/current` |

## 仅需登录（无 authority）

| 方法 | 路径 |
|---|---|
| GET | `/api/auth/menu` |
| GET | `/api/auth/user` |
| POST | `/api/income/agent-orders/create` |
| GET | `/api/income/money-record/my-page` |
| GET | `/api/income/orders/check/{ordersId}` |
| POST | `/api/income/orders/create` |
| GET | `/api/income/orders/my-page` |
| GET | `/api/income/orders/remind/{ordersId}` |
| GET | `/api/income/recharge-record/check/{rechargeRecordId}` |
| POST | `/api/income/recharge-record/create` |
| GET | `/api/income/recharge-record/my-page` |
| POST | `/api/marketing/voucher/exchange` |
| GET | `/api/member/member/auth/member` |
| GET | `/api/member/member/invite-page` |
| GET | `/api/member/member/page-invite` |
| POST | `/api/member/member/updateMemberInfo` |
| GET | `/api/member/rebate-record/my-page` |
| POST | `/api/member/withdraw-record/createWithdraw` |
| GET | `/api/member/withdraw-record/my-page` |
| POST | `/api/member/withdraw-record/transferMoney` |
| GET | `/api/system/main/captcha` |
| GET | `/api/system/user-file` |
| GET | `/api/system/user-file/page` |

## 权限路由

| 方法 | 路径 | authority |
|---|---|---|
| PUT | `/api/auth/password` | `sys:auth:password` |
| PUT | `/api/auth/user` | `sys:auth:user` |
| GET | `/api/content/article` | `content:article:list` |
| POST | `/api/content/article` | `content:article:save` |
| PUT | `/api/content/article` | `content:article:update` |
| GET | `/api/content/article-category` | `content:articleCategory:list` |
| POST | `/api/content/article-category` | `content:articleCategory:save` |
| PUT | `/api/content/article-category` | `content:articleCategory:update` |
| DELETE | `/api/content/article-category/batch` | `content:articleCategory:remove` |
| POST | `/api/content/article-category/batch` | `content:articleCategory:save` |
| PUT | `/api/content/article-category/batch` | `content:articleCategory:update` |
| GET | `/api/content/article-category/page` | `content:articleCategory:list` |
| DELETE | `/api/content/article-category/{id}` | `content:articleCategory:remove` |
| GET | `/api/content/article-category/{id}` | `content:articleCategory:list` |
| DELETE | `/api/content/article/batch` | `content:article:remove` |
| POST | `/api/content/article/batch` | `content:article:save` |
| PUT | `/api/content/article/batch` | `content:article:update` |
| GET | `/api/content/article/page` | `content:article:list` |
| DELETE | `/api/content/article/{id}` | `content:article:remove` |
| GET | `/api/content/article/{id}` | `content:article:list` |
| GET | `/api/dashboard/analysis/balanceRankingPage` | `income:rechargeRecord:list` |
| ANY | `/api/dashboard/analysis/getAnalysisData` | `income:orders:list` |
| ANY | `/api/dashboard/analysis/getSaleroomList` | `income:orders:list` |
| GET | `/api/dashboard/analysis/memberRankingPage` | `member:member:list` |
| GET | `/api/dashboard/analysis/productRankingPage` | `product:product:list` |
| GET | `/api/file/list` | `sys:file:list` |
| GET | `/api/file/page` | `sys:file:list` |
| POST | `/api/file/pic_upload` | `sys:file:upload` |
| DELETE | `/api/file/remove/batch` | `sys:file:remove` |
| DELETE | `/api/file/remove/{id}` | `sys:file:remove` |
| POST | `/api/file/upload` | `sys:file:upload` |
| POST | `/api/file/upload-easy` | `sys:file:upload` |
| POST | `/api/file/upload/base64` | `sys:file:upload` |
| GET | `/api/income/agent-orders` | `income:agentOrders:list` |
| POST | `/api/income/agent-orders` | `income:agentOrders:save` |
| PUT | `/api/income/agent-orders` | `income:agentOrders:update` |
| DELETE | `/api/income/agent-orders/batch` | `income:agentOrders:remove` |
| POST | `/api/income/agent-orders/batch` | `income:agentOrders:save` |
| PUT | `/api/income/agent-orders/batch` | `income:agentOrders:update` |
| DELETE | `/api/income/agent-orders/clearUnpaid` | `income:agentOrders:remove` |
| GET | `/api/income/agent-orders/page` | `income:agentOrders:list` |
| DELETE | `/api/income/agent-orders/{id}` | `income:agentOrders:remove` |
| GET | `/api/income/agent-orders/{id}` | `income:agentOrders:list` |
| GET | `/api/income/money-record` | `income:moneyRecord:list` |
| POST | `/api/income/money-record` | `income:moneyRecord:save` |
| PUT | `/api/income/money-record` | `income:moneyRecord:update` |
| DELETE | `/api/income/money-record/batch` | `income:moneyRecord:remove` |
| POST | `/api/income/money-record/batch` | `income:moneyRecord:save` |
| PUT | `/api/income/money-record/batch` | `income:moneyRecord:update` |
| GET | `/api/income/money-record/page` | `income:moneyRecord:list` |
| DELETE | `/api/income/money-record/{id}` | `income:moneyRecord:remove` |
| GET | `/api/income/money-record/{id}` | `income:moneyRecord:list` |
| GET | `/api/income/orders` | `income:orders:list` |
| POST | `/api/income/orders` | `income:orders:save` |
| PUT | `/api/income/orders` | `income:orders:update` |
| DELETE | `/api/income/orders/batch` | `income:orders:remove` |
| POST | `/api/income/orders/batch` | `income:orders:save` |
| PUT | `/api/income/orders/batch` | `income:orders:update` |
| DELETE | `/api/income/orders/clearSenveDaysOrder` | `income:orders:remove` |
| DELETE | `/api/income/orders/clearUnpaid` | `income:orders:remove` |
| POST | `/api/income/orders/delivery` | `income:orders:update` |
| PUT | `/api/income/orders/fillOrder` | `income:orders:update` |
| GET | `/api/income/orders/page` | `income:orders:list` |
| PUT | `/api/income/orders/refund` | `income:orders:update` |
| DELETE | `/api/income/orders/{id}` | `income:orders:remove` |
| GET | `/api/income/orders/{id}` | `income:orders:list` |
| GET | `/api/income/recharge-record` | `income:rechargeRecord:list` |
| POST | `/api/income/recharge-record` | `income:rechargeRecord:save` |
| PUT | `/api/income/recharge-record` | `income:rechargeRecord:update` |
| DELETE | `/api/income/recharge-record/batch` | `income:rechargeRecord:remove` |
| POST | `/api/income/recharge-record/batch` | `income:rechargeRecord:save` |
| PUT | `/api/income/recharge-record/batch` | `income:rechargeRecord:update` |
| DELETE | `/api/income/recharge-record/clearUnpaid` | `income:rechargeRecord:remove` |
| GET | `/api/income/recharge-record/page` | `income:rechargeRecord:list` |
| DELETE | `/api/income/recharge-record/{id}` | `income:rechargeRecord:remove` |
| GET | `/api/income/recharge-record/{id}` | `income:rechargeRecord:list` |
| GET | `/api/marketing/agent-package` | `marketing:agentPackage:list` |
| POST | `/api/marketing/agent-package` | `marketing:agentPackage:save` |
| PUT | `/api/marketing/agent-package` | `marketing:agentPackage:update` |
| DELETE | `/api/marketing/agent-package/batch` | `marketing:agentPackage:remove` |
| POST | `/api/marketing/agent-package/batch` | `marketing:agentPackage:save` |
| PUT | `/api/marketing/agent-package/batch` | `marketing:agentPackage:update` |
| GET | `/api/marketing/agent-package/page` | `marketing:agentPackage:list` |
| DELETE | `/api/marketing/agent-package/{id}` | `marketing:agentPackage:remove` |
| GET | `/api/marketing/agent-package/{id}` | `marketing:agentPackage:list` |
| GET | `/api/marketing/coupon` | `marketing:coupon:list` |
| POST | `/api/marketing/coupon` | `marketing:coupon:save` |
| PUT | `/api/marketing/coupon` | `marketing:coupon:update` |
| DELETE | `/api/marketing/coupon/batch` | `marketing:coupon:remove` |
| POST | `/api/marketing/coupon/batch` | `marketing:coupon:save` |
| PUT | `/api/marketing/coupon/batch` | `marketing:coupon:update` |
| GET | `/api/marketing/coupon/page` | `marketing:coupon:list` |
| DELETE | `/api/marketing/coupon/{id}` | `marketing:coupon:remove` |
| GET | `/api/marketing/coupon/{id}` | `marketing:coupon:list` |
| GET | `/api/marketing/product-agent-price` | `marketing:productAgentPrice:list` |
| POST | `/api/marketing/product-agent-price` | `marketing:productAgentPrice:save` |
| PUT | `/api/marketing/product-agent-price` | `marketing:productAgentPrice:update` |
| DELETE | `/api/marketing/product-agent-price/batch` | `marketing:productAgentPrice:remove` |
| POST | `/api/marketing/product-agent-price/batch` | `marketing:productAgentPrice:save` |
| PUT | `/api/marketing/product-agent-price/batch` | `marketing:productAgentPrice:update` |
| GET | `/api/marketing/product-agent-price/page` | `marketing:productAgentPrice:list` |
| DELETE | `/api/marketing/product-agent-price/{id}` | `marketing:productAgentPrice:remove` |
| GET | `/api/marketing/product-agent-price/{id}` | `marketing:productAgentPrice:list` |
| GET | `/api/marketing/voucher` | `marketing:voucher:list` |
| POST | `/api/marketing/voucher` | `marketing:voucher:save` |
| PUT | `/api/marketing/voucher` | `marketing:voucher:update` |
| DELETE | `/api/marketing/voucher/batch` | `marketing:voucher:remove` |
| POST | `/api/marketing/voucher/batch` | `marketing:voucher:save` |
| PUT | `/api/marketing/voucher/batch` | `marketing:voucher:update` |
| GET | `/api/marketing/voucher/page` | `marketing:voucher:list` |
| DELETE | `/api/marketing/voucher/{id}` | `marketing:voucher:remove` |
| GET | `/api/marketing/voucher/{id}` | `marketing:voucher:list` |
| GET | `/api/member/member` | `member:member:list` |
| POST | `/api/member/member` | `member:member:save` |
| PUT | `/api/member/member` | `member:member:update` |
| GET | `/api/member/member-relation` | `member:memberRelation:list` |
| POST | `/api/member/member-relation` | `member:memberRelation:save` |
| PUT | `/api/member/member-relation` | `member:memberRelation:update` |
| DELETE | `/api/member/member-relation/batch` | `member:memberRelation:remove` |
| POST | `/api/member/member-relation/batch` | `member:memberRelation:save` |
| PUT | `/api/member/member-relation/batch` | `member:memberRelation:update` |
| GET | `/api/member/member-relation/page` | `member:memberRelation:list` |
| DELETE | `/api/member/member-relation/{id}` | `member:memberRelation:remove` |
| GET | `/api/member/member-relation/{id}` | `member:memberRelation:list` |
| DELETE | `/api/member/member/batch` | `member:member:remove` |
| POST | `/api/member/member/batch` | `member:member:save` |
| PUT | `/api/member/member/batch` | `member:member:update` |
| GET | `/api/member/member/page` | `member:member:list` |
| PUT | `/api/member/member/state` | `member:member:update` |
| PUT | `/api/member/member/updateRebateMoney` | `member:member:update` |
| PUT | `/api/member/member/updateRebatePercentage` | `member:member:update` |
| PUT | `/api/member/member/updateRechargeBalance` | `member:member:update` |
| DELETE | `/api/member/member/{id}` | `member:member:remove` |
| GET | `/api/member/member/{id}` | `member:member:list` |
| GET | `/api/member/rebate-record` | `member:rebateRecord:list` |
| POST | `/api/member/rebate-record` | `member:rebateRecord:save` |
| PUT | `/api/member/rebate-record` | `member:rebateRecord:update` |
| DELETE | `/api/member/rebate-record/batch` | `member:rebateRecord:remove` |
| POST | `/api/member/rebate-record/batch` | `member:rebateRecord:save` |
| PUT | `/api/member/rebate-record/batch` | `member:rebateRecord:update` |
| GET | `/api/member/rebate-record/page` | `member:rebateRecord:list` |
| DELETE | `/api/member/rebate-record/{id}` | `member:rebateRecord:remove` |
| GET | `/api/member/rebate-record/{id}` | `member:rebateRecord:list` |
| GET | `/api/member/withdraw-record` | `member:withdrawRecord:list` |
| POST | `/api/member/withdraw-record` | `member:withdrawRecord:save` |
| PUT | `/api/member/withdraw-record` | `member:withdrawRecord:update` |
| DELETE | `/api/member/withdraw-record/batch` | `member:withdrawRecord:remove` |
| POST | `/api/member/withdraw-record/batch` | `member:withdrawRecord:save` |
| PUT | `/api/member/withdraw-record/batch` | `member:withdrawRecord:update` |
| PUT | `/api/member/withdraw-record/finishWithdraw` | `member:withdrawRecord:update` |
| GET | `/api/member/withdraw-record/page` | `member:withdrawRecord:list` |
| DELETE | `/api/member/withdraw-record/{id}` | `member:withdrawRecord:remove` |
| GET | `/api/member/withdraw-record/{id}` | `member:withdrawRecord:list` |
| GET | `/api/product/card-secret` | `product:cardSecret:list` |
| POST | `/api/product/card-secret` | `product:cardSecret:save` |
| PUT | `/api/product/card-secret` | `product:cardSecret:update` |
| DELETE | `/api/product/card-secret/batch` | `product:cardSecret:remove` |
| POST | `/api/product/card-secret/batch` | `product:cardSecret:save` |
| PUT | `/api/product/card-secret/batch` | `product:cardSecret:update` |
| DELETE | `/api/product/card-secret/clena-all-card-secret` | `product:cardSecret:remove` |
| GET | `/api/product/card-secret/export` | `product:cardSecret:list` |
| GET | `/api/product/card-secret/page` | `product:cardSecret:list` |
| GET | `/api/product/card-secret/pageRecycle` | `product:cardSecret:list` |
| DELETE | `/api/product/card-secret/recoverCard/{id}` | `product:cardSecret:update` |
| DELETE | `/api/product/card-secret/recoverCardBatch` | `product:cardSecret:update` |
| GET | `/api/product/card-secret/screen-secret-page` | `product:cardSecret:list` |
| PUT | `/api/product/card-secret/status` | `product:cardSecret:update` |
| DELETE | `/api/product/card-secret/throwCard/{id}` | `product:cardSecret:update` |
| DELETE | `/api/product/card-secret/throwCardBatch` | `product:cardSecret:update` |
| DELETE | `/api/product/card-secret/{id}` | `product:cardSecret:remove` |
| GET | `/api/product/card-secret/{id}` | `product:cardSecret:list` |
| GET | `/api/product/category` | `product:category:list` |
| POST | `/api/product/category` | `product:category:save` |
| PUT | `/api/product/category` | `product:category:update` |
| DELETE | `/api/product/category/batch` | `product:category:remove` |
| POST | `/api/product/category/batch` | `product:category:save` |
| PUT | `/api/product/category/batch` | `product:category:update` |
| DELETE | `/api/product/category/batchCopyCategroy/{id}` | `product:product:update` |
| GET | `/api/product/category/page` | `product:category:list` |
| PUT | `/api/product/category/status` | `product:category:update` |
| DELETE | `/api/product/category/{id}` | `product:category:remove` |
| GET | `/api/product/category/{id}` | `product:category:list` |
| GET | `/api/product/classify` | `product:classify:list` |
| POST | `/api/product/classify` | `product:classify:save` |
| PUT | `/api/product/classify` | `product:classify:update` |
| DELETE | `/api/product/classify/batch` | `product:classify:remove` |
| POST | `/api/product/classify/batch` | `product:classify:save` |
| PUT | `/api/product/classify/batch` | `product:classify:update` |
| GET | `/api/product/classify/page` | `product:classify:list` |
| PUT | `/api/product/classify/status` | `product:classify:update` |
| DELETE | `/api/product/classify/{id}` | `product:classify:remove` |
| GET | `/api/product/classify/{id}` | `product:classify:list` |
| GET | `/api/product/product` | `product:product:list` |
| POST | `/api/product/product` | `product:product:save` |
| PUT | `/api/product/product` | `product:product:update` |
| GET | `/api/product/product-category` | `product:productCategory:list` |
| POST | `/api/product/product-category` | `product:productCategory:save` |
| PUT | `/api/product/product-category` | `product:productCategory:update` |
| DELETE | `/api/product/product-category/batch` | `product:productCategory:remove` |
| POST | `/api/product/product-category/batch` | `product:productCategory:save` |
| PUT | `/api/product/product-category/batch` | `product:productCategory:update` |
| GET | `/api/product/product-category/page` | `product:productCategory:list` |
| DELETE | `/api/product/product-category/{id}` | `product:productCategory:remove` |
| GET | `/api/product/product-category/{id}` | `product:productCategory:list` |
| DELETE | `/api/product/product/batch` | `product:product:remove` |
| POST | `/api/product/product/batch` | `product:product:save` |
| PUT | `/api/product/product/batch` | `product:product:update` |
| DELETE | `/api/product/product/batchCopyProduct` | `product:product:update` |
| GET | `/api/product/product/page` | `product:product:list` |
| PUT | `/api/product/product/status` | `product:product:update` |
| DELETE | `/api/product/product/{id}` | `product:product:remove` |
| GET | `/api/product/product/{id}` | `product:product:list` |
| GET | `/api/settings/pay-config` | `settings:payConfig:list` |
| POST | `/api/settings/pay-config` | `settings:payConfig:save` |
| PUT | `/api/settings/pay-config` | `settings:payConfig:update` |
| DELETE | `/api/settings/pay-config/batch` | `settings:payConfig:remove` |
| POST | `/api/settings/pay-config/batch` | `settings:payConfig:save` |
| PUT | `/api/settings/pay-config/batch` | `settings:payConfig:update` |
| PUT | `/api/settings/pay-config/handlingMobileStatus` | `settings:payConfig:update` |
| PUT | `/api/settings/pay-config/handlingPcStatus` | `settings:payConfig:update` |
| GET | `/api/settings/pay-config/page` | `settings:payConfig:list` |
| PUT | `/api/settings/pay-config/status` | `settings:payConfig:update` |
| DELETE | `/api/settings/pay-config/{id}` | `settings:payConfig:remove` |
| GET | `/api/settings/pay-config/{id}` | `settings:payConfig:list` |
| GET | `/api/settings/store-setting` | `settings:storeSetting:list` |
| POST | `/api/settings/store-setting` | `settings:storeSetting:save` |
| PUT | `/api/settings/store-setting` | `settings:storeSetting:update` |
| DELETE | `/api/settings/store-setting/batch` | `settings:storeSetting:remove` |
| POST | `/api/settings/store-setting/batch` | `settings:storeSetting:save` |
| PUT | `/api/settings/store-setting/batch` | `settings:storeSetting:update` |
| GET | `/api/settings/store-setting/page` | `settings:storeSetting:list` |
| DELETE | `/api/settings/store-setting/{id}` | `settings:storeSetting:remove` |
| GET | `/api/settings/store-setting/{id}` | `settings:storeSetting:list` |
| GET | `/api/system/dictionary` | `sys:dict:list` |
| POST | `/api/system/dictionary` | `sys:dict:save` |
| PUT | `/api/system/dictionary` | `sys:dict:update` |
| GET | `/api/system/dictionary-data` | `sys:dict:list` |
| POST | `/api/system/dictionary-data` | `sys:dict:save` |
| PUT | `/api/system/dictionary-data` | `sys:dict:update` |
| DELETE | `/api/system/dictionary-data/batch` | `sys:dict:remove` |
| POST | `/api/system/dictionary-data/batch` | `sys:dict:save` |
| GET | `/api/system/dictionary-data/page` | `sys:dict:list` |
| DELETE | `/api/system/dictionary-data/{id}` | `sys:dict:remove` |
| GET | `/api/system/dictionary-data/{id}` | `sys:dict:list` |
| DELETE | `/api/system/dictionary/batch` | `sys:dict:remove` |
| POST | `/api/system/dictionary/batch` | `sys:dict:save` |
| GET | `/api/system/dictionary/page` | `sys:dict:list` |
| DELETE | `/api/system/dictionary/{id}` | `sys:dict:remove` |
| GET | `/api/system/dictionary/{id}` | `sys:dict:list` |
| POST | `/api/system/email` | `sys:email:send` |
| GET | `/api/system/login-record` | `sys:login-record:list` |
| DELETE | `/api/system/login-record/batch` | `sys:login-record:remove` |
| DELETE | `/api/system/login-record/batch-all` | `sys:login-record:remove` |
| GET | `/api/system/login-record/page` | `sys:login-record:list` |
| GET | `/api/system/login-record/{id}` | `sys:login-record:list` |
| GET | `/api/system/menu` | `sys:menu:list` |
| POST | `/api/system/menu` | `sys:menu:save` |
| PUT | `/api/system/menu` | `sys:menu:update` |
| DELETE | `/api/system/menu/batch` | `sys:menu:remove` |
| POST | `/api/system/menu/batch` | `sys:menu:save` |
| PUT | `/api/system/menu/batch` | `sys:menu:update` |
| GET | `/api/system/menu/page` | `sys:menu:list` |
| DELETE | `/api/system/menu/{id}` | `sys:menu:remove` |
| GET | `/api/system/menu/{id}` | `sys:menu:list` |
| GET | `/api/system/operation-record` | `sys:operation-record:list` |
| DELETE | `/api/system/operation-record/batch` | `sys:operation-record:remove` |
| DELETE | `/api/system/operation-record/batch-all` | `sys:operation-record:remove` |
| GET | `/api/system/operation-record/page` | `sys:operation-record:list` |
| GET | `/api/system/operation-record/{id}` | `sys:operation-record:list` |
| GET | `/api/system/organization` | `sys:org:list` |
| POST | `/api/system/organization` | `sys:org:save` |
| PUT | `/api/system/organization` | `sys:org:update` |
| DELETE | `/api/system/organization/batch` | `sys:org:remove` |
| POST | `/api/system/organization/batch` | `sys:org:save` |
| PUT | `/api/system/organization/batch` | `sys:org:update` |
| GET | `/api/system/organization/page` | `sys:org:list` |
| DELETE | `/api/system/organization/{id}` | `sys:org:remove` |
| GET | `/api/system/organization/{id}` | `sys:org:list` |
| GET | `/api/system/role` | `sys:role:list` |
| POST | `/api/system/role` | `sys:role:save` |
| PUT | `/api/system/role` | `sys:role:update` |
| DELETE | `/api/system/role-menu/{id}` | `sys:role:update` |
| GET | `/api/system/role-menu/{id}` | `sys:role:list` |
| POST | `/api/system/role-menu/{id}` | `sys:role:update` |
| PUT | `/api/system/role-menu/{id}` | `sys:role:update` |
| DELETE | `/api/system/role/batch` | `sys:role:remove` |
| POST | `/api/system/role/batch` | `sys:role:save` |
| GET | `/api/system/role/page` | `sys:role:list` |
| DELETE | `/api/system/role/{id}` | `sys:role:remove` |
| GET | `/api/system/role/{id}` | `sys:role:list` |
| GET | `/api/system/user` | `sys:user:list` |
| POST | `/api/system/user` | `sys:user:save` |
| PUT | `/api/system/user` | `sys:user:update` |
| POST | `/api/system/user-file` | `sys:auth:user` |
| PUT | `/api/system/user-file` | `sys:auth:user` |
| DELETE | `/api/system/user-file/batch` | `sys:auth:user` |
| DELETE | `/api/system/user-file/{id}` | `sys:auth:user` |
| DELETE | `/api/system/user/batch` | `sys:user:remove` |
| PUT | `/api/system/user/batch` | `sys:user:update` |
| GET | `/api/system/user/existence` | `sys:user:list` |
| POST | `/api/system/user/import` | `sys:user:save` |
| GET | `/api/system/user/page` | `sys:user:list` |
| PUT | `/api/system/user/password` | `sys:user:update` |
| PUT | `/api/system/user/password/batch` | `sys:user:update` |
| PUT | `/api/system/user/status` | `sys:user:update` |
| PUT | `/api/system/user/status/batch` | `sys:user:update` |
| DELETE | `/api/system/user/{id}` | `sys:user:remove` |
| GET | `/api/system/user/{id}` | `sys:user:list` |

## 自定义路由（非 Java 迁移）

| Method | Path | Authority |
| --- | --- | --- |
| GET | `/api/carousel/list` | 公开 |
| GET | `/api/settings/carousel/page` | `content:carousel:list` |
| GET | `/api/settings/carousel/list` | `content:carousel:list` |
| POST | `/api/settings/carousel` | `content:carousel:save` |
| PUT | `/api/settings/carousel` | `content:carousel:update` |
| PUT | `/api/settings/carousel/status` | `content:carousel:update` |
| DELETE | `/api/settings/carousel/batch` | `content:carousel:remove` |
| DELETE | `/api/settings/carousel/{id}` | `content:carousel:remove` |
