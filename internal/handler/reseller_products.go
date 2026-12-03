package handler

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

type resellerCategoryOption struct {
	CategoryId int              `json:"categoryId"`
	SkuId      int              `json:"skuId"`
	Name       *string          `json:"name"`
	SpecText   *string          `json:"specText,omitempty"`
	Price      *decimal.Decimal `json:"price"`
	CostPrice  *decimal.Decimal `json:"costPrice"`
	Status     *int             `json:"status"`
	SortOrder  *int             `json:"sortOrder"`
}

type resellerProductRow struct {
	ProductId        int                            `json:"productId"`
	Name             *string                        `json:"name"`
	CoverImage       *string                        `json:"coverImage"`
	Price            *decimal.Decimal               `json:"price"`
	CostPrice        *decimal.Decimal               `json:"costPrice"`
	CategoryEnabled  *int                           `json:"categoryEnabled"`
	CategoryCount    int                            `json:"categoryCount"`
	SkuCount         int                            `json:"skuCount"`
	Categories       []resellerCategoryOption       `json:"categories"`
	Skus             []resellerCategoryOption       `json:"skus"`
	ProductSetting   *model.ResellerProductSetting  `json:"productSetting"`
	CategorySettings []model.ResellerProductSetting `json:"categorySettings"`
	SkuSettings      []model.ResellerProductSetting `json:"skuSettings"`
	Configured       int                            `json:"configured"`
}

type resellerSettingInput struct {
	CategoryId        int              `json:"categoryId"`
	SkuId             int              `json:"skuId"`
	IsListed          *int             `json:"isListed"`
	PricingMode       *string          `json:"pricingMode"`
	MarkupPercent     *decimal.Decimal `json:"markupPercent"`
	FixedMarkupAmount *decimal.Decimal `json:"fixedMarkupAmount"`
	FixedPriceAmount  *decimal.Decimal `json:"fixedPriceAmount"`
}

func (input resellerSettingInput) targetSkuID() int {
	if input.SkuId > 0 {
		return input.SkuId
	}
	return input.CategoryId
}

type resellerProductSettingsSaveRequest struct {
	ProductId  int                    `json:"productId"`
	Product    *resellerSettingInput  `json:"product"`
	Categories []resellerSettingInput `json:"categories"`
	Skus       []resellerSettingInput `json:"skus"`
}

func (h *Handler) resellerProductRows(resellerID int, tenant int, param web.BaseParam,
	keyword string, classifyID int) ([]resellerProductRow, int64, error) {
	base := h.Svc.Store.DB.Table("sys_product").
		Where("status = 1 AND tenant_id = ?", tenant)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		base = base.Where("name LIKE ?", "%"+keyword+"%")
	}
	if classifyID > 0 {
		base = base.Where("classify_id = ?", classifyID)
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var products []model.Product
	q := base.Session(&gorm.Session{})
	q = web.ApplyOrder(q, web.OrdersFromParam(&param),
		web.OrderItem{Column: "sort_order", Desc: false},
		web.OrderItem{Column: "product_id", Desc: false})
	q = web.Paginate(q, &param)
	if err := q.Find(&products).Error; err != nil {
		return nil, 0, err
	}
	if len(products) == 0 {
		return []resellerProductRow{}, total, nil
	}
	productIDs := make([]int, 0, len(products))
	for i := range products {
		productIDs = append(productIDs, products[i].ProductId)
	}
	settingsByProduct, err := h.resellerSettingsForProducts(resellerID, productIDs)
	if err != nil {
		return nil, 0, err
	}
	var skus []model.ProductSku
	if err := h.Svc.Store.DB.Where("product_id IN ? AND deleted = 0 AND status = 1", productIDs).
		Order("sort_order ASC, sku_id ASC").Find(&skus).Error; err != nil {
		return nil, 0, err
	}
	skusByProduct := map[int][]model.ProductSku{}
	for _, sku := range skus {
		skusByProduct[sku.ProductId] = append(skusByProduct[sku.ProductId], sku)
	}
	rows := make([]resellerProductRow, 0, len(products))
	for i := range products {
		product := products[i]
		rowsSettings := settingsByProduct[product.ProductId]
		productSettings, _ := settingIndex(rowsSettings)
		skuSettings := make([]model.ResellerProductSetting, 0, len(rowsSettings))
		for _, setting := range rowsSettings {
			if setting.SkuId > 0 {
				skuSettings = append(skuSettings, setting)
			}
		}
		skuOptions := make([]resellerCategoryOption, 0, len(skusByProduct[product.ProductId]))
		for j := range skusByProduct[product.ProductId] {
			sku := skusByProduct[product.ProductId][j]
			specText := buildSkuSpecText(&sku)
			skuOptions = append(skuOptions, resellerCategoryOption{
				CategoryId: sku.SkuId,
				SkuId:      sku.SkuId,
				Name:       sku.Name,
				SpecText:   specText,
				Price:      sku.Price,
				CostPrice:  sku.CostPrice,
				Status:     sku.Status,
				SortOrder:  sku.SortOrder,
			})
		}
		configured := 0
		if productSettings[product.ProductId] != nil {
			configured++
		}
		configured += len(skuSettings)
		rows = append(rows, resellerProductRow{
			ProductId:        product.ProductId,
			Name:             product.Name,
			CoverImage:       product.CoverImage,
			Price:            product.Price,
			CostPrice:        product.CostPrice,
			CategoryEnabled:  web.Ptr(boolToInt(len(product.SpecGroups) > 0 || len(skuOptions) > 1)),
			CategoryCount:    len(skuOptions),
			SkuCount:         len(skuOptions),
			Categories:       skuOptions,
			Skus:             skuOptions,
			ProductSetting:   productSettings[product.ProductId],
			CategorySettings: skuSettings,
			SkuSettings:      skuSettings,
			Configured:       configured,
		})
	}
	return rows, total, nil
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func resellerSettingIsDefault(input resellerSettingInput) bool {
	listed := true
	if input.IsListed != nil {
		listed = *input.IsListed == 1
	}
	mode := strings.TrimSpace(model.StringValue(input.PricingMode))
	if mode == "" {
		mode = resellerPricingInherit
	}
	return listed && mode == resellerPricingInherit &&
		!model.DecimalValue(input.MarkupPercent).IsPositive() &&
		!model.DecimalValue(input.FixedMarkupAmount).IsPositive() &&
		!model.DecimalValue(input.FixedPriceAmount).IsPositive()
}

func validateResellerSettingValues(input resellerSettingInput) error {
	mode := strings.TrimSpace(model.StringValue(input.PricingMode))
	switch mode {
	case "", resellerPricingInherit, resellerPricingMarkup, resellerPricingFixedMarkup, resellerPricingFixedPrice:
	default:
		return web.NewBusiness("定价模式不正确")
	}
	if model.DecimalValue(input.MarkupPercent).IsNegative() ||
		model.DecimalValue(input.FixedMarkupAmount).IsNegative() ||
		model.DecimalValue(input.FixedPriceAmount).IsNegative() {
		return web.NewBusiness("分销定价不能为负数")
	}
	if mode == resellerPricingFixedPrice && !model.DecimalValue(input.FixedPriceAmount).IsPositive() {
		return web.NewBusiness("固定价格必须大于0")
	}
	if mode == resellerPricingMarkup && model.DecimalValue(input.MarkupPercent).GreaterThan(decimal.NewFromInt(1000)) {
		return web.NewBusiness("加价比例不能超过1000%")
	}
	return nil
}

func resellerSettingFromInput(resellerID, productID int, input resellerSettingInput) *model.ResellerProductSetting {
	now := model.Now()
	listed := 1
	if input.IsListed != nil && *input.IsListed == 0 {
		listed = 0
	}
	mode := strings.TrimSpace(model.StringValue(input.PricingMode))
	if mode == "" {
		mode = resellerPricingInherit
	}
	markup := model.DecimalValue(input.MarkupPercent).Round(2)
	fixedMarkup := model.DecimalValue(input.FixedMarkupAmount).Round(2)
	fixedPrice := model.DecimalValue(input.FixedPriceAmount).Round(2)
	return &model.ResellerProductSetting{
		ResellerId:        resellerID,
		ProductId:         productID,
		SkuId:             input.targetSkuID(),
		IsListed:          web.Ptr(listed),
		PricingMode:       web.Ptr(mode),
		MarkupPercent:     &markup,
		FixedMarkupAmount: &fixedMarkup,
		FixedPriceAmount:  &fixedPrice,
		SortOrder:         web.Ptr(0),
		TenantId:          web.Ptr(2),
		Deleted:           web.Ptr(0),
		CreateTime:        now,
		UpdateTime:        now,
	}
}

func (h *Handler) saveResellerProductSettings(profile *model.ResellerProfile, req resellerProductSettingsSaveRequest) error {
	if profile == nil || req.ProductId <= 0 {
		return web.NewBusiness("商品参数不正确")
	}
	tenant := 2
	if profile.TenantId != nil {
		tenant = *profile.TenantId
	}
	var product model.Product
	if err := h.Svc.Store.DB.Where("product_id = ? AND tenant_id = ?", req.ProductId, tenant).
		Take(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return web.NewBusiness("商品不存在")
		}
		return err
	}
	var skus []model.ProductSku
	if err := h.Svc.Store.DB.Where("product_id = ? AND deleted = 0 AND status = 1", product.ProductId).
		Find(&skus).Error; err != nil {
		return err
	}
	skuByID := map[int]model.ProductSku{}
	for _, sku := range skus {
		skuByID[sku.SkuId] = sku
	}
	validateInput := func(input resellerSettingInput, base, cost decimal.Decimal) error {
		if err := validateResellerSettingValues(input); err != nil {
			return err
		}
		if resellerSettingIsDefault(input) {
			return nil
		}
		mode := strings.TrimSpace(model.StringValue(input.PricingMode))
		if mode == "" || mode == resellerPricingInherit {
			return nil
		}
		if mode == resellerPricingFixedPrice {
			unit := model.DecimalValue(input.FixedPriceAmount).Round(2)
			return validateResellerUnit(profile, base, cost, unit)
		}
		if mode == resellerPricingMarkup {
			unit := resellerApplyMarkupPercent(base, model.DecimalValue(input.MarkupPercent).Round(2))
			return validateResellerUnit(profile, base, cost, unit)
		}
		unit := base.Add(model.DecimalValue(input.FixedMarkupAmount)).Round(2)
		return validateResellerUnit(profile, base, cost, unit)
	}
	if req.Product != nil {
		req.Product.SkuId = 0
		req.Product.CategoryId = 0
		if len(skus) > 0 {
			for _, sku := range skus {
				if err := validateInput(*req.Product, model.DecimalValue(sku.Price), model.DecimalValue(sku.CostPrice)); err != nil {
					return err
				}
			}
		} else if err := validateInput(*req.Product, model.DecimalValue(product.Price), model.DecimalValue(product.CostPrice)); err != nil {
			return err
		}
	}
	skuInputs := make([]resellerSettingInput, 0, len(req.Skus)+len(req.Categories))
	skuInputs = append(skuInputs, req.Skus...)
	skuInputs = append(skuInputs, req.Categories...)
	seenSkuInput := map[int]struct{}{}
	for i := range skuInputs {
		input := &skuInputs[i]
		skuID := input.targetSkuID()
		sku, ok := skuByID[skuID]
		if skuID <= 0 || !ok {
			return web.NewBusiness("商品规格不存在")
		}
		if _, dup := seenSkuInput[skuID]; dup {
			return web.NewBusiness("商品规格配置重复")
		}
		seenSkuInput[skuID] = struct{}{}
		if err := validateInput(*input, model.DecimalValue(sku.Price), model.DecimalValue(sku.CostPrice)); err != nil {
			return err
		}
	}
	return h.Svc.Store.Transaction(func(tx *gorm.DB) error {
		save := func(input resellerSettingInput) error {
			skuID := input.targetSkuID()
			if resellerSettingIsDefault(input) {
				return tx.Table("sys_reseller_product_setting").
					Where("reseller_id = ? AND product_id = ? AND sku_id = ? AND deleted = 0",
						profile.Id, req.ProductId, skuID).
					Updates(map[string]any{"deleted": 1, "update_time": model.Now()}).Error
			}
			setting := resellerSettingFromInput(profile.Id, req.ProductId, input)
			setting.TenantId = web.Ptr(tenant)
			return tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{
					{Name: "reseller_id"}, {Name: "product_id"}, {Name: "sku_id"},
				},
				DoUpdates: clause.AssignmentColumns([]string{
					"is_listed", "pricing_mode", "markup_percent",
					"fixed_markup_amount", "fixed_price_amount", "sort_order",
					"deleted", "update_time",
				}),
			}).Table("sys_reseller_product_setting").Create(setting).Error
		}
		if req.Product != nil {
			if err := save(*req.Product); err != nil {
				return err
			}
		}
		for _, input := range skuInputs {
			if err := save(input); err != nil {
				return err
			}
		}
		return nil
	})
}

// ResellerProductSettingsDelete implements DELETE /api/reseller/product-settings/:id.
func (h *Handler) ResellerProductSettingsDelete(c *gin.Context) {
	profile, err := h.requireActiveReseller(c)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	id, convErr := strconvAtoi(c.Param("id"))
	if convErr != nil || id <= 0 {
		web.WriteFail(c, "参数不正确")
		return
	}
	result := h.Svc.Store.DB.Table("sys_reseller_product_setting").
		Where("id = ? AND reseller_id = ? AND deleted = 0", id, profile.Id).
		Updates(map[string]any{"deleted": 1, "update_time": model.Now()})
	if result.Error != nil {
		web.RespondError(c, result.Error)
		return
	}
	web.WriteOKMessage(c, "删除成功", nil)
}

func strconvAtoi(raw string) (int, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, fmt.Errorf("empty")
	}
	return strconv.Atoi(value)
}
