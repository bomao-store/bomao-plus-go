package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

func TestCallbackAmountMatches(t *testing.T) {
	expected := decimal.RequireFromString("19.90")
	cases := []struct {
		actual string
		want   bool
	}{
		{"19.90", true},
		{"19.9", true},
		{"19.900", true},
		{"19.89", false},
		{"", false},
		{"not-a-number", false},
	}
	for _, testCase := range cases {
		if got := callbackAmountMatches(&expected, testCase.actual); got != testCase.want {
			t.Fatalf("callbackAmountMatches(%q) = %v, want %v", testCase.actual, got, testCase.want)
		}
	}
}

func TestMemberPageInviteRequiresAdmin(t *testing.T) {
	handler := &Handler{}
	context, recorder := testGinContext(http.MethodGet, "/api/member/member/page-invite?id=1")
	handler.MemberPageInvite(context)
	var result struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("response is not JSON: %v; body=%s", err, recorder.Body.String())
	}
	if result.Code != 401 {
		t.Fatalf("code = %d, want 401", result.Code)
	}
}

func TestMemberPageInviteRequiresID(t *testing.T) {
	handler := &Handler{}
	context, recorder := testGinContext(http.MethodGet, "/api/member/member/page-invite")
	// Put an admin principal in the context without a database; the handler
	// should reject the missing id before touching the database.
	web.SetPrincipal(context, &web.Principal{User: &model.User{UserId: 1}})
	handler.MemberPageInvite(context)
	var result struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("response is not JSON: %v; body=%s", err, recorder.Body.String())
	}
	if result.Code == 0 {
		t.Fatalf("code = 0, want a validation error")
	}
}
