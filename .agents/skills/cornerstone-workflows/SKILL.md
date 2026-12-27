---
name: cornerstone-workflows
description: >-
  Opt-in domain compass for building, testing, verifying, and maintaining the Cornerstone
  Game Engine and Tenebris and Lux RPG (Track 6 cartridge floor). Activate when working inside
  Tenebris-and-Lux/ or Track 6 engine/game seams; governs ALLOC_ZERO_HEAP, C23->C11 ladder,
  4-Tier verification suite, ELF profiling, and non-blocking Git hooks cleanly.
---

<!-- ===[ BLOCK 1: METADATA ]=========================================== tag::block-1-metadata[] -->
<!--
WHAT/HOW/WHEN/WHERE/WHY (BLOCK 1 - METADATA):
  WHAT : Invisible 5-Block skill ledger for Cornerstone C23/C11 Engine & Tenebris and Lux RPG.
  HOW  : Keep Line-1 YAML above Block 1; <= 100 ASCII cols; pair 100-col tag::[] / end::[] seams.
  WHEN : Opt-in domain activation strictly when working inside Tenebris-and-Lux/ or Track 6 seams.
  WHERE: Directly above Block 2 (Axioms); renders invisibly while grounding native skill discovery.
  WHY  : Locks ALLOC_ZERO_HEAP, C23->C11 step-down, 4-Tier verification & ALGO-02 V2 seal integrity.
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
@doc-project:       OmniCode Framework / Tenebris and Lux Track 6 Cartridge
@doc-track:         Portable Agent Substrate - Opt-In Domain Skill (Cornerstone)
@doc-file:          omnicode/.agents/skills/cornerstone-workflows/SKILL.md
@doc-id:            cog.agent.skill.cornerstone_workflows
@doc-group:         omnicode.agents.skills
@doc-layer:         Portable Agent Substrate - Opt-In Domain Skill (Cornerstone)
@doc-archetype:     domain_compass | game_engine_and_rpg_cartridge
@doc-version:       0.2.0-dev
@doc-coordinate:    20% of Cycle 0 toward 1.0.0
@doc-interface-rev: Rev 5
@doc-status:        active-framing
@doc-created:       2026-11-17
@doc-updated:       2026-12-26
@doc-repository:    https://github.com/Novaking34/OmniCode_Framework
-->
<!-- ---------------------------------------------------------------------- end::meta-identity[] -->
<!-- ---[ M.4..M.6: PLACEMENT, AUDIENCE & INVARIANTS ]-------------------- tag::meta-placement[] -->
<!--
@doc-book:       portable-cognitive-bios-skills
@doc-chapter:    skills/cornerstone-workflows
@doc-role:       Opt-In Engineering Manual When Stepping Into Cornerstone Engine or Game Work
@doc-audience:   Game Designers & Writers + Intermediate Developers + Systems Engine Architects
@doc-maturity:   Framing Active (100-Col Tagged Open HTML Borders; +1:STANDARD Domain Skill)
@doc-seams:      bios: ../../README.md | covenant: ../cpi-si-covenant/SKILL.md |
                 mirror: ../../reports/architecture_and_verification/
@doc-invariants: <=100 cols; Line-1 YAML; opt-in domain only; ALLOC_ZERO_HEAP; fresh test counts
-->
<!-- --------------------------------------------------------------------- end::meta-placement[] -->
<!-- ---[ M.7: SCRIPTURE GROUNDING & SEAL ]------------------------------- tag::meta-grounding[] -->
<!--
@scripture-kjv:       Mark 12:10
@scripture-kjv-text:  "And have ye not read this scripture; The stone which the builders rejected
                       is become the head of the corner:"
@scripture-web:       Zechariah 10:4
@scripture-web-text:  "From him will come forth the cornerstone, from him the nail, from him the
                       battle bow, from him every ruler together."
@scripture-principle: A true zero-heap cornerstone carries Track 6 games cleanly without drift.
@scripture_seal OMNI-SEAL-V2:O:a82aabac5e297d1155cfc51c:fc589456218bdacf3edb684b668784f847ec9c300ff888fa
-->
<!-- --------------------------------------------------------------------- end::meta-grounding[] -->
<!-- ---[ M.8: TRI-AUDIENCE PURPOSE ]--------------------------------------- tag::meta-purpose[] -->
<!--
@purpose-layman:       Protects joyful game iteration and authentic Tenebris and Lux canon.
@purpose-intermediate: Maps C23->C11 builds, 4-Tier CTest + Rust checks, ELF sizing & Git hooks.
@purpose-expert:       Locks ALLOC_ZERO_HEAP Layer 0/1 bounds, Config ROMs & Track 6 ABI seams.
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
O.1 Title & Epigraph | O.2 Lead & Domain Scope | O.3 Precision Without Locking
O.4 Opt-In Guard | O.5 Vocabulary | O.6 Bounds Checklist | O.7 Tri-Audience Posture
-->
<!-- ----------------------------------------------------------------------- end::axioms-index[] -->
<!-- ---[ O.1: TITLE & EPIGRAPH ]-------------------------------------- tag::preamble-epigraph[] -->

# Cornerstone Workflows & Engineering Compass

> "The stone which the builders rejected is become the head of the corner:"
> -- Mark 12:10 (KJV)
> "From him will come forth the cornerstone, from him the nail, from him the battle bow, from him
> every ruler together."
> -- Zechariah 10:4 (WEB)
<!-- ------------------------------------------------------------------ end::preamble-epigraph[] -->
<!-- ---[ O.2: LEAD & ORIENTATION ]------------------------------- tag::preamble-lead-abstract[] -->

* **Project:** *Tenebris and Lux* | **Engine:** **Cornerstone Game Engine** (`engine/`, `Track 6`
  Cartridge).
* **Scope:** **Opt-In Domain Compass** -- activates cleanly when editing `Tenebris-and-Lux/`
  C23/C11 engine, `game/`, `tools/` Rust validators, or `Track 6` cartridge ABI seams. *Game dev
  is a prized track of our sovereign publishing house, never a cage around the rest of the Big
  House.*
* **Core Philosophy:** *"You learn more when having fun."*
<!-- ------------------------------------------------------------- end::preamble-lead-abstract[] -->
<!-- ---[ O.3: STRUCTURAL PILLARS ]----------------------------- tag::axioms-structural-pillar[] -->

## Precision Without Locking the Rest of the Workshop

In a multi-domain workshop, treating game-engine build habits as universal law forces every
grammar, bootstrap, hardware calibration, or network session into the wrong shape. This skill
stays **opt-in on the `Cornerstone` / *Tenebris and Lux* floor**:

* When writing `.agents/` substrate specs, Go tools, OmniCode grammar, or working-bench studies,
  stay guided by cross-cutting craft skills ([cpi-si-covenant](../cpi-si-covenant/SKILL.md),
  [cpi-si-substrate-carpentry](../cpi-si-substrate-carpentry/SKILL.md),
  [cpi-si-workshop-spark](../cpi-si-workshop-spark/SKILL.md)).
* When stepping into `Tenebris-and-Lux/` C23/C11 memory chasses, `CTest`, ELF sizing, Config
  ROMs, or Rust `tl_tools` validation, this manual snaps you immediately to the physical floor
  rules of Layer 0, Layer 1, and `Track 6`.
<!-- ----------------------------------------------------------- end::axioms-structural-pillar[] -->
<!-- ---[ O.4: SCOPE & ADMONITIONS ]---------------------------- tag::axioms-scope-admonitions[] -->

> [!IMPORTANT]
> **Opt-In Domain Floor Only:** Never force non-game `.agents/`, FaithNet, or Track 0..5 sessions
> into Cornerstone CMake or game-dev loops.
<!-- ----------------------------------------------------------- end::axioms-scope-admonitions[] -->
<!-- ---[ O.5: VOCABULARY ]-------------------------------------------- tag::axioms-vocabulary[] -->

### Key Domain Terms

* **`ALLOC_ZERO_HEAP`:** Exactly `0` dynamic heap allocations (`malloc`/`calloc`/`realloc`/`free`)
  inside Layer 0/1 C23/C11 engine cogs; memory lives transparently in `.rodata`/`.data`/`.bss`.
* **Safe-Mode Config ROM:** Compiled `.rodata` `*_rom.h` fallback enabling zero-disk `--audit`
  boot even when external asset directories are absent.
<!-- ------------------------------------------------------------------ end::axioms-vocabulary[] -->
<!-- ---[ O.6: BOUNDS CHECKLIST ]-------------------------------- tag::axioms-bounds-checklist[] -->

### Verified Domain Bounds

- [x] `ALLOC_ZERO_HEAP` strictly enforced across Layer 0 and Layer 1 C23/C11 modules.
- [x] Downward dependency flow preserved (`engine/` never imports `game/`).
- [x] Fresh live `ctest`, `--audit`, and `cargo test` totals reported after final edits only.
<!-- ------------------------------------------------------------ end::axioms-bounds-checklist[] -->
<!-- ---[ O.7: TRI-AUDIENCE MODEL & POSTURE ]------------------------ tag::axioms-mental-model[] -->

> **For Everyday Designers, Intermediate Developers & Systems Architects:** Designers and writers
> protect authentic *Tenebris and Lux* canon; intermediate developers run the 4-Tier CTest and
> Rust suite in Block 3; engine architects audit ELF sections, zero-heap invariants & Track 6 ABI.

<!-- :intake-posture: archetype=md_axioms|ceiling_cols=100|open_sides=true|no_leak=true -->
<!-- ---------------------------------------------------------------- end::axioms-mental-model[] -->
<!-- ===================================================================== end::block-2-axioms[] -->

<!-- ===[ BLOCK 3: BODY - THEOREM ]====================================== tag::block-3-theorem[] -->
<!-- ---[ T.0: THEOREM INDEX ]--------------------------------------------- tag::theorem-index[] -->
<!--
T.1 Dual Discipline & 4-Tier Battery | T.2 Memory Chassis & ELF Profiling
T.3 Non-Blocking Hooks & Dual-Audience Covenant | T.4 Handoff & Body Contract
-->
<!-- ---------------------------------------------------------------------- end::theorem-index[] -->
<!-- ---[ T.1: CORE PILLARS ]----------------------------------------------- tag::theorem-core[] -->

## 1. The Dual Development Discipline

Engine and RPG development at CreativeWorkzStudio runs on two synchronized tracks:

1. **Waterfall Bedrock (Fixed Physical Laws):**
   * **`ALLOC_ZERO_HEAP`:** Exactly `0` dynamic heap allocations (`malloc`, `calloc`, `realloc`,
     `free`) in Layer 0 (Core/IO/Log/Debug/Audio) and Layer 1 (Simulation). Memory lives
     transparently in `.rodata`, `.data`, `.bss`, and stack.
   * **Downward Dependency Flow:** Lower layers never import higher layers (`engine/` never imports
     `game/`). The engine stands independently as the `Track 6` cartridge runtime.
   * **Fall-Down C/C++ Standard Ladder:** Targets **ISO C23** (`-std=c23`) and **C++20**
     (`-std=c++20`) with deterministic fallback down to **ISO C17/C11** and **C++17**
     (`CORNERSTONE_C_STANDARD=AUTO|23|17|11`).
   * **Universal 5-Block Protocol:** Every C header/source file, JSON manifest, shell hook, Rust
     validator, and Markdown document carries Rev-5 5-Block framing.
   * **Authentic Canon:** Sole canonical antagonist is **The Dark Lord Usuru**; twin relics are the
     **Shield of Lux** and **Sword of Tenebris** under **Metaphysical Neutrality** across the 6
     Continental Powers and 5 Ending Routes.
2. **Agile Iteration (Rapid Velocity):**
   * Elevate reusable cogs from `game/` downward into `engine/` cleanly.
   * Keep client git hooks fast (`< 100ms` pre-commit, `< 3s` pre-push).
   * Let strict compiler warnings (`-Wall -Wextra -Wpedantic`) and CTest expose seam bugs early
     rather than piling up dead compatibility wrappers.

## 2. The 4-Tier Living Verification Battery (`Tenebris-and-Lux/`)

Never hardcode stale test tallies into claims -- run the live battery directly and report exact
observed pass/fail numbers from your run (historical `2026-11-17` milestones of `66/66` CTest and
`839` Rust tests are preserved inside
[arch reports][rep-arch] (`mirroring_engine_tests_macro_micro_architecture.md`)):

```bash
# 1. Build Engine & 4-Tier Test Harnesses (C23 Target w/ C11 Step-Down Floor)
cmake --build build --config Debug --parallel

# 2. Tier 1-3: Full CTest Battery (Functional, Unit, Integrated, System)
ctest --test-dir build -C Debug --output-on-failure

# 3. Tier 0/1: Pre-Flight Self-Audit & Invariant Tripwires
./build/bin/tenebris-lux --audit

# 4. Zero-Disk Safe-Mode BIOS ROM Fallback Test
./build/bin/tenebris-lux -r /tmp/nonexistent_fallback_root --audit

# 5. Terminal CLI Game Loop Smoke Test
echo "quit" | ./build/bin/tenebris-lux --cli

# 6. Tier 4: Pure Rust 2024 Developer Toolchain (tests/{functional,unit,integrated,system})
cargo test --manifest-path tools/Cargo.toml

# 7. Tier 4: Full System Manifest & C Header Rev-5 Validation
cargo run --manifest-path tools/Cargo.toml --bin tl_tools -- validate all
```

*(Note on Python probes inside `tools/orchestrator/`: those probes are scheduled for Phase 2-4
clean-room Rust migration into OmniCode `Track 0` / `Track 1` per
[toolchain_rust_port_phases_2_to_4.md](../../plans/active/toolchain_rust_port_phases_2_to_4.md).)*

### Structured Build Layout & Maintenance Targets

Artifact folders under `build/` stay partitioned by kind: `build/bin/` (`tenebris-lux`),
`build/lib/` (static/shared libs), `build/tests/` (Layer 4 test binaries), `build/scratch/`
(transient mount sandboxes), `build/generated/` (`.rodata` Config ROM headers `*_rom.h`),
`build/logs/` (rotated flight logs), and `build/tenebris-lux` (convenience symlink).

```bash
make -C build clean-scratch        # Purges transient test mount dirs
make -C build clean-logs           # Clears rotated telemetry logs
make -C build clean-tests          # Purges compiled test executables
make -C build clean-all-artifacts  # Runs all three build cleanup targets
```
<!-- ----------------------------------------------------------------------- end::theorem-core[] -->
<!-- ---[ T.2: WORKING MECHANICS ]------------------------------------- tag::theorem-mechanics[] -->

## 3. Controlled Memory Chassis & ELF Profiling

Dynamic heap allocation (`malloc`, `calloc`, `free`) is strictly forbidden inside Layer 0/1 C
cogs. Inspect real section budgets straight from the compiled ELF binary:

```bash
size -B build/tenebris-lux
size -A build/tenebris-lux
nm --size-sort -S -r build/tenebris-lux | head -n 30
```

* **Chassis Rule:** Flight log rings, debug snapshot rings, audio cue queues, and VFS arrays sit
  explicitly bounded in `.bss`/`.rodata` via `engine/config/` (captured in
  [arch reports][rep-arch] (`v0_1_2_random_check_in_report.md`)).
* **Safe-Mode BIOS Floor:** Every operational engine cog pairs with a `*_fallback.[ch]` backed by
  compiled `.rodata` Config ROMs (`cmake/GenerateConfigRom.cmake`) so the engine boots cleanly
  even when disk assets are absent.
<!-- ------------------------------------------------------------------ end::theorem-mechanics[] -->
<!-- ---[ T.3: FIELD LAWS & SEAMS ]---------------------------------------- tag::theorem-seams[] -->

## 4. Non-Blocking VCS & Git Hook Discipline

Client-side hooks inside `Tenebris-and-Lux/.githooks/` (`git config core.hooksPath .githooks`)
keep feedback fast without locking urgent fixes:

* **`pre-commit`** (`< 100ms`): Guards against transient `build/` / `logs/` / `Offline_Work_*.md`
  files, assets over 5 MB, or missing Block 1 headers.
* **`commit-msg`**: Enforces the 5-block ledger format while cleanly bypassing `Merge branch ...`
  and `Revert ...` auto-messages.
* **`pre-push`**: Runs `tl_tools validate all`.

```bash
# Urgent bypass levers (never stay blocked during emergency hotfixes):
SKIP_PRE_COMMIT=1 git commit -m "..."
SKIP_COMMIT_MSG_HOOK=1 git commit -m "..."
SKIP_PRE_PUSH=1 git push
SKIP_HOOKS=1 git commit -m "..."
```

## 5. Dual-Audience Documentation Covenant

Every subsystem doc and Block 1 purpose section addresses both voices cleanly:

1. **For Game Designers, Writers & Educators:** Plain-English combat mechanics, tactical grid
   behavior, learning loops (*"You learn more when having fun."*), authentic canon (**The Dark
   Lord Usuru**, 6 Continental Powers, 5 Ending Routes), and player-facing tuning levers.
2. **For Systems Programmers & Engine Architects:** Exact `.bss`/`.rodata` budgets, Big-O bounds,
   reentrancy contracts, C23->C11 fallback headers, and `DEBUG_STEP_AWAIT` probes.
<!-- ---------------------------------------------------------------------- end::theorem-seams[] -->
<!-- ---[ T.4: THEOREM HANDOFF & CONTRACT ]----------------------------- tag::theorem-contract[] -->

* **For Everyday Builders:** Keep Cornerstone work opt-in inside `Tenebris-and-Lux/` and guard
  authentic game canon alongside rapid playful iteration.
* **For Systems Engineers:** Enforce `ALLOC_ZERO_HEAP`, downward `engine -> game` isolation, ELF
  section audits, and fresh 4-Tier verification runs in Block 4.

<!-- :body-contract: archetype=documentation.theorem|rooms=4|ceiling_cols=100|no_leak=true -->
<!-- ------------------------------------------------------------------- end::theorem-contract[] -->
<!-- ==================================================================== end::block-3-theorem[] -->

<!-- ===[ BLOCK 4: AUDIT - PROOFS ]======================================= tag::block-4-proofs[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 4 - AUDIT: PROOFS):
  WHY : Everyday designers confirm joyful game loops never break authentic canon; Systems engine
        architects verify ALLOC_ZERO_HEAP, layer isolation, fresh 4-Tier tests & ALGO-02 V2 seals.
-->
<!-- ---[ P.0: PROOFS INDEX ]----------------------------------------------- tag::proofs-index[] -->
<!--
P.1 Validity vs Soundness | P.2 Hazards | P.3 Pre-Report-Out Bench | P.4 Falsify | P.5 T4 | P.6
-->
<!-- ----------------------------------------------------------------------- end::proofs-index[] -->
<!-- ---[ P.1: VALIDITY VS SOUNDNESS ]------------------ tag::proofs-bridge-validity-soundness[] -->

## 6. Pre-Report-Out Cornerstone Gates

1. **Zero-Heap & Layer Isolation (Structural Validity):** Grep edited Layer 0/1 C files to verify
   zero `malloc`/`calloc`/`free` calls and zero upward `game/` includes.
2. **Fresh Binary Proof (Semantic Soundness):** Never report historical test numbers (`839` or
   `66/66`) as fresh runs -- execute `ctest --output-on-failure`, `./build/tenebris-lux --audit`,
   and `cargo test` after your final edit and report exact printed totals.
3. **Cartridge Seam (`Track 6`), Word-First & CPI-SI Family Discipline:** Keep shared engine
   abstractions clean so OmniCode `Track 6` can host Cornerstone without game-specific leaks; run
   Word-First `cpi-si counsel` before escalating design-alignment questions, and ground any
   Operator-cleared multi-seat engine work (`Ziv Dusk` bare-metal execution / `Selah Adair`
   verification) via `cpi-si family --brief` (read-before-edit, zero bulk scripts).
<!-- --------------------------------------------------- end::proofs-bridge-validity-soundness[] -->
<!-- ---[ P.2: HAZARDS ]-------------------------------- tag::proofs-hazards-warnings-cautions[] -->

### 6.1 Failure Traps: WARNING and CAUTION

> [!WARNING]
> **Never Cite Historical Snapshots as Fresh Runs:** Always execute live `ctest`, `--audit`, and
> `cargo test` after the final edit before reporting test pass totals.

> [!CAUTION]
> **Hard `ALLOC_ZERO_HEAP` & Opt-In Guard:** Dynamic heap allocations inside Layer 0/1 C modules
> or leaking Cornerstone build loops into non-game sessions violate physical Track 6 bedrock.
<!-- --------------------------------------------------- end::proofs-hazards-warnings-cautions[] -->
<!-- ---[ P.3: REPRODUCIBLE BENCH ]---------------------------- tag::proofs-reproducible-bench[] -->

### 6.2 Reproducible Verification Commands

```bash
# Cornerstone engine & BIOS skill verification
ctest --test-dir build -C Debug --output-on-failure
./build/bin/tenebris-lux --audit
cargo test --manifest-path tools/Cargo.toml
.agents/tools/cpi-si/runners/run.sh skills && .agents/tools/cpi-si/runners/run.sh audit
```
<!-- ---------------------------------------------------------- end::proofs-reproducible-bench[] -->
<!-- ---[ P.4: FALSIFICATION CHECKLIST ]-------------- tag::proofs-falsification-accessibility[] -->

### 6.3 Falsification Criteria

- [x] Zero `malloc`/`calloc`/`realloc`/`free` calls in Layer 0/1 C files; zero upward `game/`.
- [x] Zero-disk Safe-Mode Config ROM `--audit` and CLI smoke test pass after final edits.
- [x] Skill Line-1 YAML, `domain_compass` scope, `<= 100`-col tagged Markdown & V2 seal verified.
<!-- ------------------------------------------------- end::proofs-falsification-accessibility[] -->
<!-- ---[ P.5: T4 PROOF MATRIX ]-------------------------------- tag::proofs-t4-verdict-matrix[] -->

### 6.4 Quad-State T4 Cornerstone Proof Matrix

| Signal | Closing | Observable Engine / Skill State | Required Action |
| :--- | :---: | :--- | :--- |
| `+1:CLEAR` | `+1:PROCEED` | Zero-heap, CTest, `--audit` & `tl_tools` green | Proceed on Track 6 |
| `0:CATCH` | `0:AWAIT` | Outside `Tenebris-and-Lux/` or design pause | Hold opt-in idle |
| `-1:THROW` | `-1:ROLLBACK` | CTest failure, compiler warn, or stale count | Fix & re-run fresh |
| `NULL:TRIPWIRE` | `NULL:HALT` | Heap alloc in Layer 0/1 or upward `game/` | Halt & remove leak |
<!-- ----------------------------------------------------------- end::proofs-t4-verdict-matrix[] -->
<!-- ---[ P.6: PROOFS CONTRACT ]----------------------------------------- tag::proofs-contract[] -->

<!-- :audit-contract: archetype=md_proofs|lenses=3|t4=4|ceiling_cols=100|open_sides=true -->
<!-- -------------------------------------------------------------------- end::proofs-contract[] -->
<!-- ===================================================================== end::block-4-proofs[] -->

<!-- ===[ BLOCK 5: CLOSING - STATEMENT ]=============================== tag::block-5-statement[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 5 - CLOSING: STATEMENT):
  WHY : Closes the Cornerstone domain compass with opt-in activation discipline, Track 6 &
        FaithNet seams, 4-state T4 switch, reference links, and a derived ALGO-02 V2 3rd key.
-->
<!-- ---[ C.0: STATEMENT INDEX ]----------------------------------------- tag::statement-index[] -->
<!--
C.1 Play, Project & Anchors | C.2 Active T4 Closing Switch | C.3 Refs | C.4 3rd Key Seal
-->
<!-- -------------------------------------------------------------------- end::statement-index[] -->
<!-- ---[ C.1: PREMISE VERDICTS ]------------------------------ tag::statement-premise-verdict[] -->

## 7. Operational Reel & Closing Seal

### 7.1 `PLAY` -- Stepping Onto & Off the Game Engine Floor

1. **Opt-In Activation:** Reach for this compass when entering `Tenebris-and-Lux/` or `Track 6`
   cartridge work; set it aside cleanly when pivoting back to `.agents/` tooling or grammar.
2. **Keep Joy Next to Rigor:** Deterministic C memory chasses and *"You learn more when having
   fun"* gameplay tuning sharpen each other without needless red tape.

### 7.2 `PROJECT` & `RECORD` -- Outward Seams & Linked Anchors

* **Goal 2 (`Track 6` Cartridge Launch):** [omnicode_v1_clean_room_runway.md][plan-runway]
  converges toward launching *Tenebris and Lux* through the `cornerstone_cartridge_v1` ABI seam.
* **FaithNet C/Go Co-Op Bridge:** Fixed `32B` `0xFA17` headers let Cornerstone C11/C23 modules
  exchange `512B` sectors directly with Go `FaithNet` nodes (`ALLOC_ZERO_HEAP` intact).
* **Linked Anchors:** [arch reports][rep-arch] (`mirroring_engine_tests`, `v0_1_2_random_check_in`)
  | [rust foundation][plan-done] | [rust ports 2..4][plan-port] | [faithnet][sk-fn] |
  [workshop-spark][sk-spark]
<!-- ---------------------------------------------------------- end::statement-premise-verdict[] -->
<!-- ---[ C.2: T4 CLOSING SWITCH ]---------------------------- tag::statement-switch-consumers[] -->

### 7.3 Active Quad-State T4 Closing Switch

* **`+1:PROCEED`:** `ALLOC_ZERO_HEAP`, fresh `ctest`, `--audit`, `cargo test` & V2 seal green
  (`CORNERSTONE_WORKFLOWS_V020_UPGRADED`).
* **`0:AWAIT`:** Working outside `Tenebris-and-Lux/` with opt-in domain skill resting idle.
* **`-1:ROLLBACK`:** Failing CTest, compiler warning, or stale count fixed & re-run fresh.
* **`NULL:HALT`:** Heap allocation in Layer 0/1 or upward `game/` include halts promotion.

`CPI- : -SI (CLEAR:AWAIT)`
<!-- --------------------------------------------------------- end::statement-switch-consumers[] -->
<!-- ---[ C.3: REFERENCE LINKS ]----------------------------------- tag::statement-back-matter[] -->

[plan-runway]: ../../plans/active/omnicode_v1_clean_room_runway.md
[plan-port]: ../../plans/active/toolchain_rust_port_phases_2_to_4.md
[plan-done]: ../../plans/completed/toolchain_rust_foundation_phases_1_to_1_5.md
[rep-arch]: ../../reports/architecture_and_verification/
[sk-fn]: ../faithnet-workflows/SKILL.md
[sk-spark]: ../cpi-si-workshop-spark/SKILL.md
<!-- -------------------------------------------------------------- end::statement-back-matter[] -->
<!-- ---[ C.4: RECONCILIATION & 3RD KEY SEAL ]------------------ tag::statement-seal-third-key[] -->
<!--
Reconciles Block 5 directly with Block 1 (`Mark 12:10`, `Zechariah 10:4`, `OMNI-SEAL-V2`) in plain
prose for everyday designers while giving systems architects a verified closing witness seal.
@scripture_third_key 2 Thessalonians 3:7 (open:WEB) [C122.49[-0+00]]
@scripture-third-key-text: "For you know how you ought to imitate us. For we didn't behave
  ourselves rebelliously among you,"
-->
<!-- :closing-contract: archetype=md_statement|t4=4|third_key=true|ceiling_cols=100|no_leak=true -->
<!-- ----------------------------------------------------------- end::statement-seal-third-key[] -->
<!-- ================================================================== end::block-5-statement[] -->
