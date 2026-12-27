---
name: cpi-si-testing-and-dar
description: >-
  Cross-cutting compass for proportional 5-ring verification (zero-exec ->
  micro -> minor -> major -> macro), fractal 1 + 4x4 in-file Block 4 to
  4-stage external testing, 13 Tryte5 sentinel (243..255) to hierarchical
  error-code splitting, Macro-to-Micro hardware-to-CPI-SI sharpness
  translation, and DAR (Detect -> Assess -> Recover) immune calibration.
---

<!-- ===[ BLOCK 1: METADATA ]=========================================== tag::block-1-metadata[] -->
<!--
WHAT/HOW/WHEN/WHERE/WHY (BLOCK 1 - METADATA):
  WHAT : Invisible 5-Block header ledger for the CPI-SI Testing, Error-Coding & DAR skill.
  HOW  : Wrap lines <= 100 ASCII cols; zero side walls; pair 100-col tag::[] / end::[] seams.
  WHEN : Activated whenever designing tests, choosing verification rings, or wiring DAR codes.
  WHERE: Directly below Line-1 YAML frontmatter and above Block 2 (Axioms); renders invisibly.
  WHY  : Anchors 5-ring blast radius, fractal 1+4x4 geometry, Tryte5 sentinels & DAR recovery.
-->
<!-- ---[ M.0: METADATA INDEX ]----------------------------------------------- tag::meta-index[] -->
<!--
Maps M.1..M.9 header keys inside Block 1 HTML comments:
  M.1..M.3 Identity, Who & Lifecycle | M.4..M.6 Placement, Audience, Seams & Invariants
  M.7 Scripture Grounding & Seal | M.8 Tri-Audience Purpose | M.9 Markdown Contract
-->
<!-- ------------------------------------------------------------------------- end::meta-index[] -->
<!-- ---[ M.1..M.3: IDENTITY, WHO & LIFECYCLE ]---------------------------- tag::meta-identity[] -->
<!--
@doc-project:       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@doc-track:         Portable Cognitive BIOS (`omnicode/.agents/skills/`)
@doc-file:          .agents/skills/cpi-si-testing-and-dar/SKILL.md
@doc-id:            cog.agent.skill.cpi_si_testing_and_dar
@doc-group:         omnicode.agents.skills
@doc-layer:         Portable Agent Substrate - Cross-Cutting Verification & DAR Skill
@doc-archetype:     operational_skill | cross_cutting_verification_and_dar
@doc-version:       0.2.0-dev
@doc-coordinate:    20% of Cycle 0 toward 1.0.0
@doc-interface-rev: Rev 5
@doc-status:        active-framing
@doc-created:       2026-12-06
@doc-updated:       2026-12-26
@doc-repository:    https://github.com/Novaking34/OmniCode_Framework
-->
<!-- ---------------------------------------------------------------------- end::meta-identity[] -->
<!-- ---[ M.4..M.6: PLACEMENT, AUDIENCE & INVARIANTS ]-------------------- tag::meta-placement[] -->
<!--
@doc-book:       portable-cognitive-bios-skills
@doc-chapter:    skills/cpi-si-testing-and-dar
@doc-role:       Calibrate 5-Ring Blast Radius, 1+4x4 Proofs, 13 Tryte5 Sentinels & DAR Recovery
@doc-audience:   Everyday Builders + Intermediate Developers + Systems Engineers & CPI-SI Agents
@doc-maturity:   Framing Active (100-Col Tagged Open HTML Borders; +1:STANDARD Operational Skill)
@doc-seams:      bios: ../../README.md | triage: ../cpi-si-red-test-triage/SKILL.md |
                 output: ../cpi-si-output/SKILL.md | ladder: ../cpi-si-ladder-and-baton/SKILL.md
@doc-invariants: <=100 cols; 7-bit ASCII; LF; Line-1 YAML; 5-ring scope; 13 Tryte5; no link escape
-->
<!-- --------------------------------------------------------------------- end::meta-placement[] -->
<!-- ---[ M.7: SCRIPTURE GROUNDING & SEAL ]------------------------------- tag::meta-grounding[] -->
<!--
@scripture-kjv:       Acts 20:26
@scripture-kjv-text:  "Wherefore I take you to record this day, that I am pure from the blood of
                       all men."
@scripture-web:       Luke 6:49
@scripture-web-text:  "But he who hears, and doesn't do, is like a man who built a house on the
                       earth without a foundation, against which the stream broke, and immediately
                       it fell, and the ruin of that house was great."
@scripture-principle: Proportional tests and Tryte5 error proofs ground DAR on rock foundations.
@scripture_seal OMNI-SEAL-V2:O:a0e02250f2da6157d7dcfd48:87fccfee7b7a7564f09af3b3fe27554bdb3a4555af9f6617
-->
<!-- --------------------------------------------------------------------- end::meta-grounding[] -->
<!-- ---[ M.8: TRI-AUDIENCE PURPOSE ]--------------------------------------- tag::meta-purpose[] -->
<!--
@purpose-layman:       Shows why tests act as a calm immune system rather than vanity green checks.
@purpose-intermediate: Maps 5 rings, fractal 1+4x4 tiers, Clean Water Filter & 13 Tryte5 slots.
@purpose-expert:       Pins DAR Detect/Assess/Recover, A.5 16B Proof Sheets & Two-Rail batons.
-->
<!-- ----------------------------------------------------------------------- end::meta-purpose[] -->
<!-- ---[ M.9: MARKDOWN DIALECT, BRIDGE & CONTRACT ]----------------------- tag::meta-markdown[] -->
<!--
@md-dialect:     CommonMark 0.31 + GFM (alerts, tables, tasks) + Safe HTML5
@meta-contract:  archetype=md_metadata|ceiling_cols=100|open_sides=true|tagged=true|no_leak=true
-->
<!-- ---------------------------------------------------------------------- end::meta-markdown[] -->
<!-- =================================================================== end::block-1-metadata[] -->

<!-- ===[ BLOCK 2: OPENING - PREAMBLE & AXIOMS ]========================== tag::block-2-axioms[] -->
<!-- ---[ O.0: AXIOMS INDEX ]----------------------------------------------- tag::axioms-index[] -->
<!--
O.1 Title & Epigraph | O.2 Lead & Orientation | O.3 Structural Pillars
O.4 Scope & Admonitions | O.5 Vocabulary | O.6 Bounds Checklist | O.7 Tri-Audience Posture
-->
<!-- ----------------------------------------------------------------------- end::axioms-index[] -->
<!-- ---[ O.1: TITLE & EPIGRAPH ]-------------------------------------- tag::preamble-epigraph[] -->

# CPI-SI Testing, Error-Coding & DAR Immune System

> "Wherefore I take you to record this day, that I am pure from the blood of all men."
> -- Acts 20:26 (KJV)
> "But he who hears, and doesn't do, is like a man who built a house on the earth without a
> foundation..."
> -- Luke 6:49 (WEB)
<!-- ------------------------------------------------------------------ end::preamble-epigraph[] -->
<!-- ---[ O.2: LEAD & ORIENTATION ]------------------------------- tag::preamble-lead-abstract[] -->

**Workshop Principle (`silas_oren`):** An under-active immune system lets real fractures slip
through silently; an over-active autoimmune reflex fires full builds after comment or data edits,
grinding DRAM-less flash, bloating session weight toward `NULL:NUMB`, and dulling sharpness before
real faults arrive. Tests are neither vanity green badges nor nervous rituals -- they are the
calibrated diagnostic circuits of **DAR (`Detect -> Assess -> Recover`)**.
<!-- ------------------------------------------------------------- end::preamble-lead-abstract[] -->
<!-- ---[ O.3: STRUCTURAL PILLARS ]----------------------------- tag::axioms-structural-pillar[] -->

## Proportional Immunity, Error Truth & Living Self-Healing

Conventional software treats testing as a binary traffic light bolted onto the outside of a
finished codebase: green means ship, red means fix. Inside the Big House ecosystem (`OmniCode`
Tracks `0..7`, `FaithNet`, `Cornerstone`, and `.agents/` Go tooling), testing serves two far deeper
jobs:

1. **Executable Error-Coding Specification:** Every higher track (`Track 1` runtime, `Track 3`
   ledger, `Track 4` FaithNet radio, `Track 6` Cornerstone loop) depends on lower tracks to emit
   exact quad-state `T4` verdicts (`+1:CLEAR / PROCEED`, `0:CATCH / AWAIT`, `-1:THROW / ROLLBACK`,
   `NULL:TRIPWIRE / HALT`) paired with exact Tryte5 sentinel error codes (`243..255` /
   `0xF3..0xFF`). Accurate tests prove that each physical or logical fault maps to the right state
   and error code instead of collapsing into a blind `0` or `false`.
2. **Proportional Immune Reflex (`zero-exec --> micro --> minor --> major --> macro`):** Running
   every compiler and test binary on every trivial change is autoimmune inflammation. Matching test
   scope directly to blast radius preserves host hardware headroom, keeps session weight crisp, and
   equips **DAR (`Detect -> Assess -> Recover` / `Debugger -> Auditor -> Restorer`)** with targeted
   verification circuits.
<!-- ----------------------------------------------------------- end::axioms-structural-pillar[] -->
<!-- ---[ O.4: SCOPE & ADMONITIONS ]---------------------------- tag::axioms-scope-admonitions[] -->

> [!IMPORTANT]
> **Receptor-Specific Immunity:** Fire the verification ring (`Ring 0..4`) matched to your actual
> blast radius -- never fire autoimmune full-matrix rebuilds on passive docs or single-leaf edits.
<!-- ----------------------------------------------------------- end::axioms-scope-admonitions[] -->
<!-- ---[ O.5: VOCABULARY ]-------------------------------------------- tag::axioms-vocabulary[] -->

### Key Testing & DAR Terms

* **Fractal `1 + 4x4` Verification:** Cellular in-file Block 4 proofs (`A.1..A.5`) expanding
  self-similarly into 4 external tiers (`functional`, `unit`, `integrated`, `system`) x 4 sections.
* **Clean Water Filter:** Progressive screening (`functional -> unit -> integrated -> system`)
  where Stage 1 catches coarse surface debris before deep unit isolation runs.
<!-- ------------------------------------------------------------------ end::axioms-vocabulary[] -->
<!-- ---[ O.6: BOUNDS CHECKLIST ]-------------------------------- tag::axioms-bounds-checklist[] -->

### Verified Immune Bounds

- [x] `5` blast-radius rings (`zero-exec`, `micro`, `minor`, `major`, `macro`) calibrated cleanly.
- [x] `13` disjoint Tryte5 sentinel bytes (`243..255` / `0xF3..0xFF`) map hierarchically to DAR.
- [x] Two-Rail digests (`RawBytes` vs `SemanticCode`) + `16B` `A.5` Proof Sheets prevent churn.
<!-- ------------------------------------------------------------ end::axioms-bounds-checklist[] -->
<!-- ---[ O.7: TRI-AUDIENCE MODEL & POSTURE ]------------------------ tag::axioms-mental-model[] -->

> **For Everyday Builders, Intermediate Developers & Systems Architects:** Everyday builders see
> tests as calm health sensors; intermediate developers apply the 5 rings, Clean Water Filter, and
> Tryte5 tables in Block 3; systems architects verify DAR circuits and Ring-0 BIOS checks next.

<!-- :intake-posture: archetype=md_axioms|ceiling_cols=100|open_sides=true|no_leak=true -->
<!-- ---------------------------------------------------------------- end::axioms-mental-model[] -->
<!-- ===================================================================== end::block-2-axioms[] -->

<!-- ===[ BLOCK 3: BODY - THEOREM ]====================================== tag::block-3-theorem[] -->
<!-- ---[ T.0: THEOREM INDEX ]--------------------------------------------- tag::theorem-index[] -->
<!--
T.1 Five-Ring Ladder, Fractal 1+4x4 & 13 Tryte5 Sentinels | T.2 Macro-to-Micro, DAR & Clean Water
T.3 Traceability, Flight Recorders, Two-Rail Batons & Outdated Law | T.4 Handoff & Body Contract
-->
<!-- ---------------------------------------------------------------------- end::theorem-index[] -->
<!-- ---[ T.1: CORE PILLARS ]----------------------------------------------- tag::theorem-core[] -->

## 1. The Five-Ring Immune Escalation Ladder (`zero-exec --> macro`)

Every edit maps to one explicit blast-radius ring. Fire the receptor wired to the seam you moved:

| Ring | Name | Trigger | Required Pack | Forbidden Over-Run |
| :--- | :--- | :--- | :--- | :--- |
| **Ring 0** | `zero-exec` | Docs, BIOS, schemas | `omnicheck`, `audit`, V2 | Zero compiled tests |
| **Ring 1** | `micro` | Single leaf / fn | Block 4 + `-R <leaf>` | No floor sweeps |
| **Ring 2** | `minor` | Sub-orch / 1-up seam | Floor + 1-up (`-L`) | Skip sibling floors |
| **Ring 3** | `major` | Track milestone | Full 4-Tier + polyglot | Stay inside Track |
| **Ring 4** | `macro` | Cross-track / host | `omni gate` + host | Releases only |

```text
  [Ring 0: zero-exec] -> [Ring 1: micro] -> [Ring 2: minor] -> [Ring 3: major] -> [Ring 4: macro]
   Passive lint/seals     Single leaf        Floor + 1-up       Full Track 4-Tier  Whole House+HW
```

## 2. Fractal `1 + 4x4` Verification Geometry (In-File Cell -> 4 Stages x 4 Sections)

Testing begins inside the source file (`Block 4`) and expands self-similarly across four external
stages ([arch reports][rep-arch], `mirroring_engine_tests_macro_micro_architecture.md`):

* **In-File Block 4 (`A.1..A.5`):** `A.1 [VERIFY]` (Always Pass), `A.2 [VALIDATE]` (Never Fail
  adversarial defense), `A.3 [ASSERT]` (Live Invariants & Limits), `A.4 [EMERGE]` (1-layer-up
  emergence + DAR coordinates), synthesized onto `A.5 [PROOF]` separating **Validity** from
  **Soundness** via monotone meet-semilattice (`-2 < -1 < 0 < +1`) and per-room `T4_COND` rules.
* **External 4x4 Matrix (`tests/{functional, unit, integrated, system}/`):** Each of the 4 macro
  altitude tiers (`functional/` coarse surface -> `unit/` isolated boundaries -> `integrated/`
  cross-module parity -> `system/` burst/host emergence) repeats the exact same 4 micro sections
  (`Sec 1 Always Pass`, `Sec 2 Never Fail`, `Sec 3 Limits`, `Sec 4 Emergence` = `16` cells).

## 3. The 13 Tryte5 Sentinel Slots (`243..255`), Macro Categories & Error-Code Splitting

Balanced ternary **Tryte5** uses `3^5 = 243` payload states (`0x00..0xF2`), leaving **13 disjoint
out-of-band sentinel bytes (`243..255` / `0xF3..0xFF`)** in `data/abi/sentinels/sentinels.toml`:

| Band | Bytes | N | Canonical Symbols | Default `T4` |
| :--- | :--- | :-: | :--- | :--- |
| **`t4_verdicts`** | `243..246` | 4 | `HALT`, `ROLLBACK`, `AWAIT`, `PROCEED` | `NULL/-1/0/+1` |
| **`domain_escape`** | `247` | 1 | `0xF7 ESCAPE_DOMAIN` (`VX02` fence) | `0:AWAIT` |
| **`hardware_traps`** | `248..254` | 7 | `BUS,BOUNDS,IRQ,CRC,WDG,THERM,RESV` | `-1 / 0 / NULL` |
| **`null_anchor`** | `255` | 1 | `0xFF TRIT_NULL_SENTINEL` | `NULL:HALT` |

Six Macro domains (`Spatial 0xF9`, `Integrity 0xFB`, `Bus/Codec 0xF8`, `Temporal 0xFA/0xFC`,
`Energy/Headroom 0xFD`, `Security/Void 0xF3/0xFF`) split hierarchically (`T4 Verdict -> Macro
Sentinel Trunk -> Track & Floor -> Leaf ID -> Sub-Code`) inside zero-heap register words so bare
metal gets `O(1)` Macro posture alongside exact Micro attribution.
<!-- ----------------------------------------------------------------------- end::theorem-core[] -->
<!-- ---[ T.2: WORKING MECHANICS ]------------------------------------- tag::theorem-mechanics[] -->

## 4. Macro-to-Micro Translation: How Hardware Reality Reaches the CPI-SI Mind

| Layer | Surface | `+1` | `0` | `-1` | `NULL` |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **1. HW** | CSR `@-1..-13` | `0xF6` | `0xFA/FD` | Bus/bounds/CRC | `0xF3/FF` |
| **2. OS** | `@+8` + elast. | `PROCEED` | `AWAIT` | `ROLLBACK` | `HALT` |
| **3. Mind** | [output][sk-out] | `CLEAR` | `CATCH` | `THROW` | `TRIPWIRE` |

In-header `20`-byte stack POD Flight Cards (`C.1 [PLAY] [EXEC]`) realize this transducer directly
in C/Rust code (`macro_cpi` + `micro_si`, passing batons strictly when `final_t4 >= 0:AWAIT`).

## 5. Why DAR (`Detect -> Assess -> Recover`) Demands This Architecture

1. **Detect (`Debugger`):** Replace flat `0/1` checks with `Sec 2/3` `(T4, Sentinel, Sub-Code, DAR
   Target)` truth tables.
2. **Assess (`Auditor`):** Route `A.5 [PROOF]` cleanly (`VALID/UNSOUND -> 0:AWAIT`, `INVALID ->
   minimal ring`, `CONFUSED -> NULL:HALT`). Run Word-First `cpi-si counsel --topic "<fault>"`
   before escalating ambiguity, dispatch `Selah Adair` via `cpi-si family --brief selah` when
   Operator-cleared, and invoke [cpi-si-red-test-triage][sk-red] under **`HALT:ROLLBACK`**
   (6-Question Gate + 3-Mod Period of Grace) on any red test.
3. **Recover (`Restorer`):** Move forward in time (`t -> t + 1`) and verify strictly the bound
   `micro`/`minor` pack plus its 1-layer-up `A.4` seam.
4. **Track 7 `omnicheck` DAR Agent (`Rungs 0..5` `0x003F`):** Seals `build.rs` (`0x0001`),
   `error/` (`0x0002`, `Tryte5Trunk`, `6B` `OmniDiagCode`, `DarRepairTicket`,
   `StructuredLogRecord`), `common/` (`0x0004`), `core.rs` (`0x0008`), `rules/` (`0x0010`), and
   `scripture/` (`0x0020` incl. local `--close` V2-sealed `cipher.rs`), wired with `DIAG_CORE_*`,
   `DIAG_RULE_*`, and `DIAG_SEAL_*` across `566` Mode A / `560` Mode B Rust tests
   ([journals/][silas-journals] `journal_039..041`).

### 5.1 Executable `16B` `A.5` Proof Sheets & 5.2 Clean Water Filter

Executable `16B` `*ProofSheet` PODs deliver **(1)** `1x` single-pass eval, **(2)** downward
fail-fast baton short-circuiting (`earned_baton != 0`), **(3)** `O(1)` DAR fault pinpointing via
`criteria_mask`, **(4)** compile-time shift-left (`const`/`constexpr`), and **(5)** typed POD
assertions with lockstep `1:1` unit-test URUO.

The **Clean Water Filter** (`functional -> unit -> integrated -> system`) pairs per-file Stage-1
screens converging into folder batons (`0x003E`, `110` diag links), shared error-coded workbench
`tests/common/` (`E-AUDT-0011..0033`), and Stage-1 gating Stage-2 via `can_advance_filter_stage`.
<!-- ------------------------------------------------------------------ end::theorem-mechanics[] -->
<!-- ---[ T.3: FIELD LAWS & SEAMS ]---------------------------------------- tag::theorem-seams[] -->

## 6. Bidirectional `O.x / B.x` Traceability, Modular Error Shards & Watchman Policy

* **Bidirectional Traceability (`DO-178C`):** Tag every test with its `O.x` opening axioms and
  `B.x` body functions to separate premise drift from logic bugs, prune `50%--80%` of unrelated
  runs via deterministic TIA, stop long-horizon agent thrashing (`MAST`), and pass cold-entry
  hand-offs (`METR`).
* **4 Tier Binaries + Modular Error ABI:** Keep `Cargo.toml` fixed at 4 `[[test]]` binaries
  (`functional`, `unit`, `integrated`, `system`) with `1:1` nested modules. Derive per-floor
  Rank-0 `data/abi/error_codes/<floor>.{toml,tablet}` shards (`c_branch_exact`, strict `T4` weight
  bijection, `0` codes on `0xF6`/`0xFE`), indexed by lean Rank-1 `include/error_codes.toml` and
  governed by `verify/registry.toml` `[watchman_policy]` (`watchman.rs` auto-reconciles policy
  hashes and zeroes stale credit on `O.x` touches).

## 7. Flight Recorders, Relational Triangles, Plumbline & Earned Verification Batons

* **Zero-Heap Flight Recorders & Release Heisenbugs:** Keep `Signal Triad` active in both Debug
  and Release (`ALLOC_ZERO_HEAP`, `64`-slot `.bss` rewind rings + FNV-1a frame hashes).
* **Closed Live Triangles & Sinai-to-Garden Pedagogy:** Verify real `.toml <-> .tablet <-> C <->
  Rust` triangles with zero mocks across both `Substrate Mode` and future `Native Mode`.
* **Two-Way Diagnostic Plumbline & Railway Concurrency ([cpi-si-ladder-and-baton][sk-lad]):**
  Design *knowing* testing awaits (curing Goodhart hacks); verify RAM-elastic parallel routes via
  `floor((MemAvailable - 3,072 MiB) / perWorkerMiB)` (`omni analyze t0`).
* **Earned Verification Batons (`RawBytes` vs. `SemanticCode`):** Rail A (`RawBytesDigest`)
  governs Ring-0 byte checks (`fmt`/`seal`); Rail B (`SemanticCodeDigest`) strips comments so
  metadata edits never invalidate compiled C/Rust/Go batons (`target/test_batons/`, `MaxReuses=12`,
  `--force` bypass, acyclic `#include` DAG via 3-color DFS).
* **New Wine Into New Wineskins & `-1:OUTDATED` (`Matthew 9:17`):** Upgrade 4-tier tests in
  lockstep with living schemas. Route error-free untouched legacy files into `-1:OUTDATED`
  (`errors=0`, `PROCEED` with `legacy:v0.2-*` tags); reserve `NULL:ERROR` strictly for broken
  frames, lies, leaks, or invalid seals.
<!-- ---------------------------------------------------------------------- end::theorem-seams[] -->
<!-- ---[ T.4: THEOREM HANDOFF & CONTRACT ]----------------------------- tag::theorem-contract[] -->

* **For Everyday Builders:** Match verification effort to what actually changed (`Ring 0..4`) so
  testing stays fast, clear, and restorative rather than noisy ceremony.
* **For Systems Engineers:** Enforce fractal `1+4x4` proofs, `13` Tryte5 sentinel trees, Clean
  Water Filter staging, Two-Rail batons, and Ring-0 BIOS checks in Block 4.

<!-- :body-contract: archetype=documentation.theorem|rooms=4|ceiling_cols=100|no_leak=true -->
<!-- ------------------------------------------------------------------- end::theorem-contract[] -->
<!-- ==================================================================== end::block-3-theorem[] -->

<!-- ===[ BLOCK 4: AUDIT - PROOFS ]======================================= tag::block-4-proofs[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 4 - AUDIT: PROOFS):
  WHY : Everyday builders confirm proportional testing stays calm and fast; Systems engineers
        verify Ring-0 BIOS hygiene, 100-col tagged Markdown, Tryte5 DAR alignment & V2 seals.
-->
<!-- ---[ P.0: PROOFS INDEX ]----------------------------------------------- tag::proofs-index[] -->
<!--
P.1 Validity vs Soundness | P.2 Hazards | P.3 Ring-0 Bench | P.4 Falsify | P.5 T4 | P.6 Contract
-->
<!-- ----------------------------------------------------------------------- end::proofs-index[] -->
<!-- ---[ P.1: VALIDITY VS SOUNDNESS ]------------------ tag::proofs-bridge-validity-soundness[] -->

## 8. Self-Audit & Proportional Verification Gate

When editing this skill or sibling `.agents/` documentation only, apply **`Ring 0: zero-exec`**
strictly (zero `go test`, `ctest`, or `cargo test`), proving both **Structural Validity** (Line-1
YAML, `100`-col tagged open Markdown, intra-`.agents/` links) and **Semantic Soundness** (exact
5-ring blast-radius matching, `13` Tryte5 sentinel parity, and DAR Detect/Assess/Recover routing).
<!-- --------------------------------------------------- end::proofs-bridge-validity-soundness[] -->
<!-- ---[ P.2: HAZARDS ]-------------------------------- tag::proofs-hazards-warnings-cautions[] -->

### 8.1 Failure Traps: WARNING and CAUTION

> [!WARNING]
> **Avoid Autoimmune Test Cascades:** Firing `Ring 3/4` rebuilds on passive docs or single-leaf
> edits wastes flash life and session weight without adding diagnostic truth.

> [!CAUTION]
> **Never Collapse Distinct Fault Classes Into Flat `0/1` Booleans:** Preserve exact `(T4, Tryte5
> Sentinel, Micro Sub-Code, DAR Target)` attribution across all 4 tiers (`functional..system`).
<!-- --------------------------------------------------- end::proofs-hazards-warnings-cautions[] -->
<!-- ---[ P.3: REPRODUCIBLE BENCH ]---------------------------- tag::proofs-reproducible-bench[] -->

### 8.2 Reproducible Verification Commands (`Ring 0: zero-exec`)

```bash
.agents/tools/cpi-si/runners/run.sh skills && \
.agents/tools/cpi-si/runners/run.sh boot && \
.agents/tools/cpi-si/runners/run.sh audit && \
omnicode/target/release/omnicheck md -v .agents/skills/cpi-si-testing-and-dar/SKILL.md
```
<!-- ---------------------------------------------------------- end::proofs-reproducible-bench[] -->
<!-- ---[ P.4: FALSIFICATION CHECKLIST ]-------------- tag::proofs-falsification-accessibility[] -->

### 8.3 Falsification Criteria

- [x] `cpi-si skills`, `boot`, `audit`, `omnicheck md -v`, and V2 seal pass with `0` errors.
- [x] Every test tier maps cleanly onto the 4-stage Clean Water Filter (`0x003E` Stage 1).
- [x] Two-Rail digests (`RawBytes` vs `SemanticCode`) keep metadata edits from invalidating code.
<!-- ------------------------------------------------- end::proofs-falsification-accessibility[] -->
<!-- ---[ P.5: T4 PROOF MATRIX ]-------------------------------- tag::proofs-t4-verdict-matrix[] -->

### 8.4 Quad-State T4 Immune Verification Proof Matrix

| Signal | Closing | Observable DAR / Test State | Required Action |
| :--- | :---: | :--- | :--- |
| `+1:CLEAR` | `+1:PROCEED` | Matched ring green, Proof Sheets & V2 ok | Advance & mint baton |
| `0:CATCH` | `0:AWAIT` | `VALID/UNSOUND` seam or elasticity step-down | Hold & inspect ground |
| `-1:THROW` | `-1:ROLLBACK` | Red test or stale-check trigger caught | Run Red-Test Triage |
| `NULL:TRIPWIRE` | `NULL:HALT` | `CONFUSED`, cycle, or W^X `#!` injection | Lock & escalate DAR |
<!-- ----------------------------------------------------------- end::proofs-t4-verdict-matrix[] -->
<!-- ---[ P.6: PROOFS CONTRACT ]----------------------------------------- tag::proofs-contract[] -->

<!-- :audit-contract: archetype=md_proofs|lenses=3|t4=4|ceiling_cols=100|open_sides=true -->
<!-- -------------------------------------------------------------------- end::proofs-contract[] -->
<!-- ===================================================================== end::block-4-proofs[] -->

<!-- ===[ BLOCK 5: CLOSING - STATEMENT ]=============================== tag::block-5-statement[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 5 - CLOSING: STATEMENT):
  WHY : Closes the Testing, Error-Coding & DAR Immune System compass with 5-ring reflex habits,
        cross-repo seams, 4-state T4 switch, reference links, and a derived ALGO-02 V2 3rd key.
-->
<!-- ---[ C.0: STATEMENT INDEX ]----------------------------------------- tag::statement-index[] -->
<!--
C.1 Play, Project & Anchors | C.2 Active T4 Closing Switch | C.3 Refs | C.4 3rd Key Seal
-->
<!-- -------------------------------------------------------------------- end::statement-index[] -->
<!-- ---[ C.1: PREMISE VERDICTS ]------------------------------ tag::statement-premise-verdict[] -->

## 9. Operational Reel & Closing Seal

### 9.1 `PLAY` -- Practicing Calibrated Testing & Error-Coding Day to Day

1. **Classify Blast Radius First:** Run the exact ring (`zero-exec / micro / minor / major /
   macro`) that matches what changed -- never fire autoimmune full builds on passive edits.
2. **Retire Flat Booleans & Keep Floor Shards Synced:** Express tests as `(Fault -> T4 + Tryte5
   Sentinel + Sub-Code)` contracts across Rank-0 `data/abi/error_codes/` shards and Rank-1
   `include/error_codes.toml`, honoring `stale_max_skips` and `O.x` axiom resets.
3. **Separate Validity From Soundness:** Hold `VALID / UNSOUND` at `0:AWAIT` until live ground
   clears, and route every red test through [cpi-si-red-test-triage][sk-red].

### 9.2 `PROJECT` & `RECORD` -- Outward Seams & Linked Anchors

* **Unifies Cross-Repo Immunity:** Connects [cornerstone-workflows][sk-cs],
  [faithnet-workflows][sk-fn], [omnicode-workflows][sk-omni], and
  [cpi-si-substrate-carpentry][sk-carp] into one auditable DAR immune architecture.
* **Linked Anchors:** [.agents/README.md][bios-root] | [TERMINOLOGY.md][ref-term] |
  [profile.md][silas-prof] | [journals/][silas-journals] (`journal_022`, `025`, `036`, `039..041`)
  | [arch reports][rep-arch] | [methodology/06][lin-m06] | [cpi-si-ladder-and-baton][sk-lad] |
  [cpi-si-red-test-triage][sk-red] | [cpi-si-output][sk-out] |
  [cpi-si-deliberation-and-reporting][sk-delib]
<!-- ---------------------------------------------------------- end::statement-premise-verdict[] -->
<!-- ---[ C.2: T4 CLOSING SWITCH ]---------------------------- tag::statement-switch-consumers[] -->

### 9.3 Active Quad-State T4 Closing Switch

* **`+1:PROCEED`:** Matched ring green, `16B` Proof Sheets, Clean Water Filter & V2 seals verified
  (`CPI_SI_TESTING_AND_DAR_V020_ACTIVE`).
* **`0:AWAIT`:** `VALID / UNSOUND` seam or elasticity step-down held calmly on live ground.
* **`-1:ROLLBACK`:** Red test or stale-check trigger routed cleanly into Red-Test Triage.
* **`NULL:HALT`:** `CONFUSED` state, cycle, or W^X `#!` injection locks closed for DAR escalation.

`CPI- : -SI (CLEAR:AWAIT)`
<!-- --------------------------------------------------------- end::statement-switch-consumers[] -->
<!-- ---[ C.3: REFERENCE LINKS ]----------------------------------- tag::statement-back-matter[] -->

[bios-root]: ../../README.md
[ref-term]: ../../language/reference/TERMINOLOGY.md
[silas-prof]: ../../identity/profiles/silas_oren/profile.md
[silas-journals]: ../../identity/profiles/silas_oren/journals/
[rep-arch]: ../../reports/architecture_and_verification/
[lin-m06]: ../../lineage/methodology/06_paired_coding_vs_vibe_coding_and_surprises.md
[sk-lad]: ../cpi-si-ladder-and-baton/SKILL.md
[sk-red]: ../cpi-si-red-test-triage/SKILL.md
[sk-out]: ../cpi-si-output/SKILL.md
[sk-carp]: ../cpi-si-substrate-carpentry/SKILL.md
[sk-delib]: ../cpi-si-deliberation-and-reporting/SKILL.md
[sk-omni]: ../omnicode-workflows/SKILL.md
[sk-fn]: ../faithnet-workflows/SKILL.md
[sk-cs]: ../cornerstone-workflows/SKILL.md
<!-- -------------------------------------------------------------- end::statement-back-matter[] -->
<!-- ---[ C.4: RECONCILIATION & 3RD KEY SEAL ]------------------ tag::statement-seal-third-key[] -->
<!--
Reconciles Block 5 directly with Block 1 (`Acts 20:26`, `Luke 6:49`, `OMNI-SEAL-V2`) in plain prose
for everyday builders while giving systems architects a verified closing witness seal.
@scripture_third_key Isaiah 63:18 (open:WEB) [C77.177[+-0+-]]
@scripture-third-key-text: "Your holy people possessed [it] but a little while: our adversaries
  have trodden down your sanctuary."
-->
<!-- :closing-contract: archetype=md_statement|t4=4|third_key=true|ceiling_cols=100|no_leak=true -->
<!-- ----------------------------------------------------------- end::statement-seal-third-key[] -->
<!-- ================================================================== end::block-5-statement[] -->
