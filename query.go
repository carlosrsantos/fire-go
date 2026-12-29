package main

import (
	"errors"
	"strings"

	"github.com/carlosrsantos/fire-go/internal/codec"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *App) FindDocument(id, collection, documentID string) ExplorerResult {
	path, err := explorer.DocumentPath(collection, documentID)
	if err != nil {
		return a.explorerResult(id, 0, err)
	}
	return a.GetDocument(id, path)
}

func (a *App) QueryDocuments(id, path, token string, options explorer.QueryOptions) ExplorerResult {
	target := a.profiles.sessions.Snapshot()
	if target == nil || target.ID != id {
		return a.explorerResult(id, 0, connection.ErrSessionClosed)
	}
	ctx, cancel, client, err := a.explorerClient(id)
	if err != nil {
		return a.explorerResult(id, 0, err)
	}
	defer cancel()
	page, reads, err := explorer.QueryDocuments(ctx, client, id, path, target.ProjectID, target.DatabaseID, token, options)
	result := a.explorerResult(id, reads, err)
	if result.Code == "session_closed" {
		return result
	}
	if err == nil {
		result.Page = &page
		return result
	}
	result.Code, result.Message = queryMessage(err)
	return result
}

func queryMessage(err error) (string, string) {
	var field *codec.FieldError
	switch {
	case status.Code(err) == codes.FailedPrecondition && strings.Contains(strings.ToLower(status.Convert(err).Message()), "index"):
		return "index_required", "Essa combinação requer um índice. Confira os índices no console do Firestore e tente novamente."
	case errors.Is(err, explorer.ErrQuery):
		return "invalid_query", "Confira o campo, o operador e o valor do filtro."
	case errors.As(err, &field):
		return "invalid_query", field.Reason
	case status.Code(err) == codes.InvalidArgument:
		return "invalid_query", "O Firestore rejeitou essa combinação de filtro e ordenação."
	default:
		return explorerMessage(err)
	}
}
