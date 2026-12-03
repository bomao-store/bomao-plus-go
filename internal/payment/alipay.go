package payment

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// This file ports com.bomaos.common.core.payment.driver.alipay.AlipayUtil.
// The Java code delegates to Alipay EasySDK; the signing, request encoding
// and page-pay URL construction are reimplemented here with crypto/rsa.

// alipaySDKVersion matches com.alipay.easysdk.factory.Factory.SDK_VERSION in
// the Java application (alipay-easysdk-java-2.2.3).
const alipaySDKVersion = "alipay-easysdk-java-2.2.3"

// AlipayPrecreateResult mirrors AlipayTradePrecreateResponse.
type AlipayPrecreateResult struct {
	Code       string `json:"code"`
	Msg        string `json:"msg"`
	SubCode    string `json:"sub_code"`
	SubMsg     string `json:"sub_msg"`
	QrCode     string `json:"qr_code"`
	OutTradeNo string `json:"out_trade_no"`
}

type alipayPrecreateBiz struct {
	Subject     string `json:"subject"`
	OutTradeNo  string `json:"out_trade_no"`
	TotalAmount string `json:"total_amount"`
}

type alipayPageBiz struct {
	Subject     string `json:"subject"`
	OutTradeNo  string `json:"out_trade_no"`
	TotalAmount string `json:"total_amount"`
	ProductCode string `json:"product_code"`
}

// createAlipayFaceToFace ports AlipayUtil.getFaceToFace: it calls
// alipay.trade.precreate and returns the qr_code payload.
func createAlipayFaceToFace(driver string, cfg map[string]string, req CreateRequest) (Result, error) {
	if err := requireConfig(cfg, "app_id", "private_key"); err != nil {
		return Result{}, err
	}
	biz := alipayPrecreateBiz{
		Subject:     subjectOf(req),
		OutTradeNo:  req.OrderID,
		TotalAmount: req.Amount,
	}
	bizJSON, err := json.Marshal(biz)
	if err != nil {
		return Result{}, fmt.Errorf("payment: alipay biz_content: %w", err)
	}

	params := alipaySystemParams()
	params["method"] = "alipay.trade.precreate"
	params["app_id"] = cfg["app_id"]
	params["biz_content"] = string(bizJSON)
	if notifyURL := buildNotifyURL(cfg, req, driver); notifyURL != "" {
		params["notify_url"] = notifyURL
	}

	signature, err := rsa2Sign(canonicalSorted(params, skipEmpty), cfg["private_key"])
	if err != nil {
		return Result{}, err
	}
	params["sign"] = signature

	// EasySDK sends system/text params (and sign) in the query string and the
	// URL-encoded biz_content in the request body.
	query := make(url.Values, len(params))
	for k, v := range params {
		if k == "biz_content" {
			continue
		}
		query.Set(k, v)
	}
	endpoint, err := appendQuery(alipayGatewayURL(cfg), query)
	if err != nil {
		return Result{}, err
	}

	form := url.Values{"biz_content": {string(bizJSON)}}
	httpReq, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return Result{}, fmt.Errorf("payment: alipay request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")

	httpResp, err := HTTPClient.Do(httpReq)
	if err != nil {
		return Result{}, fmt.Errorf("payment: alipay precreate: %w", err)
	}
	defer httpResp.Body.Close()
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return Result{}, fmt.Errorf("payment: alipay precreate response: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("payment: alipay precreate HTTP %d: %s", httpResp.StatusCode, strings.TrimSpace(string(body)))
	}

	var envelope map[string]any
	if err := json.Unmarshal(body, &envelope); err != nil {
		return Result{}, fmt.Errorf("payment: alipay precreate response: %w", err)
	}
	rawNode, ok := envelope["alipay_trade_precreate_response"]
	if !ok {
		return Result{}, fmt.Errorf("payment: alipay precreate response: missing alipay_trade_precreate_response")
	}
	innerJSON, err := json.Marshal(rawNode)
	if err != nil {
		return Result{}, fmt.Errorf("payment: alipay precreate response: %w", err)
	}
	var result AlipayPrecreateResult
	if err := json.Unmarshal(innerJSON, &result); err != nil {
		return Result{}, fmt.Errorf("payment: alipay precreate response: %w", err)
	}
	if result.Code != "10000" {
		msg := result.Msg
		if result.SubMsg != "" {
			msg += ": " + result.SubMsg
		}
		return Result{}, fmt.Errorf("payment: alipay precreate failed (%s): %s", result.Code, msg)
	}
	if result.QrCode == "" {
		return Result{}, fmt.Errorf("payment: alipay precreate returned no qr_code")
	}
	return Result{URL: result.QrCode, Raw: envelope}, nil
}

// createAlipayPage ports AlipayUtil.getPcPage. The Java EasySDK returns an
// auto-submitting HTML form; for a Go handler the useful representation is
// the equivalent GET gateway URL carrying every signed parameter.
func createAlipayPage(_ string, cfg map[string]string, req CreateRequest) (Result, error) {
	if err := requireConfig(cfg, "app_id", "private_key"); err != nil {
		return Result{}, err
	}

	biz := alipayPageBiz{
		Subject:     subjectOf(req),
		OutTradeNo:  req.OrderID,
		TotalAmount: req.Amount,
		ProductCode: "FAST_INSTANT_TRADE_PAY",
	}
	bizJSON, err := json.Marshal(biz)
	if err != nil {
		return Result{}, fmt.Errorf("payment: alipay biz_content: %w", err)
	}

	params := alipaySystemParams()
	params["method"] = "alipay.trade.page.pay"
	params["app_id"] = cfg["app_id"]
	params["biz_content"] = string(bizJSON)
	if notifyURL := buildNotifyURL(cfg, req, "alipay"); notifyURL != "" {
		params["notify_url"] = notifyURL
	}
	if returnURL := buildReturnURL(cfg, req); returnURL != "" {
		params["return_url"] = returnURL
	}

	signature, err := rsa2Sign(canonicalSorted(params, skipEmpty), cfg["private_key"])
	if err != nil {
		return Result{}, err
	}
	params["sign"] = signature

	query := make(url.Values, len(params))
	for k, v := range params {
		query.Set(k, v)
	}
	endpoint, err := appendQuery(alipayGatewayURL(cfg), query)
	if err != nil {
		return Result{}, err
	}

	raw := make(map[string]string, len(params))
	for k, v := range params {
		raw[k] = v
	}
	return Result{URL: endpoint, Raw: raw}, nil
}

// verifyAlipay ports Factory.Payment.Common().verifyNotify: all parameters
// except sign/sign_type are sorted and verified with the Alipay public key.
func verifyAlipay(cfg map[string]string, params map[string]string) (Callback, string, error) {
	signature := params["sign"]
	if strings.TrimSpace(signature) == "" {
		return Callback{}, AlipayFailureResponse, fmt.Errorf("payment: alipay callback has no sign")
	}
	if strings.TrimSpace(cfg["alipay_public_key"]) == "" {
		return Callback{}, AlipayFailureResponse, fmt.Errorf("%w: alipay_public_key", ErrMissingConfig)
	}

	content := make(map[string]string, len(params))
	for k, v := range params {
		if k == "sign" || k == "sign_type" {
			continue
		}
		content[k] = v
	}
	ok, err := rsa2Verify(canonicalSorted(content, nil), signature, cfg["alipay_public_key"])
	if err != nil {
		return Callback{}, AlipayFailureResponse, err
	}
	if !ok {
		return Callback{}, AlipayFailureResponse, fmt.Errorf("payment: alipay callback signature mismatch")
	}

	// AlipayUtil does not check trade_status, but a valid notification with an
	// explicit non-success status must not grant value.
	paid := true
	switch params["trade_status"] {
	case "":
		paid = true
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		paid = true
	default:
		paid = false
	}

	cb := Callback{
		Paid:          paid,
		OrderID:       params["out_trade_no"],
		TransactionID: params["trade_no"],
		Amount:        params["total_amount"],
		Driver:        "alipay",
	}
	if cb.OrderID == "" {
		return Callback{}, AlipayFailureResponse, fmt.Errorf("payment: alipay callback has no out_trade_no")
	}
	return cb, AlipaySuccessResponse, nil
}

func alipaySystemParams() map[string]string {
	return map[string]string{
		"format":     "json",
		"charset":    "UTF-8",
		"sign_type":  "RSA2",
		"timestamp":  alipayTimestamp(),
		"version":    "1.0",
		"alipay_sdk": alipaySDKVersion,
	}
}

func alipayTimestamp() string {
	location := time.FixedZone("GMT+8", 8*3600)
	if loc, err := time.LoadLocation("Asia/Shanghai"); err == nil {
		location = loc
	}
	return time.Now().In(location).Format("2006-01-02 15:04:05")
}

func alipayGatewayURL(cfg map[string]string) string {
	gateway := strings.TrimSpace(cfg["gateway_url"])
	if gateway == "" {
		return "https://openapi.alipay.com/gateway.do"
	}
	if !strings.Contains(gateway, "://") {
		gateway = "https://" + gateway
	}
	u, err := url.Parse(gateway)
	if err != nil {
		return gateway
	}
	if u.Path == "" || u.Path == "/" {
		u.Path = "/gateway.do"
	}
	return u.String()
}

func appendQuery(endpoint string, values url.Values) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("payment: invalid gateway URL %q: %w", endpoint, err)
	}
	query := u.Query()
	for k, vs := range values {
		for _, v := range vs {
			query.Add(k, v)
		}
	}
	u.RawQuery = query.Encode()
	return u.String(), nil
}
