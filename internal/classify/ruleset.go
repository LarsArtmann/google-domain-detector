package classify

// Ruleset names the frozen detection-rule set that produced a piece of
// evidence. Detection rules live in this package; a census wave freezes the
// ruleset it runs under, and cross-run deltas are only meaningful between
// observations stamped with the same ruleset. Any change to classification
// behavior (new/changed evidence kinds, weights, verdict logic) MUST bump
// CurrentRuleset in the same commit — a silent mid-census change would
// poison every downstream delta (census plan guards 1+2).
type Ruleset string

// RulesetV1 is the initial frozen ruleset: MX/SPF/DKIM/CNAME/NS/IP-range
// detection exactly as shipped for the 2026-11-09 Tranco .de/.ch/.uk run.
const RulesetV1 Ruleset = "v1-2026-11-10"

// RulesetV2 is V1 plus capability the detector learned while V1 runs were
// already in the journal: the Microsoft 365 fingerprints (mx_microsoft,
// spf_microsoft) and the Firebase surfaces (cname_firebase_db,
// cname_firebase_storage, cname_firebase_app_hosting, ghs.google.com, and the
// static Firebase Hosting ingress block matched as ip_firebase_range).
//
// A V1-era observation therefore cannot mean "no Firebase": the detector had
// no such rule. Cross-ruleset deltas warn for exactly that reason.
const RulesetV2 Ruleset = "v2-2026-12-05"

// CurrentRuleset is stamped into every observation the scanner records.
const CurrentRuleset = RulesetV2
