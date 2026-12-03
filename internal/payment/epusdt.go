package payment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// This file ports com.bomaos.common.core.payment.driver.epusdt.EpusdtPayment
// and its RequestUtil helper.

// EpusdtData mirrors com.bomaos.common.core.payment.driver.epusdt.entity.EpusdtData.
type EpusdtData struct {
	TradeID        string      `json:"trade_id"`
	OrderID        string      `json:"order_id"`
	Amount         json.Number `json:"amount"`
	ActualAmount   json.Number `json:"actual_amount"`
	Token          string      `json:"token"`
	ExpirationTime int64       `json:"expiration_time"`
	PaymentURL     string      `json:"payment_url"`
}

// EpusdtResult mirrors EpusdtEntity.
type EpusdtResult struct {
	StatusCode int        `json:"status_code"`
	Message    string     `json:"message"`
	Data       EpusdtData `json:"data"`
	RequestID  string     `json:"request_id"`
}

type epusdtCreateBody struct {
	OrderID     string      `json:"order_id"`
	Amount      json.Number `json:"amount"`
	NotifyURL   string      `json:"notify_url"`
	RedirectURL string      `json:"redirect_url"`
	Signature   string      `json:"signature"`
}

// createEpusdt ports EpusdtPayment.payment.
func createEpusdt(driver string, cfg map[string]string, req CreateRequest) (Result, error) {
	if err := requireConfig(cfg, "app_key", "gateway_url"); err != nil {
		return Result{}, err
	}
	notifyURL := buildNotifyURL(cfg, req, driver)
	redirectURL := buildReturnURL(cfg, req)

	// new BigDecimal(price).setScale(2, HALF_UP).stripTrailingZeros()
	amount, _, err := normalizeDecimalString(req.Amount)
	if err != nil {
		return Result{}, err
	}

	// createSign runs over the serialized object with signature removed.
	signParams := map[string]string{
		"order_id":     req.OrderID,
		"amount":       amount,
		"notify_url":   notifyURL,
		"redirect_url": redirectURL,
	}
	signature := signMD5Sorted(signParams, cfg["app_key"], skipEmpty)

	payload := epusdtCreateBody{
		OrderID:     req.OrderID,
		Amount:      json.Number(amount),
		NotifyURL:   notifyURL,
		RedirectURL: redirectURL,
		Signature:   signature,
	}
	// RequestUtil uses Jackson, which (unlike encoding/json's default) does not
	// HTML-escape '&' in URLs.
	body, err := marshalJSONNoEscape(payload)
	if err != nil {
		return Result{}, fmt.Errorf("payment: epusdt request: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, cfg["gateway_url"], bytes.NewReader(body))
	if err != nil {
		return Result{}, fmt.Errorf("payment: epusdt request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "Mozilla/5.0 Firefox/26.0")

	httpResp, err := HTTPClient.Do(httpReq)
	if err != nil {
		return Result{}, fmt.Errorf("payment: epusdt request: %w", err)
	}
	defer httpResp.Body.Close()
	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return Result{}, fmt.Errorf("payment: epusdt response: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("payment: epusdt HTTP %d: %s", httpResp.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var result EpusdtResult
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return Result{}, fmt.Errorf("payment: epusdt response: %w", err)
	}
	if result.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("payment: epusdt failed (%d): %s", result.StatusCode, result.Message)
	}
	return Result{URL: result.Data.PaymentURL, Raw: result}, nil
}

// verifyEpusdt ports the epusdt branch of CallbackServiceImpl. The Java code
// first normalizes EpusdtNotify.amount with setScale(2, HALF_UP) and
// stripTrailingZeros, then createSign serializes EpusdtNotify with Jackson,
// reads it back as Map<String,Object> and signs the non-empty fields except
// signature. Only the fields declared on EpusdtNotify participate; unknown
// callback fields are ignored by Spring's binder.
func verifyEpusdt(cfg map[string]string, obj map[string]any) (Callback, string, error) {
	if strings.TrimSpace(cfg["app_key"]) == "" {
		return Callback{}, EpusdtFailureResponse, fmt.Errorf("%w: app_key", ErrMissingConfig)
	}
	signature := scalarString(obj["signature"])
	if strings.TrimSpace(signature) == "" {
		return Callback{}, EpusdtFailureResponse, fmt.Errorf("payment: epusdt callback has no signature")
	}

	signed := make(map[string]string)
	for _, key := range []string{"trade_id", "order_id", "token", "block_transaction_id"} {
		if value := scalarString(obj[key]); value != "" {
			signed[key] = value
		}
	}
	amount, err := epusdtCallbackAmountString(obj["amount"])
	if err != nil {
		return Callback{}, EpusdtFailureResponse, err
	}
	signed["amount"] = amount
	if raw, ok := jsonScalarText(obj["actual_amount"]); ok && strings.TrimSpace(raw) != "" {
		value, ok := javaMapNumberString(raw)
		if !ok {
			return Callback{}, EpusdtFailureResponse, fmt.Errorf("payment: epusdt callback actual_amount %q", raw)
		}
		signed["actual_amount"] = value
	}
	if value, ok := javaMapIntegerString(obj["status"]); ok {
		signed["status"] = value
	}
	expected := md5Hex(canonicalSorted(signed, nil) + cfg["app_key"])
	if !secureEqualFold(expected, signature) {
		return Callback{}, EpusdtFailureResponse, fmt.Errorf("payment: epusdt callback signature mismatch")
	}

	orderID := scalarString(obj["order_id"])
	if orderID == "" {
		return Callback{}, EpusdtFailureResponse, fmt.Errorf("payment: epusdt callback has no order_id")
	}
	// Epusdt marks a paid order with status 2. Java does not check it, but the
	// callback is only considered paid when the provider says so.
	paid := true
	if status, present := obj["status"]; present {
		paid = statusIsPaid(status, "2")
	}
	transactionID := scalarString(obj["block_transaction_id"])
	if transactionID == "" {
		transactionID = scalarString(obj["trade_id"])
	}

	cb := Callback{
		Paid:          paid,
		OrderID:       orderID,
		TransactionID: transactionID,
		Amount:        scalarString(obj["amount"]),
		Driver:        "epusdt",
	}
	return cb, EpusdtSuccessResponse, nil
}
