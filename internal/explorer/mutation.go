package explorer

import (
	"context"
	"errors"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrConflict = errors.New("versão do documento mudou")

// partialUpdates preserva campos omitidos em mapas. Chaves são segmentos literais.
func partialUpdates(fields map[string]any, prefix firestore.FieldPath) []firestore.Update {
	var updates []firestore.Update
	for key, value := range fields {
		path := make(firestore.FieldPath, len(prefix)+1)
		copy(path, prefix)
		path[len(prefix)] = key
		if nested, ok := value.(map[string]any); ok && len(nested) > 0 {
			updates = append(updates, partialUpdates(nested, path)...)
			continue
		}
		updates = append(updates, firestore.Update{FieldPath: path, Value: value})
	}
	return updates
}

func UpdatePartial(ctx context.Context, doc *firestore.DocumentRef, version time.Time, fields map[string]any) error {
	_, err := doc.Update(ctx, partialUpdates(fields, nil), firestore.LastUpdateTime(version))
	return err
}

func DeleteVersion(ctx context.Context, doc *firestore.DocumentRef, version time.Time) error {
	_, err := doc.Delete(ctx, firestore.LastUpdateTime(version))
	return err
}

// ReplaceVersion lê a versão e faz Set na mesma transação. ready indica que
// a execução chegou ao commit, cujo resultado pode ser incerto.
func ReplaceVersion(ctx context.Context, client *firestore.Client, doc *firestore.DocumentRef, version time.Time, fields map[string]any, authorize func() error) (reads int, ready bool, err error) {
	err = client.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		snapshot, err := tx.Get(doc)
		if err == nil || status.Code(err) == codes.NotFound {
			reads++
		}
		if err != nil {
			return err
		}
		if !snapshot.UpdateTime.Equal(version) {
			return ErrConflict
		}
		if err := authorize(); err != nil {
			return err
		}
		if err := tx.Set(doc, fields); err != nil {
			return err
		}
		ready = true
		return nil
	}, firestore.MaxAttempts(1))
	return reads, ready, err
}
