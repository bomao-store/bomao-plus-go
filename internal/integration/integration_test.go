package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"bomaos-admin-api-go/internal/model"
)

func TestSignAndVerify(t *testing.T) {
	const secret = "test-secret"
	body := []byte(`{"sku_id":12,"quantity":1}`)
	timestamp := time.Now().Unix()
	signature := Sign(secret, http.MethodPost, "/api/v1/upstream/orders", timestamp, body)
	if !Verify(secret, http.MethodPost, "/api/v1/upstream/orders", signature, timestamp, body) {
		t.Fatal("expected signature to verify")
	}
	if Verify(secret, http.MethodPost, "/api/v1/upstream/orders", signature, timestamp, []byte(`{}`)) {
		t.Fatal("signature should not verify for a different body")
	}
	if Verify("wrong", http.MethodPost, "/api/v1/upstream/orders", signature, timestamp, body) {
		t.Fatal("signature should not verify with a different secret")
	}
}

func TestTimestampWindow(t *testing.T) {
	if !TimestampValid(time.Now().Unix()) {
		t.Fatal("current timestamp should be valid")
	}
	if TimestampValid(time.Now().Add(-5 * time.Minute).Unix()) {
		t.Fatal("stale timestamp should be rejected")
	}
}

func TestCalculateLocalPrice(t *testing.T) {
	cases := []struct {
		name   string
		price  string
		rate   string
		markup string
		mode   string
		want   string
	}{
		{name: "exchange and markup", price: "10", rate: "7", markup: "10", mode: "none", want: "77"},
		{name: "ceil integer", price: "10.01", rate: "1", markup: "0", mode: "ceil_int", want: "11"},
		{name: "ceil tenth", price: "10.01", rate: "1", markup: "0", mode: "ceil_tenth", want: "10.1"},
		{name: "round to cents", price: "10.006", rate: "1", markup: "0", mode: "none", want: "10.01"},
		{name: "invalid exchange falls back to one", price: "12.5", rate: "0", markup: "0", mode: "none", want: "12.5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateLocalPrice(
				decimal.RequireFromString(tc.price),
				decimal.RequireFromString(tc.rate),
				decimal.RequireFromString(tc.markup),
				tc.mode,
			)
			if got.String() != tc.want {
				t.Fatalf("got %s, want %s", got.String(), tc.want)
			}
		})
	}
}

func TestResolveCategoryMarkup(t *testing.T) {
	parents := map[int]int{12: 10, 10: 0}
	markups := map[string]float64{"10": 5}
	if got := ResolveCategoryMarkup(decimal.NewFromInt(2), markups, 12, parents); got.String() != "5" {
		t.Fatalf("expected parent markup 5, got %s", got.String())
	}
	if got := ResolveCategoryMarkup(decimal.NewFromInt(2), markups, 99, parents); got.String() != "2" {
		t.Fatalf("expected default markup 2, got %s", got.String())
	}
}

func TestNormalizeCategoryMarkups(t *testing.T) {
	result := NormalizeCategoryMarkups(map[string]float64{
		"12": 10, "bad": 3, "0": 4, "13": -1,
	})
	if result == nil || *result != `{"12":10}` {
		t.Fatalf("unexpected normalized markups: %v", result)
	}
}

func TestValidateCallbackURL(t *testing.T) {
	if err := ValidateCallbackURL("https://example.com/api/callback"); err != nil {
		t.Fatalf("expected public URL to pass: %v", err)
	}
	for _, raw := range []string{
		"http://localhost/callback",
		"http://127.0.0.1/callback",
		"http://192.168.1.2/callback",
		"ftp://example.com/callback",
		"not-a-url",
	} {
		if err := ValidateCallbackURL(raw); err == nil {
			t.Fatalf("expected %q to be rejected", raw)
		}
	}
}

func TestParseManualForm(t *testing.T) {
	jsonRaw := `{"username":"alice","region":"cn"}`
	if got := parseManualForm(&jsonRaw); got["username"] != "alice" || got["region"] != "cn" {
		t.Fatalf("unexpected JSON form parse: %#v", got)
	}
	javaRaw := `{username=alice, region=cn}`
	if got := parseManualForm(&javaRaw); got["username"] != "alice" || got["region"] != "cn" {
		t.Fatalf("unexpected Java map form parse: %#v", got)
	}
	empty := " "
	if got := parseManualForm(&empty); got != nil {
		t.Fatalf("expected nil for empty form, got %#v", got)
	}
}

func TestIsOrderDelivered(t *testing.T) {
	card := "CARD-123"
	// Auto-delivered card orders stay at status=paid with the payload filled.
	if !IsOrderDelivered(&model.Orders{
		Status: webPtr(model.OrderStatusPaid), ShippingType: webPtr(0), CardSecretInfo: &card,
	}) {
		t.Fatal("paid card order with payload should count as delivered")
	}
	if IsOrderDelivered(&model.Orders{
		Status: webPtr(model.OrderStatusPaid), ShippingType: webPtr(1), CardSecretInfo: &card,
	}) {
		t.Fatal("manual shipping order should not count as delivered")
	}
	if !IsOrderDelivered(&model.Orders{Status: webPtr(model.OrderStatusDelivered)}) {
		t.Fatal("status=3 should count as delivered")
	}
	if IsOrderDelivered(&model.Orders{Status: webPtr(model.OrderStatusRefunded), CardSecretInfo: &card}) {
		t.Fatal("refunded order should not count as delivered")
	}
}

func TestLocalizedTextAndStatusMapping(t *testing.T) {
	text := PickLocalizedText(LocalizedText{"en": "Product", "zh-CN": "商品"}, "fallback")
	if text != "商品" {
		t.Fatalf("expected Chinese text, got %q", text)
	}
	cases := map[string]string{
		"completed":          "delivered",
		"fulfilled":          "delivered",
		"cancelled":          "canceled",
		"partially_refunded": "partially_refunded",
	}
	for input, want := range cases {
		if got := MapUpstreamStatus(input); got != want {
			t.Fatalf("MapUpstreamStatus(%q) = %q, want %q", input, got, want)
		}
	}
}
