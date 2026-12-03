package handler

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// UpdateBoolField updates a single 0/1 column such as is_mobile/is_desktop.
// The request body carries the primary key and the new field value.
func (h *Handler) UpdateBoolField(table, pkColumn, pkJSON, column string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var raw map[string]json.RawMessage
		if err := c.ShouldBindJSON(&raw); err != nil {
			web.WriteFail(c, "参数不正确")
			return
		}
		id := trimJSONQuotes(string(raw[pkJSON]))
		field := trimJSONQuotes(string(raw[toCamel(column)]))
		if id == "" || field == "" {
			web.WriteFail(c, "参数不正确")
			return
		}
		value, err := strconv.Atoi(field)
		if err != nil || (value != 0 && value != 1) {
			web.WriteFail(c, "参数不正确")
			return
		}
		if err := h.Svc.Store.DB.Table(table).Where(pkColumn+" = ?", id).
			Updates(map[string]any{column: value, "update_time": time.Now().In(model.Location())}).Error; err != nil {
			web.WriteFail(c, "修改失败")
			return
		}
		web.WriteOKMessage(c, "修改成功", nil)
	}
}

func toCamel(snake string) string {
	out := ""
	upper := false
	for _, ch := range snake {
		if ch == '_' {
			upper = true
			continue
		}
		if upper && ch >= 'a' && ch <= 'z' {
			ch -= 'a' - 'A'
		}
		upper = false
		out += string(ch)
	}
	return out
}
