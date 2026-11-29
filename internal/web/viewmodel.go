package web

import (
	"errors"
	"time"

	"github.com/larsartmann/google-domain-detector/internal/classify"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// viewmodel.go holds the page/view types the templ components render and the
// run-scope vocabulary that keeps the UI journal and the census journal
// apart. Handlers live in scan_page.go and runs_page.go.

// sinkDepth bounds the browser-scan buffer between the DNS pool and the
// journal (same order of magnitude as the CLI's).
const sinkDepth = 64

// maxInvalidEcho bounds how many rejected input lines the results panel
// repeats back; the rest still count.
const maxInvalidEcho = 10

// The form-validation failures are static so callers can tell a bad control
// apart from a scan failure.
var (
	errWorkerBounds  = errors.New("parallel lookups must be a number between 1 and 64")
	errTimeoutBounds = errors.New("per-domain timeout must be a number of seconds between 1 and 60")
	errNoDomains     = errors.New("paste at least one domain to scan")
)

// scanForm is the submitted/echoed form state.
type scanForm struct {
	Domains        string
	Workers        int
	TimeoutSeconds int
	Ranges         bool
	DKIM           bool
}

// domainRow is one rendered verdict line.
type domainRow struct {
	Domain    string
	Workspace classify.Verdict
	GCP       classify.Verdict
	Google    bool
	Evidence  []classify.Evidence
	Err       string
	ErrKind   classify.ErrorKind
	Unscanned bool
}

// scanResult is the results panel's data.
type scanResult struct {
	Counts     classify.Counts
	Rows       []domainRow
	Invalid    []string
	Duration   time.Duration
	RunID      string
	RangesUsed bool
	DKIMUsed   bool
	Warning    string
}

// page is the whole render state; zero fields render as "nothing yet".
type page struct {
	Title       string
	Path        string
	Scope       runScope
	Form        scanForm
	Result      *scanResult
	Runs        []runRow
	Detail      *runDetail
	Notice      string
	NoticeTitle string
	ErrorMsg    string
	Version     string
}

// runScope names one run ledger: the UI's own journal, the census journal,
// or the merged page that lists both.
type runScope string

const (
	scopeWeb    runScope = "web"
	scopeCensus runScope = "census"
	scopeAll    runScope = "all"
)

// basePath is the URL prefix of the scope's ledger and run pages.
func (scope runScope) basePath() string {
	if scope == scopeCensus {
		return "/census"
	}

	return "/runs"
}

// title names the scope's ledger page.
func (scope runScope) title() string {
	if scope == scopeCensus {
		return "Census runs"
	}

	return "Recorded runs"
}

// subtitle explains what the scope's ledger shows.
func (scope runScope) subtitle() string {
	if scope == scopeCensus {
		return "Read-only view of the census journal: UI scans never write here, the census journal's only writer is the CLI."
	}

	return "Every run this UI recorded plus every census run, newest first. Census runs open read-only."
}

// storeFor returns the journal path a scope reads. The census scope never
// receives writes: scans journal into the web store alone.
func (ui *UI) storeFor(scope runScope) string {
	if scope == scopeCensus {
		return ui.cfg.CensusStore
	}

	return ui.cfg.WebStore
}

// missingStoreNotice explains why the merged ledger has nothing to show.
func (scope runScope) missingStoreNotice() string {
	switch scope {
	case scopeWeb:
		return "No event store is configured, so UI scans are not journaled. " +
			"Start the server with --event-store FILE.db to record runs."
	case scopeCensus:
		return "No census journal is configured. Start the server with --census-store FILE.db to browse census runs read-only."
	case scopeAll:
		return "No journal is configured. Start the server with --event-store FILE.db to record UI scans, " +
			"or --census-store FILE.db to browse the census journal read-only."
	}

	return ""
}

// emptyStoreNotice explains configured journals without runs.
func (scope runScope) emptyStoreNotice() string {
	switch scope {
	case scopeWeb:
		return "The journal holds no runs yet. Run a scan from the home page."
	case scopeCensus:
		return "The census journal holds no runs yet."
	case scopeAll:
		return "The configured journals hold no runs yet. Run a scan from the home page, " +
			"or point --census-store at your census journal."
	}

	return ""
}

// noticeTitle labels the notice alert; the zero value is the empty-ledger
// case.
func (p page) noticeTitle() string {
	if p.NoticeTitle != "" {
		return p.NoticeTitle
	}

	return "No runs yet"
}

// sourceLabel names the journal a ledger row came from.
func (scope runScope) sourceLabel() string {
	if scope == scopeCensus {
		return "census"
	}

	return "UI"
}

// runRow is one ledger line.
type runRow struct {
	ID               string
	Source           string
	Href             string
	StartedAt        time.Time
	Status           string
	Domains          int
	WorkspaceCertain int
	WorkspaceLikely  int
	GCP              int
	Errors           int
	Wave             string
}

// runDetail is one opened run. Result is nil for census runs: replaying a
// 100k-domain run into HTML is the CLI's job, so the browser shows the
// journal summary and the exact CLI command instead.
type runDetail struct {
	RunID    string
	Source   string
	BackPath string
	Summary  *scanstore.RunSummary
	Result   *scanResult
	CLIHint  string
}
