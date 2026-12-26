package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/carlosrsantos/fire-go/internal/config"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const accessTimeout = 10 * time.Second

var (
	errProfileData    = errors.New("dados de perfil inválidos")
	errProfileMissing = errors.New("perfil ausente")
	errConfig         = errors.New("configuração local indisponível")
)

type profileState struct {
	mu             sync.Mutex
	store          config.Store
	storeErr       error
	selection      CredentialSelection
	credentialPath string
	sessions       connection.Sessions
}

type CredentialSelection struct {
	Token     string `json:"token"`
	ProjectID string `json:"projectId"`
}

type ProfileView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ProjectID   string `json:"projectId"`
	DatabaseID  string `json:"databaseId"`
	Environment string `json:"environment"`
	ReadOnly    bool   `json:"readOnly"`
}

type ProfileInput struct {
	ProfileView
	CredentialToken string `json:"credentialToken"`
}

type ProfileResult struct {
	Code      string                  `json:"code"`
	Message   string                  `json:"message"`
	Profiles  []ProfileView           `json:"profiles,omitempty"`
	Selection *CredentialSelection    `json:"selection,omitempty"`
	Session   *connection.SessionView `json:"session,omitempty"`
}

func newID() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (a *App) response(err error) ProfileResult {
	code, message := profileMessage(err)
	return ProfileResult{Code: code, Message: message, Session: a.profiles.sessions.Snapshot()}
}

func (a *App) listProfiles() ([]config.Profile, error) {
	if a.profiles.storeErr != nil {
		return nil, errConfig
	}
	profiles, err := a.profiles.store.Read()
	if err != nil {
		return nil, errConfig
	}
	return profiles, nil
}

func (a *App) ListProfiles() ProfileResult {
	state := &a.profiles
	state.mu.Lock()
	defer state.mu.Unlock()
	profiles, err := a.listProfiles()
	result := a.response(err)
	if err == nil {
		result.Profiles = make([]ProfileView, 0, len(profiles))
		for _, p := range profiles {
			result.Profiles = append(result.Profiles, ProfileView{p.ID, p.Name, p.ProjectID, p.DatabaseID, p.Environment, p.ReadOnly})
		}
	}
	return result
}

func (a *App) ChooseCredential() ProfileResult {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Selecionar credencial de conta de serviço",
		Filters: []runtime.FileFilter{{DisplayName: "Arquivos JSON", Pattern: "*.json"}},
	})
	if err != nil {
		return a.response(connection.ErrCredentialInvalid)
	}
	if path == "" {
		return a.response(nil)
	}
	project, err := connection.CredentialProject(path)
	if err != nil {
		return a.response(err)
	}
	state := &a.profiles
	state.mu.Lock()
	defer state.mu.Unlock()
	selection := CredentialSelection{Token: newID(), ProjectID: project}
	state.selection = selection
	state.credentialPath = path
	result := a.response(nil)
	result.Selection = &selection
	return result
}

func (a *App) DiscardCredential(token string) {
	state := &a.profiles
	state.mu.Lock()
	defer state.mu.Unlock()
	if token != "" && token == state.selection.Token {
		state.clearSelection()
	}
}

func (s *profileState) clearSelection() {
	s.selection = CredentialSelection{}
	s.credentialPath = ""
}

func profileByID(profiles []config.Profile, id string) int {
	for i, p := range profiles {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func (a *App) draft(input ProfileInput, original config.Profile) (config.Profile, error) {
	state := &a.profiles
	name := strings.TrimSpace(input.Name)
	database := strings.TrimSpace(input.DatabaseID)
	if database == "" {
		database = "(default)"
	}
	env := input.Environment
	switch env {
	case "":
		env = connection.Unclassified
	case connection.Development, connection.Staging, connection.Production, connection.Unclassified:
	default:
		return config.Profile{}, errProfileData
	}
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return config.Profile{}, errProfileData
	}
	path := original.CredentialsPath
	project := original.ProjectID
	if input.CredentialToken != "" {
		if input.CredentialToken != state.selection.Token {
			return config.Profile{}, connection.ErrCredentialMissing
		}
		path = state.credentialPath
		project = state.selection.ProjectID
	}
	if path == "" {
		return config.Profile{}, connection.ErrCredentialMissing
	}
	if input.ProjectID != project {
		return config.Profile{}, connection.ErrProjectChanged
	}
	if err := connection.ValidateTarget(project, database); err != nil {
		return config.Profile{}, err
	}
	actualProject, err := connection.CredentialProject(path)
	if err != nil {
		return config.Profile{}, err
	}
	if actualProject != project {
		return config.Profile{}, connection.ErrProjectChanged
	}
	return config.Profile{ID: original.ID, Name: name, ProjectID: project, DatabaseID: database, AuthType: "serviceAccount", CredentialsPath: path, Environment: env, ReadOnly: input.ReadOnly}, nil
}

func (a *App) formProfile(input ProfileInput) (config.Profile, error) {
	var original config.Profile
	if input.ID != "" {
		profiles, err := a.listProfiles()
		if err != nil {
			return original, err
		}
		i := profileByID(profiles, input.ID)
		if i < 0 {
			return original, errProfileMissing
		}
		original = profiles[i]
	}
	return a.draft(input, original)
}

func (a *App) SaveProfile(input ProfileInput) ProfileResult {
	state := &a.profiles
	state.mu.Lock()
	defer state.mu.Unlock()
	profiles, err := a.listProfiles()
	if err != nil {
		return a.response(err)
	}
	index := profileByID(profiles, input.ID)
	var original config.Profile
	if input.ID != "" {
		if index < 0 {
			return a.response(errProfileMissing)
		}
		original = profiles[index]
	}
	p, err := a.draft(input, original)
	if err != nil {
		return a.response(err)
	}
	if index < 0 {
		p.ID = newID()
		profiles = append(profiles, p)
	} else {
		profiles[index] = p
	}
	if err := state.store.Write(profiles); err != nil {
		return a.response(errConfig)
	}
	if index >= 0 {
		state.sessions.CloseProfile(p.ID)
	}
	if input.CredentialToken != "" {
		state.clearSelection()
	}
	return a.response(nil)
}

func (a *App) RemoveProfile(id string) ProfileResult {
	state := &a.profiles
	state.mu.Lock()
	defer state.mu.Unlock()
	profiles, err := a.listProfiles()
	if err != nil {
		return a.response(err)
	}
	i := profileByID(profiles, id)
	if i < 0 {
		return a.response(errProfileMissing)
	}
	profiles = append(profiles[:i], profiles[i+1:]...)
	if err := state.store.Write(profiles); err != nil {
		return a.response(errConfig)
	}
	state.sessions.CloseProfile(id)
	return a.response(nil)
}

// TestProfile testa o rascunho e mantém a sessão atual.
func (a *App) TestProfile(input ProfileInput) ProfileResult {
	state := &a.profiles
	state.mu.Lock()
	p, err := a.formProfile(input)
	state.mu.Unlock()
	if err != nil {
		return a.response(err)
	}
	open, err := connection.PrepareCloud(p.CredentialsPath, p.ProjectID, p.DatabaseID)
	if err != nil {
		return a.response(err)
	}
	ctx, cancel := context.WithTimeout(a.ctx, accessTimeout)
	defer cancel()
	client, err := open(ctx)
	if err != nil {
		return a.response(err)
	}
	client.Close()
	result := a.response(nil)
	result.Message = "Acesso confirmado pela leitura de coleções."
	return result
}

func (a *App) Connect(profileID string, input ProfileInput) ProfileResult {
	state := &a.profiles
	state.mu.Lock()
	p, err := a.connectionProfile(profileID, input)
	if err != nil {
		state.mu.Unlock()
		return a.response(err)
	}
	open, err := connection.PrepareCloud(p.CredentialsPath, p.ProjectID, p.DatabaseID)
	if err != nil {
		state.mu.Unlock()
		return a.response(err)
	}
	target := connection.Target{ProfileID: p.ID, ProjectID: p.ProjectID, DatabaseID: p.DatabaseID, Environment: p.Environment, ReadOnly: p.ReadOnly}
	candidate, err := state.sessions.Begin(a.ctx, target)
	state.mu.Unlock()
	if err != nil {
		return a.response(err)
	}
	ctx, cancel := context.WithTimeout(candidate.Context(), accessTimeout)
	defer cancel()
	client, err := open(ctx)
	err = state.sessions.Finish(candidate, client, err)
	if err == nil && profileID == "" {
		a.DiscardCredential(input.CredentialToken)
	}
	return a.response(err)
}

func (a *App) connectionProfile(id string, input ProfileInput) (config.Profile, error) {
	if id == "" {
		input.ID = ""
		return a.formProfile(input)
	}
	profiles, err := a.listProfiles()
	if err != nil {
		return config.Profile{}, err
	}
	i := profileByID(profiles, id)
	if i < 0 {
		return config.Profile{}, errProfileMissing
	}
	p := profiles[i]
	if p.AuthType != "serviceAccount" {
		return config.Profile{}, connection.ErrCredentialInvalid
	}
	return p, nil
}

func (a *App) CancelConnection() {
	state := &a.profiles
	state.mu.Lock()
	defer state.mu.Unlock()
	state.sessions.CancelOpening()
}

func (a *App) Disconnect(id string) ProfileResult {
	return a.response(a.profiles.sessions.Disconnect(id))
}

func (a *App) SetProductionWrite(id string, project string, database string, enabled bool) ProfileResult {
	return a.response(a.profiles.sessions.SetProductionWrite(id, project, database, enabled))
}

func profileMessage(err error) (string, string) {
	switch {
	case err == nil:
		return "ok", ""
	case errors.Is(err, connection.ErrCredentialMissing):
		return "credential_missing", "Selecione novamente o arquivo de credenciais."
	case errors.Is(err, connection.ErrCredentialInvalid):
		return "credential_invalid", "Selecione um JSON válido de conta de serviço do Google Cloud."
	case errors.Is(err, connection.ErrProjectChanged):
		return "project_changed", "Selecione a credencial e confirme novamente o projeto."
	case errors.Is(err, connection.ErrInvalidTarget):
		return "invalid_target", "Confira o identificador do projeto e do banco."
	case errors.Is(err, connection.ErrEmulatorMode):
		return "emulator_mode", "Feche o FireGo, remova FIRESTORE_EMULATOR_HOST do terminal e reabra para conectar à nuvem."
	case errors.Is(err, errProfileData):
		return "invalid_profile", "Confira o nome e o ambiente do perfil."
	case errors.Is(err, errProfileMissing):
		return "profile_missing", "O perfil foi removido. Atualize a lista."
	case errors.Is(err, errConfig):
		return "config", "Não foi possível acessar a configuração local do FireGo. Confira o arquivo connections.json e as permissões da pasta."
	case errors.Is(err, context.Canceled), errors.Is(err, connection.ErrSessionClosed), status.Code(err) == codes.Canceled:
		return "session_closed", "A conexão foi encerrada."
	case errors.Is(err, connection.ErrReadOnly):
		return "read_only", "Esta sessão está em modo somente leitura."
	case errors.Is(err, connection.ErrConnecting):
		return "busy", "Uma conexão já está em andamento."
	case status.Code(err) == codes.Unauthenticated:
		return "authentication", "Não foi possível autenticar a conta de serviço. Confira se a chave está ativa."
	case status.Code(err) == codes.PermissionDenied:
		return "permission", "A conta de serviço não tem permissão para listar coleções neste banco."
	case status.Code(err) == codes.NotFound:
		return "not_found", "O banco informado não foi encontrado."
	case errors.Is(err, context.DeadlineExceeded), status.Code(err) == codes.DeadlineExceeded, status.Code(err) == codes.Unavailable:
		return "network", "O Firestore não respondeu. Confira a rede e tente novamente."
	default:
		return "unexpected", "Não foi possível concluir a operação. Confira a configuração e tente novamente."
	}
}
