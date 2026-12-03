package handler

import (
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// ProductPage implements GET /api/product/product/page.
func (h *Handler) ProductPage(c *gin.Context) {
	h.productAdminList(c, true)
}

// ProductListAdmin implements GET /api/product/product.
func (h *Handler) ProductListAdmin(c *gin.Context) {
	h.productAdminList(c, false)
}

func (h *Handler) productAdminList(c *gin.Context, paged bool) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_product a").
		Select(`a.*, c.name AS classify_name,
			CASE WHEN a.stock_source = 1 THEN
				(SELECT COALESCE(SUM(CASE WHEN s2.card_type = 0 THEN 1 ELSE cs.sold_count END), 0)
				 FROM sys_card_secret cs JOIN sys_product_sku s2 ON s2.sku_id = cs.sku_id
				 WHERE s2.product_id = a.product_id AND cs.is_deleted = 0 AND cs.status = 1)
			ELSE
				(SELECT COALESCE(SUM(s2.sales_volume), 0) FROM sys_product_sku s2
				 WHERE s2.product_id = a.product_id AND s2.deleted = 0)
			END AS used_count,
			CASE WHEN a.stock_source = 1 THEN
				(SELECT COALESCE(SUM(CASE WHEN s2.card_type = 0 THEN 1 ELSE cs.total_count END), 0)
				 FROM sys_card_secret cs JOIN sys_product_sku s2 ON s2.sku_id = cs.sku_id
				 WHERE s2.product_id = a.product_id AND cs.is_deleted = 0 AND cs.status = 0)
				- (SELECT COALESCE(SUM(s3.locked_stock), 0) FROM sys_product_sku s3
				 WHERE s3.product_id = a.product_id AND s3.deleted = 0)
			ELSE
				(SELECT COALESCE(SUM(s2.manual_stock - s2.locked_stock), 0) FROM sys_product_sku s2
				 WHERE s2.product_id = a.product_id AND s2.deleted = 0)
			END AS unused_count,
			MAX(s.price) AS max_price,
			MIN(s.price) AS min_price,
			GROUP_CONCAT(DISTINCT s.price ORDER BY s.price ASC) AS category_prices,
			COUNT(DISTINCT s.sku_id) AS category_count`).
		Joins("JOIN sys_classify c ON a.classify_id = c.classify_id").
		Joins("LEFT JOIN sys_product_sku s ON a.product_id = s.product_id AND s.deleted = 0 AND s.status = 1").
		Where("a.tenant_id = ?", tenant)
	if v, ok := parseIntQuery(c, "productId"); ok {
		base = base.Where("a.product_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "classifyId"); ok {
		base = base.Where("a.classify_id = ?", v)
	}
	if v := strings.TrimSpace(c.Query("name")); v != "" {
		base = base.Where("a.name LIKE ?", "%"+v+"%")
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		base = base.Where("a.status = ?", v)
	}
	if v, ok := parseIntQuery(c, "cardType"); ok {
		base = base.Where("a.card_type = ?", v)
	}
	if v, ok := parseIntQuery(c, "shippingType"); ok {
		base = base.Where("a.shipping_type = ?", v)
	}
	if v, ok := parseIntQuery(c, "categoryEnabled"); ok {
		if v == 1 {
			base = base.Where("EXISTS (SELECT 1 FROM sys_product_spec_group g WHERE g.product_id = a.product_id AND g.deleted = 0)")
		} else {
			base = base.Where("NOT EXISTS (SELECT 1 FROM sys_product_spec_group g WHERE g.product_id = a.product_id AND g.deleted = 0)")
		}
	}
	if v := strings.TrimSpace(c.Query("uniqueLink")); v != "" {
		base = base.Where("a.unique_link = ?", v)
	}
	base = base.Group("a.product_id")
	var total int64
	sub := base.Session(&gorm.Session{}).Select("a.product_id").Group("a.product_id")
	if err := h.Svc.Store.DB.Table("(?) AS grouped", sub).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	products := make([]model.Product, 0)
	q := base.Session(&gorm.Session{})
	defaults := []web.OrderItem{}
	if paged {
		defaults = []web.OrderItem{{Column: "a.sort_order", Desc: false}}
	}
	q = web.ApplyOrder(q, web.QualifyOrders(web.OrdersFromParam(&param), "a"), defaults...)
	if paged {
		q = web.Paginate(q, &param)
	}
	if err := q.Find(&products).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if paged {
		web.WriteOK(c, web.PageResult{List: products, Count: total})
		return
	}
	web.WriteOK(c, products)
}

// ClassifyPage implements GET /api/product/classify/page.
func (h *Handler) ClassifyPage(c *gin.Context) {
	h.classifyAdminList(c, true)
}

// ClassifyListAdmin implements GET /api/product/classify.
func (h *Handler) ClassifyListAdmin(c *gin.Context) {
	h.classifyAdminList(c, false)
}

func (h *Handler) classifyAdminList(c *gin.Context, paged bool) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_classify a").
		Select(`a.*, (SELECT COUNT(*) FROM sys_product p WHERE p.classify_id = a.classify_id) AS product_count`).
		Where("a.tenant_id = ?", tenant)
	if v, ok := parseIntQuery(c, "classifyId"); ok {
		base = base.Where("a.classify_id = ?", v)
	}
	if v := strings.TrimSpace(c.Query("name")); v != "" {
		base = base.Where("a.name LIKE ?", "%"+v+"%")
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		base = base.Where("a.status = ?", v)
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.Classify, 0)
	q := base.Session(&gorm.Session{})
	if paged {
		q = web.ApplyOrder(q, web.QualifyOrders(web.OrdersFromParam(&param), "a"),
			web.OrderItem{Column: "a.sort_order", Desc: false})
		q = web.Paginate(q, &param)
	}
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	if paged {
		web.WriteOK(c, web.PageResult{List: list, Count: total})
		return
	}
	web.WriteOK(c, list)
}

// OrdersPage implements GET /api/income/orders/page.
func (h *Handler) OrdersPage(c *gin.Context) {
	h.ordersAdminList(c, true)
}

// OrdersListAdmin implements GET /api/income/orders.
func (h *Handler) OrdersListAdmin(c *gin.Context) {
	h.ordersAdminList(c, false)
}

func (h *Handler) ordersAdminList(c *gin.Context, paged bool) {
	param := parseOrdersParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_orders a").
		Select(`a.*, p.name AS product_name, m.email AS member_email,
			COALESCE(NULLIF(a.sku_name, ''), s.name, p.name) AS category_name,
			co.code AS coupon_code`).
		Joins("LEFT JOIN sys_product p ON a.product_id = p.product_id").
		Joins("LEFT JOIN sys_member m ON a.member_id = m.id").
		Joins("LEFT JOIN sys_product_sku s ON a.sku_id = s.sku_id").
		Joins("LEFT JOIN sys_coupon co ON a.coupon_id = co.coupon_id AND a.coupon_id IS NOT NULL").
		Where("a.tenant_id = ?", tenant)
	if v := strings.TrimSpace(c.Query("productName")); v != "" {
		base = base.Where("p.name LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("email")); v != "" {
		base = base.Where("m.email LIKE ?", "%"+v+"%")
	}
	if param.OrderId != nil {
		base = base.Where("a.order_id = ?", *param.OrderId)
	}
	if param.RefundType != nil {
		base = base.Where("a.status = ?", *param.RefundType)
	} else if param.Status != nil {
		base = base.Where("a.status = ?", *param.Status)
	}
	if param.ProductId != nil {
		base = base.Where("a.product_id = ?", *param.ProductId)
	}
	if param.SkuId != nil {
		base = base.Where("a.sku_id = ?", *param.SkuId)
	}
	if param.CategoryId != nil {
		base = base.Where("(a.sku_id = ? OR a.category_id = ?)", *param.CategoryId, *param.CategoryId)
	}
	if param.PaymentType != nil {
		base = base.Where("a.payment_type LIKE ?", "%"+*param.PaymentType+"%")
	}
	if v, ok := parseIntQuery(c, "shippingType"); ok {
		base = base.Where("a.shipping_type = ?", v)
	}
	if v := strings.TrimSpace(c.Query("cardSecretInfo")); v != "" {
		base = base.Where("a.card_secret_info LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("attachInfo")); v != "" {
		base = base.Where("a.attach_info LIKE ?", "%"+v+"%")
	}
	if v, ok := parseIntQuery(c, "couponId"); ok {
		base = base.Where("a.coupon_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "number"); ok {
		base = base.Where("a.number = ?", v)
	}
	if v := strings.TrimSpace(c.Query("serialNumber")); v != "" {
		base = base.Where("a.serial_number LIKE ?", "%"+v+"%")
	}
	if param.CreateTimeStart != nil {
		base = base.Where("a.create_time >= ?", *param.CreateTimeStart)
	}
	if param.CreateTimeEnd != nil {
		base = base.Where("a.create_time <= ?", *param.CreateTimeEnd)
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.Orders, 0)
	q := base.Session(&gorm.Session{})
	baseParam := web.BaseParam{Page: param.Page, Limit: param.Limit, Sort: param.Sort, Order: param.Order}
	q = web.ApplyOrder(q, web.QualifyOrders(web.OrdersFromParam(&baseParam), "a"), web.OrderItem{Column: "a.create_time", Desc: true})
	if paged {
		q = web.Paginate(q, &baseParam)
	}
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	for i := range list {
		decorateOrderModelSpec(&list[i])
		if list[i].CategoryName == nil && list[i].SkuName != nil {
			list[i].CategoryName = list[i].SkuName
		}
	}
	if paged {
		web.WriteOK(c, web.PageResult{List: list, Count: total})
		return
	}
	web.WriteOK(c, list)
}

// RechargeRecordPage implements GET /api/income/recharge-record/page.
func (h *Handler) RechargeRecordPage(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_recharge_record a").
		Select("a.*, m.email AS member_email").
		Joins("LEFT JOIN sys_member m ON a.member_id = m.id").
		Where("a.tenant_id = ?", tenant)
	if v := strings.TrimSpace(c.Query("email")); v != "" {
		base = base.Where("m.email = ?", v)
	}
	if v, ok := parseIntQuery(c, "rechargeId"); ok {
		base = base.Where("a.recharge_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "memberId"); ok {
		base = base.Where("a.member_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		base = base.Where("a.status = ?", v)
	}
	if v := strings.TrimSpace(c.Query("paymentType")); v != "" {
		base = base.Where("a.payment_type LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("serialNumber")); v != "" {
		base = base.Where("a.serial_number LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("name")); v != "" {
		base = base.Where("a.name LIKE ?", "%"+v+"%")
	}
	if param.CreateTimeStart != nil && strings.TrimSpace(*param.CreateTimeStart) != "" {
		base = base.Where("a.create_time >= ?", strings.TrimSpace(*param.CreateTimeStart))
	}
	if param.CreateTimeEnd != nil && strings.TrimSpace(*param.CreateTimeEnd) != "" {
		base = base.Where("a.create_time <= ?", strings.TrimSpace(*param.CreateTimeEnd))
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	q := web.ApplyOrder(base.Session(&gorm.Session{}),
		web.QualifyOrders(web.OrdersFromParam(&param), "a"),
		web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &param)
	list := make([]model.RechargeRecord, 0)
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// AgentOrdersPage implements GET /api/income/agent-orders/page.
func (h *Handler) AgentOrdersPage(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_agent_orders a").
		Select("a.*, m.email AS member_email, ap.package_name AS package_name").
		Joins("LEFT JOIN sys_member m ON a.member_id = m.id").
		Joins("LEFT JOIN sys_agent_package ap ON a.agent_id = ap.agent_id").
		Where("a.tenant_id = ?", tenant)
	if v := strings.TrimSpace(c.Query("email")); v != "" {
		base = base.Where("m.email = ?", v)
	}
	if v, ok := parseIntQuery(c, "agentOrderId"); ok {
		base = base.Where("a.agent_order_id = ?", v)
	}
	if v := strings.TrimSpace(c.Query("serialNumber")); v != "" {
		base = base.Where("a.serial_number LIKE ?", "%"+v+"%")
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		base = base.Where("a.status = ?", v)
	}
	if v, ok := parseIntQuery(c, "agentId"); ok {
		base = base.Where("a.agent_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "memberId"); ok {
		base = base.Where("a.member_id = ?", v)
	}
	if v := strings.TrimSpace(c.Query("paymentType")); v != "" {
		base = base.Where("a.payment_type LIKE ?", "%"+v+"%")
	}
	if param.CreateTimeStart != nil && strings.TrimSpace(*param.CreateTimeStart) != "" {
		base = base.Where("a.create_time >= ?", strings.TrimSpace(*param.CreateTimeStart))
	}
	if param.CreateTimeEnd != nil && strings.TrimSpace(*param.CreateTimeEnd) != "" {
		base = base.Where("a.create_time <= ?", strings.TrimSpace(*param.CreateTimeEnd))
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	q := web.ApplyOrder(base.Session(&gorm.Session{}),
		web.QualifyOrders(web.OrdersFromParam(&param), "a"),
		web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &param)
	list := make([]model.AgentOrders, 0)
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// MoneyRecordPage implements GET /api/income/money-record/page.
func (h *Handler) MoneyRecordPage(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_money_record a").
		Select("a.*, m.email AS member_email").
		Joins("LEFT JOIN sys_member m ON a.member_id = m.id").
		Where("a.tenant_id = ?", tenant)
	if v := strings.TrimSpace(c.Query("email")); v != "" {
		base = base.Where("m.email = ?", v)
	}
	if v, ok := parseIntQuery(c, "id"); ok {
		base = base.Where("a.id = ?", v)
	}
	if v, ok := parseIntQuery(c, "memberId"); ok {
		base = base.Where("a.member_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "recordType"); ok {
		base = base.Where("a.record_type = ?", v)
	}
	if v := strings.TrimSpace(c.Query("name")); v != "" {
		base = base.Where("a.name LIKE ?", "%"+v+"%")
	}
	if param.CreateTimeStart != nil && strings.TrimSpace(*param.CreateTimeStart) != "" {
		base = base.Where("a.create_time >= ?", strings.TrimSpace(*param.CreateTimeStart))
	}
	if param.CreateTimeEnd != nil && strings.TrimSpace(*param.CreateTimeEnd) != "" {
		base = base.Where("a.create_time <= ?", strings.TrimSpace(*param.CreateTimeEnd))
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	q := web.ApplyOrder(base.Session(&gorm.Session{}),
		web.QualifyOrders(web.OrdersFromParam(&param), "a"),
		web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &param)
	list := make([]model.MoneyRecord, 0)
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// RebateRecordPage implements GET /api/member/rebate-record/page.
func (h *Handler) RebateRecordPage(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_rebate_record a").
		Select("a.*, m.email AS superior_email, sm.email AS lower_email").
		Joins("LEFT JOIN sys_member m ON a.member_id = m.id").
		Joins("LEFT JOIN sys_member sm ON a.lower_member_id = sm.id").
		Where("a.tenant_id = ?", tenant)
	if v := strings.TrimSpace(c.Query("superiorEmail")); v != "" {
		base = base.Where("m.email LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("lowerEmail")); v != "" {
		base = base.Where("sm.email LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("orderId")); v != "" {
		base = base.Where("a.order_id LIKE ?", "%"+v+"%")
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		base = base.Where("a.status = ?", v)
	}
	if v, ok := parseIntQuery(c, "memberId"); ok {
		base = base.Where("a.member_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "lowerMemberId"); ok {
		base = base.Where("a.lower_member_id = ?", v)
	}
	if v := strings.TrimSpace(c.Query("productName")); v != "" {
		base = base.Where("a.product_name LIKE ?", "%"+v+"%")
	}
	if param.CreateTimeStart != nil && strings.TrimSpace(*param.CreateTimeStart) != "" {
		base = base.Where("a.create_time >= ?", strings.TrimSpace(*param.CreateTimeStart))
	}
	if param.CreateTimeEnd != nil && strings.TrimSpace(*param.CreateTimeEnd) != "" {
		base = base.Where("a.create_time <= ?", strings.TrimSpace(*param.CreateTimeEnd))
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	q := web.ApplyOrder(base.Session(&gorm.Session{}),
		web.QualifyOrders(web.OrdersFromParam(&param), "a"),
		web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &param)
	list := make([]model.RebateRecord, 0)
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// WithdrawRecordPage implements GET /api/member/withdraw-record/page.
func (h *Handler) WithdrawRecordPage(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_withdraw_record a").
		Select("a.*, m.email AS member_email").
		Joins("LEFT JOIN sys_member m ON a.member_id = m.id").
		Where("a.tenant_id = ?", tenant)
	if v := strings.TrimSpace(c.Query("email")); v != "" {
		base = base.Where("m.email = ?", v)
	}
	if v, ok := parseIntQuery(c, "id"); ok {
		base = base.Where("a.id = ?", v)
	}
	if v, ok := parseIntQuery(c, "memberId"); ok {
		base = base.Where("a.member_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		base = base.Where("a.status = ?", v)
	}
	if v := strings.TrimSpace(c.Query("withdrawType")); v != "" {
		base = base.Where("a.withdraw_type LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("account")); v != "" {
		base = base.Where("a.account LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("username")); v != "" {
		base = base.Where("a.username LIKE ?", "%"+v+"%")
	}
	if param.CreateTimeStart != nil && strings.TrimSpace(*param.CreateTimeStart) != "" {
		base = base.Where("a.create_time >= ?", strings.TrimSpace(*param.CreateTimeStart))
	}
	if param.CreateTimeEnd != nil && strings.TrimSpace(*param.CreateTimeEnd) != "" {
		base = base.Where("a.create_time <= ?", strings.TrimSpace(*param.CreateTimeEnd))
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	q := web.ApplyOrder(base.Session(&gorm.Session{}),
		web.QualifyOrders(web.OrdersFromParam(&param), "a"),
		web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &param)
	list := make([]model.WithdrawRecord, 0)
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// MemberPage implements GET /api/member/member/page with the aggregated
// statistics used by the admin member list.
func (h *Handler) MemberPage(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_member a").
		Select(`a.*, COUNT(DISTINCT o.order_id) AS total_orders_count,
			COUNT(DISTINCT r.order_id) AS total_rebate_orders_count,
			ap.package_name AS agent_name, ap.package_name AS package_name,
			(SELECT COALESCE(SUM(so.total_amount), 0) FROM sys_orders so WHERE so.status != 0 AND so.member_id = a.id AND so.tenant_id = a.tenant_id)
			+ (SELECT COALESCE(SUM(sao.total_amount), 0) FROM sys_agent_orders sao WHERE sao.status != 0 AND sao.member_id = a.id AND sao.tenant_id = a.tenant_id)
			AS total_orders_amount,
			COUNT(DISTINCT sc.id) AS total_invite_count`).
		Joins("LEFT JOIN sys_orders o ON a.id = o.member_id AND o.tenant_id = a.tenant_id").
		Joins("LEFT JOIN sys_rebate_record r ON a.id = r.member_id AND o.order_id = r.order_id AND r.status = 1").
		Joins("LEFT JOIN sys_agent_package ap ON a.agent_package_id = ap.agent_id").
		Joins("LEFT JOIN sys_member_relation sr ON a.id = sr.parent_id AND sr.tenant_id = a.tenant_id").
		Joins("LEFT JOIN sys_member sc ON sc.id = sr.child_id AND sc.deleted = 0 AND sc.tenant_id = a.tenant_id").
		Where("a.deleted = 0 AND a.tenant_id = ?", tenant)
	if v, ok := parseIntQuery(c, "id"); ok {
		base = base.Where("a.id = ?", v)
	}
	if v := strings.TrimSpace(c.Query("email")); v != "" {
		base = base.Where("a.email LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(c.Query("nickName")); v != "" {
		base = base.Where("a.nick_name LIKE ?", "%"+v+"%")
	}
	if v, ok := parseIntQuery(c, "state"); ok {
		base = base.Where("a.state = ?", v)
	}
	if v, ok := parseIntQuery(c, "isAgent"); ok {
		base = base.Where("a.is_agent = ?", v)
	}
	base = base.Group("a.id, ap.package_name")
	var total int64
	sub := base.Session(&gorm.Session{}).Select("a.id").Group("a.id, ap.package_name")
	if err := h.Svc.Store.DB.Table("(?) AS grouped", sub).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.Member, 0)
	orders := web.OrdersFromParam(&param)
	for i := range orders {
		switch orders[i].Column {
		case "total_orders_count", "total_rebate_orders_count", "total_invite_count", "total_orders_amount", "agent_name", "package_name":
			// These are SELECT aliases, not columns on sys_member.
		default:
			if !strings.Contains(orders[i].Column, ".") {
				orders[i].Column = "a." + orders[i].Column
			}
		}
	}
	q := web.ApplyOrder(base.Session(&gorm.Session{}), orders,
		web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &param)
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// VoucherPage implements GET /api/marketing/voucher/page. The page's quota
// column shows the agent package name for package vouchers, so join it here.
func (h *Handler) VoucherPage(c *gin.Context) {
	param := parseBaseParam(c)
	tenant := web.TenantOrDefault(c, 2)
	base := h.Svc.Store.DB.Table("sys_voucher a").
		Select("a.*, ap.package_name AS combo_name").
		Joins("LEFT JOIN sys_agent_package ap ON a.combo_id = ap.agent_id").
		Where("a.tenant_id = ?", tenant)
	if v, ok := parseIntQuery(c, "id"); ok {
		base = base.Where("a.id = ?", v)
	}
	if v, ok := parseIntQuery(c, "voucherType"); ok {
		base = base.Where("a.voucher_type = ?", v)
	}
	if v, ok := parseIntQuery(c, "comboId"); ok {
		base = base.Where("a.combo_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "status"); ok {
		base = base.Where("a.status = ?", v)
	}
	if v := strings.TrimSpace(c.Query("content")); v != "" {
		base = base.Where("a.content LIKE ?", "%"+v+"%")
	}
	if param.CreateTimeStart != nil && strings.TrimSpace(*param.CreateTimeStart) != "" {
		base = base.Where("a.create_time >= ?", strings.TrimSpace(*param.CreateTimeStart))
	}
	if param.CreateTimeEnd != nil && strings.TrimSpace(*param.CreateTimeEnd) != "" {
		base = base.Where("a.create_time <= ?", strings.TrimSpace(*param.CreateTimeEnd))
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]model.Voucher, 0)
	q := web.ApplyOrder(base.Session(&gorm.Session{}), web.QualifyOrders(web.OrdersFromParam(&param), "a"),
		web.OrderItem{Column: "a.create_time", Desc: true})
	q = web.Paginate(q, &param)
	if err := q.Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}
