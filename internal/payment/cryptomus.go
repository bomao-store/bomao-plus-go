package payment

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// This file ports com.bomaos.common.core.payment.driver.cryptomus.CryptomusUtils.
//
// Cryptomus signs base64(JSON body without "sign") + api_key with MD5. The
// JSON field order is significant for the signature, so Create marshals an
// ordered object and reuses those exact bytes for the request body.

// CryptomusResultData mirrors the result node of CryptomusResult.
type CryptomusResultData struct {
	UUID            string `json:"uuid"`
	OrderID         string `json:"order_id"`
	Amount          string `json:"amount"`
	PaymentAmount   string `json:"payment_amount"`
	PayerAmount     string `json:"payer_amount"`
	DiscountPercent string `json:"discount_percent"`
	Discount        string `json:"discount"`
	PayerCurrency   string `json:"payer_currency"`
	Currency        string `json:"currency"`
	MerchantAmount  string `json:"merchant_amount"`
	Network         string `json:"network"`
	Address         string `json:"address"`
	From            string `json:"from"`
	Txid            string `json:"txid"`
	PaymentStatus   string `json:"payment_status"`
	URL             string `json:"url"`
	ExpiredAt       int64  `json:"expired_at"`
	IsFinal         bool   `json:"is_final"`
	AdditionalData  string `json:"additional_data"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

// CryptomusResult mirrors com.bomaos.common.core.payment.driver.cryptomus.CryptomusResult.
type CryptomusResult struct {
	State  int                 `json:"state"`
	Result CryptomusResultData `json:"result"`
}

func cryptomusNetwork(driver string) string {
	d := strings.ToLower(driver)
	switch {
	case strings.Contains(d, "_eth"):
		return "eth"
	case strings.Contains(d, "_bnb"):
		return "bsc"
	case strings.Contains(d, "_doge"):
		return "doge"
	case strings.Contains(d, "_ltc"):
		return "ltc"
	default: // cryptomus + cryptomus_trx
		return "tron"
	}
}

func cryptomusToCurrency(driver string) string {
	d := strings.ToLower(driver)
	switch {
	case strings.Contains(d, "_trx"):
		return "TRX"
	case strings.Contains(d, "_eth"):
		return "ETH"
	case strings.Contains(d, "_bnb"):
		return "BNB"
	case strings.Contains(d, "_doge"):
		return "DOGE"
	case strings.Contains(d, "_ltc"):
		return "LTC"
	default:
		return "USDT"
	}
}

// createCryptomus ports CryptomusUtils.createPayment.
func createCryptomus(driver string, cfg map[string]string, req CreateRequest) (Result, error) {
	if err := requireConfig(cfg, "app_id", "app_key", "gateway_url"); err != nil {
		return Result{}, err
	}
	notifyURL := buildNotifyURL(cfg, req, driver)
	returnURL := buildReturnURL(cfg, req)

	// Insertion order follows CryptomusUtils.createPayment.
	values := []orderedValue{
		{Key: "currency", Value: "CNY"},
		{Key: "network", Value: cryptomusNetwork(driver)},
		{Key: "amount", Value: req.Amount},
		{Key: "order_id", Value: req.OrderID},
		{Key: "to_currency", Value: cryptomusToCurrency(driver)},
		{Key: "from_referral_code", Value: "JR83W9"},
		{Key: "url_success", Value: returnURL},
		{Key: "url_return", Value: returnURL},
		{Key: "url_callback", Value: notifyURL},
	}
	body, err := marshalOrderedValues(values)
	if err != nil {
		return Result{}, fmt.Errorf("payment: cryptomus request: %w", err)
	}
	sign := cryptomusSign(body, cfg["app_key"])

	httpReq, err := http.NewRequest(http.MethodPost, cfg["gateway_url"], bytes.NewReader(body))
	if err != nil {
		return Result{}, fmt.Errorf("payment: cryptomus request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("merchant", cfg["app_id"])
	httpReq.Header.Set("sign", sign)

	httpResp, err := HTTPClient.Do(httpReq)
	if err != nil {
		return Result{}, fmt.Errorf("payment: cryptomus request: %w", err)
	}
	defer httpResp.Body.Close()
	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return Result{}, fmt.Errorf("payment: cryptomus response: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("payment: cryptomus HTTP %d: %s", httpResp.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	var result CryptomusResult
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return Result{}, fmt.Errorf("payment: cryptomus response: %w", err)
	}
	return Result{URL: result.Result.URL, Raw: result}, nil
}

// verifyCryptomus ports the cryptomus branch of CallbackServiceImpl. The Java
// code re-serializes the payload map after removing "sign"; the ordered JSON
// parser preserves the provider's field order.
func verifyCryptomus(cfg map[string]string, body []byte) (Callback, string, error) {
	if strings.TrimSpace(cfg["app_key"]) == "" {
		return Callback{}, CryptomusFailureResponse, fmt.Errorf("%w: app_key", ErrMissingConfig)
	}

	fields, err := parseOrderedObject(body)
	if err != nil {
		return Callback{}, CryptomusFailureResponse, err
	}
	signRaw, ok := orderedValueOf(fields, "sign")
	if !ok {
		return Callback{}, CryptomusFailureResponse, fmt.Errorf("payment: cryptomus callback has no sign")
	}
	var signature string
	if err := json.Unmarshal(signRaw, &signature); err != nil {
		return Callback{}, CryptomusFailureResponse, fmt.Errorf("payment: cryptomus sign: %w", err)
	}
	if signature == "" {
		return Callback{}, CryptomusFailureResponse, fmt.Errorf("payment: cryptomus callback has no sign")
	}

	signedBody, err := marshalOrdered(fields, "sign")
	if err != nil {
		return Callback{}, CryptomusFailureResponse, err
	}
	expected := cryptomusSign(signedBody, cfg["app_key"])
	if !secureEqualFold(expected, signature) {
		return Callback{}, CryptomusFailureResponse, fmt.Errorf("payment: cryptomus callback signature mismatch")
	}

	obj, err := decodeJSONObject(body)
	if err != nil {
		return Callback{}, CryptomusFailureResponse, err
	}
	orderID := scalarString(obj["order_id"])
	if orderID == "" {
		return Callback{}, CryptomusFailureResponse, fmt.Errorf("payment: cryptomus callback has no order_id")
	}
	cb := Callback{
		Paid:          scalarString(obj["status"]) == "paid",
		OrderID:       orderID,
		TransactionID: scalarString(obj["txid"]),
		Amount:        scalarString(obj["amount"]),
		Driver:        "cryptomus",
	}
	return cb, CryptomusSuccessResponse, nil
}

func cryptomusSign(body []byte, apiKey string) string {
	return md5Hex(base64.StdEncoding.EncodeToString(body) + apiKey)
}
