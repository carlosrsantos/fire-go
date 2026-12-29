package main

import (
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestQueryMessage(t *testing.T) {
	for _, tc := range []struct {
		code codes.Code
		raw  string
		want string
	}{
		{codes.FailedPrecondition, "The query requires an index. Sensitive project URL", "index_required"},
		{codes.PermissionDenied, "Sensitive project URL", "permission"},
		{codes.NotFound, "Sensitive project URL", "not_found"},
	} {
		code, message := queryMessage(status.Error(tc.code, tc.raw))
		if code != tc.want || strings.Contains(message, tc.raw) {
			t.Errorf("status %v: %q, %q", tc.code, code, message)
		}
	}
}
