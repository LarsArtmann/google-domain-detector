> **Live remainder:** claims about census `replay` in the browser and settle-first `show`/`enrich` are SUPERSEDED by docs/status/2026-11-29_10-48_runs-empty-census-ledger-read-path.md: `/census/<id>` now renders a journal summary plus the exact `replay` CLI command (a browser replay costs ~50 s per page at census scale), and `show`/`enrich` Boot instead of settling (settle never settles on the census journal). Everything else here is history; the living work lives in TODO_LIST.md and AGENTS.md.

# Status: Web UI green — store split, serve command, hermetic gates

**Scope.** This report VERIFIES, with commands run this session: full test
suite green (`go test ./...` — 11 packages ok), race-clean (`go test -race
./internal/web ./internal/cli`), vet + gofmt clean, `go build ./...` green
with the `go 1.27.2` floor intact through `go mod tidy`, `nix build` +
`nix flake check` ALL CHECKS PASSED (incl. the new `templ-freshness`
regenerate-and-diff gate and treefmt), the regen script's guard refusal
(exit 1 with PATH templ v0.3.1123 vs pin v0.3.1118) and its happy path
(byte-identical regeneration), and a LIVE smoke on `127.0.0.1:8777`:
`/health` returned `{"status":"up"}`, `/census` listed a CLI-seeded run,
`/census/<id>` replayed it (ruleset `v1-2026-11-10`, "unknown (servfail)"
preserved — never "dead"), `/` rendered the form, `/assets/app.css` served
125 KB. Census-journal immutability under a UI scan is pinned by
`TestWebStoreIsolationFromCensusStore`.

This report does NOT verify: a real browser (probes were HTTP-level
fetches — HTMX fragment swap asserted by headers/HTML shape, no JS
executed), a second LAN device, basic auth over a real network (unit tests
only), CI on any push (~~nothing was pushed this session~~ pushed to `origin` since — `origin/master` = `7a1e073` on 2026-12-05; the local `github/master` ref still sits at `53faecd`, so the mirror push-state review stays an open TODO row), the buildflow gate
(skipped deliberately: pre-commit hook known-broken, BuildFlow#56 — direct
gates run instead), performance against real DNS (tests use scripted
resolvers; the smoke scan's one domain returned servfail through the
possibly-idle forwarder), accessibility or mobile rendering, and load
behavior beyond the 1000-domain cap test. **Pinned: HEAD `2fe0259`
(2026-11-28 16:51 CET).**

Direct answers to the three review questions first:

- **What did I forget?** Nothing that breaks the shipped surface, but I
  shipped no mechanism behind the read-only census _promise_ (it is
  convention + tests, not a structural guard — see b1), no CSS-freshness
  gate (templ files are gated; the compiled stylesheet is not — b4), and I
  never asked before making `:8080` on all interfaces the DEFAULT (you said
  "LAN-reachable", and I chose the most open reading of it — g1).
- **What could I have done better?** Checked the flake's LOCKED nixpkgs
  templ version instead of the registry's before claiming "no pin needed"
  (cost one failed `nix flake check` + a pinned-CLI derivation); run
  `scripts/web-assets.sh` a second time the moment I wrote it (the 0444
  corpus bug only surfaced because I did — a habit, not a check I built
  in); and sketched the treefmt×freshness interaction before enabling both
  gates in one step.
- **What could I still improve?** Everything in (e): the biggest levers are
  structural read-only enforcement, the deltas (`--since`) view — the UI's
  real reason to exist for the CRM story — and browser-level verification.

## a) FULLY DONE

1. ~~**Store split (your Q2 decision) implemented and pinned by tests.**~~ done at `2fe0259`
   `web.Config.WebStore` receives every UI write; `Config.CensusStore` is
   browsed read-only (`/census`, `/census/{id}` via `scanstore.Boot` +
   `ReplayJournal`). `TestWebStoreIsolationFromCensusStore` seeds a census
   store via the real recorder, runs a UI scan, and proves the census
   journal still holds exactly the seeded run. Scope plumbing
   (`runScope`, `basePath/title/subtitle/missingStoreNotice`) keeps one
   render path for both ledgers.
2. ~~**Build green from red.** Fixed `@source` paths to the web package~~ done at `2fe0259`
   scope, copied the 27,918-line templ-components class corpus
   (`install -m 644` — module cache is 0444), compiled Tailwind 4.3.3 →
   125 KB minified `internal/web/static/app.css` (embedded via
   `//go:embed`), killed the duplicate-import build break (a .templ file
   must NOT import `github.com/a-h/templ` — the generator header provides
   it; gotcha documented in AGENTS.md).
3. ~~**templ version alignment.** PATH CLI was v0.3.1123 vs go.mod pin~~ done at `2fe0259`
   v0.3.1118 (nixpkgs carries 0.3.1118). Regenerated with a pinned CLI
   built from a throwaway module (`/tmp/templbin`) — NOT `go run`, which
   would drag CLI-only deps (`github.com/cli/browser` etc.) into go.mod.
   Committed output is stamped v0.3.1118.
4. ~~**`serve` command shipped** (`internal/cli/serve.go`): 11 flags~~ done at `2fe0259`
   (addr/event-store/census-store/workers/timeout/resolver/ranges-url/
   ranges-cache/no-ranges/no-dkim/auth), cmdguard registration verified by
   `serve --help`, appkit `Run(ctx)` lifecycle (SIGINT/SIGTERM → graceful
   drain), `WriteTimeout: appkit.NoTimeout` so minute-long scans don't die
   mid-render, free `/health`, `/health/live`, `/health/ready`, `/version`.
5. ~~**Optional basic auth** — `--auth USER:PASSWORD`, constant-time~~ done at `2fe0259`
   compares, `WWW-Authenticate` on 401; doubles as CSRF cover on a LAN
   (basic credentials are per-origin, so cross-site posts can't attach
   them). Unit-tested: 401 without/wrong creds, 200 with, spec validation.
6. ~~**Tests:** 15 web tests (parse/validate/render/full-page/HTMX-fragment/~~ done at `2fe0259`
   single-flight refusal/invalid+empty input/truncation warning/journaling/
   census isolation/replay/unknown-run/no-store notices/stylesheet/error
   messages) + 2 cli auth tests. Full suite + `-race` green.
7. ~~**Two latent UX/correctness bugs fixed in my own earlier code:**~~ done at `2fe0259`
   silent truncation now warns ("N domain(s) beyond the 1000-domain
   browser limit were not scanned"), and `joinWarning` no longer appends
   trailing ". " for empty additions.
8. ~~**Live smoke against a REAL census store** seeded via the actual CLI~~ done at `2fe0259`
   binary (`scan --event-store /tmp/smoke-census.db`): ledger row, full
   replay page (Run ID, Started, Ruleset, stat cards, evidence table,
   `unknown (servfail)` note), health JSON — all fetched over HTTP 200.
9. ~~**Hermetic build gates all green:** `vendorHash` relocked~~ done at `2fe0259`
   (`sha256-ui4Gl1…`), `enableTempl = true`,
   `enableTemplFreshnessCheck = true` with `templCliPackage` pinned to
   a-h/templ **v0.3.1118** (src hash via `nix flake prefetch`, vendorHash
   via one placeholder round — `sha256-SI3Y7eqw…`), treefmt `gofumpt`/
   `goimports` exclude `**/*_templ.go` so the Go formatters can never
   fight the regenerate-and-diff gate. `nix flake check`: all checks
   passed; `nix build` binary runs `serve --help`.
10. ~~**`scripts/web-assets.sh` regen contract** with a version guard that~~ done at `2fe0259`
    refuses skewed CLIs (proven exit 1), `templ fmt` before `generate`
    (generate bakes views.templ line numbers into error positions),
    corpus re-copy, Tailwind compile. Proven deterministic: rerun after
    `nix fmt` produced committed-identical outputs.
11. ~~**Docs updated everywhere it matters:** AGENTS.md (stack line, serve~~ done at `2fe0259`
    command + asset-regen ritual, `internal/web` architecture row, the
    **UI/census store-split invariant**, templ duplicate-import and CLI-
    skew gotchas), FEATURES.md (Web UI section under FULLY_FUNCTIONAL),
    README (public `serve` section), STACK.md (templ-components +
    core-appkit-over-`preset` rows with rejected alternatives, interfaces
    row, two decision-log entries), TODO_LIST.md (Web UI subsection).
12. ~~**Module hygiene:** `go mod tidy` clean (a-h/templ direct at~~ done at `2fe0259`
    v0.3.1118, go-appkit v0.13.1 direct), `go 1.27.2` floor preserved —
    the reason `go-appkit/preset` was rejected (its go.mod pins 1.27.4)
    is recorded in STACK.md.
13. ~~**LSP staleness handled per the documented ritual** (restart → 0~~ verified — session-scoped LSP action, no artifact; golangci-lint reports 0 issues on this code (2026-11-29 05-24 report §a5)
    errors project-wide; real gates outrank the pane).

## b) PARTIALLY DONE

1. ~~**Read-only census is a promise, not a mechanism.** `scanstore.Open`~~ → routed to TODO_LIST Web UI (serve) follow-ups OpenReadOnly for the census store
   still opens the census file read-write; nothing structural stops a
   future handler from writing it. Enforcement today = code convention +
   the isolation test. A `scanstore.OpenReadOnly` (or a wrapper type the
   views receive instead of a path) would make the invariant compile-time.
2. ~~**Census browsing surface.** Ledger + per-run replay only. No `--since`~~ → routed to TODO_LIST Web UI (serve) follow-ups Pagination or a cap for the UI ledger; the deltas and supersession-audit views have their own rows there, per-domain history is a ROADMAP Web UI idea
   delta view, no `--audit-excluded` poison surface, no wave filter, no
   pagination, no per-domain history (`show` equivalent).
3. ~~**Auth & transport security.** Basic auth only, optional and off by~~ → routed to TODO_LIST Web UI (serve) follow-ups Request body-size cap + rate limit on POST /scan (+ the CSP decision and web-assets.sh --check rows in the same section)
   default; no rate limiting, no request-body cap beyond the domain
   count, no TLS story (LAN plaintext assumed), no CSS-freshness gate for
   `app.css` (templ files are gated; the compiled stylesheet could go
   stale against a bumped templ-components corpus).
4. ~~**Browser verification.** HTTP-level smoke only; HTMX swap, dark-mode~~ → routed to TODO_LIST Web UI (serve) follow-ups Second-device LAN smoke (+ the Scripted-browser test row)
   toggle, spinner, `<details>` evidence expansion never ran in a real
   browser; no second-device LAN test.
5. ~~**serve × doctor.** The doctor battery has dns-resolver/ranges-feed~~ → routed to TODO_LIST Web UI (serve) follow-ups serve startup preflights
   checks, but `serve` doesn't preflight either at startup — a typo'd
   `--resolver` surfaces only on first scan.
6. ~~**Error UX under HTMX.** 401 (when `--auth` is set) and 5xx bodies~~ → routed to TODO_LIST Web UI (serve) follow-ups HTMX 401/5xx error-banner contract
   swap raw into `#results`; no `hx-target`/swap rules or status guard
   yet (TODO_LIST).
7. ~~**Release state.** The web UI is in no tagged release; FEATURES/README~~ → routed to TODO_LIST Web UI (serve) follow-ups Decide + cut the next release tag including the web UI (v0.2.0) (still only the v0.1.0 tag on 2026-12-05)
   describe an unreleased surface (v0.1.0 tag predates it).
8. ~~**AGENTS.md at 242 lines** vs the documented 220-line cap that~~ done: AGENTS.md is 218 lines by wc -l on 2026-12-05 (relocated into docs/census.md, 05-24 report §a9)
   buildflow `--fix` may auto-condense — content was added deliberately,
   the cap conflict is unaddressed.
9. ~~**The stale golangci_lint typecheck warnings** in the LSP pane~~ verified — LSP-pane-only staleness; golangci-lint reports 0 issues (2026-11-29 05-24 report §a5)
   (pre-go-appkit cache) still list as warnings; real gates are green,
   but the pane will look broken until the linter re-analyzes.

## c) NOT STARTED

1. ~~Second-device LAN smoke (phone/other host, with `--auth`).~~ → routed to TODO_LIST Web UI (serve) follow-ups Second-device LAN smoke
2. ~~HTMX 401/5xx error-banner handling.~~ → routed to TODO_LIST Web UI (serve) follow-ups HTMX 401/5xx error-banner contract
3. ~~CSP decision (appkit default ships without CSP; templ-components~~ → routed to TODO_LIST Web UI (serve) follow-ups CSP decision
   inline theme scripts need a nonce plan first).
4. ~~systemd unit / supervision for a persistent serve.~~ → routed to TODO_LIST Web UI (serve) follow-ups systemd unit / supervision for serve on the LAN host
5. ~~Deltas view (`replay --since` in the browser) — the CRM-facing story.~~ → routed to TODO_LIST Web UI (serve) follow-ups Deltas view
6. ~~Supersession audit surface (`--audit-excluded` in the browser).~~ → routed to TODO_LIST Web UI (serve) follow-ups Supersession audit page
7. ~~Per-domain history page (the CLI `show` equivalent) + clickable rows.~~ → routed to ROADMAP Parked ideas Web UI ideas Per-domain history page
8. ~~CSV/JSON export buttons on the results table.~~ → routed to ROADMAP Parked ideas Web UI ideas CSV/JSON export
9. ~~Rate limiting / request body-size cap on `/scan`.~~ → routed to TODO_LIST Web UI (serve) follow-ups Request body-size cap + rate limit on POST /scan
10. ~~Favicon (currently empty string).~~ → routed to ROADMAP Parked ideas Web UI ideas Favicon + page footer
11. ~~Screenshot/GIF of the UI for README (README is the sales page).~~ → routed to ROADMAP Parked ideas Web UI ideas Demo GIF of the UI for the README
12. ~~Compression middleware for the 125 KB CSS + HTML responses.~~ → routed to ROADMAP Parked ideas Web UI ideas Compression middleware
13. ~~Backup/rotation story for `web-scans.db` (census has snapshot~~ → routed to TODO_LIST Web UI (serve) follow-ups web-scans.db backup/rotation note
    tooling; the web store doesn't).
14. ~~Wave filter + pagination on the census ledger.~~ → routed to TODO_LIST Web UI (serve) follow-ups Pagination or a cap for the UI ledger
15. ~~Live progress (SSE) for long scans instead of a blocking spinner.~~ → routed to ROADMAP Parked ideas Web UI ideas SSE live progress
16. ~~Explicit no-JS e2e assertion beyond the full-page-post test.~~ → routed to TODO_LIST Archive pass 2026-12-05 Explicit no-JS end-to-end assertion beyond the full-page-post test
17. ~~serve startup preflights (resolver/ranges probes).~~ → routed to TODO_LIST Web UI (serve) follow-ups serve startup preflights
18. ~~Version footer on pages (Version currently only in UA + `/version`).~~ → routed to ROADMAP Parked ideas Web UI ideas Favicon + page footer
19. ~~CI verification that the new packages are covered on the mirror~~ → routed to TODO_LIST Detection & evidence (ruleset v2) Commit the Firebase/ruleset-V2 work and push HEAD to origin and github
    (nothing pushed this session; `gh run list` law applies before any
    release).
20. ~~`docs-health` HARVEST of this report's (f) list into TODO_LIST~~ verified — harvested by the 2026-11-29 05-24 session: 16 TODO rows + 23 ROADMAP UI ideas + 4 cross-project notes, freshness 0 unharvested (05-24 §a10)
    (the Web UI subsection exists; (f) goes further).

## d) TOTALLY FUCKED UP

Nothing is left broken, and nothing irreversible happened — but these
stumbles happened and were self-caught:

1. ~~**Wrong freshness assumption.** I checked the REGISTRY nixpkgs templ~~ incident record, no open action; the lesson is a ROADMAP Cross-project go-nix-helpers note
   (0.3.1118) instead of the flake's LOCKED nixpkgs (v0.3.1020) and
   briefly believed no `templCliPackage` pin was needed. One failed
   `nix flake check` exposed it; fixed with the pinned override
   (src+vendor hashes computed properly). Lesson: eval versions against
   the LOCK file, never the registry.
2. ~~**treefmt vs freshness gate conflict.** Enabling `enableTempl` turned~~ fixed in the same session with the **/*_templ.go formatters excludes (§a9)
   on treefmt's templ program AND the default-on gofumpt/goimports
   reformatted the committed `views_templ.go`, which the (also newly
   enabled) freshness gate then rejected — a formatter/freshness death
   loop I enabled in one step without sketching the interaction. Fixed
   with `**/*_templ.go` excludes; two more check cycles to converge.
3. ~~**`go run github.com/a-h/templ/cmd/templ generate` would have pulled~~ verified — caught before pollution; documented as an AGENTS.md gotcha (§a11)
   CLI-only deps into go.mod** (`github.com/cli/browser`, …). Caught by
   the missing-go.sum error before any pollution; worked around with a
   throwaway-module build; documented as an AGENTS.md gotcha.
4. ~~**Module-cache 0444 corpus file** made the regen script fail on its~~ fixed in the same session (install -m 644, §a10)
   second run (`cp: Permission denied`). The first `cp` had silently
   created a read-only file; only rerunning my own script caught it.
   Fixed with `install -m 644`.
5. ~~**First drafts were sloppy:** a `":": }` composite-literal syntax~~ incident record, no open action
   error in serve_test.go, and an `init(){}`/strconv placeholder hack in
   web_test.go — both mine, both fixed within minutes, neither survived
   to a green run.
6. ~~**My own earlier code had two real bugs** (silent truncation;~~ both fixed and pinned by tests in the same session (§a7)
   `joinWarning` trailing separator) — found while writing tests, fixed
   and pinned. This is why the test-first ritual exists; I wrote the
   code before the tests and the tests earned their keep immediately.
7. ~~**What did NOT get fucked up (deliberate note):** the census journal.~~ verified — record kept deliberately; no open action
   The one place where an accident would have been expensive (poisoned
   supersession, hijacked `--resume latest`) was split off BEFORE any
   writes existed, and the isolation is test-pinned. The flake's
   `gitTracked` fileset also meant the daemon's auto-commits made the
   nix build see a complete source tree throughout.

## e) WHAT WE SHOULD IMPROVE

1. ~~**Make read-only structural:** `scanstore.OpenReadOnly` (SQLite~~ → routed to TODO_LIST Web UI (serve) follow-ups OpenReadOnly for the census store
   `?mode=ro` or a capabilities wrapper) so "the UI never writes the
   census journal" is a type error, not a comment. Highest-value hardening
   left.
2. ~~**Gate the CSS like the templ files:** extend the regen script with a~~ → routed to TODO_LIST Web UI (serve) follow-ups web-assets.sh --check mode
   check mode (`web-assets.sh --check` diffing regenerated outputs) and
   wire it as a flake check or CI step — today only `*_templ.go` freshness
   is enforced; a bumped templ-components corpus silently stales
   `app.css`.
3. ~~**Sketch gate interactions before enabling two at once:** the~~ verified — recorded as an AGENTS.md law in the same session (§d2); no open action
   treefmt×freshness loop was foreseeable from "committed = raw generator
   output" alone. A one-line AGENTS.md law now states it; a `nix flake
   check` after EVERY flake edit (not batches) would have localized the
   failures faster.
4. ~~**Verify like a user:** add one Playwright (or scripted-browser) test~~ → routed to TODO_LIST Web UI (serve) follow-ups Scripted-browser test (+ the Second-device LAN smoke row)
   for the HTMX swap + theme toggle, and do the second-device LAN pass —
   HTTP fetches prove the server, not the experience.
5. ~~**serve preflights:** run the doctor's resolver/ranges probes at~~ → routed to TODO_LIST Web UI (serve) follow-ups serve startup preflights
   startup (warn, not fail) so a bad `--resolver` doesn't surface as a
   table of servfails.
6. ~~**HTMX error contract:** a shared error fragment + status-code guard~~ → routed to TODO_LIST Web UI (serve) follow-ups HTMX 401/5xx error-banner contract
   so 401/5xx render as banners (small, high-polish).
7. ~~**Ship the deltas view next:** `--since` is the product story (CRM~~ → routed to TODO_LIST Web UI (serve) follow-ups Deltas view
   consumes it); in the browser it becomes the thing you can send someone.
8. ~~**Report ritual:** harvest (f) into TODO_LIST promptly (the skill's~~ verified — harvested by the 2026-11-29 05-24 session (§a10); no open action
   close-the-loop rule) so timestamped reports don't become the only
   record.

## f) NEXT — 50 things to get done (grouped; a brainstorm, not a commitment)

**Harden the invariant (1–5)**

1. ~~`scanstore.OpenReadOnly` / capabilities wrapper for CensusStore paths.~~ → routed to TODO_LIST Web UI (serve) follow-ups OpenReadOnly for the census store
2. ~~`web-assets.sh --check` mode + flake/CI freshness gate for `app.css`.~~ → routed to TODO_LIST Web UI (serve) follow-ups web-assets.sh --check mode
3. ~~Request body-size cap + simple rate limit on `POST /scan`.~~ → routed to TODO_LIST Web UI (serve) follow-ups Request body-size cap + rate limit on POST /scan
4. ~~HTMX 401/5xx error-banner contract (shared error fragment).~~ → routed to TODO_LIST Web UI (serve) follow-ups HTMX 401/5xx error-banner contract
5. ~~serve startup preflights (resolver + ranges, warn-only).~~ → routed to TODO_LIST Web UI (serve) follow-ups serve startup preflights

**Verify like a user (6–10)**
6. ~~Second-device LAN smoke with `--auth` (phone or another host).~~ → routed to TODO_LIST Web UI (serve) follow-ups Second-device LAN smoke
7. ~~One scripted-browser test: HTMX fragment swap, spinner, theme toggle,~~ → routed to TODO_LIST Web UI (serve) follow-ups Scripted-browser test
`<details>` evidence expansion.
8. ~~Dark-mode + keyboard/a11y pass (skip link exists; check focus order).~~ → routed to TODO_LIST Web UI (serve) follow-ups Dark-mode + keyboard/a11y pass
9. ~~1000-domain scan end-to-end against a real resolver (timing + UX).~~ → routed to TODO_LIST Web UI (serve) follow-ups 1000-domain scan end-to-end
10. ~~Push + watch CI green on the exact commit before any release claim~~ → routed to TODO_LIST Web UI (serve) follow-ups Decide + cut the next release tag including the web UI (v0.2.0) (release law: push first, CI green on the exact commit)
(release law).

**Ship the product story (11–16)**
11. ~~Deltas view: pick two runs → `--since` flip table in the browser.~~ → routed to TODO_LIST Web UI (serve) follow-ups Deltas view
12. ~~Supersession audit page (`--audit-excluded` findings as a table).~~ → routed to TODO_LIST Web UI (serve) follow-ups Supersession audit page
13. ~~Per-domain history page (CLI `show` equivalent) + row links.~~ → routed to ROADMAP Parked ideas Web UI ideas Per-domain history page
14. ~~Wave/run filters + pagination on the census ledger.~~ → routed to TODO_LIST Web UI (serve) follow-ups Pagination or a cap for the UI ledger
15. ~~CSV/JSON export of the current results table.~~ → routed to ROADMAP Parked ideas Web UI ideas CSV/JSON export
16. ~~Decide + cut the next release tag including the web UI (v0.2.0).~~ → routed to TODO_LIST Web UI (serve) follow-ups Decide + cut the next release tag including the web UI (v0.2.0)

**Ops & lifecycle (17–22)**
17. ~~systemd unit (or on-demand decision) for serve on the LAN host.~~ → routed to TODO_LIST Web UI (serve) follow-ups systemd unit / supervision for serve on the LAN host
18. ~~`web-scans.db` backup/rotation note (mirror census snapshot ritual).~~ → routed to TODO_LIST Web UI (serve) follow-ups web-scans.db backup/rotation note
19. ~~Compression middleware (gzip) for CSS/HTML.~~ → routed to ROADMAP Parked ideas Web UI ideas Compression middleware
20. ~~Favicon + page footer with version stamp.~~ → routed to ROADMAP Parked ideas Web UI ideas Favicon + page footer
~~21. AGENTS.md back under the 220-line cap (or renegotiate the cap).~~ done — AGENTS.md is 219 lines (wc -l, 2026-11-28); census-ops detail moved into docs/census.md
22. ~~`gh run list` check + mirror push state review (nothing pushed today).~~ → routed to TODO_LIST Web UI (serve) follow-ups web-scans.db backup/rotation note (that row also carries the gh run list + mirror push-state review)

**Docs & process (23–27)**
23. ~~`docs-health` HARVEST: route (f) items into TODO_LIST/ROADMAP.~~ verified — harvested by the 2026-11-29 05-24 session (§a10); no open action
24. ~~Update `docs/status/2026-11-28_13-50_web-ui-build-status.md` — append~~ done: superseded banner + 50 inline verdicts, report archived (05-24 §a11; docs/status/archived/)
a "SUPERSEDED BY 16-51" note (ANNOTATE, not rewrite).
25. ~~Record the registry-vs-locked-nixpkgs templ lesson in~~ → routed to ROADMAP Parked ideas Cross-project follow-ups go-nix-helpers (registry-vs-locked-nixpkgs templ lesson)
go-nix-helpers docs or lessons.md (cross-project).
26. ~~Feed the `templCliPackage` pin recipe back to go-nix-helpers README~~ → routed to ROADMAP Parked ideas Cross-project follow-ups go-nix-helpers (templCliPackage pin recipe)
as a worked example (hash-compute rounds).
27. ~~STACK.md: revisit go-appkit row if preset legs (otel/realtime) ever~~ → routed to ROADMAP Parked ideas Cross-project follow-ups STACK.md: revisit the go-appkit row
become needed; note core-only consequence (no `/endpoints` registry).

**UI polish (28–33)**
28. ~~Scan history panel on the home page (last N web runs, links).~~ → routed to ROADMAP Parked ideas Web UI ideas Scan history panel
29. ~~Relative-time formatting ("2 min ago") with `<time datetime>`.~~ → routed to ROADMAP Parked ideas Web UI ideas Relative-time formatting
30. ~~Evidence table: copy-to-clipboard per record.~~ → routed to ROADMAP Parked ideas Web UI ideas Evidence table: copy-to-clipboard
31. ~~Empty-state illustrations/copy for census-without-store.~~ → routed to ROADMAP Parked ideas Web UI ideas Empty-state illustrations
32. ~~Mobile breakpoint pass on tables (cards instead of columns?).~~ → routed to ROADMAP Parked ideas Web UI ideas Mobile breakpoint pass
33. ~~Consider `hx-boost` for snappy ledger navigation.~~ → routed to ROADMAP Parked ideas Web UI ideas hx-boost

**Detection/UX honesty (34–38)**
34. ~~Surface ruleset mismatch warnings in the UI when replaying runs from~~ → routed to ROADMAP Parked ideas Web UI ideas Surface ruleset mismatch warnings
different rulesets (the CLI warns; the UI is silent).
35. ~~Show unknown-rate prominently for census runs (gate context).~~ → routed to ROADMAP Parked ideas Web UI ideas Show unknown-rate prominently
36. ~~Link the legend explanations to DOMAIN_LANGUAGE.md anchors.~~ → routed to ROADMAP Parked ideas Web UI ideas Link the legend explanations to DOMAIN_LANGUAGE.md
37. ~~Label UI runs distinctly in `runs --event-store web-scans.db` (wave~~ → routed to ROADMAP Parked ideas Web UI ideas Label UI runs distinctly
column is empty — add "ui" provenance? design decision).
38. ~~DKIM/ranges disabled-state honesty when the feed fails (warning~~ → routed to ROADMAP Parked ideas Web UI ideas DKIM/ranges disabled-state honesty
exists; make the stat cards reflect it).

**Library feedback & upstream (39–42)**
39. ~~File templ-components issue/PR: `tc css sync` missing from released~~ → routed to ROADMAP Parked ideas Cross-project follow-ups templ-components (tc css sync)
v1.27.2 (repo main has it) — with verify-before-filing.
40. ~~Report the v0.3.1123 tag anomaly (listed by `go list -m -versions`,~~ → routed to ROADMAP Parked ideas Cross-project follow-ups templ-components (v0.3.1123 tag anomaly)
rejected by `go get` as unknown revision) upstream if reproducible.
41. ~~go-nix-helpers: consider a `templ-freshness`+treefmt `*_templ.go`~~ → routed to ROADMAP Parked ideas Cross-project follow-ups go-nix-helpers (templ-freshness + treefmt exclude bundle)
exclude bundle so consumers don't hand-wire it (I did it manually).
42. ~~go-appkit: doc note that core has no route registry/`/endpoints`~~ → routed to ROADMAP Parked ideas Cross-project follow-ups go-appkit (doc note: no route registry)
(preset feature) — I assumed otherwise initially.

**Stretch / parked (43–50)**
43. ~~SSE live progress for long scans (scan.Budget-aware).~~ → routed to ROADMAP Parked ideas Web UI ideas SSE live progress
44. ~~WebSocket-free realtime run counters during a scan.~~ → routed to ROADMAP Parked ideas Web UI ideas WebSocket-free realtime run counters
45. ~~Auth upgrade path (passkey/oidc) if the UI ever leaves the LAN.~~ → routed to ROADMAP Parked ideas Web UI ideas Auth upgrade path
46. ~~CSP with nonces for templ-components inline scripts.~~ → routed to TODO_LIST Web UI (serve) follow-ups CSP decision
47. ~~Compare-two-runs side-by-side view (beyond flips).~~ → routed to ROADMAP Parked ideas Web UI ideas Compare-two-runs side-by-side
48. ~~Tranco-rank join view (lead scoring preview, parked in FEATURES).~~ → routed to ROADMAP Parked ideas Web UI ideas Tranco-rank join view
49. ~~Multi-store browsing (several census snapshots side by side).~~ → routed to ROADMAP Parked ideas Web UI ideas Multi-store browsing
50. ~~Demo GIF of the UI for the README (demo-record.sh pattern).~~ → routed to ROADMAP Parked ideas Web UI ideas Demo GIF of the UI for the README

## g) QUESTIONS ONLY YOU CAN ANSWER

1. ~~**Guardrail level for the open default:** `serve` currently binds~~ → routed to TODO_LIST Archive pass 2026-12-05 LAN security posture (owner question: trust-the-LAN default vs --auth required) — the default port is :8118 since 2026-11-29, not :8080
   ~~`:8080`~~ `:8118` on all interfaces with auth OFF unless `--auth` is passed. You
   said LAN-reachable — but do you want an unauthenticated LAN bind to
   require an explicit flag (e.g. `--allow-public-scan`), or is
   trust-the-LAN the intended posture and I should leave it?
2. ~~**Is `web-scans.db` a first-class journal or a UI sidecar?** Today the~~ → routed to ROADMAP Parked ideas Web UI ideas Label UI runs distinctly in runs --event-store web-scans.db
   CLI's `runs`/`show`/`enrich`/`replay` work on it if pointed at it, but
   docs treat it as UI-only. Should web runs eventually mix into census
   reporting (wave="ui"), or stay a separate truth the census tooling
   ignores?
3. ~~**Release timing:** should the web UI ship in the next tag (v0.2.0)~~ → routed to TODO_LIST Web UI (serve) follow-ups Decide + cut the next release tag including the web UI (v0.2.0)
   now that gates are green, or hold until the deltas view (11) lands so
   the release story is "the UI that shows adoption flips"?

---

_Report ritual: written 2026-11-28 16:51 CET, pinned to `2fe0259`. The
auto-commit daemon sweeps this file; no manual commit per the harness
contract. (f) is HARVEST input for TODO_LIST — items 1–5 and 23 map to the
existing Web UI subsection._
