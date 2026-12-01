# Teaching Journal Entry 06 — Stage 6: Post-Eval & Full End-to-End Verification

- **Created / Updated:** 2026-11-29 / 2026-11-29
- **Bay:** `active/2026-11-29_cmake_t4_ladder_journal/` (Teaching & Engineering Decision Series)
- **Status:** `completed` (All 6 stages verified live; uncommitted on disk awaiting operator review)
- **Disposal:** `retain_as_teaching_series_until_operator_promotes`

---

## 1. Pre-Eval Predictions vs. Measured Stage 1–6 Outcomes

Comparing the 4 Pre-Eval hypotheses from `00_pre_eval.md` against live configure/test runs:

| # | Pre-Eval Prediction (`00_pre_eval.md`) | Observed Result | Verdict |
|---|---|---|---|
| 1 | **`0:CATCH` Separation:** Distinguishing elastic host degradation (`sccache`/`mold` absent -> `MIN`, stays `+1:CLEAR`) from unproven premise (`BUILD_TESTING=OFF` -> `0:CATCH -> 0:AWAIT`) prevents locking dev builds into permanent `0:AWAIT`. | Live `-DBUILD_TESTING=OFF` emitted: Floor 0 `+1:PROCEED (ELASTIC:sccache_only)`, Floor 1 `0:AWAIT`, Floor 2 `+1:PROCEED (33/33)`, Floor 3 `0:AWAIT (probes=0)`, Floor 4 `0:AWAIT (probes=0)`, exit `0` in `0.7s`. | **CONFIRMED** |
| 2 | **Airlock Discipline:** Holding `_sec1.._sec4` until Block 5 makes `A.1` short-circuiting of `A.2` mandatory; also reveals stateful interaction in Body/Audit globals. | `if(_sec1 STREQUAL "+1:CLEAR" OR _sec1 STREQUAL "0:CATCH")` kept `A.2` clean; additionally revealed that `A.2` adversarial probes mutate `*_LAST_T4`, requiring immutable `*_BODY_T4` latching + `A.2` cleanup. | **CONFIRMED + REFINED** |
| 3 | **Adversarial `A.2` Payoff:** Replacing silent `else()` fallthroughs in Body (`NULL:TRIPWIRE` / `-1:THROW`) makes live negative probes testable at configure time without polluting CTest. | `toolchain.cmake` (4 probes), `probe_factory.cmake` (2), `headers.cmake` (2 + Pass-2 Floor 5 fence), and `probe_matrix.cmake` (2) all execute real negative domain tests in `0.7s-1.4s`. | **CONFIRMED** |
| 4 | **Static `omnicheck` Leverage:** `cmake.rs` enforces T4 branches & strict `rank(dep) < rank(mod)`, while `audit.rs` constrains Block 4 static CTest counting. | Confirmed across 276/276 Cargo tests (incl. 16 `system_tests`) + uncovered 3 concrete static parser rules documented in Section 2 below. | **CONFIRMED + EXPANDED** |

---

## 2. Four Unpredicted Lessons Surfaced by Live Verification

1. **Blank Lines Break `body_card_spans` (`core.rs:978-1005`):**
   Adding blank separator lines between `[[floors]]` / `[[modules]]` tables inside framed Block 3 (`cmake/registry.toml`) caused `scan_sovereign_card_close` to exit early (`!keeps_span`), misclassifying trailing framed rows as unframed >100-col violations. Packed framed TOML rows must avoid raw empty lines.
2. **Ledger `@group` Permanence Under `ALGO-02 V2` (`cli.rs:2035-2042`):**
   `omnicheck seal --remint` verifies `@group` against `validator/ledger/scripture_hash_ledger.toml`. Re-ranking a module's floor logically updates `@layer`, `@tags`, `@metadata_contract`, `registry.toml`, and `cmake.rs` while keeping `@group` aligned with its minted ledger namespace (`workspace.cmake.floor0_probe_factory`, `track0.cmake.floor1_headers`, `track0.cmake.floor1_probe_matrix`).
3. **Contract Honesty & Taxonomy Enforcement (`body.rs`):**
   `omnicheck track` caught `@body_contract archetype=verification` (outside allowed archetype set -> `operational`), missing `no_leak=true` on Class A `@metadata_contract`, and `strict_link=true` in Floor 1 (`delegates_floor0_bind=true` honestly names Floor 0 delegation).
4. **PATH CLI Shadowing (`omni`):**
   Global `command -v omni` resolves to an unrelated project tool (`Tenebris and Lux`); OmniCode's native binary is `./target/release/omni` inside `omnicode/`.

---

## 3. Complete Observed Stage 6 Verification Ledger

All checks below ran **after all final file edits and seal remints** with **zero skipped or relaxed assertions**:

1. **V2 Seals (`omnicheck seal --remint` & `--verify`):**
   - `checked=12 errors=0 VERDICT: +1:PROCEED` across `Cargo.toml`, `cmake/registry.toml`, `cmake/toolchain.cmake`, `cmake/probe_factory.cmake`, `cmake/track_0/headers.cmake`, `cmake/track_0/probe_matrix.cmake`, `<TRACK 0>/CMakeLists.txt`, and all 5 `docs/language/formatting/*_BLOCK_STANDARD.adoc` specs.
2. **Option A Formatting (`omnicheck fmt --check`):**
   - `checked=15 errors=0 VERDICT: +1:PROCEED` across all 9 CMake templates + all 6 live CMake/registry artifacts (`<= 100` active cols, `143` hull cols, `||`/`+` at col `123`, 7-bit ASCII).
3. **Formatting Standards (`asciidoctor` + `omnicheck doc`):**
   - `asciidoctor --failure-level=WARN -o /dev/null` on all 5 `.adoc` standards: **0 warnings, exit 0**.
   - `omnicheck doc` on all 5 `.adoc` standards: **`checked=5 errors=0 VERDICT: +1:PROCEED`**.
4. **Full Rust `omnicheck` Suite & Lint (`task-7847`):**
   - `cargo test --offline -q --manifest-path "<TRACK 7>.../validator/omnicheck/Cargo.toml"`: **276 passed, 0 failed** (`132` lib + `4 + 4 + 20 + 16 + 16 [system_tests] + 81 + 3` integration/binary suites).
   - `cargo clippy --offline --all-targets -- -D warnings`: **0 warnings/errors (exit 0)**.
   - `cargo build --offline --release --bin omnicheck`: **clean build**.
5. **Live Track 0 CMake Configure, 43/43 Bottom-Up CTest & Track 7 Gate (`task-7856`):**
   - `./target/release/omni gate t0 --reconfigure`:
     - Floors `0..4`: `+1:PROCEED` (`ELASTIC:sccache_only`, `cogs=3/3`, `pub=33/33 asm=33/33 p2_fenced=2`, `probes=43/43`, `state=+1:PROCEED gen=Ninja cc=GNU probes=43`).
     - CTest: **`100% tests passed, 0 tests failed out of 43`** executing in bottom-up Floor order (`prelude -> chassis -> sentinels -> scan -> trit -> parity -> orchestrator`).
     - `OMNI [gate t0] VERDICT: +1:PROCEED`.
   - `cmake -G Ninja -DBUILD_TESTING=OFF -S "target/.aliases/track0" -B /tmp/omni_t0_await_check` (cleaned afterward):
     - **`0:AWAIT`** reported cleanly by Floors 1, 3, and 4 (`probes=0`, exit `0`).
   - `./target/release/omni gate t7`: **`checked=28 errors=0 VERDICT: +1:PROCEED`**, **`OMNI [gate t7] VERDICT: +1:PROCEED`**.
6. **`.gitignore` Aperture & CPI-SI Substrate Audit (`task-7856`):**
   - `git check-ignore -v omnicode/cmake/registry.toml omnicode/cmake/toolchain.cmake`: **exited 1 (unignored cleanly via `!/omnicode/cmake/`)**.
   - `.agents/tools/cpi-si/runners/run.sh audit`: **`CPI_SI_SUBSTRATE_AUDIT_OK: md=105 adoc=2 json=11 skills=9 plans_parity=11 reports_parity=18 failures=0`**.
