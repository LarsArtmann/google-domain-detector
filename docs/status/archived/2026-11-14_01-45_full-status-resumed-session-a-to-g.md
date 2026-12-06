> **Live remainder:** every numbered item carries an inline verdict (2026-12-05 docs-health ANNOTATE pass: done-at / verified / Won't-implement / NOT-DO / routed); the routed remainders live in TODO_LIST "Census: Tranco top-1M", "Journal read path (go-cqrs-lite)", "Operational"; ROADMAP "Parked ideas". Wave B closed 2026-11-15 20:05; ruleset is `v2-2026-12-05` since 2026-12-05. Archived 2026-12-05.

# Full status (a–g): resumed session — reconciliation, staleness discovery, code rows, wave-B watch

**Session:** 2026-11-13 21:15 → 2026-11-14 01:45 CET (after the owner's
execute directive; the 21-15 resume report covers its first half, the
01-38 code-window report covers the middle; this is the comprehensive
a–g closeout of the whole arc). **HEAD at report time: `1e28325` + the
rename commit; both remotes synced.** Sibling session live throughout
(replay/audit lane, then the file-size split).

## a) FULLY DONE

1. ~~**Git reconciliation of concurrent-session landings** — reviewed~~ done at `467edec`, `f424ab6`
   ~~every daemon-swept commit line-by-line before pushing (go-codec~~
   ~~promotion, F005/F007 anchor move, AGENTS diet, cqrs-lint triage);~~
   ~~verified build/vet/tidy-zero-diff/scanstore tests; pushed both~~
   ~~remotes; CI watched green on my pushes.~~
2. ~~**`runs --format` with FULL run IDs** — the poisonfix-debt row closed:~~ done at `e3dbf4c`
   ~~registry-pinned full enum; data formats carry full IDs + raw fields,~~
   ~~human formats keep short IDs; 4 new tests.~~
3. ~~**Read-model staleness race root-caused and fixed** — folds live in~~ done at `0ac08dc`, `467edec`
   ~~projection workers, not dispatch (experiment-proven); `Open` +~~
   ~~immediate query deterministically saw an EMPTY ledger on an unfoldled~~
   ~~journal; `scanstore.WaitProjectionsSettled` (bounded, exhaustive,~~
   ~~static-error style) wired into runs/show/enrich; regression test~~
   ~~pins the unfoldled-journal round trip; `--resume` proven immune~~
   ~~(journal walk); AGENTS.md gotcha + library TODO row recorded.~~
4. ~~**Data-purity fix** — run-count footer leaked into csv/tsv; gated to~~ done at `e3dbf4c`
   ~~table/markdown in both the runs table and the supersession audit~~
   ~~table; purity tests pin both.~~
5. ~~**M365 fingerprints** — `mx_microsoft`/`spf_microsoft` evidence-only,~~ done at `5fab996`
   ~~verdict invariance pinned (Microsoft never upgrades Google verdicts),~~
   ~~SPF parsers deduplicated, Counts untouched (journal schema v1~~
   ~~mid-census), FEATURES.md updated.~~
6. ~~**FormatsForShape (E27) decided-closed** as superseded by the T22~~ done at `e3dbf4c`
   ~~registry pin (explicit product contract beats auto-generation that~~
   ~~would include bystander formats).~~
7. ~~**TXT truncation row struck** — was closed-with-evidence since the~~ done at `b6f79c6`
   ~~00-03 session (cloudflare.com 2,539-byte TXT parses cleanly; class =~~
   ~~resolver distress), strike just missing.~~
8. ~~**Describe-battery eyeball** — struck with evidence (all commands and~~ done at `9bf1adb`
   ~~flags current).~~
9. ~~**TODO_LIST + AGENTS.md truth pass** — strikes for every row this~~ done at `e3dbf4c`, `f424ab6`
   ~~window completed, staleness law recorded, library request row added;~~
   ~~all five docs-gates green after each docs pass.~~
10. ~~**Status reports written + indexed + pushed** (21-15, 01-38, this~~ done at `64d1ab2`, `1e28325`
    ~~one) — including fixing my own 02-15 filename lie (estimated time~~
    ~~instead of `date`; renamed to the verified 01-38).~~

## b) PARTIALLY DONE

1. ~~**Wave B attempt 2** — 115,791 scanned at the 01:23 poll (~3.7/s~~ done — wave B closed 2026-11-15 20:05 (attempt 5, after three host reboots); pass-1 gate PASS, snapshot restore-verified
   ~~sustained, ~38% of ~304k), jsonl at 119k+ lines, runner alive 8h+,~~
   ~~**0 watchdog alarms**. Poller cadence exact (30-min lines; my earlier~~
   ~~"lagging" read was my own clock error). ETA ~15:00-16:00 today;~~
   ~~wrapper auto-gates with `--expect-skip 96215`.~~
2. ~~**Sibling session's lanes in flight** — `--audit-excluded` wave names~~ done at `07be69c`
   ~~(replay.go mid-refactor: the branch's CI red is exactly their 2 WIP~~
   ~~lint findings) and the file-size split (cli_test.go → focused~~
   ~~cli_*_test.go files appearing, plus ranges/render/scan test splits~~
   ~~staged). Both land under their hand; branch greens when they finish.~~
3. ~~**Census chain** — B → gate → wave C → poisonfix-25 → T15-final →~~ done — wave B closed 2026-11-15 (gate PASS, snapshot verified); the rest of the chain waits on the wave-C owner GO
   ~~closing report: only B is running; everything else correctly sequenced~~
   ~~behind the single-flight law.~~

## c) NOT STARTED (blocked or deliberately sequenced)

Post-B rows (T14 loop, wave C launch, poisonfix-25 correction, closure
audit, T15 final distribution, rank-band calibration, TCP contention
measurement, zone-ch scan — all single-flight-gated); owner rows
(www-strip policy, GPG signing, Nominet email); asciinema demo; audit
upkeep remainders (libs index render proof, go-cqrs-lite verdict
re-audit); enrichment join / dedup-by-registrant (post-census ideas).

## d) TOTALLY FUCKED UP

**Nothing shipped broken; four owned process misses:**

1. ~~**Report filename written from an estimated clock** (02-15 vs actual~~ done — historical incident, fixed within minutes by 64d1ab2; no open work
   ~~01:38) — a `date` call is the ritual's first step and I skipped it~~
   ~~when writing that report; caught and fixed by rename within minutes,~~
   ~~but the commit churn was avoidable.~~
2. ~~**`buildflow format` ran repo-wide** and reformatted the sibling's~~ done — historical incident, content-neutral; no open work
   ~~in-flight files alongside mine — content-neutral but I should have~~
   ~~scoped formatting to my files only in a live-shared tree.~~
3. ~~**The throwaway experiment file sat in the repo ~40 min** and broke a~~ done — historical incident, file deleted before any commit; no open work
   ~~`-race` suite run (its loop pins the pre-fix race by design) before I~~
   ~~deleted it — throwaway experiments belong in /tmp or get deleted~~
   ~~immediately after their conclusion is recorded.~~
4. ~~**A sloppy import-block edit** mangled runs.go mid-flight (caught by~~ done — historical incident, caught by build before any commit; no open work
   ~~build in two edits, before any commit) — edit-sediment from trying to~~
   ~~fix lint findings with targeted string matches instead of one clean~~
   ~~rewrite.~~

## e) WHAT WE SHOULD IMPROVE

1. ~~**`date` before every artifact named after time** — the one hard rule~~ done — practice adopted; later reports carry verified timestamps (03-18, 08-xx, 14-37)
   ~~I broke; filenames are forever, estimates are not timestamps.~~
2. ~~**Lane fences between live sessions** — worked this time (I backed~~ **NOT-DO — declined, unproven process idea; the report-header lane/red-attribution notes are the adopted pattern (see §f37).**
   ~~off replay/audit on sight; the sibling extended my audit test instead~~
   ~~of colliding), but it depended on reading their diffs char-by-char;~~
   ~~a one-line lane claim per session would make it mechanical.~~
3. ~~**Scoped formatters in shared trees** — `buildflow format` is~~ done — practice recorded here and in the 02-46 report (§e2 batch external mutators); no code work
   ~~repo-wide by design; in a live-shared tree, run formatters per-file.~~
4. ~~**CI red mid-window under concurrent sessions** — my pushes improved~~ **NOT-DO — same decision as §e2; the report-header red-attribution note is the standing pattern.**
   ~~the finding count each time, but a "their-lane-red" note in each~~
   ~~report (done here) should become the standing pattern so red CI is~~
   ~~attributable at a glance.~~
5. ~~**The projection-staleness fix is interim by design** — the library~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) projectionhost settled/catch-up API row
6. ~~**Edit-tool hygiene under lint-fix churn** — prefer one `write` of a~~ done — practice recorded; no open work
   ~~small function over three escalating string matches (miss #4).~~

## f) UP TO 50 THINGS TO GET DONE NEXT

**Census critical path (single-flight, in order):**

1. ~~Wave B completion ~15:00-16:00 → automatic gate PASS check~~ done — wave B closed 2026-11-15 20:05; auto-gate PASS on the first try (run 01M7EZJSEJKXNSPNEQ4401AE3S)
   ~~(`--expect-skip 96215`).~~
2. ~~On gate FAIL: T14 cleanup loop + `census-gate.sh --manifest` reconcile.~~ **NOT-DO — wave B's gate PASSed, no cleanup loop was needed (T14 stays armed in TODO_LIST for future waves).**
3. ~~Launch wave C (`tranco1m-c`, fresh pass, gdd-20261113b, w4/10s, 5354,~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row
4. ~~Attach a fresh watchdog to wave C.~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row
5. ~~Verify at least one auto-snapshot landed in reports/census/snapshots/~~ done — tranco1m-b-complete-20261115-2005.tar.gz + .sha256 in reports/census/snapshots/, restore-verified 2026-11-15
   ~~post-B.~~
6. ~~Poisonfix-25 correction pass (`tranco1m-a-poisonfix.txt`) after C.~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass row
7. ~~Closure proof: `replay --audit-excluded <4 run IDs>` reports 0.~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass row
8. ~~T15 final whole-census distribution (pin the replay command).~~ → routed to TODO_LIST Census: Tranco top-1M T15 Census report row
9. ~~Closing status report + index + push.~~ done — wave-B closing report written 2026-11-21 20:28 (archived); the final census closeout rides wave C
10. ~~Verify crt.sh timer run (~04:37-05:00) lands in-repo with the~~ done at `3a76e78`
    ~~plausibility guard accepting ≥100k .de rows.~~
11. ~~Watch CI on each pushed HEAD through the chain (release law).~~ done — CI red streak fixed and green on every pushed HEAD (03-18 report §a1); release law held since

**Code work (unblocked; mind sibling lanes):**
12. ~~Branch green when the sibling's wave-names + file-split land —~~ done — wave-names smoke on a real census.db snapshot passed, branch green (03-18 report §a5; fix 07be69c)
~~then verify `--audit-excluded wave:NAME` end-to-end on the real~~
~~journal.~~
13. ~~Review the sibling's file-split for the 350-line gate (9 files →~~ done — file-size debt zero — all 9 oversized files split, file-size-check 0 findings
~~focused files; their split-in-progress already shows the pattern).~~
14. ~~Library: go-cqrs-lite `projectionhost` settled-API (post-census~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) projectionhost settled/catch-up API row
15. ~~io-history-ratchet `--profile-io` investigation (56 files vs median 10).~~ done — investigation closed — expected behavior, not a defect
16. ~~`incoming/outgoing-num-tcp` contention measurement post-B → NOTES.md.~~ done at `ba8017b`
17. ~~Poller rank-band unknown-rate expectations calibrated on wave B's~~ done — rank-band calibration done from live wave-B pass-1 data (03-18 report §a15) and re-shot post-B (a987774)
~~pass-1 (~2.8% band vs A's 1.53%) + bound the "none" share per band.~~
18. ~~Audit upkeep: docs/review/libs index render proof.~~ done — 2026-11-14 (03-18 report §a13): libs index render proof re-shot, 22/22 links resolve
19. ~~Audit upkeep: go-cqrs-lite/cqrs-htmx verdict re-audit (event-store~~ done — 2026-11-14 (03-18 report §a13): go-cqrs-lite re-audited, pins latest; cqrs-htmx exclusion still correct
   ~~work may have flipped premises).~~
~~20. STACK.md row for go-codec as a declared direct dependency.~~ done — the STACK.md go-codec row landed (stack table + the 2026-11-13 declared-direct-dependency decision line; swept commit 1dbf7ce)
21. ~~CHANGELOG Unreleased coherence check before the next tag.~~ → routed to TODO_LIST Web UI (`serve`) follow-ups Decide + cut the next release tag row (CHANGELOG re-checked 2026-12-05: entries for serve, enrich, max-runtime, wave, demo, census waves A/B added)
22. ~~Full `-race` suite once on the settled HEAD (one lane at a time).~~ done — full -race ./... green on the settled HEAD 2026-11-14 (03-18 report §a7)
23. ~~asciinema demo / GIF for the README (E20).~~ done at `a987774`, `ba21f99`
24. ~~`pgrep -f 'gdd[^ ]* scan'` = exactly ONE scan through C + poisonfix~~ done — single-flight held to the end of wave B (exactly one scan at every check); law lives in TODO_LIST census section
~~(single-flight law enforcement between waves).~~

**Zone-data track:**

**Owner decisions:**
25. ~~Scan `zone-ch.txt` (2,660,632 apexes) when Tranco frees the~~ → routed to TODO_LIST Whole-TLD coverage Scan zone-ch.txt row
26. ~~Nominet .uk email — OWNER (draft ready).~~ → routed to TODO_LIST Whole-TLD coverage .uk Nominet zone access row
27. ~~.de daily crt.sh fallback continues (row 10 verifies the timer).~~ → routed to TODO_LIST Operational gdd-crtsh.service failing nightly row
28. ~~www-strip policy (26 wave-A inputs like www.edu.cn).~~ **NOT-DO — SUPERSEDED: policy decided 2026-11-12 (docs/census.md: normalize and scan); only the rescan slot went to the owner package as ask #4.**

**Post-census ideas (parked):**

**Hygiene / process:**
29. ~~GPG signing policy for agent commits.~~ → routed to TODO_LIST Operational GPG signing setup row
30. ~~Attended vs auto-chained wave-C launch (open since 21-15 §g).~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO row
31. ~~Enrichment join (imprint/contact crawl or master-data cross-ref).~~ → routed to ROADMAP Parked ideas Enrichment join + Dedup by registrant
32. ~~Dedup by registrant/organization (needs zone/WHOIS data).~~ → routed to ROADMAP Parked ideas Enrichment join + Dedup by registrant
33. ~~Kith CRM delta rescans: retire the CRM diff logic in favor of~~ → routed to ROADMAP Parked ideas Kith CRM delta retirement (repo: crm)
34. ~~Another docs-health HARVEST cycle over TODO_LIST (90+ [x] rows).~~ done — TODO_LIST rebuilt 2026-11-14 02:46 (538 to 123 lines) and again 2026-12-05; audit_max ratchet row open
35. ~~Quiet/fix the stale LSP golangci diagnostics (IDE noise vs 0-issue~~ done — stale LSP diagnostics resolved (03-18 report §a9, 3a76e78)
~~truth).~~
36. ~~Keep census-wave.sh's inode-safety law documented for every future~~ done — documented: AGENTS.md inode entry + docs/census.md wedge note
~~mid-run edit (new-inode installs only).~~
~~37. Consider a session-start lane-claim convention for concurrent~~ **Won't implement — declined — unproven process idea; the report-header lane/red-attribution notes (§e4) are the adopted pattern.**
agent sessions (see §e2).
38. ~~Docs: document jsonl-growth as the primary wave-liveness signal,~~ done — documented — 03-18 report §b1 cites the documented liveness hierarchy in docs/census.md
~~poller lines as secondary (see §e4 / 01-38 §e6).~~
39. ~~After the sibling's split lands: re-check `golangci-lint run` = 0~~ done — golangci-lint 0 issues after the splits (03-18 report §a8)
~~across all packages (lint gates travel with moved code).~~
40. ~~Keep CHANGELOG current for the runs-format + staleness-fix features~~ done — CHANGELOG Unreleased carries runs --format and the staleness fix (logged by the 02-46 docs-health pass, bdce71b)
~~(user-facing surface changed this window).~~

## g) QUESTIONS I CANNOT FIGURE OUT MYSELF

1. ~~**Overnight autonomy for the census chain:** wave B gates ~15:00-16:00~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass row
2. ~~**www-strip policy** (26 wave-A inputs like `www.edu.cn`): skip as~~ **NOT-DO — SUPERSEDED: decided 2026-11-12 in docs/census.md: normalize to the bare public suffix and scan.**
   ~~malformed, or normalize to the bare public suffix and scan?~~
3. ~~**Sibling-session cadence:** the replay/audit + file-split lanes are~~ **NOT-DO — SUPERSEDED: moot; both 2026-11-14 sessions closed (02-05 and 02-46 reports).**
   ~~theirs and in flight — should I take the NEXT unblocked rows~~
   ~~(asciinema, audit-upkeep, STACK.md/CHANGELOG hygiene) while they~~
   ~~finish, or hold off code-adjacent lanes entirely until their session~~
   ~~ends to keep the tree single-writer?~~
