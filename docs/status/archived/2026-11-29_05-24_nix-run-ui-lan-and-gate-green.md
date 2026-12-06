# Status — `nix run .#ui` made real: LAN-reachable UI, dead port fixed, gates green

**Created:** 2026-11-29 05:24 CET · author: Crush session (owner ask: "I want
`nix run .#ui` and be able to view it from LAN") · backlog basis: the
2026-11-28 16-51 report's §f list + the owner's LAN request.

**Scope — VERIFIED in this session:** `go build ./...` and `go test ./...`
(11 packages, all ok) plus `go test -race ./internal/web ./internal/cli`;
`gofmt -l ./internal` (empty) and `golangci-lint run ./...` (0 issues);
`nix build .#default` (built the committed tree, stamp `40913cb`), then the
packaged binary served `0.0.0.0:8118` and answered `200` on
`http://127.0.0.1:8118/`, `http://192.168.1.150:8118/health` and
`http://192.168.1.200:8118/version`; a live `POST /scan` from the LAN URL
rendered verdicts and journaled a run visible in `/runs`; `nix run .#ui`
started the same service and answered the LAN URL; `nix flake check` (all
checks passed); `buildflow` (findings gate green, one baselined entry);
`docs-gates run . --json` (10/10 PASS).

**Scope — NOT verified here:** a real second device (phone/laptop) reaching
the UI — every "LAN" probe came from this host against its own LAN addresses;
the host firewall path for interfaces other than `eno1` (`wlan0`, the netbird
`nb-evox2` link) — `trustedInterfaces = [ "eno1" ]` is the only trusted path;
real browser JavaScript (theme toggle, HTMX swap, `<details>` expansion);
CI on the pushed commit (~~nothing was pushed~~ pushed to `origin` since — `origin/master` = `7a1e073` on 2026-12-05); `buildflow` on a clean clone
(ran on this working tree).

**Pinned commit:** `0385eda` (`git rev-parse --short HEAD` at write time; the
auto-commit daemon keeps moving it — the ~~two uncommitted edits at write time~~ two edits uncommitted at write time (the `.gitignore` rule and the `styles.css` untracking described in (d1)) were swept into later auto-commits — `git status` on 2026-12-05 shows both tracked).

---

## a) FULLY DONE

1. ~~**`nix run .#ui` exists and serves the UI from the flake.**~~ done at `0385eda`
   `flake.nix` gained `apps.ui`: a `writeShellApplication` whose body is
   `exec <packaged binary> serve "$@"`, so extra flags pass through
   (`nix run .#ui -- --auth lars:pw --census-store scans.db`, verified).
   Evidence: `nix eval .#apps.x86_64-linux.ui.program`, `nix run .#ui` →
   `*:8118` listener + `200` on the LAN URL; README/FEATURES/AGENTS document it.

2. ~~**The `serve` default port was dead on arrival and is now fixed.**~~ done at `0385eda`
   `*:8080` is owned by `signoz` on this host, so the old default could never
   bind here. Default is `:8118`; the help text, README, FEATURES, AGENTS and
   the flake comment all match. Evidence: `ss -tlnp` showed signoz on 8080 and
   the UI on 8118; `serve --addr :8118` against a busy port exits 1.

3. ~~**Busy-port failure is honest.** `runServe` now binds the listener itself~~ done at `0385eda`
   and hands it to appkit (`ServiceConfig.Listener`), so a taken port fails
   _before_ the "serving on …" notice. Error text names the fix:
   `listen on :8118: … (another process may own the port; pick a free one with
   --addr, e.g. --addr :8119)`. New tests: `TestServeURL`,
   `TestRunServeReportsBusyPort` (asserts the startup line is NOT printed).

4. ~~**Startup line is clickable and truthful.** `serveURL(net.Addr)` renders a~~ done at `0385eda`
   wildcard bind as `http://localhost:8118/` (tested for `0.0.0.0`, `::`, and
   a specific IP) instead of the unusable `http://:8118`.

5. ~~**All 28 golangci-lint findings in the web/serve code are closed** —~~ done at `0385eda`
   `golangci-lint run ./...` reports `0 issues`. Fixes: err113 static
   sentinels (`errBadAuthSpec`, `errWorkerBounds`, `errTimeoutBounds`,
   `errNoDomains`), wrapcheck on `appkit.NewService`/`Service.Run`, noctx
   `NewRequestWithContext` in both test files, wsl_v5 spacing, modernize
   `strings.SplitSeq`, nonamedreturns in `parseDomainList`, contextcheck
   `//nolint` with rationale at the sink and templ-component sites, and the
   unused `defaultWebStore` const removed (the flag tag carries the literal).

6. ~~**`internal/web/handlers.go` (704 lines) split along seams** into~~ done at `0385eda`
   `viewmodel.go` (160), `scan_page.go` (261), `scan_form.go` (112),
   `runs_page.go` (186), `render.go` (29) — every file under the 350-line
   gate, `git mv` used so history follows `handlers.go` → `viewmodel.go`.

7. ~~**`internal/web/web_test.go` (522) split** into `web_test.go` (282: harness~~ done at `0385eda`
   - scan-page behaviour) and `web_journal_test.go` (242: journaling, store
     isolation, replay, ledger) — both under the cap, same tests, green.

8. ~~**Living docs updated for the flake entry point and the store law**:~~ done at `0385eda`
   README (three `serve` examples + `nix run .#ui`, `:8118`, LAN wording),
   FEATURES (flake entry point named), AGENTS (`nix run .#ui` line + the
   UI/census store-split invariant), STACK untouched (no new dependency).

9. ~~**AGENTS.md returned under the 220-line cap by relocation, not deletion**:~~ done at `0385eda`
   244 → 219 lines; the census-ops gotchas (single-flight, pre-flight, G4,
   snapshots, resume hazard, provenance, crtsh lesson) were consolidated into
   one pointer bullet and their detail verified present in `docs/census.md`.
   `go-structure-linter` agrees (no `agent-config` finding).

10. ~~**The 2026-11-28 16-51 report's §f is fully harvested** — `docs-gates~~ done at `0385eda`
    freshness .` went from 22 unharvested to `0 unharvested … FRESH`. 16
    bounded rows landed in `TODO_LIST.md` (web UI follow-ups), 23 raw UI ideas
    and 4 cross-project follow-ups in `ROADMAP.md`, one item annotated resolved.

11. ~~**The superseded 2026-11-28 13-50 report is annotated, not rewritten**:~~ done at `0385eda`
    a `> **Superseded — …16-51…**` banner plus 50 inline superseded verdicts
    (its `§f` list), so its 28 audit-all findings are closed. Evidence:
    `docs-gates freshness . --audit-all` dropped 356 → 328.

12. ~~**Two resolved reports archived with the full ritual**: the cqrs-lint~~ done at `0385eda`
    triage (7 verdicts, all re-verified in code: `queries.go:35`
    `WithLimit(0)`, 13 `cqrs-lint:ignore` sites, CHANGELOG entry) and the
    wave-B closing report (5 lesson verdicts + 6 owner asks routed to their
    TODO rows). Both passed `docs-gates rows --strict`, `rows --bare`,
    `prose-items` (0 bare) and the annotate gate before `git mv`; each carries
    a `Live remainder` banner; `docs/status/README.md` and
    `docs/status/archived/README.md` record the pass. `docs-gates cadence`
    went red → green (17 → 15 unarchived).

13. ~~**`assets/demo.gif` was blocking the findings gate** — reviewed and~~ done at `0385eda`
    accepted through the sanctioned mechanism: one entry in
    `.buildflow-baseline.json`, wired via `baseline:` in `.buildflow.yml`
    (with a comment explaining why this one asset is accepted), plus
    `*.gif binary` in `.gitattributes`. `buildflow` ends with "findings gate
    green … suppressed=1".

14. ~~**Full gate state is green**: `go test ./...`, `-race` on web+cli,~~ done at `0385eda`
    `golangci-lint` 0, `nix flake check`, `buildflow`, and `docs-gates`
    10/10 PASS (`freshness`, `audit-all`, `annotate`, `routing`, `cadence`,
    `stub`, `citations`, `stamps`, `vocabulary`, `agents`).

15. ~~**Live UI smoke on the final hermetic build** (stamp `40913cb`):~~ done at `0385eda`
    scan page renders (title, form, `/assets/app.css`), `POST /scan` from the
    LAN address returns 200 with verdicts and the none-class note, `/runs`
    lists the journaled run, `/census` explains the missing store, basic auth
    returns 401/401/200 for none/wrong/right credentials, `/assets/app.css`
    is 125,309 bytes.

## b) PARTIALLY DONE

1. **LAN reach was proven from the host only** (S to finish). Every probe hit **→ routed to TODO_LIST Web UI (serve) follow-ups Second-device LAN smoke**
   `192.168.1.150`/`192.168.1.200` from this machine, which routes locally and
   never crosses the NIC. The firewall trusts `eno1` wholesale
   (`SystemNix/platforms/nixos/system/networking.nix`), so a phone on wifi
   (`wlan0`) would hit a _different_ interface and may be refused. A real
   second device is the only honest proof. Blocker: a device, not code.

2. ~~**`nix run .#ui`'s journal location is cwd-relative** (S). `--event-store~~ → routed to TODO_LIST Web UI (serve) follow-ups Decide the nix run .#ui journal location
   web-scans.db` resolves against the launch directory, so running the app
   from three directories creates three journals. README says the default name
   but not the cwd-relative behavior. Blocker: a product decision (state dir
   vs cwd) — question (g1).

3. ~~**The docs `audit-all` debt is pinned, not drained** (M/L). `.docs-gates.json`~~ → routed to TODO_LIST Operational Drain the docs audit-all ratchet
   now carries `audit_max: 328` (ratchet, seeded 2026-11-29; 28 items were
   drained this session). 328 historical items across 45 reports remain
   unharvested — the 2026-11-13 bulk pass's "§f harvested" claim does not
   survive token-level replay. Blocker: volume, plus fabricated verdicts would
   be worse than the pin.

4. ~~**AGENTS.md has 1 line of headroom** (S to decide). 219/220 means the next~~ verified — AGENTS.md is 218 lines by wc -l on 2026-12-05 (2 lines of headroom); the durable fix is TODO_LIST "Documentation & process" Condense AGENTS.md
   gotcha must displace something or the cap gets renegotiated. Blocker: a
   policy decision, not a technical one.

5. ~~**`internal/web/styles/app.css` regeneration contract is only half gated**~~ → routed to TODO_LIST Web UI (serve) follow-ups web-assets.sh --check mode
   (M). The compiled `static/app.css` is committed and the templ half is
   freshness-gated, but nothing recompiles CSS and diffs it
   (`web-assets.sh --check` is still a TODO row). Blocker: nobody has written
   the check.

## c) NOT STARTED

1. ~~**Second-device LAN smoke** with `--auth` (phone or another host) —~~ → routed to TODO_LIST Web UI (serve) follow-ups Second-device LAN smoke
   TODO_LIST row; needed to close (b1).
2. ~~**`scanstore.OpenReadOnly`** capability wrapper so the census store cannot~~ → routed to TODO_LIST Web UI (serve) follow-ups OpenReadOnly for the census store
   be written by construction — the read-only rule is today convention plus
   tests.
3. ~~**`web-assets.sh --check` + a flake/CI freshness gate** for~~ → routed to TODO_LIST Web UI (serve) follow-ups web-assets.sh --check mode
   `internal/web/static/app.css`.
4. ~~**Body-size cap + rate limit on `POST /scan`** (a LAN client can post an~~ → routed to TODO_LIST Web UI (serve) follow-ups Request body-size cap + rate limit on POST /scan
   arbitrarily large body today).
5. ~~**HTMX 401/5xx error-banner contract** (a refused request swaps a raw body~~ → routed to TODO_LIST Web UI (serve) follow-ups HTMX 401/5xx error-banner contract
   into `#results`).
6. ~~**serve startup preflights** (resolver reachability, ranges feed),~~ → routed to TODO_LIST Web UI (serve) follow-ups serve startup preflights
   warn-only.
7. ~~**Scripted-browser test** (HTMX fragment swap, spinner, theme toggle,~~ → routed to TODO_LIST Web UI (serve) follow-ups Scripted-browser test
   `<details>` evidence expansion).
8. ~~**Deltas view, supersession audit page, per-domain history, wave filters,~~ → routed to TODO_LIST Web UI (serve) follow-ups Deltas view (+ the Supersession audit page row); per-domain history, wave filters and CSV/JSON export are ROADMAP Web UI ideas
   CSV/JSON export** — ROADMAP rows now, no code.
9. ~~**systemd unit / supervision decision** for a persistently served UI.~~ → routed to TODO_LIST Web UI (serve) follow-ups systemd unit / supervision for serve on the LAN host
10. ~~**Push to Forgejo + GitHub mirror and CI green on the exact commit** for~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Commit the Firebase/ruleset-V2 work and push HEAD to origin and github
    this change set (release law) — nothing was pushed in this session.

## d) TOTALLY FUCKED UP!

1. ~~**A 152 KB generated stylesheet was auto-committed as repo content.**~~ fixed in the same session (.gitignore + git rm --cached); pruning the artifact from history is routed under §f18
   `internal/web/styles/styles.css` (Tailwind v4 default output name) landed in
   history ~3 auto-commits ago because `buildflow`'s `tailwind-build` step
   writes next to its input and `.gitignore` did not cover it. It is a
   duplicate of the served `internal/web/static/app.css` (split brain, unused
   at runtime). Reproduced deliberately this session:
   `buildflow -s tailwind-build` recreated the file byte-size-for-byte-size.
   **Fixed after discovery**: `.gitignore` rule + `git rm --cached` (file stays
   on disk, untracked/ignored). Severity: no runtime risk; history carries one
   junk artifact until someone prunes it.

2. ~~**The default port was broken since the feature shipped and nobody noticed.**~~ fixed in the same session (default :8118, §a2)
   The previous session's live smoke ran on `:8777`, an explicit flag, so the
   `:8080` default never met `signoz`. A default that cannot bind on the
   owner's own host is a shipped-broken default; it took the owner's ask to
   surface it. Root cause: smoke testing with an override instead of the
   default path.

3. ~~**I reported "0 flake checks" as a pass.** `nix flake check` printed~~ incident record; the close-out rule it motivates is routed under §f39
   "running 0 flake checks … all checks passed" after the Go split; that is
   store reuse from an earlier evaluation, not a fresh proof. I recovered the
   evidence by building and running the packaged binary (stamp `40913cb`), but
   the command's output alone was a false green and I did not call it out in
   the prior message.

4. ~~**Two live reports were missing from `docs/status/README.md`** (both~~ fixed in the same session (2 index rows); all reports indexed again on 2026-12-05
   2026-11-28 UI reports) — a prior-session docs-hygiene miss that only
   surfaced because I diffed the file list against the index. Fixed (2 rows
   added).

5. ~~**The 2026-11-13 bulk archive's harvest claim is false at token level.**~~ → routed to TODO_LIST Operational Drain the docs audit-all ratchet
   328 items from 45 reports are unharvested today, including reports archived
   as "§f items harvested into the living docs". Either the harvest was
   superficial or the token bar moved; either way an archived corpus is not
   the closed history it advertises. The new pin makes the number visible; it
   does not make the claim true.

6. ~~**Nothing is pushed.** Forgejo and the GitHub mirror both lack this change~~ pushed to origin since (origin/master = 7a1e073 on 2026-12-05); CI coverage of the exact HEAD is routed under §f2
   set, so CI has not seen it. The release law is unsatisfied and I have not
   claimed otherwise — but a green local gate on an unpushed commit is exactly
   the state the 2026-11-28 report warned about.

## e) WHAT WE SHOULD IMPROVE!

1. ~~**Probe the DEFAULT path, not a convenient override.** Both the port bug~~ verified — lesson recorded here; no open action
   and the "no LAN proof" gap share one root: the smoke test used a flag
   (`:8777`) or the host's own address. A release-smoke should always run the
   default command and, when possible, from another device.

2. ~~**Verify the delivering layer after every full-gate run.** `buildflow`~~ → routed to TODO_LIST Web UI (serve) follow-ups Add a worktree-diff step to the session close-out ritual
   created a stray file in the worktree; only a `git status` diff caught it.
   Add "inspect worktree after buildflow" to the session close-out, or make
   `tailwind-build` honor the repo's output path.

3. ~~**`nix flake check`'s "0 checks" must be treated as unknown.** Prefer~~ → routed to TODO_LIST Archive pass 2026-12-05 Adopt nix build .#checks.x86_64-linux.<name> (or --rebuild) in the close-out ritual
   `nix build .#checks.x86_64-linux.<name>` (or `--rebuild`) when the tree
   moved; record which check derivations were actually built.

4. ~~**Split files before they reach the cap.** `handlers.go` was written to 704~~ lesson recorded here; the split is done (§a6, §a7)
   lines and `web_test.go` to 522 because the split came late; the file-size
   gate caught it only at buildflow time. The seam was obvious in hindsight
   (view-model types / scan page / form / runs page / render).

5. ~~**Long single-line `nolint` rationales are a smell.** Four contextcheck~~ verified — lesson recorded here; no open action
   suppressions carry prose at the call site; if the same justification
   appears twice, it belongs in a doc with a one-line pointer.

6. ~~**Historical-doc annotation needs a cheaper verb.** Bulk-marking 50 §f~~ lesson recorded here; docs-gates has no file-level superseded verb on 2026-12-05 (routed under §f21)
   items as superseded produced a 102-line diff in a historical file. A
   file-level `superseded-by` marker that freshness honors would be honest and
   far less violent.

7. ~~**Docs gates belong earlier.** I ran `docs-gates run` only after the docs~~ verified — lesson recorded here; no open action
   work; it then flagged the index gap and the audit debt. Running it after
   each docs edit keeps diffs small.

## f) Up to 50 things we should get done next

Ranked by impact. Impact/Effort/Category in parentheses; the first 16 mirror
existing TODO_LIST rows so HARVEST stays a no-op.

1. ~~Second-device LAN smoke with `--auth` (phone or another host) — closes (b1).~~ → routed to TODO_LIST Web UI (serve) follow-ups Second-device LAN smoke
   (High / S / Quality)
2. ~~Push to Forgejo + GitHub mirror, then watch CI green on the exact commit.~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Commit the Firebase/ruleset-V2 work and push HEAD to origin and github
   (Critical / S / Cleanup)
3. ~~`scanstore.OpenReadOnly` capability wrapper for the census store.~~ → routed to TODO_LIST Web UI (serve) follow-ups OpenReadOnly for the census store
   (High / M / Feature)
4. ~~`web-assets.sh --check` mode + a flake freshness gate for `app.css`.~~ → routed to TODO_LIST Web UI (serve) follow-ups web-assets.sh --check mode
   (High / M / Quality)
5. ~~Request body-size cap + a simple rate limit on `POST /scan`.~~ → routed to TODO_LIST Web UI (serve) follow-ups Request body-size cap + rate limit on POST /scan
   (High / M / Feature)
6. ~~HTMX 401/5xx error-banner contract with one shared error fragment.~~ → routed to TODO_LIST Web UI (serve) follow-ups HTMX 401/5xx error-banner contract
   (High / M / Feature)
7. ~~serve startup preflights (resolver + ranges feed), warn-only.~~ → routed to TODO_LIST Web UI (serve) follow-ups serve startup preflights
   (Medium / S / Feature)
8. ~~Scripted-browser test: HTMX fragment swap, spinner, theme toggle,~~ → routed to TODO_LIST Web UI (serve) follow-ups Scripted-browser test
   `<details>` evidence expansion. (Medium / M / Quality)
9. ~~Dark-mode + keyboard/a11y pass (skip link exists; check focus order).~~ → routed to TODO_LIST Web UI (serve) follow-ups Dark-mode + keyboard/a11y pass
   (Medium / M / Quality)
10. ~~1000-domain scan end-to-end against a real resolver (timing + UX).~~ → routed to TODO_LIST Web UI (serve) follow-ups 1000-domain scan end-to-end
    (Medium / M / Quality)
11. ~~Deltas view: pick two runs → `--since` flip table in the browser.~~ → routed to TODO_LIST Web UI (serve) follow-ups Deltas view
    (High / L / Feature)
12. ~~Supersession audit page: `--audit-excluded` findings as a table.~~ → routed to TODO_LIST Web UI (serve) follow-ups Supersession audit page
    (Medium / L / Feature)
13. ~~Decide + cut the next release tag including the web UI (v0.2.0).~~ → routed to TODO_LIST Web UI (serve) follow-ups Decide + cut the next release tag including the web UI (v0.2.0)
    (High / M / Cleanup)
14. ~~`web-scans.db` backup/rotation note (mirror the census snapshot ritual).~~ → routed to TODO_LIST Web UI (serve) follow-ups web-scans.db backup/rotation note
    (Medium / S / Documentation)
15. ~~CSP decision: appkit ships SecurityHeaders without a CSP; templ-components~~ → routed to TODO_LIST Web UI (serve) follow-ups CSP decision
    inline scripts need a nonce if one is added. (Medium / M / Feature)
16. ~~systemd unit / supervision for `serve` on the LAN host (owner decision).~~ → routed to TODO_LIST Web UI (serve) follow-ups systemd unit / supervision for serve on the LAN host
    (Medium / M / Feature)
17. ~~Fix `buildflow`'s `tailwind-build` output path so it stops writing a~~ → routed to TODO_LIST Archive pass 2026-12-05 Fix buildflow tailwind-build output path (stray internal/web/styles/styles.css)
    duplicate `internal/web/styles/styles.css`. (High / S / Cleanup)
18. ~~Untrack the committed 152 KB stylesheet from history when convenient~~ → routed to TODO_LIST Archive pass 2026-12-05 Untrack the committed 152 KB styles.css from git history
    (filter-repo or a follow-up deletion commit is enough; it is already
    ignored). (Low / S / Cleanup)
19. ~~Decide the `nix run .#ui` journal location (state dir vs cwd) and document~~ → routed to TODO_LIST Web UI (serve) follow-ups Decide the nix run .#ui journal location
    it. (High / S / Documentation)
20. ~~Drain the docs `audit-all` ratchet in slices: pick the 3 largest historical~~ → routed to TODO_LIST Operational Drain the docs audit-all ratchet
    reports, land inline verdicts or TODO rows, ratchet `audit_max` down.
    (High / L / Documentation)
21. ~~Replace the bulk `superseded` annotation of 13-50 with a file-level marker~~ → routed to TODO_LIST Archive pass 2026-12-05 File-level superseded-by marker in docs-gates (replace bulk inline verdicts)
    if docs-gates gains such a verb. (Low / M / Documentation)
22. ~~Per-domain history page (CLI `show` equivalent) + row links.~~ → routed to ROADMAP Parked ideas Web UI ideas Per-domain history page
    (Low / L / Feature)
23. ~~Wave/run filters + pagination on the census ledger. (Low / M / Feature)~~ → routed to TODO_LIST Web UI (serve) follow-ups Pagination or a cap for the UI ledger
24. ~~CSV/JSON export of the current results table. (Low / M / Feature)~~ → routed to ROADMAP Parked ideas Web UI ideas CSV/JSON export
25. ~~Compression middleware (gzip) for CSS/HTML. (Low / S / Feature)~~ → routed to ROADMAP Parked ideas Web UI ideas Compression middleware
26. ~~Favicon + page footer with version stamp. (Low / S / Feature)~~ → routed to ROADMAP Parked ideas Web UI ideas Favicon + page footer
27. ~~Scan history panel on the home page (last N web runs, links).~~ → routed to ROADMAP Parked ideas Web UI ideas Scan history panel
    (Low / S / Feature)
28. ~~Relative-time formatting ("2 min ago") with `<time datetime>`.~~ → routed to ROADMAP Parked ideas Web UI ideas Relative-time formatting
    (Low / S / Feature)
29. ~~Surface ruleset mismatch warnings in the UI when replaying runs from~~ → routed to ROADMAP Parked ideas Web UI ideas Surface ruleset mismatch warnings
    different rulesets. (Medium / M / Feature)
30. ~~Show unknown-rate prominently for census runs (gate context).~~ → routed to ROADMAP Parked ideas Web UI ideas Show unknown-rate prominently
    (Low / S / Feature)
31. ~~Label UI runs distinctly in `runs --event-store web-scans.db` (the wave~~ → routed to ROADMAP Parked ideas Web UI ideas Label UI runs distinctly
    column is empty). (Medium / S / Feature)
32. ~~DKIM/ranges disabled-state honesty when the feed fails (make the stat~~ → routed to ROADMAP Parked ideas Web UI ideas DKIM/ranges disabled-state honesty
    cards reflect the warning). (Low / S / Feature)
33. ~~SSE live progress for long scans (scan.Budget-aware). (Medium / L / Feature)~~ → routed to ROADMAP Parked ideas Web UI ideas SSE live progress
34. ~~Auth upgrade path (passkey/OIDC) if the UI ever leaves the LAN.~~ → routed to ROADMAP Parked ideas Web UI ideas Auth upgrade path
    (Low / L / Feature)
35. ~~Cross-project: (repo: go-nix-helpers) record the registry-vs-locked-nixpkgs~~ → routed to ROADMAP Parked ideas Cross-project follow-ups go-nix-helpers (registry-vs-locked-nixpkgs templ lesson)
    templ lesson and the `templCliPackage` pin recipe. (Medium / S / Documentation)
36. ~~Cross-project: (repo: templ-components) `tc css sync` missing from released~~ → routed to ROADMAP Parked ideas Cross-project follow-ups templ-components (tc css sync)
    v1.27.2. (Medium / S / Documentation)
37. ~~Cross-project: (repo: go-appkit) doc note that core has no route registry~~ → routed to ROADMAP Parked ideas Cross-project follow-ups go-appkit (doc note: no route registry)
    or `/endpoints`. (Low / S / Documentation)
38. ~~Revisit the go-appkit STACK.md row if preset legs (otel/realtime) are ever~~ → routed to ROADMAP Parked ideas Cross-project follow-ups STACK.md: revisit the go-appkit row
    needed. (Low / S / Documentation)
39. ~~Adopt `nix build .#checks.x86_64-linux.<name>` (or `--rebuild`) in the~~ → routed to TODO_LIST Archive pass 2026-12-05 Adopt nix build .#checks.x86_64-linux.<name> (or --rebuild) in the close-out ritual
    session close-out so "0 flake checks" can never read as green again.
    (Medium / S / Quality)
40. ~~Add a worktree-diff step to the close-out ritual (catch generated~~ → routed to TODO_LIST Web UI (serve) follow-ups Add a worktree-diff step to the session close-out ritual
    artifacts like (d1)). (Medium / S / Quality)

## g) Questions I can NOT figure out myself

1. ~~**Where should the UI journal live when run via `nix run .#ui`?** Today it~~ → routed to TODO_LIST Web UI (serve) follow-ups Decide the nix run .#ui journal location
   is cwd-relative (`./web-scans.db`), which scatters journals across
   directories; `~/.local/state/google-domain-detector/web-scans.db` would give
   exactly one. I did not change it because it alters documented `serve`
   semantics — is a stable state directory the behavior you want, or is
   cwd-relative deliberate?

2. ~~**Is the docs `audit_max` pin at 328 acceptable, or must the archived corpus~~ → routed to TODO_LIST Operational Drain the docs audit-all ratchet
   be truly drained first?** I seeded it as a ratchet (my reading of the fleet
   rule: seed at the current count, only ever go down) after draining 28
   items. The alternative — leaving `audit-all` red — trains everyone to
   ignore the gate, but pinning 328 does hide a real historical claim that
   turned out false.

3. ~~**What is the intended LAN security posture now that the bind is proven?**~~ → routed to TODO_LIST Archive pass 2026-12-05 LAN security posture (owner question: trust-the-LAN default vs --auth required)
   `serve`/`nix run .#ui` bind all interfaces with auth OFF unless `--auth` is
   given, and this host trusts `eno1` wholesale. Should the non-localhost bind
   require `--auth` (or an explicit `--allow-lan`), or is trust-the-LAN the
   deliberate default for this machine?
