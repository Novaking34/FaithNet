# Teaching Journal Entry 01 — Stage 1: Option A CMake Templates & Auditor #16 (`cmake.rs`)

- **Created / Updated:** 2026-11-29 / 2026-11-29
- **Bay:** `active/2026-11-29_cmake_t4_ladder_journal/` (Teaching & Engineering Decision Series)
- **Status:** `completed` (Stage 1 templates + Rust auditor verified; system tests held until Stages 2-4 upgrade live `omnicode/cmake/*`)
- **Disposal:** `retain_as_teaching_series_until_operator_promotes`

---

## 1. What Stage 1 Built

### 1.1 CMake 2-Class Templates (`validator/templates/cmake/`)
Six Class A / Class B templates were upgraded to Option A (`143 + 1 LF = 144 B`) with executable Triple-Rail T4 contracts:
- `opening_block_module.cmake`: `OMNI_T4` axioms (`OMNI_T4_THROW=-1`, `OMNI_T4_AWAIT=0`, `OMNI_T4_CLEAR=1`, `OMNI_T4_TRIPWIRE=NULL`), `OMNI_BASE_STRICT_FLAGS`, and compatibility alias `OMNI_BEDROCK_STRICT_FLAGS`.
- `body_block_module.cmake`: Body-level domain guard helper (`omnicode_template_bind_std`) returning `NULL:TRIPWIRE` / `-1:THROW` / `+1:CLEAR` with DAR attribution rather than silently swallowing invalid inputs in an `else()` catch-all.
- `audit_block.cmake` & `audit_block_module.cmake`: Non-aborting **Airlock (`SEC1..SEC4 -> A.5` Proof Sheet)** pattern holding `0:CATCH -> 0:AWAIT` cleanly without `FATAL_ERROR` starvation.
- `closing_block.cmake` & `closing_block_module.cmake`: 4-way `if/elseif` T4 router (`+1:PROCEED`, `0:AWAIT`, `-1:THROW`, `NULL:TRIPWIRE`), Triple-Rail reverse walk, and `[C.2.1] POS_1` normalization.

### 1.2 Dedicated Auditor #16 (`validator/omnicheck/src/auditors/cmake.rs`)
Promoted CMake auditing out of `metadata.rs` into its own dedicated auditor registered as #16 in `ACTIVE_AUDITORS` (`auditors/mod.rs`), with:
- Quote- and `#`-comment-safe parenthesis balance checker (`audit_cmake_parentheses`).
- Conditional Block 5 T4 router check (`audit_cmake_t4_decisions`) rejecting unbranched `+1:PROCEED` closings when `set(..._CLOSING_STATE ...)` is present.
- Floor-ladder monotonicity (`rank(dep) < rank(consumer)`) and disk-to-registry 1:1 parity (`audit_cmake_registry_parity`) wired via `auditors/track.rs`.
- Multi-name strict warning flag compatibility (`OMNI_BASE_STRICT_FLAGS` alongside `OMNI_BEDROCK_STRICT_FLAGS`) in `opening.rs` and `body.rs`.

---

## 2. Two Concrete Traps Caught in Verification

1. **CMake `IN_LIST` Inline Token Trap (`body_block_module.cmake:17`):**
   - First draft wrote `if(NOT "${std_val}" IN_LIST 99 11 17 23)`.
   - CMake `IN_LIST` takes a *single list variable name*, never inline whitespace-separated literals (which would fail at configure time).
   - Fixed to `if(NOT "${std_val}" MATCHES "^(99|11|17|23)$")` while holding exact `143`-column Option A framing.

2. **Clippy `-D warnings` Hygiene (`auditors/metadata.rs:60`):**
   - Moving `audit_cmake_content_with_rules` into `cmake.rs` left `audit_common_hygiene_with_rules` unused in `metadata.rs`, cleanly caught by `cargo clippy --all-targets -- -D warnings`.

---

## 3. Observed Stage 1 Verification (`task-7551`)

- Strict `awk` width (`143`) & central pillar (`||` / `+` on beams) check across all 9 `validator/templates/cmake/*.cmake` files: **0 errors**.
- `cargo test --offline -q --lib --test functional_tests --test unit_tests --test integrated_tests`:
  - `lib`: **132 passed, 0 failed**
  - `functional_tests`: **20 passed, 0 failed**
  - `unit_tests`: **81 passed, 0 failed**
  - `integrated_tests`: **16 passed, 0 failed**
  - Total: **249 passed, 0 failed**.
- `cargo clippy --offline --all-targets -- -D warnings`: **clean pass (exit 0)**.
- `cargo build --offline --release --bin omnicheck`: **clean release build**.
- `omnicheck fmt --check "<TRACK 7>.../validator/templates/cmake/"*.cmake`: **`checked=9 errors=0 VERDICT: +1:PROCEED`**.
- **Intentional Hold:** `--test system_tests` runs `omnicheck --no-tools track -v <TRACK 0>` against live `omnicode/cmake/*`; deferred until Stages 2-4 upgrade the live CMake house and `registry.toml`.

---

## 4. Lesson Learned Moving Into Stage 2

Even at template level, the **Airlock separation** immediately clarified what belongs in Rust static checks (`cmake.rs`: parenthesizing, T4 branch presence, strict floor rank `<`) vs. what belongs in configure-time CMake (`A.1..A.4 -> A.5 -> Block 5`: live compiler flags, missing baton handoffs, adversarial domain rejection, `BUILD_TESTING=OFF -> 0:AWAIT`). Next up: pouring this exact pattern into shared Flat Floors `0` and `1` (`toolchain.cmake` and `probe_factory.cmake`).
