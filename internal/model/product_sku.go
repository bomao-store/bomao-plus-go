package model

// ProductSpecGroup is one spec dimension of a product, e.g. 颜色 / 尺码.
type ProductSpecGroup struct {
	GroupId    int                `gorm:"column:group_id;primaryKey;autoIncrement" json:"groupId"`
	ProductId  int                `gorm:"column:product_id" json:"productId"`
	Name       string             `gorm:"column:name" json:"name"`
	SortOrder  *int               `gorm:"column:sort_order;default:1000" json:"sortOrder"`
	TenantId   *int               `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime *Timestamp         `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp         `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	Deleted    *int               `gorm:"column:deleted;default:0" json:"-"`
	Values     []ProductSpecValue `gorm:"-" json:"values,omitempty"`
}

func (ProductSpecGroup) TableName() string { return "sys_product_spec_group" }

// ProductSpecValue is one value inside a spec group, e.g. 红色 / L.
type ProductSpecValue struct {
	ValueId    int        `gorm:"column:value_id;primaryKey;autoIncrement" json:"valueId"`
	GroupId    int        `gorm:"column:group_id" json:"groupId"`
	ProductId  int        `gorm:"column:product_id" json:"productId"`
	Value      string     `gorm:"column:value" json:"value"`
	Image      *string    `gorm:"column:image" json:"image,omitempty"`
	SortOrder  *int       `gorm:"column:sort_order;default:1000" json:"sortOrder"`
	TenantId   *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	Deleted    *int       `gorm:"column:deleted;default:0" json:"-"`
}

func (ProductSpecValue) TableName() string { return "sys_product_spec_value" }

// SkuSpecItem is the denormalized spec snapshot stored in a SKU's spec_json.
type SkuSpecItem struct {
	GroupId int    `json:"groupId"`
	ValueId int    `json:"valueId"`
	Name    string `json:"name"`
	Value   string `json:"value"`
}

// ProductSku is one purchasable combination. It replaces sys_category as the
// variant/SKU source of truth. Status uses 1=active, 0=disabled.
type ProductSku struct {
	SkuId               int        `gorm:"column:sku_id;primaryKey;autoIncrement" json:"skuId"`
	ProductId           int        `gorm:"column:product_id" json:"productId"`
	SkuCode             *string    `gorm:"column:sku_code" json:"skuCode,omitempty"`
	Name                *string    `gorm:"column:name" json:"name,omitempty"`
	SpecJson            *string    `gorm:"column:spec_json" json:"specJson,omitempty"`
	SpecKey             *string    `gorm:"column:spec_key" json:"specKey,omitempty"`
	CoverImage          *string    `gorm:"column:cover_image" json:"coverImage,omitempty"`
	Price               *Decimal   `gorm:"column:price" json:"price"`
	CostPrice           *Decimal   `gorm:"column:cost_price" json:"costPrice"`
	IsAgentPrice        *int       `gorm:"column:is_agent_price;default:0" json:"isAgentPrice"`
	AgentPrice          *Decimal   `gorm:"column:agent_price" json:"agentPrice"`
	ManualStock         *int       `gorm:"column:manual_stock;default:0" json:"manualStock"`
	LockedStock         *int       `gorm:"column:locked_stock;default:0" json:"lockedStock,omitempty"`
	SortOrder           *int       `gorm:"column:sort_order;default:1000" json:"sortOrder"`
	Status              *int       `gorm:"column:status;default:1" json:"status"`
	WholesaleEnabled    *int       `gorm:"column:wholesale_enabled;default:0" json:"wholesaleEnabled"`
	WholesaleConfig     *string    `gorm:"column:wholesale_config" json:"wholesaleConfig,omitempty"`
	CardType            *int       `gorm:"column:card_type;default:0" json:"cardType"`
	MinPurchaseQuantity *int       `gorm:"column:min_purchase_quantity;default:1" json:"minPurchaseQuantity"`
	MaxPurchaseQuantity *int       `gorm:"column:max_purchase_quantity" json:"maxPurchaseQuantity"`
	ShippingType        *int       `gorm:"column:shipping_type;default:0" json:"shippingType"`
	CustomInputEnabled  *int       `gorm:"column:custom_input_enabled;default:0" json:"customInputEnabled"`
	CustomInput         *string    `gorm:"column:custom_input" json:"customInput,omitempty"`
	UsageInstructions   *string    `gorm:"column:usage_instructions" json:"usageInstructions,omitempty"`
	SalesVolume         *int       `gorm:"column:sales_volume;default:0" json:"salesVolume"`
	TenantId            *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime          *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime          *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	Deleted             *int       `gorm:"column:deleted;default:0" json:"-"`

	// Derived fields for API responses.
	UnusedCount      *int          `gorm:"->" json:"unusedCount,omitempty"`
	UsedCount        *int          `gorm:"->" json:"usedCount,omitempty"`
	SpecList         []SkuSpecItem `gorm:"-" json:"specList,omitempty"`
	SpecText         *string       `gorm:"-" json:"specText,omitempty"`
	LegacyCategoryId *int          `gorm:"->" json:"legacyCategoryId,omitempty"`
}

func (ProductSku) TableName() string { return "sys_product_sku" }

// SkuMigrationMap maps a legacy sys_category id to its new sku_id.
type SkuMigrationMap struct {
	LegacyCategoryId int        `gorm:"column:legacy_category_id;primaryKey" json:"legacyCategoryId"`
	SkuId            int        `gorm:"column:sku_id" json:"skuId"`
	ProductId        int        `gorm:"column:product_id" json:"productId"`
	CreateTime       *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
}

func (SkuMigrationMap) TableName() string { return "sys_sku_migration_map" }
