package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileFile(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "FireGo", "connections.json")}
	got, err := store.Read()
	if err != nil || len(got) != 0 {
		t.Fatalf("arquivo ausente: %v, %v", got, err)
	}
	profile := Profile{ID: "stable", Name: "Desenvolvimento", AuthType: "serviceAccount", CredentialsPath: "C:/keys/dev.json"}
	if err := store.Write([]Profile{profile}); err != nil {
		t.Fatal(err)
	}
	profile.ReadOnly = true
	if err := store.Write([]Profile{profile}); err != nil {
		t.Fatal(err)
	}
	got, err = store.Read()
	if err != nil || len(got) != 1 || got[0] != profile {
		t.Fatalf("perfil gravado: %v, %v", got, err)
	}
	raw, err := os.ReadFile(store.Path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "private_key") || strings.Contains(string(raw), "token") {
		t.Fatal("campo de credencial persistido")
	}
	if err := store.Write(got[:0]); err != nil {
		t.Fatal(err)
	}
	got, err = store.Read()
	if err != nil || len(got) != 0 {
		t.Fatalf("perfil removido: %v, %v", got, err)
	}
}

func TestUnsupportedProfileVersion(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), "connections.json")}
	if err := os.WriteFile(store.Path, []byte(`{"version":2,"connections":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(); err == nil {
		t.Fatal("versão desconhecida aceita")
	}
}
