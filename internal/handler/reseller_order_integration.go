package handler

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

type resellerOrderPricing struct {
	Total    decimal.Decimal
	Snapshot *model.ResellerOrderSnapshot
}

// resolveResellerOrderPricing applies the white-label price for one order line
// and prepares the snapshot. A nil result means the order is on the main site.
func (h *Handler) resolveResellerOrderPricing(c *gin.Context, memberID int,
	product *model.Product, sku *model.ProductSku, number int) (*resellerOrderPricing, error) {
	ctx, err := h.resolveReseller(c)
	if err != nil {
		return nil, err
	}
	if ctx == nil {
		return nil, nil
	}
	if !ctx.active() {
		return nil, web.NewBusiness("分销站点已停用")
	}
	if model.IntValue(product.Status) != 1 {
		return nil, web.NewBusiness("商品已下架")
	}
	if sku == nil || model.IntValue(sku.Status) != 1 {
		return nil, web.NewBusiness("商品规格已下架")
	}
	settings, err := h.resellerSettingsForProducts(ctx.Profile.Id, []int{product.ProductId})
	if err != nil {
		return nil, err
	}
	productSettings, skuSettings := settingIndex(settings[product.ProductId])
	productSetting := productSettings[product.ProductId]
	if productSetting != nil && model.IntValue(productSetting.IsListed) == 0 {
		return nil, web.NewBusiness("该商品在本店不可售")
	}
	skuSetting := skuSettings[fmt.Sprintf("%d:%d", product.ProductId, sku.SkuId)]
	if skuSetting != nil && model.IntValue(skuSetting.IsListed) == 0 {
		return nil, web.NewBusiness("该商品规格在本店不可售")
	}
	baseUnit, unit, baseTotal, resellerTotal, profit, rule, err := h.resellerProfitFor(
		&ctx.Profile, *product, sku, productSetting, skuSetting, number)
	if err != nil {
		return nil, err
	}
	eligible := 1
	blockReason := ""
	if memberID > 0 && memberID == ctx.Profile.MemberId {
		eligible = 0
		blockReason = resellerProfitOwner
	}
	quantity := number
	skuID := 0
	skuName := ""
	specText := ""
	if sku != nil {
		skuID = sku.SkuId
		skuName = model.StringValue(sku.Name)
		if sku.SpecText != nil {
			specText = *sku.SpecText
		}
	}
	pricingSnapshot := marshalResellerJSON(map[string]any{
		"product_id":            product.ProductId,
		"product_name":          model.StringValue(product.Name),
		"sku_id":                skuID,
		"sku_name":              skuName,
		"spec_text":             specText,
		"category_id":           skuID,
		"category_name":         skuName,
		"quantity":              quantity,
		"base_unit_amount":      baseUnit.StringFixed(2),
		"reseller_unit_amount":  unit.StringFixed(2),
		"base_total_amount":     baseTotal.StringFixed(2),
		"reseller_total_amount": resellerTotal.StringFixed(2),
		"profit_amount":         profit.StringFixed(2),
		"pricing_mode":          rule.Mode,
		"rule_source":           rule.Source,
	})
	riskSnapshot := marshalResellerJSON(map[string]any{
		"buyer_user_id":       memberID,
		"reseller_user_id":    ctx.Profile.MemberId,
		"profit_eligible":     eligible == 1,
		"profit_block_reason": blockReason,
		"self_dealing": map[string]any{
			"owner_match": eligible == 0,
		},
	})
	zero := decimal.Zero
	snapshot := &model.ResellerOrderSnapshot{
		ResellerId:         ctx.Profile.Id,
		Domain:             ctx.Domain.Domain,
		MemberId:           ctx.Profile.MemberId,
		BuyerMemberId:      memberID,
		ProductId:          product.ProductId,
		SkuId:              skuID,
		SpecSnapshot:       sku.SpecJson,
		Quantity:           quantity,
		BaseUnitAmount:     &baseUnit,
		ResellerUnitAmount: &unit,
		BaseAmount:         &baseTotal,
		ResellerAmount:     &resellerTotal,
		ProfitAmount:       &profit,
		ProfitEligible:     web.Ptr(eligible),
		ProfitBlockReason:  &blockReason,
		PricingMode:        web.Ptr(rule.Mode),
		RuleSource:         web.Ptr(rule.Source),
		SettingId:          rule.SettingID,
		PricingSnapshot:    pricingSnapshot,
		RiskSnapshot:       riskSnapshot,
		RefundDeducted:     &zero,
		TenantId:           web.Ptr(web.TenantOrDefault(c, 2)),
		Deleted:            web.Ptr(0),
		CreateTime:         model.Now(),
		UpdateTime:         model.Now(),
	}
	return &resellerOrderPricing{Total: resellerTotal, Snapshot: snapshot}, nil
}

// postResellerOrderProfitTx credits an eligible order profit inside the payment
// transaction. It is idempotent, so callbacks and manual fill-order retries are
// safe.
func (h *Handler) postResellerOrderProfitTx(tx *gorm.DB, order *model.Orders, now *model.Timestamp) error {
	if order == nil || order.OrderId == "" {
		return nil
	}
	var snapshot model.ResellerOrderSnapshot
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("order_id = ? AND deleted = 0", order.OrderId).Take(&snapshot).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if model.IntValue(snapshot.ProfitEligible) != 1 {
		return nil
	}
	profit := model.DecimalValue(snapshot.ProfitAmount).Round(2)
	if !profit.IsPositive() {
		return nil
	}
	confirmDays := 0
	if h.Cfg != nil {
		confirmDays = h.Cfg.Reseller.SettlementConfirmDays
	}
	status := resellerLedgerAvailable
	var availableAt *model.Timestamp
	if confirmDays > 0 {
		status = resellerLedgerPending
		availableAt = resellerAvailableAt(confirmDays, now.Time)
	} else {
		availableAt = now
	}
	orderID := order.OrderId
	key := "order_profit:" + order.OrderId
	metadata := marshalResellerJSON(map[string]any{
		"order_no":            order.OrderId,
		"reseller_domain":     snapshot.Domain,
		"snapshot_id":         snapshot.Id,
		"base_amount":         model.DecimalValue(snapshot.BaseAmount).StringFixed(2),
		"reseller_amount":     model.DecimalValue(snapshot.ResellerAmount).StringFixed(2),
		"profit_amount":       profit.StringFixed(2),
		"pricing_mode":        model.StringValue(snapshot.PricingMode),
		"profit_block_reason": model.StringValue(snapshot.ProfitBlockReason),
	})
	entry := &model.ResellerLedgerEntry{
		ResellerId:     snapshot.ResellerId,
		OrderId:        &orderID,
		Type:           web.Ptr(resellerLedgerOrderProfit),
		Amount:         &profit,
		Status:         web.Ptr(status),
		IdempotencyKey: &key,
		AvailableAt:    availableAt,
		Metadata:       metadata,
		TenantId:       order.TenantId,
		Deleted:        web.Ptr(0),
		CreateTime:     now,
		UpdateTime:     now,
	}
	created, err := createResellerLedgerTx(tx, entry)
	if err != nil {
		return err
	}
	if !created {
		return nil
	}
	return refreshResellerBalanceTx(tx, snapshot.ResellerId)
}

// postResellerRefundTx deducts reseller profit when an order is refunded. The
// deduction is proportional for partial refunds and capped at the credited
// profit. A still-pending profit row is reduced in place; otherwise a negative
// refund_deduct row is appended so an already-withdrawn profit becomes a
// negative balance.
func (h *Handler) postResellerRefundTx(tx *gorm.DB, order *model.Orders,
	refundAmount decimal.Decimal, fullRefund bool) error {
	if order == nil || order.OrderId == "" {
		return nil
	}
	var snapshot model.ResellerOrderSnapshot
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("order_id = ? AND deleted = 0", order.OrderId).Take(&snapshot).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if model.IntValue(snapshot.ProfitEligible) != 1 {
		return nil
	}
	profit := model.DecimalValue(snapshot.ProfitAmount).Round(2)
	deducted := model.DecimalValue(snapshot.RefundDeducted).Round(2)
	remaining := profit.Sub(deducted).Round(2)
	if !remaining.IsPositive() {
		return nil
	}
	delta := remaining
	if !fullRefund {
		orderAmount := model.DecimalValue(snapshot.ResellerAmount).Round(2)
		if !orderAmount.IsPositive() {
			orderAmount = model.DecimalValue(order.TotalAmount).Round(2)
		}
		if orderAmount.IsPositive() {
			delta = profit.Mul(refundAmount.Round(2)).Div(orderAmount).Round(2)
			if delta.GreaterThan(remaining) {
				delta = remaining
			}
		}
	}
	if !delta.IsPositive() {
		return nil
	}
	now := model.Now()
	orderID := order.OrderId
	profitKey := "order_profit:" + order.OrderId
	var profitEntry model.ResellerLedgerEntry
	err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("idempotency_key = ? AND deleted = 0", profitKey).Take(&profitEntry).Error
	if err == nil && model.StringValue(profitEntry.Status) == resellerLedgerPending {
		newAmount := model.DecimalValue(profitEntry.Amount).Sub(delta).Round(2)
		updates := map[string]any{"amount": newAmount, "update_time": now}
		if !newAmount.IsPositive() {
			updates["amount"] = decimal.Zero
			updates["status"] = resellerLedgerCanceled
		}
		if err := tx.Table("sys_reseller_ledger_entry").Where("id = ?", profitEntry.Id).
			Updates(updates).Error; err != nil {
			return err
		}
	} else {
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		cumulative := deducted.Add(delta).Round(2)
		key := fmt.Sprintf("order_refund:%s:%s", order.OrderId, cumulative.StringFixed(2))
		negative := delta.Neg()
		metadata := marshalResellerJSON(map[string]any{
			"order_no":          order.OrderId,
			"refund_amount":     refundAmount.Round(2).StringFixed(2),
			"deduct_amount":     delta.StringFixed(2),
			"cumulative_deduct": cumulative.StringFixed(2),
			"full_refund":       fullRefund,
		})
		entry := &model.ResellerLedgerEntry{
			ResellerId:     snapshot.ResellerId,
			OrderId:        &orderID,
			Type:           web.Ptr(resellerLedgerRefundDeduct),
			Amount:         &negative,
			Status:         web.Ptr(resellerLedgerAvailable),
			IdempotencyKey: &key,
			Metadata:       metadata,
			Remark:         web.Ptr("订单退款扣减"),
			TenantId:       order.TenantId,
			Deleted:        web.Ptr(0),
			CreateTime:     now,
			UpdateTime:     now,
		}
		if _, err := createResellerLedgerTx(tx, entry); err != nil {
			return err
		}
	}
	if err := tx.Table("sys_reseller_order_snapshot").Where("id = ?", snapshot.Id).
		Updates(map[string]any{
			"refund_deducted": deducted.Add(delta).Round(2),
			"update_time":     now,
		}).Error; err != nil {
		return err
	}
	return refreshResellerBalanceTx(tx, snapshot.ResellerId)
}
