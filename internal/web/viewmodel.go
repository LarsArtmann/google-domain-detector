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
	Title    string
	Path     string
	Scope    runScope
	Form     scanForm
	Result   *scanResult
	Runs     []runRow
	Detail   *runDetail
	Notice   string
	ErrorMsg string
	Version  string
}

// runScope distinguishes the UI's own journal from the census journal.
type runScope string

const (
	scopeWeb    runScope = "web"
	scopeCensus runScope = "census"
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

	return "Every scan started from this UI, newest first. Open one to replay its verdicts without DNS."
}

// storeFor returns the journal path a scope reads. The census scope never
// receives writes: scans journal into the web store alone.
func (ui *UI) storeFor(scope runScope) string {
	if scope == scopeCensus {
		return ui.cfg.CensusStore
	}

	return ui.cfg.WebStore
}

// missingStoreNotice explains why a scope's ledger is empty.
func (scope runScope) missingStoreNotice() string {
	if scope == scopeCensus {
		return "No census journal is configured. Start the server with --census-store FILE.db to browse census runs read-only."
	}

	return "No event store is configured, so UI scans are not journaled. " +
		"Start the server with --event-store FILE.db to record runs."
}

// emptyStoreNotice explains a configured journal without runs.
func (scope runScope) emptyStoreNotice() string {
	if scope == scopeCensus {
		return "The census journal holds no runs yet."
	}

	return "The journal holds no runs yet. Run a scan from the home page."
}

// runRow is one ledger line.
type runRow struct {
	ID               string
	Started          string
	Status           string
	Domains          int
	WorkspaceCertain int
	WorkspaceLikely  int
	GCP              int
	Errors           int
	Wave             string
}

// runDetail is one replayed run.
type runDetail struct {
	RunID   string
	Summary *scanstore.RunSummary
	Result  *scanResult
}
