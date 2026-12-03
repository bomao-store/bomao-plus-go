package handler

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

type resellerSetupStatus struct {
	Profile    bool `json:"profile"`
	Domain     bool `json:"domain"`
	Site       bool `json:"site"`
	Products   bool `json:"products"`
	FirstOrder bool `json:"firstOrder"`
}

type resellerFinanceSummary struct {
	AvailableAmount       decimal.Decimal `json:"availableAmount"`
	LockedAmount          decimal.Decimal `json:"lockedAmount"`
	NegativeAmount        decimal.Decimal `json:"negativeAmount"`
	TotalProfit           decimal.Decimal `json:"totalProfit"`
	TotalWithdrawn        decimal.Decimal `json:"totalWithdrawn"`
	PendingWithdrawCount  int64           `json:"pendingWithdrawCount"`
	PendingWithdrawAmount decimal.Decimal `json:"pendingWithdrawAmount"`
	WithdrawEnabled       bool            `json:"withdrawEnabled"`
}

type resellerOrderStats struct {
	Total  int64           `json:"total"`
	Paid   int64           `json:"paid"`
	Profit decimal.Decimal `json:"profit"`
}

type resellerProfileSnapshot struct {
	Enabled    bool                      `json:"enabled"`
	Opened     bool                      `json:"opened"`
	CanApply   bool                      `json:"canApply"`
	Profile    *model.ResellerProfile    `json:"profile,omitempty"`
	Domains    []model.ResellerDomain    `json:"domains"`
	SiteConfig *model.ResellerSiteConfig `json:"siteConfig,omitempty"`
	Finance    *resellerFinanceSummary   `json:"finance,omitempty"`
	Setup      resellerSetupStatus       `json:"setup"`
}

func (h *Handler) resellerFinanceFor(profile *model.ResellerProfile) (*resellerFinanceSummary, error) {
	summary := &resellerFinanceSummary{}
	if profile == nil {
		return summary, nil
	}
	var account model.ResellerBalanceAccount
	accountStatus := ""
	err := h.Svc.Store.DB.Where("reseller_id = ? AND deleted = 0", profile.Id).Take(&account).Error
	if err == nil {
		accountStatus = model.StringValue(account.Status)
		summary.AvailableAmount = model.DecimalValue(account.AvailableAmount).Round(2)
		summary.LockedAmount = model.DecimalValue(account.LockedAmount).Round(2)
		summary.NegativeAmount = model.DecimalValue(account.NegativeAmount).Round(2)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	var totals struct {
		Profit    decimal.Decimal `gorm:"column:profit"`
		Withdrawn decimal.Decimal `gorm:"column:withdrawn"`
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_ledger_entry").
		Select(`COALESCE(SUM(CASE WHEN type IN (?, ?) THEN amount ELSE 0 END), 0) AS profit,
			COALESCE(SUM(CASE WHEN status = ? THEN amount ELSE 0 END), 0) AS withdrawn`,
			resellerLedgerOrderProfit, resellerLedgerRefundDeduct, resellerLedgerWithdrawn).
		Where("reseller_id = ? AND deleted = 0", profile.Id).Scan(&totals).Error; err != nil {
		return nil, err
	}
	summary.TotalProfit = totals.Profit.Round(2)
	summary.TotalWithdrawn = totals.Withdrawn.Round(2)
	var pending struct {
		Count  int64           `gorm:"column:count"`
		Amount decimal.Decimal `gorm:"column:amount"`
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_withdraw_request").
		Select("COUNT(*) AS count, COALESCE(SUM(amount),0) AS amount").
		Where("reseller_id = ? AND status = ? AND deleted = 0", profile.Id, resellerWithdrawPending).
		Scan(&pending).Error; err != nil {
		return nil, err
	}
	summary.PendingWithdrawCount = pending.Count
	summary.PendingWithdrawAmount = pending.Amount.Round(2)
	summary.WithdrawEnabled = model.StringValue(profile.Status) == resellerProfileActive &&
		resellerSettlementAvailable(profile) && summary.AvailableAmount.GreaterThan(decimal.Zero) &&
		accountStatus != resellerBalanceNegative && accountStatus != resellerBalanceFrozenReview &&
		accountStatus != resellerBalanceDisabled
	return summary, nil
}

func (h *Handler) resellerSnapshotForMember(c *gin.Context, member *model.Member) (*resellerProfileSnapshot, error) {
	resp := &resellerProfileSnapshot{
		Enabled:  h.Cfg != nil && h.Cfg.Reseller.Enabled,
		Domains:  []model.ResellerDomain{},
		CanApply: false,
	}
	if !resp.Enabled {
		return resp, nil
	}
	profile, err := h.resellerProfileByMember(member.Id)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		resp.CanApply = h.Cfg.Reseller.SelfApplyEnabled
		return resp, nil
	}
	profile.MemberEmail = member.Email
	profile.MemberNickName = member.NickName
	resp.Opened = true
	resp.Profile = profile
	resp.CanApply = model.StringValue(profile.Status) == resellerProfileRejected && h.Cfg.Reseller.SelfApplyEnabled
	var domains []model.ResellerDomain
	if err := h.Svc.Store.DB.Where("reseller_id = ? AND deleted = 0", profile.Id).
		Order("is_primary DESC, id ASC").Find(&domains).Error; err != nil {
		return nil, err
	}
	if domains == nil {
		domains = []model.ResellerDomain{}
	}
	resp.Domains = domains
	site, err := h.resellerSiteConfig(profile.Id)
	if err != nil {
		return nil, err
	}
	resp.SiteConfig = site
	finance, err := h.resellerFinanceFor(profile)
	if err != nil {
		return nil, err
	}
	resp.Finance = finance
	var productCount int64
	if err := h.Svc.Store.DB.Table("sys_reseller_product_setting").
		Where("reseller_id = ? AND deleted = 0", profile.Id).Count(&productCount).Error; err != nil {
		return nil, err
	}
	var orderCount int64
	if err := h.Svc.Store.DB.Table("sys_reseller_order_snapshot").
		Where("reseller_id = ? AND deleted = 0", profile.Id).Count(&orderCount).Error; err != nil {
		return nil, err
	}
	domainReady := false
	for _, domain := range domains {
		if model.StringValue(domain.Status) == resellerDomainActive {
			domainReady = true
			break
		}
	}
	resp.Setup = resellerSetupStatus{
		Profile:    model.StringValue(profile.Status) == resellerProfileActive,
		Domain:     domainReady,
		Site:       site != nil,
		Products:   productCount > 0,
		FirstOrder: orderCount > 0,
	}
	return resp, nil
}

// ResellerProfile implements GET /api/reseller/profile.
func (h *Handler) ResellerProfile(c *gin.Context) {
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
	resp, err := h.resellerSnapshotForMember(c, member)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, resp)
}

// ResellerApply implements POST /api/reseller/apply.
func (h *Handler) ResellerApply(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if h.Cfg == nil || !h.Cfg.Reseller.Enabled || !h.Cfg.Reseller.SelfApplyEnabled {
		web.WriteFail(c, "分销商自助申请暂未开放")
		return
	}
	var param struct {
		Reason *string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	reason := strings.TrimSpace(model.StringValue(param.Reason))
	if len([]rune(reason)) > 500 {
		web.WriteFail(c, "申请理由不能超过500字")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	profile, err := h.resellerProfileByMember(memberID)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	now := model.Now()
	if profile == nil {
		zero := decimal.Zero
		profile = &model.ResellerProfile{
			MemberId:             memberID,
			Status:               web.Ptr(resellerProfilePending),
			ApplyReason:          web.Ptr(reason),
			DefaultMarkupPercent: &zero,
			MaxMarkupPercent:     &zero,
			SettlementStatus:     web.Ptr(resellerSettlementNormal),
			TenantId:             web.Ptr(tenant),
			Deleted:              web.Ptr(0),
			CreateTime:           now,
			UpdateTime:           now,
		}
		if err := h.Svc.Store.DB.Table("sys_reseller_profile").Create(profile).Error; err != nil {
			web.RespondError(c, err)
			return
		}
	} else {
		switch model.StringValue(profile.Status) {
		case resellerProfileRejected:
			if err := h.Svc.Store.DB.Table("sys_reseller_profile").Where("id = ?", profile.Id).
				Updates(map[string]any{
					"status":        resellerProfilePending,
					"apply_reason":  reason,
					"reject_reason": nil,
					"reviewed_by":   nil,
					"reviewed_at":   nil,
					"update_time":   now,
				}).Error; err != nil {
				web.RespondError(c, err)
				return
			}
		case resellerProfilePending, resellerProfileActive:
			web.WriteOKMessage(c, "申请已提交，请等待审核", profile)
			return
		case resellerProfileDisabled:
			web.WriteFail(c, "分销商身份已被停用，请联系客服")
			return
		default:
			web.WriteFail(c, "当前状态不能提交申请")
			return
		}
	}
	member, _ := h.Svc.GetMemberByID(memberID)
	if member == nil {
		web.WriteFail(c, "会员不存在")
		return
	}
	resp, err := h.resellerSnapshotForMember(c, member)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "申请已提交，请等待审核", resp)
}

// ResellerDomains implements GET /api/reseller/domains.
func (h *Handler) ResellerDomains(c *gin.Context) {
	profile, err := h.currentResellerProfile(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ResellerDomain, 0)
	if err := h.Svc.Store.DB.Where("reseller_id = ? AND deleted = 0", profile.Id).
		Order("is_primary DESC, id ASC").Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, list)
}

// ResellerDomainSubmit implements POST /api/reseller/domains.
func (h *Handler) ResellerDomainSubmit(c *gin.Context) {
	profile, err := h.requireActiveReseller(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var param struct {
		Domain *string `json:"domain"`
	}
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	host := normalizeResellerHost(model.StringValue(param.Domain))
	if !validResellerHost(host) {
		web.WriteFail(c, "域名格式不正确")
		return
	}
	if h.isMainResellerHost(host) {
		web.WriteFail(c, "不能绑定平台主站域名")
		return
	}
	if base := normalizeResellerHost(h.Cfg.Reseller.SubdomainBase); base != "" &&
		(host == base || strings.HasSuffix(host, "."+base)) {
		web.WriteFail(c, "该域名属于平台子域保留区")
		return
	}
	var count int64
	if err := h.Svc.Store.DB.Table("sys_reseller_domain").
		Where("reseller_id = ? AND deleted = 0", profile.Id).Count(&count).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if count >= 10 {
		web.WriteFail(c, "最多绑定10个域名")
		return
	}
	var existing model.ResellerDomain
	err = h.Svc.Store.DB.Where("domain = ? AND deleted = 0", host).Take(&existing).Error
	if err == nil {
		if existing.ResellerId == profile.Id {
			web.WriteOKMessage(c, "该域名已提交，请等待审核", existing)
			return
		}
		web.WriteFail(c, "该域名已被其他分销商绑定")
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		web.RespondError(c, err)
		return
	}
	now := model.Now()
	domain := &model.ResellerDomain{
		ResellerId:         profile.Id,
		Domain:             host,
		Type:               web.Ptr(resellerDomainCustom),
		VerificationStatus: web.Ptr(resellerVerifyPending),
		Status:             web.Ptr(resellerDomainPendingReview),
		IsPrimary:          web.Ptr(0),
		TenantId:           web.Ptr(web.TenantOrDefault(c, 2)),
		Deleted:            web.Ptr(0),
		CreateTime:         now,
		UpdateTime:         now,
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_domain").Create(domain).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "域名已提交，请等待审核", domain)
}

type resellerSiteConfigInput struct {
	SiteName            *string `json:"siteName"`
	Logo                *string `json:"logo"`
	Favicon             *string `json:"favicon"`
	AnnouncementEnabled *int    `json:"announcementEnabled"`
	AnnouncementTitle   *string `json:"announcementTitle"`
	AnnouncementContent *string `json:"announcementContent"`
	UrgentMessage       *string `json:"urgentMessage"`
	SeoKeywords         *string `json:"seoKeywords"`
	SeoDescription      *string `json:"seoDescription"`
	Introduction        *string `json:"introduction"`
	SupportConfig       *string `json:"supportConfig"`
	WorkTimeConfig      *string `json:"workTimeConfig"`
	FooterLinks         *string `json:"footerLinks"`
	NavConfig           *string `json:"navConfig"`
	ThemeColor          *string `json:"themeColor"`
	StoreServiceConfig  *string `json:"storeServiceConfig"`
}

func validateResellerSiteConfig(input resellerSiteConfigInput) error {
	checkLength := func(value *string, max int, label string) error {
		if value != nil && len([]rune(strings.TrimSpace(*value))) > max {
			return web.NewBusiness(label + "过长")
		}
		return nil
	}
	if err := checkLength(input.SiteName, 120, "站点名称"); err != nil {
		return err
	}
	if err := checkLength(input.Logo, 500, "站点Logo"); err != nil {
		return err
	}
	if err := checkLength(input.Favicon, 500, "站点Favicon"); err != nil {
		return err
	}
	if err := checkLength(input.AnnouncementTitle, 200, "公告标题"); err != nil {
		return err
	}
	if err := checkLength(input.AnnouncementContent, 20000, "公告内容"); err != nil {
		return err
	}
	if err := checkLength(input.UrgentMessage, 500, "紧急消息"); err != nil {
		return err
	}
	if err := checkLength(input.SeoKeywords, 500, "SEO关键词"); err != nil {
		return err
	}
	if err := checkLength(input.SeoDescription, 1000, "SEO描述"); err != nil {
		return err
	}
	if err := checkLength(input.Introduction, 20000, "站点简介"); err != nil {
		return err
	}
	if input.ThemeColor != nil && strings.TrimSpace(*input.ThemeColor) != "" &&
		!resellerColorPattern.MatchString(strings.TrimSpace(*input.ThemeColor)) {
		return web.NewBusiness("主题色必须是 #RRGGBB 格式")
	}
	for _, value := range []*string{input.SupportConfig, input.WorkTimeConfig, input.FooterLinks, input.NavConfig, input.StoreServiceConfig} {
		if !jsonTextValid(value) {
			return web.NewBusiness("站点配置JSON格式不正确")
		}
	}
	if input.AnnouncementEnabled != nil && *input.AnnouncementEnabled != 0 && *input.AnnouncementEnabled != 1 {
		return web.NewBusiness("公告开关不正确")
	}
	return nil
}

// ResellerSiteConfigGet implements GET /api/reseller/site-config.
func (h *Handler) ResellerSiteConfigGet(c *gin.Context) {
	profile, err := h.currentResellerProfile(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	site, err := h.resellerSiteConfig(profile.Id)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if site == nil {
		site = &model.ResellerSiteConfig{ResellerId: profile.Id}
	}
	web.WriteOK(c, site)
}

// ResellerSiteConfigSave implements PUT /api/reseller/site-config.
func (h *Handler) ResellerSiteConfigSave(c *gin.Context) {
	profile, err := h.requireActiveReseller(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var input resellerSiteConfigInput
	if err := c.ShouldBindJSON(&input); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if err := validateResellerSiteConfig(input); err != nil {
		web.RespondError(c, err)
		return
	}
	announcementEnabled := 0
	if input.AnnouncementEnabled != nil {
		announcementEnabled = *input.AnnouncementEnabled
	}
	tenantID := web.TenantOrDefault(c, 2)
	if profile.TenantId != nil {
		tenantID = *profile.TenantId
	}
	site := &model.ResellerSiteConfig{
		ResellerId:          profile.Id,
		SiteName:            trimStringPtr(input.SiteName),
		Logo:                trimStringPtr(input.Logo),
		Favicon:             trimStringPtr(input.Favicon),
		AnnouncementEnabled: web.Ptr(announcementEnabled),
		AnnouncementTitle:   trimStringPtr(input.AnnouncementTitle),
		AnnouncementContent: input.AnnouncementContent,
		UrgentMessage:       trimStringPtr(input.UrgentMessage),
		SeoKeywords:         trimStringPtr(input.SeoKeywords),
		SeoDescription:      trimStringPtr(input.SeoDescription),
		Introduction:        input.Introduction,
		SupportConfig:       trimStringPtr(input.SupportConfig),
		WorkTimeConfig:      trimStringPtr(input.WorkTimeConfig),
		FooterLinks:         trimStringPtr(input.FooterLinks),
		NavConfig:           trimStringPtr(input.NavConfig),
		ThemeColor:          trimStringPtr(input.ThemeColor),
		StoreServiceConfig:  trimStringPtr(input.StoreServiceConfig),
		TenantId:            &tenantID,
		Deleted:             web.Ptr(0),
	}
	if err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		return upsertResellerSiteConfig(tx, site)
	}); err != nil {
		web.RespondError(c, err)
		return
	}
	saved, err := h.resellerSiteConfig(profile.Id)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "保存成功", saved)
}

func trimStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.TrimSpace(*value)
	return &text
}

// ResellerProducts implements GET /api/reseller/products.
func (h *Handler) ResellerProducts(c *gin.Context) {
	profile, err := h.currentResellerProfile(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	if profile.TenantId != nil {
		tenant = *profile.TenantId
	}
	rows, total, err := h.resellerProductRows(profile.Id, tenant,
		param, c.Query("keyword"), resellerIntQuery(c, "classifyId"))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: rows, Count: total})
}

// ResellerProductSettingsSave implements POST /api/reseller/product-settings.
func (h *Handler) ResellerProductSettingsSave(c *gin.Context) {
	profile, err := h.requireActiveReseller(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var req resellerProductSettingsSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if err := h.saveResellerProductSettings(profile, req); err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "保存成功", nil)
}

func (h *Handler) resellerOrderQuery(profile *model.ResellerProfile, c *gin.Context) *gorm.DB {
	q := h.Svc.Store.DB.Table("sys_reseller_order_snapshot s").
		Select(`s.*, o.status AS order_status, o.payment_time AS payment_time,
			o.create_time AS order_create_time, p.name AS product_name,
			sku.name AS category_name, sku.name AS sku_name, b.email AS buyer_email,
			b.nick_name AS buyer_nick_name, rm.email AS reseller_email`).
		Joins("LEFT JOIN sys_orders o ON o.order_id = s.order_id").
		Joins("LEFT JOIN sys_product p ON p.product_id = s.product_id").
		Joins("LEFT JOIN sys_product_sku sku ON sku.sku_id = s.sku_id").
		Joins("LEFT JOIN sys_member b ON b.id = s.buyer_member_id").
		Joins("LEFT JOIN sys_member rm ON rm.id = s.member_id").
		Where("s.reseller_id = ? AND s.deleted = 0", profile.Id)
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		q = q.Where("o.status = ?", raw)
	}
	if orderID := strings.TrimSpace(c.Query("orderId")); orderID != "" {
		q = q.Where("s.order_id LIKE ?", "%"+orderID+"%")
	}
	if raw := strings.TrimSpace(c.Query("createTimeStart")); raw != "" {
		q = q.Where("s.create_time >= ?", raw)
	}
	if raw := strings.TrimSpace(c.Query("createTimeEnd")); raw != "" {
		q = q.Where("s.create_time <= ?", raw)
	}
	return q
}

func (h *Handler) resellerOrderStats(profile *model.ResellerProfile, c *gin.Context) resellerOrderStats {
	stats := resellerOrderStats{}
	base := h.Svc.Store.DB.Table("sys_reseller_order_snapshot s").
		Joins("LEFT JOIN sys_orders o ON o.order_id = s.order_id").
		Where("s.reseller_id = ? AND s.deleted = 0", profile.Id)
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		base = base.Where("o.status = ?", raw)
	}
	if orderID := strings.TrimSpace(c.Query("orderId")); orderID != "" {
		base = base.Where("s.order_id LIKE ?", "%"+orderID+"%")
	}
	if raw := strings.TrimSpace(c.Query("createTimeStart")); raw != "" {
		base = base.Where("s.create_time >= ?", raw)
	}
	if raw := strings.TrimSpace(c.Query("createTimeEnd")); raw != "" {
		base = base.Where("s.create_time <= ?", raw)
	}
	var row struct {
		Total  int64           `gorm:"column:total"`
		Paid   int64           `gorm:"column:paid"`
		Profit decimal.Decimal `gorm:"column:profit"`
	}
	_ = base.Select(`COUNT(*) AS total,
		COALESCE(SUM(CASE WHEN o.status <> 0 THEN 1 ELSE 0 END), 0) AS paid,
		COALESCE(SUM(CASE WHEN o.status <> 0 AND s.profit_eligible = 1 THEN s.profit_amount - s.refund_deducted ELSE 0 END), 0) AS profit`).
		Scan(&row).Error
	stats.Total = row.Total
	stats.Paid = row.Paid
	stats.Profit = row.Profit.Round(2)
	return stats
}

// ResellerOrders implements GET /api/reseller/orders.
func (h *Handler) ResellerOrders(c *gin.Context) {
	profile, err := h.currentResellerProfile(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	param := parseBaseParam(c)
	q := h.resellerOrderQuery(profile, c)
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ResellerOrderSnapshot, 0)
	pageQuery := q.Session(&gorm.Session{})
	pageQuery = web.ApplyOrder(pageQuery, web.OrdersFromParam(&param),
		web.OrderItem{Column: "s.create_time", Desc: true})
	pageQuery = web.Paginate(pageQuery, &param)
	if err := pageQuery.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, gin.H{
		"list":  list,
		"count": total,
		"stats": h.resellerOrderStats(profile, c),
	})
}

// ResellerOrderDetail implements GET /api/reseller/orders/:orderId.
func (h *Handler) ResellerOrderDetail(c *gin.Context) {
	profile, err := h.currentResellerProfile(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	orderID := strings.TrimSpace(c.Param("orderId"))
	if orderID == "" {
		web.WriteFail(c, "参数不正确")
		return
	}
	var snapshot model.ResellerOrderSnapshot
	err = h.Svc.Store.DB.Table("sys_reseller_order_snapshot s").
		Select(`s.*, o.status AS order_status, o.payment_time AS payment_time,
			o.create_time AS order_create_time, p.name AS product_name,
			sku.name AS category_name, sku.name AS sku_name, b.email AS buyer_email,
			b.nick_name AS buyer_nick_name, rm.email AS reseller_email`).
		Joins("LEFT JOIN sys_orders o ON o.order_id = s.order_id").
		Joins("LEFT JOIN sys_product p ON p.product_id = s.product_id").
		Joins("LEFT JOIN sys_product_sku sku ON sku.sku_id = s.sku_id").
		Joins("LEFT JOIN sys_member b ON b.id = s.buyer_member_id").
		Joins("LEFT JOIN sys_member rm ON rm.id = s.member_id").
		Where("s.order_id = ? AND s.reseller_id = ? AND s.deleted = 0", orderID, profile.Id).
		Take(&snapshot).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		web.WriteFail(c, "订单不存在")
		return
	}
	if err != nil {
		web.RespondError(c, err)
		return
	}
	ledger := make([]model.ResellerLedgerEntry, 0)
	_ = h.Svc.Store.DB.Where("reseller_id = ? AND order_id = ? AND deleted = 0", profile.Id, orderID).
		Order("id ASC").Find(&ledger).Error
	web.WriteOK(c, gin.H{"snapshot": snapshot, "ledger": ledger})
}

// ResellerFinance implements GET /api/reseller/finance.
func (h *Handler) ResellerFinance(c *gin.Context) {
	profile, err := h.currentResellerProfile(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	summary, err := h.resellerFinanceFor(profile)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, gin.H{"profile": profile, "finance": summary})
}

func (h *Handler) resellerLedgerQuery(profile *model.ResellerProfile, c *gin.Context) *gorm.DB {
	q := h.Svc.Store.DB.Table("sys_reseller_ledger_entry l").
		Select("l.*, m.email AS member_email, m.nick_name AS member_nick_name, s.domain AS domain").
		Joins("LEFT JOIN sys_reseller_profile p ON p.id = l.reseller_id").
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Joins("LEFT JOIN sys_reseller_order_snapshot s ON s.order_id = l.order_id").
		Where("l.reseller_id = ? AND l.deleted = 0", profile.Id)
	if value := strings.TrimSpace(c.Query("type")); value != "" {
		q = q.Where("l.type = ?", value)
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		q = q.Where("l.status = ?", value)
	}
	if value := strings.TrimSpace(c.Query("orderId")); value != "" {
		q = q.Where("l.order_id LIKE ?", "%"+value+"%")
	}
	return q
}

// ResellerLedger implements GET /api/reseller/ledger.
func (h *Handler) ResellerLedger(c *gin.Context) {
	profile, err := h.currentResellerProfile(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	param := parseBaseParam(c)
	q := h.resellerLedgerQuery(profile, c)
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ResellerLedgerEntry, 0)
	pageQuery := q.Session(&gorm.Session{})
	pageQuery = web.ApplyOrder(pageQuery, web.OrdersFromParam(&param),
		web.OrderItem{Column: "l.create_time", Desc: true})
	pageQuery = web.Paginate(pageQuery, &param)
	if err := pageQuery.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// ResellerWithdraws implements GET /api/reseller/withdraws.
func (h *Handler) ResellerWithdraws(c *gin.Context) {
	profile, err := h.currentResellerProfile(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	param := parseBaseParam(c)
	q := h.Svc.Store.DB.Table("sys_reseller_withdraw_request w").
		Select("w.*, m.email AS member_email, m.nick_name AS member_nick_name").
		Joins("LEFT JOIN sys_reseller_profile p ON p.id = w.reseller_id").
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Where("w.reseller_id = ? AND w.deleted = 0", profile.Id)
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		q = q.Where("w.status = ?", value)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ResellerWithdrawRequest, 0)
	pageQuery := q.Session(&gorm.Session{})
	pageQuery = web.ApplyOrder(pageQuery, web.OrdersFromParam(&param),
		web.OrderItem{Column: "w.create_time", Desc: true})
	pageQuery = web.Paginate(pageQuery, &param)
	if err := pageQuery.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// ResellerWithdrawApply implements POST /api/reseller/withdraws.
func (h *Handler) ResellerWithdrawApply(c *gin.Context) {
	profile, err := h.requireActiveReseller(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if !resellerSettlementAvailable(profile) {
		web.WriteFail(c, "分销结算已冻结，暂不能提现")
		return
	}
	var param struct {
		Amount  *decimal.Decimal `json:"amount"`
		Channel *string          `json:"channel"`
		Account *string          `json:"account"`
	}
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	amount := model.DecimalValue(param.Amount).Round(2)
	channel := strings.TrimSpace(model.StringValue(param.Channel))
	account := strings.TrimSpace(model.StringValue(param.Account))
	if !amount.IsPositive() {
		web.WriteFail(c, "提现金额必须大于0")
		return
	}
	if channel == "" || account == "" {
		web.WriteFail(c, "请填写提现方式和收款账户")
		return
	}
	if len([]rune(channel)) > 64 {
		web.WriteFail(c, "提现方式不能超过 64 个字符")
		return
	}
	if len([]rune(account)) > 255 {
		web.WriteFail(c, "收款账户不能超过 255 个字符")
		return
	}
	var createdID int
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var balanceAccount model.ResellerBalanceAccount
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("reseller_id = ? AND deleted = 0", profile.Id).Take(&balanceAccount).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		status := model.StringValue(balanceAccount.Status)
		if status == resellerBalanceNegative || status == resellerBalanceFrozenReview || status == resellerBalanceDisabled {
			return web.NewBusiness("分销余额账户状态异常，暂不能提现")
		}
		var sums struct {
			Available decimal.Decimal `gorm:"column:available"`
		}
		if err := tx.Table("sys_reseller_ledger_entry").
			Select("COALESCE(SUM(amount),0) AS available").
			Where("reseller_id = ? AND status = ? AND deleted = 0", profile.Id, resellerLedgerAvailable).
			Scan(&sums).Error; err != nil {
			return err
		}
		if amount.GreaterThan(sums.Available.Round(2)) {
			return web.NewBusiness("可提现余额不足")
		}
		var entries []model.ResellerLedgerEntry
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("reseller_id = ? AND status = ? AND amount > 0 AND deleted = 0",
				profile.Id, resellerLedgerAvailable).
			Order("id ASC").Find(&entries).Error; err != nil {
			return err
		}
		remaining := amount
		selectedIDs := make([]int, 0)
		now := time.Now()
		for i := range entries {
			if !remaining.IsPositive() {
				break
			}
			entry := entries[i]
			entryAmount := model.DecimalValue(entry.Amount).Round(2)
			if !entryAmount.IsPositive() {
				continue
			}
			if entryAmount.LessThanOrEqual(remaining) {
				selectedIDs = append(selectedIDs, entry.Id)
				remaining = remaining.Sub(entryAmount).Round(2)
				continue
			}
			remainAmount := entryAmount.Sub(remaining).Round(2)
			if err := tx.Table("sys_reseller_ledger_entry").Where("id = ?", entry.Id).
				Updates(map[string]any{"amount": remaining, "update_time": model.Now()}).Error; err != nil {
				return err
			}
			splitKey := fmt.Sprintf("split:%d:%d", entry.Id, now.UnixNano())
			remainRow := entry
			remainRow.Id = 0
			remainRow.Amount = &remainAmount
			remainRow.Status = web.Ptr(resellerLedgerAvailable)
			remainRow.WithdrawRequestId = nil
			remainRow.IdempotencyKey = &splitKey
			remainRow.CreateTime = model.Now()
			remainRow.UpdateTime = model.Now()
			if err := tx.Table("sys_reseller_ledger_entry").Create(&remainRow).Error; err != nil {
				return err
			}
			selectedIDs = append(selectedIDs, entry.Id)
			remaining = decimal.Zero
			break
		}
		if remaining.IsPositive() {
			return web.NewBusiness("可提现余额不足")
		}
		tenantID := web.TenantOrDefault(c, 2)
		if profile.TenantId != nil {
			tenantID = *profile.TenantId
		}
		request := &model.ResellerWithdrawRequest{
			ResellerId: profile.Id,
			Amount:     &amount,
			Channel:    &channel,
			Account:    &account,
			Status:     web.Ptr(resellerWithdrawPending),
			TenantId:   &tenantID,
			Deleted:    web.Ptr(0),
			CreateTime: model.Now(),
			UpdateTime: model.Now(),
		}
		if err := tx.Table("sys_reseller_withdraw_request").Create(request).Error; err != nil {
			return err
		}
		if len(selectedIDs) > 0 {
			if err := tx.Table("sys_reseller_ledger_entry").Where("id IN ?", selectedIDs).
				Updates(map[string]any{
					"status":              resellerLedgerLocked,
					"withdraw_request_id": request.Id,
					"update_time":         model.Now(),
				}).Error; err != nil {
				return err
			}
		}
		createdID = request.Id
		return refreshResellerBalanceTx(tx, profile.Id)
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var created model.ResellerWithdrawRequest
	if err := h.Svc.Store.DB.Where("id = ?", createdID).Take(&created).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "提现申请已提交", created)
}
