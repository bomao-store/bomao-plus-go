package web

import (
	"encoding/json"
	"testing"
)

func TestToSnake(t *testing.T) {
	cases := map[string]string{
		"createTime": "create_time",
		"userId":     "user_id",
		"URL":        "url",
		"categoryId": "category_id",
	}
	for in, want := range cases {
		if got := ToSnake(in); got != want {
			t.Errorf("ToSnake(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseOrders(t *testing.T) {
	orders := ParseOrders("sort_order asc, createTime desc", "")
	if len(orders) != 2 {
		t.Fatalf("len = %d", len(orders))
	}
	if orders[0].Column != "sort_order" || orders[0].Desc {
		t.Errorf("first = %+v", orders[0])
	}
	if orders[1].Column != "create_time" || !orders[1].Desc {
		t.Errorf("second = %+v", orders[1])
	}
	single := ParseOrders("userId", "desc")
	if len(single) != 1 || single[0].Column != "user_id" || !single[0].Desc {
		t.Errorf("single = %+v", single)
	}
}

type updateFixture struct {
	ID       int     `gorm:"column:id;primaryKey" json:"id"`
	Name     *string `gorm:"column:name" json:"name"`
	Status   *int    `gorm:"column:status" json:"status"`
	Computed *string `gorm:"-" json:"computed"`
}

func TestUpdateMapExplicitZeroAndNull(t *testing.T) {
	raw := map[string]json.RawMessage{
		"id":       json.RawMessage(`99`),
		"name":     json.RawMessage(`"new"`),
		"status":   json.RawMessage(`0`),
		"computed": json.RawMessage(`"ignored"`),
	}
	value := &updateFixture{}
	updates, err := UpdateMapForType(value, raw)
	if err != nil {
		t.Fatalf("update map: %v", err)
	}
	if _, ok := updates["id"]; ok {
		t.Error("primary key must be skipped")
	}
	if _, ok := updates["computed"]; ok {
		t.Error("gorm:- field must be skipped")
	}
	if updates["status"] != 0 {
		t.Errorf("explicit zero lost: %#v", updates["status"])
	}
	if updates["name"] != "new" {
		t.Errorf("name = %#v", updates["name"])
	}
}

func TestUpdateMapIgnoresNull(t *testing.T) {
	raw := map[string]json.RawMessage{"name": json.RawMessage(`null`)}
	updates, err := UpdateMapForType(&updateFixture{}, raw)
	if err != nil {
		t.Fatalf("update map: %v", err)
	}
	if len(updates) != 0 {
		t.Fatalf("null should be ignored, got %#v", updates)
	}
}

func TestSubstringRunes(t *testing.T) {
	if got := Substring("你好世界", 2); got != "你好" {
		t.Fatalf("substring = %q", got)
	}
}
