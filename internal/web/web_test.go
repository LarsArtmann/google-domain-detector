package web

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/google-domain-detector/internal/classify"
	"github.com/larsartmann/google-domain-detector/internal/resolve"
	"github.com/larsartmann/google-domain-detector/internal/scanstore"
)

// script is a DNS oracle with per-domain answers; everything unscripted
// resolves to "exists, nothing to find" so scans stay offline and fast.
type script struct {
	mx  map[string][]*net.MX
	txt map[string][]string
}

func (s *script) LookupMX(_ context.Context, host string) ([]*net.MX, error) {
	return s.mx[host], nil
}

func (s *script) LookupTXT(_ context.Context, host string) ([]string, error) {
	return s.txt[host], nil
}

func (s *script) LookupCNAME(_ context.Context, _ string) (string, error) {
	return "", nil
}

func (s *script) LookupIP(_ context.Context, _ string) ([]net.IP, error) {
	return nil, nil
}

func (s *script) LookupNS(_ context.Context, _ string) ([]*net.NS, error) {
	return nil, nil
}

func (s *script) LookupExistence(_ context.Context, _ string) (resolve.Existence, error) {
	return resolve.Exists, nil
}

// googleMX scripts a Workspace-certain domain.
func googleMX() *script {
	return &script{mx: map[string][]*net.MX{
		"example.com": {{Host: "smtp.google.com.", Pref: 10}},
	}}
}

// newTestUI builds a UI over the scripted resolver.
func newTestUI(res resolve.Resolver, webStore, censusStore string) *UI {
	return New(Config{
		Resolver:    res,
		Version:     "test",
		WebStore:    webStore,
		CensusStore: censusStore,
		Workers:     4,
		Timeout:     2 * time.Second,
	})
}

// mux mounts the UI's own routes exactly as serve does.
func mux(ui *UI) *http.ServeMux {
	m := http.NewServeMux()

	for _, rt := range ui.Routes() {
		m.HandleFunc(rt.Pattern, rt.Handler)
	}

	return m
}

func get(m *http.ServeMux, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)

	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, req)

	return rec
}

func postForm(m *http.ServeMux, body string, htmx bool) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(
		context.Background(), http.MethodPost, "/scan", strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if htmx {
		req.Header.Set("Hx-Request", "true")
	}

	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, req)

	return rec
}

func encodeForm(values url.Values) string {
	return values.Encode()
}

func TestParseDomainList(t *testing.T) {
	t.Parallel()

	domains, invalid, dupes := parseDomainList(
		"example.com\nhttps://shop.example.org:8443/\nexample.com\n# comment\n\nnot_a_domain\nwww.example.net\n",
	)
	if len(domains) != 3 {
		t.Fatalf("parsed %d domains, want 3: %v", len(domains), domains)
	}

	if len(invalid) != 1 || invalid[0] != "not_a_domain" {
		t.Fatalf("invalid = %v, want [not_a_domain]", invalid)
	}

	if dupes != 1 {
		t.Fatalf("duplicates = %d, want 1", dupes)
	}
}

func TestScanPageRendersForm(t *testing.T) {
	t.Parallel()

	rec := get(mux(newTestUI(googleMX(), "", "")), "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	body := rec.Body.String()

	for _, want := range []string{"Scan domains", "How to read a verdict", "results", "/assets/app.css"} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing %q", want)
		}
	}
}

func TestScanPostRendersVerdictsFullPage(t *testing.T) {
	t.Parallel()

	s := googleMX()
	s.mx["plain.example"] = []*net.MX{{Host: "mail.plain.example.", Pref: 10}}

	m := mux(newTestUI(s, "", ""))
	body := encodeForm(url.Values{
		"domains": {"example.com\nplain.example"},
		"workers": {"4"},
		"timeout": {"2"},
	})

	rec := postForm(m, body, false)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}

	html := rec.Body.String()
	if !strings.Contains(html, "<html") {
		t.Error("plain form post must render the whole page")
	}

	if !strings.Contains(html, "example.com") || !strings.Contains(html, "Workspace") {
		t.Error("verdict table missing domain or Workspace badge")
	}

	if !strings.Contains(html, "no Google usage found") {
		t.Error("non-Google domain must render the none-class note")
	}
}

func TestScanPostHTMXReturnsFragmentOnly(t *testing.T) {
	t.Parallel()

	m := mux(newTestUI(googleMX(), "", ""))
	body := encodeForm(url.Values{
		"domains": {"example.com"},
		"workers": {"4"},
		"timeout": {"2"},
	})

	rec := postForm(m, body, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	if strings.Contains(rec.Body.String(), "<html") {
		t.Error("HTMX request must receive a fragment, not a full page")
	}

	if !strings.Contains(rec.Body.String(), "example.com") {
		t.Error("fragment missing the result row")
	}
}

func TestScanRefusesConcurrentRun(t *testing.T) {
	t.Parallel()

	ui := newTestUI(googleMX(), "", "")
	ui.scanning.Store(true)

	rec := postForm(mux(ui), encodeForm(url.Values{"domains": {"example.com"}}), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (refusal swaps as a banner)", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "already running") {
		t.Error("refusal message missing")
	}
}

func TestScanEmptyAndInvalidInput(t *testing.T) {
	t.Parallel()

	m := mux(newTestUI(googleMX(), "", ""))

	rec := postForm(m, encodeForm(url.Values{"domains": {"!!"}}), true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "no usable domains found") {
		t.Error("all-invalid input must explain itself")
	}
}

func TestScanTruncatesWithWarning(t *testing.T) {
	t.Parallel()

	var list strings.Builder

	for i := range maxDomainsPerScan + 5 {
		_, _ = fmt.Fprintf(&list, "d%d.example\n", i)
	}

	m := mux(newTestUI(googleMX(), "", ""))
	rec := postForm(m, encodeForm(url.Values{
		"domains": {list.String()},
		"workers": {"32"},
		"timeout": {"2"},
	}), true)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "were not scanned") {
		t.Error("truncation must warn, never silently drop")
	}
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
	census, err := scanstore.Open(ctx, censusPath)
	if err != nil {
		t.Fatalf("open census store: %v", err)
	}

	recorder := scanstore.NewRecorder(census)
	runID := scanstore.NewRunID()

	if err := recorder.StartScan(ctx, runID, "tranco1m-z", "", 1, 0, 4); err != nil {
		t.Fatalf("start census run: %v", err)
	}

	if err := recorder.Observe(ctx, runID, classify.Result{Domain: "census.example"}); err != nil {
		t.Fatalf("observe census run: %v", err)
	}

	if err := recorder.CompleteScan(ctx, runID, time.Second, classify.Counts{Scanned: 1}); err != nil {
		t.Fatalf("complete census run: %v", err)
	}

	if err := census.Close(); err != nil {
		t.Fatalf("close census store: %v", err)
	}

	// Read the run's ledger ID back: the journal stores the bare ULID.
	censusID, err := listSingleRun(ctx, censusPath)
	if err != nil {
		t.Fatalf("read census ledger: %v", err)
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

	rec = get(m, "/census/"+censusID)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "census.example") {
		t.Fatalf("census replay missing the seeded domain (status %d)", rec.Code)
	}
}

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
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "not in this journal") {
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

func TestStylesheetIsEmbedded(t *testing.T) {
	t.Parallel()

	rec := get(mux(newTestUI(googleMX(), "", "")), "/assets/app.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}

	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/css") {
		t.Errorf("content type = %q, want text/css", ct)
	}

	if rec.Body.Len() < 10_000 {
		t.Errorf("compiled stylesheet suspiciously small: %d bytes", rec.Body.Len())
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

func TestFormValidationBounds(t *testing.T) {
	t.Parallel()

	ui := newTestUI(googleMX(), "", "")

	for _, bad := range []string{"0", "65", "abc", ""} {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/scan", strings.NewReader(
			encodeForm(url.Values{"domains": {"example.com"}, "workers": {bad}}),
		))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		if _, err := ui.scanFormFromRequest(req); bad != "" && err == nil {
			t.Errorf("workers %q accepted", bad)
		}
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/scan", strings.NewReader(
		encodeForm(url.Values{"domains": {"example.com"}, "timeout": {"61"}}),
	))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if _, err := ui.scanFormFromRequest(req); err == nil {
		t.Error("timeout 61 accepted, want rejection above 60")
	}
}
