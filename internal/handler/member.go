package handler

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/idgen"
	"bomaos-admin-api-go/internal/mailer"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/security"
	"bomaos-admin-api-go/internal/web"
)

const (
	memberCodeTTL          = 10 * time.Minute
	memberCodeSendInterval = 60 * time.Second
	memberLoginMaxFailures = 5
	memberLoginFailureTTL  = 30 * time.Minute
)

type MemberLoginParam struct {
	Email    *string `json:"email"`
	Code     *string `json:"code"`
	TenantId *int    `json:"tenantId"`
}

type MemberLoginResult struct {
	AccessToken  string        `json:"access_token"`
	AuthorizeURL *string       `json:"authorizeUrl"`
	Member       *model.Member `json:"member"`
}

type EmailCodeParam struct {
	SendType *string `json:"sendType"`
	Email    *string `json:"email"`
}

type RechargeField struct {
	Id           *int             `json:"id"`
	RechargeType *int             `json:"rechargeType"`
	Money        *decimal.Decimal `json:"money"`
}

type RebateField struct {
	Id               *int `json:"id"`
	RebatePercentage *int `json:"rebatePercentage"`
}

type MemberInviteDTO struct {
	Id                *int             `json:"id"`
	Email             *string          `json:"email"`
	TotalOrders       *int             `json:"totalOrders"`
	TotalRebateAmount *decimal.Decimal `json:"totalRebateAmount"`
	CreateTime        *model.Timestamp `json:"createTime"`
}

// MemberLogin implements POST /api/member/member/login.
func (h *Handler) MemberLogin(c *gin.Context) {
	var param MemberLoginParam
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	email := strings.TrimSpace(model.StringValue(param.Email))
	tenantID := h.Cfg.App.DefaultTenantID
	if param.TenantId != nil {
		tenantID = *param.TenantId
	}
	if !web.IsValidEmail(email) {
		web.WriteFail(c, "您输入的邮箱格式不正确！")
		return
	}
	if h.Svc.Redis == nil {
		web.WriteFail(c, "登录服务暂不可用，请稍后再试")
		return
	}
	ctx := context.Background()
	key := email + web.LoginCode
	failureKey := email + ":login:fail"
	if raw, ok := h.Svc.Redis.GetCode(ctx, failureKey); ok {
		attempts, _ := strconv.Atoi(strings.TrimSpace(raw))
		if attempts >= memberLoginMaxFailures {
			h.Svc.Redis.Delete(ctx, key)
			web.WriteFail(c, "验证码错误次数过多，请重新获取验证码！")
			return
		}
	}
	code, ok := h.Svc.Redis.GetCode(ctx, key)
	if !ok {
		web.WriteFail(c, "验证码已过期！")
		return
	}
	if strings.TrimSpace(model.StringValue(param.Code)) != code {
		attempts, _ := h.Svc.Redis.IncrementCounter(ctx, failureKey, memberLoginFailureTTL)
		if attempts >= memberLoginMaxFailures {
			h.Svc.Redis.Delete(ctx, key)
			web.WriteFail(c, "验证码错误次数过多，请重新获取验证码！")
			return
		}
		web.WriteFail(c, "验证码错误！")
		return
	}
	member, err := h.Svc.GetMemberByEmail(email, &tenantID)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	h.Svc.Redis.Delete(ctx, key, failureKey)
	sid := strings.TrimSpace(c.GetHeader("sid"))
	if member == nil {
		setting, err := h.storeSetting()
		if err != nil || setting == nil || setting.RebateCount == nil {
			web.RespondError(c, errors.New("返利配置未正确加载"))
			return
		}
		newMember := &model.Member{
			State:         web.Ptr(0),
			Email:         web.Ptr(email),
			RebateCount:   setting.RebateCount,
			Balance:       web.Ptr(decimal.Zero),
			RebateAmount:  web.Ptr(decimal.Zero),
			FreezeBalance: web.Ptr(decimal.Zero),
			Sex:           web.Ptr(0),
			CreateTime:    model.Now(),
			UpdateTime:    model.Now(),
			EmailVerified: web.Ptr(1),
			Deleted:       web.Ptr(0),
			TenantId:      web.Ptr(tenantID),
		}
		newMember.Sid = web.Ptr(randomSID())
		newMember.NickName = web.Ptr(web.RandomName())
		if setting.RebateRatio != nil {
			newMember.RebatePercentage = setting.RebateRatio
		}
		var parentID *int
		if sid != "" {
			parentID = h.inviterID(sid, tenantID)
		}
		if err := h.saveMember(newMember, parentID, tenantID); err != nil {
			if be, ok := web.AsBusiness(err); ok {
				web.Write(c, web.Result{Code: be.Code, Message: be.Message})
				return
			}
			web.WriteFail(c, "登录失败！详细请联系客服。")
			return
		}
		token, err := security.BuildToken(security.Subject{Username: email, TenantID: &tenantID},
			h.Cfg.App.OrderTokenExpire, h.Cfg.App.OrderTokenKey)
		if err != nil {
			web.RespondError(c, err)
			return
		}
		web.WriteOKMessage(c, "登录成功", MemberLoginResult{AccessToken: token, Member: newMember})
		return
	}
	if member.State != nil && *member.State == 1 {
		web.Write(c, web.Result{Code: 403, Message: "您已被封禁，请联系客服处理！"})
		return
	}
	if sid != "" {
		h.attachInviteRelation(sid, member, tenantID)
	}
	token, err := security.BuildToken(security.Subject{Username: email, TenantID: &tenantID},
		h.Cfg.App.OrderTokenExpire, h.Cfg.App.OrderTokenKey)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "登录成功", MemberLoginResult{AccessToken: token, Member: member})
}

// inviterID resolves an invitation sid within the current tenant. Invalid,
// deleted, banned or cross-tenant inviters are ignored.
func (h *Handler) inviterID(sid string, tenantID int) *int {
	sid = strings.TrimSpace(sid)
	if sid == "" {
		return nil
	}
	var superior model.Member
	err := h.Svc.Store.DB.Where("sid = ? AND state = 0 AND deleted = 0 AND tenant_id = ?", sid, tenantID).
		Take(&superior).Error
	if err != nil {
		return nil
	}
	return &superior.Id
}

// attachInviteRelation binds an existing member to an inviter only when the
// member has no parent yet. It is intentionally non-blocking for login.
func (h *Handler) attachInviteRelation(sid string, member *model.Member, tenantID int) {
	if member == nil {
		return
	}
	parentID := h.inviterID(sid, tenantID)
	if parentID == nil || *parentID == member.Id {
		return
	}
	var count int64
	if err := h.Svc.Store.DB.Table("sys_member_relation").Where("child_id = ?", member.Id).
		Count(&count).Error; err != nil || count > 0 {
		return
	}
	relation := &model.MemberRelation{
		ParentId: parentID, ChildId: web.Ptr(member.Id), TenantId: web.Ptr(tenantID),
		CreateTime: modelNowLocal(), UpdateTime: modelNowLocal(),
	}
	if err := h.Svc.Store.DB.Table("sys_member_relation").Create(relation).Error; err != nil {
		slog.Warn("attach invite relation failed", "memberId", member.Id, "sid", sid, "error", err)
	}
}

func (h *Handler) saveMember(member *model.Member, parentID *int, tenantID int) error {
	return h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Table("sys_member").Where("email = ? AND tenant_id = ?", model.StringValue(member.Email), tenantID).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return web.NewBusiness("邮箱已存在")
		}
		if err := tx.Table("sys_member").Create(member).Error; err != nil {
			return err
		}
		if parentID == nil || *parentID == member.Id {
			return nil
		}
		relation := &model.MemberRelation{
			ParentId: parentID, ChildId: web.Ptr(member.Id), TenantId: web.Ptr(tenantID),
			CreateTime: modelNowLocal(), UpdateTime: modelNowLocal(),
		}
		return tx.Table("sys_member_relation").Create(relation).Error
	})
}

// MemberSendEmailCode implements POST /api/member/member/sendEmailVerificationCode.
func (h *Handler) MemberSendEmailCode(c *gin.Context) {
	var param EmailCodeParam
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	email := strings.TrimSpace(model.StringValue(param.Email))
	if model.StringValue(param.SendType) != "login" {
		web.WriteFail(c, "发送类型错误！")
		return
	}
	tenant := h.Cfg.App.DefaultTenantID
	if tenant <= 0 {
		tenant = 2
	}
	member, err := h.Svc.GetMemberByEmail(email, &tenant)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if member != nil && member.State != nil && *member.State == 1 {
		web.Write(c, web.Result{Code: 403, Message: "您已被封禁，请联系客服处理！"})
		return
	}
	if h.Svc.Redis == nil {
		web.WriteFail(c, "邮箱验证码发送失败")
		return
	}
	ctx := context.Background()
	if ok, err := h.Svc.Redis.SetIfAbsent(ctx, email+":login:send", "1", memberCodeSendInterval); err == nil && !ok {
		web.WriteFail(c, "验证码发送过于频繁，请稍后再试")
		return
	}
	h.Svc.Redis.Delete(ctx, email+":login:fail")
	code := web.RandomDigits(6)
	if err := h.Svc.Redis.SetCode(ctx, email+web.LoginCode, code, memberCodeTTL); err != nil {
		web.WriteFail(c, "邮箱验证码发送失败")
		return
	}
	setting, _ := h.storeSetting()
	websiteName := ""
	websiteDomain := ""
	if setting != nil {
		websiteName = model.StringValue(setting.WebsiteName)
		websiteDomain = model.StringValue(setting.WebsiteDomain)
	}
	html := mailer.LoginCodeHTML(websiteName, websiteDomain, code)
	if err := h.sendMail(h.mailConfig(setting), []string{email}, "【"+websiteName+"】登录验证码", html); err != nil {
		h.Svc.Redis.Delete(ctx, email+":login:send")
		web.WriteFail(c, "邮箱验证码发送失败")
		return
	}
	web.WriteOKMessage(c, "邮箱验证码发送成功", nil)
}

// MemberInfo implements GET /api/member/member/auth/member.
func (h *Handler) MemberInfo(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	member, err := h.Svc.GetMemberByIDWithStats(memberID, web.TenantOrDefault(c, web.DefaultTenantID))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, member)
}

// MemberUpdateInfo implements POST /api/member/member/updateMemberInfo.
func (h *Handler) MemberUpdateInfo(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var value model.Member
	if _, err := web.BindJSON(c, &value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	updates := map[string]any{"update_time": time.Now().In(model.Location())}
	if value.NickName != nil {
		updates["nick_name"] = *value.NickName
	}
	if value.Avatar != nil {
		updates["avatar"] = *value.Avatar
	}
	if value.Sex != nil {
		updates["sex"] = *value.Sex
	}
	if value.Introduction != nil {
		updates["introduction"] = *value.Introduction
	}
	if err := h.Svc.Store.DB.Table("sys_member").Where("id = ? AND deleted = 0", memberID).
		Updates(updates).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// MemberUpdate implements PUT /api/member/member with the agent branch.
func (h *Handler) MemberUpdate(c *gin.Context) {
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	value := &model.Member{}
	raw, err := web.BindJSON(c, value)
	if err != nil || value.Id == 0 {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if value.IsAgent != nil && *value.IsAgent == 1 {
		var current model.Member
		if err := h.Svc.Store.DB.Where("id = ? AND deleted = 0 AND tenant_id = ?", value.Id, tenant).Take(&current).Error; err != nil {
			web.WriteFail(c, "修改失败")
			return
		}
		var pkg model.AgentPackage
		if value.AgentPackageId == nil ||
			h.Svc.Store.DB.Where("agent_id = ? AND deleted = 0 AND tenant_id = ?", *value.AgentPackageId, tenant).Take(&pkg).Error != nil {
			web.WriteFail(c, "修改失败")
			return
		}
		base := time.Now().In(model.Location())
		if current.IsAgent != nil && *current.IsAgent == 1 && current.AgentExpireDate != nil {
			base = current.AgentExpireDate.Time
		}
		days := model.IntValue(pkg.BillingCycleDays)
		expire := base.Add(time.Duration(days) * 24 * time.Hour)
		updates := map[string]any{
			"is_agent": *value.IsAgent, "agent_package_id": *value.AgentPackageId,
			"agent_expire_date": expire, "update_time": time.Now().In(model.Location()),
		}
		if err := h.Svc.Store.DB.Table("sys_member").Where("id = ? AND deleted = 0 AND tenant_id = ?", value.Id, tenant).
			Updates(updates).Error; err != nil {
			web.WriteFail(c, "修改失败")
			return
		}
		if current.IsAgent != nil && *current.IsAgent == 1 {
			web.WriteOKMessage(c, "会员升级成功", nil)
		} else {
			web.WriteOKMessage(c, "会员开通成功", nil)
		}
		return
	}
	if value.IsAgent != nil && *value.IsAgent == 0 {
		if err := h.Svc.Store.DB.Table("sys_member").Where("id = ? AND deleted = 0 AND tenant_id = ?", value.Id, tenant).
			Updates(map[string]any{
				"is_agent": 2, "agent_package_id": nil, "agent_expire_date": nil,
				"update_time": time.Now().In(model.Location()),
			}).Error; err != nil {
			web.WriteFail(c, "修改失败")
			return
		}
		web.WriteOKMessage(c, "会员取消成功", nil)
		return
	}
	updates, err := web.UpdateMap(value, raw)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	delete(updates, "id")
	delete(updates, "tenant_id")
	delete(updates, "deleted")
	if value, ok := updates["rebate_percentage"]; ok {
		pct, valid := value.(int)
		if !valid || pct < 0 || pct > 100 {
			web.WriteFail(c, "返利比例必须在0-100之间")
			return
		}
	}
	for _, key := range []string{"balance", "rebate_amount", "freeze_balance"} {
		if value, ok := updates[key]; ok {
			amount, valid := value.(decimal.Decimal)
			if !valid || amount.IsNegative() {
				web.WriteFail(c, "金额不能为负数")
				return
			}
		}
	}
	updates["update_time"] = time.Now().In(model.Location())
	if err := h.Svc.Store.DB.Table("sys_member").Where("id = ? AND deleted = 0 AND tenant_id = ?", value.Id, tenant).
		Updates(updates).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// MemberState implements PUT /api/member/member/state.
func (h *Handler) MemberState(c *gin.Context) {
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	var value model.Member
	if err := c.ShouldBindJSON(&value); err != nil || value.Id == 0 || value.State == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	if *value.State != 0 && *value.State != 1 {
		web.WriteFail(c, "参数不正确")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_member").Where("id = ? AND deleted = 0 AND tenant_id = ?", value.Id, tenant).
		Updates(map[string]any{"state": *value.State, "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// MemberUpdateRechargeBalance implements PUT /api/member/member/updateRechargeBalance.
func (h *Handler) MemberUpdateRechargeBalance(c *gin.Context) {
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	var field RechargeField
	if err := c.ShouldBindJSON(&field); err != nil || field.Id == nil || field.RechargeType == nil || field.Money == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	if !field.Money.IsPositive() || (*field.RechargeType != 0 && *field.RechargeType != 1) {
		web.WriteFail(c, "参数不正确")
		return
	}
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var member model.Member
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted = 0 AND tenant_id = ?", *field.Id, tenant).Take(&member).Error; err != nil {
			return err
		}
		balance := model.DecimalValue(member.Balance)
		if *field.RechargeType == 0 {
			balance = balance.Add(*field.Money)
		} else {
			if balance.LessThan(*field.Money) {
				return web.NewBusiness("余额不足，无法扣除")
			}
			balance = balance.Sub(*field.Money)
		}
		if err := tx.Table("sys_member").Where("id = ? AND deleted = 0 AND tenant_id = ?", *field.Id, tenant).
			Updates(map[string]any{"balance": balance, "update_time": time.Now().In(model.Location())}).Error; err != nil {
			return err
		}
		name := "系统赠送余额"
		if *field.RechargeType == 1 {
			name = "系统扣除余额"
		}
		record := &model.RechargeRecord{
			RechargeId: idgen.NextID(), MemberId: field.Id, Name: web.Ptr(name),
			CreateTime: model.Now(), UpdateTime: model.Now(), SerialNumber: web.Ptr(fmt.Sprint(time.Now().UnixMilli())),
			PaymentType: web.Ptr("balance"), TotalAmount: field.Money, Status: web.Ptr(1),
			TenantId: member.TenantId,
		}
		return tx.Table("sys_recharge_record").Create(record).Error
	})
	if err != nil {
		if be, ok := web.AsBusiness(err); ok {
			web.Write(c, web.Result{Code: be.Code, Message: be.Message})
			return
		}
		web.WriteFail(c, "充值失败")
		return
	}
	if *field.RechargeType == 0 {
		web.WriteOKMessage(c, "充值成功", nil)
	} else {
		web.WriteOKMessage(c, "扣除成功", nil)
	}
}

// MemberUpdateRebateMoney implements PUT /api/member/member/updateRebateMoney.
func (h *Handler) MemberUpdateRebateMoney(c *gin.Context) {
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	var field RechargeField
	if err := c.ShouldBindJSON(&field); err != nil || field.Id == nil || field.RechargeType == nil || field.Money == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	if !field.Money.IsPositive() || (*field.RechargeType != 0 && *field.RechargeType != 1) {
		web.WriteFail(c, "参数不正确")
		return
	}
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var member model.Member
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted = 0 AND tenant_id = ?", *field.Id, tenant).Take(&member).Error; err != nil {
			return err
		}
		rebate := model.DecimalValue(member.RebateAmount)
		if *field.RechargeType == 0 {
			rebate = rebate.Add(*field.Money)
		} else {
			if rebate.LessThan(*field.Money) {
				return web.NewBusiness("返利积分不足，无法扣除")
			}
			rebate = rebate.Sub(*field.Money)
		}
		return tx.Table("sys_member").Where("id = ? AND deleted = 0 AND tenant_id = ?", *field.Id, tenant).
			Updates(map[string]any{"rebate_amount": rebate, "update_time": time.Now().In(model.Location())}).Error
	})
	if err != nil {
		if be, ok := web.AsBusiness(err); ok {
			web.Write(c, web.Result{Code: be.Code, Message: be.Message})
			return
		}
		web.WriteFail(c, "操作失败")
		return
	}
	if *field.RechargeType == 0 {
		web.WriteOKMessage(c, "添加成功", nil)
	} else {
		web.WriteOKMessage(c, "扣除成功", nil)
	}
}

// MemberUpdateRebatePercentage implements PUT /api/member/member/updateRebatePercentage.
func (h *Handler) MemberUpdateRebatePercentage(c *gin.Context) {
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	var field RebateField
	if err := c.ShouldBindJSON(&field); err != nil || field.Id == nil || field.RebatePercentage == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	if *field.RebatePercentage < 0 || *field.RebatePercentage > 100 {
		web.WriteFail(c, "返利比例必须在0-100之间")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_member").Where("id = ? AND deleted = 0 AND tenant_id = ?", *field.Id, tenant).
		Updates(map[string]any{
			"rebate_percentage": *field.RebatePercentage, "update_time": time.Now().In(model.Location()),
		}).Error; err != nil {
		web.WriteFail(c, "更新失败")
		return
	}
	web.WriteOKMessage(c, "更新返现比例成功", nil)
}

// MemberInvitePage implements GET /api/member/member/invite-page.
func (h *Handler) MemberInvitePage(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	h.invitePage(c, memberID, true)
}

// MemberPageInvite implements GET /api/member/member/page-invite (admin).
func (h *Handler) MemberPageInvite(c *gin.Context) {
	if _, err := web.RequireUserID(c); err != nil {
		web.RespondError(c, err)
		return
	}
	id, ok := parseQueryInt(c, "id")
	if !ok || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	h.invitePage(c, id, false)
}

func (h *Handler) invitePage(c *gin.Context, parentID int, maskEmail bool) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_member_relation smr").
		Select(`sm_child.id AS id, sm_child.email AS email,
			IFNULL(so_stats.total_orders, 0) AS total_orders,
			IFNULL(srr_stats.total_rebate_amount, 0) AS total_rebate_amount,
			smr.create_time AS create_time`).
		Joins("JOIN sys_member sm_child ON smr.child_id = sm_child.id AND sm_child.deleted = 0 AND sm_child.tenant_id = smr.tenant_id").
		Joins(`LEFT JOIN (SELECT so.member_id, COUNT(DISTINCT so.order_id) AS total_orders FROM sys_orders so
			INNER JOIN sys_rebate_record srr ON so.order_id = srr.order_id AND srr.status = 1
			WHERE so.tenant_id = ?
			GROUP BY so.member_id) so_stats ON sm_child.id = so_stats.member_id`, tenant).
		Joins(`LEFT JOIN (SELECT lower_member_id, SUM(brokerage) AS total_rebate_amount
			FROM sys_rebate_record WHERE status = 1 AND tenant_id = ? GROUP BY lower_member_id) srr_stats
			ON sm_child.id = srr_stats.lower_member_id`, tenant).
		Where("smr.parent_id = ? AND smr.tenant_id = ?", parentID, tenant)
	if !maskEmail {
		// The admin page query selects the relation id, not the member id.
		base = base.Select(`smr.id AS id, sm_child.email AS email,
			IFNULL(so_stats.total_orders, 0) AS total_orders,
			IFNULL(srr_stats.total_rebate_amount, 0) AS total_rebate_amount,
			smr.create_time AS create_time`)
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]MemberInviteDTO, 0)
	q := base.Session(&gorm.Session{})
	orders := web.OrdersFromParam(&param)
	for i := range orders {
		switch orders[i].Column {
		case "create_time":
			orders[i].Column = "smr.create_time"
		case "email":
			orders[i].Column = "sm_child.email"
		}
	}
	q = web.ApplyOrder(q, orders, web.OrderItem{Column: "smr.create_time", Desc: true})
	q = web.Paginate(q, &param)
	if err := q.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if maskEmail {
		for i := range list {
			if list[i].Email != nil {
				masked := maskEmailValue(*list[i].Email)
				list[i].Email = &masked
			}
		}
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

func maskEmailValue(email string) string {
	if !strings.Contains(email, "@") {
		return email
	}
	parts := strings.SplitN(email, "@", 2)
	if len(parts[0]) > 1 {
		parts[0] = parts[0][:1] + "***"
	}
	return parts[0] + "@" + parts[1]
}

func (h *Handler) storeSetting() (*model.StoreSetting, error) {
	var setting model.StoreSetting
	err := h.Svc.Store.DB.Table("sys_store_setting").Where("id = 1").Take(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

func (h *Handler) mailConfig(setting *model.StoreSetting) config.MailConfig {
	cfg := h.Cfg.Mail
	if setting != nil && strings.TrimSpace(model.StringValue(setting.MailHost)) != "" {
		cfg.Host = model.StringValue(setting.MailHost)
		cfg.Username = model.StringValue(setting.MailUsername)
		cfg.Password = model.StringValue(setting.MailPassword)
		if setting.MailPort != nil {
			cfg.Port = *setting.MailPort
		}
	}
	return cfg
}

func (h *Handler) sendMail(cfg config.MailConfig, to []string, subject, html string) error {
	m := *h.Mailer
	m.Config = cfg
	return m.SendHTML(to, subject, html)
}

func parseQueryInt(c *gin.Context, name string) (int, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return 0, false
	}
	value := 0
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		value = value*10 + int(ch-'0')
	}
	return value, true
}

func randomSID() string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprint(time.Now().UnixNano())
	}
	out := make([]byte, 8)
	for i := 0; i < 8; i++ {
		out[i] = chars[int(buf[i*4])%len(chars)]
	}
	return string(out)
}

func modelNowLocal() *model.LocalDateTime {
	return &model.LocalDateTime{Time: time.Now().In(model.Location())}
}
