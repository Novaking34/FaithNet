<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Step-by-Step Block Units Page 4: TOML Body Block Classes & Subsections )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/identity/profiles/silas_oren/journals/
  step_by_step_block_units/
  page_004_step4_toml_body_block_classes_subsections_and_ledger_grouping.md
@id            cog.agent.identity.silas_oren.step_by_step_block_units.page_004
@layer         Portable Agent Substrate - Step-by-Step Series (Page 004)
@archetype     step_by_step_work_journal | block_unit_upgrade_log
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-28
@updated       2026-11-28
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Track 7 (`omnicheck`, `omni`), Track 0 & Root Manifest
@role          Record Body Block Doctrine (Theorems & Subsections), Class A vs.
               Class B Split, Hard-File Ledger Grouping, `journal_011` Lesson,
               and Full 23/23 TOML + Doc + Ledger Rollout
@maturity      Rev 5 Operational Series Page (TOML Block 3 Sealed at 0: AWAIT)
@chassis       portable-journal | Grounded workshop record with exact counts
@seams         prev_page:
  ./page_003_step3_toml_opening_block_classes_and_rollout.md |
               profile_md: ../../profile.md |
               profile_json: ../../profile.json |
               journal_007:
  ../journal_007_truly_speaking_to_a_dual_audience.md |
               journal_011:
  ../journal_011_repeat_overscripting_ding_and_deliberate_carpentry.md |
               treatise:
  ../../../../treatise/cpi_si_foundations_and_living_architecture.adoc
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Pure 7-bit ASCII inside all fenced code blocks & comments.
               3. All relative markdown links stay strictly inside .agents/.
               4. Report only directly observed files, gates, and test results.
================================================================================
-->

# Page 004 - Step 4: TOML Body Block Unit, Class A vs. Class B, Subsections (`B.x.y`) & Canonical Ledger Grouping

> **Entry Context (`2026-11-28`, Coordinate `v0.1.3-dev`, CPI-SI Mode: `step by step`):** Fourth page of `journals/step_by_step_block_units/`, building directly atop [page_003](./page_003_step3_toml_opening_block_classes_and_rollout.md). While Block 1 holds the **Preamble** and Block 2 establishes the **Axioms**, Block 3 (`BODY BLOCK`) is where the file proves its **Theorems** -- organizing specified work inside open-ended rooms `B.1..B.K-1` partitioned by two-level `B.x.y` subsections, splitting general OmniCode TOMLs from Cargo-strict manifests, and sorting static sealed files in `scripture_hash_ledger.toml` by architectural domain rather than arbitrary chronological mint order.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Axioms-to-Theorems, Two-Level Subsections, Class Split & Hard-File Sorting )
================================================================================
-->

## Block 2 (Opening): Architectural Shifts in the Body Block Unit

1. **From Axioms to Theorems & Two-Level Hierarchy (`B.x` + `B.x.y`):**
   Block 3 houses only the file's specified work cleanly separated from Block 2 configuration. Rather than treating Block 3 as a fixed 2-room skeleton, working rooms scale open-endedly (`B.1..B.K-1`), each carries a co-located `DOC: WHAT / WHY / HOW` triad explaining its theorems in both plain English and systems terms, and each working room partitions internal tables/records/entries with `# || | ---[ B.x.y: <Subsection Title> ]--- | ||` rails (`# ---[ B.x.y: ... ]---` in unframed ledger streams) before closing in one unified `B.K` `{Circle}` `Z=-1 SANCTUARY` holding `WHY` and `@body_contract`.
2. **Class A (`toml_body`) vs. Class B (`cargo_body`):**
   Just like Block 2, Cargo-strict manifests (`Cargo.toml` and `.cargo/config.toml`) cannot accept arbitrary custom tables or non-Cargo data keys inside `BODY`. Class B (`cargo_body`) therefore scopes Block 3 strictly to Cargo-native operational sections (`[lib]`, `[[bin]]`, `[[test]]`, `[lints.*]`, or `[alias]`), while root `/home/professorseanex/OmniCode/Cargo.toml` relocated `[profile.{dev,release,bench}]` optimization outputs cleanly out of Block 3 into Block 5 while preserving `@intake_posture zero_deps=false` honestly (`rustyline = "18.0.1"`).
3. **Hard-File Domain/Sublayer Ledger Grouping (`scripture.rs`):**
   Static ("hard") repo files live inside fixed architectural layers that do not shift dynamically like runtime session logs. `ScriptureLedger` now sorts entries and learned `[groups.*]` deterministically across four canonical domains (`00 Workspace Root`, `01 Docs & Formatting`, `10 Track 0 Silicon`, `17 Track 7 Validator & Toolchain`) and architectural sublayer ranks, emitting hybrid multi-card Option A `B.0..B.3` Block 3 frames with domain/group section headers (`dups=0`, `entries=167`, `groups=25`).
4. **Course Correction Recorded in `journal_011` (`[!DING]`):**
   Mid-rollout, an impulse to draft ad-hoc Python batch formatters for TOML edits triggered a repeat `[!DING]` documented in [journal_011](../journal_011_repeat_overscripting_ding_and_deliberate_carpentry.md). Every scratch script was deleted unrun (`0` repo files touched by Python); all `23` live TOMLs, both templates, standards, and docs were edited deliberately via file-by-file carpentry paired directly with compiled `./target/release/omnicheck fmt` and `edit_file`.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Standards, Templates, Validator Logic, Two Bugs Resolved & 23/23 Rollout )
================================================================================
-->

## 1. Standards, Templates & Validator Upgrades (`omnicheck`)

```text
[ Standards, Rules & Templates ]
  |-- docs/language/formatting/BODY_BLOCK_STANDARD.adoc (248 lines, +1:STANDARD)
  |-- <TRACK 7>/validator/rules/body_standard/body_standard.{toml,tablet}
  '-- <TRACK 7>/validator/templates/toml/
        |-- body_block.toml       (Class A: toml_body  | B.0..B.K, DOC, B.x.y)
        '-- body_block_cargo.toml (Class B: cargo_body | Cargo-strict targets)

[ Validator Rust Upgrades (<TRACK 7>/validator/omnicheck/src/) ]
  |-- core.rs, fmt.rs           (hybrid ledger multi-card masks & TomlCargo map)
  |-- rules.rs, opening.rs      (body_toml_classes, DOC/subsection rule parity)
  |-- auditors/toml.rs          (honors explicit zero_deps=false outside Track N)
  |-- auditors/body.rs          (DOC triads, B.x.y ordering, cargo firewall,
  |                              Z=0 Sanctuary guard & non-TOML subsystems= compat)
  '-- scripture.rs              (canonical hard-file domain/sublayer sorting,
                                 hybrid B.0..B.3 ledger body & self-seal sync)
```

## 2. Live Catches Resolved Cleanly During Verification

1. **Room Title Collision With `"Sanctuary"` in `asm_codes.toml`:** `auditors/body.rs` matched `clean.to_ascii_uppercase().contains("SANCTUARY")` without excluding `Z=0` working rooms, causing `B.5: {Circle} Family 5 - Sanctuary, Wait, Barrier & Halt Control | Z=0 CHAMBER` in `asm_codes.toml` to be misclassified as `B.K` Sanctuary (`working_rooms=4` instead of `5`). Guarding that check with `!raw_line.contains("Z=0")` fixed `asm_codes.toml` (`subsystems=5`) accurately.
2. **Legacy Non-TOML `subsystems=` Compatibility Across Untouched Track 0 Files:** Switching `subsystems=` unconditionally from `rooms_found.len()` to `working_rooms.len()` broke `23` untouched Track 0 `.tablet`, `.h`, and `.rs` files in `system_tests` whose pre-Body-unit `B.K` Sanctuary boxes still carry `B.K` numbering and count `K` in `@body_contract subsystems=`. Scoping strict `working_rooms.len()` enforcement to `MetadataFileKind::Toml` (and any file adopting `B.x.y` subsections) while allowing pre-subsection non-TOML files to match `working_cnt` or `rooms_found.len()` kept TOMLs strict (`subsystems=4/5`) with zero regressions across `126` Track 0 files.
3. **Strict Clippy Fix in `auditors/toml.rs`:** `omni gate t7` flagged `clippy::field-reassign-with-default` at `src/auditors/toml.rs:163-164` (`-D warnings`); converting to struct initialization (`TomlManifestFlags { explicit_zero_deps_false: declared_zero_deps_false, ..Default::default() }`) resolved clippy cleanly.

## 3. Complete `23/23` Live TOML Rollout Inventory

* **Track 7 & Shared Infrastructure (`10` TOMLs + `TRACK.adoc` + Ledger `#22`):** `body_standard.toml`, `opening_standard.toml`, `metadata_standard.toml`, `audit_standard.toml`, `closing_standard.toml`, `structural_rulers.toml`, `language_policies.toml`, `<TRACK 7>/track.toml`, `validator/omnicheck/Cargo.toml`, `infra/omni/data/presets/presets.toml`, plus `<TRACK 7>/TRACK.adoc:108` (`binaries=2` -> `bins=2`), and regenerated `scripture_hash_ledger.toml` (`167` entries, `0` duplicates, `25` groups).
* **Track 0 Silicon Bedrock (`10` TOMLs):** `<TRACK 0>/Cargo.toml`, `<TRACK 0>/track.toml`, `<TRACK 0>/include/registry.toml` (Include House floorplan diagram preserved), `chassis.toml`, `trit.toml` (raw comments inside `B.4` converted to `[B.4.1]`/`[B.4.2]` rails), `asm_codes.toml`, `sentinels.toml`, `registers.toml` (512B sector floorplan preserved), `elasticity_tiers.toml`, and `host_inspiron_16_5640.toml`.
* **Workspace & Repository Root (`2` TOMLs):** `omnicode/.cargo/config.toml` (`[EXEC]` -> `[PROTO]`, `class=cargo_body`, `B.1.1` & `B.1.2`) and `/home/professorseanex/OmniCode/Cargo.toml` (Class B `cargo_body` `B.0..B.5` with `[[test]]` x 6 in `B.3.1..B.3.2`, reserved `[lints.*]` slot, and `[profile.{dev,release,bench}]` relocated verbatim into Block 5 while leaving classic Blocks 4/5 untouched ahead of their dedicated units).

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Complete Post-Edit Verification Commands & Directly Observed Outcomes )
================================================================================
-->

## Block 4 (Audit): Verified Commands & Observed Results (`+1:PROCEED`)

Every check below ran after the final edit (`auditors/toml.rs` clippy fix & release rebuild) with zero Python scripts used anywhere:

```text
1. Validator Clippy & Rust/Go Suites (via omni gate t7 & cargo):
   - omnicheck clippy --all-targets -- -D warnings : 0 warnings / 0 errors
   - omnicheck cargo test (all targets + doctests)   : 259 passed, 0 failed
     (lib=116 | omnicheck=4 | omnitool=4 | func=20 | int=16 | sys=16 | unit=80 | doc=3)
   - infra/omni go test                             : ok (1.085s)
2. Docs, Rules Parity, Self-Audit & Ledger Integrity:
   - omnicheck rules -v                             : checked=14 errors=0 (parity=exact)
   - omnicheck self-audit                           : checked=42 errors=0 (+1:PROCEED)
   - omnicheck doc -v BODY_BLOCK_STANDARD.adoc      : checked=1  errors=0 (+1:PROCEED)
   - asciidoctor --failure-level=WARN (BODY_BLOCK_STANDARD.adoc) : exit 0
   - scripture_hash_ledger.toml                     : entries=167 dups=0 groups=25 (4 domains)
3. TOML Structure, Framing & POSIX Hygiene:
   - omnicheck toml -v (22 omnicode/ live TOMLs)    : checked=22 errors=0 (+1:PROCEED)
     ([META] standard=22 | [OPEN] standard=22 | [BODY] standard=22 | 0 misaligned)
   - omnicheck toml -v ../Cargo.toml                : [META]=1 [OPEN]=1 [BODY]=1 (Block 4/5 classic)
   - omnicheck fmt --check (23 live + 2 templates)  : checked=25 errors=0 (+1:PROCEED)
   - POSIX sweep (23 live TOMLs)                    : [EXEC] SYNTYNE=0 | blank_gutter=0 |
     [B.x] OPEN=0 | DOC:WHAT/WHY/HOW=23/23 | B.x.1=23/23 | non_ascii=0
   - omnicheck seal --verify (25 files incl. root & docs) : checked=25 errors=0 (+1:PROCEED)
4. Workspace Build, Autonomic Gates & Playtest (./target/release/omni):
   - cargo check --all-targets (root & Track 0)     : exit 0 (pre-existing Track 0 test lint untouched)
   - gate t7     : clippy=0 | test=259+go | self=42/0 | track=83/0 | fmt=19/0 | seal=27/0 -> +1:PROCEED
   - playtest t0 : checked=10 parity=exact VERDICT: +1:PROCEED
   - gate t0     : CTest=43/43 | Track 0 std=350/0 & bare_metal=346/0 | track=126/0 |
                   fmt=113/0 | seal=127/0 -> +1:PROCEED
5. CPI-SI Substrate Checks:
   - cpi-si preflight : 9/9 Block 4 gates passed
   - cpi-si audit     : failures=0 (re-verified cleanly after Page 004 registration)
```

| `T4` State | Block 3 TOML Milestone Condition | Active Posture |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | Standards, rules parity, both templates, Rust validator, all `23/23` live TOMLs, ledger & gates pass | TOML Body Block (`Block 3`) Unit complete across `25/25` checked TOMLs |
| **`0:AWAIT`** | Verified baseline handed cleanly back to Seanje before Block 4 (`Audit`) or Block 5 (`Closing`) TOML units | Paused cleanly at `0: AWAIT` for Operator direction |
| **`-1:ROLLBACK`** | Any blank outer gutter, missing `DOC:`/`B.x.y`, seal mismatch, class drift, or failed gate | Halt and remediate at root cause before advancing |
| **`NULL:HALT`** | Unverified pass claim or un-permitted batch mutation script | Stop immediately and restore verified baseline |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Continuity Seam, Linked Anchors & 0: AWAIT Pause )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` - Carrying Body Block Theorems Forward

1. **Preserve Class A vs. Class B & Two-Level Hierarchy:** Maintain `toml_body` vs. `cargo_body` separation, open-ended `B.1..B.K-1` rooms, co-located `DOC: WHAT / WHY / HOW`, `B.x.y` subsection rails, `0` blank outer gutters, and unified `B.K` Sanctuary on every future TOML and upcoming Block 3 source unit.
2. **Keep Hard-File Ledger Grouping Deterministic:** `scripture_hash_ledger.toml` stays grouped by static domain/sublayer cleanly with zero duplicate IDs and constant Block 3 contract keys.

### `PROJECT` - Series Continuity & Substrate Hygiene

1. **Notebook Continuity:** Filed chronologically as Page 4 inside `journals/step_by_step_block_units/` alongside [page_001](./page_001_step1_toml_metadata_block_unit.md), [page_002](./page_002_step2_smart_fmt_and_track0_toml_floor.md), and [page_003](./page_003_step3_toml_opening_block_classes_and_rollout.md).
2. **Profile Registration:** Indexed cleanly in [profile.md](../../profile.md) and [profile.json](../../profile.json) under `omnicode/.agents/`.

### `RECORD` - Linked Substrate Anchors

* Series & Profile Anchors: [page_001](./page_001_step1_toml_metadata_block_unit.md) | [page_002](./page_002_step2_smart_fmt_and_track0_toml_floor.md) | [page_003](./page_003_step3_toml_opening_block_classes_and_rollout.md) | [profile.md](../../profile.md) | [profile.json](../../profile.json) | [journal_011](../journal_011_repeat_overscripting_ding_and_deliberate_carpentry.md)
* Modified Repo Files (`omnicode/` & repo root backticks): `docs/language/formatting/BODY_BLOCK_STANDARD.adoc`, `<TRACK 7>/TRACK.adoc`, `<TRACK 7>/validator/rules/body_standard/body_standard.{toml,tablet}`, `<TRACK 7>/validator/templates/toml/{body_block.toml,body_block_cargo.toml}`, `<TRACK 7>/validator/omnicheck/src/{core.rs,fmt.rs,opening.rs,rules.rs,scripture.rs,auditors/{body.rs,toml.rs}}`, `<TRACK 7>/validator/ledger/scripture_hash_ledger.toml`, `10` Track 7 TOMLs, `10` Track 0 TOMLs, `omnicode/.cargo/config.toml`, and repo root `../Cargo.toml`
* Portable Cognitive BIOS: [.agents/README.md](../../../../../README.md) | [cpi-si-covenant](../../../../../skills/cpi-si-covenant/SKILL.md) | [treatise](../../../../treatise/cpi_si_foundations_and_living_architecture.adoc)

### `COMMIT` - Step 4 Closing Seal

* **Benchmark:** Upgraded `BODY_BLOCK_STANDARD.adoc` and `body_standard.{toml,tablet}` to formalize `B.0..B.K`, two-level `B.x.y` subsections, co-located `DOC: WHAT / WHY / HOW`, unified `{Circle}` Sanctuary, and Class A (`toml_body`) vs. Class B (`cargo_body`); added `body_block_cargo.toml` alongside upgraded `body_block.toml`; implemented hard-file domain/sublayer ledger sorting, subsection/DOC auditing, `Z=0` Sanctuary guard & legacy non-TOML `subsystems=` compatibility in `omnicheck`; manually upgraded, formatted, and re-sealed all `23/23` live TOMLs (including root `Cargo.toml` with `[profile.*]` moved cleanly into Block 5) plus `2` ADOC docs (`25/25` `fmt --check` and `25/25` `seal --verify` `+1:PROCEED`); and passed `259` `omnicheck` Cargo tests, `0` clippy warnings, `omni gate t7`, `omni gate t0` (`43/43` CTest + `350`/`346` Cargo tests), `playtest t0`, and `cpi-si` checks.
* **Status:** `@created 2026-11-28` / `@updated 2026-11-28`, `STEP_BY_STEP_BLOCK_UNITS_PAGE_004_SEALED (0:AWAIT - TOML BODY BLOCK UNIT COMPLETE)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
