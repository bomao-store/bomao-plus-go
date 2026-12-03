package handler

import (
	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// CarouselListPublic returns the enabled home-page carousel slides for the
// current tenant, ordered by sort_number.
func (h *Handler) CarouselListPublic(c *gin.Context) {
	list := make([]model.Carousel, 0)
	err := h.Svc.Store.DB.
		Where("status = 1 AND tenant_id = ?", web.TenantOrDefault(c, h.Cfg.App.DefaultTenantID)).
		Order("sort_number ASC, id ASC").
		Find(&list).Error
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, list)
}
