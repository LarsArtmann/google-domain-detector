# Archived status reports

Closed history — every item carried a resolution marker when the file
moved here. Do not reopen archived work; the living docs
(TODO_LIST.md, ROADMAP.md, docs/census.md, AGENTS.md) own open work.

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
