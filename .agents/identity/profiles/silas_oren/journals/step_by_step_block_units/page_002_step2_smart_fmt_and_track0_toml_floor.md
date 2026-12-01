<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Step-by-Step Block Units Page 2: Smart fmt, Track 0+7 Capsules & TOML Floor )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/identity/profiles/silas_oren/journals/
  step_by_step_block_units/page_002_step2_smart_fmt_and_track0_toml_floor.md
@id            cog.agent.identity.silas_oren.step_by_step_block_units.page_002
@layer         Portable Agent Substrate - Step-by-Step Series (Page 002)
@archetype     step_by_step_work_journal | block_unit_upgrade_log
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-28
@updated       2026-11-28
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Track 7 (`omnicheck`, `omni`) & Track 0 Silicon Baseline
@role          Record Step 2 Smart fmt Alignment, Track 0 (49-File) + Track 7
               (40-File) Capsule Organization, 20/20 Option 1 TOMLs, V2 Seals,
               and Cross-Repo Doc/Gate Verification
@maturity      Rev 5 Operational Series Page (Step 2 Verified at 0: AWAIT)
@chassis       portable-journal | Grounded workshop record with exact counts
@seams         prev_page: ./page_001_step1_toml_metadata_block_unit.md |
               profile_md: ../../profile.md |
               profile_json: ../../profile.json |
               journal_010:
  ../journal_010_cold_open_pushback_ontology_and_level_1_access.md |
               decision_001:
  ../../decisions/001_track0_modularization_before_track7/decision_record.md |
               treatise:
  ../../../../treatise/cpi_si_foundations_and_living_architecture.adoc
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Pure 7-bit ASCII inside all fenced code blocks.
               3. All relative markdown links stay strictly inside .agents/.
               4. Report only directly observed files, gates, and test results.
================================================================================
-->

# Page 002 — Step 2: Smart `fmt`, Track 0 + Track 7 Capsules & All 20 Live TOMLs (`Option 1`)

> **Entry Context (`2026-11-28`, Coordinate `v0.1.3-dev`, CPI-SI Mode: `step by step`):** Second page of `journals/step_by_step_block_units/`. Before jumping into the C metadata template (`c/metadata_block.h`), Seanje surfaced the hidden Block-by-Block factor — AND made sure we finished Step 2 symmetrically across **both** Track 0 and Track 7 before touching C. Step 2 teaches `omnicheck fmt` Bedrock-vs-Extension awareness, organizes `5` flat Track 0 areas (`49` moved files) and `4` flat Track 7 areas (`40` moved files) into per-unit capsule folders (`89` moved files total, preserving existing test filenames), upgrades all **20/20** live Option A `.toml` files (`10` Track 0 + `10` Track 7) to `Option 1` `+1:STANDARD`, wires `rules.rs`/`lib.rs`/tests/Go/CMake/docs, repairs `25` cross-track AsciiDoc links (`21/21` repo `.adoc` files `errors=0`), and re-mints/syncs V2 seals cleanly in `scripture_hash_ledger.toml`.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Why Finishing Both Track 0 & Track 7 TOML Capsules Precedes Step 3 C )
================================================================================
-->

## Block 2 (Opening): The Hidden Block-by-Block Factor & Why Capsules Unlock Growth

Assuming `validator/templates/c/metadata_block.h` came immediately after `validator/templates/toml/metadata_block.toml` skipped **vertical completion** across the live TOML floor and flat-folder topology:

1. **Prove Option 1 Across Both Live Tracks (20/20 TOMLs):** Step 1 only proved the TOML Block Unit on `validator/templates/toml/`. Track 0 (`10` TOMLs) AND Track 7 (`10` TOMLs: `track.toml`, `validator/omnicheck/Cargo.toml`, `infra/omni/data/presets/presets.toml`, and `7` `validator/rules/*/*.toml`) had to reach `100%` template alignment (`+1:STANDARD`) before locking downstream C/Rust/Go/CMake patterns.
2. **Teach `omnicheck fmt` Bedrock-vs-Extension Vision:** As live TOMLs carried valid domain tags (`[EXT]`) and domain chambers in Blocks 2..5, `fmt.rs` needed explicit separation between **required Bedrock landmarks** (`blocks=5/5`, `chambers=19/19`, `tags=24/24`, `contracts=7/7`, flow arrows, `@metadata_contract`) and **valid domain extensions** (`ext=[tags:+...,chambers:+...]`).
3. **What Per-Unit Folder Capsules (`<stem>/<stem>.*`) Unlock:** Moving from crowded flat listings (`validator/rules/`, `infra/omni/`, `tests/`, `data/abi/`, `data/profiles/`, `bedrock/omni/`) into self-contained capsules (`validator/rules/<stem>/<stem>.{toml,tablet}`, `infra/omni/data/presets/presets.toml`, `tests/unit/auditors/<name>/<name>_unit.rs`, `tests/{functional,integrated,system}/<stem>/<stem>.rs`) gives every rule, preset, auditor suite, and schema its own expansion room: co-located `.toml` + `.tablet` + future `.omni`/`.tape` twins, local fixtures or benchmarks without sibling name collisions, deterministic recursive discovery (`resolve_rule_file()` + `collect_files_by_ext()`), and structural 1:1 symmetry across Track 0 and Track 7.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Smart fmt Architecture, Track 0 Organization, TOML Floor & Catches )
================================================================================
-->

## 1. Phase Execution Across Track 7 & Track 0 (`89` Capsule Moves, `20` Option 1 TOMLs)

```text
[ Phase 1: Smart `omnicheck fmt` ]  (<TRACK 7>/validator/omnicheck/src/fmt.rs)
  |-- Separates fixed Bedrock landmarks from domain [EXT] pieces cleanly
  '-- Reports ext=[tags:+N,chambers:+M] & explicit missing=[...] landmarks

[ Phase 2A: 49-File Track 0 Capsules ]  (<TRACK 0> via git mv)
  |-- data/abi/<stem>/<stem>.{toml,tablet}              (10 files: 5 ABI schemas)
  |-- data/profiles/<stem>/<stem>.{toml,tablet}         ( 4 files: elasticity + host)
  |-- bedrock/omni/<stem>/<stem>.{omni,tape}            ( 6 files: bedrock/scan/reader)
  |-- tests/unit/bedrock/<subsys>/...                   (11 files; *_unit.rs & c_* kept)
  '-- tests/{functional,integrated,system}/bedrock/*.rs (18 files: 6 suites x 3)

[ Phase 2B: 40-File Track 7 Capsules ]  (<TRACK 7> via git mv)
  |-- validator/rules/<stem>/<stem>.{toml,tablet}       (14 files: 7 rule pairs)
  |-- infra/omni/data/presets/presets.toml              ( 1 file : workspace presets)
  |-- validator/omnicheck/tests/unit/auditors/<n>/*_unit.rs (15 files; *_unit.rs kept)
  '-- tests/{functional,integrated,system}/<d>/<d>.rs   (10 files: 4+3+3 test suites)

[ Phase 3 & 4: 20/20 Option 1 TOMLs + Downstream Rust/Go/C/CMake/Docs ]
  |-- 20/20 live Option A TOMLs upgraded (10 T0 + 10 T7: align=100%, geom=100%, struct=100%)
  |-- resolve_rule_file() in rules.rs/lib.rs + Go runner/presets/omni_test + tests wired
  '-- 14 docs/**/*.adoc + TRACK.adoc + document_wireframe.adoc links aligned (21/21 doc=0)

[ Phase 5: ALGO-02 V2 Re-Seal & Ledger Sync ]
  |-- 20 upgraded TOMLs minted fresh OMNI-SEAL-V2:O tokens into headers + ledger
  '-- 44 moved Track 0 + 17 Track 7 (10 TOML re-mints + 7 .tablet path syncs) at 0 missing
```

* **Smart Formatter (`fmt.rs`):** `FmtTemplateProfile` and `TemplateAlignment` track Bedrock landmarks (`M.0`, `M.9`, `METADATA --> OPENING`, `@metadata_contract`, expected chamber/contract counts) distinctly from extension tags (`ext_tags_count`) and extension chambers (`ext_chambers_count`), so all `20` upgraded TOMLs (`10` Track 0 + `10` Track 7) score `posture=OnTemplate align=100% geom=100% struct=100% blocks=5/5 chambers=19/19 tags=24/24 contracts=7/7 missing=[none]`.
* **Capsule Rule Resolution Without Breaking Legacy Callers (`rules.rs`, `track.rs`, `omni`):** `resolve_rule_file()` prefers `<stem>/<stem>.<ext>` capsules and falls back cleanly to legacy flat rule directories; `track.rs` walks `data_dirs` recursively while verifying local `tablet_pair`/`toml_pair` basenames inside each capsule; `runner.go` and `omni_test.go` point cleanly to `infra/omni/data/presets/presets.toml` while recursive `.omni` walkers stay intact.
* **Downstream Mounts Without Renaming Tests:** `tests/functional/main.rs`, `tests/integrated/main.rs`, `tests/system/main.rs`, `tests/unit/auditors/mod.rs`, and `tests/unit/bedrock/mod.rs` mount nested test modules with `#[path = "..."]`, preserving original `*_unit.rs`, `<tier>/*.rs`, and `c_*_test.c` filenames.
* **Pre-Existing Ledger & Cross-Track Link Cleanup:** Syncing `scripture_hash_ledger.toml` cleared both Track 0 (`44` moved paths, `0` missing) and Track 7 (`15` moved paths + `10` re-minted TOMLs, `0` missing `<TRACK 0>`/`<TRACK 7>` paths), while repairing broken `validator/rules/*` links (`10` `docs/` files) plus `25` Track 0 links (`4` `docs/` files) brought all `21/21` repository `.adoc` manuals to `errors=0`.

## 2. Live Catches Resolved During Execution

1. **`@file` Length Budget & Line-2 Option 1 Hull Titles:** Wrapping long Track 0 `@file` paths onto `FILE` / `FILE+` lines kept 143-col geometry exact, while Track 7's longest capsule (`<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/infra/omni/data/presets/presets.toml`, `89` path chars) still fit a single `@file` row (`111 + 23 = 134 <= 143`). Shortening 4 long Block 1 line-2 titles and trimming 1 char in `metadata_standard.toml` M.6 cleared all `fmt` rail collisions to `0`.
2. **Active `100`-Col Code Ceiling Under Longer Relpaths:** Expanding paths pushed `c_dual_reader_parity.c`, `tests/integrated/bedrock/*.rs`, `host_inspiron_16_5640.toml`, and `infra/omni/internal/runner/runner.go` (`filepath.Join(td.AbsPath, "infra", "omni", "data", "presets", "presets.toml")` = `102` cols on one line) over `100` active cols; wrapping arguments across indented lines restored `<= 100`-col active code with zero `Zone3:Refactor` errors.
3. **Preserving `tablet_pair`/`toml_pair` Basenames & Rule Parity Exactness:** `track.rs` verifies local capsule pairing (`tablet_pair = "<stem>.tablet"`, `toml_pair : <stem>.toml`), while `rules.rs` asserts exact equality (`from_toml == from_tablet == builtin-rev5`); upgrading Block 1 of all 7 rule TOMLs (`M.0..M.9`) and updating `.tablet` `@file`/`@updated` while keeping Block 2..5 schema tables verbatim preserved `parity=exact` cleanly.
4. **Build Order & Non-Destructive CLI Re-Minting:** Moving Track 7 rule files meant rebuilding `omnicheck`, `omnitool`, and `omni` immediately after updating `rules.rs`/`lib.rs`/Go code before invoking binaries on moved rules. During V2 re-minting, passing full metadata flags (`--id`, `--file`, `--group`, `--kjv`, `--web`, `--principle`) with `--mint --open` updated all `17` Track 7 ledger entries atomically via `mint_or_update_v2()`.
5. **CMake Alias Source-Dir Mismatch:** Cleaning `target/cmake_track0` before invoking `omni gate t0` keeps direct `cmake -S` runs and alias-based `omni gate t0` builds conflict-free.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Step 2 Verification Commands & Directly Observed Outcomes )
================================================================================
-->

## Block 4 (Audit): Verified Commands & Observed Results (`+1:PROCEED`)

Every check below passed with exit `0` after all code, TOML, `.tablet`, doc, seal, and ledger edits (`CARGO_TARGET_DIR=/home/professorseanex/OmniCode/omnicode/target`, zero `python3`):

```text
1. Ledger & TOML Hygiene (<TRACK 7>/validator/ledger/scripture_hash_ledger.toml):
   - Missing <TRACK 0> / <TRACK 7> disk paths : 0 (Track 0: 44 synced; Track 7: 17 minted/synced)
   - Lines > 100 cols                           : 0
   - omnicheck toml                             : checked=1   errors=0 VERDICT: +1:PROCEED
   - STALE_T7_REFS (excluding ledger)           : 0
2. omnicheck self-audit                         : checked=42  errors=0 VERDICT: +1:PROCEED
3. omnicheck rules -v                           : checked=14  errors=0 VERDICT: +1:PROCEED (parity=exact)
4. 20/20 Live Option A TOMLs & Rule Tablets:
   - omnicheck fmt -v --check (10 T0 + 10 T7)   : checked=20  errors=0 VERDICT: +1:PROCEED
     * All 20/20: posture=OnTemplate align=100% geom=100% struct=100% blocks=5/5 chambers=19/19 tags=24/24 contracts=7/7 missing=[none]
   - omnicheck toml -v   (10 Track 7 TOMLs)     : checked=10  errors=0 VERDICT: +1:PROCEED
   - omnicheck tablet -v ( 7 Track 7 tablets)   : checked=7   errors=0 VERDICT: +1:PROCEED
5. Full-Repo Docs & Seals:
   - omnicheck doc -v (README + T0/T7 TRACK + wireframe + all docs/): checked=21 errors=0 VERDICT: +1:PROCEED
   - asciidoctor --failure-level=WARN (edited + T7 specs)            : exit 0
   - omnicheck seal --verify (31 Track 7 + formatting targets)       : checked=31 errors=0 VERDICT: +1:PROCEED
6. Track 7 Cargo & Go Verification:
   - cargo clippy --all-targets -- -D warnings : 0 warnings/errors
   - cargo test (post-seal): lib=114 | omnicheck=4 | omnitool=4 | functional=20 | integrated=16 | system=16 | unit=80 | doc=3
   - go vet ./... & go test -count=1 -race ./tests/... : ok (1.095s)
7. Autonomic Gates & Live Playtest:
   - omni gate t7     : self-audit=42/0 | track=83/0 | fmt=18/0 | seal=27/0 + Cargo + Go + Clippy -> +1:PROCEED
   - omni gate t0     : CTest 43/43 (100%) + Cargo + Clippy + track=126/0 | fmt=113/0 | seal=127/0 -> +1:PROCEED
   - omni playtest t0 : checked=10 parity=exact VERDICT: +1:PROCEED
```

| `T4` State | Step 2 Condition | Active Posture |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | Smart `fmt`, `89` capsule moves (49 T0 + 40 T7), `20/20` TOMLs, V2 seals & gates pass | Step 2 verified across both Track 7 and Track 0 with zero regressions |
| **`0:AWAIT`** | Step 2 sealed cleanly across T0+T7; awaiting Operator review for `c/metadata_block.h` | Active hold before beginning Step 3 (`C` template & floor) |
| **`-1:ROLLBACK`** | Any stale path, `>100` active col, missing ledger path, or seal/gate drift | Stop and resolve at root cause before advancing |
| **`NULL:HALT`** | Any unverified claim, rule skew, or C/Rust/Go contract regression | Halt progression and restore verified baseline |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Lessons Carried Forward, Linked Anchors & 0: AWAIT Pause )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Step 2 Seal

### `PLAY` — Carrying Step 2 Discipline Into C, Rust, Go & CMake

1. **Complete Both Baseline Tracks Before Advancing Steps:** Finishing Track 7 alongside Track 0 caught real capsule path resolution (`rules.rs`), rule parity constraints, and `25` cross-track AsciiDoc link breakages while we were still inside the TOML Block Unit step.
2. **Preserve `0: AWAIT` Cleanly:** Do not edit `validator/templates/c/metadata_block.h` or other non-TOML templates until Seanje reviews Step 2 and clears Step 3 (`C`).
3. **Preserve Zero-Regression Invariants:** Keep `omni gate t7`, `omni gate t0`, CMake/CTest (`43/43`), `omnicheck self-audit`, `omnicheck doc` (`21/21`), and `100`-col active code caps green at every boundary.

### `PROJECT` — Series Continuity & Substrate Hygiene

1. **Notebook Continuity:** Filed chronologically as Page 2 inside `journals/step_by_step_block_units/` alongside [page_001](./page_001_step1_toml_metadata_block_unit.md).
2. **Canonical `.agents/` Boundary:** Linked into [profile.md](../../profile.md) and [profile.json](../../profile.json) inside `omnicode/.agents/` without running mirror syncs.

### `RECORD` — Linked Substrate Anchors

* Series & Profile Anchors: [page_001](./page_001_step1_toml_metadata_block_unit.md) | [profile.md](../../profile.md) | [profile.json](../../profile.json) | [journal_010](../journal_010_cold_open_pushback_ontology_and_level_1_access.md) | [decision_record.md](../../decisions/001_track0_modularization_before_track7/decision_record.md)
* Modified Track 7, Track 0 & Docs Roots (`omnicode/` backticks): `<TRACK 7>/track.toml`, `<TRACK 7>/TRACK.adoc`, `<TRACK 7>/infra/omni/data/presets/presets.toml`, `<TRACK 7>/infra/omni/**`, `<TRACK 7>/validator/omnicheck/**`, `<TRACK 7>/validator/rules/*/*.{toml,tablet}`, `<TRACK 7>/validator/templates/adoc/document_wireframe.adoc`, `<TRACK 7>/validator/ledger/scripture_hash_ledger.toml`, `<TRACK 0>/track.toml`, `<TRACK 0>/Cargo.toml`, `<TRACK 0>/include/registry.toml`, `<TRACK 0>/data/{abi,profiles}/*/*.{toml,tablet}`, `<TRACK 0>/bedrock/**`, `<TRACK 0>/tests/**`, `<TRACK 0>/CMakeLists.txt`, `<TRACK 0>/cmake.slate`, `<TRACK 0>/TRACK.adoc`, `docs/{language/formatting,architecture,toolchain/development}/*.adoc`
* Portable Cognitive BIOS: [.agents/README.md](../../../../../README.md) | [cpi-si-covenant](../../../../../skills/cpi-si-covenant/SKILL.md) | [treatise](../../../../treatise/cpi_si_foundations_and_living_architecture.adoc)

### Step 2c Addendum — Remaining Live TOMLs (`.cargo/config.toml` & `scripture_hash_ledger.toml`)

* **`.cargo/config.toml` (Metadata Block 1 Option 1 Upgrade + V2 Re-Mint):** Upgraded Block 1 to Option 1 `+1:STANDARD` (`M.0..M.9`, `[X-SPACE] METADATA --> OPENING`, `@file .cargo/config.toml`, `@wx_safe true`, `[EXT]` tags, `@metadata_contract`, `align=100% geom=100% struct=100% blocks=5/5 chambers=19/19 tags=24/24 contracts=7/7`), re-minted `seq=64` (`OMNI-SEAL-V2:O:...`, third key `Genesis 17:15`), and cleared the last `MISSING_IN_LEDGER` relative path drift (`0` missing across all ledger rows from `omnicode/` cwd).
* **`scripture_hash_ledger.toml` Generator & Block-Scoped `fmt.rs` (`scripture.rs` + `fmt.rs`):** Upgraded `ScriptureLedger::to_toml_string()` to emit a full Option A `143`-col Block 1 Vault (`M.0..M.9`, 24 tags + 6 `[EXT]`, `@metadata_contract`) plus classic `<= 100`-col Blocks 2..5 (`Malachi 3:16` KJV + `Job 16:19` WEB -> `Exodus 37:6` third key in Block 5), minted `seq=166` (`OMNI-SEAL-V2:O:...`, `[+1:STANDARD]` Block 1, `crypto=true | ver=V2`), and added `compute_option_a_block_mask` in `fmt.rs` so hybrid block-by-block files report `OnTemplateFragment` (`geom=100% (74/74)`) cleanly without flagging classic Blocks 2..5 as drift.
* **Post-Edit Verification (`+1:PROCEED` across 22/22 Live TOMLs):**
  * `cargo clippy --all-targets -- -D warnings`: `0` warnings/errors; `cargo test`: `258` passed, `0` failed (`lib=115`, `omnicheck=4`, `omnitool=4`, `functional=20`, `integrated=16`, `system=16`, `unit=80`, `doc=3`).
  * `omnicheck self-audit`: `checked=42 errors=0`; `omnicheck rules -v`: `checked=14 errors=0`.
  * `omnicheck fmt -v --check` across all `22` live non-template TOMLs: `checked=22 errors=0 VERDICT: +1:PROCEED`; `MISSING_IN_LEDGER_COUNT=0`.
  * `omni gate t7`: `+1:PROCEED` (`track=83/0 | fmt=19/0 | seal=27/0`); `omni gate t0`: `+1:PROCEED` (`43/43` CTest + `track=126/0 | fmt=113/0 | seal=127/0`); `omni playtest t0`: `checked=10 parity=exact VERDICT: +1:PROCEED`.

### `COMMIT` — Step 2 Closing Seal

* **Benchmark:** Step 2 (with Step 2c completion) landed smart Bedrock-vs-Extension + block-scoped Option A awareness in `omnicheck fmt`, organized `89` flat files (`49` Track 0 + `40` Track 7) into per-unit folder capsules, upgraded all `22/22` live workspace TOMLs (`10` Track 0 + `10` Track 7 + `.cargo/config.toml` + `scripture_hash_ledger.toml` Block 1) to Option 1 Block 1 `+1:STANDARD` with verified V2 seals (`0` missing ledger paths), updated `7/7` Track 7 `.tablet`s, fixed `21/21` repo `.adoc` links (`errors=0`), and passed `omni gate t7`, `omni gate t0` (`43/43` CTest), `omni playtest t0`, and `258` Cargo test checks.
* **Status:** `@created 2026-11-28` / `@updated 2026-11-28`, `STEP_BY_STEP_BLOCK_UNITS_PAGE_002_SEALED (0:AWAIT — TOML BLOCK 1 FLOOR COMPLETE; OPENING BLOCK DIVE NEXT)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
