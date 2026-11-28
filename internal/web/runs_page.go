package web

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/larsartmann/google-domain-detector/internal/classify"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// runs_page.go holds both run ledgers: the UI's own journal and the
// read-only census view. The census scope is a pure reader — nothing on these
// paths journals or mutates the census journal.

// handleRuns renders the UI-scan ledger from the web store's read model.
func (ui *UI) handleRuns(w http.ResponseWriter, r *http.Request) {
	ui.renderRuns(w, r, scopeWeb)
}

// handleCensusRuns renders the census ledger read-only.
func (ui *UI) handleCensusRuns(w http.ResponseWriter, r *http.Request) {
	ui.renderRuns(w, r, scopeCensus)
}

// renderRuns lists one scope's runs.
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
