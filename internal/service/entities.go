package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// EntitySpec describes a table for the metadata-driven CRUD handlers. The
// generated Java controllers are almost all MyBatis-Plus CRUD wrappers, so one
// carefully tested engine replaces dozens of hand-written handlers.
type EntitySpec struct {
	Table       string
	New         func() any
	Type        reflect.Type
	PKColumn    string
	PKJSON      string
	SoftDelete  bool
	Tenant      bool
	DefaultSort []web.OrderItem
	// IgnoreTenantQuery disables the automatic tenant predicate for tables
	// that the Java interceptor ignores.
	IgnoreTenantQuery bool
}

func spec[T any](table, pkColumn, pkJSON string, softDelete, tenant bool, defaults ...web.OrderItem) EntitySpec {
	var zero T
	return EntitySpec{
		Table:       table,
		New:         func() any { return new(T) },
		Type:        reflect.TypeOf(zero),
		PKColumn:    pkColumn,
		PKJSON:      pkJSON,
		SoftDelete:  softDelete,
		Tenant:      tenant,
		DefaultSort: defaults,
	}
}

var entitySpecs = map[string]EntitySpec{
	"sys_user":                spec[model.User]("sys_user", "user_id", "userId", true, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_role":                spec[model.Role]("sys_role", "role_id", "roleId", true, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_menu":                spec[model.Menu]("sys_menu", "menu_id", "menuId", true, true, web.OrderItem{Column: "sort_number", Desc: false}),
	"sys_organization":        spec[model.Organization]("sys_organization", "organization_id", "organizationId", true, true, web.OrderItem{Column: "sort_number", Desc: false}),
	"sys_dictionary":          spec[model.Dictionary]("sys_dictionary", "dict_id", "dictId", true, false, web.OrderItem{Column: "sort_number", Desc: false}),
	"sys_dictionary_data":     spec[model.DictionaryData]("sys_dictionary_data", "dict_data_id", "dictDataId", true, false, web.OrderItem{Column: "sort_number", Desc: false}),
	"sys_user_role":           spec[model.UserRole]("sys_user_role", "id", "id", false, true),
	"sys_role_menu":           spec[model.RoleMenu]("sys_role_menu", "id", "id", false, true),
	"sys_login_record":        spec[model.LoginRecord]("sys_login_record", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_operation_record":    spec[model.OperationRecord]("sys_operation_record", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_email_record":        spec[model.EmailRecord]("sys_email_record", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_file_record":         spec[model.FileRecord]("sys_file_record", "id", "id", true, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_user_file":           spec[model.UserFile]("sys_user_file", "id", "id", true, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_tenant":              spec[model.Tenant]("sys_tenant", "tenant_id", "tenantId", true, false),
	"sys_member":              spec[model.Member]("sys_member", "id", "id", true, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_member_relation":     spec[model.MemberRelation]("sys_member_relation", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_rebate_record":       spec[model.RebateRecord]("sys_rebate_record", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_withdraw_record":     spec[model.WithdrawRecord]("sys_withdraw_record", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_orders":              spec[model.Orders]("sys_orders", "order_id", "orderId", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_recharge_record":     spec[model.RechargeRecord]("sys_recharge_record", "recharge_id", "rechargeId", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_agent_orders":        spec[model.AgentOrders]("sys_agent_orders", "agent_order_id", "agentOrderId", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_money_record":        spec[model.MoneyRecord]("sys_money_record", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_agent_package":       spec[model.AgentPackage]("sys_agent_package", "agent_id", "agentId", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_coupon":              spec[model.Coupon]("sys_coupon", "coupon_id", "couponId", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_product_agent_price": spec[model.ProductAgentPrice]("sys_product_agent_price", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_voucher":             spec[model.Voucher]("sys_voucher", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_card_secret":         spec[model.CardSecret]("sys_card_secret", "card_secret_id", "cardSecretId", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_classify":            spec[model.Classify]("sys_classify", "classify_id", "classifyId", false, true, web.OrderItem{Column: "sort_order", Desc: false}),
	"sys_product":             spec[model.Product]("sys_product", "product_id", "productId", false, true, web.OrderItem{Column: "sort_order", Desc: false}),
	"sys_article":             spec[model.Article]("sys_article", "id", "id", false, true, web.OrderItem{Column: "create_time", Desc: true}),
	"sys_article_category":    spec[model.ArticleCategory]("sys_article_category", "id", "id", false, true, web.OrderItem{Column: "sort_number", Desc: false}),
	"sys_pay_config":          spec[model.PayConfig]("sys_pay_config", "id", "id", false, true, web.OrderItem{Column: "sort_number", Desc: false}),
	"sys_store_setting":       spec[model.StoreSetting]("sys_store_setting", "id", "id", false, true),
	"sys_carousel":            spec[model.Carousel]("sys_carousel", "id", "id", false, true, web.OrderItem{Column: "sort_number", Desc: false}, web.OrderItem{Column: "id", Desc: false}),
}

func (s *Service) EntitySpec(table string) (EntitySpec, error) {
	spec, ok := entitySpecs[table]
	if !ok {
		return EntitySpec{}, fmt.Errorf("unknown entity %s", table)
	}
	return spec, nil
}

func (s *Service) entityDB(c *gin.Context, spec EntitySpec) *gorm.DB {
	db := s.Store.DB.Table(spec.Table)
	if spec.SoftDelete {
		db = db.Where("deleted = 0")
	}
	if spec.Tenant && !spec.IgnoreTenantQuery {
		db = db.Where("tenant_id = ?", web.TenantOrDefault(c, s.Cfg.App.DefaultTenantID))
	}
	return db
}

// EntityPage implements the page endpoints.
func (s *Service) EntityPage(c *gin.Context, table string, params web.BaseParam) (web.PageResult, error) {
	return s.EntityPageWith(c, table, params, nil)
}

// EntityPageWith is EntityPage with an extra query customizer, used by the
// member-owned my-page endpoints.
func (s *Service) EntityPageWith(c *gin.Context, table string, params web.BaseParam,
	customize func(*gorm.DB) *gorm.DB) (web.PageResult, error) {
	spec, err := s.EntitySpec(table)
	if err != nil {
		return web.PageResult{}, err
	}
	base := s.entityDB(c, spec)
	base, err = applyQueryParams(base, c, spec)
	if err != nil {
		return web.PageResult{}, err
	}
	if customize != nil {
		base = customize(base)
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return web.PageResult{}, err
	}
	orders := web.OrdersFromParam(&params)
	q := base.Session(&gorm.Session{})
	q = web.ApplyOrder(q, orders, spec.DefaultSort...)
	q = web.Paginate(q, &params)
	listPtr := reflect.New(reflect.SliceOf(spec.Type))
	if err := q.Find(listPtr.Interface()).Error; err != nil {
		return web.PageResult{}, err
	}
	listValue := listPtr.Elem()
	if listValue.IsNil() {
		listValue.Set(reflect.MakeSlice(listValue.Type(), 0, 0))
	}
	return web.PageResult{List: listValue.Interface(), Count: total}, nil
}

// EntityList implements the list endpoints.
func (s *Service) EntityList(c *gin.Context, table string, params web.BaseParam) (any, error) {
	spec, err := s.EntitySpec(table)
	if err != nil {
		return nil, err
	}
	base := s.entityDB(c, spec)
	base, err = applyQueryParams(base, c, spec)
	if err != nil {
		return nil, err
	}
	q := base.Session(&gorm.Session{})
	q = web.ApplyOrder(q, web.OrdersFromParam(&params), spec.DefaultSort...)
	listPtr := reflect.New(reflect.SliceOf(spec.Type))
	if err := q.Find(listPtr.Interface()).Error; err != nil {
		return nil, err
	}
	listValue := listPtr.Elem()
	if listValue.IsNil() {
		listValue.Set(reflect.MakeSlice(listValue.Type(), 0, 0))
	}
	return listValue.Interface(), nil
}

// EntityGet implements the get-by-id endpoints.
func (s *Service) EntityGet(c *gin.Context, table string, id string) (any, error) {
	spec, err := s.EntitySpec(table)
	if err != nil {
		return nil, err
	}
	value := spec.New()
	q := s.entityDB(c, spec).Where(spec.PKColumn+" = ?", id)
	if err := q.Take(value).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return value, nil
}

// EntityAdd inserts a row. Tenant-scoped tables get tenant_id automatically,
// matching the MyBatis tenant interceptor.
func (s *Service) EntityAdd(c *gin.Context, table string) (any, error) {
	spec, err := s.EntitySpec(table)
	if err != nil {
		return nil, err
	}
	value := spec.New()
	raw, err := web.BindJSON(c, value)
	if err != nil {
		return nil, web.NewBusiness("参数格式错误")
	}
	_ = raw
	if spec.Tenant {
		setJSONField(value, "TenantId", web.TenantOrDefault(c, s.Cfg.App.DefaultTenantID))
	}
	setTimestampIfZero(value, "CreateTime")
	setTimestampIfZero(value, "UpdateTime")
	if err := s.Store.DB.Table(spec.Table).Create(value).Error; err != nil {
		return nil, err
	}
	return value, nil
}

// EntityUpdate implements updateById. Present non-null JSON keys are written,
// absent/null keys are ignored, matching MyBatis-Plus's NOT_NULL strategy.
func (s *Service) EntityUpdate(c *gin.Context, table string) (any, error) {
	spec, err := s.EntitySpec(table)
	if err != nil {
		return nil, err
	}
	value := spec.New()
	raw, err := web.BindJSON(c, value)
	if err != nil {
		return nil, web.NewBusiness("参数格式错误")
	}
	pk, err := pkValue(value, spec.PKJSON)
	if err != nil || pk == "" {
		return nil, web.NewBusiness("缺少主键")
	}
	updates, err := web.UpdateMap(value, raw)
	if err != nil {
		return nil, err
	}
	if len(updates) == 0 {
		return s.EntityGet(c, table, pk)
	}
	updates["update_time"] = time.Now().In(model.Location())
	q := s.Store.DB.Table(spec.Table).Where(spec.PKColumn+" = ?", pk)
	if spec.SoftDelete {
		q = q.Where("deleted = 0")
	}
	if spec.Tenant && !spec.IgnoreTenantQuery {
		q = q.Where("tenant_id = ?", web.TenantOrDefault(c, s.Cfg.App.DefaultTenantID))
	}
	if err := q.Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.EntityGet(c, table, pk)
}

// EntityRemove implements removeById.
func (s *Service) EntityRemove(c *gin.Context, table, id string) error {
	spec, err := s.EntitySpec(table)
	if err != nil {
		return err
	}
	q := s.Store.DB.Table(spec.Table).Where(spec.PKColumn+" = ?", id)
	if spec.Tenant && !spec.IgnoreTenantQuery {
		q = q.Where("tenant_id = ?", web.TenantOrDefault(c, s.Cfg.App.DefaultTenantID))
	}
	if spec.SoftDelete {
		return q.Update("deleted", 1).Error
	}
	return q.Delete(nil).Error
}

// EntityBatchAdd creates every item in the request array.
func (s *Service) EntityBatchAdd(c *gin.Context, table string) (any, error) {
	spec, err := s.EntitySpec(table)
	if err != nil {
		return nil, err
	}
	slicePtr := reflect.New(reflect.SliceOf(spec.Type))
	if err := c.ShouldBindJSON(slicePtr.Interface()); err != nil {
		return nil, web.NewBusiness("参数格式错误")
	}
	tenant := web.TenantOrDefault(c, s.Cfg.App.DefaultTenantID)
	slice := slicePtr.Elem()
	for i := 0; i < slice.Len(); i++ {
		item := slice.Index(i).Addr().Interface()
		if spec.Tenant {
			setJSONField(item, "TenantId", tenant)
		}
		setTimestampIfZero(item, "CreateTime")
		setTimestampIfZero(item, "UpdateTime")
	}
	if err := s.Store.DB.Table(spec.Table).Create(slicePtr.Interface()).Error; err != nil {
		return nil, err
	}
	return slicePtr.Elem().Interface(), nil
}

// EntityBatchUpdate applies BatchParam {ids, data} to all rows.
func (s *Service) EntityBatchUpdate(c *gin.Context, table string) error {
	spec, err := s.EntitySpec(table)
	if err != nil {
		return err
	}
	var body struct {
		Ids  []jsonNumber   `json:"ids"`
		Data map[string]any `json:"data"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		return web.NewBusiness("参数格式错误")
	}
	if len(body.Ids) == 0 || len(body.Data) == 0 {
		return web.NewBusiness("参数不能为空")
	}
	ids := make([]any, 0, len(body.Ids))
	for _, id := range body.Ids {
		ids = append(ids, id.value)
	}
	q := s.Store.DB.Table(spec.Table).Where(spec.PKColumn+" IN ?", ids)
	if spec.SoftDelete {
		q = q.Where("deleted = 0")
	}
	if spec.Tenant && !spec.IgnoreTenantQuery {
		q = q.Where("tenant_id = ?", web.TenantOrDefault(c, s.Cfg.App.DefaultTenantID))
	}
	dataBytes, err := json.Marshal(body.Data)
	if err != nil {
		return web.NewBusiness("参数格式错误")
	}
	var dataRaw map[string]json.RawMessage
	if err := json.Unmarshal(dataBytes, &dataRaw); err != nil {
		return web.NewBusiness("参数格式错误")
	}
	updates, err := web.UpdateMapForType(spec.New(), dataRaw)
	if err != nil {
		return web.NewBusiness("参数格式错误")
	}
	delete(updates, spec.PKColumn)
	updates["update_time"] = time.Now().In(model.Location())
	return q.Updates(updates).Error
}

// EntityBatchRemove deletes many rows by primary key.
func (s *Service) EntityBatchRemove(c *gin.Context, table string) error {
	spec, err := s.EntitySpec(table)
	if err != nil {
		return err
	}
	bodyBytes, readErr := c.GetRawData()
	if readErr != nil {
		return web.NewBusiness("参数格式错误")
	}
	var idsRaw []jsonNumber
	if err := json.Unmarshal(bodyBytes, &idsRaw); err != nil {
		var body struct {
			Ids []jsonNumber `json:"ids"`
		}
		if err2 := json.Unmarshal(bodyBytes, &body); err2 != nil {
			return web.NewBusiness("参数格式错误")
		}
		idsRaw = body.Ids
	}
	if len(idsRaw) == 0 {
		return web.NewBusiness("参数不能为空")
	}
	ids := make([]any, 0, len(idsRaw))
	for _, id := range idsRaw {
		ids = append(ids, id.value)
	}
	q := s.Store.DB.Table(spec.Table).Where(spec.PKColumn+" IN ?", ids)
	if spec.Tenant && !spec.IgnoreTenantQuery {
		q = q.Where("tenant_id = ?", web.TenantOrDefault(c, s.Cfg.App.DefaultTenantID))
	}
	if spec.SoftDelete {
		return q.Update("deleted", 1).Error
	}
	return q.Delete(nil).Error
}

// jsonNumber accepts either a JSON number or a quoted number/string.
type jsonNumber struct {
	value any
}

func (n *jsonNumber) UnmarshalJSON(data []byte) error {
	text := strings.TrimSpace(string(data))
	if text == "null" {
		n.value = nil
		return nil
	}
	if strings.HasPrefix(text, `"`) && strings.HasSuffix(text, `"`) {
		n.value = strings.Trim(text, `"`)
		return nil
	}
	if v, err := strconv.ParseInt(text, 10, 64); err == nil {
		n.value = v
		return nil
	}
	if v, err := strconv.ParseFloat(text, 64); err == nil {
		n.value = v
		return nil
	}
	n.value = text
	return nil
}

func pkValue(value any, jsonName string) (string, error) {
	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return "", errors.New("nil")
		}
		rv = rv.Elem()
	}
	field := rv.FieldByName(strings.ToUpper(jsonName[:1]) + jsonName[1:])
	if !field.IsValid() {
		return "", fmt.Errorf("field %s not found", jsonName)
	}
	switch field.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if field.Int() == 0 {
			return "", nil
		}
		return strconv.FormatInt(field.Int(), 10), nil
	case reflect.String:
		return field.String(), nil
	}
	return "", fmt.Errorf("unsupported primary key type %s", field.Kind())
}

func setJSONField(value any, fieldName string, newValue any) {
	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	field := rv.FieldByName(fieldName)
	if !field.IsValid() || !field.CanSet() {
		return
	}
	if field.Kind() == reflect.Ptr {
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}
		field = field.Elem()
	}
	v := reflect.ValueOf(newValue)
	if v.Type().ConvertibleTo(field.Type()) {
		field.Set(v.Convert(field.Type()))
	}
}

func setTimestampIfZero(value any, fieldName string) {
	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	field := rv.FieldByName(fieldName)
	if !field.IsValid() || !field.CanSet() || field.Kind() != reflect.Ptr || !field.IsNil() {
		return
	}
	if field.Type() == reflect.TypeOf(&model.Timestamp{}) {
		field.Set(reflect.ValueOf(model.Now()))
	}
}

// applyQueryParams converts query parameters into filters. String fields use
// LIKE by default; numeric/date/boolean fields use equality, matching the
// default QueryType.LIKE plus the overwhelmingly common @QueryField(EQ).
func applyQueryParams(db *gorm.DB, c *gin.Context, spec EntitySpec) (*gorm.DB, error) {
	query := c.Request.URL.Query()
	if start := strings.TrimSpace(c.Query("createTimeStart")); start != "" {
		db = db.Where("create_time >= ?", start)
	}
	if end := strings.TrimSpace(c.Query("createTimeEnd")); end != "" {
		db = db.Where("create_time <= ?", end)
	}
	meta := structColumns(spec.Type)
	for key, values := range query {
		if len(values) == 0 {
			continue
		}
		switch key {
		case "page", "limit", "sort", "order", "createTimeStart", "createTimeEnd":
			continue
		}
		value := strings.TrimSpace(values[0])
		if value == "" {
			continue
		}
		entry, ok := meta[key]
		if !ok {
			continue
		}
		column := "`" + entry.column + "`"
		switch entry.kind {
		case "string":
			db = db.Where(column+" LIKE ?", "%"+value+"%")
		case "int", "int64", "float", "bool", "date":
			db = db.Where(column+" = ?", value)
		}
	}
	return db, nil
}

// structColumns maps JSON query names to columns and coarse types.
func structColumns(t reflect.Type) map[string]struct {
	column string
	kind   string
} {
	result := map[string]struct {
		column string
		kind   string
	}{}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		gormTag := field.Tag.Get("gorm")
		if strings.HasPrefix(gormTag, "-") || strings.Contains(gormTag, "->") {
			continue
		}
		jsonName := strings.Split(field.Tag.Get("json"), ",")[0]
		if jsonName == "" || jsonName == "-" {
			jsonName = strings.ToLower(field.Name[:1]) + field.Name[1:]
		}
		column := web.ToSnake(field.Name)
		for _, part := range strings.Split(gormTag, ";") {
			if strings.HasPrefix(part, "column:") {
				column = strings.TrimPrefix(part, "column:")
			}
		}
		kind := "string"
		ft := field.Type
		for ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}
		switch ft.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			kind = "int64"
		case reflect.Float32, reflect.Float64:
			kind = "float"
		case reflect.Bool:
			kind = "bool"
		case reflect.Struct:
			if ft == reflect.TypeOf(model.Timestamp{}) || ft == reflect.TypeOf(model.DateOnly{}) ||
				ft == reflect.TypeOf(model.LocalDateTime{}) {
				kind = "date"
			}
		}
		result[jsonName] = struct {
			column string
			kind   string
		}{column: column, kind: kind}
	}
	result["createTimeStart"] = struct {
		column string
		kind   string
	}{column: "create_time", kind: "date"}
	result["createTimeEnd"] = struct {
		column string
		kind   string
	}{column: "create_time", kind: "date"}
	return result
}
