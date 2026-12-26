package main

import (
	"context"
	"errors"
	"testing"

	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestDiagnosticErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code string
	}{
		{connection.ErrInvalidHost, "invalid_host"},
		{explorer.ErrInvalidData, "invalid_data"},
		{status.Error(codes.NotFound, "interno"), "not_found"},
		{context.DeadlineExceeded, "unavailable"},
		{status.Error(codes.Unavailable, "interno"), "unavailable"},
		{errors.New("interno"), "unexpected"},
	} {
		result := diagnosticError(tc.err)
		if result.Code != tc.code || result.Status != "" || result.Message == "" || result.Message == tc.err.Error() {
			t.Errorf("resposta inesperada: %+v", result)
		}
	}
}
