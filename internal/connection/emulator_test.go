package connection

import (
	"errors"
	"os"
	"testing"
)

func TestRejectNonLocalHost(t *testing.T) {
	for _, host := range []string{"", "firestore.googleapis.com:443", "127.0.0.1:8081", "http://127.0.0.1:8080", "localhost:8080"} {
		t.Run(host, func(t *testing.T) {
			const key = "FIRESTORE_EMULATOR_HOST"
			t.Setenv(key, host)
			if host == "" {
				if err := os.Unsetenv(key); err != nil {
					t.Fatal(err)
				}
			}
			c, err := OpenEmulator(t.Context())
			if c != nil || !errors.Is(err, ErrInvalidHost) {
				t.Fatalf("cliente inesperado ou erro incorreto: %v", err)
			}
		})
	}
}
