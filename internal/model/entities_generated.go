// Code generated from the Java @TableName entities. DO NOT EDIT MANUALLY
// without also reviewing the corresponding Java class.
package model

// Dictionary mirrors sys_dictionary.
type Dictionary struct {
	DictId     int        `gorm:"column:dict_id;primaryKey;autoIncrement" json:"dictId"`
	DictCode   *string    `gorm:"column:dict_code" json:"dictCode"`
	DictName   *string    `gorm:"column:dict_name" json:"dictName"`
	SortNumber *int       `gorm:"column:sort_number;default:1" json:"sortNumber"`
	Comments   *string    `gorm:"column:comments" json:"comments"`
	Deleted    *int       `gorm:"column:deleted;default:0" json:"deleted"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (Dictionary) TableName() string { return "sys_dictionary" }

// DictionaryData mirrors sys_dictionary_data.
type DictionaryData struct {
	DictDataId   int        `gorm:"column:dict_data_id;primaryKey;autoIncrement" json:"dictDataId"`
	DictId       *int       `gorm:"column:dict_id" json:"dictId"`
	DictDataCode *string    `gorm:"column:dict_data_code" json:"dictDataCode"`
	DictDataName *string    `gorm:"column:dict_data_name" json:"dictDataName"`
	SortNumber   *int       `gorm:"column:sort_number;default:1" json:"sortNumber"`
	Comments     *string    `gorm:"column:comments" json:"comments"`
	Deleted      *int       `gorm:"column:deleted;default:0" json:"deleted"`
	CreateTime   *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime   *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	DictCode     *string    `gorm:"->" json:"dictCode"`
	DictName     *string    `gorm:"->" json:"dictName"`
}

func (DictionaryData) TableName() string { return "sys_dictionary_data" }

// EmailRecord mirrors sys_email_record.
type EmailRecord struct {
	Id           int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title        *string    `gorm:"column:title" json:"title"`
	Content      *string    `gorm:"column:content" json:"content"`
	Receiver     *string    `gorm:"column:receiver" json:"receiver"`
	Sender       *string    `gorm:"column:sender" json:"sender"`
	CreateUserId *int       `gorm:"column:create_user_id" json:"createUserId"`
	Comments     *string    `gorm:"column:comments" json:"comments"`
	TenantId     *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime   *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime   *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (EmailRecord) TableName() string { return "sys_email_record" }

// FileRecord mirrors sys_file_record.
type FileRecord struct {
	Id             int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name           *string    `gorm:"column:name" json:"name"`
	Path           *string    `gorm:"column:path" json:"path"`
	Length         *int64     `gorm:"column:length" json:"length"`
	ContentType    *string    `gorm:"column:content_type" json:"contentType"`
	Comments       *string    `gorm:"column:comments" json:"comments"`
	CreateUserId   *int       `gorm:"column:create_user_id" json:"createUserId"`
	Deleted        *int       `gorm:"column:deleted;default:0" json:"deleted"`
	TenantId       *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime     *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime     *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	Url            *string    `gorm:"->" json:"url"`
	Thumbnail      *string    `gorm:"->" json:"thumbnail"`
	DownloadUrl    *string    `gorm:"->" json:"downloadUrl"`
	CreateUsername *string    `gorm:"->" json:"createUsername"`
	CreateNickname *string    `gorm:"->" json:"createNickname"`
}

func (FileRecord) TableName() string { return "sys_file_record" }

// LoginRecord mirrors sys_login_record.
type LoginRecord struct {
	Id         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Username   *string    `gorm:"column:username" json:"username"`
	Os         *string    `gorm:"column:os" json:"os"`
	Device     *string    `gorm:"column:device" json:"device"`
	Browser    *string    `gorm:"column:browser" json:"browser"`
	Ip         *string    `gorm:"column:ip" json:"ip"`
	LoginType  *int       `gorm:"column:login_type" json:"loginType"`
	Comments   *string    `gorm:"column:comments" json:"comments"`
	TenantId   *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	UserId     *int       `gorm:"->" json:"userId"`
	Nickname   *string    `gorm:"->" json:"nickname"`
}

func (LoginRecord) TableName() string { return "sys_login_record" }

// Menu mirrors sys_menu.
type Menu struct {
	MenuId     int        `gorm:"column:menu_id;primaryKey;autoIncrement" json:"menuId"`
	ParentId   *int       `gorm:"column:parent_id;default:0" json:"parentId"`
	Title      *string    `gorm:"column:title" json:"title"`
	Path       *string    `gorm:"column:path" json:"path"`
	Component  *string    `gorm:"column:component" json:"component"`
	MenuType   *int       `gorm:"column:menu_type;default:0" json:"menuType"`
	SortNumber *int       `gorm:"column:sort_number;default:1" json:"sortNumber"`
	Authority  *string    `gorm:"column:authority" json:"authority"`
	Icon       *string    `gorm:"column:icon" json:"icon"`
	Hide       *int       `gorm:"column:hide;default:0" json:"hide"`
	Meta       *string    `gorm:"column:meta" json:"meta"`
	Deleted    *int       `gorm:"column:deleted;default:0" json:"deleted"`
	TenantId   *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	Children   []Menu     `gorm:"-" json:"children"`
	Checked    *bool      `gorm:"->" json:"checked"`
}

func (Menu) TableName() string { return "sys_menu" }

// OperationRecord mirrors sys_operation_record.
type OperationRecord struct {
	Id            int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId        *int       `gorm:"column:user_id" json:"userId"`
	Module        *string    `gorm:"column:module" json:"module"`
	Description   *string    `gorm:"column:description" json:"description"`
	Url           *string    `gorm:"column:url" json:"url"`
	RequestMethod *string    `gorm:"column:request_method" json:"requestMethod"`
	Method        *string    `gorm:"column:method" json:"method"`
	Params        *string    `gorm:"column:params" json:"params"`
	Result        *string    `gorm:"column:result" json:"result"`
	Error         *string    `gorm:"column:error" json:"error"`
	Comments      *string    `gorm:"column:comments" json:"comments"`
	SpendTime     *int64     `gorm:"column:spend_time" json:"spendTime"`
	Os            *string    `gorm:"column:os" json:"os"`
	Device        *string    `gorm:"column:device" json:"device"`
	Browser       *string    `gorm:"column:browser" json:"browser"`
	Ip            *string    `gorm:"column:ip" json:"ip"`
	Status        *int       `gorm:"column:status;default:0" json:"status"`
	TenantId      *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime    *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime    *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	Nickname      *string    `gorm:"->" json:"nickname"`
	Username      *string    `gorm:"->" json:"username"`
}

func (OperationRecord) TableName() string { return "sys_operation_record" }

// Organization mirrors sys_organization.
type Organization struct {
	OrganizationId       int        `gorm:"column:organization_id;primaryKey;autoIncrement" json:"organizationId"`
	ParentId             *int       `gorm:"column:parent_id;default:0" json:"parentId"`
	OrganizationName     *string    `gorm:"column:organization_name" json:"organizationName"`
	OrganizationFullName *string    `gorm:"column:organization_full_name" json:"organizationFullName"`
	OrganizationCode     *string    `gorm:"column:organization_code" json:"organizationCode"`
	OrganizationType     *string    `gorm:"column:organization_type" json:"organizationType"`
	LeaderId             *int       `gorm:"column:leader_id" json:"leaderId"`
	SortNumber           *int       `gorm:"column:sort_number;default:1" json:"sortNumber"`
	Comments             *string    `gorm:"column:comments" json:"comments"`
	Deleted              *int       `gorm:"column:deleted;default:0" json:"deleted"`
	TenantId             *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime           *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime           *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	OrganizationTypeName *string    `gorm:"->" json:"organizationTypeName"`
	LeaderNickname       *string    `gorm:"->" json:"leaderNickname"`
	LeaderUsername       *string    `gorm:"->" json:"leaderUsername"`
}

func (Organization) TableName() string { return "sys_organization" }

// Role mirrors sys_role.
type Role struct {
	RoleId     int        `gorm:"column:role_id;primaryKey;autoIncrement" json:"roleId"`
	RoleCode   *string    `gorm:"column:role_code" json:"roleCode"`
	RoleName   *string    `gorm:"column:role_name" json:"roleName"`
	Comments   *string    `gorm:"column:comments" json:"comments"`
	Deleted    *int       `gorm:"column:deleted;default:0" json:"deleted"`
	TenantId   *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	UserId     *int       `gorm:"->" json:"userId"`
}

func (Role) TableName() string { return "sys_role" }

// RoleMenu mirrors sys_role_menu.
type RoleMenu struct {
	Id         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	RoleId     *int       `gorm:"column:role_id" json:"roleId"`
	MenuId     *int       `gorm:"column:menu_id" json:"menuId"`
	TenantId   *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (RoleMenu) TableName() string { return "sys_role_menu" }

// Tenant mirrors sys_tenant.
type Tenant struct {
	TenantId   int        `gorm:"column:tenant_id;primaryKey;autoIncrement" json:"tenantId"`
	TenantName *string    `gorm:"column:tenant_name" json:"tenantName"`
	Comments   *string    `gorm:"column:comments" json:"comments"`
	Deleted    *int       `gorm:"column:deleted;default:0" json:"deleted"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (Tenant) TableName() string { return "sys_tenant" }

// User mirrors sys_user.
type User struct {
	UserId           int        `gorm:"column:user_id;primaryKey;autoIncrement" json:"userId"`
	Username         *string    `gorm:"column:username" json:"username"`
	Password         *string    `gorm:"column:password" json:"password"`
	Nickname         *string    `gorm:"column:nickname" json:"nickname"`
	Avatar           *string    `gorm:"column:avatar" json:"avatar"`
	Sex              *string    `gorm:"column:sex" json:"sex"`
	Phone            *string    `gorm:"column:phone" json:"phone"`
	Email            *string    `gorm:"column:email" json:"email"`
	EmailVerified    *int       `gorm:"column:email_verified;default:0" json:"emailVerified"`
	RealName         *string    `gorm:"column:real_name" json:"realName"`
	IdCard           *string    `gorm:"column:id_card" json:"idCard"`
	Birthday         *DateOnly  `gorm:"column:birthday" json:"birthday"`
	Introduction     *string    `gorm:"column:introduction" json:"introduction"`
	OrganizationId   *int       `gorm:"column:organization_id" json:"organizationId"`
	Status           *int       `gorm:"column:status;default:0" json:"status"`
	Deleted          *int       `gorm:"column:deleted;default:0" json:"deleted"`
	TenantId         *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime       *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime       *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	OrganizationName *string    `gorm:"->" json:"organizationName"`
	SexName          *string    `gorm:"->" json:"sexName"`
	Roles            []Role     `gorm:"-" json:"roles"`
	Authorities      []Menu     `gorm:"-" json:"authorities"`
}

func (User) TableName() string { return "sys_user" }

// UserFile mirrors sys_user_file.
type UserFile struct {
	Id          int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId      *int       `gorm:"column:user_id" json:"userId"`
	Name        *string    `gorm:"column:name" json:"name"`
	IsDirectory *int       `gorm:"column:is_directory" json:"isDirectory"`
	ParentId    *int       `gorm:"column:parent_id" json:"parentId"`
	Path        *string    `gorm:"column:path" json:"path"`
	Length      *int       `gorm:"column:length" json:"length"`
	ContentType *string    `gorm:"column:content_type" json:"contentType"`
	Deleted     *int       `gorm:"column:deleted;default:0" json:"deleted"`
	TenantId    *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime  *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime  *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	Url         *string    `gorm:"->" json:"url"`
	Thumbnail   *string    `gorm:"->" json:"thumbnail"`
	DownloadUrl *string    `gorm:"->" json:"downloadUrl"`
}

func (UserFile) TableName() string { return "sys_user_file" }

// UserRole mirrors sys_user_role.
type UserRole struct {
	Id         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserId     *int       `gorm:"column:user_id" json:"userId"`
	RoleId     *int       `gorm:"column:role_id" json:"roleId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
	RoleName   *string    `gorm:"->" json:"roleName"`
}

func (UserRole) TableName() string { return "sys_user_role" }

// Article mirrors sys_article.
type Article struct {
	Id         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CategoryId *int       `gorm:"column:category_id" json:"categoryId"`
	IsPinned   *int       `gorm:"column:is_pinned;default:0" json:"isPinned"`
	Title      *string    `gorm:"column:title" json:"title"`
	Summary    *string    `gorm:"column:summary" json:"summary"`
	Content    *string    `gorm:"column:content" json:"content"`
	Likes      *int       `gorm:"column:likes" json:"likes"`
	SeeNumber  *int       `gorm:"column:see_number" json:"seeNumber"`
	Cover      *string    `gorm:"column:cover" json:"cover"`
	Status     *int       `gorm:"column:status" json:"status"`
	IsVideo    *int       `gorm:"column:is_video" json:"isVideo"`
	VideoCover *string    `gorm:"column:video_cover" json:"videoCover"`
	VideoUrl   *string    `gorm:"column:video_url" json:"videoUrl"`
	TenantId   *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time" json:"updateTime"`
}

func (Article) TableName() string { return "sys_article" }

// ArticleCategory mirrors sys_article_category.
type ArticleCategory struct {
	Id         int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name       *string    `gorm:"column:name" json:"name"`
	Summary    *string    `gorm:"column:summary" json:"summary"`
	Cover      *string    `gorm:"column:cover" json:"cover"`
	Alias      *string    `gorm:"column:alias" json:"alias"`
	Status     *int       `gorm:"column:status" json:"status"`
	SortNumber *int       `gorm:"column:sort_number" json:"sortNumber"`
	SeeNumber  *int       `gorm:"column:see_number;default:0" json:"seeNumber"`
	TenantId   *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (ArticleCategory) TableName() string { return "sys_article_category" }

// AgentOrders mirrors sys_agent_orders.
type AgentOrders struct {
	AgentOrderId    int64      `gorm:"column:agent_order_id;primaryKey" json:"agentOrderId,string"`
	MemberEmail     *string    `gorm:"->" json:"memberEmail"`
	PackageName     *string    `gorm:"->" json:"packageName"`
	TotalAmount     *Decimal   `gorm:"column:total_amount" json:"totalAmount"`
	SerialNumber    *string    `gorm:"column:serial_number" json:"serialNumber"`
	Status          *int       `gorm:"column:status" json:"status"`
	TransactionType *int       `gorm:"column:transaction_type" json:"transactionType"`
	AgentId         *int       `gorm:"column:agent_id" json:"agentId"`
	MemberId        *int       `gorm:"column:member_id" json:"memberId"`
	PaymentType     *string    `gorm:"column:payment_type" json:"paymentType"`
	PaymentTime     *Timestamp `gorm:"column:payment_time" json:"paymentTime"`
	StartTime       *Timestamp `gorm:"column:start_time" json:"startTime"`
	EndTime         *Timestamp `gorm:"column:end_time" json:"endTime"`
	Remark          *string    `gorm:"column:remark" json:"remark"`
	TenantId        *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime      *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime      *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (AgentOrders) TableName() string { return "sys_agent_orders" }

// MoneyRecord mirrors sys_money_record.
type MoneyRecord struct {
	Id          int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name        *string    `gorm:"column:name" json:"name"`
	Money       *Decimal   `gorm:"column:money" json:"money"`
	Balance     *Decimal   `gorm:"column:balance" json:"balance"`
	MemberId    *int       `gorm:"column:member_id" json:"memberId"`
	MemberEmail *string    `gorm:"->" json:"memberEmail"`
	RecordType  *int       `gorm:"column:record_type" json:"recordType"`
	OrderId     *int64     `gorm:"column:order_id" json:"orderId"`
	PaymentType *string    `gorm:"column:payment_type" json:"paymentType"`
	TenantId    *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime  *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime  *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (MoneyRecord) TableName() string { return "sys_money_record" }

// Orders mirrors sys_orders.
type Orders struct {
	OrderId         string     `gorm:"column:order_id;primaryKey" json:"orderId"`
	ProductName     *string    `gorm:"->" json:"productName"`
	CategoryName    *string    `gorm:"->" json:"categoryName"`
	MemberEmail     *string    `gorm:"->" json:"memberEmail"`
	Status          *int       `gorm:"column:status" json:"status"`
	Number          *int       `gorm:"column:number" json:"number"`
	ProductId       *int       `gorm:"column:product_id" json:"productId"`
	CategoryId      *int       `gorm:"column:category_id" json:"categoryId,omitempty"`
	SkuId           *int       `gorm:"column:sku_id" json:"skuId,omitempty"`
	SkuName         *string    `gorm:"column:sku_name" json:"skuName,omitempty"`
	SpecSnapshot    *string    `gorm:"column:spec_snapshot" json:"specSnapshot,omitempty"`
	SpecText        *string    `gorm:"->" json:"specText,omitempty"`
	ShippingType    *int       `gorm:"column:shipping_type" json:"shippingType"`
	PaymentType     *string    `gorm:"column:payment_type" json:"paymentType"`
	BuyerIp         *string    `gorm:"column:buyer_ip" json:"buyerIp"`
	BuyDevice       *string    `gorm:"column:buy_device" json:"buyDevice"`
	SerialNumber    *string    `gorm:"column:serial_number" json:"serialNumber"`
	TotalAmount     *Decimal   `gorm:"column:total_amount" json:"totalAmount"`
	IsCoupon        *int       `gorm:"column:is_coupon" json:"isCoupon"`
	CouponCode      *string    `gorm:"->" json:"couponCode"`
	CouponId        *int       `gorm:"column:coupon_id" json:"couponId"`
	CardSecretInfo  *string    `gorm:"column:card_secret_info" json:"cardSecretInfo"`
	AttachInfo      *string    `gorm:"column:attach_info" json:"attachInfo"`
	Instructions    *string    `gorm:"column:instructions" json:"instructions"`
	ReceiverName    *string    `gorm:"column:receiver_name" json:"receiverName"`
	ReceiverPhone   *string    `gorm:"column:receiver_phone" json:"receiverPhone"`
	ReceiverAddress *string    `gorm:"column:receiver_address" json:"receiverAddress"`
	ShippingCompany *string    `gorm:"column:shipping_company" json:"shippingCompany"`
	TrackingNumber  *string    `gorm:"column:tracking_number" json:"trackingNumber"`
	ShippedTime     *Timestamp `gorm:"column:shipped_time" json:"shippedTime"`
	Remark          *string    `gorm:"column:remark" json:"remark"`
	MemberId        *int       `gorm:"column:member_id" json:"memberId"`
	Sid             *string    `gorm:"column:sid" json:"sid"`
	TenantId        *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	RemindTime      *Timestamp `gorm:"column:remind_time" json:"remindTime"`
	StockLocked     *int       `gorm:"column:stock_locked;default:0" json:"stockLocked,omitempty"`
	StockLockExpire *Timestamp `gorm:"column:stock_lock_expire_time" json:"stockLockExpireTime,omitempty"`
	PaymentTime     *Timestamp `gorm:"column:payment_time" json:"paymentTime"`
	CreateTime      *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime      *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (Orders) TableName() string { return "sys_orders" }

// RechargeRecord mirrors sys_recharge_record.
type RechargeRecord struct {
	RechargeId   int64      `gorm:"column:recharge_id;primaryKey" json:"rechargeId,string"`
	Name         *string    `gorm:"column:name" json:"name"`
	MemberId     *int       `gorm:"column:member_id" json:"memberId"`
	MemberEmail  *string    `gorm:"->" json:"memberEmail"`
	TotalAmount  *Decimal   `gorm:"column:total_amount" json:"totalAmount"`
	Status       *int       `gorm:"column:status" json:"status"`
	PaymentType  *string    `gorm:"column:payment_type" json:"paymentType"`
	PaymentTime  *Timestamp `gorm:"column:payment_time" json:"paymentTime"`
	SerialNumber *string    `gorm:"column:serial_number" json:"serialNumber"`
	Remark       *string    `gorm:"column:remark" json:"remark"`
	TenantId     *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime   *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime   *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (RechargeRecord) TableName() string { return "sys_recharge_record" }

// AgentPackage mirrors sys_agent_package.
type AgentPackage struct {
	AgentId          int        `gorm:"column:agent_id;primaryKey;autoIncrement" json:"agentId"`
	PackageName      *string    `gorm:"column:package_name" json:"packageName"`
	Description      *string    `gorm:"column:description" json:"description"`
	Price            *Decimal   `gorm:"column:price" json:"price"`
	CostPrice        *Decimal   `gorm:"column:cost_price" json:"costPrice"`
	CommissionRate   *Decimal   `gorm:"column:commission_rate" json:"commissionRate"`
	Privileges       *string    `gorm:"column:privileges" json:"privileges"`
	BillingCycleDays *int       `gorm:"column:billing_cycle_days" json:"billingCycleDays"`
	Status           *int       `gorm:"column:status" json:"status"`
	TenantId         *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime       *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime       *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (AgentPackage) TableName() string { return "sys_agent_package" }

// Coupon mirrors sys_coupon.
type Coupon struct {
	CouponId          int        `gorm:"column:coupon_id;primaryKey;autoIncrement" json:"couponId"`
	Title             *string    `gorm:"column:title" json:"title"`
	Description       *string    `gorm:"column:description" json:"description"`
	Products          *string    `gorm:"column:products" json:"products"`
	Code              *string    `gorm:"column:code" json:"code"`
	DiscountType      *int       `gorm:"column:discount_type" json:"discountType"`
	DiscountValue     *Decimal   `gorm:"column:discount_value" json:"discountValue"`
	CouponType        *int       `gorm:"column:coupon_type" json:"couponType"`
	MinOrderAmount    *Decimal   `gorm:"column:min_order_amount" json:"minOrderAmount"`
	TotalQuantity     *int       `gorm:"column:total_quantity" json:"totalQuantity"`
	RemainingQuantity *int       `gorm:"column:remaining_quantity" json:"remainingQuantity"`
	Status            *int       `gorm:"column:status" json:"status"`
	TenantId          *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime        *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime        *Timestamp `gorm:"column:update_time" json:"updateTime"`
}

func (Coupon) TableName() string { return "sys_coupon" }

// ProductAgentPrice mirrors sys_product_agent_price.
type ProductAgentPrice struct {
	Id             int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ProductId      *int       `gorm:"column:product_id" json:"productId"`
	CategoryId     *int       `gorm:"column:category_id" json:"categoryId,omitempty"`
	SkuId          *int       `gorm:"column:sku_id" json:"skuId,omitempty"`
	AgentPackageId *int       `gorm:"column:agent_package_id" json:"agentPackageId"`
	AgentPrice     *Decimal   `gorm:"column:agent_price" json:"agentPrice"`
	TenantId       *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime     *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime     *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (ProductAgentPrice) TableName() string { return "sys_product_agent_price" }

// Voucher mirrors sys_voucher.
type Voucher struct {
	Id          int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	VoucherType *int       `gorm:"column:voucher_type" json:"voucherType"`
	ComboId     *int       `gorm:"column:combo_id" json:"comboId"`
	Money       *Decimal   `gorm:"column:money" json:"money"`
	Status      *int       `gorm:"column:status" json:"status"`
	Content     *string    `gorm:"column:content" json:"content"`
	ComboName   *string    `gorm:"->" json:"comboName"`
	Amount      *int       `gorm:"->" json:"amount"`
	TenantId    *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime  *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime  *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (Voucher) TableName() string { return "sys_voucher" }

// Member mirrors sys_member.
type Member struct {
	Id                     int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Sid                    *string    `gorm:"column:sid" json:"sid"`
	NickName               *string    `gorm:"column:nick_name" json:"nickName"`
	Avatar                 *string    `gorm:"column:avatar" json:"avatar"`
	Sex                    *int       `gorm:"column:sex" json:"sex"`
	Email                  *string    `gorm:"column:email" json:"email"`
	Password               *string    `gorm:"column:password" json:"password"`
	EmailVerified          *int       `gorm:"column:email_verified" json:"emailVerified"`
	State                  *int       `gorm:"column:state" json:"state"`
	Balance                *Decimal   `gorm:"column:balance" json:"balance"`
	ConsumeAmount          *Decimal   `gorm:"column:consume_amount;default:0.00" json:"consumeAmount"`
	RebateAmount           *Decimal   `gorm:"column:rebate_amount" json:"rebateAmount"`
	RebatePercentage       *int       `gorm:"column:rebate_percentage" json:"rebatePercentage"`
	FreezeBalance          *Decimal   `gorm:"column:freeze_balance" json:"freezeBalance"`
	RebateCount            *int       `gorm:"column:rebate_count;default:0" json:"rebateCount"`
	TotalOrdersCount       *int       `gorm:"->" json:"totalOrdersCount"`
	TotalInviteCount       *int       `gorm:"->" json:"totalInviteCount"`
	TotalRebateOrdersCount *int       `gorm:"->" json:"totalRebateOrdersCount"`
	TotalOrdersAmount      *Decimal   `gorm:"->" json:"totalOrdersAmount"`
	Introduction           *string    `gorm:"column:introduction" json:"introduction"`
	Tags                   *string    `gorm:"column:tags" json:"tags"`
	IsAgent                *int       `gorm:"column:is_agent;default:0" json:"isAgent"`
	AgentPackageId         *int       `gorm:"column:agent_package_id" json:"agentPackageId"`
	AgentExpireDate        *Timestamp `gorm:"column:agent_expire_date" json:"agentExpireDate"`
	AgentName              *string    `gorm:"->" json:"agentName"`
	PackageName            *string    `gorm:"->" json:"packageName"`
	Deleted                *int       `gorm:"column:deleted" json:"deleted"`
	TenantId               *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime             *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime             *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (Member) TableName() string { return "sys_member" }

// MemberRelation mirrors sys_member_relation.
type MemberRelation struct {
	Id         int            `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ParentId   *int           `gorm:"column:parent_id" json:"parentId"`
	ChildId    *int           `gorm:"column:child_id" json:"childId"`
	TenantId   *int           `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime *LocalDateTime `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *LocalDateTime `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (MemberRelation) TableName() string { return "sys_member_relation" }

// RebateRecord mirrors sys_rebate_record.
type RebateRecord struct {
	Id            int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	LowerNickName *string    `gorm:"column:lower_nick_name" json:"lowerNickName"`
	SuperiorEmail *string    `gorm:"->" json:"superiorEmail"`
	LowerEmail    *string    `gorm:"->" json:"lowerEmail"`
	ProductName   *string    `gorm:"column:product_name" json:"productName"`
	Money         *Decimal   `gorm:"column:money" json:"money"`
	Brokerage     *Decimal   `gorm:"column:brokerage" json:"brokerage"`
	PaymentTime   *Timestamp `gorm:"column:payment_time" json:"paymentTime"`
	OrderId       *string    `gorm:"column:order_id" json:"orderId"`
	LowerMemberId *int       `gorm:"column:lower_member_id" json:"lowerMemberId"`
	MemberId      *int       `gorm:"column:member_id" json:"memberId"`
	Status        *int       `gorm:"column:status" json:"status"`
	TenantId      *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime    *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime    *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (RebateRecord) TableName() string { return "sys_rebate_record" }

// WithdrawRecord mirrors sys_withdraw_record.
type WithdrawRecord struct {
	Id           int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	WithdrawType *string    `gorm:"column:withdraw_type" json:"withdrawType"`
	Account      *string    `gorm:"column:account" json:"account"`
	Username     *string    `gorm:"column:username" json:"username"`
	Money        *Decimal   `gorm:"column:money" json:"money"`
	Status       *int       `gorm:"column:status" json:"status"`
	Summary      *string    `gorm:"column:summary" json:"summary"`
	MemberId     *int       `gorm:"column:member_id" json:"memberId"`
	MemberEmail  *string    `gorm:"->" json:"memberEmail"`
	WithdrawFee  *Decimal   `gorm:"column:withdraw_fee;default:0.00" json:"withdrawFee"`
	ActualMoney  *Decimal   `gorm:"column:actual_money" json:"actualMoney"`
	Remark       *string    `gorm:"column:remark" json:"remark"`
	TenantId     *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime   *Timestamp `gorm:"column:create_time" json:"createTime"`
	UpdateTime   *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (WithdrawRecord) TableName() string { return "sys_withdraw_record" }

// CardSecret mirrors sys_card_secret.
type CardSecret struct {
	CardSecretId int        `gorm:"column:card_secret_id;primaryKey;autoIncrement" json:"cardSecretId"`
	ProductId    *int       `gorm:"column:product_id" json:"productId"`
	ProductName  *string    `gorm:"->" json:"productName"`
	CardType     *int       `gorm:"->" json:"cardType"`
	CategoryName *string    `gorm:"->" json:"categoryName,omitempty"`
	CategoryId   *int       `gorm:"column:category_id" json:"categoryId,omitempty"`
	SkuId        *int       `gorm:"column:sku_id" json:"skuId,omitempty"`
	SkuName      *string    `gorm:"->" json:"skuName,omitempty"`
	SpecText     *string    `gorm:"->" json:"specText,omitempty"`
	CardSecret   *string    `gorm:"column:card_secret" json:"cardSecret"`
	TotalCount   *int       `gorm:"column:total_count;default:1" json:"totalCount"`
	SoldCount    *int       `gorm:"column:sold_count;default:0" json:"soldCount"`
	Status       *int       `gorm:"column:status;default:0" json:"status"`
	SortOrder    *int       `gorm:"column:sort_order;default:1000" json:"sortOrder"`
	OrderId      *string    `gorm:"->" json:"orderId"`
	IsDeleted    *int       `gorm:"column:is_deleted;default:0" json:"isDeleted"`
	TenantId     *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime   *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime   *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (CardSecret) TableName() string { return "sys_card_secret" }

// Category mirrors sys_category.
type Category struct {
	CategoryId          int        `gorm:"column:category_id;primaryKey;autoIncrement" json:"categoryId"`
	ProductId           *int       `gorm:"->" json:"productId"`
	Name                *string    `gorm:"column:name" json:"name"`
	CoverImage          *string    `gorm:"column:cover_image" json:"coverImage"`
	Price               *Decimal   `gorm:"column:price" json:"price"`
	IsAgentPrice        *int       `gorm:"column:is_agent_price;default:0" json:"isAgentPrice"`
	AgentPrice          *Decimal   `gorm:"column:agent_price" json:"agentPrice"`
	CostPrice           *Decimal   `gorm:"column:cost_price" json:"costPrice"`
	SortOrder           *int       `gorm:"column:sort_order;default:1000" json:"sortOrder"`
	Status              *int       `gorm:"column:status;default:0" json:"status"`
	WholesaleEnabled    *int       `gorm:"column:wholesale_enabled;default:0" json:"wholesaleEnabled"`
	WholesaleConfig     *string    `gorm:"column:wholesale_config" json:"wholesaleConfig"`
	CardType            *int       `gorm:"column:card_type;default:0" json:"cardType"`
	MinPurchaseQuantity *int       `gorm:"column:min_purchase_quantity;default:1" json:"minPurchaseQuantity"`
	MaxPurchaseQuantity *int       `gorm:"column:max_purchase_quantity" json:"maxPurchaseQuantity"`
	ShippingType        *int       `gorm:"column:shipping_type;default:0" json:"shippingType"`
	Inventory           *int       `gorm:"column:inventory;default:0" json:"inventory"`
	SalesVolume         *int       `gorm:"column:sales_volume;default:0" json:"salesVolume"`
	CustomInputEnabled  *int       `gorm:"column:custom_input_enabled;default:0" json:"customInputEnabled"`
	CustomInput         *string    `gorm:"column:custom_input" json:"customInput"`
	UsageInstructions   *string    `gorm:"column:usage_instructions" json:"usageInstructions"`
	UnusedCount         *int       `gorm:"->" json:"unusedCount"`
	UsedCount           *int       `gorm:"->" json:"usedCount"`
	TenantId            *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime          *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime          *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (Category) TableName() string { return "sys_category" }

// Classify mirrors sys_classify.
type Classify struct {
	ClassifyId   int        `gorm:"column:classify_id;primaryKey;autoIncrement" json:"classifyId"`
	Name         *string    `gorm:"column:name" json:"name"`
	Icon         *string    `gorm:"column:icon" json:"icon"`
	ProductCount *int       `gorm:"->" json:"productCount"`
	Status       *int       `gorm:"column:status;default:0" json:"status"`
	SortOrder    *int       `gorm:"column:sort_order;default:1000" json:"sortOrder"`
	TenantId     *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime   *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime   *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (Classify) TableName() string { return "sys_classify" }

// Product mirrors sys_product.
type Product struct {
	ProductId                int                `gorm:"column:product_id;primaryKey;autoIncrement" json:"productId"`
	ClassifyId               *int               `gorm:"column:classify_id" json:"classifyId"`
	ClassifyName             *string            `gorm:"->" json:"classifyName"`
	Name                     *string            `gorm:"column:name" json:"name"`
	Price                    *Decimal           `gorm:"column:price" json:"price"`
	IsAgentPrice             *int               `gorm:"column:is_agent_price;default:0" json:"isAgentPrice"`
	AgentPrice               *Decimal           `gorm:"column:agent_price" json:"agentPrice"`
	CostPrice                *Decimal           `gorm:"column:cost_price" json:"costPrice"`
	Description              *string            `gorm:"column:description" json:"description"`
	IsPlacard                *int               `gorm:"column:is_placard;default:0" json:"isPlacard"`
	Placard                  *string            `gorm:"column:placard" json:"placard"`
	Details                  *string            `gorm:"column:details" json:"details"`
	Status                   *int               `gorm:"column:status;default:0" json:"status"`
	CoverImage               *string            `gorm:"column:cover_image" json:"coverImage"`
	CardType                 *int               `gorm:"column:card_type;default:0" json:"cardType"`
	MinPurchaseQuantity      *int               `gorm:"column:min_purchase_quantity;default:1" json:"minPurchaseQuantity"`
	MaxPurchaseQuantity      *int               `gorm:"column:max_purchase_quantity" json:"maxPurchaseQuantity"`
	WholesaleEnabled         *int               `gorm:"column:wholesale_enabled;default:0" json:"wholesaleEnabled"`
	WholesaleConfig          *string            `gorm:"column:wholesale_config" json:"wholesaleConfig"`
	ShippingType             *int               `gorm:"column:shipping_type;default:0" json:"shippingType"`
	Inventory                *int               `gorm:"column:inventory;default:0" json:"inventory"`
	StockSource              *int               `gorm:"column:stock_source;default:0" json:"stockSource"`
	SalesVolume              *int               `gorm:"column:sales_volume;default:0" json:"salesVolume"`
	CustomInputEnabled       *int               `gorm:"column:custom_input_enabled;default:0" json:"customInputEnabled"`
	CustomInput              *string            `gorm:"column:custom_input" json:"customInput"`
	PopupNotificationEnabled *int               `gorm:"column:popup_notification_enabled;default:0" json:"popupNotificationEnabled"`
	CategoryEnabled          *int               `gorm:"column:category_enabled;default:0" json:"categoryEnabled"`
	NotificationContent      *string            `gorm:"column:notification_content" json:"notificationContent"`
	UniqueLink               *string            `gorm:"column:unique_link" json:"uniqueLink"`
	UsageInstructions        *string            `gorm:"column:usage_instructions" json:"usageInstructions"`
	SortOrder                *int               `gorm:"column:sort_order;default:1000" json:"sortOrder"`
	UnusedCount              *int               `gorm:"->" json:"unusedCount"`
	UsedCount                *int               `gorm:"->" json:"usedCount"`
	Category                 *Category          `gorm:"-" json:"category"`
	CategoryList             []Category         `gorm:"-" json:"categoryList"`
	PriceRange               *Decimal           `gorm:"->" json:"priceRange"`
	MaxPrice                 *Decimal           `gorm:"->" json:"maxPrice"`
	MinPrice                 *Decimal           `gorm:"->" json:"minPrice"`
	CategoryPrices           *string            `gorm:"->" json:"categoryPrices"`
	CategoryCount            *int               `gorm:"->" json:"categoryCount"`
	SpecGroups               []ProductSpecGroup `gorm:"-" json:"specGroups,omitempty"`
	SkuList                  []ProductSku       `gorm:"-" json:"skuList,omitempty"`
	DefaultSkuId             *int               `gorm:"-" json:"defaultSkuId,omitempty"`
	SkuCount                 *int               `gorm:"-" json:"skuCount,omitempty"`
	// ResellerSite is a non-column marker set by the reseller storefront price
	// decorator. The user storefront uses it to hide wholesale/coupon inputs.
	ResellerSite *int       `gorm:"-" json:"resellerSite,omitempty"`
	TenantId     *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime   *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime   *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (Product) TableName() string { return "sys_product" }

// ProductCategory mirrors sys_product_category.
type ProductCategory struct {
	Id         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ProductId  *int       `gorm:"column:product_id" json:"productId"`
	CategoryId *int       `gorm:"column:category_id" json:"categoryId"`
	TenantId   *int       `gorm:"column:tenant_id;default:1" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (ProductCategory) TableName() string { return "sys_product_category" }

// PayConfig mirrors sys_pay_config.
type PayConfig struct {
	Id         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name       *string    `gorm:"column:name" json:"name"`
	Driver     *string    `gorm:"column:driver" json:"driver"`
	Config     *string    `gorm:"column:config" json:"config"`
	Comment    *string    `gorm:"column:comment" json:"comment"`
	SortNumber *int       `gorm:"column:sort_number" json:"sortNumber"`
	Status     *int       `gorm:"column:status;default:1" json:"status"`
	IsDesktop  *int       `gorm:"column:is_desktop;default:0" json:"isDesktop"`
	IsMobile   *int       `gorm:"column:is_mobile;default:0" json:"isMobile"`
	IsProduct  *int       `gorm:"column:is_product;default:0" json:"isProduct"`
	IsBalance  *int       `gorm:"column:is_balance;default:0" json:"isBalance"`
	IsMember   *int       `gorm:"column:is_member;default:0" json:"isMember"`
	MinLimit   *Decimal   `gorm:"column:min_limit" json:"minLimit"`
	MaxLimit   *Decimal   `gorm:"column:max_limit" json:"maxLimit"`
	TenantId   *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (PayConfig) TableName() string { return "sys_pay_config" }

// StoreSetting mirrors sys_store_setting.
type StoreSetting struct {
	Id                        int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	WebsiteName               *string    `gorm:"column:website_name" json:"websiteName"`
	WebsiteDomain             *string    `gorm:"column:website_domain" json:"websiteDomain"`
	Favicon                   *string    `gorm:"column:favicon" json:"favicon"`
	Keywords                  *string    `gorm:"column:keywords" json:"keywords"`
	Description               *string    `gorm:"column:description" json:"description"`
	WebsiteIcon               *string    `gorm:"column:website_icon" json:"websiteIcon"`
	Introduction              *string    `gorm:"column:introduction" json:"introduction"`
	Placard                   *string    `gorm:"column:placard" json:"placard"`
	ShowHomeReviews           *int       `gorm:"column:show_home_reviews;default:1" json:"showHomeReviews"`
	HomeCarouselMode          *int       `gorm:"column:home_carousel_mode;default:0" json:"homeCarouselMode"`
	IsDialogMessage           *int       `gorm:"column:is_dialog_message;default:0" json:"isDialogMessage"`
	DialogMessage             *string    `gorm:"column:dialog_message" json:"dialogMessage"`
	RebateRatio               *int       `gorm:"column:rebate_ratio" json:"rebateRatio"`
	RebateCount               *int       `gorm:"column:rebate_count;default:0" json:"rebateCount"`
	MinWithdrawAmount         *Decimal   `gorm:"column:min_withdraw_amount" json:"minWithdrawAmount"`
	EnableCrisp               *int       `gorm:"column:enable_crisp;default:0" json:"enableCrisp"`
	CrispWebsiteId            *string    `gorm:"column:crisp_website_id" json:"crispWebsiteId"`
	CustomerServiceConfig     *string    `gorm:"column:customer_service_config" json:"customerServiceConfig"`
	WorkTimeConfig            *string    `gorm:"column:work_time_config" json:"workTimeConfig"`
	StoreServiceConfig        *string    `gorm:"column:store_service_config" json:"storeServiceConfig"`
	UrgentMessage             *string    `gorm:"column:urgent_message" json:"urgentMessage"`
	Privacy                   *string    `gorm:"column:privacy" json:"privacy"`
	UserAgreement             *string    `gorm:"column:user_agreement" json:"userAgreement"`
	ImageHostingUrl           *string    `gorm:"column:image_hosting_url" json:"-"`
	ImageHostingToken         *string    `gorm:"column:image_hosting_token" json:"-"`
	MailHost                  *string    `gorm:"column:mail_host" json:"mailHost"`
	MailUsername              *string    `gorm:"column:mail_username" json:"mailUsername"`
	MailPassword              *string    `gorm:"column:mail_password" json:"mailPassword"`
	MailPort                  *int       `gorm:"column:mail_port;default:465" json:"mailPort"`
	DeepSeekApiKey            *string    `gorm:"column:deepseek_api_key" json:"deepseekApiKey"`
	EnableMail                *int       `gorm:"column:enable_mail;default:0" json:"enableMail"`
	RechargeNotice            *string    `gorm:"column:recharge_notice" json:"rechargeNotice"`
	MemberBenefitsJson        *string    `gorm:"column:member_benefits_json" json:"memberBenefitsJson"`
	MemberBenefitsDescription *string    `gorm:"column:member_benefits_description" json:"memberBenefitsDescription"`
	HelpDescription           *string    `gorm:"column:help_description" json:"helpDescription"`
	CardStoreUrl              *string    `gorm:"column:card_store_url" json:"cardStoreUrl"`
	RebateAnnouncement        *string    `gorm:"column:rebate_announcement" json:"rebateAnnouncement"`
	OrderAnnouncement         *string    `gorm:"column:order_announcement" json:"orderAnnouncement"`
	WithdrawRatio             *int       `gorm:"column:withdraw_ratio;default:0" json:"withdrawRatio"`
	IsAgreementEnabled        *int       `gorm:"column:is_agreement_enabled;default:0" json:"isAgreementEnabled"`
	AgreementContent          *string    `gorm:"column:agreement_content" json:"agreementContent"`
	EnableReseller            *int       `gorm:"column:enable_reseller;default:1" json:"enableReseller"`
	EnableApiIntegration      *int       `gorm:"column:enable_api_integration;default:1" json:"enableApiIntegration"`
	EnableMember              *int       `gorm:"column:enable_member;default:1" json:"enableMember"`
	EnableInviteRebate        *int       `gorm:"column:enable_invite_rebate;default:1" json:"enableInviteRebate"`
	EnableCardExchange        *int       `gorm:"column:enable_card_exchange;default:1" json:"enableCardExchange"`
	StockLockMinutes          *int       `gorm:"column:stock_lock_minutes;default:15" json:"stockLockMinutes"`
	TenantId                  *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime                *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime                *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (StoreSetting) TableName() string { return "sys_store_setting" }

// Carousel mirrors sys_carousel.
type Carousel struct {
	Id         int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title      *string    `gorm:"column:title" json:"title"`
	Subtitle   *string    `gorm:"column:subtitle" json:"subtitle"`
	Info       *string    `gorm:"column:info" json:"info"`
	Image      *string    `gorm:"column:image" json:"image"`
	Link       *string    `gorm:"column:link" json:"link"`
	SortNumber *int       `gorm:"column:sort_number;default:0" json:"sortNumber"`
	Status     *int       `gorm:"column:status;default:1" json:"status"`
	TenantId   *int       `gorm:"column:tenant_id;default:2" json:"tenantId"`
	CreateTime *Timestamp `gorm:"column:create_time;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime *Timestamp `gorm:"column:update_time;default:CURRENT_TIMESTAMP" json:"updateTime"`
}

func (Carousel) TableName() string { return "sys_carousel" }
