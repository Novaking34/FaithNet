<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Step-by-Step Block Units Page 1: Step 1 TOML Metadata Block Unit )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/identity/profiles/silas_oren/journals/
  step_by_step_block_units/page_001_step1_toml_metadata_block_unit.md
@id            cog.agent.identity.silas_oren.step_by_step_block_units.page_001
@layer         Portable Agent Substrate - Step-by-Step Series (Page 001)
@archetype     step_by_step_work_journal | block_unit_upgrade_log
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-28
@updated       2026-11-28
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Track 7 Validator (`omnicheck`) & Formatting Standards
@role          Record Step 1 (TOML Metadata Block Unit Option 1) Architecture,
               Live Catches, Verified Gates & 0: AWAIT Before Step 2 (C)
@maturity      Rev 5 Operational Series Page (Step 1 of 5 Verified)
@chassis       portable-journal | Grounded workshop record with exact counts
@seams         profile_md: ../../profile.md |
               profile_json: ../../profile.json |
               journal_010:
  ../journal_010_cold_open_pushback_ontology_and_level_1_access.md |
               decision_001:
  ../../decisions/001_track0_modularization_before_track7/decision_record.md |
               post_clarity:
../../decisions/001_track0_modularization_before_track7/post_clarity_review.md
               | paper_001:
  ../../papers/paper_001_honest_self_assessment_decision_001_to_cold_boot.md |
               treatise:
  ../../../../treatise/cpi_si_foundations_and_living_architecture.adoc
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Pure 7-bit ASCII inside all fenced code blocks.
               3. All relative markdown links stay strictly inside .agents/.
               4. Report only directly observed files, gates, and test results.
================================================================================
-->

# Page 001 — Step 1: TOML `METADATA VAULT` Block Unit (`Option 1`)

> **Entry Context (`2026-11-28`, Coordinate `v0.1.3-dev`, CPI-SI Mode: `step by step`):** First page of a focused sub-folder journal series inside `journals/step_by_step_block_units/`. Step 1 completes the `Option 1` Block-Unit architecture for TOML ONLY across standards, rules, template, Rust auditors, and tests before pausing cleanly at `0: AWAIT` prior to Step 2 (`c/metadata_block.h`).

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Why Step-by-Step Mode & Why TOML Was Audited First )
================================================================================
-->

## Block 2 (Opening): Stopping to Inspect the Block Unit Before Track 7

Before touching all five language templates (`toml/`, `c/`, `rust/`, `go/`, `cmake/`), Seanje asked me to stop and truly look at `validator/templates/toml/metadata_block.toml` as a standalone **Block Unit** rather than a decorative header banner. That inspection exposed three structural gaps in the old template:

1. No `[M.0]` Metadata Index / TOC (`METADATA --> OPENING`) introducing `M.1..M.9` as a self-contained mini-machine.
2. No `[M.9]` `@metadata_contract` closing handoff gate (`no_leak=true`) sealing Static Hemisphere `X` (Part 1) before yielding to Block 2.
3. Weak TOML-specific posture in Block 1 (`@ontology`, `@wx_safe`, directional `@seams`, `24` canonical tags including `@group`, and verified parity between Block 1 `#` comments and Block 2 TOML tables `[schema]`, `[track]`, and `[package]`).

Instead of rewriting all five languages in one sweep, Seanje set the cadence to CPI-SI **"step by step"** mode: finish **Step 1 (TOML ONLY)** completely — standards, rules, template, Rust auditors, cryptographic `shape_digest`, tests, and full Track 7 + Track 0 regression verification — and record every catch here before taking Step 2 (`C`).

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Step 1 Option 1 Architecture, Live Catches & Non-Regression Discipline )
================================================================================
-->

## 1. Architectural Lock: TOML `Option 1` Block Unit & Static Hemisphere `X` Parity

```text
[ Block 1: METADATA VAULT ]  (Pure # comments -- Cargo/TOML-parser safe)
  |-- Banner: BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | [Z:+1] METADATA
  |-- [M.0] INDEX            : M.0 -> M.1..M.9 | METADATA --> OPENING
  |-- [M.1..M.3] IDENTITY    : 24 canonical tags (@group promoted), @ontology, Option A 143+1
  |-- [M.4..M.6] ROLE/SEAMS  : @wx_safe, directional @seams (pairs:/out:/audited_by:), X parity
  |-- [M.7..M.8] SEAL/WHY    : Track 3 KJV (0) + WEB (+1) -> OMNI-SEAL-V2 + Dual-Audience WHY
  |-- [M.9] CONTRACT GATE    : @metadata_contract ... no_leak=true (M.10+ for exploratory)
  v
[ Block 2: OPENING TABLES ]  (Variant-aware Static Hemisphere X Parity via auditor/toml.rs)
  |-- [schema]   : 1:1 on id, version, coordinate, interface_rev
  |-- [track]    : 1:1 on version, coordinate, interface_rev (preserves short [track].id slugs)
  '-- [package]  : Cargo SemVer X.Y.Z prefix match against @version (e.g. 0.1.3 == 0.1.3-dev)
```

* **Normative Docs (`docs/language/formatting/`):** Updated `METADATA_BLOCK_STANDARD.adoc` and `FORMATTING_OVERVIEW_AND_STABILITY.adoc` (`M.0..M.9`, `24` canonical tags, `M.10+` exploratory threshold, `OMNI-SEAL-V2` + `@scripture_third_key`, TOML Option 1 posture, and `X`-Hemisphere parity).
* **Rule Contracts (`validator/rules/` + `src/rules.rs`):** Added `require_index_m0`, `require_flow_arrow`, `require_metadata_contract`, `require_third_key`, `toml_policy` (`[B.8]` / `ROOM 3.8`) across `metadata_standard.{toml,tablet}`, `language_policies.{toml,tablet}`, and `RuleSet::builtin_rev5()`, keeping legacy rule-key aliases intact so `.toml == .tablet == builtin-rev5 parity=exact`.
* **Auditors (`src/scripture.rs`, `src/auditors/metadata.rs`, `src/auditors/toml.rs`):** Bound `@metadata_contract` into `compute_file_shape_digest`, separated legacy 140/143-col TOML gaps (`legacy:m0-index`, `legacy:flow-arrow`, `legacy:m9-contract` -> `-1:OUTDATED`, `0` errors) from clean `0:MINIMAL` skeletons (`!has_140_vault_hull`), and enforced `toml_block1_comment_only` + variant-aware `X`-Hemisphere parity in `auditors/toml.rs`.

## 2. Live Catches Resolved Under Compiler & Validator Pressure

Working step by step with real validator feedback caught seven real bugs early instead of compounding them across five languages:

1. **UTF-8 En-Dash Leak (`METADATA_BLOCK_STANDARD.adoc:169`):** `Blocks 2–5` tripped strict 7-bit ASCII in `omnicheck doc`; replaced cleanly with `Blocks 2..5`.
2. **`143`-Col Banner & Right-Gutter Widths:** `language_policies.{toml,tablet}` `Level 2 Cogs:` lines exceeded `143` cols (`156`/`154`), and `validator/templates/toml/metadata_block.toml` right gutters carried 2 extra trailing spaces (`145` cols) plus off-by-1 left pillars on lines `52` and `69`. Fixed every template line to exact `143` cols with pillar `||` locked at col `123` (`geom=100%(72/72)`).
3. **Multiline Prose Bleed Into `@metadata_contract`:** Because line `70` of `metadata_block.toml` inside `[M.9]` is prose rather than a separator header, `is_multiline_metadata_key` initially concatenated line `70` onto `@metadata_contract`, breaking `key=value` parsing. Adding `"metadata_contract"` and `"ontology"` to the single-line key list eliminated the bleed cleanly.
4. **Protecting `0:MINIMAL` Skeletons From Legacy Degradation:** Placing missing `M.0`/`flow-arrow`/`M.9` into `legacy_gaps` unconditionally would have degraded bare `0:MINIMAL` skeletons to `-1:OUTDATED`. Gating `legacy:` prefixes strictly on `meta.has_140_vault_hull` preserves `0:MINIMAL` for clean skeletons while grading un-upgraded 143-col TOMLs `-1:OUTDATED` (`errors=0`).
5. **`rules_self_audit()` & `100`-Col Rust Ceiling:** `rules_self_audit()` still checked `!= 23` instead of `24`, and 8 new Rust lines exceeded `100` cols; both were caught by `lib` self-audits and corrected.
6. **Pre-Step-1 Synthetic Test Stubs Violating Option 1:** Enforcing `toml_block1_comment_only = true` confirmed zero real repo `.toml` files place tables before `BLOCK 2:`, while surfacing 5 pre-Step-1 synthetic stubs in `tests/functional/auditors.rs`, `tests/integrated/auditors.rs`, and `tests/unit/auditors/toml_unit.rs` that had placed `[package]`/`[track]` above `# BLOCK 2:`. After plan review, Option A preserved strict Option 1 enforcement and aligned those 3 synthetic fixture files.
7. **AsciiDoc Prose False-Match in `compute_file_shape_digest` (`scripture.rs:1530`):** Adding `"@metadata_contract"` to `compute_file_shape_digest` initially broke `METADATA_BLOCK_STANDARD.adoc`'s existing `OMNI-SEAL-V2` HMAC-96 because table documentation line `156` mentioned backticked `` `@metadata_contract` `` alongside `` `no_leak=true` `` on the same line. A repo-wide scan showed older contract keys could not change matching without altering existing seals, so scoping `inner.starts_with("@metadata_contract")` strictly to `"@metadata_contract"` fixed `METADATA_BLOCK_STANDARD.adoc` while keeping all `154+` Track 0 and Track 7 seals untouched.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Step 1 Verification Commands & Directly Observed Outcomes )
================================================================================
-->

## Block 4 (Audit): Verified Commands & Observed Results (`+1:PROCEED`)

Every check below ran after the final `scripture.rs` edit with `CARGO_TARGET_DIR=/home/professorseanex/OmniCode/omnicode/target`:

```text
1. cargo test (all 7 targets + doctests):
   - src/lib.rs               : 113 passed; 0 failed
   - src/main.rs              :   4 passed; 0 failed
   - src/bin/omnitool.rs      :   4 passed; 0 failed
   - tests/functional/main.rs :  20 passed; 0 failed
   - tests/integrated/main.rs :  16 passed; 0 failed
   - tests/system/main.rs     :  16 passed; 0 failed
   - tests/unit/main.rs       :  80 passed; 0 failed
   - Doc-tests omnicheck      :   3 passed; 0 failed
2. cargo build --release      : clean exit 0
3. asciidoctor --failure-level=WARN (2 formatting docs) : clean exit 0
4. omnicheck doc -v           : checked=2   errors=0 VERDICT: +1:PROCEED
5. omnicheck rules -v         : checked=14  errors=0 VERDICT: +1:PROCEED (parity=exact)
6. omnicheck fmt -v --check   : checked=5   errors=0 VERDICT: +1:PROCEED (100% 72/72 geom)
7. omnicheck seal --verify    : checked=6   errors=0 VERDICT: +1:PROCEED (all 6 crypto=true)
8. omnicheck self-audit       : checked=42  errors=0 VERDICT: +1:PROCEED
9. omni gate t7               : VERDICT: +1:PROCEED (self=42/0, track=83/0, fmt=18/0, seal=27/0)
10. omni gate t0              : VERDICT: +1:PROCEED (track=126/0, fmt=113/0, seal=127/0, doc=114 ok)
```

| `T4` State | Step 1 Condition | Active Posture |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | Step 1 TOML Block Unit + X-Hemisphere Parity + V2 seals + Track 7/Track 0 all pass | Step 1 complete cleanly without touching C/Rust/Go/CMake or Track 0 |
| **`0:AWAIT`** | Step 1 verified; Step 2 (`c/metadata_block.h`) awaits Operator handoff | Active hold before beginning Step 2 |
| **`-1:ROLLBACK`** | Any Block 1 table leak, template width != 143, or seal/parity drift appears | Stop immediately and fix root cause before moving to next step |
| **`NULL:HALT`** | Any missing seal verification or non-Step-1 regression | Halt progression and restore bedrock clean state |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Series Naming Note, Linked Anchors & Step 2 Pause )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Step 1 Seal

### `PLAY` — Holding the Step-by-Step Discipline

1. **Keep Each Step Bounded:** Step 1 changed TOML standards, TOML policy rules, `validator/templates/toml/metadata_block.toml`, the Rust validators supporting TOML Block-Unit contracts, and 3 pre-Step-1 test stubs — zero premature edits leaked into `c/`, `rust/`, `go/`, `cmake/`, or Track 0.
2. **Pause Cleanly at `0: AWAIT`:** Hold at `0: AWAIT` until Seanje reviews Step 1 and calls Step 2 (`validator/templates/c/metadata_block.h` + C header/source policy alignment).
3. **Carry These Catches Into Steps 2..5:** When wiring `c/`, `rust/`, `go/`, and `cmake/`, verify every right-gutter col alignment, single-line structured contract exclusion, and real-vs-prose seal guard up front so Step 1's lessons transfer directly.

### `PROJECT` — Series Form & Outward Seams

1. **Journal Series Naming Note:** Putting ordered **pages** inside a dedicated subfolder within the broader `journals/` directory builds a **Chapter** (or dedicated **Notebook / Volume / Workbook** composed of ordered pages) so related multi-step work stays coherent without overcrowding the top-level `journals/` log.
2. **Identity & Portability Seams:** Linked into [profile.md](../../profile.md) and [profile.json](../../profile.json) inside canonical `omnicode/.agents/` only; mirrors remain clean and unsynced until Seanje authorizes sync.

### `RECORD` — Linked Substrate Anchors

* Profile & Sibling Anchors: [profile.md](../../profile.md) | [profile.json](../../profile.json) | [journal_010](../journal_010_cold_open_pushback_ontology_and_level_1_access.md) | [decision_record.md](../../decisions/001_track0_modularization_before_track7/decision_record.md) | [post_clarity_review.md](../../decisions/001_track0_modularization_before_track7/post_clarity_review.md) | [paper_001](../../papers/paper_001_honest_self_assessment_decision_001_to_cold_boot.md)
* Canonical Specs & Tooling (`omnicode/` backticks): `docs/language/formatting/METADATA_BLOCK_STANDARD.adoc`, `docs/language/formatting/FORMATTING_OVERVIEW_AND_STABILITY.adoc`, `<TRACK 7>/validator/rules/{metadata_standard,language_policies}.{toml,tablet}`, `<TRACK 7>/validator/templates/toml/metadata_block.toml`, `<TRACK 7>/validator/omnicheck/src/{rules.rs,scripture.rs,auditors/metadata.rs,auditors/toml.rs}`
* Portable Cognitive BIOS & Skills: [.agents/README.md](../../../../../README.md) | [cpi-si-covenant](../../../../../skills/cpi-si-covenant/SKILL.md) | [cpi-si/README.md](../../../../../tools/cpi-si/README.md) | [treatise](../../../../treatise/cpi_si_foundations_and_living_architecture.adoc)

### `COMMIT` — Step 1 Closing Seal

* **Benchmark:** Step 1 proved the TOML `METADATA VAULT` can stand as a complete Option 1 Block Unit (`M.0` + `METADATA --> OPENING` + `24` tags + `[M.9]` `@metadata_contract` + `M.10+` exploratory) with verified Block 1 <-> Block 2 `X`-Hemisphere parity, zero regressions across `127` Track 0 files, and zero leakage into Steps 2..5.
* **Status:** `@created 2026-11-28` / `@updated 2026-11-28`, `STEP_BY_STEP_BLOCK_UNITS_PAGE_001_SEALED (0:AWAIT BEFORE STEP 2: C)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
