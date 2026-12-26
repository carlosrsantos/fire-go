package explorer

import (
	"context"
	"errors"

	"cloud.google.com/go/firestore"
)

const DiagnosticPath = "diagnostico/conexao"

var ErrInvalidData = errors.New("status de diagnóstico inválido")

func ReadDiagnostic(ctx context.Context, client *firestore.Client) (string, error) {
	doc, err := client.Doc(DiagnosticPath).Get(ctx)
	if err != nil {
		return "", err
	}
	value, err := doc.DataAt("status")
	status, ok := value.(string)
	if err != nil || !ok || status != "ok" {
		return "", ErrInvalidData
	}
	return status, nil
}
