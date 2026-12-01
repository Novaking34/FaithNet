# Teaching Journal Entry 02 — Stage 2: Shared Flat Floors 0 & 1 (`toolchain.cmake` & `probe_factory.cmake`)

- **Created / Updated:** 2026-11-29 / 2026-11-29
- **Bay:** `active/2026-11-29_cmake_t4_ladder_journal/` (Teaching & Engineering Decision Series)
- **Status:** `completed` (Option A `143`-col strict `awk` + 7-bit ASCII + `omnicheck fmt --check` clean)
- **Disposal:** `retain_as_teaching_series_until_operator_promotes`

---

## 1. What Changed on Floor 0 (`omnicode/cmake/toolchain.cmake`, `rank = 0`)

- **Ownership Boundary Enforced:** Removed duplicate `include(CTest)` (root `CMakeLists.txt` owns `CTest`), guarded `sccache` launcher assignment and `check_linker_flag(... "-fuse-ld=mold")` on live `ENABLED_LANGUAGES` (`"C"` / `"CXX"`), and promoted `OMNI_BASE_STRICT_FLAGS` as the workspace-neutral strict wall (retaining `OMNI_BEDROCK_STRICT_FLAGS` as a compatibility alias).
- **Authoritative Shared T4 Axioms & Reducer (`B.1.2`):**
  - Exported canonical lattice tokens (`OMNI_T4_CLEAR`, `OMNI_T4_CATCH`, `OMNI_T4_THROW`, `OMNI_T4_TRIPWIRE`, `OMNI_T4_PROCEED`, `OMNI_T4_AWAIT`, `OMNI_T4_ROLLBACK`, `OMNI_T4_HALT`).
  - Implemented `omnicode_t4_reduce(sec1 sec2 sec3 sec4 out_verdict out_validity out_soundness)` on Floor 0 so every upper floor reuses one shared `NULL:TRIPWIRE > -1:THROW > 0:CATCH > +1:CLEAR` lattice reducer instead of copying `if/elseif` blocks across files.
- **3rd Rail in Body (`B.2.1`):** Replaced the silent `else()` catch-all inside `omnicode_bind_polyglot_std(target_name lang_kind std_ver)` with ordered domain guards (`BOGUS_LANG` -> `NULL:TRIPWIRE`, unsupported dialect standard -> `-1:THROW`, missing `TARGET` -> `NULL:TRIPWIRE`).
- **Live Non-Aborting Airlock (`A.1..A.5`) + 4-Way Closing (`C.1.1`):**
  - `A.2` executes 4 real negative configure-time probes (`BOGUS_LANG`, `C/999`, missing target, and `omnicode_t4_reduce("0:CATCH" ...)`), resetting `OMNI_TOOLCHAIN_LAST_T4` cleanly afterward while keeping `OMNI_TOOLCHAIN_BODY_T4` accurate.
  - `O.4`/`A.4` classify absent `sccache`/`mold` strictly as **elastic optional degradation** (`OMNI_TOOLCHAIN_ACCEL_MODE = IDEAL | ELASTIC | MIN`), keeping `+1:PROCEED` available rather than locking local developer builds into permanent `0:AWAIT`.
  - Block 5 routes `+1:PROCEED`, `0:AWAIT`, `-1:ROLLBACK`, `NULL:HALT` live with Triple-Rail DAR reverse walk and `[C.2.1] POS_1`.

---

## 2. What Changed on Floor 1 (`omnicode/cmake/probe_factory.cmake`, `rank = 1`, `deps = [Floor 0]`)

- **Purged Track 0 Gravity from Shared Floor 1:**
  - Stripped the private Track 0 `.S` bedrock payload (`#define OMNI_BEDROCK_NEED_*`, `omni_asm_bedrock_consts[20]`) and `omnicode_add_track0_probe` out of `probe_factory.cmake` (moving them cleanly up to Floor 3 `cmake/track_0/probe_matrix.cmake`).
  - Exported 3 purely track-agnostic cogs: `omnicode_prepare_probe_source` (`B.1.1`), `omnicode_add_probe` (`B.2.1`), and `omnicode_add_asm_probe` (`B.2.2`, propagating `OMNI_TOOLCHAIN_LAST_T4`/`_DAR`).
- **Baton Intake, Zero-Tautology Assertions & `BUILD_TESTING=OFF -> 0:AWAIT`:**
  - `O.4`/`A.1` verify Floor 0's `OMNI_CMAKE_TOOLCHAIN_READY` & `_CLOSING_STATE` baton explicitly.
  - `A.2` tests `omnicode_prepare_probe_source` negatively (`BOGUS_LANG` -> `NULL:TRIPWIRE`, nonexistent path -> `-1:THROW`) **without** calling `omnicode_add_*_probe(` in Block 4 (respecting `audit.rs`'s static CTest counter).
  - `A.3` counts `3/3` factory functions via a real `foreach` loop and rejects any leaked `omnicode_add_track0_probe` symbol in Floor 1 scope (`track0_leak`).
  - `A.4` emits `0:CATCH` when `BUILD_TESTING=OFF` so Block 5 calmly enters `0:AWAIT` (`READY=TRUE`, `generated_probes` idle), making `C.2.1 POS_2` live truth.

---

## 3. Observed Verification (`omnicheck` + `awk`)

- `awk` strict Option A (`length==143`, pillar `||`/`+` at cols `123..124`, active CMake `<= 100` cols) + 7-bit ASCII (`LC_ALL=C grep -n '[^ -~]'`): **0 errors** on both files.
- `omnicheck fmt --check cmake/toolchain.cmake cmake/probe_factory.cmake`: **`checked=2 errors=0 VERDICT: +1:PROCEED`**.
- **Productivity Catch (`omnicheck fmt --write`):** Using `$BIN fmt --write` repaired column padding cleanly across edits, while `awk` caught both an em-dash (`—` -> `--`) and active-code lines exceeding `100` chars before running `omnicheck fmt --check`.

---

## 4. Lesson Verified Ahead of Stage 3

Pre-Eval Prediction #1 held immediately on Floor 0 (`toolchain.cmake` vs `probe_factory.cmake`): separating **elastic host optimization (`sccache`/`mold` optional -> `MIN`, still `+1:PROCEED`)** from **unproven test configuration (`BUILD_TESTING=OFF` -> `0:CATCH -> 0:AWAIT`)** kept both semantics completely orthogonal before touching Track 0.
