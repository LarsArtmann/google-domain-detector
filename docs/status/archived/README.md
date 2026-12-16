# Archived status reports

Closed history — every item carried a resolution marker when the file
moved here. Do not reopen archived work; the living docs
(TODO_LIST.md, ROADMAP.md, docs/census.md, AGENTS.md) own open work.

## 2026-12-05 archive pass (docs-health AUDIT, 16 files)

Every numbered item in these 16 reports carries an inline verdict (done-at
hash / verified / Won't-implement / NOT-DO / superseded / routed); gates
before the move: `docs-gates annotate` CLEAN, `rows --strict` and
`rows --bare` clean per file, `freshness --dump-items` 0 open per file.
Each file (except the four that already carried one) has a
`> **Live remainder:**` banner naming the owning living-doc sections.

| Report                                              | Classification | Deciding reason                                                                                            |
| --------------------------------------------------- | -------------- | ---------------------------------------------------------------------------------------------------------- |
| 2026-11-10_19-27 gcloud-expertise-sales-loop        | ARCHIVE        | owner's sales lane: 37 Won't-implement, 5 routed to ROADMAP Parked ideas                                   |
| 2026-11-13_17-20 hostile-TXT poison + relaunch      | ARCHIVE        | fixes done at `bb46ddb`/`b3e1ab2`/`41777d0`; wave state superseded by the wave-B close; census rows routed |
| 2026-11-13_21-15 wave-B watch + git reconciliation  | ARCHIVE        | pushed (`4598464`), M365/runs-format landed (`5fab996`, `86e0400`); open census/ops rows routed            |
| 2026-11-14_01-38 runs --format, staleness fix, M365 | ARCHIVE        | fixes landed; old hand-routes normalized to the current row titles                                         |
| 2026-11-14_01-45 full status a–g                    | ARCHIVE        | 14 done-at, 25 verified, 17 routed, 6 NOT-DO                                                               |
| 2026-11-14_02-05 SUPERB round 1                     | ARCHIVE        | file-size debt zero, `--audit-excluded` wave names landed; remaining routed                                |
| 2026-11-14_02-46 docs-health audit pass             | ARCHIVE        | CI green restored and pushed; GPG row routed                                                               |
| 2026-11-14_03-18 CI-green verification wall         | ARCHIVE        | 11 done-at, 43 verified; snapshot retention row routed                                                     |
| 2026-11-14_09-58 host-reboot recovery, json v2      | ARCHIVE        | json-v2 migration landed; host-ops repairs routed                                                          |
| 2026-11-15_07-30 third-reboot supervision           | ARCHIVE        | wave-B launch prep landed; ops rows routed                                                                 |
| 2026-11-15_14-37 attempt-5 halfway audit            | ARCHIVE        | wave B closed 20:05 the same day (state table struck as snapshot); ops rows routed                         |
| 2026-11-22_14-08 wave B closed, post-B audit        | ARCHIVE        | B-exit evidence verified (`55715e0`, `4598464`); 65 next items routed                                      |
| 2026-11-28_16-51 web UI green + store split         | ARCHIVE        | shipped at `2fe0259`; "nothing pushed" corrected inline (now on origin)                                    |
| 2026-11-29_05-24 nix run .#ui + gate green          | ARCHIVE        | shipped at `0385eda`; follow-ups routed                                                                    |
| 2026-11-29_15-05 boot-first decisions closed        | ARCHIVE        | decisions stand; Boot-first `show`/`enrich` design SUPERSEDED by the point read (`21dc13c`)                |
| 2026-11-29_20-32 self-review, point read, boot cost | ARCHIVE        | shipped at `21dc13c`; upstream #163/#164 filed; remainder routed                                           |

Excluded: the 2026-12-05_19-58 Firebase report stays live (its commit,
push and CI confirmation are still open rows).

## 2026-11-29 archive pass (census read-path cadence run)

One report moved by the cadence gate after the census read-path session
(the unarchived count crossed 15):

- **2026-11-28_13-50 web-UI build snapshot** — superseded the same day by
  2026-11-28_16-51; every §f row already carried a `Superseded — …` verdict
  from the 2026-11-29 docs-health pass, and `docs-gates rows --strict`
  reports it clean. Its live work lives in TODO_LIST.md (web UI rows) and
  AGENTS.md (store split, census read path).

## 2026-11-29 archive pass (docs-health cadence run)

Two reports moved, both carrying a `Live remainder` banner that names the
owning docs, with every numbered item resolved inline:

- **2026-11-13_19-50 cqrs-lint triage** — 7 verdicts: the two real fixes
  re-verified in code (`queries.go:35` uses `WithLimit(0)`, 13 rationale
  suppressions in the tree), the mechanism gotcha retained in AGENTS.md,
  and the §c process lessons resolved (the AGENTS cap is now enforced by
  go-structure-linter).
- **2026-11-21_20-28 wave-B closing** — 11 verdicts: all five §c failures
  own their retained fixes (`scripts/demo-record.sh` file-fed session), and
  all six §e owner asks are routed to their TODO_LIST rows (Wave C,
  RulesetV2, poisonfix, demo GIF, skip-union, 8-ask).

Both passed `docs-gates rows --strict`, `rows --bare`, `prose-items` (0
bare) and the annotate gate before the move.
Third report moved by the same pass, via `docs-gates archive --apply`
(its §f table already carried per-row done/routed verdicts and zero open
items): **2026-11-11_17-43 cqrs event-sourcing audit status**.

## 2026-11-13 bulk archive manifest (docs-health pass)

28 reports from 2026-11-10 through 2026-11-13, all classified ARCHIVE:
annotations complete (done-at / superseded / won't-implement verdicts),
check-rows --strict and bare-rows clean, §f items harvested into the
living docs. Excluded from the sweep (still open): the 2026-11-10
gcloud-expertise sales-loop session (owner's sales lane; remaining items
live in crm/docs/sales/) and the 2026-11-11 cqrs event-sourcing audit
(open audit rows). Banner at the top of each file names the owning docs.

Exception (3 files, deliberate): 2026-11-10_{07-46,10-11,13-27} are
self-completing session narratives — every numbered item cites its own
landing commit ("executed and PASSED", "released at tag"). No synthetic
strikes were added; their harvest state is covered by the audit-all gate
(green at archive time).

## 2026-11-29 15:05 archive pass (decisions-closed cadence run)

One report moved by hand after `docs-gates freshness` reported 0 unharvested §f
items: **2026-11-29_10-48 runs-empty-census-ledger-read-path**. Its three
§g questions are decided in the 15:05 report; its 50 §f rows live in
TODO_LIST.md. Banner at the top names the owning docs.
