package classify

import (
	"net"

	"github.com/larsartmann/google-domain-detector/internal/ranges"
)

// ClassifyIPs flags addresses that fall inside Google's published GCP ranges
// or inside Firebase Hosting's static ingress block. A nil set yields nothing
// (address matching disabled — what --no-ranges asks for): the static block is
// part of address matching, not an exception to it.
func ClassifyIPs(host string, ips []net.IP, gcp *ranges.Set) []Evidence {
	if gcp == nil {
		return nil
	}

	var out []Evidence

	for _, ip := range ips {
		if inFirebaseHosting(ip) {
			out = append(out, Evidence{
				Kind: EvidenceIPFirebase, Platform: PlatformGCP, Weight: WeightStrong,
				Host: host, Record: ip.String(),
			})

			continue
		}

		if gcp.Contains(ip) {
			out = append(out, Evidence{
				Kind: EvidenceIPGCPRange, Platform: PlatformGCP, Weight: WeightStrong,
				Host: host, Record: ip.String(),
			})
		}
	}

	return out
}
