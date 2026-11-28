package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/larsartmann/google-domain-detector/internal/classify"
	"github.com/larsartmann/google-domain-detector/internal/ranges"
	"github.com/larsartmann/google-domain-detector/internal/scan"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// scan_page.go holds the scan page's handler, the one-scan-at-a-time
// orchestration behind it, and the journaling that turns a finished scan into
// events. Record interpretation stays in internal/classify.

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

	sink := scanstore.NewSink(recorder, runID, sinkDepth) //nolint:contextcheck // OnResult takes no ctx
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
