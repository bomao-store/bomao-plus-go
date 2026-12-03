package router

import (
	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/handler"
)

// indexnowSpecs contains the batch IndexNow admin routes. They are Go-owned
// extensions and intentionally excluded from the Java parity table.
var indexnowSpecs = []RouteSpec{
	{Method: "GET", Path: "/api/indexnow/admin/settings", OriginalPath: "/api/indexnow/admin/settings", Authority: "settings:indexnow:list", Access: AccessAuth, Controller: "IndexNowController", JavaMethod: "settings", HandlerKey: "IndexNowController.settings", Module: "IndexNow 收录", Description: "查询 IndexNow 收录设置"},
	{Method: "PUT", Path: "/api/indexnow/admin/settings", OriginalPath: "/api/indexnow/admin/settings", Authority: "settings:indexnow:update", Access: AccessAuth, Controller: "IndexNowController", JavaMethod: "saveSettings", HandlerKey: "IndexNowController.saveSettings", Module: "IndexNow 收录", Description: "修改 IndexNow 收录设置", OpLog: true, ParamLog: true},
	{Method: "POST", Path: "/api/indexnow/admin/run", OriginalPath: "/api/indexnow/admin/run", Authority: "settings:indexnow:update", Access: AccessAuth, Controller: "IndexNowController", JavaMethod: "run", HandlerKey: "IndexNowController.run", Module: "IndexNow 收录", Description: "立即批量提交收录", OpLog: true, ParamLog: true},
	{Method: "GET", Path: "/api/indexnow/admin/runs", OriginalPath: "/api/indexnow/admin/runs", Authority: "settings:indexnow:list", Access: AccessAuth, Controller: "IndexNowController", JavaMethod: "runs", HandlerKey: "IndexNowController.runs", Module: "IndexNow 收录", Description: "查询收录运行记录"},
	{Method: "GET", Path: "/api/indexnow/admin/logs", OriginalPath: "/api/indexnow/admin/logs", Authority: "settings:indexnow:list", Access: AccessAuth, Controller: "IndexNowController", JavaMethod: "logs", HandlerKey: "IndexNowController.logs", Module: "IndexNow 收录", Description: "查询收录提交明细"},
	{Method: "PUT", Path: "/api/indexnow/admin/resellers/:id/enabled", OriginalPath: "/api/indexnow/admin/resellers/{id}/enabled", Authority: "reseller:profile:update", Access: AccessAuth, Controller: "IndexNowController", JavaMethod: "resellerToggle", HandlerKey: "IndexNowController.resellerToggle", Module: "IndexNow 收录", Description: "修改分销商 IndexNow 开关", OpLog: true, ParamLog: true},
}

// resolveIndexNowHandler maps IndexNow route keys to handlers.
func resolveIndexNowHandler(h *handler.Handler, key string) (gin.HandlerFunc, bool) {
	switch key {
	case "IndexNowController.settings":
		return h.IndexNowAdminSettings, true
	case "IndexNowController.saveSettings":
		return h.IndexNowAdminSaveSettings, true
	case "IndexNowController.run":
		return h.IndexNowAdminRun, true
	case "IndexNowController.runs":
		return h.IndexNowAdminRuns, true
	case "IndexNowController.logs":
		return h.IndexNowAdminLogs, true
	case "IndexNowController.resellerToggle":
		return h.IndexNowAdminResellerToggle, true
	}
	return nil, false
}
