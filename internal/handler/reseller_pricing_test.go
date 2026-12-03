package handler

import (
	"testing"

	"github.com/shopspring/decimal"

	"bomaos-admin-api-go/internal/model"
)

func dec(value string) decimal.Decimal {
	parsed, err := decimal.NewFromString(value)
	if err != nil {
		panic(err)
	}
	return parsed
}

func TestResolveResellerUnitPriority(t *testing.T) {
	profile := &model.ResellerProfile{
		DefaultMarkupPercent: model.Ptr(dec("10")),
		MaxMarkupPercent:     model.Ptr(dec("50")),
	}
	productSetting := &model.ResellerProductSetting{
		Id:            1,
		ProductId:     1,
		PricingMode:   model.Ptr(resellerPricingMarkup),
		MarkupPercent: model.Ptr(dec("20")),
	}
	skuSetting := &model.ResellerProductSetting{
		Id:               2,
		ProductId:        1,
		SkuId:            9,
		PricingMode:      model.Ptr(resellerPricingFixedPrice),
		FixedPriceAmount: model.Ptr(dec("150")),
	}
	cases := []struct {
		name    string
		profile *model.ResellerProfile
		product *model.ResellerProductSetting
		sku     *model.ResellerProductSetting
		base    string
		want    string
		source  string
	}{
		{"inherit", nil, nil, nil, "100", "100.00", "inherit"},
		{"profile default markup", profile, nil, nil, "100", "110.00", "profile"},
		{"product markup overrides profile", profile, productSetting, nil, "100", "120.00", "product"},
		{"sku fixed price wins", profile, productSetting, skuSetting, "100", "150.00", "sku"},
		{"sku inherit falls through", profile, productSetting, &model.ResellerProductSetting{
			PricingMode: model.Ptr(resellerPricingInherit),
		}, "100", "120.00", "product"},
		{"fixed markup", profile, &model.ResellerProductSetting{
			PricingMode:       model.Ptr(resellerPricingFixedMarkup),
			FixedMarkupAmount: model.Ptr(dec("5.55")),
		}, nil, "10", "15.55", "product"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, rule, err := resolveResellerUnit(tc.profile, tc.product, tc.sku, dec(tc.base))
			if err != nil {
				t.Fatalf("resolveResellerUnit() error = %v", err)
			}
			if got.StringFixed(2) != tc.want {
				t.Fatalf("unit = %s, want %s", got.StringFixed(2), tc.want)
			}
			if rule.Source != tc.source {
				t.Fatalf("source = %s, want %s", rule.Source, tc.source)
			}
		})
	}
}

func TestValidateResellerUnit(t *testing.T) {
	profile := &model.ResellerProfile{
		MaxMarkupPercent: model.Ptr(dec("20")),
	}
	if err := validateResellerUnit(profile, dec("100"), dec("60"), dec("100")); err != nil {
		t.Fatalf("base price should be valid: %v", err)
	}
	if err := validateResellerUnit(profile, dec("100"), dec("60"), dec("99.99")); err == nil {
		t.Fatal("price below base should be rejected")
	}
	if err := validateResellerUnit(profile, dec("100"), dec("120"), dec("110")); err == nil {
		t.Fatal("price below cost should be rejected")
	}
	if err := validateResellerUnit(profile, dec("100"), dec("60"), dec("130")); err == nil {
		t.Fatal("markup above profile cap should be rejected")
	}
	if err := validateResellerUnit(&model.ResellerProfile{
		MaxMarkupPercent: model.Ptr(decimal.Zero),
	}, dec("100"), dec("60"), dec("500")); err != nil {
		t.Fatalf("zero max markup means unlimited: %v", err)
	}
}

func TestNormalizeResellerHost(t *testing.T) {
	cases := map[string]string{
		"Shop.Example.com:443": "shop.example.com",
		"shop.example.com.":    "shop.example.com",
		"[::1]:8080":           "::1",
		"  A.B.C  ":            "a.b.c",
		"":                     "",
	}
	for input, want := range cases {
		if got := normalizeResellerHost(input); got != want {
			t.Errorf("normalizeResellerHost(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestValidResellerHost(t *testing.T) {
	valid := []string{"shop.example.com", "a-b.example.com", "sub.domain.co"}
	for _, host := range valid {
		if !validResellerHost(host) {
			t.Errorf("validResellerHost(%q) = false, want true", host)
		}
	}
	invalid := []string{"", "localhost", "-shop.example.com", "shop..example.com", "shop.example.com/path", "http://shop.example.com"}
	for _, host := range invalid {
		if validResellerHost(host) {
			t.Errorf("validResellerHost(%q) = true, want false", host)
		}
	}
}

func TestResellerSettingIsDefault(t *testing.T) {
	if !resellerSettingIsDefault(resellerSettingInput{}) {
		t.Fatal("empty setting should be default")
	}
	if resellerSettingIsDefault(resellerSettingInput{IsListed: model.Ptr(0)}) {
		t.Fatal("hidden setting should not be default")
	}
	if resellerSettingIsDefault(resellerSettingInput{
		PricingMode:   model.Ptr(resellerPricingMarkup),
		MarkupPercent: model.Ptr(dec("10")),
	}) {
		t.Fatal("markup setting should not be default")
	}
}
