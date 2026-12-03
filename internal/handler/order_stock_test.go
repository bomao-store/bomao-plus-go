package handler

import (
	"reflect"
	"testing"
)

func TestParseOrderIDs(t *testing.T) {
	cases := []struct {
		name string
		body string
		want []string
	}{
		{name: "string array", body: `["100","200"]`, want: []string{"100", "200"}},
		{name: "numeric array", body: `[100,200]`, want: []string{"100", "200"}},
		{name: "ids wrapper", body: `{"ids":["100",200]}`, want: []string{"100", "200"}},
		{name: "blank entries", body: `["100","  ","200"]`, want: []string{"100", "200"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseOrderIDs([]byte(tc.body))
			if err != nil {
				t.Fatalf("parseOrderIDs() error = %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parseOrderIDs() = %v, want %v", got, tc.want)
			}
		})
	}
}
