# google-domain-detector — AGENTS.md

Detect Google Workspace / GCP usage for a domain list from public DNS alone.

## Stack (details in STACK.md)

- Go 1.27, single module `github.com/larsartmann/google-domain-detector`
- CLI: **cmdguard v5** (`internal/cli`) — typed flag structs, batteries on
- Output: **go-output** (`internal/render`) — blank imports self-register
  renderers; DNS: stdlib `net.Resolver` behind `resolve.Resolver`
- Event sourcing: **go-cqrs-lite** `system/v4` + `metaengine/v4`
  (`internal/scanstore`) — sqlite journal + Map-query projections
- Web UI: **templ-components** (templ + HTMX + Tailwind v4) on **go-appkit**
  core (`internal/web`) — UI store split from the census journal (law below)
- Ranges: gstatic cloud.json, 24 h disk cache, `net/netip` matching

## Commands

```bash
go build ./...    # build
go test ./...     # tests (offline: fake resolvers, httptest feeds)
buildflow         # quality gate (lint/format/test/repair) — covered repo
nix build         # hermetic build (vendorHash in flake.nix; nix-hash-fix repairs)
go run ./cmd/google-domain-detector scan --no-ranges example.com
nix run .#ui                        # web UI on :8118, all interfaces (LAN-reachable)
go run ./cmd/google-domain-detector serve --census-store scans.db   # same, from source
```

Event-sourced scans: `scan --event-store FILE.db` journals every run;
`replay --event-store FILE.db [--run ID]` rebuilds the report from the journal
alone, no DNS. Manual go uses the host-standard cache (owner directive
2026-11-29: `/mnt/buildcache` is THE cache for all Go projects, no per-project
tree under `~/.cache`): `export GOCACHE=/mnt/buildcache/go-build
GOMODCACHE=/mnt/buildcache/go-mod` — the session env already exports them. Web
assets are COMMITTED and freshness-gated (`checks.templ-freshness`): regenerate via
`nix develop -c scripts/web-assets.sh` after editing `views.templ` or bumping
`templ-components`/`a-h/templ` (it guards the templ CLI version; flake pin =
go.mod pin).

## Architecture map

| Package              | Owns                                                                                                                                                                                                                                                                                                                               |
| -------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/domain`    | Domain normalization/validation (URLs, ports, www-strip, punycode-in)                                                                                                                                                                                                                                                              |
| `internal/input`     | plain-list / CSV detection, header keyword match, dedup, Skipped reporting                                                                                                                                                                                                                                                         |
| `internal/classify`  | **all detection rules** — pure functions over record values; verdicts (Workspace certain/likely, GCP certain)                                                                                                                                                                                                                      |
| `internal/ranges`    | cloud.json parse/fetch/cache, CIDR membership (netip, 4-in-6 unmapped)                                                                                                                                                                                                                                                             |
| `internal/resolve`   | Resolver interface + PreferGo net.Resolver adapter                                                                                                                                                                                                                                                                                 |
| `internal/scan`      | worker pool, per-domain timeout, NXDOMAIN short-circuit, DKIM probe only when MX+SPF silent; `Options.OnResult` streams finished results to sinks (event store)                                                                                                                                                                    |
| `internal/render`    | go-output table formats + compact full-evidence JSON DTO                                                                                                                                                                                                                                                                           |
| `internal/scanstore` | event-sourced persistence via go-cqrs-lite `system.New` composition root: commands/events/deciders, metaengine projections, journal replay, verdict-flip delta (FlipDiff — errored lookups are unknowns, never departures)                                                                                                         |
| `internal/cli`       | cmdguard wiring; `runScan` takes injected deps (test seam); `domains.go` = streaming chunked input feeder; `show.go` = per-domain journal point-read; `serve.go` = web UI on appkit (LAN default, optional basic auth)                                                                                                             |
| `internal/web`       | browser UI: scan form + verdict tables + run ledgers. UI scans journal ONLY into `Config.WebStore`; `Config.CensusStore` is READ-ONLY, read via Boot (no projection host) as read model + per-run stream point reads. `/runs` merges both journals. Handlers build view models, `views.templ` renders; verdicts derived per render |

Rule changes go in `classify` (pure, table-tested). Probe orchestration
changes go in `scan`. Never put record-interpretation logic in `scan`.
Event-store schema changes go in `scanstore` (payloads are append-only
events — evolve, never rewrite).

- Library audit 2026-11-09 (point-in-time, re-verify vs go.mod): 22 LarsArtmann
  libs in `docs/review/libs/` (+ `index.html`, `scripts/audit-freshness.sh`, CI
  flag-drift check); cmdguard 56/100, go-output 31/100 then — re-audit before acting.

## Invariants (deliberate, do not "fix")

- Workspace verdict: MX (strong) → certain; SPF/DKIM (weak) → likely; DKIM counts
  only a key-shaped TXT (`classify.isDKIMKeyRecord`). Free Gmail "send as"
  produces SPF/DKIM without Workspace — never upgrade them.
- **UI/census store split (2026-11-28, owner decision):** UI scans journal
  into their OWN store (serve `--event-store`, default `web-scans.db`); the
  census journal is browsable READ-ONLY via `--census-store` (auto-discovered
  when absent) but the UI NEVER writes it — census `runs`, `--resume latest`,
  and the supersession audit assume census runs only. Never "simplify" the
  two configs into one.
- **Census reads skip the projection host (2026-11-29, measured):** read
  model ~10 ms, `RunByID` = one run stream ~200 µs (ruleset included); the
  browser never replays census verdicts (100k-row tables are the CLI's job).
  `Open` + `WaitProjectionsSettled` NEVER settles on census scale
  ("projections=running(processed=0)", 60 s budget, ~3 min wall) — settle-
  first reads hang then FAIL there while the model is complete. One boot per
  process (`RunLedger`); Boot costs ~12-27 s.
- GCP IP matching uses **cloud.json only**, never goog.json (google.com must
  NOT flag as GCP by address); sole static block: Firebase 199.36.158.100/32.
- Evidence passes the **exclusivity test** — a shared CDN (Fastly) is never
  evidence, so no "maybe Firebase"; see DOMAIN_LANGUAGE "evidence boundaries".
- `isSubdomainOf` requires a label boundary — `evil.google.com.evil.example`
  must never match. CNAME self-targets (LookupCNAME returning the host) are
  not evidence; CNAME lookup errors are never domain errors.
- Lookup failures set `Result.Err` **only when the domain yielded zero
  evidence**; a partial failure with evidence is normal, and bad input rows
  are skipped + counted, never run-fatal.

## Gotchas

- Scan/wave drain: use `pkill` — `kill` is a no-op builtin here; `pgrep` is
  not liveness, check `/proc`. The demo recorder counts as a scan.
- **The flake source is git-tracked-only:** `git add` every new file BEFORE
  `nix build`/`buildflow` (an untracked file shows as a compile error, and
  `nix-hash-fix` cascades into a false "hash mismatch"). Staged fixes live in
  the worktree, never `/tmp` (tmp cleaner); never leave `zz_*_test.go` behind
  (the daemon commits it).

- **Go's resolver conflates NXDOMAIN and NODATA into one `IsNotFound` error**
  ("no such host" for both; Go 1.27 constructs `errNoSuchHost` for each) —
  reading it as "the domain is dead" stamped ~90% of wave A's 22,010 NX
  verdicts false. Name existence MUST go through `resolve.LookupExistence`
  (rcode oracle); below Exists, sub-lookup IsNotFound is ordinary record
  absence (`isRecordAbsence`).
- **NEVER edit a bash script while a detached instance is mid-run** — bash
  reads by byte offset, so an in-place edit shifts the running instance's
  pending read into garbage (2026-11-13 nxfix wedge; edit/write rewrite the
  SAME inode). Replace via a NEW inode (`install -m 755 /tmp/new old`).
  Wedge recovery: `pkill` drain (`kill` is a no-op builtin here), run id from
  run1.stderr → `run-id`, re-run the gate with `--manifest`, snapshot, log.
- **Resolver lib lies**: DNS-over-TCP cannot be forced through Go's Dial
  callback (udp→tcp sends unprefixed data — TCP needs the hand-rolled wire
  client or `scripts/unbound-tcp.conf`), and DNSError.Server shows the
  resolv.conf address even when Dial sent the query to `--resolver` — never
  diagnose "the scan used the system resolver" from an error string.
- **metaengine dispatches ONE fold per (query, event type) — last registered
  wins** (`foldByEvent`, v4.23.0). `views.go` registers insert- AND update-
  shaped folds for `scan.domain_observed`; only the update fold runs (upsert,
  `Observations == 1`), and the insert fold declares the Map keyType
  `QueryKeyType()` reads — keep it or the read-model tests break.
- **Census ops live in `docs/census.md`** — pre-flight (exit 5; TCP waves set
  `GDD_PREFLIGHT_TRANSPORT=tcp`), single-flight (`pgrep -f 'gdd[^ ]* scan'`,
  tolerates dated binaries), detached `census-wave.sh` + watchdog, G4
  capacity, sink retry/drain, gates, cleanup, `.backup` snapshots, resume
  hazard, `GDD_MIN_ROWS` guard. Host also runs a resolver on `[::1]:53`;
  UDP:53 outages happen while TCP:53 lives. Provenance = embedded VCS stamp
  (`go version -m`), never `version` ("dev") — record stamp + sha256 in
  PROVENANCE.md. crtsh's wrong-root bug left
  `~/projects/reports/census/zone-data` (a REAL sibling project — never
  delete it); test the LITERAL embedded path, not a canonicalized one.
- cmdguard's flag-binding layer returns `fmt.Errorf`-wrapped SENTINELS, not
  `*v5.EnumError`/`*ExitError` structs — `errors.As` finds nothing;
  `internal/cli.Run` maps that family to usageError (exit 2) via `isFlagValueError`.
- **templ-generated Go must NOT import `github.com/a-h/templ` in the .templ
  import block** (the generator's header provides it; duplicate = `templ
  redeclared`). The PATH `templ` CLI can be NEWER than the go.mod pin (1123 vs
  1118): regenerate ONLY via version-guarded `scripts/web-assets.sh`;
  `go run .../cmd/templ` drags CLI-only deps (github.com/cli/browser) that
  must NOT enter go.mod. Value-returning templ helpers are plain Go funcs.
- Library sharp edges: `net.ParseIP` returns 16-byte v4-in-6 form
  (`ranges.Set.Contains` unmaps); cmdguard battery commands (`version`,
  `doctor`, `describe`) print to process stdout, not the injected writer;
  go-output's root module registers NOTHING (the blank imports in
  `internal/render` are load-bearing); `encoding/json/v2` jsontext ERRORS on
  invalid UTF-8 where v1 coerced. **jq here is a SHIM**: relative paths break,
  no auto-iterate (explicit `.[]`), `select(...)` drops nulls (count `// "none"`).
- `DomainObservedPayload` carries evidence only, never verdicts — they are
  derived by `classify.Result` methods (split-brain rule for every payload).
- **A hostile DNS record can poison journal decodability (2026-11-13, wave
  B):** invalid-UTF-8 TXT bytes made one event undecodable (breaking every
  journal fold) and its stdout line refused — wedging the wave 4.5 h. Defense:
  UTF-8 coercion at the scan boundary (`classify.SanitizeEvidence` /
  `scan.sanitizeResult`) and before `event.New`; decode-side CBOR repair
  (`scanstore/cborsanitize.go`, fixture-pinned; journal append-only). Route
  NEW payload-carrying types through the wrapper.
- Observation streams are per-domain (stream ID = domain name); run streams
  hold started/completed only — `RunByID` point-reads one. Replay keeps the
  LAST observation per domain per run and boots WITHOUT the projection host.
  Scan output preserves INPUT order, replay journal order — the e2e test
  compares parsed result SETS, never raw bytes.
- cqrs-lint: findings dispositioned inline at their site; F005/F007 anchor to
  the alphabetically FIRST scanstore file.
- **Read models lag the journal — folds live in projection workers, not
  dispatch** (proven 2026-11-14): a tail journaled without a host is invisible
  until the next `Open` drains it; `--resume` walks the journal and is immune.
- Event payloads use `event.Instant` (CBOR drops timezones, C013); every
  `event.New` stamps `event.WithSchemaVersion(1)` (D013). New events follow both.
- Binary flag names: `--ranges-cache` (not `--cache-path`), `--event-store`
  (env `GDD_EVENT_STORE`). `--resume latest` resolves to the most recently
  STARTED run (an aborted soak/pilot counts) and silently skips its
  observed domains — wave A lost 2,731/100,000 to it; waves run fresh or
  `--resume <run-id>`, and `census-gate.sh --manifest` catches gaps (exit 4).
- Raising the go.mod `go` directive can break the INSTALLED buildflow binary (its
  analyzers run the Go they were built with). Floor stays `go 1.27.2` (tidy ENFORCES
  it); ignore go-version-auto-configure's "major.minor only". BuildFlow#56: the
  pre-commit hook fails valid commits (its older embedded toolchain demands a `go mod
  tidy` the repo toolchain proves is a no-op) — verify via direct gates, commit
  `--no-verify`. agents-md-size counts one MORE line than `wc -l` (keep `wc -l` ≤ 219;
  `--fix` may auto-condense to the cap).
- docs-gates verdicts can differ between pre-commit hook (`--build-mode
  pre-commit --staged-only`) and a direct run — diagnose with a direct run.
- Session start: `gh run list --limit 3` before acting (the v0.1.0 tag sat on
  red CI unnoticed). Release law: local green gates do NOT substitute for CI
  green on the exact pushed commit — tag only after that CI run is green.
- gh's Go-resolved DNS dies intermittently on this host while SSH keeps
  working: retry later or use the documented `curl --resolve
  api.github.com:443:<IP>` + token pattern; SSH pushes are unaffected.
- BuildFlow's result cache replays FAILED steps verbatim — re-run with
  `BUILDFLOW_NO_RESULT_CACHE=1 -s <step>`; never two concurrent `-race ./...`
  lanes here (phantom failures).

## Git remotes

- `origin` → Forgejo `forgejo@evo-x2.home.lan:lars/google-domain-detector.git`
- `github` → `git@github.com:LarsArtmann/google-domain-detector.git` (mirror)

Push to both. The auto-commit daemon (pma) may commit mid-session — check
`git status` before committing; never assume.

Mixed-commit policy (daemon-swept bundles): junk-message bundles with
unrelated concurrent changes → `git reset --soft <daemon-commit>^` +
per-file commits; message-only amend (`--no-verify`) ONLY when the tree is
byte-identical. Never rewrite pushed history (mirror included) without
explicit approval.

## Downstream consumers (pointer)

- **lead-engine** (`/home/lars/projects/lead-engine`, GitHub LarsArtmann/lead-engine) consumes
  `google-domain-detector runs --format jsonl` and `google-domain-detector replay --format jsonl`
  only: it streams a replay end to end before its first write, tails stderr for the `wave`/`ruleset`
  stamps (a replay naming neither is warned about), reads an `error_kind` line (zero evidence) as a
  pure unknown, deems a confidence outside none/likely/certain malformed, never opens this journal.
  Saved wave jsonl confidence is verdict-internal with only the value spellings `certain`/`likely`
  (nxfix c1 certain-only; patch c3-c5 carry no confidence) — no line-level confidence field. Plan
  pointer: crm/docs/planning/2026-11-10_14-59_* (T16: CRM deltas retire into `replay --since`).
