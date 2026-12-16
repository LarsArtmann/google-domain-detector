# DOMAIN_LANGUAGE.md — the census's ubiquitous language

One glossary, one meaning per term. When code, docs, and reports
disagree, this file wins and the code gets fixed. Sources: the type
definitions in `internal/classify`, `internal/scan`, `internal/scanstore`,
and the census runbook (`docs/census.md`).

## The domain in one paragraph

A **scan** feeds **domains** through DNS **lookups**, turns the answers
into **evidence**, derives **verdicts** from evidence, and records every
observation as an immutable **event** in an append-only **journal** — so
any past run can be **replayed** and any correction can be proven
against what was actually recorded.

## Core nouns

| Term              | Meaning                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Lives in                     |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------- |
| Domain            | One input hostname, normalized (URLs stripped, ports dropped, www kept as-is per the 2026-11-12 policy, punycode decoded in).                                                                                                                                                                                                                                                                                                                                                                                   | `internal/domain`            |
| Scan (run)        | One execution over one input list; identified by a 26-char ULID **run ID**. A run has a lifecycle: started → (resumed) → completed.                                                                                                                                                                                                                                                                                                                                                                             | `internal/scan`, `scanstore` |
| Wave              | A named batch of the census (e.g. `tranco1m-b`); a run is STAMPED with its wave. Waves group runs in the ledger and in audit exclusions.                                                                                                                                                                                                                                                                                                                                                                        | ops/journal stamp            |
| Observation       | Everything one scan learned about one domain in one run — evidence, errors, provenance. Stored per-domain (stable stream), last-wins within a run.                                                                                                                                                                                                                                                                                                                                                              | `DomainObservedPayload`      |
| Evidence          | One DNS-derived fact: a **kind** (`mx_google`, `spf_google`, `dkim_google`, `mx_microsoft`, `spf_microsoft`, `cname_run_app`, `cname_appspot`, `cname_firebase`, `cname_firebase_db`, `cname_firebase_storage`, `cname_firebase_app_hosting`, `cname_cloudfunctions`, `cname_googlehosted`, `cname_gcs`, `ns_clouddns`, `ip_gcp_range`, `ip_firebase_range`, `google_site_verification`), a **platform** (`workspace`, `gcp`, `google`, `microsoft`), a **weight** (`strong`, `weak`), the host and raw record. | `classify.Evidence`          |
| Verdict           | The DERIVED classification of a domain — never stored, always computed from evidence: Workspace **certain** (strong MX) / **likely** (weak SPF, or a DKIM-key-shaped TXT at `google._domainkey`), GCP certain (a GCP range address or an exclusive GCP hosting fingerprint). Free-Gmail "send as" produces weak evidence only — it can never upgrade a Workspace verdict.                                                                                                                                       | `classify.Result` methods    |
| Result            | Evidence list + error of one domain's scan: the raw material verdicts derive from.                                                                                                                                                                                                                                                                                                                                                                                                                              | `classify.Result`            |
| Counts            | A run's tally: scanned, per-verdict counts, errors by kind. Scanner-computed, journaled at completion.                                                                                                                                                                                                                                                                                                                                                                                                          | `classify.Counts`            |
| ErrorKind         | The taxonomy of a failed domain lookup: `nxdomain`, `timeout`, `servfail`, `canceled`, `other`. An errored domain is an **unknown**, never a dead domain.                                                                                                                                                                                                                                                                                                                                                       | `classify.ErrorKind`         |
| Unknown           | A domain whose observation errored — excluded from verdict denominators, retried by cleanup loops, never counted as "no Google usage".                                                                                                                                                                                                                                                                                                                                                                          | ops vocabulary               |
| Unparseable input | A manifest/input row that never became a Domain (malformed past normalization, e.g. `_wildcard.` names): it is skipped and counted, never scanned, in no denominator — distinct from **unknown**, which WAS looked up and errored.                                                                                                                                                                                                                                                                              | `internal/input` (`Skipped`) |

## Evidence boundaries — what DNS can and cannot prove

| Term                      | Meaning                                                                                                                                                                                                                                                                                                               |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Exclusive fingerprint     | A record that can exist ONLY when the platform is in use — the admissibility test behind strong evidence. `*.web.app`, `*.firebaseio.com` and Firebase's `199.36.158.100/32` ingress pass it; `ghs.googlehosted.com` is Google-only but not platform-exclusive (generic Google evidence); a shared CDN address fails. |
| Fronted hosting           | A domain whose public DNS terminates at a shared CDN instead of the origin. Firebase Hosting apexes are the live case: Fastly `151.101.0.0/16` fronts them — and GitHub Pages, Shopify, Stripe, every other Fastly customer.                                                                                          |
| Platform-ambiguous        | An observation compatible with several unrelated platforms (a Fastly address fits any Fastly customer). Never evidence, never a "maybe" verdict, never an `ErrorKind`: the lookup succeeded, so the domain lands in **none-class**.                                                                                   |
| Unobservable (blind spot) | A real platform use DNS cannot show because its only record is non-exclusive. A Firebase Hosting apex on Fastly is unobservable: recorded as none-class, never as "not on Firebase".                                                                                                                                  |

## Event-sourcing terms

| Term                    | Meaning                                                                                                                                                                                                                                 |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Journal                 | The append-only event store (SQLite via go-cqrs-lite metaengine). The only source of truth; read models are derivable.                                                                                                                  |
| Stream                  | One event stream: per-domain (all observations of that domain) or per-run (started/completed).                                                                                                                                          |
| Ruleset                 | The frozen detection-rule set a run ran under (`v1-2026-11-10`, `v2-2026-12-05`, …), stamped into every event as provenance. Cross-runset deltas must warn.                                                                             |
| Replay                  | Rebuilding a run's report purely from the journal — no DNS, no projections. Byte-level: input order preserved in scan output, journal order in replay.                                                                                  |
| Read model / projection | A derived view folded from events (run ledger, observation counts). Not truth; rebuilt at will.                                                                                                                                         |
| Run ledger              | The list of runs (ID, wave, started/completed, counts, resumed-from) read from the persisted read model with a journal-walk fallback — never from a settle-first read.                                                                  |
| Census ledger           | The run ledger of the census journal (`census.db`) as the browser shows it read-only.                                                                                                                                                   |
| Boot vs settle          | **Boot** opens the journal (readable at once; the persisted read model + point reads are exact). **Settle** waits for projection workers to catch up — never happens on census scale inside a useful budget, so no census read settles. |
| Supersession            | A later run's observation REPLACING an earlier run's as the domain's current answer (last-wins per domain across runs).                                                                                                                 |
| Poisoned supersession   | A supersession whose last observation came from a KNOWN-BAD run (e.g. the resolver-distress runs) — the audit (`replay --audit-excluded`) lists them; correction passes must drive the count to 0.                                      |
| Schema version          | Every event carries one (`event.WithSchemaVersion(1)`); evolution upcasts, never rewrites. Evidence **kinds are journal payload values**: renaming one is a schema event, adding one is a ruleset bump.                                 |

## Census-ops terms

| Term               | Meaning                                                                                                                                                                |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Single-flight      | Exactly ONE `gdd scan` at a time — concurrent scans share the forwarder and poison each other's measurements.                                                          |
| Forwarder          | The user-scoped unbound caching resolver (UDP client hop 127.0.0.1:5353 / TCP-upstream 5354) all bulk scans go through — never the system resolver.                    |
| Gate               | The post-wave pass/fail check (`scripts/census-gate.sh`) on a wave's unknown rate against its manifest (`--expect-skip`).                                              |
| Cleanup loop (T14) | The per-wave retry pass for unknowns, armed on a gate FAIL, target < 0.5%.                                                                                             |
| Snapshot           | A WAL-consistent copy of the journal (`sqlite3 .backup`), tarred + sha256'd after each wave; restore-verified before trusted.                                          |
| Diagnostic store   | A THROWAWAY event store for falsification experiments — a diagnostic that might record lies never writes to the production journal.                                    |
| none-class         | Observations with zero evidence and zero errors — "no Google usage found", distinct from unknown.                                                                      |
| Attempt            | One run inside a wave's retry history (attempt 1..n of wave B). An attempt that died still journaled its observations; the wave's answer is the union under last-wins. |
| Superseded pass    | A correction/cleanup run whose later observations replace an earlier run's per domain; "superseded" is proven by the supersession audit, never assumed.                |

## Split brains (each was a real bug or a real near-miss)

- **Verdicts are derived, never stored** — payloads carry evidence only.
- **Rulesets are provenance, never verdicts** — a stamp says which rules
  made the evidence, not what the domain is.
- **Unknown ≠ dead** — `IsNotFound` conflates NXDOMAIN and NODATA; name
  existence goes through the rcode-level existence oracle.
- **GCP ≠ all Google IPs** — cloud.json only; goog.json would flag
  google.com itself.
- **Suffix matches need label boundaries** — `isSubdomainOf` exists so
  `evil.google.com.evil.example` never matches.
- **"On Fastly" ≠ "Firebase Hosting"** — the shared-ingress trap. Fastly
  serves Firebase and its own unrelated customers, so a Fastly address is
  platform-ambiguous: the exclusivity test keeps it out of evidence, and a
  Firebase apex behind it is an unobservable blind spot, not a "maybe".
- **Google-hosted (ghs) ≠ Firebase** — `ghs.google.com` and
  `ghs.googlehosted.com` are Google's shared hosting frontend (App Engine,
  Firebase, Google Sites, Blogger): recorded as `cname_googlehosted` on the
  `google` platform (a hint), never as a Firebase kind and never as GCP.

## Anti-Language (words this repo deliberately does NOT use)

| Banned                          | Say instead                       | Why                                                                                                                                                                                   |
| ------------------------------- | --------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| stored verdict / cached verdict | derived verdict                   | Verdict row: "The DERIVED classification of a domain — never stored, always computed from evidence"; split brain: "Verdicts are derived, never stored — payloads carry evidence only" |
| dead (errored domain)           | unknown                           | ErrorKind row: "An errored domain is an unknown, never a dead domain"; split brain "Unknown ≠ dead" — "NXDOMAIN-dead" stays legitimate for names that truly do not exist              |
| upgrade                         | derive (from strong evidence)     | Verdict row: "Free-Gmail 'send as' produces weak evidence only — it can never upgrade a Workspace verdict"                                                                            |
| "maybe Firebase" (Fastly front) | fronted host / unobservable       | Evidence boundary "Platform-ambiguous": shared CDN ingress fits any Fastly customer, so it is never evidence and never a maybe-verdict                                                |
| Fastly = Firebase               | (nothing: evidence or none-class) | Split brain "'On Fastly' ≠ 'Firebase Hosting'": only exclusive fingerprints (web.app, firebaseio, hosted.app, 199.36.158.100/32) may name Firebase                                    |
