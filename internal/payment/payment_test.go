package payment

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Fixed RSA key used by the Alipay tests. It was generated once with
// `openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:1024`; the
// signature vector below was produced with
// `openssl dgst -sha256 -sign priv.pem`, which is the Java RSA2 algorithm
// (SHA256withRSA / PKCS#1 v1.5).
const (
	testAlipayPrivateKey = `-----BEGIN PRIVATE KEY-----
MIICeQIBADANBgkqhkiG9w0BAQEFAASCAmMwggJfAgEAAoGBALD/cFI1PdAtiuCi
f0L/hmE11NqzPBh/QXghaibjDdxPhv/RK4yPhsVvFu7eWztcFRr9DQKOYvAb6F5T
vyKADqRVkePWlgk5dLYaNf6ZPWtjbtsq9DRuZ61sZf54t3JPPJP9eYiyG3oNnnLw
Sw05CRB283TcrcHRLxwcXjz0D3fZAgMBAAECgYEAgAtbA23W2OqJhHap4Bsg6ORb
pxdxCzvMbg6mT5mEpnO18w0sFxSh5+S0z3t2vpuf/RVBuy6sro1R7iNhq6C+dbh+
YLyTfaDTwGAnYYUDT2KuehIgq4hThHyrBu1pHouvt81u7/gR0qUqnXji3uqZr4R8
YgpMe8jYbGUSjPEt190CQQDr9UEaAskf9UzIv+4829kbC8tfR9xiINVD4TtssTWz
WPSwqy4kCBpYoSghGeXZXCi6Rx38jlMKlXoJAOS7a7xHAkEAwAgiiM19QO8ryPSY
Iwhy8vBuAoHpDzP6rUaLawOCnDu5iStkVAU5Gvm5nJRtJQscerI2FeI49jDlXNex
oQ7a3wJBAOrS63U9bHfXohDvoeMDUG9wL3elhphJ4LRrRL6JJc5VKz9fPM4zGjU2
PT+kDHFjHE02VYtxAQe5dvfa4cf8EiUCQQCvZz7UIo6kP1KJLhHA/jiw+zghBjSx
dFMm7ubuCrjEqDEiwAXWUScGItCN222OhoWu9RU+C/LnvWXj1gkkCgOVAkEAxlaD
KZghQYAMeHjnF6vfx1zVkz8TuTkwFgwzsy+gxWaIx0WX7s5lJ4yysX+PA646G+59
d1+MbPaRZT9YLFbl4w==
-----END PRIVATE KEY-----`

	testAlipayPublicKey = `-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQCw/3BSNT3QLYrgon9C/4ZhNdTa
szwYf0F4IWom4w3cT4b/0SuMj4bFbxbu3ls7XBUa/Q0CjmLwG+heU78igA6kVZHj
1pYJOXS2GjX+mT1rY27bKvQ0bmetbGX+eLdyTzyT/XmIsht6DZ5y8EsNOQkQdvN0
3K3B0S8cHF489A932QIDAQAB
-----END PUBLIC KEY-----`

	testAlipayContent = `app_id=APPID&biz_content={"out_trade_no":"ORDER123","subject":"Test Product","total_amount":"10.00"}&charset=UTF-8&format=json&method=alipay.trade.precreate&notify_url=https://pay.example.com/api/payment/callback/alipay&sign_type=RSA2&timestamp=2024-01-01 00:00:00&version=1.0`
	testAlipaySign    = "WQwPDBbAFmXFBhi4XYfp/w1tNIp1WVPVntUHYqmoLFa3cFOaojWZ1vBfHqf0s6o/Trk+QKGv2Akr8nHTkguGzR+ig42X5BOOSF0/jy7LCuGw6CEyRf0NGxBX62917fx1XCho/whVT5VL8N//yOGbRsBLrVFOjW2pc5QlO8qnOUE="
)

const testAppKey = "SECRETKEY"
const testBaseURL = "https://pay.example.com"

func TestParseConfig(t *testing.T) {
	raw := `[
		{"title":"AppId","driverType":"app_id","value":"APPID","summary":""},
		{"title":"AppKey","driverType":"app_key","value":"SECRETKEY","summary":""},
		{"title":"Duplicate","driverType":"app_id","value":"IGNORED","summary":""},
		{"title":"Port","driverType":"port","value":8080,"summary":""},
		{"title":"Missing","driverType":"","value":"x","summary":""}
	]`
	got := ParseConfig(raw)
	if got["app_id"] != "APPID" {
		t.Fatalf("first driverType entry must win, got %q", got["app_id"])
	}
	if got["app_key"] != "SECRETKEY" {
		t.Fatalf("app_key = %q", got["app_key"])
	}
	if got["port"] != "8080" {
		t.Fatalf("numeric value = %q", got["port"])
	}
	if _, ok := got[""]; ok {
		t.Fatal("empty driverType must be ignored")
	}
	if len(ParseConfig("not-json")) != 0 {
		t.Fatal("invalid JSON must return an empty map")
	}
}

func TestDriverResponses(t *testing.T) {
	cases := map[string][2]string{
		"alipay":     {"success", "failure"},
		"alipay_pc":  {"success", "failure"},
		"epay":       {"success", "final"},
		"epay_wxpay": {"success", "final"},
		"epusdt":     {"success", "fail"},
		"cryptomus":  {"success", "fail"},
		"tokenpay":   {"ok", "fail"},
		"xunhupay":   {"success", "failed"},
	}
	for driver, want := range cases {
		if got := SuccessResponse(driver); got != want[0] {
			t.Errorf("SuccessResponse(%s) = %q, want %q", driver, got, want[0])
		}
		if got := FailureResponse(driver); got != want[1] {
			t.Errorf("FailureResponse(%s) = %q, want %q", driver, got, want[1])
		}
	}
	if _, _, err := Verify("unknown", nil, "", nil, nil, nil); err == nil {
		t.Fatal("unknown driver must fail")
	}
	if _, err := Create("unknown", nil, CreateRequest{}); err == nil {
		t.Fatal("unknown driver must fail")
	}
}

func TestCreateEpay(t *testing.T) {
	cfg := map[string]string{
		"app_id":      "APPID",
		"app_key":     testAppKey,
		"gateway_url": testBaseURL + "/gateway",
		"notify_url":  testBaseURL,
		"return_url":  testBaseURL,
	}
	res, err := Create("epay_alipay", cfg, CreateRequest{
		Amount: "10.00", OrderID: "ORDER123", Subject: "Test Product", Kind: KindProduct,
	})
	if err != nil {
		t.Fatal(err)
	}
	wantSign := "6cf8cf7c93997b30e6ff2645d0b9c191"
	want := testBaseURL + "/gateway?pid=APPID&type=alipay&out_trade_no=ORDER123" +
		"&notify_url=" + testBaseURL + "/api/payment/callback/epay" +
		"&return_url=" + testBaseURL + "/user/orders" +
		"&name=Test Product&money=10.00&sign=" + wantSign + "&sign_type=MD5"
	if res.URL != want {
		t.Fatalf("epay URL:\n got %s\nwant %s", res.URL, want)
	}
}

func TestCreateXunhuPay(t *testing.T) {
	var gotForm url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			return
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"errcode":0,"errmsg":"success!","url":"https://pay.example.com/xunhu/1","url_qrcode":"weixin://qr"}`)
	}))
	defer srv.Close()

	cfg := map[string]string{
		"app_id": "APPID", "app_key": testAppKey, "gateway_url": srv.URL,
		"notify_url": testBaseURL, "return_url": testBaseURL,
	}
	res, err := Create("xunhu_alipay", cfg, CreateRequest{
		Amount: "10.00", OrderID: "ORDER123", Subject: "Test Product",
		MemberID: "MEMBER1", Kind: KindProduct,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.URL != "https://pay.example.com/xunhu/1" {
		t.Fatalf("URL = %q", res.URL)
	}
	for key, want := range map[string]string{
		"version":        "1.1",
		"lang":           "zh-cn",
		"plugins":        "MEMBER1",
		"appid":          "APPID",
		"trade_order_id": "ORDER123",
		"payment":        "alipay",
		"total_fee":      "10.00",
		"title":          "Test Product",
		"notify_url":     testBaseURL + "/api/payment/callback/xunhupay",
		"return_url":     testBaseURL + "/user/orders",
		"callback_url":   testBaseURL + "/user/orders",
	} {
		if got := gotForm.Get(key); got != want {
			t.Errorf("form[%s] = %q, want %q", key, got, want)
		}
	}
	// The fixed-vector test below pins the canonical algorithm; here we only
	// assert Create signs exactly what it posts.
	signed := make(map[string]string)
	for k, v := range gotForm {
		if k == "hash" || len(v) == 0 {
			continue
		}
		signed[k] = v[0]
	}
	if want := signMD5Sorted(signed, testAppKey, skipEmpty); gotForm.Get("hash") != want {
		t.Fatalf("hash = %q, want %q", gotForm.Get("hash"), want)
	}

	// Wechat variant uses the WAP parameters and the unsuffixed notify base.
	_, _ = Create("xunhupay_wxpay", cfg, CreateRequest{
		Amount: "10.00", OrderID: "ORDER124", Subject: "Test Product",
		MemberID: "MEMBER1", Kind: KindProduct,
	})
	if gotForm.Get("payment") != "wechat" || gotForm.Get("type") != "WAP" {
		t.Fatalf("wechat params: payment=%q type=%q", gotForm.Get("payment"), gotForm.Get("type"))
	}
	if gotForm.Get("wap_url") != testBaseURL {
		t.Fatalf("wap_url = %q", gotForm.Get("wap_url"))
	}
}

func TestCreateEpusdt(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content-type = %q", r.Header.Get("Content-Type"))
		}
		_, _ = io.WriteString(w, `{"status_code":200,"message":"ok","data":{"trade_id":"T1","order_id":"ORDER123","amount":10,"actual_amount":10,"token":"USDT","expiration_time":123,"payment_url":"https://pay.example.com/epusdt/1"},"request_id":"r1"}`)
	}))
	defer srv.Close()

	cfg := map[string]string{
		"app_key": testAppKey, "gateway_url": srv.URL,
		"notify_url": testBaseURL, "return_url": testBaseURL,
	}
	res, err := Create("epusdt", cfg, CreateRequest{
		Amount: "10.00", OrderID: "ORDER123", Kind: KindProduct,
	})
	if err != nil {
		t.Fatal(err)
	}
	wantBody := `{"order_id":"ORDER123","amount":10,"notify_url":"https://pay.example.com/api/payment/callback/epusdt","redirect_url":"https://pay.example.com/user/orders","signature":"02ec0cb01c1617753902031d79c0d8ca"}`
	if gotBody != wantBody {
		t.Fatalf("epusdt body:\n got %s\nwant %s", gotBody, wantBody)
	}
	if res.URL != "https://pay.example.com/epusdt/1" {
		t.Fatalf("URL = %q", res.URL)
	}
}

func TestCreateCryptomus(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		if r.Header.Get("merchant") != "APPID" {
			t.Errorf("merchant = %q", r.Header.Get("merchant"))
		}
		if r.Header.Get("sign") != "f574b9fc6d9c175ab08d9b542c3a58a0" {
			t.Errorf("sign = %q", r.Header.Get("sign"))
		}
		_, _ = io.WriteString(w, `{"state":0,"result":{"uuid":"u1","order_id":"ORDER123","amount":"10.00","url":"https://pay.example.com/cryptomus/1"}}`)
	}))
	defer srv.Close()

	cfg := map[string]string{
		"app_id": "APPID", "app_key": testAppKey, "gateway_url": srv.URL,
		"notify_url": testBaseURL, "return_url": testBaseURL,
	}
	res, err := Create("cryptomus", cfg, CreateRequest{
		Amount: "10.00", OrderID: "ORDER123", Kind: KindProduct,
	})
	if err != nil {
		t.Fatal(err)
	}
	wantBody := `{"currency":"CNY","network":"tron","amount":"10.00","order_id":"ORDER123","to_currency":"USDT","from_referral_code":"JR83W9","url_success":"https://pay.example.com/user/orders","url_return":"https://pay.example.com/user/orders","url_callback":"https://pay.example.com/api/payment/callback/cryptomus"}`
	if gotBody != wantBody {
		t.Fatalf("cryptomus body:\n got %s\nwant %s", gotBody, wantBody)
	}
	if res.URL != "https://pay.example.com/cryptomus/1" {
		t.Fatalf("URL = %q", res.URL)
	}
}

func TestCreateTokenPay(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = io.WriteString(w, `{"success":true,"message":"ok","data":"https://pay.example.com/tokenpay/1"}`)
	}))
	defer srv.Close()

	cfg := map[string]string{
		"app_key": testAppKey, "gateway_url": srv.URL,
		"notify_url": testBaseURL, "return_url": testBaseURL,
	}
	res, err := Create("tokenpay_usdt", cfg, CreateRequest{
		Amount: "10.00", OrderID: "ORDER123", MemberID: "MEMBER1", Kind: KindProduct,
	})
	if err != nil {
		t.Fatal(err)
	}
	wantBody := `{"outOrderId":"ORDER123","orderUserKey":"MEMBER1","actualAmount":10.00,"currency":"USDT_TRC20","notifyUrl":"https://pay.example.com/api/payment/callback/tokenpay","redirectUrl":"https://pay.example.com/user/orders","signature":"bbd945314856e8401af9648be71e5f05"}`
	if gotBody != wantBody {
		t.Fatalf("tokenpay body:\n got %s\nwant %s", gotBody, wantBody)
	}
	if res.URL != "https://pay.example.com/tokenpay/1" {
		t.Fatalf("URL = %q", res.URL)
	}
}

func TestAlipayRSA2Vector(t *testing.T) {
	sign, err := rsa2Sign(testAlipayContent, testAlipayPrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	if sign != testAlipaySign {
		t.Fatalf("RSA2 signature = %q, want %q", sign, testAlipaySign)
	}
	ok, err := rsa2Verify(testAlipayContent, testAlipaySign, testAlipayPublicKey)
	if err != nil || !ok {
		t.Fatalf("RSA2 verify = %v, %v", ok, err)
	}
	if ok, _ := rsa2Verify(testAlipayContent+"x", testAlipaySign, testAlipayPublicKey); ok {
		t.Fatal("tampered content must not verify")
	}
}

func TestCreateAlipayFaceToFace(t *testing.T) {
	var form url.Values
	var query url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			return
		}
		form = r.PostForm
		query = r.URL.Query()
		// Signature covers every non-empty request parameter except sign.
		signed := make(map[string]string)
		for k := range r.Form {
			if k == "sign" {
				continue
			}
			signed[k] = r.Form.Get(k)
		}
		ok, err := rsa2Verify(canonicalSorted(signed, skipEmpty), r.Form.Get("sign"), testAlipayPublicKey)
		if err != nil || !ok {
			t.Errorf("alipay request signature invalid: %v %v", ok, err)
		}
		_, _ = io.WriteString(w, `{"alipay_trade_precreate_response":{"code":"10000","msg":"Success","qr_code":"https://qr.alipay.com/abc"},"sign":"ignored"}`)
	}))
	defer srv.Close()

	cfg := map[string]string{
		"app_id": "APPID", "private_key": testAlipayPrivateKey,
		"alipay_public_key": testAlipayPublicKey,
		"gateway_url":       srv.URL,
		"notify_url":        testBaseURL, "return_url": testBaseURL,
	}
	res, err := Create("alipay", cfg, CreateRequest{
		Amount: "10.00", OrderID: "ORDER123", Subject: "Test Product", Kind: KindProduct,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.URL != "https://qr.alipay.com/abc" {
		t.Fatalf("URL = %q", res.URL)
	}
	if query.Get("method") != "alipay.trade.precreate" || query.Get("app_id") != "APPID" {
		t.Fatalf("query method/app_id = %q/%q", query.Get("method"), query.Get("app_id"))
	}
	if query.Get("notify_url") != testBaseURL+"/api/payment/callback/alipay" {
		t.Fatalf("notify_url = %q", query.Get("notify_url"))
	}
	var biz alipayPrecreateBiz
	if err := json.Unmarshal([]byte(form.Get("biz_content")), &biz); err != nil {
		t.Fatal(err)
	}
	if biz.OutTradeNo != "ORDER123" || biz.TotalAmount != "10.00" || biz.Subject != "Test Product" {
		t.Fatalf("biz = %+v", biz)
	}
}

func TestCreateAlipayPage(t *testing.T) {
	cfg := map[string]string{
		"app_id": "APPID", "private_key": testAlipayPrivateKey,
		"alipay_public_key": testAlipayPublicKey,
		"gateway_url":       "https://openapi.alipay.com/gateway.do",
		"notify_url":        testBaseURL, "return_url": testBaseURL,
	}
	res, err := Create("alipay_pc", cfg, CreateRequest{
		Amount: "10.00", OrderID: "ORDER123", Subject: "Test Product", Kind: KindProduct,
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(res.URL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("method") != "alipay.trade.page.pay" {
		t.Fatalf("method = %q", q.Get("method"))
	}
	if q.Get("return_url") != testBaseURL+"/user/orders" {
		t.Fatalf("return_url = %q", q.Get("return_url"))
	}
	signed := make(map[string]string)
	for k := range q {
		if k == "sign" {
			continue
		}
		signed[k] = q.Get(k)
	}
	ok, err := rsa2Verify(canonicalSorted(signed, skipEmpty), q.Get("sign"), testAlipayPublicKey)
	if err != nil || !ok {
		t.Fatalf("page pay signature invalid: %v %v", ok, err)
	}
	var biz alipayPageBiz
	if err := json.Unmarshal([]byte(q.Get("biz_content")), &biz); err != nil {
		t.Fatal(err)
	}
	if biz.ProductCode != "FAST_INSTANT_TRADE_PAY" {
		t.Fatalf("product_code = %q", biz.ProductCode)
	}
}

func TestVerifyAlipay(t *testing.T) {
	params := map[string]string{
		"app_id":       "APPID",
		"out_trade_no": "ORDER123",
		"trade_no":     "TX123",
		"total_amount": "10.00",
		"trade_status": "TRADE_SUCCESS",
		"sign_type":    "RSA2",
	}
	// Alipay/EasySDK signs every notification field except sign and sign_type.
	signParams := make(map[string]string, len(params))
	for k, v := range params {
		if k == "sign_type" {
			continue
		}
		signParams[k] = v
	}
	sign, err := rsa2Sign(canonicalSorted(signParams, nil), testAlipayPrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	params["sign"] = sign
	body := []byte(url.Values(toValues(params)).Encode())

	cb, resp, err := Verify("alipay", map[string]string{"alipay_public_key": testAlipayPublicKey},
		"application/x-www-form-urlencoded", nil, body, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp != AlipaySuccessResponse {
		t.Fatalf("response = %q", resp)
	}
	if !cb.Paid || cb.OrderID != "ORDER123" || cb.TransactionID != "TX123" || cb.Amount != "10.00" || cb.Driver != "alipay" {
		t.Fatalf("callback = %+v", cb)
	}

	bad := url.Values(toValues(params))
	bad.Set("sign", "AAAA")
	if _, resp, err := Verify("alipay", map[string]string{"alipay_public_key": testAlipayPublicKey},
		"application/x-www-form-urlencoded", nil, []byte(bad.Encode()), nil); err == nil || resp != AlipayFailureResponse {
		t.Fatalf("tampered signature: resp=%q err=%v", resp, err)
	}

	// A signed WAIT_BUYER_PAY notification is valid but not paid.
	delete(params, "sign")
	params["trade_status"] = "WAIT_BUYER_PAY"
	signParams["trade_status"] = "WAIT_BUYER_PAY"
	sign, _ = rsa2Sign(canonicalSorted(signParams, nil), testAlipayPrivateKey)
	params["sign"] = sign
	cb, resp, err = Verify("alipay", map[string]string{"alipay_public_key": testAlipayPublicKey},
		"application/x-www-form-urlencoded", nil, []byte(url.Values(toValues(params)).Encode()), nil)
	if err != nil || resp != AlipaySuccessResponse || cb.Paid {
		t.Fatalf("unpaid callback: %+v resp=%q err=%v", cb, resp, err)
	}
}

func TestVerifyEpay(t *testing.T) {
	params := map[string]string{
		"pid":          "APPID",
		"trade_no":     "TX123",
		"out_trade_no": "ORDER123",
		"type":         "alipay",
		"name":         "Test Product",
		"money":        "10.00",
		"return_url":   testBaseURL + "/user/orders",
		"notify_url":   testBaseURL + "/api/payment/callback/epay",
		"trade_status": "TRADE_SUCCESS",
		"sign":         "64e670cc4e7a44ef64b960997bcf1574",
		"sign_type":    "MD5",
	}
	cb, resp, err := Verify("epay_alipay", map[string]string{"app_key": testAppKey},
		"application/x-www-form-urlencoded", nil, []byte(url.Values(toValues(params)).Encode()), nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp != EpaySuccessResponse || !cb.Paid || cb.OrderID != "ORDER123" || cb.TransactionID != "TX123" {
		t.Fatalf("callback = %+v resp=%q", cb, resp)
	}

	bad := url.Values(toValues(params))
	bad.Set("money", "99.00")
	if _, resp, err := Verify("epay_alipay", map[string]string{"app_key": testAppKey},
		"application/x-www-form-urlencoded", nil, []byte(bad.Encode()), nil); err == nil || resp != EpayFailureResponse {
		t.Fatalf("tampered callback: resp=%q err=%v", resp, err)
	}
}

func TestVerifyXunhuPay(t *testing.T) {
	params := map[string]string{
		"trade_order_id": "ORDER123",
		"total_fee":      "10.00",
		"transaction_id": "TX123",
		"open_order_id":  "OPEN1",
		"order_title":    "Test Product",
		"status":         "OD",
		"plugins":        "MEMBER1",
		"appid":          "APPID",
		"time":           "1700000000",
		"nonce_str":      "123456789",
		"hash":           "ca42b944e385ef015d3561e72c8f8678",
	}
	cb, resp, err := Verify("xunhupay", map[string]string{"app_key": testAppKey},
		"application/x-www-form-urlencoded", nil, []byte(url.Values(toValues(params)).Encode()), nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp != XunhuSuccessResponse || !cb.Paid || cb.OrderID != "ORDER123" || cb.TransactionID != "TX123" {
		t.Fatalf("callback = %+v resp=%q", cb, resp)
	}

	bad := url.Values(toValues(params))
	bad.Set("hash", "00000000000000000000000000000000")
	if _, resp, err := Verify("xunhupay", map[string]string{"app_key": testAppKey},
		"application/x-www-form-urlencoded", nil, []byte(bad.Encode()), nil); err == nil || resp != XunhuFailureResponse {
		t.Fatalf("tampered callback: resp=%q err=%v", resp, err)
	}
}

func TestVerifyEpusdt(t *testing.T) {
	// Java vector: after the callback service's
	// setScale(2, HALF_UP).stripTrailingZeros(), Jackson writes amount as 1E+1
	// and reads it back as Double 10.0; actual_amount stays 10.00 in the
	// BigDecimal and is also read back as 10.0. An unknown field is ignored by
	// the Spring binder and therefore does not participate in the signature.
	body := `{"trade_id":"TRADE1","order_id":"ORDER123","amount":"10.00","actual_amount":"10.00","token":"USDT","block_transaction_id":"BLOCK1","signature":"0e060199306108833e8c88cb39fa5180","status":2,"extra":"ignored"}`
	cb, resp, err := Verify("epusdt", map[string]string{"app_key": testAppKey},
		"application/json", nil, []byte(body), nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp != EpusdtSuccessResponse || !cb.Paid || cb.OrderID != "ORDER123" || cb.TransactionID != "BLOCK1" || cb.Amount != "10.00" {
		t.Fatalf("callback = %+v resp=%q", cb, resp)
	}

	bad := strings.Replace(body, `"amount":"10.00"`, `"amount":"99.00"`, 1)
	if _, resp, err := Verify("epusdt", map[string]string{"app_key": testAppKey},
		"application/json", nil, []byte(bad), nil); err == nil || resp != EpusdtFailureResponse {
		t.Fatalf("tampered callback: resp=%q err=%v", resp, err)
	}

	// Java vector for 123.00: the stripped amount stays integral in JSON and is
	// therefore read back as Integer 123, while actual_amount becomes 123.0.
	integerAmount := `{"trade_id":"TRADE1","order_id":"ORDER123","amount":"123.00","actual_amount":"123.00","token":"USDT","block_transaction_id":"BLOCK1","signature":"4e81809d3c7895a6a9be41c5fd60f86d","status":2}`
	if cb, resp, err := Verify("epusdt", map[string]string{"app_key": testAppKey},
		"application/json", nil, []byte(integerAmount), nil); err != nil || resp != EpusdtSuccessResponse || !cb.Paid {
		t.Fatalf("integer amount callback: %+v resp=%q err=%v", cb, resp, err)
	}

	// Valid signature with a non-paid status is acknowledged but not granted.
	unpaid := `{"trade_id":"TRADE1","order_id":"ORDER123","amount":"10.00","actual_amount":"10.00","token":"USDT","block_transaction_id":"BLOCK1","signature":"17736d888ca9999c79609ea66367c4f5","status":0}`
	if cb, resp, err := Verify("epusdt", map[string]string{"app_key": testAppKey},
		"application/json", nil, []byte(unpaid), nil); err != nil || resp != EpusdtSuccessResponse || cb.Paid {
		t.Fatalf("unpaid callback: %+v resp=%q err=%v", cb, resp, err)
	}
}

func TestEpusdtCallbackAmountFormatting(t *testing.T) {
	// Expected strings come from the Java pipeline:
	// BigDecimal.setScale(2, HALF_UP).stripTrailingZeros() ->
	// Jackson serialize -> Map<String,Object> value.toString().
	cases := map[string]string{
		"10.00":  "10.0",
		"123.00": "123",
		"0.50":   "0.5",
		"10":     "10.0",
		"0.00":   "0",
		"10.10":  "10.1",
	}
	for raw, want := range cases {
		got, err := epusdtCallbackAmountString(raw)
		if err != nil {
			t.Errorf("amount %q: %v", raw, err)
			continue
		}
		if got != want {
			t.Errorf("amount %q = %q, want %q", raw, got, want)
		}
	}
	if _, err := epusdtCallbackAmountString("not-a-number"); err == nil {
		t.Fatal("invalid amount must fail")
	}
}

func TestVerifyCryptomus(t *testing.T) {
	body := `{"type":"payment","uuid":"u1","order_id":"ORDER123","amount":"10.00","txid":"TX123","status":"paid","sign":"9357fd27afc07765a11aae62d64f9997"}`
	cb, resp, err := Verify("cryptomus", map[string]string{"app_key": testAppKey}, "application/json", nil, []byte(body), nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp != CryptomusSuccessResponse || !cb.Paid || cb.OrderID != "ORDER123" || cb.TransactionID != "TX123" || cb.Amount != "10.00" {
		t.Fatalf("callback = %+v resp=%q", cb, resp)
	}

	// Field order is part of the Cryptomus signature; swapping two fields
	// without recomputing the signature must fail.
	reordered := `{"uuid":"u1","type":"payment","order_id":"ORDER123","amount":"10.00","txid":"TX123","status":"paid","sign":"9357fd27afc07765a11aae62d64f9997"}`
	if _, resp, err := Verify("cryptomus", map[string]string{"app_key": testAppKey}, "application/json", nil, []byte(reordered), nil); err == nil || resp != CryptomusFailureResponse {
		t.Fatalf("reordered callback: resp=%q err=%v", resp, err)
	}

	unpaid := `{"type":"payment","uuid":"u1","order_id":"ORDER123","amount":"10.00","txid":"TX123","status":"check","sign":"2e236fd574a2a7d4a892f4e32606da41"}`
	cb, resp, err = Verify("cryptomus", map[string]string{"app_key": testAppKey}, "application/json", nil, []byte(unpaid), nil)
	if err != nil || resp != CryptomusSuccessResponse || cb.Paid {
		t.Fatalf("unpaid callback: %+v resp=%q err=%v", cb, resp, err)
	}
}

func TestVerifyTokenPay(t *testing.T) {
	obj := map[string]any{
		"Id":                 "TP1",
		"BlockTransactionId": "BLOCK1",
		"OutOrderId":         "ORDER123",
		"OrderUserKey":       "MEMBER1",
		"PayTime":            "2024-01-01 00:00:00",
		"BlockchainName":     "tron",
		"Currency":           "USDT_TRC20",
		"CurrencyName":       "USDT",
		"BaseCurrency":       "CNY",
		"Amount":             "10.00",
		"ActualAmount":       "10.00",
		"FromAddress":        "FROM",
		"ToAddress":          "TO",
		"Status":             1,
		"PassThroughInfo":    "",
		"Signature":          "be1dcab8d2c85a14fcaa5d010d8fab98",
	}
	body, err := json.Marshal(obj)
	if err != nil {
		t.Fatal(err)
	}
	cb, resp, err := Verify("tokenpay_usdt", map[string]string{"app_key": testAppKey}, "application/json", nil, body, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp != TokenPaySuccessResponse || !cb.Paid || cb.OrderID != "ORDER123" || cb.TransactionID != "BLOCK1" || cb.Amount != "10.00" {
		t.Fatalf("callback = %+v resp=%q", cb, resp)
	}

	bad := make(map[string]any, len(obj))
	for k, v := range obj {
		bad[k] = v
	}
	bad["Amount"] = "99.00"
	body, _ = json.Marshal(bad)
	if _, resp, err := Verify("tokenpay_usdt", map[string]string{"app_key": testAppKey}, "application/json", nil, body, nil); err == nil || resp != TokenPayFailureResponse {
		t.Fatalf("tampered callback: resp=%q err=%v", resp, err)
	}
}

func toValues(m map[string]string) url.Values {
	values := make(url.Values, len(m))
	for k, v := range m {
		values.Set(k, v)
	}
	return values
}
