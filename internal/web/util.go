package web

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"unicode/utf8"
)

func Ptr[T any](v T) *T { return &v }

func Val[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

func DerefString(p *string) string { return Val(p) }

func StringOrNil(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return &s
}

func IntOrNil(v int) *int { return &v }

var emailPattern = regexp.MustCompile(`^[_A-Za-z0-9-+]+(\.[_A-Za-z0-9-]+)*@[A-Za-z0-9-]+(\.[A-Za-z0-9]+)*(\.[A-Za-z]{2,})$`)

func IsValidEmail(email string) bool { return emailPattern.MatchString(email) }

// RandomHex returns n random bytes hex-encoded.
func RandomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// RandomUUID returns a RFC 4122 style UUID string.
func RandomUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// RandomDigits generates a numeric verification code of the given length.
func RandomDigits(length int) string {
	if length != 4 && length != 6 {
		length = 4
	}
	max := int64(1)
	for i := 0; i < length; i++ {
		max *= 10
	}
	min := max / 10
	n, err := rand.Int(rand.Reader, big.NewInt(max-min))
	if err != nil {
		return strings.Repeat("0", length)
	}
	return fmt.Sprintf("%0*d", length, n.Int64()+min)
}

var surNames = []string{"快乐的", "冷静的", "醉熏的", "潇洒的", "糊涂的", "积极的", "冷酷的", "深情的",
	"粗暴的", "温柔的", "可爱的", "愉快的", "义气的", "认真的", "威武的", "帅气的", "倔强的",
	"爱钱的", "打架的", "大方的", "害羞的", "飞檐走壁的", "摘星星的", "圆滚滚的", "胖嘟嘟的",
	"贪睡的", "剑术高超的", "吃米粉的", "蹦迪的", "唱歌的", "玩游戏的", "敲代码的"}

var doubleSurNames = []string{"嚓茶", "凉面", "便当", "毛豆", "花生", "可乐", "灯泡", "哈密瓜", "野狼",
	"背包", "眼神", "雪碧", "人生", "牛排", "蚂蚁", "飞鸟", "灰狼", "斑马", "汉堡", "悟空", "面包",
	"喜洋洋", "姜泥", "鱼幼薇", "舒羞", "青鸟", "飞流", "郡主", "夏冬", "热巴", "少年", "元芳",
	"大侠", "神医", "武林盟主", "堂主", "舵主", "香主", "船长", "龙骑士", "魔法师", "修仙者"}

func RandomName() string {
	a, _ := rand.Int(rand.Reader, big.NewInt(int64(len(surNames))))
	b, _ := rand.Int(rand.Reader, big.NewInt(int64(len(doubleSurNames))))
	return surNames[a.Int64()] + doubleSurNames[b.Int64()]
}

// CheckRepeat reports whether key returns duplicate values.
func CheckRepeat[T any, K comparable](list []T, key func(T) K) bool {
	seen := make(map[K]struct{}, len(list))
	for _, item := range list {
		k := key(item)
		if _, ok := seen[k]; ok {
			return true
		}
		seen[k] = struct{}{}
	}
	return false
}

func ListGetOne[T any](list []T) *T {
	if len(list) == 0 {
		return nil
	}
	return &list[0]
}

func Substring(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max])
}

func DistinctInts(ids []int) []int {
	seen := make(map[int]struct{}, len(ids))
	result := make([]int, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func ContainsInt(list []int, v int) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func StringSliceContains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

func PtrStrings(values ...string) *string {
	if len(values) == 0 {
		return nil
	}
	s := values[0]
	return &s
}

func HasBlank(values ...string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			return true
		}
	}
	return false
}

// EmptyIfNil converts a nil slice to an empty slice so JSON encodes [] like
// the Java controllers instead of null.
func EmptyIfNil[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}
