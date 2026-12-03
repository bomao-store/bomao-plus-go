package handler

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/indexnow"
	"bomaos-admin-api-go/internal/web"
)

// IndexNowAdminSettings implements GET /api/indexnow/admin/settings.
func (h *Handler) IndexNowAdminSettings(c *gin.Context) {
	view, err := h.Svc.IndexNow.Settings(c.Request.Context())
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, view)
}

// IndexNowAdminSaveSettings implements PUT /api/indexnow/admin/settings.
func (h *Handler) IndexNowAdminSaveSettings(c *gin.Context) {
	var input indexnow.SaveSettingsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	setting, err := h.Svc.IndexNow.SaveSettings(c.Request.Context(), input)
	if err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	web.WriteOKMessage(c, "保存成功", setting)
}

// IndexNowAdminRun implements POST /api/indexnow/admin/run.
func (h *Handler) IndexNowAdminRun(c *gin.Context) {
	// Do not tie the batch to the HTTP request: the client disconnecting should
	// not cancel a run that is already being set up.
	run, err := h.Svc.IndexNow.StartRun(context.Background(), indexnow.TriggerManual)
	if err != nil {
		switch {
		case errors.Is(err, indexnow.ErrDisabled):
			web.WriteFail(c, "IndexNow 功能未开启，请先开启并保存")
		case errors.Is(err, indexnow.ErrRunning):
			web.WriteFail(c, "已有提交任务在执行，请稍后查看结果")
		default:
			web.RespondError(c, err)
		}
		return
	}
	web.WriteOKMessage(c, "提交任务已开始", run)
}

// IndexNowAdminRuns implements GET /api/indexnow/admin/runs.
func (h *Handler) IndexNowAdminRuns(c *gin.Context) {
	param := parseBaseParam(c)
	list, total, err := h.Svc.IndexNow.ListRuns(
		c.Request.Context(), int(param.PageNumber()), int(param.PageSize()))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// IndexNowAdminLogs implements GET /api/indexnow/admin/logs.
func (h *Handler) IndexNowAdminLogs(c *gin.Context) {
	param := parseBaseParam(c)
	var runID int64
	if raw := strings.TrimSpace(c.Query("runId")); raw != "" {
		runID, _ = strconv.ParseInt(raw, 10, 64)
	}
	var success *int
	if raw := strings.TrimSpace(c.Query("success")); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil && (value == 0 || value == 1) {
			success = &value
		}
	}
	list, total, err := h.Svc.IndexNow.ListLogs(
		c.Request.Context(), runID, c.Query("domain"), success,
		int(param.PageNumber()), int(param.PageSize()))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// IndexNowAdminResellerToggle implements PUT /api/indexnow/admin/resellers/:id/enabled.
func (h *Handler) IndexNowAdminResellerToggle(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	var input struct {
		Enabled *int `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.Enabled == nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if *input.Enabled != 0 && *input.Enabled != 1 {
		web.WriteFail(c, "enabled 只能是 0 或 1")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	if err := h.Svc.IndexNow.SetResellerEnabled(c.Request.Context(), id, tenant, *input.Enabled); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			web.WriteFail(c, "分销商不存在")
			return
		}
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "设置已更新", nil)
}
