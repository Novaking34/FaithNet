# Teaching Journal Entry 04 — Stage 4: Root Orchestrator, `registry.toml`, `.gitignore` Aperture & Semantic Cleanups

- **Created / Updated:** 2026-11-29 / 2026-11-29
- **Bay:** `active/2026-11-29_cmake_t4_ladder_journal/` (Teaching & Engineering Decision Series)
- **Status:** `completed` (6/6 Stage 2-4 files `fmt --check` clean + `git check-ignore` unignored exit 1)
- **Disposal:** `retain_as_teaching_series_until_operator_promotes`

---

## 1. Track 0 Root Orchestrator (`<TRACK 0>/CMakeLists.txt`, Floor 4, `rank = 4`)

- **Clean Single Ownership (`M.6`, `O.1`, `O.3`):** Fixed truncated `M.6` Invariant 2 (`L48`) and dropped the duplicate `set(CMAKE_EXPORT_COMPILE_COMMANDS ON)` owned cleanly by Floor 0 `toolchain.cmake`.
- **Body Ladder & Live 3rd Rail (`B.1..B.2`):** Included Floors `0 -> 1 -> 2` (`toolchain`, `probe_factory`, `track_0/headers`) sequentially and computed `OMNI_TRACK0_BODY_T4` across all 3 lower-floor batons (`+1:CLEAR`, `0:CATCH`, `-1:THROW`).
- **Full 4-Baton Airlock + `EQUAL 43` + `33/33` (`A.1..A.5`):**
  - `A.1` checks `registry.toml` + all 4 module files exist on disk, mounts Floor 3 `track_0/probe_matrix`, and verifies target `omnicode_track0_bedrock`.
  - `A.2` checks both `C` and `CXX` compilers PLUS **all 4 module batons** (`TOOLCHAIN`, `PROBE_FACTORY`, `HEADERS`, `PROBE_MATRIX`) and their closing states (`+1:PROCEED | 0:AWAIT`) — closing the Pre-Eval hole where only 2 of 4 were checked.
  - `A.3` verifies `33/33` public & ASM headers AND `OMNI_TRACK0_PROBE_TOTAL EQUAL 43` (`BUILD_TESTING=ON`).
  - `A.4` propagates `BUILD_TESTING=OFF` / Floor 3 `0:AWAIT` calmly as `0:CATCH -> 0:AWAIT`.
- **4-Way Block 5 Router & Metadata Parity (`C.1.1`, `C.3.1`, `M.9`):** Replaced hardcoded `+1:PROCEED` with a live 4-way router logging `state/gen/cc/probes` (`probes=0` on `0:AWAIT`), synchronized `TRACK_0_CMAKE_ORCHESTRATOR_SEALED`, fixed `[C.2.1] POS_1`, and added missing `no_leak=true` on `M.9 @metadata_contract`.

---

## 2. Registry Topology (`omnicode/cmake/registry.toml`) & `.gitignore` Aperture

- **5 Monotonic Logical Floors Over Flat Disk Layout (`[[floors]]` & `[[modules]]`):**
  - Upgraded `registry.toml` from 3 floors with sideways `0->0` / `1->1` edges to **5 strict monotonic logical floors (`rank = 0..4`)**:
    `0: floor_0_toolchain` -> `1: floor_1_probe_factory` -> `2: floor_2_track0_headers` -> `3: floor_3_track0_probe_matrix` -> `4: floor_4_track0_orchestrator`.
  - Every `[[floors]]` entry now explicitly lists `modules = [...]`, every `[[modules]]` entry publishes `baton_in`, `baton_out`, `exports`, and `t4_rails = 3`, guaranteeing `rank(dep) < rank(mod)` and 1:1 disk coverage for `auditors/cmake.rs::audit_cmake_registry_parity`.
  - Fixed Block 2 `O.4` diagram text, `[B.2.1]` gutter tags (stray `[M.0] ROLE`), and `[M.7]` bridge spacing.
- **Stage 2/3 Semantic Dry-Run Catches Folded In:**
  - `probe_factory.cmake` (`B.3`): updated `strict_link=true` to `delegates_floor0_bind=true` (`OMNI_BEDROCK_STRICT_FLAGS` lives on Floor 0, not Floor 1).
  - `probe_matrix.cmake` (`M.2`, `B.3`): changed invalid `archetype=verification` to `archetype=operational`.
- **`.gitignore` Aperture (Section 3.6):** Added `!/omnicode/cmake/` right alongside `.agents/`, `.cargo/`, `docs/`, Track 0, and Track 7 so workspace CMake modules are tracked explicitly without exposing quarantine tracks.

---

## 3. Observed Stage 4 Verification

- `awk` strict Option A (`length==143` or TOML empty separator lines, pillar `||`/`+` at `123..124`, active `<= 100` cols) + 7-bit ASCII across all 6 files (`cmake/registry.toml`, `cmake/toolchain.cmake`, `cmake/probe_factory.cmake`, `cmake/track_0/headers.cmake`, `cmake/track_0/probe_matrix.cmake`, `<TRACK 0>/CMakeLists.txt`): **0 errors**.
- `omnicheck fmt --check` on all 6 files: **`checked=6 errors=0 VERDICT: +1:PROCEED`**.
- `git check-ignore -v omnicode/cmake/registry.toml omnicode/cmake/toolchain.cmake`: **exited 1 (`GITIGNORE_APERTURE=OK`)**.
