package web

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"bomaos-admin-api-go/internal/model"
)

func TestResultSerializesMoneyAsNumberAndHidesPassword(t *testing.T) {
	balance := decimal.RequireFromString("12.30")
	data, err := json.Marshal(Result{Code: ResultOKCode, Data: model.Member{
		Balance:  &balance,
		Password: nil,
	}})
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `"balance":12.3`) {
		t.Fatalf("balance should be a JSON number: %s", text)
	}
	if strings.Contains(text, `"password"`) {
		t.Fatalf("password must not be exposed: %s", text)
	}
}

func TestResultSerializesLargeRecordIDsAsStrings(t *testing.T) {
	amount := decimal.RequireFromString("9.90")
	data, err := json.Marshal(Result{Code: ResultOKCode, Data: PageResult{
		List: []any{
			model.RechargeRecord{RechargeId: 19376615416008704, TotalAmount: &amount},
			model.AgentOrders{AgentOrderId: 19376615416008705, TotalAmount: &amount},
		},
		Count: 2,
	}})
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `"rechargeId":"19376615416008704"`) {
		t.Fatalf("rechargeId should be a quoted string: %s", text)
	}
	if !strings.Contains(text, `"agentOrderId":"19376615416008705"`) {
		t.Fatalf("agentOrderId should be a quoted string: %s", text)
	}
	if !strings.Contains(text, `"totalAmount":9.9`) {
		t.Fatalf("totalAmount should be a JSON number: %s", text)
	}
}
