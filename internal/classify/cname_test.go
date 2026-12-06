package classify

import "testing"

func TestClassifyCNAME(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		target string
		want   EvidenceKind
	}{
		"cloud run":        {"foo-bar-uc.a.run.app.", EvidenceCNAMERunApp},
		"app engine":       {"sharp-service.ew.r.appspot.com.", EvidenceCNAMEAppspot},
		"firebase web.app": {"my-site.web.app.", EvidenceCNAMEFirebase},
		"firebaseapp":      {"my-site.firebaseapp.com.", EvidenceCNAMEFirebase},
		"firebase rtdb":    {"my-project.firebaseio.com.", EvidenceCNAMEFirebaseDB},
		"firebase storage": {"my-bucket.firebasestorage.app.", EvidenceCNAMEFirebaseStorage},
		"firebase storage api": {
			"my-bucket.firebasestorage.googleapis.com.",
			EvidenceCNAMEFirebaseStorage,
		},
		"firebase app hosting": {"my-backend--svc.hosted.app.", EvidenceCNAMEFirebaseAppHosting},
		"functions":            {"region-project.cloudfunctions.net.", EvidenceCNAMEFunctions},
		"googlehosted":         {"ghs.googlehosted.com.", EvidenceCNAMEGoogleHosted},
		"googlehosted bare":    {"ghs.google.com.", EvidenceCNAMEGoogleHosted},
		"gcs website":          {"my-bucket.storage.googleapis.com.", EvidenceCNAMEGCS},
		"gcs c endpoint":       {"c.storage.googleapis.com.", EvidenceCNAMEGCS},
		"self":                 {"www.example.com.", ""},
		"foreign":              {"shops.myshopify.com.", ""},
		"suffix attack":        {"foo.web.app.evil.example.", ""},
		"hosted suffix attack": {"demo.hosted.app.evil.example.", ""},
		"cloudflare":           {"xxx.cf.dsrs.dev.", ""},
		// google.com is Google's apex, not the ghs frontend: matching it
		// would flag every CNAME into Google at all.
		"google apex": {"google.com.", ""},
		// A shared CDN front is platform-ambiguous, never evidence.
		"fastly front": {"www.firebase.com.", ""},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := ClassifyCNAME("www.example.com", tc.target)
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("ClassifyCNAME(%q) = %v, want none", tc.target, kinds(got))
				}

				return
			}

			if len(got) != 1 || got[0].Kind != tc.want {
				t.Fatalf("ClassifyCNAME(%q) = %v, want [%s]", tc.target, kinds(got), tc.want)
			}

			if tc.want == EvidenceCNAMEGoogleHosted {
				return // pinned by TestClassifyCNAMEGoogleHostedIsAHintNotGCP
			}

			if got[0].Platform != PlatformGCP || got[0].Weight != WeightStrong {
				t.Errorf("evidence must be strong GCP, got %+v", got[0])
			}
		})
	}
}

func TestClassifyNS(t *testing.T) {
	t.Parallel()

	if got := ClassifyNS(
		"example.com",
		ns("ns-cloud-a1.googledomains.com.", "ns-cloud-a2.googledomains.com."),
	); len(
		got,
	) != 2 {
		t.Errorf("want 2 Cloud DNS evidence items, got %v", kinds(got))
	}

	if got := ClassifyNS("example.com", ns("ns1.example.com.")); len(got) != 0 {
		t.Errorf("self-hosted NS must not match: %v", kinds(got))
	}

	if got := ClassifyNS("example.com", ns("aws1.cloudns.net.")); len(got) != 0 {
		t.Errorf("foreign NS must not match: %v", kinds(got))
	}
}

func TestClassifyCNAMEGoogleHostedIsAHintNotGCP(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"ghs.google.com.", "ghs.googlehosted.com."} {
		got := ClassifyCNAME("www.example.com", target)
		if len(got) != 1 {
			t.Fatalf("ClassifyCNAME(%q) = %v, want one evidence item", target, got)
		}

		if got[0].Platform != PlatformGoogle || got[0].Weight != WeightWeak {
			t.Errorf("ClassifyCNAME(%q) platform/weight = %s/%s, want %s/%s: "+
				"the ghs frontend proves Google-operated hosting only",
				target, got[0].Platform, got[0].Weight, PlatformGoogle, WeightWeak)
		}

		result := Result{Evidences: got}
		if result.GCPVerdict().Detected {
			t.Errorf("ClassifyCNAME(%q) must not yield a GCP verdict", target)
		}

		if !result.GenericGoogle() {
			t.Errorf("ClassifyCNAME(%q) must surface as generic Google evidence", target)
		}
	}
}
