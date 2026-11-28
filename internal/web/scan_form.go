package web

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/larsartmann/google-domain-detector/internal/domain"
)

// scan_form.go validates the submitted scan controls and parses the pasted
// domain list. Input parsing never fails the scan for bad rows: they are
// rejected and counted.

// scanFormFromRequest validates the submitted controls.
func (ui *UI) scanFormFromRequest(r *http.Request) (scanForm, error) {
	form := scanForm{
		Domains: strings.TrimSpace(r.PostForm.Get("domains")),
		Ranges:  r.PostForm.Get("ranges") == "on",
		DKIM:    r.PostForm.Get("dkim") == "on",
	}

	workers, err := strconv.Atoi(defaultString(r.PostForm.Get("workers"), strconv.Itoa(ui.cfg.Workers)))
	if err != nil || workers < 1 || workers > 64 {
		return form, errWorkerBounds
	}

	timeout, err := strconv.Atoi(defaultString(
		r.PostForm.Get("timeout"),
		strconv.Itoa(int(ui.cfg.Timeout.Seconds())),
	))
	if err != nil || timeout < 1 || timeout > 60 {
		return form, errTimeoutBounds
	}

	form.Workers = workers
	form.TimeoutSeconds = timeout

	if form.Domains == "" {
		return form, errNoDomains
	}

	return form, nil
}

// defaultForm is the first-render form state.
func (ui *UI) defaultForm() scanForm {
	timeout := int(ui.cfg.Timeout.Seconds())
	if timeout <= 0 {
		timeout = 5
	}

	workers := ui.cfg.Workers
	if workers <= 0 {
		workers = 8
	}

	return scanForm{
		Workers:        workers,
		TimeoutSeconds: timeout,
		Ranges:         ui.cfg.RangesEnabled,
		DKIM:           ui.cfg.DKIMEnabled,
	}
}

// parseDomainList turns pasted text into normalized domains, reporting the
// rejected lines and how many duplicates were collapsed.
func parseDomainList(text string) ([]domain.Domain, []string, int) {
	seen := make(map[string]struct{})

	var (
		domains    []domain.Domain
		invalid    []string
		duplicates int
	)

	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		dom, err := domain.Parse(line)
		if err != nil {
			invalid = append(invalid, line)

			continue
		}

		key := dom.String()
		if _, ok := seen[key]; ok {
			duplicates++

			continue
		}

		seen[key] = struct{}{}

		domains = append(domains, dom)
	}

	return domains, invalid, duplicates
}

// defaultString returns fallback when value is empty.
func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}
