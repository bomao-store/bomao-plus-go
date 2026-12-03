package handler

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/integration"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// IntegrationCredentialList implements GET /api/integration/admin/credentials.
func (h *Handler) IntegrationCredentialList(c *gin.Context) {
	param := parseBaseParam(c)
	q := h.Svc.Store.DB.Table("sys_api_credential c").
		Select("c.*, m.email AS member_email, m.nick_name AS member_nick_name").
		Joins("LEFT JOIN sys_member m ON m.id = c.member_id").
		Where("c.deleted = 0 AND c.tenant_id = ?", integrationTenant(c))
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(m.email LIKE ? OR m.nick_name LIKE ? OR c.id = ?)",
			"%"+keyword+"%", "%"+keyword+"%", keyword)
	}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		q = q.Where("c.status = ?", status)
	}
	if active := strings.TrimSpace(c.Query("isActive")); active != "" {
		q = q.Where("c.is_active = ?", active)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ApiCredential, 0)
	page := q.Session(&gorm.Session{})
	page = web.ApplyOrder(page, web.OrdersFromParam(&param), web.OrderItem{Column: "c.id", Desc: true})
	page = web.Paginate(page, &param)
	if err := page.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// IntegrationCredentialGet implements GET /api/integration/admin/credentials/:id.
func (h *Handler) IntegrationCredentialGet(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	var credential model.ApiCredential
	err := h.Svc.Store.DB.Table("sys_api_credential c").
		Select("c.*, m.email AS member_email, m.nick_name AS member_nick_name").
		Joins("LEFT JOIN sys_member m ON m.id = c.member_id").
		Where("c.id = ? AND c.deleted = 0 AND c.tenant_id = ?", id, integrationTenant(c)).
		Take(&credential).Error
	if err != nil {
		web.WriteFail(c, "凭证不存在")
		return
	}
	web.WriteOK(c, credential)
}

// IntegrationCredentialApprove implements POST .../:id/approve.
func (h *Handler) IntegrationCredentialApprove(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	now := model.Now()
	result := h.Svc.Store.DB.Table("sys_api_credential").
		Where("id = ? AND deleted = 0 AND tenant_id = ? AND status = ?", id, integrationTenant(c), integration.CredentialStatusPending).
		Updates(map[string]any{
			"status": integration.CredentialStatusApproved, "is_active": 1,
			"approved_at": now, "reject_reason": "", "update_time": now,
		})
	if result.Error != nil {
		web.RespondError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		web.WriteFail(c, "当前状态不能审核通过")
		return
	}
	web.WriteOKMessage(c, "审核通过", nil)
}

// IntegrationCredentialReject implements POST .../:id/reject.
func (h *Handler) IntegrationCredentialReject(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	var param struct {
		Reason *string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&param)
	reason := strings.TrimSpace(model.StringValue(param.Reason))
	if reason == "" {
		web.WriteFail(c, "请填写拒绝原因")
		return
	}
	if len([]rune(reason)) > 500 {
		web.WriteFail(c, "拒绝原因不能超过 500 个字符")
		return
	}
	now := model.Now()
	result := h.Svc.Store.DB.Table("sys_api_credential").
		Where("id = ? AND deleted = 0 AND tenant_id = ? AND status = ?", id, integrationTenant(c), integration.CredentialStatusPending).
		Updates(map[string]any{
			"status": integration.CredentialStatusRejected, "is_active": 0,
			"reject_reason": reason, "update_time": now,
		})
	if result.Error != nil {
		web.RespondError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		web.WriteFail(c, "当前状态不能拒绝")
		return
	}
	web.WriteOKMessage(c, "已拒绝", nil)
}

// IntegrationCredentialStatus implements PUT .../:id/status.
func (h *Handler) IntegrationCredentialStatus(c *gin.Context) {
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
	value := 0
	if *param.IsActive {
		value = 1
	}
	result := h.Svc.Store.DB.Table("sys_api_credential").
		Where("id = ? AND deleted = 0 AND tenant_id = ? AND status = ?", id, integrationTenant(c), integration.CredentialStatusApproved).
		Updates(map[string]any{"is_active": value, "update_time": model.Now()})
	if result.Error != nil {
		web.RespondError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		web.WriteFail(c, "只有已通过的凭证可以启停")
		return
	}
	web.WriteOKMessage(c, "操作成功", nil)
}

// IntegrationCredentialDelete implements DELETE .../:id.
func (h *Handler) IntegrationCredentialDelete(c *gin.Context) {
	id, ok := integrationID(c)
	if !ok {
		return
	}
	// Hard delete instead of a soft delete: uk_api_credential_member would
	// otherwise permanently block the member from applying again.
	result := h.Svc.Store.DB.Exec("DELETE FROM sys_api_credential WHERE id = ? AND tenant_id = ?",
		id, integrationTenant(c))
	if result.Error != nil {
		web.RespondError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		web.WriteFail(c, "凭证不存在")
		return
	}
	web.WriteOKMessage(c, "删除成功", nil)
}

func (h *Handler) currentCredential(memberID int) (*model.ApiCredential, error) {
	var credential model.ApiCredential
	err := h.Svc.Store.DB.Where("member_id = ? AND deleted = 0", memberID).Take(&credential).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &credential, nil
}

// IntegrationMyCredential implements GET /api/integration/api-credential.
func (h *Handler) IntegrationMyCredential(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	credential, err := h.currentCredential(memberID)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	canApply := credential == nil || credential.Status == integration.CredentialStatusRejected
	web.WriteOK(c, gin.H{"opened": credential != nil, "canApply": canApply, "credential": credential})
}

// IntegrationApplyCredential implements POST /api/integration/api-credential/apply.
func (h *Handler) IntegrationApplyCredential(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	member, err := h.Svc.GetMemberByID(memberID)
	if err != nil || member == nil {
		web.WriteFail(c, "会员不存在")
		return
	}
	credential, err := h.currentCredential(memberID)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	now := model.Now()
	if credential == nil {
		apiKey, apiSecret := integration.NewCredentialKeys()
		encrypted, err := h.Integration.EncryptSecret(apiSecret)
		if err != nil {
			web.RespondError(c, err)
			return
		}
		tenantID := model.IntValue(member.TenantId)
		if tenantID == 0 {
			tenantID = h.defaultTenantID()
		}
		credential = &model.ApiCredential{
			MemberId:   memberID,
			ApiKey:     apiKey,
			ApiSecret:  encrypted,
			Status:     integration.CredentialStatusPending,
			IsActive:   web.Ptr(0),
			TenantId:   &tenantID,
			CreateTime: now,
			UpdateTime: now,
			Deleted:    web.Ptr(0),
		}
		if err := h.Svc.Store.DB.Table("sys_api_credential").Create(credential).Error; err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				web.WriteFail(c, "申请已提交，请等待审核")
				return
			}
			web.RespondError(c, err)
			return
		}
		web.WriteOKMessage(c, "申请已提交，请等待审核", gin.H{"credential": credential, "apiSecret": apiSecret})
		return
	}
	switch credential.Status {
	case integration.CredentialStatusRejected:
		apiKey, apiSecret := integration.NewCredentialKeys()
		encrypted, err := h.Integration.EncryptSecret(apiSecret)
		if err != nil {
			web.RespondError(c, err)
			return
		}
		if err := h.Svc.Store.DB.Table("sys_api_credential").Where("id = ?", credential.Id).
			Updates(map[string]any{
				"api_key": apiKey, "api_secret": encrypted,
				"status": integration.CredentialStatusPending, "is_active": 0,
				"reject_reason": "", "approved_at": nil, "update_time": now,
			}).Error; err != nil {
			web.RespondError(c, err)
			return
		}
		credential.ApiKey = apiKey
		credential.ApiSecret = encrypted
		credential.Status = integration.CredentialStatusPending
		credential.IsActive = web.Ptr(0)
		web.WriteOKMessage(c, "申请已重新提交，请等待审核", gin.H{"credential": credential, "apiSecret": apiSecret})
	case integration.CredentialStatusPending:
		web.WriteFail(c, "申请已提交，请等待审核")
	default:
		web.WriteFail(c, "API 凭证已开通")
	}
}

// IntegrationRegenerateCredential implements POST /api/integration/api-credential/regenerate.
func (h *Handler) IntegrationRegenerateCredential(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	credential, err := h.currentCredential(memberID)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if credential == nil {
		web.WriteFail(c, "请先申请 API 凭证")
		return
	}
	apiKey, apiSecret := integration.NewCredentialKeys()
	encrypted, err := h.Integration.EncryptSecret(apiSecret)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	now := model.Now()
	if err := h.Svc.Store.DB.Table("sys_api_credential").Where("id = ?", credential.Id).
		Updates(map[string]any{
			"api_key": apiKey, "api_secret": encrypted,
			"status": integration.CredentialStatusPending, "is_active": 0,
			"reject_reason": "", "approved_at": nil, "update_time": now,
		}).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	credential.ApiKey = apiKey
	credential.ApiSecret = encrypted
	credential.Status = integration.CredentialStatusPending
	credential.IsActive = web.Ptr(0)
	web.WriteOKMessage(c, "凭证已重置，等待重新审核", gin.H{"credential": credential, "apiSecret": apiSecret})
}

// IntegrationMyCredentialStatus implements PUT /api/integration/api-credential/status.
func (h *Handler) IntegrationMyCredentialStatus(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var param struct {
		IsActive *bool `json:"isActive"`
	}
	if err := c.ShouldBindJSON(&param); err != nil || param.IsActive == nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	credential, err := h.currentCredential(memberID)
	if err != nil || credential == nil {
		web.WriteFail(c, "请先申请 API 凭证")
		return
	}
	if credential.Status != integration.CredentialStatusApproved {
		web.WriteFail(c, "凭证尚未审核通过")
		return
	}
	value := 0
	if *param.IsActive {
		value = 1
	}
	if err := h.Svc.Store.DB.Table("sys_api_credential").Where("id = ?", credential.Id).
		Updates(map[string]any{"is_active": value, "update_time": model.Now()}).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "操作成功", nil)
}
