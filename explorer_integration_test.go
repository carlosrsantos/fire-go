//go:build integration

package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/carlosrsantos/fire-go/internal/connection"
)

func TestExplorerSession(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	client, err := connection.OpenEmulator(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	// Usa caminhos distintos para permitir repetir o teste com o mesmo emulador.
	name := "teste-explorador-" + newID()
	coll := client.Collection(name)
	parent := coll.Doc("pai-ausente")
	child := parent.Collection("filhos").Doc("um")
	batch := client.Batch()
	for i := 1; i <= 51; i++ {
		batch.Set(coll.Doc(fmt.Sprintf("doc-%03d", i)), map[string]any{"n": int64(9007199254740993), "double": float64(42)})
	}
	batch.Set(child, map[string]any{"status": "ok"})
	if _, err := batch.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		b := client.Batch()
		for i := 1; i <= 51; i++ {
			b.Delete(coll.Doc(fmt.Sprintf("doc-%03d", i)))
		}
		b.Delete(child)
		if _, err := b.Commit(cleanup); err != nil {
			t.Error(err)
		}
	}()

	app := new(App)
	app.startup(ctx)
	defer app.shutdown(ctx)
	connected := app.ConnectEmulator()
	if connected.Code != "ok" || connected.Session == nil || !connected.Session.Emulator || connected.Session.WriteEnabled || connected.Session.Reads != 1 {
		t.Fatalf("sessão: %+v", connected)
	}
	id := connected.Session.ID
	first := app.ListDocuments(id, name, "")
	if first.Code != "ok" || len(first.Page.Items) != 50 || first.Page.Cursor == "" || first.Session.Reads != 51 {
		t.Fatalf("primeira página: %+v", first)
	}
	if first.Page.Items[0].ID != "doc-001" || first.Page.Items[49].ID != "doc-050" {
		t.Fatal("ordenação inesperada")
	}
	next := app.ListDocuments(id, name, first.Page.Cursor)
	if next.Code != "ok" || len(next.Page.Items) != 1 || next.Page.Items[0].ID != "doc-051" || next.Page.Cursor != "" || next.Session.Reads != 52 {
		t.Fatalf("segunda página: %+v", next)
	}
	if got := app.ListDocuments(id, name+"-outro", first.Page.Cursor); got.Code != "invalid_cursor" || got.Session.Reads != 52 {
		t.Fatalf("cursor de outra coleção: %+v", got)
	}
	empty := app.ListDocuments(id, name+"-vazia", "")
	if empty.Code != "ok" || len(empty.Page.Items) != 0 || empty.Session.Reads != 53 {
		t.Fatalf("coleção vazia: %+v", empty)
	}

	doc := app.GetDocument(id, name+"/doc-001")
	if doc.Code != "ok" || doc.Document.Version == "" || !strings.Contains(doc.Document.JSON, `"n":9007199254740993`) ||
		!strings.Contains(doc.Document.JSON, `"double":42.0`) || doc.Session.Reads != 54 {
		t.Fatalf("leitura: %+v", doc)
	}
	if _, err := coll.Doc("doc-001").Set(ctx, map[string]any{"novo": true}); err != nil {
		t.Fatal(err)
	}
	if got := app.GetDocument(id, name+"/doc-001"); got.Code != "ok" || got.Document.JSON != `{"novo":true}` || got.Session.Reads != 55 {
		t.Fatalf("releitura: %+v", got)
	}
	missing := app.GetDocument(id, name+"/pai-ausente")
	if missing.Code != "not_found" || missing.Session.Reads != 56 {
		t.Fatalf("pai ausente: %+v", missing)
	}
	branch := app.ListCollections(id, name+"/pai-ausente", "")
	if branch.Code != "ok" || len(branch.Page.Items) != 1 || branch.Page.Items[0].Path != name+"/pai-ausente/filhos" || branch.Session.Reads != 57 {
		t.Fatalf("subcoleções: %+v", branch)
	}
	if got := app.GetDocument(id, name+"/pai-ausente/filhos/um"); got.Code != "ok" || got.Document.JSON != `{"status":"ok"}` || got.Session.Reads != 58 {
		t.Fatalf("descendente: %+v", got)
	}
	if _, err := coll.Doc("doc-051").Delete(ctx); err != nil {
		t.Fatal(err)
	}
	exactly := app.ListDocuments(id, name, "")
	if exactly.Code != "ok" || len(exactly.Page.Items) != 50 || exactly.Page.Cursor == "" || exactly.Session.Reads != 108 {
		t.Fatalf("página cheia: %+v", exactly)
	}
	end := app.ListDocuments(id, name, exactly.Page.Cursor)
	if end.Code != "ok" || len(end.Page.Items) != 0 || end.Page.Cursor != "" || end.Session.Reads != 109 {
		t.Fatalf("fim da coleção: %+v", end)
	}

	reopened := app.ConnectEmulator()
	if reopened.Code != "ok" || reopened.Session.ID == id || reopened.Session.Reads != 1 {
		t.Fatalf("nova sessão: %+v", reopened)
	}
	if got := app.GetDocument(id, name+"/doc-001"); got.Code != "session_closed" || got.Document != nil || got.Session != nil {
		t.Fatalf("sessão anterior: %+v", got)
	}
	if got := app.ListDocuments(reopened.Session.ID, name, first.Page.Cursor); got.Code != "invalid_cursor" || got.Session.Reads != 1 {
		t.Fatalf("cursor antigo: %+v", got)
	}
}

func TestEmulatorSessionRequiresLocalHost(t *testing.T) {
	t.Setenv("FIRESTORE_EMULATOR_HOST", "https://example.invalid")
	app := new(App)
	app.startup(t.Context())
	defer app.shutdown(t.Context())
	if got := app.ConnectEmulator(); got.Code != "invalid_host" || got.Session != nil {
		t.Fatalf("destino inválido aceito: %+v", got)
	}
}
