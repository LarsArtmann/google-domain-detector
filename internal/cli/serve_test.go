package cli

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestServeURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		addr net.Addr
		want string
	}{
		{&net.TCPAddr{IP: net.IPv4zero, Port: 8118}, "http://localhost:8118/"},
		{&net.TCPAddr{IP: net.IPv6unspecified, Port: 8118}, "http://localhost:8118/"},
		{&net.TCPAddr{IP: net.ParseIP("192.168.1.150"), Port: 8118}, "http://192.168.1.150:8118/"},
	}

	for _, tc := range tests {
		if got := serveURL(tc.addr); got != tc.want {
			t.Errorf("serveURL(%s) = %q, want %q", tc.addr, got, tc.want)
		}
	}
}

// A busy port must fail BEFORE the startup notice claims we are serving:
// "serving on X" followed by an error is the confusing output this guards.
func TestRunServeReportsBusyPort(t *testing.T) {
	t.Parallel()

	busy, listenErr := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if listenErr != nil {
		t.Fatalf("occupy a port: %v", listenErr)
	}

	defer func() { _ = busy.Close() }()

	var stderr bytes.Buffer

	err := runServe(
		context.Background(),
		ServeFlags{Addr: busy.Addr().String()},
		&stderr, nil, "test",
	)
	if err == nil {
		t.Fatal("runServe on a busy port succeeded, want an error")
	}

	if !strings.Contains(err.Error(), "listen on") || !strings.Contains(err.Error(), "--addr") {
		t.Errorf("error = %v, want the busy-port guidance", err)
	}

	if strings.Contains(stderr.String(), "serving the web UI") {
		t.Errorf("startup line printed despite the failed bind: %q", stderr.String())
	}
}
