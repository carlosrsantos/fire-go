package main

import (
	"context"
	"errors"
	"os"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/carlosrsantos/fire-go/internal/codec"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const explorerTimeout = 15 * time.Second

type ExplorerResult struct {
	Code     string                  `json:"code"`
	Message  string                  `json:"message"`
	Session  *connection.SessionView `json:"session,omitempty"`
	Page     *explorer.Page          `json:"page,omitempty"`
	Document *DocumentView           `json:"document,omitempty"`
}

type DocumentView struct {
	Path    string `json:"path"`
	JSON    string `json:"json"`
	Version string `json:"version"`
}

func (a *App) ConnectEmulator() ProfileResult           { return a.connectEmulator(false) }
func (a *App) ConnectEmulatorForWriting() ProfileResult { return a.connectEmulator(true) }

func (a *App) connectEmulator(write bool) ProfileResult {
	if os.Getenv("FIRESTORE_EMULATOR_HOST") != connection.EmulatorHost {
		result := a.response(connection.ErrInvalidHost)
		result.Code = "invalid_host"
		result.Message = "Defina FIRESTORE_EMULATOR_HOST como 127.0.0.1:8080 e reabra o FireGo pelo terminal."
		return result
	}
	state := &a.profiles
	state.mu.Lock()
	candidate, err := state.sessions.Begin(a.ctx, connection.Target{
		ProjectID: connection.DemoProject, DatabaseID: "(default)",
		Environment: connection.Development, ReadOnly: !write, Emulator: true,
	})
	state.mu.Unlock()
	if err != nil {
		return a.response(err)
	}
	ctx, cancel := context.WithTimeout(candidate.Context(), accessTimeout)
	defer cancel()
	client, err := connection.OpenEmulator(ctx)
	if err == nil {
		err = connection.Probe(ctx, client)
	}
	return a.response(state.sessions.Finish(candidate, client, err))
}

func (a *App) explorerClient(id string) (context.Context, context.CancelFunc, *firestore.Client, error) {
	parent, client, err := a.profiles.sessions.Acquire(id, false)
	if err != nil {
		return nil, nil, nil, err
	}
	ctx, cancel := context.WithTimeout(parent, explorerTimeout)
	return ctx, cancel, client, nil
}

func (a *App) explorerResult(id string, reads int, err error) ExplorerResult {
	code, message := explorerMessage(err)
	session := a.profiles.sessions.RecordReads(id, reads)
	if session == nil {
		code, message = profileMessage(connection.ErrSessionClosed)
	}
	return ExplorerResult{Code: code, Message: message, Session: session}
}

func (a *App) ListCollections(id, parent, token string) ExplorerResult {
	ctx, cancel, client, err := a.explorerClient(id)
	if err != nil {
		return a.explorerResult(id, 0, err)
	}
	defer cancel()
	page, reads, err := explorer.ListCollections(ctx, client, id, parent, token)
	result := a.explorerResult(id, reads, err)
	if result.Code == "ok" {
		result.Page = &page
	}
	return result
}

func (a *App) ListDocuments(id, path, token string) ExplorerResult {
	ctx, cancel, client, err := a.explorerClient(id)
	if err != nil {
		return a.explorerResult(id, 0, err)
	}
	defer cancel()
	page, reads, err := explorer.ListDocuments(ctx, client, id, path, token)
	result := a.explorerResult(id, reads, err)
	if result.Code == "ok" {
		result.Page = &page
	}
	return result
}

func (a *App) GetDocument(id, path string) ExplorerResult {
	if !explorer.ValidPath(path, true) {
		return a.explorerResult(id, 0, explorer.ErrPath)
	}
	target := a.profiles.sessions.Snapshot()
	if target == nil || target.ID != id {
		return a.explorerResult(id, 0, connection.ErrSessionClosed)
	}
	ctx, cancel, client, err := a.explorerClient(id)
	if err != nil {
		return a.explorerResult(id, 0, err)
	}
	defer cancel()
	doc, err := client.Doc(path).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return a.explorerResult(id, 1, err)
		}
		return a.explorerResult(id, 0, err)
	}
	var fields map[string]any
	if err = doc.DataTo(&fields); err != nil {
		return a.explorerResult(id, 1, &codec.FieldError{Reason: "os campos retornados não puderam ser interpretados"})
	}
	value, err := codec.EncodeDocument(fields, target.ProjectID, target.DatabaseID)
	result := a.explorerResult(id, 1, err)
	if result.Code == "ok" {
		result.Document = &DocumentView{Path: path, JSON: value, Version: doc.UpdateTime.UTC().Format(time.RFC3339Nano)}
	}
	return result
}

func explorerMessage(err error) (string, string) {
	var field *codec.FieldError
	switch {
	case errors.Is(err, explorer.ErrPath):
		return "invalid_path", "Confira o caminho da coleção ou do documento."
	case errors.Is(err, explorer.ErrCursor):
		return "invalid_cursor", "Atualize a lista antes de continuar a paginação."
	case errors.As(err, &field):
		return "unsupported_value", "Não foi possível representar o documento em Extended JSON. " + field.Error()
	case status.Code(err) == codes.NotFound:
		return "not_found", "O documento não existe. Ainda é possível consultar suas subcoleções."
	case status.Code(err) == codes.PermissionDenied:
		return "permission", "A conta não tem permissão para ler este recurso no Firestore."
	default:
		return profileMessage(err)
	}
}
