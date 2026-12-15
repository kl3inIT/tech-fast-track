package notification

import (
	"encoding/base64"
	"testing"

	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// Values sealed by second-bite's notification.Service.seal (server/internal/notification/settings.go:331 at
// bc645da9) under a test-only key, so a settings row and key file copied from it open here unchanged: AES-256-GCM,
// the 12-byte nonce before the ciphertext, the column's field name as additional data.
const formatTestKey = "dGVzdC1vbmx5LWVtYWlsLXNldHRpbmdzLWtleS0zMmI="

var sealedBySecondBite = []struct{ field, sealed, plaintext string }{
	{"brevo_api_key", "v2lR1Gt3ojD8RerbuiKEaTLYmfhOMM+1X+ZvGQnFOfZi7M75rIWATXrUbFKvlM275mQXao8P/2WsHz8o", "xkeysib-test-only-not-a-real-key"},
	{"smtp_password", "YafBcn22wE1dW507s+NyPqOVi4cWl2n4oM9ShFGsB637meB8Y7z3IzAKH37NlQ==", "test-only-password"},
}

func newFormatTestService(t *testing.T) *Service {
	t.Helper()

	key, err := platform.ReadKey(func(name string) string {
		if name == "FASTTRACK_EMAIL_SETTINGS_KEY" {
			return formatTestKey
		}

		return ""
	}, "FASTTRACK_EMAIL_SETTINGS_KEY")
	if err != nil {
		t.Fatal(err)
	}

	s, err := NewService(nil, nil, Config{SettingsKey: key}, nil)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestSealedFormatMatchesSecondBite(t *testing.T) {
	t.Parallel()

	s := newFormatTestService(t)

	for _, c := range sealedBySecondBite {
		sealed, err := base64.StdEncoding.DecodeString(c.sealed)
		if err != nil {
			t.Fatal(err)
		}

		if got, err := s.unseal(c.field, sealed); err != nil || got != c.plaintext {
			t.Errorf("%s: %q, %v; want %q", c.field, got, err, c.plaintext)
		}

		other := "smtp_password"
		if c.field == other {
			other = "brevo_api_key"
		}

		if _, err := s.unseal(other, sealed); err == nil {
			t.Errorf("%s opened as %s", c.field, other)
		}

		resealed, err := s.seal(c.field, c.plaintext)
		if err != nil {
			t.Fatal(err)
		}

		if len(resealed) != len(sealed) {
			t.Errorf("%s: sealed to %d bytes, second-bite seals %d", c.field, len(resealed), len(sealed))
		}
	}
}
