package cli

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/larsartmann/go-appkit"

	"github.com/larsartmann/google-domain-detector/internal/resolve"
	"github.com/larsartmann/google-domain-detector/internal/web"
)

// serve.go holds the serve command: the web UI on an appkit service. The UI
// writes only to its own journal (--event-store, default web-scans.db); the
// census journal is mounted read-only — its runs, resume semantics, and
// supersession audits assume census runs only, so no browser click may ever
// land there.
//
// The census journal is auto-discovered when --census-store is absent: the
// runbook's home (reports/census/census.db) first, then the bare names the
// CLI examples use. `nix run .#ui` from the repo therefore lists the census
// runs with no flags at all.

// ServeFlags is the serve command's own flag set.
//
// --event-store defaults to web-scans.db: the UI journals to a file of its
// own, never the census scans.db.
//

type ServeFlags struct {
	Addr        string        `default:":8118"                                       flag:"addr"         help:"Listen address; the default binds all interfaces so the LAN reaches it (use --addr 127.0.0.1:8118 for localhost only)"`
	EventStore  string        `default:"web-scans.db"                                flag:"event-store"  help:"SQLite journal UI scans write to (the UI's own store; empty disables journaling)"                                                   env:"EVENT_STORE"`
	CensusStore string        `                                                      flag:"census-store" help:"Census journal to browse READ-ONLY; empty auto-discovers reports/census/census.db, scans.db, or census.db in the working directory" env:"CENSUS_STORE"`
	NoCensus    bool          `                                                      flag:"no-census"    help:"Never browse a census journal (skips --census-store and auto-discovery)"`
	Workers     int           `default:"8"                                           flag:"workers"      help:"Initial parallel-lookup count in the scan form"                                                                                                        validate:"min=1,max=64"`
	Timeout     time.Duration `default:"5s"                                          flag:"timeout"      help:"Initial per-domain timeout in the scan form"`
	Resolver    string        `                                                      flag:"resolver"     help:"Query this DNS server (host or host:port) instead of the system resolver"                                                           env:"RESOLVER"`
	RangesURL   string        `default:"https://www.gstatic.com/ipranges/cloud.json" flag:"ranges-url"   help:"GCP IP-range feed"                                                                                                                  env:"RANGES_URL"`
	CachePath   string        `                                                      flag:"ranges-cache" help:"Range-feed cache file (default ~/.cache/google-domain-detector/cloud.json)"                                                         env:"RANGES_CACHE"`
	NoRanges    bool          `                                                      flag:"no-ranges"    help:"Uncheck the GCP IP-range box in the form (still per-scan toggleable)"`
	NoDKIM      bool          `                                                      flag:"no-dkim"      help:"Uncheck the Gmail DKIM probe box in the form (still per-scan toggleable)"`
	Auth        string        `                                                      flag:"auth"         help:"Require HTTP basic auth USER:PASSWORD (recommended on a shared LAN; empty = no auth)"                                               env:"BASIC_AUTH"`
}

// runServe builds the UI, mounts its routes (optionally behind basic auth),
// and serves until SIGINT/SIGTERM or context cancellation.
func runServe(ctx context.Context, f ServeFlags, stderr io.Writer, res resolve.Resolver, version string) error {
	activeRes := res
	if f.Resolver != "" {
		activeRes = resolve.NewWithAddr(f.Resolver)
	}

	censusStore, censusOrigin := discoverCensusStore(f.CensusStore, f.NoCensus)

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

	ln, listenErr := (&net.ListenConfig{}).Listen(ctx, "tcp", f.Addr)
	if listenErr != nil {
		return fmt.Errorf(
			"listen on %s: %w (another process may own the port; pick a free one with --addr, e.g. --addr :8119)",
			f.Addr, listenErr,
		)
	}

	svc, svcErr := appkit.NewService(appkit.ServiceConfig{
		// The listener is bound here rather than inside Run so a busy
		// port fails BEFORE the startup notice claims we are serving.
		Listener: ln,
		Addr:     f.Addr,
		// Scans run minutes; a write deadline would cut the response
		// mid-render (NoTimeout also drops the default stack's per-request
		// Timeout middleware). ReadHeaderTimeout stays on as slowloris cover.
		WriteTimeout: appkit.NoTimeout,
		Version:      version,
	})
	if svcErr != nil {
		_ = ln.Close()

		return fmt.Errorf("create the web UI service: %w", svcErr)
	}

	ui := web.New(web.Config{
		Resolver:      activeRes,
		Version:       version,
		WebStore:      f.EventStore,
		CensusStore:   censusStore,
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

	defer func() { _ = ui.Close() }()

	// Boot the census journal in the background: on a census-scale store
	// that costs ~12 s of engine probing, and the first census click
	// should not pay it.
	go ui.WarmCensus(context.WithoutCancel(ctx))

	_, _ = fmt.Fprintf(stderr, "serving the web UI on %s\n  UI scans journal to %s\n  census journal (read-only): %s\n",
		serveURL(ln.Addr()), displayStore(f.EventStore), displayCensusStore(censusStore, censusOrigin))

	if runErr := svc.Run(ctx); runErr != nil {
		return fmt.Errorf("serve the web UI: %w", runErr)
	}

	return nil
}

// censusCandidates is the auto-discovery order for the census journal,
// relative to the working directory: the census runbook's home first, then
// the bare names the CLI examples use.
func censusCandidates() []string {
	return []string{
		filepath.Join("reports", "census", "census.db"),
		"scans.db",
		"census.db",
	}
}

// censusOrigin says where the browsed census journal came from, so the
// startup line never hides a surprise (a store the user did not name).
const (
	censusExplicit   = "explicit"
	censusDiscovered = "auto-discovered"
	censusDisabled   = "disabled"
	censusAbsent     = "not found"
)

// discoverCensusStore resolves which census journal the UI browses:
// --census-store (or GDD_CENSUS_STORE) wins, --no-census disables browsing,
// otherwise the first candidate present in the working directory wins.
func discoverCensusStore(explicit string, disabled bool) (string, string) {
	if disabled {
		return "", censusDisabled
	}

	if explicit != "" {
		return explicit, censusExplicit
	}

	for _, candidate := range censusCandidates() {
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, censusDiscovered
		}
	}

	return "", censusAbsent
}

// serveURL renders the bound address as a clickable URL: a wildcard bind
// (all interfaces) names localhost, because the human reading the startup
// line is on this machine or knows its LAN name.
func serveURL(addr net.Addr) string {
	host, port, splitErr := net.SplitHostPort(addr.String())
	if splitErr != nil {
		return addr.String()
	}

	if host == "" || host == "::" || host == "0.0.0.0" {
		host = "localhost"
	}

	return "http://" + net.JoinHostPort(host, port) + "/"
}

// displayStore names a store path for the startup line.
func displayStore(path string) string {
	if path == "" {
		return "none (scans are not journaled)"
	}

	return path
}

// displayCensusStore names the browsed census journal and its provenance.
func displayCensusStore(path, origin string) string {
	switch {
	case path == "" && origin == censusDisabled:
		return "none (--no-census)"
	case path == "":
		return "none (pass --census-store FILE.db to browse a census journal)"
	default:
		return path + " (" + origin + ")"
	}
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
