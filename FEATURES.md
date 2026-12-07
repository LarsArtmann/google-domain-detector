# Features

Honest inventory of what google-domain-detector does, by status.
Last refreshed: 2026-12-05 (ruleset V2 + Firebase detection; every claim
re-read against the code that day).

## Status legend

- **FULLY_FUNCTIONAL** — code present AND working (tests pass or exercised).
- **PARTIALLY_FUNCTIONAL** — ships but has known gaps or missing pieces.
- **PLANNED** — no code yet; genuinely next on the build path.
- **WORTH_CONSIDERING** — parked; revisit on a demand signal or evidence.

There are no BROKEN or DISABLED rows today.

## FULLY_FUNCTIONAL

### Detection

- Batch DNS probe of apex + `www` per domain: MX, TXT/SPF,
  `google-site-verification`, CNAME, A/AAAA, NS, and a conditional
  `google._domainkey` DKIM probe (only when MX+SPF are silent; a TXT
  counts only when shaped like a DKIM key — `v=DKIM1` or `p=` — so an SPF
  redirect published at that name is not evidence) behind a
  bounded worker pool with per-domain timeouts and NXDOMAIN short-circuit.
- Name-existence oracle (`resolve.LookupExistence`): rcode-level wire
  query decides domain existence, immune to Go's NXDOMAIN/NODATA
  `IsNotFound` conflation (~90% of one census wave's NX verdicts were
  false before it); below an Exists verdict, record absence is ordinary
  absence, never an error.
- Workspace verdicts: MX to google.com/googlemail.com → **certain**;
  SPF include / DKIM → **likely** (free Gmail "send as" never upgraded).
- Ruleset stamp `v2-2026-12-05` (`classify.RulesetV2`) on every run and
  observation: V1 rules plus the M365 fingerprints, the Firebase kinds
  and the DKIM key-shape check; a V1-era observation cannot mean
  "no Firebase" / "no M365", and cross-ruleset `--since` deltas warn.
- Microsoft 365 fingerprints (evidence-only): MX under
  mail.protection.outlook.com and SPF include of spf.protection.outlook.com
  are recorded as `microsoft`-platform evidence so one scan paints the full
  email-stack picture — Microsoft evidence never upgrades a Google verdict.
- Google-hosted hint: a CNAME to `*.googlehosted.com` / `ghs.google.com`
  is recorded as generic Google evidence (`cname_googlehosted`) and never
  drives a GCP verdict — App Engine, Firebase, Blogger and Google Sites custom
  domains share that front.
- GCP verdicts: CNAMEs to run.app / appspot.com / web.app / firebaseapp.com /
  firebaseio.com / firebasestorage.app / firebasestorage.googleapis.com /
  hosted.app / cloudfunctions.net / storage.googleapis.com, NS under
  googledomains.com, and A/AAAA inside the published `cloud.json` GCP ranges
  or Firebase Hosting's published ingress address `199.36.158.100`
  (netip, v4-in-6 unmapped; the rest of its block is not claimed) — all **certain**.
- Documented blind spot: a Firebase Hosting apex behind Fastly is
  indistinguishable from any other Fastly customer, so it lands in
  none-class — "no Google evidence" is never "proven not on Firebase"
  (see docs/DOMAIN_LANGUAGE.md, "Evidence boundaries").
- Error taxonomy end to end: nxdomain / timeout / servfail / canceled
  classes in the summary, JSON DTO (`error_kind`), and the journal.
- Transient-failure retry (timeout/SERVFAIL once); NXDOMAIN never retried.

### Input & output

- Inputs: arguments, `--input FILE` (plain lists and CSV with a recognized
  domain column), stdin; dedup, first-seen order; bad rows skipped+counted.
- Chunked streaming input (4096/chunk): million-row lists never load whole.
- `enrich`: join the event-sourced journal back onto your input CSV —
  verdict columns appended, every original column preserved (no DNS in
  the join).
- Formats: table, json (full-evidence array), jsonl (streaming, completion
  order), csv, tsv, markdown, yaml, toml — enum drift-pinned to the
  renderer registries by test.
- `runs --format`: data formats carry FULL run IDs + raw run fields;
  table/markdown keep short IDs; data formats stay footer-free.
- Filters (`--only workspace|gcp|google|all`), colors
  (`--color auto|always|never`, NO_COLOR), totals footer on table/markdown,
  live per-domain progress on TTYs (pipes/jsonl stay byte-identical),
  `--max-runtime` whole-run budget (partial results still render, journal,
  and count; the summary names the never-scanned gap).
- Scriptable exit codes: usage errors exit 2 (incl. bad flag values);
  range-feed failures carry 75 (fetch) / 65 (corrupt).

### Journal (go-cqrs-lite)

- `scan --event-store`: append-only SQLite journal, one stream per domain
  (re-scans keep history) + one per run; sink retries 3× and reports
  dropped counts loudly; hostile record content is sanitized at the
  encode boundary and repaired at decode (invalid-UTF-8 TXT cannot poison
  the journal or the render path).
- `replay`: rebuild any run's report from the journal alone (zero DNS).
- `replay --since RUN_ID`: verdict-flip delta between runs (adoption /
  departure signal; errored lookups count as unknown, never departures).
- `replay --audit-excluded`: supersession audit — every domain whose
  last observation comes from an excluded run (run IDs or wave names),
  the mechanical poison check.
- `show <domain>`: the domain's latest observation straight from its journal
  stream (a point read through the same poison-repair decoder as `replay`:
  exact even when the read model lags, microseconds per domain after the
  boot). `runs`: the persisted run ledger with resumed-from links, with a
  journal-walk fallback when that ledger is empty. Neither waits for
  projection workers to settle (they never do on census-scale journals).
- `--resume ID|latest`: the journal IS the checkpoint.
- `--wave` stamps census waves into the journal; ruleset ID stamped on
  every run + observation (detection provenance).
- Ctrl-C drains: completed observations recorded, run record completed.
- Trust benchmark: 100k events — append ~5.3k/s, replay ~51k/s, 125 MiB.

### Ops

- `doctor` preflights: resolver answers (GDD_RESOLVER-aware), range feed
  loads (names the 75/65 family).
- GCP range feed: 24h disk cache (crash-safe atomic writes, 0600),
  stale-cache fallback, identifying User-Agent, `--ranges-url`/
  `--ranges-cache` overrides.
- `--resolver host[:port]` / `GDD_RESOLVER` for bulk runs (IPv6 addresses
  test-covered).
- `describe` battery: machine-readable CLI contract.
- Census machinery: `scripts/census-wave.sh` (detached waves with gate +
  cleanup + snapshots), external watchdog + heartbeat (`census-watchdog.sh`),
  manifest-coverage gate (`census-gate.sh --manifest`), unbound resolver
  lifecycle (`scripts/unbound.sh`, forwarder + TCP-upstream variants).
- Demo recorder: `scripts/demo-record.sh` — single-flight-guarded
  60-domain live scan recorded to an asciinema cast + a vhs-rendered
  GIF (`assets/demo.gif`: scan → runs → show → replay).
- Zone inputs: `.ch` zone pulled via public SWITCH TSIG keys (2,660,632
  apexes, sha256-pinned); daily crt.sh fallback for `.de` (systemd timer,
  plausibility-guarded).
- Distribution: `go install @latest`, Homebrew tap
  (`LarsArtmann/tap/google-domain-detector`), nix flake hermetic build.
- Offline test suite (fake resolvers, httptest feeds); BuildFlow-covered.

### Web UI (`serve`)

- `serve`: the detector in a browser — scan form, verdict legend, run
  ledgers — on an appkit service (graceful drain, `/health`,
  `/health/live`, `/health/ready`, `/version`). LAN-reachable by default
  (`--addr :8118`, all interfaces; `nix run .#ui` is the one-command flake
  entry point); optional `--auth USER:PASSWORD` basic auth
  (constant-time; doubles as CSRF cover on a shared LAN).
- Browser scans: paste a list (URLs/ports normalized, dedup, comments
  skipped), tune workers/timeout/ranges/DKIM per scan, single-flight
  enforced (a concurrent submission is refused, never joined), 1000-domain
  cap with a loud truncation warning, 10-minute budget. HTMX renders
  fragments; plain form posts get the full page (works without JS).
- Verdicts are DERIVED in the page from DNS evidence (never stored) and the
  domain language is preserved: unknowns are labeled unknown (never dead),
  "no Google usage found" is distinct from unknown.
- Store split (owner decision 2026-11-28): UI scans journal to their OWN
  store (`--event-store`, default `web-scans.db`); the census journal is
  browsed READ-ONLY (`/census` + `/census/{id}`: ledger + run summary, no
  DNS, no writes, no projection folding — the census journal's only writer
  is the CLI). `--census-store` names it; without the flag the UI
  auto-discovers `reports/census/census.db`, `scans.db`, then `census.db`
  in the working directory, so `nix run .#ui` from the repo needs no
  flags. `/runs` merges both journals (a `Journal` column); `/runs/{id}`
  replays UI runs and shows census runs' journal summary + the exact
  `replay` command for their verdicts.
- Dark mode (system-following with manual toggle), skip link, embedded
  compiled Tailwind (`/assets/app.css`); regenerated by
  `scripts/web-assets.sh` (devShell-pinned templ CLI) and freshness-gated
  by the flake (`checks.templ-freshness`).

## PARTIALLY_FUNCTIONAL

- Whole-TLD census (Tranco top-1M): waves A (ranks 1–100k) and B
  (100k–500k) COMPLETE — B closed 2026-11-15 20:05, pass-1 gate PASS
  first try (171,573 scanned + 11 unparseable + 228,416 resume-skipped =
  400,000 manifest exactly; unknown 1.43%; workspace certain 28,020 /
  likely 7,818, gcp 2,269); snapshot restore-verified incl.
  byte-identical journal replay; A's supersession audit left 25 poisoned
  domains queued for the correction pass. Wave C, poisonfix-25, and the
  census report's final distribution section chain behind the owner GO
  (single-flight law). Waves A/B ran under ruleset V1; every later run is
  V2 — absence of a V2-only kind in A/B rows is detector capability, not
  market fact.
  Census report skeleton: reports/census/REPORT.md.
- `.ch` scanning: zone input ready (2.66M apexes); the scan itself waits
  for the Tranco waves to free the single-flight.
- `.uk` zone access: Nominet application draft ready for owner review
  (docs/zone-data/nominet-uk.md); sending = owner action, scanning
  follows Files.com credentials.

## PLANNED

- Wave C (500k–1M) + poisonfix-25 correction + census closeout report.
- Firebase detection recall measured (sample of real Firebase-hosted
  custom domains, before/after V2) and the V2 rules' reach sized on the
  census journal — today the recall claim rests on live probes only.
- Evidence kinds from one source of truth (UI labels, README table,
  glossary row generated or guard-tested against the const block).
- README embed of the recorded demo GIF (assets/demo.gif exists; the
  embed decision is the owner's — README is the public sales page).

## WORTH CONSIDERING (parked)

- CAA / other record classes — only if a real fingerprint emerges.
- Journal compaction for multi-million-event stores.
- Lead scoring (workspace-certain × GCP × Tranco rank).
