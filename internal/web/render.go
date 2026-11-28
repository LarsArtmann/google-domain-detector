package web

import "net/http"

// render.go renders pages. It is the only place that writes the response, so
// the content-type/Vary/status contract lives in one function.

// render writes a page, or just the results panel for an HTMX request
// (fragments swap into #results; a plain form post gets the whole page).
func (ui *UI) render(w http.ResponseWriter, r *http.Request, status int, view page) {
	component := pageView(view) //nolint:contextcheck // templ components are ctx-free until Render

	if isHTMX(r) {
		component = resultsPanel(view) //nolint:contextcheck // same: ctx arrives at Render, not at construction
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Vary", "Hx-Request")
	w.WriteHeader(status)

	if err := component.Render(r.Context(), w); err != nil {
		ui.log.Error("render page", "path", r.URL.Path, "error", err)
	}
}

// isHTMX reports whether the request came from the htmx runtime.
func isHTMX(r *http.Request) bool {
	return r.Header.Get("Hx-Request") == "true"
}
