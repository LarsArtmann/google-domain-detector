# TODO List

Short- and mid-term improvement tasks for google-domain-detector. Status
markers: `[ ]` open, `[~]` in progress, `[x]` done. Done rows are deleted
on sight — completed work lives in CHANGELOG.md and the status reports,
never here. Owner questions live in ROADMAP.md "Open questions".

## Census: Tranco top-1M (plan: docs/planning/2026-11-10_06-18_tranco-1m-census-event-sourced.md; execution canon: docs/planning/2026-11-14_00-42_SUPERB-census-closeout-pareto-plan.md)

Single-flight law: exactly ONE `gdd scan` at a time
(`pgrep -f 'gdd[^ ]* scan'` before every launch). Chain order:
B → B gate → (T14 if FAIL) → wave C → poisonfix-25 → closure audit →
T15 final → closing report.

- [~] T12–T13 Waves B (100–500k), C (500k–1M) with pilot gates — **B DONE**:
  attempt 5 completed 2026-11-15 20:05 after 12.2 h (zero reboots, zero
  alarms), pass-1 gate PASS on the FIRST try (no cleanup loop): 171,573
  scanned + 11 unparseable + 228,416 resume-skipped = 400,000 exactly;
  workspace certain 28,020 / likely 7,818, gcp 2,269, errors 7,063; run
  `01M7EZJSEJKXNSPNEQ4401AE3S`; snapshot restore-verified on a copy
  (sha256 OK, integrity ok, replay reproduces the live summary
  byte-identically). C launches after owner GO (row below).
- [~] Wave C chain GO (owner, 2026-12-06) — **C LIVE since 2026-12-07 02:44**
      (binary gdd-20261206 = `f83667d`, ruleset v2, w4/10s via the TCP
      forwarder :5354, out-dir reports/census/waves/tranco1m-c, watchdog
      attached; ~35 h, poll monitor.log, never edit the running scripts).
      Note: the wrapper scans with `--no-ranges`, so C records CNAME/NS
      Firebase kinds but no `ip_firebase_range` (comparable with A/B).
      Then: C (500k–1M) + poisonfix-25 +
      zone-ch batch 1, unattended. Launch: C3 via census-wave.sh with
      `GDD_PREFLIGHT_TRANSPORT=tcp`, ~35 h at the calibrated rate; pre-flight,
      PROVENANCE-stamped binary with the `v2-2026-12-05` stamp, watchdog,
      gate + snapshot between waves; older reports (08-57 item 7, 11-12
      hardening item 8) point at the same launch.
- [ ] T11-poisonfix Correction pass for the poisoned supersessions —
      READY (audit-derived **25 domains**: c4 10 + c5 15; pilot/soak3 0):
      input = `reports/census/waves/tranco1m-a-poisonfix.txt`, fresh
      binary, after wave C frees the single-flight + owner go. Closure
      proof: `replay --audit-excluded <4 run IDs>` reports 0 poisoned.
- [ ] T14 Unknown-cleanup loop per wave (<0.5% unknown), armed
      automatically on a wave-gate FAIL.
- [~] T15 Census report (journal-derived) — skeleton written:
  reports/census/REPORT.md (17-run inventory, excluded runs pinned,
  supersession accounting, wave tallies). Final whole-census
  distribution section lands after wave C + poisonfix close.
- [ ] Ruleset transition into the wave-C binary: `classify.CurrentRuleset`
      is `v2-2026-12-05` (M365 + Firebase kinds + DKIM key-shape check);
      stamp the V2 id into the wave-C `reports/census/unbound/PROVENANCE.md`
      entry and the run inventory of REPORT.md (ruleset inventory note is
      in place since 2026-12-05). `--since` against V1 waves warns —
      expected, see docs/census.md "Waves".
- [ ] Skip-union design prework + the §g1 multi-run skip-union
      authorization ask (2026-11-22 14-08 report §f13/§f14): IF the
      owner GO is likely — journal-side union of N runs'
      observed streams + resume CLI shape, designed BEFORE wave C so a
      mid-C death resumes cheap.

## Whole-TLD coverage (the "all active .de/.ch/.uk" goal)

- [~] .uk (~10.5M): Nominet zone access — draft ready for owner review
  (docs/zone-data/nominet-uk.md). Sending the email + MiTek ID
  verification = OWNER action; scanning follows the Files.com
  credentials.
- [ ] Scan `zone-ch.txt` (2,660,632 apexes) when the Tranco waves free
      the single-flight — LAUNCH PREP DONE (R3.1/R3.2, 2026-11-14:
      docs/census.md "zone-ch launch prep": separate zone-ch.db,
      6 × 450k batches ≈ 8 days, pilot-gated, ~10.5 GiB, post-C slot;
      re-verify the manifest sha before launch).

## Code & library

### Detection & evidence (ruleset v2)

Harvested from docs/status/2026-12-05_19-58_firebase-detection-and-evidence-boundaries.md §f
(2026-12-05, docs-health HARVEST; items 1–5, 7, 18, 33–35, 39, 43, 45 landed
and are not re-rowed; the owner questions are in ROADMAP "Open questions").

- [ ] Commit the Firebase/ruleset-V2 work and push HEAD to `origin` AND
      `github`; watch CI green on the exact pushed commit (release law —
      local gates do not substitute).
- [ ] Fix the DKIM false positive: require the TXT at `google._domainkey`
      to look like a DKIM key (`v=DKIM1`, `p=`), not any TXT — DONE in the
      working tree 2026-12-05 (`classify.isDKIMKeyRecord`, regression test
      `TestClassifyDKIM`: `v=spf1 redirect=...` no longer scores Workspace);
      delete this row with the commit above.
- [ ] Query the census journal (`reports/census/census.db`) for domains
      whose observations carry `googlehosted` / `web.app` / `199.36.158.100`
      / `ghs.google.com` CNAME targets to size the new rules' real reach:
      how many rows `cname_firebase_db` and `ip_firebase_range` would add,
      how many domains carry a `ghs.google.com` hint,
      and whether `firebase.com` is now double-evidenced.
- [ ] Sample N real Firebase-hosted custom domains and measure the
      detection rate before/after V2 — the "detects Firebase well?" claim
      rests on 8 hand-picked probes; quantify it.
- [ ] Measure the `--no-ranges` blind-spot size on a small sample (a
      `*.web.app` host is invisible with `--no-ranges` because the static
      Firebase block is gated by the same nil-set as the feed).
- [ ] Verify `cname_firebase_db` against a real project that CNAMEs to
      `*.firebaseio.com`; same for `firebasestorage.app` and `hosted.app`
      (no live true positive observed yet — the zones have no wildcard);
      record explicitly if no example exists. Evaluate Firebase App
      Hosting region patterns for future tightening.
- [ ] Guard test: every `EvidenceKind` has a UI label (kill the silent
      `string(kind)` fallback drift in `internal/web/views.templ`), plus a
      web-level test that a fake scan carrying `ip_firebase_range` renders
      the label, and an e2e/journal test that a firebase-only domain
      round-trips through `replay` unchanged.
- [ ] Fuzz `isSubdomainOf` / `normalizeHost` (cheap, high trust) next to
      the `RunByID` fuzz row below.
- [ ] IPv6: no Firebase ingress block is considered — add handling or a
      comment stating why the static block is IPv4-only.
- [ ] Single source of truth for evidence kinds + human labels: today the
      const block, the DOMAIN_LANGUAGE row, the README table, the FEATURES
      bullet and the UI label map are five hand-kept copies; consider
      generating the kind list everywhere from the const block (and a
      `classify/README.md` mapping kind → surface → verdict weight).
- [ ] Review the `firebase.go` / `ip.go` split: `inFirebaseHosting` is
      address matching (a `ranges` concern) living in `classify`; check
      against go-structure-linter and decide whether the static block
      belongs in a versioned data file rather than a Go literal.
- [ ] `--no-ranges` semantics: decide "no feed" vs "no address evidence"
      (a `--no-firebase-block` flag split, or document the coupling as
      deliberate in the flag help text).
- [ ] Reserve evidence-kind stability explicitly: kinds are journal
      payload values, so renaming one is a schema event — state it in
      DOMAIN_LANGUAGE "Schema version" (the ruleset-bump rule is already
      in docs/census.md "Waves").

### Web UI (`serve`) follow-ups

Harvested from docs/status/2026-11-28_16-51_web-ui-green-store-split.md §f
and docs/status/2026-11-29_10-48_runs-empty-census-ledger-read-path.md §f
(2026-11-28/29, docs-health HARVEST; deduped 2026-12-05 — the 10-48 list
re-rowed ~14 of these verbatim). Bounded rows stay here; speculative UI
ideas went to ROADMAP.

- [ ] `scanstore.OpenReadOnly` for the census store: today the read-only
      rule is convention + tests (the UI Boots it without the projection
      host, which is what keeps it read-only); wrap the census store in a
      capability wrapper so a writer path cannot compile against it.
- [ ] `web-assets.sh --check` mode + a flake/CI freshness gate for
      `internal/web/static/app.css` (recompile and diff, mirroring
      `templ-freshness`).
- [ ] Request body-size cap + a simple rate limit on `POST /scan`.
- [ ] HTMX 401/5xx error-banner contract: one shared error fragment,
      because a refused or failed request currently swaps a raw body
      into `#results`.
- [ ] serve startup preflights (resolver + ranges feed), warn-only.
- [ ] Second-device LAN smoke: phone or another host hitting
      `serve --auth` over the LAN (DNS form flow + dark mode on a real
      browser; localhost-only so far).
- [ ] Scripted-browser test: HTMX fragment swap, spinner, theme toggle,
      `<details>` evidence expansion in one end-to-end pass.
- [ ] Dark-mode + keyboard/a11y pass on the ledger columns (skip link
      exists; check focus order).
- [ ] 1000-domain scan end-to-end against a real resolver (timing + UX).
- [ ] Deltas view: pick two runs → `--since` flip table in the browser
      (census T16's delta logic retires into this).
- [ ] Supersession audit page: `--audit-excluded` findings as a table.
- [ ] Decide + cut the next release tag including the web UI (v0.2.0).
      Release law: push first, watch the exact commit's CI run green.
- [ ] `web-scans.db` backup/rotation note (mirror the census snapshot
      ritual) plus a `gh run list` + mirror push-state review.
- [ ] CSP decision: appkit's default SecurityHeaders ship WITHOUT a CSP;
      templ-components inline scripts (theme toggle) need a nonce if one
      is added — coordinate with httputil's nonce support before
      enabling.
- [ ] Decide the `nix run .#ui` journal location: state dir
      (`~/.local/state/google-domain-detector/web-scans.db`) vs the
      cwd-relative default, then document the chosen behavior. (Census
      auto-discovery is cwd-relative by the same rule; add
      `--census-store` to the `nix run .#ui` docs for non-repo working
      directories.)
- [ ] systemd unit / supervision for `serve` on the LAN host (owner
      decision: run persistently vs on-demand).
- [ ] Add a worktree-diff step to the session close-out ritual so
      generated artifacts (the buildflow tailwind `styles.css` class)
      are caught before they reach git.
- [ ] Pagination or a cap for the UI ledger once `web-scans.db` has
      hundreds of runs (today it renders all rows); a `Journal` filter on
      `/runs` (`?journal=census`) instead of two pages.
- [ ] A "copy CLI command" affordance next to the census CLI hint; show
      `Counts.GenericGoogle` per run in the ledger (today:
      certain/likely/GCP/unknowns only).
- [ ] Golden-file test for the ledger HTML (column order, Journal labels);
      a unit test that `--no-census` never touches the journal file (mtime
      unchanged); a test asserting the UI's single-flight guard still holds
      with the census boot in a goroutine.
- [ ] Census boot UX: `--census-auto-refresh` / a "Check again" button on
      the boot notice; log the census boot duration + outcome at INFO;
      fail `serve` fast (or warn loudly) when `--census-store` names a path
      that does not exist (today a typo degrades to "no journal"); alert
      (WARN) when auto-discovery picks a store other than the runbook
      home; surface the read-model checkpoint age on `/census` when it
      lags the journal head (needs a cheap head probe).
- [ ] Add `RunLedger`-style Boot reads to `audit` / `--audit-excluded` if
      it settles today; add a "journal" column to the CSV/JSON run output
      for parity with the UI; make `replayErrorMessage` cover `ErrNoRuns`
      for the merged route.
- [ ] Consider retiring `.buildflow-baseline.json`'s single entry once
      the demo GIF moves to a release asset (the baseline is a
      single-step artifact, not staleness).

### Journal read path (go-cqrs-lite)

- [ ] Decide the fate of the `observation_views` read model
      (`internal/scanstore/views.go`, `CollectionObservations` + its two
      folds): since `show`/`enrich` point-read the journal, no production
      code reads it, yet every `Open` still pays its catch-up fold —
      retire it (and the `foldByEvent` gotcha in AGENTS.md) or name its
      consumer (ROADMAP, open questions).
- [ ] `LatestObservation`: take the last `scan.domain_observed` event by
      type, not the stream's last event.
- [ ] `runs` can list a finished run as not completed — observed, not
      just suspected: `TestRunLedgerReadsReadModelThenJournal` fails about
      2 in 40 runs with `Completed:false` right after `GracefulClose`: the
      `scan_completed` fold had not landed in the run ledger read model.
      Fix direction: `RunLedger.Runs` confirms every run the model reports
      as open with a `RunByID` point read (about 200 µs each) instead of
      trusting the fold; keep the test as the regression. Upstream half:
      go-cqrs-lite#164.
- [ ] Guard test: `event.DecodePayloadAuto[DomainObservedPayload]` may
      appear only inside `decodeObserved` (`internal/scanstore/cborsanitize.go`)
      — a package-source assertion so no new read site bypasses the poison
      repair again.
- [ ] Bench `enrich` on a ≥10k-row CSV against the census journal (one
      `EventStore().Load` per row now; unmeasured); `bench` `RunLedger.Runs`
      on a cold cache so the 12–122 s spread is documented; both on a
      snapshot, never during a wave.
- [ ] Retire `showAfterScan` in `internal/cli/cli_show_test.go` and its
      "projection catch-up" comment: `show` no longer races a fold.
- [ ] De-precondition `TestShowAndEnrichReadUnfoldedTail`: drop the
      `metaengine.NewReader` reach-in asserting that an unhosted write
      never folds and keep only the contract.
- [ ] Slow-boot feedback for `show`/`enrich`/`runs`: one "opening
      journal…" line once Boot exceeds ~5 s (cold census boot measured at
      2 m 16 s with no output).
- [ ] `scanstore` tests for a store whose checkpoint is AHEAD of the
      journal (corrupt/restored snapshot); fuzz `RunByID` with hostile
      stream payloads (invalid UTF-8) to confirm the CBOR sanitizer covers
      the point-read path too.
- [ ] Add `scripts/census-read-smoke.sh`: wall-time-budgeted Boot, `runs`,
      `show`, `RunByID` against the real census journal; never during a
      wave.
- [ ] Track go-cqrs-lite#163 — sqliteengine `ensureTypedStreamLog`
      backfill scans `meta_stream_log` on every open (filed 2026-11-29
      with the partial-index fix, repro at v4.8.0 / v4.9.2 / master): when
      a release ships, bump the sqliteengine pin, re-measure Boot on the
      census journal, and drop the cold-boot cost from the read-path docs.
- [ ] go-cqrs-lite projectionhost: ship a settled/catch-up API (e.g.
      `Host.WaitUntilSettled`) so consumers do not hand-roll poll loops —
      this repo's interim is `scanstore.WaitProjectionsSettled`
      (projections.go), pinned by
      `TestWaitProjectionsSettledMakesUnfoldedJournalVisible`. ISSUE
      FILED as go-cqrs-lite#136 (2026-11-14, boot-side half) and #164
      (2026-11-29, `Stop`/`GracefulClose` return with the tail unfolded —
      the `runs` symptom): draft at
      docs/review/2026-11-29_21-45_close-leaves-journal-tail-unfolded-issue-draft.md.
      When releases ship, bump the pins and replace `WaitProjectionsSettled`
      with the upstream API. (repo: go-cqrs-lite)
- [ ] Report the `tagalign`/golines contradiction upstream to BuildFlow#56
      (one canonical must win). (repo: buildflow)
- [ ] Auto-commit daemon: confirm it is alive when the worktree stays
      dirty for hours with HEAD unchanged (observed 2026-11-29 16:00–20:34
      and again on 2026-12-05). (repo: pma)
- [ ] M365 user-facing surface, post-census (decision record
      docs/review/2026-11-14_02-18-ruleset-v2-m365-provenance-decision.md,
      "Adjacent question"): a render-side tally or a `Counts` v2
      extension (journal payload schema change — never mid-census), and
      the parked Microsoft DKIM selector probe. The provenance stamp
      itself is DONE (`v2-2026-12-05`).

## Operational

- [ ] Drain the docs `audit-all` ratchet: `.docs-gates.json` pins
      `audit_max` at 226 unharvested historical items (2026-12-06: 221 after the drain, +5 because archiving 16 reports under the struck-route form moved their token-match load onto renamed TODO rows — drain them next pass).
      Every docs pass must land inline verdicts or TODO_LIST/ROADMAP rows
      for a slice and then RATCHET THE PIN DOWN; never raise it.
      `docs-gates freshness . --audit-all --explain-item <needle>` shows
      the token math per item.
- [ ] BuildFlow#56 fleet fix (owner approval gate): the installed
      buildflow binary still fails valid commits (its embedded older
      toolchain demands a `go mod tidy` that the repo's toolchain proves
      is a no-op) — the pre-commit hook stays bypassed (`--no-verify` +
      direct gate runs) until rebuilt. Verify via direct gates.
- [ ] PSI launch gate formalization (2026-11-15 14-37 report §e2):
      census-wave.sh reads /proc/pressure/memory avg10 before preflight
      and refuses to launch above `GDD_MIN_PSI` (default 10) — today it
      is operator discipline only; it worked because this session chose
      to enforce it.
- [ ] scripts/census-relaunch.sh ritual encoder (2026-11-15 14-37 report
      §e1): encode the whole relaunch ritual (archive forensics, restart
      forwarder, probe, launch with the FULL env prefix, verify the six
      monitor lines, attach watchdog) into one reviewed script. Implement
      post-B; never touch live census scripts mid-wave.
- [ ] NOTES.md backup ritual (2026-11-15 14-37 report §e5): reports/ is
      gitignored — at census close, sha256-sidecar
      reports/census/unbound/NOTES.md (the PROVENANCE.md pattern) or
      copy its durable sections into a tracked doc.
- [ ] Anchor-regex measurement lesson (2026-11-15 14-37 report §e4):
      unanchored `:53` patterns match local ephemeral ports 53xxx as
      peers — phantom 192.168.1.150:53 conns and double-counted TCP
      samples. Cross-project lesson: record in crush-config
      references/lessons.md (committed there by policy, never in-session).
- [ ] census-gate.sh arg-parser hardening (2026-11-22 14-08 report §d3):
      the parser `break` fires on the first non-flag, so flags placed AFTER
      the file positional are read as positionals — `--manifest` became
      the budget and awk coerced it to 0.00% (spurious FAIL, found live
      during the H2 smoke). Keep parsing flags until `--` or error
      loudly; add a pinning test.
- [ ] Demo tape poll-for-completion (2026-11-22 14-08 report §e4):
      demo-record.sh's vhs tape hardcodes `Sleep 25s` for the scan —
      replace with a poll on the scan progress footer so GIF timing
      survives resolver slowness; also note the GIF tail-frame eyeball
      check into the script comments.
- [ ] Manifest hygiene: 11 unparseable tranco1m-b entries (2026-11-22
      14-08 report §e7, first `_wildcard_.net.ph`) are permanently
      unscanned and gate-accepted — decide sanitize-for-future-waves
      (provenance sha changes, ledger pin breaks) vs byte-immutability
      with a carried hole (owner call).
- [ ] Host clock/NTP check (2026-11-22 14-08 report §e6): metadata.yaml
      wrote future timestamps and session dates jumped (Nov 17 → 21 →
      22) — check timesyncd before the next provenance-sensitive run
      (binary stamps, snapshot names).
- [ ] Snapshot restore-verify as a NAMED census.md exit step
      (2026-11-22 14-08 report §e8): proven twice (20261113 + 20261115
      snapshots) — promote from report prose to the exit checklist so
      it never depends on operator memory.
- [ ] T15 TLD + M365 breakdown columns (2026-11-22 14-08 report §f10):
      compute wave-B TLD distribution (.de/.ch/.uk/.co …) and the
      M365-class count from the rank-ordered run1.jsonl for the final
      census report (fingerprints are evidence-only today).
- [ ] gdd-crtsh.service failing nightly since 2026-11-13 — upstream
      crt.sh degradation, in-repo scripts NOT defective (diagnosed
      2026-12-04): ROOT CAUSE is crt.sh itself — the unit exits 1 every
      morning, alternating two modes: (a) curl HTTP errors (2026-12-03
      04:48:43 CET: `curl: (22) The requested URL returned error: 502`,
      same-second exit → `status=1/FAILURE`; also 11-16/20/23/24/25/28)
      and (b) HTTP-200-but-truncated harvests the plausibility floor
      correctly rejects — 13 of the last 20 nights log exactly
      "PLAUSIBILITY FAIL — 2060 rows < floor 100000" (deterministic
      2,060 unique .de apexes = crt.sh answering from a shrunken result
      set). EVIDENCE: journalctl --user -u gdd-crtsh.service + 
      reports/census/zone-data/monitor.log; no stale path/flag, floor and
      partial-artifact removal behaved as designed. PROPOSED FIX: primary =
      wait out upstream recovery (the next timer run is the probe — never
      pull by hand); optional hardening on owner GO: curl
      `--retry 5 --retry-delay 60 --retry-all-errors` in
      scripts/crtsh-extract.sh for the mode-(a) nights and/or source the
      ≥100k .de CT artifact from an alternative channel. Keep the 100,000
      floor — it is doing its job.
- [ ] GPG signing setup (8-ask #5, owner): commit/tag signing for the
      fleet.

## Documentation & process

- [ ] Condense AGENTS.md with real headroom (it sits at the 218-line cap (219 allowed);
      every new gotcha forces a condense first); move the census
      read-path detail into `docs/census.md` with a pointer, freeing lines
      under the cap.

## Archive pass 2026-12-05 (rows routed from annotated status reports)

Rows below were routed here by the docs-health ANNOTATE pass over the
2026-11-10 … 2026-11-29 status reports; each names its source report.
- [ ] Host-ops repairs after the 2026-11-14 reboot storms — verify the
      node_exporter `system_health.prom` parse failure, swap posture, PMA
      MemoryMax budget, GPU GTT alert threshold (smartd verified active
      2026-12-05). Out of repo scope; host ops + owner.
      (from docs/status/2026-11-14_09-58_wave-b-host-reboot-recovery-json-v2-migration.md §f29-34)
- [ ] Exit-code and ritual gotchas for AGENTS.md — never pipe a gating
      command through `tail` (recorded in three reports, done anyway twice);
      execute the wave launch ritual verbatim from its written spec (the
      07:48 env-less launch). Both still absent from AGENTS.md (2026-12-05);
      needs the AGENTS condense first.
      (from docs/status/2026-11-14_09-58_wave-b-host-reboot-recovery-json-v2-migration.md §e3)
- [ ] Supervision liveness timer (second clock) — a user timer appending a
      liveness line to monitor.log every 30 min so a dead operator session is
      machine-detected; session beats die with the session (02:21→07:18
      blackout on 2026-11-15). Not needed while no wave runs.
      (from docs/status/2026-11-15_07-30_wave-b-third-reboot-supervision-recovery.md §e3)
- [ ] Census store headroom re-check — census.db is 1.9 GiB, 430 G free
      (2026-12-05); re-check disk + store-size headroom before wave C and
      zone-ch (~10.5 GiB estimate).
      (from docs/status/2026-11-14_09-58_wave-b-host-reboot-recovery-json-v2-migration.md §f11)
- [ ] `--resume latest` hard-warning polish — `latest` resolves to the most
      recently STARTED run and bit wave A (2,731 domains); docs/census.md
      forbids it for waves, the wrapper works around it. Consider a hard
      warning or alias removal in the scan CLI (owner decision, CLI
      semantics).
      (from docs/status/2026-11-14_09-58_wave-b-host-reboot-recovery-json-v2-migration.md §f12)
- [ ] go-cqrs-lite patch sweep re-check — re-run the read-only sweep of the
      go-cqrs-lite module pins (last verified latest 2026-11-14; pins moved
      since via daemon commits) once the census closes.
      (from docs/status/2026-11-14_09-58_wave-b-host-reboot-recovery-json-v2-migration.md §f14)
- [ ] go-auto-upgrade lo-hint drift check — re-run `buildflow -s
      go-auto-upgrade` once post-census to confirm the 21 documented
      `suggest-lo-*` hints did not grow (samber/lo is deliberately not a
      dependency).
      (from docs/status/2026-11-14_09-58_wave-b-host-reboot-recovery-json-v2-migration.md §f28)
- [ ] CRM / sales artifact refresh with wave-B numbers — hand the CRM
      delta-retirement confirm to the crm session/owner, refresh the Kith tier
      CSVs from wave B and the sales artifacts (crm/docs/research + sales
      html) with the final B numbers.
      (from docs/status/2026-11-15_14-37_wave-b-attempt5-halfway-supervision-honesty-audit.md §f12)
- [ ] Poller note in scripts/census-wave.sh: record the calibrated bounds next
      to `GDD_WARN_PCT` (unknowns flat ~1.5%, the 2% warning is
      degradation-only; R2 block in docs/census.md).
      (from docs/status/2026-11-15_07-30_wave-b-third-reboot-supervision-recovery.md §f45)
- [ ] Wrapper env-coupling guard — if the TCP unbound variant conf is in use
      (port 5354), census-wave.sh should WARN/require
      `GDD_PREFLIGHT_TRANSPORT=tcp` so an env-less launch cannot land on a
      live default resolver (the 07:48 near-miss).
      (from docs/status/2026-11-15_14-37_wave-b-attempt5-halfway-supervision-honesty-audit.md §e3)
- [ ] Mid-run-death resume-target upgrade documentation — census-wave.sh
      writes run-id only at scan completion; after a mid-run death the manual
      step (query the journal for the dead run id, write run-id, relaunch) is
      undocumented in docs/census.md. Moot once the skip union lands.
      (from docs/status/2026-11-15_14-37_wave-b-attempt5-halfway-supervision-honesty-audit.md §e6)
- [ ] census-watchdog PSI alarm line — add a memory-storm early warning
      (PSI avg10 ≥ 20% → ALARM) next to the stall watch, so a reboot becomes a
      10-minute evacuation instead of a surprise.
      (from docs/status/2026-11-15_14-37_wave-b-attempt5-halfway-supervision-honesty-audit.md §e8)
- [ ] Library audit re-audit trigger check — the 2026-11-14 trigger was "only
      if the dep set changed"; go.mod HAS changed since (go-cqrs-lite pin
      bumps), so re-run the library audit (cmdguard/go-output drift).
      (from docs/status/2026-11-15_14-37_wave-b-attempt5-halfway-supervision-honesty-audit.md §f40)
- [ ] Annotate tool tilde guard — refuse struck spans that contain a
  literal `~` at spec time (upstream docs-gates `annotate.go` candidate;
  a hand-repaired mangle on 2026-11-14 is the evidence). (repo:
  docs-gates) (from docs/status/2026-11-14_02-46_docs-health-audit-pass.md
  §e3 and docs/status/2026-11-14_03-18_ci-green-restored-verification-wall-audit-tails.md §f50)
- [ ] Snapshot keep-N retention policy — `reports/census/snapshots/`
  grows ~0.6–1 GB per wave tar (3 tars ≈ 1.9 GB on 2026-11-14); decide
  with the owner how many restore-verified tars to keep. (from
  docs/status/2026-11-14_03-18_ci-green-restored-verification-wall-audit-tails.md §f48)
- [ ] GIF churn policy for `assets/demo.gif`: re-record only on meaningful
      CLI changes; consider squashing assets/ history at release tags (each
      re-record adds ~1.1 MB). (from
      docs/status/2026-11-22_14-08_wave-b-closed-post-b-audit-and-next-50.md §e5)
- [ ] Next go-cqrs-lite bump: re-verify the `foldByEvent` last-fold-wins
      behavior that AGENTS.md pins at the current version (v4.23.0). (from
      docs/status/2026-11-22_14-08_wave-b-closed-post-b-audit-and-next-50.md §f35)
- [ ] census.md: link the "Rank-band recalibration (R2)" block from the
      worker-pressure ladder section (one pointer line, no duplication).
      (from
      docs/status/2026-11-22_14-08_wave-b-closed-post-b-audit-and-next-50.md §f41)
- [ ] Census provenance page: extend the wave-B PROVENANCE.md binary-stamp
      ritual to every wave (wave C inherits it). (from
      docs/status/2026-11-22_14-08_wave-b-closed-post-b-audit-and-next-50.md §f49)
- [ ] Post-census sales handoff package: tier CSVs + TLD breakdowns +
      workspace/GCP/M365 classes as the CRM consumer's final input. (from
      docs/status/2026-11-22_14-08_wave-b-closed-post-b-audit-and-next-50.md §f50)
- [ ] Explicit no-JS end-to-end assertion for the web UI beyond the
      full-page-post test. (from
      docs/status/2026-11-28_16-51_web-ui-green-store-split.md §f16)
- [ ] Adopt `nix build .#checks.x86_64-linux.<name>` (or `--rebuild`) in the
      session close-out so `nix flake check` "running 0 flake checks" can
      never read as green. (from
      docs/status/2026-11-29_05-24_nix-run-ui-lan-and-gate-green.md §f39)
- [ ] Fix buildflow's `tailwind-build` output path so it stops writing the
      duplicate `internal/web/styles/styles.css` next to its input (now
      ignored, but regenerated on every buildflow run). (repo: buildflow)
      (from docs/status/2026-11-29_05-24_nix-run-ui-lan-and-gate-green.md §f17)
- [ ] Untrack the committed 152 KB `internal/web/styles/styles.css` from git
      history when convenient (filter-repo or accept the junk blob). (from
      docs/status/2026-11-29_05-24_nix-run-ui-lan-and-gate-green.md §f18)
- [ ] File-level `superseded-by` marker in docs-gates so a whole superseded
      report needs one marker instead of ~50 inline verdicts. (repo:
      docs-gates) (from
      docs/status/2026-11-29_05-24_nix-run-ui-lan-and-gate-green.md §f21)
- [ ] Process rule (AGENTS.md candidate): a read-path change is done only
      when a red-then-green test on the hard case, a grep for every reader
      of what it stops using, and a grep for every claim about it in
      AGENTS/FEATURES/CHANGELOG/docs all pass. (from
      docs/status/2026-11-29_20-32_self-review-point-read-made-exact-boot-cost-root-caused.md §e1)
- [ ] Env-gated `scanstore` benchmark (`GDD_BENCH_DB=<journal>`) replacing
      throwaway profiling `_test.go` files in the daemon-swept worktree.
      (from
      docs/status/2026-11-29_20-32_self-review-point-read-made-exact-boot-cost-root-caused.md §e3)
