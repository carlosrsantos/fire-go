//go:build integration

package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCreateBatchInEmulator(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	client, err := connection.OpenEmulator(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	app := new(App)
	app.startup(ctx)
	defer app.shutdown(ctx)
	name := "teste-lote-" + newID()
	paths := []string{}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		batch := client.Batch()
		for _, path := range paths {
			batch.Delete(client.Doc(path))
		}
		if len(paths) > 0 {
			if _, err := batch.Commit(cleanup); err != nil {
				t.Error(err)
			}
		}
	}()
	keep := func(result BatchResult) {
		for _, id := range result.IDs {
			paths = append(paths, result.Path+"/"+id)
		}
	}

	read := app.ConnectEmulator()
	if read.Code != "ok" {
		t.Fatal(read)
	}
	input := BatchInput{SessionID: read.Session.ID, Collection: name, IDMode: "custom", JSON: `[{"id":"bloqueado","data":{}}]`}
	noCommit := func(context.Context, *firestore.Client, []explorer.BatchItem) error {
		t.Fatal("o lote inválido foi encaminhado para o commit")
		return nil
	}
	if result := app.createBatch(input, noCommit); result.Code != "read_only" {
		t.Fatal(result)
	}
	writable := app.ConnectEmulatorForWriting()
	if writable.Code != "ok" {
		t.Fatal(writable)
	}
	input.SessionID = writable.Session.ID

	rows := make([]string, 100)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"id":"doc-%03d","data":{"ordem":%d}}`, i+1, i+1)
	}
	input.JSON = "[" + strings.Join(rows, ",") + "]"
	if result := app.ValidateBatch(input); result.Code != "ok" || result.Count != 100 || len(result.IDs) != 100 {
		t.Fatal(result)
	}
	if s := app.profiles.sessions.Snapshot(); s.Reads != 1 || s.Writes != 0 {
		t.Fatal(s)
	}

	for _, tc := range []struct {
		name, body string
		item       int
	}{
		{"vazio", `[]`, 0},
		{"101", input.JSON[:len(input.JSON)-1] + `,{"id":"outro","data":{}}]`, 0},
		{"duplicado", `[{"id":"x","data":{}},{"id":"\u0078","data":{}}]`, 2},
		{"ultimo", `[` + strings.Join(rows[:99], ",") + `,{"id":"invalido","data":{"a":{"$double":"erro"}}}]`, 100},
		{"envelope", `[{"id":"a","data":{},"extra":true}]`, 1},
		{"limite agregado", "[" + oversizedBatchJSON() + "]", 21},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testInput := input
			testInput.JSON = tc.body
			result := app.createBatch(testInput, func(context.Context, *firestore.Client, []explorer.BatchItem) error {
				t.Fatal("o lote inválido foi encaminhado para o commit")
				return nil
			})
			if result.Code != "invalid_json" || result.Item != tc.item {
				t.Fatal(result)
			}
		})
	}

	created := app.CreateBatch(input)
	if created.Code != "created" || len(created.IDs) != 100 || created.IDs[0] != "doc-001" ||
		created.IDs[99] != "doc-100" || created.Session.Writes != 100 || created.Session.Reads != 1 {
		t.Fatal(created)
	}
	keep(created)
	if got := app.GetDocument(input.SessionID, name+"/doc-100"); got.Code != "ok" || got.Document.JSON != `{"ordem":100}` {
		t.Fatal(got)
	}

	conflict := input
	conflict.JSON = `[{"id":"novo","data":{"ok":true}},{"id":"doc-001","data":{"alterado":true}}]`
	if got := app.CreateBatch(conflict); got.Code != "already_exists" {
		t.Fatal(got)
	}
	if _, err := client.Doc(name + "/novo").Get(ctx); status.Code(err) != codes.NotFound {
		t.Fatalf("lote parcial: %v", err)
	}
	if got := app.GetDocument(input.SessionID, name+"/doc-001"); got.Code != "ok" || got.Document.JSON != `{"ordem":1}` || got.Session.Writes != 100 {
		t.Fatal(got)
	}

	auto := input
	auto.IDMode = "auto"
	auto.JSON = `[{"id":"campo","data":{"origem":"lote"},"exato":9007199254740993,"double":42.0},{"ref":{"$reference":"` + name + `/doc-001"}}]`
	automatic := app.CreateBatch(auto)
	if automatic.Code != "created" || len(automatic.IDs) != 2 || automatic.IDs[0] == automatic.IDs[1] ||
		automatic.Session.Writes != 102 {
		t.Fatal(automatic)
	}
	keep(automatic)
	if got := app.GetDocument(input.SessionID, name+"/"+automatic.IDs[0]); got.Code != "ok" ||
		got.Document.JSON != `{"data":{"origem":"lote"},"double":42.0,"exato":9007199254740993,"id":"campo"}` {
		t.Fatal(got)
	}

	denied := BatchInput{SessionID: input.SessionID, Collection: name, IDMode: "auto", JSON: `[{},{}]`}
	if got := app.createBatch(denied, func(context.Context, *firestore.Client, []explorer.BatchItem) error {
		return status.Error(codes.PermissionDenied, "detalhe privado")
	}); got.Code != "permission" || strings.Contains(got.Message, "privado") || app.profiles.sessions.Snapshot().Writes != 102 {
		t.Fatal(got)
	}

	uncertain := app.createBatch(denied, func(context.Context, *firestore.Client, []explorer.BatchItem) error {
		return status.Error(codes.DeadlineExceeded, "confirmação ausente")
	})
	if uncertain.Code != "unknown_result" || !uncertain.Session.WriteEstimateIncomplete || uncertain.Session.Writes != 102 || len(uncertain.IDs) != 2 {
		t.Fatal(uncertain)
	}

	calls := 0
	var newSession ProfileResult
	late := app.createBatch(denied, func(ctx context.Context, original *firestore.Client, items []explorer.BatchItem) error {
		calls++
		if err := explorer.CommitBatch(ctx, original, items); err != nil {
			t.Fatal(err)
		}
		newSession = app.ConnectEmulator()
		if ctx.Err() == nil {
			t.Fatal("contexto antigo permanece ativo")
		}
		return status.Error(codes.Unavailable, "confirmação perdida após commit")
	})
	if late.Code != "unknown_result" || calls != 1 || late.ProjectID != connection.DemoProject ||
		late.Path != name || len(late.IDs) != 2 || late.Session != nil || newSession.Code != "ok" {
		t.Fatal(late)
	}
	keep(late)
	if s := app.profiles.sessions.Snapshot(); s.ID != newSession.Session.ID || s.Writes != 0 || s.WriteEstimateIncomplete {
		t.Fatal(s)
	}
	for _, id := range late.IDs {
		if _, err := client.Doc(name + "/" + id).Get(ctx); err != nil {
			t.Fatal(err)
		}
	}
}

func oversizedBatchJSON() string {
	payload := strings.Repeat("x", 900000)
	rows := make([]string, 21)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"id":"grande-%02d","data":{"payload":"%s"}}`, i, payload)
	}
	return strings.Join(rows, ",")
}
