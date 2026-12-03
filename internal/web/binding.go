package web

import (
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// MaxJSONBody is the maximum accepted JSON body size.
const MaxJSONBody = 40 << 20

// BindJSON decodes the request body into dst and reports which JSON keys were
// present. Presence matters because the Java API applies non-null semantics
// (explicit zero/empty values are persisted, absent values are not).
func BindJSON(c *gin.Context, dst any) (map[string]json.RawMessage, error) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, MaxJSONBody))
	if err != nil {
		return nil, err
	}
	raw := map[string]json.RawMessage{}
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "{") {
		if err := json.Unmarshal(body, &raw); err != nil {
			return nil, err
		}
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return nil, err
	}
	return raw, nil
}

type fieldMeta struct {
	index    []int
	jsonName string
	column   string
	primary  bool
}

var metaCache sync.Map // reflect.Type -> map[string]fieldMeta

func structMeta(t reflect.Type) map[string]fieldMeta {
	if cached, ok := metaCache.Load(t); ok {
		return cached.(map[string]fieldMeta)
	}
	result := map[string]fieldMeta{}
	var walk func(reflect.Type, []int)
	walk = func(rt reflect.Type, prefix []int) {
		for i := 0; i < rt.NumField(); i++ {
			field := rt.Field(i)
			index := append(append([]int{}, prefix...), i)
			if field.Anonymous && field.Type.Kind() == reflect.Struct {
				walk(field.Type, index)
				continue
			}
			if field.PkgPath != "" { // unexported
				continue
			}
			gormTag := field.Tag.Get("gorm")
			if strings.HasPrefix(gormTag, "-") || strings.Contains(gormTag, "->") {
				continue
			}
			jsonTag := field.Tag.Get("json")
			if jsonTag == "-" {
				continue
			}
			jsonName := strings.Split(jsonTag, ",")[0]
			if jsonName == "" {
				jsonName = field.Name
			}
			column := ""
			primary := false
			for _, part := range strings.Split(gormTag, ";") {
				if strings.HasPrefix(part, "column:") {
					column = strings.TrimPrefix(part, "column:")
				}
				if part == "primaryKey" {
					primary = true
				}
			}
			if column == "" {
				column = ToSnake(field.Name)
			}
			result[jsonName] = fieldMeta{index: index, jsonName: jsonName, column: column, primary: primary}
		}
	}
	walk(t, nil)
	metaCache.Store(t, result)
	return result
}

// UpdateMap converts the present JSON keys into a column->value map suitable
// for GORM's Updates. Null values and primary keys are skipped, matching
// MyBatis-Plus updateById's NOT_NULL strategy.
func UpdateMap(modelInstance any, raw map[string]json.RawMessage) (map[string]any, error) {
	v := reflect.ValueOf(modelInstance)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return nil, nil
	}
	v = v.Elem()
	meta := structMeta(v.Type())
	result := make(map[string]any, len(raw))
	for key, value := range raw {
		fm, ok := meta[key]
		if !ok || fm.primary {
			continue
		}
		if len(value) == 0 || string(value) == "null" {
			continue
		}
		field := v.FieldByIndex(fm.index)
		target := reflect.New(field.Type())
		if err := json.Unmarshal(value, target.Interface()); err != nil {
			return nil, err
		}
		decoded := target.Elem()
		if decoded.Kind() == reflect.Ptr {
			if decoded.IsNil() {
				continue
			}
			decoded = decoded.Elem()
		}
		result[fm.column] = decoded.Interface()
	}
	return result, nil
}

// UpdateMapForType is UpdateMap for a zero model instance.
func UpdateMapForType(model any, raw map[string]json.RawMessage) (map[string]any, error) {
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return UpdateMap(reflect.New(t).Interface(), raw)
}

// NormalizeStrings trims query values and treats blank strings as absent.
func NormalizeStrings(dst any) {
	v := reflect.ValueOf(dst)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := v.Field(i)
		if !field.CanSet() {
			continue
		}
		if t.Field(i).Anonymous && field.Kind() == reflect.Struct {
			NormalizeStrings(field.Addr().Interface())
			continue
		}
		if field.Kind() == reflect.String {
			field.SetString(strings.TrimSpace(field.String()))
		}
	}
}

// QueryValue returns a query parameter, treating an empty string as absent.
func QueryValue(c *gin.Context, name string) (string, bool) {
	v, ok := c.GetQuery(name)
	if !ok || strings.TrimSpace(v) == "" {
		return "", false
	}
	return v, true
}
