> **Live remainder:** every numbered item carries an inline verdict (2026-12-05 docs-health ANNOTATE pass: done-at / verified / Won't-implement / NOT-DO / routed); the routed remainders live in ROADMAP "Parked ideas"; the owner's sales-lane items are Won't-implement here (they live in crm/docs/sales/). Wave B closed 2026-11-15 20:05; ruleset is `v2-2026-12-05` since 2026-12-05. Archived 2026-12-05.

# Status Report — 2026-11-10 19:27 CET — GCloud-Expertise Sales-Loop Session

> **Scope line — what this report VERIFIED vs NOT:**
> **VERIFIED:** current date/time via `date` CLI (2026-11-10 19:27:30 CET); repo tree is clean with
> zero code changes this session (`git status --short` → empty; HEAD `e1f5160`). Session inventory
> reconstructed from this session's own transcript: 1 user question answered, 2 skill files loaded
> (`first-customers/SKILL.md`, `first-customers/references/cold-outreach.md`), 0 tool errors.
> **NOT VERIFIED:** every external URL and market claim in the session's answer (partner directory,
> subreddit/Discord communities, marketplace names) — cited from model memory, never fetched.
> No market research performed. Nothing about Lars's actual GCP credentials, geography, or
> availability was checked — unknown by design (would require asking, which was deferred to §g).
> Per user instruction: no unrelated research; this report covers THIS session only.

## Session summary

One advisory question was handled: _"Who can I call to sell my Google Cloud expertise?"_
Answered with 5 ICP categories (seed–Series A CTOs on GCP, cost-pain teams, dev agencies,
GCP services partners, Google PSO), trigger-based list-building sources, the 100-sends →
10-conversations → 2–4-customers math, warm-network-first sequencing, and community channels.
**Zero repo code was touched.** This is a strategy-only session; ~~all downstream sales-loop
work (§b/§c) is unstarted.~~ (2026-12-05 correction: §b/§c are the owner's sales lane
(crm/docs/sales/), not this repo's TODO; only the detector-funnel ideas survive as ROADMAP
Parked ideas.)

---

## a) FULLY DONE

| #  | Item                                                                                                                 | Evidence                            |
| -- | -------------------------------------------------------------------------------------------------------------------- | ----------------------------------- |
~~| a1 | Answered the channel-targeting question with a concrete 5-row "who buys" table + trigger column                      | Session transcript                  |~~ done — this report is the artifact (session-transcript evidence only)
~~| a2 | Loaded the governing skill before answering (`first-customers` → `cold-outreach.md`) — mandatory skill flow followed | Tool calls in transcript            |~~ done — session-transcript evidence (not re-verifiable from the repo)
~~| a3 | Communicated the 0→1 outreach mechanism (cap 50 names, qualify by trigger, 3-touch sequence, no bought lists)        | Session transcript                  |~~ done — session-transcript evidence (not re-verifiable from the repo)
~~| a4 | Flagged warm-network + community as the first-10-customers channel before cold volume                                | Session transcript                  |~~ done — session-transcript evidence (not re-verifiable from the repo)
~~| a5 | Status report written, committed by daemon (this file)                                                               | `docs/status/2026-11-10_19-27_*.md` |~~ done — committed; this file has been in the repo since 2026-11-10 (HEAD e1f5160)

## b) PARTIALLY DONE

| #  | Item                                                                | What exists                                           | What's missing                                                                                                                                                                                   |
| -- | ------------------------------------------------------------------- | ----------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
~~| b1 | Sales-loop strategy for selling GCP expertise                       | Category-level targets + triggers named               | No positioning statement (skill Step 2 skipped), no phrase bank (Step 1 skipped), no offer/pricing (Step 3 skipped) — channels were answered before the upstream steps the skill sequences first |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| b2 | Proof-asset identification                                          | google-domain-detector cited as build-in-public proof | Full proof inventory (repos, posts, certs, past clients) never assembled into a ladder                                                                                                           |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| b3 | The offered follow-up ("draft the 50-name list + 3-touch sequence") | Offer made                                            | Blocked on §g intake answers; nothing drafted                                                                                                                                                    |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO

## c) NOT STARTED

| #   | Item                                                                                                          |
| --- | ------------------------------------------------------------------------------------------------------------- |
~~| c1  | 50-name researched target list (job-post-triggered)                                                           |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| c2  | Draft outreach emails (first touch + day-4 bump + day-10 breakup)                                             |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| c3  | Market research / phrase bank (review-mining GCP consulting marketplaces)                                     |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| c4  | Positioning statement (Dunford 5 steps) and ICP narrowing to one sentence                                     |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| c5  | Wedge offer design + pricing (cost audit / migration / fixed-scope productized service)                       |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| c6  | Community selection & participation (local GDG Cloud chapter, GCP forums)                                     |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| c7  | Partner-directory / subcontractor application work                                                            |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| c8  | Any landing/offer page, booking link, or CRM-lite tracking sheet                                              |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| c9  | Verification of every URL claimed in the session's answer                                                     |~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~| c10 | HARVEST of §f into `TODO_LIST.md` / `ROADMAP.md` (docs-health) — deliberately deferred, awaiting instructions |~~ done — HARVESTed by the 2026-12-05 docs-health annotate pass: #15/#42/#43/#44 → ROADMAP Parked ideas, every other §f row won't-implement (sales lane)

## d) TOTALLY FUCKED UP

**Nothing qualifies as catastrophic** — no data loss, no broken builds, no repo damage (tree is
byte-identical to HEAD `e1f5160`). The honest nearest-miss, written down so it counts:

| #  | Nearest miss                                                                                                                                                                                                                                                                                                                     | Severity                                                                                                                            | Why it matters                                                                                  |
| -- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
~~| d1 | **Unverified external claims presented as fact.** `partners.cloud.google.com`, `r/googlecloud`, "GCP Discord", marketplace names — all cited from memory without a single fetch. Violates the session's own NO-URL-GUESSING rule and the verify-external-claims principle.                                                       | Medium — a wrong URL in a sales plan wastes the user's first outreach hours, and trust in this report's §a relies on the same habit | The fix is mechanical: one `agentic_fetch` pass before any answer that names external resources |~~ NOT-DO — a nearest-miss record, not an open item; its remedy is §e.4 / #46 (owner's sales lane)
~~| d2 | **Answered a channels question without flagging the funnel position.** Per the skill's own Step 0, "who to call" at 0→1 with no positioning/offer is the _channel_ stage — but upstream stages were unaddressed, and this was never surfaced in the answer. The user got a map to a destination whose address isn't written yet. | Medium                                                                                                                              | Should have opened with "positioning + offer first, or outreach converts poorly"                |~~ NOT-DO — a nearest-miss record, not an open item; its remedy is §e.5 / #49 (owner's sales lane)

## e) WHAT WE SHOULD IMPROVE (including: forgot / could do better / could still improve)

### Forgotten in-session

1. ~~**The strategic connection sitting in this very repo:** google-domain-detector _is a GCP/Workspace~~ routed to ROADMAP Parked ideas Lead scoring v1
   prospecting engine_ (public-DNS detection of GCP via cloud.json IP ranges). It was mentioned only
   as "proof of work" — never as a lead-gen funnel (scan a TLD → companies running GCP →
   trigger-based outreach list). That is the single biggest missed idea of the session.
2. ~~Intake questions (§g) should have been asked _via the structured question tool_ as part of the~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
   first answer, not tacked onto the end as prose.
3. ~~No durable artifact was produced during the session (the report is the first one) — the strategy~~ NOT-DO — DUPLICATE/moot: this report is that durable artifact
   answer existed only in chat scrollback until now.

### Could have done better

4. ~~Verify before citing: every URL in the answer through `fetch`/`agentic_fetch` first.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
5. ~~Follow the skill's own sequence visibly: diagnose → research → position → offer → page → channels;~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
   state explicitly which steps were skipped and why.
6. ~~Ground the answer in Lars's actual assets (repo inventory, lars.software) instead of generic~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
   categories — at minimum, one concrete example email per ICP row.

### Could still improve (ongoing)

7. ~~Turn advisory answers into artifacts: a `docs/sales/` note or the future 50-name list file.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
8. ~~Run §f through `docs-health` HARVEST when instructed, with extra routing rigor (brainstorm items →~~ done — HARVEST run 2026-12-05: §f resolved in place (sales rows won't-implement; #15/#42–44 → ROADMAP Parked ideas)
   ROADMAP fuel, not TODO commitments).
9. ~~Record session lessons (unverified-URL nearest-miss) where they generalize.~~ NOT-DO — DUPLICATE of #48: cross-project lesson belongs in crush-config lessons.md (owner's config repo); nothing repo-local to do

## f) Up to 50 things to get done next (brainstorm — most are ROADMAP fuel until HARVEST routes them)

**Unblock (needs §g answers):**

1. ~~Answer the 3 intake questions in §g.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
2. ~~Define what "GCP expertise" is being sold as: which 1–2 of {cost optimization, migration,~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
   Go-on-GCP development, event-sourcing architecture, Nix/GitOps on GCP, SRE}.
   ~~3. Decide target market scope (local/EU/global) and working language.~~ **Won't implement — owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO.**
3. ~~Set weekly hours budget for sales vs building, and a minimum engagement size.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO

**Positioning & offer (skill Steps 1–3):**
5. ~~Write the one-paragraph positioning statement (Dunford 5 steps).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
6. ~~Narrow the ICP until a page can say "for <specific segment>".~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
7. ~~Review-mine GCP consulting marketplaces for pain words → phrase bank.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~8. Interview 5 ICP members with Mom-Test rules (past behavior only).~~ **Won't implement — owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO.**
9. ~~Design 3 wedge offers (fixed scope, fixed price): e.g. GCP cost audit, GKE→Cloud Run migration~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
sprint, Go backend accelerator.
10. ~~Price each wedge offer (day rate vs fixed vs retainer; pull the four levers before discounting).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
11. ~~Inventory proof assets into a ladder: repos, posts, talks, certs, past clients.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~12. Write 2–3 case studies from past work (anonymized if needed).~~ **Won't implement — owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO.**
13. ~~Decide GDE (Google Developer Expert) eligibility check — worth a calendar block.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO

**Prospecting list (Step 6, cold-outreach):**
14. ~~Build the 50-name list, trigger-qualified (job posts mentioning GCP + cost/migration/K8s).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
15. ~~Wire google-domain-detector as a prospecting funnel: scan a TLD/city-cohort → GCP-running~~ routed to ROADMAP Parked ideas Lead scoring v1
companies → outreach list with evidence attached (the session's missed idea, made concrete).
16. ~~Package "scan + 1-page GCP-usage report" as a free lead magnet for warm prospects.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
17. ~~Warm-network list first: 20 former colleagues/past clients, ranked by trust.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
18. ~~Send the first 10 warm emails (not blasts — researched, 3–5 sentences, one ask).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
19. ~~Draft the 3-touch sequence per wedge offer (day 0 / day 4–5 / day 10 breakup).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
20. ~~Identify 3 dev agencies to white-label for; draft their pitch.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
21. ~~Check subcontractor routes into GCP services partners (directory as buyer list, not just mine).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
22. ~~Evaluate marketplace fallbacks (vetted talent networks) — admission effort vs first-revenue speed.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
23. ~~Verify GDPR stance for B2B cold outreach in the target country (identity, opt-out, volume floor).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
24. ~~Confirm SPF/DKIM/DMARC on the sending domain before the first batch.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO

**Conversation & close tooling:**
25. ~~Write the Mom-Test discovery-call script (diagnose, never pitch).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
26. ~~Write the "10-minute demo" walkthrough for each wedge offer.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
27. ~~Draft proposal + SOW templates (scope, price, liability).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
28. ~~Consulting contract template (or lawyer-reviewed boilerplate).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
29. ~~Set up a booking link + simple tracking sheet (sends → replies → calls → proposals → paid).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
30. ~~Decide invoicing setup for EU solo services (self-invoice; MOR applies to products, not services).~~ won't implement — the owner's sales lane (crm/docs/sales/), outside this repo's TODO

**Assets (Steps 4–5):**
~~31. One-page offer page for the flagship wedge (offer-page skill) once offer + phrase bank exist.~~ **Won't implement — owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO.**
32. ~~Portfolio/demo page with 3 receipts (website-launch skill).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
33. ~~60-second demo video of a concrete GCP fix (product-launch-video skill).~~ won't implement — the owner's sales lane (product-launch-video flow lives outside this repo)
34. ~~LinkedIn profile rewritten in ICP vocabulary (positioning output, not buzzwords).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
35. ~~GitHub profile README as a sales asset (proof ladder in one screen).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~36. Publish 1 technical post/week × 6 weeks (build-in-public cadence).~~ **Won't implement — owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO.**

**Community & compounding channels:**
37. ~~Find and join the local GDG Cloud chapter; attend twice before pitching a talk.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
38. ~~Propose one talk to the chapter organizer (topic = flagship wedge offer).~~ won't implement — the owner's sales lane (crm/docs/sales/), outside this repo's TODO
~~39. Pick ONE online community where ICP buyers gather; answer 3 threads/week for a month.~~ **Won't implement — owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO.**
~~40. Set a weekly saved search for trigger job posts (GCP + cost/migration/K8s).~~ **Won't implement — owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO.**
41. ~~After the first ~100 researched sends: measure replies, kill or double the channel — one channel~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
at a time until repeatable.

**Repo-adjacent opportunities noticed this session (NOT researched beyond what's here):**
42. ~~Verify google-domain-detector's GCP detection coverage is strong enough to power #15 (cloud.json~~ routed to ROADMAP Parked ideas Lead scoring v1
freshness, resolver trust caveat from AGENTS.md applies to bulk scans).
43. ~~Consider a `prospects` output mode for #15 (domains → company-plausible names) — needs scoping~~ routed to ROADMAP Parked ideas Prospects output mode
before anyone promises it.
44. ~~Check whether the census/unbound resolver setup (AGENTS.md gotcha) is reusable for prospecting~~ routed to ROADMAP Parked ideas Lead scoring v1
scans without touching the shared cache.

**Process debts from this session:**
45. ~~HARVEST this §f list into `TODO_LIST.md`/`ROADMAP.md` via docs-health (extra rigor for #37–44).~~ done — HARVESTed 2026-12-05 by the docs-health annotate pass (in-place verdicts; ROADMAP parked rows for #15/#42–44)
46. ~~Verify the URLs claimed in the session answer before any of them enter a draft (#c9).~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
47. ~~Add the intake answers (#1–4) to the future sales doc so the next session doesn't re-ask.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
~~48. Write the unverified-URL lesson where it generalizes (see §e.9).~~ **Won't implement — cross-project lesson — belongs in crush-config references/lessons.md, committed there (global routing rule), not in this repo.**
49. ~~Re-run the skill-sequence check on any future advisory answer (§e.5) — channels only after~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO
positioning/offer exist or the gap is flagged.
50. ~~Set a review date: after first 100 sends or 4 weeks, whichever first — measure and iterate.~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO

## g) Questions I can NOT figure out myself (max 3)

1. ~~**What exactly are you selling, and with what credentials?** Which flavor of GCP expertise~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO — intake answers are the owner's, not derivable from this repo
   (cost optimization / migration / Go development / event-sourcing / SRE), and do you hold any
   certifications (Associate Cloud Engineer, Professional Cloud Developer, …)? This decides the
   wedge offer and the proof ladder — no repo or web source states your intent here.
2. ~~**What is the time/revenue envelope?** Hours per week you can actually sell (vs building~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO — intake answers are the owner's, not derivable from this repo
   google-domain-detector and other products), minimum engagement size you'd accept, and whether
   the goal is quick first revenue (subcontracting) or higher-rate direct clients that take longer.
   This is pure preference; every downstream tradeoff (#19 vs #22, wedge scope) hangs on it.
3. ~~**What is your market scope and referenceable history?** Geography/language you'll sell in~~ won't implement — the owner's sales lane (crm/docs/sales/ playbook), outside this repo's TODO — intake answers are the owner's, not derivable from this repo
   (local home-market, EU, global English), and which past employers/clients/collaborations may be
   named publicly (and which are off-limits). This gates the warm-network list, the agencies route,
   and GDPR scoping — none of it is derivable from the codebase.

---

_Point-in-time snapshot; goes stale. Sections a–d verified against this session's transcript only,
not against any external market data. ~~Next canonical step when instructed: docs-health HARVEST of §f.~~_
(2026-12-05: §f HARVESTed — every §e/§f/§g item carries an in-place verdict.)
