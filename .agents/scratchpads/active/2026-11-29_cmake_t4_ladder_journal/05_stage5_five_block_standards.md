# Teaching Journal Entry 05 — Stage 5: Updating All Five Block Standards (`docs/language/formatting/*.adoc`)

- **Created / Updated:** 2026-11-29 / 2026-11-29
- **Bay:** `active/2026-11-29_cmake_t4_ladder_journal/` (Teaching & Engineering Decision Series)
- **Status:** `completed` (`asciidoctor --failure-level=WARN` + 7-bit ASCII clean; only expected V2 seal mismatch on `BODY_BLOCK_STANDARD.adoc` pending Stage 6 `--remint`)
- **Disposal:** `retain_as_teaching_series_until_operator_promotes`

---

## 1. Codifying CMake's Middle Rung Across All Five Standards

Executable CMake sits between **passive TOML configuration** (`Double Rail: Audit <-> Closing`) and **compiled C/Rust/Go code** (`Triple Rail: Body <-> Audit <-> Closing`). Updating the five canonical formatting standards (`@updated 2026-11-29`) locks those executable laws directly into OmniCode's language spec:

1. **`METADATA_BLOCK_STANDARD.adoc`**:
   - Added `=== Two CMake Metadata Classes (\`cmake_orchestrator\` vs. \`cmake_module\`) & Floor Rank Pins` documenting Class A (`CMakeLists.txt`, `project()` + `CTest`, top rank, `@metadata_contract ... | no_leak=true`) vs. Class B (`*.cmake`, `include_guard(GLOBAL)`, flat-physical / strict-monotonic-logical `floor:<k> rank:<k>` verified against `omnicode/cmake/registry.toml`).
2. **`OPENING_BLOCK_STANDARD.adoc`**:
   - Added `=== Two CMake Opening Block Host Classes (\`cmake_orchestrator\` vs. \`cmake_module\`) & T4 Axioms` covering Class A `O.1..O.4` (`project()` / single `CTest` / colon-safe `file(REAL_PATH)`) vs. Class B (`include_guard(GLOBAL)`, downward-only `include(...)`, `ENABLED_LANGUAGES`-guarded `sccache`/`mold`), Floor 0 `O.3` canonical `OMNI_T4_*` axioms & `OMNI_BASE_STRICT_FLAGS`, and separating **elastic optional degradation** (`MIN` -> stays `+1:CLEAR`) from **unproven `0:CATCH`** (`BUILD_TESTING=OFF -> 0:AWAIT`).
3. **`BODY_BLOCK_STANDARD.adoc`**:
   - Added `=== Executable CMake Body Block & The 3rd Rail (Domain Guards & Shared Reducer)` banning silent `else()` catch-alls in favor of domain guards returning `NULL:TRIPWIRE` / `-1:THROW` / `+1:CLEAR` + `*_LAST_DAR`, documenting shared Floor 0 `omnicode_t4_reduce()`, and codifying allowed `@body_contract` `archetype` values and capability honesty (`delegates_floor0_bind=true` on Floor 1).
4. **`AUDIT_BLOCK_STANDARD.adoc`**:
   - Added `=== Executable CMake Block 4: The Non-Aborting Airlock Law (\`A.1..A.4 -> A.5\`)` banning premature `FATAL_ERROR` starvation in `A.1..A.4`, requiring `A.1` short-circuiting of `A.2`, live negative Body probing without registering fake CTest targets (`audit.rs` static count discipline), and `omnicode_t4_reduce()` `A.5` synthesis (`BUILD_TESTING=OFF -> 0:CATCH -> 0:AWAIT`).
5. **`CLOSING_BLOCK_STANDARD.adoc`**:
   - Added `=== Executable CMake Block 5: Live 4-Way Router & Triple-Rail Reverse Walk Law` banning hardcoded `+1:PROCEED` (`auditors/cmake.rs::audit_cmake_t4_decisions`), requiring live `if/elseif` routing across `+1:PROCEED`, `0:AWAIT` (`READY=TRUE`), `-1:ROLLBACK`, and `NULL:HALT`, bounded `Closing <-- Audit <-- Body` DAR trace formatting, canonical `[C.2.1] POS_1`, and `C.1.1`/`C.3.1` Proof Card synchronization.

---

## 2. Observed Stage 5 Verification

- 7-bit ASCII check (`LC_ALL=C grep -n '[^ -~]'`) across all 5 `.adoc` files: **0 non-ASCII characters**.
- `asciidoctor --failure-level=WARN -o /dev/null` across all 5 `.adoc` files: **0 warnings, exit 0 on all 5**.
- `omnicheck doc` across all 5 `.adoc` files: **0 structural/width/heading errors** (`BODY_BLOCK_STANDARD.adoc` flagged only `OMNI-SEAL-V2 HMAC-96 failed` prior to Stage 6 `omnicheck seal --remint`).
