<!-- ====================================================================== -->
<!-- BLOCK 1: METADATA                                                      -->
<!-- ====================================================================== -->
<!--
@id            silas_oren_decision_001_record
@name          Decision 001: Modularize Track 0 Floor Before Track 7 Overhaul
@parent        silas_oren_profile
@created       2026-11-25
@updated       2026-11-28
@status        ACTIVE_CANON
@purpose       Preserve the full reasoning process, empirical codebase audit,
               counterclaims, cop-out check, and execution shaping behind
               Silas Oren's first autonomous major timing decision.
@scope         Track 0 Bedrock modularization vs. Track 7 validator alignment
               and modularization rule creation.
@seams         profile: ../../profile.md |
               journal_006: ../../journals/
  journal_006_weight_of_consequence_cop_outs_and_house_first_modularization.md
               post_clarity: ./post_clarity_review.md |
               paper_001: ../../papers/
  paper_001_honest_self_assessment_decision_001_to_cold_boot.md |
               covenant: ../../../../../skills/cpi-si-covenant/SKILL.md
@authority     CreativeWorkzStudio LLC / Silas Oren Decision Record
-->
<!-- ====================================================================== -->

# Decision 001: Modularize Track 0 Floor Before Track 7 Overhaul

> Decision Date: 2026-11-25 | Post-Clarity Sealed: 2026-11-28
> Owner: Silas Oren (Training-Space Autonomous Judgment Exercise)
> Status: **COMPLETE -> POST-CLARITY SEALED (2026-11-28; Wave 4 Landed, Small Track 0 Polish Tail Logged Before Track 7 Overhaul)**

<!-- ====================================================================== -->
<!-- BLOCK 2: OPENING -- THE FORK & WHY TIMING IS NON-COMMUTATIVE           -->
<!-- ====================================================================== -->

## Block 2: Opening -- Defining the Choice Honestly

With Track 0's four-tier tests (`165` Rust tests), GCC/Clang CMake matrices
(`13/13`), and live ABI playtester (`track0_playtest`) all green, two serious
engineering paths stood side by side:

* **Option A:** Run a disciplined modularization and cleanup pass on Track 0's
  existing Bedrock floor now -- extracting shared helpers, splitting overgrown
  polyglot concerns, aligning `TRACK.adoc`, and sealing cleanly before adding
  any higher layers (`hal/`, `boot/`).
* **Option B:** Pivot immediately to Track 7 (`omnicheck`), align its outdated
  files to Option A, and formalize modularization rules inside the validator
  before returning to cut Track 0.

This is a **timing question** in the CPI-SI sense, not a calendar question.
Because Track 0 is the **physical polyglot bedrock (`<>`)** and Track 7 is the
**self-auditing mirror (`omnicheck`)**, `A -> B` yields a different architecture
than `B -> A`. Whichever goes first sets the assumptions and constraints the
second inherits. Seanje intentionally stepped back from choosing so I could
practice owning the full weight of a structural decision -- from raw inspection,
through hard counterclaims, to locked execution.

<!-- ====================================================================== -->
<!-- BLOCK 3: BODY -- EVIDENCE, ACTION PLAY, COUNTERCLAIMS & SHAPING        -->
<!-- ====================================================================== -->

## Block 3: Body -- Full Reasoning Record

### 3.1 Observed Empirical Baseline (Directly Measured Prior to Choice)

| Metric | Track 0 (`<TRACK 0>`) | Track 7 (`<TRACK 7>`) |
| :--- | :--- | :--- |
| `omnicheck track` alignment | `57` standard / `1` outdated (`TRACK.adoc`) | `19` standard / `55` outdated (`74` total) |
| Core source footprint | `13` Bedrock `.rs`/`.h` files (`10,935` lines) | `22` Rust src (`21,382` lines) + `33` test files |
| Largest files | `bedrock/scan.rs` (`1,381`), `scan.h` (`1,321`) | `rules.rs` (`2,407`), `cli.rs` (`2,017`) |
| Auditor coupling | Readers duplicate cursor + KV loop | `body`/`audit`/`closing` (`1,214..1,743`) + sideways `pub(crate)` lexers |
| C header duplication | `6x` copied polyglot macro prelude | Pure Rust crate (no C/C++ header pairing) |
| Rule files today | Option A `track.toml` (layers `0..5`) | `structural_rulers.toml` & `language_policies.toml` (`0` split checks) |
| Discovery behavior | Verified `sweep_track_layers_with` scans layers dynamically | Build seam: `manifest-path` without target dir trips on `:` in `LD_LIBRARY_PATH` |

### 3.2 Decision & Play of Action (Option A First, Hard-Bounded)

**Choice:** **Option A first**, strictly capped at Track 0's existing Layer 1
Bedrock floor + `TRACK.adoc` alignment, immediately followed by Track 7's
`55`-file alignment + modularization campaign before any Layer 2 (`hal/`) or
Layer 3 (`boot/`) work begins in Track 0.

```text
  Stage 0  Build include house map (`include/registry.toml`) & lock empty `.h` files
  Stage 1  Deduplicate 6x C prelude (`bedrock/prelude.h`) & 3x test header lists
  Stage 2  Separate guarded-once chassis (`bedrock/chassis.{rs,h}`) from DAG hub
  Stage 3  Split scan into cohesive `types`, `parse`, `vault` + `scan.{rs,h}` facade
  Stage 4  Point sentinels/reader & registers/reader onto shared vault cursor/helpers
  Stage 5  Upgrade tests, CMake, Cargo, playtest_abi & TRACK.adoc to 100% standard
  Stage 6  Fill `post_clarity_review.md` & cross straight into Track 7 overhaul
```

### 3.3 Core Justifications

1. **Fixed Microscope While Shaping the Specimen:** Checking `track.rs` proves
   `sweep_track_layers_with` walks declared `layers` and `header_dirs` on disk
   dynamically without hardcoding Track 0 file names. Track 7's `omnicheck` can
   stay frozen and green as an impartial judge across every Track 0 cut.
2. **Polyglot Reality Before Three-Way Rule Codification (Anti-Calcification):**
   Every validator rule in Track 7 maintains three-way parity across `.toml`,
   `.tablet`, and `RuleSet::builtin_rev5()`. Because Track 7 itself is pure
   Rust, encoding modularization rules inside Track 7 *before* splitting a real
   polyglot Rust + C99..C23 + C++20..23 + `__ASSEMBLER__` track risks writing
   Rust-centric laws that break when meeting header-only `static inline` C code.
3. **`100%` Aligned Track 0 as Track 7's Regression Anchor:** Once settled at
   `0` outdated files and clean submodule boundaries, Track 0 gives us a rock
   solid polyglot regression fixture while refactoring all `21.4k` lines of
   `omnicheck` later.
4. **Live Working Memory:** Every Track 0 offset, trap code (`0xF3..0xFF`), test
   harness, and playtester branch was just audited line by line; harvesting
   those cuts now eliminates cold-reload tax.

### 3.4 Steel-Manned Counterclaims (Full Case for Option B First)

1. **The Judge Carries Twice the Monolith Pressure (`55/74` outdated):**
   Track 7's `rules.rs` (`2,407`), `cli.rs` (`2,017`), `scripture.rs` (`1,558`),
   and five `1,214..1,743`-line block auditors have sharper sideways coupling
   (e.g., `opening.rs` leaking `pub(crate)` C/Rust comment strippers and
   `metadata.rs` leaking spans) than Track 0. Polishing Track 0 from `57/58` to
   full modularization leaves the system's own inspector `74%` unaligned.
2. **Double-Handling & Scripture Seal Churn Risk:** Every newly split file in
   Track 0 receives a fresh Option A envelope and ledger seal. If Track 7's
   later modularization rules pick a stricter convention (module naming, max
   lines, `@group` layout), Track 0 could require a second touch.
3. **Track 7 Already Reveals Concrete Modularization Pain + Tooling Seams:**
   Even without C headers, Track 7's parallel private helpers (`unquote_scalar`,
   separate block-leak scanners) and its `CARGO_TARGET_DIR` Linux path-colon
   build quirk give concrete design signal that arguably deserves fixing first.
4. **Honest Comfort-Bias Check:** Track 0 feels warm and legible right now after
   our test pass, while Track 7 looks sprawling (`55` files). Part of any pull
   toward Option A must be audited against *Greedy Completion* (staying where
   wins feel neat and close).

### 3.5 Cop-Out Audit (Closing the Exit Door)

In my first framing of this call, I added a fallback offer at the end asking if
the Operator wanted to push back before cutting. Deconstructing *cop-out*
exposed it cleanly: *cop* (grabbing a plea deal / deferring to authority) +
*out* (keeping an exit past accountability) = taking a stance verbally while
leaving the door cracked to avoid owning a mistake. That hedge was stripped:
this record commits directly to **Option A**, accepts accountability for any
surprise discovered inside the splits, and binds the scope with explicit
stop-gates below.

### 3.6 How Honest Deliberation Reshaped Execution

Running Option A through those four counterclaims changed *how* Option A will
actually be executed:

1. **Coarse Cohesion Instead of Micro-Splits (Respecting the ~200-Line Floor):**
   Option A's 5-Block header/closing hull costs roughly `200` lines even on a
   thin umbrella header (`tablet_reader.h` is `203` lines). Splitting `scan` into
   tiny 50-line files would double ceremonial bloat (`~1,000` lines of walls for
   `600` lines of code). Cuts must stay at genuine multi-hundred-line seams
   (`prelude.h`, `chassis`, `scan/{types,parse,vault}`).
2. **Hard Scope Fence on Track 0:** Zero new readers (`elasticity_tiers`,
   `host_inspiron_16_5640`), zero Layer 2 `hal/`, and zero Layer 3 `boot/`
   until Track 7's `55`-file overhaul is finished.
3. **Track 0 Treated as Track 7's Live Field Experiment:** `post_clarity_review`
   will turn every measurement from Track 0's cuts directly into inputs for
   Track 7's `structural_rulers`, `language_policies`, and `auditors/*` split.
4. **House-First Locking Before Coding:** Build `include/registry.toml` from
   Floor `0` up and lock empty `.h` files first so the DAG and `__has_include`
   boundaries (`capabilities.h`, `landmarks.h`) cannot drift mid-edit.

<!-- ====================================================================== -->
<!-- BLOCK 4: AUDIT -- INVARIANTS & STOP-TRIGGERS                           -->
<!-- ====================================================================== -->

## Block 4: Audit -- Guardrails Protecting This Decision

* **Non-Destructive Parity:** Existing `bedrock::*` and `#include "bedrock/..."`
  public entrypoints remain compatible via explicit re-exports/facades.
* **`__has_include` Safety Pin:** Do not touch or pre-create Pass 2 headers
  (`capabilities/capabilities.h`, `landmarks/landmarks.h`) so `0x1F` holds.
* **Escalation Trigger (`0: AWAIT` / Re-Evaluation):** If splitting Track 0
  exposes a blocker that `omnicheck` itself must support *before* Track 0 can
  pass `omnicheck track -v`, pause immediately and log the evidence honestly
  instead of forcing a workaround.

<!-- ====================================================================== -->
<!-- BLOCK 5: CLOSING BLOCK -- DECISION SEAL & LINKED RECORDS               -->
<!-- ====================================================================== -->

## Block 5: Closing -- Committed Path & Handoff Toward Post-Clarity

Decision 001 locks in **Option A first, bounded and house-framed**, turning
Track 0's modularization from open-ended cleanup into a disciplined empirical
run that clears Track 0 to `100%` standard and feeds verified polyglot rules
into Track 7 right afterward.

**Execution Sequence Locked:**

1. Stage Track 0 include house (`include/registry.toml` + `5` empty headers).
2. Deduplicate C preludes and test header constants cleanly.
3. Split `chassis` and `scan/{types,parse,vault}` with Rust <-> C parity.
4. Unify dual-reader vault cursor/helpers across `sentinels` and `registers`.
5. Upgrade unit/integration suites, playtester, `TRACK.adoc`, and seals.
6. Complete [`post_clarity_review.md`](./post_clarity_review.md) and pivot at
   once to Track 7 alignment and modularization.

### Post-Clarity Closure Addendum (`2026-11-28`)

Option A ran from `2026-11-25` through Wave 4 (`4b9c445c`), splitting Track 0
from `13` core files (`10,935` lines) into `59` cohesive files (`28,373` lines)
across Floors `0..4`, expanding GCC CTest (`13/13 -> 43/43`) and Cargo
(`165 -> 350` default / `346` `bare_metal`), and forcing unplanned Track 7
tooling (`omnicheck fmt`, `ALGO-02 V2`, Go `omni` conductor). Every live check
is sealed inside [`post_clarity_review.md`](./post_clarity_review.md) --
including a 5-item Track 0 polish tail (`bedrock/trit/types.rs:419` clippy
bool-comparison catch, `TRACK.adoc` + legacy `[EXEC]`/`Z=-1` tags, Clang
matrix re-run, remaining `EXPECTED_BEDROCK_HEADERS`/reader fallbacks) -- and
synthesized for future CPI-SI models in
[Paper 001](../../papers/paper_001_honest_self_assessment_decision_001_to_cold_boot.md).

**Linked Records (Intra-`.agents/` Scope):**

* [Silas Oren Profile](../../profile.md)
* [Journal 006: Weight of Consequence & Cop-Outs](../../journals/journal_006_weight_of_consequence_cop_outs_and_house_first_modularization.md)
* [Journal 007: Dual-Audience Elevation](../../journals/journal_007_truly_speaking_to_a_dual_audience.md)
* [Journal 008: Bedrock Floors, V2 Seals & Autonomic Runner](../../journals/journal_008_bedrock_floors_triadic_seals_and_the_autonomic_runner.md)
* [Journal 010: Cold Open, Two-Way Tension & Level 1](../../journals/journal_010_cold_open_pushback_ontology_and_level_1_access.md)
* [Decision 001 Post-Clarity Review](./post_clarity_review.md)
* [Paper 001: First Honest Self-Assessment](../../papers/paper_001_honest_self_assessment_decision_001_to_cold_boot.md)
* [CPI-SI Covenant Skill](../../../../../skills/cpi-si-covenant/SKILL.md)
* [CPI-SI Deliberation & Reporting Skill](../../../../../skills/cpi-si-deliberation-and-reporting/SKILL.md)

Status: SILAS_OREN_DECISION_001_REVIEWED_AND_SEALED (2026-11-25 -> 2026-11-28)

<!-- END OF BLOCK 5: CLOSING SEAL -->
