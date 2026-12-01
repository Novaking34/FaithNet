# Teaching Journal Entry 00 — Pre-Eval: CMake 5-Floor Ladder, Executable Triple-Rail T4, `cmake.rs` & 5-Block Standards

- **Created / Updated:** 2026-11-29 / 2026-11-29
- **Bay:** `active/2026-11-29_cmake_t4_ladder_journal/` (Teaching & Engineering Decision Series)
- **Status:** `in_progress` (Pre-Evaluation baseline locked before Stage 1 edits)
- **Disposal:** `retain_as_teaching_series_until_operator_promotes`

---

## 1. Why This Journal Series Exists

We just refactored `<TRACK 0>/CMakeLists.txt` into a shared `omnicode/cmake/` house with 2-class templates (`cmake_orchestrator` vs `cmake_module`) and passed `omnicheck fmt`, `seal --verify`, `43/43` CTest, and `omni gate t7`. Yet stepping back for a **second-eyes review** exposed something crucial:

> **Passing all tests on the first extraction does NOT mean the architecture is right.**

CMake sits directly in the middle between **passive TOML configuration** (`Double Rail: Audit <-> Closing`) and **compiled C/Rust/Go code** (`Triple Rail: Body <-> Audit <-> Closing`). Practicing 4-state (`T4`) decision logic, Floor Ladder discipline, and baton handoffs here — where a full configure/test cycle runs in under half a second — lets us debug the *laws* before writing ABI-level T4 switches in C and Rust.

---

## 2. Pre-Eval Structural Audit (What First-Pass Extraction Missed)

### Finding 1 — Monolith Gravity: Track 0 Leaked Into Shared Floor 0
- `omnicode/cmake/probe_factory.cmake` was labeled workspace Floor 0, yet:
  - Lines `161-220` hardcoded Track 0's private `.S` bedrock assembly probe (`#define OMNI_BEDROCK_NEED_*`, `#include "bedrock/bedrock.h"`, and 20 hardcoded `omni_asm_bedrock_consts[20]` integers).
  - Lines `241-250` defined `omnicode_add_track0_probe` hardcoding `"omnicode_track0_bedrock"`.
- `omnicode/cmake/toolchain.cmake` used Track 0's legacy variable name `OMNI_BEDROCK_STRICT_FLAGS` as the workspace-wide baseline warning flag name (`opening.rs:702` and `body.rs:1252,1660` only recognized `OMNI_BEDROCK_STRICT_FLAGS`).

### Finding 2 — Horizontal Dependencies & Flat 66-Line Duplication
- In `omnicode/cmake/registry.toml`:
  - `probe_factory.cmake` (`rank = 0`) depended on `toolchain.cmake` (`rank = 0`) — an intra-floor sideways dependency.
  - `probe_matrix.cmake` (`rank = 1`) depended on `headers.cmake` (`rank = 1`) — another intra-floor sideways dependency.
- In `omnicode/cmake/track_0/headers.cmake`:
  - Listed the exact same 33 header paths **twice** (66 flat lines, putting `bedrock.h` at `P01` instead of Floor 6) and ran `if(NOT EXISTS ...)` twice (`66` stats for `33` files).
  - Ignored Track 0's existing 7-floor Include House hierarchy (`include/registry.toml`: Floor 0 `foundation` [7], Floor 1 `chassis` [5], Floor 2 `primitives` [12], Floor 3 `abi_tables` [4], Floor 4 `readers` [4], Floor 5 `pass2_reserved` [0 active, MUST BE ABSENT in Pass 1], Floor 6 `orchestrator` [1]).
- In `omnicode/cmake/track_0/probe_matrix.cmake`:
  - Ordered the 7 suites `parity orchestrator prelude chassis sentinels scan trit` instead of bottom-up Include House order (`prelude chassis sentinels scan trit parity orchestrator`).

### Finding 3 — Passive-TOML Thinking Inside Executable CMake (No Live T4 Paths!)
This is the deepest finding of Pre-Eval:
1. **Block 4 (`AUDIT`) was binary (`PASS` vs `FATAL_ERROR`), starving Block 5:**
   - Every check in Block 4 called `message(FATAL_ERROR ...)` immediately. Whenever a fault occurred (`-1:THROW` or `NULL:TRIPWIRE`), execution aborted mid-Audit and Block 5 Closing NEVER ran — violating `CLOSING_BLOCK_STANDARD.adoc` (non-`+1` signals must enter Block 5's airlock for Triple-Rail reverse walk and DAR localization).
   - `A.5` Proof Sheet existed only as `#` comments, not live variables.
   - `probe_factory.cmake` (`A.3.1` `L299-302`) had a tautological assertion: `set(OMNI_FACTORY_EXPECTED_COGS 3)` immediately followed by `if(NOT OMNI_FACTORY_EXPECTED_COGS EQUAL 3)` — literally impossible to fail!
2. **Block 5 (`CLOSING`) hardcoded `+1:PROCEED` and ignored `C.2.1`:**
   - All 5 CMake files and both closing templates hardcoded `set(..._CLOSING_STATE "+1:PROCEED")` and `..._READY TRUE`.
   - With `-DBUILD_TESTING=OFF`, `probe_matrix.cmake` and `CMakeLists.txt` still printed `+1:PROCEED probes=0`, directly lying against their own `C.2.1` rule (`0:AWAIT -> BUILD_TESTING=OFF holds 0 registered probes calmly idle`).
3. **Block 3 (`BODY`) lacked the 3rd T4 Rail:**
   - `omnicode_bind_polyglot_std` (`toolchain.cmake`) and `omnicode_prepare_probe_source` (`probe_factory.cmake`) both ended with catch-all `else()` branches. Passing `"GARBAGE"` as `lang_kind` silently compiled it as C instead of tripping `NULL:TRIPWIRE` (outside domain!).
   - Without Body-level domain guards and 4-state status reporting, Block 4 Section 2 (`Never Fail`) could not run real live adversarial probes against Body helpers, and Block 5 could not perform a real `Closing <-- Audit <-- Body` Triple-Rail reverse walk.
4. **Dropped Batons Across Floors:**
   - `probe_factory.cmake` never verified `OMNI_CMAKE_TOOLCHAIN_READY`.
   - `probe_matrix.cmake` checked `OMNI_TRACK0_HEADERS_READY` / `OMNI_CMAKE_PROBE_FACTORY_READY` *after* running the 43-probe loop.
   - `CMakeLists.txt` `A.3.1` DOC claimed *"checks all 4 module batons"*, yet only checked 2 (`OMNI_CMAKE_TOOLCHAIN_READY`, `OMNI_TRACK0_PROBE_MATRIX_READY`), dropping `PROBE_FACTORY` and `HEADERS` + `33/33` header counts.

### Finding 4 — Missing `omnicheck/src/auditors/cmake.rs` & 5-Block Standard Gaps
- **Validator gap:** `omnicheck/src/auditors/mod.rs` registered 15 format auditors with NO `cmake.rs` (`audit_cmake_content_with_rules` lived inside `metadata.rs:1468`). Track 6 (`Tenebris-and-Lux/tools/src/validator/cmake.rs`) already had parenthesis/command scanners, though its scanner didn't strip inline `#` gutter comments or ignore `"..."` string literals.
- **Standards gap (`docs/language/formatting/*.adoc`):** All 5 standards documented TOML's 2 classes (`toml_*` vs `cargo_*`) and Double-Rail tables, leaving CMake's 2 classes (`cmake_orchestrator` vs `cmake_module`) and executable **Airlock + Triple-Rail T4** pattern undocumented.

---

## 3. Target Flat 5-Floor Ladder (`omnicode/cmake/` Kept Physically Flat)

```text
  Logical Floor 4 (rank=4): <TRACK 0>/CMakeLists.txt     (Class A Orchestrator | deps=[0,1,2,3])
             ^  reduces Floor 0..3 batons + EQUAL 43 + 33/33
  Logical Floor 3 (rank=3): cmake/track_0/probe_matrix.cmake (Track 0 ASM+43 probes | deps=[0,1,2])
             ^  verifies Floor 0/1/2 batons + 7 suite .c files BEFORE loop
  Logical Floor 2 (rank=2): cmake/track_0/headers.cmake      (Include House Floors 0..4+6 & Pass-2 guard | deps=[0])
             ^  verifies Floor 0 baton + 33/33 headers + Pass-2 absence
  Logical Floor 1 (rank=1): cmake/probe_factory.cmake        (Track-agnostic C/CXX/ASM factory | deps=[0])
             ^  verifies Floor 0 baton + real cog count + adversarial stage probe
  Logical Floor 0 (rank=0): cmake/toolchain.cmake            (T4 axioms, t4_reduce, strict flags, binder | deps=[])
```

Physical layout remains **flat** (`cmake/registry.toml`, `cmake/*.cmake`, `cmake/track_0/*.cmake`) while every module enforces `rank(dep) < rank(mod)`, `registry.toml` records `baton_in`/`baton_out`/`exports`, and `auditors/cmake.rs` checks strict monotonic rank + registry-to-disk parity.

---

## 4. Pre-Eval Predictions (To Test Against Reality in Entry 06 Post-Eval)

Before implementing Stages 1-5, here is what I predict practicing executable 4-state decisions in CMake will reveal:
1. **`0:CATCH` Separation:** We will need a clear boundary between *elastic optional degradation* (`sccache`/`mold` absent -> `IDEAL -> MIN` fallback, core stays `+1:CLEAR`) and *unproven premise* (`BUILD_TESTING=OFF` -> `SEC1=0:CATCH` -> Proof Sheet `VALID/UNSOUND` -> Block 5 `0:AWAIT`). Conflating those would lock builds into permanent `0:AWAIT` whenever `sccache` isn't installed.
2. **Airlock Discipline:** Holding errors in `_sec1.._sec4` until Block 5 (`Closing`) will make `A.1` short-circuiting mandatory (otherwise downstream Block 4 sections crash on missing variables before reaching Block 5).
3. **Adversarial Section 2 Payoff:** Adding explicit domain rejection (`NULL:TRIPWIRE` / `-1:THROW`) in Block 3 makes `A.2` *testable* at configure time with real bogus inputs instead of just checking `if(NOT CMAKE_C_COMPILER_ID)`.
4. **Static `omnicheck` Leverage:** `audit.rs` statically counts `add_test` / `omnicode_add_*_probe` lines (so we must NOT invoke `omnicode_add_probe` in `probe_factory.cmake` Block 4 — we probe `omnicode_prepare_probe_source` instead!), and `cmake.rs` can statically catch the "hardcoded `+1:PROCEED` with no branch" anti-pattern across future CMake files.
