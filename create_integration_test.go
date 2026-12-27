//go:build integration

package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCreateDocumentInEmulator(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Second)
	defer cancel()
	client, err := connection.OpenEmulator(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	app := new(App)
	app.startup(ctx)
	defer app.shutdown(ctx)

	collection := "teste-criacao-" + newID()
	input := CreateInput{Collection: collection, IDMode: "custom", ID: "existente",
		JSON: `{"$$timestamp":"literal","exato":9007199254740993,"inteiro":42,"double":42.0,"negativo":-0.0,"instante":{"$timestamp":"2026-12-25T13:30:00.123456Z"},"bytes":{"$bytes":"AQID"},"ponto":{"$geoPoint":{"latitude":-23.55,"longitude":-46.63}},"special":[{"$double":"NaN"},{"$double":"Infinity"},{"$double":"-Infinity"}]}`}
	paths := []string{}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		for _, path := range paths {
			if _, err := client.Doc(path).Delete(cleanup); err != nil {
				t.Error(err)
			}
		}
	}()

	read := app.ConnectEmulator()
	if read.Code != "ok" || read.Session.WriteEnabled {
		t.Fatal(read)
	}
	input.SessionID = read.Session.ID
	if got := app.CreateDocument(input); got.Code != "read_only" {
		t.Fatal(got)
	}
	if _, err := client.Doc(collection + "/existente").Get(ctx); status.Code(err) != codes.NotFound {
		t.Fatalf("binding gravou em somente leitura: %v", err)
	}

	writable := app.ConnectEmulatorForWriting()
	if writable.Code != "ok" || !writable.Session.WriteEnabled {
		t.Fatal(writable)
	}
	input.SessionID = writable.Session.ID
	if got := app.ValidateNewDocument(input); got.Code != "ok" {
		t.Fatal(got)
	}
	if got := app.profiles.sessions.Snapshot(); got.Reads != 1 || got.Writes != 0 {
		t.Fatal(got)
	}
	broken := input
	broken.JSON = `{"a":1,"a":2}`
	if got := app.CreateDocument(broken); got.Code != "invalid_json" || got.Field != "/a" {
		t.Fatal(got)
	}

	created := app.CreateDocument(input)
	if created.Code != "created" || created.ID != "existente" || created.Session.Writes != 1 || created.Session.Reads != 1 {
		t.Fatal(created)
	}
	paths = append(paths, created.Path)
	duplicate := input
	duplicate.JSON = `{"sobrescrito":true}`
	if got := app.CreateDocument(duplicate); got.Code != "already_exists" {
		t.Fatal(got)
	}
	got := app.GetDocument(input.SessionID, created.Path)
	if got.Code != "ok" || got.Session.Writes != 1 || got.Session.Reads != 2 {
		t.Fatal(got)
	}
	for _, fragment := range []string{`"exato":9007199254740993`, `"double":42.0`, `"negativo":-0.0`, `"$$timestamp":"literal"`, `{"$double":"Infinity"}`, `"instante":{"$timestamp":"2026-12-25T13:30:00.123456Z"}`, `"bytes":{"$bytes":"AQID"}`, `"ponto":{"$geoPoint":`, `"inteiro":42`} {
		if !strings.Contains(got.Document.JSON, fragment) {
			t.Fatalf("tipo incorreto em %s: %s", fragment, got.Document.JSON)
		}
	}

	auto := input
	auto.Collection = collection + "/pai-ausente/filhos"
	auto.IDMode, auto.ID = "auto", ""
	auto.JSON = `{"ref":{"$reference":"` + created.Path + `"}}`
	sub := app.CreateDocument(auto)
	if sub.Code != "created" || sub.ID == "" || sub.Session.Writes != 2 {
		t.Fatal(sub)
	}
	paths = append(paths, sub.Path)
	if got := app.GetDocument(input.SessionID, sub.Path); got.Code != "ok" || !strings.Contains(got.Document.JSON, created.Path) {
		t.Fatal(got)
	}
	if _, err := client.Doc(collection + "/pai-ausente").Get(ctx); status.Code(err) != codes.NotFound {
		t.Fatal("pai foi criado", err)
	}

	denied := input
	denied.ID = "negado"
	gotWrite := app.createDocument(denied, func(context.Context, *firestore.DocumentRef, map[string]any) error {
		return status.Error(codes.PermissionDenied, "detalhe privado")
	})
	if gotWrite.Code != "permission" || strings.Contains(gotWrite.Message, "privado") || app.profiles.sessions.Snapshot().Writes != 2 {
		t.Fatal(gotWrite)
	}

	unclear := input
	unclear.ID = "incerto"
	gotWrite = app.createDocument(unclear, func(context.Context, *firestore.DocumentRef, map[string]any) error {
		return status.Error(codes.Unavailable, "rede")
	})
	if gotWrite.Code != "unknown_result" || gotWrite.Session.Writes != 2 || !gotWrite.Session.WriteEstimateIncomplete {
		t.Fatal(gotWrite)
	}

	late := auto
	var switched ProfileResult
	calls := 0
	gotWrite = app.createDocument(late, func(ctx context.Context, doc *firestore.DocumentRef, fields map[string]any) error {
		calls++
		if _, err := doc.Create(ctx, fields); err != nil {
			t.Fatal(err)
		}
		switched = app.ConnectEmulator()
		if ctx.Err() == nil {
			t.Fatal("a troca não cancelou o contexto anterior")
		}
		return status.Error(codes.Unavailable, "a resposta se perdeu após gravar")
	})
	if gotWrite.Code != "unknown_result" || gotWrite.ID == "" || gotWrite.Session != nil || calls != 1 || switched.Code != "ok" {
		t.Fatalf("retorno tardio: %+v, chamadas: %d, sessão: %+v", gotWrite, calls, switched)
	}
	paths = append(paths, gotWrite.Path)
	if gotWrite.ProjectID != connection.DemoProject || gotWrite.DatabaseID != "(default)" {
		t.Fatal(gotWrite)
	}
	if got := app.profiles.sessions.Snapshot(); got.ID != switched.Session.ID || got.Writes != 0 || got.WriteEstimateIncomplete {
		t.Fatal(got)
	}
	if _, err := client.Doc(gotWrite.Path).Get(ctx); err != nil {
		t.Fatal(err)
	}
}
