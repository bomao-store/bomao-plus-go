package model

// SiteConnection mirrors sys_site_connection. It represents an upstream site
// this platform can purchase from.
type SiteConnection struct {
	Id                 int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name               string     `gorm:"column:name" json:"name"`
	BaseUrl            string     `gorm:"column:base_url" json:"baseUrl"`
	ApiKey             string     `gorm:"column:api_key" json:"apiKey"`
	ApiSecret          string     `gorm:"column:api_secret" json:"-"`
	Protocol           string     `gorm:"column:protocol" json:"protocol"`
	CallbackUrl        *string    `gorm:"column:callback_url" json:"callbackUrl"`
	Status             string     `gorm:"column:status" json:"status"`
	LastPingAt         *Timestamp `gorm:"column:last_ping_at" json:"lastPingAt"`
	LastPingOk         *int       `gorm:"column:last_ping_ok" json:"lastPingOk"`
	RetryMax           *int       `gorm:"column:retry_max" json:"retryMax"`
	RetryIntervals     *string    `gorm:"column:retry_intervals" json:"retryIntervals"`
	ExchangeRate       *Decimal   `gorm:"column:exchange_rate" json:"exchangeRate"`
	PriceMarkupPercent *Decimal   `gorm:"column:price_markup_percent" json:"priceMarkupPercent"`
	PriceRoundingMode  *string    `gorm:"column:price_rounding_mode" json:"priceRoundingMode"`
	CategoryMarkups    *string    `gorm:"column:category_markups" json:"categoryMarkups"`
	AutoSyncPrice      *int       `gorm:"column:auto_sync_price" json:"autoSyncPrice"`
	ProductCount       *int       `gorm:"->" json:"productCount,omitempty"`
	TenantId           *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime         *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime         *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted            *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (SiteConnection) TableName() string { return "sys_site_connection" }

// ProductMapping mirrors sys_product_mapping.
type ProductMapping struct {
	Id                      int          `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ConnectionId            int          `gorm:"column:connection_id" json:"connectionId"`
	LocalProductId          int          `gorm:"column:local_product_id" json:"localProductId"`
	UpstreamProductId       int          `gorm:"column:upstream_product_id" json:"upstreamProductId"`
	UpstreamCategoryId      int          `gorm:"column:upstream_category_id" json:"upstreamCategoryId"`
	UpstreamFulfillmentType *string      `gorm:"column:upstream_fulfillment_type" json:"upstreamFulfillmentType"`
	UpstreamStatus          *string      `gorm:"column:upstream_status" json:"upstreamStatus"`
	IsActive                *int         `gorm:"column:is_active" json:"isActive"`
	LastSyncedAt            *Timestamp   `gorm:"column:last_synced_at" json:"lastSyncedAt"`
	LocalProductName        *string      `gorm:"->" json:"localProductName,omitempty"`
	LocalProductPrice       *Decimal     `gorm:"->" json:"localProductPrice,omitempty"`
	LocalProductStatus      *int         `gorm:"->" json:"localProductStatus,omitempty"`
	LocalClassifyId         *int         `gorm:"->" json:"localClassifyId,omitempty"`
	LocalClassifyName       *string      `gorm:"->" json:"localClassifyName,omitempty"`
	ConnectionName          *string      `gorm:"->" json:"connectionName,omitempty"`
	CategoryCount           *int         `gorm:"->" json:"categoryCount,omitempty"`
	SkuCount                *int         `gorm:"->" json:"skuCount,omitempty"`
	SkuMappings             []SkuMapping `gorm:"-" json:"skuMappings,omitempty"`
	TenantId                *int         `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime              *Timestamp   `gorm:"column:create_time" json:"createTime"`
	UpdateTime              *Timestamp   `gorm:"column:update_time" json:"updateTime"`
	Deleted                 *int         `gorm:"column:deleted;default:0" json:"-"`
}

func (ProductMapping) TableName() string { return "sys_product_mapping" }

// SkuMapping maps one upstream SKU to one local category (bomaos variants are
// stored in sys_category). LocalCategoryId is 0 for a future single-SKU model.
type SkuMapping struct {
	Id                int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ProductMappingId  int        `gorm:"column:product_mapping_id" json:"productMappingId"`
	LocalCategoryId   int        `gorm:"column:local_category_id" json:"localCategoryId"`
	LocalSkuId        int        `gorm:"column:local_sku_id" json:"localSkuId"`
	UpstreamSkuId     int        `gorm:"column:upstream_sku_id" json:"upstreamSkuId"`
	UpstreamPrice     *Decimal   `gorm:"column:upstream_price" json:"upstreamPrice"`
	UpstreamStock     *int       `gorm:"column:upstream_stock" json:"upstreamStock"`
	UpstreamIsActive  *int       `gorm:"column:upstream_is_active" json:"upstreamIsActive"`
	StockSyncedAt     *Timestamp `gorm:"column:stock_synced_at" json:"stockSyncedAt"`
	LocalCategoryName *string    `gorm:"->" json:"localCategoryName,omitempty"`
	LocalSkuName      *string    `gorm:"->" json:"localSkuName,omitempty"`
	LocalSpecText     *string    `gorm:"->" json:"localSpecText,omitempty"`
	LocalPrice        *Decimal   `gorm:"->" json:"localPrice,omitempty"`
	TenantId          *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime        *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime        *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted           *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (SkuMapping) TableName() string { return "sys_sku_mapping" }

// ProcurementOrder mirrors sys_procurement_order. LocalOrderId is the bomaos
// order number (sys_orders.order_id).
type ProcurementOrder struct {
	Id                       int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ConnectionId             int        `gorm:"column:connection_id" json:"connectionId"`
	LocalOrderId             string     `gorm:"column:local_order_id" json:"localOrderId"`
	LocalOrderNo             string     `gorm:"column:local_order_no" json:"localOrderNo"`
	UpstreamOrderId          *int64     `gorm:"column:upstream_order_id" json:"upstreamOrderId"`
	UpstreamOrderNo          *string    `gorm:"column:upstream_order_no" json:"upstreamOrderNo"`
	Status                   string     `gorm:"column:status" json:"status"`
	UpstreamAmount           *Decimal   `gorm:"column:upstream_amount" json:"upstreamAmount"`
	UpstreamCurrency         *string    `gorm:"column:upstream_currency" json:"upstreamCurrency"`
	LocalSellAmount          *Decimal   `gorm:"column:local_sell_amount" json:"localSellAmount"`
	Currency                 *string    `gorm:"column:currency" json:"currency"`
	ErrorMessage             *string    `gorm:"column:error_message" json:"errorMessage"`
	RetryCount               *int       `gorm:"column:retry_count" json:"retryCount"`
	NextRetryAt              *Timestamp `gorm:"column:next_retry_at" json:"nextRetryAt"`
	UpstreamPayload          *string    `gorm:"column:upstream_payload" json:"upstreamPayload"`
	UpstreamPayloadLineCount *int       `gorm:"-" json:"upstreamPayloadLineCount,omitempty"`
	TraceId                  *string    `gorm:"column:trace_id" json:"traceId"`
	ConnectionName           *string    `gorm:"->" json:"connectionName,omitempty"`
	LocalOrderStatus         *int       `gorm:"->" json:"localOrderStatus,omitempty"`
	BuyerEmail               *string    `gorm:"->" json:"buyerEmail,omitempty"`
	BuyerNickName            *string    `gorm:"->" json:"buyerNickName,omitempty"`
	ProductName              *string    `gorm:"->" json:"productName,omitempty"`
	CategoryName             *string    `gorm:"->" json:"categoryName,omitempty"`
	LocalTotalAmount         *Decimal   `gorm:"->" json:"localTotalAmount,omitempty"`
	TenantId                 *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime               *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime               *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted                  *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ProcurementOrder) TableName() string { return "sys_procurement_order" }

// ReconciliationJob mirrors sys_reconciliation_job.
type ReconciliationJob struct {
	Id              int                  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ConnectionId    int                  `gorm:"column:connection_id" json:"connectionId"`
	Type            string               `gorm:"column:type" json:"type"`
	Status          string               `gorm:"column:status" json:"status"`
	TimeRangeStart  *Timestamp           `gorm:"column:time_range_start" json:"timeRangeStart"`
	TimeRangeEnd    *Timestamp           `gorm:"column:time_range_end" json:"timeRangeEnd"`
	TotalCount      *int                 `gorm:"column:total_count" json:"totalCount"`
	MatchedCount    *int                 `gorm:"column:matched_count" json:"matchedCount"`
	MismatchedCount *int                 `gorm:"column:mismatched_count" json:"mismatchedCount"`
	ResultJson      *string              `gorm:"column:result_json" json:"resultJson"`
	StartedAt       *Timestamp           `gorm:"column:started_at" json:"startedAt"`
	FinishedAt      *Timestamp           `gorm:"column:finished_at" json:"finishedAt"`
	ConnectionName  *string              `gorm:"->" json:"connectionName,omitempty"`
	Items           []ReconciliationItem `gorm:"-" json:"items,omitempty"`
	TenantId        *int                 `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime      *Timestamp           `gorm:"column:create_time" json:"createTime"`
	UpdateTime      *Timestamp           `gorm:"column:update_time" json:"updateTime"`
	Deleted         *int                 `gorm:"column:deleted;default:0" json:"-"`
}

func (ReconciliationJob) TableName() string { return "sys_reconciliation_job" }

// ReconciliationItem mirrors sys_reconciliation_item.
type ReconciliationItem struct {
	Id                 int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	JobId              int        `gorm:"column:job_id" json:"jobId"`
	ProcurementOrderId int        `gorm:"column:procurement_order_id" json:"procurementOrderId"`
	LocalOrderNo       string     `gorm:"column:local_order_no" json:"localOrderNo"`
	UpstreamOrderNo    string     `gorm:"column:upstream_order_no" json:"upstreamOrderNo"`
	LocalStatus        string     `gorm:"column:local_status" json:"localStatus"`
	UpstreamStatus     string     `gorm:"column:upstream_status" json:"upstreamStatus"`
	LocalAmount        *Decimal   `gorm:"column:local_amount" json:"localAmount"`
	UpstreamAmount     *Decimal   `gorm:"column:upstream_amount" json:"upstreamAmount"`
	MismatchType       *string    `gorm:"column:mismatch_type" json:"mismatchType"`
	Resolved           *int       `gorm:"column:resolved" json:"resolved"`
	ResolvedBy         *int       `gorm:"column:resolved_by" json:"resolvedBy"`
	ResolvedAt         *Timestamp `gorm:"column:resolved_at" json:"resolvedAt"`
	Remark             *string    `gorm:"column:remark" json:"remark"`
	TenantId           *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime         *Timestamp `gorm:"column:create_time" json:"createTime"`
	Deleted            *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ReconciliationItem) TableName() string { return "sys_reconciliation_item" }

// ApiCredential mirrors sys_api_credential.
type ApiCredential struct {
	Id             int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	MemberId       int        `gorm:"column:member_id" json:"memberId"`
	ApiKey         string     `gorm:"column:api_key" json:"apiKey"`
	ApiSecret      string     `gorm:"column:api_secret" json:"-"`
	Status         string     `gorm:"column:status" json:"status"`
	RejectReason   *string    `gorm:"column:reject_reason" json:"rejectReason"`
	ApprovedAt     *Timestamp `gorm:"column:approved_at" json:"approvedAt"`
	IsActive       *int       `gorm:"column:is_active" json:"isActive"`
	LastUsedAt     *Timestamp `gorm:"column:last_used_at" json:"lastUsedAt"`
	MemberEmail    *string    `gorm:"->" json:"memberEmail,omitempty"`
	MemberNickName *string    `gorm:"->" json:"memberNickName,omitempty"`
	TenantId       *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime     *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime     *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted        *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ApiCredential) TableName() string { return "sys_api_credential" }

// DownstreamOrderRef links an API order to the caller's downstream order
// number and optional callback URL.
type DownstreamOrderRef struct {
	Id                int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CredentialId      int        `gorm:"column:credential_id" json:"credentialId"`
	OrderId           string     `gorm:"column:order_id" json:"orderId"`
	DownstreamOrderNo string     `gorm:"column:downstream_order_no" json:"downstreamOrderNo"`
	CallbackUrl       *string    `gorm:"column:callback_url" json:"callbackUrl"`
	TraceId           *string    `gorm:"column:trace_id" json:"traceId"`
	CallbackStatus    string     `gorm:"column:callback_status" json:"callbackStatus"`
	CallbackAttempts  *int       `gorm:"column:callback_attempts" json:"callbackAttempts"`
	NextRetryAt       *Timestamp `gorm:"column:next_retry_at" json:"nextRetryAt"`
	LastError         *string    `gorm:"column:last_error" json:"lastError"`
	OrderStatus       *int       `gorm:"->" json:"orderStatus,omitempty"`
	TenantId          *int       `gorm:"column:tenant_id" json:"tenantId"`
	CreateTime        *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime        *Timestamp `gorm:"column:update_time" json:"updateTime"`
	Deleted           *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (DownstreamOrderRef) TableName() string { return "sys_downstream_order_ref" }
