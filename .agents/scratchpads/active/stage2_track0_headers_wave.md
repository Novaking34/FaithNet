# Stage 2 Working Bench: Track 0 Include House Rev 5 & State-Machine Alignment

- **Coordinate:** `v0.1.3-dev` (`13% of Cycle 0 toward 1.0.0`)
- **Progress Status (`2026-12-11`):** `23/36` active `.h` (`Floor 0` `9/9` `0xFF`, `Floor 1` `5/5`,
  `Floor 2A` `4/4`, `Floor 2B` `5/5` `types/parse/vault/identity/scan.h` complete!) + `4/8` `.c`
  probes sealed at `5/5` `+1:STANDARD` (`align=100%`, `V2-TRIADIC-HMAC96`); `54` error cards
  (`EC_01..EC_54`); `78` config valves + `38` axiom clamps (`10/10` `.toml <-> .tablet` pairs);
  `43/43` CTest green (`ninja: no work to do.` via `.aliases/track0`); `244/244` Cargo tests +
  `track0_playtest` (`23 hdr`, `54 error cards | V2 seal OK`) `+1:PROCEED`; `7/7` Floor 5
  placeholders strictly `0` B.
- **Scope:** Align all `36` active C/C++/ASM headers (`include/bedrock/**/*.h`) and standalone C/C++
  polyglot probes (`tests/unit/bedrock/*/*.c`) block by block (`1 -> 2 -> 3 -> 4 -> 5`) against
  `<TRACK 7>/validator/templates/c/`, grow `include/error_codes.toml`, and upgrade tests into a
  proper quad-state `T4` + Tryte5 (`0xF3..0xFF`) finite state machine.
- **Relocated (`2026-12-10`):** Moved from `<TRACK 0>/include/STAGE2_WAVE_SCRATCH.md` into
  `.agents/scratchpads/active/stage2_track0_headers_wave.md` (disposable working bench).
- **Bedrock Board Staged (`43` total = `36` active Pass-1 + `7` `0`-byte `0:AWAIT`):**
  - Floor 0 `prelude/` loose bolts complete: `prelude/order.h` (`0x10`), `prelude/bits.h` (`0x20`)
  - Floor 5A `capabilities/` (`0x40`): `capabilities/{types,envelope,capabilities}.h` (`0`-byte)
  - Floor 5B `landmarks/` (`0x80`): `landmarks/{addresses,flight_recorder,handoff,landmarks}.h`
    (`0`-byte)
  - `headers.cmake` `[A.2]`, `bedrock.h` (`ON_DISK` vs `AVAIL`), and `omnicheck` `c_src.rs` honor
    `0`-byte `0:AWAIT` placeholders while keeping `36` active Pass-1 headers and `0x3F` locked.
- **Note:** Disposable Stage 2 working sheet in `.agents/scratchpads/active/`. Keep pure 7-bit
  ASCII (`<= 100` cols) and keep Floor 5 headers `0`-byte until Leg 0 Pass 2 opens (`0x3F` mask).

---

## 1. Seven-Wave Bottom-Up Execution Order (Floor `0 -> 6`)

### Wave 2.0 -- Floor 0 Foundation (`floor0_prelude` | `7` headers + `1` C suite)
- [x] `bedrock/prelude/dialect.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`: `align=100%`, `20B` Flight
  Card + `Macro CPI- : Micro -SI` Twin-Rail Sandwich-Effect gate; ready for next leaf `attrs.h`)
- [x] `bedrock/prelude/attrs.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`: `align=100%`, `15` attrs +
  `20B` Flight Card + `0x03` cumulative baton relay; ready for next leaf `triad.h`)
- [x] `bedrock/prelude/triad.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`: `align=100%`, 4-Signal Quad +
  `20B` Flight Card + `0x07` cumulative Floor 0 baton; ready for next leaf `width.h`)
- [x] `bedrock/prelude/width.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,279` lines: `20B` Flight
  Card + scalar `{16,32,64}`b word / `{2,4,8,16}`B ptr rungs + `2:1` `{4,8,16,32,64,128}`-bit
  `<->` `{2,4,8,16,32,64}`-trit lane classifier `omni_width_{is_lane_bits,is_lane_trits,`
  `lane_trits_for_bits,bits_for_lane_trits}` + `0x0F` baton + single-rung corridor fix)
- [x] `bedrock/prelude/bytes.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,274` lines: `20B` Flight
  Card + `0x57` baton + `0x08` scrub lock + `OMNI_BEDROCK_HAS_GEN_CONFIG` parity + promoted 8
  zero-`<string.h>` primitives `copy_span_fixed`, `cstr_len`/`nlen`, `span_find_byte`/`span`,
  `is_ascii_hspace`, `trim_ascii_span`, `zero_bytes`)
- [x] `bedrock/prelude/trit_lift.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`: `align=100%`, `20B`
  Flight Card + `0x2F` bytes-free DAG baton + `0x08` `NULL_TRAP` lock + `EC_19..EC_20` + `0.5`
  B2/B3/B4/B5 look-backs; all `6/6` atomic Floor 0 leaves complete!)
- [x] `bedrock/prelude.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,625` lines: re-entrant
  `0x00..0x3F` split-guard hub, `9/64` coherent diamond DAG, `20B` Hub Flight Card, Sandwich-Effect
  `omni_prelude_execute()`, frontier-tip audit pruning cutting `-O0` per-test time from
  `2.57s-3.61s` to `1.64s-2.02s`, `EC_21..EC_22` in `include/error_codes.toml`)
- [x] `tests/unit/bedrock/prelude/c_prelude_test.c` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `843`
  lines: diamond progression `0x00->0xFF`, `SEALED` `0->1` latch, all `8` leaves + Hub `20B` Flight
  Card canaries, 8 promoted `bytes.h` primitives, `order.h` nospec & `width.h` `4..128b` lanes)
- [x] Gate: `Ring 3 (major)` `omnicheck fmt/c/rust/toml/seal` + `clangd` + `43/43` CTest + Cargo
  `--bins`/`unit`/`functional`/`integrated`/`system` + `verify/tripwires/{playtest_abi,watchman}.rs`
  (`5/5` `+1:STANDARD`: `10` schemas, `7` Floor 0 headers, `22`-card ledger, `7` Floor hubs=Ring 2)

### Wave 2.1 -- Floor 1 Silicon Chassis (`floor1_chassis` | `5` headers + `1` C suite)
- [x] `bedrock/chassis/target.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,351` lines: fixed 32/64b
  ptr + big-endian + ARMv8.2+ AES + `O(1)` packed `OMNI_ISA_CAP_MASK`, `8B`/`20B` Target PODs,
  quad-state `T4` + Twin-Rail `Macro CPI- : Micro -SI` Sandwich-Effect gate, `0x01` baton,
  `EC_23..EC_24` in `include/error_codes.toml`)
- [x] `bedrock/chassis/view.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,367` lines: `8B`/`20B`
  View PODs, `0xFFFF` poison traps preserving `0..65534` clamp compat, `VGA_TEXT >= 80` col guard,
  `omni_view_ideal_rows = 40` across `chassis` & `bedrock_config` twins, quad-state `T4` + Twin-Rail
  Sandwich-Effect gate, `0x02` baton, `EC_25..EC_26`; Stage 3 Rust parity queued for
  `bedrock/chassis/view.rs`)
- [x] `bedrock/chassis/cells.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,427` lines: `8B`/`20B`
  Cells PODs, discrete `{32,64,128}`B CL & `{8,16,32,64}`B SIMD clamps, zero-magic 9-line slab,
  `224`/`256`B RegBank stride & 6T SRAM math, quad-state `T4` + Twin-Rail Sandwich-Effect gate,
  `0x04` baton, `EC_27..EC_28`; Stage 3 Rust parity queued for `bedrock/chassis/cells.rs`)
- [x] `bedrock/chassis/probe.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,281` lines: `12B`
  `ChassisProbe` + `8B`/`20B` Probe PODs, `boot_tier` & `require_64bit` config valves, `0x08`
  baton over `0x07` leaves + `0x3F` prelude, deduplicated `edge_probe` & single-pass `flight_card`,
  `EC_29..EC_30`; Stage 3 Rust parity queued for `bedrock/chassis/probe.rs`)
- [x] `bedrock/chassis/chassis.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,437` lines: re-entrant
  `0x00..0x0F` split-guard hub, `9/16` coherent DAG, `8B`/`20B` Hub PODs, Frontier-Tip Audit
  Pruning at `0x08` tip, Sandwich-Effect `omni_chassis_execute()`, `EC_31..EC_32`)
- [x] `tests/unit/bedrock/chassis/c_chassis_test.c` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `707`
  lines: `6`-stage progression `0x00->0x01->0x05->0x07->0x0F->0x0F`, `SEALED` `0->1` latch, all `4`
  leaves + Hub `20B` Flight Card `+1/0/-1/-2` canary non-mutation, zero `bedrock.h` umbrella)
- [x] Append Floor 1 `MIN/IDEAL/MAX/TIER_NULL (0xFF)` & Hub fault cards (`EC_23..EC_32`, `32` total)
  to `include/error_codes.toml`
- [x] Gate: `Ring 3 (major)` `omnicheck fmt/c/rust/toml/seal` + `43/43` CTest + Cargo 4-tier &
  `verify/tripwires/{playtest_abi,watchman}.rs` (`12` Floor `0+1` C headers, `32`-card ledger)
- [x] Floor `0+1` Soundness Harmonization (`A+B+C+D`): Frontier-tip pruning & `macro_from_ground()`
  across all `7` Floor 0 headers (`O(14^5)` -> `O(6)`), `probe.h` `1x` prelude dedup + `O(1)`
  `sec1`, `12/12` `validate_cfg(NULL)->-1` / `SRC_CONFIG` / `SRC_DATA` / `CPI_TRIP` /
  `OMNI_BEDROCK_HAS_GEN_CONFIG` parity, and `include/registry.toml` `(80/100/121/143)` fix.

### Wave 2.2A -- Floor 2A Tryte5 Sentinels (`floor2_sentinels` | `4` headers + `1` C suite)
- [x] `bedrock/sentinels/codes.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,299` lines: `8B`/`20B`
  Codes PODs, `0x08` `NULL_LOCK` + `escape_policy` + `strict_null_trap` clamps, `13`-slot bijection,
  `O(1)` `sec1_always_pass`, `256`-octet sweep `edge_probe`, `macro_from_ground()`, Sandwich-Effect
  `omni_codes_execute()`, `0x01` baton, `EC_33..EC_34`; 2nd-look opt: `eval_byte_valid_` &
  `triad_gate_core_` cutting 255x validate + 7x->1x `sec2_never_fail`)
- [x] `bedrock/sentinels/dispatch.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,476` lines: `4B`
  `band_spec_t` + `8B`/`20B` Dispatch PODs, `0x08` `NULL_LOCK` + `trap_recovery_policy` +
  `strict_payload_halt` clamps, `13`-row zero-magic ROM LUT, `10` rec / `3` fatal, `ROOM 3.x` +
  token roundtrips, `eval_byte_valid_` + `triad_gate_core_`, Sandwich-Effect `execute`, `0x02`
  baton, `EC_35..EC_36`; dogfoods Floor 0 `omni_fixed_matches_lit` & `omni_trim_ascii_span`)
- [x] `bedrock/sentinels/table.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,548` lines: preserved
  `62B`/`834B` `SentinelSpec`/`SentinelTable` PODs + `8B`/`20B` Table PODs, `0x08` `NULL_LOCK` +
  `strict_seed_parity` + `scrub_on_zero` clamps, Floor 0 `bytes.h` (`omni_zero_bytes`) + Leaf 1
  `band_spec_at`/`seed_at` delegation, `O(1)` `entry_for_byte`, `0xFF` `-2:HALT` vs drift `-1`,
  Frontier-Tip `omni_table_flight_card_resolved_`, `omni_table_execute`, `0x04`/`0x07`, `EC_37..38`)
- [x] Pre-`sentinels.h` Cross-Folder Harmonization, Optimization & Sync:
  - `prelude.h`, `chassis/probe.h`, `chassis/chassis.h`: `triad_gate_core_` (`2x -> 1x` `sec2`)
  - `sentinels/{codes,dispatch,table}.h`: unified `SRC_FALLBACK=0/SRC_CONFIG=1/SRC_DATA=2`,
    `CPI_TRIP/THROW/CATCH/CLEAR`, `resolve_cfg(NULL)->0:AWAIT`, null-sink `-1`/`-2` parity,
    `audit_verdict(cfg)`, `1x` `flight_card_resolved_`, `codes.h` Floor 0 `0x3F` guard, `table.h`
    `0x0D` blank-string guard & `sec1_always_pass(allow_injected_proceed)`, and `c_sentinels_test.c`
  - `cmake/track_0/probe_matrix.cmake` & `cmake.slate`: write-if-changed `.S`/`.c` staging (zero
    re-configure Ninja rebuilds) + `cmake.slate` Rev 5 `100%` 5-Floor CMake House mirror
  - `verify/tripwires/{watchman,playtest_abi}.rs`: `config/` -> `RING_MAJOR` (`3`), `15 hdr`
    (`Floor 0..2A`), `38` error cards (`T0.F2A.{CODES,DISPATCH,TABLE}`)
- [x] `bedrock/sentinels/sentinels.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,461` lines:
  re-entrant `0x00..0x07` split-guard hub, `4/8` linear DAG, single-tip frontier audit pruning at
  `0x04`, `8B`/`20B` Hub PODs, `1x` `triad_gate_core_` & `edge_probe_core_`, Sandwich-Effect
  `omni_sentinels_execute()`, `omni_sentinels_is_ready()`, `SEALED` `0->1` latch, `EC_39..EC_40`)
- [x] `tests/unit/bedrock/sentinels/c_sentinels_test.c` (Sealed `5/5` `+1:STANDARD`, `1,041` lines:
  `6`-pass progression `0x00->0x01->0x03->0x07` + bare/idempotent, `TIP_MASK` `0x00..0x04` &
  `SEALED` `0->1` latch, Leaf `0..2` & Hub `20B` Flight Cards + Floor 0 `omni_cstr_len` dogfooding)
- [x] Append Floor 2A trunk-dispatch & Hub cards (`EC_33..EC_40`, `40` total) to
  `include/error_codes.toml` + `sentinels.tablet` & `bedrock_config.{toml,tablet}` (`65` valves)
- [x] Gate: `Ring 3 (major)` `omnicheck fmt/c/rust/toml/tablet/md/seal` + `43/43` CTest + Cargo
  `bare_metal` / `clippy` / `358/358` tests + `playtest_abi.rs` (`16` Fl `0..2A` hdrs, `40` cards)

### Wave 2.2B -- Floor 2B Scanner & Vault Collider (`floor2_scan` | `5` headers + `1` C suite)
- [x] `bedrock/scan/types.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,491` lines: `8B`/`20B` Leaf 0
  cards, `143/140/100` vault ladder, uniform 4-macro `0x01` baton, `EC_45..EC_46`, `#!` shebang
  pin + `omni_{span,slice}_has_shebang`, `default_cfg`/`fallback_cfg`, `validate_cfg(NULL)->-1`,
  `OMNI_SLICE_LIT` & `omni_slice_sub`)
- [x] `bedrock/scan/parse.h` (Sealed `5/5` `+1:STANDARD`, `1,784` lines: zero raw byte loops in
  `B.1.1`/`copy_slice_fixed` via Floor 0 `bytes.h`, zero-`strlen` `OMNI_SLICE_{EQ,STARTS_WITH,`
  `CONTAINS}_LIT`, `15` ASCII/line/radix/hex/bool/copy decoders, uniform 4-macro `0x02`/`0x03`
  batons, `default_cfg`/`fallback_cfg`, `validate_cfg(NULL)->-1`, `O(1)` `self_audit`, `EC_47..48`)
- [x] `bedrock/scan/vault.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,612` lines: all `14` legacy
  collider/TOML/room/cursor helpers preserved, dogfoods `omni_slice_has_shebang`,
  `eval_vault_cols`, `OMNI_SLICE_{STARTS_WITH,CONTAINS}_LIT` & `omni_zero_bytes`, uniform 4-macro
  `0x04`/`0x07` batons, `validate_cfg(NULL)->-1`, `protocol_status`, `cfg_triad_gate`, `O(1)`
  `self_audit`, `EC_49..EC_50`)
- [x] Pre-`identity.h` Cross-Floor Optimization & Harmonization (`Floor 0 -> Floor 2A -> Floor 2B`):
  Promoted 8 zero-`<string.h>` primitives to `prelude/bytes.h` (with `c_prelude_test.c` witness),
  dogfooded down on `sentinels/{dispatch,table}.h` & `c_sentinels_test.c`, eliminated raw byte loops
  in `scan/parse.h` `B.1.1`/`copy_slice_fixed`, unified `#!` predicates, 4-macro batons & policy
  helpers across `scan/{types,parse,vault}.h`, and locked `21/21` `validate_cfg(NULL) -> -1`.
- [x] `bedrock/scan/identity.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,509` lines: `8B`/`20B`
  Leaf 3 PODs, uniform 4-macro `0x08`/`0x0F` batons, zero raw byte loops via Floor 0 `bytes.h` &
  Floor 2B `types`/`parse`/`vault`, atomic Validate-Before-Write stack staging, `W^X` `#!` priority
  over non-ASCII, strict NUL-cap & quoted TOML guards, `ALLOW_ROOM11` fallback valve,
  `eval_{toml,tablet,pair}`, `validate_cfg(NULL)->-1`, `static_asserts=11`, `EC_51..EC_52`)
- [x] Pre-`scan.h` Cross-Floor Security Hardening, Seam & Clarity Pass (`Floors 0..2B`):
  - `bedrock.h` + `include/registry.toml`: separated `ON_DISK` vs `AVAIL` via `NEED_NONE` probes
    for `0`-byte `0:AWAIT` Pass-2 placeholders (`ACTIVE_MASK=0x3F`); updated
    `tests/system/bedrock/bedrock.rs` `TRACK0_HEADERS` pin `35 -> 36` (`"scan/identity.h"`).
  - `prelude/order.h` (`1,269` lines): added `OMNI_ORDER_BYTE_BITS`, `OMNI_ORDER_HAS_U64_ASM`
    (RV64-aware), `omni_order_launder_size`, full-range `0..SIZE_MAX` `omni_index_mask_nospec` &
    `omni_index_nospec`; `prelude/bytes.h` (`1,322` lines): added TOCTOU `omni_freeze_span_once`
    + `flight_card_resolved_` Null-Sink Dominance & `up_ok` `macro_cpi` clamp; synced
    `prelude.{toml,tablet}` & `c_prelude_test.c` (`811` lines).
  - `chassis/probe.h` (`1,307` lines): clamped `macro_cpi` on `!up_ok` & delegated
    `omni_chassis_execute_probe` straight to `omni_probe_execute`; `sentinels/{dispatch,table}.h`:
    dogfooded `omni_index_nospec` across all `5` static LUT lookups.
  - `scan/{types,parse,vault,identity}.h` + `c_scan_test.c` (`894` lines): `22/22`
    `OMNI_SCAN_VOID_REV32` (`0xFFFFFFFF`) parity, `omni_next_line` `SIZE_MAX` wrap guard,
    TOCTOU-safe `omni_freeze_ascii_slice`, and `omni_identity_abort_staged_` volatile scrub.
  - `13/22` sealed headers across Floors `0..2A` stood as-is ("the best they can be as of now").
- [x] `bedrock/scan/scan.h` (Sealed `5/5` `+1:STANDARD` `B1..B5`, `1,619` lines: re-entrant
  `0x00..0x0F` split-guard hub, `5/16` coherent linear DAG, single-tip `TIP_MASK` `0x00..0x08`
  frontier pruning, `8B`/`20B` Hub PODs, `1x` `triad_gate_core_` & `edge_probe_core_`, Twin-Rail
  Sandwich-Effect `omni_scan_execute()` with Null-Sink Dominance, `omni_scan_is_ready()`,
  `SEALED` `0->1` latch, `EC_53..EC_54`)
- [x] `tests/unit/bedrock/scan/c_scan_test.c` (Lockstep update `5/5` `+1:STANDARD`: `Leaves 0..3` +
  Hub `TIP_MASK` `0x00..0x08` + `11` static pins + `1` tripwire, `0x01->0x03->0x07->0x0F` baton
  ladder, `omni_scan_execute()` `+1/0/-1/-2` & Null-Sink Dominance, `omni_scan_is_ready()`)
- [x] `verify/tripwires/playtest_abi.rs` (Lockstep update `5/5` `+1:STANDARD`:
  `PLAYTEST_FLOOR2B_HEADERS` `types/parse/vault/identity/scan.h`, `23 hdr`, `54` error cards
  `T0.F2B.SCAN` verified)
- [x] Complete Floor 2B `O.x/B.x` cards (`W^X #!`, strict `143`-col, `5`-block cursor, Hub
  `EC_53..EC_54`, `54` total) in `include/error_codes.toml`
- [x] Gate: `Ring 2 (minor)` `ctest -L "floor2_scan|floor4_readers"` (`12/12`) + `Ring 3` matrix
- [x] Post-`scan/` `prelude/ -> scan/` Final Lookback Pass (`23/23` Parity + `0.55s -> 0.28s`
  CTest):
  - `prelude/{dialect,attrs,triad,width,order,bits,bytes,trit_lift}.h`, `prelude.h` +
    `c_prelude_test.c`: `flight_card(&poison, OMNI_NULL) -> -2:HALT` Null-Sink Dominance, live
    upstream/tip `*_is_ready()` in `macro_clarity()`, and `!up_ok` `s1`/`macro_cpi` clamps.
  - `chassis/{target,view,cells,chassis}.h`: removed `2x` `omni_prelude_hub_self_audit()` from
    `sec1_always_pass()` (`O(1)` + fixes `-D` `0:AWAIT` false-HALT) + live `omni_probe_is_ready()`
    in `omni_chassis_macro_clarity()`.
  - `sentinels/{dispatch,table,sentinels}.h` + `scan/{types,scan}.h`: decoupled Micro `s3_gate`
    from `macro_from_ground()`, dogfooded `omni_cstr_len` in `dispatch.h`, fixed `2x -> 1x`
    `sec2_never_fail()` in `scan/types.h:1203` (`23/23` `1x`), ordered `out_card == NULL` before
    sink writes in `sentinels.h`/`scan.h`, synced `chassis.tablet`, `scan.toml`, `error_codes.toml`,
    and `registry.toml`.
  - Stood completely firm (`0` edits): `chassis/probe.h`, `sentinels/codes.h`, `scan/parse.h`,
    `scan/vault.h`, `scan/identity.h`, `c_{chassis,sentinels,scan}_test.c`, `bedrock_config.*`,
    `sentinels.{toml,tablet}`.
  - BIOS Tune-Up: authored `Journal 024`, updated `profile.{md,json}` (`tree_16`) &
    `omnicode-workflows/SKILL.md` (`0`-byte Pass-2 `0:AWAIT` rule + `23/23` lookback laws).

### Wave 2.2C -- Floor 2C Balanced Ternary Trit (`floor2_trit` | `4` headers + `1` C suite)
- [ ] `bedrock/trit/types.h`
- [ ] `bedrock/trit/codec.h`
- [ ] `bedrock/trit/arith.h`
- [ ] `bedrock/trit/trit.h` (`0x00..0x07` hub)
- [ ] `tests/unit/bedrock/trit/c_trit_test.c`
- [ ] Append Floor 2C `243`-payload vs `13`-sentinel isolation cards to `include/error_codes.toml`
- [ ] Gate: `Ring 2 (minor)` `ctest -L floor2_trit`

### Wave 2.3 -- Floor 3 Pronoun Register Bank ABI (`floor3_registers` | `4` headers + new C suite)
- [ ] `bedrock/registers/types.h`
- [ ] `bedrock/registers/bank.h`
- [ ] `bedrock/registers/table.h`
- [ ] `bedrock/registers/registers.h` (`0x00..0x07` hub -> `208B` `27`-slot `@[-13..0..+13]`)
- [ ] Add standalone `tests/unit/bedrock/registers/c_registers_test.c` (`floor3_registers`)
- [ ] Update `cmake/track_0/probe_matrix.cmake`, `CMakeLists.txt`, `cmake.slate` (`43 -> 49`)
- [ ] Append Floor 3 `z0=0` discard sink & CSR latch cards to `include/error_codes.toml`
- [ ] Gate: `Ring 2 (minor)` `ctest -L "floor3_registers|floor4_readers"`

### Wave 2.4 -- Floor 4 Readers -> Floor 6 Orchestrator & Stage 2 Exit (`5` hdrs + `2` C)
- [ ] `bedrock/readers/sentinels.h`
- [ ] `bedrock/readers/registers.h`
- [ ] `bedrock/readers/tablet.h`
- [ ] `bedrock/readers/readers.h` (`0x00..0x07` doorway)
- [ ] `tests/unit/bedrock/readers/c_dual_reader_parity.c`
- [ ] Confirm Floor 5 Pass-2 (`capabilities.h`, `landmarks.h`) stays ABSENT (`0x3F`)
- [ ] `bedrock/bedrock.h` (`0x00..0x3F` re-entrant router across `48/256` coherent states)
- [ ] `tests/unit/bedrock/orchestrator/c_bedrock_orchestrator_test.c`
- [ ] Final `Ring 3: major` Stage 2 Exit Gate:
  - `34/34` `.h` + `8/8` `.c` at `+1:STANDARD` across Blocks `1..5` (`0` `omnicheck` warnings)
  - `49/49` CMake/CTest polyglot matrix (`ASM`, `C99/11/17/23`, `C++20/23`, `-Werror`) `100%` green
  - `include/error_codes.toml` complete for Floors `0..4+6` and V2-sealed for Stage 3 Rust wiring

---

## 2. Block-by-Block Rev 5 Template Checklist (`<TRACK 7>/validator/templates/c/`)

- **Pre-Code & Authoring Rhythm (`Floors 0..2A` Proven Loop):**
  - Sync `data/abi/<floor>/*.{toml,tablet}`, `config/bedrock_config/bedrock_config.{toml,tablet}`,
    and `include/error_codes.toml` **first**, sealing and verifying them before touching `.h` code.
  - Keep active code and comments `<= 98` cols (`<= 100` before `// | ||`) so `Zone3:Refactor`
    (`F:0 C:0 O:0`) stays zero on the first pass; never use `\` continuations in `.h` headers.
  - For legacy `-1:OUTDATED` Stage-1 headers with 117-space blank gutters that fight exact-match
    edits, harvest `@scripture_kjv`, `@scripture_web`, `@principle`, `@scripture_third_key`, and
    public ABI symbols first, then lay `Block 1` (`Overwrite`) and `Blocks 2..5` (`Append`) block by
    block with a `0.5`-beat read-back after each block.
  - After Block 5: run `omnicheck fmt --write` -> `seal --remint` -> `fmt -v --check` -> `c -v` ->
    `seal --verify`, then perform a calm second-look refactor/dedup check before moving up a leaf.
- **Block 1 (`Metadata Vault`):**
  - `[X-SPACE] METADATA --> OPENING` banner; `[M.0]` Index; `[M.9]` `@metadata_contract`.
  - `@ontology` and `@wx_safe` present; **zero** blank `||                 ||` right gutters.
  - **Never** manually edit `@scripture_kjv`, `@scripture_web`, `@principle`, or
    `@scripture_third_key`; always update `@scripture_seal` solely via `omnicheck seal --remint`.
- **Block 2 (`Opening Block`):**
  - `[V-SPACE] 0 SHALEM | OPENING --> BODY`; `[O.0]` Index declaring `- [class] c_header` (or
    `c_sub_orchestrator` / `c_probe`); canonical `O.1..O.6` chambers.
  - Co-located `DOC: WHAT / WHY / HOW` welded inside every `Z=0` chamber (`O.1..O.4`).
  - `/** @file @brief ... */` in `O.1`; closed `/** ... */` placed **inside** `#ifndef` directly
    above `#define` (never `///` or `//!`, never detached above `#ifndef`).
  - `O.3.1` unoverrideable physical/ABI axioms + `O.3.2` hoverable enum mirrors; `O.4.1`
    `__has_include` / `-D` config provenance + `O.4.2` quarantined fallbacks & `#error` corridor
    clamps + `O.4.3` provenance & `T4` ontology; `O.5` Dual Model; `O.6` `@intake_posture`.
- **Block 3 (`Body Block`):**
  - `[B.0]` Org Map (`[Square]` / `<Triangle>` / `{Circle}`); `DOC: WHAT/WHY/HOW` + `B.x.y` rooms.
  - Zero bare magic numeric literals in Body (all hoisted to Block 2 `O.3`/`O.4`).
  - `ALLOC_ZERO_HEAP`, `OMNI_NULL`, caller-owned `OMNI_RESTRICT` sinks; `[B.4]` `@body_contract`.
- **Block 4 (`Audit Procedures Block`):**
  - `[A.0]` Index -> `[A.1 VERIFY]` `OMNI_STATIC_ASSERT` pins -> `[A.2 VALIDATE]` non-destructive
    `self_audit` fault inversion -> `[A.3 TRIAD]` `OMNI_TRIPWIRE` + `triad_gate` (`TRIPWIRE_GATE`
    -> `THROW_IF` -> `CATCH_OR`) -> `[A.4 EMERGE]` `edge_probe` + `DAR_MAP` repair pointers ->
    `[A.5 PROOF]` `PROOF_SHEET` (`VALIDITY` vs `SOUNDNESS`) -> `[A.6 WHY]` `@audit_contract`.
- **Block 5 (`Closing Block`):**
  - `[C.0]` Index -> `[C.1 PLAY]` Sandwich-Effect `is_ready`/`execute` gated through Block 4 ->
    `[C.2 PROJECT]` Safe-Stop `4` `T4` exits + Triple-Rail reverse walk (`Closing <-- Audit <--
    Body`) -> `[C.3 RECORD]` `PROOF_CARD` + seal macros + `extern "C"` / `!__ASSEMBLER__` closure
    -> `[C.4 COMMIT]` Commit Law (`pass_on | rest`) + `@closing_contract` -> `[C.5 WITNESS]` `4`
    witness statements + `@scripture_third_key` + EOF `#endif`.

---

## 3. Things to Look For: Proper State-Machine Invariants & Concrete Pitfalls

### Five Proper State-Machine Properties
1. **Total 4-State + Provenance Coverage (Zero Binary Collapse):** Explicitly drive and verify all
   four `T4` states (`+1:PROCEED` `0xF6`, `0:AWAIT` `0xF5`/`0xFA`/`0xFD`, `-1:ROLLBACK`
   `0xF4`/`0xF8`/`0xF9`/`0xFB`, `NULL:HALT` `0xF3`/`0xFC`/`0xFF`/`-2`) alongside provenance
   (`SRC_FALLBACK = 0`, `SRC_CONFIG = 1`, `SRC_DATA = 2`).
2. **Atomic Non-Mutation on Fault Transitions:** Pre-seed `OMNI_RESTRICT` output sinks with canary
   values and prove `-1:ROLLBACK` and `NULL:HALT` never half-mutate caller memory.
3. **Monotonic, Idempotent & Upward-Closed DAG/Cursor Transitions:** Verify `0x00 -> MASK_ALL`
   monotonic mask growth, idempotent re-includes (`S -> S`), automatic prerequisite closure,
   `SEALED` latching, and strict monotonic `BLOCK 1..5` cursor transitions.
4. **Release-Safe Sandwich Gate (`NDEBUG`-Immune):** Keep Signal Triad checks active in both Debug
   and `-O3` Release across `C99..C23`, `C++20..C++23`, and `.S` ASM.
5. **Bidirectional `(O.x, B.x)` Traceability + Proportional Immunity:** Link every fault card in
   `include/error_codes.toml` and check each edit against `track0_watchman` (`Ring 1` -> `Ring 2`
   -> `Ring 3`) to avoid both under-testing and autoimmune test storms.

### Concrete Pitfalls Caught During Inspection
- **`prelude.h` Pre-Definition Trap:** `c_prelude_test.c` mounts `OMNI_PRELUDE_NEED_NONE`
  (`prelude.h`) *before* `dialect.h`, pre-defining `OMNI_U_CONST` and `OMNI_PRELUDE_INTERFACE_REV`.
  Give each leaf its own unoverrideable `OMNI_<LEAF>_INTERFACE_REV`, guard shared macros with
  `#ifndef` + `#if !=` `#error`, and put `/** ... */` strictly *inside* each `#ifndef` / `#ifdef`.
- **No `///` or `//!` in Option A Framed C/C++:** Single-line Doxygen comments ingest the trailing
  `// | ||` column rail into `clangd` hover; always close `/** ... */` before `// | ||`.
- **Balanced Preprocessor Guards During Block-by-Block Edits:** In `dialect.h`, `O.2` opens
  `extern "C" {` under `!__ASSEMBLER__ && __cplusplus` and closes `O.2`'s `#ifndef __ASSEMBLER__`
  before Block 3 re-opens `#ifndef __ASSEMBLER__` (closed in Block 5 `C.2`). Verify brace/guard
  balance after every partial-block wave!
- **Chained Turn (`0.5 Speed` Pipelining):** Each wave looks back `0.5` beat on the block just laid
  to catch real refactors/upgrades (never busywork) before carrying the same lens into the next
  block (`[B2_review + B3_build] -> [B3_review + B4_build]`).
- **Validate-Before-Write Sink Law:** Always validate normalized POD descriptors *before* writing
  caller output sinks (`*out_cfg`, `*out_src`) so `-1:ROLLBACK` stays 100% atomic and non-mutating.
- **Leaf 0 Boundary (`Gall's Law`):** `dialect.h` sits beneath `attrs.h` -- never use
  `OMNI_NODISCARD` or `OMNI_RESTRICT` inside `dialect.h`.
- **Track 7 Audit Tagging (`24` Keys + `19` Domains):** Extended `audit_standard.{toml,tablet}`,
  `rules.rs`, and `audit.rs` with opt-in `domain`, `subsystems`, and `t4_conditions` honesty gates
  enforcing per-room `T4_COND` (`+1/0/-1/NULL`) discernment across `A.1..A.4`.
- **T4 Discernment Meet-Lattice (`-2 < -1 < 0 < +1`):** `HALT (-2)` dominates ontological void,
  split-brain (`C+C++`), and `0xFFFF` poison; `ROLLBACK (-1)` stops on rev skew, non-ISO rungs,
  cross-family, or upward over-tier; `AWAIT (0)` holds fallback or valid downward elasticity
  step-downs; `PROCEED (+1)` requires all 4 proof rooms clean.
- **Flight Card + Twin-Rail (`Macro CPI- : Micro -SI`) Closing Gate:** Never treat Block 5 as a
  passive ID decoration. Pair a stack-only POD Flight Card in `O.4.3` with `C.1 [PLAY] [EXEC]`
  (`flight_card` -> `execute` -> `is_ready`) so Block 5 acts out the Sandwich Effect (`Closing ->
  Audit -> Body`), keeps Macro `CPI-` ground clarity (`CLEAR/CATCH/THROW/TRIP`) distinct from Micro
  `-SI` request control (`PROCEED/AWAIT/ROLLBACK/HALT`), and gates baton handoff on `>= 0:AWAIT`.
- **Leaf 1 Compiler Feature Probes (`attrs.h` `O.4.3`):** Gate `[[nodiscard]]` on
  `OMNI_ATTRS_HAS_STD_ATTR17` (`CXX >= 17 || C23`, fixing C++11/14 pedantic break) and always nest
  `#ifdef __has_builtin` / `#ifdef __has_attribute` on separate lines for strict C99/MSVC safety.
- **Scoped IDE Routing (`omnicode/.clangd`):** Routes `clangd` inside `omnicode/` to relative
  `target/cmake_track0` (zero hardcoded home paths), eliminating `'bedrock/.../dialect.h'` redlines
  across all 34 Track 0 headers without disturbing root `build/compile_commands.json` (`Tenebris`).
- **Cross-Leaf Parity (`dialect.h` / `attrs.h` / `triad.h`):** Keep `(cfg, out_cfg, out_src)`
  optionality symmetric (`out_cfg` mandatory, `out_src` optional), `20B` Flight Card layout
  bit-isomorphic across `0x01 -> 0x03 -> 0x07`, and `OMNI_<LEAF>_DEFAULT_CFG` macros `<= 100` cols.
- **Honest `omnicheck` Tier Calibration (`-1:OUTDATED` / `0:MINIMAL` / `+1:STANDARD`):**
  Unmigrated Stage-1 files (including `.rs` and `bedrock.h`) classify as `-1:OUTDATED`, clean
  skeletons and bare-minimum template baselines classify as `0:MINIMAL` (`minimal:*` gaps only),
  and full sovereign Rev 5 leaves classify as `+1:STANDARD` (`0` false promotions).
- **Colon-Free Build Paths:** Always use `omnicode/target/cmake_track0` and
  `CARGO_TARGET_DIR=omnicode/target/cargo_track0`; keep `<TRACK 0>/target` absent.
- **Frontier-Tip Baton Pruning & Single-Pass `1x` Cores (`Floors 0..2A`):** Every leaf verifies its
  immediate upstream baton (`codes 0x01 -> dispatch 0x02 -> table 0x04 -> 0x07`). Re-entrant hubs
  (`prelude.h`, `chassis.h`, `sentinels.h`, and upcoming `scan.h`/`trit.h`/`registers.h`/
  `readers.h`/`bedrock.h`) must compute mutually exclusive `TIP_*` frontier flags so `AUDIT_ACTIVE`
  runs **only** the maximal mounted frontier tip(s) (`O(14^5) -> O(N)`). Inside every leaf and hub,
  pair internal `*_triad_gate_core_(cfg, sec2_ok, out_res, out_src)`, `*_edge_probe_core_(sa_ok)`,
  and `*_flight_card_resolved_(cfg, out_res, out_src, out_card)` helpers so `audit_verdict()`,
  `macro_clarity()`, `flight_card()`, `execute()`, and `is_ready()` run `sec2_never_fail()` and
  `resolve_cfg()` strictly `1x`.
- **Legacy Symbol Collision Check Before Naming Hub Audits:** Always grep existing leaves,
  `bedrock.h`, `c_dual_reader_parity.c`, `c_bedrock_orchestrator_test.c`, and `tests/` before
  naming hub audit symbols. Example from Floor 2A: `table.h` already exported legacy
  `bool omni_sentinels_self_audit(void)`, so `sentinels.h` names its quad-state bench
  `omni_sentinels_hub_*` while exporting `omni_sentinels_is_ready(void)`.
- **`omnicheck` Validator & Option A `143`-Col Gotchas:**
  - Allowed `@body_contract` archetypes for C are `operational`, `pure_types`, `facade_umbrella`,
    `quarantined_fallback`, `documentation`, `data_contract`, and `protocol_prelude`. Re-entrant
    `c_sub_orchestrator` hubs use `archetype=facade_umbrella` in Block 3 `B.4` and
    `archetype=operational` in Block 5 `C.4`.
  - Never write literal `A.4)` inside Block 4 `A.5` comments (triggers the chamber-order scan).
  - Never place multi-line `/** ... */` doc blocks in Block 5 (use single-line `/** @brief ... */`
    closed before `// | ||`).
  - Keep `@audit_contract` `static_asserts=<N>` equal to exact `OMNI_STATIC_ASSERT + OMNI_TRIPWIRE`.
  - Do not run `omnicheck md` on disposable `STAGE2_WAVE_SCRATCH.md`; verify ASCII and `<= 100`-col
    bounds via `LC_ALL=C awk` instead.
- **Cross-Floor State-Machine Parity Laws (`16/16` Headers):**
  - Provenance order everywhere: `SRC_FALLBACK = 0`, `SRC_CONFIG = 1`, `SRC_DATA = 2`.
  - CPI- perceptual rail everywhere: `CPI_CLEAR = +1`, `CPI_CATCH = 0`, `CPI_THROW = -1`,
    `CPI_TRIP = -2`.
  - `validate_cfg(OMNI_NULL)` returns `-1:ROLLBACK`; `resolve_cfg(OMNI_NULL, &out, &src)` returns
    `0:AWAIT` (`SRC_CONFIG` if `CFG_INJECTED > 0`, else `SRC_FALLBACK`).
  - **Null-Sink Dominance Law:** When `out_cfg == OMNI_NULL`, `execute()` and `resolve_cfg()` must
    still evaluate `cfg` first via `t4_meet(card_st, ROLLBACK)` so void/`0xFFFF` poisoned inputs
    return `-2:HALT` (never downgraded to `-1:ROLLBACK`), while valid/`0:AWAIT` inputs with a null
    sink return `-1:ROLLBACK`, always with `commit_ok = 0`, `baton_mask = 0`, and zero mutation of
    `out_src`.
  - **Injected Config Step-Down Separation:** Parameterize `sec1_always_pass(bool allow_injected)`
    so standalone `sec1_always_pass(false)` steps down to `0:AWAIT` under `-D` / generated-config
    injection while `macro_clarity()` and `flight_card()` pass `true` and project injection onto
    `CPI_CATCH` via `macro_from_ground()` without double-penalizing Micro `-SI`.
  - **Narrowed Verify-Mask Guards:** Whenever a policy valve masks off a sub-check (such as
    `table.h` `verify_mask = 0x0D` skipping `BANDS`), keep structural non-empty string, length, and
    bounds checks active unconditionally so blank entries never slip through.
- **Build, System-Test Token & Tripwire Coupling:**
  - Verify CMake reconfigure idempotence (`cmake` + `ninja -n | tail -n 1` -> `ninja: no work to
    do.`); write-if-changed staging in `cmake/track_0/probe_matrix.cmake` keeps rebuilds at zero.
  - Preserve exact C probe `printf` witness tokens asserted by Cargo `tests/system/bedrock/*.rs`
    (e.g., `TRACK0_C_SENTINELS_OK rev=5 mask=0x07 count=13 null=0xFF`). Grep `tests/system/bedrock/`
    before touching any C probe stdout format.
  - Update `verify/tripwires/playtest_abi.rs` (`PLAYTEST_REV5_C_HEADER_TOTAL`,
    `PLAYTEST_MIN_ERROR_CARDS`, `T0.F*` trunk checks, and `62`-col card `"<N> hdr"`) at every floor
    boundary. Note that `config/` edits trigger `RING_MAJOR (3)` in `verify/tripwires/watchman.rs`.

---

## 4. What We Are Seeing So Far: Workflow & Architectural Insights

- **Waterfall Base + Agile Alignment:** The upfront schema, header, and test skeleton laid at the
  base acts as our waterfall blueprint; block-by-block Rev 5 alignment is our agile craft loop.
  We are **not** designing code to game tests or mutating assertions to turn red into green -- we
  are designing with clear awareness that strict verification waits at the end of every wave, so
  failing tests cleanly tell us whether implementation drifted or test coverage was too thin.
- **The Compiler as an Ungameable Teacher:** Running `C99`, `C11`, `C17`, `C23`, `C++20`, `C++23`
  under `-Werror -Wpedantic`, `.S` assembler probes, `no_std` Rust + `clippy -D warnings`, and
  `omnicheck` V2 HMAC-96 seals puts an honest teacher in the loop that no AI agent can talk past.
- **Stability-First Standard Library Discipline (1999 XP Meets Game-Dev "XP"):** We build for
  stability first, not premature micro-cleverness. Seeing the longer `-O0` runtimes earlier
  (`2.57s-3.61s` per probe) was actually valuable proof that deep nested audits were running live
  silicon and state sweeps rather than dead no-ops. Once the **Ladder & Baton** contract pruned
  redundant lower-rung re-climbs, the exact same assertions dropped to `0.30s` total real time
  across all `43/43` CTests (`0.00s-0.02s` per binary) -- fluid enough to run continuously as
  background immunity checks without weakening a single invariant.
- **Living House Semantic Continuity:**
  - **Floor 0 (`prelude/`, `7/7`):** Concrete slab, measurement rulers, width bridges & `0x3F` seal.
  - **Floor 1 (`chassis/`, `5/5`):** Timber framing -- host silicon, viewport clamps, cacheline
    cells, hardware probe & `0x0F` baton.
  - **Floor 2A (`sentinels/`, `4/4`):** Alarm & safety-breaker room -- `13` out-of-band Tryte5
    sentinels (`243..255`), 4-band dispatch, laminated directory table & `0x07` switchboard hub.
  - **Floor 2B (`scan/`, `5/5`):** Vault wall inspector, `W^X` ASCII gatekeeper & `0x0F` hub.
  - **Floor 2C (`trit/`, next):** Balanced ternary substrate, dual-rail codecs & `0x07` hub.

---

## 5. Next-Session Launchpad: Wave 2.2C -> Wave 2.4 (Remaining `13` Headers + `4` C Suites)

### Remaining Scope (`13` Headers + `4` C Suites)
- **Wave 2.2C (`bedrock/trit/`):** `types.h`, `codec.h`, `arith.h`, `trit.h` (`4` headers) +
  `tests/unit/bedrock/trit/c_trit_test.c` (`1` C suite).
- **Wave 2.3 (`bedrock/registers/`):** `types.h`, `bank.h`, `table.h`, `registers.h` (`4` headers)
  + **new** `tests/unit/bedrock/registers/c_registers_test.c` (`1` new C suite, updating
  `cmake/track_0/probe_matrix.cmake`, `CMakeLists.txt`, `cmake.slate` from `43 -> 49` CTests).
- **Wave 2.4 (`bedrock/readers/` + `bedrock/bedrock.h`):** `sentinels.h`, `registers.h`,
  `tablet.h`, `readers.h`, `bedrock.h` (`5` headers) + `c_dual_reader_parity.c` +
  `c_bedrock_orchestrator_test.c` (`2` C suites). Keep Floor 5 Pass-2 (`capabilities.h`,
  `landmarks.h`) absent (`0x3F` Pass-1 mask).

### Wave 2.2C (`bedrock/trit/`) Scouting & Embedded-to-Vector `4..128b <-> 2..64t` Notes
- **Three-Tier Hardware Width Boundary (Keep Distinct, Never Collapse):**
  1. **OS Kernel Chassis Floor (`chassis/target.h`):** `32`-bit / `64`-bit pointer & virtual-memory
     host ABI for MillenniumOS kernel boots (`16`-bit rejected by OS chassis, while still cleanly
     modeled in Floor 0).
  2. **Freestanding C / MCU Scalar Word Floor (`prelude/width.h`):** `{16, 32, 64}`-bit C word
     rungs & `{2, 4, 8, 16}`-byte pointer rungs (matching ISO C `INT_BIT >= 16` and AVR/MSP430 up
     to CHERI `128`-bit capability pointers).
  3. **Sub-Word Bus/ALU to Wide Vector `2:1` Lane Classifier (`prelude/width.h`):**
     `{4, 8, 16, 32, 64, 128}`-bit `<->` `{2, 4, 8, 16, 32, 64}`-trit power-of-two dual-rail lanes
     above the atomic `2`-bit `<->` `1`-trit single cell (`trit_lift.h`).
- **Concrete Wave 2.2C `trit/` Ideas to Evaluate When Opening `trit/{types,codec,arith,trit}.h`:**
  - **`4`-bit `<->` `2`-trit (`DualRail2`, nibble pack):** `9` balanced states (`-4..+4`); direct
    fit for 4-bit QSPI / SDIO / GPIO nibbles, FPGA `LUT4` cells, and legacy 4-bit MCU datapaths.
  - **`8`-bit `<->` `4`-trit (`DualRail4`, byte pack):** `81` balanced states (`-40..+40`); clean
    dual-rail byte carrier sitting right beside dense `Tryte5` (`243` states + `13` sentinels)
    for 8-bit MCUs (`AVR`, `PIC`, `8051`, `6502`, `Z80`), SPI/I2C/UART frames, and `1`-byte wire
    packets.
  - **`16`-bit `<->` `8`-trit (`DualRail8`) & `32`-bit `<->` `16`-trit (`DualRail16`):** Native
    scalar word carriers matching `16`-bit DSP/MCU & `32`-bit embedded (`ARMv6-M`/`RV32`/`i386`)
    with `64`-bit `<->` `32`-trit (`DualRail32`) as the 64-bit register baseline.
  - **`128`-bit `<->` `64`-trit (`DualRail64`, portable C99 struct `{ uint64_t lo_64; uint64_t
    hi_64; }`):** Avoids non-portable GNU `__int128` (strict `-Wpedantic` + 32-bit safe), pairs
    1:1 with `16B` CHERI capability words and `128`-bit SIMD lanes (`NEON`/`SSE2`/`RVV`/`Wasm
    v128`), and lifts cleanly via two `64`-bit dual-rail SWAR passes.
- **Wave 2.2C Linear 3-Leaf C Chain (`0x00..0x07`, `4/8` Coherent States):**
  `types.h (0x01) -> codec.h (0x02) -> arith.h (0x04)`, orchestrated by re-entrant `trit.h`
  (`0x00..0x07`) with single frontier tip `0x04` at `0x07`; sync `data/abi/trit/trit.{toml,tablet}`,
  `bedrock_config.{toml,tablet}`, and `include/error_codes.toml` before editing `trit/types.h`.

### Cold-Start Boot Check Commands (Colon-Free Paths)
```bash
export WS=/home/professorseanex/OmniCode/omnicode
export T0="$WS/<TRACK 0> : {Silicon, Boot & Hardware Probes}"
export CARGO_TARGET_DIR="$WS/target/cargo_track0"
ctest --test-dir "$WS/target/cmake_track0" --output-on-failure
cargo run --manifest-path "$T0/Cargo.toml" --bin track0_playtest
cargo run --manifest-path "$T0/Cargo.toml" --bin track0_watchman -- \
  --paths include/bedrock/scan/types.h
```
