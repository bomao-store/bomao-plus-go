package model

// ResellerProfile mirrors sys_reseller_profile. A row is created when a member
// applies to become a reseller and is reviewed by an administrator.
type ResellerProfile struct {
	Id                   int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	MemberId             int        `gorm:"column:member_id" json:"memberId"`
	MemberEmail          *string    `gorm:"->" json:"memberEmail,omitempty"`
	MemberNickName       *string    `gorm:"->" json:"memberNickName,omitempty"`
	Status               *string    `gorm:"column:status" json:"status"`
	ApplyReason          *string    `gorm:"column:apply_reason" json:"applyReason"`
	RejectReason         *string    `gorm:"column:reject_reason" json:"rejectReason"`
	DefaultMarkupPercent *Decimal   `gorm:"column:default_markup_percent;default:0" json:"defaultMarkupPercent"`
	MaxMarkupPercent     *Decimal   `gorm:"column:max_markup_percent;default:0" json:"maxMarkupPercent"`
	SettlementStatus     *string    `gorm:"column:settlement_status" json:"settlementStatus"`
	ReviewedBy           *int       `gorm:"column:reviewed_by" json:"reviewedBy"`
	ReviewedAt           *Timestamp `gorm:"column:reviewed_at" json:"reviewedAt"`
	DomainCount          *int       `gorm:"->" json:"domainCount,omitempty"`
	SiteConfigured       *int       `gorm:"->" json:"siteConfigured,omitempty"`
	OrderCount           *int       `gorm:"->" json:"orderCount,omitempty"`
	IndexNowEnabled      *int       `gorm:"column:indexnow_enabled;default:1" json:"indexnowEnabled"`
	TenantId             *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime           *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime           *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted              *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ResellerProfile) TableName() string { return "sys_reseller_profile" }

// ResellerDomain mirrors sys_reseller_domain.
type ResellerDomain struct {
	Id                 int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ResellerId         int        `gorm:"column:reseller_id" json:"resellerId"`
	Domain             string     `gorm:"column:domain" json:"domain"`
	Type               *string    `gorm:"column:type" json:"type"`
	VerificationToken  *string    `gorm:"column:verification_token" json:"verificationToken"`
	VerificationStatus *string    `gorm:"column:verification_status" json:"verificationStatus"`
	Status             *string    `gorm:"column:status" json:"status"`
	IsPrimary          *int       `gorm:"column:is_primary" json:"isPrimary"`
	VerifiedAt         *Timestamp `gorm:"column:verified_at" json:"verifiedAt"`
	MemberEmail        *string    `gorm:"->" json:"memberEmail,omitempty"`
	MemberNickName     *string    `gorm:"->" json:"memberNickName,omitempty"`
	ProfileStatus      *string    `gorm:"->" json:"profileStatus,omitempty"`
	TenantId           *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime         *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime         *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted            *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ResellerDomain) TableName() string { return "sys_reseller_domain" }

// ResellerSiteConfig mirrors sys_reseller_site_config. JSON-valued fields keep
// the raw JSON text so the admin and storefront can evolve them independently.
type ResellerSiteConfig struct {
	Id                  int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ResellerId          int        `gorm:"column:reseller_id" json:"resellerId"`
	SiteName            *string    `gorm:"column:site_name" json:"siteName"`
	Logo                *string    `gorm:"column:logo" json:"logo"`
	Favicon             *string    `gorm:"column:favicon" json:"favicon"`
	AnnouncementEnabled *int       `gorm:"column:announcement_enabled;default:0" json:"announcementEnabled"`
	AnnouncementTitle   *string    `gorm:"column:announcement_title" json:"announcementTitle"`
	AnnouncementContent *string    `gorm:"column:announcement_content" json:"announcementContent"`
	UrgentMessage       *string    `gorm:"column:urgent_message" json:"urgentMessage"`
	SeoKeywords         *string    `gorm:"column:seo_keywords" json:"seoKeywords"`
	SeoDescription      *string    `gorm:"column:seo_description" json:"seoDescription"`
	Introduction        *string    `gorm:"column:introduction" json:"introduction"`
	SupportConfig       *string    `gorm:"column:support_config" json:"supportConfig"`
	WorkTimeConfig      *string    `gorm:"column:work_time_config" json:"workTimeConfig"`
	FooterLinks         *string    `gorm:"column:footer_links" json:"footerLinks"`
	NavConfig           *string    `gorm:"column:nav_config" json:"navConfig"`
	ThemeColor          *string    `gorm:"column:theme_color" json:"themeColor"`
	StoreServiceConfig  *string    `gorm:"column:store_service_config" json:"storeServiceConfig"`
	MemberEmail         *string    `gorm:"->" json:"memberEmail,omitempty"`
	MemberNickName      *string    `gorm:"->" json:"memberNickName,omitempty"`
	ProfileStatus       *string    `gorm:"->" json:"profileStatus,omitempty"`
	TenantId            *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime          *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime          *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted             *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ResellerSiteConfig) TableName() string { return "sys_reseller_site_config" }

// ResellerProductSetting mirrors sys_reseller_product_setting. CategoryId 0 is
// the product-level setting; a non-zero value overrides one category (the
// bomaos equivalent of a SKU).
type ResellerProductSetting struct {
	Id                int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ResellerId        int        `gorm:"column:reseller_id" json:"resellerId"`
	ProductId         int        `gorm:"column:product_id" json:"productId"`
	CategoryId        int        `gorm:"column:category_id" json:"categoryId,omitempty"`
	SkuId             int        `gorm:"column:sku_id" json:"skuId"`
	IsListed          *int       `gorm:"column:is_listed" json:"isListed"`
	PricingMode       *string    `gorm:"column:pricing_mode" json:"pricingMode"`
	MarkupPercent     *Decimal   `gorm:"column:markup_percent" json:"markupPercent"`
	FixedMarkupAmount *Decimal   `gorm:"column:fixed_markup_amount" json:"fixedMarkupAmount"`
	FixedPriceAmount  *Decimal   `gorm:"column:fixed_price_amount" json:"fixedPriceAmount"`
	SortOrder         *int       `gorm:"column:sort_order" json:"sortOrder"`
	ProductName       *string    `gorm:"->" json:"productName,omitempty"`
	CategoryName      *string    `gorm:"->" json:"categoryName,omitempty"`
	SkuName           *string    `gorm:"->" json:"skuName,omitempty"`
	SpecText          *string    `gorm:"->" json:"specText,omitempty"`
	MemberEmail       *string    `gorm:"->" json:"memberEmail,omitempty"`
	MemberNickName    *string    `gorm:"->" json:"memberNickName,omitempty"`
	TenantId          *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime        *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime        *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted           *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ResellerProductSetting) TableName() string { return "sys_reseller_product_setting" }

// ResellerOrderSnapshot mirrors sys_reseller_order_snapshot. bomaos orders are
// single-product orders, so the pricing detail is stored inline.
type ResellerOrderSnapshot struct {
	Id                 int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	OrderId            string     `gorm:"column:order_id" json:"orderId"`
	ResellerId         int        `gorm:"column:reseller_id" json:"resellerId"`
	Domain             string     `gorm:"column:domain" json:"domain"`
	MemberId           int        `gorm:"column:member_id" json:"memberId"`
	BuyerMemberId      int        `gorm:"column:buyer_member_id" json:"buyerMemberId"`
	ProductId          int        `gorm:"column:product_id" json:"productId"`
	CategoryId         int        `gorm:"column:category_id" json:"categoryId,omitempty"`
	SkuId              int        `gorm:"column:sku_id" json:"skuId"`
	SpecSnapshot       *string    `gorm:"column:spec_snapshot" json:"specSnapshot,omitempty"`
	Quantity           int        `gorm:"column:quantity" json:"quantity"`
	BaseUnitAmount     *Decimal   `gorm:"column:base_unit_amount" json:"baseUnitAmount"`
	ResellerUnitAmount *Decimal   `gorm:"column:reseller_unit_amount" json:"resellerUnitAmount"`
	BaseAmount         *Decimal   `gorm:"column:base_amount" json:"baseAmount"`
	ResellerAmount     *Decimal   `gorm:"column:reseller_amount" json:"resellerAmount"`
	ProfitAmount       *Decimal   `gorm:"column:profit_amount" json:"profitAmount"`
	ProfitEligible     *int       `gorm:"column:profit_eligible" json:"profitEligible"`
	ProfitBlockReason  *string    `gorm:"column:profit_block_reason" json:"profitBlockReason"`
	PricingMode        *string    `gorm:"column:pricing_mode" json:"pricingMode"`
	RuleSource         *string    `gorm:"column:rule_source" json:"ruleSource"`
	SettingId          *int       `gorm:"column:setting_id" json:"settingId"`
	PricingSnapshot    *string    `gorm:"column:pricing_snapshot" json:"pricingSnapshot"`
	RiskSnapshot       *string    `gorm:"column:risk_snapshot" json:"riskSnapshot"`
	RefundDeducted     *Decimal   `gorm:"column:refund_deducted;default:0" json:"refundDeducted"`
	ProductName        *string    `gorm:"->" json:"productName,omitempty"`
	CategoryName       *string    `gorm:"->" json:"categoryName,omitempty"`
	SkuName            *string    `gorm:"->" json:"skuName,omitempty"`
	SpecText           *string    `gorm:"->" json:"specText,omitempty"`
	BuyerEmail         *string    `gorm:"->" json:"buyerEmail,omitempty"`
	BuyerNickName      *string    `gorm:"->" json:"buyerNickName,omitempty"`
	ResellerEmail      *string    `gorm:"->" json:"resellerEmail,omitempty"`
	OrderStatus        *int       `gorm:"->" json:"orderStatus,omitempty"`
	PaymentTime        *Timestamp `gorm:"->" json:"paymentTime,omitempty"`
	OrderCreateTime    *Timestamp `gorm:"->" json:"orderCreateTime,omitempty"`
	TenantId           *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime         *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime         *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted            *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ResellerOrderSnapshot) TableName() string { return "sys_reseller_order_snapshot" }

// ResellerLedgerEntry mirrors sys_reseller_ledger_entry.
type ResellerLedgerEntry struct {
	Id                int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ResellerId        int        `gorm:"column:reseller_id" json:"resellerId"`
	OrderId           *string    `gorm:"column:order_id" json:"orderId"`
	Type              *string    `gorm:"column:type" json:"type"`
	Amount            *Decimal   `gorm:"column:amount" json:"amount"`
	Status            *string    `gorm:"column:status" json:"status"`
	IdempotencyKey    *string    `gorm:"column:idempotency_key" json:"idempotencyKey"`
	AvailableAt       *Timestamp `gorm:"column:available_at" json:"availableAt"`
	WithdrawRequestId *int       `gorm:"column:withdraw_request_id" json:"withdrawRequestId"`
	Remark            *string    `gorm:"column:remark" json:"remark"`
	Metadata          *string    `gorm:"column:metadata" json:"metadata"`
	MemberEmail       *string    `gorm:"->" json:"memberEmail,omitempty"`
	MemberNickName    *string    `gorm:"->" json:"memberNickName,omitempty"`
	Domain            *string    `gorm:"->" json:"domain,omitempty"`
	TenantId          *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime        *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime        *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted           *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ResellerLedgerEntry) TableName() string { return "sys_reseller_ledger_entry" }

// ResellerBalanceAccount mirrors sys_reseller_balance_account.
type ResellerBalanceAccount struct {
	Id                int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ResellerId        int        `gorm:"column:reseller_id" json:"resellerId"`
	Status            *string    `gorm:"column:status" json:"status"`
	AvailableAmount   *Decimal   `gorm:"column:available_amount" json:"availableAmount"`
	LockedAmount      *Decimal   `gorm:"column:locked_amount" json:"lockedAmount"`
	NegativeAmount    *Decimal   `gorm:"column:negative_amount" json:"negativeAmount"`
	LastLedgerEntryId *int       `gorm:"column:last_ledger_entry_id" json:"lastLedgerEntryId"`
	RiskNote          *string    `gorm:"column:risk_note" json:"riskNote"`
	MemberEmail       *string    `gorm:"->" json:"memberEmail,omitempty"`
	MemberNickName    *string    `gorm:"->" json:"memberNickName,omitempty"`
	TenantId          *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime        *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime        *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted           *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ResellerBalanceAccount) TableName() string { return "sys_reseller_balance_account" }

// ResellerWithdrawRequest mirrors sys_reseller_withdraw_request.
type ResellerWithdrawRequest struct {
	Id             int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ResellerId     int        `gorm:"column:reseller_id" json:"resellerId"`
	Amount         *Decimal   `gorm:"column:amount" json:"amount"`
	Channel        *string    `gorm:"column:channel" json:"channel"`
	Account        *string    `gorm:"column:account" json:"account"`
	Status         *string    `gorm:"column:status" json:"status"`
	RejectReason   *string    `gorm:"column:reject_reason" json:"rejectReason"`
	ProcessedBy    *int       `gorm:"column:processed_by" json:"processedBy"`
	ProcessedAt    *Timestamp `gorm:"column:processed_at" json:"processedAt"`
	MemberEmail    *string    `gorm:"->" json:"memberEmail,omitempty"`
	MemberNickName *string    `gorm:"->" json:"memberNickName,omitempty"`
	TenantId       *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime     *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime     *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted        *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ResellerWithdrawRequest) TableName() string { return "sys_reseller_withdraw_request" }
