# Bench Note: Track 0 Bedrock Modularization Pass (Guidance)

- **Created / Updated:** 2026-11-25 / 2026-11-25
- **Bay:** `active/` (CPI-SI working note -- not permanent docs)
- **Status:** `active_guidance`
- **Disposal:** `safe_to_delete_after_track0_post_clarity_review`
- **Possible Graduation Target:** `identity/profiles/silas_oren/decisions/001_track0_modularization_before_track7/post_clarity_review.md`

## Why a Scratchpad Instead of a Formal Plan (and What It Teaches)
- Formal `.agents/plans/` docs require 1:1 tracking in `plans_registry.json` and full Rev 5 certification -- locking down exact cut-lines *before* opening the live Rust/C code is **premature calcification**.
- Keeping steps here on `active/` leaves room to adjust a split seam if reading `scan.rs` or `reader.h` reveals a sharper boundary mid-cut, then sweep this note clean once proven findings graduate into code + `post_clarity_review.md`.

## House-Up Execution Guidance (`include/registry.toml` Locked)
- [x] **Stage 0 — Frame the House (Zero Code Written):**
  - Created `include/bedrock/scan/` and `include/bedrock/chassis/`
  - Authored `include/registry.toml` building Floor `0` (`prelude.h`) -> Floor `7` (`tablet_reader.h`)
  - Locked empty `.h` files: `bedrock/prelude.h`, `chassis/chassis.h`, `scan/{types,parse,vault}.h`
  - Confirmed `capabilities/capabilities.h` & `landmarks/landmarks.h` stay ABSENT (`__has_include` preserves `0x1F`)
- [ ] **Stage 1 — Foundation (`prelude.h`) & Test Header List Deduplication:**
  - Populate `include/bedrock/prelude.h`; replace 6 duplicated macro preludes in existing `.h` files
  - Consolidate 3x duplicated `EXPECTED_BEDROCK_HEADERS` (`unit/bedrock/mod.rs`, `system/{main,bedrock}.rs`) into `tests/common/mod.rs`
- [ ] **Stage 2 — Silicon Chassis Separation (`bedrock/chassis.{rs,h}`):**
  - Populate `include/bedrock/chassis/chassis.h` + create `bedrock/chassis.rs` (`ChassisProbe`, `probe_chassis`, viewport, SRAM/SIMD/cacheline/slab/stride)
  - Guard once; keep re-exported in `bedrock/lib.rs` & included once in `bedrock.h`
- [ ] **Stage 3 — Split `scan` Into Cohesive Modules (`types`, `parse`, `vault` + Facade):**
  - Populate `scan/{types,parse,vault}.h` + mirror `bedrock/scan/{types,parse,vault}.rs`
  - Convert `include/bedrock/scan.h` & `bedrock/scan/mod.rs` into thin public facades re-exporting all existing APIs
- [ ] **Stage 4 — Unify Dual-Reader Plumbing (`sentinels/reader` & `registers/reader`):**
  - Wire both Rust & C readers onto shared `parse` helpers and shared `TabletVaultCursor` (`omnicode_tablet_cursor_t`)
- [ ] **Stage 5 — Sync `bedrock.h`, `lib.rs`, Tests, `CMakeLists.txt`, `Cargo.toml`, `playtest_abi.rs`, `TRACK.adoc` & Seals:**
  - Upgrade `TRACK.adoc` (`outdated=1 -> 0`) and mint Dual-Witness seals for every new/modified file cleanly
- [ ] **Stage 6 — Verify & Graduate to Post-Clarity:**
  - Run full Track 0 verification matrix (Rust, `bare_metal`, `clippy`, `doc`, `playtest_abi`, GCC & Clang CMake/CTest, `omnicheck track -v`)
  - Populate `decisions/001_track0_modularization_before_track7/post_clarity_review.md`
  - Sweep (`rm`) this active note and cross straight into Track 7 (`55` outdated files + modularization checks)

## Hard Scope Boundary
- Settle existing Track 0 Layer 1 Bedrock + `TRACK.adoc` ONLY. Zero new Layer 2 (`hal/`), Layer 3 (`boot/`), or readers #3/#4 until Track 7's overhaul is done.
