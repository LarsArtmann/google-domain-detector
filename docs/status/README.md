# Status Reports Index

Point-in-time session reports, newest first. Each is a snapshot of its
moment — verify claims against current code before citing. Reports with
every item resolved move to [archived/](archived/) (its README carries
the bulk-archive manifests); the files below are still-open snapshots.

| Report                                                                                          | Scope                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| [2026-12-07_06-05](2026-12-07_06-05_firebase-honesty-docs-archive-wave-c-live.md) | **Firebase made honest + docs corpus archived + wave C live** — owner decisions applied (combined V2 kept; block pinned to the published `199.36.158.100/32`; ghs CNAMEs = Google hint, never GCP; commit/push both remotes; wave C chain GO); docs-health AUDIT end to end (TODO rebuilt, 16 reports annotated + archived, gates 10/10); CI red once (lint) then green on `f83667d`; wave C running since 02:44 under `gdd-20261206`; owned misses: a script deleted 121 report item lines (rebuilt), subagent quota failures, daemon sweeps; 50 next items; 3 owner questions (--no-ranges in C, chain automation, audit_all pin raised twice) |
| [2026-12-05_19-58](2026-12-05_19-58_firebase-detection-and-evidence-boundaries.md) | **Firebase detection fixed + evidence boundaries named** — live-DNS diagnosis (Hosting apex, `ghs.google.com` invisible), 3 Firebase CNAME kinds + `ip_firebase_range` (`199.36.158.0/24`) + `ghs.google.com`, ruleset `v2-2026-12-05` (M365 + Firebase + DKIM key-shape check), exclusivity test written into DOMAIN_LANGUAGE ("Evidence boundaries") + README "What it cannot see"; `go test`/`nix build` green; same-day docs-health pass: TODO_LIST rebuilt + deduped, 16 reports annotated + archived, DKIM false positive fixed; committed `3f1443e`..`29ff9ba` + `f83667d`, CI green; the `/24` is since pinned to the published `199.36.158.100/32` and ghs is a Google hint (owner decisions 2026-12-06)                                                                                                                                                                                                                                                                                  |
| ----------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |

Archived history: 49 fully-resolved reports live in
[archived/](archived/README.md) with their manifests (the 2026-12-05 pass
archived every report through 2026-11-29 — 16 files, one line each in the
archive README).

## Cross-report truth notes

- **2026-11-10 E1 finding (supersedes 07-46 tail conclusions):** stale
  negative-cache entries make NXDOMAIN-class results through a shared
  cache untrustworthy long after the resolver recovers (11/12 sampled
  "nxdomain" alive in the 10:10 run). Positive verdicts are unaffected.
  Details: AGENTS.md gotcha + reports/2026-11-10-e1-validation/ (local).
- **The flaky `TestScanCancelMidRunDrainsEventStore` failure named in the
  10-11 report was a flaky TEST, not a product race:** a wall-clock
  100ms cancel could land during event-store startup (a clean failure by
  design). Fixed with a deterministic trigger; full -race gates green
  twice consecutively (2026-11-10).
- **www-strip policy is DECIDED (2026-11-12):** normalize and scan —
  docs/census.md §"www-strip policy". Reports listing it as an open
  owner question (21-15 §g3, 01-38 §g2, 01-45 §f28) predate the decision
  and are annotated accordingly.
