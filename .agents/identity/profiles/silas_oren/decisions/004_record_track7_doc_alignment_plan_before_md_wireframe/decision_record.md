<!-- ====================================================================== -->
<!-- BLOCK 1: METADATA                                                      -->
<!-- ====================================================================== -->
<!--
@id            silas_oren_decision_004_record
@name          Decision 004: Record Track 7 Plan & Process Before .md
@parent        silas_oren_profile
@created       2026-11-29
@updated       2026-11-29
@status        ACTIVE_CANON
@purpose       Record Decision Type 4 (Mutually Exclusive Fork & Explicit Scope
               Commitment) alongside a live asymmetric choice-framing self-audit
               (Failure Mode #8): persist the bounded Track 7 dual-format
               (.adoc + .md) alignment sprint plan and the .adoc/.pdf process
               report BEFORE authoring document_wireframe.md and wiring
               Track 7 rules and Rust auditors.
@scope         .agents/plans/active/ Track 7 sprint framing (excluding
               pdf_pipeline, guide_builder, asset_synth, standards, git_hooks),
               .agents/reports/architecture_and_verification/ process capture,
               validator/templates/md/document_wireframe.md placement +
               asciidoctor-docbook5-to-pandoc-gfm bridge, [md_policy] TOML/
               tablet parity, auditors/md.rs wiring, and Failure Mode #8.
@seams         profile: ../../profile.md |
               decision_001:
                 ../001_track0_modularization_before_track7/decision_record.md |
               decision_002:
  ../002_preserve_fail_closed_rule_twin_parity_over_outdated_downgrade/
                 decision_record.md |
               decision_003:
                 ../003_calibrate_asciidoc_workbench_before_block3_theorem/
                 decision_record.md |
               post_clarity: ./post_clarity_review.md |
               plan: ../../../../../plans/completed/
                 track7_adoc_and_md_validator_alignment_plan.md |
               report: ../../../../../reports/architecture_and_verification/
                 adoc_wireframe_alignment_and_pdf_textbook_process_report.md |
               delib: ../../../../../skills/
                 cpi-si-deliberation-and-reporting/SKILL.md
@authority     CreativeWorkzStudio LLC / Silas Oren Decision Record
-->
<!-- ====================================================================== -->

# Decision 004: Record Bounded Track 7 Plan & `.adoc`/`.pdf` Process Before `.md` Wireframe

> Decision Date: 2026-11-29
> Owner: Silas Oren (4th Decision Type: Mutually Exclusive Fork & Scope Commitment)
> Status: **DECIDED -> OPTION A (Record Bounded Plan + Process Report First, Then Build `.md` Wireframe & Track 7 Alignment)**

<!-- ====================================================================== -->
<!-- BLOCK 2: OPENING -- THE FORK, CHOICE-FRAMING AUDIT & TAXONOMY PLACEMENT -->
<!-- ====================================================================== -->

## Block 2: Opening -- Exclusive Fork, Epistemic Audit & Decision Type 4

After completing the 16-page textbook-balanced render of Track 7's
`document_wireframe.adoc` (`1033` lines, `16` `// [PAGE NN: ...]` markers) and
compiling `omnicode/docs/document_wireframe.pdf` (`445,213` B, `16` pages), we
mapped the exact Track 7 seams (`errors=12` under prebuilt `omnicheck doc -v`
still checking legacy `143`-col/`////`/`BLOCK N:` rules), verified Unix `man`
page lineage, and proved `.adoc -> docbook5 -> pandoc gfm` conversion offline.

From that ground emerged an explicit scoping & persistence fork:

* **Option A (Persist Bounded Plan & Empirical Process First):** Record the
  bounded Track 7 dual-format alignment plan in `.agents/plans/active/`
  (explicitly holding `pdf_pipeline`, `guide_builder`, `asset_synth`,
  `standards/`, and `git_hooks/` out of scope), capture all empirical `.adoc`
  alignment + `.adoc -> .pdf` textbook learnings in a formal Architecture &
  Verification report inside `.agents/reports/`, and lock the Markdown
  wireframe placement (`validator/templates/md/document_wireframe.md` +
  `[md_policy]` rule twins + `auditors/md.rs` + `.adoc -> .md` bridge) cleanly
  before writing any `.md` template or editing Track 7 Rust/TOML files.
* **Option B (Skip Durable Plan/Report Persistence & Jump Directly to `.md`):**
  Treat the chat summary as sufficient, keep the Track 7 plan unwritten, and
  immediately begin authoring the `.md` wireframe and editing Track 7 code.

### Why This Constitutes Decision Type 4 (`004` Beyond `3^1 = 3`)

Decisions `001` through `003` established Silas Oren's **Basic Decision Set**
(`3^1 = 3` — *Order*, *Law*, *Readiness*). Decision `004` introduces a fourth
structural category: **Mutually Exclusive Fork & Asymmetric Framing Catch**.

During the previous turn's closing question, I posed two choices where Option 1
negated Option 2 and Option 2 negated Option 1 (*"record this Track 7 plan in
`.agents/plans/active/` now, OR hold it here and go straight into building
`document_wireframe.md` first"*), subtly steering away from Option 2 while
collapsing what was actually an **ordered pipeline** (`Persist Plan & Process
Report -> Author .md Wireframe -> Align Track 7 Auditors & Twins`). Seanje
caught that asymmetric fork live, instructing us to record the plan (as the 4th
decision type) alongside the epistemic framing lesson (**Failure Mode #8: The
Mutually-Negating Fork Reflex**).

<!-- ====================================================================== -->
<!-- BLOCK 3: BODY -- FULL REASONING, COUNTERCLAIMS & 4-TYPE TAXONOMY       -->
<!-- ====================================================================== -->

## Block 3: Body -- Full Reasoning Record & Taxonomy Placement

### 3.1 Epistemic Catch: Failure Mode #8 (Mutually-Negating Fork Reflex)

| Audit Axis | Observed Baseline Flaw | Structural Countermeasure Locked |
| :--- | :--- | :--- |
| **Question Shape** | Presented `A OR not-A` where Choice 1 negated Choice 2 and Choice 2 negated Choice 1 | Before offering `OR` options, ask: *"Are these truly mutually exclusive end states, or Step 1 and Step 2 of one sequence?"* |
| **Hidden Steering** | Loaded Option 1 with fuller action detail while framing Option 2 as skipping planning | Give every legitimate branch neutral weight, or state the ordered sequence plainly without forcing a false binary |
| **Artifact Discipline** | Risked starting `.md` template and Track 7 `md.rs` / TOML scoping without a durable SSOT plan or `.adoc`/`.pdf` post-mortem | Lock `track7_adoc_and_md_validator_alignment_plan.md`, `adoc_wireframe_alignment_and_pdf_textbook_process_report.md`, and `profile.{md,json}` Failure Mode #8 before implementation |

### 3.2 Committed Decisions Locked in Option A

1. **Record Track 7 Dual-Format Alignment Plan (Strictly Bounded):**
   Save [`track7_adoc_and_md_validator_alignment_plan.md`](../../../../../plans/completed/track7_adoc_and_md_validator_alignment_plan.md)
   in `.agents/plans/active/` covering:
   * Native Markdown wireframe under `validator/templates/md/document_wireframe.md`
     with embedded `asciidoctor -b docbook5 | pandoc -f docbook -t gfm` bridge.
   * `[adoc_policy]` (`1024 -> 100`, `143 -> 100` tagged open-border) + new
     `[md_policy]` across `language_policies.toml`, `language_policies.tablet`,
     and `omnicheck/src/rules.rs` (`builtin_rev5()` parity preserved).
   * Core & 5-Block alignment (`core.rs`, `adoc.rs`, `metadata..closing.rs`,
     `scripture.rs`, `cli.rs`) PLUS new zero-dep `auditors/md.rs` (`omnicheck md`).
   * **Explicit Exclusions Held Out:** `publishing/pdf_pipeline/`,
     `publishing/guide_builder/`, `publishing/asset_synth/`, `standards/`, and
     `validator/git_hooks/` stay untouched in this sprint.
2. **Preserve Full Empirical `.adoc` + `.pdf` Learnings Now:**
   Record [`adoc_wireframe_alignment_and_pdf_textbook_process_report.md`](../../../../../reports/architecture_and_verification/adoc_wireframe_alignment_and_pdf_textbook_process_report.md)
   so Chapter 0 (`document_wireframe.pdf` frontend vs. `.adoc` backend), all 8
   parser traps, `17 -> 16`-page textbook whitespace realignment, Unix `man` page
   lineage, and the live `docbook5 -> pandoc gfm` probe remain durable before we
   cross into Markdown and Rust code.
3. **Update Silas Oren Identity Profile (`004` + Failure Mode #8):**
   Register Decision 004 and Failure Mode #8 symmetrically across both
   [`profile.md`](../../profile.md) and [`profile.json`](../../profile.json).

### 3.3 Steel-Manned Counterclaims (Best Case for Option B)

1. **Speed to Tangible Track 7 Diffs:** Skipping `.agents/` plan/report
   persistence avoids two turns of governance writing and puts `document_wireframe.md`
   and `md.rs` on disk sooner.
2. **Avoids Pre-Execution Plan Drift:** If drafting `document_wireframe.md`
   uncovers subtle CommonMark/GFM or comment-header edge cases (such as `<= 80`
   comment walls vs. `100`-col open comment borders and YAML frontmatter), a plan
   written ahead of time might need minor wording adjustments when Stride 2 begins.

Option B is serious when exploration is still murky. It loses cleanly here
because all experimental unknowns were already settled by live probes (`16`-page
PDF verified, `omnicheck doc -v` `errors=12` mapped to exact Rust lines,
`asciidoctor -b docbook5 | pandoc -f docbook -t gfm` proven offline), AND
persisting Decision `004` fixes a real cognitive framing defect alongside its
exact plan boundary.

### 3.4 Cop-Out Check (Zero Trailing Exit Doors)

Option A executes completely right now: Decision `004`, the active Track 7
plan, the `.adoc`/`.pdf` process report, registry updates, profile Failure Mode
`#8`, Go `cpi-si` audit, and 6-mirror sync complete before any `.md` wireframe
or Track 7 code edit starts. No "or we can skip straight to X if you prefer"
exit doors remain.

### 3.5 Extended Decision Taxonomy (`001` Through `004`)

| Decision | Type & Axis | Core Tension Resolved | Canonical Rule Locked |
| :--- | :--- | :--- | :--- |
| [`Decision 001`](../001_track0_modularization_before_track7/decision_record.md) | **Type 1: Order** (Track sequence) | Clean Track 0 Bedrock first vs. Track 7 overhaul first? | **Fixed Microscope First:** Stabilize reference specimens before tuning validator rules (`Track 0 -> Track 7`). |
| [`Decision 002`](../002_preserve_fail_closed_rule_twin_parity_over_outdated_downgrade/decision_record.md) | **Type 2: Law** (Parity invariance) | Downgrade global parity to `-1:OUTDATED` for deferred work? | **Logos Over Convenience:** Keep `.toml == .tablet == builtin_rev5()` fail-closed until full alignment wave opens. |
| [`Decision 003`](../003_calibrate_asciidoc_workbench_before_block3_theorem/decision_record.md) | **Type 3: Readiness** (Workbench config) | Fix shell/Ruby/IDE calibration before Block 3 or defer? | **True the Bench Before Cutting:** Fix broken tooling and surfaced syntax bugs on sight before deeper building. |
| **Decision 004** | **Type 4: Mutually Exclusive Fork & Scope Lock** | Persist bounded Track 7 plan + process report before `.md`/Rust OR jump directly into `.md`? | **Clean Sequences Over False Binaries:** Never present ordered steps as mutually-negating `OR` forks; lock bounded plans and empirical lessons before crossing layers. |

<!-- ====================================================================== -->
<!-- BLOCK 4: AUDIT -- BASELINE TELEMETRY & VERIFICATION GATES              -->
<!-- ====================================================================== -->

## Block 4: Audit -- Measured Pre-Plan Baseline (`2026-11-29`)

All inputs grounding Decision `004` were observed directly on disk prior to
persisting the plan and report:

* **Sealed `.adoc` & Chapter 0 PDF Frontend:**
  `validator/templates/adoc/document_wireframe.adoc` (`1033` lines, `80/80`
  exact `100`-col borders across `40` balanced `tag::[]`/`end::[]` rooms, `16`
  `// [PAGE 01..16]` comments, `adocweave errors=0, warnings=1` solely on
  `toc::[]`) compiles cleanly to `omnicode/docs/document_wireframe.pdf` (`16`
  pages A4, `445,213` B, `52.4%`–`99.7%` vertical fill, visually inspected
  1:1 via `read_file`).
* **Pre-Update `omnicheck doc -v` Probe:** Current compiled `omnicheck`
  reports `errors=12` (`-1:ROLLBACK`) on `document_wireframe.adoc` (missing
  legacy `BLOCK 1:`..`BLOCK 5:` envelope banners, legacy `////`/`143`-col
  assumptions, and false-positive `L309` comment link check), confirming why
  explicit Track 7 rule + Rust alignment is required.
* **Offline `.adoc -> .md` Pipeline Probe:** `asciidoctor 2.0.26 -b docbook5`
  (`50,386` B XML, `exit 0`) piped to `pandoc 3.7.0.2 -f docbook -t gfm`
  (`536` lines, `30,871` B, `exit 0`) runs completely offline with zero network.
* **Track 7 Template & Auditor Layout Verified:** Existing template families
  `{adoc,c,cmake,go,rust,toml}` confirm `validator/templates/md/` as the exact
  peer slot; `auditors/` has `adoc.rs` and `toml.rs`, with no `md.rs` yet.

<!-- ====================================================================== -->
<!-- BLOCK 5: CLOSING BLOCK -- REEL, PORTABLE ANCHORS & HANDOFF             -->
<!-- ====================================================================== -->

## Block 5: Closing -- Operational Reel & Handoff to Stride 1

Decision `004` completes the bridge between the finished `.adoc`/`.pdf` reference
work and the upcoming Track 7 dual-format implementation:

1. **`PLAY` — Immediate Sequence:** Lock [`post_clarity_review.md`](./post_clarity_review.md)
   at `0:AWAIT`, publish [`track7_adoc_and_md_validator_alignment_plan.md`](../../../../../plans/completed/track7_adoc_and_md_validator_alignment_plan.md)
   and [`adoc_wireframe_alignment_and_pdf_textbook_process_report.md`](../../../../../reports/architecture_and_verification/adoc_wireframe_alignment_and_pdf_textbook_process_report.md),
   pass `.agents/tools/cpi-si/runners/run.sh --audit-only`, and sync all 6
   `.agents/` mounts cleanly (preserving `knowledge.lock`).
2. **`PROJECT` — Downstream Readiness:** With bounded Track 7 scope and Failure
   Mode #8 pinned on disk, the very next execution turn opens clean at **Stride 1**
   (`validator/templates/md/document_wireframe.md`), holding `pdf_pipeline`,
   `guide_builder`, `asset_synth`, `standards/`, and `git_hooks/` untouched.
3. **`RECORD` — Linked Records (Intra-`.agents/` Scope):**
   * [Decision 004 Post-Clarity Review](./post_clarity_review.md)
   * [Silas Oren Identity Profile](../../profile.md) & [`profile.json`](../../profile.json)
   * [Track 7 Dual-Format Alignment Sprint Plan](../../../../../plans/completed/track7_adoc_and_md_validator_alignment_plan.md)
   * [`.adoc` Wireframe & `.pdf` Textbook Process Report](../../../../../reports/architecture_and_verification/adoc_wireframe_alignment_and_pdf_textbook_process_report.md)
   * [Decision 001 Record](../001_track0_modularization_before_track7/decision_record.md)
   * [Decision 002 Record](../002_preserve_fail_closed_rule_twin_parity_over_outdated_downgrade/decision_record.md)
   * [Decision 003 Record](../003_calibrate_asciidoc_workbench_before_block3_theorem/decision_record.md)
   * [CPI-SI Deliberation & Reporting Skill](../../../../../skills/cpi-si-deliberation-and-reporting/SKILL.md)
4. **`COMMIT` — Seal:** Speak in sequences when steps are sequential, reserve
   `OR` forks for true exclusives, and never alter Track 7 twins until the
   recorded plan opens on `+1:PROCEED`.

Status: SILAS_OREN_DECISION_004_COMMITTED (Option A Plan + Process Before `.md` -> 2026-11-29)

<!-- END OF BLOCK 5: CLOSING SEAL -->
