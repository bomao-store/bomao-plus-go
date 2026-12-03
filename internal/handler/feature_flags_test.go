package handler

import "testing"

func TestGatedFeature(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"/api/reseller/profile", featureReseller},
		{"/api/reseller/orders/42", featureReseller},
		{"/api/reseller/public/site", featureReseller},
		{"/api/reseller/admin/profiles", ""},
		{"/api/reseller/admin", ""},
		{"/api/integration/api-credential", featureAPIIntegration},
		{"/api/integration/api-credential/apply", featureAPIIntegration},
		{"/api/integration/admin/upstream-products", ""},
		{"/api/v1/upstream/orders", featureAPIIntegration},
		{"/api/v1/upstream/orders/42/cancel", featureAPIIntegration},
		{"/api/marketing/agent-package/available", featureMember},
		{"/api/marketing/agent-package/getById/3", featureMember},
		{"/api/marketing/agent-package/page", ""},
		{"/api/income/agent-orders/create", featureMember},
		{"/api/member/rebate-record/my-page", featureInviteRebate},
		{"/api/member/member/invite-page", featureInviteRebate},
		{"/api/member/member/page-invite", featureInviteRebate},
		{"/api/member/withdraw-record/createWithdraw", featureInviteRebate},
		{"/api/member/withdraw-record/transferMoney", featureInviteRebate},
		{"/api/member/withdraw-record/page", ""},
		{"/api/member/withdraw-record/finishWithdraw", ""},
		{"/api/marketing/voucher/exchange", featureCardExchange},
		{"/api/system/main/captcha", featureCardExchange},
		{"/api/income/orders/create", ""},
		{"/api/settings/store-setting", ""},
	}
	for _, testCase := range cases {
		if got := gatedFeature(testCase.path); got != testCase.want {
			t.Fatalf("gatedFeature(%q) = %q, want %q", testCase.path, got, testCase.want)
		}
	}
}

func TestStoreFlagOnDefaultsToEnabled(t *testing.T) {
	on, off := 1, 0
	cases := []struct {
		value *int
		want  bool
	}{
		{nil, true},
		{&on, true},
		{&off, false},
	}
	for _, testCase := range cases {
		if got := storeFlagOn(testCase.value); got != testCase.want {
			t.Fatalf("storeFlagOn(%v) = %v, want %v", testCase.value, got, testCase.want)
		}
	}
}
