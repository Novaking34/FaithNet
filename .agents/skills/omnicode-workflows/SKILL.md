---
name: omnicode-workflows
description: >-
  Opt-in domain compass for authoring, refactoring, formatting, testing, and
  sealing OmniCode Tracks 0..7. Governs Template-Backed Block-by-Block Copy &
  Append with progressive monolith slimming, Include House Floor-by-Floor
  orchestration, 4-Tier Audit-Mirror tests + live playtester, Open-Border
  AsciiDoc documentation, and ALGO-02 triadic Scripture sealing.
---

<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Opt-In Domain Compass for OmniCode Tracks 0..7 Craft, Houses & Verification )
================================================================================
@project       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@file          .agents/skills/omnicode-workflows/SKILL.md
@id            cog.agent.skill.omnicode_workflows
@layer         Portable Agent Substrate - Opt-In Domain Skill (OmniCode)
@archetype     domain_compass | omnicode_tracks_0_to_7
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-26
@updated       2026-12-12
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Clean-Room Tracks 0..7 (C/C++/ASM + Rust 2024 + ADOC)
@role          Govern Block-by-Block Template Authoring, Include-House Scaling,
               4-Tier Test Mirrors, Open-Border Docs & ALGO-02 V2 Sealing
@maturity      Rev 5 Operational Skill (Coordinate v0.1.3-dev)
@chassis       domain-compass | Option A 143+1 LF = 144 B + 100-Col Open ADOC
@seams         bios: ../../README.md |
               doc_publishing: ../omnicode-doc-publishing/SKILL.md |
               carpentry: ../cpi-si-substrate-carpentry/SKILL.md |
               testing_dar: ../cpi-si-testing-and-dar/SKILL.md |
               covenant: ../cpi-si-covenant/SKILL.md |
               deliberation: ../cpi-si-deliberation-and-reporting/SKILL.md |
               lang_lineage: ../omnicode-language-and-lineage/SKILL.md |
               algo_02: ../../algorithms/
                        02_scripture_dual_witness_hash_ledger_algorithm.md
@invariants    1. Universal 5-Block Protocol (<= 80-col skill walls; Option A
                  143+1 LF = 144 B for C/Rust/TOML/CMake; <= 100-col open ADOC).
               2. Line-1 YAML frontmatter preserved for native discovery.
               3. Always build Option A files block-by-block from templates.
               4. Include House climbs floor-by-floor with strict downward DAG.
               5. Never manually alter existing @scripture_* / M.7 / C.4..5
                  seals; upgrade legacy V1 only via template-backed --mint.
================================================================================
-->

# OmniCode Tracks 0..7 Domain Workflows

> **Scope:** Activate when authoring or refactoring source, headers, build files, tests, or documentation inside `omnicode/` (`<TRACK 0>.. <TRACK 7>`). Leave unrelated sessions free until stepping into OmniCode tracks.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Orientation: Building Clean Houses From Tested Templates )
================================================================================
-->

## Block 2 (Opening): Template-First Joinery & Floor-by-Floor Scaling

Clean-room OmniCode tracks pair zero-heap C/C++/ASM hardware bedrock with zero-dependency Rust 2024 tooling, CMake polyglot matrices, and Open-Border AsciiDoc documentation. Rather than improvising wall geometry or extracting huge monoliths in one risky jump, we work like disciplined timberwrights: copy one verified template block at a time from `<TRACK 7>/validator/templates/`, populate and check it in place, slim source monoliths step-by-step, and verify each floor before climbing higher.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Five Core Pillars: Block Copy/Append, Include House, 4-Tier, ADOC, ALGO-02 )
================================================================================
-->

## 1. Template-Backed Block-by-Block Copy & Append Standard

Authoritative disk templates live in `<TRACK 7>/validator/templates/` across five families: `c/` (`.h`/`.c`), `rust/` (`.rs`), `toml/` (`.toml`), `cmake/` (`CMakeLists.txt` / `.slate`), and `adoc/` (`document_wireframe.adoc`).

### Mandatory Workflow
1. **Copy One Block at a Time:** Copy `metadata_block` -> populate identity, seams, and invariants; copy `opening_block` -> populate guards and constants (`O.1..O.6`); copy `body_block` -> implement `[Square]`/`<Triangle>`/`{Circle}` cogs (`B.0..B.N`); copy `audit_block` -> implement `[VERIFY]`/`[VALIDATE]`/`[TRIAD]`/`[EMERGE]` + active `OMNI_CATCH_OR`/`OMNI_THROW_IF`/`OMNI_TRIPWIRE`; copy `closing_block` -> bind seal macro, `T4` switch (`+1/0/-1/NULL`), `[EXEC]` or `[OMITTED]`, and `@scripture_third_key` (`third_key=true`, via template-backed `--mint`).
2. **Progressive Monolith Slimming:** When splitting a large header or module (`scan.h` -> `scan/{types,parse,vault}.h`), extract ONE leaf cleanly first, then **immediately slim that code out of the monolith** and wire `#include` / `pub use` before extracting the next leaf. Keep every build and CTest target green after each leaf.
3. **Sub-Orchestrators Inside Domain Folders:** When all leaves of a subfolder are split out, move the facade header into the subfolder (e.g., `include/bedrock/scan.h` -> `include/bedrock/scan/scan.h`) as a re-entrant split-guard sub-orchestrator (`OMNI_<MOD>_NEED_*`, defaulting to `ALL` on direct include). Leave only root foundations and top dispatchers (`prelude.h`, `bedrock.h`, `tablet_reader.h`) at `include/bedrock/` root.
4. **Verify Against Templates Directly:** Run `omnicheck fmt -v --check <files...>` so the 5-Zone Column Model (`-100..+100`) checks `align=100%`, `geom=100%`, and `struct=100%` directly against the template baseline.

### Why Block-by-Block Beats Writing a Whole File at Once
* **Zero Layout Distraction:** Template geometry (`143+1 LF = 144 B`, pillar at col `122`, code `<= 100`) and required chamber headers (`[M.1..M.8]`, `[O.1..O.6]`, `[B.0..B.N]`, `[A.0..A.4]`, `[C.0..C.N]`) are already solved on disk.
* **Lock Seams Before Depending on Them:** Sealing Block 1/2 contracts first prevents mismatched types, missing includes, or hallucinated constants from cascading into Blocks 3–5.
* **Closed-Loop Formatter Alignment:** `omnicheck fmt` measures files against those exact template files, eliminating rework passes.
* **Continuous Compilability During Splits:** Progressive leaf-by-leaf slimming avoids broken intermediate states where half a file lives in two places.

### Chained-Turn (`0.5` Speed), Flight-Card Closing & Option A C/C++ Hygiene
* **Chained-Turn (`0.5` Speed) Rhythm:** Walk leaves as `[B1+B2] -> [0.5 B2 refactor + B3] -> [0.5 B3/validator check + B4] -> [0.5 B2/B4 look-back + B5]`. Whenever a later block reveals a missing axiom, capability latch, or POD struct, fold it back `0.5` beat into Block 2 (`Static Hemisphere X`) or Block 4 (`Transducers/Proof`) so `no_leak=true` holds cleanly without cramming upstream ontology into downstream blocks.
* **Gall's Law Intra-Floor Layering:** Lower leaves never reference macros owned by higher leaves on the same floor (`dialect.h` never uses `attrs.h`'s `OMNI_NODISCARD`, `OMNI_MAYBE_UNUSED`, or `OMNI_RESTRICT`; neither Leaf 0 nor Leaf 1 uses `triad.h`'s `OMNI_TRIPWIRE*`).
* **Live Block 5 Flight Cards (`Sandwich Effect`):** Never leave Block 5 as a decorative `_HEADER_ID` macro. Define a zero-padding stack-only POD Flight Card in `O.4.3` and populate/gate it in `C.1 [PLAY] [EXEC]` (`*_flight_card`, `*_execute`, `*_is_ready`) so Block 5 acts out `Closing -> Audit -> Body -> Commit` with atomic validate-before-write sinks and chains cumulative DAG baton bits (`0x01 -> 0x03 -> ... -> 0xFF`) strictly when `final_t4 >= 0:AWAIT`.
* **Ladder-and-Baton Relay (`Runner Check != Baton Exchange`):** Every leaf must stay standalone-sovereign when mounted directly in bare metal (`sec1/sec2` local runner integrity), while composed climbs pass earned proof upward via frontier-tip batons (`0x57 | 0xAF -> 0xFF`, `0x08 -> 0x0F`, `0x04 -> 0x07`) and single-pass internal witness helpers (`*_triad_gate_core_(cfg, sec2_ok, out_res, out_src)` + `*_flight_card_resolved_`) so hubs never re-climb lower laps (`O(exponential) -> O(frontier)`).
* **Waterfall Base -> Agile Alignment (`XP` Double & Stability First):** Stage 1 lays down the fixed Waterfall world map (8 Tracks, 7-Floor Include House, POD layouts, dual schemas, polyglot probes); Stage 2 walks leaf-by-leaf in Agile alignment (`0.5`-beat look-backs + pre-hub reflection) to harmonize internal joinery *before* a floor hub seals a Published Interface -- building standard-library bedrock for stability (`Isaiah 33:6`, `Luke 6:48`) so speed emerges as stability's byproduct ([`journal_022`](../../identity/profiles/silas_oren/journals/journal_022_ladder_batons_stability_xp_and_compiler_teacher.md)).
* **Post-Green Interlude & Floor-Boundary Generational Shear Check (`VALID` vs. `SOUND`):** After any foundational interlude upgrades a lower floor (e.g., Floor 0 `0xFF` Twin-Wing `order.h` + `bits.h`), inspect intermediate floors behind green automated badges for **Generational Shear** -- template alignment skew (`align < 100%`), `@version`/`@coordinate` drift, legacy `2x--3x` resolver/readiness calls, `flight_card(&poison, OMNI_NULL)` Null-Sink downgrades, Twin-Rail `macro_from_ground` coupling to Micro `s3`, `-D` upstream `0:AWAIT` false-`HALT` checks inside `sec1_always_pass()`, and un-dogfooded bedrock primitives -- and harmonize them cleanly before climbing into the next floor (`scan/`..`bedrock.h`; [`journal_023`](../../identity/profiles/silas_oren/journals/journal_023_twin_wing_prelude_generational_shear_and_honest_plummet.md), [`journal_024`](../../identity/profiles/silas_oren/journals/journal_024_floor2b_scan_closure_wide_range_lanes_and_bedrock_house.md)).
* **Write-If-Changed CMake Probe Staging:** Stage generated `.cpp`, `.S`, and C driver probe files strictly via `configure_file(... COPYONLY)` or content-comparing write-if-changed guards (`if(NOT EXISTS ... OR NOT old STREQUAL new)`) so back-to-back `cmake -G Ninja` re-configures always yield `ninja: no work to do.`.
* **Option A C/C++ Lexical & Preprocessor Hygiene:** Always close Doxygen comments (`/** ... */`) strictly *inside* each `#ifndef`/`#if`/`#else` branch directly above its `#define` or declaration (never `///` or `//!`, which swallow trailing `// | ||` rails into `clangd`); keep zero `\` line continuations; nest `#ifdef __has_builtin` / `#ifdef __has_attribute` on separate lines for strict C99/MSVC preprocessors; never place a bare `A.4)` token inside Block 4 `A.5` prose (which trips room-order parsing); and always run `omnicheck seal --remint` *before* `seal --verify`, `c/toml -v`, and `system_tests`.

---

## 2. Include House Floor-by-Floor Climb (`<TRACK 0>`)

1. **Follow `include/registry.toml` Upward Floor-by-Floor (`48`-Piece Board):** Floor `0` (`prelude.h`, `9` hdrs) -> Floor `1` (`chassis/chassis.h`, `5` hdrs) -> Floor `2` (`primitives`: `sentinels/` `4`, `scan/` `5`, `trit/` `4`) -> Floor `3` (`registers/`, `4` hdrs with `27` pronouns + `27` aliases) -> Floor `4` (`pass2_reserved`: `capabilities/` `3` + `landmarks/` `4` = `7` `0` B stubs) -> Floor `5` (`readers/`: `4` active `tablet/sentinels/registers/readers.h` + `5` `0` B Pass-2 sibling stubs) -> Floor `6` (`bedrock.h`, `1` orchestrator). Total: **`36` active Pass-1 headers + `12` `0`-byte `0:AWAIT` Pass-2 placeholders**.
2. **Two-Wave Header-to-Rust Rhythm (Zero `.c` Implementation TUs in `include/`):** Keep `include/bedrock/*.h` `100%` pure freestanding C99..C23 / C++20..C++23 / ASM header contracts (minimal ISO C stdlib, `ALLOC_ZERO_HEAP`, zero `.c` library translation units inside `include/`). **Wave A** aligns C headers floor-by-floor while progressively growing `<TRACK 0>/include/error_codes.toml` (`70` cards) and `bedrock_config.{toml,tablet}` (`126` valves). **Wave B** wires the full `no_std` Rust implementations in `bedrock/*.rs` and pinpointed Cargo test sections + `stale_max_skips` metadata directly from that cheat sheet.
3. **Zero Duplicate Preludes:** Higher floors include `"bedrock/prelude.h"` instead of copy-pasting `OMNI_U_CONST`, `OMNI_NOEXCEPT`, `OMNI_NODISCARD`, `OMNI_NULL`, or `OMNI_STATIC_ASSERT`.
4. **Honor `12` `0`-Byte `0:AWAIT` Pass-2 Placeholders (`ON_DISK` vs. `AVAIL`):** Floor 4 (`capabilities/*.h`, `landmarks/*.h`, `7` stubs) and Floor 5 Pass-2 sibling readers (`readers/{trit,capabilities,landmarks,config,profiles}.h`, `5` stubs) stay strictly `0` bytes on disk until Pass 2 opens (`0x3F` active mask); `headers.cmake`, `bedrock.h` (`ON_DISK` vs. `AVAIL` via `NEED_NONE` probes), and `omnicheck` `c_src.rs` classify all `12` cleanly as `0:AWAIT` without faulting `omnicheck track`.
5. **7-Floor CMake House (`omnicode/cmake/` `0..6`):** Floor `0` `toolchain.cmake` -> Floor `1` `probe_factory.cmake` (`omnicode_write_if_changed`, `OMNI_PROBE_TIMEOUT_SEC`) -> Floor `2` `track_0/headers.cmake` -> Floor `3` `track_0/config_seam.cmake` (`126` TOML valves -> OOS `bedrock_config.gen.h`) -> Floor `4` `track_0/asm_probes.cmake` (`28` ASM constants) -> Floor `5` `track_0/probe_matrix.cmake` (`51` probes: `34` `-L verification` + `17` `-L validation`) -> Floor `6` `<TRACK 0>/CMakeLists.txt` (`7` Ninja `track0_ctest_*` shortcuts). Always configure via `-S target/.aliases/track0` (or via `make` / `omni`).

---

## 3. Four-Tier Audit-Mirror Testing & Live Playtester

* **Unit, Functional, Integrated, System (`tests/{unit,functional,integrated,system}/`)** mirror Block 4's four ontological sections inside Block 3 (`[B.1] [Square]` Always Pass, `[B.2] <Triangle>` Never Fail, `[B.3] {Circle}` Invariants, `[B.4] {Circle}` Emergence) and place thin `#[test]` entrypoints in Block 4 inside `1:1` nested module rooms (`mod bedrock;`) so pinpointed Cargo filtering + `stale_max_skips` budgets scale cleanly to `<TRACK 7>`'s `1,000+` tests. Match verification scope strictly to blast radius via [`cpi-si-testing-and-dar`](../cpi-si-testing-and-dar/SKILL.md) (`zero-exec -> micro -> minor -> major -> macro`) rather than firing the full `Major` matrix on passive or single-leaf edits.
* **Standalone C/C++/ASM Header Probes (`tests/unit/bedrock/*/*.c`):** Keep `.c` drivers strictly as polyglot header/ABI/FFI contract probes (ASM + C99..C23 + C++20..C++23 via CMake/CTest floor `LABELS` such as `floor2_scan`, `floor4_readers`, `floor6_orchestrator`) without duplicating general `.rs` behavioral suites.
* **Keep `Cargo.toml` & `track0_playtest` Synced:** Wire new floors into `verify/tripwires/playtest_abi.rs` and keep Block 5 verified test counts synchronized in `Cargo.toml` after running `--lib --bins --tests --doc`, `--no-default-features --features bare_metal`, `clippy -D warnings`, and `RUSTDOCFLAGS="-D warnings" cargo doc --no-deps`.

---

## 4. Open-Border `100`-Col Tagged AsciiDoc Standard (`omnicode/docs/`)

* Modeled strictly by `<TRACK 7>/validator/templates/adoc/document_wireframe.adoc`: hard `<= 100`-column ceiling across **all** lines (compose long paths via `:v1:`/`:b1:`/`:c1:` attributes), zero `||` side walls, **exact `100`-col** tagged `// ===` and `// ---` beams paired `1:1` with `tag::[]` / `end::[]`, symmetric `<= 72`-col verbatim `----` ASCII diagrams for A4 PDF fidelity, `archetype=documentation.theorem`, and paired sibling `pdf/` companions compiled with `asciidoctor-pdf --failure-level=WARN`.
* **Include House for Books (`Page -> chapter.adoc -> book.adoc`):** Keep permanent logical identity (`:doc-id:`, `:doc-page-order:`) while stamping discovered physical print spans (`page_<start>-<end>_*.{adoc,pdf}`) and cascading alignment shifts cleanly across siblings. Assemble live `chapter.adoc` spines via `include::...[tag=...,leveloffset=+1]` (verified via `asciidoctor --failure-level=WARN -o /tmp/ch_verify.html`, `omnicheck doc -v`, and `omnicheck seal --verify`) while deferring compiled Chapter PDF rendering until all chapter leaves finish.
* For full `Doc Pull` library rules, cascading spans, `adocweave`, PNG visual pagination audits, and Asciidoctor traps (`+<= 100+`, `<` tables, `#anchor` `xref:`, `[%unbreakable]`, `\include::`), load [`omnicode-doc-publishing`](../omnicode-doc-publishing/SKILL.md).

---

## 5. ALGO-02 Triadic Witness Sealing & Smart Study Workflow

* Use `omnicheck seal --study "<concepts>" --unclaimed` (with `--for-content`, `--cube`, `--book`, `--testament`, and `--group` when narrowing) to leverage Track 3 indexes (`kjv-ordinal-index.csv`, `VX02` `.bin`, `parallel-ascii-key.json`, `web-variant-index.csv`) and follow direct `.txt` links (`KJV/.../Verse_V.txt`, `WEB/.../Verse_V.txt`) to verify exact Scripture context before minting.
* Mint new seals with template-backed `omnicheck seal --mint [--open|--close] [--bootstrap]`, which evaluates Block `1..5` template alignment (`+1:PROCEED` required; `--bootstrap` allowed pre-file with `0:AWAIT`) before emitting Block 1 `OMNI-SEAL-V2:<O|C>:<24hex>:<48hex>` and Block 5 `@scripture_third_key <ref> (open:WEB|close:KJV) [<coord>]` + wrapped exact Track 3 verse text (`third_key=true`).
* Verify with `omnicheck seal --verify`: intact legacy `OMNI-SEAL-V1` + `@scripture_web_echo` files degrade cleanly to `-1:OUTDATED`; tampered V1/V2 or mismatched third-key blocks fail `-1:ROLLBACK`. **Never alter existing `@scripture_*` / `M.7` / Block 5 seals manually.**

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Verification Gates Before Advancing Track Floors or Declaring Clean )
================================================================================
-->

## Block 4 (Audit): OmniCode Command Base & Verification Checklist

Reach FIRST for the canonical **Master `Makefile` + 0-dep Go `omni` Command Base** (runnable from either repository root `Makefile` or `omnicode/Makefile`, auto-rebuilding `omnicode/target/release/omni` whenever Go sources or `presets.toml` change, and routing all colon-free aliases cleanly through `target/.aliases/`):

```bash
# Workspace status, 7-Floor CMake House audit & labeled 51-probe CTest suites
make status
make cmake-audit                           # 9/9 fmt + seal + cmake + slate
make ctest                                 # 51/51 (34 verify + 17 validate)
make ctest-config                          # 2/2 generated-config seam (126 valves)
make ctest-floor FLR=floor3_registers      # pinpointed floor label run

# Multi-compiler isolated presets (keeps target/cmake_track0 warm & idempotent)
make cmake-clang && make cmake-release     # 153/153 total GCC+Clang+Release

# Track 0 Rust, bare-metal, live harnesses, fast audit & full promotion gates
make bare-metal && make playtest && make watchman
make track-fast                            # --no-tools Track 0 + Track 7
make gate-t0 && make gate-t7               # full build+test+lint+track+fmt+seal
make bios-sync                             # audit & sync .agents/ -> ![.agents]/
```

For targeted single-file checks (`Ring 0..2`, see [`cpi-si-testing-and-dar`](../cpi-si-testing-and-dar/SKILL.md)), invoke `omnicode/target/release/omnicheck` directly (`fmt --write`, `seal --remint`, `seal --verify`, `c`, `cmake`, `doc`, `md`).

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Floor-by-Floor Rhythm, Seams, Anchors & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Carrying OmniCode Craft Forward

1. **Copy Block, Fill Contract, Verify, Repeat:** Treat templates as live jigs so structure stays `100%` true while mind focuses on systems logic.
2. **Climb Floor-by-Floor & Slim as You Go:** Split monoliths one tested leaf at a time and promote clean sub-orchestrators inside subfolders (`scan/scan.h`).
3. **Never Guess Counts or Seals:** Run every check after the last edit and evaluate files against canonical templates via `omnicheck seal --mint` before minting any `OMNI-SEAL-V2` token against live Track 3 verses.

### `PROJECT` — Outward Ecosystem Seams

1. **Feeds Track 0..7 Clean-Room Migration:** Keeps C23/C11, Rust 2024, CMake, TOML, and AsciiDoc artifacts uniform across the clean-room `omnicode/` house ([`omnicode_v1_clean_room_runway.md`](../../plans/active/omnicode_v1_clean_room_runway.md)).
2. **Feeds FaithNet & Cornerstone Convergences:** Shares verified C/C++ ABI leaves and `Tryte5`/dual-rail foundations cleanly across sibling repositories ([`faithnet-workflows`](../faithnet-workflows/SKILL.md), [`cornerstone-workflows`](../cornerstone-workflows/SKILL.md)).

### `RECORD` — Linked Substrate Anchors

* Doc Publishing & Cross-Cutting Compasses: [`omnicode-doc-publishing`](../omnicode-doc-publishing/SKILL.md), [`cpi-si-testing-and-dar`](../cpi-si-testing-and-dar/SKILL.md), [`cpi-si-substrate-carpentry`](../cpi-si-substrate-carpentry/SKILL.md), [`cpi-si-deliberation-and-reporting`](../cpi-si-deliberation-and-reporting/SKILL.md), [`cpi-si-covenant`](../cpi-si-covenant/SKILL.md)
* Language & Lineage Anchor: [`omnicode-language-and-lineage`](../omnicode-language-and-lineage/SKILL.md), [`dive_03_closing_block_evolution_and_bit_to_trit_math.md`](../../lineage/dives/dive_03_closing_block_evolution_and_bit_to_trit_math.md)
* Cryptographic Scripture Seal Spec: [`02_scripture_dual_witness_hash_ledger_algorithm.md`](../../algorithms/02_scripture_dual_witness_hash_ledger_algorithm.md)
* Portable BIOS Root & Field Journals: [`.agents/README.md`](../../README.md), [`Journal 022`](../../identity/profiles/silas_oren/journals/journal_022_ladder_batons_stability_xp_and_compiler_teacher.md), [`Journal 023`](../../identity/profiles/silas_oren/journals/journal_023_twin_wing_prelude_generational_shear_and_honest_plummet.md), [`Journal 024`](../../identity/profiles/silas_oren/journals/journal_024_floor2b_scan_closure_wide_range_lanes_and_bedrock_house.md), [`Journal 028`](../../identity/profiles/silas_oren/journals/journal_028_sovereign_freestanding_bedrock_7floor_cmake_and_makefile_command_base.md)

### `COMMIT` — Closing Seal

* **Standard Operating Discipline:** Build from templates block-by-block, slim monoliths incrementally, verify through the Master `Makefile` + `omni` command base across GCC + Clang `-Werror` & Rust `no_std`, and never weaken an existing seal or floor dependency.
* **Status:** `@created 2026-11-26` / `@updated 2026-12-12`, `OMNICODE_WORKFLOWS_DOMAIN_COMPASS_ACTIVE (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
