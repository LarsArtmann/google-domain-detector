# Status: Open decisions closed — Boot-first show/enrich, UI restarted

**Pinned:** HEAD `cff4633`, worktree clean, 2026-11-29 15:05 CET. Session
window 12:23–15:05 CET. Scope: ONLY the leftovers of
[2026-11-29_10-48](2026-11-29_10-48_runs-empty-census-ledger-read-path.md)
(its §g questions, its "exact next steps" 2–5). No new research.

> **Superseded in part (2026-11-29 16:25 CET):** decision 1 and §g question 1
> below are closed. A regression test proved that Boot does NOT drain a tail
> (Boot-first `show`/`enrich` read a stale model, no window: a miss stayed a
> miss). Fix: `scanstore.LatestObservation` now point-reads the domain stream
> from the journal (exact, microseconds, no ~50 s walk). The remaining Boot
> cost is upstream (`ensureTypedStreamLog` backfill full-scans 866,931 rows
> per boot; TODO_LIST has the profiled diagnosis). Item 9 is moot.

## What was asked

The previous report ended waiting on three owner decisions (§g) and four
tidy-up steps. This session was told: break it down, decide, execute,
verify. So the three questions were DECIDED (not asked again), with the
reasoning recorded under each.

## a) FULLY DONE (verified this session)

| #  | Item | Verification                                                                                                                                                                                                                                                                           |
| -- | ---- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~ | 1    | **`show` reads via Boot + persisted read model** (`internal/cli/show.go`): `scanstore.Open` + `WaitProjectionsSettled` replaced by `scanstore.Boot`.                                                                                                                                   |
| ~~ | 2    | **`enrich` reads via Boot** (`internal/cli/enrich.go`), same edit. It only ever read (`enrichRow` → `LatestObservation`).                                                                                                                                                              |
| ~~ | 3    | **Live census proof for `show`**: `show 0-24.jp --event-store reports/census/census.db` returned a table (none-class row) in **57.2 s wall**, exit 0.                                                                                                                                  |
| ~~ | 4    | **TODO_LIST tidy**: all 50 harvested rows stripped of their `- [ ] N.` numeric prefixes (regex, 50 substitutions, report order kept).                                                                                                                                                  |
| ~~ | 5    | **Stale `//nolint:golines` in `serve.go`**: checked, already absent (the earlier `golines -w` pass had removed it with its reason).                                                                                                                                                    |
| ~~ | 6    | **AGENTS.md read-model bullet rewritten**: `show`/`enrich` Boot and read the persisted model; `WaitProjectionsSettled` stays ONLY on the small UI store.                                                                                                                               |
| ~~ | 7    | **`scanstore/runledger.go` doc comment** extended: "`show`/`enrich` read the same persisted model via Boot for the same reason."                                                                                                                                                       |
| ~~ | 8    | **16-51 report annotated**: prepended a `> **Live remainder:**` banner to `2026-11-28_16-51_web-ui-green-store-split.md` naming the two superseded claims (browser "full replay"; settle-first `show`/`enrich`) and pointing at the 10-48 report.                                      |
| ~~ | 9    | **LAN UI restarted**: nothing was listening on `:8118` any more (old PID 3212718 gone). Started `nix run .#ui` in the background (built `cff4633`), `/health` → 200, `/runs` → census rows present (`tranco1m-a` ×13, `tranco1m-b` ×5 in the first render), `/census` → 200 in 2.6 ms. |
| ~~ | 10   | **Decisions recorded** (see "Decisions" below) for all three open §g questions.                                                                                                                                                                                                        |
| ~~ | 11   | Gates run after the edits: `go build ./...`; `go test` for `cli`, `scanstore`, `web`; `golangci-lint` for `cli` + `scanstore` (0 issues); `gofmt -l internal` empty; `docs-gates run .` **10/10 PASS**.                                                                                |

### Decisions (previous §g, answered)

1. ~~**`show`/`enrich` → Boot-first.** Settle-first is not "correct", it is~~ SUPERSEDED — "Boot + persisted read model" was a wrong-answer design (2026-11-29 20-32 report §d1): `show`/`enrich` are journal POINT READS via `scanstore.LatestObservation` since `21dc13c` (the "staleness window" no longer exists: the point read is exact)
   dead at census scale, so the choice was usable-with-a-staleness-window
   versus an error. Every CLI write Opens and drains the journal, so the
   window only opens for a tail written without a projection host. Documented
   in AGENTS.md.
2. ~~**Census verdicts in the browser → keep summary + exact `replay` command.**~~ verified — stands: /census/<id> renders a journal summary + the exact replay CLI command (2026-11-29 10-48 report; 16-51 banner)
   A capped browser replay costs ~50 s per page on the census journal; a
   100k-row HTML page is not a page. Unchanged; the 16-51 report now says so.
3. ~~**Auto-discovery ambiguity → keep silent first-match + provenance in the~~ verified — stands; unchanged (serve --census-store auto-discovery, 2026-12-05 code)
   startup line.** Refusing without `--census-store` would re-break the very
   thing the user asked for (`nix run .#ui` just working).

## b) PARTIALLY DONE

| Item | State                     | Missing                                                            |
| ---- | ------------------------- | ------------------------------------------------------------------ |
| ~~   | Full gate re-run          | Only targeted gates ran after the `show`/`enrich` edits (see a-11) |
| ~~   | Staleness-window contract | Behaviour changed and documented                                   |
| ~~   | Boot-notice UX            | The first `/runs` render shows "Census journal loading"            |
| ~~   | CI                        | Nothing pushed, no CI run observed                                 |

## c) NOT STARTED

- `scanstore.OpenReadOnly` capability wrapper (TODO row 1 of the harvest).
- Filing the go-cqrs-lite projection-host issue upstream (TODO row 2).
- Boot-notice refresh control (TODO row 5).
- Any other row of the 50-item harvest.
- A regression test for `show` at "read model present, host never settled".

## d) TOTALLY FUCKED UP (mine, this session)

1. ~~**Wrote the census `show` smoke with a flag that does not exist**~~ verified — incident record, no open action
   (`show --no-ranges`). `show` has never had it; I copied it from the
   `scan` example in AGENTS.md. One wasted run, caught by usage error.
2. ~~**`kill` is a no-op shell builtin in this sandbox** — AGENTS.md says so~~ verified — incident record; the note is now the first Gotchas entry (AGENTS.md:94, 2026-12-05)
   ("Wedge recovery: drain via `pkill`", `kill` no-op) and the previous
   report repeated it. I still tried `kill`, then `command kill`, then
   `/run/current-system/sw/bin/kill` (three calls) before checking
   `/proc/<pid>` and finding the process already gone. Should have checked
   existence first.
3. ~~**Stale `pgrep` evidence.** `pgrep -af` printed PID 1378738 as alive while~~ verified — incident record, no open action
   `/proc/1378738` did not exist. I trusted the positive listing twice.
   `pgrep`-af output here is not proof of liveness; `/proc` is.
4. ~~**Reported "13 + 5 census rows" as settled when the same render also~~ verified — incident record, no open action
   contained the loading notice.** The merged `/runs` page shows UI rows plus
   a notice while census boots; my count of `tranco1m-` strings came from a
   render that carried BOTH, so I cannot say which journal those strings came
   from in that first fetch. The second fetch (no notice matched) still showed
   13 + 5, so the end state is right; the intermediate claim was sloppy.
5. ~~**Polled the UI five times with ad-hoc sleeps** instead of one~~ verified — incident record, no open action
   wait-for-health loop. Four of those calls returned `000` and told me
   nothing.
6. ~~**Did not re-run the full gate set** before declaring "all open items~~ verified — historical; the full gate set ran later that day (20-32 report ledger)
   closed" (see b). The closing message said so, but only in the last
   paragraph.
7. ~~**AGENTS.md is 221 lines by `wc -l`** after my bullet rewrite (was 219).~~ superseded: AGENTS.md is 218 lines by wc -l on 2026-12-05
   The agents gate still passes (it counts one line fewer than `wc -l`,
   220 = cap), but there is now ZERO headroom. The previous report warned
   exactly about this.

## e) WHAT WE SHOULD IMPROVE

- **Pin the read-path contract in a test, not a doc bullet.** A test that
  records events through a Booted (host-less) system, folds the read model
  once, then calls `runShow` through Boot, would have failed under the old
  settle-first code and passes now. The whole class of "works on a toy store,
  dead on the census journal" bugs is one fixture away from being closed.
- **A scale smoke in the test suite is impossible (1.95 GB), so make it a
  script.** `scripts/census-read-smoke.sh`: Boot, `runs`, `show <one
  domain>`, `RunByID`, each with a wall-time budget. Today the only proof is a
  hand-run command in a status report.
- **`show` at 57 s cold is still slow for a single-domain lookup.** Boot
  dominates (opening a 1.95 GB SQLite store), not the query. Worth measuring
  which part of `system.New` costs the minute before anyone optimizes.
- **Kill-list hygiene:** the "kill is a no-op, use `pkill`, check `/proc`"
  gotcha is in AGENTS.md and I still burned three calls. It belongs in the
  session-reminder hook or at the top of Gotchas, not mid-list.
- **Stop reporting intermediate observations as results.** The 13+5 count is
  the example. Report the end state after the wait loop, once.
- **AGENTS.md is at the cap.** The next gotcha will force a condense; do it
  deliberately (merge the two templ bullets, merge the two jq/shim notes)
  rather than letting `buildflow --fix` auto-condense.
- **`serve`/`show`/`enrich`/`runs` now share one rule ("Boot + persisted
  model") expressed four times in four files.** A tiny `scanstore.ReadOpen`
  doc anchor or a `Reader` type would make the rule one place.

## f) UP TO 50 THINGS TO DO NEXT

Rows 1–50 of the previous harvest stay in TODO_LIST.md (~~now without numeric
prefixes~~ TODO_LIST.md was rebuilt and deduped on 2026-12-05; that harvest's open items are rows in its sections again) and are NOT repeated. NEW items from this session, in priority
order; all are added to TODO_LIST.md.

1. ~~Add a regression test: `runShow`/`runEnrich` succeed on a journal whose read model was folded but whose projection host never settles (pins the Boot-first contract).~~ done at `21dc13c` (as TestShowAndEnrichReadUnfoldedTail: a tail journaled with no projection host is answered)
2. ~~Add `scripts/census-read-smoke.sh`: wall-time-budgeted Boot, `runs`, `show`, `RunByID` against the real census journal, read-only (`?mode=ro` is not available to Boot; document that it must never run during a wave).~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) Add scripts/census-read-smoke.sh
3. ~~Re-run the full gate set on the Boot-first change: `go test ./...`, `-race` on web+cli, `buildflow`, `nix build .#default`.~~ done: full gates ran on the `21dc13c` tree (20-32 report ledger)
4. ~~Profile `scanstore.Boot` on the census journal (57 s cold / 12–27 s warm): which step dominates, and can the read path skip it (e.g. open the read model alone).~~ done: profiled — 98% of Boot CPU in ensureTypedStreamLog's meta_stream_log backfill; filed as go-cqrs-lite#163 (20-32 report §a7)
5. ~~Condense AGENTS.md back under 219 lines deliberately; merge the templ bullets and the two jq notes.~~ verified — AGENTS.md is 218 lines by wc -l on 2026-12-05
6. ~~Move the "kill is a no-op / pgrep is not liveness / check `/proc`" note to the top of Gotchas.~~ done: the kill/pgrep//proc note is the first Gotchas entry (AGENTS.md:94, checked 2026-12-05)
7. ~~Boot-notice refresh control (same as previous harvest row 5; listed here because it is the only remaining UX gap on `/runs`).~~ → routed to TODO_LIST Web UI (serve) follow-ups Census boot UX
8. ~~Push `cff4633` (or its successor) to `origin` and `github`, watch CI green on the exact commit (release law).~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Commit the Firebase/ruleset-V2 work and push HEAD to origin and github
9. ~~Decide whether `show`/`enrich` should print a one-line warning when the journal is census-scale and the boot took > 10 s ("read model as of last CLI write").~~ → routed to TODO_LIST Journal read path (go-cqrs-lite) Slow-boot feedback for show/enrich/runs (the staleness window itself is gone: point reads are exact since `21dc13c`)

## g) QUESTIONS ONLY YOU CAN ANSWER

1. ~~**Is the `show`/`enrich` staleness window acceptable to you as an operator?**~~ SUPERSEDED — closed: no staleness window exists any more, the point read answers from the journal (`21dc13c`; 20-32 report §d1)
   A domain observed by a run whose projection host never drained (aborted
   scan, host killed) is invisible to `show`/`enrich` until the next CLI
   write Opens the journal. I chose usable-with-a-window over dead-at-scale.
   If you want the window closed, the alternative is a journal-walk fallback
   for a `show` miss, which costs ~50 s per miss on the census journal.
2. ~~**Should the UI on `:8118` be a long-lived service now?** I started `nix run~~ → routed to TODO_LIST Web UI (serve) follow-ups systemd unit / supervision for serve on the LAN host
   .#ui` from this session's background shell; it dies with the session. If
   you want it to survive, it needs a systemd user unit (LAN, `--addr
   *:8118`, optional `--auth`), which I did not create unasked.
3. ~~**Do you want the go-cqrs-lite upstream issue filed (harvest row 2)?** It~~ done: filed as go-cqrs-lite#163 and #164 on 2026-11-29 21:39-21:40 CET (settle-API half already #136)
   needs verify-before-filing against the library's own repo and a public
   write in your name, so I did not do it without a yes.

## Verification ledger (this session)

| Gate | Result                                                                                            |
| ---- | ------------------------------------------------------------------------------------------------- |
| ~~   | `go build ./...`                                                                                  |
| ~~   | `go test ./internal/cli/ ./internal/scanstore/ ./internal/web/`                                   |
| ~~   | `golangci-lint run ./internal/cli/... ./internal/scanstore/...`                                   |
| ~~   | `gofmt -l internal`                                                                               |
| ~~   | `docs-gates run .`                                                                                |
| ~~   | Live `show` on census.db                                                                          |
| ~~   | Live UI `:8118` `/health`, `/runs`, `/census`                                                     |
| ~~   | NOT run: full `go test ./...`, `-race`, `buildflow`, `nix build .#default`, `nix flake check`, CI |
