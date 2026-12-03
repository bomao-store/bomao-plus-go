package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/idgen"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

type PaymentResult struct {
	OrderID             *string          `json:"orderId"`
	TotalAmount         *decimal.Decimal `json:"totalAmount"`
	PaymentType         *string          `json:"paymentType"`
	PaymentMsg          *string          `json:"paymentMsg"`
	PaymentURL          *string          `json:"paymentUrl"`
	StockLockExpireTime *model.Timestamp `json:"stockLockExpireTime,omitempty"`
}

type CreateOrdersParam struct {
	ProductId       *int           `json:"productId"`
	SkuId           *int           `json:"skuId"`
	CategoryId      *int           `json:"categoryId"`
	CouponCode      *string        `json:"couponCode"`
	Number          *int           `json:"number"`
	PaymentType     *string        `json:"paymentType"`
	DynamicFields   map[string]any `json:"dynamicFields"`
	ReceiverName    *string        `json:"receiverName"`
	ReceiverPhone   *string        `json:"receiverPhone"`
	ReceiverAddress *string        `json:"receiverAddress"`
}

type OrdersParam struct {
	OrderId         *string          `json:"orderId" form:"orderId"`
	Status          *int             `json:"status" form:"status"`
	ProductId       *int             `json:"productId" form:"productId"`
	SkuId           *int             `json:"skuId" form:"skuId"`
	CategoryId      *int             `json:"categoryId" form:"categoryId"`
	PaymentType     *string          `json:"paymentType" form:"paymentType"`
	MemberId        *int             `json:"memberId" form:"memberId"`
	RefundType      *int             `json:"refundType"`
	RefundAmount    *decimal.Decimal `json:"refundAmount"`
	CreateTimeStart *string          `json:"createTimeStart" form:"createTimeStart"`
	CreateTimeEnd   *string          `json:"createTimeEnd" form:"createTimeEnd"`
	Page            *int64           `json:"page" form:"page"`
	Limit           *int64           `json:"limit" form:"limit"`
	Sort            *string          `json:"sort" form:"sort"`
	Order           *string          `json:"order" form:"order"`
}

type OrdersDTO struct {
	OrderId             *string          `json:"orderId"`
	Status              *int             `json:"status"`
	Number              *int             `json:"number"`
	CategoryEnabled     *int             `json:"categoryEnabled"`
	ProductId           *int             `json:"productId"`
	SkuId               *int             `json:"skuId"`
	SkuName             *string          `json:"skuName"`
	SpecSnapshot        *string          `json:"specSnapshot"`
	SpecText            *string          `json:"specText"`
	CoverImage          *string          `json:"coverImage"`
	ProductName         *string          `json:"productName"`
	UniqueLink          *string          `json:"uniqueLink"`
	CategoryName        *string          `json:"categoryName"`
	ShippingType        *int             `json:"shippingType"`
	CardType            *int             `json:"cardType"`
	PaymentType         *string          `json:"paymentType"`
	SerialNumber        *string          `json:"serialNumber"`
	TotalAmount         *decimal.Decimal `json:"totalAmount"`
	CardSecretInfo      *string          `json:"cardSecretInfo"`
	Instructions        *string          `json:"instructions"`
	ReceiverName        *string          `json:"receiverName"`
	ReceiverPhone       *string          `json:"receiverPhone"`
	ReceiverAddress     *string          `json:"receiverAddress"`
	ShippingCompany     *string          `json:"shippingCompany"`
	TrackingNumber      *string          `json:"trackingNumber"`
	ShippedTime         *model.Timestamp `json:"shippedTime"`
	StockLocked         *int             `json:"stockLocked,omitempty"`
	StockLockExpireTime *model.Timestamp `json:"stockLockExpireTime,omitempty"`
	PaymentTime         *model.Timestamp `json:"paymentTime"`
	CreateTime          *model.Timestamp `json:"createTime"`
}

// OrdersMyPage implements GET /api/income/orders/my-page.
func (h *Handler) OrdersMyPage(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	param := parseOrdersParam(c)
	param.MemberId = &memberID
	base := h.ordersMemberQuery(param, web.TenantOrDefault(c, 2))
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]OrdersDTO, 0)
	q := base.Session(&gorm.Session{})
	baseParam := web.BaseParam{Page: param.Page, Limit: param.Limit, Sort: param.Sort, Order: param.Order}
	q = web.ApplyOrder(q, web.OrdersFromParam(&baseParam), web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &baseParam)
	if err := q.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	for i := range list {
		if list[i].Status != nil && *list[i].Status == model.OrderStatusRefunded {
			list[i].CardSecretInfo = nil
		}
		decorateOrderDTOSpec(&list[i])
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

func decorateOrderModelSpec(order *model.Orders) {
	if order == nil {
		return
	}
	items := parseSkuSpecList(order.SpecSnapshot)
	if len(items) == 0 {
		return
	}
	values := make([]string, 0, len(items))
	for _, item := range items {
		if strings.TrimSpace(item.Value) != "" {
			values = append(values, item.Value)
		}
	}
	if len(values) > 0 {
		text := strings.Join(values, " / ")
		order.SpecText = &text
	}
}

func decorateOrderDTOSpec(dto *OrdersDTO) {
	if dto == nil {
		return
	}
	items := parseSkuSpecList(dto.SpecSnapshot)
	if len(items) > 0 {
		values := make([]string, 0, len(items))
		for _, item := range items {
			if strings.TrimSpace(item.Value) != "" {
				values = append(values, item.Value)
			}
		}
		if len(values) > 0 {
			text := strings.Join(values, " / ")
			dto.SpecText = &text
		}
	}
	if dto.SkuName == nil && dto.CategoryName != nil {
		dto.SkuName = dto.CategoryName
	}
	if dto.CategoryName == nil && dto.SkuName != nil {
		dto.CategoryName = dto.SkuName
	}
}

func parseOrdersParam(c *gin.Context) OrdersParam {
	var p OrdersParam
	if v := strings.TrimSpace(c.Query("orderId")); v != "" {
		p.OrderId = &v
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		p.Status = &v
	}
	if v, ok := parseIntQuery(c, "refundType"); ok {
		p.RefundType = &v
	}
	if v, ok := parseIntQuery(c, "productId"); ok {
		p.ProductId = &v
	}
	if v, ok := parseIntQuery(c, "skuId"); ok {
		p.SkuId = &v
	}
	if v, ok := parseIntQuery(c, "categoryId"); ok {
		p.CategoryId = &v
	}
	if v := strings.TrimSpace(c.Query("paymentType")); v != "" {
		p.PaymentType = &v
	}
	if v := strings.TrimSpace(c.Query("createTimeStart")); v != "" {
		p.CreateTimeStart = &v
	}
	if v := strings.TrimSpace(c.Query("createTimeEnd")); v != "" {
		p.CreateTimeEnd = &v
	}
	base := parseBaseParam(c)
	p.Page, p.Limit, p.Sort, p.Order = base.Page, base.Limit, base.Sort, base.Order
	return p
}

func (h *Handler) ordersMemberQuery(param OrdersParam, tenant int) *gorm.DB {
	q := h.Svc.Store.DB.Table("sys_orders a").
		Select(`a.order_id, a.status, a.number, a.product_id, a.sku_id, a.sku_name, a.spec_snapshot,
			a.shipping_type, a.payment_type, a.serial_number, a.total_amount, a.card_secret_info, a.instructions,
			a.receiver_name, a.receiver_phone, a.receiver_address,
			a.shipping_company, a.tracking_number, a.shipped_time,
			a.stock_locked, a.stock_lock_expire_time,
			a.payment_time, a.create_time, p.name AS product_name,
			CASE WHEN EXISTS (SELECT 1 FROM sys_product_spec_group g WHERE g.product_id = p.product_id AND g.deleted = 0)
				THEN 1 ELSE 0 END AS category_enabled,
			p.unique_link,
			COALESCE(NULLIF(a.sku_name, ''), s.name, p.name) AS category_name,
			COALESCE(s.card_type, p.card_type) AS card_type,
			COALESCE(s.cover_image, p.cover_image) AS cover_image`).
		Joins("LEFT JOIN sys_product p ON a.product_id = p.product_id").
		Joins("LEFT JOIN sys_product_sku s ON a.sku_id = s.sku_id").
		Where("a.tenant_id = ?", tenant)
	if param.MemberId != nil {
		q = q.Where("a.member_id = ?", *param.MemberId)
	}
	if param.OrderId != nil {
		q = q.Where("a.order_id = ?", *param.OrderId)
	}
	if param.Status != nil {
		q = q.Where("a.status = ?", *param.Status)
	}
	if param.ProductId != nil {
		q = q.Where("a.product_id = ?", *param.ProductId)
	}
	if param.SkuId != nil {
		q = q.Where("a.sku_id = ?", *param.SkuId)
	}
	if param.CategoryId != nil {
		q = q.Where("(a.sku_id = ? OR a.category_id = ?)", *param.CategoryId, *param.CategoryId)
	}
	if param.PaymentType != nil {
		q = q.Where("a.payment_type LIKE ?", "%"+*param.PaymentType+"%")
	}
	if param.CreateTimeStart != nil {
		q = q.Where("a.create_time >= ?", *param.CreateTimeStart)
	}
	if param.CreateTimeEnd != nil {
		q = q.Where("a.create_time <= ?", *param.CreateTimeEnd)
	}
	return q
}

// OrdersCreate implements POST /api/income/orders/create.
func (h *Handler) OrdersCreate(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var param CreateOrdersParam
	if err := c.ShouldBindJSON(&param); err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	if param.ProductId == nil || param.Number == nil || *param.Number <= 0 || param.PaymentType == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	driver := *param.PaymentType
	var payConfig model.PayConfig
	if err := h.Svc.Store.DB.Where("driver = ? AND status = 1 AND is_product = 1 AND tenant_id = ?",
		driver, tenant).Take(&payConfig).Error; err != nil {
		web.WriteFail(c, "支付方式不存在")
		return
	}
	product, sku, err := h.loadProductForOrder(*param.ProductId, param.SkuId, param.CategoryId, memberID, tenant)
	if err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	if product == nil || sku == nil {
		web.WriteFail(c, "商品不存在")
		return
	}
	if model.IntValue(product.Status) != 1 {
		web.WriteFail(c, "商品已下架")
		return
	}
	if model.IntValue(sku.Status) != 1 {
		web.WriteFail(c, "商品规格已下架")
		return
	}
	if mapping, skuMapping, mapErr := h.Integration.FindMappingForOrder(*param.ProductId, sku.SkuId); mapErr == nil && mapping != nil {
		if model.IntValue(mapping.IsActive) == 0 || model.StringValue(mapping.UpstreamStatus) != "active" || skuMapping == nil {
			web.WriteFail(c, "该对接商品暂不可售")
			return
		}
	}
	if err := h.checkOrderInventory(product, sku, *param.Number, tenant); err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	resellerPricing, err := h.resolveResellerOrderPricing(c, memberID, product, sku, *param.Number)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	order := &model.Orders{
		OrderId:      fmt.Sprint(idgen.NextID()),
		ProductId:    param.ProductId,
		SkuId:        web.Ptr(sku.SkuId),
		SkuName:      sku.Name,
		SpecSnapshot: sku.SpecJson,
		MemberId:     web.Ptr(memberID),
		Number:       param.Number,
		Status:       web.Ptr(0),
		PaymentType:  param.PaymentType,
		TenantId:     web.Ptr(tenant),
		CreateTime:   model.Now(),
		UpdateTime:   model.Now(),
	}
	os := web.Metadata(c).OS
	order.BuyDevice = web.Ptr(os)
	order.BuyerIp = web.Ptr(web.ClientIP(c))
	order.ShippingType = sku.ShippingType
	order.Instructions = sku.UsageInstructions
	if sku.CustomInputEnabled != nil && *sku.CustomInputEnabled == 1 {
		order.AttachInfo = web.Ptr(javaMapString(param.DynamicFields))
	}
	order.IsCoupon = web.Ptr(0)
	if model.IntValue(order.ShippingType) == 2 {
		receiverName := strings.TrimSpace(model.StringValue(param.ReceiverName))
		receiverPhone := strings.TrimSpace(model.StringValue(param.ReceiverPhone))
		receiverAddress := strings.TrimSpace(model.StringValue(param.ReceiverAddress))
		if receiverName == "" || receiverPhone == "" || receiverAddress == "" {
			web.WriteFail(c, "请填写完整的收货信息")
			return
		}
		order.ReceiverName = web.Ptr(receiverName)
		order.ReceiverPhone = web.Ptr(receiverPhone)
		order.ReceiverAddress = web.Ptr(receiverAddress)
	}
	var total decimal.Decimal
	if resellerPricing != nil {
		// Reseller storefronts use the configured reseller price directly;
		// coupons, member discounts and wholesale tiers do not stack with it.
		total = resellerPricing.Total
	} else {
		var isCoupon bool
		var couponID *int
		total, isCoupon, couponID, err = h.calculateOrderTotal(product, sku, *param.Number, param.CouponCode, tenant)
		if err != nil {
			web.WriteFail(c, err.Error())
			return
		}
		if isCoupon {
			order.IsCoupon = web.Ptr(1)
			order.CouponId = couponID
		}
	}
	order.TotalAmount = &total
	var member model.Member
	if err := h.Svc.Store.DB.Where("id = ? AND deleted = 0", memberID).Take(&member).Error; err != nil {
		web.WriteFail(c, "付款失败，用户不存在")
		return
	}
	if driver == "balance" && model.DecimalValue(member.Balance).LessThan(total) {
		web.WriteFail(c, "付款失败，您的余额不足")
		return
	}
	lockMinutes := h.stockLockMinutes()
	if err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		locked, lockErr := h.lockOrderStockTx(tx, product, sku, *param.Number, tenant, lockMinutes)
		if lockErr != nil {
			return lockErr
		}
		if locked {
			order.StockLocked = web.Ptr(1)
			order.StockLockExpire = model.NewTimestamp(
				time.Now().In(model.Location()).Add(time.Duration(lockMinutes) * time.Minute))
		}
		if err := tx.Table("sys_orders").Create(order).Error; err != nil {
			return err
		}
		if resellerPricing != nil && resellerPricing.Snapshot != nil {
			resellerPricing.Snapshot.OrderId = order.OrderId
			if order.TenantId != nil {
				resellerPricing.Snapshot.TenantId = order.TenantId
			}
			return tx.Table("sys_reseller_order_snapshot").Create(resellerPricing.Snapshot).Error
		}
		return nil
	}); err != nil {
		web.RespondError(c, err)
		return
	}
	if driver == "balance" {
		deduct := h.Svc.Store.DB.Table("sys_member").
			Where("id = ? AND deleted = 0 AND balance >= ?", memberID, total).
			Updates(map[string]any{
				"balance":     gorm.Expr("balance - ?", total),
				"update_time": time.Now().In(model.Location()),
			})
		if deduct.Error != nil || deduct.RowsAffected == 0 {
			h.deleteUnpaidOrderAndReleaseStock(order.OrderId)
			web.WriteFail(c, "付款失败，您的余额不足")
			return
		}
		if err := h.processOrderPayment(order.OrderId, fmt.Sprint(time.Now().UnixMilli())); err != nil {
			// The payment transaction rolled back; return the balance and remove
			// the unpaid order instead of leaving the user short of money.
			_ = h.Svc.Store.DB.Table("sys_member").Where("id = ?", memberID).
				Updates(map[string]any{
					"balance":     gorm.Expr("balance + ?", total),
					"update_time": time.Now().In(model.Location()),
				}).Error
			h.deleteUnpaidOrderAndReleaseStock(order.OrderId)
			web.Write(c, web.Result{Code: 1, Message: err.Error()})
			return
		}
		var paidOrder model.Orders
		if err := h.Svc.Store.DB.Where("order_id = ?", order.OrderId).Take(&paidOrder).Error; err == nil {
			var paidMember model.Member
			if err := h.Svc.Store.DB.Where("id = ?", memberID).Take(&paidMember).Error; err == nil {
				h.sendOrderEmail(&paidOrder, &paidMember)
			}
		}
		web.WriteOK(c, PaymentResult{
			OrderID: web.Ptr(order.OrderId), TotalAmount: &total, PaymentType: param.PaymentType,
			PaymentMsg: web.Ptr("支付成功"),
		})
		return
	}
	url, err := h.createPaymentURL(&payConfig, total.String(), order.OrderId, model.StringValue(product.Name), fmt.Sprint(product.ProductId), "product")
	if err != nil {
		web.WriteFail(c, err.Error())
		return
	}
	web.WriteOK(c, PaymentResult{
		OrderID: web.Ptr(order.OrderId), TotalAmount: &total, PaymentType: param.PaymentType,
		PaymentMsg: web.Ptr("订单创建成功"), PaymentURL: &url,
		StockLockExpireTime: order.StockLockExpire,
	})
}

func (h *Handler) loadProductForOrder(productID int, skuID, categoryID *int, memberID, tenant int) (*model.Product, *model.ProductSku, error) {
	var product model.Product
	err := h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", productID, tenant).Take(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	skuIDValue := 0
	if skuID != nil {
		skuIDValue = *skuID
	}
	legacyCategoryID := 0
	if categoryID != nil {
		legacyCategoryID = *categoryID
	}
	sku, err := h.resolveProductSkuForOrder(productID, skuIDValue, legacyCategoryID, false)
	if err != nil {
		return &product, nil, err
	}
	// Agent pricing: apply when the member is an active agent and the feature is on.
	var member model.Member
	if h.featureFlags().Member &&
		h.Svc.Store.DB.Where("id = ? AND deleted = 0", memberID).Take(&member).Error == nil {
		if member.IsAgent != nil && *member.IsAgent == 1 &&
			model.IntValue(sku.IsAgentPrice) == 1 && sku.AgentPrice != nil {
			sku.Price = sku.AgentPrice
		}
	}
	return &product, sku, nil
}

func (h *Handler) calculateOrderTotal(product *model.Product, sku *model.ProductSku, number int,
	couponCode *string, tenant int) (decimal.Decimal, bool, *int, error) {
	if sku == nil {
		return decimal.Zero, false, nil, errors.New("商品不存在")
	}
	price := model.DecimalValue(sku.Price)
	wholesaleEnabled := sku.WholesaleEnabled
	wholesaleConfig := model.StringValue(sku.WholesaleConfig)
	total := price.Mul(decimal.NewFromInt(int64(number))).Round(2)
	if wholesaleEnabled != nil && *wholesaleEnabled == 1 {
		total = calculateWholesale(wholesaleConfig, price, number)
		return total, false, nil, nil
	}
	if couponCode == nil || strings.TrimSpace(*couponCode) == "" {
		return total, false, nil, nil
	}
	var coupon model.Coupon
	err := h.Svc.Store.DB.Where("code = ? AND tenant_id = ?", *couponCode, tenant).Take(&coupon).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return decimal.Zero, false, nil, errors.New("优惠券不存在")
	}
	if err != nil {
		return decimal.Zero, false, nil, err
	}
	if coupon.Status != nil && *coupon.Status == 1 {
		return decimal.Zero, false, nil, errors.New("该优惠券已被使用")
	}
	if !strings.Contains(model.StringValue(coupon.Products), fmt.Sprint(product.ProductId)) {
		return decimal.Zero, false, nil, errors.New("优惠券不适用于该商品")
	}
	if coupon.MinOrderAmount != nil && total.LessThan(*coupon.MinOrderAmount) {
		return decimal.Zero, false, nil, errors.New("优惠券不满足最低订单金额")
	}
	if coupon.DiscountType != nil && *coupon.DiscountType == 0 {
		if total.GreaterThanOrEqual(model.DecimalValue(coupon.DiscountValue)) {
			total = total.Sub(model.DecimalValue(coupon.DiscountValue))
		}
	} else {
		rate := model.DecimalValue(coupon.DiscountValue).Div(decimal.NewFromInt(10)).Round(2)
		total = total.Mul(rate).Round(2)
	}
	return total, true, &coupon.CouponId, nil
}

func calculateWholesale(config string, defaultPrice decimal.Decimal, quantity int) decimal.Decimal {
	rules := map[int]decimal.Decimal{}
	for _, line := range strings.Split(config, "\n") {
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		qty, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		price, err2 := decimal.NewFromString(strings.TrimSpace(parts[1]))
		if err1 == nil && err2 == nil {
			rules[qty] = price
		}
	}
	applicable := decimal.Zero
	found := false
	for q := 1; q <= quantity; q++ {
		if p, ok := rules[q]; ok {
			applicable = p
			found = true
		}
	}
	if !found {
		applicable = defaultPrice
	}
	return applicable.Mul(decimal.NewFromInt(int64(quantity))).Round(2)
}

func (h *Handler) checkOrderInventory(product *model.Product, sku *model.ProductSku, number, tenant int) error {
	if sku == nil {
		return errors.New("商品规格不存在")
	}
	// Unpaid orders reserve stock in locked_stock; only the remainder can be
	// sold to a new order.
	lockedStock := model.IntValue(sku.LockedStock)
	if model.IntValue(product.StockSource) == 1 {
		available, maxRow, err := cardStockAvailability(h.Svc.Store.DB, sku, tenant)
		if err != nil {
			return err
		}
		if available-lockedStock < number {
			return errors.New("该商品库存不足")
		}
		// A shared card is consumed from a single row. Require one row to
		// have enough remaining capacity for the whole order instead of
		// delivering the same secret more times than it can support.
		if model.IntValue(sku.CardType) == 1 && maxRow < number {
			return errors.New("该商品库存不足")
		}
		return nil
	}
	if model.IntValue(sku.ManualStock)-lockedStock < number {
		return errors.New("该商品库存不足")
	}
	return nil
}

func javaMapString(value map[string]any) string {
	if value == nil {
		return "null"
	}
	var b strings.Builder
	b.WriteString("{")
	first := true
	for k, v := range value {
		if !first {
			b.WriteString(", ")
		}
		first = false
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(fmt.Sprint(v))
	}
	b.WriteString("}")
	return b.String()
}

// OrdersCheck implements GET /api/income/orders/check/{ordersId}.
func (h *Handler) OrdersCheck(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var count int64
	h.Svc.Store.DB.Table("sys_orders").
		Where("order_id = ? AND member_id = ? AND status <> 0", c.Param("ordersId"), memberID).Count(&count)
	if count > 0 {
		web.WriteOKMessage(c, "订单支付完成", nil)
		return
	}
	web.WriteFail(c, "等待完成支付")
}

// OrdersRemind implements GET /api/income/orders/remind/{ordersId}.
func (h *Handler) OrdersRemind(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var order model.Orders
	if err := h.Svc.Store.DB.Where("order_id = ? AND member_id = ?", c.Param("ordersId"), memberID).
		Take(&order).Error; err != nil {
		web.WriteFail(c, "订单不存在")
		return
	}
	if order.RemindTime != nil {
		if time.Since(order.RemindTime.Time).Hours() < 6 {
			web.WriteFail(c, "催促失败，距离您上次催促时间不足六个小时")
			return
		}
	}
	if err := h.Svc.Store.DB.Table("sys_orders").Where("order_id = ?", order.OrderId).
		Updates(map[string]any{"remind_time": time.Now().In(model.Location()), "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, "催促失败")
		return
	}
	web.WriteOKMessage(c, "您的催促提醒我们已经收到、我们会尽快为您处理。", nil)
}

// OrdersDelivery implements POST /api/income/orders/delivery.
func (h *Handler) OrdersDelivery(c *gin.Context) {
	var value model.Orders
	if err := c.ShouldBindJSON(&value); err != nil || value.OrderId == "" {
		web.WriteFail(c, "参数不正确")
		return
	}
	if value.ShippingType != nil && *value.ShippingType == 2 {
		if strings.TrimSpace(model.StringValue(value.ShippingCompany)) == "" ||
			strings.TrimSpace(model.StringValue(value.TrackingNumber)) == "" {
			web.WriteFail(c, "请输入物流公司和物流单号")
			return
		}
	}
	now := time.Now().In(model.Location())
	updates := map[string]any{
		"status":       model.OrderStatusDelivered,
		"update_time":  now,
		"shipped_time": now,
	}
	if value.CardSecretInfo != nil {
		updates["card_secret_info"] = *value.CardSecretInfo
	}
	if value.AttachInfo != nil {
		updates["attach_info"] = *value.AttachInfo
	}
	if value.Instructions != nil {
		updates["instructions"] = *value.Instructions
	}
	if value.ShippingCompany != nil {
		updates["shipping_company"] = *value.ShippingCompany
	}
	if value.TrackingNumber != nil {
		updates["tracking_number"] = *value.TrackingNumber
	}
	if err := h.Svc.Store.DB.Table("sys_orders").Where("order_id = ?", value.OrderId).
		Updates(updates).Error; err != nil {
		web.WriteFail(c, "发货失败")
		return
	}
	h.Integration.WakeDownstreamCallback(value.OrderId)
	web.WriteOKMessage(c, "发货成功", nil)
}

// OrdersFillOrder implements PUT /api/income/orders/fillOrder.
func (h *Handler) OrdersFillOrder(c *gin.Context) {
	var value model.Orders
	if err := c.ShouldBindJSON(&value); err != nil || value.OrderId == "" {
		web.WriteFail(c, "参数不正确")
		return
	}
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	var order model.Orders
	if err := h.Svc.Store.DB.Where("order_id = ? AND tenant_id = ?", value.OrderId, tenant).
		Take(&order).Error; err != nil {
		web.WriteFail(c, "订单不存在")
		return
	}
	if order.Status == nil || *order.Status != model.OrderStatusUnpaid {
		web.WriteFail(c, "该订单已处理")
		return
	}
	if err := h.processOrderPayment(value.OrderId, fmt.Sprint(time.Now().UnixMilli())); err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "补单成功", nil)
}

// OrdersClearUnpaid implements DELETE /api/income/orders/clearUnpaid.
func (h *Handler) OrdersClearUnpaid(c *gin.Context) {
	tenant := web.TenantOrDefault(c, 2)
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var orders []model.Orders
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_orders").
			Where("status = 0 AND tenant_id = ?", tenant).Find(&orders).Error; err != nil {
			return err
		}
		for i := range orders {
			if err := h.releaseOrderStockTx(tx, &orders[i]); err != nil {
				return err
			}
		}
		if err := tx.Exec(`DELETE FROM sys_reseller_order_snapshot
			WHERE order_id IN (SELECT order_id FROM sys_orders WHERE status = 0 AND tenant_id = ?)`,
			tenant).Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM sys_orders WHERE status = 0 AND tenant_id = ?", tenant).Error
	})
	if err != nil {
		web.WriteFail(c, "清理失败")
		return
	}
	web.WriteOKMessage(c, "成功清理未支付订单", nil)
}

// OrdersClearSevenDays implements DELETE /api/income/orders/clearSenveDaysOrder.
func (h *Handler) OrdersClearSevenDays(c *gin.Context) {
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var orders []model.Orders
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_orders").
			Where("stock_locked = 1 AND create_time <= CURDATE() - INTERVAL 7 DAY").
			Find(&orders).Error; err != nil {
			return err
		}
		for i := range orders {
			if err := h.releaseOrderStockTx(tx, &orders[i]); err != nil {
				return err
			}
		}
		if err := tx.Exec(`DELETE FROM sys_card_secret WHERE card_secret IN (
			SELECT TRIM(card_secret) FROM sys_orders o
			WHERE o.create_time <= CURDATE() - INTERVAL 7 DAY
			AND FIND_IN_SET(card_secret, REPLACE(o.card_secret_info, '\n', ',')) > 0)`).Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM sys_orders WHERE create_time <= CURDATE() - INTERVAL 7 DAY").Error
	})
	if err != nil {
		web.WriteFail(c, "清理失败")
		return
	}
	web.WriteOKMessage(c, "成功清理未支付订单", nil)
}

// OrdersRemove implements DELETE /api/income/orders/{id}.
func (h *Handler) OrdersRemove(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		web.WriteFail(c, "参数不正确")
		return
	}
	if err := h.removeOrdersTx([]string{id}, web.TenantOrDefault(c, 2)); err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "删除成功", nil)
}

// OrdersBatchRemove implements DELETE /api/income/orders/batch.
func (h *Handler) OrdersBatchRemove(c *gin.Context) {
	body, err := c.GetRawData()
	if err != nil {
		web.WriteFail(c, "参数格式错误")
		return
	}
	ids, err := parseOrderIDs(body)
	if err != nil || len(ids) == 0 {
		web.WriteFail(c, "参数不能为空")
		return
	}
	if err := h.removeOrdersTx(ids, web.TenantOrDefault(c, 2)); err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOKMessage(c, "删除成功", nil)
}

// removeOrdersTx deletes orders after returning their stock reservations to
// the sellable pool, so an admin cleanup cannot leak locked stock.
func (h *Handler) removeOrdersTx(ids []string, tenant int) error {
	return h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var orders []model.Orders
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_orders").
			Where("order_id IN ? AND tenant_id = ?", ids, tenant).
			Find(&orders).Error; err != nil {
			return err
		}
		for i := range orders {
			if err := h.releaseOrderStockTx(tx, &orders[i]); err != nil {
				return err
			}
			if err := tx.Table("sys_reseller_order_snapshot").
				Where("order_id = ?", orders[i].OrderId).Delete(nil).Error; err != nil {
				return err
			}
		}
		return tx.Table("sys_orders").
			Where("order_id IN ? AND tenant_id = ?", ids, tenant).Delete(nil).Error
	})
}

func parseOrderIDs(body []byte) ([]string, error) {
	var raw []json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		var wrapper struct {
			Ids []json.RawMessage `json:"ids"`
		}
		if err2 := json.Unmarshal(body, &wrapper); err2 != nil {
			return nil, err2
		}
		raw = wrapper.Ids
	}
	ids := make([]string, 0, len(raw))
	for _, item := range raw {
		var text string
		if err := json.Unmarshal(item, &text); err == nil {
			if text = strings.TrimSpace(text); text != "" {
				ids = append(ids, text)
			}
			continue
		}
		var number json.Number
		if err := json.Unmarshal(item, &number); err == nil {
			ids = append(ids, number.String())
		}
	}
	return ids, nil
}

// OrdersRefund implements PUT /api/income/orders/refund.
func (h *Handler) OrdersRefund(c *gin.Context) {
	var param OrdersParam
	if err := c.ShouldBindJSON(&param); err != nil || param.OrderId == nil || param.RefundType == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	if *param.RefundType != 0 && *param.RefundType != 1 {
		web.WriteFail(c, "参数不正确")
		return
	}
	tenant := web.TenantOrDefault(c, h.defaultTenantID())
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var order model.Orders
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_orders").
			Where("order_id = ? AND tenant_id = ? AND status IN (?, ?, ?)",
				*param.OrderId, tenant, model.OrderStatusPaid, model.OrderStatusManual, model.OrderStatusDelivered).
			Take(&order).Error; err != nil {
			return web.NewBusiness("该订单不支持退款")
		}
		var member model.Member
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_member").Where("id = ? AND state = 0 AND deleted = 0", model.IntValue(order.MemberId)).
			Take(&member).Error; err != nil {
			return web.NewBusiness("该用户状态不支持退款")
		}
		refundAmount := model.DecimalValue(order.TotalAmount).Round(2)
		if *param.RefundType == 1 {
			if param.RefundAmount == nil {
				return web.NewBusiness("请输入退款金额")
			}
			refundAmount = param.RefundAmount.Round(2)
			if !refundAmount.IsPositive() {
				return web.NewBusiness("退款金额必须大于0")
			}
			if refundAmount.GreaterThan(model.DecimalValue(order.TotalAmount)) {
				return web.NewBusiness("退款金额不能超过订单金额")
			}
		}
		if !refundAmount.IsPositive() {
			return web.NewBusiness("订单金额异常，无法退款")
		}
		if err := tx.Table("sys_member").Where("id = ?", member.Id).Updates(map[string]any{
			"balance":        gorm.Expr("balance + ?", refundAmount),
			"consume_amount": gorm.Expr("GREATEST(consume_amount - ?, 0)", refundAmount),
			"update_time":    time.Now().In(model.Location()),
		}).Error; err != nil {
			return err
		}
		orderUpdates := map[string]any{"update_time": time.Now().In(model.Location())}
		if *param.RefundType == 0 {
			orderUpdates["status"] = model.OrderStatusRefunded
			orderUpdates["total_amount"] = decimal.Zero
		} else {
			orderUpdates["status"] = model.OrderStatusPartlyRefund
			orderUpdates["total_amount"] = model.DecimalValue(order.TotalAmount).Sub(refundAmount)
		}
		result := tx.Table("sys_orders").
			Where("order_id = ? AND status = ?", *param.OrderId, model.IntValue(order.Status)).
			Updates(orderUpdates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return web.NewBusiness("该订单状态已变化，请刷新后重试")
		}
		if err := h.Integration.RefundProcurementTx(tx, &order, *param.RefundType == 0); err != nil {
			return err
		}
		if err := h.postResellerRefundTx(tx, &order, refundAmount, *param.RefundType == 0); err != nil {
			return err
		}
		record := &model.RechargeRecord{
			RechargeId: idgen.NextID(), Status: web.Ptr(3), MemberId: web.Ptr(member.Id),
			PaymentType: web.Ptr("balance"), Name: web.Ptr("金币退回"),
			TotalAmount: &refundAmount, SerialNumber: web.Ptr(fmt.Sprint(time.Now().UnixMilli())),
			CreateTime: model.Now(), UpdateTime: model.Now(), TenantId: member.TenantId,
		}
		if err := tx.Table("sys_recharge_record").Create(record).Error; err != nil {
			return err
		}
		var rebate model.RebateRecord
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_rebate_record").
			Where("order_id = ? AND status = 1", *param.OrderId).
			Take(&rebate).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		var parent model.Member
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_member").Where("id = ? AND deleted = 0", model.IntValue(rebate.MemberId)).
			Take(&parent).Error; err != nil {
			return err
		}
		reverse := model.DecimalValue(rebate.Brokerage)
		partial := *param.RefundType == 1
		if partial {
			orderTotal := model.DecimalValue(order.TotalAmount)
			if orderTotal.IsPositive() {
				reverse = reverse.Mul(refundAmount).Div(orderTotal).Round(2)
			}
		}
		if reverse.IsPositive() {
			if err := tx.Table("sys_member").Where("id = ?", parent.Id).
				Updates(map[string]any{
					"rebate_amount": gorm.Expr("GREATEST(rebate_amount - ?, 0)", reverse),
					"update_time":   time.Now().In(model.Location()),
				}).Error; err != nil {
				return err
			}
		}
		if partial {
			newBrokerage := model.DecimalValue(rebate.Brokerage).Sub(reverse)
			if newBrokerage.IsNegative() {
				newBrokerage = decimal.Zero
			}
			if err := tx.Table("sys_rebate_record").Where("id = ? AND status = 1", rebate.Id).
				Update("brokerage", newBrokerage).Error; err != nil {
				return err
			}
			return nil
		}
		if err := tx.Table("sys_rebate_record").Where("id = ? AND status = 1", rebate.Id).
			Update("status", 0).Error; err != nil {
			return err
		}
		if rebate.LowerMemberId != nil {
			_ = tx.Table("sys_member").Where("id = ?", *rebate.LowerMemberId).
				Update("rebate_count", gorm.Expr("rebate_count + 1")).Error
		}
		return nil
	})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	h.Integration.WakeDownstreamCallback(*param.OrderId)
	web.WriteOKMessage(c, "退款成功", nil)
}

// processOrderPayment ports OrdersServiceImpl.processPaymentNotification.
func (h *Handler) processOrderPayment(orderID, transactionID string) error {
	err := h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		var order model.Orders
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_orders").Where("order_id = ?", orderID).Take(&order).Error; err != nil {
			return web.NewBusiness("订单不存在")
		}
		if order.Status == nil || *order.Status != 0 {
			return web.NewBusiness("订单已处理")
		}
		var product model.Product
		if err := tx.Table("sys_product").Where("product_id = ?", model.IntValue(order.ProductId)).Take(&product).Error; err != nil {
			return web.NewBusiness("商品不存在")
		}
		sku, err := resolveProductSku(tx, product.ProductId, model.IntValue(order.SkuId), model.IntValue(order.CategoryId), false)
		if err != nil {
			return web.NewBusiness("商品规格不存在")
		}
		var member model.Member
		if err := tx.Table("sys_member").Where("id = ?", model.IntValue(order.MemberId)).Take(&member).Error; err != nil {
			return web.NewBusiness("会员不存在")
		}
		mapping, skuMapping, mapErr := h.Integration.FindMappingForOrder(product.ProductId, sku.SkuId)
		if mapErr != nil {
			return mapErr
		}
		isMapped := mapping != nil
		if isMapped && (model.IntValue(mapping.IsActive) == 0 ||
			model.StringValue(mapping.UpstreamStatus) != "active" || skuMapping == nil) {
			return web.NewBusiness("对接商品映射未启用")
		}
		now := time.Now().In(model.Location())
		updates := map[string]any{
			"status": model.OrderStatusPaid, "serial_number": transactionID,
			"payment_time": now, "update_time": now,
		}
		// Convert the reservation into a real sale before card secrets or
		// manual stock are consumed. Other unpaid orders keep their locks.
		if model.IntValue(order.StockLocked) == 1 {
			if err := h.consumeOrderStockLockTx(tx, &order); err != nil {
				return err
			}
			updates["stock_locked"] = 0
		}
		shippingType := model.IntValue(sku.ShippingType)
		cardType := model.IntValue(sku.CardType)
		number := model.IntValue(order.Number)
		useCardStock := model.IntValue(product.StockSource) == 1
		if isMapped {
			// Upstream products are delivered by procurement; local card secrets
			// and local stock are not consumed here.
			updates["status"] = model.OrderStatusManual
		} else if useCardStock {
			remainingLocked, err := h.remainingLockedStockTx(tx, sku.SkuId)
			if err != nil {
				return err
			}
			q := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Table("sys_card_secret").
				Where("sku_id = ? AND status = 0 AND is_deleted = 0", sku.SkuId)
			if cardType == 0 {
				var available int64
				if err := tx.Table("sys_card_secret").
					Where("sku_id = ? AND status = 0 AND is_deleted = 0", sku.SkuId).
					Count(&available).Error; err != nil {
					return err
				}
				if int(available)-remainingLocked < number {
					return web.NewBusiness("商品库存不足")
				}
				var cards []model.CardSecret
				if err := q.Limit(number).Find(&cards).Error; err != nil {
					return err
				}
				if len(cards) < number {
					return web.NewBusiness("商品库存不足")
				}
				values := make([]string, 0, len(cards))
				for _, card := range cards {
					if err := tx.Table("sys_card_secret").Where("card_secret_id = ? AND status = 0", card.CardSecretId).
						Updates(map[string]any{
							"sold_count": 1, "total_count": 0, "status": 1,
							"update_time": now,
						}).Error; err != nil {
						return err
					}
					values = append(values, model.StringValue(card.CardSecret))
				}
				updates["card_secret_info"] = strings.Join(values, "\n")
			} else {
				var available int64
				if err := tx.Table("sys_card_secret").
					Select("COALESCE(SUM(total_count),0)").
					Where("sku_id = ? AND status = 0 AND is_deleted = 0", sku.SkuId).
					Scan(&available).Error; err != nil {
					return err
				}
				if int(available)-remainingLocked < number {
					return web.NewBusiness("商品库存不足")
				}
				var card model.CardSecret
				if err := q.Where("total_count >= ?", number).Take(&card).Error; err != nil ||
					card.TotalCount == nil || *card.TotalCount < number {
					return web.NewBusiness("商品库存不足")
				}
				remaining := *card.TotalCount
				sold := model.IntValue(card.SoldCount)
				if remaining <= number {
					sold += remaining
					remaining = 0
					updates["status"] = model.OrderStatusPaid
				} else {
					sold += number
					remaining -= number
				}
				if err := tx.Table("sys_card_secret").Where("card_secret_id = ?", card.CardSecretId).
					Updates(map[string]any{
						"sold_count": sold, "total_count": remaining,
						"status": boolInt(remaining == 0), "update_time": now,
					}).Error; err != nil {
					return err
				}
				values := make([]string, number)
				for i := range values {
					values[i] = model.StringValue(card.CardSecret)
				}
				updates["card_secret_info"] = strings.Join(values, "\n")
			}
		} else {
			if shippingType == 0 {
				updates["status"] = model.OrderStatusPaid
			} else {
				updates["status"] = model.OrderStatusManual
			}
			// The order's own reservation was already released above, so
			// locked_stock now only contains other unpaid orders.
			result := tx.Table("sys_product_sku").
				Where("sku_id = ? AND manual_stock - locked_stock >= ?", sku.SkuId, number).
				Updates(map[string]any{
					"manual_stock": gorm.Expr("manual_stock - ?", number),
					"sales_volume": gorm.Expr("sales_volume + ?", number),
					"update_time":  now,
				})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return web.NewBusiness("商品库存不足")
			}
		}
		orderResult := tx.Table("sys_orders").Where("order_id = ? AND status = 0", orderID).Updates(updates)
		if orderResult.Error != nil {
			return orderResult.Error
		}
		if orderResult.RowsAffected == 0 {
			return web.NewBusiness("订单已处理")
		}
		if err := tx.Table("sys_member").Where("id = ?", member.Id).
			Updates(map[string]any{
				"consume_amount": gorm.Expr("consume_amount + ?", model.DecimalValue(order.TotalAmount)),
				"update_time":    now,
			}).Error; err != nil {
			return err
		}
		h.useCouponTx(tx, &order, now)
		if isMapped {
			tenantID := model.IntValue(member.TenantId)
			if tenantID == 0 {
				tenantID = h.Cfg.App.DefaultTenantID
			}
			if _, err := h.Integration.CreateProcurementTx(tx, &order, mapping, skuMapping, tenantID); err != nil {
				return err
			}
		} else if err := h.handleRebatesTx(tx, &member, productDisplayName(product, sku), orderID, model.DecimalValue(order.TotalAmount), now); err != nil {
			return err
		}
		if err := h.postResellerOrderProfitTx(tx, &order, model.NewTimestamp(now)); err != nil {
			return err
		}
		moneyRecord := &model.MoneyRecord{
			Money: order.TotalAmount, Balance: member.Balance, MemberId: web.Ptr(member.Id),
			RecordType: web.Ptr(1), Name: web.Ptr("在线购买: " + productDisplayName(product, sku)),
			CreateTime: model.Now(), UpdateTime: model.Now(), TenantId: member.TenantId,
		}
		return tx.Table("sys_money_record").Create(moneyRecord).Error
	})
	if err == nil {
		h.Integration.WakeDownstreamCallback(orderID)
	}
	return err
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func productDisplayName(product model.Product, sku *model.ProductSku) string {
	if sku != nil {
		label := model.StringValue(sku.Name)
		if sku.SpecText != nil && strings.TrimSpace(*sku.SpecText) != "" {
			label = *sku.SpecText
		}
		if strings.TrimSpace(label) != "" {
			return "[" + label + "]" + model.StringValue(product.Name)
		}
	}
	return model.StringValue(product.Name)
}

func (h *Handler) useCouponTx(tx *gorm.DB, order *model.Orders, now time.Time) {
	if order.IsCoupon == nil || *order.IsCoupon != 1 || order.CouponId == nil {
		return
	}
	var coupon model.Coupon
	if err := tx.Table("sys_coupon").Where("coupon_id = ?", *order.CouponId).Take(&coupon).Error; err != nil {
		return
	}
	updates := map[string]any{"update_time": now}
	if coupon.CouponType != nil && *coupon.CouponType == 0 {
		updates["remaining_quantity"] = 0
		updates["status"] = 1
	} else {
		remaining := model.IntValue(coupon.RemainingQuantity) - 1
		updates["remaining_quantity"] = remaining
		if remaining <= 0 {
			updates["status"] = 1
		}
	}
	_ = tx.Table("sys_coupon").Where("coupon_id = ?", coupon.CouponId).Updates(updates).Error
}

func (h *Handler) handleRebatesTx(tx *gorm.DB, member *model.Member, vehicleName, orderID string,
	money decimal.Decimal, now time.Time) error {
	if !h.featureFlags().InviteRebate {
		return nil
	}
	setting, err := h.storeSetting()
	if err != nil || setting == nil || setting.RebateCount == nil ||
		member == nil || member.RebateCount == nil {
		return nil
	}
	if *member.RebateCount <= 0 || *member.RebateCount > *setting.RebateCount {
		return nil
	}
	// Payment callbacks and fillOrder can be retried. Never create a second
	// rebate row for the same order.
	var existing int64
	if err := tx.Table("sys_rebate_record").Where("order_id = ?", orderID).Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}
	var parent model.Member
	err = tx.Table("sys_member_relation r").
		Select("m.*").
		Joins("JOIN sys_member m ON m.id = r.parent_id").
		Where("r.child_id = ? AND r.tenant_id = ? AND m.deleted = 0 AND m.state = 0",
			member.Id, model.IntValue(member.TenantId)).
		Order("r.id ASC").
		Take(&parent).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if parent.RebatePercentage == nil || *parent.RebatePercentage < 0 || *parent.RebatePercentage > 100 {
		return nil
	}
	rate := decimal.NewFromInt(int64(*parent.RebatePercentage)).Div(decimal.NewFromInt(100))
	brokerage := money.Mul(rate).Round(2)
	childResult := tx.Table("sys_member").Where("id = ? AND rebate_count > 0", member.Id).
		Update("rebate_count", gorm.Expr("rebate_count - 1"))
	if childResult.Error != nil {
		return childResult.Error
	}
	if childResult.RowsAffected == 0 {
		return nil
	}
	if err := tx.Table("sys_member").Where("id = ?", parent.Id).
		Updates(map[string]any{
			"rebate_amount": gorm.Expr("rebate_amount + ?", brokerage),
			"update_time":   now,
		}).Error; err != nil {
		return err
	}
	record := &model.RebateRecord{
		OrderId: web.Ptr(orderID), MemberId: web.Ptr(parent.Id), Money: &money,
		Status: web.Ptr(1), Brokerage: &brokerage, LowerNickName: member.NickName,
		ProductName: web.Ptr(vehicleName), LowerMemberId: web.Ptr(member.Id),
		PaymentTime: model.Now(), CreateTime: model.Now(), UpdateTime: model.Now(),
		TenantId: member.TenantId,
	}
	return tx.Table("sys_rebate_record").Create(record).Error
}
