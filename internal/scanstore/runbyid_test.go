package scanstore_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/system/v4"

	"github.com/larsartmann/google-domain-detector/internal/classify"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// TestRunByIDReadsTheRunStream pins the point read the UI's census pages use:
// one run stream answers the whole summary (start stamp, wave, ruleset,
// resumed-from, counts) without walking the journal or touching read models,
// and an unknown ID reports ErrUnknownRun.
func TestRunByIDReadsTheRunStream(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dsn := filepath.Join(t.TempDir(), "scans.db")

	writer, err := scanstore.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	recorder := scanstore.NewRecorder(writer)
	results := []classify.Result{workspaceResult("acme.com"), failedResult()}

	doneRun := scanstore.NewRunID()
	if err := recorder.StartScan(ctx, doneRun, "", "tranco1m-z", len(results), 0, 4); err != nil {
		t.Fatalf("start done run: %v", err)
	}

	for _, result := range results {
		if err := recorder.Observe(ctx, doneRun, result); err != nil {
			t.Fatalf("observe: %v", err)
		}
	}

	counts := classify.Count(results)
	if err := recorder.CompleteScan(ctx, doneRun, time.Minute, counts); err != nil {
		t.Fatalf("complete run: %v", err)
	}

	openRun := scanstore.NewRunID()
	if err := recorder.StartScan(ctx, openRun, doneRun.Get(), "", 1, 0, 4); err != nil {
		t.Fatalf("start open run: %v", err)
	}

	if err := writer.GracefulClose(ctx); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	sys, err := scanstore.Boot(ctx, dsn)
	if err != nil {
		t.Fatalf("boot: %v", err)
	}

	defer func() { _ = sys.Close() }()

	summary, err := scanstore.RunByID(ctx, sys, doneRun.Get())
	if err != nil {
		t.Fatalf("RunByID: %v", err)
	}

	if !summary.Completed || summary.Wave != "tranco1m-z" || summary.Counts != counts {
		t.Errorf("summary = %+v, want completed tranco1m-z run with %+v", summary, counts)
	}

	if summary.Ruleset != classify.CurrentRuleset {
		t.Errorf("ruleset = %q, want the stamped %q", summary.Ruleset, classify.CurrentRuleset)
	}

	if summary.StartedAt.IsZero() {
		t.Error("started_at missing: the run stream carries the start stamp")
	}

	openSummary, err := scanstore.RunByID(ctx, sys, openRun.Get())
	if err != nil {
		t.Fatalf("RunByID open run: %v", err)
	}

	if openSummary.Completed {
		t.Error("unfinished run reported as completed")
	}

	if openSummary.ResumedFrom != doneRun.Get() {
		t.Errorf("resumed_from = %q, want %q", openSummary.ResumedFrom, doneRun.Get())
	}

	for _, unknown := range []string{"01NOPE0000000000000000NOPE", "not a ulid"} {
		if _, err := scanstore.RunByID(ctx, sys, unknown); !errors.Is(err, scanstore.ErrUnknownRun) {
			t.Errorf("RunByID(%q) error = %v, want ErrUnknownRun", unknown, err)
		}
	}
}

// TestRunLedgerReadsReadModelThenJournal pins both RunLedger paths: a folded
// journal answers from the persisted read model, and a journal whose read
// model was never folded (events written through a Boot-composed system, no
// projection host) still lists its runs via the journal walk.
func TestRunLedgerReadsReadModelThenJournal(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()

	folded := filepath.Join(dir, "folded.db")
	seedRun(t, ctx, folded, "wave-folded", true)

	ledger := scanstore.OpenRunLedger(folded)

	defer func() { _ = ledger.Close() }()

	runs, err := ledger.Runs(ctx)
	if err != nil {
		t.Fatalf("folded ledger: %v", err)
	}

	if len(runs) != 1 || runs[0].Wave != "wave-folded" || !runs[0].Completed {
		t.Fatalf("folded ledger = %+v, want one completed wave-folded run", runs)
	}

	unfolded := filepath.Join(dir, "unfolded.db")
	seedRun(t, ctx, unfolded, "wave-unfolded", false)

	unfoldedLedger := scanstore.OpenRunLedger(unfolded)

	defer func() { _ = unfoldedLedger.Close() }()

	runs, err = unfoldedLedger.Runs(ctx)
	if err != nil {
		t.Fatalf("unfolded ledger: %v", err)
	}

	if len(runs) != 1 || runs[0].Wave != "wave-unfolded" || runs[0].Counts.Scanned != 1 {
		t.Fatalf("unfolded ledger = %+v, want one run from the journal walk", runs)
	}

	summary, err := unfoldedLedger.Summary(ctx, runs[0].RunID)
	if err != nil {
		t.Fatalf("unfolded summary: %v", err)
	}

	if summary.Wave != "wave-unfolded" || summary.Ruleset != classify.CurrentRuleset {
		t.Errorf("summary = %+v, want the journal's wave + ruleset", summary)
	}

	if _, err := unfoldedLedger.Summary(ctx, "01NOPE0000000000000000NOPE"); !errors.Is(err, scanstore.ErrUnknownRun) {
		t.Errorf("unknown run error = %v, want ErrUnknownRun", err)
	}

	if ledger.Path() != folded {
		t.Errorf("Path() = %q, want %q", ledger.Path(), folded)
	}
}

// seedRun journals one run, folding projections only when the caller asks for
// them (a Boot-composed system has no projection host).
func seedRun(t *testing.T, ctx context.Context, dsn, wave string, fold bool) {
	t.Helper()

	var (
		sys *system.System
		err error
	)

	if fold {
		sys, err = scanstore.Open(ctx, dsn)
	} else {
		sys, err = scanstore.Boot(ctx, dsn)
	}

	if err != nil {
		t.Fatalf("open %s: %v", dsn, err)
	}

	recorder := scanstore.NewRecorder(sys)
	runID := scanstore.NewRunID()
	results := []classify.Result{workspaceResult("seed.example")}

	if err := recorder.StartScan(ctx, runID, "", wave, len(results), 0, 2); err != nil {
		t.Fatalf("start: %v", err)
	}

	for _, result := range results {
		if err := recorder.Observe(ctx, runID, result); err != nil {
			t.Fatalf("observe: %v", err)
		}
	}

	if err := recorder.CompleteScan(ctx, runID, time.Second, classify.Count(results)); err != nil {
		t.Fatalf("complete: %v", err)
	}

	if fold {
		if err := sys.GracefulClose(ctx); err != nil {
			t.Fatalf("close writer: %v", err)
		}

		return
	}

	if err := sys.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
}
