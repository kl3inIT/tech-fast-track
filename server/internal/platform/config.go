// Package platform holds the technical code that knows no module: configuration,
// logging, the database pool and migrations, the HTTP server and the mapping of
// failures to RFC 9457 problems.
package platform

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the service's configuration, read once at startup from variables
// prefixed FASTTRACK_. Secrets are read from files under the secrets directory.
type Config struct {
	HTTPAddr  string
	LogFormat string
	LogLevel  slog.Level
	Database  DatabaseConfig
	// TrustedProxies are the networks whose X-Forwarded-For is believed
	// (FASTTRACK_TRUSTED_PROXIES, CIDR prefixes separated by commas).
	TrustedProxies []netip.Prefix
	Limits         Limits
	// PublicURL is the site's address as people open it, without a trailing
	// slash (FASTTRACK_PUBLIC_URL, Fider's BASE_URL); when empty, a link is
	// built from the request's own address.
	PublicURL string
}

// Limits are how many writes one network may make in an hour, counted per
// instance (Limiter). People of one office often share one address, so they
// are set for a crowd, not a person.
type Limits struct {
	IdeasPerHour    int
	CommentsPerHour int
	VotesPerHour    int
	ReportsPerHour  int
	// PerkRequestsPerHour bounds the perk requests of one network.
	PerkRequestsPerHour int
	// PerkSubmissionsPerHour bounds the perks one network submits.
	PerkSubmissionsPerHour int
}

// DatabaseConfig configures the PostgreSQL pool. The password is a secret and
// never part of the URL.
type DatabaseConfig struct {
	URL               string
	Password          string
	MaxConns          int32
	MaxConnLifetime   time.Duration
	AcquireTimeout    time.Duration
	HealthCheckPeriod time.Duration
}

const (
	defaultSecretsDir = "/run/secrets"
	logFormatJSON     = "json"
	logFormatText     = "text"
	keyLength         = 32

	// defaultMaxConns sizes the pool for the requests, the outbox's workers
	// (eventWorkers) and River's own leader and notifier, which all share it.
	defaultMaxConns = 25
)

// LoadConfig reads the configuration through getenv, so tests pass their own
// environment instead of changing the process's. It fails closed: a missing
// required value or a malformed one stops the service.
func LoadConfig(getenv func(string) string) (Config, error) {
	var errs []error

	cfg := Config{
		HTTPAddr:  valueOr(getenv("FASTTRACK_HTTP_ADDR"), ":8080"),
		LogFormat: valueOr(getenv("FASTTRACK_LOG_FORMAT"), logFormatJSON),
		Database: DatabaseConfig{
			URL:               getenv("FASTTRACK_DATABASE_URL"),
			MaxConns:          defaultMaxConns,
			MaxConnLifetime:   30 * time.Minute,
			AcquireTimeout:    5 * time.Second,
			HealthCheckPeriod: time.Minute,
		},
	}

	proxies, err := parseTrustedProxies(getenv("FASTTRACK_TRUSTED_PROXIES"))
	if err != nil {
		errs = append(errs, err)
	}

	cfg.TrustedProxies = proxies

	limits, err := parseLimits(getenv)
	if err != nil {
		errs = append(errs, err)
	}

	cfg.Limits = limits

	// errors.Join drops a nil error.
	cfg.PublicURL, err = parsePublicURL(getenv("FASTTRACK_PUBLIC_URL"))
	errs = append(errs, err)

	if cfg.LogFormat != logFormatJSON && cfg.LogFormat != logFormatText {
		errs = append(errs, fmt.Errorf("FASTTRACK_LOG_FORMAT must be %q or %q", logFormatJSON, logFormatText))
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(valueOr(getenv("FASTTRACK_LOG_LEVEL"), "info"))); err != nil {
		errs = append(errs, fmt.Errorf("FASTTRACK_LOG_LEVEL: %w", err))
	}

	if cfg.Database.URL == "" {
		errs = append(errs, errors.New("FASTTRACK_DATABASE_URL is required"))
	} else if strings.Contains(cfg.Database.URL, "password=") || hasURLPassword(cfg.Database.URL) {
		errs = append(errs, errors.New("FASTTRACK_DATABASE_URL must not hold the password; use the secret FASTTRACK_DATABASE_PASSWORD"))
	}

	if v := getenv("FASTTRACK_DATABASE_MAX_CONNS"); v != "" {
		n, err := strconv.ParseInt(v, 10, 32)
		if err != nil || n < 1 {
			errs = append(errs, errors.New("FASTTRACK_DATABASE_MAX_CONNS must be a positive integer"))
		}

		cfg.Database.MaxConns = int32(n)
	}

	password, err := ReadSecret(getenv, "FASTTRACK_DATABASE_PASSWORD")
	if err != nil {
		errs = append(errs, err)
	}

	cfg.Database.Password = password

	return cfg, errors.Join(errs...)
}

// parsePublicURL reads an http or https address, or none, without its
// trailing slash.
func parsePublicURL(v string) (string, error) {
	v = strings.TrimRight(v, "/")
	if v == "" {
		return "", nil
	}

	if u, err := url.Parse(v); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("FASTTRACK_PUBLIC_URL must be an http or https address, such as https://ideas.example.com")
	}

	return v, nil
}

// parseLimits reads the limits per network, each a positive integer.
func parseLimits(getenv func(string) string) (Limits, error) {
	var (
		limits Limits
		errs   []error
	)

	for _, l := range []struct {
		name  string
		value *int
		def   int
	}{
		{"FASTTRACK_LIMIT_IDEAS_PER_HOUR", &limits.IdeasPerHour, 60},
		{"FASTTRACK_LIMIT_COMMENTS_PER_HOUR", &limits.CommentsPerHour, 300},
		{"FASTTRACK_LIMIT_VOTES_PER_HOUR", &limits.VotesPerHour, 1000},
		{"FASTTRACK_LIMIT_REPORTS_PER_HOUR", &limits.ReportsPerHour, 100},
		{"FASTTRACK_LIMIT_PERK_REQUESTS_PER_HOUR", &limits.PerkRequestsPerHour, 60},
		{"FASTTRACK_LIMIT_PERK_SUBMISSIONS_PER_HOUR", &limits.PerkSubmissionsPerHour, 20},
	} {
		*l.value = l.def

		if v := getenv(l.name); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				errs = append(errs, fmt.Errorf("%s must be a positive integer", l.name))
			}

			*l.value = n
		}
	}

	return limits, errors.Join(errs...)
}

// ReadKey reads a secret key of 32 bytes, written in standard base64 (as
// `openssl rand -base64 32` prints it), the way ReadSecret reads a secret.
func ReadKey(getenv func(string) string, name string) ([]byte, error) {
	encoded, err := ReadSecret(getenv, name)
	if err != nil {
		return nil, err
	}

	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != keyLength {
		return nil, fmt.Errorf("secret %s must be %d bytes in standard base64", name, keyLength)
	}

	return key, nil
}

// ReadSecret reads a secret from the file named after its variable in the
// secrets directory, as deployed environments mount it. Only when that file
// does not exist does it fall back to the variable itself, which local
// development uses.
func ReadSecret(getenv func(string) string, name string) (string, error) {
	dir := valueOr(getenv("FASTTRACK_SECRETS_DIR"), defaultSecretsDir)

	b, err := readFileIn(dir, name)
	switch {
	case err == nil:
		return strings.TrimSpace(string(b)), nil
	case errors.Is(err, os.ErrNotExist):
		if v := getenv(name); v != "" {
			return v, nil
		}

		return "", fmt.Errorf("secret %s is required", name)
	default:
		return "", fmt.Errorf("reading secret %s: %w", name, err)
	}
}

// readFileIn reads name inside dir; os.Root refuses a name that would leave dir.
func readFileIn(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}

	b, err := root.ReadFile(name)

	return b, errors.Join(err, root.Close())
}

func hasURLPassword(url string) bool {
	rest, ok := strings.CutPrefix(url, "postgres://")
	if !ok {
		rest, ok = strings.CutPrefix(url, "postgresql://")
	}

	if !ok {
		return false
	}

	userinfo, _, found := strings.Cut(rest, "@")

	return found && strings.Contains(userinfo, ":")
}

func valueOr(v, fallback string) string {
	if v == "" {
		return fallback
	}

	return v
}
