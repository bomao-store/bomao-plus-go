package router

import (
	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/handler"
)

// resellerSpecs contains the white-label reseller routes. They are Go-owned
// extensions and therefore intentionally excluded from the Java parity table.
var resellerSpecs = []RouteSpec{
	// Storefront (host resolved from X-Site-Host / Host).
	{Method: "GET", Path: "/api/reseller/public/site", OriginalPath: "/api/reseller/public/site", Access: AccessPublic, Controller: "ResellerController", JavaMethod: "publicSite", HandlerKey: "ResellerController.publicSite", Module: "分销站点", Description: "查询当前域名分销站点配置"},
	// Member console.
	{Method: "GET", Path: "/api/reseller/profile", OriginalPath: "/api/reseller/profile", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "profile", HandlerKey: "ResellerController.profile", Module: "分销中心", Description: "查询我的分销商资料"},
	{Method: "POST", Path: "/api/reseller/apply", OriginalPath: "/api/reseller/apply", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "apply", HandlerKey: "ResellerController.apply", Module: "分销中心", Description: "申请成为分销商"},
	{Method: "GET", Path: "/api/reseller/domains", OriginalPath: "/api/reseller/domains", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "domains", HandlerKey: "ResellerController.domains", Module: "分销中心", Description: "查询我的分销域名"},
	{Method: "POST", Path: "/api/reseller/domains", OriginalPath: "/api/reseller/domains", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "domainSubmit", HandlerKey: "ResellerController.domainSubmit", Module: "分销中心", Description: "提交分销域名"},
	{Method: "GET", Path: "/api/reseller/site-config", OriginalPath: "/api/reseller/site-config", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "siteConfigGet", HandlerKey: "ResellerController.siteConfigGet", Module: "分销中心", Description: "查询我的分销站点配置"},
	{Method: "PUT", Path: "/api/reseller/site-config", OriginalPath: "/api/reseller/site-config", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "siteConfigSave", HandlerKey: "ResellerController.siteConfigSave", Module: "分销中心", Description: "保存我的分销站点配置"},
	{Method: "GET", Path: "/api/reseller/products", OriginalPath: "/api/reseller/products", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "products", HandlerKey: "ResellerController.products", Module: "分销中心", Description: "查询我的分销商品配置"},
	{Method: "POST", Path: "/api/reseller/product-settings", OriginalPath: "/api/reseller/product-settings", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "productSettingsSave", HandlerKey: "ResellerController.productSettingsSave", Module: "分销中心", Description: "保存我的分销商品配置"},
	{Method: "DELETE", Path: "/api/reseller/product-settings/:id", OriginalPath: "/api/reseller/product-settings/{id}", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "productSettingsDelete", HandlerKey: "ResellerController.productSettingsDelete", Module: "分销中心", Description: "删除我的分销商品配置"},
	{Method: "GET", Path: "/api/reseller/orders", OriginalPath: "/api/reseller/orders", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "orders", HandlerKey: "ResellerController.orders", Module: "分销中心", Description: "查询我的分销订单"},
	{Method: "GET", Path: "/api/reseller/orders/:orderId", OriginalPath: "/api/reseller/orders/{orderId}", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "orderDetail", HandlerKey: "ResellerController.orderDetail", Module: "分销中心", Description: "查询我的分销订单详情"},
	{Method: "GET", Path: "/api/reseller/finance", OriginalPath: "/api/reseller/finance", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "finance", HandlerKey: "ResellerController.finance", Module: "分销中心", Description: "查询我的分销财务"},
	{Method: "GET", Path: "/api/reseller/ledger", OriginalPath: "/api/reseller/ledger", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "ledger", HandlerKey: "ResellerController.ledger", Module: "分销中心", Description: "查询我的分销流水"},
	{Method: "GET", Path: "/api/reseller/withdraws", OriginalPath: "/api/reseller/withdraws", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "withdraws", HandlerKey: "ResellerController.withdraws", Module: "分销中心", Description: "查询我的分销提现"},
	{Method: "POST", Path: "/api/reseller/withdraws", OriginalPath: "/api/reseller/withdraws", Access: AccessOptional, Controller: "ResellerController", JavaMethod: "withdrawApply", HandlerKey: "ResellerController.withdrawApply", Module: "分销中心", Description: "申请分销提现"},

	// Admin console.
	{Method: "GET", Path: "/api/reseller/admin/overview", OriginalPath: "/api/reseller/admin/overview", Authority: "reseller:overview:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "overview", HandlerKey: "ResellerController.adminOverview", Module: "分销概览", Description: "查询分销概览"},
	{Method: "GET", Path: "/api/reseller/admin/profiles", OriginalPath: "/api/reseller/admin/profiles", Authority: "reseller:profile:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "profiles", HandlerKey: "ResellerController.adminProfiles", Module: "分销商管理", Description: "查询分销商"},
	{Method: "GET", Path: "/api/reseller/admin/profiles/:id", OriginalPath: "/api/reseller/admin/profiles/{id}", Authority: "reseller:profile:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "profileDetail", HandlerKey: "ResellerController.adminProfileDetail", Module: "分销商管理", Description: "查询分销商详情"},
	{Method: "POST", Path: "/api/reseller/admin/profiles/:id/approve", OriginalPath: "/api/reseller/admin/profiles/{id}/approve", Authority: "reseller:profile:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "approve", HandlerKey: "ResellerController.adminApprove", Module: "分销商管理", Description: "审核通过分销商", OpLog: true, ParamLog: true},
	{Method: "POST", Path: "/api/reseller/admin/profiles/:id/reject", OriginalPath: "/api/reseller/admin/profiles/{id}/reject", Authority: "reseller:profile:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "reject", HandlerKey: "ResellerController.adminReject", Module: "分销商管理", Description: "拒绝分销商申请", OpLog: true, ParamLog: true},
	{Method: "POST", Path: "/api/reseller/admin/profiles/:id/disable", OriginalPath: "/api/reseller/admin/profiles/{id}/disable", Authority: "reseller:profile:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "disable", HandlerKey: "ResellerController.adminDisable", Module: "分销商管理", Description: "停用分销商", OpLog: true, ParamLog: true},
	{Method: "POST", Path: "/api/reseller/admin/profiles/:id/restore", OriginalPath: "/api/reseller/admin/profiles/{id}/restore", Authority: "reseller:profile:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "restore", HandlerKey: "ResellerController.adminRestore", Module: "分销商管理", Description: "恢复分销商", OpLog: true},
	{Method: "POST", Path: "/api/reseller/admin/profiles/:id/config", OriginalPath: "/api/reseller/admin/profiles/{id}/config", Authority: "reseller:profile:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "config", HandlerKey: "ResellerController.adminConfig", Module: "分销商管理", Description: "修改分销商配置", OpLog: true, ParamLog: true},
	{Method: "POST", Path: "/api/reseller/admin/profiles/:id/subdomain", OriginalPath: "/api/reseller/admin/profiles/{id}/subdomain", Authority: "reseller:profile:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "subdomain", HandlerKey: "ResellerController.adminSubdomain", Module: "分销商管理", Description: "分配分销子域名", OpLog: true, ParamLog: true},
	{Method: "GET", Path: "/api/reseller/admin/domains", OriginalPath: "/api/reseller/admin/domains", Authority: "reseller:domain:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "domains", HandlerKey: "ResellerController.adminDomains", Module: "分销域名", Description: "查询分销域名"},
	{Method: "POST", Path: "/api/reseller/admin/domains/:id/approve", OriginalPath: "/api/reseller/admin/domains/{id}/approve", Authority: "reseller:domain:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "domainApprove", HandlerKey: "ResellerController.adminDomainApprove", Module: "分销域名", Description: "审核通过分销域名", OpLog: true},
	{Method: "POST", Path: "/api/reseller/admin/domains/:id/disable", OriginalPath: "/api/reseller/admin/domains/{id}/disable", Authority: "reseller:domain:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "domainDisable", HandlerKey: "ResellerController.adminDomainDisable", Module: "分销域名", Description: "停用分销域名", OpLog: true},
	{Method: "POST", Path: "/api/reseller/admin/domains/:id/primary", OriginalPath: "/api/reseller/admin/domains/{id}/primary", Authority: "reseller:domain:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "domainPrimary", HandlerKey: "ResellerController.adminDomainPrimary", Module: "分销域名", Description: "设置主域名", OpLog: true},
	{Method: "GET", Path: "/api/reseller/admin/site-configs", OriginalPath: "/api/reseller/admin/site-configs", Authority: "reseller:siteConfig:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "siteConfigs", HandlerKey: "ResellerController.adminSiteConfigs", Module: "分销站点", Description: "查询分销站点配置"},
	{Method: "GET", Path: "/api/reseller/admin/site-configs/:resellerId", OriginalPath: "/api/reseller/admin/site-configs/{resellerId}", Authority: "reseller:siteConfig:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "siteConfigGet", HandlerKey: "ResellerController.adminSiteConfigGet", Module: "分销站点", Description: "查询分销站点配置详情"},
	{Method: "PUT", Path: "/api/reseller/admin/site-configs/:resellerId", OriginalPath: "/api/reseller/admin/site-configs/{resellerId}", Authority: "reseller:siteConfig:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "siteConfigSave", HandlerKey: "ResellerController.adminSiteConfigSave", Module: "分销站点", Description: "保存分销站点配置", OpLog: true, ParamLog: true},
	{Method: "DELETE", Path: "/api/reseller/admin/site-configs/:resellerId", OriginalPath: "/api/reseller/admin/site-configs/{resellerId}", Authority: "reseller:siteConfig:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "siteConfigReset", HandlerKey: "ResellerController.adminSiteConfigReset", Module: "分销站点", Description: "重置分销站点配置", OpLog: true},
	{Method: "GET", Path: "/api/reseller/admin/product-settings/profiles", OriginalPath: "/api/reseller/admin/product-settings/profiles", Authority: "reseller:productSetting:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "productProfiles", HandlerKey: "ResellerController.adminProductProfiles", Module: "分销商品", Description: "查询可配置分销商"},
	{Method: "GET", Path: "/api/reseller/admin/product-settings/products", OriginalPath: "/api/reseller/admin/product-settings/products", Authority: "reseller:productSetting:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "productRows", HandlerKey: "ResellerController.adminProductRows", Module: "分销商品", Description: "查询分销商品配置"},
	{Method: "POST", Path: "/api/reseller/admin/product-settings", OriginalPath: "/api/reseller/admin/product-settings", Authority: "reseller:productSetting:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "productSave", HandlerKey: "ResellerController.adminProductSave", Module: "分销商品", Description: "保存分销商品配置", OpLog: true, ParamLog: true},
	{Method: "DELETE", Path: "/api/reseller/admin/product-settings/:id", OriginalPath: "/api/reseller/admin/product-settings/{id}", Authority: "reseller:productSetting:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "productDelete", HandlerKey: "ResellerController.adminProductDelete", Module: "分销商品", Description: "删除分销商品配置", OpLog: true},
	{Method: "GET", Path: "/api/reseller/admin/ledger", OriginalPath: "/api/reseller/admin/ledger", Authority: "reseller:ledger:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "ledger", HandlerKey: "ResellerController.adminLedger", Module: "分销流水", Description: "查询分销流水"},
	{Method: "GET", Path: "/api/reseller/admin/balances", OriginalPath: "/api/reseller/admin/balances", Authority: "reseller:balance:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "balances", HandlerKey: "ResellerController.adminBalances", Module: "分销余额", Description: "查询分销余额"},
	{Method: "GET", Path: "/api/reseller/admin/withdraws", OriginalPath: "/api/reseller/admin/withdraws", Authority: "reseller:withdraw:list", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "withdraws", HandlerKey: "ResellerController.adminWithdraws", Module: "分销提现", Description: "查询分销提现"},
	{Method: "POST", Path: "/api/reseller/admin/withdraws/:id/pay", OriginalPath: "/api/reseller/admin/withdraws/{id}/pay", Authority: "reseller:withdraw:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "withdrawPay", HandlerKey: "ResellerController.adminWithdrawPay", Module: "分销提现", Description: "确认提现打款", OpLog: true},
	{Method: "POST", Path: "/api/reseller/admin/withdraws/:id/reject", OriginalPath: "/api/reseller/admin/withdraws/{id}/reject", Authority: "reseller:withdraw:update", Access: AccessAuth, Controller: "ResellerAdminController", JavaMethod: "withdrawReject", HandlerKey: "ResellerController.adminWithdrawReject", Module: "分销提现", Description: "拒绝分销提现", OpLog: true, ParamLog: true},
}

// resolveResellerHandler maps reseller route keys to handlers.
func resolveResellerHandler(h *handler.Handler, key string) (gin.HandlerFunc, bool) {
	switch key {
	case "ResellerController.publicSite":
		return h.ResellerPublicSite, true
	case "ResellerController.profile":
		return h.ResellerProfile, true
	case "ResellerController.apply":
		return h.ResellerApply, true
	case "ResellerController.domains":
		return h.ResellerDomains, true
	case "ResellerController.domainSubmit":
		return h.ResellerDomainSubmit, true
	case "ResellerController.siteConfigGet":
		return h.ResellerSiteConfigGet, true
	case "ResellerController.siteConfigSave":
		return h.ResellerSiteConfigSave, true
	case "ResellerController.products":
		return h.ResellerProducts, true
	case "ResellerController.productSettingsSave":
		return h.ResellerProductSettingsSave, true
	case "ResellerController.productSettingsDelete":
		return h.ResellerProductSettingsDelete, true
	case "ResellerController.orders":
		return h.ResellerOrders, true
	case "ResellerController.orderDetail":
		return h.ResellerOrderDetail, true
	case "ResellerController.finance":
		return h.ResellerFinance, true
	case "ResellerController.ledger":
		return h.ResellerLedger, true
	case "ResellerController.withdraws":
		return h.ResellerWithdraws, true
	case "ResellerController.withdrawApply":
		return h.ResellerWithdrawApply, true
	case "ResellerController.adminOverview":
		return h.ResellerAdminOverview, true
	case "ResellerController.adminProfiles":
		return h.ResellerAdminProfiles, true
	case "ResellerController.adminProfileDetail":
		return h.ResellerAdminProfileDetail, true
	case "ResellerController.adminApprove":
		return h.ResellerAdminApprove, true
	case "ResellerController.adminReject":
		return h.ResellerAdminReject, true
	case "ResellerController.adminDisable":
		return h.ResellerAdminDisable, true
	case "ResellerController.adminRestore":
		return h.ResellerAdminRestore, true
	case "ResellerController.adminConfig":
		return h.ResellerAdminProfileConfig, true
	case "ResellerController.adminSubdomain":
		return h.ResellerAdminSubdomain, true
	case "ResellerController.adminDomains":
		return h.ResellerAdminDomains, true
	case "ResellerController.adminDomainApprove":
		return h.ResellerAdminDomainApprove, true
	case "ResellerController.adminDomainDisable":
		return h.ResellerAdminDomainDisable, true
	case "ResellerController.adminDomainPrimary":
		return h.ResellerAdminDomainPrimary, true
	case "ResellerController.adminSiteConfigs":
		return h.ResellerAdminSiteConfigs, true
	case "ResellerController.adminSiteConfigGet":
		return h.ResellerAdminSiteConfigGet, true
	case "ResellerController.adminSiteConfigSave":
		return h.ResellerAdminSiteConfigSave, true
	case "ResellerController.adminSiteConfigReset":
		return h.ResellerAdminSiteConfigReset, true
	case "ResellerController.adminProductProfiles":
		return h.ResellerAdminProductProfiles, true
	case "ResellerController.adminProductRows":
		return h.ResellerAdminProductRows, true
	case "ResellerController.adminProductSave":
		return h.ResellerAdminProductSettingsSave, true
	case "ResellerController.adminProductDelete":
		return h.ResellerAdminProductSettingsDelete, true
	case "ResellerController.adminLedger":
		return h.ResellerAdminLedger, true
	case "ResellerController.adminBalances":
		return h.ResellerAdminBalances, true
	case "ResellerController.adminWithdraws":
		return h.ResellerAdminWithdraws, true
	case "ResellerController.adminWithdrawPay":
		return h.ResellerAdminWithdrawPay, true
	case "ResellerController.adminWithdrawReject":
		return h.ResellerAdminWithdrawReject, true
	}
	return nil, false
}
