package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/google-domain-detector/internal/classify"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// web_journal_test.go proves the store split: UI scans journal into the web
// store only, the census journal stays byte-identical, and both ledgers replay
// independently.

// listSingleRun lists a journal and asserts exactly one run, returning its ID.
func listSingleRun(ctx context.Context, path string) (string, error) {
	runs, err := listRuns(ctx, path)
	if err != nil {
		return "", err
	}

	if len(runs) != 1 {
		return "", fmt.Errorf("runs = %d, want 1", len(runs))
	}

	return runs[0].RunID, nil
}

// listRuns opens a journal read-style, settles projections, and lists runs.
func listRuns(ctx context.Context, path string) ([]scanstore.RunView, error) {
	sys, err := scanstore.Open(ctx, path)
	if err != nil {
		return nil, err
	}

	defer func() { _ = sys.Close() }()

	if err := scanstore.WaitProjectionsSettled(ctx, sys); err != nil {
		return nil, err
	}

	return scanstore.ListRuns(ctx, sys)
}

func TestScanJournalsToWebStore(t *testing.T) {
	t.Parallel()

	store := filepath.Join(t.TempDir(), "web.db")
	m := mux(newTestUI(googleMX(), store, ""))

	rec := postForm(m, encodeForm(url.Values{
		"domains": {"example.com"},
		"workers": {"4"},
		"timeout": {"2"},
	}), true)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}

	ctx := context.Background()

	sys, err := scanstore.Open(ctx, store)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	defer func() { _ = sys.Close() }()

	if err := scanstore.WaitProjectionsSettled(ctx, sys); err != nil {
		t.Fatalf("settle projections: %v", err)
	}

	runs, err := scanstore.ListRuns(ctx, sys)
	if err != nil {
		t.Fatalf("list runs: %v", err)
	}

	if len(runs) != 1 || !runs[0].Completed {
		t.Fatalf("runs = %+v, want one completed run", runs)
	}
}

func TestWebStoreIsolationFromCensusStore(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dir := t.TempDir()
	censusPath := filepath.Join(dir, "scans.db")
	webPath := filepath.Join(dir, "web.db")

	// Seed the census journal with one CLI-shaped run.
	censusID, err := seedCensusJournal(ctx, censusPath)
	if err != nil {
		t.Fatalf("seed census journal: %v", err)
	}

	m := mux(newTestUI(googleMX(), webPath, censusPath))

	rec := get(m, "/census")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), censusID) {
		t.Fatalf("census ledger must list the census run (status %d, run %s)", rec.Code, censusID)
	}

	rec = postForm(m, encodeForm(url.Values{
		"domains": {"example.com"},
		"workers": {"4"},
		"timeout": {"2"},
	}), true)

	if rec.Code != http.StatusOK {
		t.Fatalf("scan status = %d: %s", rec.Code, rec.Body.String())
	}

	// The UI scan must NOT have touched the census journal.
	finalRuns, err := listRuns(ctx, censusPath)
	if err != nil {
		t.Fatalf("relist census ledger: %v", err)
	}

	if len(finalRuns) != 1 || finalRuns[0].RunID != censusID {
		t.Fatalf("census journal changed by a UI scan: %+v (want only %s)", finalRuns, censusID)
	}

	// Both ledgers render independently.
	rec = get(m, "/runs")
	if !strings.Contains(rec.Body.String(), "Recorded runs") {
		t.Error("web ledger page missing")
	}

	assertCensusPages(t, m, censusID)
}

// assertCensusPages pins the census surfaces: the merged ledger lists the
// census run, /census/{id} shows its journal summary, and /runs/{id} hands the
// verdict table to the CLI instead of replaying 100k rows.
func assertCensusPages(t *testing.T, m *http.ServeMux, censusID string) {
	t.Helper()

	rec := get(m, "/runs")
	if rec.Code != http.StatusOK {
		t.Fatalf("merged ledger status = %d", rec.Code)
	}

	if body := rec.Body.String(); !strings.Contains(body, censusID) || !strings.Contains(body, "census") {
		t.Fatalf("merged ledger must list the census run (run %s)", censusID)
	}

	rec = get(m, "/census/"+censusID)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "tranco1m-b") {
		t.Fatalf("census summary missing the run's wave (status %d)", rec.Code)
	}

	rec = get(m, "/runs/"+censusID)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "--run "+censusID) {
		t.Fatalf("census run detail must hand verdicts to the CLI (status %d)", rec.Code)
	}
}

func TestRunDetailReplaysFromJournal(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := filepath.Join(t.TempDir(), "web.db")

	m := mux(newTestUI(googleMX(), store, ""))
	rec := postForm(m, encodeForm(url.Values{
		"domains": {"example.com"},
		"workers": {"4"},
		"timeout": {"2"},
	}), true)

	if rec.Code != http.StatusOK {
		t.Fatalf("scan status = %d", rec.Code)
	}

	sys, err := scanstore.Open(ctx, store)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	if err := scanstore.WaitProjectionsSettled(ctx, sys); err != nil {
		t.Fatalf("settle: %v", err)
	}

	runs, err := scanstore.ListRuns(ctx, sys)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	_ = sys.Close()

	if len(runs) != 1 {
		t.Fatalf("runs = %d, want 1", len(runs))
	}

	rec = get(m, "/runs/"+runs[0].RunID)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "example.com") {
		t.Fatalf("replay page missing the scanned domain (status %d)", rec.Code)
	}

	rec = get(m, "/runs/01NOPE0000000000000000NOPE")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "not in any configured journal") {
		t.Errorf("unknown run must say so (status %d)", rec.Code)
	}
}

func TestRunsPageWithoutStore(t *testing.T) {
	t.Parallel()

	m := mux(newTestUI(googleMX(), "", ""))

	rec := get(m, "/runs")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "--event-store") {
		t.Error("missing store must explain how to enable journaling")
	}

	rec = get(m, "/census")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "--census-store") {
		t.Error("missing census store must explain how to enable browsing")
	}
}

// TestMergedRunsListsCensusRuns proves the point of the merged ledger: a
// server configured with ONLY a census journal (the `nix run .#ui` default
// after auto-discovery) lists those runs instead of an empty page.
func TestMergedRunsListsCensusRuns(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	censusPath := filepath.Join(t.TempDir(), "census.db")

	censusID, err := seedCensusJournal(ctx, censusPath)
	if err != nil {
		t.Fatalf("seed census journal: %v", err)
	}

	m := mux(newTestUI(googleMX(), "", censusPath))

	rec := get(m, "/runs")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, censusID) || !strings.Contains(body, "tranco1m-b") {
		t.Fatalf("merged ledger must list the census run (run %s, wave tranco1m-b)", censusID)
	}

	if strings.Contains(body, "No journal is configured") {
		t.Error("merged ledger claimed no journal while a census journal was configured")
	}
}

// TestMergedRunsWithoutStores explains both switches when nothing is set.
func TestMergedRunsWithoutStores(t *testing.T) {
	t.Parallel()

	m := mux(newTestUI(googleMX(), "", ""))

	rec := get(m, "/runs")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "--event-store") || !strings.Contains(body, "--census-store") {
		t.Error("missing journals must name both switches")
	}
}

func TestReplayErrorMessage(t *testing.T) {
	t.Parallel()

	if msg := replayErrorMessage("x", scanstore.ErrNoRuns); msg != "The journal holds no runs yet." {
		t.Errorf("ErrNoRuns message = %q", msg)
	}

	if msg := replayErrorMessage("run-1", scanstore.ErrUnknownRun); msg != "Run run-1 is not in this journal." {
		t.Errorf("ErrUnknownRun message = %q", msg)
	}
}

// TestCensusLedgerBootingNotice proves the census pages answer instantly
// while the journal is still booting: a cold census-scale store takes minutes
// on its first read, and a request must not hang (or time out) for that.
func TestCensusLedgerBootingNotice(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	censusPath := filepath.Join(t.TempDir(), "census.db")

	if _, err := seedCensusJournal(ctx, censusPath); err != nil {
		t.Fatalf("seed census journal: %v", err)
	}

	ui := New(Config{Resolver: googleMX(), Version: "test", CensusStore: censusPath})
	m := mux(ui)

	rec := get(m, "/census")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "still booting") {
		t.Fatalf("unwarmed census page must say it is booting (status %d)", rec.Code)
	}

	rec = get(m, "/runs")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "still booting") {
		t.Fatalf("unwarmed merged ledger must say the census journal is booting (status %d)", rec.Code)
	}

	ui.WarmCensus(ctx)

	rec = get(m, "/census")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "still booting") {
		t.Fatalf("warmed census page must render the ledger (status %d)", rec.Code)
	}
}

// seedCensusJournal journals one completed run and returns its ID.
func seedCensusJournal(ctx context.Context, path string) (string, error) {
	census, err := scanstore.Open(ctx, path)
	if err != nil {
		return "", err
	}

	recorder := scanstore.NewRecorder(census)
	runID := scanstore.NewRunID()

	if err := recorder.StartScan(ctx, runID, "", "tranco1m-b", 1, 0, 4); err != nil {
		return "", err
	}

	if err := recorder.Observe(ctx, runID, classify.Result{Domain: "census.example"}); err != nil {
		return "", err
	}

	if err := recorder.CompleteScan(ctx, runID, time.Second, classify.Counts{Scanned: 1}); err != nil {
		return "", err
	}

	if err := census.Close(); err != nil {
		return "", err
	}

	return listSingleRun(ctx, path)
}
