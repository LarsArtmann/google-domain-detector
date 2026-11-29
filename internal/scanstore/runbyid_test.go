package scanstore_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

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
