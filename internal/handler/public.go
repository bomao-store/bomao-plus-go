package handler

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/idgen"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

type ProductDTO struct {
	ProductId         *int             `json:"productId"`
	Name              *string          `json:"name"`
	Price             *decimal.Decimal `json:"price"`
	CostPrice         *decimal.Decimal `json:"costPrice"`
	Description       *string          `json:"description"`
	IsPlacard         *int             `json:"isPlacard"`
	Placard           *string          `json:"placard"`
	Status            *int             `json:"status"`
	CoverImage        *string          `json:"coverImage"`
	ShippingType      *int             `json:"shippingType"`
	UniqueLink        *string          `json:"uniqueLink"`
	UnusedCount       *int             `json:"unusedCount"`
	UsedCount         *int             `json:"usedCount"`
	UsageInstructions *string          `json:"usageInstructions"`
	CategoryEnabled   *int             `json:"categoryEnabled"`
	MaxPrice          *decimal.Decimal `json:"maxPrice"`
	MinPrice          *decimal.Decimal `json:"minPrice"`
	PriceRange        *decimal.Decimal `json:"priceRange"`
	CategoryPrices    *string          `json:"categoryPrices"`
	CategoryCount     *int             `json:"categoryCount"`
	SkuCount          *int             `json:"skuCount"`
	ResellerSite      *int             `json:"resellerSite,omitempty"`
	CreateTime        *model.Timestamp `json:"createTime"`
}

type ClassifyDTO struct {
	ClassifyId   *int         `json:"classifyId"`
	Name         *string      `json:"name"`
	Icon         *string      `json:"icon"`
	Status       *int         `json:"status"`
	ProductCount *int         `json:"productCount"`
	Products     []ProductDTO `json:"products"`
}

type ArticleDTO struct {
	Id         *int             `json:"id"`
	Title      *string          `json:"title"`
	Summary    *string          `json:"summary"`
	Likes      *int             `json:"likes"`
	SeeNumber  *int             `json:"seeNumber"`
	Cover      *string          `json:"cover"`
	CreateTime *model.Timestamp `json:"createTime"`
}

type CategoryArticleDTO struct {
	Id             *int64       `json:"id"`
	Name           *string      `json:"name"`
	Summary        *string      `json:"summary"`
	Cover          *string      `json:"cover"`
	Alias          *string      `json:"alias"`
	ArticleCount   *int         `json:"articleCount"`
	ArticleDTOList []ArticleDTO `json:"articleDtoList"`
}

// ProductListPublic implements GET /api/product/product/list.
func (h *Handler) ProductListPublic(c *gin.Context) {
	memberID := web.CurrentMemberID(c)
	products, err := h.queryProducts(c, memberID, false)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, products)
}

// ProductListByClassify implements GET /api/product/product/listByClassifyId.
func (h *Handler) ProductListByClassify(c *gin.Context) {
	memberID := web.CurrentMemberID(c)
	products, err := h.queryProducts(c, memberID, true)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, products)
}

func (h *Handler) queryProducts(c *gin.Context, memberID *int, forceStatus bool) ([]model.Product, error) {
	tenant := web.TenantOrDefault(c, 2)
	q := h.Svc.Store.DB.Table("sys_product").Where("tenant_id = ?", tenant)
	if forceStatus || strings.TrimSpace(c.Query("status")) != "" {
		status := 1
		if v, ok := parseIntQuery(c, "status"); ok {
			status = v
		}
		q = q.Where("status = ?", status)
	}
	if v, ok := parseIntQuery(c, "classifyId"); ok && v != 0 {
		q = q.Where("classify_id = ?", v)
	}
	if v, ok := parseIntQuery(c, "productId"); ok {
		q = q.Where("product_id = ?", v)
	}
	if v := strings.TrimSpace(c.Query("name")); v != "" {
		q = q.Where("name LIKE ?", "%"+v+"%")
	}
	if v, ok := parseIntQuery(c, "cardType"); ok {
		q = q.Where("card_type = ?", v)
	}
	if v, ok := parseIntQuery(c, "shippingType"); ok {
		q = q.Where("shipping_type = ?", v)
	}
	param := parseBaseParam(c)
	q = web.ApplyOrder(q, web.OrdersFromParam(&param), web.OrderItem{Column: "sort_order", Desc: false})
	var products []model.Product
	if err := q.Find(&products).Error; err != nil {
		return nil, err
	}
	var member *model.Member
	if memberID != nil {
		member, _ = h.Svc.GetMemberByID(*memberID)
	}
	productPtrs := make([]*model.Product, 0, len(products))
	for i := range products {
		productPtrs = append(productPtrs, &products[i])
	}
	if err := h.loadProductSkus(productPtrs, member, true); err != nil {
		return nil, err
	}
	products, err := h.applyResellerPricingToProducts(c, products)
	if err != nil {
		return nil, err
	}
	if products == nil {
		products = []model.Product{}
	}
	return products, nil
}

// ProductGetByUniqueLink implements GET /api/product/product/getByUniqueLink/{uniqueLink}.
func (h *Handler) ProductGetByUniqueLink(c *gin.Context) {
	tenant := web.TenantOrDefault(c, 2)
	var product model.Product
	err := h.Svc.Store.DB.Table("sys_product p").
		Select("p.*, c.name AS classify_name").
		Joins("LEFT JOIN sys_classify c ON c.classify_id = p.classify_id").
		Where("p.unique_link = ? AND p.status = 1 AND p.tenant_id = ?",
			c.Param("uniqueLink"), tenant).Take(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		web.WriteOK(c, nil)
		return
	}
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var member *model.Member
	if id := web.CurrentMemberID(c); id != nil {
		member, _ = h.Svc.GetMemberByID(*id)
	}
	if err := h.loadProductSkus([]*model.Product{&product}, member, true); err != nil {
		web.RespondError(c, err)
		return
	}
	priced, err := h.applyResellerPricingToProducts(c, []model.Product{product})
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if len(priced) == 0 {
		web.WriteOK(c, nil)
		return
	}
	web.WriteOK(c, priced[0])
}

// ProductHot implements GET /api/product/product/get-hot-posts.
//
// "热门"按已支付订单的商品数量排序，而不是随机推荐。订单聚合结果按租户
// 缓存 5 分钟，避免每次首页请求都扫描订单表；缓存不可用时仍走覆盖索引。
func (h *Handler) ProductHot(c *gin.Context) {
	tenant := web.TenantOrDefault(c, 2)
	hotIDs, err := h.hotProductIDs(tenant, 50)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	products := make([]model.Product, 0)
	if len(hotIDs) > 0 {
		if err := h.Svc.Store.DB.Where("product_id IN ? AND status = 1 AND tenant_id = ?", hotIDs, tenant).
			Find(&products).Error; err != nil {
			web.RespondError(c, err)
			return
		}
	}
	// 新店或热销商品不足时，用销量/排序兜底，保证首页仍有推荐。
	if len(products) < 4 {
		var fallback []model.Product
		q := h.Svc.Store.DB.Where("status = 1 AND tenant_id = ?", tenant)
		if len(hotIDs) > 0 {
			q = q.Where("product_id NOT IN ?", hotIDs)
		}
		if err := q.Order("sales_volume DESC, sort_order ASC, product_id DESC").
			Limit(12).Find(&fallback).Error; err != nil {
			web.RespondError(c, err)
			return
		}
		products = append(products, fallback...)
	}
	products = orderProductsByIDs(products, hotIDs)

	var member *model.Member
	if id := web.CurrentMemberID(c); id != nil {
		member, _ = h.Svc.GetMemberByID(*id)
	}
	productPtrs := make([]*model.Product, 0, len(products))
	for i := range products {
		productPtrs = append(productPtrs, &products[i])
	}
	if err := h.loadProductSkus(productPtrs, member, true); err != nil {
		web.RespondError(c, err)
		return
	}
	priced, err := h.applyResellerPricingToProducts(c, products)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if len(priced) > 4 {
		priced = priced[:4]
	}
	if priced == nil {
		priced = []model.Product{}
	}
	web.WriteOK(c, priced)
}

// hotProductIDs returns product ids ordered by paid sales quantity. Results are
// cached as a comma-separated id list; a cache miss uses the covering index
// added by EnsureHotProductSchema.
func (h *Handler) hotProductIDs(tenant, limit int) ([]int, error) {
	if limit <= 0 {
		limit = 50
	}
	cacheKey := fmt.Sprintf("hot_product_ids:%d", tenant)
	if h.Svc.Redis != nil {
		if raw, ok := h.Svc.Redis.GetCode(context.Background(), cacheKey); ok && raw != "" {
			return parseIDList(raw), nil
		}
	}
	type hotRow struct {
		ProductId int   `gorm:"column:product_id"`
		Sales     int64 `gorm:"column:sales"`
	}
	rows := make([]hotRow, 0)
	if err := h.Svc.Store.DB.Table("sys_orders o").
		Select("o.product_id, COALESCE(SUM(o.number), 0) AS sales").
		Joins("JOIN sys_product p ON p.product_id = o.product_id AND p.status = 1 AND p.tenant_id = o.tenant_id").
		Where("o.tenant_id = ? AND o.status IN ?", tenant,
			[]int{model.OrderStatusPaid, model.OrderStatusManual, model.OrderStatusDelivered, model.OrderStatusPartlyRefund}).
		Group("o.product_id").
		Order("sales DESC, o.product_id DESC").
		Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	ids := make([]int, 0, len(rows))
	parts := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ProductId)
		parts = append(parts, strconv.Itoa(row.ProductId))
	}
	if h.Svc.Redis != nil && len(parts) > 0 {
		_ = h.Svc.Redis.SetCode(context.Background(), cacheKey, strings.Join(parts, ","), 5*time.Minute)
	}
	return ids, nil
}

func parseIDList(raw string) []int {
	parts := strings.Split(raw, ",")
	ids := make([]int, 0, len(parts))
	for _, part := range parts {
		id, err := strconv.Atoi(strings.TrimSpace(part))
		if err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

// orderProductsByIDs keeps hot ranking order after the IN query.
func orderProductsByIDs(products []model.Product, priorityIDs []int) []model.Product {
	if len(priorityIDs) == 0 || len(products) < 2 {
		return products
	}
	byID := make(map[int]model.Product, len(products))
	for _, product := range products {
		byID[product.ProductId] = product
	}
	ordered := make([]model.Product, 0, len(products))
	seen := make(map[int]struct{}, len(products))
	for _, id := range priorityIDs {
		if product, ok := byID[id]; ok {
			ordered = append(ordered, product)
			seen[id] = struct{}{}
		}
	}
	for _, product := range products {
		if _, ok := seen[product.ProductId]; !ok {
			ordered = append(ordered, product)
		}
	}
	return ordered
}

// ClassifyListPublic implements GET /api/product/classify/list.
func (h *Handler) ClassifyListPublic(c *gin.Context) {
	tenant := web.TenantOrDefault(c, 2)
	var classifies []model.Classify
	if err := h.Svc.Store.DB.Where("status = 1 AND tenant_id = ?", tenant).
		Order("sort_order ASC").Find(&classifies).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	var member *model.Member
	if id := web.CurrentMemberID(c); id != nil {
		member, _ = h.Svc.GetMemberByID(*id)
	}
	result := make([]ClassifyDTO, 0, len(classifies))
	for i := range classifies {
		var products []model.Product
		_ = h.Svc.Store.DB.Where("classify_id = ? AND status = 1 AND tenant_id = ?",
			classifies[i].ClassifyId, tenant).Find(&products).Error
		productPtrs := make([]*model.Product, 0, len(products))
		for j := range products {
			productPtrs = append(productPtrs, &products[j])
		}
		if err := h.loadProductSkus(productPtrs, member, true); err != nil {
			web.RespondError(c, err)
			return
		}
		priced, err := h.applyResellerPricingToProducts(c, products)
		if err != nil {
			web.RespondError(c, err)
			return
		}
		dtos := make([]ProductDTO, 0, len(priced))
		for j := range priced {
			dtos = append(dtos, toProductDTO(priced[j]))
		}
		result = append(result, ClassifyDTO{
			ClassifyId: &classifies[i].ClassifyId, Name: classifies[i].Name, Icon: classifies[i].Icon,
			Status: classifies[i].Status, ProductCount: web.Ptr(len(dtos)), Products: dtos,
		})
	}
	web.WriteOK(c, result)
}

func toProductDTO(p model.Product) ProductDTO {
	return ProductDTO{
		ProductId: &p.ProductId, Name: p.Name, Price: p.Price, CostPrice: p.CostPrice,
		Description: p.Description, IsPlacard: p.IsPlacard, Placard: p.Placard, Status: p.Status,
		CoverImage: p.CoverImage, ShippingType: p.ShippingType, UniqueLink: p.UniqueLink,
		UnusedCount: p.UnusedCount, UsedCount: p.UsedCount, UsageInstructions: p.UsageInstructions,
		CategoryEnabled: p.CategoryEnabled, MaxPrice: p.MaxPrice, MinPrice: p.MinPrice,
		PriceRange: p.PriceRange, CategoryPrices: p.CategoryPrices, CategoryCount: p.CategoryCount,
		SkuCount:     p.SkuCount,
		ResellerSite: p.ResellerSite, CreateTime: p.CreateTime,
	}
}

// ClassifyAllList implements GET /api/product/classify/all-list.
func (h *Handler) ClassifyAllList(c *gin.Context) {
	tenant := web.TenantOrDefault(c, 2)
	var list []model.Classify
	if err := h.Svc.Store.DB.Where("status = 1 AND tenant_id = ?", tenant).
		Order("sort_order ASC").Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	all := model.Classify{ClassifyId: 0, Name: web.Ptr("全部商品"), Status: web.Ptr(1), SortOrder: web.Ptr(0), CreateTime: model.Now(), UpdateTime: model.Now()}
	web.WriteOK(c, append([]model.Classify{all}, list...))
}

// ArticleListPublic implements GET /api/content/article/list.
func (h *Handler) ArticleListPublic(c *gin.Context) {
	tenant := web.TenantOrDefault(c, 2)
	var categories []model.ArticleCategory
	if err := h.Svc.Store.DB.Where("tenant_id = ?", tenant).Order("sort_number ASC").Find(&categories).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	result := make([]CategoryArticleDTO, 0, len(categories))
	for i := range categories {
		var articles []model.Article
		_ = h.Svc.Store.DB.Where("category_id = ? AND status = 1 AND tenant_id = ?",
			categories[i].Id, tenant).Order("is_pinned DESC, create_time DESC").Find(&articles).Error
		dtos := make([]ArticleDTO, 0, len(articles))
		for j := range articles {
			dtos = append(dtos, ArticleDTO{
				Id: &articles[j].Id, Title: articles[j].Title, Summary: articles[j].Summary,
				Likes: articles[j].Likes, SeeNumber: articles[j].SeeNumber, Cover: articles[j].Cover,
				CreateTime: articles[j].CreateTime,
			})
		}
		result = append(result, CategoryArticleDTO{
			Id: &categories[i].Id, Name: categories[i].Name, Summary: categories[i].Summary,
			Cover: categories[i].Cover, Alias: categories[i].Alias,
			ArticleCount: web.Ptr(len(dtos)), ArticleDTOList: dtos,
		})
	}
	web.WriteOK(c, result)
}

// ArticleGetPublic implements GET /api/content/article/getById/{id}.
func (h *Handler) ArticleGetPublic(c *gin.Context) {
	id := c.Param("id")
	var article model.Article
	if err := h.Svc.Store.DB.Where("id = ?", id).Take(&article).Error; err != nil {
		web.WriteFail(c, "文章不存在")
		return
	}
	article.SeeNumber = web.Ptr(model.IntValue(article.SeeNumber) + 1)
	if err := h.Svc.Store.DB.Table("sys_article").Where("id = ?", id).
		Updates(map[string]any{"see_number": *article.SeeNumber, "update_time": time.Now().In(model.Location())}).Error; err != nil {
		web.WriteFail(c, "查询失败")
		return
	}
	web.WriteOK(c, article)
}

// StoreSettingCurrent implements GET /api/settings/store-setting/current.
func (h *Handler) StoreSettingCurrent(c *gin.Context) {
	setting, err := h.storeSetting()
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if setting == nil {
		web.WriteFail(c, "商店设置未加载")
		return
	}
	if reseller, _ := h.resolveReseller(c); reseller != nil && reseller.active() {
		if site, _ := h.resellerSiteConfig(reseller.Profile.Id); site != nil {
			applyResellerStoreSetting(setting, site)
		}
	}
	setting.RebateRatio = nil
	setting.MailUsername = nil
	setting.MailHost = nil
	setting.MailPassword = nil
	setting.MailPort = nil
	setting.DeepSeekApiKey = nil
	web.WriteOK(c, setting)
}

// applyResellerStoreSetting overlays white-label branding onto the public store
// setting so SEO files and the storefront use one source of truth.
func applyResellerStoreSetting(setting *model.StoreSetting, site *model.ResellerSiteConfig) {
	if setting == nil || site == nil {
		return
	}
	if value := model.StringValue(site.SiteName); value != "" {
		setting.WebsiteName = web.Ptr(value)
	}
	if value := model.StringValue(site.Logo); value != "" {
		setting.WebsiteIcon = web.Ptr(value)
	}
	if value := model.StringValue(site.Favicon); value != "" {
		setting.Favicon = web.Ptr(value)
	}
	if value := model.StringValue(site.SeoKeywords); value != "" {
		setting.Keywords = web.Ptr(value)
	}
	if value := model.StringValue(site.SeoDescription); value != "" {
		setting.Description = web.Ptr(value)
	}
	if value := model.StringValue(site.Introduction); value != "" {
		setting.Introduction = web.Ptr(value)
	}
	if value := model.StringValue(site.SupportConfig); value != "" {
		setting.CustomerServiceConfig = web.Ptr(value)
	}
	if value := model.StringValue(site.WorkTimeConfig); value != "" {
		setting.WorkTimeConfig = web.Ptr(value)
	}
	if value := model.StringValue(site.StoreServiceConfig); value != "" {
		setting.StoreServiceConfig = web.Ptr(value)
	}
	setting.UrgentMessage = web.Ptr(model.StringValue(site.UrgentMessage))
	if model.IntValue(site.AnnouncementEnabled) == 1 {
		setting.IsDialogMessage = web.Ptr(1)
		content := model.StringValue(site.AnnouncementContent)
		if title := model.StringValue(site.AnnouncementTitle); title != "" {
			content = title + "\n" + content
		}
		setting.DialogMessage = web.Ptr(content)
	} else {
		setting.IsDialogMessage = web.Ptr(0)
		setting.DialogMessage = web.Ptr("")
	}
	// Never leak the platform's Crisp workspace onto a white-label site.
	setting.EnableCrisp = web.Ptr(0)
}

// PayConfigEnabled implements GET /api/settings/pay-config/enabled.
func (h *Handler) PayConfigEnabled(c *gin.Context) {
	tenant := web.TenantOrDefault(c, 2)
	list := make([]model.PayConfig, 0)
	if err := h.Svc.Store.DB.Where("status = 1 AND tenant_id = ?", tenant).
		Order("sort_number ASC").Find(&list).Error; err != nil {
		web.RespondError(c, err)
		return
	}
	for i := range list {
		list[i].Config = nil
		list[i].Comment = nil
	}
	web.WriteOK(c, list)
}

// AgentPackageAvailable implements GET /api/marketing/agent-package/available.
func (h *Handler) AgentPackageAvailable(c *gin.Context) {
	result, err := h.Svc.EntityList(c, "sys_agent_package", parseBaseParam(c))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, result)
}

// AgentPackageGetPublic implements GET /api/marketing/agent-package/getById/{id}.
func (h *Handler) AgentPackageGetPublic(c *gin.Context) {
	value, err := h.Svc.EntityGet(c, "sys_agent_package", c.Param("id"))
	if err != nil {
		web.RespondError(c, err)
		return
	}
	web.WriteOK(c, value)
}

// VoucherExchange implements POST /api/marketing/voucher/exchange.
func (h *Handler) VoucherExchange(c *gin.Context) {
	memberID, err := web.RequireMemberID(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	var param struct {
		Code         *int    `json:"code"`
		ExchangeCode *string `json:"exchangeCode"`
	}
	if err := c.ShouldBindJSON(&param); err != nil || param.Code == nil || param.ExchangeCode == nil {
		web.WriteFail(c, "参数不正确")
		return
	}
	key := "voucher_" + web.VoucherCode + "_" + strconv.Itoa(memberID)
	stored, ok := h.Svc.Redis.GetCode(context.Background(), key)
	if !ok || stored != strconv.Itoa(*param.Code) {
		web.WriteFail(c, "验证码输入错误！")
		return
	}
	var voucher model.Voucher
	if err := h.Svc.Store.DB.Where("status = 1 AND content = ? AND tenant_id = ?", *param.ExchangeCode, web.TenantOrDefault(c, 2)).
		Take(&voucher).Error; err != nil {
		web.WriteFail(c, "卡券不存在、或已被使用")
		return
	}
	if voucher.VoucherType == nil || *voucher.VoucherType != 1 {
		web.WriteFail(c, "兑换失败！")
		return
	}
	var member model.Member
	if err := h.Svc.Store.DB.Where("id = ? AND deleted = 0", memberID).Take(&member).Error; err != nil {
		web.WriteFail(c, "兑换失败！")
		return
	}
	err = h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		balance := model.DecimalValue(member.Balance).Add(model.DecimalValue(voucher.Money))
		if err := tx.Table("sys_member").Where("id = ?", memberID).
			Updates(map[string]any{"balance": balance, "update_time": time.Now().In(model.Location())}).Error; err != nil {
			return err
		}
		if err := tx.Table("sys_voucher").Where("id = ?", voucher.Id).Update("status", 2).Error; err != nil {
			return err
		}
		record := &model.RechargeRecord{
			RechargeId: idgen.NextID(), MemberId: web.Ptr(memberID), Name: web.Ptr("卡密充值余额"),
			CreateTime: model.Now(), UpdateTime: model.Now(), SerialNumber: web.Ptr(fmt.Sprint(time.Now().UnixMilli())),
			PaymentType: web.Ptr("balance"), TotalAmount: voucher.Money, Status: web.Ptr(1),
			TenantId: member.TenantId,
		}
		return tx.Table("sys_recharge_record").Create(record).Error
	})
	if err != nil {
		web.WriteFail(c, "兑换失败！")
		return
	}
	h.Svc.Redis.Delete(context.Background(), key)
	web.WriteOK(c, "您已成功充值金额（"+voucher.Money.StringFixed(2)+"）")
}
