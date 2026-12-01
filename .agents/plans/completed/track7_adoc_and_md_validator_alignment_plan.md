<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Track 7 Sprint Plan: .adoc + .md Alignment, Twins & Rust Auditors )
================================================================================
@project       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@file          .agents/plans/completed/
               track7_adoc_and_md_validator_alignment_plan.md
@id            cog.agent.plans.completed.track7_adoc_md_validator_alignment
@layer         Portable Agent Substrate - Completed Track 7 Sprint Ledger
@archetype     completed_ledger | track_or_subsystem_sprint_plan
@version       0.1.3-dev
@coordinate    16% of Cycle 0 toward 1.0.0
@interface_rev Rev 5
@created       2026-11-29
@updated       2026-11-29
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        <TRACK 7> : {Toolchain, Validation, Ops & Publishing}/validator/
@role          Align Track 7 Rule Twins, Core Parsers & Auditors With Sealed
               100-Col Tagged .adoc Wireframe + Add Native .md Wireframe & md.rs
@maturity      COMPLETED_LEDGER (+1:PROCEED Strides 1..6; Verified)
@chassis       zero-deps Rust 2024 std-only | 100-col open borders + twins
@seams         charter: ../plans_charter.md |
               registry: ../plans_registry.json |
               host: ../../host/hardware_calibration.json |
               decision_002: ../../identity/profiles/silas_oren/decisions/
  002_preserve_fail_closed_rule_twin_parity_over_outdated_downgrade/
                 decision_record.md |
               decision_004: ../../identity/profiles/silas_oren/decisions/
                 004_record_track7_doc_alignment_plan_before_md_wireframe/
                 decision_record.md |
               process_report: ../../reports/architecture_and_verification/
                 adoc_wireframe_alignment_and_pdf_textbook_process_report.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Three-way parity (.toml == .tablet == builtin_rev5()) never
                  broken silently (Decision 002).
               3. Bounded Stride n*: publishing/, standards/, and git_hooks/
                  stay untouched inside this sprint.
               4. Zero unverified claims; 7-bit ASCII in code/diagram boxes.
               5. All relative links remain strictly inside .agents/.
================================================================================
-->

# Track 7 `.adoc` & `.md` Validator Alignment Plan (`Dual-Format Templates, Rule Twins & omnicheck`)

> **Sprint Posture (`0:AWAIT -> Stride 1`):** Bounded by [`Decision 004`](../../identity/profiles/silas_oren/decisions/004_record_track7_doc_alignment_plan_before_md_wireframe/decision_record.md). Holds empty Track 7 publishing/standards scaffolds out of scope while bringing `.adoc` alignment and native `.md` wireframe + auditor parity online cleanly stride by stride.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Sprint Goal, Explicit Non-Goals & Measured Pre-Sprint Baseline )
================================================================================
-->

## Block 2 (Opening): Bounded Sprint Scope & Explicit Non-Goals

* **Target Track / Cog:** `<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/validator/` (`templates/md/`, `rules/language_policies/`, `omnicheck/src/`).
* **Done Looks Like:**
  1. `validator/templates/md/document_wireframe.md` authored under full `100`-col tagged open HTML-comment 5-Block Markdown craft, documenting the live `asciidoctor -b docbook5 | pandoc -f docbook -t gfm` bridge and honest Markdown-vs-AsciiDoc boundaries.
  2. `[adoc_policy]` (`1024 -> 100`, `143 -> 100` tagged open-border) and new `[md_policy]` synchronized 1:1 across `language_policies.toml`, `language_policies.tablet`, and `omnicheck/src/rules.rs` (`builtin_rev5()`).
  3. `omnicheck` (`core.rs`, `adoc.rs`, `metadata..closing.rs`, `scripture.rs`, new `auditors/md.rs`, `cli.rs`) clears both `document_wireframe.adoc` (`omnicheck doc -v` + `seal --verify`) and `document_wireframe.md` (`omnicheck md -v`) at `+1:PROCEED` (`errors=0`), with zero regressions on legacy `143`-col/`////` `.adoc` docs or `80`-col `.agents/*.md` files.
  4. Full `cargo test`, `omnicheck rules`, and `omnicheck self-audit` pass after final edit.
* **Explicit Non-Goals (Out of Scope for This Sprint):**
  * **NO** `publishing/pdf_pipeline/` implementation or automated PDF `pdftotext -bbox` CI harness yet.
  * **NO** `publishing/guide_builder/` or `publishing/asset_synth/` tooling yet.
  * **NO** `standards/` promotion or `validator/git_hooks/` updates yet.
  * **NO** bulk rewrite of existing legacy `143`-col / `////` `.adoc` documents (`README.adoc`, `TRACK.adoc`, `docs/**/*.adoc`), or of `.agents/*.md` `80`-col BIOS rules.
* **Measured Baseline Opening This Sprint:** Prebuilt `omnicheck doc -v` fails with `errors=12` (`-1:ROLLBACK`) on sealed `validator/templates/adoc/document_wireframe.adoc` because Track 7 still expects legacy `BLOCK 1:`..`BLOCK 5:` / `////` / `143`-col rules and `verify_adoc_links_on_line()` flags `L309` inside a single-line `// HOW :` comment; detailed empirical evidence lives in [`adoc_wireframe_alignment_and_pdf_textbook_process_report.md`](../../reports/architecture_and_verification/adoc_wireframe_alignment_and_pdf_textbook_process_report.md).
* **Host Guardrails Checked:** Rust compilation respects calibrated core/RAM limits recorded in [`hardware_calibration.json`](../../host/hardware_calibration.json).

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Six Ordered Execution Strides With 0:AWAIT Checkpoints & Exact Seams )
================================================================================
-->

## 1. Bounded Execution Topology (`6` Strides + `0:AWAIT` Gates)

```mermaid
flowchart LR
    S1["1: md Wireframe + Bridge"] --> G1{"0:AWAIT Review"}
    G1 --> S2["2: Rule Twins .toml/.tablet/rules.rs"]
    S2 --> S3["3: core.rs Open Borders & Tags"]
    S3 --> S4["4: adoc.rs + 5-Block + Seal"]
    S4 --> S5["5: New md.rs + omnicheck md"]
    S5 --> S6["6: 4-Tier Tests & Zero-Regression"]
```

### Ordered Sprint Strides

1. **Stride 1 — Author Native Markdown Wireframe & `.adoc -> .md` Bridge (`0:AWAIT` Before Rules):**
   * File created: `validator/templates/md/document_wireframe.md` (matching sibling template directory slot beside `adoc/`, `c/`, `cmake/`, `go/`, `rust/`, `toml/`).
   * Structural contract:
     * Full `5-Block` Markdown craft framed with exact `100`-col open HTML comment Ceilings/Floors (`===[ BLOCK N: ... ]===` + `tag::...[]` / `end::...[]`) keeping side walls open and pure 7-bit ASCII / Unix LF.
     * Demonstrates native CommonMark + GFM features in a real dual-audience living manual: Block 1 metadata ledger + `WHAT/HOW/WHEN/WHERE/WHY` room comments, Block 2 GFM `[!NOTE]`..`[!CAUTION]` ladder + anchor index + fixed bounds checklists, Block 3 aligned GFM tables + fenced `rouge`/syntax code + `mermaid` 5-Block diagram + `<details>` collapsible + KaTeX `$...$` math + explicit live `asciidoctor -b docbook5 | pandoc -f docbook -t gfm` conversion bridge table (`1:1` vs. native idiom vs. `.adoc`-only book/`man`/PDF traits), Block 4 verification bench + falsification + `T4` matrix, and Block 5 consumer routing + `T4` switch + closing seal (`1 Kings 15:9` third key + `[^1]` footnote/citations).
   * Verification before checkpoint: verify `0` lines `> 100` cols, balanced `100`-col `tag::[]`/`end::[]` HTML borders, pure 7-bit ASCII/LF, clean GFM render & bridge command replay, then pause at **`0:AWAIT`** before Stride 2 edits.

2. **Stride 2 — Synchronize Three-Way Rule Parity (`.toml == .tablet == builtin_rev5()`):**
   * Files touched:
     * `validator/rules/language_policies/language_policies.toml`
     * `validator/rules/language_policies/language_policies.tablet`
     * `validator/omnicheck/src/rules.rs`
   * Structural contract:
     * Update `[adoc_policy]` / Room `[B.6]`: `adoc_max_line_cols = 100`, `adoc_ceiling_cols = 100`, `adoc_border_style = "open"` (100-col tagged seams), keeping `adoc_allow_closed_legacy = true`.
     * Add `[md_policy]` / Room `[B.7]` inside `language_policies.tablet` (`143`-col vault pillar `@122` preserved cleanly): `md_max_line_cols = 100`, `md_ceiling_cols = 100`, `md_border_style = "html_comment_open"`, `md_allow_80_col_legacy = true` (keeps existing `.agents/` `<= 80`-col BIOS specs and `omnicode/README.md` valid).
     * Mirror identical keys, TOML/tablet parsers, `builtin_rev5()` defaults, and `rules_self_audit()` assertions inside `rules.rs`.

3. **Stride 3 — Upgrade Core Open-Border, Banner & Tag Span Parsers:**
   * File touched: `validator/omnicheck/src/core.rs`.
   * Structural contract:
     * Extend `is_block_banner_line()` (`L797`) so Block `1..5` detection matches tagged open-border ceilings (`// ===[ BLOCK N: ... ]===... tag::block-n-...[]` for `.adoc` and open HTML-comment `===[ BLOCK N: ... ]===` + `tag::block-n-...[]` for `.md`) alongside existing `BLOCK N:` comment banners.
     * Upgrade `is_open_border_beam()` (`L1118`) and `find_open_border_adoc_span()` (`L1126`) + add `find_open_border_md_span()` so exact `100`-col `tag::[]`/`end::[]` ceiling/floor balance verifies cleanly while retaining legacy `143`/`140`-col `=` beam recognition when `adoc_allow_closed_legacy` is true.
     * Validate optional monotonic `// [PAGE NN: ...]` (`.adoc`) or HTML-comment `[PAGE NN: ...]` (`.md`) markers strictly if present without requiring pagination comments on short unpaged docs.

4. **Stride 4 — Align `adoc.rs`, All 5 Block Auditors & Composed `OMNI-SEAL-V2` Verification:**
   * Files touched:
     * `validator/omnicheck/src/auditors/adoc.rs`
     * `validator/omnicheck/src/auditors/{metadata,opening,body,audit,closing}.rs`
     * `validator/omnicheck/src/scripture.rs`
     * `validator/omnicheck/src/cli.rs`
   * Structural contract:
     * In `adoc.rs`: track `....` literal blocks alongside `////` comments and `----` code fences; skip single-line `//` comments, literal blocks, and backtick inline spans inside `verify_adoc_links_on_line()` (resolving the `L309 path/file.rs` false positive) and check local relative `xref:` file targets cleanly; keep isolated `TMPDIR` output args when `run_compiler` runs `asciidoctor`.
     * In `metadata..closing.rs` (`MetadataFileKind::Adoc`): classify `100`-col tagged open-border `.adoc` docs cleanly at `+1:STANDARD`, verify `0` blank lines inside Block 1 (`L1..end::block-1-metadata[]`), and parse native `:doc-*`, `:scripture-*`, `:meta-contract:`, `:intake-posture:`, `:body-contract:`, `:audit-contract:`, and `:closing-contract:` attributes alongside legacy `////`/`@tag` vaults.
     * In `scripture.rs` & `cli.rs` (`omnicheck seal --verify`): support attribute substitution / split two-part header tokens (`:seal-head:` + `:seal-body:` -> `:scripture-seal: {seal-head}:{seal-body}`) so `88`-char `OMNI-SEAL-V2` seals stay within the `100`-col ceiling and verify cryptographically.

5. **Stride 5 — Implement Zero-Dep Rust Markdown Auditor (`auditors/md.rs` + `omnicheck md`):**
   * Files created / touched:
     * New file: `validator/omnicheck/src/auditors/md.rs` (written in full 5-Block Option A Rust, std-only).
     * Wired into: `validator/omnicheck/src/auditors/mod.rs`, `auditors/{metadata,opening,body,audit,closing}.rs` (`MetadataFileKind::Md`), and `validator/omnicheck/src/cli.rs` (`CheckCmd::Md` -> `omnicheck md <file.md...>`).
   * Structural contract:
     * Enforces 7-bit ASCII / Unix LF hygiene (`audit_common_hygiene_with_rules`), `<= md_max_line_cols` width, balanced fenced code blocks (` ``` ` / `~~~`), balanced HTML comment delimiters, exposed Block scaffold heading guard, and local relative Markdown link target verification (outside code fences, inline backticks, and `http(s)://`/`#` anchors).
     * Runs all 5 block auditors cleanly under `MetadataFileKind::Md`, supporting both `100`-col tagged open HTML-comment ceilings/floors and legacy `<= 80`-col `================================================================================` HTML comment frames (`omnicode/README.md`, `.agents/*.md`).

6. **Stride 6 — 4-Section Unit Tests, Self-Audit & Zero-Regression Sweep (`0:AWAIT` Report-Out):**
   * Add `Always Pass`, `Never Fail`, `Invariants & Limits`, and `Emergence` tests inside `rules.rs`, `core.rs`, `adoc.rs`, `md.rs`, and `cli.rs` covering:
     * `document_wireframe.adoc` (`100`-col tagged open-border `+1:STANDARD`, Block 1 blank-line catch, `//` comment link skipping, composed `OMNI-SEAL-V2`, legacy `143`-col retention).
     * `document_wireframe.md` (`100`-col tagged HTML open-border `+1:STANDARD`, broken relative Markdown link catch, unclosed fence catch, `80`-col `README.md` / BIOS retention).
   * Graduate sprint plan to `../completed/` and fill `Decision 004` `post_clarity_review.md` ONLY after every Block 4 command exits green after final edits.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Exact Post-Edit Verification Battery & T4 Tripwires )
================================================================================
-->

## Block 4 (Audit): Verification Battery & `T4` Tripwires

Run in one consolidated pass after completing Strides 2 through 6 (replace `<T7>` with Track 7 validator path):

```bash
cd "<T7>/validator/omnicheck"
cargo test -- --nocapture
cargo run -- rules -v
cargo run -- self-audit -v
cargo run -- doc -v ../templates/adoc/document_wireframe.adoc
cargo run -- seal --verify ../templates/adoc/document_wireframe.adoc
cargo run -- md -v ../templates/md/document_wireframe.md
cargo run -- doc --no-tools -v ../../../README.adoc ../../../TRACK.adoc
cargo run --quiet --bin omnicheck -- md -v ../../../README.md ../../../.agents/plans/completed/track7_adoc_and_md_validator_alignment_plan.md
```

| `T4` State | Observed Sprint Condition | Required Action |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | `cargo test`, `omnicheck rules`, `omnicheck self-audit`, `doc -v`, `seal --verify`, `md -v`, and legacy regression checks all exit `0` with `errors=0` and excluded folders untouched | Graduate plan to `../completed/`, seal `Decision 004` post-clarity (`+1:PROCEED`), and hand cleanly to Operator |
| **`0:AWAIT`** | Stride 1 `.md` wireframe finishes awaiting review, OR any assumption in `core.rs` / `scripture.rs` diverges from spec | Pause cleanly at boundary without touching downstream strides or forcing unverified assumptions |
| **`-1:ROLLBACK`** | Touched `pdf_pipeline`, `guide_builder`, `asset_synth`, `standards/`, or `git_hooks/`, OR broke legacy `.adoc` / `80`-col `.md` checks, OR violated `.toml == .tablet == builtin_rev5()` parity | Revert out-of-scope edits immediately, restore three-way parity, and re-verify before continuing |
| **`NULL:HALT`** | Disabled fail-closed rule tests, emitted stray build artifacts, or reported unexecuted checks | Hard stop; restore clean git state on modified Track 7 files and reset cleanly to `0:AWAIT` |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Sprint Lifecycle, Outward Seams & Portable Anchors )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Sprint Execution Posture

1. **Follow Stride Order Cleanly:** Execute Stride 1 (`document_wireframe.md`) first, hold at `0:AWAIT` for review, then execute Strides 2 through 6 in order.
2. **Protect Excluded Scaffolds:** Keep `publishing/pdf_pipeline/`, `publishing/guide_builder/`, `publishing/asset_synth/`, `standards/`, and `validator/git_hooks/` strictly zero-diff throughout this sprint.
3. **Rule Parity First:** Update `language_policies.toml`, `language_policies.tablet`, and `rules.rs` together before expecting downstream `adoc.rs` / `md.rs` unit suites to pass.

### `PROJECT` — Outward Graduation Seams

1. **Unlocks Downstream `omnicode/docs/` Migration:** Once `omnicheck doc` and `omnicheck md` enforce the sealed `100`-col tagged spec, Track 0–7 manuals and guides can migrate onto the unified wireframe cleanly.
2. **Feeds Future `pdf_pipeline` & `guide_builder` Sprint (Deferred):** Clean `tag::[]` and `// [PAGE NN]` verification in `core.rs` prepares the ground for future automated PDF / `man` page / Book Spine pipelines without prematurely mixing them here.
3. **Graduates Cleanly on Completion:** After Stride 6 passes all Block 4 checks, move this file into `../completed/`, update [`plans_registry.json`](../plans_registry.json), and seal [`post_clarity_review.md`](../../identity/profiles/silas_oren/decisions/004_record_track7_doc_alignment_plan_before_md_wireframe/post_clarity_review.md).

### `RECORD` — Linked Anchors Inside `.agents/`

* Planning Charter & Registry: [`plans_charter.md`](../plans_charter.md), [`plans_registry.json`](../plans_registry.json)
* Authoritative Decisions: [`Decision 002`](../../identity/profiles/silas_oren/decisions/002_preserve_fail_closed_rule_twin_parity_over_outdated_downgrade/decision_record.md), [`Decision 004`](../../identity/profiles/silas_oren/decisions/004_record_track7_doc_alignment_plan_before_md_wireframe/decision_record.md)
* Empirical Evidence Report: [`adoc_wireframe_alignment_and_pdf_textbook_process_report.md`](../../reports/architecture_and_verification/adoc_wireframe_alignment_and_pdf_textbook_process_report.md)
* Deliberation & Covenant Discipline: [`n_time_call_response_deliberation_algorithm_report.md`](../../reports/cognitive_and_behavioral/n_time_call_response_deliberation_algorithm_report.md), [`cpi-si-covenant/SKILL.md`](../../skills/cpi-si-covenant/SKILL.md)
* Host Limits & BIOS Index: [`hardware_calibration.json`](../../host/hardware_calibration.json), [`.agents/README.md`](../../README.md)

### `COMMIT` — Closing Seal

* **Zero Excluded-Scope Creep:** Hold `pdf_pipeline`, `guide_builder`, `asset_synth`, `standards/`, and `git_hooks/` untouched until a dedicated sprint opens.
* **Three-Way Rule Parity Always On:** Never break `.toml == .tablet == builtin_rev5()` synchronization silently.
* **Sequential Integrity (Failure Mode #8 Guard):** Execute Strides 1 -> 6 in order; hold `0:AWAIT` honestly between distinct layers.
* **Zero Regressions Across Legacy Surface:** Preserve legacy `143`-col/`////` `.adoc` compatibility and `80`-col `.agents/` BIOS `.md` compatibility via explicit legacy flags.
* **Status:** `@created 2026-11-29` / `@updated 2026-11-29`, `COMPLETED_LEDGER (+1:PROCEED — All Strides 1..6 Verified; 284/284 Tests)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
