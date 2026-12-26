package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carlosrsantos/fire-go/internal/config"
	"github.com/carlosrsantos/fire-go/internal/connection"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestProfileBindings(t *testing.T) {
	dir := t.TempDir()
	store := config.Store{Path: filepath.Join(dir, "connections.json")}
	a := new(App)
	a.profiles.store = store
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	credential, err := json.Marshal(map[string]string{
		"type": "service_account", "project_id": "sample-project",
		"client_email": "test@sample-project.iam.gserviceaccount.com",
		"token_uri":    "https://oauth2.googleapis.com/token",
		"private_key":  string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})),
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "ficticia.json")
	if err := os.WriteFile(path, credential, 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Primeiro", "Segundo"} {
		a.profiles.selection = CredentialSelection{Token: newID(), ProjectID: "sample-project"}
		a.profiles.credentialPath = path
		result := a.SaveProfile(ProfileInput{ProfileView: ProfileView{Name: name, ProjectID: "sample-project"}, CredentialToken: a.profiles.selection.Token})
		if result.Code != "ok" {
			t.Fatal(result.Message)
		}
	}
	restarted := new(App)
	restarted.profiles.store = store
	got := restarted.ListProfiles()
	if got.Code != "ok" || len(got.Profiles) != 2 {
		t.Fatalf("perfis após reiniciar: %+v", got)
	}
	first := got.Profiles[0]
	if first.Environment != connection.Unclassified || first.DatabaseID != "(default)" {
		t.Fatal(first)
	}
	first.Name = "Editado"
	first.ReadOnly = true
	if result := restarted.SaveProfile(ProfileInput{ProfileView: first}); result.Code != "ok" {
		t.Fatal(result.Message)
	}
	got = restarted.ListProfiles()
	if got.Profiles[0] != first {
		t.Fatalf("edição não preservada: %+v", got)
	}
	public, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(public), "ficticia.json") || strings.Contains(string(public), "private_key") {
		t.Fatal("dados da credencial chegaram aos bindings")
	}
	if result := restarted.RemoveProfile(first.ID); result.Code != "ok" {
		t.Fatal(result.Message)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("credencial original removida", err)
	}
	if err := os.Rename(path, path+".bak"); err != nil {
		t.Fatal(err)
	}
	remaining := restarted.ListProfiles().Profiles[0]
	if result := restarted.SaveProfile(ProfileInput{ProfileView: remaining}); result.Code != "credential_missing" {
		t.Fatal(result)
	}
}

func TestProfileErrorCategories(t *testing.T) {
	for _, tc := range []struct {
		status codes.Code
		code   string
	}{
		{codes.Unauthenticated, "authentication"},
		{codes.PermissionDenied, "permission"},
		{codes.Unavailable, "network"},
	} {
		code, message := profileMessage(status.Error(tc.status, "conteúdo interno"))
		if code != tc.code || strings.Contains(message, "conteúdo interno") {
			t.Fatalf("%s: %s", code, message)
		}
	}
}
