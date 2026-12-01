# Teaching Journal Entry 03 — Stage 3: Track 0 Leaves (`headers.cmake` Floor 2 & `probe_matrix.cmake` Floor 3)

- **Created / Updated:** 2026-11-29 / 2026-11-29
- **Bay:** `active/2026-11-29_cmake_t4_ladder_journal/` (Teaching & Engineering Decision Series)
- **Status:** `completed` (Option A `143`-col strict `awk` + 7-bit ASCII + `omnicheck fmt --check` clean)
- **Disposal:** `retain_as_teaching_series_until_operator_promotes`

---

## 1. Floor 2 Upgrade (`omnicode/cmake/track_0/headers.cmake`, `rank = 2`, `deps = [Floor 0]`)

- **7-Floor Include House Elimination of 66-Line Duplication (`B.1`):**
  - Replaced the flat 66-line duplicate `PUBLIC`/`ASM` header lists with structured `OMNI_T0_HDR_FLOOR0..6` arrays mirroring `<TRACK 0>/include/registry.toml` (`7 + 5 + 12 + 4 + 4 + 1 = 33`), assembling `OMNI_BEDROCK_PUBLIC_HEADERS` cleanly and deriving `OMNI_BEDROCK_ASM_HEADERS` directly from it.
  - Halved disk configure stats (`66 -> 33` `EXISTS` checks inside `A.1`).
- **Pass-2 Reserved Fence + Body Checker (`B.2.2`, `A.2`, `A.3`):**
  - Exposed domain-guarded `omnicode_t0_verify_header_floor(floor_list expected_len out_t4)` returning `NULL:TRIPWIRE` (`expected_len < 1`), `-1:THROW` (count mismatch or missing file), or `+1:CLEAR`.
  - Added live Pass-2 Floor 5 absence guard in `A.2` verifying `bedrock/capabilities/capabilities.h` and `bedrock/landmarks/landmarks.h` remain unmounted in Pass 1 (`pass2_floor5_leak`), plus 2 negative adversarial probes against `omnicode_t0_verify_header_floor`.
  - Checked per-floor quotas (`7, 5, 12, 4, 4, 1`) and `33/33` derived counts in `A.3`, interpolating live `${_t0_pub_cnt}` / `${_t0_asm_cnt}` in Block 5 `C.1.1`.

---

## 2. Floor 3 Upgrade (`omnicode/cmake/track_0/probe_matrix.cmake`, `rank = 3`, `deps = [0, 1, 2]`)

- **Relocated Track 0 Private ASM Probe Out of Shared Floor 1 (`B.2`):**
  - Housed `omnicode_stage_track0_asm_probe` (`B.2.1`, domain-guarded 20-constant `.S` + `_main.c` writer) and `omnicode_add_track0_probe` (`B.2.2`, forwarding ASM to Floor 1 `omnicode_add_asm_probe` and C/CXX to Floor 1 `omnicode_add_probe`) inside Floor 3 where Track 0 owns them.
- **Bottom-Up Suite Registration & Pre-Loop Existence (`B.1`, `A.1`, `A.3`):**
  - Reordered `OMNI_T0_SUITES` bottom-up to match the Include House dependency ladder: `prelude chassis sentinels scan trit parity orchestrator`.
  - Checked Floors `0/1/2` readiness batons AND all 7 unit `.c` files `EXISTS` **before** entering the 43-probe registration loops.
  - Preserved exact literal `foreach(c_std IN ITEMS 99 11 17 23)` / `foreach(cxx_std IN ITEMS 20 23)` / `foreach(suite IN ITEMS prelude chassis sentinels scan trit parity orchestrator)` + `if(NOT OMNI_TRACK0_PROBE_TOTAL EQUAL 43)` structure required by `auditors/audit.rs:1416-1452`.
- **Live `BUILD_TESTING=OFF -> 0:AWAIT` (`A.1`, `A.4`, `A.5`, `C.1.1`):**
  - When `BUILD_TESTING=OFF`, `A.1` records `0:CATCH`, `A.3` skips target creation cleanly (`probes=0`), `A.4` reinforces `0:CATCH`, Floor 0 `omnicode_t4_reduce()` outputs `0:AWAIT`, and Block 5 publishes `OMNI_TRACK0_PROBE_MATRIX_CLOSING_STATE = "0:AWAIT"` with `READY = TRUE`.

---

## 3. Observed Verification (`omnicheck` + `awk`)

- `omnicheck fmt --write` automatically repaired `headers.cmake` and `probe_matrix.cmake` interior framing once Tier 2 `>100` active code and Tier 3 scripture spacing were fixed cleanly.
- `awk` strict Option A (`length==143`, `||`/`+` at `123..124`, active CMake `<= 100` cols) + 7-bit ASCII check: **0 errors**.
- `omnicheck fmt --check cmake/track_0/headers.cmake cmake/track_0/probe_matrix.cmake`: **`checked=2 errors=0 VERDICT: +1:PROCEED`**.

---

## 4. Lesson Verified Ahead of Stage 4

Two things clicked together cleanly in Stage 3:
1. Checking `auditors/audit.rs:1416-1452` before writing `probe_matrix.cmake` prevented accidentally breaking the static CTest loop counter (keeping literal `ITEMS` lists and naming non-CTest loop counters without `n`/`probe`/`test`/`total` inside `EQUAL`).
2. `A.1` pre-loop existence + `A.2` adversarial stager probing gave us Pre-Eval Prediction #3's payoff immediately: Track 0's `.S` generator validates target identifiers (`NULL:TRIPWIRE`) and header paths (`-1:THROW`) at configure time without polluting CTest.
