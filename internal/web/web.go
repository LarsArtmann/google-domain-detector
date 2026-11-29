// Package web is the human interface to the detector: a scan form, the
// evidence-derived verdicts, and the event-store run ledger, rendered with
// templ-components on an appkit service. It owns no detection logic — rules
// live in classify, orchestration in scan — and it stays single-flight so a
// browser click can never join the census's concurrent-scan hazard.
package web

import (
	"embed"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/larsartmann/google-domain-detector/internal/resolve"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

//go:embed static/app.css
var staticFS embed.FS

// maxDomainsPerScan bounds one browser-submitted scan. The UI is for
// conversation-sized lists; the census runs through the CLI.
const maxDomainsPerScan = 1000

// scanBudget bounds one browser-submitted scan end to end: slower than the
// appkit write timeout, so cancellations surface as unscanned rows instead
// of a dead connection.
const scanBudget = 10 * time.Minute

// Config is the UI's dependency and default set.
type Config struct {
	// Resolver answers every DNS lookup the UI triggers.
	Resolver resolve.Resolver
	// Version stamps the page and the range-feed User-Agent.
	Version string
	// WebStore is the SQLite journal UI scans write to — the UI's own
	// store, never the census journal (its runs, resume semantics, and
	// supersession audits assume census runs only). Empty disables
	// journaling and leaves UI scans unrecorded.
	WebStore string
	// CensusStore points at the census journal for READ-ONLY browsing
	// (merged run ledger, per-run summary). The UI never writes to it: no
	// scan events, no commands, no projection folding — the census
	// journal's only writer is the CLI. Census pages boot the journal
	// once, without the projection host (census.go explains why). Empty
	// leaves the census journal unread.
	CensusStore string
	// RangesURL / RangesCache configure the GCP IP-range feed (defaults
	// from the CLI flags).
	RangesURL   string
	RangesCache string
	// Workers / Timeout are the form's initial values.
	Workers int
	Timeout time.Duration
	// RangesEnabled / DKIMEnabled are the form's initial checkbox state.
	RangesEnabled bool
	DKIMEnabled   bool
	// Logger receives render and recording diagnostics. Nil uses
	// slog.Default().
	Logger *slog.Logger
}

// Route is one mountable endpoint. Handlers are registered on the appkit
// service through Service.HandleFunc so GET /endpoints lists them.
type Route struct {
	Pattern string
	Summary string
	Handler http.HandlerFunc
}

// UI serves the detector's pages.
type UI struct {
	cfg      Config
	log      *slog.Logger
	scanning atomic.Bool
	census   *scanstore.RunLedger
}

// New builds the UI.
func New(cfg Config) *UI {
	log := cfg.Logger
	if log == nil {
		log = slog.Default()
	}

	return &UI{cfg: cfg, log: log, census: scanstore.OpenRunLedger(cfg.CensusStore)}
}

// Routes returns every endpoint the UI mounts.
func (ui *UI) Routes() []Route {
	return []Route{
		{
			Pattern: "GET /{$}",
			Summary: "Scan form, verdict legend, and the latest scan's results",
			Handler: ui.handleScanPage,
		},
		{
			Pattern: "POST /scan",
			Summary: "Run one DNS scan over a pasted domain list and render the verdicts",
			Handler: ui.handleScan,
		},
		{
			Pattern: "GET /runs",
			Summary: "List every run: UI scans plus census runs (census read-only)",
			Handler: ui.handleRuns,
		},
		{
			Pattern: "GET /runs/{id}",
			Summary: "Open one run: UI runs replay from the web journal, census runs show the journal summary",
			Handler: ui.handleRunDetail,
		},
		{
			Pattern: "GET /census",
			Summary: "Read-only ledger of census runs (requires --census-store)",
			Handler: ui.handleCensusRuns,
		},
		{
			Pattern: "GET /census/{id}",
			Summary: "Read-only summary of one census run from its run stream (no DNS, no writes)",
			Handler: ui.handleCensusRunDetail,
		},
		{
			Pattern: "GET /assets/app.css",
			Summary: "Compiled Tailwind stylesheet for the UI",
			Handler: ui.handleStylesheet,
		},
	}
}

// handleStylesheet serves the compiled, embedded Tailwind artifact.
func (ui *UI) handleStylesheet(w http.ResponseWriter, _ *http.Request) {
	css, err := staticFS.ReadFile("static/app.css")
	if err != nil {
		http.Error(w, "stylesheet missing from the build", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")

	_, _ = w.Write(css)
}
