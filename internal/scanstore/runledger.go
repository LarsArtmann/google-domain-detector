package scanstore

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// RunLedger reads a journal's run ledger without paying for a projection
// fold: the persisted read model first, the journal itself only when that
// model is empty.
//
// Why not the documented read path (Open + WaitProjectionsSettled + ListRuns):
// on the real census journal (1.95 GB, 866k events, 503k observation rows) the
// projection host never settles inside its 60 s catch-up budget
// ("projections=running(processed=0)"), so settle-first reads on a
// census-scale store hang and then FAIL while the persisted read model is
// complete and answers in ~10 ms. Every CLI write Opens the journal, so the
// model is current in practice; a journal whose model was never written
// (hand-built, legacy, host-bypassing writer) is covered by the journal walk
// instead of a fold. `show`/`enrich` Boot too and point-read
// each domain's own stream (LatestObservation), so they answer an unfolded
// tail while this ledger's model waits for the next Open.
//
// One handle per process: Boot costs ~12-27 s on a census-scale journal, far
// too much per request. The ledger is safe for concurrent reads.
type RunLedger struct {
	path string

	mu     sync.Mutex
	sys    *system.System
	booted bool
	ready  atomic.Bool
	err    error
}

// OpenRunLedger binds a ledger to a journal path. It does not touch the file
// yet: the first read boots it, so a caller can decide the path lazily.
func OpenRunLedger(path string) *RunLedger {
	return &RunLedger{path: path}
}

// Path names the journal this ledger reads.
func (l *RunLedger) Path() string {
	if l == nil {
		return ""
	}

	return l.path
}

// System returns the booted journal handle (no projection host), booting it
// on first use. A boot failure is sticky: later reads report the same cause
// instead of paying for another boot attempt.
func (l *RunLedger) System(ctx context.Context) (*system.System, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.booted {
		return l.sys, l.err
	}

	l.booted = true
	defer l.ready.Store(true)

	sys, err := Boot(ctx, l.path)
	if err != nil {
		l.err = fmt.Errorf("open event store %s: %w", l.path, err)

		return nil, l.err
	}

	l.sys = sys

	return sys, nil
}

// Runs lists the journal's run ledger, newest first.
func (l *RunLedger) Runs(ctx context.Context) ([]RunView, error) {
	sys, err := l.System(ctx)
	if err != nil {
		return nil, err
	}

	views, err := ListRuns(ctx, sys)
	if err != nil {
		return nil, fmt.Errorf("list runs in %s: %w", l.path, err)
	}

	if len(views) > 0 {
		return views, nil
	}

	summaries, err := RunSummaries(ctx, sys)
	if errors.Is(err, ErrNoRuns) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read runs in %s: %w", l.path, err)
	}

	// Journal order is first-started; ledgers read newest first.
	slices.Reverse(summaries)

	return viewsFromSummaries(summaries), nil
}

// Summary reads one run from its run stream (a point read): the journal
// summary with ruleset provenance, no journal walk.
func (l *RunLedger) Summary(ctx context.Context, runID string) (RunSummary, error) {
	sys, err := l.System(ctx)
	if err != nil {
		return RunSummary{}, err
	}

	return RunByID(ctx, sys, runID)
}

// Ready reports whether the first boot has finished, without blocking. A
// page render uses it to answer instantly with a "still loading" note instead
// of holding the request for the whole boot (census-scale stores take minutes
// on a cold page cache).
func (l *RunLedger) Ready() bool {
	if l == nil {
		return false
	}

	return l.ready.Load()
}

// Close releases the journal handle. Reads after Close boot it again.
func (l *RunLedger) Close() error {
	if l == nil {
		return nil
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.sys == nil {
		return nil
	}

	err := l.sys.Close()
	l.sys = nil
	l.booted = false
	l.ready.Store(false)
	l.err = nil

	return err
}

// viewsFromSummaries adapts journal-walk summaries to the ledger shape. The
// read model's extra fields stay default; counts and the wave are the columns
// a ledger shows.
func viewsFromSummaries(summaries []RunSummary) []RunView {
	views := make([]RunView, 0, len(summaries))

	for _, summary := range summaries {
		views = append(views, RunView{
			RunID:       summary.RunID,
			Started:     !summary.StartedAt.IsZero(),
			Completed:   summary.Completed,
			StartedAt:   summary.StartedAt,
			Wave:        summary.Wave,
			ResumedFrom: summary.ResumedFrom,
			Counts:      summary.Counts,
		})
	}

	return views
}
