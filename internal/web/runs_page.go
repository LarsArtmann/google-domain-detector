package web

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// runs_page.go holds the run ledgers. The
// merged /runs page lists both journals; the census scope stays a pure
// reader — nothing on these paths journals, folds, or mutates the census
// journal.

// handleRuns renders the merged ledger: UI scans plus census runs.
func (ui *UI) handleRuns(w http.ResponseWriter, r *http.Request) {
	ui.renderMergedRuns(w, r)
}

// handleCensusRuns renders the census ledger read-only.
func (ui *UI) handleCensusRuns(w http.ResponseWriter, r *http.Request) {
	ui.renderRuns(w, r, scopeCensus)
}

// renderMergedRuns lists every run the configured journals hold, newest
// first, each row carrying the journal it came from. One journal failing
// still lists the other — a broken census journal must not hide UI scans.
func (ui *UI) renderMergedRuns(w http.ResponseWriter, r *http.Request) {
	view := page{
		Title:   scopeAll.title(),
		Path:    scopeAll.basePath(),
		Scope:   scopeAll,
		Form:    ui.defaultForm(),
		Version: ui.cfg.Version,
	}

	var failures []string

	notes := ui.censusNotes()
	if len(notes) > 0 {
		view.Notice = strings.Join(notes, " ")
		view.NoticeTitle = censusLoadingTitle
	}

	if ui.cfg.WebStore != "" {
		runs, err := ui.webRuns(r.Context())
		if err != nil {
			failures = append(failures, err.Error())
		} else {
			view.Runs = append(view.Runs, rowsFromViews(runs, scopeAll.basePath(), scopeWeb)...)
		}
	}

	if ui.cfg.CensusStore != "" {
		runs, err := ui.censusRuns(r.Context())
		if err != nil {
			failures = append(failures, err.Error())
		} else {
			view.Runs = append(view.Runs, rowsFromViews(runs, scopeAll.basePath(), scopeCensus)...)
		}
	}

	view.ErrorMsg = strings.Join(failures, "; ")

	sortRunRows(view.Runs)

	if len(view.Runs) == 0 && view.ErrorMsg == "" && view.Notice == "" {
		if ui.cfg.WebStore == "" && ui.cfg.CensusStore == "" {
			view.Notice = scopeAll.missingStoreNotice()
			view.NoticeTitle = "No journal configured"
		} else {
			view.Notice = scopeAll.emptyStoreNotice()
		}
	}

	ui.render(w, r, http.StatusOK, view)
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

	// The ledger page answers instantly even while the journal boots: the
	// first read of a census-scale store takes minutes on a cold cache, and
	// a request must not hang for that.
	if notes := ui.censusNotes(); len(notes) > 0 {
		view.Notice = strings.Join(notes, " ")
		view.NoticeTitle = censusLoadingTitle
		ui.render(w, r, http.StatusOK, view)

		return
	}

	runs, err := ui.censusRuns(r.Context())
	if err != nil {
		view.ErrorMsg = err.Error()
		ui.render(w, r, http.StatusInternalServerError, view)

		return
	}

	if len(runs) == 0 {
		view.Notice = scope.emptyStoreNotice()
	}

	view.Runs = rowsFromViews(runs, scope.basePath(), scope)
	ui.render(w, r, http.StatusOK, view)
}

// censusLoadingTitle labels the census ledger's boot notice.
const censusLoadingTitle = "Census journal loading"

// censusNotes explains a census ledger that cannot answer yet: the journal is
// still booting, so the page renders without it instead of blocking.
func (ui *UI) censusNotes() []string {
	ledger := ui.censusLedger()
	if ledger == nil || ledger.Ready() {
		return nil
	}

	return []string{
		"The census journal is still booting (" + ledger.Path() + "). " +
			"A census-scale store takes a while on its first read — reload in a moment " +
			"to see its runs.",
	}
}

// webRuns lists the UI journal's runs through the projection read model (the
// UI store is small, so Open + settle is cheap and current).
func (ui *UI) webRuns(ctx context.Context) ([]scanstore.RunView, error) {
	sys, err := scanstore.Open(ctx, ui.cfg.WebStore)
	if err != nil {
		return nil, fmt.Errorf("open UI journal %s: %w", ui.cfg.WebStore, err)
	}

	defer func() { _ = sys.Close() }()

	if err := scanstore.WaitProjectionsSettled(ctx, sys); err != nil {
		return nil, fmt.Errorf("read models in %s: %w", ui.cfg.WebStore, err)
	}

	runs, err := scanstore.ListRuns(ctx, sys)
	if err != nil {
		return nil, fmt.Errorf("list UI runs: %w", err)
	}

	return runs, nil
}

// rowsFromViews maps ledger rows onto the view model.
func rowsFromViews(runs []scanstore.RunView, base string, scope runScope) []runRow {
	rows := make([]runRow, 0, len(runs))

	for _, run := range runs {
		status := "running"
		if run.Completed {
			status = "completed"
		}

		rows = append(rows, runRow{
			ID:               run.RunID,
			Source:           scope.sourceLabel(),
			Href:             base + "/" + run.RunID,
			StartedAt:        run.StartedAt,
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

// sortRunRows orders the merged ledger newest first, ties by run ID so the
// page never reshuffles between reloads.
func sortRunRows(rows []runRow) {
	slices.SortStableFunc(rows, func(a, b runRow) int {
		if diff := b.StartedAt.Compare(a.StartedAt); diff != 0 {
			return diff
		}

		return strings.Compare(a.ID, b.ID)
	})
}
