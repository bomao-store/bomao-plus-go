package handler

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// CardSecretSave implements POST /api/product/card-secret, including the
// one-time (newline split) and reusable (single row) modes.
func (h *Handler) CardSecretSave(c *gin.Context) {
	value := &model.CardSecret{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if value.CardSecret == nil || strings.TrimSpace(*value.CardSecret) == "" {
		web.WriteFail(c, "卡密不能为空")
		return
	}
	if value.SoldCount == nil {
		web.WriteFail(c, "已售数量不能为空")
		return
	}
	if value.TotalCount == nil {
		web.WriteFail(c, "总数量不能为空")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	var product model.Product
	if err := h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", model.IntValue(value.ProductId), tenant).
		Take(&product).Error; err != nil {
		web.WriteFail(c, "商品不存在")
		return
	}
	sku, err := h.resolveProductSkuForOrder(product.ProductId, model.IntValue(value.SkuId), model.IntValue(value.CategoryId), false)
	if err != nil {
		web.WriteFail(c, "商品规格不存在")
		return
	}
	cardType := model.IntValue(sku.CardType)
	if cardType == 0 {
		lines := strings.Split(*value.CardSecret, "\n")
		var list []model.CardSecret
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			row := model.CardSecret{
				ProductId: value.ProductId, SkuId: web.Ptr(sku.SkuId),
				CardSecret: web.Ptr(strings.TrimSpace(line)),
				SoldCount:  web.Ptr(0), TotalCount: web.Ptr(1), Status: value.Status,
				SortOrder: value.SortOrder, IsDeleted: web.Ptr(0), TenantId: web.Ptr(tenant),
				CreateTime: model.Now(), UpdateTime: model.Now(),
			}
			list = append(list, row)
		}
		if err := h.Svc.Store.DB.Table("sys_card_secret").Create(&list).Error; err != nil {
			web.WriteFail(c, "添加失败")
			return
		}
		web.WriteOKMessage(c, "批量添加成功", nil)
		return
	}
	q := h.Svc.Store.DB.Table("sys_card_secret").Where("sku_id = ? AND tenant_id = ?", sku.SkuId, tenant)
	var count int64
	q.Count(&count)
	if count >= 1 {
		web.WriteFail(c, "该商品已经存在卡密【重复售卡只允许添加一个卡密】")
		return
	}
	value.SkuId = web.Ptr(sku.SkuId)
	value.CategoryId = nil
	value.IsDeleted = web.Ptr(0)
	value.TenantId = web.Ptr(tenant)
	value.CardSecretId = 0
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Table("sys_card_secret").Create(value).Error; err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOKMessage(c, "添加成功", nil)
}

// CardSecretPage implements GET /api/product/card-secret/page.
func (h *Handler) CardSecretPage(c *gin.Context) {
	h.cardSecretAdminPage(c, 0, false)
}

// CardSecretScreenPage implements GET /api/product/card-secret/screen-secret-page.
func (h *Handler) CardSecretScreenPage(c *gin.Context) {
	h.cardSecretAdminPage(c, 0, true)
}

// CardSecretRecyclePage implements GET /api/product/card-secret/pageRecycle.
func (h *Handler) CardSecretRecyclePage(c *gin.Context) {
	h.cardSecretAdminPage(c, 1, false)
}

// cardSecretAdminPage reproduces CardSecretMapper.selectPageRel/selectPageRels:
// the list joins the product and category names and keeps the product's card
// type, while the screen endpoint additionally accepts a newline separated
// card secret filter.
func (h *Handler) cardSecretAdminPage(c *gin.Context, isDeleted int, screen bool) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_card_secret a").
		Select(`a.*, p.name AS product_name, COALESCE(s.card_type, p.card_type) AS card_type,
			COALESCE(NULLIF(s.name, ''), p.name) AS category_name,
			s.name AS sku_name`).
		Joins("LEFT JOIN sys_product p ON a.product_id = p.product_id").
		Joins("LEFT JOIN sys_product_sku s ON a.sku_id = s.sku_id").
		Where("a.is_deleted = ? AND a.tenant_id = ?", isDeleted, tenant)
	if v, ok := parseIntQuery(c, "cardSecretId"); ok {
		base = base.Where("a.card_secret_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "productId"); ok {
		base = base.Where("a.product_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "skuId"); ok {
		base = base.Where("a.sku_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "categoryId"); ok {
		base = base.Where("(a.sku_id = ? OR a.category_id = ?)", v, v)
	}
	if v := strings.TrimSpace(c.Query("cardSecret")); v != "" {
		base = base.Where("a.card_secret LIKE ?", "%"+v+"%")
	}
	if screen {
		if v := strings.TrimSpace(c.Query("cardSecrets")); v != "" {
			lines := strings.Split(v, "\n")
			ors := make([]string, 0, len(lines))
			args := make([]any, 0, len(lines))
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				ors = append(ors, "a.card_secret LIKE ?")
				args = append(args, "%"+line+"%")
			}
			if len(ors) > 0 {
				base = base.Where("("+strings.Join(ors, " OR ")+")", args...)
			}
		}
	}
	if v, ok := parseIntQuery(c, "totalCount"); ok {
		base = base.Where("a.total_count = ?", v)
	}
	if v, ok := parseIntQuery(c, "soldCount"); ok {
		base = base.Where("a.sold_count = ?", v)
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		base = base.Where("a.status = ?", v)
	}
	if v, ok := parseIntQuery(c, "sortOrder"); ok {
		base = base.Where("a.sort_order = ?", v)
	}
	if param.CreateTimeStart != nil && strings.TrimSpace(*param.CreateTimeStart) != "" {
		base = base.Where("a.create_time >= ?", strings.TrimSpace(*param.CreateTimeStart))
	}
	if param.CreateTimeEnd != nil && strings.TrimSpace(*param.CreateTimeEnd) != "" {
		base = base.Where("a.create_time <= ?", strings.TrimSpace(*param.CreateTimeEnd))
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	orders := web.QualifyOrders(web.OrdersFromParam(&param), "a")
	q := web.ApplyOrder(base.Session(&gorm.Session{}), orders, web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &param)
	list := make([]model.CardSecret, 0)
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// CardSecretDeleteAll implements DELETE /api/product/card-secret/clena-all-card-secret.
func (h *Handler) CardSecretDeleteAll(c *gin.Context) {
	if err := h.Svc.Store.DB.Table("sys_card_secret").
		Where("is_deleted = 1 AND tenant_id = ?", web.TenantOrDefault(c, 2)).Delete(nil).Error; err != nil {
		web.WriteFail(c, "清理失败")
		return
	}
	web.WriteOKMessage(c, "清理成功", nil)
}

// CardSecretThrow implements DELETE /api/product/card-secret/throwCard/{id}.
func (h *Handler) CardSecretThrow(c *gin.Context) {
	if err := h.Svc.Store.DB.Table("sys_card_secret").Where("card_secret_id = ?", c.Param("id")).
		Updates(map[string]any{"is_deleted": 1, "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, "丢入回收站失败")
		return
	}
	web.WriteOKMessage(c, "丢入回收站成功", nil)
}

// CardSecretRecover implements DELETE /api/product/card-secret/recoverCard/{id}.
func (h *Handler) CardSecretRecover(c *gin.Context) {
	if err := h.Svc.Store.DB.Table("sys_card_secret").Where("card_secret_id = ?", c.Param("id")).
		Updates(map[string]any{"is_deleted": 0, "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, "恢复卡密失败")
		return
	}
	web.WriteOKMessage(c, "恢复卡密成功", nil)
}

func (h *Handler) cardSecretBatchFlag(c *gin.Context, flag int, okMsg, failMsg string) {
	var ids []int
	if err := c.ShouldBindJSON(&ids); err != nil || len(ids) == 0 {
		web.WriteFail(c, failMsg)
		return
	}
	if err := h.Svc.Store.DB.Table("sys_card_secret").Where("card_secret_id IN ?", ids).
		Updates(map[string]any{"is_deleted": flag, "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, failMsg)
		return
	}
	web.WriteOKMessage(c, okMsg, nil)
}

// CardSecretThrowBatch implements DELETE /api/product/card-secret/throwCardBatch.
func (h *Handler) CardSecretThrowBatch(c *gin.Context) {
	h.cardSecretBatchFlag(c, 1, "丢入回收站成功", "丢入回收站失败")
}

// CardSecretRecoverBatch implements DELETE /api/product/card-secret/recoverCardBatch.
func (h *Handler) CardSecretRecoverBatch(c *gin.Context) {
	h.cardSecretBatchFlag(c, 0, "恢复卡密成功", "恢复卡密失败")
}

// CardSecretExport implements GET /api/product/card-secret/export.
func (h *Handler) CardSecretExport(c *gin.Context) {
	q := h.Svc.Store.DB.Table("sys_card_secret").
		Where("tenant_id = ? AND is_deleted = 0", web.TenantOrDefault(c, 2))
	if v, ok := parseIntQuery(c, "productId"); ok {
		q = q.Where("product_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "skuId"); ok {
		q = q.Where("sku_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "categoryId"); ok {
		q = q.Where("(sku_id = ? OR category_id = ?)", v, v)
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		q = q.Where("status = ?", v)
	}
	if v, ok := parseIntQuery(c, "isDeleted"); ok {
		q = q.Where("is_deleted = ?", v)
	}
	var values []string
	if err := q.Pluck("card_secret", &values).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	c.Data(200, "text/plain; charset=utf-8", []byte(strings.Join(values, "\n")+"\n"))
}

// ProductBatchCopy implements DELETE /api/product/product/batchCopyProduct.
func (h *Handler) ProductBatchCopy(c *gin.Context) {
	var ids []int
	if err := c.ShouldBindJSON(&ids); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		for _, id := range ids {
			var product model.Product
			if err := tx.Table("sys_product").Where("product_id = ?", id).Take(&product).Error; err != nil {
				continue
			}
			oldID := product.ProductId
			product.ProductId = 0
			product.Name = web.Ptr("（复制）" + model.StringValue(product.Name))
			product.UniqueLink = web.Ptr(web.RandomHex(8))
			product.CreateTime = model.Now()
			product.UpdateTime = model.Now()
			if err := tx.Table("sys_product").Create(&product).Error; err != nil {
				return err
			}
			if err := copyProductSkus(tx, oldID, product.ProductId); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "复制成功", nil)
}
