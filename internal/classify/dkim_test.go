package classify

import "testing"

func TestClassifyDKIM(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		records []string
		want    []EvidenceKind
	}{
		"dkim key":              {[]string{"v=DKIM1; k=rsa; p=MIIB"}, []EvidenceKind{EvidenceDKIMGoogle}},
		"key without version":   {[]string{"k=rsa; p=abc"}, []EvidenceKind{EvidenceDKIMGoogle}},
		"revoked key":           {[]string{"v=DKIM1; p="}, []EvidenceKind{EvidenceDKIMGoogle}},
		"spaced tags":           {[]string{"v = DKIM1 ; p = abc"}, []EvidenceKind{EvidenceDKIMGoogle}},
		"spf redirect":          {[]string{"v=spf1 redirect=_spf.google.com"}, nil},
		"verification txt":      {[]string{"google-site-verification=abc"}, nil},
		"empty":                 {nil, nil},
		"spf first, key second": {[]string{"v=spf1 -all", "v=DKIM1; p=x"}, []EvidenceKind{EvidenceDKIMGoogle}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := ClassifyDKIM("example.com", tc.records)
			if len(got) != len(tc.want) {
				t.Fatalf("ClassifyDKIM(%q) = %v, want %v", tc.records, kinds(got), tc.want)
			}
		})
	}
}
