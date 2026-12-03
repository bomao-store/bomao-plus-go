package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/web"
)

type MemberRankingDTO struct {
	Id          *int    `json:"id"`
	Email       *string `json:"email"`
	TotalOrders *int    `json:"totalOrders"`
	TotalSpent  *int    `json:"totalSpent"`
}

type ProductRankingDTO struct {
	ProductId        *int    `json:"productId"`
	ProductName      *string `json:"productName"`
	OrderCount       *int    `json:"orderCount"`
	TotalSalesAmount *int    `json:"totalSalesAmount"`
}

type BalanceRankingDTO struct {
	RechargeId       *int64  `json:"rechargeId"`
	Email            *string `json:"email"`
	OrderCount       *int    `json:"orderCount"`
	TotalSalesAmount *int    `json:"totalSalesAmount"`
}

type analysisStatistics struct {
	TotalSalesAmount      *decimal.Decimal `json:"total_sales_amount"`
	TotalPaymentCount     *int64           `json:"total_payment_count"`
	TodaySalesAmount      *decimal.Decimal `json:"today_sales_amount"`
	TodayPaymentCount     *int64           `json:"today_payment_count"`
	TotalRechargeBalance  *decimal.Decimal `json:"total_recharge_balance"`
	TodayRechargeAmount   *decimal.Decimal `json:"today_recharge_amount"`
	TotalOpenMemberAmount *decimal.Decimal `json:"total_open_member_amount"`
	TotalOpenMemberCount  *int64           `json:"total_open_member_count"`
	TodayOpenMemberAmount *decimal.Decimal `json:"today_open_member_amount"`
	TodayOpenMemberCount  *int64           `json:"today_open_member_count"`
}

type dailyValue struct {
	Day   string           `json:"day"`
	Value *decimal.Decimal `json:"value"`
}

type dailyCount struct {
	Day   string `json:"day"`
	Value *int64 `json:"value"`
}

// AnalysisData implements ANY /api/dashboard/analysis/getAnalysisData.
func (h *Handler) AnalysisData(c *gin.Context) {
	var statistics analysisStatistics
	tenantID := web.TenantID(c)
	err := h.Svc.Store.DB.Raw(`SELECT
		COALESCE((SELECT SUM(total_amount) FROM sys_orders WHERE status != 0 AND tenant_id = ?), 0) AS total_sales_amount,
		COALESCE((SELECT COUNT(*) FROM sys_orders WHERE status != 0 AND tenant_id = ?), 0) AS total_payment_count,
		COALESCE((SELECT SUM(total_amount) FROM sys_orders WHERE status != 0 AND DATE(payment_time) = CURDATE() AND tenant_id = ?), 0) AS today_sales_amount,
		COALESCE((SELECT COUNT(*) FROM sys_orders WHERE status != 0 AND DATE(payment_time) = CURDATE() AND tenant_id = ?), 0) AS today_payment_count,
		COALESCE((SELECT SUM(total_amount) FROM sys_recharge_record WHERE status = 1 AND tenant_id = ?), 0) AS total_recharge_balance,
		COALESCE((SELECT SUM(total_amount) FROM sys_recharge_record WHERE status = 1 AND DATE(payment_time) = CURDATE() AND tenant_id = ?), 0) AS today_recharge_amount,
		COALESCE((SELECT SUM(total_amount) FROM sys_agent_orders WHERE status = 1 AND tenant_id = ?), 0) AS total_open_member_amount,
		COALESCE((SELECT COUNT(*) FROM sys_agent_orders WHERE status = 1 AND tenant_id = ?), 0) AS total_open_member_count,
		COALESCE((SELECT SUM(total_amount) FROM sys_agent_orders WHERE status = 1 AND DATE(create_time) = CURDATE() AND tenant_id = ?), 0) AS today_open_member_amount,
		COALESCE((SELECT COUNT(*) FROM sys_agent_orders WHERE status = 1 AND DATE(create_time) = CURDATE() AND tenant_id = ?), 0) AS today_open_member_count`,
		tenantID, tenantID, tenantID, tenantID, tenantID, tenantID, tenantID, tenantID, tenantID, tenantID).Scan(&statistics).Error
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, map[string]any{"statistics": statistics})
}

// SaleroomList implements ANY /api/dashboard/analysis/getSaleroomList.
func (h *Handler) SaleroomList(c *gin.Context) {
	tenantID := web.TenantID(c)
	var sales []dailyValue
	if err := h.dailySeries(tenantID, "COALESCE(SUM(o.total_amount), 0)", &sales); err != nil {
		web.RespondError(c, err)
		return
	}
	var counts []dailyCount
	if err := h.dailySeries(tenantID, "COALESCE(COUNT(o.order_id), 0)", &counts); err != nil {
		web.RespondError(c, err)
		return
	}
	var recharges []dailyValue
	if err := h.rechargeDailySeries(tenantID, &recharges); err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, map[string]any{
		"salesData": web.EmptyIfNil(sales), "orderCounts": web.EmptyIfNil(counts),
		"rechargeData": web.EmptyIfNil(recharges),
	})
}

func (h *Handler) dailySeries(tenantID int, aggregate string, out any) error {
	query := `SELECT DATE_FORMAT(date_series.day, '%m月%d日') AS day, ` + aggregate + ` AS value
		FROM (SELECT CURDATE() AS day
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 1 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 2 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 3 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 4 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 5 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 6 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 7 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 8 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 9 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 10 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 11 DAY)) AS date_series
		LEFT JOIN sys_orders o ON DATE(o.payment_time) = date_series.day
			AND o.status != 0 AND o.tenant_id = ?
		GROUP BY date_series.day ORDER BY date_series.day ASC`
	return h.Svc.Store.DB.Raw(query, tenantID).Scan(out).Error
}

// rechargeDailySeries returns the paid recharge amount for each of the last
// 12 days, aligned with the sales series used by the dashboard charts.
func (h *Handler) rechargeDailySeries(tenantID int, out any) error {
	query := `SELECT DATE_FORMAT(date_series.day, '%m月%d日') AS day,
		COALESCE(SUM(rr.total_amount), 0) AS value
		FROM (SELECT CURDATE() AS day
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 1 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 2 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 3 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 4 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 5 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 6 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 7 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 8 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 9 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 10 DAY)
			UNION ALL SELECT DATE_SUB(CURDATE(), INTERVAL 11 DAY)) AS date_series
		LEFT JOIN sys_recharge_record rr ON DATE(rr.payment_time) = date_series.day
			AND rr.status = 1 AND rr.tenant_id = ?
		GROUP BY date_series.day ORDER BY date_series.day ASC`
	return h.Svc.Store.DB.Raw(query, tenantID).Scan(out).Error
}

// MemberRankingPage implements GET /api/dashboard/analysis/memberRankingPage.
func (h *Handler) MemberRankingPage(c *gin.Context) {
	param := parseBaseParam(c)
	// 时间条件放在 JOIN 中, 避免 LEFT JOIN 被 WHERE 退化为 INNER JOIN,
	// 使所选时间范围内没有订单的会员也能展示为 0.
	join := "LEFT JOIN sys_orders o ON m.id = o.member_id AND o.status <> 0"
	joinArgs := make([]any, 0, 2)
	if v := web.ValString(param.CreateTimeStart); v != "" {
		join += " AND o.create_time >= ?"
		joinArgs = append(joinArgs, v)
	}
	if v := web.ValString(param.CreateTimeEnd); v != "" {
		join += " AND o.create_time <= ?"
		joinArgs = append(joinArgs, v)
	}
	base := h.Svc.Store.DB.Table("sys_member m").
		Select(`m.id, m.email AS email, COUNT(o.order_id) AS total_orders,
			CAST(IFNULL(SUM(o.total_amount), 0) AS SIGNED) AS total_spent`).
		Joins(join, joinArgs...).
		Group("m.id, m.email")
	base = base.Where("m.tenant_id = ?", web.TenantOrDefault(c, 2))
	var total int64
	sub := base.Session(&gorm.Session{}).Select("m.id").Group("m.id, m.email")
	if err := h.Svc.Store.DB.Table("(?) AS grouped", sub).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]MemberRankingDTO, 0)
	q := web.ApplyOrder(base.Session(&gorm.Session{}), web.OrdersFromParam(&param), web.OrderItem{Column: "total_spent", Desc: true})
	q = web.Paginate(q, &param)
	if err := q.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// ProductRankingPage implements GET /api/dashboard/analysis/productRankingPage.
func (h *Handler) ProductRankingPage(c *gin.Context) {
	param := parseBaseParam(c)
	// 时间条件放在 JOIN 中, 使所选时间范围内没有订单的商品也能展示为 0.
	join := "LEFT JOIN sys_orders o ON p.product_id = o.product_id AND o.status <> 0"
	joinArgs := make([]any, 0, 2)
	if v := web.ValString(param.CreateTimeStart); v != "" {
		join += " AND o.create_time >= ?"
		joinArgs = append(joinArgs, v)
	}
	if v := web.ValString(param.CreateTimeEnd); v != "" {
		join += " AND o.create_time <= ?"
		joinArgs = append(joinArgs, v)
	}
	base := h.Svc.Store.DB.Table("sys_product p").
		Select(`p.product_id, p.name AS product_name, COUNT(DISTINCT o.member_id) AS order_count,
			CAST(IFNULL(SUM(o.total_amount), 0) AS SIGNED) AS total_sales_amount`).
		Joins(join, joinArgs...).
		Where("p.tenant_id = ?", web.TenantOrDefault(c, 2)).
		Group("p.product_id, p.name")
	var total int64
	sub := base.Session(&gorm.Session{}).Select("p.product_id").Group("p.product_id, p.name")
	if err := h.Svc.Store.DB.Table("(?) AS grouped", sub).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]ProductRankingDTO, 0)
	q := web.ApplyOrder(base.Session(&gorm.Session{}), web.OrdersFromParam(&param),
		web.OrderItem{Column: "total_sales_amount", Desc: true})
	q = web.Paginate(q, &param)
	if err := q.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}

// BalanceRankingPage implements GET /api/dashboard/analysis/balanceRankingPage.
func (h *Handler) BalanceRankingPage(c *gin.Context) {
	param := parseBaseParam(c)
	// 时间条件放在 JOIN 中, 使所选时间范围内没有充值的会员也能展示为 0.
	join := "LEFT JOIN sys_recharge_record rr ON m.id = rr.member_id AND rr.status <> 0"
	joinArgs := make([]any, 0, 2)
	if v := web.ValString(param.CreateTimeStart); v != "" {
		join += " AND rr.create_time >= ?"
		joinArgs = append(joinArgs, v)
	}
	if v := web.ValString(param.CreateTimeEnd); v != "" {
		join += " AND rr.create_time <= ?"
		joinArgs = append(joinArgs, v)
	}
	base := h.Svc.Store.DB.Table("sys_member m").
		Select(`m.id AS recharge_id, m.email AS email,
			COUNT(DISTINCT rr.recharge_id) AS order_count,
			CAST(IFNULL(SUM(rr.total_amount), 0) AS SIGNED) AS total_sales_amount`).
		Joins(join, joinArgs...).
		Where("m.tenant_id = ?", web.TenantOrDefault(c, 2)).
		Group("m.id, m.email")
	var total int64
	sub := base.Session(&gorm.Session{}).Select("m.id").Group("m.id, m.email")
	if err := h.Svc.Store.DB.Table("(?) AS grouped", sub).Count(&total).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	list := make([]BalanceRankingDTO, 0)
	q := web.ApplyOrder(base.Session(&gorm.Session{}), web.OrdersFromParam(&param),
		web.OrderItem{Column: "total_sales_amount", Desc: true})
	q = web.Paginate(q, &param)
	if err := q.Scan(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, web.PageResult{List: list, Count: total})
}
