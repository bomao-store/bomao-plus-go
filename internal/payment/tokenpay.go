package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// This file ports com.bomaos.common.core.payment.driver.tokenpay.TokenPayPayment.

// TokenPayResult mirrors com.bomaos.common.core.payment.driver.tokenpay.TokenPayResult.
type TokenPayResult struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Data    string         `json:"data"`
	Info    map[string]any `json:"info"`
}

type tokenPayCreateBody struct {
	OutOrderID   string      `json:"outOrderId"`
	OrderUserKey string      `json:"orderUserKey"`
	ActualAmount json.Number `json:"actualAmount"`
	Currency     string      `json:"currency"`
	NotifyURL    string      `json:"notifyUrl"`
	RedirectURL  string      `json:"redirectUrl"`
	Signature    string      `json:"signature"`
}

func tokenPayCurrency(driver string) string {
	if strings.Contains(strings.ToLower(driver), "trx") {
		return "TRX"
	}
	return "USDT_TRC20"
}

// createTokenPay ports TokenPayPayment.payment.
func createTokenPay(driver string, cfg map[string]string, req CreateRequest) (Result, error) {
	if err := requireConfig(cfg, "app_key", "gateway_url"); err != nil {
		return Result{}, err
	}
	amount, err := fixedTwoDecimal(req.Amount)
	if err != nil {
		return Result{}, err
	}
	notifyURL := buildNotifyURL(cfg, req, driver)
	redirectURL := buildReturnURL(cfg, req)
	currency := tokenPayCurrency(driver)

	// signTokenPay uses the PascalCase API field names, not the camelCase Go
	// struct field names.
	signParams := map[string]string{
		"OutOrderId":   req.OrderID,
		"OrderUserKey": req.MemberID,
		"ActualAmount": amount,
		"Currency":     currency,
		"NotifyUrl":    notifyURL,
		"RedirectUrl":  redirectURL,
	}
	signature := signMD5Sorted(signParams, cfg["app_key"], nil)

	payload := tokenPayCreateBody{
		OutOrderID:   req.OrderID,
		OrderUserKey: req.MemberID,
		ActualAmount: json.Number(amount),
		Currency:     currency,
		NotifyURL:    notifyURL,
		RedirectURL:  redirectURL,
		Signature:    signature,
	}
	// Java serializes TokenPay with Jackson, which does not HTML-escape URLs.
	body, err := marshalJSONNoEscape(payload)
	if err != nil {
		return Result{}, fmt.Errorf("payment: tokenpay request: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, cfg["gateway_url"], bytes.NewReader(body))
	if err != nil {
		return Result{}, fmt.Errorf("payment: tokenpay request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := HTTPClient.Do(httpReq)
	if err != nil {
		return Result{}, fmt.Errorf("payment: tokenpay request: %w", err)
	}
	defer httpResp.Body.Close()
	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return Result{}, fmt.Errorf("payment: tokenpay response: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("payment: tokenpay HTTP %d: %s", httpResp.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var result TokenPayResult
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return Result{}, fmt.Errorf("payment: tokenpay response: %w", err)
	}
	return Result{URL: result.Data, Raw: result}, nil
}

// verifyTokenPay ports the tokenpay branch of CallbackServiceImpl:
// TokenPayPayment.generateSignature sorts every request field with TreeMap,
// joins key=value with '&', appends the key and MD5s the result.
func verifyTokenPay(cfg map[string]string, obj map[string]any) (Callback, string, error) {
	if strings.TrimSpace(cfg["app_key"]) == "" {
		return Callback{}, TokenPayFailureResponse, fmt.Errorf("%w: app_key", ErrMissingConfig)
	}
	signature := scalarString(obj["Signature"])
	if strings.TrimSpace(signature) == "" {
		return Callback{}, TokenPayFailureResponse, fmt.Errorf("payment: tokenpay callback has no Signature")
	}

	signed := make(map[string]string, len(obj))
	for k, v := range obj {
		if k == "Signature" {
			continue
		}
		signed[k] = tokenPayCanonicalValue(v)
	}
	expected := md5Hex(canonicalSorted(signed, nil) + cfg["app_key"])
	if !secureEqualFold(expected, signature) {
		return Callback{}, TokenPayFailureResponse, fmt.Errorf("payment: tokenpay callback signature mismatch")
	}

	orderID := scalarString(obj["OutOrderId"])
	if orderID == "" {
		return Callback{}, TokenPayFailureResponse, fmt.Errorf("payment: tokenpay callback has no OutOrderId")
	}
	paid := true
	if status, present := obj["Status"]; present {
		paid = statusIsPaid(status, "1")
	}
	amount := scalarString(obj["ActualAmount"])
	if amount == "" {
		amount = scalarString(obj["Amount"])
	}

	cb := Callback{
		Paid:          paid,
		OrderID:       orderID,
		TransactionID: scalarString(obj["BlockTransactionId"]),
		Amount:        amount,
		Driver:        "tokenpay",
	}
	return cb, TokenPaySuccessResponse, nil
}
