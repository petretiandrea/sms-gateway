package postgres

import (
	"reflect"
	"strings"
	"testing"

	"sms-gateway/internal/domain"
)

func TestFindQueryIsAlwaysOrderedNewestFirst(t *testing.T) {
	notSent := false
	sent := true

	tests := []struct {
		name       string
		params     domain.QueryParams
		wantFilter string
		wantArgs   []any
	}{
		{name: "no filters", params: domain.QueryParams{}, wantArgs: nil},
		{name: "from only", params: domain.QueryParams{From: "+39000"}, wantFilter: " WHERE from_phone = $1", wantArgs: []any{"+39000"}},
		{
			name:       "not sent leaves out the messages whose last failure is final",
			params:     domain.QueryParams{IsSent: &notSent},
			wantFilter: " WHERE is_sent = $1 AND last_attempt_retryable IS DISTINCT FROM FALSE",
			wantArgs:   []any{false},
		},
		{name: "sent keeps every message", params: domain.QueryParams{IsSent: &sent}, wantFilter: " WHERE is_sent = $1", wantArgs: []any{true}},
		{
			name:       "both filters, as the phone polls",
			params:     domain.QueryParams{From: "+39000", IsSent: &notSent},
			wantFilter: " WHERE from_phone = $1 AND is_sent = $2 AND last_attempt_retryable IS DISTINCT FROM FALSE",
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
