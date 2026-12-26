package connection

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

const tokenURL = "https://oauth2.googleapis.com/token"
const maxCredentialBytes = 64 * 1024

var (
	ErrCredentialMissing = errors.New("credencial ausente")
	ErrCredentialInvalid = errors.New("credencial inválida")
	ErrProjectChanged    = errors.New("projeto da credencial mudou")
	ErrEmulatorMode      = errors.New("modo emulador ativo")
	ErrInvalidTarget     = errors.New("destino inválido")
	projectID            = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)
	databaseID           = regexp.MustCompile(`^[a-z][a-z0-9-]{2,61}[a-z0-9]$`)
)

type serviceAccount struct {
	Type         string `json:"type"`
	ProjectID    string `json:"project_id"`
	PrivateKeyID string `json:"private_key_id,omitempty"`
	PrivateKey   string `json:"private_key"`
	ClientEmail  string `json:"client_email"`
	TokenURI     string `json:"token_uri"`
	Universe     string `json:"universe_domain"`
}

func ValidateTarget(project, database string) error {
	if !projectID.MatchString(project) || (database != "(default)" && !databaseID.MatchString(database)) {
		return ErrInvalidTarget
	}
	return nil
}

func realMode() error {
	if _, exists := os.LookupEnv("FIRESTORE_EMULATOR_HOST"); exists {
		return ErrEmulatorMode
	}
	return nil
}

func CredentialProject(path string) (string, error) {
	account, err := readCredential(path)
	return account.ProjectID, err
}

func readCredential(path string) (serviceAccount, error) {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") {
		return serviceAccount{}, ErrCredentialInvalid
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, os.ErrNotExist) {
		return serviceAccount{}, ErrCredentialMissing
	}
	if err != nil || strings.HasPrefix(resolved, `\\`) {
		return serviceAccount{}, ErrCredentialInvalid
	}
	info, err := os.Stat(resolved)
	if errors.Is(err, os.ErrNotExist) {
		return serviceAccount{}, ErrCredentialMissing
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxCredentialBytes {
		return serviceAccount{}, ErrCredentialInvalid
	}
	f, err := os.Open(resolved)
	if errors.Is(err, os.ErrNotExist) {
		return serviceAccount{}, ErrCredentialMissing
	}
	if err != nil {
		return serviceAccount{}, ErrCredentialInvalid
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return serviceAccount{}, ErrCredentialInvalid
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxCredentialBytes+1))
	if err != nil || len(raw) > maxCredentialBytes {
		return serviceAccount{}, ErrCredentialInvalid
	}
	return parseCredential(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}))
}

func parseCredential(raw []byte) (serviceAccount, error) {
	var account serviceAccount
	if err := json.Unmarshal(raw, &account); err != nil || account.Type != "service_account" ||
		account.TokenURI != tokenURL || (account.Universe != "" && account.Universe != "googleapis.com") ||
		!projectID.MatchString(account.ProjectID) || !strings.HasSuffix(account.ClientEmail, ".gserviceaccount.com") ||
		strings.Count(account.ClientEmail, "@") != 1 || strings.ContainsAny(account.ClientEmail, " \t\r\n") {
		return serviceAccount{}, ErrCredentialInvalid
	}
	var endpoints struct {
		AuthURI             string `json:"auth_uri"`
		ProviderCertificate string `json:"auth_provider_x509_cert_url"`
		ClientCertificate   string `json:"client_x509_cert_url"`
	}
	if err := json.Unmarshal(raw, &endpoints); err != nil ||
		!googleURL(endpoints.AuthURI, "accounts.google.com") ||
		!googleURL(endpoints.ProviderCertificate, "www.googleapis.com") ||
		!googleURL(endpoints.ClientCertificate, "www.googleapis.com") ||
		!validPrivateKey(account.PrivateKey) {
		return serviceAccount{}, ErrCredentialInvalid
	}
	account.Universe = "googleapis.com"
	return account, nil
}

func googleURL(value, expectedHost string) bool {
	if value == "" {
		return true
	}
	parsed, err := url.Parse(value)
	return err == nil && parsed.Scheme == "https" && parsed.Host == expectedHost && parsed.User == nil
}

func validPrivateKey(key string) bool {
	block, rest := pem.Decode([]byte(key))
	if block == nil || len(bytes.TrimSpace(rest)) != 0 {
		return false
	}
	if block.Type == "RSA PRIVATE KEY" {
		_, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		return err == nil
	}
	typed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	_, isRSA := typed.(*rsa.PrivateKey)
	return block.Type == "PRIVATE KEY" && err == nil && isRSA
}

// PrepareCloud valida a configuração antes de iniciar uma troca de sessão.
func PrepareCloud(path, project, database string) (func(context.Context) (*firestore.Client, error), error) {
	if err := realMode(); err != nil {
		return nil, err
	}
	if err := ValidateTarget(project, database); err != nil {
		return nil, err
	}
	account, err := readCredential(path)
	if err != nil {
		return nil, err
	}
	if account.ProjectID != project {
		return nil, ErrProjectChanged
	}
	raw, err := json.Marshal(account)
	if err != nil {
		return nil, ErrCredentialInvalid
	}
	return func(ctx context.Context) (*firestore.Client, error) {
		if err := realMode(); err != nil {
			return nil, err
		}
		client, err := firestore.NewClientWithDatabase(ctx, project, database, option.WithAuthCredentialsJSON(option.ServiceAccount, raw))
		if err != nil {
			return nil, err
		}
		if err := Probe(ctx, client); err != nil {
			client.Close()
			return nil, err
		}
		return client, nil
	}, nil
}

func Probe(ctx context.Context, client *firestore.Client) error {
	var collections []*firestore.CollectionRef
	_, err := iterator.NewPager(client.Collections(ctx), 1, "").NextPage(&collections)
	// O SDK devolve iterator.Done quando a listagem foi autorizada e veio vazia.
	if errors.Is(err, iterator.Done) {
		return nil
	}
	return err
}
