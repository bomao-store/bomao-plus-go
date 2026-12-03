package handler

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// StatusUpdate implements the common /status endpoints. The body carries the
// primary key and the new status; the path may also carry the id.
func (h *Handler) StatusUpdate(table, paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		spec, err := h.Svc.EntitySpec(table)
		if err != nil {
			web.RespondError(c, err)
			return
		}
		body, err := c.GetRawData()
		if err != nil {
			web.WriteFail(c, "参数格式错误")
			return
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(body, &raw); err != nil {
			web.WriteFail(c, "参数格式错误")
			return
		}
		id := c.Param(paramName)
		if id == "" {
			for _, key := range []string{spec.PKJSON, "id"} {
				if value, ok := raw[key]; ok {
					id = string(value)
					id = trimJSONQuotes(id)
					break
				}
			}
		}
		statusRaw, ok := raw["status"]
		if id == "" || !ok {
			web.WriteFail(c, "参数不正确")
			return
		}
		status, err := strconv.Atoi(trimJSONQuotes(string(statusRaw)))
		if err != nil {
			web.WriteFail(c, "参数不正确")
			return
		}
		q := h.Svc.Store.DB.Table(spec.Table).Where(spec.PKColumn+" = ?", id)
		if spec.SoftDelete {
			q = q.Where("deleted = 0")
		}
		if spec.Tenant {
			q = q.Where("tenant_id = ?", web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID))
		}
		if err := q.Updates(map[string]any{
			"status": status, "update_time": time.Now().In(model.Location()),
		}).Error; err != nil {
			web.WriteFail(c, "修改失败")
			return
		}
		web.WriteOKMessage(c, "修改成功", nil)
	}
}

func trimJSONQuotes(value string) string {
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		return value[1 : len(value)-1]
	}
	return value
}
