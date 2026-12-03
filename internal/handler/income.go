package handler

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/idgen"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

type CreateRechargeParam struct {
	Money       *decimal.Decimal `json:"money"`
	PaymentType *string          `json:"paymentType"`
}

type TransferMoneyParam struct {
	Money *decimal.Decimal `json:"money"`
}

type CreateWithdrawParam struct {
	WithdrawType *string          `json:"withdrawType"`
	Account      *string          `json:"account"`
	Username     *string          `json:"username"`
	Money        *decimal.Decimal `json:"money"`
	Status       *int             `json:"status"`
	Summary      *string          `json:"summary"`
	Remark       *string          `json:"remark"`
}

// memberPage is a typed member-owned list used by my-page endpoints.
func (h *Handler) memberPage(c *gin.Context, table, memberColumn string, extra func(*gorm.DB) *gorm.DB) (web.PageResult, error) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		return web.PageResult{}, err
	}
	param := parseBaseParam(c)
	return h.Svc.EntityPageWith(c, table, param, func(db *gorm.DB) *gorm.DB {
		db = db.Where(memberColumn+" = ?", memberID)
		if extra != nil {
			db = extra(db)
		}
		return db
	})
}

// RechargeMyPage implements GET /api/income/recharge-record/my-page.
func (h *Handler) RechargeMyPage(c *gin.Context) {
	result, err := h.memberPage(c, "sys_recharge_record", "member_id", func(db *gorm.DB) *gorm.DB {
		if v := strings.TrimSpace(c.Query("paymentType")); v != "" {
			db = db.Where("payment_type LIKE ?", "%"+v+"%")
		}
		if v, ok := parseIntQuery(c, "status"); ok {
			db = db.Where("status = ?", v)
		}
		return db
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, result)
}

// MoneyRecordMyPage implements GET /api/income/money-record/my-page.
func (h *Handler) MoneyRecordMyPage(c *gin.Context) {
	result, err := h.memberPage(c, "sys_money_record", "member_id", nil)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, result)
}

// RebateRecordMyPage implements GET /api/member/rebate-record/my-page. It
// joins both members so the storefront can display the lower member's email and
// the current member's email without exposing another member's records.
func (h *Handler) RebateRecordMyPage(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	base := h.Svc.Store.DB.Table("sys_rebate_record a").
		Select("a.*, lower_member.email AS lower_email, upper_member.email AS superior_email").
		Joins("LEFT JOIN sys_member lower_member ON lower_member.id = a.lower_member_id").
		Joins("LEFT JOIN sys_member upper_member ON upper_member.id = a.member_id").
		Where("a.member_id = ? AND a.tenant_id = ?", memberID, tenant)
	if v, ok := parseIntQuery(c, "status"); ok {
		base = base.Where("a.status = ?", v)
	}
	for _, field := range []string{"productName", "lowerNickName"} {
		if value := strings.TrimSpace(c.Query(field)); value != "" {
			base = base.Where("a."+web.ToSnake(field)+" LIKE ?", "%"+value+"%")
		}
	}
	if value := strings.TrimSpace(c.Query("orderId")); value != "" {
		base = base.Where("a.order_id = ?", value)
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.RebateRecord, 0)
	q := web.ApplyOrder(base.Session(&gorm.Session{}),
		web.QualifyOrders(web.OrdersFromParam(&param), "a"),
		web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &param)
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// WithdrawRecordMyPage implements GET /api/member/withdraw-record/my-page.
func (h *Handler) WithdrawRecordMyPage(c *gin.Context) {
	result, err := h.memberPage(c, "sys_withdraw_record", "member_id", nil)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, result)
}

// RechargeCreate implements POST /api/income/recharge-record/create.
func (h *Handler) RechargeCreate(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var param CreateRechargeParam
	if err := c.ShouldBindJSON(&param); err != nil || param.Money == nil || param.PaymentType == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	var payConfig model.PayConfig
	if err := h.Svc.Store.DB.Where("driver = ? AND status = 1 AND is_balance = 1 AND tenant_id = ?",
		*param.PaymentType, tenant).Take(&payConfig).Error; err != nil {
		web.WriteFail(c, "支付方式不存在")
		return
	}
	minLimit := decimal.NewFromInt(1)
	if payConfig.MinLimit != nil {
		minLimit = *payConfig.MinLimit
	}
	maxLimit := decimal.NewFromInt(10000)
	if payConfig.MaxLimit != nil {
		maxLimit = *payConfig.MaxLimit
	}
	if param.Money.LessThan(minLimit) {
		web.WriteFail(c, "充值金额不能小于"+minLimit.String())
		return
	}
	if param.Money.GreaterThan(maxLimit) {
		web.WriteFail(c, "充值金额不能大于"+maxLimit.String())
		return
	}
	record := &model.RechargeRecord{
		RechargeId: idgen.NextID(), Status: web.Ptr(0), Name: web.Ptr("在线余额充值"),
		MemberId: web.Ptr(memberID), PaymentType: param.PaymentType, TotalAmount: param.Money,
		CreateTime: model.Now(), UpdateTime: model.Now(), TenantId: web.Ptr(tenant),
	}
	if err := h.Svc.Store.DB.Table("sys_recharge_record").Create(record).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	url, err := h.createPaymentURL(&payConfig, param.Money.String(), fmt.Sprint(record.RechargeId),
		"在线余额充值", fmt.Sprint(memberID), "recharge")
	if err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	id := fmt.Sprint(record.RechargeId)
	web.WriteOK(c, PaymentResult{
		OrderID: &id, TotalAmount: param.Money, PaymentType: param.PaymentType,
		PaymentMsg: web.Ptr("订单创建成功"), PaymentURL: &url,
	})
}

// RechargeCheck implements GET /api/income/recharge-record/check/{rechargeRecordId}.
func (h *Handler) RechargeCheck(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var count int64
	h.Svc.Store.DB.Table("sys_recharge_record").
		Where("recharge_id = ? AND member_id = ? AND status <> 0", c.Param("rechargeRecordId"), memberID).Count(&count)
	if count > 0 {
		web.WriteOKMessage(c, "订单支付完成", nil)
		return
	}
	web.WriteFail(c, "等待完成支付")
}

// RechargeClearUnpaid implements DELETE /api/income/recharge-record/clearUnpaid.
func (h *Handler) RechargeClearUnpaid(c *gin.Context) {
	if err := h.Svc.Store.DB.Table("sys_recharge_record").
		Where("status = 0 AND tenant_id = ?", web.TenantOrDefault(c, 2)).Delete(nil).Error; err != nil {
		web.WriteFail(c, "清理失败")
		return
	}
	web.WriteOKMessage(c, "成功清理未支付订单", nil)
}

// WithdrawCreate implements POST /api/member/withdraw-record/createWithdraw.
// The amount is optional for backward compatibility: when omitted the full
// available rebate balance is withdrawn. All balance reads and writes happen
// under a row lock inside one transaction.
func (h *Handler) WithdrawCreate(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var param CreateWithdrawParam
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	withdrawType := strings.TrimSpace(model.StringValue(param.WithdrawType))
	account := strings.TrimSpace(model.StringValue(param.Account))
	username := strings.TrimSpace(model.StringValue(param.Username))
	if withdrawType == "" || account == "" {
		web.WriteFail(c, "请填写完整的提现信息")
		return
	}
	if withdrawType == "alipay" && username == "" {
		web.WriteFail(c, "请填写支付宝姓名")
		return
	}
	setting, err := h.storeSetting()
	if err != nil || setting == nil {
		web.WriteFail(c, "未知异常，请联系管理员解决！")
		return
	}
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var member model.Member
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted = 0 AND tenant_id = ?", memberID, tenant).Take(&member).Error; err != nil {
			return err
		}
		if member.State != nil && *member.State != 0 {
			return web.NewBusiness("账号状态异常，无法提现")
		}
		available := model.DecimalValue(member.RebateAmount).Round(2)
		amount := available
		if param.Money != nil {
			amount = param.Money.Round(2)
		}
		if !amount.IsPositive() {
			return web.NewBusiness("提现金额必须大于0")
		}
		if amount.GreaterThan(available) {
			return web.NewBusiness("提现金额不能超过可用积分")
		}
		if setting.MinWithdrawAmount != nil && amount.LessThan(*setting.MinWithdrawAmount) {
			return web.NewBusiness("积分不足" + setting.MinWithdrawAmount.String() + "、无法提现。")
		}
		ratio := decimal.NewFromInt(int64(model.IntValue(setting.WithdrawRatio)))
		fee := amount.Mul(ratio).Div(decimal.NewFromInt(100)).Round(2)
		actual := amount.Sub(fee)
		if actual.IsNegative() {
			return web.NewBusiness("提现手续费配置异常")
		}
		record := &model.WithdrawRecord{
			WithdrawType: param.WithdrawType, Account: param.Account, Username: param.Username,
			WithdrawFee: &fee, ActualMoney: &actual, Money: &amount,
			MemberId: web.Ptr(memberID), Status: web.Ptr(0), Summary: web.Ptr("佣金提现"),
			CreateTime: model.Now(), UpdateTime: model.Now(), TenantId: member.TenantId,
		}
		if param.Remark != nil {
			record.Remark = param.Remark
		}
		if err := tx.Table("sys_withdraw_record").Create(record).Error; err != nil {
			return err
		}
		result := tx.Table("sys_member").
			Where("id = ? AND deleted = 0 AND tenant_id = ? AND rebate_amount >= ?", memberID, tenant, amount).
			Updates(map[string]any{
				"rebate_amount": gorm.Expr("rebate_amount - ?", amount),
				"update_time":   time.Now().In(model.Location()),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return web.NewBusiness("积分余额已变化，请重试")
		}
		return nil
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, "提交提现成功")
}

// WithdrawTransfer implements POST /api/member/withdraw-record/transferMoney.
// It converts rebate points into spendable balance and rejects non-positive
// amounts. The member row is locked and the balance update is conditional to
// make concurrent requests safe.
func (h *Handler) WithdrawTransfer(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var param TransferMoneyParam
	if err := c.ShouldBindJSON(&param); err != nil || param.Money == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	amount := param.Money.Round(2)
	if !amount.IsPositive() {
		web.WriteFail(c, "划转积分必须大于0")
		return
	}
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var member model.Member
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND deleted = 0 AND tenant_id = ?", memberID, tenant).Take(&member).Error; err != nil {
			return err
		}
		if member.State != nil && *member.State != 0 {
			return web.NewBusiness("账号状态异常，无法划转")
		}
		if model.DecimalValue(member.RebateAmount).LessThan(amount) {
			return web.NewBusiness("您输入的金额不满足划转要求、请核对后再试!")
		}
		result := tx.Table("sys_member").
			Where("id = ? AND deleted = 0 AND tenant_id = ? AND rebate_amount >= ?", memberID, tenant, amount).
			Updates(map[string]any{
				"balance":       gorm.Expr("balance + ?", amount),
				"rebate_amount": gorm.Expr("rebate_amount - ?", amount),
				"update_time":   time.Now().In(model.Location()),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return web.NewBusiness("积分余额已变化，请重试")
		}
		withdraw := &model.WithdrawRecord{
			WithdrawType: web.Ptr("划转"), WithdrawFee: web.Ptr(decimal.Zero),
			ActualMoney: &amount, Account: web.Ptr("金币账户"), Money: &amount,
			MemberId: web.Ptr(memberID), Status: web.Ptr(1), Summary: web.Ptr("积分转金币"),
			CreateTime: model.Now(), UpdateTime: model.Now(), TenantId: member.TenantId,
		}
		if err := tx.Table("sys_withdraw_record").Create(withdraw).Error; err != nil {
			return err
		}
		recharge := &model.RechargeRecord{
			RechargeId: idgen.NextID(), Status: web.Ptr(4), Name: web.Ptr("积分转金币"),
			MemberId: web.Ptr(memberID), PaymentType: web.Ptr("balance"), TotalAmount: &amount,
			CreateTime: model.Now(), UpdateTime: model.Now(), TenantId: member.TenantId,
		}
		return tx.Table("sys_recharge_record").Create(recharge).Error
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, "划转成功！")
}

// WithdrawFinish implements PUT /api/member/withdraw-record/finishWithdraw.
// Only pending records can transition, and refunds use the persisted record
// amount/member instead of trusting client-supplied values.
func (h *Handler) WithdrawFinish(c *gin.Context) {
	var value model.WithdrawRecord
	if err := c.ShouldBindJSON(&value); err != nil || value.Id == 0 || value.Status == nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if *value.Status != 0 && *value.Status != 1 && *value.Status != 2 {
		web.WriteFail(c, "参数不正确")
		return
	}
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var record model.WithdrawRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND tenant_id = ?", value.Id, tenant).Take(&record).Error; err != nil {
			return err
		}
		if record.Status == nil || *record.Status != 0 {
			return web.NewBusiness("该提现记录已处理")
		}
		if (record.WithdrawType != nil && *record.WithdrawType == "划转") || model.StringValue(record.Summary) == "积分转金币" {
			return web.NewBusiness("划转记录无需审核")
		}
		updates := map[string]any{
			"status": *value.Status, "update_time": time.Now().In(model.Location()),
		}
		if value.Summary != nil {
			updates["summary"] = *value.Summary
		}
		if value.Remark != nil {
			updates["remark"] = *value.Remark
		}
		if *value.Status == 2 {
			amount := model.DecimalValue(record.Money)
			if !amount.IsPositive() {
				return web.NewBusiness("提现记录金额异常")
			}
			var member model.Member
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND deleted = 0 AND tenant_id = ?", model.IntValue(record.MemberId), tenant).
				Take(&member).Error; err != nil {
				return err
			}
			if err := tx.Table("sys_member").Where("id = ?", member.Id).
				Updates(map[string]any{
					"rebate_amount": gorm.Expr("rebate_amount + ?", amount),
					"update_time":   time.Now().In(model.Location()),
				}).Error; err != nil {
				return err
			}
		}
		result := tx.Table("sys_withdraw_record").
			Where("id = ? AND tenant_id = ? AND status = 0", value.Id, tenant).
			Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return web.NewBusiness("该提现记录已处理")
		}
		return nil
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// AgentOrdersCreate implements POST /api/income/agent-orders/create.
func (h *Handler) AgentOrdersCreate(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var value model.AgentOrders
	if err := c.ShouldBindJSON(&value); err != nil || value.AgentId == nil || value.PaymentType == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	var payConfig model.PayConfig
	if err := h.Svc.Store.DB.Where("driver = ? AND status = 1 AND is_member = 1 AND tenant_id = ?",
		*value.PaymentType, tenant).Take(&payConfig).Error; err != nil {
		web.WriteFail(c, "支付方式不存在")
		return
	}
	var pkg model.AgentPackage
	if err := h.Svc.Store.DB.Where("agent_id = ? AND status = 1 AND tenant_id = ?",
		*value.AgentId, tenant).Take(&pkg).Error; err != nil {
		web.WriteFail(c, "套餐不存在")
		return
	}
	order := &model.AgentOrders{
		AgentOrderId: idgen.NextID(), AgentId: value.AgentId, MemberId: web.Ptr(memberID),
		TotalAmount: pkg.Price, PaymentType: value.PaymentType, Status: web.Ptr(0),
		TransactionType: value.TransactionType, Remark: value.Remark,
		CreateTime: model.Now(), UpdateTime: model.Now(), TenantId: web.Ptr(tenant),
	}
	if err := h.Svc.Store.DB.Table("sys_agent_orders").Create(order).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if *value.PaymentType == "balance" {
		var member model.Member
		if err := h.Svc.Store.DB.Where("id = ? AND deleted = 0", memberID).Take(&member).Error; err != nil {
			web.WriteFail(c, "付款失败，用户不存在")
			return
		}
		total := model.DecimalValue(pkg.Price)
		if model.DecimalValue(member.Balance).LessThan(total) {
			web.WriteFail(c, "付款失败，您的余额不足")
			return
		}
		err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
			if err := tx.Table("sys_member").Where("id = ?", memberID).Updates(map[string]any{
				"balance":     model.DecimalValue(member.Balance).Sub(total),
				"update_time": time.Now().In(model.Location()),
			}).Error; err != nil {
				return err
			}
			return h.processAgentOrderPaymentTx(tx, order, &pkg, &member)
		})
		if err != nil {
			web.Write(c, web.Result{Code: 1, Message: err.Error()})
			return
		}
		id := fmt.Sprint(order.AgentOrderId)
		web.WriteOK(c, PaymentResult{
			OrderID: &id, TotalAmount: pkg.Price, PaymentType: value.PaymentType,
			PaymentMsg: web.Ptr("支付成功"),
		})
		return
	}
	url, err := h.createPaymentURL(&payConfig, model.DecimalValue(pkg.Price).String(), fmt.Sprint(order.AgentOrderId),
		model.StringValue(pkg.PackageName), fmt.Sprint(model.IntValue(order.AgentId)), "agent")
	if err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	id := fmt.Sprint(order.AgentOrderId)
	web.WriteOK(c, PaymentResult{
		OrderID: &id, TotalAmount: pkg.Price, PaymentType: value.PaymentType,
		PaymentMsg: web.Ptr("订单创建成功"), PaymentURL: &url,
	})
}

func (h *Handler) processAgentOrderPaymentTx(tx *gorm.DB, order *model.AgentOrders,
	pkg *model.AgentPackage, member *model.Member) error {
	now := time.Now().In(model.Location())
	base := now
	if member.IsAgent != nil && *member.IsAgent == 1 && member.AgentExpireDate != nil {
		base = member.AgentExpireDate.Time
	}
	days := model.IntValue(pkg.BillingCycleDays)
	expire := base.Add(time.Duration(days) * 24 * time.Hour)
	if err := tx.Table("sys_agent_orders").Where("agent_order_id = ?", order.AgentOrderId).
		Updates(map[string]any{
			"status": 1, "serial_number": fmt.Sprint(now.UnixMilli()),
			"payment_time": now, "start_time": now, "end_time": expire,
			"update_time": now,
		}).Error; err != nil {
		return err
	}
	if err := tx.Table("sys_member").Where("id = ?", member.Id).Updates(map[string]any{
		"is_agent": 1, "agent_package_id": pkg.AgentId, "agent_expire_date": expire,
		"consume_amount": model.DecimalValue(member.ConsumeAmount).Add(model.DecimalValue(order.TotalAmount)),
		"update_time":    now,
	}).Error; err != nil {
		return err
	}
	money := &model.MoneyRecord{
		Money: order.TotalAmount, Balance: member.Balance, MemberId: web.Ptr(member.Id),
		RecordType: web.Ptr(2), Name: web.Ptr("开通代理: " + model.StringValue(pkg.PackageName)),
		CreateTime: model.Now(), UpdateTime: model.Now(), TenantId: member.TenantId,
	}
	return tx.Table("sys_money_record").Create(money).Error
}

// AgentOrdersClearUnpaid implements DELETE /api/income/agent-orders/clearUnpaid.
func (h *Handler) AgentOrdersClearUnpaid(c *gin.Context) {
	if err := h.Svc.Store.DB.Table("sys_agent_orders").
		Where("status = 0 AND tenant_id = ?", web.TenantOrDefault(c, 2)).Delete(nil).Error; err != nil {
		web.WriteFail(c, "清理失败")
		return
	}
	web.WriteOKMessage(c, "成功清理未支付订单", nil)
}
