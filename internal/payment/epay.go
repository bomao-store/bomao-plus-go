package payment

import (
	"fmt"
	"strings"
)

// This file ports com.bomaos.common.core.payment.driver.epay.EpaymentUtil.

// epayType maps the concrete driver to the provider's type parameter.
func epayType(driver string) string {
	d := strings.ToLower(driver)
	switch {
	case strings.Contains(d, "wxpay"), strings.Contains(d, "wechat"):
		return "wxpay"
	case strings.Contains(d, "qqpay"):
		return "qqpay"
	default:
		return "alipay"
	}
}

// createEpay ports EpaymentUtil.payment. The Java implementation builds the
// redirect URL by plain string concatenation (no URL encoding), which is kept
// here for byte-for-byte compatibility.
func createEpay(driver string, cfg map[string]string, req CreateRequest) (Result, error) {
	if err := requireConfig(cfg, "app_id", "app_key", "gateway_url"); err != nil {
		return Result{}, err
	}
	appID := cfg["app_id"]
	appKey := cfg["app_key"]
	gateway := cfg["gateway_url"]
	payType := epayType(driver)
	notifyURL := buildNotifyURL(cfg, req, driver)
	returnURL := buildReturnURL(cfg, req)
	name := subjectOf(req)

	params := map[string]string{
		"pid":          appID,
		"type":         payType,
		"out_trade_no": req.OrderID,
		"notify_url":   notifyURL,
		"return_url":   returnURL,
		"name":         name,
		"money":        req.Amount,
	}
	sign := signMD5Sorted(params, appKey, skipBlank)

	// Exact concatenation order from EpaymentUtil.payment.
	paymentURL := gateway +
		"?pid=" + appID +
		"&type=" + payType +
		"&out_trade_no=" + req.OrderID +
		"&notify_url=" + notifyURL +
		"&return_url=" + returnURL +
		"&name=" + name +
		"&money=" + req.Amount +
		"&sign=" + sign +
		"&sign_type=MD5"

	raw := make(map[string]string, len(params)+2)
	for k, v := range params {
		raw[k] = v
	}
	raw["sign"] = sign
	raw["sign_type"] = "MD5"
	return Result{URL: paymentURL, Raw: raw}, nil
}

// verifyEpay ports the epay branch of CallbackServiceImpl. It rebuilds the
// exact parameter map signed by EpaymentUtil.createSign (sign and sign_type
// are never part of it) and compares the MD5.
func verifyEpay(cfg map[string]string, params map[string]string) (Callback, string, error) {
	if strings.TrimSpace(cfg["app_key"]) == "" {
		return Callback{}, EpayFailureResponse, fmt.Errorf("%w: app_key", ErrMissingConfig)
	}
	sign := params["sign"]
	if strings.TrimSpace(sign) == "" {
		return Callback{}, EpayFailureResponse, fmt.Errorf("payment: epay callback has no sign")
	}

	signed := map[string]string{
		"pid":          params["pid"],
		"trade_no":     params["trade_no"],
		"out_trade_no": params["out_trade_no"],
		"type":         params["type"],
		"name":         params["name"],
		"money":        params["money"],
		"return_url":   params["return_url"],
		"notify_url":   params["notify_url"],
		"trade_status": params["trade_status"],
	}
	expected := signMD5Sorted(signed, cfg["app_key"], skipBlank)
	if !secureEqualFold(expected, sign) {
		return Callback{}, EpayFailureResponse, fmt.Errorf("payment: epay callback signature mismatch")
	}
	if params["out_trade_no"] == "" {
		return Callback{}, EpayFailureResponse, fmt.Errorf("payment: epay callback has no out_trade_no")
	}

	// Like the Java code, trade_status is not required for signature
	// validity; when present it determines Paid.
	paid := true
	if status := params["trade_status"]; status != "" {
		paid = status == "TRADE_SUCCESS" || status == "TRADE_FINISHED"
	}

	cb := Callback{
		Paid:          paid,
		OrderID:       params["out_trade_no"],
		TransactionID: params["trade_no"],
		Amount:        params["money"],
		Driver:        "epay",
	}
	return cb, EpaySuccessResponse, nil
}
