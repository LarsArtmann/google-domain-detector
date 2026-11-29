package web

import (
	"context"
	"fmt"

	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// census.go is the read-only census journal binding. Census pages read the
// journal the way a reader should: Boot (no projection host, no writes, no
// scan events) plus the persisted read model or a point read of one run's
// stream. scanstore.RunLedger owns that logic and the process-wide handle —
// see its doc comment for the measured reason settle-first reads are wrong at
// census scale.

// censusLedger returns the census journal ledger, or nil when no census
// journal is configured.
func (ui *UI) censusLedger() *scanstore.RunLedger {
	if ui.cfg.CensusStore == "" {
		return nil
	}

	return ui.census
}

// censusRuns lists the census journal's runs, newest first.
func (ui *UI) censusRuns(ctx context.Context) ([]scanstore.RunView, error) {
	ledger := ui.censusLedger()
	if ledger == nil {
		return nil, nil
	}

	return ledger.Runs(ctx)
}

// censusRun reads one census run's summary from its run stream.
func (ui *UI) censusRun(ctx context.Context, runID string) (scanstore.RunSummary, error) {
	ledger := ui.censusLedger()
	if ledger == nil {
		return scanstore.RunSummary{}, fmt.Errorf("%w: %q", scanstore.ErrUnknownRun, runID)
	}

	return ledger.Summary(ctx, runID)
}

// WarmCensus boots the census journal ahead of the first census page view so
// the click does not wait for the engine. It is advisory: failures surface on
// the pages that need the journal.
func (ui *UI) WarmCensus(ctx context.Context) {
	ledger := ui.censusLedger()
	if ledger == nil {
		return
	}

	if _, err := ledger.Runs(ctx); err != nil {
		ui.log.Warn("census journal unavailable", "store", ledger.Path(), "error", err)
	}
}

// Close releases the census journal handle.
func (ui *UI) Close() error {
	return ui.census.Close()
}
