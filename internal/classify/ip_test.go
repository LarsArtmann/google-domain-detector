package classify

import (
	"net"
	"testing"

	"github.com/larsartmann/google-domain-detector/internal/ranges"
)

func TestClassifyIPs(t *testing.T) {
	t.Parallel()

	set := mustParseRanges(t, `{"prefixes":[{"ipv4Prefix":"34.0.0.0/8"},{"ipv6Prefix":"2600:1900::/28"}]}`)
	tests := map[string]struct {
		ip   string
		want bool
	}{
		"gcp v4":        {"34.64.0.1", true},
		"gcp v6":        {"2600:1900:1:2::1", true},
		"cloudflare v4": {"104.16.0.1", false},
		"aws v4":        {"52.1.2.3", false},
		"google corp":   {"142.250.0.1", false}, // goog.json space, not cloud.json
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := ClassifyIPs("example.com", []net.IP{net.ParseIP(tc.ip)}, set)
			if tc.want && len(got) != 1 {
				t.Fatalf("ip %s should match, got %v", tc.ip, kinds(got))
			}

			if !tc.want && len(got) != 0 {
				t.Fatalf("ip %s should not match, got %v", tc.ip, kinds(got))
			}
		})
	}

	// Firebase Hosting's ingress block is static: cloud.json does not carry
	// it, and it must still match.
	firebase := ClassifyIPs("my-site.web.app", []net.IP{net.ParseIP("199.36.158.100")}, set)
	if len(firebase) != 1 || firebase[0].Kind != EvidenceIPFirebase {
		t.Fatalf("Firebase Hosting ingress = %v, want [%s]", kinds(firebase), EvidenceIPFirebase)
	}

	if firebase[0].Platform != PlatformGCP || firebase[0].Weight != WeightStrong {
		t.Errorf("firebase ingress evidence must be strong GCP, got %+v", firebase[0])
	}

	// Fastly fronts Firebase Hosting sites and every other Fastly customer:
	// a shared address proves nothing, so it must never become evidence.
	if got := ClassifyIPs(
		"www.example.com",
		[]net.IP{net.ParseIP("151.101.1.195"), net.ParseIP("151.101.65.195")},
		set,
	); len(got) != 0 {
		t.Errorf("shared Fastly ingress must not be evidence, got %v", kinds(got))
	}

	if got := ClassifyIPs("example.com", []net.IP{net.ParseIP("34.1.1.1")}, nil); len(got) != 0 {
		t.Errorf("nil set must disable matching, got %v", kinds(got))
	}
}

func mustParseRanges(t *testing.T, data string) *ranges.Set {
	t.Helper()

	set, err := ranges.Parse([]byte(data))
	if err != nil {
		t.Fatalf("parse range fixture: %v", err)
	}

	return set
}

func TestClassifyIPsUnpublishedNeighbourIsNotFirebase(t *testing.T) {
	t.Parallel()

	set := mustParseRanges(t, `{"prefixes":[{"ipv4Prefix":"34.0.0.0/8"}]}`)

	for _, ip := range []string{"199.36.158.101", "199.36.158.1", "199.36.159.100"} {
		if got := ClassifyIPs("acme.example", []net.IP{net.ParseIP(ip)}, set); got != nil {
			t.Errorf("ClassifyIPs(%s) = %v, want nil: only the published 199.36.158.100 is Firebase Hosting", ip, got)
		}
	}
}
