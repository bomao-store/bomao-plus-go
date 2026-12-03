package handler

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/integration"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

func parseIntegrationTime(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	layouts := []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02"}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, raw, model.Location()); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, &time.ParseError{Layout: "2006-01-02 15:04:05", Value: raw}
}

// IntegrationReconciliationRun implements POST /api/integration/admin/reconciliation/run.
func (h *Handler) IntegrationReconciliationRun(c *gin.Context) {
	var param struct {
		ConnectionID   int    `json:"connectionId"`
		Type           string `json:"type"`
		TimeRangeStart string `json:"timeRangeStart"`
		TimeRangeEnd   string `json:"timeRangeEnd"`
	}
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	start, err := parseIntegrationTime(param.TimeRangeStart)
	if err != nil {
		web.WriteFail(c, "开始时间格式不正确")
		return
	}
	end, err := parseIntegrationTime(param.TimeRangeEnd)
	if err != nil {
		web.WriteFail(c, "结束时间格式不正确")
		return
	}
	job, err := h.Integration.CreateReconciliationJob(integration.ReconciliationRunInput{
		ConnectionID: param.ConnectionID,
		Type:         param.Type,
		Start:        start,
		End:          end,
		TenantID:     integrationTenant(c),
	})
	if err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	go h.Integration.RunReconciliationJob(job.Id)
	web.WriteOKMessage(c, "对账任务已创建", job)
}

// IntegrationReconciliationJobs implements GET /api/integration/admin/reconciliation/jobs.
func (h *Handler) IntegrationReconciliationJobs(c *gin.Context) {
	param := parseBaseParam(c)
	q := h.Svc.Store.DB.Table("sys_reconciliation_job j").
		Select("j.*, c.name AS connection_name").
		Joins("LEFT JOIN sys_site_connection c ON c.id = j.connection_id").
		Where("j.deleted = 0 AND j.tenant_id = ?", integrationTenant(c))
	if id := resellerIntQuery(c, "connectionId"); id > 0 {
		q = q.Where("j.connection_id = ?", id)
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		q = q.Where("j.status = ?", value)
	}
	if value := strings.TrimSpace(c.Query("type")); value != "" {
		q = q.Where("j.type = ?", value)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ReconciliationJob, 0)
	page := q.Session(&gorm.Session{})
	page = web.ApplyOrder(page, web.OrdersFromParam(&param), web.OrderItem{Column: "j.id", Desc: true})
	page = web.Paginate(page, &param)
	if err := page.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// IntegrationReconciliationJob implements GET /api/integration/admin/reconciliation/jobs/:id.
func (h *Handler) IntegrationReconciliationJob(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	var job model.ReconciliationJob
	err := h.Svc.Store.DB.Table("sys_reconciliation_job j").
		Select("j.*, c.name AS connection_name").
		Joins("LEFT JOIN sys_site_connection c ON c.id = j.connection_id").
		Where("j.id = ? AND j.deleted = 0 AND j.tenant_id = ?", id, integrationTenant(c)).
		Take(&job).Error
	if err != nil {
		web.WriteFail(c, "对账任务不存在")
		return
	}
	items, err := h.Integration.JobItems(id)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	job.Items = items
	web.WriteOK(c, job)
}

// IntegrationReconciliationResolve implements PUT /api/integration/admin/reconciliation/items/:id/resolve.
func (h *Handler) IntegrationReconciliationResolve(c *gin.Context) {
	adminID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	id, ok := integrationID(c)
	if !ok {
		return
	}
	var itemTenant int
	if err := h.Svc.Store.DB.Table("sys_reconciliation_item").
		Where("id = ? AND deleted = 0", id).Pluck("tenant_id", &itemTenant).Error; err != nil ||
		itemTenant != integrationTenant(c) {
		web.WriteFail(c, "差异项不存在")
		return
	}
	var param struct {
		Remark *string `json:"remark"`
	}
	_ = c.ShouldBindJSON(&param)
	if err := h.Integration.ResolveReconciliationItem(id, adminID, model.StringValue(param.Remark)); err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	web.WriteOKMessage(c, "处理成功", nil)
}
