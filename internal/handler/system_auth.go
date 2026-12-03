package handler

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/security"
	"bomaos-admin-api-go/internal/web"
)

type LoginParam struct {
	Username *string `json:"username"`
	Password *string `json:"password"`
	TenantId *int    `json:"tenantId"`
}

type LoginResult struct {
	AccessToken string      `json:"access_token"`
	User        *model.User `json:"user"`
}

type UpdatePasswordParam struct {
	OldPassword *string `json:"oldPassword"`
	Password    *string `json:"password"`
}

type CaptchaResult struct {
	Base64 *string `json:"base64"`
	Text   *string `json:"text"`
}

// LoginAdmin implements POST /api/login.
func (h *Handler) LoginAdmin(c *gin.Context) {
	var param LoginParam
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	username := model.StringValue(param.Username)
	meta := web.Metadata(c)
	user, err := h.Svc.GetUserByUsername(username, param.TenantId)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if user == nil {
		h.Svc.SaveLoginRecordAsync(username, model.LoginTypeFailure, "账号不存在", param.TenantId, meta)
		web.WriteFail(c, "账号不存在")
		return
	}
	if user.Status == nil || *user.Status != 0 {
		h.Svc.SaveLoginRecordAsync(username, model.LoginTypeFailure, "账号被冻结", param.TenantId, meta)
		web.WriteFail(c, "账号被冻结")
		return
	}
	if !security.ComparePassword(model.StringValue(user.Password), model.StringValue(param.Password)) {
		h.Svc.SaveLoginRecordAsync(username, model.LoginTypeFailure, "密码错误", param.TenantId, meta)
		web.WriteFail(c, "密码错误")
		return
	}
	h.Svc.SaveLoginRecordAsync(username, model.LoginTypeSuccess, "", param.TenantId, meta)
	token, err := security.BuildToken(security.Subject{Username: username, TenantID: param.TenantId},
		h.Cfg.App.TokenExpireTime, h.Cfg.App.TokenKey)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "登录成功", LoginResult{AccessToken: token, User: user})
}

// AuthUser implements GET /api/auth/user.
func (h *Handler) AuthUser(c *gin.Context) {
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	user, err := h.Svc.GetUserByID(userID)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, user)
}

// AuthMenu implements GET /api/auth/menu.
func (h *Handler) AuthMenu(c *gin.Context) {
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	menus, err := h.Svc.MenuTreeForUser(userID)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, menus)
}

// UpdateAuthUser implements PUT /api/auth/user.
func (h *Handler) UpdateAuthUser(c *gin.Context) {
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	value := &model.User{}
	raw, err := web.BindJSON(c, value)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	updates, err := web.UpdateMap(value, raw)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	for _, key := range []string{"username", "password", "email_verified", "organization_id", "status", "user_id"} {
		delete(updates, key)
	}
	if len(updates) > 0 {
		updates["update_time"] = time.Now().In(model.Location())
		if err := h.Svc.Store.DB.Table("sys_user").Where("user_id = ? AND deleted = 0", userID).
			Updates(updates).Error; err != nil {
			web.RespondError(c, err)
			return
		}
	}
	user, err := h.Svc.GetUserByID(userID)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, user)
}

// UpdatePassword implements PUT /api/auth/password.
func (h *Handler) UpdatePassword(c *gin.Context) {
	var param UpdatePasswordParam
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if strings.TrimSpace(model.StringValue(param.OldPassword)) == "" ||
		strings.TrimSpace(model.StringValue(param.Password)) == "" {
		web.WriteFail(c, "参数不能为空")
		return
	}
	userID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var user model.User
	if err := h.Svc.Store.DB.Where("user_id = ? AND deleted = 0", userID).Take(&user).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if !security.ComparePassword(model.StringValue(user.Password), model.StringValue(param.OldPassword)) {
		web.WriteFail(c, "原密码输入不正确")
		return
	}
	encoded, err := security.EncodePassword(model.StringValue(param.Password))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if err := h.Svc.Store.DB.Table("sys_user").Where("user_id = ? AND deleted = 0", userID).
		Updates(map[string]any{"password": encoded, "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// CaptchaAdmin implements GET /api/captcha. The text is returned to the client
// and, as in Java, is not stored or validated by login.
func (h *Handler) CaptchaAdmin(c *gin.Context) {
	text := security.RandomCaptchaText(5)
	data, err := security.DrawCaptcha(text)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, CaptchaResult{Base64: &data, Text: &text})
}

// MemberCaptcha implements GET /api/system/main/captcha.
func (h *Handler) MemberCaptcha(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	data, answer, err := security.DrawArithmetic()
	if err != nil {
		web.RespondError(c, err)
		return
	}
	key := "voucher_" + web.VoucherCode + "_" + strconv.Itoa(memberID)
	if h.Svc.Redis != nil {
		_ = h.Svc.Redis.SetCode(context.Background(), key, strconv.Itoa(answer), 30*time.Minute)
	}
	web.WriteOK(c, CaptchaResult{Base64: &data, Text: nil})
}
