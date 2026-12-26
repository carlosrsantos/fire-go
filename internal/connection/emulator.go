package connection

import (
	"context"
	"errors"
	"os"

	"cloud.google.com/go/firestore"
)

const EmulatorHost = "127.0.0.1:8080"
const DemoProject = "demo-firego"

var ErrInvalidHost = errors.New("endereço inválido para o emulador")

func OpenEmulator(ctx context.Context) (*firestore.Client, error) {
	// Sem essa variável o SDK tentaria usar o serviço real.
	if os.Getenv("FIRESTORE_EMULATOR_HOST") != EmulatorHost {
		return nil, ErrInvalidHost
	}
	return firestore.NewClient(ctx, DemoProject)
}
