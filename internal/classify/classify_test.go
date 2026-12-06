package classify

import (
	"net"
	"testing"
)

func mx(hosts ...string) []*net.MX {
	out := make([]*net.MX, 0, len(hosts))
	for _, h := range hosts {
		out = append(out, &net.MX{Host: h, Pref: 1})
	}

	return out
}

func ns(hosts ...string) []*net.NS {
	out := make([]*net.NS, 0, len(hosts))
	for _, h := range hosts {
		out = append(out, &net.NS{Host: h})
	}

	return out
}

func kinds(es []Evidence) []EvidenceKind {
	out := make([]EvidenceKind, 0, len(es))
	for _, e := range es {
		out = append(out, e.Kind)
	}

	return out
}

func TestClassifyMX(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		hosts []string
		want  int
	}{
		"modern single": {[]string{"smtp.google.com."}, 1},
		"classic family": {
			[]string{"aspmx.l.google.com.", "alt1.aspmx.l.google.com.", "alt2.aspmx.l.google.com."},
			3,
		},
		"googlemail legacy": {[]string{"aspmx2.googlemail.com.", "aspmx3.googlemail.com."}, 2},
		"mixed google + microsoft": {
			[]string{"aspmx.l.google.com.", "mail.protection.outlook.com."},
			2,
		},
		"outlook only (microsoft evidence)": {[]string{"mail.protection.outlook.com."}, 1},
		"mimecast only":                     {[]string{"eu1.mimecast.com."}, 0},
		"googleLooksAlike":                  {[]string{"aspmx.l.google.com.evil.example."}, 0},
		"not google subdomain":              {[]string{"google.com."}, 0},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := ClassifyMX("example.com", mx(tc.hosts...))
			if len(got) != tc.want {
				t.Fatalf("ClassifyMX(%v) = %v, want %d evidence items", tc.hosts, kinds(got), tc.want)
			}
		})
	}

	t.Run("googleLooksAlike produces nothing", func(t *testing.T) {
		t.Parallel()

		if got := ClassifyMX("example.com", mx("aspmx.l.google.com.evil.example.")); len(got) != 0 {
			t.Errorf("suffix attack must not match: %v", kinds(got))
		}
	})
}

func TestClassifyTXT(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		record string
		want   []EvidenceKind
	}{
		"plain include": {"v=spf1 include:_spf.google.com ~all", []EvidenceKind{EvidenceSPFGoogle}},
		"with microsoft includes": {
			"v=spf1 include:spf.protection.outlook.com include:_spf.google.com -all",
			[]EvidenceKind{EvidenceSPFGoogle, EvidenceSPFMicrosoft},
		},
		"uppercase version": {"V=SPF1 include:_spf.google.com ALL", []EvidenceKind{EvidenceSPFGoogle}},
		"wrong spf version": {"v=spf10 include:_spf.google.com ~all", nil},
		"include is-prefix": {"v=spf1 include:_spf.google.com.evil.example ~all", nil},
		"microsoft include": {"v=spf1 include:spf.protection.outlook.com ~all", []EvidenceKind{EvidenceSPFMicrosoft}},
		"verification":      {"google-site-verification=abc123", []EvidenceKind{EvidenceSiteVerification}},
		"dkim txt":          {"v=DKIM1; k=rsa; p=MIIB", nil},
		"google domainkey":  {"v=DKIM1; k=rsa; p=abc", nil},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := ClassifyTXT("example.com", []string{tc.record})
			if len(got) != len(tc.want) {
				t.Fatalf("ClassifyTXT(%q) = %v, want %v", tc.record, kinds(got), tc.want)
			}

			for i := range got {
				if got[i].Kind != tc.want[i] {
					t.Errorf("evidence[%d].Kind = %s, want %s", i, got[i].Kind, tc.want[i])
				}
			}
		})
	}

	t.Run("verification and spf in separate records", func(t *testing.T) {
		t.Parallel()

		got := ClassifyTXT("example.com", []string{
			"google-site-verification=abc",
			"v=spf1 include:_spf.google.com ~all",
		})
		if len(got) != 2 {
			t.Errorf("want 2 evidence items, got %v", kinds(got))
		}
	})
}

func TestWorkspaceVerdict(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		evidence []Evidence
		want     Verdict
	}{
		"mx certain": {
			[]Evidence{{Kind: EvidenceMXGoogle, Platform: PlatformWorkspace, Weight: WeightStrong}},
			Verdict{true, ConfidenceCertain},
		},
		"spf likely": {
			[]Evidence{{Kind: EvidenceSPFGoogle, Platform: PlatformWorkspace, Weight: WeightWeak}},
			Verdict{true, ConfidenceLikely},
		},
		"dkim likely": {
			[]Evidence{{Kind: EvidenceDKIMGoogle, Platform: PlatformWorkspace, Weight: WeightWeak}},
			Verdict{true, ConfidenceLikely},
		},
		"mx beats spf": {
			[]Evidence{
				{Kind: EvidenceSPFGoogle, Platform: PlatformWorkspace, Weight: WeightWeak},
				{Kind: EvidenceMXGoogle, Platform: PlatformWorkspace, Weight: WeightStrong},
			},
			Verdict{true, ConfidenceCertain},
		},
		"gcp is not workspace": {
			[]Evidence{{Kind: EvidenceCNAMERunApp, Platform: PlatformGCP, Weight: WeightStrong}},
			Verdict{false, ConfidenceNone},
		},
		"verification only": {
			[]Evidence{{Kind: EvidenceSiteVerification, Platform: PlatformGoogle, Weight: WeightWeak}},
			Verdict{false, ConfidenceNone},
		},
		"nothing": {nil, Verdict{false, ConfidenceNone}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := Result{Domain: "example.com", Evidences: tc.evidence}

			got := r.WorkspaceVerdict()
			if got != tc.want {
				t.Errorf("WorkspaceVerdict() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestGCPVerdict(t *testing.T) {
	t.Parallel()

	strong := []Evidence{{Kind: EvidenceIPGCPRange, Platform: PlatformGCP, Weight: WeightStrong}}

	r := Result{Domain: "example.com", Evidences: strong}
	if r.GCPVerdict() != (Verdict{true, ConfidenceCertain}) {
		t.Errorf("strong GCP evidence must be certain, got %+v", r.GCPVerdict())
	}

	none := Result{Domain: "example.com", Evidences: []Evidence{
		{Kind: EvidenceMXGoogle, Platform: PlatformWorkspace, Weight: WeightStrong},
	}}
	if none.GCPVerdict().Detected {
		t.Error("workspace evidence must not imply GCP")
	}
}

func TestCountTalliesVerdicts(t *testing.T) {
	t.Parallel()

	results := []Result{
		{Domain: "certain.example", Evidences: []Evidence{
			{Platform: PlatformWorkspace, Weight: WeightStrong},
		}},
		{Domain: "likely.example", Evidences: []Evidence{
			{Platform: PlatformWorkspace, Weight: WeightWeak},
		}},
		{Domain: "gcp.example", Evidences: []Evidence{
			{Platform: PlatformGCP, Weight: WeightStrong},
			{Platform: PlatformGoogle, Weight: WeightWeak},
		}},
		{Domain: "gone.example", Err: "domain not found", ErrKind: ErrorNXDomain},
	}

	got := Count(results)

	want := Counts{
		Scanned:          4,
		WorkspaceCertain: 1,
		WorkspaceLikely:  1,
		GCPCertain:       1,
		GenericGoogle:    1,
		Errors:           1,
		ErrorKinds:       ErrorKinds{NXDomain: 1},
	}

	if got != want {
		t.Errorf("Count = %+v, want %+v", got, want)
	}
}
