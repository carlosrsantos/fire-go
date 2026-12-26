package connection

import (
	"errors"
	"testing"

	"cloud.google.com/go/firestore"
)

func testClient(t *testing.T) *firestore.Client {
	t.Helper()
	t.Setenv("FIRESTORE_EMULATOR_HOST", EmulatorHost)
	client, err := OpenEmulator(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func openTestSession(t *testing.T, s *Sessions, target Target) *SessionView {
	t.Helper()
	candidate, err := s.Begin(t.Context(), target)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Finish(candidate, testClient(t), nil); err != nil {
		t.Fatal(err)
	}
	return s.Snapshot()
}

func TestWritePolicy(t *testing.T) {
	for _, tc := range []struct {
		env                              string
		readOnly, writable, canAuthorize bool
	}{
		{Development, false, true, false},
		{Staging, false, true, false},
		{Unclassified, false, false, false},
		{"outro", false, false, false},
		{Production, false, false, true},
		{Production, true, false, false},
		{Development, true, false, false},
	} {
		var s Sessions
		view := openTestSession(t, &s, Target{ProjectID: "demo-firego", DatabaseID: "(default)", Environment: tc.env, ReadOnly: tc.readOnly})
		if view.WriteEnabled != tc.writable || view.CanAuthorize != tc.canAuthorize || view.Reads != 1 || view.Writes != 0 || view.Deletes != 0 {
			t.Errorf("política de %s: %+v", tc.env, view)
		}
		_, _, err := s.Acquire(view.ID, true)
		if tc.writable && err != nil || !tc.writable && !errors.Is(err, ErrReadOnly) {
			t.Errorf("escrita em %s: %v", tc.env, err)
		}
		err = s.SetProductionWrite(view.ID, view.ProjectID, view.DatabaseID, true)
		if tc.canAuthorize {
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err = s.Acquire(view.ID, true); err != nil {
				t.Fatal(err)
			}
			if err = s.SetProductionWrite(view.ID, view.ProjectID, view.DatabaseID, false); err != nil {
				t.Fatal(err)
			}
			if s.Snapshot().WriteEnabled {
				t.Fatal("autorização não revogada")
			}
		} else if !errors.Is(err, ErrReadOnly) {
			t.Fatal(err)
		}
		s.Close()
	}
}

func TestSwitchCancelsOldSessionAndDropsAuthorization(t *testing.T) {
	var s Sessions
	defer s.Close()
	target := Target{ProfileID: "one", ProjectID: "demo-firego", DatabaseID: "(default)", Environment: Production}
	old := openTestSession(t, &s, target)
	if err := s.SetProductionWrite(old.ID, target.ProjectID, target.DatabaseID, true); err != nil {
		t.Fatal(err)
	}
	oldCtx, oldClient, err := s.Acquire(old.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	next := openTestSession(t, &s, target)
	if old.ID == next.ID || oldCtx.Err() == nil || next.WriteEnabled {
		t.Fatalf("reconexão incorreta: %+v", next)
	}
	if _, _, err := s.Acquire(old.ID, false); !errors.Is(err, ErrSessionClosed) {
		t.Fatal(err)
	}
	if err := s.SetProductionWrite(old.ID, target.ProjectID, target.DatabaseID, true); !errors.Is(err, ErrSessionClosed) {
		t.Fatal(err)
	}
	if err := s.SetProductionWrite(next.ID, target.ProjectID, "outro-banco", true); !errors.Is(err, ErrSessionClosed) {
		t.Fatal(err)
	}
	if _, nextClient, err := s.Acquire(next.ID, false); err != nil || oldClient == nextClient {
		t.Fatal("cliente reaproveitado")
	}
	failing, err := s.Begin(t.Context(), target)
	if err != nil {
		t.Fatal(err)
	}
	failure := errors.New("falha de leitura")
	if err := s.Finish(failing, nil, failure); !errors.Is(err, failure) || s.Snapshot() != nil {
		t.Fatal("a troca com falha deixou uma sessão ativa")
	}
}

func TestOpeningCancelledBeforePublish(t *testing.T) {
	for _, action := range []string{"cancelar", "remover perfil", "fechar aplicativo"} {
		t.Run(action, func(t *testing.T) {
			var s Sessions
			candidate, err := s.Begin(t.Context(), Target{ProfileID: "one"})
			if err != nil {
				t.Fatal(err)
			}
			switch action {
			case "cancelar":
				s.CancelOpening()
			case "remover perfil":
				s.CloseProfile("one")
			default:
				s.Close()
			}
			if candidate.Context().Err() == nil {
				t.Fatal("abertura ainda em andamento")
			}
			if err := s.Finish(candidate, testClient(t), nil); !errors.Is(err, ErrSessionClosed) || s.Snapshot() != nil {
				t.Fatal("um cliente cancelado foi publicado")
			}
		})
	}
}
