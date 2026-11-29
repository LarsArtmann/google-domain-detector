package web

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/larsartmann/go-cqrs-lite/system/v4"

	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// census.go is the read-only census journal reader. Census pages read the
// journal the way a reader should: Boot (no projection host, no writes, no
// scan events) plus either the persisted read model or a point read of one
// run's stream.
//
// Why census pages must not use the UI-store path (Open +
// WaitProjectionsSettled + ListRuns): measured on the real census journal
// (1.95 GB, 866k events, 503k observation rows) the projection workers never
// settle inside the 60 s catch-up budget ("projections=running(processed=0)")
// while the persisted read model is already complete and answers ListRuns in
// ~10 ms. Open keeps the ledger dead; Boot answers it.
//
// The handle is booted at most once per process: Boot costs ~12 s on that
// journal (engine probing), which is fine once and far too slow per request.
type censusReader struct {
	mu      sync.Mutex
	path    string
	sys     *system.System
	openErr error
	booted  bool
}

// censusSystem returns the booted census journal, booting it on first use.
// A boot failure is sticky: every later page reports the same cause once
// instead of paying for another 12 s attempt.
func (ui *UI) censusSystem(ctx context.Context) (*system.System, error) {
	reader := &ui.census

	reader.mu.Lock()
	defer reader.mu.Unlock()

	if reader.booted {
		return reader.sys, reader.openErr
	}

	reader.booted = true
	reader.path = ui.cfg.CensusStore

	sys, err := scanstore.Boot(ctx, reader.path)
	if err != nil {
		reader.openErr = fmt.Errorf("open census journal %s: %w", reader.path, err)

		return nil, reader.openErr
	}

	reader.sys = sys

	return sys, nil
}

// WarmCensus boots the census journal ahead of the first census page view so
// the click does not wait for the engine. It is advisory: failures surface on
// the pages that need the journal.
func (ui *UI) WarmCensus(ctx context.Context) {
	if ui.cfg.CensusStore == "" {
		return
	}

	if _, err := ui.censusSystem(ctx); err != nil {
		ui.log.Warn("census journal unavailable", "store", ui.cfg.CensusStore, "error", err)
	}
}

// Close releases the census journal handle.
func (ui *UI) Close() error {
	reader := &ui.census

	reader.mu.Lock()
	defer reader.mu.Unlock()

	if reader.sys == nil {
		return nil
	}

	err := reader.sys.Close()
	reader.sys = nil
	reader.booted = false

	return err
}

// censusSummaries lists the census journal's runs, newest first. The
// persisted read model answers this instantly; a journal whose read model was
// never folded (or vanished) falls back to a journal walk, which is correct
// but pays the full scan.
func (ui *UI) censusSummaries(ctx context.Context) ([]scanstore.RunSummary, error) {
	sys, err := ui.censusSystem(ctx)
	if err != nil {
		return nil, err
	}

	views, err := scanstore.ListRuns(ctx, sys)
	if err != nil {
		return nil, fmt.Errorf("list census runs: %w", err)
	}

	if len(views) > 0 {
		return summariesFromViews(views), nil
	}

	summaries, err := scanstore.RunSummaries(ctx, sys)
	if errors.Is(err, scanstore.ErrNoRuns) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read census journal runs: %w", err)
	}

	// Journal order is first-started; ledgers read newest first.
	slices.Reverse(summaries)

	return summaries, nil
}

// censusRun reads one census run's summary from its run stream (a point
// read, microseconds) and reports unknown runs with scanstore.ErrUnknownRun.
func (ui *UI) censusRun(ctx context.Context, runID string) (scanstore.RunSummary, error) {
	sys, err := ui.censusSystem(ctx)
	if err != nil {
		return scanstore.RunSummary{}, err
	}

	return scanstore.RunByID(ctx, sys, runID)
}

// summariesFromViews adapts read-model rows to the journal summary shape.
// Ruleset stays empty: the run_views projection carries counts and the wave,
// never the ruleset — the point read in censusRun has it.
func summariesFromViews(views []scanstore.RunView) []scanstore.RunSummary {
	out := make([]scanstore.RunSummary, 0, len(views))

	for _, view := range views {
		out = append(out, scanstore.RunSummary{
			RunID:       view.RunID,
			StartedAt:   view.StartedAt,
			Completed:   view.Completed,
			ResumedFrom: view.ResumedFrom,
			Wave:        view.Wave,
			Counts:      view.Counts,
		})
	}

	return out
}
