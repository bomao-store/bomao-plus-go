package handler

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/integration"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// IntegrationMappingList implements GET /api/integration/admin/mappings.
func (h *Handler) IntegrationMappingList(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := integrationTenant(c)
	q := h.Svc.Store.DB.Table("sys_product_mapping m").
		Select(`m.*, p.name AS local_product_name, p.price AS local_product_price,
			p.status AS local_product_status,
			p.classify_id AS local_classify_id, c.name AS local_classify_name,
			conn.name AS connection_name,
			(SELECT COUNT(*) FROM sys_sku_mapping sm WHERE sm.product_mapping_id = m.id AND sm.deleted = 0) AS sku_count`).
		Joins("LEFT JOIN sys_product p ON p.product_id = m.local_product_id").
		Joins("LEFT JOIN sys_classify c ON c.classify_id = p.classify_id").
		Joins("LEFT JOIN sys_site_connection conn ON conn.id = m.connection_id").
		Where("m.deleted = 0 AND m.tenant_id = ?", tenant)
	if id := resellerIntQuery(c, "connectionId"); id > 0 {
		q = q.Where("m.connection_id = ?", id)
	}
	if value := strings.TrimSpace(c.Query("upstreamStatus")); value != "" {
		q = q.Where("m.upstream_status = ?", value)
	}
	if value := strings.TrimSpace(c.Query("isActive")); value != "" {
		q = q.Where("m.is_active = ?", value)
	}
	if value := strings.TrimSpace(c.Query("productStatus")); value != "" {
		q = q.Where("p.status = ?", value)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(p.name LIKE ? OR m.upstream_product_id = ? OR m.local_product_id = ?)",
			"%"+keyword+"%", keyword, keyword)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ProductMapping, 0)
	page := q.Session(&gorm.Session{})
	page = web.ApplyOrder(page, web.OrdersFromParam(&param), web.OrderItem{Column: "m.id", Desc: true})
	page = web.Paginate(page, &param)
	if err := page.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// IntegrationMappingGet implements GET /api/integration/admin/mappings/:id.
func (h *Handler) IntegrationMappingGet(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	mapping, err := h.Integration.MappingDetail(id)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if mapping == nil || model.IntValue(mapping.TenantId) != integrationTenant(c) {
		web.WriteFail(c, "映射不存在")
		return
	}
	web.WriteOK(c, mapping)
}

type integrationImportInput struct {
	ConnectionID       int    `json:"connectionId"`
	UpstreamProductID  int    `json:"upstreamProductId"`
	LocalClassifyID    int    `json:"localClassifyId"`
	UniqueLink         string `json:"uniqueLink"`
	AutoCreateClassify bool   `json:"autoCreateClassify"`
}

// IntegrationMappingImport implements POST /api/integration/admin/mappings/import.
func (h *Handler) IntegrationMappingImport(c *gin.Context) {
	var input integrationImportInput
	if err := c.ShouldBindJSON(&input); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()
	mapping, err := h.Integration.ImportProduct(ctx, integrationTenant(c), input.ConnectionID,
		input.UpstreamProductID, input.LocalClassifyID, input.UniqueLink, input.AutoCreateClassify)
	if err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	web.WriteOKMessage(c, "导入成功", mapping)
}

type integrationBatchImportInput struct {
	ConnectionID       int   `json:"connectionId"`
	UpstreamProductIDs []int `json:"upstreamProductIds"`
	LocalClassifyID    int   `json:"localClassifyId"`
	AutoCreateClassify bool  `json:"autoCreateClassify"`
}

// IntegrationMappingBatchImport implements POST /api/integration/admin/mappings/batch-import.
func (h *Handler) IntegrationMappingBatchImport(c *gin.Context) {
	var input integrationBatchImportInput
	if err := c.ShouldBindJSON(&input); err != nil || len(input.UpstreamProductIDs) == 0 {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if len(input.UpstreamProductIDs) > 50 {
		web.WriteFail(c, "单次最多导入 50 个商品")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Minute)
	defer cancel()
	success, failures := 0, make([]gin.H, 0)
	for _, upstreamID := range input.UpstreamProductIDs {
		_, err := h.Integration.ImportProduct(ctx, integrationTenant(c), input.ConnectionID,
			upstreamID, input.LocalClassifyID, "", input.AutoCreateClassify)
		if err != nil {
			failures = append(failures, gin.H{"upstreamProductId": upstreamID, "error": err.Error()})
			continue
		}
		success++
	}
	web.WriteOKMessage(c, "批量导入完成", gin.H{"success": success, "failed": failures})
}

type integrationBatchImportCategoryInput struct {
	ConnectionID       int  `json:"connectionId"`
	UpstreamCategoryID int  `json:"upstreamCategoryId"`
	LocalClassifyID    int  `json:"localClassifyId"`
	AutoCreateClassify bool `json:"autoCreateClassify"`
}

// IntegrationMappingBatchImportByCategory implements POST .../batch-import-by-category.
func (h *Handler) IntegrationMappingBatchImportByCategory(c *gin.Context) {
	var input integrationBatchImportCategoryInput
	if err := c.ShouldBindJSON(&input); err != nil || input.ConnectionID <= 0 {
		web.WriteFail(c, "参数格式错误")
		return
	}
	conn, exists := h.integrationConnectionForAdmin(c, input.ConnectionID)
	if !exists {
		return
	}
	client, err := h.Integration.OpenClient(conn)
	if err != nil {
		web.WriteFail(c, "连接密钥解密失败")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Minute)
	defer cancel()
	products := make([]integration.UpstreamProduct, 0)
	for page := 1; page <= 50 && len(products) < 500; page++ {
		result, err := client.ListProducts(ctx, page, 200, nil, false)
		if err != nil {
			web.WriteFail(c, "获取上游商品失败："+err.Error())
			return
		}
		for _, product := range result.Items {
			if input.UpstreamCategoryID > 0 && product.CategoryID != input.UpstreamCategoryID {
				continue
			}
			products = append(products, product)
			if len(products) >= 500 {
				break
			}
		}
		pageSize := result.PageSize
		if pageSize <= 0 {
			pageSize = 200
		}
		if len(result.Items) < pageSize || (result.Total > 0 && page*pageSize >= result.Total) {
			break
		}
	}
	success, skipped, failures := 0, 0, make([]gin.H, 0)
	for _, product := range products {
		if !product.IsActive {
			skipped++
			continue
		}
		if _, err := h.Integration.ImportProduct(ctx, integrationTenant(c), input.ConnectionID,
			product.ID, input.LocalClassifyID, "", input.AutoCreateClassify); err != nil {
			failures = append(failures, gin.H{"upstreamProductId": product.ID, "error": err.Error()})
			continue
		}
		success++
	}
	web.WriteOKMessage(c, "分类导入完成", gin.H{
		"success": success, "skipped": skipped, "failed": failures,
	})
}

func (h *Handler) integrationMappingTenant(id int) (int, error) {
	var tenant int
	err := h.Svc.Store.DB.Table("sys_product_mapping").
		Where("id = ? AND deleted = 0", id).Pluck("tenant_id", &tenant).Error
	return tenant, err
}

// IntegrationMappingSync implements POST /api/integration/admin/mappings/:id/sync.
func (h *Handler) IntegrationMappingSync(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	tenant, tenantErr := h.integrationMappingTenant(id)
	if tenantErr != nil || tenant != integrationTenant(c) {
		web.WriteFail(c, "映射不存在")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 45*time.Second)
	defer cancel()
	if err := h.Integration.SyncMapping(ctx, id); err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	mapping, _ := h.Integration.MappingDetail(id)
	web.WriteOKMessage(c, "同步成功", mapping)
}

type integrationIDsInput struct {
	IDs      []int `json:"ids"`
	IsActive *bool `json:"isActive"`
}

// IntegrationMappingBatchSync implements POST /api/integration/admin/mappings/batch-sync.
func (h *Handler) IntegrationMappingBatchSync(c *gin.Context) {
	var input integrationIDsInput
	if err := c.ShouldBindJSON(&input); err != nil || len(input.IDs) == 0 {
		web.WriteFail(c, "参数格式错误")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Minute)
	defer cancel()
	success := 0
	failures := make([]gin.H, 0)
	for _, id := range input.IDs {
		tenant, tenantErr := h.integrationMappingTenant(id)
		if tenantErr != nil || tenant != integrationTenant(c) {
			failures = append(failures, gin.H{"id": id, "error": "映射不存在"})
			continue
		}
		if err := h.Integration.SyncMapping(ctx, id); err != nil {
			failures = append(failures, gin.H{"id": id, "error": err.Error()})
			continue
		}
		success++
	}
	web.WriteOKMessage(c, "批量同步完成", gin.H{"success": success, "failed": failures})
}

// IntegrationMappingStatus implements PUT /api/integration/admin/mappings/:id/status.
func (h *Handler) IntegrationMappingStatus(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	var param struct {
		IsActive *bool `json:"isActive"`
	}
	if err := c.ShouldBindJSON(&param); err != nil || param.IsActive == nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if err := h.setMappingActive(id, integrationTenant(c), *param.IsActive); err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "操作成功", nil)
}

// IntegrationMappingBatchStatus implements POST /api/integration/admin/mappings/batch-status.
func (h *Handler) IntegrationMappingBatchStatus(c *gin.Context) {
	var input integrationIDsInput
	if err := c.ShouldBindJSON(&input); err != nil || len(input.IDs) == 0 || input.IsActive == nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	failures := make([]gin.H, 0)
	for _, id := range input.IDs {
		if err := h.setMappingActive(id, integrationTenant(c), *input.IsActive); err != nil {
			failures = append(failures, gin.H{"id": id, "error": err.Error()})
		}
	}
	web.WriteOKMessage(c, "操作完成", gin.H{"failed": failures})
}

func (h *Handler) setMappingActive(id, tenant int, active bool) error {
	var mapping model.ProductMapping
	if err := h.Svc.Store.DB.Where("id = ? AND deleted = 0 AND tenant_id = ?", id, tenant).
		Take(&mapping).Error; err != nil {
		return errors.New("映射不存在")
	}
	now := model.Now()
	if !active {
		if err := h.Svc.Store.DB.Table("sys_product_mapping").Where("id = ?", id).
			Updates(map[string]any{"is_active": 0, "update_time": now}).Error; err != nil {
			return err
		}
		return h.Svc.Store.DB.Table("sys_product").Where("product_id = ?", mapping.LocalProductId).
			Updates(map[string]any{"status": 0, "update_time": now}).Error
	}
	if model.StringValue(mapping.UpstreamStatus) != "active" {
		return errors.New("上游商品已下架或删除，请先同步")
	}
	var skuCount int64
	if err := h.Svc.Store.DB.Table("sys_sku_mapping").
		Where("product_mapping_id = ? AND deleted = 0", id).Count(&skuCount).Error; err != nil {
		return err
	}
	if skuCount == 0 {
		return errors.New("映射规格缺失，请先同步")
	}
	if err := h.Svc.Store.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("sys_product_mapping").Where("id = ?", id).
			Updates(map[string]any{"is_active": 1, "update_time": now}).Error; err != nil {
			return err
		}
		return tx.Table("sys_product").Where("product_id = ?", mapping.LocalProductId).
			Updates(map[string]any{"status": 1, "update_time": now}).Error
	}); err != nil {
		return err
	}
	return nil
}

// IntegrationMappingDelete implements DELETE /api/integration/admin/mappings/:id.
func (h *Handler) IntegrationMappingDelete(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	if err := h.deleteMapping(id, integrationTenant(c)); err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "删除成功", nil)
}

// IntegrationMappingBatchDelete implements POST /api/integration/admin/mappings/batch-delete.
func (h *Handler) IntegrationMappingBatchDelete(c *gin.Context) {
	var input integrationIDsInput
	if err := c.ShouldBindJSON(&input); err != nil || len(input.IDs) == 0 {
		web.WriteFail(c, "参数格式错误")
		return
	}
	failures := make([]gin.H, 0)
	for _, id := range input.IDs {
		if err := h.deleteMapping(id, integrationTenant(c)); err != nil {
			failures = append(failures, gin.H{"id": id, "error": err.Error()})
		}
	}
	web.WriteOKMessage(c, "批量删除完成", gin.H{"failed": failures})
}

func (h *Handler) deleteMapping(id, tenant int) error {
	var mapping model.ProductMapping
	if err := h.Svc.Store.DB.Where("id = ? AND deleted = 0 AND tenant_id = ?", id, tenant).
		Take(&mapping).Error; err != nil {
		return errors.New("映射不存在")
	}
	var activeProcurement int64
	if err := h.Svc.Store.DB.Table("sys_procurement_order p").
		Joins("JOIN sys_orders o ON o.order_id = p.local_order_id").
		Where("o.product_id = ? AND p.deleted = 0 AND p.status IN ?", mapping.LocalProductId,
			[]string{integration.ProcurementStatusPending, integration.ProcurementStatusSubmitting,
				integration.ProcurementStatusAccepted, integration.ProcurementStatusRefundPending}).
		Count(&activeProcurement).Error; err != nil {
		return err
	}
	if activeProcurement > 0 {
		return errors.New("该商品还有进行中的采购单，暂不能删除映射")
	}
	now := model.Now()
	return h.Svc.Store.DB.Transaction(func(tx *gorm.DB) error {
		// Hard delete both mapping rows so the unique keys on
		// (connection_id, upstream_product_id) are released for re-import.
		if err := tx.Exec("DELETE FROM sys_sku_mapping WHERE product_mapping_id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM sys_product_mapping WHERE id = ?", id).Error; err != nil {
			return err
		}
		return tx.Table("sys_product").Where("product_id = ?", mapping.LocalProductId).
			Updates(map[string]any{"status": 0, "update_time": now}).Error
	})
}
