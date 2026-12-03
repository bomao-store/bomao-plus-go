package web

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// Result is the API envelope. Fields are omitted when empty to reproduce the
// Jackson @JsonInclude(NON_NULL) behaviour of the original ApiResult.
type Result struct {
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// MarshalJSON renders decimals as JSON numbers. shopspring/decimal marshals as
// a quoted string by default, while Jackson serializes BigDecimal as a number;
// the frontend contract depends on the latter.
func (r Result) MarshalJSON() ([]byte, error) {
	type alias struct {
		Code    int    `json:"code"`
		Message string `json:"message,omitempty"`
		Data    any    `json:"data,omitempty"`
		Error   string `json:"error,omitempty"`
	}
	data := nilIfTypedNil(r.Data)
	if data != nil {
		data = normalizeJSONValue(reflect.ValueOf(data))
	}
	return json.Marshal(alias{Code: r.Code, Message: r.Message, Data: data, Error: r.Error})
}

var decimalType = reflect.TypeOf(decimal.Decimal{})
var jsonMarshalerType = reflect.TypeOf((*json.Marshaler)(nil)).Elem()

func normalizeJSONValue(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	if v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		return normalizeJSONValue(v.Elem())
	}
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		if v.Elem().Type() == decimalType {
			return json.Number(v.Elem().Interface().(decimal.Decimal).StringFixed(2))
		}
		// Timestamp/DateOnly/LocalDateTime keep their custom marshalers.
		if v.Type().Implements(jsonMarshalerType) {
			return v.Interface()
		}
		return normalizeJSONValue(v.Elem())
	}
	if v.Type() == decimalType {
		return json.Number(v.Interface().(decimal.Decimal).StringFixed(2))
	}
	if v.Type().Implements(jsonMarshalerType) {
		return v.Interface()
	}
	switch v.Kind() {
	case reflect.Struct:
		result := make(map[string]any, v.NumField())
		t := v.Type()
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			if field.PkgPath != "" {
				continue
			}
			tag := field.Tag.Get("json")
			name := strings.Split(tag, ",")[0]
			if name == "-" {
				continue
			}
			if name == "" {
				name = field.Name
			}
			if name == "password" {
				continue
			}
			fv := v.Field(i)
			if strings.Contains(tag, ",omitempty") && fv.IsZero() {
				continue
			}
			if strings.Contains(tag, ",string") {
				cv := fv
				if cv.Kind() == reflect.Ptr {
					if cv.IsNil() {
						continue
					}
					cv = cv.Elem()
				}
				switch cv.Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					result[name] = strconv.FormatInt(cv.Int(), 10)
					continue
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
					result[name] = strconv.FormatUint(cv.Uint(), 10)
					continue
				}
			}
			result[name] = normalizeJSONValue(fv)
		}
		return result
	case reflect.Map:
		if v.IsNil() {
			return nil
		}
		result := make(map[string]any, v.Len())
		iter := v.MapRange()
		for iter.Next() {
			key := iter.Key()
			result[toString(key)] = normalizeJSONValue(iter.Value())
		}
		return result
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return nil
		}
		if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
			return string(v.Bytes())
		}
		result := make([]any, v.Len())
		for i := 0; i < v.Len(); i++ {
			result[i] = normalizeJSONValue(v.Index(i))
		}
		return result
	case reflect.String:
		return v.String()
	case reflect.Bool:
		return v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	}
	return v.Interface()
}

func toString(v reflect.Value) string {
	if v.Kind() == reflect.String {
		return v.String()
	}
	if stringer, ok := v.Interface().(fmt.Stringer); ok {
		return stringer.String()
	}
	return fmt.Sprint(v.Interface())
}

// nilIfTypedNil converts a typed nil pointer/slice/map to an untyped nil so
// that the json omitempty tag behaves like Jackson's NON_NULL.
func nilIfTypedNil(value any) any {
	if value == nil {
		return nil
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if rv.IsNil() {
			return nil
		}
	}
	return value
}

func OK(data any) Result {
	return Result{Code: ResultOKCode, Message: ResultOKMsg, Data: nilIfTypedNil(data)}
}

func OKMsg(message string, data any) Result {
	return Result{Code: ResultOKCode, Message: message, Data: nilIfTypedNil(data)}
}

func OKEmpty() Result {
	return Result{Code: ResultOKCode, Message: ResultOKMsg}
}

func Fail(message string) Result {
	return Result{Code: ResultErrorCode, Message: message}
}

func FailData(message string, data any) Result {
	return Result{Code: ResultErrorCode, Message: message, Data: nilIfTypedNil(data)}
}

func FailCode(code int, message string) Result {
	return Result{Code: code, Message: message}
}

func (r Result) WithError(err string) Result {
	r.Error = err
	return r
}

// PageResult is the pagination envelope used by every list endpoint.
type PageResult struct {
	List  any   `json:"list"`
	Count int64 `json:"count"`
}

func Page(list any, count int64) PageResult {
	return PageResult{List: list, Count: count}
}
