package router

import (
	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/handler"
)

// integrationSpecs contains the upstream/downstream integration routes.
var integrationSpecs = []RouteSpec{
	// Connections
	{Method: "GET", Path: "/api/integration/admin/connections", OriginalPath: "/api/integration/admin/connections", Authority: "integration:connection:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "connections", HandlerKey: "IntegrationController.connections", Module: "对接管理", Description: "查询站点连接"},
	{Method: "POST", Path: "/api/integration/admin/connections", OriginalPath: "/api/integration/admin/connections", Authority: "integration:connection:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "connectionCreate", HandlerKey: "IntegrationController.connectionCreate", Module: "对接管理", Description: "新增站点连接", OpLog: true, ParamLog: true},
	{Method: "GET", Path: "/api/integration/admin/connections/:id", OriginalPath: "/api/integration/admin/connections/{id}", Authority: "integration:connection:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "connectionGet", HandlerKey: "IntegrationController.connectionGet", Module: "对接管理", Description: "查询站点连接详情"},
	{Method: "PUT", Path: "/api/integration/admin/connections/:id", OriginalPath: "/api/integration/admin/connections/{id}", Authority: "integration:connection:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "connectionUpdate", HandlerKey: "IntegrationController.connectionUpdate", Module: "对接管理", Description: "修改站点连接", OpLog: true, ParamLog: true},
	{Method: "DELETE", Path: "/api/integration/admin/connections/:id", OriginalPath: "/api/integration/admin/connections/{id}", Authority: "integration:connection:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "connectionDelete", HandlerKey: "IntegrationController.connectionDelete", Module: "对接管理", Description: "删除站点连接", OpLog: true},
	{Method: "POST", Path: "/api/integration/admin/connections/:id/ping", OriginalPath: "/api/integration/admin/connections/{id}/ping", Authority: "integration:connection:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "ping", HandlerKey: "IntegrationController.connectionPing", Module: "对接管理", Description: "测试站点连接", OpLog: true},
	{Method: "PUT", Path: "/api/integration/admin/connections/:id/status", OriginalPath: "/api/integration/admin/connections/{id}/status", Authority: "integration:connection:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "status", HandlerKey: "IntegrationController.connectionStatus", Module: "对接管理", Description: "修改连接状态", OpLog: true, ParamLog: true},
	{Method: "GET", Path: "/api/integration/admin/connections/:id/categories", OriginalPath: "/api/integration/admin/connections/{id}/categories", Authority: "integration:connection:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "categories", HandlerKey: "IntegrationController.connectionCategories", Module: "对接管理", Description: "查询上游分类"},
	{Method: "GET", Path: "/api/integration/admin/connections/:id/category-counts", OriginalPath: "/api/integration/admin/connections/{id}/category-counts", Authority: "integration:connection:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "categoryCounts", HandlerKey: "IntegrationController.connectionCategoryCounts", Module: "对接管理", Description: "统计上游分类商品数"},
	{Method: "POST", Path: "/api/integration/admin/connections/:id/reapply-markup", OriginalPath: "/api/integration/admin/connections/{id}/reapply-markup", Authority: "integration:connection:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "reapplyMarkup", HandlerKey: "IntegrationController.connectionReapplyMarkup", Module: "对接管理", Description: "重新应用加价", OpLog: true},

	// Upstream catalog for import
	{Method: "GET", Path: "/api/integration/admin/upstream-products", OriginalPath: "/api/integration/admin/upstream-products", Authority: "integration:mapping:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "upstreamProducts", HandlerKey: "IntegrationController.upstreamProducts", Module: "对接管理", Description: "查询上游商品"},
	{Method: "GET", Path: "/api/integration/admin/upstream-categories", OriginalPath: "/api/integration/admin/upstream-categories", Authority: "integration:mapping:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "upstreamCategories", HandlerKey: "IntegrationController.upstreamCategories", Module: "对接管理", Description: "查询上游分类"},

	// Mappings
	{Method: "GET", Path: "/api/integration/admin/mappings", OriginalPath: "/api/integration/admin/mappings", Authority: "integration:mapping:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappings", HandlerKey: "IntegrationController.mappings", Module: "对接管理", Description: "查询商品映射"},
	{Method: "GET", Path: "/api/integration/admin/mappings/:id", OriginalPath: "/api/integration/admin/mappings/{id}", Authority: "integration:mapping:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingGet", HandlerKey: "IntegrationController.mappingGet", Module: "对接管理", Description: "查询商品映射详情"},
	{Method: "POST", Path: "/api/integration/admin/mappings/import", OriginalPath: "/api/integration/admin/mappings/import", Authority: "integration:mapping:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingImport", HandlerKey: "IntegrationController.mappingImport", Module: "对接管理", Description: "导入上游商品", OpLog: true, ParamLog: true},
	{Method: "POST", Path: "/api/integration/admin/mappings/batch-import", OriginalPath: "/api/integration/admin/mappings/batch-import", Authority: "integration:mapping:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingBatchImport", HandlerKey: "IntegrationController.mappingBatchImport", Module: "对接管理", Description: "批量导入上游商品", OpLog: true, ParamLog: true},
	{Method: "POST", Path: "/api/integration/admin/mappings/batch-import-by-category", OriginalPath: "/api/integration/admin/mappings/batch-import-by-category", Authority: "integration:mapping:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingBatchImportByCategory", HandlerKey: "IntegrationController.mappingBatchImportByCategory", Module: "对接管理", Description: "按上游分类批量导入", OpLog: true, ParamLog: true},
	{Method: "POST", Path: "/api/integration/admin/mappings/:id/sync", OriginalPath: "/api/integration/admin/mappings/{id}/sync", Authority: "integration:mapping:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingSync", HandlerKey: "IntegrationController.mappingSync", Module: "对接管理", Description: "同步商品映射", OpLog: true},
	{Method: "POST", Path: "/api/integration/admin/mappings/batch-sync", OriginalPath: "/api/integration/admin/mappings/batch-sync", Authority: "integration:mapping:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingBatchSync", HandlerKey: "IntegrationController.mappingBatchSync", Module: "对接管理", Description: "批量同步商品映射", OpLog: true, ParamLog: true},
	{Method: "PUT", Path: "/api/integration/admin/mappings/:id/status", OriginalPath: "/api/integration/admin/mappings/{id}/status", Authority: "integration:mapping:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingStatus", HandlerKey: "IntegrationController.mappingStatus", Module: "对接管理", Description: "修改映射状态", OpLog: true, ParamLog: true},
	{Method: "POST", Path: "/api/integration/admin/mappings/batch-status", OriginalPath: "/api/integration/admin/mappings/batch-status", Authority: "integration:mapping:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingBatchStatus", HandlerKey: "IntegrationController.mappingBatchStatus", Module: "对接管理", Description: "批量修改映射状态", OpLog: true, ParamLog: true},
	{Method: "DELETE", Path: "/api/integration/admin/mappings/:id", OriginalPath: "/api/integration/admin/mappings/{id}", Authority: "integration:mapping:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingDelete", HandlerKey: "IntegrationController.mappingDelete", Module: "对接管理", Description: "删除商品映射", OpLog: true},
	{Method: "POST", Path: "/api/integration/admin/mappings/batch-delete", OriginalPath: "/api/integration/admin/mappings/batch-delete", Authority: "integration:mapping:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "mappingBatchDelete", HandlerKey: "IntegrationController.mappingBatchDelete", Module: "对接管理", Description: "批量删除商品映射", OpLog: true, ParamLog: true},

	// Procurement
	{Method: "GET", Path: "/api/integration/admin/procurements", OriginalPath: "/api/integration/admin/procurements", Authority: "integration:procurement:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "procurements", HandlerKey: "IntegrationController.procurements", Module: "对接管理", Description: "查询采购单"},
	{Method: "GET", Path: "/api/integration/admin/procurements/stats", OriginalPath: "/api/integration/admin/procurements/stats", Authority: "integration:procurement:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "procurementStats", HandlerKey: "IntegrationController.procurementStats", Module: "对接管理", Description: "采购单统计"},
	{Method: "GET", Path: "/api/integration/admin/procurements/:id", OriginalPath: "/api/integration/admin/procurements/{id}", Authority: "integration:procurement:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "procurementGet", HandlerKey: "IntegrationController.procurementGet", Module: "对接管理", Description: "查询采购单详情"},
	{Method: "GET", Path: "/api/integration/admin/procurements/:id/payload", OriginalPath: "/api/integration/admin/procurements/{id}/payload", Authority: "integration:procurement:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "procurementPayload", HandlerKey: "IntegrationController.procurementPayload", Module: "对接管理", Description: "下载上游交付内容"},
	{Method: "POST", Path: "/api/integration/admin/procurements/:id/retry", OriginalPath: "/api/integration/admin/procurements/{id}/retry", Authority: "integration:procurement:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "procurementRetry", HandlerKey: "IntegrationController.procurementRetry", Module: "对接管理", Description: "重试采购单", OpLog: true},
	{Method: "POST", Path: "/api/integration/admin/procurements/:id/cancel", OriginalPath: "/api/integration/admin/procurements/{id}/cancel", Authority: "integration:procurement:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "procurementCancel", HandlerKey: "IntegrationController.procurementCancel", Module: "对接管理", Description: "取消采购单", OpLog: true},

	// Reconciliation
	{Method: "POST", Path: "/api/integration/admin/reconciliation/run", OriginalPath: "/api/integration/admin/reconciliation/run", Authority: "integration:reconciliation:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "reconciliationRun", HandlerKey: "IntegrationController.reconciliationRun", Module: "对接管理", Description: "发起对账", OpLog: true, ParamLog: true},
	{Method: "GET", Path: "/api/integration/admin/reconciliation/jobs", OriginalPath: "/api/integration/admin/reconciliation/jobs", Authority: "integration:reconciliation:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "reconciliationJobs", HandlerKey: "IntegrationController.reconciliationJobs", Module: "对接管理", Description: "查询对账任务"},
	{Method: "GET", Path: "/api/integration/admin/reconciliation/jobs/:id", OriginalPath: "/api/integration/admin/reconciliation/jobs/{id}", Authority: "integration:reconciliation:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "reconciliationJob", HandlerKey: "IntegrationController.reconciliationJob", Module: "对接管理", Description: "查询对账详情"},
	{Method: "PUT", Path: "/api/integration/admin/reconciliation/items/:id/resolve", OriginalPath: "/api/integration/admin/reconciliation/items/{id}/resolve", Authority: "integration:reconciliation:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "reconciliationResolve", HandlerKey: "IntegrationController.reconciliationResolve", Module: "对接管理", Description: "处理对账差异", OpLog: true, ParamLog: true},

	// API credentials (admin)
	{Method: "GET", Path: "/api/integration/admin/credentials", OriginalPath: "/api/integration/admin/credentials", Authority: "integration:credential:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "credentials", HandlerKey: "IntegrationController.credentials", Module: "对接管理", Description: "查询API凭证"},
	{Method: "GET", Path: "/api/integration/admin/credentials/:id", OriginalPath: "/api/integration/admin/credentials/{id}", Authority: "integration:credential:list", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "credentialGet", HandlerKey: "IntegrationController.credentialGet", Module: "对接管理", Description: "查询API凭证详情"},
	{Method: "POST", Path: "/api/integration/admin/credentials/:id/approve", OriginalPath: "/api/integration/admin/credentials/{id}/approve", Authority: "integration:credential:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "credentialApprove", HandlerKey: "IntegrationController.credentialApprove", Module: "对接管理", Description: "审核通过API凭证", OpLog: true},
	{Method: "POST", Path: "/api/integration/admin/credentials/:id/reject", OriginalPath: "/api/integration/admin/credentials/{id}/reject", Authority: "integration:credential:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "credentialReject", HandlerKey: "IntegrationController.credentialReject", Module: "对接管理", Description: "拒绝API凭证", OpLog: true, ParamLog: true},
	{Method: "PUT", Path: "/api/integration/admin/credentials/:id/status", OriginalPath: "/api/integration/admin/credentials/{id}/status", Authority: "integration:credential:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "credentialStatus", HandlerKey: "IntegrationController.credentialStatus", Module: "对接管理", Description: "修改API凭证状态", OpLog: true, ParamLog: true},
	{Method: "DELETE", Path: "/api/integration/admin/credentials/:id", OriginalPath: "/api/integration/admin/credentials/{id}", Authority: "integration:credential:update", Access: AccessAuth, Controller: "IntegrationAdminController", JavaMethod: "credentialDelete", HandlerKey: "IntegrationController.credentialDelete", Module: "对接管理", Description: "删除API凭证", OpLog: true},

	// API credentials (member)
	{Method: "GET", Path: "/api/integration/api-credential", OriginalPath: "/api/integration/api-credential", Access: AccessOptional, Controller: "IntegrationController", JavaMethod: "myCredential", HandlerKey: "IntegrationController.myCredential", Module: "API对接", Description: "查询我的API凭证"},
	{Method: "POST", Path: "/api/integration/api-credential/apply", OriginalPath: "/api/integration/api-credential/apply", Access: AccessOptional, Controller: "IntegrationController", JavaMethod: "applyCredential", HandlerKey: "IntegrationController.applyCredential", Module: "API对接", Description: "申请API凭证"},
	{Method: "POST", Path: "/api/integration/api-credential/regenerate", OriginalPath: "/api/integration/api-credential/regenerate", Access: AccessOptional, Controller: "IntegrationController", JavaMethod: "regenerateCredential", HandlerKey: "IntegrationController.regenerateCredential", Module: "API对接", Description: "重置API凭证"},
	{Method: "PUT", Path: "/api/integration/api-credential/status", OriginalPath: "/api/integration/api-credential/status", Access: AccessOptional, Controller: "IntegrationController", JavaMethod: "myCredentialStatus", HandlerKey: "IntegrationController.myCredentialStatus", Module: "API对接", Description: "修改我的API凭证状态"},

	// Open upstream API
	{Method: "POST", Path: "/api/v1/upstream/ping", OriginalPath: "/api/v1/upstream/ping", Access: AccessPublic, Controller: "UpstreamController", JavaMethod: "ping", HandlerKey: "IntegrationController.upstreamPing", Module: "开放接口", Description: "上游连接测试"},
	{Method: "GET", Path: "/api/v1/upstream/categories", OriginalPath: "/api/v1/upstream/categories", Access: AccessPublic, Controller: "UpstreamController", JavaMethod: "categories", HandlerKey: "IntegrationController.apiCategories", Module: "开放接口", Description: "上游分类列表"},
	{Method: "GET", Path: "/api/v1/upstream/products", OriginalPath: "/api/v1/upstream/products", Access: AccessPublic, Controller: "UpstreamController", JavaMethod: "products", HandlerKey: "IntegrationController.upstreamProductList", Module: "开放接口", Description: "上游商品列表"},
	{Method: "GET", Path: "/api/v1/upstream/products/:id", OriginalPath: "/api/v1/upstream/products/{id}", Access: AccessPublic, Controller: "UpstreamController", JavaMethod: "product", HandlerKey: "IntegrationController.upstreamProductGet", Module: "开放接口", Description: "上游商品详情"},
	{Method: "POST", Path: "/api/v1/upstream/orders", OriginalPath: "/api/v1/upstream/orders", Access: AccessPublic, Controller: "UpstreamController", JavaMethod: "createOrder", HandlerKey: "IntegrationController.upstreamOrderCreate", Module: "开放接口", Description: "上游下单"},
	{Method: "GET", Path: "/api/v1/upstream/orders/:id", OriginalPath: "/api/v1/upstream/orders/{id}", Access: AccessPublic, Controller: "UpstreamController", JavaMethod: "getOrder", HandlerKey: "IntegrationController.upstreamOrderGet", Module: "开放接口", Description: "上游订单查询"},
	{Method: "POST", Path: "/api/v1/upstream/orders/:id/cancel", OriginalPath: "/api/v1/upstream/orders/{id}/cancel", Access: AccessPublic, Controller: "UpstreamController", JavaMethod: "cancelOrder", HandlerKey: "IntegrationController.upstreamOrderCancel", Module: "开放接口", Description: "上游订单取消"},
	{Method: "POST", Path: "/api/v1/upstream/callback", OriginalPath: "/api/v1/upstream/callback", Access: AccessPublic, Controller: "UpstreamController", JavaMethod: "callback", HandlerKey: "IntegrationController.upstreamCallback", Module: "开放接口", Description: "上游采购回调"},
}

func resolveIntegrationHandler(h *handler.Handler, key string) (gin.HandlerFunc, bool) {
	switch key {
	case "IntegrationController.connections":
		return h.IntegrationConnectionList, true
	case "IntegrationController.connectionCreate":
		return h.IntegrationConnectionCreate, true
	case "IntegrationController.connectionGet":
		return h.IntegrationConnectionGet, true
	case "IntegrationController.connectionUpdate":
		return h.IntegrationConnectionUpdate, true
	case "IntegrationController.connectionDelete":
		return h.IntegrationConnectionDelete, true
	case "IntegrationController.connectionPing":
		return h.IntegrationConnectionPing, true
	case "IntegrationController.connectionStatus":
		return h.IntegrationConnectionStatus, true
	case "IntegrationController.connectionCategories":
		return h.IntegrationConnectionCategories, true
	case "IntegrationController.connectionCategoryCounts":
		return h.IntegrationConnectionCategoryCounts, true
	case "IntegrationController.connectionReapplyMarkup":
		return h.IntegrationConnectionReapplyMarkup, true
	case "IntegrationController.upstreamProducts":
		return h.IntegrationUpstreamProducts, true
	case "IntegrationController.upstreamCategories":
		return h.IntegrationUpstreamCategories, true
	case "IntegrationController.mappings":
		return h.IntegrationMappingList, true
	case "IntegrationController.mappingGet":
		return h.IntegrationMappingGet, true
	case "IntegrationController.mappingImport":
		return h.IntegrationMappingImport, true
	case "IntegrationController.mappingBatchImport":
		return h.IntegrationMappingBatchImport, true
	case "IntegrationController.mappingBatchImportByCategory":
		return h.IntegrationMappingBatchImportByCategory, true
	case "IntegrationController.mappingSync":
		return h.IntegrationMappingSync, true
	case "IntegrationController.mappingBatchSync":
		return h.IntegrationMappingBatchSync, true
	case "IntegrationController.mappingStatus":
		return h.IntegrationMappingStatus, true
	case "IntegrationController.mappingBatchStatus":
		return h.IntegrationMappingBatchStatus, true
	case "IntegrationController.mappingDelete":
		return h.IntegrationMappingDelete, true
	case "IntegrationController.mappingBatchDelete":
		return h.IntegrationMappingBatchDelete, true
	case "IntegrationController.procurements":
		return h.IntegrationProcurementList, true
	case "IntegrationController.procurementStats":
		return h.IntegrationProcurementStats, true
	case "IntegrationController.procurementGet":
		return h.IntegrationProcurementGet, true
	case "IntegrationController.procurementPayload":
		return h.IntegrationProcurementPayload, true
	case "IntegrationController.procurementRetry":
		return h.IntegrationProcurementRetry, true
	case "IntegrationController.procurementCancel":
		return h.IntegrationProcurementCancel, true
	case "IntegrationController.reconciliationRun":
		return h.IntegrationReconciliationRun, true
	case "IntegrationController.reconciliationJobs":
		return h.IntegrationReconciliationJobs, true
	case "IntegrationController.reconciliationJob":
		return h.IntegrationReconciliationJob, true
	case "IntegrationController.reconciliationResolve":
		return h.IntegrationReconciliationResolve, true
	case "IntegrationController.credentials":
		return h.IntegrationCredentialList, true
	case "IntegrationController.credentialGet":
		return h.IntegrationCredentialGet, true
	case "IntegrationController.credentialApprove":
		return h.IntegrationCredentialApprove, true
	case "IntegrationController.credentialReject":
		return h.IntegrationCredentialReject, true
	case "IntegrationController.credentialStatus":
		return h.IntegrationCredentialStatus, true
	case "IntegrationController.credentialDelete":
		return h.IntegrationCredentialDelete, true
	case "IntegrationController.myCredential":
		return h.IntegrationMyCredential, true
	case "IntegrationController.applyCredential":
		return h.IntegrationApplyCredential, true
	case "IntegrationController.regenerateCredential":
		return h.IntegrationRegenerateCredential, true
	case "IntegrationController.myCredentialStatus":
		return h.IntegrationMyCredentialStatus, true
	case "IntegrationController.upstreamPing":
		return h.UpstreamPing, true
	case "IntegrationController.apiCategories":
		return h.UpstreamCategories, true
	case "IntegrationController.upstreamProductList":
		return h.UpstreamProductList, true
	case "IntegrationController.upstreamProductGet":
		return h.UpstreamProductGet, true
	case "IntegrationController.upstreamOrderCreate":
		return h.UpstreamOrderCreate, true
	case "IntegrationController.upstreamOrderGet":
		return h.UpstreamOrderGet, true
	case "IntegrationController.upstreamOrderCancel":
		return h.UpstreamOrderCancel, true
	case "IntegrationController.upstreamCallback":
		return h.UpstreamCallback, true
	}
	return nil, false
}
