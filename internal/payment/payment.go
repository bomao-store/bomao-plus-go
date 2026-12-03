// Package payment is the Go port of the Java payment subsystem located at
// com.bomaos.common.core.payment. It exposes a driver-oriented API that works
// on raw request data, so handlers can use it without importing gin.
//
// Six drivers are ported:
//
//	alipay     AlipayUtil (EasySDK face-to-face precreate + PC page pay)
//	epay       EpaymentUtil
//	epusdt     EpusdtPayment / Epusdt
//	cryptomus  CryptomusUtils
//	tokenpay   TokenPayPayment
//	xunhupay   XunhuPayment
//
// All success and failure bodies returned to the providers are identical to
// the Java implementation:
//
//	alipay     success / failure
//	epay       success / final
//	epusdt     success / fail
//	cryptomus  success / fail
//	tokenpay   ok      / fail
//	xunhupay   success / failed
package payment

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Kind mirrors com.bomaos.common.core.payment.utils.PaymentType.
type Kind string

const (
	KindProduct  Kind = "product"  // PRODUCT_PURCHASE
	KindRecharge Kind = "recharge" // BALANCE_RECHARGE
	KindAgent    Kind = "agent"    // AGENT_JOIN
)

// CreateRequest is the provider-independent input of Create.
type CreateRequest struct {
	Amount    string // decimal string
	OrderID   string
	Subject   string
	MemberID  string
	Kind      Kind
	ReturnURL string // optional base/override; config return_url is used when empty
	NotifyURL string // optional base/override; config notify_url is used when empty
}

// Result is the result of a Create call. URL is what the caller should send to
// the browser: a QR code payload for Alipay face-to-face, a redirect URL for
// Alipay PC/TokenPay/Xunhupay/Epay, or the provider hosted payment page for
// Epusdt/Cryptomus. Raw contains the decoded provider response when any.
type Result struct {
	URL string
	Raw any
}

// Callback is the provider-independent representation of a verified notify.
type Callback struct {
	Paid          bool
	OrderID       string
	TransactionID string
	Amount        string
	Driver        string
}

// Response bodies providers expect. They are exported so handlers can answer
// a callback even when Verify fails before returning a body.
const (
	AlipaySuccessResponse    = "success"
	AlipayFailureResponse    = "failure"
	EpaySuccessResponse      = "success"
	EpayFailureResponse      = "final"
	EpusdtSuccessResponse    = "success"
	EpusdtFailureResponse    = "fail"
	CryptomusSuccessResponse = "success"
	CryptomusFailureResponse = "fail"
	TokenPaySuccessResponse  = "ok"
	TokenPayFailureResponse  = "fail"
	XunhuSuccessResponse     = "success"
	XunhuFailureResponse     = "failed"
)

// HTTPClient is used by all drivers. It is a variable so callers and tests can
// substitute a client with a custom transport or timeout.
var HTTPClient = &http.Client{Timeout: 25 * time.Second}

var (
	// ErrUnsupportedDriver is returned for unknown driver names.
	ErrUnsupportedDriver = errors.New("payment: unsupported driver")
	// ErrMissingConfig is returned when a required config entry is absent.
	ErrMissingConfig = errors.New("payment: missing config")
)

// PayConfigItem mirrors com.bomaos.common.core.payment.utils.PaymentConfig.
type PayConfigItem struct {
	Title      string `json:"title"`
	DriverType string `json:"driverType"`
	Value      any    `json:"value"`
	Summary    string `json:"summary"`
}

// ParseConfig converts the JSON array stored in sys_pay_config.config into a
// map keyed by driverType. Like PaymentUtil.findByPaymentType the first entry
// with a given driverType wins.
func ParseConfig(raw string) map[string]string {
	out := make(map[string]string)
	if strings.TrimSpace(raw) == "" {
		return out
	}

	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var items []PayConfigItem
	if err := dec.Decode(&items); err != nil {
		return out
	}

	for _, item := range items {
		key := strings.TrimSpace(item.DriverType)
		if key == "" {
			continue
		}
		if _, exists := out[key]; exists {
			continue
		}
		out[key] = configValueString(item.Value)
	}
	return out
}

func configValueString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		return x.String()
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return javaDoubleString(x)
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

// Create starts a payment with the given driver.
func Create(driver string, cfg map[string]string, req CreateRequest) (Result, error) {
	if cfg == nil {
		cfg = map[string]string{}
	}
	if _, err := req.normalizedKind(); err != nil {
		return Result{}, err
	}

	switch driverFamily(driver) {
	case "alipay":
		if isAlipayPC(driver) {
			return createAlipayPage(driver, cfg, req)
		}
		return createAlipayFaceToFace(driver, cfg, req)
	case "epay":
		return createEpay(driver, cfg, req)
	case "epusdt":
		return createEpusdt(driver, cfg, req)
	case "cryptomus":
		return createCryptomus(driver, cfg, req)
	case "tokenpay":
		return createTokenPay(driver, cfg, req)
	case "xunhupay":
		return createXunhuPay(driver, cfg, req)
	}
	return Result{}, fmt.Errorf("%w: %q", ErrUnsupportedDriver, driver)
}

// Verify parses and validates a provider callback. It never touches a
// database. On success it returns the parsed callback and the exact body the
// provider expects (for example "success"). On a malformed or unsigned
// payload it returns the provider's failure body together with an error.
//
// A signed notification whose status is not a paid status is still returned
// without error; Callback.Paid is false in that case so the handler can
// acknowledge it without granting value.
func Verify(driver string, cfg map[string]string, contentType string, query map[string][]string, body []byte, headers map[string]string) (Callback, string, error) {
	if cfg == nil {
		cfg = map[string]string{}
	}
	ct := effectiveContentType(contentType, headers)

	switch driverFamily(driver) {
	case "alipay":
		params, err := formParamsJoined(query, body)
		if err != nil {
			return Callback{}, AlipayFailureResponse, err
		}
		return verifyAlipay(cfg, params)
	case "epay":
		params, err := formParamsFirst(query, body)
		if err != nil {
			return Callback{}, EpayFailureResponse, err
		}
		return verifyEpay(cfg, params)
	case "epusdt":
		obj, err := jsonParams(query, body, ct)
		if err != nil {
			return Callback{}, EpusdtFailureResponse, err
		}
		return verifyEpusdt(cfg, obj)
	case "cryptomus":
		return verifyCryptomus(cfg, body)
	case "tokenpay":
		obj, err := jsonParams(query, body, ct)
		if err != nil {
			return Callback{}, TokenPayFailureResponse, err
		}
		return verifyTokenPay(cfg, obj)
	case "xunhupay":
		params, err := formParamsFirst(query, body)
		if err != nil {
			return Callback{}, XunhuFailureResponse, err
		}
		return verifyXunhuPay(cfg, params)
	}
	return Callback{}, "", fmt.Errorf("%w: %q", ErrUnsupportedDriver, driver)
}

// SuccessResponse returns the body the driver expects after a successfully
// processed notification.
func SuccessResponse(driver string) string {
	switch driverFamily(driver) {
	case "alipay":
		return AlipaySuccessResponse
	case "epay":
		return EpaySuccessResponse
	case "epusdt":
		return EpusdtSuccessResponse
	case "cryptomus":
		return CryptomusSuccessResponse
	case "tokenpay":
		return TokenPaySuccessResponse
	case "xunhupay":
		return XunhuSuccessResponse
	}
	return ""
}

// FailureResponse returns the body the driver expects for a rejected
// notification.
func FailureResponse(driver string) string {
	switch driverFamily(driver) {
	case "alipay":
		return AlipayFailureResponse
	case "epay":
		return EpayFailureResponse
	case "epusdt":
		return EpusdtFailureResponse
	case "cryptomus":
		return CryptomusFailureResponse
	case "tokenpay":
		return TokenPayFailureResponse
	case "xunhupay":
		return XunhuFailureResponse
	}
	return ""
}

func (r CreateRequest) normalizedKind() (Kind, error) {
	switch r.Kind {
	case "", KindProduct:
		return KindProduct, nil
	case KindRecharge, KindAgent:
		return r.Kind, nil
	default:
		return "", fmt.Errorf("payment: unknown kind %q", r.Kind)
	}
}

// driverFamily collapses driver variants (epay_alipay, cryptomus_eth, ...) to
// the Java driver class that implements them.
func driverFamily(driver string) string {
	d := strings.ToLower(strings.TrimSpace(driver))
	switch {
	case d == "alipay" || strings.HasPrefix(d, "alipay_"):
		return "alipay"
	case strings.HasPrefix(d, "epusdt"):
		return "epusdt"
	case strings.HasPrefix(d, "epay"):
		return "epay"
	case strings.HasPrefix(d, "cryptomus"):
		return "cryptomus"
	case strings.HasPrefix(d, "tokenpay"):
		return "tokenpay"
	case strings.Contains(d, "xunhu"):
		return "xunhupay"
	default:
		return ""
	}
}

func isAlipayPC(driver string) bool {
	d := strings.ToLower(driver)
	return d == "alipay_pc" || strings.Contains(d, "_pc") || strings.Contains(d, "page")
}

func providerName(driver string) string {
	switch driverFamily(driver) {
	case "xunhupay":
		return "xunhupay"
	default:
		return driverFamily(driver)
	}
}

// notifyPath mirrors the per-PaymentType callback paths built by the Java
// drivers, for example notify_url + "/api/payment/callback/alipay".
func notifyPath(kind Kind, driver string) string {
	provider := providerName(driver)
	switch kind {
	case KindRecharge:
		return "/api/payment/recharge/callback/" + provider
	case KindAgent:
		return "/api/payment/agent/callback/" + provider
	default:
		return "/api/payment/callback/" + provider
	}
}

// returnPath mirrors the return_url suffixes used by the Java drivers.
func returnPath(kind Kind) string {
	switch kind {
	case KindRecharge:
		return "/user/wallet"
	case KindAgent:
		return "/user/join-agent"
	default:
		return "/user/orders"
	}
}

func notifyBase(cfg map[string]string, req CreateRequest) string {
	if strings.TrimSpace(req.NotifyURL) != "" {
		return req.NotifyURL
	}
	return cfg["notify_url"]
}

func returnBase(cfg map[string]string, req CreateRequest) string {
	if strings.TrimSpace(req.ReturnURL) != "" {
		return req.ReturnURL
	}
	return cfg["return_url"]
}

func buildNotifyURL(cfg map[string]string, req CreateRequest, driver string) string {
	return appendURLPath(notifyBase(cfg, req), notifyPath(reqKind(req), driver))
}

func buildReturnURL(cfg map[string]string, req CreateRequest) string {
	return appendURLPath(returnBase(cfg, req), returnPath(reqKind(req)))
}

func reqKind(req CreateRequest) Kind {
	kind, err := req.normalizedKind()
	if err != nil {
		return KindProduct
	}
	return kind
}

// appendURLPath appends a path to a base URL. If the base already ends with
// the target path it is returned untouched, which lets callers pass either a
// domain (Java semantics) or an already complete callback URL.
func appendURLPath(base, path string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		return ""
	}
	if u, err := url.Parse(base); err == nil && u.Scheme != "" {
		current := strings.TrimRight(u.Path, "/")
		if strings.HasSuffix(current, path) {
			return u.String()
		}
		u.Path = current + path
		return u.String()
	}
	trimmed := strings.TrimRight(base, "/")
	if strings.HasSuffix(trimmed, path) {
		return trimmed
	}
	return trimmed + path
}

func subjectOf(req CreateRequest) string {
	if strings.TrimSpace(req.Subject) != "" {
		return req.Subject
	}
	return req.OrderID
}

func requireConfig(cfg map[string]string, keys ...string) error {
	for _, key := range keys {
		if strings.TrimSpace(cfg[key]) == "" {
			return fmt.Errorf("%w: %s", ErrMissingConfig, key)
		}
	}
	return nil
}

func effectiveContentType(contentType string, headers map[string]string) string {
	if strings.TrimSpace(contentType) != "" {
		return contentType
	}
	for k, v := range headers {
		if strings.EqualFold(k, "Content-Type") {
			return v
		}
	}
	return ""
}

func headerValue(headers map[string]string, name string) string {
	for k, v := range headers {
		if strings.EqualFold(k, name) {
			return v
		}
	}
	return ""
}

// formParamsFirst reproduces RequestParamsUtil.getParameterMap: query and form
// values are merged and the first value of each name is used.
func formParamsFirst(query map[string][]string, body []byte) (map[string]string, error) {
	all, err := mergedFormValues(query, body)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(all))
	for k, values := range all {
		if len(values) > 0 {
			out[k] = values[0]
		}
	}
	return out, nil
}

// formParamsJoined reproduces the Alipay callback controller: multiple values
// of one parameter are joined with commas.
func formParamsJoined(query map[string][]string, body []byte) (map[string]string, error) {
	all, err := mergedFormValues(query, body)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(all))
	for k, values := range all {
		out[k] = strings.Join(values, ",")
	}
	return out, nil
}

func mergedFormValues(query map[string][]string, body []byte) (map[string][]string, error) {
	merged := make(map[string][]string)
	for k, values := range query {
		merged[k] = append([]string(nil), values...)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return merged, nil
	}
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, fmt.Errorf("payment: malformed form body: %w", err)
	}
	for k, v := range values {
		merged[k] = append(merged[k], v...)
	}
	return merged, nil
}

// jsonParams decodes a JSON callback body. When body is empty it falls back to
// the query string, with query values treated as strings.
func jsonParams(query map[string][]string, body []byte, contentType string) (map[string]any, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		out := make(map[string]any, len(query))
		for k, values := range query {
			if len(values) > 0 {
				out[k] = values[0]
			}
		}
		return out, nil
	}
	if strings.Contains(strings.ToLower(contentType), "application/x-www-form-urlencoded") {
		form, err := url.ParseQuery(string(body))
		if err != nil {
			return nil, fmt.Errorf("payment: malformed form body: %w", err)
		}
		out := make(map[string]any, len(form))
		for k, values := range form {
			if len(values) > 0 {
				out[k] = values[0]
			}
		}
		return out, nil
	}
	return decodeJSONObject(body)
}

func decodeJSONObject(body []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil {
		return nil, fmt.Errorf("payment: malformed JSON body: %w", err)
	}
	if obj == nil {
		return nil, errors.New("payment: malformed JSON body: expected object")
	}
	return obj, nil
}

// sortedKeys returns the map keys in the ASCII order used by Java's
// Arrays.sort / TreeMap.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
