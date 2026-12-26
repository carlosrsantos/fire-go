package main

import (
	"context"
	"errors"
	"time"

	"github.com/carlosrsantos/fire-go/internal/config"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/carlosrsantos/fire-go/internal/explorer"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type App struct {
	ctx      context.Context
	cancel   context.CancelFunc
	profiles profileState
}

type DiagnosticResult struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

func (a *App) startup(ctx context.Context) {
	a.ctx, a.cancel = context.WithCancel(ctx)
	a.profiles.store, a.profiles.storeErr = config.UserStore()
}
func (a *App) shutdown(context.Context) {
	a.cancel()
	a.profiles.sessions.Close()
}

func (a *App) TestEmulatorRead() DiagnosticResult {
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Second)
	defer cancel()
	client, err := connection.OpenEmulator(ctx)
	if err != nil {
		return diagnosticError(err)
	}
	defer client.Close()
	value, err := explorer.ReadDiagnostic(ctx, client)
	if err != nil {
		return diagnosticError(err)
	}
	return DiagnosticResult{Code: "ok", Message: "Leitura concluída", Status: value}
}

func diagnosticError(err error) DiagnosticResult {
	switch {
	case errors.Is(err, connection.ErrInvalidHost):
		return DiagnosticResult{Code: "invalid_host", Message: "Defina FIRESTORE_EMULATOR_HOST como " + connection.EmulatorHost + " e reabra o FireGo pelo terminal."}
	case errors.Is(err, explorer.ErrInvalidData):
		return DiagnosticResult{Code: "invalid_data", Message: "Confira se o campo status do documento contém o texto “ok”."}
	case status.Code(err) == codes.NotFound:
		return DiagnosticResult{Code: "not_found", Message: "Prepare o documento de diagnóstico e tente novamente."}
	case errors.Is(err, context.DeadlineExceeded), status.Code(err) == codes.DeadlineExceeded, status.Code(err) == codes.Unavailable:
		return DiagnosticResult{Code: "unavailable", Message: "O emulador não respondeu. Confira se está em execução na porta 8080."}
	default:
		return DiagnosticResult{Code: "unexpected", Message: "Não foi possível concluir a leitura. Confira o ambiente local e tente novamente."}
	}
}
