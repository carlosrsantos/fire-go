package main

import (
	"context"
	"errors"
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/carlosrsantos/fire-go/internal/codec"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
)

type BatchInput struct {
	SessionID  string `json:"sessionId"`
	Collection string `json:"collection"`
	IDMode     string `json:"idMode"`
	JSON       string `json:"json"`
}

type BatchResult struct {
	Code       string                  `json:"code"`
	Message    string                  `json:"message"`
	Item       int                     `json:"item,omitempty"`
	Field      string                  `json:"field,omitempty"`
	Count      int                     `json:"count"`
	ProjectID  string                  `json:"projectId"`
	DatabaseID string                  `json:"databaseId"`
	Path       string                  `json:"path"`
	IDs        []string                `json:"ids,omitempty"`
	ConflictID string                  `json:"conflictId,omitempty"`
	Session    *connection.SessionView `json:"session,omitempty"`
}

type batchCommitter func(context.Context, *firestore.Client, []explorer.BatchItem) error

func (a *App) ValidateBatch(input BatchInput) BatchResult {
	result, _ := a.prepareBatch(input, false)
	return result
}

func (a *App) CreateBatch(input BatchInput) BatchResult {
	return a.createBatch(input, explorer.CommitBatch)
}

func (a *App) createBatch(input BatchInput, submit batchCommitter) BatchResult {
	result, items := a.prepareBatch(input, true)
	if result.Code != "ok" {
		return result
	}

	sessions := &a.profiles.sessions
	parent, client, err := sessions.Acquire(input.SessionID, true)
	if err != nil {
		result.Code, result.Message = profileMessage(err)
		return result
	}
	ctx, cancel := context.WithTimeout(parent, explorerTimeout)
	defer cancel()
	if err = ctx.Err(); err != nil {
		result.Code, result.Message = profileMessage(err)
		return result
	}
	err = submit(ctx, client, items)
	result.Code, result.Message = writeMessage(err)
	switch result.Code {
	case "created":
		result.Message = fmt.Sprintf("Lote criado. %d documento(s).", result.Count)
		result.Session = sessions.RecordWrites(input.SessionID, result.Count, true)
	case "already_exists":
		result.Message = "Um ID já está em uso. O Firestore rejeitou o lote em conflito."
		result.ConflictID = explorer.BatchConflictID(err, items)
	case "unknown_result":
		result.Message = "Resultado desconhecido. Confira os IDs no destino indicado antes de tentar novamente."
		result.Session = sessions.RecordWrites(input.SessionID, result.Count, false)
	case "invalid_json":
		result.Message = "O Firestore rejeitou os dados ou os limites do lote."
	case "permission":
		result.Message = "O Firestore negou a criação do lote. Confira a permissão IAM da conta de serviço."
	}
	return result
}

func (a *App) prepareBatch(input BatchInput, write bool) (BatchResult, []explorer.BatchItem) {
	result := BatchResult{Path: input.Collection}
	target := a.profiles.sessions.Snapshot()
	if target == nil || target.ID != input.SessionID {
		result.Code, result.Message = profileMessage(connection.ErrSessionClosed)
		return result, nil
	}
	result.ProjectID, result.DatabaseID = target.ProjectID, target.DatabaseID
	_, client, err := a.profiles.sessions.Acquire(input.SessionID, write)
	if err != nil {
		result.Code, result.Message = profileMessage(err)
		return result, nil
	}

	if input.IDMode != "custom" && input.IDMode != "auto" {
		result.Code, result.Message = "invalid_id", "Selecione o modo de IDs do lote."
		return result, nil
	}
	const idProbe = "aaaaaaaaaaaaaaaaaaaa" // O SDK gera IDs automáticos com 20 caracteres.
	if !explorer.ValidCreatePath(input.Collection, idProbe) {
		result.Code, result.Message = "invalid_path", "Confira o caminho relativo da coleção."
		return result, nil
	}
	custom := input.IDMode == "custom"
	database := "projects/" + target.ProjectID + "/databases/" + target.DatabaseID
	collection := client.Collection(input.Collection)
	size := explorer.CommitBaseSize(database)
	var items []explorer.BatchItem
	var validatedIDs []string
	count, err := codec.DecodeBatch(input.JSON, custom, func(path string) *firestore.DocumentRef {
		if !explorer.ValidPath(path, true) {
			return nil
		}
		return client.Doc(path)
	}, func(id string, fields map[string]any) error {
		if !custom {
			id = idProbe
		}
		if !explorer.ValidCreatePath(input.Collection, id) {
			return &codec.FieldError{Path: "/id", Reason: "ID de documento inválido."}
		}
		relative := input.Collection + "/" + id
		if err := codec.CheckDocumentSize(relative, fields); err != nil {
			var field *codec.FieldError
			if custom && errors.As(err, &field) {
				return &codec.FieldError{Path: "/data" + field.Path, Reason: field.Reason}
			}
			return err
		}
		size += explorer.CommitCreateSize(database+"/documents/"+relative, fields)
		if size > explorer.MaxCommitRequestBytes {
			return &codec.FieldError{Reason: "O lote ultrapassa o limite de tamanho da requisição (18 MiB)."}
		}
		if write {
			items = append(items, explorer.BatchItem{Document: collection.Doc(id), Fields: fields})
		} else if custom {
			validatedIDs = append(validatedIDs, id)
		}
		return nil
	})
	if err != nil {
		result.Code, result.Message = "invalid_json", "Confira o JSON do lote."
		var item *codec.BatchError
		var field *codec.FieldError
		if errors.As(err, &item) {
			result.Item = item.Item
		}
		if errors.As(err, &field) {
			result.Field, result.Message = field.Path, field.Reason
		}
		return result, nil
	}
	result.Count = count
	result.Code, result.Message = "ok", fmt.Sprintf("%d documento(s) válido(s).", count)
	if !write {
		result.IDs = validatedIDs
		return result, nil
	}

	// Os IDs definitivos mantêm o tamanho usado no preflight e são fixados antes do commit.
	result.IDs = make([]string, 0, count)
	used := make(map[string]bool, count)
	for i := range items {
		if !custom {
			for {
				doc := collection.NewDoc()
				if used[doc.ID] {
					continue
				}
				items[i].Document = doc
				used[doc.ID] = true
				break
			}
		}
		result.IDs = append(result.IDs, items[i].Document.ID)
	}
	return result, items
}
