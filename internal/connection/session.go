package connection

import (
	"context"
	"errors"
	"strconv"
	"sync"

	"cloud.google.com/go/firestore"
)

const (
	Development  = "development"
	Staging      = "staging"
	Production   = "production"
	Unclassified = "unclassified"
)

var (
	ErrSessionClosed = errors.New("sessão encerrada")
	ErrReadOnly      = errors.New("sessão somente leitura")
	ErrConnecting    = errors.New("conexão em andamento")
)

type Target struct {
	ProfileID   string
	ProjectID   string
	DatabaseID  string
	Environment string
	ReadOnly    bool
	Emulator    bool
}

type SessionView struct {
	ID                      string `json:"id"`
	ProfileID               string `json:"profileId"`
	ProjectID               string `json:"projectId"`
	DatabaseID              string `json:"databaseId"`
	Environment             string `json:"environment"`
	WriteEnabled            bool   `json:"writeEnabled"`
	CanAuthorize            bool   `json:"canAuthorize"`
	Emulator                bool   `json:"emulator"`
	Reads                   int    `json:"reads"`
	Writes                  int    `json:"writes"`
	WriteEstimateIncomplete bool   `json:"writeEstimateIncomplete"`
	Deletes                 int    `json:"deletes"`
}

// Attempt vincula a abertura e o contexto ao destino selecionado.
type Attempt struct {
	target                  Target
	id                      string
	ctx                     context.Context
	cancel                  context.CancelFunc
	client                  *firestore.Client
	authorized              bool
	reads                   int
	writes                  int
	deletes                 int
	writeEstimateIncomplete bool
}

func (s *Attempt) Context() context.Context { return s.ctx }

func (s *Attempt) writable() bool {
	if s.target.ReadOnly {
		return false
	}
	switch s.target.Environment {
	case Development, Staging:
		return true
	case Production:
		return s.authorized
	default:
		return false
	}
}

type Sessions struct {
	mu      sync.Mutex
	nextID  uint64
	pending *Attempt
	active  *Attempt
}

func (s *Sessions) Begin(ctx context.Context, target Target) (*Attempt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.pending != nil {
		return nil, ErrConnecting
	}
	s.stopActive()
	s.nextID++
	ctx, cancel := context.WithCancel(ctx)
	candidate := &Attempt{target: target, id: strconv.FormatUint(s.nextID, 10), ctx: ctx, cancel: cancel}
	s.pending = candidate
	return candidate, nil
}

func (s *Sessions) Finish(candidate *Attempt, client *firestore.Client, openErr error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != candidate {
		if client != nil {
			client.Close()
		}
		return ErrSessionClosed
	}
	s.pending = nil
	if openErr != nil || candidate.ctx.Err() != nil {
		candidate.cancel()
		if client != nil {
			client.Close()
		}
		if openErr != nil {
			return openErr
		}
		return ErrSessionClosed
	}
	candidate.client = client
	candidate.reads++
	s.active = candidate
	return nil
}

func (s *Sessions) stopActive() {
	if s.active != nil {
		s.active.cancel()
		s.active.client.Close()
		s.active = nil
	}
}

func (s *Sessions) stopPending() {
	if s.pending != nil {
		s.pending.cancel()
		// Finish libera a tentativa depois que o cliente em abertura for fechado.
	}
}

func (s *Sessions) CancelOpening() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopPending()
}

func (s *Sessions) Disconnect(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil || s.active.id != id {
		return ErrSessionClosed
	}
	s.stopActive()
	return nil
}

func (s *Sessions) CloseProfile(profileID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != nil && s.pending.target.ProfileID == profileID {
		s.stopPending()
	}
	if s.active != nil && s.active.target.ProfileID == profileID {
		s.stopActive()
	}
}

func (s *Sessions) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopPending()
	s.stopActive()
}

func (s *Sessions) Snapshot() *SessionView {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sessionView(s.active)
}

// RecordReads contabiliza a leitura apenas enquanto a sessão correspondente estiver ativa.
func (s *Sessions) RecordReads(id string, count int) *SessionView {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil || s.active.id != id {
		return nil
	}
	s.active.reads += count
	return sessionView(s.active)
}

// RecordWrites registra criações confirmadas ou uma confirmação perdida na sessão de origem.
func (s *Sessions) RecordWrites(id string, count int, confirmed bool) *SessionView {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil || s.active.id != id {
		return nil
	}
	if confirmed {
		s.active.writes += count
	} else {
		s.active.writeEstimateIncomplete = true
	}
	return sessionView(s.active)
}

func (s *Sessions) RecordDelete(id string) *SessionView {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil || s.active.id != id {
		return nil
	}
	s.active.deletes++
	return sessionView(s.active)
}

func sessionView(a *Attempt) *SessionView {
	if a == nil {
		return nil
	}
	return &SessionView{ID: a.id, ProfileID: a.target.ProfileID, ProjectID: a.target.ProjectID, DatabaseID: a.target.DatabaseID,
		Environment: a.target.Environment, WriteEnabled: a.writable(), CanAuthorize: a.target.Environment == Production && !a.target.ReadOnly,
		Reads: a.reads, Writes: a.writes, Deletes: a.deletes, WriteEstimateIncomplete: a.writeEstimateIncomplete, Emulator: a.target.Emulator}
}

func (s *Sessions) SetProductionWrite(id string, project string, database string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.active
	if a == nil || a.id != id || a.target.ProjectID != project || a.target.DatabaseID != database {
		return ErrSessionClosed
	}
	if a.target.Environment != Production || a.target.ReadOnly {
		return ErrReadOnly
	}
	a.authorized = enabled
	return nil
}

// Acquire captura o cliente e o contexto da mesma sessão antes de uma operação.
func (s *Sessions) Acquire(id string, write bool) (context.Context, *firestore.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.active
	if a == nil || a.id != id || a.ctx.Err() != nil {
		return nil, nil, ErrSessionClosed
	}
	if write && !a.writable() {
		return nil, nil, ErrReadOnly
	}
	return a.ctx, a.client, nil
}
