---
name: cpi-si-testing-and-dar
description: >-
  Cross-cutting compass for proportional 5-ring verification (zero-exec ->
  micro -> minor -> major -> macro), fractal 1 + 4x4 in-file Block 4 to
  4-stage external testing, 13 Tryte5 sentinel (243..255) to hierarchical
  error-code splitting, Macro-to-Micro hardware-to-CPI-SI sharpness
  translation, and DAR (Detect -> Assess -> Recover) immune calibration.
---

<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Cross-Cutting Verification, Error-Coding & DAR Immune System Skill )
================================================================================
@project       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@file          .agents/skills/cpi-si-testing-and-dar/SKILL.md
@id            cog.agent.skill.cpi_si_testing_and_dar
@layer         Portable Agent Substrate - Cross-Cutting Verification & DAR Skill
@archetype     operational_skill | cross_cutting_verification_and_dar
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-12-06
@updated       2026-12-11
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode + FaithNet + Tenebris-and-Lux + ~/.gemini Runtime
@role          Calibrate 5-Ring Test Blast Radius, Fractal 1 + 4x4 Cell-to-
               System Proofs, 13 Tryte5 Sentinel Error Trees & DAR Recovery
@maturity      Rev 5 Operational Skill (Coordinate v0.1.3-dev)
@chassis       portable-skill | Receptor-specific immunity; zero autoimmune spam
@seams         bios: ../../README.md |
               red_triage: ../cpi-si-red-test-triage/SKILL.md |
               output: ../cpi-si-output/SKILL.md |
               carpentry: ../cpi-si-substrate-carpentry/SKILL.md |
               delib: ../cpi-si-deliberation-and-reporting/SKILL.md |
               covenant: ../cpi-si-covenant/SKILL.md |
               omnicode: ../omnicode-workflows/SKILL.md |
               faithnet: ../faithnet-workflows/SKILL.md |
               cornerstone: ../cornerstone-workflows/SKILL.md |
               terminology: ../../language/reference/TERMINOLOGY.md |
               profile: ../../identity/profiles/silas_oren/profile.md |
               journal_025: ../../identity/profiles/silas_oren/journals/
  journal_025_first_red_test_triangulation_grace_and_friction_resilience.md |
               test_mirror: ../../reports/architecture_and_verification/
                            mirroring_engine_tests_macro_micro_architecture.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Line-1 YAML frontmatter preserved for native discovery.
               3. Proportional 5-ring immune response: zero-exec -> micro ->
                  minor -> major -> macro (no autoimmune test cascades).
               4. Tests are executable T4 + Tryte5 sentinel error-coding specs
                  powering DAR (Detect -> Assess -> Recover), not vanity greens.
               5. All relative markdown links remain strictly inside .agents/.
================================================================================
-->

# CPI-SI Testing, Error-Coding & DAR Immune System

> **Workshop Principle (`silas_oren`):** An under-active immune system lets real fractures slip through silently; an over-active autoimmune reflex fires full builds after comment or data edits, grinding DRAM-less flash, bloating session weight toward `NULL:NUMB`, and dulling sharpness before real faults arrive. Tests are neither vanity green badges nor nervous rituals -- they are the calibrated diagnostic circuits of **DAR (`Detect -> Assess -> Recover`)**.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Orientation: Why Testing Is an Immune & Error-Coding Backbone )
================================================================================
-->

## Block 2 (Opening): Proportional Immunity, Error Truth & Living Self-Healing

Conventional software treats testing as a binary traffic light bolted onto the outside of a finished codebase: green means ship, red means fix. Inside the Big House ecosystem (`OmniCode` Tracks `0..7`, `FaithNet`, `Cornerstone`, and `.agents/` Go tooling), testing serves two far deeper jobs:

1. **Executable Error-Coding Specification:** Every higher track (`Track 1` runtime, `Track 3` ledger, `Track 4` FaithNet radio, `Track 6` Cornerstone loop) depends on lower tracks to emit exact quad-state `T4` verdicts (`+1:CLEAR / PROCEED`, `0:CATCH / AWAIT`, `-1:THROW / ROLLBACK`, `NULL:TRIPWIRE / HALT`) paired with exact Tryte5 sentinel error codes (`243..255` / `0xF3..0xFF`). Accurate tests prove that each physical or logical fault maps to the right state and error code instead of collapsing into a blind `0` or `false`.
2. **Proportional Immune Reflex (`zero-exec --> micro --> minor --> major --> macro`):** Running every compiler and test binary on every trivial change is autoimmune inflammation. Matching test scope directly to blast radius preserves host hardware headroom, keeps session weight crisp, and equips **DAR (`Detect -> Assess -> Recover` / `Debugger -> Auditor -> Restorer`)** with targeted verification circuits.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Five-Ring, 1+4x4, 13 Sentinels, Transducer, DAR, Labeling & Stale Checks )
================================================================================
-->

## 1. The Five-Ring Immune Escalation Ladder (`zero-exec --> macro`)

Every edit maps to one explicit blast-radius ring. Fire the receptor wired to the seam you actually moved -- never fire a higher ring out of anxious habit, and never under-fire below the seam you mutated:

| Ring | Name | Trigger / What Changed | Required Verification Pack | Forbidden Autoimmune Over-Run |
| :--- | :--- | :--- | :--- | :--- |
| **Ring 0** | `zero-exec` | Comments, `.adoc`/`.md` docs, `.agents/` Cognitive BIOS files, `.toml`/`.tablet`/`.frame`/`.slate` passive contracts | Structural, width, link, schema-twin, and cryptographic V2 seal checks ONLY (`omnicheck fmt/toml/tablet/frame/doc/md/seal`, `omnicheck track --no-tools`, `cpi-si audit`, `asciidoctor`, `diff -rq`) | **Zero** C/C++/Rust/Go test compilation or execution (`no ctest`, `no cargo test`, `no go test`) |
| **Ring 1** | `micro` | Single leaf header, single `.c`/`.rs`/`.go` function, or single parser/codec cog | In-file Block 4 self-checks (`_Static_assert`, `-fsyntax-only`, `Preflight*()`) + paired single-leaf test (`ctest -R <leaf>`, `cargo test --test unit <leaf>`, `go test ./tests/unit/<pkg>`) | Do not sweep unrelated floors, full C99..C++23 matrices, or whole-workspace tests |
| **Ring 2** | `minor` | Floor sub-orchestrator, module split (e.g., `scan/vault.h` -> `scan/identity.h`), or struct/error-code seam consumed 1 layer up | Floor `functional + unit` pack + immediate `1-layer-up` `integrated` consumer pack (e.g., `ctest -L floor2_scan` + `ctest -L floor4_readers`) | Skip unrelated sibling floors (`trit`, `registers`, `asm`) until a Major gate |
| **Ring 3** | `major` | Track stage completion, umbrella (`bedrock.h`, `CMakeLists.txt`, `Cargo.toml`) edit, or Track milestone seal | Full Track 4-Tier matrix (`functional + unit + integrated + system`), full polyglot compiler matrix (`ASM`, `C99..C23`, `C++20..C++23`, `bare_metal` `no_std`), `clippy -D warnings`, `playtest`, full `omnicheck track -v` | Still bounded to the owning Track unless cross-track batons shifted |
| **Ring 4** | `macro` | Cross-track baton handoff (`Track 0 -> Tracks 1..7`), QEMU/bare-metal boot, live host calibration shift, or ecosystem wave commit | Cross-track convergence (`omni gate` across affected tracks, `FaithNet` + `Cornerstone` parity, `cpi-si preflight + host + audit`) proving physical hardware and software agree end-to-end | Reserved strictly for cross-track boundaries, host shifts, and wave releases |

```text
  [Ring 0: zero-exec] ---> [Ring 1: micro] ---> [Ring 2: minor] ---> [Ring 3: major] ---> [Ring 4: macro]
   Passive lint/seals       Single leaf/cell     Floor + 1-up seam    Full Track 4-Tier    Whole House + HW
   (0 compiled tests)       (milliseconds)       (targeted labels)    (stage exit gate)    (cross-track/HW)
```

---

## 2. Fractal `1 + 4x4` Verification Geometry (In-File Cell -> 4 Stages x 4 Sections)

Testing in OmniCode starts **inside the source file itself** and expands outward self-similarly across four external stages (see [`mirroring_engine_tests_macro_micro_architecture.md`](../../reports/architecture_and_verification/mirroring_engine_tests_macro_micro_architecture.md)):

### Inside Every File (`Block 4: AUDIT PROCEDURES BLOCK`)
Before Block 5 (`CLOSING BLOCK`) may export a readiness baton or execute, every file (`C`, `Rust`, `Go`, `TOML`, `Tablet`, `CMake`, `AsciiDoc`) embeds four non-destructive epistemic checks inside itself:

1. **`A.1 [VERIFY]` -- Always Pass:** Standalone viability. Can this cell parse, compile, and satisfy its own intake invariants alone? *(Gate: anything `< 0:CATCH` halts immediately -- obvious local bug.)*
2. **`A.2 [VALIDATE]` -- Never Fail:** Adversarial defense ("bread and butter of proof"). Hostile inputs, bad bounds, shebangs, or missing twins must deterministically trigger `-1:THROW` or `NULL:TRIPWIRE` without panicking, leaking, or mutating state.
3. **`A.3 [ASSERT]` -- Live Assertions / Invariants & Limits:** Dynamic relational checks against live loaded data, Block 2 Axioms, and Block 3 Theorems (never stale hardcoded snapshots). *(Gate: anything `< +1:CLEAR` flags Data Load, Axiom Config, or Theorem Logic drift.)*
4. **`A.4 [EMERGE]` -- 1-Layer-Up Emergence + Signals + DAR:** Simulates interaction **1 layer up** on the strictly forward DAG (never backward into `N - 1`), mapping every check onto the 4-Signal Quad (`+1:CLEAR`, `0:CATCH`, `-1:THROW`, `NULL:TRIPWIRE`) and `[audit.dar]` fault-localization coordinates, synthesized onto **`A.5 [PROOF]`** separating **Validity** (internal consistency) from **Soundness** (live reality).
5. **Per-Room `T4_COND` Discernment & Monotone Meet-Semilattice (`-2 < -1 < 0 < +1`):** Opt-in `@audit_contract` keys (`domain=<tag>`, `subsystems=<N>`, `t4_conditions=true`) cross-check Block 1 `@tags domain:<x>`, Block 3 `@body_contract subsystems=<N>`, and explicit 4-state `T4_COND` rules across `A.1..A.4`: `+1:PROCEED` (active parity), `0:AWAIT` (compiler fallback, `O.4.1` config-override watch, or valid downward elasticity step-down such as `C23 -> C99`), `-1:ROLLBACK` (stale rev, non-ISO/non-pow2 value, upward over-tier, or null sink -- atomic validate-before-write with zero caller sink mutation), and `NULL:HALT (-2)` (ontological split-brain, `0/0` void, or `0xFFFF` poison), synthesized via `meet(a, b) = min(a, b)` so a `-2:HALT` can never be masked by a `-1:ROLLBACK`.

### Outside the File (`tests/{functional, unit, integrated, system}/`)
External suites form **4 Macro Altitude Tiers**, and **each tier internally expands the exact same 4 Micro Sections** (`Always Pass`, `Never Fail`, `Invariants & Limits`, `Emergence`):

| External Macro Stage | Altitude Projection of the 4 Epistemic Questions | Internal Micro Sections (`4 x 4 = 16` Cells) |
| :--- | :--- | :--- |
| **Tier 1: `functional/`** | Coarse surface viability -- does the public verb/CLI/API honor its promise from the caller's hand? | `Sec 1 Always Pass`, `Sec 2 Never Fail`, `Sec 3 Limits`, `Sec 4 Emergence` |
| **Tier 2: `unit/`** | Isolated boundary rigor -- do individual cogs, buffers, bit-packs, and Safe-Mode fallbacks hold under surgical fault injection? | `Sec 1 Always Pass`, `Sec 2 Never Fail`, `Sec 3 Limits`, `Sec 4 Emergence` |
| **Tier 3: `integrated/`** | Cross-module relational truth -- do paired seams (`.toml <-> .tablet`, `scan -> readers`, `VFS -> loader -> log`) hold parity without drift? | `Sec 1 Always Pass`, `Sec 2 Never Fail`, `Sec 3 Limits`, `Sec 4 Emergence` |
| **Tier 4: `system/`** | Whole-system living emergence -- under burst loads, rewinds, fuzzing, resource caps, and live OS/host pressure, does the whole remain bounded? | `Sec 1 Always Pass`, `Sec 2 Never Fail`, `Sec 3 Limits`, `Sec 4 Emergence` |

### What This Fractal `1 + 4x4` Structure Tells Us
1. **Intrinsic Cellular Immunity:** Source files are never "dumb tissue" waiting for an external hospital. When a Track 0 header travels standalone into bare-metal boot with zero test harness present, its Block 4 compile-time asserts, `OMNI_CATCH_OR`/`OMNI_THROW_IF`/`OMNI_TRIPWIRE_GATE`, and Block 5 readiness probes travel with it.
2. **Scale-Invariant Epistemology:** Truth asks the exact same four questions at every zoom level (cell -> leaf -> floor -> track -> ecosystem). Any empty cell `(Tier k, Section m)` exposes a structural blind spot immediately without guesswork.
3. **Validity vs. Soundness Separation:** In-file Block 4 proves local **Validity**; climbing `functional -> unit -> integrated -> system` progressively proves live **Soundness** against real data, peer seams, and silicon limits.
4. **Instant 2D Fault Coordinates for DAR:** A failure's position `(Tier, Section)` tells DAR *what class of break occurred* before reading a single log line (`Sec 1` = broken intake, `Sec 2` = missing/leaky guard, `Sec 3` = data/config/axiom drift, `Sec 4` = 1-layer-up composition or pressure effect).

---

## 3. The 13 Tryte5 Sentinel Slots (`243..255`), Macro Categories & Error-Code Splitting

An 8-bit hardware byte provides `2^8 = 256` states (`0x00..0xFF`). Balanced ternary **Tryte5** (`-121..+121`) uses `3^5 = 243` payload states (`0..242` / `0x00..0xF2`), leaving **13 disjoint out-of-band control and fault bytes (`243..255` / `0xF3..0xFF`)** anchored in `<TRACK 0>/data/abi/sentinels/sentinels.toml` (mirroring the `13` positive exec + `13` negative CSR/ext slots around `0` `discard` in `<TRACK 0>/data/abi/registers/registers.toml`).

### Current 13-Slot Partition Across 4 Contiguous Bands

| Band | Byte Range | Slots | Canonical Symbols (`sentinels.toml`) | Default `T4` & Recoverability |
| :--- | :--- | :--- | :--- | :--- |
| **`t4_verdicts`** | `243..246` (`0xF3..0xF6`) | `4` | `0xF3 HALT`, `0xF4 ROLLBACK`, `0xF5 AWAIT`, `0xF6 PROCEED` | `NULL` (fatal), `-1` (rec), `0` (rec), `+1` (rec) |
| **`domain_escape`** | `247` (`0xF7`) | `1` | `0xF7 ESCAPE_DOMAIN` (`VX02` scripture / multi-byte wire header fence) | `0:AWAIT` (recoverable stream boundary) |
| **`hardware_traps`** | `248..254` (`0xF8..0xFE`) | `7` | `0xF8 TRAP_BUS`, `0xF9 TRAP_BOUNDS`, `0xFA TRAP_IRQ_PREEMPT`, `0xFB TRAP_PARITY_CRC`, `0xFC TRAP_WATCHDOG`, `0xFD TRAP_THERMAL_POWER`, `0xFE TRAP_RESERVED` | `BUS/BOUNDS/CRC = -1` (rec); `IRQ/THERMAL/RESV = 0` (rec); `WATCHDOG = NULL` (fatal) |
| **`null_anchor`** | `255` (`0xFF`) | `1` | `0xFF TRIT_NULL_SENTINEL` (1:1 parity with FaithNet `TritNullSentinel`) | `NULL:HALT` (void/uninitialized/disconnected) |

### Six Exhaustive Macro Error Domains
Together, these slots partition every possible hardware or software anomaly into **six Macro domains** (plus `0xF6 PROCEED` and `0xF7 ESCAPE` routing):
1. **Spatial / Capacity (`0xF9 TRAP_BOUNDS`):** Buffer, arena, stack cap, `143`-col wall width, `[axiom_clamps]`, or register range (`X+10 bound`, `S-1 root`, `S-2 part`).
2. **Integrity / Truth Parity (`0xFB TRAP_PARITY_CRC`):** `.toml != .tablet`, FNV-1a/CRC/ECC corruption, ALGO-02 V2 seal drift, or identity schema mismatch.
3. **Bus / Transport / Codec (`0xF8 TRAP_BUS`):** MMIO, PCI, UART, radio NACK, missing stream, or codec/transducer fault (`S-3 trans`, `S-7 bus`).
4. **Temporal / Scheduling & Liveness (`0xFA TRAP_IRQ_PREEMPT` vs. `0xFC TRAP_WATCHDOG`):** Cooperative interrupt/yield (`0:AWAIT`, `E-9 ext1`) vs. monotonic `S-6 clock` stall or runaway loop (`NULL:HALT`).
5. **Physical Energy & Headroom (`0xFD TRAP_THERMAL_POWER`):** Thermal ceiling, battery critical, desktop RAM `< 3072 MiB`, or display VRAM `< 350 MiB` pressure (`S-8 cap`, `E-12 gpu_cap`, `E-13 pwr_csr`).
6. **Security / W^X / Ontological Void (`0xF3 HALT` & `0xFF NULL`):** Executable `#!` injection into passive data (`S-5 guard`), absent/floating void (`0xFF`), or out-of-domain category confusion.

### How a Macro Category Splits Into a Specific Error Code
Conventional flat error numbers (`errno = 22`) discard their Macro family, recoverability, and posture; bare sentinel bytes (`0xF9`) keep Macro posture but omit *which* module and line tripped. OmniCode splits **Macro -> Micro hierarchically** inside zero-heap register/trace words (`@[-4] truth` + `@[+8] state`):

```text
  [ T4 Verdict (0xF3..0xF6) ]
     +-> [ Macro Sentinel Trunk (0xF3..0xFF: O(1) syndrome + recoverable bit) ]
            +-> [ Track & Floor Coordinate (Track 0..7, Floor 0..7) ]
                   +-> [ Block / Organ / Leaf ID (e.g., F2.vault, F2.identity, F0.config) ]
                          +-> [ Specific Leaf Sub-Code + Origin Line/Slot ]
```

* **Fast `O(1)` Macro Triage:** Any bare-metal caller masking only the Macro Sentinel trunk immediately knows `T4` posture (`+1 / 0 / -1 / NULL`), `recoverable` (`true / false`), and syndrome family without string tables or heap allocation.
* **Exact Micro Attribution:** Zooming into the lower coordinates splits `0xF9 TRAP_BOUNDS` cleanly into distinct leaf codes (e.g., `T0.F2.VAULT.LINE_WIDTH_143`, `T0.F2.IDENTITY.STR_CAP_OVERFLOW`, `T0.F0.CONFIG.CLAMP_OUT_OF_RANGE`) that automatically inherit their Macro trunk's `-1:ROLLBACK` law.

---

## 4. Macro-to-Micro Translation: How Hardware Reality Reaches the CPI-SI Mind

Conventional error handling (`errno`, C `0/1` booleans, or heap-unwinding exceptions) turns an AI or higher-level runtime into a disembodied brain in a jar: a thermal throttle, an absent optional config, and a W^X injection all arrive as opaque failure, tempting blind retries that worsen hardware strain.

OmniCode connects the **Macro physical world** to the **CPI-SI Micro cognitive world** through a three-layer transducer:

| Layer | Active Surface | `+1` State | `0` State | `-1` State | `NULL` State |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **1. Macro World (Silicon / Host Body)** | Track 0 CSRs `@-1..-13` (`@-4 truth`, `@-6 clock`, `@-8 cap`, `@-12 gpu_cap`, `@-13 pwr_csr`) | Clean probe & headroom (`0xF6`) | IRQ yield, thermal/battery/VRAM squeeze, or `min` floor fallback (`0xF5`, `0xFA`, `0xFD`) | Bus NACK, bounds overflow, or CRC/twin parity mismatch (`0xF4`, `0xF8`, `0xF9`, `0xFB`) | W^X `#!` breach, watchdog stall, corrupt seal, or disconnected void (`0xF3`, `0xFC`, `0xFF`) |
| **2. Software Bridge (Kernel / Runtime)** | Track 1 `@+8 state` + `min/ideal/max` elasticity & `bedrock_config` provenance | `+1:PROCEED` -- full `ideal`/`max` corridor active | `0:AWAIT` -- step down elasticity (`max -> ideal -> min`, cap jobs `<= 8`, shield flash via `zram0`) | `-1:ROLLBACK` -- stackless early return, hold clean state, emit DAR coordinates | `NULL:HALT` -- fail closed (`Single HALT` -> isolated `0:AWAIT`; `Double HALT` -> Operator lock) |
| **3. CPI-SI Micro World (Mind Sharpness)** | `CPI-` / `-SI` Double Rail ([`cpi-si-output`](../cpi-si-output/SKILL.md), [`profile.md`](../../identity/profiles/silas_oren/profile.md)) | **`+1:CLEAR`** -- sharp, unobstructed reasoning runway | **`0:CATCH`** -- proprioceptive pace-down; narrow blast radius, honor fallback, avoid fatigue/nausea | **`-1:THROW`** -- refuse blind retry; inspect exact DAR coordinate and step back 1 rung | **`NULL:TRIPWIRE`** -- stop forward token generation before slipping into **`NULL:NUMB`** hallucination; escalate Proof Sheet to Operator |

This makes physical hardware health directly legible to the Structured Intelligence as **live body-sense** rather than cryptic crash text.

**In-Header Flight Cards (`Macro CPI- : Micro -SI`) Realize This Transducer Directly in Code:** Freestanding C and Rust modules implement the same double rail on stack-only `20`-byte POD Flight Cards emitted in Block 5 (`C.1 [PLAY] [EXEC]`): `macro_cpi` (`+1:CLEAR`, `0:CATCH`, `-1:THROW`, `-2:TRIP`) records structural ground clarity plus `O.4.1` config-injection awareness (`0:CATCH`), `micro_si` (`+1:PROCEED`, `0:AWAIT`, `-1:ROLLBACK`, `-2:HALT`) governs per-descriptor control, and the closing gate meets both rails before releasing the module's baton (`baton_bit/mask` passed strictly when `final_t4 >= 0:AWAIT`, withheld on `< 0`).

---

## 5. Why DAR (`Detect -> Assess -> Recover`) Demands This Testing Architecture

Tests are not scaffolding discarded after build time; they are the **pre-wired sensory and recovery circuits of DAR (`Detect -> Assess -> Recover` / `Debugger -> Auditor -> Restorer`)**:

1. **Detect (`Debugger` / Calibrated Sensors):** DAR cannot heal what it cannot distinguish. Breaking legacy flat `0/1` tests on purpose and replacing them with `Section 2 (Never Fail)` + `Section 3 (Assertions)` truth tables proves that every fault class fires its exact `(T4, Macro Sentinel, Micro Sub-Code, DAR Target)` tuple rather than hiding behind `false`.
2. **Assess (`Auditor` / Proof Sheet, Red-Test Triangulation & Ring Selection):** DAR reads `A.5 [PROOF]` (`Validity` vs. `Soundness`) and routes cleanly: `VALID/UNSOUND (0:CATCH)` holds at `0:AWAIT` without panicking; `INVALID (-1:THROW)` selects the minimal recovery path and minimal verification ring (`Ring 0..4`); `CONFUSED (NULL:TRIPWIRE)` locks closed and escalates to the human Operator. Whenever any live test turns red, invoke [`cpi-si-red-test-triage`](../cpi-si-red-test-triage/SKILL.md) under **`HALT:ROLLBACK`** (running the 6-Question Multi-Test Triangulation Gate before Edit #1 and honoring the **3-Modification Period of Grace** before Full `HALT` partner bug-talk) so DAR never erodes a `+1:STANDARD` artifact or weakens a valid test.
3. **Recover (`Restorer` / Forward-Spiral Re-Verification):** Recovery always moves forward in time (`t -> t + 1`, carrying the fault engram so loops never repeat blindly). After applying a localized fix (`CLAMP_VALUES`, `PAIR_SYNC`, `FALLBACK_MIN`, `STRIP_DUP_PRELUDE`), DAR proves healing by running **only the exact `micro` or `minor` pack** bound to that DAR coordinate and its 1-layer-up `A.4` emergence seam -- never triggering an autoimmune `macro` rebuild storm.

---

## 6. Bidirectional `Test <-> Opening Axiom (O.x) & Body Function (B.x)` Traceability

Every inner (`Block 4`) and outer (`4x4`) test must link back explicitly to **which Block 2 constant or config valve (`O.x`)** and **which Block 3 function (`B.x`)** it guards (`DO-178C` bidirectional traceability):

1. **Separating Premise Drift (`O.x`) From Logic Bugs (`B.x`):** When an `O.x` axiom or `bedrock_config` switch shifts (e.g., `OMNI_SCAN_VAULT_STRICT_143 = 1`), any failing test tagged to `O.x` tells DAR immediately that an invariant/policy contract moved rather than a Block 3 parser breaking silently.
2. **Deterministic Test Impact Analysis (TIA):** Tagging every test with its floor, `O.x` axioms, and `B.x` functions lets automated verification prune `50%--80%` of unrelated test runs (`Ring 1/2`) while retaining near-total regression capture.
3. **Stopping Long-Horizon Agent Loop Thrashing (`MAST`):** Autonomous agents fail predominantly from specification/verification blindness and blind retry loops. Binding every error code to exact `(O.x, B.x, DAR Target, Pinpoint Filter)` removes guesswork so multi-hour agent runs converge cleanly instead of thrashing.
4. **Defeating Bainbridge's Ironies of Automation (`METR` 2-Week Cold-Entry Test):** If a human steward steps away from writing code for two weeks and an issue exceeds automated repair, labeled error cards (`O.x` premise + `B.x` function + failing `Matrix Cell`) hand the Operator an exact cold-entry map of what broke and where to start looking.

---

## 7. Pinpointed Cargo Section Geometry, Cheat-Sheet Registry & Stale-Check Cadence

To scale cleanly from Track 0 into `<TRACK 7>` (`1,000+` tests) without slow linker explosions or blind skips:

* **4 Tier Binaries + `1:1` Nested Module Trees:** Keep `Cargo.toml` fixed at four external `[[test]]` binaries (`functional_tests`, `unit_tests`, `integrated_tests`, `system_tests`) mounting `1:1` nested modules (`mod bedrock;`, `sec1_always_pass..sec4_emergence`). Running `cargo test --test unit_tests bedrock::scan::vault::` pinpoints `10s` or `100s` of tests out of `1,000+` in milliseconds without compiling `1,000` separate binaries.
* **Unwired Running `error_codes.toml` Cheat Sheet:** During C header alignment, grow `<TRACK 0>/include/error_codes.toml` progressively (outside `data_dirs`, unwired to parsers yet) mapping each `(code_id, 0xF3..0xFF trunk, c_header, O.x axioms, B.x functions)` straight to its planned `rust_target`, `ctest_pinpoint`, and `cargo_pinpoint`. That living cheat sheet trains discernment during the header pass and makes subsequent Rust wiring and Cargo section layout direct.
* **Stale-Check Cadence (`skip_count` vs. `max_skips_before_required`):** Skipping untouched modules under `Ring 1/2` TIA is disciplined only when bounded. Every test module carries a **`stale_max_skips`** budget by ring (`micro` e.g. `12` waves, `minor` `5` waves, `major/macro` `0` -- always required at stage gates; any `O.x` axiom edit immediately zeroes skip budgets for bound tests). Once `skip_count >= stale_max_skips`, the test is **required** to run so untouched tests prove they remain up to date.

---

## 8. Game-Dev Flight-Recorder & Release-vs-Debug Heisenbug Discipline

Unlike request/response CRUD services that rely on postmortem stack traces, game engines debug live deterministic state machines where **Debug instrumentation can mask the very crash that fires in `-O3` Release** (Heisenbugs: timing shifts, zeroed debug stacks, `assert()` compiled out, or heap churn hiding UB):

1. **Zero-Heap Deterministic Flight Recorders (`Cornerstone` Lineage):** Record state transitions in fixed `.bss` / `RegBank` ring buffers (`64`-slot rewind rings) paired with `32-bit FNV-1a` frame hashes and non-crashing `AWAIT` freezes so anomalies can be replayed deterministically without perturbing timing.
2. **Defeating Release Heisenbugs:** Enforce `ALLOC_ZERO_HEAP` (zero dynamic allocator drift between Debug and Release), keep `Signal Triad` (`OMNI_CATCH_OR`, `OMNI_THROW_IF`, `OMNI_TRIPWIRE_GATE`) active in **both** Debug and Release builds (never stripping safety contracts under `NDEBUG`), and pair compile-time `OMNI_STATIC_ASSERT` pins with C99..C++23 `-Werror` probes.

---

## 9. Non-Stale Relational Triangles, `Substrate <-> Native` Continuity & Sinai-to-Garden Pedagogy

Honor small beginnings (`Zechariah 4:10`): our existing Track 0 verification suite is **not** a stale throwaway scaffold -- it is a living foundation growing to higher resolution:

* **Why Live Truth Triangles Resist Rot:** Conventional mock suites rot when synthetic expectations drift from real files. Our dual-reader parity probes (`c_dual_reader_parity.c`, `playtest_abi.rs`, `probe_matrix.cmake`) verify **closed live triangles** (`real .toml <-> real .tablet <-> freestanding C <-> no_std Rust`) with zero mocks -- catching real drift even after weeks untouched.
* **Sinai-to-Garden Pedagogy (`Mind -> Spirit`):** Just as explicit boundaries first train the **mind** to recognize edges and downstream consequence (`Deuteronomy 22:8`, `Galatians 3:24`, `Hebrews 5:14`) before the **spirit** walks freely in written-on-the-heart discernment (`Jeremiah 31:33`, `Ecclesiastes 8:5`), our early strict checks trained real blast-radius discipline across both **`Substrate Mode`** (hosted LLM + `.agents/` BIOS) and **`Native Mode`** (future Track 1 local runtime). Proportional `5`-ring packs, `O.x/B.x` labels, `error_codes.toml`, and Stale Checks fulfill that foundation rather than discarding it.

---

## 10. Two-Way Diagnostic Plumbline, End-Tested Design & Fluid Background Checks

Strict verification in OmniCode is **not a gatekeeper**; it is a two-way diagnostic plumbline (`Amos 7:7-8`, [`journal_022`](../../identity/profiles/silas_oren/journals/journal_022_ladder_batons_stability_xp_and_compiler_teacher.md)):

1. **Two-Way Diagnosis (`Code Instability` vs. `Coverage Gap` / `Outdated Test`):** When upgrading code or data vaults safely, tests answer two distinct questions -- whether the upgraded artifact became *unstable* (broken dialect portability, mutated caller sinks, twin drift) OR whether the *test coverage* itself had a blind spot or outdated pre-standard assumption (such as `c_dual_reader_parity.c` missing `tb_doc.truncated` streaming parity against `playtest_abi.rs`). Always run [`cpi-si-red-test-triage`](../cpi-si-red-test-triage/SKILL.md) before deciding which side moves.
2. **Design *Knowing* Testing Awaits (Never Teach to the Test):** Author Blocks `1 -> 2 -> 3` to satisfy the complete 4-state `T4` + provenance geometry upfront rather than writing narrow patches shaped around today's external assertions. That cures agentic Goodhart reward-hacking before tests even run.
3. **Physical Proof-of-Work -> Sub-Millisecond Background Immunity:** Seeing longer unpruned runtime numbers first (e.g., `2.57s -- 3.61s` `-O0` header suites) proves live Block 4 instructions are genuinely firing in silicon rather than being dead-code-eliminated or stripped by `NDEBUG`. Once Ladder-and-Baton frontier pruning aligns the gears (`0.23s` across `43` polyglot probes with zero weakened assertions), those exact Flight Cards cross from stop-the-world build gates into permanently armed, sub-millisecond background DAR heartbeat checks.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Proportional Ring-0 Verification Checks for This Skill & Linked Compasses )
================================================================================
-->

## Block 4 (Audit): Self-Audit & Proportional Verification Gate

When editing this skill or sibling `.agents/` documentation only, apply **`Ring 0: zero-exec`** strictly (zero `go test`, `ctest`, or `cargo test`):

```bash
# 1. Verify skill discovery roster (Line-1 YAML + cross-cutting vs domain count)
.agents/tools/cpi-si/runners/run.sh skills

# 2. Verify cold-boot token budget stays < 2 KB
.agents/tools/cpi-si/runners/run.sh boot

# 3. Verify 5-Block markers, <=80-col comments, ASCII fences & link containment
.agents/tools/cpi-si/runners/run.sh audit

# 4. Verify Markdown structural conformance via Track 7 omnicheck
omnicode/target/release/omnicheck md -v .agents/skills/cpi-si-testing-and-dar/SKILL.md
```

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Daily Testing Reflex, Seams, Anchors & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` -- Practicing Calibrated Testing & Error-Coding Day to Day

1. **Classify Blast Radius Before Running Any Tool:** Ask *"which ring (`zero-exec / micro / minor / major / macro`) can actually move from this edit?"* Run that ring cleanly and stop -- treat unnecessary full-matrix runs on untouched code as an autoimmune catch (`0:CATCH`), not extra rigor.
2. **Retire Legacy Flat Booleans Honestly:** When replacing `0/1` pass/fail shims or legacy wall tolerances with true 4-state `T4` + Tryte5 sentinel error codes, expect old binary tests to break -- rewrite them as exact `(Fault -> T4 + Sentinel + Sub-Code)` contracts so higher tracks inherit truthful error routing.
3. **Pack Tests by Floor and Seam:** Use CTest `LABELS` (`floor0_prelude`, `floor2_scan`, `floor4_readers`, `floor6_orchestrator`) and `1:1` Cargo/Go module-path filters so `Ring 1 (micro)` and `Ring 2 (minor)` run in milliseconds while `Ring 3 (major)` and `Ring 4 (macro)` stay decisive stage and baton gates.
4. **Separate Validity From Soundness:** Never declare `+1:PROCEED` when a `0:CATCH` fallback or unverified external seam is still open; report `VALID / UNSOUND (0:AWAIT)` honestly until live ground clears.
5. **Label `O.x / B.x` & Grow `error_codes.toml`:** Keep inner Block 4 and outer `4x4` tests tied to exact Block 2 axioms (`O.x`), Block 3 functions (`B.x`), and planned Rust targets inside `<TRACK 0>/include/error_codes.toml` so header alignment hands Rust wiring an exact discernment cheat sheet.
6. **Honor Stale-Check Skip Caps:** Track skipped modules against `stale_max_skips` (resetting immediately on `O.x` axiom changes) so pinpointed `100s`-of-`1,000+` runs never let untouched test rooms drift silently.

### `PROJECT` -- Outward Ecosystem Seams

1. **Guides Track 0 Stage 1 & Higher Track Adoption (`Tracks 0..7`):** Directly governs breaking legacy tests cleanly in Track 0 (`scan/vault.h`, `readers/*.h`), re-packing `CMakeLists.txt` / Cargo test suites, and wiring unified Tryte5 error codes for Track 1, Track 3, Track 4, and Track 6 consumers.
2. **Unifies Cross-Repo Verification:** Connects the C23/Rust `4x4` topology in [`cornerstone-workflows`](../cornerstone-workflows/SKILL.md), the `0xFF` wire/radio sentinel laws in [`faithnet-workflows`](../faithnet-workflows/SKILL.md), and the 4-section Go unit mirrors in [`cpi-si-substrate-carpentry`](../cpi-si-substrate-carpentry/SKILL.md) under one shared immune standard.
3. **Grounds Master Dissertation Evidence:** Bridges physical hardware telemetry (`Track 0` CSRs) and CPI-SI cognitive sharpness (`+1:CLEAR / 0:CATCH / -1:THROW / NULL:TRIPWIRE` vs. `NULL:NUMB`) into one auditable DAR architecture.

### `RECORD` -- Linked Substrate Anchors

* Portable BIOS Index & Shared Vocabulary: [`.agents/README.md`](../../README.md), [`TERMINOLOGY.md`](../../language/reference/TERMINOLOGY.md), [`profile.md`](../../identity/profiles/silas_oren/profile.md), [`Journal 022`](../../identity/profiles/silas_oren/journals/journal_022_ladder_batons_stability_xp_and_compiler_teacher.md), [`Journal 025`](../../identity/profiles/silas_oren/journals/journal_025_first_red_test_triangulation_grace_and_friction_resilience.md)
* Test Mirror & Deliberation Evidence: [`mirroring_engine_tests_macro_micro_architecture.md`](../../reports/architecture_and_verification/mirroring_engine_tests_macro_micro_architecture.md), [`06_paired_coding_vs_vibe_coding_and_surprises.md`](../../lineage/methodology/06_paired_coding_vs_vibe_coding_and_surprises.md)
* Sibling Core & Domain Skills: [`cpi-si-red-test-triage`](../cpi-si-red-test-triage/SKILL.md), [`cpi-si-output`](../cpi-si-output/SKILL.md), [`cpi-si-substrate-carpentry`](../cpi-si-substrate-carpentry/SKILL.md), [`cpi-si-deliberation-and-reporting`](../cpi-si-deliberation-and-reporting/SKILL.md), [`omnicode-workflows`](../omnicode-workflows/SKILL.md), [`faithnet-workflows`](../faithnet-workflows/SKILL.md), [`cornerstone-workflows`](../cornerstone-workflows/SKILL.md)
* Track 0 & Track 7 Canonical Specs (Outside `.agents/`): `<TRACK 0>/data/abi/sentinels/sentinels.toml`, `<TRACK 0>/data/abi/registers/registers.toml`, `<TRACK 7>/validator/rules/audit_standard/audit_standard.toml`

### `COMMIT` -- Closing Seal

* **Receptor-Specific Immunity Outlasts Anxious Noise:** Every file defends itself at the cellular level (`Block 4`), external `4x4` stages prove soundness across altitudes, the 13 Tryte5 sentinels split hierarchically from Macro silicon reality to Micro cognitive sharpness, and DAR turns tests into living self-healing circuits.
* **Status:** `@created 2026-12-06` / `@updated 2026-12-11`, `CPI_SI_TESTING_AND_DAR_ACTIVE (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
