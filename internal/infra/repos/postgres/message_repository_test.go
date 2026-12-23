package postgres

import (
	"reflect"
	"strings"
	"testing"

	"sms-gateway/internal/domain"
)

func TestFindQueryIsAlwaysOrderedNewestFirst(t *testing.T) {
	sent := false

	tests := []struct {
		name       string
		params     domain.QueryParams
		wantFilter string
		wantArgs   []any
	}{
		{name: "no filters", params: domain.QueryParams{}, wantArgs: nil},
		{name: "from only", params: domain.QueryParams{From: "+39000"}, wantFilter: " WHERE from_phone = $1", wantArgs: []any{"+39000"}},
		{name: "is_sent only", params: domain.QueryParams{IsSent: &sent}, wantFilter: " WHERE is_sent = $1", wantArgs: []any{false}},
		{
			name:       "both filters, as the phone polls",
			params:     domain.QueryParams{From: "+39000", IsSent: &sent},
			wantFilter: " WHERE from_phone = $1 AND is_sent = $2",
			wantArgs:   []any{"+39000", false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, args := findQuery(tt.params)

			if !strings.HasSuffix(query, tt.wantFilter+" ORDER BY created_at DESC, id DESC") {
				t.Fatalf("query must end with the filter %q and the newest-first order, got:\n%s", tt.wantFilter, query)
			}
			if !reflect.DeepEqual(args, tt.wantArgs) {
				t.Fatalf("args = %#v, want %#v", args, tt.wantArgs)
			}
		})
	}
}
