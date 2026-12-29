//go:build integration

package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestDocumentMutationsInEmulator(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	client, err := connection.OpenEmulator(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	path := "teste-mutacoes-" + newID() + "/pai"
	doc := client.Doc(path)
	child := doc.Collection("filhos").Doc("um")
	batch := client.Batch()
	batch.Set(doc, map[string]any{"b": float64(42), "mapa": map[string]any{"manter": int64(9007199254740993), "mudar": 1}})
	batch.Set(child, map[string]any{"status": "ok"})
	if _, err := batch.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		batch := client.Batch()
		batch.Delete(doc)
		batch.Delete(child)
		if _, err := batch.Commit(ctx); err != nil {
			t.Error(err)
		}
	}()

	app := new(App)
	app.startup(ctx)
	defer app.shutdown(ctx)
	read := app.ConnectEmulator()
	if read.Code != "ok" {
		t.Fatal(read)
	}
	id := read.Session.ID
	first := app.GetDocument(id, path)
	if first.Code != "ok" {
		t.Fatal(first)
	}
	update := UpdateInput{id, path, first.Document.Version, "partial", `{"a":true,"mapa":{"mudar":null},"literal.ponto":7}`}
	remove := DeleteInput{id, path, first.Document.Version, true}
	if got := app.UpdateDocument(update); got.Code != "read_only" {
		t.Fatal(got)
	}
	update.Mode = "replace"
	if got := app.UpdateDocument(update); got.Code != "read_only" {
		t.Fatal(got)
	}
	if got := app.DeleteDocument(remove); got.Code != "read_only" {
		t.Fatal(got)
	}

	writable := app.ConnectEmulatorForWriting()
	if writable.Code != "ok" {
		t.Fatal(writable)
	}
	if got := app.UpdateDocument(update); got.Code != "session_closed" {
		t.Fatal(got)
	}
	update.Mode = "partial"
	if got := app.UpdateDocument(update); got.Code != "session_closed" {
		t.Fatal(got)
	}
	if got := app.DeleteDocument(remove); got.Code != "session_closed" {
		t.Fatal(got)
	}
	id = writable.Session.ID
	first = app.GetDocument(id, path)
	if first.Code != "ok" {
		t.Fatal(first)
	}
	update.SessionID, update.Version = id, first.Document.Version
	remove.SessionID, remove.Version = id, first.Document.Version
	remove.Confirmed = false
	if got := app.DeleteDocument(remove); got.Code != "invalid_json" || got.Session.Deletes != 0 {
		t.Fatal(got)
	}
	remove.Confirmed = true
	if got := app.UpdateDocument(update); got.Code != "updated" || got.Session.Reads != 2 || got.Session.Writes != 1 {
		t.Fatal(got)
	}
	if got := app.DeleteDocument(remove); got.Code != "conflict" || got.Session.Deletes != 0 {
		t.Fatal(got)
	}
	second := app.GetDocument(id, path)
	if second.Code != "ok" || second.Document.JSON != `{"a":true,"b":42.0,"literal.ponto":7,"mapa":{"manter":9007199254740993,"mudar":null}}` {
		t.Fatal(second)
	}
	if _, err := doc.Update(ctx, []firestore.Update{{Path: "externo", Value: true}}); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"partial", "replace"} {
		update.Mode, update.Version, update.JSON = mode, second.Document.Version, `{"a":false}`
		if got := app.UpdateDocument(update); got.Code != "conflict" || got.Session.Writes != 1 {
			t.Fatal(got)
		}
	}
	third := app.GetDocument(id, path)
	if third.Code != "ok" || !strings.Contains(third.Document.JSON, `"externo":true`) {
		t.Fatal(third)
	}
	update.Version = third.Document.Version
	if got := app.UpdateDocument(update); got.Code != "updated" || got.Session.Reads != third.Session.Reads+1 || got.Session.Writes != 2 {
		t.Fatal(got)
	}
	fourth := app.GetDocument(id, path)
	if fourth.Code != "ok" || fourth.Document.JSON != `{"a":false}` {
		t.Fatal(fourth)
	}

	// A rede pode falhar depois da confirmação no servidor.
	update.Version, update.JSON = fourth.Document.Version, `{"a":true}`
	uncertain := app.updateDocument(update, func(ctx context.Context, client *firestore.Client, ref *firestore.DocumentRef, version time.Time, fields map[string]any, authorize func() error) (int, bool, error) {
		reads, sent, err := explorer.ReplaceVersion(ctx, client, ref, version, fields, authorize)
		if err != nil {
			t.Fatal(err)
		}
		return reads, sent, status.Error(codes.Unavailable, "resposta perdida")
	})
	if uncertain.Code != "unknown_result" || !uncertain.Session.WriteEstimateIncomplete || uncertain.Session.Writes != 2 || uncertain.Session.Reads != fourth.Session.Reads+1 {
		t.Fatal(uncertain)
	}
	fifth := app.GetDocument(id, path)
	if fifth.Code != "ok" || fifth.Document.JSON != `{"a":true}` {
		t.Fatal(fifth)
	}
	update.Mode, update.Version = "partial", fifth.Document.Version
	uncertain = app.updateDocument(update, func(ctx context.Context, _ *firestore.Client, ref *firestore.DocumentRef, version time.Time, fields map[string]any, _ func() error) (int, bool, error) {
		if err := explorer.UpdatePartial(ctx, ref, version, fields); err != nil {
			t.Fatal(err)
		}
		return 0, true, status.Error(codes.Unavailable, "resposta perdida")
	})
	if uncertain.Code != "unknown_result" || uncertain.Session.Writes != 2 {
		t.Fatal(uncertain)
	}

	// Confirma a exclusão de um documento aninhado com dados de teste.
	childView := app.GetDocument(id, path+"/filhos/um")
	childGrandchild := child.Collection("netos").Doc("um")
	if _, err := childGrandchild.Set(ctx, map[string]any{"status": "ok"}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		if _, err := childGrandchild.Delete(ctx); err != nil {
			t.Error(err)
		}
	}()
	if childView.Code != "ok" {
		t.Fatal(childView)
	}
	if got := app.DeleteDocument(DeleteInput{id, path + "/filhos/um", childView.Document.Version, true}); got.Code != "deleted" || got.Session.Deletes != 1 || got.Session.Writes != 2 {
		t.Fatal(got)
	}
	if got := app.GetDocument(id, path+"/filhos/um/netos/um"); got.Code != "ok" {
		t.Fatal(got)
	}

	last := app.GetDocument(id, path)
	if last.Code != "ok" {
		t.Fatal(last)
	}
	remove.Version = last.Document.Version
	uncertain = app.deleteDocument(remove, func(ctx context.Context, ref *firestore.DocumentRef, version time.Time) error {
		if err := explorer.DeleteVersion(ctx, ref, version); err != nil {
			t.Fatal(err)
		}
		return status.Error(codes.Unavailable, "resposta perdida")
	})
	if uncertain.Code != "unknown_result" || uncertain.Session.Deletes != 1 {
		t.Fatal(uncertain)
	}
	if got := app.GetDocument(id, path); got.Code != "not_found" {
		t.Fatal(got)
	}
	update.Version = last.Document.Version
	for _, mode := range []string{"partial", "replace"} {
		update.Mode = mode
		got := app.UpdateDocument(update)
		if (got.Code != "conflict" && got.Code != "not_found") || got.Session.Writes != 2 {
			t.Fatal(got)
		}
	}
	if got := app.GetDocument(id, path); got.Code != "not_found" {
		t.Fatal(got)
	}
}
