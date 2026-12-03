package integration

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

const maxCategoryDepth = 16

var (
	hundred  = decimal.NewFromInt(100)
	pointOne = decimal.NewFromFloat(0.1)
)

// ParseCategoryMarkups decodes the JSON text stored in the connection row.
func ParseCategoryMarkups(raw string) map[string]float64 {
	result := map[string]float64{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return result
	}
	_ = json.Unmarshal([]byte(raw), &result)
	return result
}

// NormalizeCategoryMarkups drops invalid keys/values and returns JSON text.
func NormalizeCategoryMarkups(input map[string]float64) *string {
	if len(input) == 0 {
		return nil
	}
	result := map[string]float64{}
	for key, value := range input {
		id, err := strconv.Atoi(strings.TrimSpace(key))
		if err != nil || id <= 0 || value < 0 {
			continue
		}
		result[strconv.Itoa(id)] = value
	}
	if len(result) == 0 {
		return nil
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil
	}
	text := string(encoded)
	return &text
}

// ConvertCurrency applies the exchange rate without markup. Invalid rates are
// treated as 1.
func ConvertCurrency(upstreamPrice, exchangeRate decimal.Decimal) decimal.Decimal {
	if exchangeRate.LessThanOrEqual(decimal.Zero) {
		exchangeRate = decimal.NewFromInt(1)
	}
	return upstreamPrice.Mul(exchangeRate)
}

// CalculateLocalPrice converts, applies markup and rounds.
func CalculateLocalPrice(upstreamPrice, exchangeRate, markupPercent decimal.Decimal, roundingMode string) decimal.Decimal {
	if exchangeRate.LessThanOrEqual(decimal.Zero) {
		exchangeRate = decimal.NewFromInt(1)
	}
	return CalculateMarkedUpPrice(upstreamPrice.Mul(exchangeRate), markupPercent, roundingMode)
}

func CalculateMarkedUpPrice(upstreamPrice, markupPercent decimal.Decimal, roundingMode string) decimal.Decimal {
	result := upstreamPrice.Mul(decimal.NewFromInt(1).Add(markupPercent.Div(hundred)))
	if result.IsNegative() {
		return decimal.Zero
	}
	switch strings.TrimSpace(roundingMode) {
	case "ceil_int":
		if result.Equal(result.Floor()) {
			return result
		}
		return result.Ceil()
	case "ceil_tenth":
		scaled := result.Div(pointOne)
		if scaled.Equal(scaled.Floor()) {
			return result.Round(1)
		}
		return scaled.Ceil().Mul(pointOne)
	default:
		return result.Round(2)
	}
}

// ResolveCategoryMarkup walks the upstream category parent chain.
func ResolveCategoryMarkup(defaultPercent decimal.Decimal, markups map[string]float64,
	upstreamCategoryID int, parents map[int]int) decimal.Decimal {
	if len(markups) == 0 || upstreamCategoryID == 0 {
		return defaultPercent
	}
	current := upstreamCategoryID
	for depth := 0; depth < maxCategoryDepth && current != 0; depth++ {
		if percent, ok := markups[strconv.Itoa(current)]; ok && percent >= 0 {
			return decimal.NewFromFloat(percent)
		}
		current = parents[current]
	}
	return defaultPercent
}

// CategoryParents converts an upstream category tree to a parent lookup.
func CategoryParents(categories []UpstreamCategory) map[int]int {
	parents := make(map[int]int, len(categories))
	for _, category := range categories {
		parents[category.ID] = category.ParentID
	}
	return parents
}
