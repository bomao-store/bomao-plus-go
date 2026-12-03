package handler

import (
	"testing"

	"github.com/shopspring/decimal"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

func testDecimal(value string) *decimal.Decimal {
	parsed := decimal.RequireFromString(value)
	return &parsed
}

func TestBuildSkuSpecText(t *testing.T) {
	raw := `[{"groupId":1,"valueId":2,"name":"颜色","value":"红色"},{"groupId":3,"valueId":4,"name":"尺码","value":"L"}]`
	sku := &model.ProductSku{SpecJson: &raw}
	sku.SpecList = parseSkuSpecList(sku.SpecJson)
	text := buildSkuSpecText(sku)
	if text == nil || *text != "红色 / L" {
		t.Fatalf("spec text = %v", text)
	}
}

func TestFinalizeProductSkuView(t *testing.T) {
	product := model.Product{
		ProductId:  1,
		Name:       web.Ptr("测试商品"),
		SpecGroups: []model.ProductSpecGroup{{GroupId: 1, Name: "颜色"}},
		SkuList: []model.ProductSku{
			{SkuId: 11, ProductId: 1, Price: testDecimal("10.5"), UnusedCount: web.Ptr(2), UsedCount: web.Ptr(1), Status: web.Ptr(1), SpecJson: web.Ptr(`[{"groupId":1,"valueId":2,"name":"颜色","value":"红"}]`)},
			{SkuId: 12, ProductId: 1, Price: testDecimal("20.5"), UnusedCount: web.Ptr(3), UsedCount: web.Ptr(4), Status: web.Ptr(1), SpecJson: web.Ptr(`[{"groupId":1,"valueId":3,"name":"颜色","value":"蓝"}]`)},
		},
	}
	finalizeProductSkuView(&product)
	if product.MinPrice == nil || product.MaxPrice == nil || !product.MinPrice.Equal(*testDecimal("10.5")) || !product.MaxPrice.Equal(*testDecimal("20.5")) {
		t.Fatalf("price range = %v ~ %v", product.MinPrice, product.MaxPrice)
	}
	if product.CategoryCount == nil || *product.CategoryCount != 2 {
		t.Fatalf("category count = %v", product.CategoryCount)
	}
	if product.UnusedCount == nil || *product.UnusedCount != 5 {
		t.Fatalf("unused = %v", product.UnusedCount)
	}
	if product.CategoryEnabled == nil || *product.CategoryEnabled != 1 {
		t.Fatalf("category enabled = %v", product.CategoryEnabled)
	}
}

func TestValidateSkuConfigRejectsDuplicateCombination(t *testing.T) {
	param := skuConfigParam{
		ProductId: 1,
		Groups: []skuGroupParam{{
			GroupId: -1, Name: "颜色", Values: []skuValueParam{
				{ValueId: -2, Value: "红"},
				{ValueId: -3, Value: "蓝"},
			},
		}},
		Skus: []skuSaveParam{
			{SkuId: 0, Price: testDecimal("1"), Specs: []model.SkuSpecItem{{GroupId: -1, ValueId: -2}}},
			{SkuId: 0, Price: testDecimal("2"), Specs: []model.SkuSpecItem{{GroupId: -1, ValueId: -2}}},
		},
	}
	if msg := validateSkuConfigParam(&param); msg == "" {
		t.Fatal("duplicate combination should be rejected")
	}
}
