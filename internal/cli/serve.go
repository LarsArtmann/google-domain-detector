package cli

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/larsartmann/go-appkit"

	"github.com/larsartmann/google-domain-detector/internal/resolve"
	"github.com/larsartmann/google-domain-detector/internal/web"
)

// serve.go holds the serve command: the web UI on an appkit service. The UI
// writes only to its own journal (--event-store, default web-scans.db); the
// census journal is mounted read-only through --census-store — its runs,
// resume semantics, and supersession audits assume census runs only, so no
// browser click may ever land there.

// ServeFlags is the serve command's own flag set.
//
// --event-store defaults to web-scans.db: the UI journals to a file of its
// own, never the census scans.db.
//
//nolint:golines // fleet golines pads/reorders tags against the project tagalign policy; tags cannot wrap (see .golangci.yml)
type ServeFlags struct {
	Addr        string        `default:":8080" flag:"addr" help:"Listen address (all interfaces by default, so the LAN can reach it; use 127.0.0.1:8080 for localhost only)"`
	EventStore  string        `default:"web-scans.db" env:"EVENT_STORE" flag:"event-store" help:"SQLite journal UI scans write to (the UI's own store; empty disables journaling)"`
	CensusStore string        `env:"CENSUS_STORE" flag:"census-store" help:"Census journal to browse READ-ONLY (ledger + replay); the UI never writes it"`
	Workers     int           `validate:"min=1,max=64" default:"8" flag:"workers" help:"Initial parallel-lookup count in the scan form"`
	Timeout     time.Duration `default:"5s" flag:"timeout" help:"Initial per-domain timeout in the scan form"`
	Resolver    string        `env:"RESOLVER" flag:"resolver" help:"Query this DNS server (host or host:port) instead of the system resolver"`
	RangesURL   string        `default:"https://www.gstatic.com/ipranges/cloud.json" env:"RANGES_URL" flag:"ranges-url" help:"GCP IP-range feed"`
	CachePath   string        `env:"RANGES_CACHE" flag:"ranges-cache" help:"Range-feed cache file (default ~/.cache/google-domain-detector/cloud.json)"`
	NoRanges    bool          `flag:"no-ranges" help:"Uncheck the GCP IP-range box in the form (still per-scan toggleable)"`
	NoDKIM      bool          `flag:"no-dkim" help:"Uncheck the Gmail DKIM probe box in the form (still per-scan toggleable)"`
	Auth        string        `env:"BASIC_AUTH" flag:"auth" help:"Require HTTP basic auth USER:PASSWORD (recommended on a shared LAN; empty = no auth)"`
}

// runServe builds the UI, mounts its routes (optionally behind basic auth),
// and serves until SIGINT/SIGTERM or context cancellation.
func runServe(ctx context.Context, f ServeFlags, stderr io.Writer, res resolve.Resolver, version string) error {
	activeRes := res
	if f.Resolver != "" {
		activeRes = resolve.NewWithAddr(f.Resolver)
	}

	cache := f.CachePath
	if cache == "" {
		defaultCache, cacheErr := defaultRangesCache()
		if cacheErr != nil {
			return cacheErr
		}

		cache = defaultCache
	}

	guard, authErr := parseBasicAuth(f.Auth)
	if authErr != nil {
		return authErr
	}

	svc, svcErr := appkit.NewService(appkit.ServiceConfig{
		Addr: f.Addr,
		// Scans run minutes; a write deadline would cut the response
		// mid-render (NoTimeout also drops the default stack's per-request
		// Timeout middleware). ReadHeaderTimeout stays on as slowloris cover.
		WriteTimeout: appkit.NoTimeout,
		Version:      version,
	})
	if svcErr != nil {
		return fmt.Errorf("create the web UI service: %w", svcErr)
	}

	ui := web.New(web.Config{
		Resolver:      activeRes,
		Version:       version,
		WebStore:      f.EventStore,
		CensusStore:   f.CensusStore,
		RangesURL:     f.RangesURL,
		RangesCache:   cache,
		Workers:       f.Workers,
		Timeout:       f.Timeout,
		RangesEnabled: !f.NoRanges,
		DKIMEnabled:   !f.NoDKIM,
		Logger:        svc.Logger,
	})

	for _, rt := range ui.Routes() {
		handler := rt.Handler
		if guard != nil {
			handler = guard.wrap(handler)
		}

		svc.Mux.HandleFunc(rt.Pattern, handler)
	}

	_, _ = fmt.Fprintf(stderr, "serving the web UI on http://%s (UI scans journal to %s; census store: %s)\n",
		f.Addr, f.EventStore, displayStore(f.CensusStore))

	if runErr := svc.Run(ctx); runErr != nil {
		return fmt.Errorf("serve the web UI: %w", runErr)
	}

	return nil
}

// displayStore names a store path for the startup line.
func displayStore(path string) string {
	if path == "" {
		return "none (census pages hidden)"
	}

	return path
}

// basicAuthGuard enforces one HTTP basic-auth credential pair over every UI
// route. Constant-time compares keep timing side channels closed, and basic
// auth doubles as CSRF cover on a LAN: credentials are per-origin, so a
// malicious site cannot silently attach them to a cross-site form post.
type basicAuthGuard struct {
	user, pass string
}

// errBadAuthSpec is the --auth syntax failure: a usage error, shown once at
// startup instead of a per-request surprise.
var errBadAuthSpec = errors.New(
	`--auth must be USER:PASSWORD with both parts non-empty (e.g. --auth lars:s3cret)`,
)

// parseBasicAuth validates the USER:PASSWORD spec; empty returns nil (no
// auth, localhost-trusted mode).
func parseBasicAuth(spec string) (*basicAuthGuard, error) {
	if spec == "" {
		return nil, nil //nolint:nilnil // no --auth is the documented no-auth mode, not a missing value
	}

	user, pass, found := strings.Cut(spec, ":")
	if !found || user == "" || pass == "" {
		return nil, errBadAuthSpec
	}

	return &basicAuthGuard{user: user, pass: pass}, nil
}

// wrap guards one handler.
func (g *basicAuthGuard) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		userOK := subtle.ConstantTimeCompare([]byte(user), []byte(g.user)) == 1
		passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(g.pass)) == 1

		if !ok || !userOK || !passOK {
			w.Header().Set("WWW-Authenticate", `Basic realm="google-domain-detector", charset="UTF-8"`)
			http.Error(w, "authentication required", http.StatusUnauthorized)

			return
		}

		next(w, r)
	}
}
