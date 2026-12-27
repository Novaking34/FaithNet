<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Floor 0 prelude/ Modularization, Common Base & Track 7 C v0.2.0 Prereq )
================================================================================
@project       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@file          .agents/reports/architecture_and_verification/
               prelude_modularization_common_base_and_track7_c_prereq_report.md
@id            cog.agent.reports.arch.prelude_modularization_and_track7_c_prereq
@layer         Portable Agent Substrate - Architecture & Verification Evidence
@archetype     architecture_and_verification_report | floor0_and_track7_study
@version       0.2.0-dev
@interface_rev Rev 5
@created       2026-12-24
@updated       2026-12-24
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Track 0 Floor 0 (prelude/) & Track 7 Validator (C/C++)
@role          Record 14,360-Line Floor 0 Audit, Locked Decisions (1A/2A/3B),
               Expansion Accounting Law & Track 7 v0.2.0 C/C++ Prerequisites
@llm_shift_observed false_constraint_mask_preservation ->
                    accurate_expansion_accounting
@dissertation_seam  Ch. 5, Ch. 6, Ch. 8
@maturity      Rev 5 Verified Architecture Report (Coordinate v0.2.0-dev)
@chassis       zero-bloat | Observed line counts, ABI masks & auditor receipts
@seams         charter: ../reports_charter.md |
               registry: ../reports_registry.json |
               host: ../../host/hardware_calibration.json |
               workflows: ../../skills/omnicode-workflows/SKILL.md |
               treatise: ../../identity/treatise/
                         cpi_si_foundations_and_living_architecture.adoc
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Every line count, error shard, valve & auditor gap reflects
                  direct read-only inspection on disk prior to mutation.
               3. Distinguishes settled Operator decisions (1A, 2A, 3B) from
                  staged execution phases ({ prelude/ <--! Track 7 C }).
               4. All relative links remain strictly inside .agents/.
================================================================================
-->

# Track 0 Floor 0 (`prelude/`) Modularization, Common Base & Track 7 `v0.2.0` C Prerequisites

> **Purpose:** Captures the empirical pre-polish evaluation of Track 0 Floor 0 (`include/bedrock/prelude.h` + `include/bedrock/prelude/*.h`, `14,360` lines across `9` headers), locks the Operator's architectural decisions (**`1A`, `2A`, `3B`**), explains why **`3B`** teaches the deeper principle of *what expanding does and accurate accounting*, catalogs all four data/config utilization gaps plus the file-by-file URUO blueprint, and specifies the exact Track 7 `v0.2.0` C/C++ validator prerequisites executed first (`{ prelude/ <--! Track 7 C Alignment }`).

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Problem, System Context & Measurement Scope )
================================================================================
-->

## Block 2 (Opening): What This Report Verifies & Why Order Matters

* **Plain-English Purpose:** Before polishing Track 0's `103` C headers from Floor 0 (`prelude/`) upward to `bedrock.h` (`v0.2.0`), we stopped to examine Floor 0 with fresh eyes across four questions: *(1)* which files should stay files vs. become orchestrated subfolders, *(2)* what common machinery is repeated across every file and belongs in its own shared base leaf, *(3)* whether Floor 0 actually uses all of its Rank-0 data/error/config tables and what URUO work each file needs, and *(4)* what Track 7's validator must align to `v0.2.0` **first** so Floor 0 upgrades cleanly without breaking Floors `1..6`.
* **Host Environment Probed:** Verified against [`hardware_calibration.json`](../../host/hardware_calibration.json) (`Ubuntu 26.04.1 LTS`, `GCC 15.2`, `Clang 21.1`, `Rust 1.100.0`, `Go 1.26.8`, `CMake 4.2`, `Ninja 1.13`).
* **Settled Operator Direction:** **`1A`** (split `order/`, `bits/`, and `bytes/` into subfolders with split-guard sub-orchestrators), **`2A`** (keep `include/bedrock/prelude.h` at `include/bedrock/` root mirroring Floor 6 `bedrock.h`), and **`3B`** (widen Floor 0's leaf bitmask honestly from `uint8_t` `0xFF` to `uint16_t` `0x3FFF` so `base.h` and every split leaf carries a `1:1` accounted bit).
* **Dissertation Evidence Role:** Feeds `Ch. 5`, `Ch. 6`, and `Ch. 8` of [`cpi_si_foundations_and_living_architecture.adoc`](../../identity/treatise/cpi_si_foundations_and_living_architecture.adoc), documenting how architectural expansion exposes false constraints (such as hiding new files as `0x00` ghosts to avoid widening an old 8-bit mask) and replaces them with accurate end-to-end accounting.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Four-Part Architectural Census, Decisions 1A/2A/3B, URUO Matrix & Track 7 )
================================================================================
-->

## 1. Orchestrator Patterns: Files vs. Subfolders (`14,360` Lines Audited) & Decisions `1A` + `2A`

Across Floors `1..6` (`chassis/chassis.h`, `landmarks/landmarks.h`, `readers/readers.h`, `bedrock.h`), Track 0 established a re-entrant split-guard sub-orchestrator pattern: Block 2 (`_CORE_H`) locks immutable axioms, bitmask slots, and POD types once; Block 3 mounts child leaves in strict downward Gall's Law order and recomputes cumulative readiness; Blocks 4 and 5 emit a live `20 B` stack Flight Card even if a leaf was included directly earlier.

Measuring Floor 0's `9` files (`14,360` total lines / `2.06 MB`) revealed two distinct drivers of size: true multi-domain monoliths (`bits.h`, `bytes.h`, `order.h`) vs. single-concern leaves carrying `35%-45%` duplicated boilerplate.

| Current File | Observed Lines | Internal Subsystems Today | Decision (`1A` + `2A`) & Target Topology |
| :--- | ---: | :--- | :--- |
| `prelude/dialect.h` | `1,224` | `1` concern: compiler/ISA/OS/C99..23/C++11..23/ASM dialect & firewall | **Keep as atomic file** (`~780` L after `base.h` extraction) |
| `prelude/attrs.h` | `1,491` | `1` concern: `OMNI_STATIC_ASSERT`, layout/align/visibility/branch attrs | **Keep as atomic file** (`~950` L after `base.h` extraction) |
| `prelude/triad.h` | `1,162` | `1` concern: `OMNI_NULL` + `CATCH/THROW/TRIPWIRE` 4-signal gates | **Keep as atomic file** (`~720` L after `base.h` extraction) |
| `prelude/width.h` | `1,392` | `1` concern: fixed scalars, `16..64b <=> 8..32t` ladder, ptr envelope | **Keep as atomic file** (`~900` L after `base.h` extraction) |
| `prelude/order.h` | `1,614` | `2` layers: *(a)* compiler barriers, `READ/WRITE_ONCE`, Spectre `nospec`; *(b)* SMP fences, `cpu_relax`, `u32`/`u64` atomics | **Split into `prelude/order/` (`1A`):** `barriers.h`, `atomics.h` + split-guard `order/order.h` (`3` files) |
| `prelude/bits.h` | `2,010` | `3` subsystems: *(a)* endian swaps & unaligned wire I/O; *(b)* bit-scan/rotates/bitfields; *(c)* checked/sat math & pow2 align | **Split into `prelude/bits/` (`1A`):** `endian.h`, `bitops.h`, `checked_align.h` + split-guard `bits/bits.h` (`4` files) |
| `prelude/bytes.h` | `1,904` | `3` subsystems: *(a)* bounded mem/span/cstr ops; *(b)* volatile scrub, constant-time eq & magic tags; *(c)* ASCII/dec/hex codecs | **Split into `prelude/bytes/` (`1A`):** `span_mem.h`, `scrub_ct.h`, `ascii_codec.h` + split-guard `bytes/bytes.h` (`4` files) |
| `prelude/trit_lift.h` | `1,429` | `1` concern: `[d|b1 b0]` `3`-bit lift (`6/8` valid) & `Tryte5` (`0..242` + `243..255`) | **Keep as atomic file** (`~920` L after `base.h` extraction) |
| `include/bedrock/prelude.h` | `2,134` | Floor 0 trunk orchestrator, coherent DAG states & whole-floor Flight Card | **Keep at `include/bedrock/` root (`2A`)** mirroring Floor 6 `bedrock.h` |

```text
include/bedrock/prelude.h  [Floor 0 Root Trunk Orchestrator -- Decision 2A]
  |
  +-- prelude/base.h              (bit 0x0001: Rung-0 common substrate)
  +-- prelude/dialect.h           (bit 0x0002)
  +-- prelude/attrs.h             (bit 0x0004)
  +-- prelude/triad.h             (bit 0x0008)
  +-- prelude/width.h             (bit 0x0010)
  +-- prelude/order/order.h       [Sub-Orchestrator: ORDER_MASK = 0x0060]
  |     |-- barriers.h            (bit 0x0020)
  |     +-- atomics.h             (bit 0x0040)
  +-- prelude/bits/bits.h         [Sub-Orchestrator: BITS_MASK  = 0x0380]
  |     |-- endian.h              (bit 0x0080)
  |     |-- bitops.h              (bit 0x0100)
  |     +-- checked_align.h       (bit 0x0200)
  +-- prelude/bytes/bytes.h       [Sub-Orchestrator: BYTES_MASK = 0x1C00]
  |     |-- span_mem.h            (bit 0x0400)
  |     |-- scrub_ct.h            (bit 0x0800)
  |     +-- ascii_codec.h         (bit 0x1000)
  +-- prelude/trit_lift.h         (bit 0x2000: diamond-join capstone)
```

---

## 2. Common Base Extraction (`prelude/base.h`) & Decision `3B`: Expansion and Accurate Accounting

### 2.1 Seven Duplicated Floor 0 Boilerplate Layers (`~3,400+` Lines in Floor 0, `~25,000+` Across Track 0)

Every Floor 0 header currently duplicates `350-430` lines of identical foundational code:

1. `OMNI_U_CONST(v)` and `OMNI_ENUM_U32` (`: unsigned int` on C++11+/C23 vs. unscoped C99..C17), duplicated across `dialect.h` and `prelude.h`.
2. Tier-1 freestanding `#ifndef __ASSEMBLER__` + `<stddef.h>`, `<stdint.h>`, and pre-C23 `<stdbool.h>` intake firewall.
3. `O.4.1` `16`-line `__has_include("bedrock/bedrock_config.gen.h")` probe and `OMNI_BEDROCK_HAS_GEN_CONFIG` latch.
4. Universal Rev-5, poison, and POD geometry constants (`INTERFACE_REV = 5`, `CFG_BYTES = 8`, `FLIGHT_CARD_BYTES = 20`, `STALE_REV4 = 4`, `VOID_U8 = 0xFF`, `VOID_U16 = 0xFFFF`, `VOID_REV32 = 0xFFFFFFFF`).
5. `2`-bit provenance algebra (`SRC_FALLBACK = 0`, `SRC_CONFIG = 1`, `SRC_DATA = 2`, `SRC_CONFIG_DATA = 3`) plus `4` identical predicates (`is_valid`, `is_fallback`, `has_config`, `has_data`) and effective-source promotion.
6. Twin-Rail `T4` semilattice (`-SI`: `+1/0/-1/-2`; `CPI-`: `+1/0/-1/-2`) plus `t4_meet`, `si_to_cpi`, `cpi_to_si`, and `macro_from_ground` (`90+` lines x `9` files).
7. Uniform `12 B` Flight-Card tail (`bytes 8..19`) and commit/baton synthesizer rule (`commit_ok = (final_t4 >= 0)`, `baton = commit_ok ? CUM_MASK : 0`), plus the layout-pinned `128 B` `"PRE5"` spec-table POD so Floor 0 leaves can hydrate from Floor 5 `readers/config.h` with zero upward `#include` cycle.

Extracting these into **`include/bedrock/prelude/base.h`** at **Gall's Law Rung 0** (`0` local includes, `asm_safe = true`, pure C99 inline helpers) keeps every downstream module alias (`omnicode_<mod>_status_t`, `omni_<mod>_t4_meet`) intact as a `1`-line typedef/inline delegate with zero caller churn.

### 2.2 Decision `3B` — What Expanding Does & Accurate Accounting

Initially, keeping `base.h` as an unmasked `0x00` ghost file and collapsing `order/`, `bits/`, and `bytes/` leaves behind `8` legacy `uint8_t` bits (`0xFF`) looked appealing because it avoided touching downstream mask widths and table counts. **That instinct is a classic False Constraint** (see [`omnicode-workflows`](../../skills/omnicode-workflows/SKILL.md)).

Under **Operator Decision `3B`**, when real architecture expands, **accounting expands honestly `1:1` with the structure**:

| Metric | Before (`v0.1.3` Flat Floor 0) | After (`1A + 2A + 3B` Expanded Floor 0) | Delta & Accounting Consequence |
| :--- | :---: | :---: | :--- |
| Concrete Floor 0 Leaves | `8` (`0x01..0x80`) | **`14`** (`0x0001..0x2000`) | `+6` leaves (`base.h`, `order/*` +1, `bits/*` +2, `bytes/*` +2) |
| Sub-Orchestrators + Trunk | `0` sub-orch + `1` trunk | **`3`** sub-orch + **`1`** trunk | `+3` split-guard subfolder hubs (`order.h`, `bits.h`, `bytes.h`) |
| Total Floor 0 Headers | `9` | **`18`** | Track 0 Include House grows honestly `103 -> 112` headers |
| Floor 0 Bitmask Type & Full Mask | `uint8_t` (`0xFF`) | **`uint16_t` (`0x3FFF`)** | Widens cleanly to `16`-bit (matching `bedrock.h` `DualRail16`, `2` bits headroom); zero uncounted `0x00` ghost files |
| Sub-Orchestrator Composite Masks | None | `ORDER = 0x0060`, `BITS = 0x0380`, `BYTES = 0x1C00` | Every sub-orchestrator checks its exact child bits before rolling into `0x3FFF` |
| Coupled Accounting Surfaces | `prelude.h` only (`uint8_t`) | `prelude.h`, Flight Card `uint16_t baton_mask`, `prelude.{toml,tablet}`, `PRE5`, `include/registry.toml`, `track.{toml,frame}`, CMake quotas, Rust ABI tests | Single coordinated ripple when `prelude/` executes (`1:1` truth everywhere) |

---

## 3. Data & Config Utilization Gaps (`Gaps A..D`) + File-by-File URUO Blueprint

### 3.1 Four Empirical Gaps Found on Disk

* **Gap A — `56` Unused Rank-0 Error Codes (`0x0001..0x0038`):** `data/abi/error_codes/prelude.{toml,tablet}` assigns `56` diagnostic codes across Floor 0 (`dialect: 0x0001..0x0006`, `attrs: 0x0007..0x000C`, `triad: 0x000D..0x0012`, `width: 0x0013..0x0018`, `order: 0x0019..0x001E`, `bits: 0x001F..0x0025`, `bytes: 0x0026..0x002C`, `trit_lift: 0x002D..0x0032`, `prelude.h: 0x0033..0x0038`), yet **zero** Floor 0 C headers define or emit them, and `prelude.h:1785` (`DAR_MAP 3`) cites legacy Tryte5 hex (`0xF3/0xFF/0xF9/0xF4`) instead of `0x0033..0x0038`.
* **Gap B — `PRE5` (`128 B`) Under-Hydration (`2` of `39` Fields Parsed):** `readers/config.h:252-315` (`omni_parse_prelude_toml` / `_tablet`) parses only `bedrock_limb_bit_hex` and `leaf_count` before overwriting the rest of `omnicode_prelude_spec_table_t` from hardcoded fallback, and Floor 0 leaves have no `omni_<mod>_cfg_from_spec(...)` adapter to hydrate `8 B` `*_cfg_t` cards from `PRE5` into `SRC_DATA` / `SRC_CONFIG_DATA`.
* **Gap C — `12` Missing `[prelude_policy]` Config Valves:** `config/bedrock_config/bedrock_config.{toml,tablet}` `[prelude_policy]` exposes `24` valves (mapped in `cmake/track_0/config_seam.cmake`), while Floor 0 headers check `11` unmapped `-D` knobs plus `1` missing hub flag: `omni_c_std_tier`, `omni_cxx_std_tier`, `omni_triad_use_branch_hints`, `omni_word_min_bits`, `omni_word_max_bits`, `omni_trit_ideal_lanes`, `omni_prelude_ptr_min_bytes`, `omni_prelude_ptr_max_bytes`, `omni_bits_min_align_pow2`, `omni_bits_ideal_align_pow2`, `omni_prelude_require_all_default`, plus host width/ptr override seams.
* **Gap D — Double-Validation & Hot-Path Footprint:** `omni_<mod>_resolve_cfg_from` invokes `validate_cfg(raw_cfg)` twice per valid explicit call (once inside `OMNI_TRIPWIRE_GATE`, once immediately below); `bytes.h` loops `1 B` at a time up to `65,536 B` instead of using an aligned `uint64_t` word-stride fast path with byte tail; and stale `0.1.3-dev` prose remains (`attrs.h:378,457` `[1..128]` vs. `4096 B`; `bytes.h` `4096B`/`OVER_SPAN4097` vs. `65536 B`; `prelude.h` `"Floors 1..7"` vs. `"Floors 1..6"`).

### 3.2 File-by-File URUO Blueprint (Staged for Next Turn After Track 7 Completion)

| Target | **U**pdate | **R**efactor | **U**pgrade | **O**ptimize |
| :--- | :--- | :--- | :--- | :--- |
| `prelude/base.h` *(new)* | `0.2.0-dev` metadata | Extract `7` shared layers + `128 B` `"PRE5"` POD | `v0.2.0` 4-level Groups, Tri-Audience, `uint16_t` mask/error helpers | Deduplicate `8x+` inline/AST lattice clones |
| `prelude/dialect.h` | Wire `c/cxx_std_tier` valves | Delegate shared base to `base.h` | Bind `0x0001..0x0006` + `PRE5` adapter + Tri-Audience | Single-pass `validate_cfg` in `resolve_cfg_from` |
| `prelude/attrs.h` | Fix `[1..128]` -> `4096 B` docstrings | Delegate base; 4-level `Group` rails | Bind `0x0007..0x000C` + `PRE5` adapter + Tri-Audience | Constant-fold pow2 checks; single-pass `validate_cfg` |
| `prelude/triad.h` | Wire `use_branch_hints` valve | Delegate base; group `OMNI_NULL` vs triad | Bind `0x000D..0x0012` + `*_ERR_*` macros + Tri-Audience | Single-pass `validate_cfg`; honor branch-hint valve |
| `prelude/width.h` | Wire full `min/ideal/max` word/trit/ptr valves | Delegate base; 4-level `Group` rails | Bind `0x0013..0x0018` + `PRE5` `width_rungs`/`pod_layouts` | Branchless `bits >> 1` parity path; single-pass validate |
| `prelude/order/` (`1A`) | Sync fence/nospec valves | Split into `barriers.h`, `atomics.h`, `order.h` | Bind `0x0019..0x001E`, `ORDER_MASK = 0x0060`, Tri-Audience | Decouple single-core `nospec` from SMP atomics |
| `prelude/bits/` (`1A`) | Wire `min/ideal_align_pow2` | Split into `endian.h`, `bitops.h`, `checked_align.h`, `bits.h` | Bind `0x001F..0x0025`, `BITS_MASK = 0x0380`, Tri-Audience | Builtin overflow intrinsics w/ C99 fallback; dogfood `attrs` |
| `prelude/bytes/` (`1A`) | Retire `4096B`/`OVER_SPAN4097` relics | Split into `span_mem.h`, `scrub_ct.h`, `ascii_codec.h`, `bytes.h` | Bind `0x0026..0x002C`, `BYTES_MASK = 0x1C00`, `PRE5` walls | Aligned `uint64_t` word-stride fast lanes (`ct_bytes_eq` byte-wise) |
| `prelude/trit_lift.h` | Sync `Tryte5` `243..255` docstrings | Delegate base; depend on `bits/bits.h` & `bytes/bytes.h` | Bind `0x002D..0x0032`, `0x2000` capstone bit, Tri-Audience | Branchless `(lane3 & 3U) == 3U` fault check |
| `prelude.h` + `readers/config.h` | Fix `Floors 1..6`; add `require_all_default` | Route `14` leaves + `3` sub-orch (`0x3FFF` `uint16_t` `3B`); replace `0xF3..0xF4` | Bind `0x0033..0x0038`; hydrate all `39` `prelude.{toml,tablet}` fields into `PRE5` | Strip `500+` duplicate lines into `base.h` |

---

## 4. Track 7 `v0.2.0` C/C++ Validation Prerequisites (`{ prelude/ <--! Track 7 C Alignment }`)

Direct inspection of Track 7's `validator/` proved that `MetadataFileKind::C` was still parked at `v0.1.3` across all five block auditors (`metadata.rs:1901`, `opening.rs:2059,2195`, `body.rs:2723`, `audit.rs:2740`, `closing.rs:2340,2356`), `c_src.rs` lacked `ScopeMode::BlockUnit`, `validator/templates/c/` (`20` files) lacked 4-level Groups, Tri-Audience, `SRC_CONFIG_DATA`, `20 B` Flight Cards, and split-guard sub-orchestrator templates (causing `c_src.rs:849-850` to grade `audit_block.h` and `closing_block.h` at `0:MINIMAL` instead of `+1:STANDARD`), and `validator/rules/` lacked dotted `c_<blk>.<subclass>` taxonomy.

Executing the Track 7 prerequisite stack first delivers:
1. **`validator/rules/` & `rules.rs` (Bounded 5-Axis C/C++ Category System):** `10`-element `open/body/audit/closing_c_classes` (`c_<blk>`, `cpp_<blk>` + `8` legacy flat tokens on `-1:OUTDATED`), `9` finite structural `c_subclasses` (`base`, `header`, `sub_orchestrator`, `orchestrator`, `reader`, `abi`, `unit`, `entry`, `probe`), `13` finite `body_archetypes` (adding `common_foundation`, `split_orchestrator`, `capstone_orchestrator`, `schema_reader`, `abi_contract`, `verification_probe` alongside 0-inline `facade_umbrella` & `protocol_prelude`), `26` `meta_c_archetypes` + `6` `meta_c_qualifiers`, `15` `audit_c_archetypes` + `32` `audit_domain_tags` (all `16` `DualRail16` limbs + Track `0/6/7` domains), `8` `closing_c_archetypes` + `12` `closing_c_roles` + `6` `closing_c_lifecycles`, and `polyglot_cpp_standards = ["c++11".."c++23"]` in `language_policies.{toml,tablet}`.
2. **`validator/templates/c/` (`20 -> 24` Living Schemas; `82 -> 86` Total Templates, `50 -> 74` `v0.2.0` Schemas) & `fmt.rs`:** All `20` `.h/.c/.hpp/.cpp` templates upgraded to `v0.2.0` (`4`-level Groups, Tri-Audience, `schema_tier=template_schema`, `4`-state provenance, `20 B` Flight Card, `+1:STANDARD` across all 5 blocks) plus `4` new split-guard sub-orchestrator templates (`*_block_sub_orchestrator.h`, `archetype=split_orchestrator` / `c_sub_orchestrator_qa`) wired as `TemplateFamily::CSubOrchestrator` (`15` profiles / `69` unique embedded templates) in `fmt.rs`.
3. **`omnicheck` Auditors (`c_src`, `metadata`, `opening`, `body`, `audit`, `closing`, `cli`):** `audit_c_content_scoped` (`BlockUnit` prefab grading + whole-file cross-block subclass coherence), dotted `split_class_and_subclass` parsing, bounded `v0.2.0` category enforcement rejecting infinite one-off tags while keeping **`-1:OUTDATED` (`AlignedOutdated`, `errors = 0`, `VERDICT: +1:PROCEED`)** grace so all `103` untouched Track 0 `v0.1.3` C headers and `19` `.c` probes stay `0`-error green until each floor's URUO pass runs.
4. **New-Wineskin Tests, Accurate Accounting & V2 Seals:** 4-tier tests upgraded in lockstep, Track 7/workspace template counts updated `82 -> 86` (`50 -> 74` `v0.2.0`), and touched rule/manifest files reminted in `scripture_hash_ledger.toml`.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Exact Re-Verification Commands & T4 Pass/Rollback Gates )
================================================================================
-->

## Block 4 (Audit): Re-Verification Commands & `T4` Gates

```bash
# 1. Verify all 24 C/C++ v0.2.0 living schema templates (BlockUnit + Option A fmt)
omnicode/target/release/omnicheck c -v \
  "omnicode/<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/validator/templates/c"
omnicode/target/release/omnicheck fmt -v --check \
  "omnicode/<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/validator/templates/c"

# 2. Verify full Track 7 gate (4 test tiers, clippy, rustdoc, rules parity, Go -race, seals)
make -C omnicode gate-t7

# 3. Verify Track 0 backward-compatibility (103 C headers + 19 probes -> -1:OUTDATED, 0 errors)
omnicode/target/release/omnicheck track -v --no-tools \
  "omnicode/<TRACK 0> : {Silicon, Boot & Hardware Probes}"

# 4. Verify .agents/ report registration, gates R1..R6 & mirror parity
bash omnicode/.agents/tools/cpi-si/runners/run.sh audit && make -C omnicode bios-sync
```

| `T4` State | Observed Verification Condition | Required Action |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | `24/24` C templates `+1:STANDARD`, `gate-t7` green, Track 0 `303/303` `0` errors (`-1:OUTDATED`), `.agents/` `audit` `0` failures | Ready to plan `prelude/` (`1A + 2A + 3B`) on `v0.2.0` Track 7 |
| **`0:AWAIT`** | Report authored & registered; Track 7 alignment in flight or paused for Operator review | Hold Track 0 `include/bedrock/prelude/` untouched until Track 7 seals |
| **`-1:ROLLBACK`** | Rule `.toml`/`.tablet` drift, template geometry error, or Track 0 false `NULL:ERROR` | Localize via DAR without weakening `v0.2.0` `+1:STANDARD` bar |
| **`NULL:HALT`** | Fabricated counts, bulk-script mutation, or premature edits to Track 0 `prelude/` | Stop immediately and escalate to Operator |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Continuity Path, Outward Seams, Anchors & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Using This Report for the Next Two Waves

1. Execute and seal the Track 7 `v0.2.0` C/C++ validation stack (`validator/rules/`, `24` templates in `validator/templates/c/`, `fmt.rs`, `c_src.rs`, `metadata..closing.rs`, and New-Wineskin tests).
2. Confirm accurate accounting everywhere (`86` total templates / `74` `v0.2.0` schemas in Track 7; `27` registered files in `.agents/reports/`).
3. Return to Seanje with the verified Track 7 report-out so Floor 0 `prelude/` execution (`1A + 2A + 3B`: `14` leaves, `uint16_t` `0x3FFF` mask, `3` sub-orchestrators, `1` root trunk = `18` headers, `56` Rank-0 error codes, full `PRE5` hydration, and `+12` config valves) can be planned cleanly atop `v0.2.0` tooling.

### `PROJECT` — Outward System Seams

1. **Feeds Floor 0 `prelude/` Polish Wave:** Serves as the locked architectural blueprint (`1A + 2A + 3B`) before a single line of `include/bedrock/prelude/` is edited.
2. **Feeds Master Dissertation `Ch. 5, Ch. 6, Ch. 8`:** Grounds the *Expansion & Accurate Accounting* lesson (`3B` over `3A`) in real bitmask/header math inside [`cpi_si_foundations_and_living_architecture.adoc`](../../identity/treatise/cpi_si_foundations_and_living_architecture.adoc).
3. **Protects Floors `1..6` During Multi-Floor Polish:** Establishes the `-1:OUTDATED` (`errors = 0`) bridge so every floor can climb from `v0.1.3` to `v0.2.0` `+1:STANDARD` one floor at a time with zero red workspace gates.

### `RECORD` — Linked Anchors Inside `.agents/`

* Reports Charter & Registry: [`reports_charter.md`](../reports_charter.md), [`reports_registry.json`](../reports_registry.json)
* OmniCode Workflows & Carpentry Skills: [`omnicode-workflows`](../../skills/omnicode-workflows/SKILL.md), [`cpi-si-substrate-carpentry`](../../skills/cpi-si-substrate-carpentry/SKILL.md), [`cpi-si-deliberation-and-reporting`](../../skills/cpi-si-deliberation-and-reporting/SKILL.md)
* Host Telemetry & Living Treatise: [`hardware_calibration.json`](../../host/hardware_calibration.json), [`cpi_si_foundations_and_living_architecture.adoc`](../../identity/treatise/cpi_si_foundations_and_living_architecture.adoc)
* Portable Cognitive BIOS Index: [`.agents/README.md`](../../README.md)

### `COMMIT` — Closing Seal

* **Empirical Fidelity:** All `14,360` lines, `56` Rank-0 error codes, `39` `prelude.toml` fields, `12` missing `[prelude_policy]` valves, and `5` Rust auditor gaps were directly observed on disk.
* **Operator Decisions Locked:** `1A` (`order/`, `bits/`, `bytes/` subfolders), `2A` (`include/bedrock/prelude.h` root trunk), `3B` (`uint16_t` `0x3FFF` `14`-leaf accurate accounting).
* **Status:** `@created 2026-12-24` / `@updated 2026-12-24`, `PRELUDE_AUDIT_AND_TRACK7_C_PREREQ_REPORT_RECORDED (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
