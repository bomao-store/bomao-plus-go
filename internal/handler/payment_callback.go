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

	"bomaos-admin-api-go/internal/mailer"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/payment"
)

func driverFamily(driver string) string {
	switch {
	case strings.HasPrefix(driver, "alipay"):
		return "alipay"
	case strings.HasPrefix(driver, "epay"):
		return "epay"
	case strings.HasPrefix(driver, "epusdt"):
		return "epusdt"
	case strings.HasPrefix(driver, "cryptomus"):
		return "cryptomus"
	case strings.HasPrefix(driver, "tokenpay"):
		return "tokenpay"
	case strings.HasPrefix(driver, "xunhu"):
		return "xunhupay"
	default:
		return driver
	}
}

// PaymentCallback implements the three callback families (product, recharge,
// agent) for all six providers. The provider response is raw text, not the
// ApiResult envelope, exactly like the Java controllers.
func (h *Handler) PaymentCallback(kind, driver string) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, err := c.GetRawData()
		if err != nil {
			c.String(200, payment.FailureResponse(driver))
			return
		}
		query := make(map[string][]string)
		for key, values := range c.Request.URL.Query() {
			query[key] = values
		}
		headers := make(map[string]string)
		for key, values := range c.Request.Header {
			if len(values) > 0 {
				headers[key] = values[0]
			}
		}
		contentType := c.GetHeader("Content-Type")

		family := driverFamily(driver)
		tenantID := h.Cfg.App.DefaultTenantID
		if tenantID <= 0 {
			tenantID = 2
		}
		var configs []model.PayConfig
		h.Svc.Store.DB.Where("tenant_id = ?", tenantID).Order("id ASC").Find(&configs)
		for i := range configs {
			if driverFamily(model.StringValue(configs[i].Driver)) != family {
				continue
			}
			cfg := payment.ParseConfig(model.StringValue(configs[i].Config))
			callback, successBody, err := payment.Verify(driver, cfg, contentType, query, body, headers)
			if err != nil {
				continue
			}
			if !callback.Paid {
				// A correctly signed non-paid status is acknowledged without
				// granting value, matching the provider contracts.
				c.String(200, successBody)
				return
			}
			if callback.OrderID == "" {
				c.String(200, payment.FailureResponse(driver))
				return
			}
			var processErr error
			switch kind {
			case "product":
				processErr = h.processOrderCallback(callback.OrderID, callback.TransactionID, callback.Amount)
			case "recharge":
				processErr = h.processRechargeCallback(callback.OrderID, callback.TransactionID, callback.Amount)
			case "agent":
				processErr = h.processAgentCallback(callback.OrderID, callback.TransactionID, callback.Amount)
			default:
				processErr = fmt.Errorf("unknown callback kind")
			}
			if processErr != nil {
				c.String(200, payment.FailureResponse(driver))
				return
			}
			c.String(200, successBody)
			return
		}
		c.String(200, payment.FailureResponse(driver))
	}
}

func (h *Handler) processOrderCallback(orderID, transactionID, callbackAmount string) error {
	var order model.Orders
	if err := h.Svc.Store.DB.Where("order_id = ? AND status = 0", orderID).Take(&order).Error; err != nil {
		return err
	}
	if !callbackAmountMatches(order.TotalAmount, callbackAmount) {
		return errors.New("payment amount mismatch")
	}
	if err := h.processOrderPayment(orderID, transactionID); err != nil {
		return err
	}
	var member model.Member
	if err := h.Svc.Store.DB.Where("id = ?", model.IntValue(order.MemberId)).Take(&member).Error; err == nil {
		h.sendOrderEmail(&order, &member)
	}
	return nil
}

func callbackAmountMatches(expected *model.Decimal, actual string) bool {
	actual = strings.TrimSpace(actual)
	if actual == "" {
		return false
	}
	value, err := decimal.NewFromString(actual)
	if err != nil {
		return false
	}
	return value.Round(2).Equal(model.DecimalValue(expected).Round(2))
}

func (h *Handler) sendOrderEmail(order *model.Orders, member *model.Member) {
	setting, _ := h.storeSetting()
	storeName := ""
	if setting != nil {
		storeName = model.StringValue(setting.WebsiteName)
	}
	var product model.Product
	_ = h.Svc.Store.DB.Where("product_id = ?", model.IntValue(order.ProductId)).Take(&product).Error
	productName := model.StringValue(product.Name)
	skuName := model.StringValue(order.SkuName)
	if skuName == "" && order.SkuId != nil {
		var sku model.ProductSku
		if err := h.Svc.Store.DB.Where("sku_id = ?", *order.SkuId).Take(&sku).Error; err == nil {
			skuName = model.StringValue(sku.Name)
		}
	}
	if skuName != "" {
		productName = "[" + skuName + "]" + productName
	}
	html := mailer.OrderHTML(storeName, model.StringValue(member.Email), order.OrderId,
		formatTimePtr(order.CreateTime), productName,
		model.DecimalValue(order.TotalAmount).String(), shippingTypeLabel(order.ShippingType))
	go func() {
		_ = h.sendMail(h.mailConfig(setting), []string{model.StringValue(member.Email)},
			"【"+storeName+"】订单发货", html)
	}()
}

func shippingTypeLabel(value *int) string {
	if value == nil {
		return "手动发货"
	}
	if *value == 0 {
		return "自动发货"
	}
	if *value == 2 {
		return "实物发货"
	}
	return "手动发货"
}

func formatTimePtr(value *model.Timestamp) string {
	if value == nil {
		return ""
	}
	return value.In(model.Location()).Format("2006-01-02 15:04:05")
}

func (h *Handler) processRechargeCallback(rechargeID, transactionID, callbackAmount string) error {
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var record model.RechargeRecord
		if err := tx.Table("sys_recharge_record").Where("recharge_id = ? AND status = 0", rechargeID).
			Take(&record).Error; err != nil {
			return err
		}
		if record.Status != nil && *record.Status != 0 {
			return nil
		}
		if !callbackAmountMatches(record.TotalAmount, callbackAmount) {
			return errors.New("payment amount mismatch")
		}
		var member model.Member
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_member").Where("id = ?", model.IntValue(record.MemberId)).
			Take(&member).Error; err != nil {
			return err
		}
		now := time.Now().In(model.Location())
		if err := tx.Table("sys_member").Where("id = ?", member.Id).
			Updates(map[string]any{
				"balance":     gorm.Expr("balance + ?", model.DecimalValue(record.TotalAmount)),
				"update_time": now,
			}).Error; err != nil {
			return err
		}
		if err := tx.Table("sys_recharge_record").Where("recharge_id = ?", record.RechargeId).
			Updates(map[string]any{
				"status": 1, "serial_number": transactionID, "payment_time": now, "update_time": now,
			}).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (h *Handler) processAgentCallback(orderID, transactionID, callbackAmount string) error {
	return h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var order model.AgentOrders
		if err := tx.Table("sys_agent_orders").Where("agent_order_id = ? AND status = 0", orderID).
			Take(&order).Error; err != nil {
			return err
		}
		if !callbackAmountMatches(order.TotalAmount, callbackAmount) {
			return errors.New("payment amount mismatch")
		}
		var pkg model.AgentPackage
		if err := tx.Table("sys_agent_package").Where("agent_id = ? AND status = 1", model.IntValue(order.AgentId)).
			Take(&pkg).Error; err != nil {
			return err
		}
		var member model.Member
		if err := tx.Table("sys_member").Where("id = ?", model.IntValue(order.MemberId)).
			Take(&member).Error; err != nil {
			return err
		}
		return h.processAgentOrderPaymentTx(tx, &order, &pkg, &member)
	})
}
