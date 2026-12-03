package handler

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

var (
	wholesalePattern   = regexp.MustCompile(`^\d+=\d+(\.\d+)?$`)
	customInputPattern = regexp.MustCompile(`^\w+=.+?=(true|false)$`)
)

func validWholesaleConfig(config string) bool {
	if strings.TrimSpace(config) == "" {
		return true
	}
	for _, line := range strings.Split(config, "\n") {
		if !wholesalePattern.MatchString(strings.TrimSpace(line)) {
			return false
		}
	}
	return true
}

func validCustomInput(config string) bool {
	if strings.TrimSpace(config) == "" {
		return true
	}
	for _, line := range strings.Split(config, "\n") {
		if !customInputPattern.MatchString(strings.TrimSpace(line)) {
			return false
		}
	}
	return true
}

func validateProduct(value *model.Product) string {
	if value.CustomInputEnabled != nil && *value.CustomInputEnabled == 1 {
		if !validCustomInput(model.StringValue(value.CustomInput)) {
			return "自定义输入框配置不正确"
		}
	}
	if value.WholesaleEnabled != nil && *value.WholesaleEnabled == 1 {
		if !validWholesaleConfig(model.StringValue(value.WholesaleConfig)) {
			return "批发价格配置不正确"
		}
	}
	return ""
}

// ProductAdd implements POST /api/product/product.
func (h *Handler) ProductAdd(c *gin.Context) {
	value := &model.Product{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if msg := validateProduct(value); msg != "" {
		web.WriteFail(c, msg)
		return
	}
	if value.StockSource != nil && *value.StockSource == 1 &&
		model.IntValue(value.ShippingType) != 0 {
		web.WriteFail(c, "卡密池商品只能使用自动发货")
		return
	}
	value.UniqueLink = web.Ptr(web.RandomHex(8))
	value.TenantId = web.Ptr(web.TenantOrDefault(c, 2))
	value.CategoryEnabled = web.Ptr(0)
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("sys_product").Create(value).Error; err != nil {
			return err
		}
		return createDefaultProductSku(tx, value)
	}); err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOKMessage(c, "添加成功", gin.H{"productId": value.ProductId})
}

// ProductUpdate implements PUT /api/product/product.
func (h *Handler) ProductUpdate(c *gin.Context) {
	value := &model.Product{}
	raw, err := web.BindJSON(c, value)
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if msg := validateProduct(value); msg != "" {
		web.WriteFail(c, msg)
		return
	}
	updates, _ := web.UpdateMap(value, raw)
	delete(updates, "product_id")
	delete(updates, "category_enabled")
	updates["update_time"] = time.Now().In(model.Location())
	tenant := web.TenantOrDefault(c, 2)
	if value.StockSource != nil && *value.StockSource == 1 {
		var invalid int64
		if err := h.Svc.Store.DB.Table("sys_product_sku").
			Where("product_id = ? AND deleted = 0 AND shipping_type <> 0", value.ProductId).
			Count(&invalid).Error; err != nil {
			web.WriteFail(c, "修改失败")
			return
		}
		if invalid > 0 {
			web.WriteFail(c, "卡密池商品只能使用自动发货SKU，请先在SKU配置中调整发货类型")
			return
		}
	}
	if err := h.Svc.Store.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("sys_product").
			Where("product_id = ? AND tenant_id = ?", value.ProductId, tenant).
			Updates(updates).Error; err != nil {
			return err
		}
		return syncSingleProductSku(tx, value.ProductId)
	}); err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}

// ArticleAdd implements POST /api/content/article.
func (h *Handler) ArticleAdd(c *gin.Context) {
	value := &model.Article{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	value.Likes = web.Ptr(0)
	value.SeeNumber = web.Ptr(0)
	value.TenantId = web.Ptr(web.TenantOrDefault(c, 2))
	value.CreateTime = model.Now()
	value.UpdateTime = model.Now()
	if err := h.Svc.Store.DB.Table("sys_article").Create(value).Error; err != nil {
		web.WriteFail(c, "添加失败")
		return
	}
	web.WriteOKMessage(c, "添加成功", nil)
}

// VoucherAdd implements POST /api/marketing/voucher.
func (h *Handler) VoucherAdd(c *gin.Context) {
	value := &model.Voucher{}
	if _, err := web.BindJSON(c, value); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	amount := model.IntValue(value.Amount)
	vouchers := make([]model.Voucher, 0, amount)
	for i := 0; i < amount; i++ {
		vouchers = append(vouchers, model.Voucher{
			VoucherType: value.VoucherType, Money: value.Money, Status: value.Status,
			Content: web.Ptr(web.RandomUUID()), TenantId: web.Ptr(web.TenantOrDefault(c, 2)),
			CreateTime: model.Now(), UpdateTime: model.Now(),
		})
	}
	if len(vouchers) > 0 {
		if err := h.Svc.Store.DB.Table("sys_voucher").Create(&vouchers).Error; err != nil {
			web.WriteFail(c, "添加失败")
			return
		}
	}
	web.WriteOKMessage(c, "添加成功", vouchers)
}

type CouponCreateParam struct {
	CouponId          *int             `json:"couponId"`
	Title             *string          `json:"title"`
	Description       *string          `json:"description"`
	Products          []json.Number    `json:"products"`
	Code              *string          `json:"code"`
	DiscountType      *int             `json:"discountType"`
	DiscountValue     *decimal.Decimal `json:"discountValue"`
	CouponType        *int             `json:"couponType"`
	Quantity          *int             `json:"quantity"`
	MinOrderAmount    *decimal.Decimal `json:"minOrderAmount"`
	TotalQuantity     *int             `json:"totalQuantity"`
	RemainingQuantity *int             `json:"remainingQuantity"`
	Status            *int             `json:"status"`
}

func javaListString(values []json.Number) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = value.String()
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// CouponAdd implements POST /api/marketing/coupon.
func (h *Handler) CouponAdd(c *gin.Context) {
	var param CouponCreateParam
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	products := javaListString(param.Products)
	base := model.Coupon{
		Title: param.Title, Description: param.Description, Products: web.Ptr(products),
		Code: param.Code, DiscountType: param.DiscountType, DiscountValue: param.DiscountValue,
		CouponType: param.CouponType, MinOrderAmount: param.MinOrderAmount,
		TotalQuantity: param.TotalQuantity, RemainingQuantity: param.RemainingQuantity,
		Status: param.Status, TenantId: web.Ptr(tenant), CreateTime: model.Now(), UpdateTime: model.Now(),
	}
	if param.CouponType != nil && *param.CouponType == 0 {
		quantity := model.IntValue(param.Quantity)
		coupons := make([]model.Coupon, 0, quantity)
		for i := 0; i < quantity; i++ {
			row := base
			row.Code = web.Ptr(randomSID())
			coupons = append(coupons, row)
		}
		if len(coupons) > 0 {
			if err := h.Svc.Store.DB.Table("sys_coupon").Create(&coupons).Error; err != nil {
				web.WriteFail(c, "添加失败")
				return
			}
		}
		web.WriteOKMessage(c, "添加成功", nil)
		return
	}
	if param.CouponType != nil && *param.CouponType == 1 {
		if err := h.Svc.Store.DB.Table("sys_coupon").Create(&base).Error; err != nil {
			web.WriteFail(c, "添加失败")
			return
		}
		web.WriteOKMessage(c, "添加成功", nil)
		return
	}
	web.WriteFail(c, "添加失败")
}

// CouponUpdate implements PUT /api/marketing/coupon.
func (h *Handler) CouponUpdate(c *gin.Context) {
	var param CouponCreateParam
	if err := c.ShouldBindJSON(&param); err != nil || param.CouponId == nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	updates := map[string]any{"update_time": time.Now().In(model.Location())}
	if param.Title != nil {
		updates["title"] = *param.Title
	}
	if param.Description != nil {
		updates["description"] = *param.Description
	}
	if param.Products != nil {
		updates["products"] = javaListString(param.Products)
	}
	if param.Code != nil && strings.TrimSpace(*param.Code) != "" {
		updates["code"] = *param.Code
	}
	if param.DiscountType != nil {
		updates["discount_type"] = *param.DiscountType
	}
	if param.DiscountValue != nil {
		updates["discount_value"] = *param.DiscountValue
	}
	if param.CouponType != nil {
		updates["coupon_type"] = *param.CouponType
	}
	if param.MinOrderAmount != nil {
		updates["min_order_amount"] = *param.MinOrderAmount
	}
	if param.TotalQuantity != nil {
		updates["total_quantity"] = *param.TotalQuantity
	}
	if param.RemainingQuantity != nil {
		updates["remaining_quantity"] = *param.RemainingQuantity
	}
	if param.Status != nil {
		updates["status"] = *param.Status
	}
	if err := h.Svc.Store.DB.Table("sys_coupon").
		Where("coupon_id = ? AND tenant_id = ?", *param.CouponId, web.TenantOrDefault(c, 2)).
		Updates(updates).Error; err != nil {
		web.WriteFail(c, "修改失败")
		return
	}
	web.WriteOKMessage(c, "修改成功", nil)
}
