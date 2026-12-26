//go:build integration

package main

import (
	"context"
	"testing"
	"time"

	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
)

func TestEmulatorRead(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	client, err := connection.OpenEmulator(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	doc := client.Doc(explorer.DiagnosticPath)
	valid := map[string]any{"status": "ok"}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := doc.Set(cleanup, valid); err != nil {
			t.Error(err)
		}
	}()
	app := new(App)
	app.startup(ctx)
	defer app.shutdown(ctx)
	for _, tc := range []struct {
		name        string
		data        map[string]any
		code, value string
	}{
		{"ausente", nil, "not_found", ""},
		{"sem campo", map[string]any{"outro": true}, "invalid_data", ""},
		{"tipo", map[string]any{"status": 42}, "invalid_data", ""},
		{"valor", map[string]any{"status": "erro"}, "invalid_data", ""},
		{"válido", valid, "ok", "ok"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.data == nil {
				_, err = doc.Delete(ctx)
			} else {
				_, err = doc.Set(ctx, tc.data)
			}
			if err != nil {
				t.Fatal(err)
			}
			got := app.TestEmulatorRead()
			if got.Code != tc.code || got.Status != tc.value {
				t.Fatalf("resultado inesperado: %+v", got)
			}
		})
	}
}
