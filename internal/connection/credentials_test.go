package connection

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCredentialValidation(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	privateKey := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	base := map[string]string{"project_id": "sample-project", "type": "service_account", "token_uri": tokenURL,
		"client_email": "firego@sample-project.iam.gserviceaccount.com", "private_key": privateKey}
	for _, tc := range []struct{ field, value string }{
		{"", ""},
		{"type", "authorized_user"},
		{"project_id", "../destino"},
		{"token_uri", "https://example.invalid/token"},
		{"auth_uri", "https://example.invalid/auth"},
		{"universe_domain", "example.invalid"},
		{"private_key", "irreconhecível"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			fields := make(map[string]string, len(base))
			for k, v := range base {
				fields[k] = v
			}
			if tc.field != "" {
				fields[tc.field] = tc.value
			}
			raw, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "account.json")
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			project, err := CredentialProject(path)
			if tc.field == "" {
				if err != nil || project != "sample-project" {
					t.Fatalf("projeto: %s, %v", project, err)
				}
				t.Setenv("FIRESTORE_EMULATOR_HOST", EmulatorHost)
				if _, err := PrepareCloud(path, project, "(default)"); !errors.Is(err, ErrEmulatorMode) {
					t.Fatal(err)
				}
				if err := os.Unsetenv("FIRESTORE_EMULATOR_HOST"); err != nil {
					t.Fatal(err)
				}
				if _, err := PrepareCloud(path, "other-project", "(default)"); !errors.Is(err, ErrProjectChanged) {
					t.Fatal(err)
				}
			} else if !errors.Is(err, ErrCredentialInvalid) {
				t.Fatal("credencial inválida aceita", err)
			}
		})
	}
}
