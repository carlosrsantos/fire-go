//go:build integration

package connection

import (
	"context"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
)

func TestProbeEmulator(t *testing.T) {
	if os.Getenv("FIRESTORE_EMULATOR_HOST") != EmulatorHost {
		t.Fatal(ErrInvalidHost)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	// Projeto fictício separado para começar sem nenhuma coleção.
	client, err := firestore.NewClient(ctx, "demo-firego-profile-probe")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	doc := client.Doc("verificacao/conexao")
	if _, err := doc.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if err := Probe(ctx, client); err != nil {
		t.Fatal("banco vazio", err)
	}
	defer doc.Delete(ctx)
	if _, err := doc.Set(ctx, map[string]any{"status": "ok"}); err != nil {
		t.Fatal(err)
	}
	if err := Probe(ctx, client); err != nil {
		t.Fatal("banco com coleção", err)
	}
}
