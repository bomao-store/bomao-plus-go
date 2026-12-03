package payment

import (
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// md5Hex reproduces Hutool SecureUtil.md5 / Spring DigestUtils.md5DigestAsHex:
// lowercase hexadecimal MD5 of the UTF-8 bytes.
func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// canonicalSorted builds "k1=v1&k2=v2" with keys sorted in ASCII order. The
// skip function decides which values are omitted; Java's helpers use either
// StringUtils.isBlank (EpaymentUtil) or ObjectUtils.isEmpty (Epusdt/Xunhu).
func canonicalSorted(params map[string]string, skip func(string) bool) string {
	var b strings.Builder
	first := true
	for _, key := range sortedKeys(params) {
		value := params[key]
		if skip != nil && skip(value) {
			continue
		}
		if !first {
			b.WriteByte('&')
		}
		first = false
		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString(value)
	}
	return b.String()
}

func skipBlank(v string) bool { return strings.TrimSpace(v) == "" }
func skipEmpty(v string) bool { return v == "" }

// signMD5Sorted implements the common "sorted params + app secret, MD5"
// pattern used by epay, epusdt, tokenpay and xunhupay.
func signMD5Sorted(params map[string]string, secret string, skip func(string) bool) string {
	return md5Hex(canonicalSorted(params, skip) + secret)
}

// jsonNumberString mimics Jackson's Map<String,Object> value rendering:
// integral JSON numbers stay integral, decimal/exponent numbers are parsed as
// Double and rendered with Java Double.toString semantics.
func jsonNumberString(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.ContainsAny(s, ".eE") {
		return s
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return s
	}
	return javaDoubleString(f)
}

// javaDoubleString approximates java.lang.Double.toString, which is what
// Jackson uses after it deserializes a JSON floating point value into a Map.
func javaDoubleString(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}
	if f == 0 {
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}

	abs := math.Abs(f)
	if abs >= 1e-3 && abs < 1e7 {
		s := strconv.FormatFloat(f, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}

	s := strconv.FormatFloat(f, 'e', -1, 64) // e.g. 1e+19, 1.234e-05
	parts := strings.SplitN(s, "e", 2)
	mantissa := parts[0]
	if !strings.Contains(mantissa, ".") {
		mantissa += ".0"
	}
	exponent := parts[1]
	negative := strings.HasPrefix(exponent, "-")
	exponent = strings.TrimPrefix(exponent, "+")
	exponent = strings.TrimPrefix(exponent, "-")
	exponent = strings.TrimLeft(exponent, "0")
	if exponent == "" {
		exponent = "0"
	}
	if negative {
		exponent = "-" + exponent
	}
	return mantissa + "E" + exponent
}

// scalarString renders a decoded JSON scalar. Strings are kept verbatim.
func scalarString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		return x.String()
	case float64:
		return javaDoubleString(x)
	case float32:
		return javaDoubleString(float64(x))
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

// javaMapNumberString reproduces Jackson reading a JSON number into a
// Map<String,Object> and calling toString() on the value: integral tokens stay
// Integer/Long, while decimal or exponent tokens become Double.
func javaMapNumberString(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", false
	}
	if !strings.ContainsAny(s, ".eE") {
		i, ok := new(big.Int).SetString(s, 10)
		if !ok {
			return "", false
		}
		return i.String(), true
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return "", false
	}
	return javaDoubleString(f), true
}

// javaMapIntegerString reproduces Jackson binding a JSON value to Java
// Integer and rendering it in a Map: integral values are canonical integers,
// floating values are truncated.
func javaMapIntegerString(v any) (string, bool) {
	switch x := v.(type) {
	case json.Number:
		s := x.String()
		if !strings.ContainsAny(s, ".eE") {
			i, ok := new(big.Int).SetString(s, 10)
			if !ok {
				return "", false
			}
			return i.String(), true
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return "", false
		}
		return strconv.FormatInt(int64(f), 10), true
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return "", false
		}
		if i, ok := new(big.Int).SetString(s, 10); ok {
			return i.String(), true
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return "", false
		}
		return strconv.FormatInt(int64(f), 10), true
	default:
		return "", false
	}
}

// jsonScalarText returns the raw text of a JSON scalar that Java would bind to
// String or BigDecimal.
func jsonScalarText(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case json.Number:
		return x.String(), true
	default:
		return "", false
	}
}

// epusdtCallbackAmountString mirrors the callback service's
//
//	amount.setScale(2, HALF_UP).stripTrailingZeros()
//
// followed by Jackson serialize + Map conversion in EpusdtPayment.createSign.
// The stripped BigDecimal is written in scientific notation when it has a
// negative scale (for example 10.00 -> 1E+1), which Jackson reads back as a
// Double ("10.0"). Values like 123.00 stay integral in JSON and therefore
// remain "123".
func epusdtCallbackAmountString(v any) (string, error) {
	raw, ok := jsonScalarText(v)
	if !ok || strings.TrimSpace(raw) == "" {
		return "", fmt.Errorf("payment: epusdt callback has no amount")
	}
	d, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return "", fmt.Errorf("payment: epusdt callback amount %q: %w", raw, err)
	}
	d = d.Round(2)
	if d.IsZero() {
		return "0", nil
	}
	s := d.String() // shopspring removes trailing fractional zeros
	if d.IsInteger() {
		// BigDecimal.stripTrailingZeros produces a negative scale when the
		// integer ends in zero, and Jackson then reads it back as a Double.
		if strings.HasSuffix(s, "0") {
			f, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return "", fmt.Errorf("payment: epusdt callback amount %q: %w", raw, err)
			}
			return javaDoubleString(f), nil
		}
		return s, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return "", fmt.Errorf("payment: epusdt callback amount %q: %w", raw, err)
	}
	return javaDoubleString(f), nil
}

// tokenPayCanonicalValue reproduces TokenPayPayment.generateSignature:
// TreeMap entries are joined with key=value even when the value is null/empty.
func tokenPayCanonicalValue(v any) string {
	if v == nil {
		return "null"
	}
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return jsonNumberString(x.String())
	case float64:
		return javaDoubleString(x)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

// normalizeDecimalString mirrors BigDecimal(...).setScale(2, HALF_UP)
// .stripTrailingZeros().toPlainString().
func normalizeDecimalString(raw string) (string, decimal.Decimal, error) {
	d, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return "", decimal.Zero, fmt.Errorf("payment: invalid amount %q: %w", raw, err)
	}
	d = d.Round(2)
	return d.String(), d, nil
}

// fixedTwoDecimal mirrors new BigDecimal(price).setScale(2, HALF_UP): the
// result keeps exactly two fractional digits.
func fixedTwoDecimal(raw string) (string, error) {
	d, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return "", fmt.Errorf("payment: invalid amount %q: %w", raw, err)
	}
	return d.Round(2).StringFixed(2), nil
}

// statusIsPaid compares a JSON/string status with the provider's paid code.
// Numeric forms such as 2 and 2.0 are treated as equal.
func statusIsPaid(v any, paidCode string) bool {
	if v == nil {
		return false
	}
	status := scalarString(v)
	if status == paidCode {
		return true
	}
	a, errA := decimal.NewFromString(status)
	b, errB := decimal.NewFromString(paidCode)
	return errA == nil && errB == nil && a.Equal(b)
}

// secureEqualFold compares signatures without leaking their contents through
// timing. MD5 digests are conventionally lowercase, but accepting either case
// matches the leniency of most payment gateways.
func secureEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(a)), []byte(strings.ToLower(b))) == 1
}
