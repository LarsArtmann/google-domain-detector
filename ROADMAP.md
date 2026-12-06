# ROADMAP

Long-term direction and raw ideas not yet refined into actionable tasks.
Actionable short-term work lives in [TODO_LIST](TODO_LIST.md); feature
inventory in [FEATURES](FEATURES.md).

## Direction

1. **The census** (canonical plan: docs/planning/2026-11-10_06-18_*): the
   Tranco top-1M scanned through the user-scoped unbound resolver, in
   gated waves, journaled end to end, producing per-TLD coverage numbers
   and the verdict-flip delta feed — the sales signal.
2. **Whole-TLD reach**: .ch via the verified SWITCH TSIG pull (input
   ready), .uk via the Nominet DAA application (owner draft ready),
   .de via Tranco + the daily crt.sh fallback (DENIC refuses zone
   access outright — resolved-impossible 2026-11-10).
3. **Daily-driver UX**: doctor preflights (done), live progress (done),
   scoped exit codes (done), delta query (done), web UI `serve` (done);
   next: daily delta timer, lead scoring.
4. **Honest detection boundaries**: every evidence kind must pass the
   exclusivity test (docs/DOMAIN_LANGUAGE.md "Evidence boundaries");
   shared-CDN fronts are an accepted blind spot, never a guess.

## Open questions (owner decisions — not tasks)

- **Wave C GO/NO-GO** (and C only vs C + poisonfix-25 vs C + zone-ch
  batch 1). Everything is staged; single-flight is held until answered.
- **Census delta policy after ruleset V2** (`v2-2026-12-05`): re-baseline
  under V2 before comparing waves, or accept one round of cross-ruleset
  `--since` warnings against the V1 waves A/B?
- **Firebase static block granularity**: `199.36.158.0/24` is matched on
  the evidence of one observed address (`199.36.158.100`). Keep the /24
  (broader recall, unproven ownership) or pin to the observed address(es)
  until Google publishes the block?
- **ghs attribution**: `ghs.google.com` / `ghs.googlehosted.com` now
  yield **GCP certain**, but that frontend also serves Blogger and Google
  Sites custom domains. Is Google-operated hosting "GCP" for this
  product, or generic-Google / weak until proven App Engine or Firebase?
  (Same question for `web.app` / `firebaseapp.com`: "hosting-only, no GCP
  account" distinction.)
- **Fate of the `observation_views` read model**: retire it (no production
  reader; every `Open` pays its catch-up fold) or name its consumer?
- **LAN security posture**: `serve` / `nix run .#ui` bind all interfaces
  with auth OFF unless `--auth` is given — trust-the-LAN default, or
  require `--auth` / an explicit allow flag for a non-localhost bind?
- **www-strip rescan slot in wave C** (8-ask #4): the policy is decided
  (docs/census.md); whether wave C carries a rescan slot is the owner's call.
- **README embed of the demo GIF** (`assets/demo.gif` exists; README is
  the public sales page) and the GIF's move to a release asset.

## Parked ideas (not refined — do not treat as commitments)

- **HTTP second pass for fronted hosts** — an HTTP HEAD on a none-class
  domain behind a known CDN (Fastly) could read `x-goog-*`/`server`
  headers. Explicitly out of scope for a DNS-only tool; recorded here so
  the decision is not re-derived per surface (2026-12-05).
- **`--explain` output** naming the exclusivity test per evidence kind
  (why this record counts), and an explicit "unobservable" annotation for
  none-class domains behind known CDNs — an annotation, never a verdict.
- **"Google-operated hosting" vs "GCP customer"** as separate platforms in
  the evidence model (`ghs`, `web.app` prove the former).
- **`gstatic` / Google API surfaces** as a separate generic-Google signal
  candidate.
- **Firebase surface diagram** in `docs/` (Hosting, RTDB, Storage, App
  Hosting, ghs, static block, the Fastly blind spot).

- **CAA records as a Workspace fingerprint** — only if real-world evidence
  emerges (e.g. `caa record 0 issue "pki.goog"` correlates); no speculative
  probes (2026-11-10 decision).
- **Journal compaction** for multi-million-event stores: snapshot
  generation + tail-replay when a census db passes a few GiB. The 2.5M
  extrapolation (~3 GiB) says this can wait until after wave C.
- **Lead scoring v1**: rank workspace-certain × GCP-present × Tranco-rank
  into a scored lead list; needs a census run to tune weights.
- **DNSSEC-aware NXDOMAIN confidence**: if a resolver returns an authenticated
  denial of existence (AD bit with NSEC), an NXDOMAIN could be upgraded
  from "cache-dependent claim" to "verified fact" — needs the own-recursive
  resolver from the census to be worth prototyping.
- **Enrichment join**: imprint/contact crawl for the top-N matches
  (legal care: robots/ToS) or company-master-data cross-ref — post-census
  (06-09 §f12).
- **Dedup by registrant/organization** for portfolio-owned domain clusters
  — needs zone/WHOIS data first (06-09 §f13).
- **Prospects output mode**: domains → company-plausible names for
  outreach lists — needs scoping before anyone promises it
  (19-27 §f43); the detector proves _domains_, not companies.
- **GoReleaser binaries** — cross-platform release binaries beyond the
  nix + Homebrew-tap paths (E28 idea, 2026-11-11).
- **Journal metadata evolution**: causation/actor stamps
  (`event.WithCommandCausality`, `command.WithActor`), schema upcaster
  declarations, EventCatalog wiring — all deferred by design until the
  journal gains external consumers or its first payload evolution
  (docs/status/2026-11-11_17-43 §c/§g).
- **Verdict-flip alerting** (daily digest of delta-query output) — the
  delta query exists (`replay --since`); the digest/timer is unrefined.
- **Kith CRM delta retirement**: once census T16 (`replay --since`) is
  consumer-proven, the CRM script's own diff logic retires in favor of
  replay-based deltas (repo: crm; confirm the CRM side first).

## Web UI ideas (harvested 2026-11-28 — not refined)

Source: docs/status/2026-11-28_16-51_web-ui-green-store-split.md §f. Raw
ideas, no commitment; bounded work lives in TODO_LIST.

- Per-domain history page (CLI `show` equivalent) + row links.
- Wave/run filters + pagination on the census ledger.
- CSV/JSON export of the current results table.
- Compression middleware (gzip) for CSS/HTML.
- Favicon + page footer with version stamp.
- Scan history panel on the home page (last N web runs, links).
- Relative-time formatting ("2 min ago") with `<time datetime>`.
- Evidence table: copy-to-clipboard per record.
- Empty-state illustrations/copy for census-without-store.
- Mobile breakpoint pass on tables (cards instead of columns?).
- Consider `hx-boost` for snappy ledger navigation.
- Surface ruleset mismatch warnings in the UI when replaying runs from
  different rulesets (the CLI warns; the UI is silent).
- Show unknown-rate prominently for census runs (gate context).
- Link the legend explanations to DOMAIN_LANGUAGE.md anchors.
- Label UI runs distinctly in `runs --event-store web-scans.db` (the wave
  column is empty — add "ui" provenance? design decision).
- DKIM/ranges disabled-state honesty when the feed fails (warning exists;
  make the stat cards reflect it).
- SSE live progress for long scans (scan.Budget-aware).
- WebSocket-free realtime run counters during a scan.
- Auth upgrade path (passkey/OIDC) if the UI ever leaves the LAN.
- Compare-two-runs side-by-side view (beyond flips).
- Tranco-rank join view (lead scoring preview, parked in FEATURES).
- Multi-store browsing (several census snapshots side by side).
- Demo GIF of the UI for the README (demo-record.sh pattern).

## Cross-project follow-ups (repo-tagged)

- (repo: go-nix-helpers) Record the registry-vs-locked-nixpkgs templ
  lesson, feed the `templCliPackage` pin recipe back as a worked example
  (hash-compute rounds), and consider a `templ-freshness` + treefmt
  `*_templ.go` exclude bundle so consumers stop hand-wiring it.
- (repo: templ-components) `tc css sync` is missing from released
  v1.27.2 (repo main has it) — file with verify-before-filing; also
  report the v0.3.1123 tag anomaly (listed by `go list -m -versions`,
  rejected by `go get` as unknown revision).
- (repo: go-appkit) Doc note that core has no route registry or
  `/endpoints` (preset feature) — assumed otherwise initially.
- (repo: go-cqrs-lite) Projection host never settles on a census-scale
  journal; both halves are FILED with repros: #163 (2026-11-29,
  sqliteengine `ensureTypedStreamLog` backfill scans `meta_stream_log` on
  every open — Boot 12–122 s) and #164 (2026-11-29, `Stop`/`GracefulClose`
  return with the tail unfolded). Drafts in docs/review/2026-11-29_21-45_*.
  `runs`, `show`, `enrich` and the web UI work around it via
  `scanstore.RunLedger` / `LatestObservation` (Boot or point reads, no
  host). Track the releases in TODO_LIST.
- STACK.md: revisit the go-appkit row if preset legs (otel/realtime) ever
  become needed; core-only is what keeps the go 1.27.2 floor intact.
