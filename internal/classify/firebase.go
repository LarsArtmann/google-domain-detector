package classify

import (
	"net"
	"net/netip"
)

// firebaseHostingPrefixes are the address blocks Firebase serves its Hosting
// frontends from. They are static instead of feed-derived: cloud.json is
// Google Cloud Customer space and does not carry them (verified: the block is
// absent from the feed), and goog.json is deliberately unused — it would make
// every Google property look like GCP.
//
// Grounding: both Firebase-owned Hosting zones (web.app and firebaseapp.com)
// answer 199.36.158.100 for every host name, so this block is the Firebase
// Hosting ingress.
//
// Fastly (151.101.0.0/16) is deliberately absent. It is a shared CDN whose
// customers have nothing to do with Google, so a Fastly address is
// platform-ambiguous, never evidence (see docs/DOMAIN_LANGUAGE.md, "fronted
// hosting" and the exclusivity test).
var firebaseHostingPrefixes = []netip.Prefix{
	netip.MustParsePrefix("199.36.158.0/24"),
}

// inFirebaseHosting reports whether the address is inside the Firebase
// Hosting ingress block. The 16-byte v4-in-6 form net.ParseIP returns is
// unmapped first, exactly as ranges.Set.Contains does.
func inFirebaseHosting(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}

	if addr.Is4In6() {
		addr = addr.Unmap()
	}

	for _, prefix := range firebaseHostingPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}
