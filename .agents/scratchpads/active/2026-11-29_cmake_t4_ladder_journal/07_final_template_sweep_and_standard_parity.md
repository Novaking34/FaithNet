# Teaching Journal Entry 07 -- Final Template Sweep, Auditor Hardening & 5/5 Standard Parity

- **Created / Updated:** 2026-11-29 / 2026-11-29
- **Bay:** `active/2026-11-29_cmake_t4_ladder_journal/` (Teaching & Engineering Decision Series)
- **Status:** `completed` (Waves 1-3 verified live; sealed 6/6 x 5/5 `+1:STANDARD` & ready for commit)
- **Disposal:** `retain_as_teaching_series_until_operator_promotes`

---

## 1. Wave 1 -- Nine-Template Sweep (Live Data -> Templates)

All nine files in `<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/validator/templates/cmake/` were updated to eliminate drift surfaced during Stages 1-6:

1. **Trailing Unix LF Invariant:** Fixed missing trailing `\n` (`0x0a`) across templates (`opening_block_module`, `body_block_module`, `audit_block`, `audit_block_module`, `closing_block`, `closing_block_module`) and locked the check in `fmt.rs` via `assert!(blk.ends_with('\n'))` over `EMBEDDED_CMAKE_BLOCKS` and `EMBEDDED_CMAKE_MODULE_BLOCKS`.
2. **`metadata_block.cmake`:** Updated `@metadata_contract` with `archetype=cmake_<orch|mod>`, `floor=<K>`, `rank=<K>`, `seal=V2`, `wx_safe=true`, and `no_leak=true`.
3. **`opening_block.cmake` & `opening_block_module.cmake`:** Removed duplicate `set(CMAKE_EXPORT_COMPILE_COMMANDS ON)` in `O.1`, aligned `O.2` warning wall naming (`OMNI_BASE_STRICT_FLAGS` + `OMNI_BEDROCK_STRICT_FLAGS`), switched `O.3` path containment check to `"${OMNI_ORCH_REAL_DIR}" DIRECTORY` + `list(PREPEND CMAKE_MODULE_PATH "${OMNI_CMAKE_ROOT}")`, and added upstream Floor baton snapshotting (`_mod_upstream_ready` / `_mod_upstream_state`) + elastic `MIN` host-tool note in `O.4`.
4. **`body_block.cmake` & `body_block_module.cmake`:** Upgraded `B.0..B.3` copy to the 5-Floor Ladder naming and added `OMNI_TEMPLATE_BODY_T4` lower-floor readiness verification in `B.2.1`.
5. **`audit_block.cmake` & `audit_block_module.cmake`:** Added `if(NOT _*_dar_sec)` first-fault DAR guards in `A.3`, bounded `if(COMMAND omnicode_t4_reduce) ... else()` fallback synthesis in `A.5`, and clean reset of `OMNI_TEMPLATE_MOD_LAST_T4` / `LAST_DAR` after `A.2` adversarial probes.
6. **`closing_block.cmake` & `closing_block_module.cmake`:** Fixed `C.3.1` Proof Card status (`TEMPLATE_CMAKE_ORCHESTRATOR_SEALED`) and aligned `@closing_contract+` from `double_rail=true` to `triple_rail=true`.

---

## 2. Wave 2 -- Rust Auditor Fixes, Parity Discovery & 6/6 x 5/5 `+1:STANDARD`

1. **`auditors/body.rs` (`org_chart_rooms` Shape Backfill):**
   - When `B.0` opens with a pipeline flow line (`B.0: [B.1] -> [B.2]`) before legend rows (`[Square]` / `<Triangle>` / `{Circle}`), the prior code skipped updating existing `None` entries. Updating it to backfill `None -> Some(shape)` (covered by unit test `test_body_sec2_b0_flow_before_legend_backfills_shapes`) cleared false `body=-1:OUTDATED` (`org-chart-shapes`) findings across live CMake files.
2. **`auditors/closing.rs` (`triple_rail` Contract Enforcement):**
   - Added `has_triple_rail_reverse_walk` detection (`triple_rail`, `triple-rail`, `<--Body`) and consistency checking for `@closing_contract` `triple_rail=true`, verified by `test_closing_sec2_triple_rail_contract_honesty`.
3. **Lesson Caught Live -- `rules.rs` vs. Untouched Disk Rules Parity:**
   - Temporarily adding `"triple_rail"` to `RuleSet::builtin_rev5().closing_contract_keys` in `rules.rs` tripped `rules::tests::test_rules_sec1_always_pass_default_disk_rules_parity` because `validator/rules/*/*.{toml,tablet}` remain untouched on disk during this CMake wave. Reverting that one-line key list change preserved exact `.toml == .tablet == builtin-rev5` parity while `auditors/closing.rs` still validates `triple_rail=true` directly.
4. **Live CMake House Promotion (`6/6` x `5/5` `+1:STANDARD`):**
   - Added `[VERIFY]`, `[VALIDATE]`, `[ASSERT]`, `[EMERGE]`, `[PROOF]`, and `[WHY]` tags to `A.0` across all 6 live files (`cmake/registry.toml`, `cmake/toolchain.cmake`, `cmake/probe_factory.cmake`, `cmake/track_0/headers.cmake`, `cmake/track_0/probe_matrix.cmake`, `<TRACK 0>/CMakeLists.txt`) plus `A.1.1..A.4.1` subsection dividers inside `cmake/registry.toml`.
   - `omnicheck seal --remint` and `--verify` reported `checked=6 errors=0 VERDICT: +1:PROCEED` with `standard=6 minimal=0 outdated=0 misaligned=0` across every block (`META`, `OPEN`, `BODY`, `AUDIT`, `CLOSING`).

---

## 3. Wave 3 -- Observed Verification Results & Tooling Lesson

- **Symlink Cache Hazard (`CARGO_MANIFEST_DIR`):** Running `cargo test` through `target/.aliases/track7/...` bakes the symlink manifest path into compiled `system_tests` binaries (`env!("CARGO_MANIFEST_DIR")`), causing three `.parent()` walks to land on `target/.aliases/<TRACK 0>` instead of `omnicode/<TRACK 0>`. Because `omnicode/.cargo/config.toml` already configures colon-free `target-dir = "target"`, running Cargo from `omnicode/` against the real `<TRACK 7>` manifest path (after `cargo clean -p omnicheck`) resolves both `LD_LIBRARY_PATH` and `<TRACK 0>` cleanly with zero edits to `tests/common/mod.rs`.
- **Verified Gate Counts (Post-Final-Edit):**
  - `omnicheck fmt --check` (9 CMake templates + 6 live CMake House files + 5 TOML templates): `checked=20 errors=0 VERDICT: +1:PROCEED`.
  - `omnicheck seal --verify` (6 live CMake House files): `checked=6 errors=0 VERDICT: +1:PROCEED` (`5/5` blocks `standard=6`).
  - `omnicheck doc` (5 `*_BLOCK_STANDARD.adoc` files): `checked=5 errors=0 VERDICT: +1:PROCEED`.
  - `cargo test --offline` (`omnicheck`): `134 + 4 + 4 + 20 + 16 + 16 + 81 + 3 = 278` passed, `0` failed (+ doctests compiled clean).
  - `cargo clippy --offline --all-targets -- -D warnings`: `0` warnings, exit `0`.
  - `./target/release/omni gate t0 --reconfigure`: `43/43` bottom-up CTest probes passed (`0.19s`), `OMNICHECK [track] checked=131 errors=0`, `OMNICHECK [fmt] checked=113 errors=0`, `OMNICHECK [seal] checked=127 errors=0`, `OMNI [gate t0] VERDICT: +1:PROCEED`.
  - `cmake -G Ninja -DBUILD_TESTING=OFF`: `Track 0 Closing: state=0:AWAIT gen=Ninja cc=GNU probes=0`.
  - `./target/release/omni gate t7`: all `278` Cargo tests passed, `OMNICHECK [self-audit] checked=42 errors=0`, `OMNICHECK [track] checked=84 errors=0`, `OMNICHECK [fmt] checked=19 errors=0`, `OMNICHECK [seal] checked=28 errors=0`, `OMNI [gate t7] VERDICT: +1:PROCEED`.
  - `.agents/tools/cpi-si/runners/run.sh audit`: `CPI_SI_SUBSTRATE_AUDIT_OK: md=105 adoc=2 json=11 skills=9 plans_parity=11 reports_parity=18 failures=0`.
