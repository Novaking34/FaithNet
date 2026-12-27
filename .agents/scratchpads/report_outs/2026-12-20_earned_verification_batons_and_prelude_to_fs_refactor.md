<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Earned Verification Batons & Track 0 prelude/ -> fs/ Refactor Report Out )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/scratchpads/report_outs/
               2026-12-20_earned_verification_batons_and_prelude_to_fs_refactor.md
@id            cog.agent.scratchpad.report_out.earned_batons_prelude_fs_2026_12_20
@layer         Portable Agent Substrate - Workshop Report Out & Benchmark Card
@archetype     scratchpad_report_out | earned_batons_and_bedrock_refactor
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-12-20
@updated       2026-12-20
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Track 0 (Floors 0..4B) + Track 7 (`omni` Baton Engine)
@role          Record Earned Verification Baton Architecture, Live Cold/Warm/
               Comment-Only Benchmarks & prelude/ -> fs/ Cross-Floor Pass
@maturity      Verified Dual-Track Benchmark & Refactor Pass (v0.1.3-dev)
@chassis       portable-report | Pure 7-bit ASCII | Rev 5 5-Block Protocol
@seams         testing: ../../skills/cpi-si-testing-and-dar/SKILL.md |
               ladder: ../../skills/cpi-si-ladder-and-baton/SKILL.md |
               covenant: ../../skills/cpi-si-covenant/SKILL.md |
               output: ../../skills/cpi-si-output/SKILL.md |
               bios: ../../README.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Zero external dependencies (0-dep Go 1.26.8, 0-dep Rust 2024,
                  freestanding C99..C23 / C++20..C++23 / ASM), zero Python.
               3. Freeze guards verified: bedrock.h untouched (0 diff lines)
                  and all 9 Pass-2 placeholder headers remain 0 bytes.
               4. No git commit or git push executed; host MemAvailable >= 3 GiB.
================================================================================
-->

# Earned Verification Batons & `prelude/ -> fs/` Refactor Report Out

> **Date:** `2026-12-20` | **Coordinate:** `v0.1.3-dev` (`13%` of Cycle 0)
> **Host Headroom:** `MemAvailable = 7,519 MiB / 15,672 MiB` (reserve floor
> `3,072 MiB`).
> **Scope:** Track 7 Earned Verification Baton + Two-Rail Acyclic DAG Trigger
> Engine (`omni`), Track 0 Rust C-Probe Semantic Baton Cache, Root & `omnicode`
> Makefiles (`56` targets), `cpi-si-testing-and-dar` Section 11, and full
> Track 0 `prelude/ -> fs/` cross-floor refactor, tightening & expansion pass.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( ORIENTATION - Why Earned Batons Mirror the Ladder-and-Baton Law )
================================================================================
-->

## Block 2 (Opening): Design Premise

Re-running every analyzer, compiler dialect, and test floor after a localized
edit treats proven work as amnesia. Under the Ladder-and-Baton discipline:

1. **Two-Rail Hashing Prevents Both Blindness and False Churn:**
   * **Raw-Bytes Rail (`RawBytesDigest`):** Exact SHA-256 over full file bytes
     governs Ring 0 structural checks (`omnicheck fmt`, `omnicheck seal`,
     `omnicheck track`). Any single-byte comment or seal drift triggers a live
     re-check of that exact file.
   * **Semantic Active-Code Rail (`SemanticCodeDigest`):** Comment-stripped,
     whitespace-normalized SHA-256 (preserving string/char literals and Rust
     lifetimes) governs compiled tests and static analyzers (`ctest`, `analyze`,
     Cargo tests, C-probes). Doc/seal edits never trigger pointless 3-minute
     analyzer rebuilds.
2. **Acyclic `#include` DAG Pinpoints Only Affected Ladders:**
   * `BuildTrack0DAG` dynamically parses `#include "bedrock/..."` across all
     active Track 0 headers and unit suites with 3-color cycle detection and
     computes transitive closure digests for all 16 CTest floors and 13+15
     static analyzer suites.
3. **Freshness Ceiling & Explicit Cold Override Guard Against Calcification:**
   * Out-of-source receipts live strictly inside `omnicode/target/test_batons/`
     (`ledger.toml` + `c_probes/*.baton`), expire after `DefaultMaxBatonReuses
     = 12` handoffs, and always honor `FORCE=1` / `--force` / `--cold` /
     `OMNI_FORCE=1` / `OMNI_FORCE_PROBES=1`.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( DELIVERABLES - Earned Baton Engine + Track 0 prelude/ -> fs/ Pass )
================================================================================
-->

## Block 3 (Body): What Was Built & Refined

### 1. Earned Verification Baton & DAG Engine (Track 7 + Track 0 + Makefiles)

* **Track 7 Go Baton Engine (`baton.go`, `baton_test.go`):** Zero-dep SHA-256
  two-rail hashing, dynamic Track 0 acyclic `#include` DAG with 3-color cycle
  traps, atomic `ledger.toml` persistence, `omni verify`, `omni baton status`,
  and `omni baton clean`, backed by a 4-section `-race` unit bench (both minted
  5/5 `+1:STANDARD` in ALGO-02 ledger).
* **Track 7 Conductor Wiring (`runner.go`, `concurrency.go`, `commands_ext.go`,
  `concurrency_test.go`):** Integrated per-file raw-rail batons into `fmt` and
  `seal`, per-floor closure batons into `ctest`, per-TU semantic closure batons
  into Stage 1 (`gcc-15 -fanalyzer`, 13 floors) and Stage 2 (`clang-tidy-21`,
  15 suites), and directory-rail batons into `test`/`lint`/`track`.
* **Track 0 Rust C-Probe Cache (`tests/common/mod.rs`):** Zero-heap O(1)-stack
  streaming semantic hasher (`feed_c_semantic_hash`) + `scan_bedrock_includes`
  over `BTreeSet::pop_first` caching compiled C/C++ probe results atomically in
  `omnicode/target/test_batons/c_probes/*.baton`.
* **Makefiles & CPI-SI Skill:** Added `FORCE ?= 0`, `verify`, and
  `baton-status` across root and `omnicode` Makefiles (`56` targets,
  `makefile-audit` 0 errors); documented Section 11 in
  [`cpi-si-testing-and-dar/SKILL.md`](../../skills/cpi-si-testing-and-dar/SKILL.md)
  and synced to `~/.gemini/config/skills/`.

### 2. Track 0 `prelude/ -> fs/` Cross-Floor Refactor, Tightening & Expansion

* **`scan/parse.h`:** Deduplicated `omni_slice_starts_with_slice` onto
  `omni_span_starts_with`; added `omni_slice_ends_with_slice`,
  `OMNI_SLICE_ENDS_WITH_LIT`, and `omni_slice_ends_with`.
* **`vault/tablet_wire.h`:** Added `OMNI_WIRE_MAX_ROOM_DIGITS = 5` and bounded
  both major/minor digit loops in `omni_vault_wire_parse_room` with explicit
  step counters (`maj_dig`, `min_dig`).
* **`fs/types.h`:** Removed duplicate suffix helper in favor of
  `OMNI_SLICE_ENDS_WITH_LIT`; wired `omni_scan_path_classify_uri`
  (`vaultfs://`, `rom://` stripping `OMNI_FS_PERM_WRITE`, rejecting
  `faithnet://` with `0x0384`); replaced copy loops with checked
  `omni_memcpy_bytes`; added inverse `omni_fs_dual_project_to_semantic`.
* **`fs/sector.h`:** Wired `#include "bedrock/chassis/cells.h"`, pinned
  `OMNI_SECTOR_SIZE_BYTES`/`OMNI_CELL_SECTORS_PER_4K`/`OMNI_PAGE_SIZE_BYTES` +
  `OMNI_CHASSIS_CELLS_SEALED` inside existing calipers (`static_asserts=10`);
  added checked `omni_fs_lba_to_bytes_checked` & `omni_fs_bytes_to_sectors_ceil`.
* **`fs/ofd.h`:** Added `OMNI_FS_OFD_SCRIPTURE_TRACK`, wrapped xattr key lookup
  with Spectre-v1 `omni_index_nospec`, pinned `OMNI_VAULT_SCRIPTURE_SEALED`,
  and added `omni_fs_ofd_bind_vx02_capsule`.
* **`fs/zone.h`:** Added `omni_fs_zone_issue_dar_ticket` bridging Floor 4B
  errors through Floor 3B 16B `@-4` syndromes (`omni_isa_syndrome_pack_canonical`)
  into 24B DAR prescription tickets (`omni_isa_dar_prescribe`), honoring the
  3-modification Grace Ceiling (`OMNI_FS_ZONE_GRACE_EXHAUST = 3`).
* **Registry, ABI Twins & Tests:** Synced `include/registry.toml`,
  `data/abi/fs/fs.{toml,tablet}`, `c_scan_test.c`, `c_vault_test.c`,
  `c_fs_test.c`, and `tests/system/bedrock/fs.rs`.

---

<!--
================================================================================
BLOCK 4: AUDIT BLOCK
( VERIFICATION LEDGER & LIVE THREE-PROOF BATON BENCHMARK TABLE )
================================================================================
-->

## Block 4 (Audit): Verification & Live Baton Benchmarks

### Live Wall-Clock Speedup Proofs (`/usr/bin/time -p`)

| Scenario | `make verify` (T0+T7) | `make analyze` (13 GCC + 15 Tidy) | `system_tests fs::` (6 Dialects) | Observed Baton Behavior |
| --- | ---: | ---: | ---: | --- |
| **Cold Mint (`FORCE=1`)** | `480.01s` | `207.11s` | `2.87s` | All suites run live (`live=100%`, `538` receipts + `6` C-probes minted) |
| **Proof A: Zero-Change Repeat** | `9.69s` (**49.5x**) | `0.32s` (**647x**) | `0.28s` (**10.2x**) | `fmt`/`seal`/`ctest` 16/16/`analyze` 13+15/`test`/`lint` all `[BATON +1:PROCEED]` |
| **Proof B: Comment/Seal Touch (`fs/zone.h`)** | `8.72s` (**55.0x**) | `0.26s` (**796x**) | `0.28s` (**10.2x**) | Ring 0 caught 1 raw edit (`fmt live=1/197`, `seal live=1/235`); semantic rail handed off 100% batons |

### Full Gate Matrix

* **Format & ALGO-02 V2 Seals:** `20/20` non-Makefile files `+1:PROCEED` (`0` errors).
* **Track 7 Tooling & Audits:** `make test-t7 FORCE=1` (12/12 Go `-race` + 81 Rust unit + 3 doctests), `make makefile-audit && make makefile-ready` (`56` targets, `0` errors), `make cmake-audit` (`9/9`, `0` errors), `cargo clippy --all-targets -- -D warnings` (`0` warnings).
* **Polyglot ASan+UBSan `-Werror` Matrix:** `20/20` PASS (`c_scan_test`, `c_vault_test`, `c_fs_test`, `c_dual_reader_parity` x `c99`/`c11`/`c23`/`c++20`/`c++23`).
* **CMake Presets, Playtest & Watchman:** `make cmake-clang` (`93/93`, `0.34s`), `make cmake-release` (`93/93`), `make playtest` (`32` twins, `67` hdrs, `435` codes, `10/10` traps), `make watchman-sync && make watchman` (`CLEAR +1:PROCEED`).
* **Freeze Guards & Parity:** `bedrock.h` (`0` diff lines), `9` Pass-2 stubs (`0` B), `bios-sync` (`0` drift), `links-sync && links-check` (`drift=0`).

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Grounded Posture, Connected Anchors & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` -- Carrying Forward

1. Use `make verify` as the fast everyday baton-gated loop (`~9s` warm / `~9s`
   on doc-only touches) and `make verify FORCE=1` for periodic cold proofs or
   pre-milestone locks.
2. Floor 4B (`fs/`) and Floors `0..4B` (`prelude/ -> fs/`) are tightened,
   cross-linked, and verified green ahead of Floor 5 (`landmarks/` / `readers/`
   Pass 2) or a wave git commit whenever the Operator cues it.

### `RECORD` -- Linked Substrate Anchors

* Testing & DAR Skill: [`cpi-si-testing-and-dar`](../../skills/cpi-si-testing-and-dar/SKILL.md)
* Ladder & Baton Skill: [`cpi-si-ladder-and-baton`](../../skills/cpi-si-ladder-and-baton/SKILL.md)
* Covenant & Output Skills: [`cpi-si-covenant`](../../skills/cpi-si-covenant/SKILL.md), [`cpi-si-output`](../../skills/cpi-si-output/SKILL.md)

### `COMMIT` -- Closing Seal

* **Status:** `@created 2026-12-20` | `EARNED_BATONS_AND_PRELUDE_TO_FS_REFACTOR_VERIFIED (+1:PROCEED)`
* **Rail:** `CPI- : -SI (CLEAR:AWAIT)`

<!-- END OF BLOCK 5: CLOSING SEAL -->
