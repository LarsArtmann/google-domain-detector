> **Live remainder:** every numbered item carries an inline verdict (2026-12-05 docs-health ANNOTATE pass: done-at / verified / Won't-implement / NOT-DO / routed); the routed remainders live in TODO_LIST "Census: Tranco top-1M", "Whole-TLD coverage", "Journal read path (go-cqrs-lite)", "Operational", "Documentation & process", "Archive pass 2026-12-05"; ROADMAP "Open questions". Wave B closed 2026-11-15 20:05; ruleset is `v2-2026-12-05` since 2026-12-05. Archived 2026-12-05.

# Wave B attempt-5 supervision to halfway + honest failure audit — 2026-11-15 14:37 CET

Session: 07:35 → 14:37 CET. One operator: this session (post-handoff from the
07:30 report). No owner instructions arrived, so the standing mandate ran:
PSI-gated attempt-5 launch, supervision beats, honest records, owner-gated
items untouched.

**Correction 2026-12-05:** the LIVE / halfway / ETA ~20:33 state in the table
below is a point-in-time snapshot — attempt 5 completed 2026-11-15 20:05 (pass-1
gate PASS first try, snapshot restore-verified); wave B is CLOSED.

## Machine state at 14:37

| Thing            | Value                                                                                                                                                                                                                  |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
~~| HEAD             | `dd72b05` (daemon table-padding sweep) on top of `ba21f99`; origin in sync, github mirror 1 behind (pushing with this report)                                                                                          |~~ snapshot at 14:37 on 2026-11-15 — superseded: attempt 5 completed 20:05 and wave B is CLOSED
~~| CI               | green on every commit this session (77e3065, 72e9d3c, ba8017b, ba21f99)                                                                                                                                                |~~ snapshot at 14:37 on 2026-11-15 — superseded: attempt 5 completed 20:05 and wave B is CLOSED
~~| Wave B attempt 5 | **LIVE since 07:50:52**, 91,579/171,584 scanned = **53.4%**, avg 3.75/s → **ETA ~20:33 CET**                                                                                                                           |~~ snapshot at 14:37 on 2026-11-15 — superseded: attempt 5 completed 20:05 and wave B is CLOSED
~~| Resume target    | attempt-2 run `01M7ASTM63TVRJ6RXCGR00EYVQ`, gate expect-skip **228,416** (journal-derived at launch)                                                                                                                   |~~ snapshot at 14:37 on 2026-11-15 — superseded: attempt 5 completed 20:05 and wave B is CLOSED
~~| Health           | single-flight=1 in every beat; memory PSI avg10 0.08-3.03 (quiet); watchdog alarms **0**; poller warnings stuck at 2 (both early, 2.42%/2.01% — declining since); unknown rate now **1.52%** (band-calibrated decline) |~~ snapshot at 14:37 on 2026-11-15 — superseded: attempt 5 completed 20:05 and wave B is CLOSED
~~| Forwarder        | unbound-tcp pid 1281316 alive the whole session; upstream TCP conns sampled 16-53 (cap 150 — never contended)                                                                                                          |~~ snapshot at 14:37 on 2026-11-15 — superseded: attempt 5 completed 20:05 and wave B is CLOSED
~~| Reboots          | ZERO since 02:25. The doom loop did not fire today                                                                                                                                                                     |~~ snapshot at 14:37 on 2026-11-15 — superseded: attempt 5 completed 20:05 and wave B is CLOSED

## Timeline of this session

- 07:35 survey: CI on `77e3065` confirmed green (release law). PSI decaying
  70% → 2.98 → 11.06 (bounced) → 4.71 → 5.04 → launch gate passed.
- 07:38 forensics archived FIRST (/tmp pre-attempt5: run1.jsonl 61 MB,
  run1.stderr, monitor.log).
- 07:44 forwarder restarted (`GDD_UNBOUND_CONF=scripts/unbound-tcp.conf
  scripts/unbound.sh start`, pid 1281316); dig +tcp probe NOERROR; 5353
  refusal understood — the TCP conf binds only 5354 (DOMAIN_LANGUAGE's
  "5353" is the generic description, not this variant's port).
- 07:48 **launch attempt 1 FAILED** (env prefix dropped — see §d1). Preflight
  refused, exit 5, zero side effects, run-id untouched.
- 07:50 **attempt-5 LAUNCHED** with the full env; all six verification lines
  present (TCP preflight, 2× upstream, forwarder, pass-1 start, resume line,
  expect-skip = 228,416 exactly); watchdog attached (pid 2291507); PSI watch
  loop printed `PSI-CLEARED`.
- 07:52 census.md ledger appended (attempt-4 death by reboot #3 at 140,981 +
  attempt-5 launch + the 07:48 refusal incident); docs-gates green; `72e9d3c`
  pushed both remotes; CI green.
- 08:20-14:12 nine supervision heartbeats: rate 3.64-4.2/s (steady ~3.8),
  PSI 0.08-3.03, TCP 16-53, alarms 0, single-flight=1 always, no sibling
  writes. Unknown rate declined 2.42% → 1.52% through the rank bands exactly
  as calibrated.
- 08:2x-09:0x H2 prep: shellcheck on all 7 census scripts — 2 warnings, both
  root-caused (§a), fixed copies staged in /tmp, shellcheck+bash -n clean.
- 08:2x-11:5x TCP contention measurement (§a5, §d2) → NOTES.md + census.md
  verdict + TODO struck (`ba8017b`).
- 08:23-12:30 R4 demo recorder: script → committed (daemon `bdf7945`);
  renamed to `demo-record.sh` (git mv, `d92c2d9`); agg attr wrong → reworked
  to vhs 0.12.1 (`ba21f99`); full vhs+ttyd+ffmpeg chain smoke-tested with a
  no-scan tape.
- 14:01 daemon `dd72b05` (census.md table padding, flake.lock, minor script
  formatting) — inspected, benign, left as-is per mixed-commit precedent.
- 14:2x C2 exit mechanics pre-verified (§b4).

## a) FULLY DONE

1. ~~**Attempt-5 launched and healthy at halfway** — PSI-gated, preflight-~~ verified 2026-12-05: wave B attempt 5 completed 2026-11-15 20:05, pass-1 gate PASS first try, snapshot restore-verified (2026-11-21 20-28 report)
   verified, expect-skip 228,416, workload on schedule (53.4%, ETA ~20:33).
2. ~~**Attempt-4 death + reboot #3 recorded** in the census.md wave ledger~~ done at `72e9d3c`
   (`72e9d3c`).
3. ~~**The 07:48 launch-refusal incident recorded** — the guardrail worked;~~ done at `72e9d3c`
   documented as a worked-example in the ledger.
4. ~~**H2 root-caused** (read-only while the wrapper lives): census-wave.sh:50~~ done at `45f1c7b`
   `bar=` is a dead duplicate (census-cleanup.sh reads the env itself — the
   wiring is NOT broken, delete the line); census-gate.sh:148 `errors` is a
   dead read-target (the stderr summary form already discards the errors
   total at line 134 — dropping the field makes the jsonl form consistent,
   7→6 fields). Fixed copies staged in /tmp, shellcheck+bash -n clean.
5. ~~**TCP cap contention question ANSWERED** (TODO row struck): 150 never~~ done at `ba8017b`
   contended at w8 — upstream conn population 17-44 at w4 (linear w8
   scaling ≈ 34-88, ≥ 40% headroom); `incoming-num-tcp` unused in this
   topology (scanner hops UDP, 0 client-side TCP in every sample); fd
   pressure 134/65536. Raw data + the measurement gotcha in
   reports/census/unbound/NOTES.md; durable verdict in census.md (`ba8017b`).
6. ~~**R4 demo recorder ready and committed**: `scripts/demo-record.sh`~~ done at `ba21f99`, `a987774`
   (single-flight guard, 60-domain slice, asciinema cast + vhs GIF with
   Sleep 25s so the GIF shows completed output; TypingSpeed tuned; em dashes
   out of source strings). Toolchain verified end-to-end via a no-scan
   smoke tape (`ba21f99`).
7. ~~**CI green on every pushed commit**; release law held all session.~~ verified 2026-12-05: later CI confirmations in the 2026-11-21/22 reports
8. ~~**Zero alarms, zero reboots, zero stall events** across ~7 h of live~~ verified 2026-12-05: wave B attempt 5 completed 2026-11-15 20:05, pass-1 gate PASS first try, snapshot restore-verified (2026-11-21 20-28 report)
   supervision; the detached stack (wrapper poller + watchdog) independently
   survived a 2 h session-idle gap (09:54→11:52) without missing a progress
   line.
9. ~~**Daemon bundles inspected** (bdf7945, d92c2d9, dd72b05): all benign~~ verified 2026-12-05: historical inspection record, no action
   formatter/rename sweeps, left as-is per mixed-commit precedent.

## b) PARTIALLY DONE

1. ~~**C1 supervision**: wave at 53.4%, beats continue until exit (~20:33).~~ verified 2026-12-05: wave B attempt 5 completed 2026-11-15 20:05, pass-1 gate PASS first try, snapshot restore-verified (2026-11-21 20-28 report)
   Everything pre-staged for a clean finish.
2. ~~**H2 fixes**: root-caused + staged in /tmp, but NOT installed — census~~ done at `45f1c7b` (the /tmp copies were lost; fixes re-derived from spec)
   scripts are frozen while the attempt-5 wrapper and watchdog live (new-
   inode install at B exit, then re-shellcheck + commit).
3. ~~**R4 execution**: script + toolchain ready; the REAL recording (spawn a~~ → routed to ROADMAP Open questions README embed of the demo GIF — recording and GIF are done at `a987774`; only the embed decision is open
   scan) must wait for single-flight-free; GIF → README embed after that.
4. ~~**C2 pre-verification** (mechanics, not execution): stderr stays empty~~ verified 2026-12-05: executed at B exit as described: gate PASS then snapshot wave B attempt 5 completed 2026-11-15 20:05, pass-1 gate PASS first try, snapshot restore-verified (2026-11-21 20-28 report)
   during the run and fills at completion (summary + `run <id> recorded`);
   the wrapper greps the run id → writes run-id → runs the gate on
   run1.stderr; PASS → snapshot `tranco1m-b-complete-<ts>.tar.gz` + sha256 →
   exit 0; FAIL → cleanup loop → snapshot → exit cleanup_rc; coverage gap →
   exit 4. Execution happens at B exit.
5. ~~**Mirror sync**: github is 1 commit behind origin (daemon `dd72b05`);~~ verified 2026-12-05: both remotes synced by 2026-11-22 (report §a14: github drift caught up)
   pushing with this report.

## c) NOT STARTED

- C6 closure proof (supersession audit = 0 poisoned), C7 T15 distribution
  (CRM consumes `replay --since` deltas), C8 closing report, R6 docs-health
  pass — all gated behind B's exit.
- Owner-gated set untouched (§g below + the 02-18 8-ask package): skip-union
  implementation, pause-vs-push-through decision, unattended chain, RulesetV2
  freeze, poisonfix GO, www-strip slot, GPG, BuildFlow#56 rebuild, Nominet,
  M365 surface.
- A REAL w8 TCP contention sample (analytical extrapolation only so far —
  flagged in NOTES.md; a w8 sample needs a future w8 context).

## d) TOTALLY FUCKED UP (honest; all self-caught, zero permanent damage)

1. ~~**The 07:48 env-less launch.** I dropped the `GDD_RESOLVER=...~~ → routed to TODO_LIST Operational scripts/census-relaunch.sh ritual encoder row
   GDD_PREFLIGHT_TRANSPORT=tcp GDD_UNBOUND_CONF=...` prefix from MY OWN
   written ritual — reconstructed from memory instead of executing the
   handoff spec verbatim. The wrapper's preflight refused (resolver fell
   back to the 5353 default, probe failed, exit 5). Zero damage BECAUSE the
   guardrail exists — and because 5353 was dead. Had 5353 been alive, the
   env-less launch would have LANDED on the wrong resolver and poisoned the
   wave's measurements. That near-miss is the real lesson: the guardrail
   that saved me was incidental (a dead port), not designed.
2. ~~**The unanchored-regex measurement bug.** My first TCP samples used~~ → routed to TODO_LIST Operational Anchor-regex measurement lesson row
   `[0-9.]+:53` — matching local ephemeral ports 53xxx as "peers",
   fabricating phantom conns to 192.168.1.150:53 (this host's own LAN IP)
   and double-counting (58-vs-44 mismatch was the tell). I initially
   investigated it as a REAL anomaly (possible provenance break) before
   suspecting the ruler. Corrected in writing (NOTES.md gotcha); anchored
   parsing for all later samples. Cost: ~15 min and one false alarm.
3. ~~**`nixpkgs#agg` assumed, not verified.** I wrote "convert with~~ verified 2026-12-05: reworked to vhs at `ba21f99`; lesson recorded
   nix run nixpkgs#agg" into the COMMITTED demo script before checking the
   attr — nixpkgs `agg` is an unrelated C graphics library. Reworked to
   charmbracelet vhs (`ba21f99`). Verify tool availability BEFORE it enters
   a committed artifact.
4. ~~**Em dashes in source strings** shipped in the first demo-script commits,~~ verified 2026-12-05: fixed at `ba21f99`; lesson recorded
   violating the explicit no-em-dash-in-source rule; caught on self-review,
   fixed via amend (`ba21f99`).
5. ~~**Two stale-read edit failures** (census.md, demo-record.sh after the~~ verified 2026-12-05: lesson record, no action
   git mv) — pure round-trip waste; the fresh-view-before-edit discipline
   after file changes must be automatic, not re-learned each time.

### What did I forget? (direct answer)

The env prefix (d1). Also: that supervision beats only fire while I am in a
turn — the 09:54→11:52 idle gap had no beats from me; the detached stack
covered supervision, which is BY DESIGN, but my mental model of "beats every
25 minutes" was wrong for this session shape. Also: fresh views before edits
after any file change/rename (twice).

### What could I have done better? (direct answer)

Execute rituals verbatim from their written spec — or better, encode the
launch ritual into a helper script so the operator-error class disappears
entirely (see §e2). Anchor measurement regexes from sample one and
sanity-check measurement sums (the 58-vs-44 mismatch was visible early).
Verify nix attrs before committing references to them. Push both remotes in
the same command every time (the daemon's `dd72b05` rode origin-only for
~35 min).

### What could I still improve? (direct answer)

See §e — the structural items: formalize the PSI gate in the wrapper, add
the env-coupling guard, implement the skip-union (owner-gated), and give the
mid-run-death resume-target upgrade a documented manual step (§e6/f29).

## e) WHAT WE SHOULD IMPROVE

1. ~~**Encode the launch ritual.** The 07:48 error is a CLASS: any future~~ → routed to TODO_LIST Operational scripts/census-relaunch.sh ritual encoder row
   relaunch reconstructed from memory risks the same drop. A
   "scripts/census-relaunch.sh" (archives forensics, restarts forwarder,
   probes, launches with the full env, verifies the six lines, attaches the
   watchdog) turns the ritual into one reviewed command. Candidate for
   post-B (its own implementation must not touch live scripts mid-wave).
2. ~~**Formalize the PSI launch gate** in census-wave.sh: read~~ → routed to TODO_LIST Operational PSI launch gate formalization row
   /proc/pressure/memory avg10 before preflight, refuse above a
   `GDD_MIN_PSI` threshold (default 10). Today it is operator discipline
   only — it worked this time because I happened to enforce it.
3. ~~**Env-coupling guard in the wrapper**: if the TCP variant conf is in use~~ → routed to TODO_LIST Archive pass 2026-12-05 Wrapper env-coupling guard row
   (port 5354), WARN/require `GDD_PREFLIGHT_TRANSPORT=tcp` — closes the
   d1 near-miss for the case where the default resolver port happens to be
   alive.
4. ~~**Anchor-regex lesson** → cross-project measurement lesson candidate for~~ → routed to TODO_LIST Operational Anchor-regex measurement lesson row
   crush-config references/lessons.md (committed there by policy, not
   in-session).
5. ~~**NOTES.md backup**: reports/ is gitignored; the TCP measurement raw~~ → routed to TODO_LIST Operational NOTES.md backup ritual row
   data lives outside git. At census close, either sha256-sidecar the
   unbound/ notes like PROVENANCE.md or copy the durable sections into a
   tracked doc.
6. ~~**Mid-run-death resume-target upgrade**: census-wave.sh writes run-id~~ → routed to TODO_LIST Archive pass 2026-12-05 Mid-run-death resume-target upgrade documentation row — no mid-run-death step in docs/census.md (rg 2026-12-05)
   ONLY at scan completion (from the stderr summary). If attempt-5 dies
   mid-run, run-id still points at attempt-2's id and a naive relaunch
   re-scans attempt-5's ~90k+ fresh observations. The manual recovery
   (query the journal for the dead run's id, write run-id, relaunch) exists
   but is undocumented — one more reboot before ~20:33 makes this live.
   Document it in census.md now; the skip-union fix (§g1) makes it moot.
7. ~~**`unbound.sh status` still misreports** post-reboot (AGENTS gotcha,~~ done at `d28529c` — status() now dig-probes
   re-confirmed this session by relying on dig). Post-B: make status
   dig-probe internally.
8. ~~**Watchdog PSI awareness**: census-watchdog watches stalls only; a~~ → routed to TODO_LIST Archive pass 2026-12-05 census-watchdog PSI alarm line row
   memory-storm early-warning line (PSI avg10 ≥ 20% → ALARM) would turn
   reboots from surprises into 10-minute evacuations.
9. ~~**Demo script self-review cadence**: the first committed version carried~~ verified 2026-12-05: lesson; both flaws were fixed before the real run (`a987774`)
   two fixable flaws (agg assumption, em dashes). A pre-commit self-check
   against the critical rules list would have caught both.

## f) UP TO 50 NEXT THINGS (ordered by impact; owner-gated marked)

Post-B mechanical (B exits ~20:33 — all staged, ~1 h total):

1. ~~Verify wrapper auto-gate PASS: `--manifest --expect-skip 228416`; math~~ verified 2026-12-05: gate PASS first try, 171,573 + 11 + 228,416 = 400,000; wave B attempt 5 completed 2026-11-15 20:05, pass-1 gate PASS first try, snapshot restore-verified (2026-11-21 20-28 report)
   171,584 + 228,416 = 400,000 exactly.
2. ~~Extract attempt-5 run id (stderr + run-id file) into the census.md~~ verified 2026-12-05: run `01M7EZJSEJKXNSPNEQ4401AE3S` is in the ledger and REPORT.md inventory
   ledger completion row.
3. ~~Verify auto-snapshot flowed: `tranco1m-b-complete-<ts>.tar.gz` + sha256~~ verified 2026-12-05: `tranco1m-b-complete-20261115-2005.tar.gz` + .sha256 present in reports/census/snapshots/ (ls 2026-12-05)
   sidecar in reports/census/snapshots/.
4. ~~Restore-verify B's snapshot (copy out, `PRAGMA integrity_check`,~~ verified 2026-12-05: restore-verified on a copy, replay byte-identical (2026-11-21 20-28 report)
   journal count, replay smoke on the COPY — never the live db).
5. ~~Check disk space before/after the snapshot (~100 MB scale).~~ verified 2026-12-05: no explicit record; 430 G free today (df 2026-12-05), snapshot ~100 MB scale — no issue
6. ~~Post-B bundle: census.md rows + TODO strikes + commit + push BOTH~~ verified 2026-12-05: ledger row + TODO update pushed (`55715e0` per the 2026-11-22 report), CI green
   remotes + CI green.
7. ~~Install H2 fixes via new inode (`install -m 755 /tmp/census-*.fixed`),~~ done at `45f1c7b`
   re-shellcheck, delete staged copies, commit.
8. ~~Run `scripts/demo-record.sh` (real 60-domain scan, cast + GIF).~~ done at `a987774`
9. ~~Review the GIF (frame timing, table truncation via head -40), then embed~~ → routed to ROADMAP Open questions README embed of the demo GIF — GIF eyeballed, four frames incl. the tail (2026-11-22 report §a7)
   `![](assets/demo.gif)` in README after the quickstart + commit (owner
   review question, §g3).
10. ~~`replay --audit-excluded` supersession audit — poisoned count must~~ verified 2026-12-05: baseline audit run: exactly 25 poisoned, byte-identical to the poisonfix input (2026-11-21 20-28 report); the 0-proof waits for poisonfix (routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass row)
    reconcile against the poisonfix input list.
11. ~~R2 refresh: final rank-band unknown-rate calibration from B's complete~~ verified 2026-12-05: rank-band recalibration landed in census.md and REPORT.md: unknowns flat 1.53/1.48/1.26/1.52%, NXDOMAIN rank-dependent (2026-11-22 report §a8)
    pass-1 data into census.md.
12. ~~Kith CRM handoff refresh: tier CSVs from B (downstream consumer law).~~ → routed to TODO_LIST Archive pass 2026-12-05 CRM / sales artifact refresh with wave-B numbers row
13. ~~Sales artifacts refresh (crm/docs/research + sales html) with final~~ → routed to TODO_LIST Archive pass 2026-12-05 CRM / sales artifact refresh with wave-B numbers row
    B numbers.
14. ~~Forensics lifecycle: /tmp wave-b archives die on reboot — copy the~~ NOT-DO: NOT-DO — the /tmp archives were lost to the tmp cleaner before anyone copied them (2026-11-21 20-28 report §c5); lesson recorded
    durable ones (pre-attempt5 jsonl archive) into reports/ (gitignored)
    or drop with a note.
15. ~~Verify CI on `dd72b05` (daemon commit; green expected, verify anyway).~~ verified 2026-12-05: not re-read individually; CI on the later handoff commit `c95507c` was green (2026-11-22 report §a1)
16. ~~Sweep github mirror sync after this report's push.~~ verified 2026-12-05: both remotes synced by 2026-11-22 (report §a14)

Wave C path (gated on §g2/§g3):
17. ~~Wave C go/no-go (owner).~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row
18. ~~If go: verify C manifest sha (b0317d71873a pinned in the ledger),~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row (launch mechanics are in the row)
fresh forwarder, PSI gate, launch fresh (no resume), w4/10s.
19. ~~If go: pre-position the C watchdog + poller + GDD_WARN_PCT from the~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row (launch mechanics are in the row)
recalibrated bands (item 11).
20. ~~poisonfix wave (tranco1m-a-poisonfix, 25 domains) — input staged since~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass row
2026-11-13; needs B single-flight-free + owner GO (8-ask #3).
21. ~~After poisonfix: re-run the supersession audit — poisoned must be 0~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass row
(C6 closure proof).

Structural fixes (post-B, non-owner or proposal-level):
22. ~~"scripts/census-relaunch.sh" ritual encoder (§e1).~~ → routed to TODO_LIST Operational scripts/census-relaunch.sh ritual encoder row
23. ~~PSI launch gate formalization in census-wave.sh (§e2, GDD_MIN_PSI).~~ → routed to TODO_LIST Operational PSI launch gate formalization row
24. ~~Wrapper env-coupling guard: TCP variant ↔ tcp preflight transport (§e3).~~ → routed to TODO_LIST Archive pass 2026-12-05 Wrapper env-coupling guard row
25. ~~Document the mid-run-death resume-target upgrade in census.md (§e6) —~~ → routed to TODO_LIST Archive pass 2026-12-05 Mid-run-death resume-target upgrade documentation row
do this BEFORE B exits, it is live-risk documentation.
26. ~~census-watchdog PSI alarm line (§e8).~~ → routed to TODO_LIST Archive pass 2026-12-05 census-watchdog PSI alarm line row
27. ~~`unbound.sh status` dig-probe fix (§e7).~~ done at `d28529c`
28. ~~NOTES.md backup ritual (§e5).~~ → routed to TODO_LIST Operational NOTES.md backup ritual row
29. ~~Anchor-regex lesson → crush-config references/lessons.md (commit there,~~ → routed to TODO_LIST Operational Anchor-regex measurement lesson row
not in-session).
30. ~~AGENTS.md: one line on the 07:48 refusal class + ritual-verbatim~~ → routed to TODO_LIST Archive pass 2026-12-05 Exit-code and ritual gotchas for AGENTS.md row — no ritual-verbatim line in AGENTS.md (rg 2026-12-05)
discipline (durable gotcha, not just a status-report artifact).

Owner-gated (surface, never execute without answers):
31. ~~§g1 skip-union implementation (scan CLI + scanstore semantics) —~~ → routed to TODO_LIST Census: Tranco top-1M Skip-union design prework row
THE doom-loop fix: any resume becomes ~30k ≈ 2.3 h, reboot-proof.
32. ~~§g2 pause-vs-push-through for the chain.~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row
33. ~~§g3 unattended chain pre-authorization (B → C → zone-ch?).~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row
34. ~~RulesetV2 freeze decision (8-ask #1).~~ → routed to TODO_LIST Census: Tranco top-1M Ruleset transition into the wave-C binary row — V2 shipped as `v2-2026-12-05`; the wave-C stamp is what remains
35. ~~www-strip policy slot (8-ask #4).~~ → routed to TODO_LIST Archive pass 2026-12-05 www-strip rescan slot in wave C row
36. ~~GPG signing setup (8-ask #5).~~ → routed to TODO_LIST Operational GPG signing setup row
37. ~~BuildFlow#56 pre-commit hook rebuild (8-ask #6).~~ → routed to TODO_LIST Operational BuildFlow#56 fleet fix row
38. ~~Nominet data request send (8-ask #7).~~ → routed to TODO_LIST Whole-TLD coverage .uk Nominet zone access row
39. ~~M365 surface + DKIM probe (8-ask #8).~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) M365 user-facing surface row
40. ~~Library audit re-audit trigger check (cmdguard/go-output drift — only~~ → routed to TODO_LIST Archive pass 2026-12-05 Library audit re-audit trigger check row — go.mod HAS changed since (pin bumps), so the skip clause does not apply
if the dep set changed; verify go.mod unchanged → skip).

Later census lanes:
41. ~~zone-ch launch prep executes per its census.md section (separate store,~~ → routed to TODO_LIST Whole-TLD coverage Scan zone-ch.txt row
6 × ~450k batches, throwaway-store pilot) — after C + poisonfix.
42. ~~zone-ch daily timer verification continues (04:37 in-repo proof).~~ → routed to TODO_LIST Operational gdd-crtsh.service failing nightly row — this is the crt.sh 04:37 timer; it has failed nightly since 2026-11-13 (upstream)
43. ~~DOMAIN_LANGUAGE.md: no changes needed this session (terms stable) —~~ verified 2026-12-05: no change needed — terms still stable after the V2 decision; the two missing incident terms are routed to TODO_LIST Archive pass 2026-12-05 DOMAIN_LANGUAGE attempt / superseded-pass terms row
re-check after any RulesetV2 decision.
44. ~~Post-census docs-health: archive the 02-05/02-18/02-46 report~~ → routed to TODO_LIST Documentation & process Archive ritual row
generation (R6.1), TODO hygiene re-run (R6.2).
45. ~~C8 closing report (R6 harvest input).~~ done at `4598464`

Hygiene:
46. ~~Delete /tmp staged H2 copies after install (item 7 cleanup).~~ NOT-DO: NOT-DO — the tmp cleaner deleted them first (2026-11-21 20-28 report §c5)
47. ~~Re-verify R4 demo output quality on the real run (item 9).~~ verified 2026-12-05: four frames incl. the tail eyeballed on the real run (2026-11-22 report §a7)
48. ~~asciinema cast trim if the recording captures dead time.~~ verified 2026-12-05: no trim needed — the shipped GIF is ~35 s, 855 frames (`a987774`)
49. ~~Beat cadence honesty: supervision beats are per-turn; wall-clock gaps~~ verified 2026-12-05: moot — attempt 5 completed unattended between sessions (2026-11-21 20-28 report)
are covered by the detached stack — document that in the next report's
machine-state line so future sessions don't re-derive it.
50. ~~Keep the doom-loop arithmetic on every report's front page until the~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row — only relevant if wave C launches
union fix lands: 3 reboots in ~17 h vs 12.9 h gate requirement.

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. ~~**§g1 — authorize the skip-union implementation?** Multi-run resume~~ → routed to TODO_LIST Census: Tranco top-1M Skip-union design prework row
   (`--resume` accepting a run-set/union) turns ANY mid-run death into a
   ~30k ≈ 2.3 h re-scan instead of up to 12.9 h, making the census
   reboot-proof at the scan-CLI + scanstore semantics level. It is exactly
   the change I will NOT make without your go (flagged in two reports
   already). If yes, I implement it post-B with the read-model round-trip
   tests green before any wave-C launch.
2. ~~**§g2/§g3 — auto-chain on B's gate PASS?** B exits ~20:33 CET. Without~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row
   an answer I will NOT launch wave C: I will verify gate + snapshot +
   restore-verify, record everything, and HOLD single-flight for your
   instruction. If you pre-authorize the chain, say how far (C only? C +
   poisonfix? C + zone-ch batch 1?).
3. ~~**§g3-R4 — public README embed without review?** The demo GIF renders~~ → routed to ROADMAP Open questions README embed of the demo GIF
   post-B into assets/ and its natural landing is the public README
   (quickstart section). Embedding is a public-facing change — do you want
   to eyeball the GIF first, or do I push the embed straight after a
   self-review?

---

~~Supervision continues until B exits (~20:33).~~ B exited 2026-11-15 20:05 with
the gate PASS (unattended). ~~Then waiting for instructions per this report's
§g.~~ Wave C + poisonfix still wait for the owner GO (TODO_LIST Wave C
GO/NO-GO row) — corrected 2026-12-05.
