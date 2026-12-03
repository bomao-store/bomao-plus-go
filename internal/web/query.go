package web

import (
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// BaseParam contains the pagination, ordering and time-range fields shared by
// every query DTO. Field names/tags stay compatible with the original API.
type BaseParam struct {
	Page            *int64  `form:"page" json:"page" query:"-"`
	Limit           *int64  `form:"limit" json:"limit" query:"-"`
	Sort            *string `form:"sort" json:"sort" query:"-"`
	Order           *string `form:"order" json:"order" query:"-"`
	CreateTimeStart *string `form:"createTimeStart" json:"createTimeStart" query:"ge" column:"create_time"`
	CreateTimeEnd   *string `form:"createTimeEnd" json:"createTimeEnd" query:"le" column:"create_time"`
}

func (p *BaseParam) PageNumber() int64 {
	if p.Page == nil || *p.Page <= 0 {
		return 1
	}
	return *p.Page
}

func (p *BaseParam) PageSize() int64 {
	if p.Limit == nil || *p.Limit <= 0 {
		return 10
	}
	return *p.Limit
}

// OrderItem mirrors MyBatis-Plus OrderItem.
type OrderItem struct {
	Column string
	Desc   bool
}

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)

func validIdentifier(s string) bool { return identifier.MatchString(s) }

// ToSnake converts a camelCase identifier to snake_case.
func ToSnake(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				prev := runes[i-1]
				nextLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
				prevLower := (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9')
				if prevLower || nextLower {
					b.WriteByte('_')
				}
			}
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ParseOrders parses the "sort"/"order" query parameters. A sort containing a
// comma or space is treated as a list of column/direction pairs, matching the
// original PageParam implementation.
func ParseOrders(sortValue, orderValue string) []OrderItem {
	sortValue = strings.TrimSpace(sortValue)
	if sortValue == "" {
		return nil
	}
	if strings.ContainsAny(sortValue, ", ") {
		var items []OrderItem
		for _, part := range strings.Split(sortValue, ",") {
			fields := strings.Fields(part)
			if len(fields) == 0 {
				continue
			}
			column := ToSnake(fields[0])
			if !identifier.MatchString(column) {
				continue
			}
			desc := len(fields) > 1 && strings.EqualFold(fields[len(fields)-1], OrderDescValue)
			items = append(items, OrderItem{Column: column, Desc: desc})
		}
		return items
	}
	column := ToSnake(sortValue)
	if !identifier.MatchString(column) {
		return nil
	}
	return []OrderItem{{Column: column, Desc: strings.EqualFold(strings.TrimSpace(orderValue), OrderDescValue)}}
}

// OrdersFromParam builds ordering from a BaseParam.
func OrdersFromParam(p *BaseParam) []OrderItem {
	if p == nil {
		return nil
	}
	return ParseOrders(ValString(p.Sort), ValString(p.Order))
}

func ValString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ApplyOrder applies ordering, falling back to defaultOrders when none was
// requested. Columns are validated before being interpolated.
func ApplyOrder(db *gorm.DB, orders []OrderItem, defaultOrders ...OrderItem) *gorm.DB {
	if len(orders) == 0 {
		orders = defaultOrders
	}
	for _, item := range orders {
		if !validIdentifier(item.Column) {
			continue
		}
		direction := "ASC"
		if item.Desc {
			direction = "DESC"
		}
		if strings.Contains(item.Column, ".") {
			db = db.Order(item.Column + " " + direction)
			continue
		}
		db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: item.Column}, Desc: item.Desc})
	}
	return db
}

// QualifyOrders prefixes each column with a table alias.
func QualifyOrders(orders []OrderItem, alias string) []OrderItem {
	result := make([]OrderItem, 0, len(orders))
	for _, item := range orders {
		if strings.Contains(item.Column, ".") {
			result = append(result, item)
			continue
		}
		result = append(result, OrderItem{Column: alias + "." + item.Column, Desc: item.Desc})
	}
	return result
}

// DefaultOrders is a small helper for readable defaults.
func DefaultOrders(column string, desc bool) []OrderItem {
	return []OrderItem{{Column: column, Desc: desc}}
}

// Paginate applies page/limit using the mybatis-plus defaults (1/10).
func Paginate(db *gorm.DB, p *BaseParam) *gorm.DB {
	page, size := p.PageNumber(), p.PageSize()
	return db.Offset(int((page - 1) * size)).Limit(int(size))
}

// ApplyFilters reflects over the `query` tags of a DTO and adds SQL
// conditions. It mimics PageParam#getWrapper and the XML relational queries.
func ApplyFilters(db *gorm.DB, filter any) *gorm.DB {
	if filter == nil {
		return db
	}
	v := reflect.ValueOf(filter)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return db
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return db
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := v.Field(i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			db = ApplyFilters(db, fv.Addr().Interface())
			continue
		}
		op := field.Tag.Get("query")
		if op == "" || op == "-" {
			continue
		}
		column := field.Tag.Get("column")
		if column == "" {
			column = ToSnake(field.Name)
		}
		if !validIdentifier(column) {
			continue
		}
		db = applyFilter(db, column, op, fv)
	}
	return db
}

// ApplyFiltersPrefixed is ApplyFilters with every column qualified by a table
// alias (needed by JOIN queries).
func ApplyFiltersPrefixed(db *gorm.DB, filter any, alias string) *gorm.DB {
	if filter == nil {
		return db
	}
	v := reflect.ValueOf(filter)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return db
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return db
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := v.Field(i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			db = ApplyFiltersPrefixed(db, fv.Addr().Interface(), alias)
			continue
		}
		op := field.Tag.Get("query")
		if op == "" || op == "-" {
			continue
		}
		column := field.Tag.Get("column")
		if column == "" {
			column = ToSnake(field.Name)
		}
		if !validIdentifier(column) {
			continue
		}
		if !strings.Contains(column, ".") {
			column = alias + "." + column
		}
		db = applyFilter(db, column, op, fv)
	}
	return db
}

func applyFilter(db *gorm.DB, column, op string, fv reflect.Value) *gorm.DB {
	fromPointer := false
	if fv.Kind() == reflect.Ptr {
		if fv.IsNil() {
			return db
		}
		fromPointer = true
		fv = fv.Elem()
	}
	if fv.Kind() == reflect.Slice || fv.Kind() == reflect.Array {
		if fv.Len() == 0 {
			return db
		}
	} else if fv.Kind() == reflect.String && fv.String() == "" {
		return db
	} else if !fromPointer && isZero(fv) && op != "is_null" && op != "is_not_null" {
		return db
	}

	quoted := quoteColumn(column)
	switch strings.ToLower(op) {
	case "eq":
		return db.Where(quoted+" = ?", fv.Interface())
	case "ne":
		return db.Where(quoted+" <> ?", fv.Interface())
	case "gt":
		return db.Where(quoted+" > ?", fv.Interface())
	case "ge":
		return db.Where(quoted+" >= ?", fv.Interface())
	case "lt":
		return db.Where(quoted+" < ?", fv.Interface())
	case "le":
		return db.Where(quoted+" <= ?", fv.Interface())
	case "like":
		return db.Where(quoted+" LIKE ?", "%"+fmt.Sprint(fv.Interface())+"%")
	case "not_like":
		return db.Where(quoted+" NOT LIKE ?", "%"+fmt.Sprint(fv.Interface())+"%")
	case "like_left": // suffix match: LIKE '%value'
		return db.Where(quoted+" LIKE ?", "%"+fmt.Sprint(fv.Interface()))
	case "like_right": // prefix match: LIKE 'value%'
		return db.Where(quoted+" LIKE ?", fmt.Sprint(fv.Interface())+"%")
	case "is_null":
		return db.Where(quoted + " IS NULL")
	case "is_not_null":
		return db.Where(quoted + " IS NOT NULL")
	case "in":
		return db.Where(quoted+" IN ?", fv.Interface())
	case "not_in":
		return db.Where(quoted+" NOT IN ?", fv.Interface())
	case "in_str":
		parts := strings.Split(fmt.Sprint(fv.Interface()), ",")
		if len(parts) == 0 {
			return db
		}
		return db.Where(quoted+" IN ?", parts)
	case "not_in_str":
		parts := strings.Split(fmt.Sprint(fv.Interface()), ",")
		if len(parts) == 0 {
			return db
		}
		return db.Where(quoted+" NOT IN ?", parts)
	default:
		return db
	}
}

func quoteColumn(column string) string {
	parts := strings.Split(column, ".")
	for i, part := range parts {
		parts[i] = "`" + part + "`"
	}
	return strings.Join(parts, ".")
}

func isZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface:
		return v.IsNil()
	}
	return v.IsZero()
}

// ApplyQuery is the common combination used by list endpoints.
func ApplyQuery(db *gorm.DB, p *BaseParam, filter any, defaults ...OrderItem) *gorm.DB {
	db = ApplyFilters(db, filter)
	return ApplyOrder(db, OrdersFromParam(p), defaults...)
}

// SortRecords sorts in-memory records by the parsed order (used by list
// endpoints that do not let the database apply the order).
func SortRecords[T any](records []T, orders []OrderItem, key func(*T, string) (string, bool)) []T {
	if len(records) < 2 || len(orders) == 0 {
		return records
	}
	sort.SliceStable(records, func(i, j int) bool {
		for _, o := range orders {
			vi, okI := key(&records[i], o.Column)
			vj, okJ := key(&records[j], o.Column)
			if !okI || !okJ || vi == vj {
				continue
			}
			if o.Desc {
				return vi > vj
			}
			return vi < vj
		}
		return false
	})
	return records
}

func ParseInt64(s string) (int64, bool) {
	v, err := strconv.ParseInt(s, 10, 64)
	return v, err == nil
}
