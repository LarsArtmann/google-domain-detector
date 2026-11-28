package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/larsartmann/google-domain-detector/internal/classify"
	"github.com/larsartmann/google-domain-detector/internal/domain"
	"github.com/larsartmann/google-domain-detector/internal/ranges"
	"github.com/larsartmann/google-domain-detector/internal/scan"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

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

// handleScanPage renders the form and the legend.
func (ui *UI) handleScanPage(w http.ResponseWriter, r *http.Request) {
	ui.render(w, r, http.StatusOK, page{
		Title:   "Google domain detector",
		Path:    "/",
		Form:    ui.defaultForm(),
		Version: ui.cfg.Version,
	})
}

// handleScan runs one scan over the pasted list and renders the verdicts.
// Concurrent submissions are refused instead of joined: two scans sharing
// the resolver would poison each other's results (the CLI's single-flight
// law applies to the UI too).
func (ui *UI) handleScan(w http.ResponseWriter, r *http.Request) {
	view := page{
		Title:   "Scan results",
		Path:    "/",
		Form:    ui.defaultForm(),
		Version: ui.cfg.Version,
	}

	if err := r.ParseForm(); err != nil {
		view.ErrorMsg = "The form could not be read: " + err.Error()

		ui.render(w, r, http.StatusBadRequest, view)

		return
	}

	form, err := ui.scanFormFromRequest(r)
	if err != nil {
		view.Form = form
		view.ErrorMsg = err.Error()

		ui.render(w, r, http.StatusOK, view)

		return
	}

	view.Form = form

	if !ui.scanning.CompareAndSwap(false, true) {
		view.ErrorMsg = "A scan is already running. Wait for it to finish before starting another one."

		ui.render(w, r, http.StatusOK, view)

		return
	}

	defer ui.scanning.Store(false)

	view.Result = ui.runScan(r, form)
	ui.render(w, r, http.StatusOK, view)
}

// runScan parses the pasted domains, loads the range feed, journals the run
// when a store is configured, and scans.
func (ui *UI) runScan(r *http.Request, form scanForm) *scanResult {
	domains, invalid, duplicates := parseDomainList(form.Domains)
	if len(domains) == 0 {
		return &scanResult{Invalid: invalid, Warning: fmt.Sprintf(
			"no usable domains found: %d line(s) rejected. Paste hostnames like example.com, one per line",
			len(invalid)+duplicates,
		)}
	}

	var truncated string

	if len(domains) > maxDomainsPerScan {
		dropped := len(domains) - maxDomainsPerScan
		domains = domains[:maxDomainsPerScan]
		truncated = fmt.Sprintf(
			"%d domain(s) beyond the %d-domain browser limit were not scanned; use the CLI for bulk runs",
			dropped, maxDomainsPerScan,
		)
	}

	result := &scanResult{Invalid: trimEcho(invalid), RangesUsed: form.Ranges, DKIMUsed: form.DKIM}

	ctx, cancel := context.WithTimeout(r.Context(), scanBudget)
	defer cancel()

	var gcp *ranges.Set

	if form.Ranges {
		set, rangesErr := ui.loadRanges(ctx)
		if rangesErr != nil {
			result.Warning = fmt.Sprintf("GCP IP-range matching is off for this scan: %v", rangesErr)
		} else {
			gcp = set
		}
	}

	opts := scan.Options{
		Workers:   form.Workers,
		Timeout:   time.Duration(form.TimeoutSeconds) * time.Second,
		GCP:       gcp,
		ProbeDKIM: form.DKIM,
	}

	finish := ui.startRecording(r, len(domains), form.Workers, &opts)

	started := time.Now()

	results := scan.Run(ctx, ui.cfg.Resolver, domains, opts)

	result.Duration = time.Since(started)
	result.Counts = classify.Count(results)
	result.Rows = rowsFromResults(results)

	if finish != nil {
		runID, recordErr := finish(started, result.Counts)
		if recordErr != nil {
			result.Warning = joinWarning(result.Warning, "run not journaled: "+recordErr.Error())
		}

		result.RunID = runID
	}

	if duplicates > 0 {
		result.Warning = joinWarning(result.Warning, fmt.Sprintf(
			"%d duplicate line(s) were scanned once", duplicates,
		))
	}

	result.Warning = joinWarning(result.Warning, truncated)

	return result
}

// startRecording journals a UI scan when an event store is configured. The
// returned closer reports the journaled run ID; nil means nothing is
// recorded.
func (ui *UI) startRecording(
	r *http.Request,
	inputDomains, workers int,
	opts *scan.Options,
) func(started time.Time, counts classify.Counts) (string, error) {
	if ui.cfg.WebStore == "" {
		return nil
	}

	sys, err := scanstore.Open(r.Context(), ui.cfg.WebStore)
	if err != nil {
		ui.log.Warn("open web event store for scan", "error", err)

		return func(time.Time, classify.Counts) (string, error) {
			return "", fmt.Errorf("open event store %s: %w", ui.cfg.WebStore, err)
		}
	}

	recorder := scanstore.NewRecorder(sys)
	runID := scanstore.NewRunID()

	if err := recorder.StartScan(r.Context(), runID, "", "", inputDomains, 0, workers); err != nil {
		_ = sys.GracefulClose(r.Context())

		return func(time.Time, classify.Counts) (string, error) {
			return "", fmt.Errorf("start run in event store: %w", err)
		}
	}

	sink := scanstore.NewSink(recorder, runID, sinkDepth) //nolint:contextcheck // OnResult(result) carries no ctx by design; the sink buffers into the recorder
	opts.OnResult = sink.OnResult

	return func(started time.Time, counts classify.Counts) (string, error) { //nolint:contextcheck // the closer builds its own shutdown ctx from the request's
		closeCtx := context.WithoutCancel(r.Context())

		sinkErr := sink.Close(closeCtx, time.Since(started), counts)
		closeErr := sys.GracefulClose(closeCtx)

		if sinkErr != nil {
			ui.log.Warn("web scan recording incomplete", "run", runID.Get(), "error", sinkErr)
		}

		if closeErr != nil {
			ui.log.Warn("close event store after web scan", "error", closeErr)
		}

		return runID.Get(), errors.Join(sinkErr, closeErr)
	}
}

// loadRanges loads the GCP feed through the same cached fetch the CLI uses.
func (ui *UI) loadRanges(ctx context.Context) (*ranges.Set, error) {
	userAgent := "google-domain-detector-web"
	if ui.cfg.Version != "" {
		userAgent = "google-domain-detector/" + ui.cfg.Version
	}

	set, _, err := ranges.Load(ctx, ranges.Options{
		URL:       ui.cfg.RangesURL,
		CachePath: ui.cfg.RangesCache,
		UserAgent: userAgent,
	})
	if err != nil {
		return nil, err
	}

	return set, nil
}

// handleRuns renders the UI-scan ledger from the web store's read model.
func (ui *UI) handleRuns(w http.ResponseWriter, r *http.Request) {
	ui.renderRuns(w, r, scopeWeb)
}

// handleCensusRuns renders the census ledger read-only.
func (ui *UI) handleCensusRuns(w http.ResponseWriter, r *http.Request) {
	ui.renderRuns(w, r, scopeCensus)
}

// renderRuns lists one scope's runs. The census scope is a pure reader:
// nothing on this path journals or mutates the census journal.
func (ui *UI) renderRuns(w http.ResponseWriter, r *http.Request, scope runScope) {
	view := page{
		Title:   scope.title(),
		Path:    scope.basePath(),
		Scope:   scope,
		Form:    ui.defaultForm(),
		Version: ui.cfg.Version,
	}

	store := ui.storeFor(scope)
	if store == "" {
		view.Notice = scope.missingStoreNotice()
		ui.render(w, r, http.StatusOK, view)

		return
	}

	sys, err := scanstore.Open(r.Context(), store)
	if err != nil {
		view.ErrorMsg = fmt.Sprintf("open event store %s: %v", store, err)
		ui.render(w, r, http.StatusInternalServerError, view)

		return
	}

	defer func() { _ = sys.Close() }()

	if err := scanstore.WaitProjectionsSettled(r.Context(), sys); err != nil {
		view.ErrorMsg = fmt.Sprintf("read models in %s: %v", store, err)
		ui.render(w, r, http.StatusInternalServerError, view)

		return
	}

	runs, err := scanstore.ListRuns(r.Context(), sys)
	if err != nil {
		view.ErrorMsg = fmt.Sprintf("list runs: %v", err)
		ui.render(w, r, http.StatusInternalServerError, view)

		return
	}

	if len(runs) == 0 {
		view.Notice = scope.emptyStoreNotice()
	}

	view.Runs = runRows(runs)
	ui.render(w, r, http.StatusOK, view)
}

// handleRunDetail replays one UI-scan run from the web journal.
func (ui *UI) handleRunDetail(w http.ResponseWriter, r *http.Request) {
	ui.renderRunDetail(w, r, scopeWeb)
}

// handleCensusRunDetail replays one census run read-only: no DNS, no
// projections, no writes to the census journal.
func (ui *UI) handleCensusRunDetail(w http.ResponseWriter, r *http.Request) {
	ui.renderRunDetail(w, r, scopeCensus)
}

// renderRunDetail rebuilds one run from its journal alone.
func (ui *UI) renderRunDetail(w http.ResponseWriter, r *http.Request, scope runScope) {
	view := page{
		Title:   "Run detail",
		Path:    scope.basePath(),
		Scope:   scope,
		Form:    ui.defaultForm(),
		Version: ui.cfg.Version,
	}

	store := ui.storeFor(scope)
	if store == "" {
		view.Notice = scope.missingStoreNotice()
		ui.render(w, r, http.StatusOK, view)

		return
	}

	runID := r.PathValue("id")

	sys, err := scanstore.Boot(r.Context(), store)
	if err != nil {
		view.ErrorMsg = fmt.Sprintf("open event store %s: %v", store, err)
		ui.render(w, r, http.StatusInternalServerError, view)

		return
	}

	defer func() { _ = sys.Close() }()

	replay, err := scanstore.ReplayJournal(r.Context(), sys, runID)
	if err != nil {
		view.ErrorMsg = replayErrorMessage(runID, err)
		ui.render(w, r, http.StatusOK, view)

		return
	}

	detail := &runDetail{RunID: replay.RunID, Result: &scanResult{Rows: rowsFromResults(replay.Results)}}

	if summary := summaryFor(replay); summary != nil {
		detail.Summary = summary
		detail.Result.Counts = summary.Counts
	} else {
		detail.Result.Counts = classify.Count(replay.Results)
	}

	view.Detail = detail
	ui.render(w, r, http.StatusOK, view)
}

// render writes a page, or just the results panel for an HTMX request
// (fragments swap into #results; a plain form post gets the whole page).
func (ui *UI) render(w http.ResponseWriter, r *http.Request, status int, view page) {
	var component templ.Component = pageView(view) //nolint:contextcheck // templ components are ctx-free until Render(r.Context(), w)

	if isHTMX(r) {
		component = resultsPanel(view) //nolint:contextcheck // same: ctx arrives at Render, not at construction
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Vary", "Hx-Request")
	w.WriteHeader(status)

	if err := component.Render(r.Context(), w); err != nil {
		ui.log.Error("render page", "path", r.URL.Path, "error", err)
	}
}

// isHTMX reports whether the request came from the htmx runtime.
func isHTMX(r *http.Request) bool {
	return r.Header.Get("Hx-Request") == "true"
}

// scanFormFromRequest validates the submitted controls.
func (ui *UI) scanFormFromRequest(r *http.Request) (scanForm, error) {
	form := scanForm{
		Domains: strings.TrimSpace(r.PostForm.Get("domains")),
		Ranges:  r.PostForm.Get("ranges") == "on",
		DKIM:    r.PostForm.Get("dkim") == "on",
	}

	workers, err := strconv.Atoi(defaultString(r.PostForm.Get("workers"), strconv.Itoa(ui.cfg.Workers)))
	if err != nil || workers < 1 || workers > 64 {
		return form, errWorkerBounds
	}

	timeout, err := strconv.Atoi(defaultString(
		r.PostForm.Get("timeout"),
		strconv.Itoa(int(ui.cfg.Timeout.Seconds())),
	))
	if err != nil || timeout < 1 || timeout > 60 {
		return form, errTimeoutBounds
	}

	form.Workers = workers
	form.TimeoutSeconds = timeout

	if form.Domains == "" {
		return form, errNoDomains
	}

	return form, nil
}

// defaultForm is the first-render form state.
func (ui *UI) defaultForm() scanForm {
	timeout := int(ui.cfg.Timeout.Seconds())
	if timeout <= 0 {
		timeout = 5
	}

	workers := ui.cfg.Workers
	if workers <= 0 {
		workers = 8
	}

	return scanForm{
		Workers:        workers,
		TimeoutSeconds: timeout,
		Ranges:         ui.cfg.RangesEnabled,
		DKIM:           ui.cfg.DKIMEnabled,
	}
}

// parseDomainList turns pasted text into normalized domains, reporting the
// rejected lines and how many duplicates were collapsed.
func parseDomainList(text string) ([]domain.Domain, []string, int) {
	seen := make(map[string]struct{})

	var (
		domains    []domain.Domain
		invalid    []string
		duplicates int
	)

	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		dom, err := domain.Parse(line)
		if err != nil {
			invalid = append(invalid, line)

			continue
		}

		key := dom.String()
		if _, ok := seen[key]; ok {
			duplicates++

			continue
		}

		seen[key] = struct{}{}

		domains = append(domains, dom)
	}

	return domains, invalid, duplicates
}

// rowsFromResults maps scanner results onto the table's view model.
func rowsFromResults(results []classify.Result) []domainRow {
	rows := make([]domainRow, 0, len(results))

	for _, res := range results {
		rows = append(rows, domainRow{
			Domain:    res.Domain,
			Workspace: res.WorkspaceVerdict(),
			GCP:       res.GCPVerdict(),
			Google:    res.GenericGoogle(),
			Evidence:  res.Evidences,
			Err:       res.Err,
			ErrKind:   res.ErrKind,
			Unscanned: res.Unscanned,
		})
	}

	return rows
}

// runRows maps the ledger read model onto the table's view model.
func runRows(runs []scanstore.RunView) []runRow {
	rows := make([]runRow, 0, len(runs))

	for _, run := range runs {
		status := "running"
		if run.Completed {
			status = "completed"
		}

		rows = append(rows, runRow{
			ID:               run.RunID,
			Started:          run.StartedAt.UTC().Format("2006-01-02 15:04 UTC"),
			Status:           status,
			Domains:          run.Counts.Scanned,
			WorkspaceCertain: run.Counts.WorkspaceCertain,
			WorkspaceLikely:  run.Counts.WorkspaceLikely,
			GCP:              run.Counts.GCPCertain,
			Errors:           run.Counts.Errors,
			Wave:             run.Wave,
		})
	}

	return rows
}

// summaryFor locates the replayed run's journal summary.
func summaryFor(replay scanstore.Replay) *scanstore.RunSummary {
	for i := range replay.Runs {
		if replay.Runs[i].RunID == replay.RunID {
			return &replay.Runs[i]
		}
	}

	return nil
}

// replayErrorMessage turns journal errors into user-facing text.
func replayErrorMessage(runID string, err error) string {
	switch {
	case errors.Is(err, scanstore.ErrNoRuns):
		return "The journal holds no runs yet."
	case errors.Is(err, scanstore.ErrUnknownRun):
		return fmt.Sprintf("Run %s is not in this journal.", runID)
	default:
		return "Replay failed: " + err.Error()
	}
}

// trimEcho bounds the rejected-line list.
func trimEcho(invalid []string) []string {
	if len(invalid) <= maxInvalidEcho {
		return invalid
	}

	return invalid[:maxInvalidEcho]
}

// joinWarning appends a warning to an existing one; empty additions vanish.
func joinWarning(existing, next string) string {
	if next == "" {
		return existing
	}

	if existing == "" {
		return next
	}

	return existing + ". " + next
}

// defaultString returns fallback when value is empty.
func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}
