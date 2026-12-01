# Running Wave Journal: CMake 2-Class Templates, `omnicheck` Modular Support & Shared `omnicode/cmake/` Orchestrator

- **Created / Updated:** 2026-11-29 / 2026-11-29
- **Bay:** `active/` (CPI-SI working journal -- stage-by-stage breathing room per Operator request)
- **Status:** `completed_pending_operator_review`
- **Disposal:** `summarize_into_final_report_then_sweep_or_retain_per_operator`

---

## Stage 0 — Capture Google AI Ultra Leverage Reference & Stage Discipline

- **Goal:** Save actionable Ultra/Colab findings cleanly under `.agents/` (`active/2026-11-29_google_ai_ultra_and_colab_leverage_note.md`) without violating the zero-Python / zero-cloud-dependency charter, and establish this running journal before each execution stage.
- **Note Discovered Before Starting:** Root `/home/professorseanex/OmniCode/.gitignore` contains `/omnicode/*` with explicit whitelist apertures (`!.agents/`, `!.cargo/`, `!docs/`, `!<TRACK 0>`, `!<TRACK 7>`). Creating `omnicode/cmake/` leaves it ignored by git until Seanje approves adding `!/omnicode/cmake/` later; since we are NOT committing yet, keep `.gitignore` untouched and flag this cleanly at closeout.

---

## Pre-Stage 1 Journal — CMake Template Upgrade (Block by Block, 9 Files)

- **Why Pause & Frame First:** Turning `validator/templates/toml/` into a rock-solid 9-file 2-class blueprint (`toml_*` vs `cargo_*`) prevented downstream ambiguity and eliminated blank right gutters (`||                 ||`). Doing the exact same 2-class discipline for CMake gives us:
  - **Shared Block 1:** `metadata_block.cmake` (`M.0..M.9`, `[X-SPACE] METADATA --> OPENING`, `@ontology`, `@wx_safe`, `@format`, `@generator`, `@envelope`, `@tags`, `@metadata_contract`).
  - **Class A (`cmake_orchestrator`, 4 files):** `opening_block.cmake`, `body_block.cmake`, `audit_block.cmake`, `closing_block.cmake` for root `CMakeLists.txt` files (`project()`, `CMAKE_MODULE_PATH`, `include(...)` DAG wiring, aggregate verification, 4x4 + DAR + Proof Sheet, Double-Rail + Proof Card + 4 Witnesses).
  - **Class B (`cmake_module`, 4 files):** `opening_block_module.cmake`, `body_block_module.cmake`, `audit_block_module.cmake`, `closing_block_module.cmake` for reusable `*.cmake` modules (`include_guard(GLOBAL)`, NO `project()`, clean cogs/data rosters, module-local configure audit, parent baton export).
- **Geometric Discipline Checkpoints:**
  - Upgrade **Block 1 -> Block 2 -> Block 3 -> Block 4 -> Block 5** one block at a time.
  - Every line of every `.cmake` template must measure exact **143 columns** (+ 1 LF = 144 B), pure 7-bit ASCII, and **0 blank right gutters**.

---

## Pre-Stage 2 Journal — Updating `omnicheck` for 2-Class Modular CMake

- **Stage 1 Verified Result:** All 9 `.cmake` templates (`metadata_block.cmake`, `*_block.cmake`, `*_block_module.cmake`) pass exact `143`-col width (`pillar=122`), `<=100` active code lane, `0` blank right gutters, and pure 7-bit ASCII.
- **What Changes in Stage 2 (`validator/omnicheck/src/`):**
  1. `fmt.rs` & `cli.rs`: Add `TemplateFamily::CmakeModule` (`CMAKE_MODULE_TEMPLATE_FILES`, `EMBEDDED_CMAKE_MODULE_BLOCKS`), update `for_path` (`*.cmake` -> `CmakeModule`, `CMakeLists.txt`/`cmake.slate` -> `Cmake`), and update `fmt_self_audit()` so `Cmake` + `CmakeModule` expect `7` contract markers + `24` standard tags (mirroring upgraded TOML templates).
  2. `auditors/metadata.rs`: Split `audit_cmake_content_with_rules` using `is_cmake_module_path(path)` (`*.cmake` requires `include_guard(` and forbids `project(`; `CMakeLists.txt` requires `cmake_minimum_required` and `project(`).
  3. `auditors/{opening,body,audit,closing}.rs`: Validate `class=cmake_orchestrator` vs `class=cmake_module` without changing `rules.*_toml_classes` (preserves `.toml == .tablet` `parity=exact`). Upgrade `audit.rs` CMake probe counting to a `Vec<usize>` nested `foreach` product stack, match generic `omnicode_add_*_probe(`, and allow delegated orchestrators (`include(...probe_matrix...)`) under `EQUAL N`.
  4. `scripture.rs`: Widen `inner.starts_with(ckey)` guard to all 5 contract directives (`L1530-1538`), then verify all Track 0/7 seals immediately.
  5. `auditors/track.rs`: Auto-discover and audit `<track_dir>/cmake/*.cmake` and shared `<wsRoot>/cmake/{registry.toml,*.cmake,track_<N>/*.cmake}` when a Track owns `CMakeLists.txt`.
- **Re-Plan Triggers to Watch:** Any unrelated existing V2 seal breaking on `scripture.rs` guard widening, or any `toml == tablet` rule parity drift.

---

## Pre-Stage 3 Journal — Stage 2 Gate Verified & Shared `omnicode/cmake/` Blueprint

- **Stage 2 Verified Result:**
  - Triggered & resolved a critical discovery during Stage 2 verification: widening `scripture.rs:1530` to filter `starts_with` on `@body_contract` (in addition to `@metadata_contract`) altered Block 3 contract token scraping across existing sealed files (`validator/rules/*/*.{toml,tablet}`, `validator/omnicheck/Cargo.toml`) where `[B.0]` prose mentions `@body_contract` alongside `k=v`, breaking V2 HMAC-96 verification (`4` test failures). Kept `if ckey == "@metadata_contract"` verbatim in `scripture.rs:1523-1538`; recorded invariant: never place `=` inside `[B.0]` prose mentioning `@*_contract`.
  - Fixed all 6 banner Line 2 paddings across `body/audit/closing` templates, fixed Block 5 leak / temp cleanup naming in the new unit tests, and verified cleanly:
    - `cargo test --offline` (lib 127 tests + bin + unit_tests + Doc-tests) and `cargo build --release --offline`: exit code `0`, `0` warnings.
    - `./target/release/omni gate t7`: `OMNICHECK [seal] checked=28 errors=0 VERDICT: +1:PROCEED`, `rules/*/*.{toml,tablet}` `parity=exact`, `OMNI [gate t7] VERDICT: +1:PROCEED`.
    - `./target/release/omnicheck fmt --check .../*.cmake`: `checked=9 errors=0 VERDICT: +1:PROCEED`.
- **Stage 3 File Layout (3-Floor Modular House):**
  - `omnicode/cmake/registry.toml` (TOML house registry mapping Floors 0..2, 4 modules, 1 orchestrator)
  - `omnicode/cmake/toolchain.cmake` (Floor 0, Class B `cmake_module`: `CTest`, `CheckLinkerFlag`, `sccache`/`mold`, strict flags, `omnicode_bind_polyglot_std`)
  - `omnicode/cmake/probe_factory.cmake` (Floor 0, Class B `cmake_module`: `omnicode_prepare_probe_source`, `omnicode_add_probe`, `omnicode_add_track0_probe`)
  - `omnicode/cmake/track_0/headers.cmake` (Floor 1, Class B `cmake_module`: 33/33 public + 33/33 ASM headers with `scan/parse.h`, `EXISTS` + `EQUAL 33` checks, `omnicode_track0_bedrock`)
  - `omnicode/cmake/track_0/probe_matrix.cmake` (Floor 1, Class B `cmake_module`: 7 suites, 43 ASM/C/C++ probes under `BUILD_TESTING`, `EQUAL 43` check)
  - `<TRACK 0>/CMakeLists.txt` (Floor 2, Class A `cmake_orchestrator`: colon-safe `file(REAL_PATH ...)` `CMAKE_MODULE_PATH`, delegates `include(...)`, aggregate proofs, `CMake` telemetry)

---

## Stage 3 & Closeout Journal — Modular `omnicode/cmake/` House Sealed & Verified

- **Executed & Verified:**
  - Created shared 3-floor workspace house under `omnicode/cmake/` (`registry.toml`, `toolchain.cmake`, `probe_factory.cmake`, `track_0/headers.cmake` enforcing 33/33 public + 33/33 ASM-safe headers with `scan/parse.h`, and `track_0/probe_matrix.cmake` registering all 43 probes) and refactored `<TRACK 0>/CMakeLists.txt` into a thin Floor 2 `cmake_orchestrator` (`file(REAL_PATH ...)` keeping `target/.aliases/track0` colon-free).
  - Minted 5 unique unclaimed V2 seals (`omnicode.cmake.registry`, `omnicode.cmake.toolchain`, `omnicode.cmake.probe_factory`, `omnicode.cmake.track0.headers`, `omnicode.cmake.track0.probe_matrix`) and reminted `<TRACK 0>/CMakeLists.txt`. Backported `DAR_MAP 1..4` chamber numbering to `audit_block.cmake` & `audit_block_module.cmake` and rebuilt `omnicheck` release binary (`53.55s`, 0 warnings).
  - Full live verification after final edits:
    - `omnicheck fmt --check` (all 9 CMake templates + 6 live CMake/house files): `checked=15 errors=0 VERDICT: +1:PROCEED`.
    - `omnicheck seal --verify` (6 live CMake/house files): `checked=6 errors=0 VERDICT: +1:PROCEED` (`+1:STANDARD` across all 5 blocks).
    - `omni gate t0 --reconfigure` & `ctest --test-dir target/cmake_track0 --output-on-failure`: `33/33` public & `33/33` ASM headers verified (`EXISTS` + `EQUAL 33`), **`43/43` (`100%`) CTest probes passed** (`28` C99..C23 + `1` ASM + `14` C++20/23), `OMNI_HAS_C_LD_MOLD`/`OMNI_HAS_CXX_LD_MOLD` succeeded, Track 0 Rust/doc suites passed, `VERDICT: +1:PROCEED`.
    - `omni gate t7`: `OMNICHECK [seal] checked=28 errors=0 VERDICT: +1:PROCEED`, `OMNI [gate t7] VERDICT: +1:PROCEED`.
    - `cargo test --offline -q` (`validator/omnicheck`): all 8 test suites passed (`127` lib + `4` + `4` + `20` + `16` + `16` + `81` unit_tests + `3` doc-tests = `271/271`, 0 failed).
- **Operator Hold Items (Intentionally Untouched):**
  - No `git commit` or `git push`.
  - Root `.gitignore` (`/omnicode/*`) left untouched; new `omnicode/cmake/` directory is currently ignored by git until Seanje decides whether to add `!/omnicode/cmake/`.
  - `cmake.slate`, `cargo.slate`, `track.frame`, and all `validator/rules/*/*.{toml,tablet}` untouched (`exact` parity preserved).
