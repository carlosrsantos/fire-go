package explorer

import (
	"context"
	"fmt"
	"strings"

	"cloud.google.com/go/firestore"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"
)

type BatchItem struct {
	Document *firestore.DocumentRef
	Fields   map[string]any
}

func CommitBatch(ctx context.Context, client *firestore.Client, items []BatchItem) error {
	batch := client.Batch()
	for _, item := range items {
		batch.Create(item.Document, item.Fields)
	}
	_, err := batch.Commit(ctx)
	return err
}

// BatchConflictID expõe somente IDs do próprio lote, nunca a mensagem remota.
func BatchConflictID(err error, items []BatchItem) string {
	st := status.Convert(err)
	for _, detail := range st.Details() {
		resource, ok := detail.(*errdetails.ResourceInfo)
		if !ok {
			continue
		}
		for _, item := range items {
			if resource.ResourceName == item.Document.Path {
				return item.Document.ID
			}
		}
	}
	// O emulador também pode indicar o nome no texto, sem ResourceInfo.
	for _, item := range items {
		for _, pattern := range []string{"Document '" + item.Document.Path + "' already exists", "Document already exists: " + item.Document.Path} {
			if st.Message() == pattern || strings.HasSuffix(st.Message(), fmt.Sprintf(": %s", pattern)) {
				return item.Document.ID
			}
		}
	}
	return ""
}
