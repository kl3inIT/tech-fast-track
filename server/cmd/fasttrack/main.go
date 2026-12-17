// Command fasttrack runs the Technology Fast Track backend and serves its web
// app from the same binary.
//
//	fasttrack serve                          migrate the database, then serve the API and the web app
//	fasttrack admin grant EMAIL              make the account of EMAIL an admin
//	fasttrack admin revoke EMAIL             make the admin EMAIL a member again
//	fasttrack email configure [flags]        choose who delivers email
//	fasttrack auth issue-code -email EMAIL   print a one-time sign-in code for EMAIL
//	fasttrack seed -sample                   add neutral sample challenges, ideas and perks, for development
//	fasttrack health                         exit 0 when the local server is ready
//
// Granting an admin, configuring email and issuing a code are the
// administrative commands of a fresh installation: an operator runs them with
// `docker exec` before email is configured.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	challenges "github.com/kl3inIT/tech-fast-track/server/internal/challenge"
	"github.com/kl3inIT/tech-fast-track/server/internal/guest"
	"github.com/kl3inIT/tech-fast-track/server/internal/idea"
	"github.com/kl3inIT/tech-fast-track/server/internal/identity"
	"github.com/kl3inIT/tech-fast-track/server/internal/moderation"
	"github.com/kl3inIT/tech-fast-track/server/internal/notification"
	"github.com/kl3inIT/tech-fast-track/server/internal/perk"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
	"github.com/kl3inIT/tech-fast-track/server/internal/site"
	"github.com/kl3inIT/tech-fast-track/server/internal/webui"
	"github.com/kl3inIT/tech-fast-track/server/migrations"
)

const usage = `usage:
  fasttrack serve
  fasttrack admin grant EMAIL
  fasttrack admin revoke EMAIL
  fasttrack email configure [flags]   (fasttrack email configure -h lists them)
  fasttrack auth issue-code -email EMAIL
  fasttrack seed -sample
  fasttrack health`

var errUsage = errors.New(usage)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdin, os.Stdout, os.Stderr)

	stop()

	if err != nil {
		fmt.Fprintln(os.Stderr, "fasttrack:", err)
		os.Exit(1)
	}
}

// run takes its arguments, environment and streams as parameters, so a test
// runs the whole service in-process. serve logs to stdout; the administrative
// commands log to stderr, so stdout holds only what they print.
func run(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}

	// health needs no database: the container's health check runs it beside a
	// serving process, in an image that has no shell or HTTP client.
	if args[0] == "health" {
		return health(ctx, args[1:], getenv)
	}

	logs := stderr
	if args[0] == "serve" {
		logs = stdout
	}

	app, err := assemble(ctx, getenv, logs)
	if err != nil {
		return err
	}
	defer app.pool.Close()

	return app.dispatch(ctx, args, stdin, stdout)
}

// dispatch runs a command other than health on the assembled service.
func (a *app) dispatch(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	switch command, rest := args[0], args[1:]; command {
	case "serve":
		if len(rest) != 0 {
			return errUsage
		}

		return a.serve(ctx)
	case "admin":
		return runAdmin(ctx, a.identity, rest, stdout)
	case "email":
		if len(rest) == 0 || rest[0] != "configure" {
			return errUsage
		}

		return configureEmail(ctx, a.notification, rest[1:], stdin, stdout)
	case "auth":
		if len(rest) == 0 || rest[0] != "issue-code" {
			return errUsage
		}

		return issueCode(ctx, a.identity, rest[1:], stdout)
	case "seed":
		return seed(ctx, a.pool, rest, stdout)
	default:
		return errUsage
	}
}

// app is the assembled service.
type app struct {
	cfg          platform.Config
	logger       *slog.Logger
	pool         *pgxpool.Pool
	events       *platform.Events
	audit        *audit.Service
	notification *notification.Service
	identity     *identity.Service
	guest        *guest.Service
	challenge    *challenges.Service
	idea         *idea.Service
	moderation   *moderation.Service
	site         *site.Service
	perk         *perk.Service
	network      platform.NetworkConfig
}

// assemble reads the configuration, opens and migrates the database, and
// builds the modules. Every command runs against a migrated database.
func assemble(ctx context.Context, getenv func(string) string, logs io.Writer) (*app, error) {
	cfg, err := platform.LoadConfig(getenv)
	if err != nil {
		return nil, fmt.Errorf("configuration: %w", err)
	}

	k, err := readKeys(getenv)
	if err != nil {
		return nil, fmt.Errorf("configuration: %w", err)
	}

	logger := platform.NewLogger(logs, cfg)

	pool, err := platform.OpenDatabase(ctx, cfg.Database)
	if err != nil {
		return nil, err
	}

	a, err := func() (*app, error) {
		if err := platform.Migrate(ctx, pool, migrations.FS, logger); err != nil {
			return nil, err
		}

		events, err := platform.NewEvents(pool, logger)
		if err != nil {
			return nil, err
		}

		trail := audit.NewService(pool, logger)

		notifications, err := notification.NewService(pool, trail, notification.Config{SettingsKey: k.settings}, logger)
		if err != nil {
			return nil, err
		}

		identities, err := identity.NewService(pool, notifications, trail, identity.Config{
			CodeKey: k.signInCode,
		}, logger)
		if err != nil {
			return nil, fmt.Errorf("configuration: %w", err)
		}

		// The schedules are known before anything publishes; they run only in
		// serve.
		identity.RegisterSchedules(events, identities)

		guests, err := guest.NewService(pool, k.guest, logger)
		if err != nil {
			return nil, fmt.Errorf("configuration: %w", err)
		}

		challengeService := challenges.NewService(pool, trail, logger)
		ideas := idea.NewService(pool, guests, identities, challengeService, trail, idea.Config{Limits: cfg.Limits, PublicURL: cfg.PublicURL}, logger)
		challengeService.CountIdeasWith(ideas.CountByChallenge)
		identities.MergeGuestWith(ideas.MergeGuestVotes)
		guests.CheckContentWith(idea.CheckContent)
		guests.DisplayNamesWith(identities.DisplayNames)
		guests.LimitWith(ideas.TakeCommentLimit)
		perks := perk.NewService(pool, ideas, identities, notifications, events, trail, cfg.Limits, logger)
		perk.RegisterListeners(events, perks)

		return &app{
			cfg: cfg, logger: logger, pool: pool, events: events, audit: trail, notification: notifications, identity: identities,
			guest: guests, challenge: challengeService, idea: ideas,
			moderation: moderation.NewService(pool, guests, ideas, trail, cfg.Limits, logger),
			site:       site.NewService(pool, trail, logger),
			perk:       perks,
			network:    platform.NetworkConfig{Key: k.network, TrustedProxies: cfg.TrustedProxies},
		}, nil
	}()
	if err != nil {
		pool.Close()

		return nil, err
	}

	return a, nil
}

// keys are the secrets the modules derive values from.
type keys struct {
	settings, signInCode, guest, network []byte
}

func readKeys(getenv func(string) string) (keys, error) {
	var k keys

	for _, each := range []struct {
		name string
		key  *[]byte
	}{
		{"FASTTRACK_EMAIL_SETTINGS_KEY", &k.settings},
		{"FASTTRACK_SIGN_IN_CODE_KEY", &k.signInCode},
		{"FASTTRACK_GUEST_KEY", &k.guest},
		{"FASTTRACK_NETWORK_KEY", &k.network},
	} {
		value, err := platform.ReadKey(getenv, each.name)
		if err != nil {
			return keys{}, err
		}

		*each.key = value
	}

	return k, nil
}

func (a *app) serve(ctx context.Context) error {
	mux := http.NewServeMux()
	registerOperations(platform.NewAPI(mux), a)
	platform.WarmContract(mux)
	platform.RegisterHealth(mux, a.pool)

	var lc net.ListenConfig

	ln, err := lc.Listen(ctx, "tcp", a.cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", a.cfg.HTTPAddr, err)
	}

	if err := a.events.Start(ctx); err != nil {
		return err
	}

	api := platform.NewHandler(mux, a.logger, a.network, a.identity.Authenticate, a.guest.Identify)
	pages := webui.Handler(webui.Dist())

	serveErr := platform.Serve(ctx, ln, routes(api, pages), a.logger)

	// The listeners stop after the requests that may publish, with time to
	// finish what they run; what is left runs at the next start.
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), eventsStopTimeout)
	defer cancel()

	return errors.Join(serveErr, a.events.Stop(stopCtx))
}

// routes sends a GET or HEAD outside the API and the probes to the web app
// and everything else to api, so an unknown API path answers a problem, not
// the app's page.
func routes(api, pages http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && !webui.IsAPIPath(r.URL.Path) {
			pages.ServeHTTP(w, r)

			return
		}

		api.ServeHTTP(w, r)
	})
}

// eventsStopTimeout bounds how long serve waits for running listeners.
const eventsStopTimeout = 10 * time.Second

// registerOperations registers the operations of every module on api. The
// OpenAPI document in api/openapi.yaml is generated from what it registers.
func registerOperations(api huma.API, a *app) {
	identity.RegisterOperations(api, a.identity)
	guest.RegisterOperations(api, a.guest)
	site.RegisterOperations(api, a.site)
	challenges.RegisterOperations(api, a.challenge)
	idea.RegisterOperations(api, a.idea)
	moderation.RegisterOperations(api, a.moderation)
	perk.RegisterOperations(api, a.perk)

	// Every admin operation is registered on one group, so the contract test
	// finds them all under its prefix.
	admin := platform.NewAdminGroup(api)
	audit.RegisterAdminOperations(admin, a.audit)
	notification.RegisterAdminOperations(admin, a.notification)
	site.RegisterAdminOperations(admin, a.site)
	challenges.RegisterAdminOperations(admin, a.challenge)
	idea.RegisterAdminOperations(admin, a.idea)
	moderation.RegisterAdminOperations(admin, a.moderation)
	perk.RegisterAdminOperations(admin, a.perk)
}

// health asks the server on this host's FASTTRACK_HTTP_ADDR whether it is
// ready, as Docker's health check does.
func health(ctx context.Context, args []string, getenv func(string) string) error {
	if len(args) != 0 {
		return errUsage
	}

	host, port, err := net.SplitHostPort(getenv("FASTTRACK_HTTP_ADDR"))
	if err != nil {
		host, port = "", "8080"
	}

	if host == "" {
		host = "127.0.0.1"
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, port)+"/readyz", nil)
	if err != nil {
		return err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("health: %w", err)
	}

	if err := res.Body.Close(); err != nil {
		return fmt.Errorf("health: %w", err)
	}

	// /readyz answers 204 No Content when ready.
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("health: /readyz answered %s", res.Status)
	}

	return nil
}
