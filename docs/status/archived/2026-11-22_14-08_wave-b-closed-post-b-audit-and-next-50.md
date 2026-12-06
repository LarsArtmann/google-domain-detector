> **Live remainder:** every numbered item carries an inline verdict (2026-12-05 docs-health ANNOTATE pass: done-at / verified / Won't-implement / NOT-DO / routed); the routed remainders live in TODO_LIST "Census: Tranco top-1M", "Whole-TLD coverage", "Journal read path (go-cqrs-lite)", "Operational", "Documentation & process", "Archive pass 2026-12-05"; ROADMAP "Open questions". Wave B closed 2026-11-15 20:05; ruleset is `v2-2026-12-05` since 2026-12-05. Archived 2026-12-05.

# Wave B closed + post-B bundle: comprehensive audit, next-50, and questions (2026-11-22 14-08)

Resumed from the 2026-11-15 14-37 handoff (report-then-WAIT directive).
Found wave B attempt 5 COMPLETE between sessions; executed the full
post-B bundle. This report is the a-g status the owner asked for,
including the self-audit (what was forgotten, what could be better).

## a) FULLY DONE (this session, all verified)

1. ~~**CI on the handoff commit `c95507c` confirmed GREEN** (push run +~~ verified — historical verification record (CI green on `c95507c`); no open action (2026-12-05)
   scheduled Soak runs) — the handoff's step 2.
2. ~~**Wave B exit evidence verified line-by-line**: wrapper logged~~ historical verification record (wave B exit evidence, run `01M7EZJSEJKXNSPNEQ4401AE3S`); carried in docs/census.md's wave ledger
   `pass-1 gate PASS — wave tranco1m-b done (no cleanup needed)`
   20:05:04; stderr summary `171573 domains: workspace certain 28,020 /
   likely 7,818, gcp 2,269, errors 7,063 (nxdomain 4,604, timeout
   1,970, servfail 489)`; run-id file = `01M7EZJSEJKXNSPNEQ4401AE3S` =
   the journaled run; workload arithmetic closes exactly (171,573
   scanned + 11 unparseable inputs + 228,416 resume-skipped = 400,000).
3. ~~**Snapshot restore-verified on a COPY** (production db untouched):~~ verified — historical record; the restore-verify on the COPY is in docs/census.md's wave-B ledger row
   sha256 sidecar OK (repo-root-relative path gotcha handled),
   PRAGMA integrity_check ok, 866,931 journal events in
   meta_stream_log + 503,542 projection rows, and `replay --run
   01M7EZJSEJKXNSPNEQ4401AE3S` from the COPY reproduced the live
   stderr summary byte-identically — the journal-alone report is
   proven.
4. ~~**census.md wave ledger row** flipped to~~ done at `55715e0`
   `**done 2026-11-15 20:05 (attempt 5, pass-1 gate PASS first try)**`
   with the full completion narrative; **TODO_LIST T12–T13 row**
   updated (B DONE, C gated on owner GO); both swept into `55715e0`.
5. ~~**docs-gates repaired to green**: the last unharvested audit-all~~ historical record; docs-gates green was re-established on every later pass
   item (2026-11-11 report's "Census journal snapshot routine") got the
   honest done-at annotation + `fresh:skip` marker (its tokens are all
   DF-generic — unharvestable by construction). All four gates green.
6. ~~**H2 dead-wiring fixes INSTALLED and live-verified** (`45f1c7b`):~~ done at `45f1c7b`
   census-wave.sh's unused `GDD_CLEANUP_BAR_PCT` variable deleted
   (census-cleanup.sh reads the env itself); census-gate.sh's jsonl
   branch dropped the never-consumed 7th `errors` field (read + printf
   now match the stderr branch's 6-field shape). Verified with
   shellcheck + bash -n + LIVE smokes: the gate re-run on wave B's real
   stderr reproduces the completion verdict (unknown 1.43% vs 2%
   budget, coverage PASS), and a synthetic jsonl parses per-kind counts
   exactly. The /tmp-staged copies from the handoff were eaten by the
   tmp cleaner — re-derived from the documented spec, same fixes.
7. ~~**R4 demo shipped** (`a987774`): scripts/demo-record.sh now runs~~ done at `a987774`
   end-to-end. Two real defects found and fixed on its first-ever run:
   (a) `asciinema rec <<heredoc` hangs forever on non-tty parents (the
   heredoc feeds asciinema's stdin relay, not the child shell) —
   reworked to a file-fed session via `--command "bash --noprofile
   --norc …"`; (b) vhs `Set Shell` accepts NO arguments (parser:
   "Invalid command: -"). Polished tape: cd into the work dir +
   relative commands (no /tmp paths on screen), self-contained
   `demo-gif.db` (GIF shows exactly 1 run), 1600x900, ~35 s, 855
   frames. Eyeballed four frames incl. the tail: live verdict-colored
   scan, runs table, show table, replay section all render correctly.
   assets/demo.gif committed (1.1 MB).
8. ~~**R2 rank-band recalibration** (census.md + REPORT.md): error~~ verified — recorded in docs/census.md "Rank-band recalibration from wave B's final pass-1 (R2, 2026-11-17)"
   classes split by RANK from the final pass-1 jsonl (input order):
   unknowns are FLAT across the four 50k bands (1.53 / 1.48 / 1.26 /
   1.52%) — the mid-pass poller's declining trend was a forwarder-
   warmup transient, NOT rank structure; the global 2% D3 budget needs
   no per-band tightening. NXDOMAIN is strongly rank-dependent (0.65 →
   6.02%). Band totals reconcile with the gate exactly (ws 35,838, gcp
   2,269, nx 4,604, unknown 2,459).
9. ~~**C6 baseline supersession audit** (read-only journal walk): exactly~~ recorded in the TODO_LIST T11-poisonfix row (25 domains, c4 10 + c5 15)
   **25 poisoned** (c4 10 + c5 15, pilot/soak 0) and the findings'
   domain set is byte-identical (diff-verified) to
   `reports/census/waves/tranco1m-a-poisonfix.txt` — the T11 input is
   current and the closure command is staged.
10. ~~**T15 report updated** (reports/census/REPORT.md, gitignored by~~ verified — reports/census/REPORT.md is gitignored; the TODO_LIST T15 row is still [~] for the final section
    design): run inventory completed with FULL ULIDs for all four
    wave-B attempts (recovered from meta_map), wave tallies flipped to
    CLOSED, rank-band distribution table + calibration read added.
11. ~~**C8 closing report written, indexed, pushed** (`4598464`); status~~ done at `4598464`
    README gained the 2026-11-21_20-28 row.
12. ~~**FEATURES.md refreshed** (`4f702a5`): wave B → complete with~~ done at `4f702a5`
    verified numbers; demo recorder → FULLY_FUNCTIONAL ops tooling;
    GIF embed → PLANNED (owner-gated); last-refreshed stamp updated.
13. ~~**Every daemon bundle inspected** (9 auto-commits this session):~~ historical inspection record; no open action
    all benign sweeps of my own in-flight edits; `afd0fd3` (the last
    uninspected one) verified = an earlier FEATURES.md state. Two
    junk-message bundles of purely-my-own files were message-amended
    per the mixed-commit policy (unpushed, byte-identical tree).
14. ~~**CI green on every pushed commit** incl. the final HEAD `4f702a5`;~~ verified — historical record (both remotes synced at `4f702a5`)
    both remotes (Forgejo origin + github mirror) synced — github had
    drifted 4 commits behind and was caught up.

## b) PARTIALLY DONE

1. ~~**T15 census report** — skeleton + wave A/B sections + wave-B~~ → routed to TODO_LIST Census: Tranco top-1M T15 Census report (final whole-census distribution waits for wave C + poisonfix)
   distribution table exist; the FINAL whole-census distribution needs
   wave C + poisonfix closed.
2. ~~**C6 closure proof** — baseline (25 poisoned) is proven and the~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass (closure proof runs after poisonfix)
   input is byte-verified; the "= 0 poisoned" proof requires poisonfix
   to RUN first.
3. ~~**R4 demo** — recorder + GIF fully done and verified; the README~~ → routed to ROADMAP Open questions README embed of the demo GIF
   embed (the actual user-visible outcome) is held on §g3.
4. ~~**T12–T13** — B done; wave C untouched (owner-gated).~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO (T12-T13 row stays [~] until C closes)
5. ~~**docs-gates freshness for THIS report** — the §f list below routes~~ harvested: the §f items live as TODO_LIST/ROADMAP rows (verified 2026-12-05)
   new items into TODO_LIST in the same push (the 14-37 precedent);
   until that lands, this report is not yet gate-clean.
6. ~~**Host clock sanity** — observed date jumps across turn gaps~~ → routed to TODO_LIST Operational Host clock/NTP check
   (Nov 17 → 21 → 22) and metadata.yaml writing future timestamps;
   noted, NOT diagnosed (out of session scope, flagged in §e/§f).

## c) NOT STARTED (correctly gated, zero drift)

1. ~~Wave C launch (owner GO + forwarder restart ritual — unbound-tcp is~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO
   DOWN since B's exit).
2. ~~Poisonfix execution (owner GO; input ready).~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass
3. ~~RulesetV2 stamp (owner decision package ready; MUST precede wave C's~~ → routed to TODO_LIST Census: Tranco top-1M Ruleset transition into the wave-C binary — `classify.CurrentRuleset` is `v2-2026-12-05` since 2026-12-05; only the wave-C PROVENANCE stamp is still open
   binary build).
4. ~~README GIF embed (§g3).~~ → routed to ROADMAP Open questions README embed of the demo GIF
5. ~~Multi-run skip-union (§g1) — design not started, only justified.~~ → routed to TODO_LIST Census: Tranco top-1M Skip-union design prework
6. ~~zone-ch batch 1 (prep done 2026-11-14; slot is post-C).~~ → routed to TODO_LIST Whole-TLD coverage Scan `zone-ch.txt` (6 batches, post-C slot)
7. ~~Nominet .uk send + MiTek verification (owner action).~~ → routed to TODO_LIST Whole-TLD coverage .uk Nominet zone access
8. ~~GPG signing setup (owner, 8-ask #5).~~ → routed to TODO_LIST Operational GPG signing setup
9. ~~BuildFlow#56 fleet fix (owner approval gate).~~ → routed to TODO_LIST Operational BuildFlow#56 fleet fix
10. ~~projectionhost settled-API issue FILING (draft ready; library work~~ verified — FILED: go-cqrs-lite#136 (2026-11-14, boot-side half) and #164 (2026-11-29); tracking rows in TODO_LIST "Journal read path (go-cqrs-lite)"
    post-census).
11. ~~The 14-37 §f operational backlog: PSI gate formalization in the~~ → routed to TODO_LIST Operational PSI launch gate formalization (+ census-relaunch.sh encoder and NOTES.md backup ritual rows)
    wrapper, census-relaunch.sh encoder, NOTES.md backup ritual — all
    still open TODO rows, untouched this session (deliberately: they
    are bash-script changes and the census scripts were frozen until
    B's exit; after B's exit the session went to verification + demo).

## d) TOTALLY FUCKED UP (owned, with root causes)

1. ~~**The demo-session generator edit fumble** — the worst of the~~ verified — incident record, no open action; the lesson (whole-block rewrites in quoting contexts) is noted in §e10
   session. I hand-edited a heredoc-quoting context I had not fully
   modeled: first edit landed a stray `end` line and mixed escaped/
   unescaped forms; then I mis-analyzed my OWN backslash algebra twice
   (once concluding garbage that was actually fine, once "fixing" into
   a design that needed ANOTHER rework). Cost: the demo pipeline ran 4
   times (~3 min each: go build + 60-domain scan + nix fetches + vhs
   render), two runs wasted. Root cause: incremental `multiedit` on a
   quoting puzzle instead of rewriting the whole generator block with
   `write` from a clean model. Lesson: quoting-context edits get
   whole-block rewrites, and the analysis happens BEFORE the tool call.
2. ~~**Stale-read edit refusals, twice** — tried to `edit` census.md and~~ verified — incident record, no open action
   the status README without a fresh in-session read after turn gaps;
   the tool refused (correctly). Cost: two wasted calls. This is a
   repeat of a handoff-documented failure class ("always fresh-view
   before edit after gaps") — I knew it and still did it.
3. ~~**Gate smoke-test invocation error** — passed `--manifest` AFTER~~ incident record; the parser hazard it exposed is routed under §f24
   the file positional; the parser breaks at the first non-flag and
   read `--manifest` as the budget (awk coerced it to 0.00% → spurious
   FAIL). Diagnosed from the parser source within one step, re-ran
   wrapper-exact: PASS. But the initial confusion produced a false
   "the gate is broken" moment; a calmer operator reads the parser
   FIRST. Also: this failure mode is a REAL UX bug in the gate (flags
   after the file silently corrupt the budget) — item 1 of §f.
4. ~~**Band-stat off-by-one** — first awk extraction used +15 for a~~ verified — incident record, no open action
   14-char prefix; produced "nx=0 in every band" (impossible vs the
   summary). Self-caught because totals matched while kinds didn't.
   Cost: one wasted 61 MB scan of the jsonl. Lesson: derive substring
   offsets from the literal prefix length, not by eye.
5. ~~**/tmp as a staging area, twice burned** — the handoff's staged H2~~ verified — incident record; the staging law is in AGENTS.md ("the worktree, never /tmp"), see §f29
   fixes, the docs-gates log, and my built audit binary were all eaten
   by the tmp cleaner between sessions. I re-derived/rebuilt cleanly,
   but the handoff→resume chain lost its artifacts AGAIN (the same
   class the 14-37 report already flagged). The law should be: staged
   fixes live in the repo worktree (untracked or branch), never /tmp.
6. ~~**Missed inspection window on `afd0fd3`** — the mixed-commit policy~~ incident record, no open action
   says inspect every daemon bundle; I noticed the commit in the log
   but only verified its content at report time (it's benign: an
   earlier FEATURES.md state). Nothing was at risk (CI green, content
   mine), but the verification was late, not eager.
7. ~~**Minor**: the 14-37 handoff's /tmp forensics archives (61 MB jsonl~~ verified — incident record, no open action (journal is truth)
   etc.) are certainly tmp-cleaner-gone by now — I never checked or
   explicitly declared them disposable. No data loss (journal is
   truth), but the handoff artifact chain silently rotted.

## e) WHAT WE SHOULD IMPROVE (systemic, from this session)

1. ~~**Gate arg-parsing robustness**: census-gate.sh `break` fires on the~~ → routed to TODO_LIST Operational census-gate.sh arg-parser hardening
   first non-flag, so flags placed after the file positional are read
   as positionals (`--manifest` becomes the budget → 0.00%). Fix: keep
   parsing flags until `--`, or error loudly on a post-file flag.
   The wrapper's invocation order is the only safe one today.
2. ~~**Staging law**: patches staged for later install go in the repo~~ verified — recorded in AGENTS.md gotchas (staged fixes live in the worktree, never /tmp), checked 2026-12-05
   (untracked file or a branch), never /tmp — the tmp cleaner has now
   eaten staged work in two consecutive sessions.
3. ~~**Handoff artifact decay**: every handoff that references /tmp~~ → routed to TODO_LIST Archive pass 2026-12-05 Handoff artifacts referenced in /tmp: copy into reports/ or declare disposable
   should either copy artifacts into `reports/` (gitignored side) or
   declare them disposable in writing.
4. ~~**Demo tape determinism**: `Sleep 25s` assumes the scan completes~~ → routed to TODO_LIST Operational Demo tape poll-for-completion
   in 25 s; the correct pattern is poll-for-completion (grep the
   progress footer) so GIF timing survives resolver slowness.
5. ~~**GIF churn policy**: each re-record adds ~1.1 MB to git history;~~ → routed to TODO_LIST Archive pass 2026-12-05 GIF churn policy (re-record only on meaningful CLI changes; squash history at release tags)
   re-record only on meaningful CLI changes, consider squashing
   assets/ history at release tags.
6. ~~**Clock hygiene**: metadata timestamps writing future values + date~~ → routed to TODO_LIST Operational Host clock/NTP check
   jumps across sessions → host NTP/timesyncd deserves a check before
   the next provenance-sensitive run (binary stamps, snapshot names).
7. ~~**Manifest hygiene decision**: wave B's manifest had 11 unparseable~~ → routed to TODO_LIST Operational Manifest hygiene (11 unparseable entries)
   entries (`_wildcard_.net.ph` et al.) — permanently unscanned, gate-
   accepted. Decide: sanitize the manifest for future waves (provenance
   sha changes) vs keep byte-immutable lists and carry the hole.
8. ~~**Snapshot ritual is proven twice now** (20261113 + 20261115 both~~ → routed to TODO_LIST Operational Snapshot restore-verify as a NAMED census.md exit step
   restore-verified) — promote it from report prose to a named step in
   census.md's exit checklist so it never depends on operator memory.
9. ~~**R2 knowledge should tune the poller**: steady-state unknown is~~ → routed to TODO_LIST Archive pass 2026-12-05 Wrapper poller note: steady-state unknown ~1.5% at the GDD_WARN_PCT site
   ~1.3–1.5%; GDD_WARN_PCT=2 fires only on genuine degradation —
   document that expectation in the wrapper (no code change needed).
10. ~~**Quoting-context edits**: whole-block `write` rewrites beat~~ verified — lesson recorded here; no open action
    incremental multiedit when backslash/heredoc escaping is involved.

## f) NEXT 50 (ordered: census chain first, then tooling, then fleet)

**Census chain (1–12):**

1. ~~Owner: Wave C GO/NO-GO + chain composition (C only / C + poisonfix /~~ → routed to ROADMAP Open questions Wave C GO/NO-GO
   C + zone-ch batch 1).
2. ~~Owner: RulesetV2 stamp GO — MUST land before wave C's binary build.~~ → routed to TODO_LIST Census: Tranco top-1M Ruleset transition into the wave-C binary (ruleset is already `v2-2026-12-05`)
3. ~~Restart forwarder ritual + dig +tcp probe (5354) before any launch.~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO (launch mechanics in that row)
4. ~~Launch wave C via census-wave.sh (explicit resume discipline:~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO (launch mechanics in that row)
   fresh wave, no `--resume latest`), PSI gate first.
5. ~~Wave C exit: gate + snapshot + restore-verify on a copy (ritual).~~ → routed to TODO_LIST Census: Tranco top-1M Wave C GO/NO-GO (launch mechanics in that row)
6. ~~Owner: T11 poisonfix-25 GO (input byte-verified; command staged).~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass
7. ~~Poisonfix execution + pilot-gate on the 25-domain manifest.~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass
8. ~~Poisonfix closure proof: `replay --audit-excluded <4 IDs>` → 0.~~ → routed to TODO_LIST Census: Tranco top-1M T11-poisonfix Correction pass (closure proof)
9. ~~T15 final whole-census distribution section (after C + poisonfix).~~ → routed to TODO_LIST Census: Tranco top-1M T15 Census report
10. ~~R2 follow-up: compute wave-B TLD breakdown (.de/.ch/.uk/.co …)~~ → routed to TODO_LIST Operational T15 TLD + M365 breakdown columns
    from the rank-ordered jsonl for the final report.
11. ~~R2 follow-up: M365-class count from wave-B evidence for the final~~ → routed to TODO_LIST Operational T15 TLD + M365 breakdown columns
    report (fingerprints are evidence-only today).
12. ~~Whole-census closing report (C8 equivalent for the full census).~~ → routed to TODO_LIST Census: Tranco top-1M T15 Census report (final report; the chain order names "closing report")

**Owner asks (13–19):**
13. ~~Owner: §g1 multi-run skip-union authorization.~~ → routed to TODO_LIST Census: Tranco top-1M Skip-union design prework
14. ~~Prework (if §g1 likely): skip-union design note (journal-side union~~ → routed to TODO_LIST Census: Tranco top-1M Skip-union design prework
of N runs' observed streams; resume CLI shape).
15. ~~Owner: README GIF embed decision (§g3).~~ → routed to ROADMAP Open questions README embed of the demo GIF
16. ~~Owner: Nominet .uk email send + MiTek ID verification.~~ → routed to TODO_LIST Whole-TLD coverage .uk Nominet zone access
17. ~~Owner: GPG signing setup decision (8-ask #5).~~ → routed to TODO_LIST Operational GPG signing setup
18. ~~Owner: BuildFlow#56 fleet fix approval (pre-commit hook rebuild).~~ → routed to TODO_LIST Operational BuildFlow#56 fleet fix
19. ~~Owner: M365 surface decision (post-census per the 02-18 package).~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) M365 user-facing surface

**Zone/TLD work (20–23):**
20. ~~Verify the crt.sh daily timer's in-repo landing (the 04:37 fire —~~ verified — answered: the timer fires nightly (in-repo scripts not defective); the unit fails on crt.sh upstream — TODO_LIST Operational row "gdd-crtsh.service failing nightly"
provenance fix was pending "next 04:37"; check it stuck).
21. ~~zone-ch batch 1 launch (post-C slot; prep done, re-verify manifest~~ → routed to TODO_LIST Whole-TLD coverage Scan `zone-ch.txt`
sha before launch).
22. ~~zone-ch batches 2–6 scheduling (~8 days total).~~ → routed to TODO_LIST Whole-TLD coverage Scan `zone-ch.txt` (6 x 450k batches)
23. ~~.uk scan setup once Files.com credentials arrive.~~ → routed to TODO_LIST Whole-TLD coverage .uk Nominet zone access

**Tooling/code (24–33):**
24. ~~census-gate.sh: harden arg parsing (flags-after-positional hazard~~ → routed to TODO_LIST Operational census-gate.sh arg-parser hardening
found live this session) + a pinning test.
25. ~~PSI launch gate formalization in census-wave.sh (14-37 §e2 row).~~ → routed to TODO_LIST Operational PSI launch gate formalization
26. ~~scripts/census-relaunch.sh ritual encoder (14-37 §e3 row) —~~ → routed to TODO_LIST Operational scripts/census-relaunch.sh ritual encoder
encodes the env prefix so the 07:48-class drop cannot recur.
27. ~~NOTES.md backup ritual (14-37 §e5 row; reports/ is gitignored).~~ → routed to TODO_LIST Operational NOTES.md backup ritual
28. ~~Demo tape: replace `Sleep 25s` with a poll-for-scan-completion.~~ → routed to TODO_LIST Operational Demo tape poll-for-completion
29. ~~tmp-staging law: document in AGENTS.md gotchas (staged fixes live~~ verified — recorded in AGENTS.md gotchas (staged fixes live in the worktree, never /tmp), checked 2026-12-05
in the worktree, never /tmp).
30. ~~Host clock/NTP check (metadata future-timestamps + date jumps).~~ → routed to TODO_LIST Operational Host clock/NTP check
31. ~~Manifest hygiene: decide the 11-unparseable-entries policy (§e7).~~ → routed to TODO_LIST Operational Manifest hygiene
32. ~~Snapshot restore-verify promoted to a named census.md exit step.~~ → routed to TODO_LIST Operational Snapshot restore-verify as a NAMED census.md exit step
33. ~~Wrapper poller note: steady-state unknown ~1.5% (R2) documented at~~ → routed to TODO_LIST Archive pass 2026-12-05 Wrapper poller note: steady-state unknown ~1.5% at the GDD_WARN_PCT site
the GDD_WARN_PCT site.

**Library/ecosystem (34–36):**
34. ~~File the projectionhost settled-API issue (draft ready; owner-~~ verified — FILED: go-cqrs-lite#136 (2026-11-14) and #164 (2026-11-29); see TODO_LIST "Journal read path (go-cqrs-lite)"
gated filing) — post-census library work.
35. ~~Next go-cqrs-lite bump: foldByEvent last-fold-wins re-verify~~ → routed to TODO_LIST Archive pass 2026-12-05 Next go-cqrs-lite bump: re-verify foldByEvent last-fold-wins
obligation (AGENTS.md pinned; post-census).
36. ~~go mod tidy / toolchain floor re-check on the next Go change~~ verified — go.mod still pins `go 1.27.2` (checked 2026-12-05)
(floor stays 1.27.2; BuildFlow#56 interacts).

**Docs hygiene (37–42):**
37. ~~TODO_LIST harvest of THIS report's §f (same push; freshness gate).~~ harvested: the §f items live as TODO_LIST/ROADMAP rows (verified 2026-12-05)
38. ~~Status-README archive pass: reports whose items are all resolved~~ → routed to TODO_LIST Documentation & process Archive ritual for the 16 older docs/status reports
(2026-11-10/11-11 era) move to archived/ (cadence threshold 15 is
near: 14 unarchived now).
39. ~~DOMAIN_LANGUAGE.md: add "unparseable input" as a distinct term~~ done: docs/DOMAIN_LANGUAGE.md carries the "Unparseable input" row (checked 2026-12-05)
(never an unknown, never a domain verdict).
40. ~~ROADMAP.md refresh: wave-B-complete reality, C/zone-ch/.uk slots.~~ done: ROADMAP "Direction" names the Tranco census, .ch/.uk/.de slots and the web UI (checked 2026-12-05)
41. ~~census.md: link the R2 calibration block from the calibration~~ → routed to TODO_LIST Archive pass 2026-12-05 census.md: link the R2 calibration block from the worker-pressure ladder
ladder section (one pointer line, no duplication).
42. ~~AGENTS.md: 2-line addition — census single-flight law now includes~~ done: AGENTS.md single-flight law says "The demo recorder counts as a scan" (line 95, checked 2026-12-05)
"demo recorder counts as a scan" (it has its own guard, but the
law should name it).

**Verification debt (43–46):**
43. ~~Full `buildflow` run on the next session that touches Go (this~~ done: full buildflow + race ran on the 2026-11-29 trees (commit `21dc13c`; ledger in the 2026-11-29 20-32 report)
session was bash/docs only; CI covered the Go suite on every push).
44. ~~`go test -race ./...` on the next code-change session.~~ done: `go test -race` on cli/scanstore/web ran on the `21dc13c` tree (ledger in the 2026-11-29 20-32 report)
45. ~~Demo GIF tail frames verified post-final-render (done ad hoc this~~ → routed to TODO_LIST Operational Demo tape poll-for-completion (that row also carries the tail-frame note)
session at frame 840) — note the check into the script's comments.
~~46.crm tier CSV refresh from final wave data (downstream consumer,~~ → routed to TODO_LIST Census: Tranco top-1M T15 Census report (final tier CSV refresh lands with it; after wave C)
AGENTS.md pointer; after wave C).

**Bigger swings (47–50):**
47. ~~Skip-union implementation (post-design, post-§g1).~~ → routed to TODO_LIST Census: Tranco top-1M Skip-union design prework (implementation follows the design)
48. ~~Wave C rank-band live poller: per-band unknown display (R2 says~~ Won't implement — R2 (§a8) showed unknowns FLAT across rank bands; a per-band poller display has no signal to show
flat — likely NOT worth it; decide with data in hand).
49. ~~Census provenance page: PROVENANCE.md pattern extended to every~~ → routed to TODO_LIST Archive pass 2026-12-05 Census provenance page: PROVENANCE.md stamp ritual for every wave
wave's binary stamp (B has it; C should inherit the ritual).
50. ~~Post-census sales handoff package: tier CSVs + TLD breakdowns +~~ → routed to TODO_LIST Archive pass 2026-12-05 Post-census sales handoff package (tier CSVs + TLD breakdowns)
workspace/GCP/M365 classes as the CRM consumer's final input.

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. ~~**Wave C chain composition**: with B closed and single-flight free,~~ → routed to ROADMAP Open questions Wave C GO/NO-GO
   do you want C ONLY, C + poisonfix-25 (my recommendation — it is
   25 domains, minutes, and unblocks the closure proof), or
   C + poisonfix + zone-ch batch 1 queued behind it?
2. ~~**RulesetV2 stamp timing**: the 02-18 decision package recommends~~ → routed to TODO_LIST Census: Tranco top-1M Ruleset transition into the wave-C binary (ruleset is already `v2-2026-12-05`; stamp it into wave C's PROVENANCE.md)
   stamping before wave C's binary build. Confirm GO (the stamp
   changes the ruleset provenance every C event carries) or defer
   with C running under `v1-2026-11-10`.
3. ~~**README GIF embed**: assets/demo.gif is committed and verified.~~ → routed to ROADMAP Open questions README embed of the demo GIF
   Embed it after the quickstart block (`![](assets/demo.gif)`), or
   keep the README text-only for now (1.1 MB payload on every page
   view of the GitHub README)?
