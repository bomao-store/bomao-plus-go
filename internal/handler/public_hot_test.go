package handler

import (
	"testing"

	"bomaos-admin-api-go/internal/model"
)

func TestOrderProductsByIDs(t *testing.T) {
	products := []model.Product{{ProductId: 1}, {ProductId: 2}, {ProductId: 3}}
	ordered := orderProductsByIDs(products, []int{3, 1})
	if len(ordered) != 3 || ordered[0].ProductId != 3 || ordered[1].ProductId != 1 || ordered[2].ProductId != 2 {
		t.Fatalf("unexpected order: %+v", ordered)
	}
}

func TestParseIDList(t *testing.T) {
	ids := parseIDList("3, 1,,x,2")
	if len(ids) != 3 || ids[0] != 3 || ids[1] != 1 || ids[2] != 2 {
		t.Fatalf("unexpected ids: %+v", ids)
	}
}
