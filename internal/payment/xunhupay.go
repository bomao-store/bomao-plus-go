package payment

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// This file ports com.bomaos.common.core.payment.driver.xunhupay.XunhuPayment
// and its form-encoded RequestUtil.

// XunhuResult mirrors com.bomaos.common.core.payment.driver.xunhupay.Xunhu
// (and XunhuResult for the two URL fields).
type XunhuResult struct {
	Errcode   int    `json:"errcode"`
	Errmsg    string `json:"errmsg"`
	Hash      string `json:"hash"`
	OrderID   string `json:"oderid"`
	URLQRCode string `json:"url_qrcode"`
	URL       string `json:"url"`
}

func xunhuIsWechat(driver string) bool {
	d := strings.ToLower(driver)
	return strings.Contains(d, "wxpay") || strings.Contains(d, "wechat")
}

// createXunhuPay ports XunhuPayment.payment.
func createXunhuPay(driver string, cfg map[string]string, req CreateRequest) (Result, error) {
	if err := requireConfig(cfg, "app_id", "app_key", "gateway_url"); err != nil {
		return Result{}, err
	}

	notifyURL := buildNotifyURL(cfg, req, driver)
	returnURL := buildReturnURL(cfg, req)
	nonce, err := xunhuNonce(9)
	if err != nil {
		return Result{}, fmt.Errorf("payment: xunhupay nonce: %w", err)
	}

	params := map[string]string{
		"version":        "1.1",
		"lang":           "zh-cn",
		"plugins":        req.MemberID,
		"appid":          cfg["app_id"],
		"trade_order_id": req.OrderID,
		"total_fee":      req.Amount,
		"title":          subjectOf(req),
		"time":           fmt.Sprintf("%d", time.Now().Unix()),
		"notify_url":     notifyURL,
		"return_url":     returnURL,
		"callback_url":   returnURL,
		"nonce_str":      nonce,
	}
	if xunhuIsWechat(driver) {
		params["payment"] = "wechat"
		params["type"] = "WAP"
		// XunhuPayment uses the raw notify_url config value here, before the
		// provider-specific callback path is appended.
		params["wap_url"] = notifyBase(cfg, req)
		params["wap_name"] = xunhuWebName(cfg)
	} else {
		params["payment"] = "alipay"
	}

	params["hash"] = signMD5Sorted(params, cfg["app_key"], skipEmpty)

	form := make(url.Values, len(params))
	for k, v := range params {
		form.Set(k, v)
	}
	httpReq, err := http.NewRequest(http.MethodPost, cfg["gateway_url"], strings.NewReader(form.Encode()))
	if err != nil {
		return Result{}, fmt.Errorf("payment: xunhupay request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := HTTPClient.Do(httpReq)
	if err != nil {
		return Result{}, fmt.Errorf("payment: xunhupay request: %w", err)
	}
	defer httpResp.Body.Close()
	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return Result{}, fmt.Errorf("payment: xunhupay response: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("payment: xunhupay HTTP %d: %s", httpResp.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var result XunhuResult
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return Result{}, fmt.Errorf("payment: xunhupay response: %w", err)
	}
	if result.Errcode != 0 || result.Errmsg != "success!" {
		return Result{}, fmt.Errorf("payment: xunhupay failed (%d): %s", result.Errcode, result.Errmsg)
	}
	return Result{URL: result.URL, Raw: result}, nil
}

// verifyXunhuPay ports the xunhupay branch of CallbackServiceImpl. Spring
// binds only the fields of XunhuEntity, so only those known fields participate
// in the signature; null/empty fields are skipped by createSign.
func verifyXunhuPay(cfg map[string]string, params map[string]string) (Callback, string, error) {
	if strings.TrimSpace(cfg["app_key"]) == "" {
		return Callback{}, XunhuFailureResponse, fmt.Errorf("%w: app_key", ErrMissingConfig)
	}
	hash := params["hash"]
	if strings.TrimSpace(hash) == "" {
		return Callback{}, XunhuFailureResponse, fmt.Errorf("payment: xunhupay callback has no hash")
	}

	known := []string{
		"trade_order_id",
		"total_fee",
		"transaction_id",
		"open_order_id",
		"order_title",
		"status",
		"plugins",
		"appid",
		"time",
		"nonce_str",
	}
	signed := make(map[string]string, len(known))
	for _, key := range known {
		if value := params[key]; value != "" {
			signed[key] = value
		}
	}
	expected := signMD5Sorted(signed, cfg["app_key"], skipEmpty)
	if !secureEqualFold(expected, hash) {
		return Callback{}, XunhuFailureResponse, fmt.Errorf("payment: xunhupay callback signature mismatch")
	}

	orderID := params["trade_order_id"]
	if orderID == "" {
		return Callback{}, XunhuFailureResponse, fmt.Errorf("payment: xunhupay callback has no trade_order_id")
	}
	cb := Callback{
		Paid:          params["status"] == "OD",
		OrderID:       orderID,
		TransactionID: params["transaction_id"],
		Amount:        params["total_fee"],
		Driver:        "xunhupay",
	}
	return cb, XunhuSuccessResponse, nil
}

func xunhuWebName(cfg map[string]string) string {
	if name := strings.TrimSpace(cfg["web_name"]); name != "" {
		return name
	}
	// The Java call sites hard-code "跨境小铺" as the web name.
	return "跨境小铺"
}

// xunhuNonce reproduces XunhuPayment.getRandomNumber(length).
func xunhuNonce(length int) (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(length)), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*s", length, n.String()), nil
}
