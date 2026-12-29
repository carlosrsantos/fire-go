package main

import (
	"context"
	"errors"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/carlosrsantos/fire-go/internal/codec"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UpdateInput struct {
	SessionID string `json:"sessionId"`
	Path      string `json:"path"`
	Version   string `json:"version"`
	Mode      string `json:"mode"`
	JSON      string `json:"json"`
}

type DeleteInput struct {
	SessionID string `json:"sessionId"`
	Path      string `json:"path"`
	Version   string `json:"version"`
	Confirmed bool   `json:"confirmed"`
}

type mutationSubmit func(context.Context, *firestore.Client, *firestore.DocumentRef, time.Time, func() error) (reads int, sent bool, err error)

func (a *App) UpdateDocument(input UpdateInput) CreateResult {
	return a.updateDocument(input, func(ctx context.Context, client *firestore.Client, doc *firestore.DocumentRef, version time.Time, fields map[string]any, authorize func() error) (int, bool, error) {
		if input.Mode == "replace" {
			return explorer.ReplaceVersion(ctx, client, doc, version, fields, authorize)
		}
		return 0, true, explorer.UpdatePartial(ctx, doc, version, fields)
	})
}

func (a *App) updateDocument(input UpdateInput, submit func(context.Context, *firestore.Client, *firestore.DocumentRef, time.Time, map[string]any, func() error) (int, bool, error)) CreateResult {
	return a.mutateDocument(input.SessionID, input.Path, input.Version, false, func(ctx context.Context, client *firestore.Client, doc *firestore.DocumentRef, version time.Time, authorize func() error) (int, bool, error) {
		if input.Mode != "partial" && input.Mode != "replace" {
			return 0, false, &codec.FieldError{Reason: "Escolha atualização parcial ou substituição completa."}
		}
		fields, err := codec.DecodeDocument(input.JSON, func(path string) *firestore.DocumentRef {
			if !explorer.ValidPath(path, true) {
				return nil
			}
			return client.Doc(path)
		})
		if err == nil {
			err = codec.CheckDocumentSize(input.Path, fields)
		}
		if err != nil {
			return 0, false, err
		}
		if input.Mode == "partial" && len(fields) == 0 {
			return 0, false, &codec.FieldError{Reason: "Informe ao menos um campo para atualizar."}
		}
		if err := authorize(); err != nil {
			return 0, false, err
		}
		return submit(ctx, client, doc, version, fields, authorize)
	})
}

func (a *App) DeleteDocument(input DeleteInput) CreateResult {
	return a.deleteDocument(input, explorer.DeleteVersion)
}

func (a *App) deleteDocument(input DeleteInput, submit func(context.Context, *firestore.DocumentRef, time.Time) error) CreateResult {
	return a.mutateDocument(input.SessionID, input.Path, input.Version, true, func(ctx context.Context, _ *firestore.Client, doc *firestore.DocumentRef, version time.Time, authorize func() error) (int, bool, error) {
		if !input.Confirmed {
			return 0, false, &codec.FieldError{Reason: "Confirme o destino da exclusão."}
		}
		if err := authorize(); err != nil {
			return 0, false, err
		}
		return 0, true, submit(ctx, doc, version)
	})
}

func (a *App) mutateDocument(id, path, rawVersion string, deleting bool, submit mutationSubmit) CreateResult {
	result := CreateResult{Path: path}
	sessions := &a.profiles.sessions
	target := sessions.Snapshot()
	if target == nil || target.ID != id {
		result.Code, result.Message = profileMessage(connection.ErrSessionClosed)
		return result
	}
	result.ProjectID, result.DatabaseID = target.ProjectID, target.DatabaseID
	parent, client, err := sessions.Acquire(id, true)
	if err != nil {
		result.Code, result.Message = profileMessage(err)
		return result
	}
	if !explorer.ValidPath(path, true) {
		result.Code, result.Message = explorerMessage(explorer.ErrPath)
		return result
	}
	version, err := time.Parse(time.RFC3339Nano, rawVersion)
	if err != nil || version.IsZero() {
		result.Code, result.Message = "invalid_version", "Releia o documento para obter sua versão atual."
		return result
	}
	doc := client.Doc(path)
	result.ID = doc.ID
	ctx, cancel := context.WithTimeout(parent, explorerTimeout)
	defer cancel()
	authorize := func() error {
		if _, _, err := sessions.Acquire(id, true); err != nil {
			return err
		}
		return ctx.Err()
	}
	reads, sent, err := submit(ctx, client, doc, version, authorize)
	result.Session = sessions.RecordReads(id, reads)
	result.Code, result.Message = mutationMessage(err, deleting, sent)
	switch result.Code {
	case "updated":
		result.Session = sessions.RecordWrites(id, 1, true)
	case "deleted":
		result.Session = sessions.RecordDelete(id)
	case "unknown_result":
		result.Session = sessions.RecordWrites(id, 0, false)
	}
	return result
}

func mutationMessage(err error, deleting, sent bool) (string, string) {
	if err == nil {
		if deleting {
			return "deleted", "Documento excluído. As subcoleções foram preservadas."
		}
		return "updated", "Documento atualizado."
	}
	var field *codec.FieldError
	switch {
	case errors.As(err, &field):
		if field.Path == "" {
			return "invalid_json", field.Reason
		}
		return "invalid_json", field.Reason + " Campo " + field.Path + "."
	case errors.Is(err, explorer.ErrConflict), status.Code(err) == codes.FailedPrecondition, status.Code(err) == codes.Aborted:
		return "conflict", "O documento mudou ou foi removido. Releia o documento antes de tentar novamente."
	case status.Code(err) == codes.NotFound:
		return "not_found", "O documento não existe mais."
	case status.Code(err) == codes.PermissionDenied:
		return "permission", "O Firestore negou a operação. Confira a permissão IAM da conta de serviço."
	case !sent:
		return profileMessage(err)
	default:
		return writeMessage(err)
	}
}
