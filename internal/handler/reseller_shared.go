package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// Reseller lifecycle statuses are stored as strings to keep the state machine
// explicit and match the dujiao-next reseller domain.
const (
	resellerProfilePending  = "pending_review"
	resellerProfileActive   = "active"
	resellerProfileRejected = "rejected"
	resellerProfileDisabled = "disabled"

	resellerSettlementNormal = "normal"
	resellerSettlementFrozen = "frozen"

	resellerDomainSubdomain = "subdomain"
	resellerDomainCustom    = "custom"

	resellerDomainPendingReview = "pending_review"
	resellerDomainActive        = "active"
	resellerDomainDisabled      = "disabled"

	resellerVerifyPending  = "pending"
	resellerVerifyVerified = "verified"
	resellerVerifyFailed   = "failed"

	resellerPricingInherit     = "inherit"
	resellerPricingMarkup      = "markup_percent"
	resellerPricingFixedMarkup = "fixed_markup"
	resellerPricingFixedPrice  = "fixed_price"

	resellerLedgerOrderProfit  = "order_profit"
	resellerLedgerRefundDeduct = "refund_deduct"
	resellerLedgerWithdrawLock = "withdraw_lock"
	resellerLedgerWithdrawPaid = "withdraw_paid"

	resellerLedgerPending   = "pending_confirm"
	resellerLedgerAvailable = "available"
	resellerLedgerLocked    = "locked"
	resellerLedgerWithdrawn = "withdrawn"
	resellerLedgerCanceled  = "canceled"

	resellerWithdrawPending  = "pending"
	resellerWithdrawRejected = "rejected"
	resellerWithdrawPaid     = "paid"

	resellerBalanceNormal       = "normal"
	resellerBalanceNegative     = "negative_balance"
	resellerBalanceFrozenReview = "frozen_review"
	resellerBalanceDisabled     = "disabled"

	resellerProfitOwner = "self_dealing_owner"
)

var (
	resellerHostPattern  = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)
	resellerLabelPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	resellerColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

type resellerContext struct {
	Domain  model.ResellerDomain
	Profile model.ResellerProfile
}

func (ctx *resellerContext) active() bool {
	return ctx != nil && model.StringValue(ctx.Profile.Status) == resellerProfileActive
}

// normalizeResellerHost lowercases a request host, strips a port and a trailing
// dot. Invalid values become "".
func normalizeResellerHost(raw string) string {
	host := strings.TrimSpace(strings.ToLower(raw))
	if host == "" {
		return ""
	}
	if strings.HasPrefix(host, "[") {
		if parsed, _, err := net.SplitHostPort(host); err == nil {
			host = strings.Trim(parsed, "[]")
		}
	} else if parsed, _, err := net.SplitHostPort(host); err == nil {
		host = parsed
	}
	host = strings.TrimSuffix(host, ".")
	host = strings.Trim(host, "[]")
	return host
}

// requestSiteHost returns the storefront host. Browser calls send X-Site-Host
// because the API itself usually lives on a different host. Server-side calls
// fall back to X-Forwarded-Host (when trusted) and the request Host.
func (h *Handler) requestSiteHost(c *gin.Context) string {
	if value := c.GetHeader("X-Site-Host"); strings.TrimSpace(value) != "" {
		return normalizeResellerHost(value)
	}
	if h.Cfg != nil && h.Cfg.App.TrustProxyHeaders {
		if value := c.GetHeader("X-Forwarded-Host"); strings.TrimSpace(value) != "" {
			return normalizeResellerHost(strings.Split(value, ",")[0])
		}
	}
	return normalizeResellerHost(c.Request.Host)
}

func (h *Handler) isMainResellerHost(host string) bool {
	if host == "" {
		return true
	}
	if h.Cfg == nil {
		return false
	}
	for _, mainHost := range h.Cfg.Reseller.MainHosts {
		if host == normalizeResellerHost(mainHost) {
			return true
		}
	}
	return false
}

// resolveReseller returns the reseller tenant bound to the storefront host.
// Unknown hosts return nil so the main site continues to work unchanged.
func (h *Handler) resolveReseller(c *gin.Context) (*resellerContext, error) {
	if h.Cfg == nil || !h.Cfg.Reseller.Enabled || !h.featureFlags().Reseller {
		return nil, nil
	}
	host := h.requestSiteHost(c)
	if host == "" || h.isMainResellerHost(host) {
		return nil, nil
	}
	tenant := web.TenantOrDefault(c, 2)
	var domain model.ResellerDomain
	err := h.Svc.Store.DB.Where(`domain = ? AND status = ? AND verification_status = ? AND deleted = 0 AND tenant_id = ?`,
		host, resellerDomainActive, resellerVerifyVerified, tenant).
		Take(&domain).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	profile, err := h.resellerProfileByID(domain.ResellerId)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, nil
	}
	return &resellerContext{Domain: domain, Profile: *profile}, nil
}

func (h *Handler) resellerProfileByID(id int) (*model.ResellerProfile, error) {
	if id <= 0 {
		return nil, nil
	}
	var profile model.ResellerProfile
	err := h.Svc.Store.DB.Where("id = ? AND deleted = 0", id).Take(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (h *Handler) resellerProfileByMember(memberID int) (*model.ResellerProfile, error) {
	if memberID <= 0 {
		return nil, nil
	}
	var profile model.ResellerProfile
	err := h.Svc.Store.DB.Where("member_id = ? AND deleted = 0", memberID).Take(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (h *Handler) resellerSiteConfig(resellerID int) (*model.ResellerSiteConfig, error) {
	if resellerID <= 0 {
		return nil, nil
	}
	var cfg model.ResellerSiteConfig
	err := h.Svc.Store.DB.Where("reseller_id = ? AND deleted = 0", resellerID).Take(&cfg).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// upsertResellerSiteConfig writes one config row per reseller.
func upsertResellerSiteConfig(tx *gorm.DB, cfg *model.ResellerSiteConfig) error {
	now := model.Now()
	cfg.UpdateTime = now
	if cfg.CreateTime == nil {
		cfg.CreateTime = now
	}
	return tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "reseller_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"site_name", "logo", "favicon", "announcement_enabled",
			"announcement_title", "announcement_content", "urgent_message",
			"seo_keywords", "seo_description", "introduction",
			"support_config", "work_time_config", "footer_links", "nav_config",
			"theme_color", "store_service_config", "deleted", "update_time",
		}),
	}).Table("sys_reseller_site_config").Create(cfg).Error
}

// resellerRule is the resolved pricing rule for one product/category.
type resellerRule struct {
	Mode              string
	Source            string
	SettingID         *int
	MarkupPercent     decimal.Decimal
	FixedMarkupAmount decimal.Decimal
	FixedPriceAmount  decimal.Decimal
}

func applyResellerRule(setting *model.ResellerProductSetting, source string, base decimal.Decimal) (decimal.Decimal, resellerRule, error) {
	mode := strings.TrimSpace(model.StringValue(setting.PricingMode))
	if mode == "" {
		mode = resellerPricingInherit
	}
	rule := resellerRule{
		Mode:              mode,
		Source:            source,
		MarkupPercent:     model.DecimalValue(setting.MarkupPercent).Round(2),
		FixedMarkupAmount: model.DecimalValue(setting.FixedMarkupAmount).Round(2),
		FixedPriceAmount:  model.DecimalValue(setting.FixedPriceAmount).Round(2),
	}
	id := setting.Id
	rule.SettingID = &id
	switch mode {
	case resellerPricingMarkup:
		return resellerApplyMarkupPercent(base, rule.MarkupPercent), rule, nil
	case resellerPricingFixedMarkup:
		return base.Add(rule.FixedMarkupAmount).Round(2), rule, nil
	case resellerPricingFixedPrice:
		return rule.FixedPriceAmount.Round(2), rule, nil
	case resellerPricingInherit:
		return base.Round(2), rule, nil
	default:
		return decimal.Zero, rule, web.NewBusiness("分销定价模式不正确")
	}
}

func resellerApplyMarkupPercent(base, percent decimal.Decimal) decimal.Decimal {
	return base.Mul(decimal.NewFromInt(100).Add(percent)).Div(decimal.NewFromInt(100)).Round(2)
}

// resolveResellerUnit applies SKU setting → product setting → profile
// default markup → base price, matching dujiao-next's priority.
func resolveResellerUnit(profile *model.ResellerProfile,
	productSetting *model.ResellerProductSetting,
	skuSetting *model.ResellerProductSetting,
	base decimal.Decimal) (decimal.Decimal, resellerRule, error) {
	base = base.Round(2)
	if skuSetting != nil && strings.TrimSpace(model.StringValue(skuSetting.PricingMode)) != resellerPricingInherit &&
		strings.TrimSpace(model.StringValue(skuSetting.PricingMode)) != "" {
		return applyResellerRule(skuSetting, "sku", base)
	}
	if productSetting != nil && strings.TrimSpace(model.StringValue(productSetting.PricingMode)) != resellerPricingInherit &&
		strings.TrimSpace(model.StringValue(productSetting.PricingMode)) != "" {
		return applyResellerRule(productSetting, "product", base)
	}
	if profile != nil && model.DecimalValue(profile.DefaultMarkupPercent).GreaterThan(decimal.Zero) {
		percent := model.DecimalValue(profile.DefaultMarkupPercent).Round(2)
		rule := resellerRule{
			Mode:          resellerPricingMarkup,
			Source:        "profile",
			MarkupPercent: percent,
		}
		return resellerApplyMarkupPercent(base, percent), rule, nil
	}
	return base, resellerRule{Mode: resellerPricingInherit, Source: "inherit"}, nil
}

// validateResellerUnit rejects prices below base/cost and markups above the
// profile cap. It is used both when saving settings and when creating orders.
func validateResellerUnit(profile *model.ResellerProfile, base, cost, unit decimal.Decimal) error {
	unit = unit.Round(2)
	base = base.Round(2)
	if unit.LessThanOrEqual(decimal.Zero) || unit.LessThan(base) {
		return web.NewBusiness("分销价不能低于平台价")
	}
	if cost.GreaterThan(decimal.Zero) && unit.LessThan(cost.Round(2)) {
		return web.NewBusiness("分销价不能低于成本价")
	}
	if profile != nil && base.GreaterThan(decimal.Zero) {
		maxMarkup := model.DecimalValue(profile.MaxMarkupPercent).Round(4)
		if maxMarkup.GreaterThan(decimal.Zero) {
			implicit := unit.Sub(base).Div(base).Mul(decimal.NewFromInt(100)).Round(4)
			if implicit.GreaterThan(maxMarkup) {
				return web.NewBusiness("分销加价超过上限")
			}
		}
	}
	return nil
}

// settingIndex splits product-level and SKU-level settings. Negative sku_id
// rows are quarantined legacy settings and are intentionally ignored.
func settingIndex(settings []model.ResellerProductSetting) (map[int]*model.ResellerProductSetting, map[string]*model.ResellerProductSetting) {
	byProduct := map[int]*model.ResellerProductSetting{}
	bySku := map[string]*model.ResellerProductSetting{}
	for i := range settings {
		row := settings[i]
		switch {
		case row.SkuId > 0:
			bySku[fmt.Sprintf("%d:%d", row.ProductId, row.SkuId)] = &row
		case row.SkuId == 0 && row.CategoryId == 0:
			byProduct[row.ProductId] = &row
		}
	}
	return byProduct, bySku
}

func (h *Handler) resellerSettingsForProducts(resellerID int, productIDs []int) (map[int][]model.ResellerProductSetting, error) {
	result := map[int][]model.ResellerProductSetting{}
	if resellerID <= 0 || len(productIDs) == 0 {
		return result, nil
	}
	var rows []model.ResellerProductSetting
	if err := h.Svc.Store.DB.Where("reseller_id = ? AND product_id IN ? AND deleted = 0", resellerID, productIDs).
		Order("product_id ASC, sku_id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ProductId] = append(result[row.ProductId], row)
	}
	return result, nil
}

// applyResellerPricingToProducts mutates SKU prices for a reseller storefront
// and filters unlisted or misconfigured SKUs.
func (h *Handler) applyResellerPricingToProducts(c *gin.Context, products []model.Product) ([]model.Product, error) {
	ctx, err := h.resolveReseller(c)
	if err != nil || ctx == nil || !ctx.active() {
		return products, err
	}
	if len(products) == 0 {
		return products, nil
	}
	productIDs := make([]int, 0, len(products))
	for i := range products {
		productIDs = append(productIDs, products[i].ProductId)
	}
	settingsByProduct, err := h.resellerSettingsForProducts(ctx.Profile.Id, productIDs)
	if err != nil {
		return nil, err
	}
	result := make([]model.Product, 0, len(products))
	for i := range products {
		product := products[i]
		rows := settingsByProduct[product.ProductId]
		productSettings, skuSettings := settingIndex(rows)
		productSetting := productSettings[product.ProductId]
		if productSetting != nil && model.IntValue(productSetting.IsListed) == 0 {
			continue
		}
		if len(product.SkuList) > 0 {
			visible := make([]model.ProductSku, 0, len(product.SkuList))
			for j := range product.SkuList {
				sku := product.SkuList[j]
				key := fmt.Sprintf("%d:%d", product.ProductId, sku.SkuId)
				skuSetting := skuSettings[key]
				if skuSetting != nil && model.IntValue(skuSetting.IsListed) == 0 {
					continue
				}
				base := model.DecimalValue(sku.Price).Round(2)
				unit, _, resolveErr := resolveResellerUnit(&ctx.Profile, productSetting, skuSetting, base)
				if resolveErr != nil {
					continue
				}
				cost := model.DecimalValue(sku.CostPrice)
				if validateErr := validateResellerUnit(&ctx.Profile, base, cost, unit); validateErr != nil {
					continue
				}
				sku.Price = model.Ptr(unit)
				sku.CostPrice = nil
				sku.AgentPrice = nil
				sku.WholesaleEnabled = web.Ptr(0)
				visible = append(visible, sku)
			}
			if len(visible) == 0 {
				continue
			}
			product.SkuList = visible
			finalizeProductSkuView(&product)
			product.WholesaleEnabled = web.Ptr(0)
		} else {
			base := model.DecimalValue(product.Price).Round(2)
			unit, _, resolveErr := resolveResellerUnit(&ctx.Profile, productSetting, nil, base)
			if resolveErr != nil {
				continue
			}
			cost := model.DecimalValue(product.CostPrice)
			if validateErr := validateResellerUnit(&ctx.Profile, base, cost, unit); validateErr != nil {
				continue
			}
			product.Price = model.Ptr(unit)
			product.CostPrice = nil
			product.WholesaleEnabled = web.Ptr(0)
		}
		product.ResellerSite = web.Ptr(1)
		result = append(result, product)
	}
	return result, nil
}

// resellerProfitFor calculates the unit price, totals and profit for one
// order line. It is shared by display, order create and product configuration.
func (h *Handler) resellerProfitFor(profile *model.ResellerProfile,
	product model.Product, sku *model.ProductSku,
	productSetting, skuSetting *model.ResellerProductSetting,
	quantity int) (baseUnit, unit, baseTotal, resellerTotal, profit decimal.Decimal, rule resellerRule, err error) {
	baseUnit = model.DecimalValue(product.Price).Round(2)
	cost := model.DecimalValue(product.CostPrice)
	if sku != nil {
		baseUnit = model.DecimalValue(sku.Price).Round(2)
		cost = model.DecimalValue(sku.CostPrice)
	}
	unit, rule, err = resolveResellerUnit(profile, productSetting, skuSetting, baseUnit)
	if err != nil {
		return
	}
	if err = validateResellerUnit(profile, baseUnit, cost, unit); err != nil {
		return
	}
	qty := decimal.NewFromInt(int64(quantity))
	baseTotal = baseUnit.Mul(qty).Round(2)
	resellerTotal = unit.Mul(qty).Round(2)
	profit = resellerTotal.Sub(baseTotal).Round(2)
	return
}

// refreshResellerBalanceTx recalculates the cached balance from ledger rows.
func refreshResellerBalanceTx(tx *gorm.DB, resellerID int) error {
	if resellerID <= 0 {
		return nil
	}
	var sums struct {
		Available decimal.Decimal `gorm:"column:available"`
		Locked    decimal.Decimal `gorm:"column:locked"`
	}
	if err := tx.Table("sys_reseller_ledger_entry").
		Select(`COALESCE(SUM(CASE WHEN status = ? THEN amount ELSE 0 END), 0) AS available,
			COALESCE(SUM(CASE WHEN status = ? THEN amount ELSE 0 END), 0) AS locked`,
			resellerLedgerAvailable, resellerLedgerLocked).
		Where("reseller_id = ? AND deleted = 0", resellerID).Scan(&sums).Error; err != nil {
		return err
	}
	available := sums.Available.Round(2)
	locked := sums.Locked.Round(2)
	negative := decimal.Zero
	status := resellerBalanceNormal
	if available.LessThan(decimal.Zero) {
		negative = available.Abs().Round(2)
		status = resellerBalanceNegative
	}
	var existing model.ResellerBalanceAccount
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("reseller_id = ? AND deleted = 0", resellerID).Take(&existing).Error
	now := model.Now()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		var lastID int
		_ = tx.Table("sys_reseller_ledger_entry").Select("COALESCE(MAX(id),0)").
			Where("reseller_id = ?", resellerID).Scan(&lastID).Error
		tenantID := 2
		var tenantRow struct {
			TenantId *int `gorm:"column:tenant_id"`
		}
		if err := tx.Table("sys_reseller_profile").Select("tenant_id").Where("id = ?", resellerID).
			Take(&tenantRow).Error; err == nil && tenantRow.TenantId != nil {
			tenantID = *tenantRow.TenantId
		}
		account := &model.ResellerBalanceAccount{
			ResellerId:        resellerID,
			Status:            web.Ptr(status),
			AvailableAmount:   &available,
			LockedAmount:      &locked,
			NegativeAmount:    &negative,
			LastLedgerEntryId: web.Ptr(lastID),
			CreateTime:        now,
			UpdateTime:        now,
			TenantId:          &tenantID,
			Deleted:           web.Ptr(0),
		}
		return tx.Table("sys_reseller_balance_account").Create(account).Error
	}
	if err != nil {
		return err
	}
	if model.StringValue(existing.Status) != resellerBalanceFrozenReview &&
		model.StringValue(existing.Status) != resellerBalanceDisabled {
		existing.Status = web.Ptr(status)
	}
	existing.AvailableAmount = &available
	existing.LockedAmount = &locked
	existing.NegativeAmount = &negative
	existing.UpdateTime = now
	return tx.Table("sys_reseller_balance_account").Where("id = ?", existing.Id).
		Updates(map[string]any{
			"status":           model.StringValue(existing.Status),
			"available_amount": available,
			"locked_amount":    locked,
			"negative_amount":  negative,
			"update_time":      now,
		}).Error
}

// createResellerLedgerTx inserts a ledger row idempotently.
func createResellerLedgerTx(tx *gorm.DB, entry *model.ResellerLedgerEntry) (bool, error) {
	if entry == nil {
		return false, nil
	}
	if entry.CreateTime == nil {
		entry.CreateTime = model.Now()
	}
	if entry.UpdateTime == nil {
		entry.UpdateTime = model.Now()
	}
	result := tx.Clauses(clause.OnConflict{DoNothing: true}).
		Table("sys_reseller_ledger_entry").Create(entry)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func marshalResellerJSON(value any) *string {
	data, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	text := string(data)
	return &text
}

func validResellerHost(host string) bool {
	return len(host) <= 253 && resellerHostPattern.MatchString(host)
}

func validResellerSubdomainLabel(label string) bool {
	return label != "" && len(label) <= 63 && resellerLabelPattern.MatchString(label)
}

func jsonTextValid(value *string) bool {
	raw := strings.TrimSpace(model.StringValue(value))
	if raw == "" {
		return true
	}
	var target any
	return json.Unmarshal([]byte(raw), &target) == nil
}

func parseDecimalValue(raw any) decimal.Decimal {
	switch value := raw.(type) {
	case string:
		parsed, err := decimal.NewFromString(strings.TrimSpace(value))
		if err == nil {
			return parsed
		}
	case float64:
		return decimal.NewFromFloat(value)
	case json.Number:
		parsed, err := decimal.NewFromString(value.String())
		if err == nil {
			return parsed
		}
	case int:
		return decimal.NewFromInt(int64(value))
	}
	return decimal.Zero
}

func resellerIntQuery(c *gin.Context, name string) int {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}

// currentResellerProfile loads the signed-in member's profile and returns a
// business error when the member has not applied yet.
func (h *Handler) currentResellerProfile(c *gin.Context) (*model.ResellerProfile, error) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		return nil, err
	}
	profile, err := h.resellerProfileByMember(memberID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, web.NewBusiness("您还没有开通分销商身份")
	}
	return profile, nil
}

func (h *Handler) requireActiveReseller(c *gin.Context) (*model.ResellerProfile, error) {
	profile, err := h.currentResellerProfile(c)
	if err != nil {
		return nil, err
	}
	if model.StringValue(profile.Status) != resellerProfileActive {
		return nil, web.NewBusiness("分销商身份未启用")
	}
	return profile, nil
}

func resellerSettlementAvailable(profile *model.ResellerProfile) bool {
	return profile != nil && model.StringValue(profile.SettlementStatus) != resellerSettlementFrozen
}

// resellerLedgerStatusLabel maps internal statuses to user-facing labels.
func resellerLedgerStatusLabel(status string) string {
	switch status {
	case resellerLedgerPending:
		return "待确认"
	case resellerLedgerAvailable:
		return "可用"
	case resellerLedgerLocked:
		return "提现锁定"
	case resellerLedgerWithdrawn:
		return "已提现"
	case resellerLedgerCanceled:
		return "已取消"
	}
	return status
}

func resellerTimeOrDefault(value *model.Timestamp) *model.Timestamp {
	if value != nil {
		return value
	}
	return model.Now()
}

func resellerAvailableAt(days int, now time.Time) *model.Timestamp {
	if days <= 0 {
		return model.NewTimestamp(now)
	}
	return model.NewTimestamp(now.AddDate(0, 0, days))
}
