> **Live remainder:** every numbered item carries an inline verdict (2026-12-05 docs-health ANNOTATE pass: done-at / verified / Won't-implement / NOT-DO / routed); the routed remainders live in TODO_LIST "Web UI (`serve`) follow-ups", "Operational"; ROADMAP "Parked ideas". Wave B closed 2026-11-15 20:05; ruleset is `v2-2026-12-05` since 2026-12-05. Archived 2026-12-05.

---
date: 2026-11-14 02:05
session: SUPERB plan execution round 1 — file-size debt to zero, U2 shipped
status: DONE
tags: [census, buildflow, file-size, audit-excluded, cli-split]
---

# 02-05 — SUPERB Round 1: File-Size Debt Zeroed, `--audit-excluded` Waves, Census Steady

**Session window:** 2026-11-14 01:01–02:05 CET · **Mandate:** execute the
SUPERB closeout plan (`docs/planning/2026-11-14_00-42_…`) end to end.

## Outcome in one line

Every file-size and go-structure finding is FIXED and gate-verified (both
steps pass clean at 02:05); U2 (`--audit-excluded` wave names) shipped with
tests; wave B continues healthy at 3.8/s; U1 and the classify half of U5
landed by sibling sessions and were integrated, not duplicated.

## a) FULLY DONE (this session, all gate/test-verified)

1. ~~**Session-start checks** — CI green on a62b667; exactly one scan~~ done — historical session-start snapshot; no open work
   ~~(B attempt-2, pid 2327170); sibling work in flight identified~~
   ~~(`enrich.go` wait-wiring, `runs.go` U1) and left untouched.~~
2. ~~**U2 `--audit-excluded` wave names** — bare wave names and `wave:NAME`~~ done — U2 lives in internal/cli/audit.go with TestReplayAuditExcludedAcceptsWaveNames + RejectsUnknownTokens; live-smoked 2026-11-14 (03-18 report §a5)
   ~~expand to their run IDs; unknown tokens are usage errors (exit 2);~~
   ~~expansion is chronological and dedup'd; mixed ID+name works.~~
   ~~- New scanstore API `RunSummaries(ctx, sys)` — journal-only run~~
     ~~summaries (first-started order); the audit stays Boot-composed and~~
     ~~read-model-independent per the replay law.~~
   ~~- cli/replay.go audit section extracted to cli/audit.go (218 lines);~~
     ~~delta family to cli/delta.go (93).~~
   ~~- Tests: `TestReplayAuditExcludedAcceptsWaveNames` (4 invocation~~
     ~~shapes × attribution + dedup), `TestReplayAuditExcludedRejectsUnknownTokens`~~
     ~~(exit 2 both forms), `auditWaveTestStore` fixture.~~
   ~~- Docs: README audit section + cheat-sheet line, CHANGELOG Unreleased,~~
     ~~docs/census.md usage, TODO_LIST row struck.~~
3. ~~**Q1a scanstore split** — scanstore.go 378→262 (`sink.go` 126: Sink,~~ done — scanstore.go is 262 lines today; split landed
   ~~runRecorder, retry constants); scanstore_test.go 586→346 (`sink_test.go`~~
   ~~90, `soak_test.go` 102: G4 benchmark, `stream_test.go` 76: T8.9 gate).~~
4. ~~**Q1b replay split (redefined)** — the plan targeted scanstore/replay.go~~ done — cli/replay.go 254 + audit.go 222 + delta.go today; split landed
   ~~(347, already under bar); the real offender was cli/replay.go 554 →~~
   ~~255 after moving the audit block (audit.go) and delta family (delta.go).~~
5. ~~**Q1c cli.go split** — 769→237 root wiring; `scan.go` 330 (runScan body,~~ done — cli.go is 247 lines today; split landed
   ~~budget, chunks, streaming), `output.go` (render helpers), `eventstore.go`~~
   ~~(attachEventStore + sinkDepth), `resume.go` 55 (resume reconciliation +~~
   ~~input accounting), `ranges.go` 36 (range loading).~~
6. ~~**Q1d test-file splits** — cli_test.go 1762→217 + 7 family files~~ done — cli_test.go is 210 lines today; split landed
   ~~(scan 344, scan-budget 208, scan-eventstore ~146, scan-resume 234,~~
   ~~enrich 154, replay 288, show 164); coverage_test.go 576→51 + 4~~
   ~~(ranges 182, replay 108, enrich 79, scan 212); scan_test.go 476→142 +~~
   ~~domain 151 + run 213; ranges_test.go 356→234 + cache 98; render_test.go~~
   ~~357→251 + json 118.~~
7. ~~**classify.go split** (after sibling committed `5fab996`, ownership~~ done — landed; classify package is since split further (firebase.go, ip.go, matchers.go)
   ~~resolved) — 364→314 + `matchers.go` 48 (SPF include probing, M365 MX~~
   ~~check, normalize/isSubdomainOf helpers).~~
8. ~~**AGENTS.md ≤220** — 230→219 via lossless compressions (NXDOMAIN, bash~~ done — AGENTS.md is 218 lines today (cap holds)
   ~~edit law, DoT, metaengine fold, UDP-outage, crt.sh, snapshot, instant/~~
   ~~schema, docs-gates, read-models, go-directive, session-start, gh-DNS,~~
   ~~mixed-commit). Every distinct fact preserved.~~
9. ~~**C1 census spot-check** — B steady 3.8/s (115,791 at 01:23), heartbeat~~ done — wave B closed 2026-11-15 20:05 (attempt 5)
   ~~every 30 min, zero WATCHDOG alarms, run-id intact, snapshots flowing.~~
10. ~~**Verification wall** — `go test ./...` 9/9 packages green (repeatedly),~~ done — superseded the same morning by the full-gate + -race wall (03-18 report §a2/a7)
    ~~gofmt clean, go vet clean, `file-size-check` PASS (0 findings, 02:05),~~
    ~~`go-structure-linter` PASS (0 findings, 02:05).~~

## b) PARTIALLY DONE

- **Full buildflow gate end-to-end after the last fixes** — the 01:46 full
  run had exactly 2 error findings (classify.go 364, AGENTS.md 230); both
  are now fixed and their individual steps pass, but a fresh FULL gate run
  (all ~60 steps, with tests) has not been re-executed post-fix.
- **U5 M365/Exchange fingerprints** — the sibling implemented classify
  (mx_microsoft/spf_microsoft + tests) and committed `5fab996`; NOT done:
  ruleset provenance decision (CurrentRuleset is still V1 — the new
  evidence kinds landed without a V2 stamp), user-facing surface (Counts
  tally/verdict), DKIM microsoft selector probe, README/FEATURES copy.
- **U1 `runs --format` jsonl** — sibling completed and committed (full-ID
  formats test present); I verified presence only, did not re-test the
  smoke-on-census.db sub-item.
- **U2 live smoke on census.db** — wave-name resolution is test-verified
  on fixture stores; not yet run against the live census.db (C5 ritual).

## c) NOT STARTED (from the SUPERB plan, in plan order)

- U3 (T15 distribution section — blocked on B exit), U4 (rank-band
  calibration), Q2 (TXT truncation root-cause), Q3 (libs render proof +
  verdict re-audits), Q4 (ops ritual bundle: crt.sh 04:37 verify, snapshot
  restore check, full `-race` on pushed HEAD, CI watch), Q5 (TODO_LIST
  hygiene cycle incl. duplicate file-size rows + E27 close), Q6 (STACK.md
  go-codec row, CHANGELOG coherence, describe battery), R1 (asciinema
  demo), R2 (io-history `--profile-io`), R3 (zone-ch prep), R4 (CRM
  framing), R5 (owner-decision doc — the 6 asks), R6 (hygiene tail),
  C2–C5 (B gate verify → owner-gated C launch, poisonfix, closure proof).

## d) TOTALLY FUCKED UP (and how it was recovered)

1. ~~**Orphaned function body in scanstore_test.go** — my edit replaced a~~ done — historical incident, recovered in-session; no open work
   ~~test header but left the body dangling; caught by gofmt/build, recovered~~
   ~~by truncating to the comment and recreating `stream_test.go` cleanly.~~
2. ~~**Script-inserted unquoted import** (`github.com/...` bare path) in~~ done — historical incident, fixed in-session; no open work
   ~~coverage_scan_test.go — my import-inserter mangled the v5 alias branch;~~
   ~~caught by build, fixed by hand-editing the import block.~~
3. ~~**AGENTS.md tug-of-war** — three compression rounds because the daemon~~ done — historical incident; no open work
   ~~kept committing additions between my edits (230→223→224→222→220→219);~~
   ~~two of my earlier "compressions" saved zero lines due to miscounted~~
   ~~wraps. Cost: ~4 extra edit/verify cycles.~~
4. ~~**U2 first design used `WaitProjectionsSettled` on a Boot-ed store** —~~ done — historical incident, re-designed in-session to journal-only resolution; no open work
   ~~workers never start without `sys.Start`, so the wait burned its full~~
   ~~60 s budget and failed the test. Root-caused (Boot vs Open law), and~~
   ~~re-designed to journal-only resolution, which is strictly more correct.~~
   ~~Cost: one 60 s test cycle + a redesign.~~
5. ~~**One phantom cli test FAIL** after the gofmt pass — the documented~~ done — historical incident, flake confirmed; no open work
   ~~host-contention flake (scan + concurrent compiles); two consecutive~~
   ~~greens on identical code confirmed it. Cost: one diagnosis round.~~

## e) WHAT WE SHOULD IMPROVE

- **Mechanical splits should run as ONE vet-converge batch** across all
  touched packages from the start (per-file loops multiplied iterations).
- **Line-count edits need post-edit recount in the same command** — never
  trust a wrap-count made while writing the replacement.
- **Boot vs Open is now a recurring trap** — the AGENTS.md read-models
  entry covers it; consider a `scanstore` doc comment on `Boot` naming
  `WaitProjectionsSettled` as Open-only explicitly.
- **Daemon-vs-human line budgets on AGENTS.md** — the daemon adds gotchas
  faster than gates allow; each new entry should land pre-compressed.
- **Ownership handshake** — sibling work is detected by mtime + git log;
  a one-line claim in monitor.log or a WORKING_ON.md would remove the
  guesswork (this session guessed right twice, but it was luck-adjacent).

## f) NEXT (ranked, ≤50)

1. ~~Re-run the FULL buildflow gate end-to-end on the current tree.~~ done — full gate PASS exit 0 twice (03-18 report §a2)
2. ~~`buildflow format` once (formatter-fingerprint-drift warn).~~ done — no-op, tree byte-identical (03-18 report §a3)
3. ~~`buildflow -s nix-hash-fix --fix` (stale vendorHash warn) + `nix build`.~~ done — vendorHash verified TRUE by nix build; no action needed (03-18 report §a4)
4. ~~C1 continued: heartbeat watch until B exits (ETA 14:45-16:00).~~ Superseded — the TODO_LIST census-chain row (T12-T13) owns the live watch: wave B RUNNING, watchdog attached, 0 alarms, wrapper auto-gates on exit
5. ~~C2 on B exit: wrapper stderr summary → run-id; gate `--manifest --expect-skip`.~~ done — wave B closed 2026-11-15; gate PASS, run id pinned in the wave ledger (d0718d4, b9604e3)
6. ~~U4: extract B pass-1 unknown-rate by rank band; set poller expectations.~~ done — rank-band calibration done (03-18 report §a15; re-shot post-B a987774)
7. ~~U2 live smoke: `replay --audit-excluded wave:tranco1m-a --format jsonl` on census.db vs the ledger's per-run counts.~~ done — passed on a real census.db snapshot 2026-11-14 (03-18 report §a5)
8. ~~U5 decision note: RulesetV2 bump (or V1-extension rationale) — owner ask.~~ done — decision note written (docs/review/2026-11-14_02-18); ruleset stamped later as v2-2026-12-05
9. ~~U5 surface decision: Microsoft tally in run summary / render (owner ask).~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) M365 user-facing surface post-census row
10. ~~U3 (post-B): T15 distribution section, journal-derived, replay cmd pinned.~~ → routed to TODO_LIST Census: Tranco top-1M T15 Census report row
11. ~~Q4: verify the 04:37 crt.sh timer landed in-repo with rows ≥ floor.~~ done at `3a76e78`
12. ~~Q4: full `-race ./...` once on pushed HEAD (single lane).~~ done — green on the settled HEAD 2026-11-14 (03-18 report §a7)
13. ~~Q4: `gh run list` CI green on the daemon-swept HEAD commits.~~ done — CI green on every pushed HEAD (03-18 report §a1)
14. ~~Q4: snapshot restore-verify one post-B tar (integrity_check + counts).~~ done — PASSED on tranco1m-b-complete-20261113-1647 (03-18 report §a6); re-verified on the 20261115 B snapshot
15. ~~Q5: TODO_LIST hygiene (docs-gates audit-all sweep, merge the duplicate file-size rows, close E27, strike done rows).~~ done — TODO_LIST rebuilt by the 02-46 docs-health pass (bdce71b); E27 closed e3dbf4c
    ~~16. Q6: STACK.md go-codec row (cborsanitize made it direct).~~ done — STACK.md carries the go-codec row (v0.3.3 + the declared-direct decision line citing cborsanitize.go)
16. ~~Q6: CHANGELOG Unreleased coherence vs daemon-landed entries.~~ **→ routed to TODO_LIST Web UI (serve) follow-ups Decide + cut the next release tag row (coherence check at tag prep)**
    ~~18. Q6: `describe` battery eyeball post-resume/wave flags.~~ done — at `9bf1adb` - describe battery eyeballed post-resume/wave/max-runtime; every command and flag current
17. ~~Q3: docs/review/libs index.html render proof re-shoot.~~ done — 2026-11-14 (03-18 report §a13)
18. ~~Q3: go-cqrs-lite verdict re-audit vs current pin.~~ done — 2026-11-14 (03-18 report §a13); pins re-verified 2026-12-05
19. ~~Q3: cqrs-htmx verdict re-audit.~~ done — 2026-11-14 — exclusion still correct (03-18 report §a13)
20. ~~Q2: reproduce the cloudflare TXT "cannot unmarshal" class from wave logs; root-cause the decoder path; fix or file.~~ done at `b6f79c6`
21. ~~R5: owner-decision doc — www-strip, B→C auto-chain, GPG, BuildFlow#56 rebuild, Nominet email, poisonfix go (one doc, one ask batch).~~ done — owner package written (docs/planning/2026-11-14_02-18, 03-18 report §a12)
22. ~~R3: zone-ch manifest + gate params + post-C slot note.~~ done — zone-ch launch prep in docs/census.md "zone-ch launch prep" (R3, 03-18 report §a16)
23. ~~R1: asciinema demo script (60-domain TTY scan) + GIF + README embed.~~ done at `a987774`, `ba21f99`
24. ~~R2: io-history `--profile-io` (56-file offender).~~ done — investigation closed — expected behavior, not a defect
25. ~~R4: CRM delta-retirement confirm + enrichment/registrant-dedup ROADMAP entries.~~ → routed to ROADMAP Parked ideas Kith CRM delta retirement (repo: crm), Enrichment join, Dedup by registrant rows
26. ~~R6: check the 2 unarchived status reports for closure.~~ done — 2026-12-05 archive pass moved every resolved report
27. ~~R6: quiet stale LSP golangci diagnostics (classify/coverage_scan ghosts above).~~ done — stale LSP diagnostics resolved (03-18 report §a9, 3a76e78)
28. ~~C3 (owner go): launch wave C via census-wave.sh, GDD_PREFLIGHT_TRANSPORT=tcp.~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row
29. ~~C4 (owner go): poisonfix-25 fresh binary + PROVENANCE stamp + sha256.~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass row
30. ~~C5: `--audit-excluded` 4 runs → 0 poisoned; ledger row; snapshot.~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass row (closure proof)
31. ~~Post-B: verify B's completion snapshot tar + .sha256 exist and restore.~~ done — tranco1m-b-complete-20261115-2005.tar.gz + .sha256 exist, restore-verified 2026-11-15
32. ~~Push verification: daemon-swept commits present on BOTH remotes.~~ done — every unit pushed to both remotes (03-18 report §a20)
33. ~~CI: watch the push-triggered run on the exact HEAD (release law).~~ done — CI green on the exact HEAD (03-18 report §a1)
34. ~~T14 contingency: if B's gate FAILs, triage unknowns before C.~~ **NOT-DO — wave B's gate PASSed on the first try.**
35. ~~Confirm T16 replay-delta coverage for the CRM diff logic (R4 detail).~~ → routed to ROADMAP Parked ideas Kith CRM delta retirement (repo: crm)
36. ~~Decision: DKIM microsoft selector probe — plan or park (with ruleset question).~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) M365 user-facing surface post-census row
37. ~~Decision: `MicrosoftVerdict()` method + Counts.MS tally — now or post-census.~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) M365 user-facing surface post-census row
38. ~~Check census.db disk headroom for wave C + zone-ch.~~ done — checked in the zone-ch prep: ~10.5 GiB projected vs 215 G free (03-18 report §a16)
39. ~~Wave-name UX: consider `runs` output showing wave names more loudly (already in provenance suffix — verify).~~ **Won't implement — UX nicety never requested; the wave name is already visible in the provenance suffix.**
40. ~~Audit resolver edge: token = wave name that equals a run ID prefix (impossible: ULID vs lowercase — pin with a test comment).~~ done — pinned in the resolveAuditExcluded doc comment (03-18 report §a5)
41. ~~scanstore_test.go at 346 — pre-split the next addition (headroom 4 lines).~~ done — pre-split 346 to 239 (03-18 report §a8); 328 lines today
42. ~~cli_scan_test.go at 344 — same (headroom 6).~~ done — pre-split 336 to 153 (03-18 report §a8); 195 lines today
43. ~~Move auditTestStore + audit fixtures fully into audit_test.go (cli_test.go slimming, optional).~~ done — auditTestStore is defined in internal/cli/audit_test.go; cli_test.go is 210 lines
44. ~~Add a session-start `pgrep` single-flight guard to the ritual checklist (done manually this session).~~ done — in the launch ritual — AGENTS.md census entry requires the pgrep single-flight check
45. ~~Consider `WaitProjectionsSettled` integration test for runs/show/enrich commands (sibling added projections_test — verify coverage).~~ done — pinned by internal/scanstore/projections_test.go; show/enrich no longer race a fold (21dc13c point reads)
46. ~~PROVENANCE.md update when wave C's binary is stamped (C3.1).~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row
47. ~~Closing status report + index after C5 (the census closeout ritual).~~ done — wave-B closing report written 2026-11-21 20:28 (archived); the final census closeout rides wave C

48. ~~Park: projectionhost settled-API library fix (TODO row exists, post-census).~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) projectionhost settled/catch-up API row
## g) QUESTIONS FOR THE OWNER (cannot self-answer)

1. ~~**Ruleset provenance for the M365 fingerprints:** the sibling landed~~ done — answered — ruleset stamped v2-2026-12-05 (classify.RulesetV2), not before wave C; wave C has not launched
   ~~`mx_microsoft`/`spf_microsoft` under `CurrentRuleset = RulesetV1`~~
   ~~(no bump). Ground rule 3 says new detection rules = NEW Ruleset value.~~
   ~~Do you want a `RulesetV2` stamp before wave C launches (my~~
   ~~recommendation — wave A/B journals predate Microsoft evidence), or do~~
   ~~you consider M365 evidence part of V1's intent?~~

2. ~~**Microsoft evidence surface:** evidence-only (current) vs user-facing~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) M365 user-facing surface post-census row
3. ~~**B→C chain authorization:** when B exits and its gate passes, do you~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass row
## Cross-references

- Plan: `docs/planning/2026-11-14_00-42_SUPERB-census-closeout-pareto-plan.md`
- Sibling landings this window: `5fab996` (M365 fingerprints),
  `0ac08dc` (runs.go WaitProjectionsSettled + projections.go), earlier U1 commits
- Prior report: `docs/status/2026-11-13_19-50_*` (cqrs-lint zeroing)
