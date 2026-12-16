# Firebase detection: gaps closed, evidence boundaries named

**Date:** 2026-12-05 19:58 CET · **Session scope:** one session, uncommitted
**HEAD:** `7a1e073` (auto-commit daemon) · **Branch:** `master`, not pushed
**CI at session start:** green (`gh run list`: Soak 47472812138 success,
CI 47267415271 success) — but those runs predate this session's work, which is
still uncommitted.

## TL;DR

The user asked whether the project detects Firebase well. It did not: only
`CNAME → *.web.app / *.firebaseapp.com` was covered. Measured against live DNS,
a real Firebase Hosting site (`fir-demo-app.web.app`) was **invisible**, and
`ghs.google.com` CNAMEs (Google's shared hosting frontend, used by Firebase and
App Engine custom domains) matched nothing.

This session closed those gaps (3 new CNAME kinds, `ghs.google.com`, a static
Firebase ingress IP block, ruleset bump to `v2-2026-12-05`) and turned the
unfixable part — Fastly-fronted origins — into named domain language
(_exclusive fingerprint_, _fronted hosting_, _platform-ambiguous_,
_unobservable_) instead of an undocumented blind spot.

Gate status: `go test ./...` green, `buildflow` green except one **pre-existing**
red (`docs-gates` cadence: 16 unarchived `docs/status` reports, oldest 25 days).

---

## a) FULLY DONE

### 1. Diagnosis with live DNS (not assumptions)

Measured every Firebase surface before writing a line of code:

| Probe                                                                                     | Observed                                               | Conclusion at the time     |
| ----------------------------------------------------------------------------------------- | ------------------------------------------------------ | -------------------------- |
| `fir-demo-app.web.app`                                                                    | `A 199.36.158.100`, no CNAME                           | not detectable by the tool |
| `fir-demo-app.firebaseapp.com`                                                            | `A 199.36.158.100`                                     | same                       |
| `www.firebase.com`                                                                        | `A 151.101.1.195`, `151.101.65.195` (Fastly), no CNAME | shared CDN, not evidence   |
| `firebase.com` (apex)                                                                     | `A 199.36.158.100`                                     | Firebase's own ingress     |
| `www.polymer-project.org`                                                                 | `CNAME ghs.google.com`                                 | rule missing               |
| `lit.dev` / `www.lit.dev`                                                                 | `CNAME ghs.googlehosted.com`                           | already covered            |
| zones `web.app`, `firebaseapp.com`, `firebaseio.com`, `firebasestorage.app`, `hosted.app` | NS under `googledomains.com`                           | Google-owned surfaces      |
| `199.36.158.100`, `151.101.1.195`, `216.239.32.21` vs cached `cloud.json`                 | all absent                                             | cloud.json cannot see them |

Real tool runs before/after (same binary inputs):

- before: `fir-demo-app.web.app → - / -`, `www.polymer-project.org → GCP -`
- after: `fir-demo-app.web.app → GCP certain (ip_firebase_range)`,
  `polymer-project.org → GCP certain (googlehosted:www→ghs.google.com)`,
  `firebase.com → GCP certain (ip_firebase_range)`,
  `www.firebase.com` still nothing (documented blind spot)

### 2. Detection code

- `internal/classify/classify.go`: three new evidence kinds
  (`cname_firebase_db` for `*.firebaseio.com`, `cname_firebase_storage` for
  `*.firebasestorage.app` + `*.firebasestorage.googleapis.com`,
  `cname_firebase_app_hosting` for `*.hosted.app`), one IP kind
  (`ip_firebase_range`), and `ghs.google.com` added to the existing
  `cname_googlehosted` rule. Exclusivity doctrine written into the
  `ClassifyCNAME` doc comment.
- `internal/classify/firebase.go` (new): static `199.36.158.0/24` block,
  v4-in-6 unmapping mirroring `ranges.Set.Contains`, and the comment recording
  why Fastly is deliberately absent.
- `internal/classify/ip.go` (new): `ClassifyIPs` moved out of `classify.go`
  (Firebase block checked first, then cloud.json; `nil` set still disables all
  address evidence so `--no-ranges` keeps its promise).
- `internal/classify/ruleset.go`: `RulesetV2 = "v2-2026-12-05"`,
  `CurrentRuleset = RulesetV2`, with a doc comment stating that a V1-era
  observation cannot mean "no Firebase".

### 3. Tests

- `cname_test.go` (new): full CNAME table incl. Firebase RTDB/Storage/App
  Hosting, `ghs.google.com`, `google.com` apex negative (would otherwise flag
  every CNAME into Google), `hosted.app` suffix-attack negative, Fastly
  negative.
- `ip_test.go` (new): Firebase block match with kind+platform+weight assertion;
  Fastly `151.101.x` must yield **zero** evidence; `nil` set disables.
- `scan_domain_test.go`: `TestScanDomainFirebaseHostingIP` — end-to-end path
  from `ScanDomain` to a GCP verdict via the static block.
- `ruleset_test.go`: pin moved to `v2-2026-12-05` (the deliberate review gate).
- `go test ./...` green (classify, cli, domain, input, ranges, render, resolve,
  scan, scanstore, web).

### 4. Documentation (the DDD half the user asked for)

- `docs/DOMAIN_LANGUAGE.md`: new section **Evidence boundaries — what DNS can
  and cannot prove** with four named terms (_exclusive fingerprint_, _fronted
  hosting_, _platform-ambiguous_, _unobservable (blind spot)_); two new split
  brains (`"On Fastly" ≠ "Firebase Hosting"`, `Google-hosted (ghs) ≠ Firebase`);
  two anti-language rows (banned: "maybe Firebase" on a Fastly front, "Fastly =
  Firebase"); Evidence/Observation kind list, Verdict and Ruleset rows updated.
- `README.md`: detection table extended; new subsection **What it cannot see
  (deliberately)** explaining the exclusivity test and stating that none-class
  is not "proven not on Firebase"; `--no-ranges` caveat documented.
- `FEATURES.md`: GCP bullet extended, blind spot recorded as an explicit,
  deliberate limitation.
- `AGENTS.md`: invariant rewritten to name the sole static exception
  (`199.36.158.0/24`) plus a new exclusivity bullet; two unrelated bullets
  condensed to keep the 219-line cap (now exactly 219).
- `CHANGELOG.md`: `### Added` (3 items) and a new `### Changed` section; section
  order fixed after an initial mis-insertion.
- `internal/web/views.templ` + regenerated `views_templ.go`: human labels for
  all four new kinds (regenerated with the go.mod-pinned templ `v0.3.1118` via
  `go run`, because the PATH CLI is `v0.3.1123` and the guard script refuses a
  skewed generator).

### 5. Gates

- `nix build .#google-domain-detector` green (build + checkPhase tests +
  install).
- `buildflow` full run #2 (`BUILDFLOW_NO_RESULT_CACHE=1`): every step green
  except `docs-gates` cadence, which is pre-existing (verified in the BuildFlow
  state DB: 3–4 findings on 2026-11-30, 1–2 today, unrelated to this change).
- `file-size-check` findings (classify.go 352, classify_test.go 379 vs max 350)
  removed by the file splits above; step now reports `findings: []`.
- New files staged (`git add`) because the flake source is git-tracked-only —
  that was the root cause of the first `nix-build` failure.

---

## b) PARTIALLY DONE

1. **`*.hosted.app` verification.** The rule shipped before I had external
   confirmation; a web search afterwards confirmed Firebase App Hosting default
   domains are `BACKEND--PROJECT.REGION.hosted.app`. Order should have been
   verify → write.
2. **`firebasestorage.app` / `firebaseio.com` CNAME rules** are theoretically
   right but I never observed a real CNAME pointing at them (`dig` shows no
   wildcard: random names under those zones do not resolve). Latent value, no
   measured true positive yet.
3. **Static IP block breadth.** `199.36.158.0/24` is matched, but only
   `199.36.158.100` was observed. Ownership of the full /24 is unverified (no
   `whois` on this host, `cloud.json` does not carry it, goog.json not consulted
   by doctrine).
4. **`--no-ranges` blindness.** A `*.web.app` host is still invisible with
   `--no-ranges`, because the static block is gated by the same nil-set as
   cloud.json. Documented, but the semantics are arguable (the block needs no
   feed).
5. **Web UI verification.** Labels compile and are wired; I never rendered the
   page to eyeball them.
6. **Census operational docs.** `docs/census.md` and `reports/census/REPORT.md`
   still say V1. Any future wave will be stamped `v2-2026-12-05`, so `--since`
   deltas against V1 waves will (correctly) warn — but that consequence is only
   recorded in the CHANGELOG, not in the runbook the operator reads.
7. **Ruleset history coherence.** The 2026-11-14 decision record
   (`docs/review/...ruleset-v2-m365...`) proposed `v2-2026-11-14`; I folded the
   M365 kinds into `v2-2026-12-05` instead. Defensible, but it leaves that
   decision record describing a stamp that never existed — no annotation added.

---

## c) NOT STARTED

1. **Commit + push to both remotes** (`origin` Forgejo, `github` mirror). The
   user never asked; the tree carries 16 of my files (12 modified, 4 new)
   uncommitted.
2. ~~**The DKIM false positive I found and did not fix.**~~ FIXED in the
   working tree 2026-12-05 (same day, docs-health pass:
   `classify.isDKIMKeyRecord` + `TestClassifyDKIM`; part of ruleset
   `v2-2026-12-05`). Original finding: in the diagnosis run,
   `firebaseapp.com` scored **Workspace likely** from a TXT at
   `google._domainkey.firebaseapp.com` whose content is
   `v=spf1 redirect=_spf.google.com` — `ClassifyDKIM` accepted _any_ TXT at
   that selector. A domain that merely publishes an SPF redirect there was
   misclassified.
3. **Prevalence measurement.** `reports/census/census.db` (if present) could be
   queried for CNAME targets / IPs to quantify how many real census domains
   would newly hit `cname_firebase_db` / `ip_firebase_range`. Not done; the
   recall claim rests on 8 hand-picked probes.
4. **`ghs.google.com` attribution review.** It maps to strong GCP evidence, but
   that frontend also serves Blogger and Google Sites. Consequence measured:
   `polymer-project.org` flipped from _nothing_ to **GCP certain**. Whether that
   is correct is a doctrine question, not a code question.
5. ~~**docs-cadence archive ritual** (16 unarchived status reports, oldest 25
   days) — pre-existing, explicitly deferred.~~ done in the same-day
   docs-health pass (2026-12-05): see TODO_LIST "Documentation & process"
   and the archive manifest in docs/status/archived/README.md.
6. Web/CLI-level regression test (only `classify` + `scan` are covered), and a
   guard test that every `EvidenceKind` has a UI label.
7. IPv6: no Firebase IPv6 ingress block considered at all.

---

## d) TOTALLY FUCKED UP (honest list — all recovered, one risk still open)

Nothing destructive happened: no `rm`, no `git reset --hard`, no rewrite, no
push, no history change. What went wrong:

1. **I ran the quality gate before staging the new file.** `internal/classify/firebase.go`
   was untracked, the flake source is git-tracked-only, so `nix-build` failed
   with `undefined: inFirebaseHosting` — and that cost a full 8-minute
   `buildflow` cycle plus a manual `nix build` to diagnose
   (`nix-hash-fix` then reported a confusing "hash mismatch not fixable" as a
   cascade). Staging first would have avoided both.
2. **I shipped a rule before verifying the claim** (`*.hosted.app`). The
   verification I should have run first came back correct, but that is luck, not
   method.
3. **My first user-facing answer overstated one thing.** I said apex Firebase
   sites are undetectable because they sit on Fastly. Then `firebase.com` apex
   turned out to serve `199.36.158.100` (Firebase's own ingress). The written
   docs are correct ("whose apex A/AAAA point at Fastly"), but the spoken claim
   was too broad.
4. **Two self-inflicted doc defects**, both caught in review: `ip_firebase_range`
   listed twice in the DOMAIN_LANGUAGE kind list, and the `### Changed`
   CHANGELOG section inserted in the middle of `### Added` (which silently
   re-parented 40 lines of other people's additions).
5. **Reactive file splitting.** The 350-line-per-file gate caught `classify.go`
   (352) and `classify_test.go` (379) after the fact. Planning the file layout
   up front would have avoided the second gate cycle.
6. **Session-start habit skipped.** AGENTS.md says check `gh run list` before
   acting; I checked it only while writing this report.
7. **OPEN RISK, not recovered:** the `/24` breadth of the Firebase block rests
   on one observed address. If Google uses other addresses in
   `199.36.158.0/24` for non-Firebase services, those hosts would be labelled
   Firebase Hosting. No evidence either way yet.

---

## e) WHAT SHOULD WE IMPROVE

**Method**

- Verify external product claims (domain suffixes, ownership) _before_ encoding
  them; one web lookup is cheaper than a wrong rule plus a docs rewrite.
- Stage every new file before invoking any nix/BuildFlow gate — the flake cannot
  see untracked files, and the failure presents as a compile error, not a
  packaging error.
- Derive the file layout from the 350-line cap while writing, not after.
- Prefer one authoritative list of evidence kinds (today: const block, DOMAIN_LANGUAGE
  row, README table, FEATURES bullet, UI label map — four of five are hand-kept
  duplicates; only the UI map has a fallback).

**Product/doctrine**

- Separate "Google-operated hosting" from "GCP customer" in the platform model.
  `ghs.google.com` currently proves the former and claims the latter.
- Make `--no-ranges` mean "no feed", not "no address evidence", or rename it.
- Decide the static-block granularity policy (/32 observed vs /24 assumed) once,
  as a rule, instead of per surface.

**Ops**

- Say in `docs/census.md` what a V2 stamp means for cross-wave deltas before the
  next wave runs.
- Give the evidence kinds a single source of truth so the UI cannot drift.

---

## f) UP TO 50 THINGS TO DO NEXT

Priority ordered, cheap-to-expensive within each block.

**Ship this session's work**

1. ~~Commit the 16 files (single logical commit; message names the missing Firebase surfaces and the ruleset bump).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Commit the Firebase/ruleset-V2 work and push HEAD
2. ~~Push to `origin` and `github` (both remotes, per repo law).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Commit the Firebase/ruleset-V2 work and push HEAD
3. ~~Confirm CI green on the pushed commit (`gh run list`), not just locally.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) push HEAD; watch CI green on the exact pushed commit
4. ~~Annotate the 2026-11-14 ruleset decision record: V2 shipped as `v2-2026-12-05`, not `v2-2026-11-14`, and why (M365 + Firebase together).~~ done 2026-12-05 (resolution note + struck plan items in docs/review/2026-11-14_02-18-ruleset-v2-m365-provenance-decision.md)
5. ~~Add the V2 consequence to `docs/census.md` (cross-wave `--since` will warn).~~ done 2026-12-05 (docs/census.md "Waves": ruleset V2 bullets + zone-ch launch prep)

**Correctness of what was just added**
6. ~~Fix the DKIM false positive: require the TXT at `google._domainkey` to look like a DKIM key (`v=DKIM1`, `p=`), not any TXT.~~ done 2026-12-05 in the working tree (`classify.isDKIMKeyRecord`; firebaseapp.com no longer scores Workspace likely)
7. ~~Add a regression test for that fix (`v=spf1 redirect=...` must not score Workspace).~~ done 2026-12-05 (`internal/classify/dkim_test.go` `TestClassifyDKIM`, "spf redirect" case)
8. ~~Decide `/24` vs `/32` for the Firebase ingress block; if `/24`, find a published source; if none, pin the observed addresses and document the pin.~~ decided 2026-12-06 ("do what is real"): pinned to the one address Google publishes, `199.36.158.100/32` (firebase.google.com/docs/hosting/custom-domain); the /24 is unpublished, absent from goog.json and Fastly-announced
9. ~~Add IPv6 handling/a comment for the Firebase block.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) IPv6 Firebase ingress block
10. ~~Verify `cname_firebase_db` against a real project that CNAMEs to `*.firebaseio.com` (or record explicitly that no live example exists).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Verify cname_firebase_db against a real project
11. ~~Same for `firebasestorage.app` and `hosted.app`.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Verify cname_firebase_db against a real project (same row)
12. ~~Review whether `ghs.google.com` should be strong-GCP, generic-Google, or weak; write the chosen rule into DOMAIN_LANGUAGE.~~ decided 2026-12-06 by the owner: report what is actually known — a Google hint (`PlatformGoogle`, weak), never a GCP verdict; `TestClassifyCNAMEGoogleHostedIsAHintNotGCP` pins it
13. ~~Check `ghs.googlehosted.com` and `ghs.google.com` against Blogger/Sites custom domains to size the attribution error.~~ moot — the owner decision made ghs a hint, so there is no GCP attribution error left to size
14. ~~Golden test that every `EvidenceKind` has a UI label (kill the silent `string(kind)` fallback drift).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Guard test: every EvidenceKind has a UI label
15. ~~Consider generating the kind list everywhere (README/FEATURES/DOMAIN_LANGUAGE) from the const block.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Single source of truth for evidence kinds
16. ~~Add a web-level test that a fake scan carrying `ip_firebase_range` renders the label.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Guard test: every EvidenceKind has a UI label (same row)
17. ~~Add an e2e/journal test that a firebase-only domain round-trips through replay unchanged.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Guard test: every EvidenceKind has a UI label (same row)
18. ~~Confirm `--format json`/`jsonl` emit the new kinds (spot check committed).~~ done 2026-12-05 (live `scan --format json` emits `ip_firebase_range` and `cname_googlehosted` for `ghs.google.com`)
19. ~~Re-check that `firebasestorage.googleapis.com` cannot shadow `storage.googleapis.com` (currently only asserted in a table test).~~ NOT-DO — both targets yield GCP certain, a shadow cannot change a verdict; the table test pins the split

**Measure instead of believe**
20. ~~Query the census journal for domains whose observations carry `googlehosted`/`web.app`/`199.36.158.*` to size the new rules' real reach.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Query the census journal
21. ~~Sample N real Firebase-hosted custom domains and measure detection rate before/after (the "well?" question, quantified).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Sample N real Firebase-hosted custom domains
22. ~~Quantify how many census rows the `ghs.google.com` rule would flip to GCP; decide whether that is a win or noise.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Query the census journal (ghs.google.com flips)
23. ~~Measure the `--no-ranges` blind-spot size on a small sample.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Measure the --no-ranges blind-spot size
24. ~~Check `firebase.com`'s own verdict change against the census (it was already GCP via Cloud DNS; now double-evidenced).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Query the census journal (firebase.com double-evidence)

**Architecture / hygiene**
25. ~~Single source of truth for evidence kinds + human labels.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Single source of truth for evidence kinds
26. ~~Reconsider putting `inFirebaseHosting` in `ranges` (it is address matching, not surface classification).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Review the firebase.go / ip.go split
27. ~~Decide whether the static block belongs in a versioned data file rather than a Go literal.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Review the firebase.go / ip.go split (same row)
28. ~~Add a `--no-ranges`/`--no-firebase-block` flag split, or document the current coupling as deliberate in the flag help text.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) --no-ranges semantics
29. ~~Reserve or encode evidence-kind stability (they are journal payload values — renaming is a schema event).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Reserve evidence-kind stability explicitly
30. ~~Document that new evidence kinds need a ruleset bump in a contributor doc (CONTRIBUTING.md), not only in a code comment.~~ done 2026-12-05 (docs/census.md "Waves" carries the ruleset-bump rule; DOMAIN_LANGUAGE "Schema version" says a kind rename is a schema event)
31. ~~Review `firebase.go`/`ip.go` split against go-structure-linter's preferences.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Review the firebase.go / ip.go split
32. ~~Consider a `classify/README.md` mapping kind → surface → verdict weight.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Single source of truth for evidence kinds (same row)

**Ops debt**
33. ~~Run the docs-cadence archive ritual (16 reports → `docs/status/archived/` with `> **Live remainder:**` banners).~~ done 2026-12-05 (16 reports annotated, gated, bannered and moved; manifest in docs/status/archived/README.md)
34. ~~Strike or route every open item in those reports first (check-rows before `git mv`).~~ done 2026-12-05 (annotate gate clean, rows --strict/--bare clean per file, 0 open items per file before the move)
35. ~~Re-run `docs-gates` until green; then the whole gate is green.~~ done 2026-12-05 (docs-gates battery 10/10: freshness, audit-all, annotate, routing, cadence, stub, citations, stamps, vocabulary, agents)
36. ~~Update `reports/census/REPORT.md` with a V2 note (ruleset inventory).~~ done 2026-12-05 (ruleset inventory paragraph + corrected status line)
37. ~~Add the new evidence kinds to the census runbook's interpretation section.~~ done 2026-12-05 (docs/census.md "Waves" names every V2 kind; DOMAIN_LANGUAGE Evidence row lists them)
38. ~~Decide the census delta policy: re-baseline after V2, or accept one round of cross-ruleset warnings.~~ → routed to ROADMAP Open questions Census delta policy after ruleset V2
39. ~~Write down the "V1 cannot mean absence" rule where census analysts will read it (REPORT.md + census.md).~~ done 2026-12-05 (REPORT.md + docs/census.md "Waves")
40. ~~Prune `.buildflow-baseline.json` if its single accepted finding ever goes stale for real (it was a single-step artifact, not staleness).~~ → routed to TODO_LIST Web UI (`serve`) follow-ups Consider retiring .buildflow-baseline.json

**Product surface**
41. ~~Add a `--explain`/`describe` output that names the exclusivity test per evidence kind (why this record counts).~~ → routed to ROADMAP Parked ideas --explain output naming the exclusivity test
42. ~~Surface "unobservable" in the report/JSON as an explicit annotation for none-class domains behind known CDNs (optional, careful: not a verdict).~~ → routed to ROADMAP Parked ideas --explain output naming the exclusivity test (same bullet)
43. ~~Add a README FAQ: "My site is on Firebase Hosting but shows nothing".~~ done 2026-12-05 (README "What it cannot see": FAQ paragraph)
44. ~~Consider documenting the Firebase surfaces in `docs/` with a small diagram.~~ → routed to ROADMAP Parked ideas Firebase surface diagram
45. ~~Add the Firebase blind spot to any sales/marketing wording so recall claims are honest.~~ done 2026-12-05 (README is the sales page; its "What it cannot see (deliberately)" section carries the blind spot)

**Longer term**
46. ~~Evaluate a second-pass probe (HTTP HEAD to detect CDN headers) — explicitly out of scope for a DNS-only tool, but worth a recorded decision.~~ → routed to ROADMAP Parked ideas HTTP second pass for fronted hosts
47. ~~Evaluate Firebase App Hosting region patterns for future tightening.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Verify cname_firebase_db against a real project (same row)
48. ~~Track Google font/API surfaces (`gstatic`) as a separate generic-Google signal candidate.~~ → routed to ROADMAP Parked ideas gstatic / Google API surfaces
49. ~~Add fuzz tests for `isSubdomainOf`/`normalizeHost` (cheap, high trust).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Fuzz isSubdomainOf / normalizeHost
50. ~~Re-audit whether `web.app`/`firebaseapp.com` should also produce a "hosting-only, no GCP account" distinction, mirroring item 12.~~ → routed to ROADMAP Open questions web.app hosting-only distinction

---

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. **Ruleset stamp:** I folded the Microsoft 365 kinds (shipped under V1 without
   a bump) and the Firebase rules into one `v2-2026-12-05`, so every future
   census delta against V1 waves will emit the cross-ruleset warning. Do you
   want that single combined V2, or should the next wave be run under V1 for
   delta continuity and V2 only after a re-baseline?
2. **Static block granularity:** `199.36.158.0/24` is matched on the evidence of
   one observed address (`199.36.158.100` on Firebase's own zones). Do you
   accept the /24 (broader recall, unproven ownership) or do you want it pinned
   to the observed address(es) until Google publishes the block?
3. **ghs attribution:** `ghs.google.com` now yields **GCP certain**, which
   flips real domains (e.g. `polymer-project.org`) and also covers Blogger and
   Google Sites custom domains. Is Google-operated hosting "GCP" for your
   purposes, or should it be generic-Google / weak until proven to be
   App Engine or Firebase?

---

## Appendix: files touched (uncommitted)

Modified by this session (12): `AGENTS.md`, `CHANGELOG.md`, `FEATURES.md`,
`README.md`, `docs/DOMAIN_LANGUAGE.md`, `internal/classify/classify.go`,
`internal/classify/classify_test.go`, `internal/classify/ruleset.go`,
`internal/classify/ruleset_test.go`, `internal/scan/scan_domain_test.go`,
`internal/web/views.templ`, `internal/web/views_templ.go`.
Added (4, staged): `internal/classify/firebase.go`, `internal/classify/ip.go`,
`internal/classify/cname_test.go`, `internal/classify/ip_test.go`.
Not mine, left untouched: `TODO_LIST.md` (already modified at session start),
`flake.lock` (modified by another process mid-session; content is a
flake-parts bump).

Gate evidence: `go test ./...` green; `nix build .#google-domain-detector`
green; `buildflow` (82 steps, `BUILDFLOW_NO_RESULT_CACHE=1`) green except
`docs-gates` cadence (pre-existing).
