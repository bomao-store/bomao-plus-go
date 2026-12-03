package handler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

func (h *Handler) procurementQuery(c *gin.Context) *gorm.DB {
	q := h.Svc.Store.DB.Table("sys_procurement_order p").
		Select(`p.*, conn.name AS connection_name, o.status AS local_order_status,
			m.email AS buyer_email, m.nick_name AS buyer_nick_name,
			prod.name AS product_name, COALESCE(NULLIF(o.sku_name, ''), sku.name) AS category_name,
			o.total_amount AS local_total_amount`).
		Joins("LEFT JOIN sys_site_connection conn ON conn.id = p.connection_id").
		Joins("LEFT JOIN sys_orders o ON o.order_id = p.local_order_id").
		Joins("LEFT JOIN sys_member m ON m.id = o.member_id").
		Joins("LEFT JOIN sys_product prod ON prod.product_id = o.product_id").
		Joins("LEFT JOIN sys_product_sku sku ON sku.sku_id = o.sku_id").
		Where("p.deleted = 0 AND p.tenant_id = ?", integrationTenant(c))
	if id := resellerIntQuery(c, "connectionId"); id > 0 {
		q = q.Where("p.connection_id = ?", id)
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		q = q.Where("p.status = ?", value)
	}
	if value := strings.TrimSpace(c.Query("localOrderNo")); value != "" {
		q = q.Where("p.local_order_no LIKE ?", "%"+value+"%")
	}
	if value := strings.TrimSpace(c.Query("upstreamOrderNo")); value != "" {
		q = q.Where("p.upstream_order_no LIKE ?", "%"+value+"%")
	}
	if value := strings.TrimSpace(c.Query("createTimeStart")); value != "" {
		q = q.Where("p.create_time >= ?", value)
	}
	if value := strings.TrimSpace(c.Query("createTimeEnd")); value != "" {
		q = q.Where("p.create_time <= ?", value)
	}
	return q
}

// IntegrationProcurementList implements GET /api/integration/admin/procurements.
func (h *Handler) IntegrationProcurementList(c *gin.Context) {
	param := parseBaseParam(c)
	q := h.procurementQuery(c)
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ProcurementOrder, 0)
	page := q.Session(&gorm.Session{})
	page = web.ApplyOrder(page, web.OrdersFromParam(&param), web.OrderItem{Column: "p.id", Desc: true})
	page = web.Paginate(page, &param)
	if err := page.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	for i := range list {
		list[i].UpstreamPayloadLineCount = web.Ptr(lineCount(model.StringValue(list[i].UpstreamPayload)))
		list[i].UpstreamPayload = nil
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// IntegrationProcurementStats implements GET /api/integration/admin/procurements/stats.
func (h *Handler) IntegrationProcurementStats(c *gin.Context) {
	q := h.procurementQuery(c)
	var rows []struct {
		Status         string        `gorm:"column:status"`
		Count          int64         `gorm:"column:count"`
		UpstreamAmount model.Decimal `gorm:"column:upstream_amount"`
		LocalAmount    model.Decimal `gorm:"column:local_amount"`
	}
	if err := q.Session(&gorm.Session{}).
		Select("p.status AS status, COUNT(*) AS count, COALESCE(SUM(p.upstream_amount),0) AS upstream_amount, COALESCE(SUM(p.local_sell_amount),0) AS local_amount").
		Group("p.status").Scan(&rows).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	byStatus := map[string]int64{}
	var total int64
	var upstreamTotal, localTotal model.Decimal
	for _, row := range rows {
		byStatus[row.Status] = row.Count
		total += row.Count
		upstreamTotal = upstreamTotal.Add(row.UpstreamAmount)
		localTotal = localTotal.Add(row.LocalAmount)
	}
	web.WriteOK(c, gin.H{
		"byStatus": byStatus, "total": total,
		"upstreamTotal": upstreamTotal.Round(2), "localTotal": localTotal.Round(2),
	})
}

// IntegrationProcurementGet implements GET /api/integration/admin/procurements/:id.
func (h *Handler) IntegrationProcurementGet(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	var proc model.ProcurementOrder
	err := h.procurementQuery(c).Where("p.id = ?", id).Take(&proc).Error
	if err != nil {
		web.WriteFail(c, "采购单不存在")
		return
	}
	proc.UpstreamPayloadLineCount = web.Ptr(lineCount(model.StringValue(proc.UpstreamPayload)))
	web.WriteOK(c, proc)
}

// IntegrationProcurementPayload implements GET .../payload.
func (h *Handler) IntegrationProcurementPayload(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	var proc model.ProcurementOrder
	if err := h.Svc.Store.DB.Where("id = ? AND deleted = 0 AND tenant_id = ?", id, integrationTenant(c)).
		Take(&proc).Error; err != nil {
		web.WriteFail(c, "采购单不存在")
		return
	}
	payload := model.StringValue(proc.UpstreamPayload)
	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="procurement-%d.txt"`, id))
	c.String(200, payload)
}

func (h *Handler) integrationProcurementTenant(id int) (int, error) {
	var tenant int
	err := h.Svc.Store.DB.Table("sys_procurement_order").
		Where("id = ? AND deleted = 0", id).Pluck("tenant_id", &tenant).Error
	return tenant, err
}

// IntegrationProcurementRetry implements POST .../retry.
func (h *Handler) IntegrationProcurementRetry(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	tenant, tenantErr := h.integrationProcurementTenant(id)
	if tenantErr != nil || tenant != integrationTenant(c) {
		web.WriteFail(c, "采购单不存在")
		return
	}
	if err := h.Integration.RetryProcurement(id); err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	web.WriteOKMessage(c, "已重新提交采购", nil)
}

// IntegrationProcurementCancel implements POST .../cancel.
func (h *Handler) IntegrationProcurementCancel(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	tenant, tenantErr := h.integrationProcurementTenant(id)
	if tenantErr != nil || tenant != integrationTenant(c) {
		web.WriteFail(c, "采购单不存在")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	if err := h.Integration.CancelProcurement(ctx, id); err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	web.WriteOKMessage(c, "采购单已取消", nil)
}

func lineCount(value string) int {
	if value == "" {
		return 0
	}
	return len(strings.Split(value, "\n"))
}
