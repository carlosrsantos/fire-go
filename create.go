package main

import (
	"context"
	"errors"
	"strings"

	"cloud.google.com/go/firestore"
	"github.com/carlosrsantos/fire-go/internal/codec"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CreateInput struct {
	SessionID  string `json:"sessionId"`
	Collection string `json:"collection"`
	IDMode     string `json:"idMode"`
	ID         string `json:"id"`
	JSON       string `json:"json"`
}

type CreateResult struct {
	Code       string                  `json:"code"`
	Message    string                  `json:"message"`
	Field      string                  `json:"field,omitempty"`
	ProjectID  string                  `json:"projectId"`
	DatabaseID string                  `json:"databaseId"`
	Path       string                  `json:"path"`
	ID         string                  `json:"id,omitempty"`
	Session    *connection.SessionView `json:"session,omitempty"`
}

type creator func(context.Context, *firestore.DocumentRef, map[string]any) error

func (a *App) ValidateNewDocument(input CreateInput) CreateResult {
	result, _, _ := a.prepareCreation(input, false)
	return result
}

func (a *App) CreateDocument(input CreateInput) CreateResult {
	return a.createDocument(input, explorer.CreateDocument)
}

func (a *App) createDocument(input CreateInput, submit creator) CreateResult {
	result, doc, fields := a.prepareCreation(input, true)
	if result.Code != "ok" {
		return result
	}

	sessions := &a.profiles.sessions
	// Revalidar após o codec, pois a sessão ou a autorização podem ter mudado.
	parent, _, err := sessions.Acquire(input.SessionID, true)
	if err != nil {
		result.Code, result.Message = profileMessage(err)
		return result
	}
	ctx, cancel := context.WithTimeout(parent, explorerTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		result.Code, result.Message = profileMessage(err)
		return result
	}
	result.Code, result.Message = writeMessage(submit(ctx, doc, fields))
	if result.Code == "created" || result.Code == "unknown_result" {
		result.Session = sessions.RecordWrites(input.SessionID, 1, result.Code == "created")
	}
	return result
}

func (a *App) prepareCreation(input CreateInput, write bool) (CreateResult, *firestore.DocumentRef, map[string]any) {
	result := CreateResult{Path: input.Collection}
	target := a.profiles.sessions.Snapshot()
	if target == nil || target.ID != input.SessionID {
		result.Code, result.Message = profileMessage(connection.ErrSessionClosed)
		return result, nil, nil
	}
	result.ProjectID, result.DatabaseID = target.ProjectID, target.DatabaseID
	_, client, err := a.profiles.sessions.Acquire(input.SessionID, write)
	if err != nil {
		result.Code, result.Message = profileMessage(err)
		return result, nil, nil
	}

	id := input.ID
	if input.IDMode == "auto" {
		// O SDK gera um ID de 20 caracteres. A validação usa o mesmo tamanho.
		id = strings.Repeat("a", 20)
	} else if input.IDMode != "custom" {
		result.Code, result.Message = "invalid_id", "Escolha ID automático ou personalizado."
		return result, nil, nil
	}
	if !explorer.ValidCreatePath(input.Collection, id) {
		result.Code, result.Message = "invalid_path", "Confira o caminho relativo da coleção e o ID do documento."
		return result, nil, nil
	}
	fields, err := codec.DecodeDocument(input.JSON, func(path string) *firestore.DocumentRef {
		if !explorer.ValidPath(path, true) {
			return nil
		}
		return client.Doc(path)
	})
	if err == nil {
		err = codec.CheckDocumentSize(input.Collection+"/"+id, fields)
	}
	if err != nil {
		result.Code, result.Message = "invalid_json", "Confira o JSON do documento."
		var field *codec.FieldError
		if errors.As(err, &field) {
			result.Field, result.Message = field.Path, field.Reason
		}
		return result, nil, nil
	}
	result.Code, result.Message = "ok", "JSON válido."
	if !write {
		return result, nil, nil
	}
	collection := client.Collection(input.Collection)
	doc := collection.Doc(id)
	if input.IDMode == "auto" {
		doc = collection.NewDoc()
	}
	result.ID, result.Path = doc.ID, input.Collection+"/"+doc.ID
	return result, doc, fields
}

func writeMessage(err error) (string, string) {
	if err == nil {
		return "created", "Documento criado."
	}
	switch status.Code(err) {
	case codes.AlreadyExists:
		return "already_exists", "Esse ID já está em uso. Confira o documento no destino indicado."
	case codes.PermissionDenied:
		return "permission", "O Firestore negou a criação. Confira a permissão IAM da conta de serviço."
	case codes.Unauthenticated:
		return "authentication", "A conta de serviço não pôde ser autenticada."
	case codes.InvalidArgument, codes.OutOfRange:
		return "invalid_json", "O Firestore rejeitou os dados ou os limites do documento."
	default:
		return "unknown_result", "Resultado desconhecido. Confira o documento no destino indicado antes de fazer outra tentativa."
	}
}
