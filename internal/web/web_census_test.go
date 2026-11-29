package web

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/google-domain-detector/internal/classify"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// web_census_test.go covers the census journal binding: the boot notice a
// cold census-scale store shows, and the seeding helper the ledger tests
// share.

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
