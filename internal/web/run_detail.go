package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/larsartmann/google-domain-detector/internal/classify"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// run_detail.go opens one run: a UI run replays its verdicts from the web
// journal, a census run shows its journal summary and hands the verdict table
// to the CLI. Both read the journal only — no DNS, no read models.

// handleRunDetail opens one run from whichever journal holds it: UI runs
// replay their verdicts from the web journal, census runs show the journal
// summary (a 100k-domain HTML table is nobody's idea of a page).
func (ui *UI) handleRunDetail(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("id")

	view, handled := ui.runDetailView(r.Context(), scopeWeb, runID)
	if handled {
		ui.render(w, r, http.StatusOK, view)

		return
	}

	view, handled = ui.runDetailView(r.Context(), scopeCensus, runID)
	if handled {
		ui.render(w, r, http.StatusOK, view)

		return
	}

	view = unknownRunView(ui, scopeAll, runID)
	ui.render(w, r, http.StatusOK, view)
}

// handleCensusRunDetail opens one census run read-only.
func (ui *UI) handleCensusRunDetail(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("id")

	view, handled := ui.runDetailView(r.Context(), scopeCensus, runID)
	if !handled {
		view = unknownRunView(ui, scopeCensus, runID)
	}

	ui.render(w, r, http.StatusOK, view)
}

// runDetailView builds one run's page from one journal. handled is false when
// that journal is not configured or does not hold the run, so the caller can
// try the other journal; a journal that fails to open counts as handled (the
// page explains the failure instead of silently looking elsewhere).
func (ui *UI) runDetailView(ctx context.Context, scope runScope, runID string) (page, bool) {
	view := page{
		Title:   "Run detail",
		Path:    scope.basePath(),
		Scope:   scopeAll,
		Form:    ui.defaultForm(),
		Version: ui.cfg.Version,
	}

	if ui.storeFor(scope) == "" {
		return view, false
	}

	if scope == scopeCensus {
		return ui.censusDetailView(ctx, view, runID)
	}

	return ui.webDetailView(ctx, view, runID)
}

// webDetailView replays one UI run from the web journal.
func (ui *UI) webDetailView(ctx context.Context, view page, runID string) (page, bool) {
	sys, err := scanstore.Boot(ctx, ui.cfg.WebStore)
	if err != nil {
		view.ErrorMsg = fmt.Sprintf("open UI journal %s: %v", ui.cfg.WebStore, err)

		return view, true
	}

	defer func() { _ = sys.Close() }()

	replay, err := scanstore.ReplayJournal(ctx, sys, runID)
	if errors.Is(err, scanstore.ErrUnknownRun) || errors.Is(err, scanstore.ErrNoRuns) {
		return view, false
	}

	if err != nil {
		view.ErrorMsg = replayErrorMessage(runID, err)
		view.Detail = &runDetail{RunID: runID, Source: scopeWeb.sourceLabel(), BackPath: scopeAll.basePath()}

		return view, true
	}

	detail := &runDetail{
		RunID:    replay.RunID,
		Source:   scopeWeb.sourceLabel(),
		BackPath: scopeAll.basePath(),
		Result:   &scanResult{Rows: rowsFromResults(replay.Results)},
	}

	if summary := summaryFor(replay); summary != nil {
		detail.Summary = summary
		detail.Result.Counts = summary.Counts
	} else {
		detail.Result.Counts = classify.Count(replay.Results)
	}

	view.Detail = detail

	return view, true
}

// censusDetailView renders one census run's journal summary. The summary
// comes from the run stream itself (a point read), so this works on any
// journal size and never folds or writes the census journal.
func (ui *UI) censusDetailView(ctx context.Context, view page, runID string) (page, bool) {
	summary, err := ui.censusRun(ctx, runID)
	if errors.Is(err, scanstore.ErrUnknownRun) {
		return view, false
	}

	if err != nil {
		view.ErrorMsg = fmt.Sprintf("read census run %s: %v", runID, err)

		return view, true
	}

	view.Detail = &runDetail{
		RunID:    summary.RunID,
		Source:   scopeCensus.sourceLabel(),
		BackPath: scopeAll.basePath(),
		Summary:  &summary,
		CLIHint: fmt.Sprintf(
			"Verdicts for a census run stay with the CLI: "+
				"`google-domain-detector replay --event-store <census.db> --run %s --format csv`. "+
				"The browser shows the journal summary because replaying %d domains into a table is not a page.",
			summary.RunID, summary.Counts.Scanned,
		),
	}

	return view, true
}

// unknownRunView explains a run ID no configured journal holds.
func unknownRunView(ui *UI, scope runScope, runID string) page {
	return page{
		Title:    "Run detail",
		Path:     scope.basePath(),
		Scope:    scope,
		Form:     ui.defaultForm(),
		Version:  ui.cfg.Version,
		ErrorMsg: fmt.Sprintf("Run %s is not in any configured journal.", runID),
		Detail:   &runDetail{RunID: runID, BackPath: scope.basePath()},
	}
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
