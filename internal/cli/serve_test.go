package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// basicSentinel is the guarded handler's success marker.
func basicSentinel(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("ok"))
}

func TestParseBasicAuth(t *testing.T) {
	t.Parallel()

	if guard, err := parseBasicAuth(""); err != nil || guard != nil {
		t.Errorf("empty spec = (%v, %v), want (nil, nil)", guard, err)
	}

	for _, bad := range []string{"lars", "lars:", ":s3cret", ":"} {
		guard, err := parseBasicAuth(bad)
		if err == nil || guard != nil {
			t.Errorf("spec %q accepted, want rejection", bad)
		}
	}

	guard, err := parseBasicAuth("lars:s3cret")
	if err != nil || guard == nil {
		t.Fatalf("valid spec rejected: %v", err)
	}
}

func TestBasicAuthWrap(t *testing.T) {
	t.Parallel()

	guard := &basicAuthGuard{user: "lars", pass: "s3cret"}
	handler := guard.wrap(basicSentinel)

	ctx := context.Background()

	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("no credentials = %d, want 401", rec.Code)
	}

	if rec.Header().Get("WWW-Authenticate") == "" {
		t.Error("401 must carry WWW-Authenticate")
	}

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	req.SetBasicAuth("lars", "wrong")

	rec = httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("wrong password = %d, want 401", rec.Code)
	}

	req = httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
	req.SetBasicAuth("lars", "s3cret")

	rec = httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Errorf("valid credentials = %d %q, want 200 ok", rec.Code, rec.Body.String())
	}
}
