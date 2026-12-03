package handler

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// resellerAdminProfileByID loads a reseller profile scoped to the current
// administrator tenant. Admin endpoints must not act on another tenant's rows
// by guessing their numeric id.
func (h *Handler) resellerAdminProfileByID(c *gin.Context, id int) (*model.ResellerProfile, error) {
	var profile model.ResellerProfile
	err := h.Svc.Store.DB.Where("id = ? AND deleted = 0 AND tenant_id = ?", id, web.TenantOrDefault(c, 2)).
		Take(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

type adminResellerOverview struct {
	Profiles         map[string]int64              `json:"profiles"`
	Domains          map[string]int64              `json:"domains"`
	SiteConfigs      int64                         `json:"siteConfigs"`
	Orders           map[string]interface{}        `json:"orders"`
	Finance          map[string]interface{}        `json:"finance"`
	TopResellers     []gin.H                       `json:"topResellers"`
	RecentOrders     []model.ResellerOrderSnapshot `json:"recentOrders"`
	PendingWithdraws int64                         `json:"pendingWithdraws"`
}

// ResellerAdminOverview implements GET /api/reseller/admin/overview.
func (h *Handler) ResellerAdminOverview(c *gin.Context) {
	tenant := web.TenantOrDefault(c, 2)
	resp := adminResellerOverview{
		Profiles:     map[string]int64{},
		Domains:      map[string]int64{},
		Orders:       map[string]interface{}{},
		Finance:      map[string]interface{}{},
		TopResellers: []gin.H{},
		RecentOrders: []model.ResellerOrderSnapshot{},
	}
	var profileRows []struct {
		Status string `gorm:"column:status"`
		Count  int64  `gorm:"column:count"`
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_profile").
		Select("status, COUNT(*) AS count").
		Where("deleted = 0 AND tenant_id = ?", tenant).Group("status").Scan(&profileRows).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	var profileTotal int64
	for _, row := range profileRows {
		resp.Profiles[row.Status] = row.Count
		profileTotal += row.Count
	}
	resp.Profiles["total"] = profileTotal
	var settlementFrozen int64
	_ = h.Svc.Store.DB.Table("sys_reseller_profile").
		Where("deleted = 0 AND tenant_id = ? AND settlement_status = ?", tenant, resellerSettlementFrozen).
		Count(&settlementFrozen).Error
	resp.Profiles["settlementFrozen"] = settlementFrozen

	var domainRows []struct {
		Status string `gorm:"column:status"`
		Type   string `gorm:"column:type"`
		Count  int64  `gorm:"column:count"`
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_domain").
		Select("status, type, COUNT(*) AS count").
		Where("deleted = 0 AND tenant_id = ?", tenant).Group("status, type").Scan(&domainRows).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	var domainTotal, customDomains int64
	for _, row := range domainRows {
		resp.Domains[row.Status] += row.Count
		domainTotal += row.Count
		if row.Type == resellerDomainCustom {
			customDomains += row.Count
		}
	}
	resp.Domains["total"] = domainTotal
	resp.Domains["custom"] = customDomains
	_ = h.Svc.Store.DB.Table("sys_reseller_site_config").
		Where("deleted = 0 AND tenant_id = ?", tenant).Count(&resp.SiteConfigs).Error

	var orderRow struct {
		Total     int64           `gorm:"column:total"`
		Paid      int64           `gorm:"column:paid"`
		Profit    decimal.Decimal `gorm:"column:profit"`
		Refund    decimal.Decimal `gorm:"column:refund"`
		Blocked   int64           `gorm:"column:blocked"`
		Resellers int64           `gorm:"column:resellers"`
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_order_snapshot s").
		Select(`COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN o.status <> 0 THEN 1 ELSE 0 END), 0) AS paid,
			COALESCE(SUM(CASE WHEN s.profit_eligible = 1 AND o.status <> 0 THEN s.profit_amount - s.refund_deducted ELSE 0 END), 0) AS profit,
			COALESCE(SUM(CASE WHEN s.profit_eligible = 0 THEN 1 ELSE 0 END), 0) AS blocked,
			COUNT(DISTINCT s.reseller_id) AS resellers`).
		Joins("LEFT JOIN sys_orders o ON o.order_id = s.order_id").
		Where("s.deleted = 0 AND s.tenant_id = ?", tenant).Scan(&orderRow).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	var refundRow struct {
		Amount decimal.Decimal `gorm:"column:amount"`
	}
	_ = h.Svc.Store.DB.Table("sys_reseller_ledger_entry").
		Select("COALESCE(SUM(amount),0) AS amount").
		Where("deleted = 0 AND tenant_id = ? AND type = ?", tenant, resellerLedgerRefundDeduct).
		Scan(&refundRow).Error
	resp.Orders["total"] = orderRow.Total
	resp.Orders["paid"] = orderRow.Paid
	resp.Orders["profit"] = orderRow.Profit.Round(2)
	resp.Orders["refundDeducted"] = refundRow.Amount.Abs().Round(2)
	resp.Orders["selfDealingBlocked"] = orderRow.Blocked
	resp.Orders["activeResellers"] = orderRow.Resellers

	var balanceRow struct {
		Available decimal.Decimal `gorm:"column:available"`
		Locked    decimal.Decimal `gorm:"column:locked"`
		Negative  decimal.Decimal `gorm:"column:negative"`
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_balance_account").
		Select(`COALESCE(SUM(available_amount),0) AS available,
			COALESCE(SUM(locked_amount),0) AS locked,
			COALESCE(SUM(negative_amount),0) AS negative`).
		Where("deleted = 0 AND tenant_id = ?", tenant).Scan(&balanceRow).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	var withdrawRow struct {
		Count  int64           `gorm:"column:count"`
		Amount decimal.Decimal `gorm:"column:amount"`
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_withdraw_request").
		Select("COUNT(*) AS count, COALESCE(SUM(amount),0) AS amount").
		Where("deleted = 0 AND tenant_id = ? AND status = ?", tenant, resellerWithdrawPending).
		Scan(&withdrawRow).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	resp.Finance["available"] = balanceRow.Available.Round(2)
	resp.Finance["locked"] = balanceRow.Locked.Round(2)
	resp.Finance["negative"] = balanceRow.Negative.Round(2)
	resp.Finance["pendingWithdrawCount"] = withdrawRow.Count
	resp.Finance["pendingWithdrawAmount"] = withdrawRow.Amount.Round(2)
	resp.PendingWithdraws = withdrawRow.Count

	var top []struct {
		ResellerId int             `gorm:"column:reseller_id"`
		MemberId   int             `gorm:"column:member_id"`
		Email      *string         `gorm:"column:email"`
		NickName   *string         `gorm:"column:nick_name"`
		Orders     int64           `gorm:"column:orders"`
		Paid       int64           `gorm:"column:paid"`
		Profit     decimal.Decimal `gorm:"column:profit"`
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_order_snapshot s").
		Select(`s.reseller_id, p.member_id, m.email, m.nick_name,
			COUNT(*) AS orders,
			COALESCE(SUM(CASE WHEN o.status <> 0 THEN 1 ELSE 0 END), 0) AS paid,
			COALESCE(SUM(CASE WHEN o.status <> 0 AND s.profit_eligible = 1 THEN s.profit_amount - s.refund_deducted ELSE 0 END), 0) AS profit`).
		Joins("JOIN sys_reseller_profile p ON p.id = s.reseller_id").
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Joins("LEFT JOIN sys_orders o ON o.order_id = s.order_id").
		Where("s.deleted = 0 AND s.tenant_id = ?", tenant).
		Group("s.reseller_id, p.member_id, m.email, m.nick_name").
		Order("paid DESC, profit DESC").Limit(8).Scan(&top).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	for _, row := range top {
		resp.TopResellers = append(resp.TopResellers, gin.H{
			"resellerId": row.ResellerId,
			"memberId":   row.MemberId,
			"email":      row.Email,
			"nickName":   row.NickName,
			"orders":     row.Orders,
			"paid":       row.Paid,
			"profit":     row.Profit.Round(2),
		})
	}
	_ = h.Svc.Store.DB.Table("sys_reseller_order_snapshot s").
		Select(`s.*, o.status AS order_status, o.payment_time AS payment_time,
			o.create_time AS order_create_time, p.name AS product_name,
			b.email AS buyer_email, b.nick_name AS buyer_nick_name`).
		Joins("LEFT JOIN sys_orders o ON o.order_id = s.order_id").
		Joins("LEFT JOIN sys_product p ON p.product_id = s.product_id").
		Joins("LEFT JOIN sys_member b ON b.id = s.buyer_member_id").
		Where("s.deleted = 0 AND s.tenant_id = ?", tenant).
		Order("s.id DESC").Limit(8).Scan(&resp.RecentOrders).Error
	web.WriteOK(c, resp)
}

// ResellerAdminProfiles implements GET /api/reseller/admin/profiles.
func (h *Handler) ResellerAdminProfiles(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	q := h.Svc.Store.DB.Table("sys_reseller_profile p").
		Select(`p.*, m.email AS member_email, m.nick_name AS member_nick_name,
			(SELECT COUNT(*) FROM sys_reseller_domain d WHERE d.reseller_id = p.id AND d.deleted = 0) AS domain_count,
			(SELECT COUNT(*) FROM sys_reseller_site_config c WHERE c.reseller_id = p.id AND c.deleted = 0) AS site_configured,
			(SELECT COUNT(*) FROM sys_reseller_order_snapshot s WHERE s.reseller_id = p.id AND s.deleted = 0) AS order_count`).
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Where("p.deleted = 0 AND p.tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(m.email LIKE ? OR m.nick_name LIKE ? OR p.id = ?)",
			"%"+keyword+"%", "%"+keyword+"%", keyword)
	}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		q = q.Where("p.status = ?", status)
	}
	if settlement := strings.TrimSpace(c.Query("settlementStatus")); settlement != "" {
		q = q.Where("p.settlement_status = ?", settlement)
	}
	if raw := strings.TrimSpace(c.Query("createTimeStart")); raw != "" {
		q = q.Where("p.create_time >= ?", raw)
	}
	if raw := strings.TrimSpace(c.Query("createTimeEnd")); raw != "" {
		q = q.Where("p.create_time <= ?", raw)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ResellerProfile, 0)
	pageQuery := q.Session(&gorm.Session{})
	pageQuery = web.ApplyOrder(pageQuery, web.OrdersFromParam(&param),
		web.OrderItem{Column: "p.create_time", Desc: true})
	pageQuery = web.Paginate(pageQuery, &param)
	if err := pageQuery.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// ResellerAdminProfileDetail implements GET /api/reseller/admin/profiles/:id.
func (h *Handler) ResellerAdminProfileDetail(c *gin.Context) {
	id, err := strconvAtoi(c.Param("id"))
	if err != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	var profile model.ResellerProfile
	err = h.Svc.Store.DB.Table("sys_reseller_profile p").
		Select(`p.*, m.email AS member_email, m.nick_name AS member_nick_name`).
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Where("p.id = ? AND p.deleted = 0 AND p.tenant_id = ?", id, web.TenantOrDefault(c, 2)).
		Take(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		web.WriteFail(c, "分销商不存在")
		return
	}
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var member model.Member
	_ = h.Svc.Store.DB.Where("id = ? AND deleted = 0", profile.MemberId).Take(&member).Error
	// Never return the password hash to the browser.
	member.Password = nil
	domains := make([]model.ResellerDomain, 0)
	_ = h.Svc.Store.DB.Where("reseller_id = ? AND deleted = 0", profile.Id).
		Order("is_primary DESC, id ASC").Find(&domains).Error
	site, _ := h.resellerSiteConfig(profile.Id)
	finance, _ := h.resellerFinanceFor(&profile)
	orders := make([]model.ResellerOrderSnapshot, 0)
	_ = h.Svc.Store.DB.Table("sys_reseller_order_snapshot s").
		Select(`s.*, o.status AS order_status, o.payment_time AS payment_time,
			o.create_time AS order_create_time, p.name AS product_name,
			b.email AS buyer_email, b.nick_name AS buyer_nick_name`).
		Joins("LEFT JOIN sys_orders o ON o.order_id = s.order_id").
		Joins("LEFT JOIN sys_product p ON p.product_id = s.product_id").
		Joins("LEFT JOIN sys_member b ON b.id = s.buyer_member_id").
		Where("s.reseller_id = ? AND s.deleted = 0", profile.Id).
		Order("s.id DESC").Limit(20).Scan(&orders).Error
	ledger := make([]model.ResellerLedgerEntry, 0)
	_ = h.Svc.Store.DB.Where("reseller_id = ? AND deleted = 0", profile.Id).
		Order("id DESC").Limit(20).Find(&ledger).Error
	web.WriteOK(c, gin.H{
		"profile": profile,
		"member":  member,
		"domains": domains,
		"site":    site,
		"finance": finance,
		"orders":  orders,
		"ledger":  ledger,
	})
}

func validateResellerMarkup(defaultMarkup, maxMarkup decimal.Decimal) error {
	if defaultMarkup.IsNegative() || maxMarkup.IsNegative() {
		return web.NewBusiness("加价比例不能为负数")
	}
	if maxMarkup.GreaterThan(decimal.Zero) && defaultMarkup.GreaterThan(maxMarkup) {
		return web.NewBusiness("默认加价不能超过最大加价")
	}
	return nil
}

func (h *Handler) normalizeSystemSubdomain(raw string) (string, error) {
	value := strings.TrimSpace(strings.ToLower(raw))
	if value == "" {
		return "", web.NewBusiness("请输入子域名前缀")
	}
	if strings.Contains(value, "://") || strings.ContainsAny(value, "/?# \t\r\n:") {
		return "", web.NewBusiness("子域名格式不正确")
	}
	base := normalizeResellerHost(h.Cfg.Reseller.SubdomainBase)
	if base == "" {
		return "", web.NewBusiness("未配置分销子域基址 (RESELLER_SUBDOMAIN_BASE)")
	}
	host := normalizeResellerHost(value)
	if !strings.Contains(host, ".") {
		if !validResellerSubdomainLabel(host) {
			return "", web.NewBusiness("子域名格式不正确")
		}
		host = host + "." + base
	}
	if host == base || !strings.HasSuffix(host, "."+base) {
		return "", web.NewBusiness("子域名必须位于 " + base + " 下")
	}
	label := strings.TrimSuffix(host, "."+base)
	if strings.Contains(label, ".") || !validResellerSubdomainLabel(label) {
		return "", web.NewBusiness("子域名格式不正确")
	}
	if h.isMainResellerHost(host) {
		return "", web.NewBusiness("不能使用平台主站域名")
	}
	return host, nil
}

// applySystemSubdomain assigns the platform subdomain inside a transaction.
func (h *Handler) applySystemSubdomain(tx *gorm.DB, profileID int, raw string) (*model.ResellerDomain, error) {
	host, err := h.normalizeSystemSubdomain(raw)
	if err != nil {
		return nil, err
	}
	var existing model.ResellerDomain
	err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("domain = ? AND deleted = 0", host).Take(&existing).Error
	if err == nil && existing.ResellerId != profileID {
		return nil, web.NewBusiness("该域名已被其他分销商绑定")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	var systemDomain model.ResellerDomain
	hasSystem := false
	if existing.Id > 0 && existing.ResellerId == profileID {
		// The host is already owned by this reseller (for example a manually
		// approved custom domain). Convert that row instead of inserting a
		// duplicate host.
		systemDomain = existing
		hasSystem = true
	} else {
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("reseller_id = ? AND type = ? AND deleted = 0", profileID, resellerDomainSubdomain).
			Take(&systemDomain).Error
		hasSystem = err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	var primaryCount int64
	_ = tx.Table("sys_reseller_domain").
		Where("reseller_id = ? AND is_primary = 1 AND status = ? AND deleted = 0", profileID, resellerDomainActive).
		Count(&primaryCount).Error
	tenantID := 2
	var tenantRow struct {
		TenantId *int `gorm:"column:tenant_id"`
	}
	if err := tx.Table("sys_reseller_profile").Select("tenant_id").Where("id = ?", profileID).
		Take(&tenantRow).Error; err == nil && tenantRow.TenantId != nil {
		tenantID = *tenantRow.TenantId
	}
	now := model.Now()
	if hasSystem {
		if err := tx.Table("sys_reseller_domain").Where("id = ?", systemDomain.Id).
			Updates(map[string]any{
				"domain":              host,
				"type":                resellerDomainSubdomain,
				"verification_token":  "",
				"verification_status": resellerVerifyVerified,
				"status":              resellerDomainActive,
				"is_primary":          boolInt(primaryCount == 0),
				"verified_at":         now,
				"update_time":         now,
			}).Error; err != nil {
			return nil, err
		}
	} else {
		systemDomain = model.ResellerDomain{
			ResellerId:         profileID,
			Domain:             host,
			Type:               web.Ptr(resellerDomainSubdomain),
			VerificationStatus: web.Ptr(resellerVerifyVerified),
			Status:             web.Ptr(resellerDomainActive),
			IsPrimary:          web.Ptr(boolInt(primaryCount == 0)),
			VerifiedAt:         now,
			TenantId:           &tenantID,
			CreateTime:         now,
			UpdateTime:         now,
		}
		if err := tx.Table("sys_reseller_domain").Create(&systemDomain).Error; err != nil {
			return nil, err
		}
	}
	var saved model.ResellerDomain
	if err := tx.Where("reseller_id = ? AND type = ? AND deleted = 0", profileID, resellerDomainSubdomain).
		Order("id DESC").Take(&saved).Error; err != nil {
		return nil, err
	}
	return &saved, nil
}

type resellerApproveRequest struct {
	DefaultMarkupPercent *decimal.Decimal `json:"defaultMarkupPercent"`
	MaxMarkupPercent     *decimal.Decimal `json:"maxMarkupPercent"`
	Subdomain            *string          `json:"subdomain"`
}

// ResellerAdminApprove implements POST /api/reseller/admin/profiles/:id/approve.
func (h *Handler) ResellerAdminApprove(c *gin.Context) {
	adminID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("id"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	var param resellerApproveRequest
	_ = c.ShouldBindJSON(&param)
	defaultMarkup := model.DecimalValue(param.DefaultMarkupPercent).Round(2)
	maxMarkup := model.DecimalValue(param.MaxMarkupPercent).Round(2)
	if err := validateResellerMarkup(defaultMarkup, maxMarkup); err != nil {
		web.RespondError(c, err)
		return
	}
	var subdomain *model.ResellerDomain
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var profile model.ResellerProfile
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted = 0 AND tenant_id = ?", id, web.TenantOrDefault(c, 2)).
			Take(&profile).Error; err != nil {
			return web.NewBusiness("分销商不存在")
		}
		status := model.StringValue(profile.Status)
		if status != resellerProfilePending && status != resellerProfileRejected && status != resellerProfileDisabled {
			return web.NewBusiness("当前状态不能审核通过")
		}
		now := model.Now()
		if err := tx.Table("sys_reseller_profile").Where("id = ?", id).
			Updates(map[string]any{
				"status":                 resellerProfileActive,
				"reject_reason":          "",
				"default_markup_percent": defaultMarkup,
				"max_markup_percent":     maxMarkup,
				"settlement_status":      resellerSettlementNormal,
				"reviewed_by":            adminID,
				"reviewed_at":            now,
				"update_time":            now,
			}).Error; err != nil {
			return err
		}
		if param.Subdomain != nil && strings.TrimSpace(*param.Subdomain) != "" {
			domain, subErr := h.applySystemSubdomain(tx, id, *param.Subdomain)
			if subErr != nil {
				return subErr
			}
			subdomain = domain
		}
		return nil
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	profile, _ := h.resellerProfileByID(id)
	web.WriteOKMessage(c, "审核通过", gin.H{"profile": profile, "domain": subdomain})
}

func (h *Handler) adminProfileReasonAction(c *gin.Context, target string) {
	adminID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("id"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	var param struct {
		Reason *string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&param)
	reason := strings.TrimSpace(model.StringValue(param.Reason))
	if target == resellerProfileRejected && reason == "" {
		web.WriteFail(c, "请填写拒绝原因")
		return
	}
	if len([]rune(reason)) > 500 {
		web.WriteFail(c, "原因不能超过500字")
		return
	}
	var profile model.ResellerProfile
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted = 0 AND tenant_id = ?", id, web.TenantOrDefault(c, 2)).
			Take(&profile).Error; err != nil {
			return web.NewBusiness("分销商不存在")
		}
		current := model.StringValue(profile.Status)
		switch target {
		case resellerProfileRejected:
			if current != resellerProfilePending {
				return web.NewBusiness("只有待审核的申请可以拒绝")
			}
		case resellerProfileDisabled:
			if current == resellerProfileDisabled {
				return web.NewBusiness("分销商已停用")
			}
		case resellerProfileActive:
			if current != resellerProfileDisabled {
				return web.NewBusiness("只有已停用的分销商可以恢复")
			}
		default:
			return web.NewBusiness("不支持的审核操作")
		}
		now := model.Now()
		return tx.Table("sys_reseller_profile").Where("id = ?", id).
			Updates(map[string]any{
				"status":        target,
				"reject_reason": reason,
				"reviewed_by":   adminID,
				"reviewed_at":   now,
				"update_time":   now,
			}).Error
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	updated, _ := h.resellerProfileByID(id)
	web.WriteOKMessage(c, "操作成功", updated)
}

// ResellerAdminReject implements POST /api/reseller/admin/profiles/:id/reject.
func (h *Handler) ResellerAdminReject(c *gin.Context) {
	h.adminProfileReasonAction(c, resellerProfileRejected)
}

// ResellerAdminDisable implements POST /api/reseller/admin/profiles/:id/disable.
func (h *Handler) ResellerAdminDisable(c *gin.Context) {
	h.adminProfileReasonAction(c, resellerProfileDisabled)
}

// ResellerAdminRestore implements POST /api/reseller/admin/profiles/:id/restore.
func (h *Handler) ResellerAdminRestore(c *gin.Context) {
	h.adminProfileReasonAction(c, resellerProfileActive)
}

// ResellerAdminProfileConfig implements POST /api/reseller/admin/profiles/:id/config.
func (h *Handler) ResellerAdminProfileConfig(c *gin.Context) {
	adminID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("id"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	var param struct {
		DefaultMarkupPercent *decimal.Decimal `json:"defaultMarkupPercent"`
		MaxMarkupPercent     *decimal.Decimal `json:"maxMarkupPercent"`
		SettlementStatus     *string          `json:"settlementStatus"`
	}
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	defaultMarkup := model.DecimalValue(param.DefaultMarkupPercent).Round(2)
	maxMarkup := model.DecimalValue(param.MaxMarkupPercent).Round(2)
	if err := validateResellerMarkup(defaultMarkup, maxMarkup); err != nil {
		web.RespondError(c, err)
		return
	}
	settlement := strings.TrimSpace(model.StringValue(param.SettlementStatus))
	if settlement != "" && settlement != resellerSettlementNormal && settlement != resellerSettlementFrozen {
		web.WriteFail(c, "结算状态不正确")
		return
	}
	var profile model.ResellerProfile
	if err := h.Svc.Store.DB.Where("id = ? AND deleted = 0 AND tenant_id = ?", id, web.TenantOrDefault(c, 2)).
		Take(&profile).Error; err != nil {
		web.WriteFail(c, "分销商不存在")
		return
	}
	now := model.Now()
	updates := map[string]any{
		"default_markup_percent": defaultMarkup,
		"max_markup_percent":     maxMarkup,
		"reviewed_by":            adminID,
		"reviewed_at":            now,
		"update_time":            now,
	}
	if settlement != "" {
		updates["settlement_status"] = settlement
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_profile").Where("id = ?", id).
		Updates(updates).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	updated, _ := h.resellerProfileByID(id)
	web.WriteOKMessage(c, "保存成功", updated)
}

// ResellerAdminSubdomain implements POST /api/reseller/admin/profiles/:id/subdomain.
func (h *Handler) ResellerAdminSubdomain(c *gin.Context) {
	if _, err := web.RequireUserID(c); err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("id"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	var param struct {
		Subdomain *string `json:"subdomain"`
	}
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	var domain *model.ResellerDomain
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var profile model.ResellerProfile
		if err := tx.Where("id = ? AND deleted = 0 AND tenant_id = ?", id, web.TenantOrDefault(c, 2)).
			Take(&profile).Error; err != nil {
			return web.NewBusiness("分销商不存在")
		}
		saved, err := h.applySystemSubdomain(tx, id, model.StringValue(param.Subdomain))
		if err != nil {
			return err
		}
		domain = saved
		return nil
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "保存成功", domain)
}

// ResellerAdminDomains implements GET /api/reseller/admin/domains.
func (h *Handler) ResellerAdminDomains(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	q := h.Svc.Store.DB.Table("sys_reseller_domain d").
		Select(`d.*, m.email AS member_email, m.nick_name AS member_nick_name, p.status AS profile_status`).
		Joins("JOIN sys_reseller_profile p ON p.id = d.reseller_id").
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Where("d.deleted = 0 AND d.tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(d.domain LIKE ? OR m.email LIKE ? OR m.nick_name LIKE ?)",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		q = q.Where("d.status = ?", status)
	}
	if domainType := strings.TrimSpace(c.Query("type")); domainType != "" {
		q = q.Where("d.type = ?", domainType)
	}
	if verification := strings.TrimSpace(c.Query("verificationStatus")); verification != "" {
		q = q.Where("d.verification_status = ?", verification)
	}
	if resellerID := resellerIntQuery(c, "resellerId"); resellerID > 0 {
		q = q.Where("d.reseller_id = ?", resellerID)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ResellerDomain, 0)
	pageQuery := q.Session(&gorm.Session{})
	pageQuery = web.ApplyOrder(pageQuery, web.OrdersFromParam(&param),
		web.OrderItem{Column: "d.id", Desc: true})
	pageQuery = web.Paginate(pageQuery, &param)
	if err := pageQuery.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

func (h *Handler) adminDomainAction(c *gin.Context, action string) {
	if _, err := web.RequireUserID(c); err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("id"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	var domain model.ResellerDomain
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted = 0 AND tenant_id = ?", id, web.TenantOrDefault(c, 2)).
			Take(&domain).Error; err != nil {
			return web.NewBusiness("域名不存在")
		}
		now := model.Now()
		switch action {
		case "approve":
			if model.StringValue(domain.Status) != resellerDomainPendingReview &&
				model.StringValue(domain.Status) != resellerDomainDisabled {
				return web.NewBusiness("当前状态不能审核通过")
			}
			updates := map[string]any{
				"status":              resellerDomainActive,
				"verification_status": resellerVerifyVerified,
				"verified_at":         now,
				"update_time":         now,
			}
			var primaryCount int64
			_ = tx.Table("sys_reseller_domain").
				Where("reseller_id = ? AND is_primary = 1 AND status = ? AND deleted = 0 AND id <> ?",
					domain.ResellerId, resellerDomainActive, domain.Id).Count(&primaryCount).Error
			if primaryCount == 0 {
				updates["is_primary"] = 1
			}
			return tx.Table("sys_reseller_domain").Where("id = ?", id).Updates(updates).Error
		case "disable":
			if model.StringValue(domain.Status) == resellerDomainDisabled {
				return web.NewBusiness("域名已停用")
			}
			wasPrimary := model.IntValue(domain.IsPrimary) == 1
			if err := tx.Table("sys_reseller_domain").Where("id = ?", id).
				Updates(map[string]any{
					"status": resellerDomainDisabled, "is_primary": 0, "update_time": now,
				}).Error; err != nil {
				return err
			}
			if wasPrimary {
				var candidate model.ResellerDomain
				err := tx.Where("reseller_id = ? AND status = ? AND verification_status = ? AND deleted = 0 AND id <> ?",
					domain.ResellerId, resellerDomainActive, resellerVerifyVerified, domain.Id).
					Order("id ASC").Take(&candidate).Error
				if err == nil {
					return tx.Table("sys_reseller_domain").Where("id = ?", candidate.Id).
						Updates(map[string]any{"is_primary": 1, "update_time": now}).Error
				}
			}
			return nil
		case "primary":
			if model.StringValue(domain.Status) != resellerDomainActive ||
				model.StringValue(domain.VerificationStatus) != resellerVerifyVerified {
				return web.NewBusiness("只有已生效的域名可以设为主域名")
			}
			if err := tx.Table("sys_reseller_domain").Where("reseller_id = ?", domain.ResellerId).
				Updates(map[string]any{"is_primary": 0, "update_time": now}).Error; err != nil {
				return err
			}
			return tx.Table("sys_reseller_domain").Where("id = ?", id).
				Updates(map[string]any{"is_primary": 1, "update_time": now}).Error
		default:
			return web.NewBusiness("不支持的操作")
		}
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "操作成功", nil)
}

// ResellerAdminDomainApprove implements POST /api/reseller/admin/domains/:id/approve.
func (h *Handler) ResellerAdminDomainApprove(c *gin.Context) { h.adminDomainAction(c, "approve") }

// ResellerAdminDomainDisable implements POST /api/reseller/admin/domains/:id/disable.
func (h *Handler) ResellerAdminDomainDisable(c *gin.Context) { h.adminDomainAction(c, "disable") }

// ResellerAdminDomainPrimary implements POST /api/reseller/admin/domains/:id/primary.
func (h *Handler) ResellerAdminDomainPrimary(c *gin.Context) { h.adminDomainAction(c, "primary") }

// ResellerAdminSiteConfigs implements GET /api/reseller/admin/site-configs.
func (h *Handler) ResellerAdminSiteConfigs(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	q := h.Svc.Store.DB.Table("sys_reseller_profile p").
		Select(`p.*, m.email AS member_email, m.nick_name AS member_nick_name`).
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Where("p.deleted = 0 AND p.tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(m.email LIKE ? OR m.nick_name LIKE ? OR p.id = ?)",
			"%"+keyword+"%", "%"+keyword+"%", keyword)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	profiles := make([]model.ResellerProfile, 0)
	pageQuery := q.Session(&gorm.Session{})
	pageQuery = web.ApplyOrder(pageQuery, web.OrdersFromParam(&param),
		web.OrderItem{Column: "p.id", Desc: false})
	pageQuery = web.Paginate(pageQuery, &param)
	if err := pageQuery.Scan(&profiles).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]gin.H, 0, len(profiles))
	for _, profile := range profiles {
		site, err := h.resellerSiteConfig(profile.Id)
		if err != nil {
			web.RespondError(c, err)
			return
		}
		configured := 0
		if site != nil {
			configured = 1
		}
		list = append(list, gin.H{
			"resellerId":       profile.Id,
			"memberId":         profile.MemberId,
			"memberEmail":      profile.MemberEmail,
			"memberNickName":   profile.MemberNickName,
			"profileStatus":    profile.Status,
			"settlementStatus": profile.SettlementStatus,
			"configured":       configured,
			"siteConfig":       site,
		})
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// ResellerAdminSiteConfigGet implements GET /api/reseller/admin/site-configs/:resellerId.
func (h *Handler) ResellerAdminSiteConfigGet(c *gin.Context) {
	id, err := strconvAtoi(c.Param("resellerId"))
	if err != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	profile, err := h.resellerAdminProfileByID(c, id)
	if err != nil || profile == nil {
		web.WriteFail(c, "分销商不存在")
		return
	}
	site, err := h.resellerSiteConfig(id)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if site == nil {
		site = &model.ResellerSiteConfig{ResellerId: id}
	}
	web.WriteOK(c, site)
}

// ResellerAdminSiteConfigSave implements PUT /api/reseller/admin/site-configs/:resellerId.
func (h *Handler) ResellerAdminSiteConfigSave(c *gin.Context) {
	if _, err := web.RequireUserID(c); err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("resellerId"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	profile, err := h.resellerAdminProfileByID(c, id)
	if err != nil || profile == nil {
		web.WriteFail(c, "分销商不存在")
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
	site := &model.ResellerSiteConfig{
		ResellerId:          id,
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
		TenantId:            web.Ptr(2),
		Deleted:             web.Ptr(0),
	}
	if profile.TenantId != nil {
		site.TenantId = profile.TenantId
	}
	if err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		return upsertResellerSiteConfig(tx, site)
	}); err != nil {
		web.RespondError(c, err)
		return
	}
	saved, _ := h.resellerSiteConfig(id)
	web.WriteOKMessage(c, "保存成功", saved)
}

// ResellerAdminSiteConfigReset implements DELETE /api/reseller/admin/site-configs/:resellerId.
func (h *Handler) ResellerAdminSiteConfigReset(c *gin.Context) {
	if _, err := web.RequireUserID(c); err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("resellerId"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	profile, err := h.resellerAdminProfileByID(c, id)
	if err != nil || profile == nil {
		web.WriteFail(c, "分销商不存在")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_site_config").
		Where("reseller_id = ? AND deleted = 0", id).
		Updates(map[string]any{"deleted": 1, "update_time": model.Now()}).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "已重置站点配置", nil)
}

type resellerAdminProfileOption struct {
	ResellerId     int     `json:"resellerId"`
	MemberId       int     `json:"memberId"`
	Status         *string `json:"status"`
	MemberEmail    *string `json:"memberEmail"`
	MemberNickName *string `json:"memberNickName"`
}

// ResellerAdminProductProfiles implements GET /api/reseller/admin/product-settings/profiles.
func (h *Handler) ResellerAdminProductProfiles(c *gin.Context) {
	tenant := web.TenantOrDefault(c, 2)
	q := h.Svc.Store.DB.Table("sys_reseller_profile p").
		Select("p.id AS reseller_id, p.member_id, p.status, m.email AS member_email, m.nick_name AS member_nick_name").
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Where("p.deleted = 0 AND p.tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(m.email LIKE ? OR m.nick_name LIKE ? OR p.id = ?)",
			"%"+keyword+"%", "%"+keyword+"%", keyword)
	}
	rows := make([]resellerAdminProfileOption, 0)
	if err := q.Order("p.id ASC").Scan(&rows).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, rows)
}

// ResellerAdminProductRows implements GET /api/reseller/admin/product-settings/products.
func (h *Handler) ResellerAdminProductRows(c *gin.Context) {
	resellerID := resellerIntQuery(c, "resellerId")
	if resellerID <= 0 {
		web.WriteOK(c, web.PageResult{List: []resellerProductRow{}, Count: 0})
		return
	}
	profile, err := h.resellerAdminProfileByID(c, resellerID)
	if err != nil || profile == nil {
		web.WriteFail(c, "分销商不存在")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	if profile.TenantId != nil {
		tenant = *profile.TenantId
	}
	param := parseBaseParam(c)
	rows, total, err := h.resellerProductRows(resellerID, tenant, param, c.Query("keyword"), resellerIntQuery(c, "classifyId"))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: rows, Count: total})
}

type resellerAdminProductSaveRequest struct {
	ResellerId int `json:"resellerId"`
	resellerProductSettingsSaveRequest
}

// ResellerAdminProductSettingsSave implements POST /api/reseller/admin/product-settings.
func (h *Handler) ResellerAdminProductSettingsSave(c *gin.Context) {
	if _, err := web.RequireUserID(c); err != nil {
		web.RespondError(c, err)
		return
	}
	var req resellerAdminProductSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	profile, err := h.resellerAdminProfileByID(c, req.ResellerId)
	if err != nil || profile == nil {
		web.WriteFail(c, "分销商不存在")
		return
	}
	if err := h.saveResellerProductSettings(profile, req.resellerProductSettingsSaveRequest); err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "保存成功", nil)
}

// ResellerAdminProductSettingsDelete implements DELETE /api/reseller/admin/product-settings/:id.
func (h *Handler) ResellerAdminProductSettingsDelete(c *gin.Context) {
	if _, err := web.RequireUserID(c); err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("id"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	if err := h.Svc.Store.DB.Table("sys_reseller_product_setting").
		Where("id = ? AND deleted = 0 AND tenant_id = ?", id, web.TenantOrDefault(c, 2)).
		Updates(map[string]any{"deleted": 1, "update_time": model.Now()}).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "删除成功", nil)
}

// ResellerAdminLedger implements GET /api/reseller/admin/ledger.
func (h *Handler) ResellerAdminLedger(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	q := h.Svc.Store.DB.Table("sys_reseller_ledger_entry l").
		Select(`l.*, m.email AS member_email, m.nick_name AS member_nick_name, s.domain AS domain`).
		Joins("JOIN sys_reseller_profile p ON p.id = l.reseller_id").
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Joins("LEFT JOIN sys_reseller_order_snapshot s ON s.order_id = l.order_id").
		Where("l.deleted = 0 AND l.tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(m.email LIKE ? OR m.nick_name LIKE ? OR l.reseller_id = ? OR l.order_id LIKE ?)",
			"%"+keyword+"%", "%"+keyword+"%", keyword, "%"+keyword+"%")
	}
	if value := strings.TrimSpace(c.Query("type")); value != "" {
		q = q.Where("l.type = ?", value)
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		q = q.Where("l.status = ?", value)
	}
	if value := strings.TrimSpace(c.Query("orderId")); value != "" {
		q = q.Where("l.order_id LIKE ?", "%"+value+"%")
	}
	if resellerID := resellerIntQuery(c, "resellerId"); resellerID > 0 {
		q = q.Where("l.reseller_id = ?", resellerID)
	}
	if raw := strings.TrimSpace(c.Query("createTimeStart")); raw != "" {
		q = q.Where("l.create_time >= ?", raw)
	}
	if raw := strings.TrimSpace(c.Query("createTimeEnd")); raw != "" {
		q = q.Where("l.create_time <= ?", raw)
	}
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

// ResellerAdminBalances implements GET /api/reseller/admin/balances.
func (h *Handler) ResellerAdminBalances(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	q := h.Svc.Store.DB.Table("sys_reseller_balance_account b").
		Select(`b.*, m.email AS member_email, m.nick_name AS member_nick_name`).
		Joins("JOIN sys_reseller_profile p ON p.id = b.reseller_id").
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Where("b.deleted = 0 AND b.tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(m.email LIKE ? OR m.nick_name LIKE ? OR b.reseller_id = ?)",
			"%"+keyword+"%", "%"+keyword+"%", keyword)
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		q = q.Where("b.status = ?", value)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.ResellerBalanceAccount, 0)
	pageQuery := q.Session(&gorm.Session{})
	pageQuery = web.ApplyOrder(pageQuery, web.OrdersFromParam(&param),
		web.OrderItem{Column: "b.id", Desc: true})
	pageQuery = web.Paginate(pageQuery, &param)
	if err := pageQuery.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// ResellerAdminWithdraws implements GET /api/reseller/admin/withdraws.
func (h *Handler) ResellerAdminWithdraws(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	q := h.Svc.Store.DB.Table("sys_reseller_withdraw_request w").
		Select(`w.*, m.email AS member_email, m.nick_name AS member_nick_name`).
		Joins("JOIN sys_reseller_profile p ON p.id = w.reseller_id").
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Where("w.deleted = 0 AND w.tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		q = q.Where("(m.email LIKE ? OR m.nick_name LIKE ? OR w.reseller_id = ?)",
			"%"+keyword+"%", "%"+keyword+"%", keyword)
	}
	if value := strings.TrimSpace(c.Query("status")); value != "" {
		q = q.Where("w.status = ?", value)
	}
	if value := strings.TrimSpace(c.Query("channel")); value != "" {
		q = q.Where("w.channel = ?", value)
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

func (h *Handler) adminWithdrawAction(c *gin.Context, action string) {
	adminID, err := web.RequireUserID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("id"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	var param struct {
		Reason *string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&param)
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var request model.ResellerWithdrawRequest
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted = 0 AND tenant_id = ?", id, web.TenantOrDefault(c, 2)).
			Take(&request).Error; err != nil {
			return web.NewBusiness("提现申请不存在")
		}
		if model.StringValue(request.Status) != resellerWithdrawPending {
			return web.NewBusiness("该申请已处理")
		}
		now := model.Now()
		status := resellerWithdrawPaid
		ledgerStatus := resellerLedgerWithdrawn
		rejectReason := ""
		if action == "reject" {
			status = resellerWithdrawRejected
			ledgerStatus = resellerLedgerAvailable
			rejectReason = strings.TrimSpace(model.StringValue(param.Reason))
			if rejectReason == "" {
				return web.NewBusiness("请填写拒绝原因")
			}
		}
		updates := map[string]any{
			"status": status, "processed_by": adminID, "processed_at": now,
			"reject_reason": rejectReason, "update_time": now,
		}
		if err := tx.Table("sys_reseller_withdraw_request").Where("id = ?", id).
			Updates(updates).Error; err != nil {
			return err
		}
		ledgerUpdates := map[string]any{"status": ledgerStatus, "update_time": now}
		if action == "reject" {
			ledgerUpdates["withdraw_request_id"] = nil
		}
		if err := tx.Table("sys_reseller_ledger_entry").
			Where("withdraw_request_id = ? AND status = ? AND deleted = 0", id, resellerLedgerLocked).
			Updates(ledgerUpdates).Error; err != nil {
			return err
		}
		return refreshResellerBalanceTx(tx, request.ResellerId)
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "操作成功", nil)
}

// ResellerAdminWithdrawPay implements POST /api/reseller/admin/withdraws/:id/pay.
func (h *Handler) ResellerAdminWithdrawPay(c *gin.Context) { h.adminWithdrawAction(c, "pay") }

// ResellerAdminWithdrawReject implements POST /api/reseller/admin/withdraws/:id/reject.
func (h *Handler) ResellerAdminWithdrawReject(c *gin.Context) { h.adminWithdrawAction(c, "reject") }
