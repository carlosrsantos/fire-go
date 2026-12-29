//go:build integration

package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
)

func TestQueryDocumentsInEmulator(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	client, err := connection.OpenEmulator(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	name := "teste-consulta-" + newID()
	coll := client.Collection(name)
	batch := client.Batch()
	cleanup := client.Batch()
	for i := 1; i <= 57; i++ {
		ref := coll.Doc(fmt.Sprintf("doc-%03d", i))
		data := map[string]any{
			"grupo": int64(9007199254740993),
			"dados": map[string]any{"ordem": int64(9)},
		}
		switch i {
		case 55:
			delete(data, "dados")
		case 56:
			data["grupo"] = int64(9007199254740992)
		case 57:
			data["grupo"] = "9007199254740993"
		}
		batch.Set(ref, data)
		cleanup.Delete(ref)
	}
	if _, err := batch.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		if _, err := cleanup.Commit(ctx); err != nil {
			t.Error(err)
		}
	}()

	app := new(App)
	app.startup(ctx)
	defer app.shutdown(ctx)
	open := app.ConnectEmulator()
	if open.Code != "ok" || open.Session == nil {
		t.Fatal(open)
	}
	id := open.Session.ID

	if got := app.FindDocument(id, name, "doc-057"); got.Code != "ok" || got.Document.Path != name+"/doc-057" || got.Session.Reads != 2 {
		t.Fatal(got)
	}
	if got := app.FindDocument(id, name, "ausente"); got.Code != "not_found" || got.Session.Reads != 3 {
		t.Fatal(got)
	}
	if got := app.FindDocument(id, name, "doc-001/dados"); got.Code != "invalid_path" || got.Session.Reads != 3 {
		t.Fatal(got)
	}

	options := explorer.QueryOptions{FilterField: "grupo", Operator: "==", Value: "9007199254740993", SortField: "dados.ordem", Descending: true}
	first := app.QueryDocuments(id, name, "", options)
	if first.Code != "ok" || len(first.Page.Items) != 50 || first.Page.Cursor == "" || first.Session.Reads != 53 {
		t.Fatalf("primeira página: %s, %s", first.Code, first.Message)
	}
	second := app.QueryDocuments(id, name, first.Page.Cursor, options)
	if second.Code != "ok" || len(second.Page.Items) != 4 || second.Page.Cursor != "" || second.Session.Reads != 57 {
		t.Fatalf("segunda página: %s, %s", second.Code, second.Message)
	}
	for i, item := range append(first.Page.Items, second.Page.Items...) {
		if want := fmt.Sprintf("doc-%03d", 54-i); item.ID != want {
			t.Fatalf("item %d = %q, esperado %q", i, item.ID, want)
		}
	}
	changed := options
	changed.Descending = false
	if got := app.QueryDocuments(id, name, first.Page.Cursor, changed); got.Code != "invalid_cursor" || got.Session.Reads != 57 {
		t.Fatal(got)
	}
	changed = options
	changed.Value = "9007199254740992"
	if got := app.QueryDocuments(id, name, first.Page.Cursor, changed); got.Code != "invalid_cursor" || got.Session.Reads != 57 {
		t.Fatal(got)
	}
	changed.Operator = "<="
	if got := app.QueryDocuments(id, name, "", changed); got.Code != "invalid_query" || got.Session.Reads != 57 {
		t.Fatal(got)
	}
	changed.SortField = ""
	if got := app.QueryDocuments(id, name, "", changed); got.Code != "ok" || len(got.Page.Items) != 1 || got.Page.Items[0].ID != "doc-056" {
		t.Fatal(got)
	}
	newSession := app.ConnectEmulator()
	if newSession.Code != "ok" {
		t.Fatal(newSession)
	}
	if got := app.QueryDocuments(newSession.Session.ID, name, first.Page.Cursor, options); got.Code != "invalid_cursor" || got.Session.Reads != 1 {
		t.Fatal(got)
	}
}
