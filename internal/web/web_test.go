package web

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/google-domain-detector/internal/resolve"
)

// web_test.go holds the harness and the scan-page behaviour tests. Journaling
// and ledger behaviour live in web_journal_test.go.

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

// newTestUI builds a UI over the scripted resolver, warmed the way `serve`
// warms it: the census handle is booted before the first page view, so ledger
// pages answer from data instead of the boot notice.
func newTestUI(res resolve.Resolver, webStore, censusStore string) *UI {
	ui := New(Config{
		Resolver:    res,
		Version:     "test",
		WebStore:    webStore,
		CensusStore: censusStore,
		Workers:     4,
		Timeout:     2 * time.Second,
	})
	ui.WarmCensus(context.Background())

	return ui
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
