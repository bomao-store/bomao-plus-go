// Package handler contains Gin handlers. Most Java controllers were thin
// MyBatis-Plus CRUD wrappers, so the generic handlers below cover those routes
// while domain-specific handlers implement the non-CRUD behaviour.
package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/integration"
	"bomaos-admin-api-go/internal/mailer"
	"bomaos-admin-api-go/internal/service"
	"bomaos-admin-api-go/internal/web"
)

type Handler struct {
	Svc         *service.Service
	Cfg         *config.Config
	Mailer      *mailer.Mailer
	Integration *integration.Service
}

func New(svc *service.Service, cfg *config.Config) *Handler {
	h := &Handler{Svc: svc, Cfg: cfg, Mailer: mailer.New(cfg.Mail)}
	if svc != nil && svc.Store != nil {
		h.Integration = integration.New(cfg, svc.Store.DB)
	} else {
		h.Integration = integration.New(cfg, nil)
	}
	return h
}

func parseBaseParam(c *gin.Context) web.BaseParam {
	p := web.BaseParam{}
	if v, ok := c.GetQuery("page"); ok {
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			p.Page = &n
		}
	}
	if v, ok := c.GetQuery("limit"); ok {
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			p.Limit = &n
		}
	}
	if v, ok := c.GetQuery("sort"); ok {
		p.Sort = &v
	}
	if v, ok := c.GetQuery("order"); ok {
		p.Order = &v
	}
	if v, ok := c.GetQuery("createTimeStart"); ok {
		p.CreateTimeStart = &v
	}
	if v, ok := c.GetQuery("createTimeEnd"); ok {
		p.CreateTimeEnd = &v
	}
	return p
}

func (h *Handler) Page(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, err := h.Svc.EntityPage(c, table, parseBaseParam(c))
		if err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOK(c, result)
	}
}

func (h *Handler) List(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, err := h.Svc.EntityList(c, table, parseBaseParam(c))
		if err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOK(c, result)
	}
}

func (h *Handler) Get(table, paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, err := h.Svc.EntityGet(c, table, c.Param(paramName))
		if err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOK(c, result)
	}
}

func (h *Handler) Add(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, err := h.Svc.EntityAdd(c, table); err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOKMessage(c, "添加成功", nil)
	}
}

func (h *Handler) Update(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, err := h.Svc.EntityUpdate(c, table); err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOKMessage(c, "修改成功", nil)
	}
}

func (h *Handler) Remove(table, paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := h.Svc.EntityRemove(c, table, c.Param(paramName)); err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOKMessage(c, "删除成功", nil)
	}
}

func (h *Handler) BatchAdd(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, err := h.Svc.EntityBatchAdd(c, table); err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOKMessage(c, "添加成功", nil)
	}
}

func (h *Handler) BatchUpdate(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := h.Svc.EntityBatchUpdate(c, table); err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOKMessage(c, "修改成功", nil)
	}
}

func (h *Handler) BatchRemove(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := h.Svc.EntityBatchRemove(c, table); err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOKMessage(c, "删除成功", nil)
	}
}

func parseIntQuery(c *gin.Context, name string) (int, bool) {
	value, ok := parseQueryInt(c, name)
	return value, ok
}
