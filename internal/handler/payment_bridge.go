package handler

import (
	"fmt"
	"strings"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/payment"
)

// createPaymentURL selects the provider from sys_pay_config.driver and uses
// the exact same config JSON/signature logic as the Java drivers.
func (h *Handler) createPaymentURL(payConfig *model.PayConfig, amount, orderID, subject, pluginID, kind string) (string, error) {
	if payConfig == nil {
		return "", fmt.Errorf("支付方式不存在")
	}
	driver := model.StringValue(payConfig.Driver)
	cfg := payment.ParseConfig(model.StringValue(payConfig.Config))
	memberID := pluginID
	if strings.HasPrefix(driver, "tokenpay") {
		// Java passes the product/package/recharge name as OrderUserKey for
		// TokenPay, while Xunhu uses the numeric plugin id.
		memberID = subject
	}
	req := payment.CreateRequest{
		Amount:   amount,
		OrderID:  orderID,
		Subject:  subject,
		MemberID: memberID,
		Kind:     payment.Kind(kind),
	}
	result, err := payment.Create(driver, cfg, req)
	if err != nil {
		if strings.Contains(err.Error(), "unsupported driver") {
			return "", fmt.Errorf("支付方式不存在")
		}
		return "", fmt.Errorf("支付创建失败！")
	}
	return result.URL, nil
}
