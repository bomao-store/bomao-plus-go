package integration

import "time"

// LocalizedText is the multi-language JSON object used by upstream titles and
// descriptions.
type LocalizedText map[string]any

type PingResult struct {
	OK              bool                   `json:"ok"`
	SiteName        string                 `json:"site_name"`
	ProtocolVersion string                 `json:"protocol_version"`
	UserID          int64                  `json:"user_id"`
	Balance         string                 `json:"balance"`
	Currency        string                 `json:"currency"`
	MemberLevel     map[string]interface{} `json:"member_level,omitempty"`
	Message         string                 `json:"message,omitempty"`
}

type UpstreamCategory struct {
	ID        int           `json:"id"`
	ParentID  int           `json:"parent_id"`
	Slug      string        `json:"slug"`
	Name      LocalizedText `json:"name"`
	Icon      string        `json:"icon"`
	SortOrder int           `json:"sort_order"`
}

type CategoryListResult struct {
	Supported  bool               `json:"supported"`
	Categories []UpstreamCategory `json:"categories"`
}

type UpstreamSKU struct {
	ID            int           `json:"id"`
	SKUCode       string        `json:"sku_code"`
	SpecValues    LocalizedText `json:"spec_values"`
	PriceAmount   string        `json:"price_amount"`
	OriginalPrice string        `json:"original_price,omitempty"`
	MemberPrice   string        `json:"member_price,omitempty"`
	StockStatus   string        `json:"stock_status"`
	StockQuantity int           `json:"stock_quantity"`
	IsActive      bool          `json:"is_active"`
}

type UpstreamProduct struct {
	ID               int             `json:"id"`
	Slug             string          `json:"slug"`
	SeoMeta          LocalizedText   `json:"seo_meta"`
	Title            LocalizedText   `json:"title"`
	Description      LocalizedText   `json:"description"`
	Content          LocalizedText   `json:"content"`
	Images           []string        `json:"images"`
	Tags             []string        `json:"tags"`
	PriceAmount      string          `json:"price_amount"`
	OriginalPrice    string          `json:"original_price,omitempty"`
	MemberPrice      string          `json:"member_price,omitempty"`
	WholesalePrices  []WholesaleTier `json:"wholesale_prices,omitempty"`
	Currency         string          `json:"currency"`
	FulfillmentType  string          `json:"fulfillment_type"`
	ManualFormSchema LocalizedText   `json:"manual_form_schema"`
	IsActive         bool            `json:"is_active"`
	CategoryID       int             `json:"category_id"`
	SKUs             []UpstreamSKU   `json:"skus"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type WholesaleTier struct {
	MinQuantity int    `json:"min_quantity"`
	PriceAmount string `json:"price_amount"`
	SKUID       int    `json:"sku_id,omitempty"`
}

type ProductListResult struct {
	OK               bool              `json:"ok"`
	Total            int               `json:"total"`
	Items            []UpstreamProduct `json:"items"`
	Page             int               `json:"page"`
	PageSize         int               `json:"page_size"`
	IncludesInactive bool              `json:"includes_inactive"`
}

type CreateOrderReq struct {
	SKUID             int            `json:"sku_id"`
	Quantity          int            `json:"quantity"`
	ManualFormData    map[string]any `json:"manual_form_data,omitempty"`
	DownstreamOrderNo string         `json:"downstream_order_no"`
	TraceID           string         `json:"trace_id"`
	CallbackURL       string         `json:"callback_url"`
}

type CreateOrderResp struct {
	OK           bool   `json:"ok"`
	OrderID      int64  `json:"order_id,omitempty"`
	OrderNo      string `json:"order_no,omitempty"`
	Status       string `json:"status,omitempty"`
	Amount       string `json:"amount,omitempty"`
	Currency     string `json:"currency,omitempty"`
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}

type UpstreamFulfillment struct {
	Type         string        `json:"type"`
	Status       string        `json:"status"`
	Payload      string        `json:"payload"`
	DeliveryData LocalizedText `json:"delivery_data"`
	DeliveredAt  *time.Time    `json:"delivered_at,omitempty"`
}

type UpstreamOrderDetail struct {
	OK             bool                 `json:"ok"`
	OrderID        int64                `json:"order_id"`
	OrderNo        string               `json:"order_no"`
	Status         string               `json:"status"`
	Amount         string               `json:"amount"`
	RefundedAmount string               `json:"refunded_amount,omitempty"`
	Currency       string               `json:"currency"`
	Fulfillment    *UpstreamFulfillment `json:"fulfillment,omitempty"`
	RefundRecords  []map[string]any     `json:"refund_records,omitempty"`
}

type CallbackFulfillment struct {
	Type         string        `json:"type"`
	Status       string        `json:"status"`
	Payload      string        `json:"payload"`
	DeliveryData LocalizedText `json:"delivery_data"`
	DeliveredAt  *time.Time    `json:"delivered_at,omitempty"`
}

type CallbackPayload struct {
	Event             string               `json:"event"`
	OrderID           int64                `json:"order_id"`
	OrderNo           string               `json:"order_no"`
	DownstreamOrderNo string               `json:"downstream_order_no"`
	Status            string               `json:"status"`
	Fulfillment       *CallbackFulfillment `json:"fulfillment,omitempty"`
	Timestamp         int64                `json:"timestamp"`
}

// Upstream product list response wrapper used by the adapter.
type productListEnvelope struct {
	ProductListResult
}
