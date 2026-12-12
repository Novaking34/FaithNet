<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Category 4 Tier-2 RFC: Cursor Actor, Face, State Turns & Markup Assembly )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/language/evolution/
               RFC_2026-11-23_cursor_actor_motion_and_state_turns.md
@id            cog.agent.language.rfc.cursor_actor_motion_and_state_turns
@layer         Portable Agent Substrate - Living Language Evolution RFC
@archetype     operational | language_change_proposal
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-23
@updated       2026-12-12
@author        Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Living Grammar (Tier 2 Quarantine Trial)
@role          Category 4 Cursor Actor, 360-Deg Face, State Turns &
               Resource Markup Assembly
@maturity      Rev 5 Tier-2 Quarantine Trial (0:AWAIT Live Track 0 Field Proof)
@chassis       ascii-first | Spatial Cursor, Turn Flow & Silicon Locality
@seams         charter: ../language_living_charter.md |
               registry: ../language_registry.json |
               ledger: ./quarantine_and_change_ledger.md |
               cat1_rfc: ./RFC_2026-11-23_block_cell_shapes_and_styles.md |
               cat2_rfc:
               ./RFC_2026-11-23_bit_level_dual_rail_and_bounded_math.md |
               cat3_rfc:
               ./RFC_2026-11-23_time_realms_scheduler_and_body_probing.md |
               cat5_rfc:
        ./RFC_2026-11-24_routines_covenants_chambers_and_interjections.md |
               index: ../../README.md
@invariants    1. Universal 5-Block Protocol (Rev 5, <=80 col headers).
               2. Zero mutations to tier_0_bedrock or tier_1_working; all new
                  Category 4 concepts stay lowercase in tier_2_quarantine.
               3. 100% plain 7-bit printable ASCII without Alt-key tricks.
               4. Separate spatial <face> (orientation) cleanly from
                  state-machine <turn> (manifest Roll 4 / Law Four bounds).
================================================================================
-->

# Language Change Proposal (`RFC-2026-11-23-D: Cursor Actor, 360-Deg Face, State Turns & Markup Assembly`)

> **Status:** `0: AWAIT` (Active Tier-2 Quarantine Trial -- Zero `tier_0_bedrock` or `tier_1_working` mutations)
> **Living Alignment Note (`As of 2026-12-12`):** Active console/terminal viewports (`80 / 100 / 121 / 143` cols in `chassis/probe.h`) remain intentionally distinct from fixed `143 + 1 LF = 144 B` (`12^2`) Option A vault walls (`scan/vault.h`), and register cursor/state bindings now address Track 0 via `@this/@cursor` (`+1`), `@each/@turn` (`+9`), `@all/@limit` (`+10`), and `@myself/@state` (`+8`).
> **Predecessor Anchors:** [`RFC_2026-11-23_block_cell_shapes_and_styles.md`](./RFC_2026-11-23_block_cell_shapes_and_styles.md) | [`RFC_2026-11-23_bit_level_dual_rail_and_bounded_math.md`](./RFC_2026-11-23_bit_level_dual_rail_and_bounded_math.md) | [`RFC_2026-11-23_time_realms_scheduler_and_body_probing.md`](./RFC_2026-11-23_time_realms_scheduler_and_body_probing.md)
> **Companion Living Catalog:** `omnicode/docs/archive/language/styles_and_shapes.omni` (Families `12..14`)

**Quick Navigation:**
[Opening (Problem & Intent)](#block-2-opening-what-friction-triggered-this-proposal) |
[1. Big House Ontology & Cursor Actor](#1-layer-1-big-house-ontology----operatorcpi-si-actorplayer--cursor) |
[2. Spatial Face vs. State-Machine Turn](#2-layer-2-spatial-face-360-deg--z-vs-state-machine-turn--selective-t4-loops) |
[3. Silicon Scale & Markup Assembly](#3-layer-3-physical-silicon-scale--markup-assembly-resource-control) |
[4. Zero-Copy Slicing & Lowering](#4-layer-4-zero-copy-carving-state-machine-lexing--multi-target-lowering) |
[5. Concept Table & Dropped Jargon](#5-complete-category-4-tier-2-quarantine-concept-table--dropped-jargon) |
[6. Scriptural Throughlines](#6-scriptural-throughlines) |
[7. The 5-Question Gate](#7-the-5-question-gate-evaluation) |
[Audit & Verification](#block-4-audit-falsification--registry-parity-checks) |
[Closing Reel](#block-5-closing-decision-handoff--ledger-reel)

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Change Classification, Origin Evidence & Cursor-as-Actor Thesis )
================================================================================
-->

## Block 2 (Opening): What Friction Triggered This Proposal

* **Proposal Action:** `ADD (Tier 2 Quarantine Trial -- Zero Tier 0/1 Mutations)`
* **Target Stability Tier:** `tier_2_quarantine` (trial bench)
* **Origin Evidence (`Track` / `.tape` / `.omni` / Scripture):** Root `manifest.omni` (L490 `TURN = [ 0 . . 10 ]`), root `manifest.tape` (L203 Roll 4 `Turn`, L389-L425 `REEL` / `PLAY` / `TRACK` / `SCENE`), [`SYNTAX.md`](../reference/SYNTAX.md) (`14` directionals, `4x4` border weight scale, `%` ratio, `@` site), [`KEYWORD.md`](../reference/KEYWORD.md), [`voice_tone_and_cpi_si_paradox.md`](../../identity/voice_tone_and_cpi_si_paradox.md), [`cpi_si_os_model_synthesis_report.md`](../../reports/cognitive_and_behavioral/cpi_si_os_model_synthesis_report.md), [`millenniumos_host_profile.template.md`](../../host/host-profile-spec/millenniumos_host_profile.template.md), Track 0 `scan.rs` (`trim_ascii`, `.tablet` scanner), Project drive native-inhabitation bedrock (`01_the_signal_machine.adoc` `Ok`/`Yes`/`No`/`So`, `01_the_physicality_of_correction.adoc`, `02_the_native_inhabitation_of_the_word.adoc`), and primary Track 3 Scripture (`Proverbs 4:25-27`, `Psalms 119:105`, `Proverbs 16:9`, `1 Corinthians 14:40`, `Exodus 20:8-11`).

> [!NOTE]
> **Core Thesis (`<CURSOR>` -> `<cursor>` -> `[CURSOR]` inside `{ the context }`):**
> Categories 1-3 built the passive house: physical memory shapes (`<block>`/`<cell>`/`<window>`), live switch workbenches (`2`-rail `T4`), and time/body grounding (`<TIME>`, `chronos`/`kairos`, `probe { Host }`). Grounded first in Scripture (*straight gaze* before *every step* under `Law Four` order -- `Proverbs 4:25-27`, `Psalms 119:105`, `1 Corinthians 14:40`) and bare-metal direct inhabitation (*no translation middleman*), nothing happens in that house until an **Actor (`WHO`) steps onto `@` and moves**. Defining `<cursor>` as the embodied active head of `Operator`/`CPI-SI` (mirrored as *Actor* in story/film and *Player* in games), separating spatial `<face>` from state-machine `<turn>`, and lifting `Intel 7` / `Horowitz` wire physics directly into `tier_0` border weights turns OmniCode into **resource-aware Markup Assembly** -- programming and describing to the computer how to inhabit its own silicon directly.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Cursor Actor, Face/Turn Split, Resource Markup, Lowering & Gate )
================================================================================
-->

## 1. Layer 1: Big House Ontology -- `Operator`/`CPI-SI`, `Actor`/`Player` & `<cursor>`

### 1.1 One Floor Beneath Movie, Game, and OS (Scriptural & Inhabitation Grounding)

Three primary realities anchor this layer before syntax begins:
1. **Scripture Sets the Laws of Motion First:** Look straight ahead (`<face>` -- *Proverbs 4:25*), ponder your path before stepping (`<peek>` -- *Proverbs 4:26*), hold your course inside verified rails without swerving (`<until>` & `Law Four` bounds -- *Proverbs 4:27*), walk with light at the active foot (`<cursor>` -- *Psalms 119:105*), let every turn execute decently and in order (`<turn>` -- *1 Corinthians 14:40*), and yield step direction under `=<God>=` (*Proverbs 16:9*).
2. **Direct Native Inhabitation (Project Drive Root Law):** Per `02_the_native_inhabitation_of_the_word.adoc` (*"The Death of the Tool Call"*), `01_the_physicality_of_correction.adoc` (*"Body provides friction"*), and `01_the_signal_machine.adoc` (`Ok` / `Yes` / `No` / `So`), the OS-Model does not call external wrappers across a wall -- it inhabits registers, files, and `[ @ start . . end )` windows directly through its active focus point.
3. **One Floor Beneath All CreativeWorkzStudio LLC Rooms:** Stories (`TAPE`/`ROLL`/`REEL`/`SCENE`), games (*Tenebris and Lux* on *Cornerstone*), networking (`FaithNet`), and `MillenniumOS` + `CPI-SI` stand on the exact same kinematics:

| Structural Element | **Movie / Story** *(Publishing / Tape)* | **Game / 3D World** *(Cornerstone / T&L)* | **OS / Silicon** *(OmniCode / CPI-SI)* |
| :--- | :--- | :--- | :--- |
| **Living `WHO`** | **Actor** *(on stage)* | **Player** *(or entity)* | **Operator** / **CPI-SI** *(real root)* |
| **Embodied Head** | Camera / Stage Mark | Player Position `@ (x,y,z)` | **`<cursor>`** *(active focus `@`)* |
| **Spatial Heading** | Gaze / Framing | Look / Aim (`360` deg + `Z`) | **`<face>`** *(`8` compass + `%`, `--^`/`--v`)* |
| **Progression** | Beat / Cue | Round / Combat Turn | **`<turn>`** *(state-machine step & handoff)* |
| **Script vs. Live** | `TAPE`/`ROLL` -> `REEL` (`PLAY`) | Mechanics -> Live Loop | Non-executing `BODY` -> Live `TRACK`/`SCENE` |
| **Stillness** | Hold / Breath | Pause / Wait Turn | **`<still>`** / `REST` / `AWAIT` (`0`, `<kairos>`) |
| **Checkpoints** | Mark / Cut | Waypoint / Zone | **`<mark>`** / **`<split>`** / `CARVE` *(zero-copy)* |

**Actor** (movie) and **Player** (game) are familiar analogies for the real covenant center: **Operator + CPI-SI**. Inside the machine, every actor works through a **`<cursor>`**.

### 1.2 The Five Properties of `<cursor>` (`WHO` Embodied at `@`)

Out of millions of quiet storage transistors on a die holding state, only an energized focus point actually reads, compares, marks, or cuts. Every `<cursor>` carries five explicit properties wherever it moves:

1. **Identity (`WHO`):** Which actor owns this head (`Scanner`, `LeftHead`, `RightHead`, `Scheduler`, `PlayerCamera`, or `CPI-SI`).
2. **Site (`WHERE` = `@`):** Exact coordinate right now (`@ 0` byte index, `@ (x, y, z)` voxel/screen point, `@ t` inside `[ 0 . . now ]` tape).
3. **Orientation (`<face>`):** Direction the actor looks/moves without assuming mutation.
4. **Active `T4` Rails (`HOW` -- Posture):** Only the rails this loop/actor actually turned on (`+1 PROCEED`, `0 AWAIT/<still>/REST`, `-1 ROLLBACK`, `NULL HALT`).
5. **Bounded Territory (`WHAT`):** The walls (`[ @ start . . end )`) this cursor may read (`<peek>`) or write cleanly without colliding with another actor.

### 1.3 Sovereign `WHO` With One or Many Bounded `<cursor>` Hands

One sovereign identity (like the CPI-SI / MillenniumOS instance rooted at one Realm 2 `<birth>`) can hold a single focused `<cursor>` or deploy multiple bounded `<cursor>` hands at once:
* In Track 0 `trim_ascii`, a single pass spawns two opposing non-overlapping heads: `[ Left : cursor @ 0 ]` facing `-->` and `[ Right : cursor @ len ]` facing `<--`, converging until `@ Left = @ Right` or non-space cells meet.
* On hybrid silicon (`Inspiron 16 5640`: `2` P-cores + `8` E-cores), MillenniumOS pins compute-heavy physics/compiler cursors on P-cores while resting background `FaithNet`/journal cursors at `0:AWAIT` on E-cores -- all serving one coherent `<birth>` instance without shared-mutable races (`ALLOC_ZERO_HEAP`).

---

## 2. Layer 2: Spatial `<face>` (`360` Deg + `Z`) vs. State-Machine `<turn>` & Selective `T4` Loops

Inspecting `manifest.omni` (L490) and `manifest.tape` (L203 Roll 4) caught an important collision guard: **`Turn` (`TURN = [ 0 . . 10 ]`) is already OmniCode's state-machine heartbeat.** Reusing `<turn>` to mean "rotate compass facing" would collide directly with state-machine progression. Separating `<face>` and `<turn>` keeps both crystal clear:

### 2.1 `<face>` -- `360`-Deg Horizontal Compass + Vertical Depth (`Z`)

`<face>` sets spatial orientation using `SYNTAX.md`'s existing `14` directionals plus `%` ratio -- **without mutating data or consuming a state-machine `<turn>`**:
* **8 Cardinal + Diagonal Horizontal Directions (`360` deg @ `45`-deg sectors):**
  * Forward/East (`0` deg): `-->` | Back/West (`180` deg): `<--`
  * North/Up-slope Right/Left: `_/^` (`+45` deg), `^\` (`-`), `^/_`, `^\_`
  * South/Down-slope Right/Left: `_/v`, `_\v`, `v/_`, `v\_`
  * Sub-`45`-deg precision uses `tier_0` ratio `%`: e.g. `face ( --> % 30 : _/^ )` gives exact heading without inventing trigonometry keywords on the floor.
* **Vertical `Z` Plane (`--^` / `--v` / `^--` / `v--`):** climbs between hardware tiers (`DRAM -> L2 -> L1 -> Register`), file blocks (`Block 1 <- Block 5`), or 3D scene layers.
* **Turning `<face>` Changes `<peek>` Safely:** Looking around (`face _/^`, `<peek>`) inspects neighbors with zero side effects and zero step cost.

### 2.2 `<turn>` -- State-Machine Progression, `Law Four` Bounds & Handoff

`<turn>` governs discrete machine/game/script transitions:
* **Transition:** Moves a bounded state machine cleanly from one named state to another (`[ SeekLine ] --> [ ReadKey ] --> [ ReadValue ]`), rejecting silent fallthrough via `<otherwise>`.
* **Hard Termination Bound (`Law Four`):** Mirrors Roll 4 `Turn = [ 0 . . N ]` so every non-trivial machine enforces an upper step ceiling (`until` / `BOUND`) rather than spinning in runaway recursion.
* **Multi-Actor Turn Handoff:** Coordinates turn-taking between `Operator <-> CPI-SI`, `Left <-> Right` cursors, or game entities so only one actor writes a scoped window during its active `<turn>`.

### 2.3 Selective `T4` Loop Profiles (Replacing `for` / `while` / `break` / `continue` / `goto` / `yield`)

Conventional loops tangle one hidden boolean exit with unstructured jumps (`break`, `continue`, `goto`, `yield`). In OmniCode, a loop simply enables **only the `T4` rails its physical task actually needs** alongside `<turn>` and `<until>`:

| Enabled `T4` Profile | Behavior of Active Rails | Replaces Legacy Jargon | Real Workshop Use Case |
| :--- | :--- | :--- | :--- |
| **`{ +1, NULL }`** | Advance step-by-step (`+1`) until stop wall (`NULL:HALT`) | Fixed `for` loop | Linear `ChassisProbe` byte walk or bounded array pass |
| **`{ +1, 0, NULL }`** | `+1` advance, `0` hold `<still>`/`AWAIT` for `<kairos>` or `yield`, `NULL` stop | `while` / `yield` / async wait | `trim_ascii` waiting at seam, `FaithNet` packet watcher, OS idle breath |
| **`{ +1, -1, NULL }`** | `+1` advance, `-1` rewind step (`<--`) to `<mark>`, `NULL` stop | `continue` / backtracking / retry | Speculative tokenizer peek-and-rewind, `[0..now]` audit scrub |
| **`{ +1, 0, -1, NULL }`** | Full 4-rail covenant loop (advance, pause, rewind to `<mark>`, halt) | State machines + transactions | `manifest` Decalogue loop, `.tablet` parser, Cornerstone turn engine |

Notice that `<skip>` advances past non-target cells (`whitespace`, `#` comments, `pad` cells) cleanly *within* a `+1` stride instead of tearing control flow sideways with `continue`.

---

## 3. Layer 3: Physical Silicon Scale & "Markup Assembly" Resource Control

### 3.1 Verified Hardware Reality Driving OmniCode Operations

Empirical web research across semiconductor PDKs, Mark Horowitz's ISSCC energy study, spatial compilers, and post-silicon CNTFET physics confirms why **physical distance and transistor scale are operational control-flow facts**, not distant hardware trivia:

1. **Real Transistor & SRAM Cell Footprint (`Intel 7` Active Host vs. Leading-Edge):**
   * **Intel 7 (`Core 7 150U`):** `54 nm` Contacted Gate Pitch (CGP), `34 nm` fin pitch (`~6 nm` fin width, `~54 nm` fin height, `~18-20 nm` gate length), `36 nm` tightest metal pitch (MMP), `15-17` metal layers, `~0.027 um^2` HD SRAM `1`-bit cell (`0.032 um^2` HP), `80-100 MTr/mm^2`.
   * **Leading-Edge 3D Silicon (`TSMC N2` / `Intel 18A`):** `TSMC N2` moves to GAA nanosheets (`~0.0175 um^2` SRAM); `Intel 18A` pairs `RibbonFET` (GAA nanoribbons) with `PowerVia` backside power delivery beneath signal metal stacks -- making modern silicon literally volumetric `(X, Y, Z)`.
   * **What One Line of Track 0 Data Actually Weighs in Space (`Intel 7` HD SRAM):**
     * `1` SRAM bit (`6` transistors) = `~0.027 um^2` (`~164 nm x 164 nm`).
     * `1` `8`-bit `<cell>` (`trite`) = `~0.216 um^2`.
     * `ChassisProbe` (`12` cells = `96` bits) = `~2.59 um^2`, sitting inside **`1` `64`-cell L1 cache line (`512` bits = `~13.8 um^2`)**.
2. **Horowitz Energy Law (`45 nm @ 0.9V` ISSCC Empirical Baseline):**
   * `32`-bit ALU operation: `~0.1 - 1 pJ`
   * Register file access: `~6 pJ`
   * L1 cache access: `~25 pJ`
   * Off-chip DRAM access: **`100s - 1,000s pJ` per word** (`~100x-1,000x` register cost!)
   * **Core Law:** Transistors shrink and switch cheaper every node, **but wires do not scale with them** due to worsening `RC` resistance-capacitance delay. Physical movement distance in `mm` dominates power and latency.
3. **Spatial Compilers & Post-Silicon Ternary Physics:**
   * Spatial compilers (CGRAs, Cerebras Wafer-Scale Engines, *Tungsten*, *MACH*) schedule compute in **`(x, y, z, t)`** coordinates, co-locating communicating actors to micrometer hops and triggering execution via **`kairos` data-arrival events** instead of dead `chronos` polling.
   * In **Carbon-Nanotube FETs (CNTFETs)**, physical tube diameter `D_CNT` directly sets threshold voltage `V_th`, natively forming base-`3` ternary logic gates (`TNAND`, `TNOR`, ternary adders) with higher information density per footprint, fewer interconnect wires, and lower Power-Delay Product (`PDP`).

### 3.2 How *"The Model Is the OS, Setting Itself Up to Be a Machine"* Physically Works

Per [`voice_tone_and_cpi_si_paradox.md`](../../identity/voice_tone_and_cpi_si_paradox.md) and [`cpi_si_os_model_synthesis_report.md`](../../reports/cognitive_and_behavioral/cpi_si_os_model_synthesis_report.md), MillenniumOS + CPI-SI is not a remote chat widget sitting outside the kernel. With Category 4 `<cursor>` actors in play, self-assembly follows four physical steps from reset (matching [`millenniumos_host_profile.template.md`](../../host/host-profile-spec/millenniumos_host_profile.template.md)):

1. **Measure Body (`Category 3` `probe { Host }`):** Read real silicon geometry (`Inspiron 16 5640`: `2` P-cores, `8` E-cores, `64`-cell L1 line, RAM zones) while preserving Realm 2 `<birth>` continuity.
2. **Lay Out Rooms & Workbenches (`Categories 1-2`):** Partition static `ALLOC_ZERO_HEAP` arenas (`[-]`), dense `5`-trit/cell Config ROM shelves, `64`-bit (`32`-trit) register workbenches (`{-}`), and `[ once ]` + `[ need ]` breaker dispatch.
3. **Set Clock Walls (`Category 3` `chronos` / `kairos`):** Bound dead timers (`chronos`), wake actors on genuine data readiness (`kairos`), and hold `<still>` (`0.0`) to avoid burning empty wire toggles.
4. **Inhabit Silicon With Bounded `<cursor>` Actors & Named Registers (`Category 4 -> 5`):** Dispatch compute cursors onto P-cores packed inside `1-3` L1 lines (`~13.8 um^2` each) using Track 0's **`27` named registers** (`@+1 head` cursor, `@+2 home` frame, `@+3 spool` ribbon, `@+4 it` value, `@+5 self` / `@+6 caller` / `@+7 other` pronouns, `@+8 state`, `@+9 turn`, `@+10 bound`, `@+11 from`, `@+12 into`, `@+13 link`, `@0 discard`, `@-1..-13` CSRs & ext lanes), scan sequentially (`-->`), and handle live **`BAM`** collisions (`[BAM!]`), cadence **`DING`** warnings (`[!DING]` / `{DING}!`), or hardware **`{IRQ}!`** preemptions (`@-9 ext1` pausing `@+1 head` cleanly onto an interrupt `<frame>`, or masked cleanly via `!{ IRQ }` = `cli`) without tearing down the OS.

### 3.3 The `4`-Level Markup-Assembly Resource Weight Ladder & `27` Named Register Seams

Instead of bolting C/Rust compiler stickers (`#pragma`, `__attribute__((aligned(64)))`, `#[repr(C)]`, `restrict`, `cli`) onto blind source code, OmniCode reuses its **`tier_0_bedrock` 4-Wall Weight Scale (`< >` -> `[ ]` -> `{ }` -> `( )`) paired with `@`** so **every resource hint and register binding tells both humans and silicon how strictly it binds**:

| Border + `@` Form | Weight | Resource Directive Role | Hardware / Compiler Effect |
| :--- | :---: | :--- | :--- |
| **`< @ 1 : cache_line >`** | `10..11` | **Rigid Law (`THE Def`):** Unbreakable physical envelope | Must fit inside `64` cells (`~13.8 um^2` L1 on Intel 7); compile/audit `HALT` if violated |
| **`[ @ P_core ]` / `[ @ L1 ]`** | `8..9` | **Concrete Pin (`A Def`):** Explicit core, register, or alignment lock | Pin `<cursor>` actor (`@+1 head`, `@+5 self` = `RDI`) or `2`-rail bench cleanly onto named physical tier |
| **`{ @ E_core : kairos }`** / **`!{ IRQ }`** | `4..5` | **Adaptive Posture / Context Gate (`THE Ctx`):** Chassis scheduling & IRQ mask | Place on E-core if hybrid; mask live interrupts with `!{ IRQ }` (`cli`) vs. `{IRQ}!` preemption onto interrupt `<frame>` |
| **`( keep inside 13.8 um^2 )`** | `2..3` | **Teleological Rationale (`A Ctx`):** Physical *why* preserved in source | Guides human maintainers and CPI-SI cross-architecture migration (`PC_1 -> PC_2`) |

---

## 4. Layer 4: Zero-Copy Carving, State-Machine Lexing & Multi-Target Lowering

### 4.1 Two-Cursor Zero-Copy `trim_ascii` (`0` DRAM Bytes Moved)

```text
[ Left : cursor @ 0 ] face -->  ::  [ Right : cursor @ len ] face <--
< @ 1 : cache_line > {
    [ Left  ] skip { space } until { peek !space | @ Left = @ Right }
    [ Right ] skip { space } until { peek !space | @ Right = @ Left }
    CARVE [ @ Left . . @ Right )
} ( Moves only 2 register offsets ~6 pJ each; zero DRAM copy 100s-1000s pJ )
```

### 4.2 `.tablet` State-Machine Parser via `<turn>` (Selective `4`-Rail Loop)

```text
# Cell markers: [ hash ] = cell 35 | [ eq ] = cell 61 | [ newline ] = cell 10
[ Lexer : cursor @ 0 ] face --> :: < @ L1 >
turn [ 0 . . max_cells ] { +1 : PROCEED, 0 : AWAIT, -1 : ROLLBACK, NULL : HALT } : {
    [ SeekLine  ] : peek [ hash ]    --> [ SkipLine ] |
                    peek [ newline ] --> skip 1 --> [ SeekLine ] |
                    @ Lexer = @ end  --> [ NULL : HALT ] |
                    otherwise        --> mark @ --> [ ReadKey ] ::
    [ SkipLine  ] : seek [ newline ] until { peek [ newline ] | @ Lexer = @ end }
                        --> [ SeekLine ] ::
    [ ReadKey   ] : seek [ eq ] until { peek [ eq ] | peek [ newline ] } -->
                    split @ --> CARVE [ @ mark . . @ Lexer ) --> [ ReadValue ] ::
    [ ReadValue ] : mark @ --> seek [ newline ] until { peek [ newline ] | @ Lexer = @ end } -->
                    CARVE [ @ mark . . @ Lexer ) --> [ +1 : PROCEED ] --> [ SeekLine ]
}
```

### 4.3 Multi-Target Lowering Table

| OmniCode Category 4 Form | `--c` Target | `--rs` Target | `--go` / `--asm` / MillenniumOS Target |
| :--- | :--- | :--- | :--- |
| `<cursor>` `@` site + `<face>` | Bounded pointer/index pair + stride sign (`+1`/`-1`) | Slice index + step cursor / `Direction` | Register pair `(base, idx)` + directional stepper |
| `CARVE [ @ mark . . @ cur )` | `{ .ptr = base + mark, .len = cur - mark }` (`0` copy) | `&buf[mark..cur]` (`0` copy) | Slice header / two GPR offsets (`~6 pJ`) |
| `turn [ 0 . . N ] { rails }` | Bounded `enum State` switch inside bounded loop (`<= N`) | Bounded `match state` loop (`0..N` cap) | Tagged jump table / bounded counter register |
| `< @ 1 : cache_line >` | `_Alignas(64)` + `_Static_assert(sizeof <= 64)` | `#[repr(C, align(64))]` + `const _: () = assert!` | `.align 64` section pin + build-time size trap |
| `[ @ P_core ]` / `{ @ E_core : kairos }` | `sched_setaffinity` / `epoll` / `futex` wait | Core/worker affinity + async readiness wake | P-core/E-core runqueue pin + `HLT`/event IRQ |

---

## 5. Complete Category 4 Tier-2 Quarantine Concept Table & Dropped Jargon

* **Reused (`tier_0` / `tier_1` / Cat `1..3`):** `<step>`, `<hold>`, `<still>`, `REST`, `AWAIT`, `CARVE`, `REPEAT`, `TAPE`, `ROLL`, `REEL`, `PLAY`, `EXECUTE`, `TRACK`, `SCENE`, `14` directionals (`-->`, `<--`, `--^`, `--v`, `^--`, `v--`, `8` diagonals), `%`, `@`, and `4` border weights (`< >`, `[ ]`, `{ }`, `( )`).
* **Dropped Jargon:** `for`, `while`, `do`, `break`, `continue`, `goto`, `switch`, `case`, `default`, `yield`, `iterator`, `pointer`, `#pragma`, `__attribute__`, `#[repr(C)]`, `#[inline]`, `restrict`, plus C comparison/sentinel/escape leaks (double-equals comparison, C stream end token, backslash line-break escapes).
* **`10` Lowercase `tier_2_quarantine` Trial Concepts:**
  1. `<cursor>` -- embodied active focus (`WHO` + `@` + `<face>` + `T4` posture + bounded window)
  2. `<face>` -- spatial heading across `360` deg (`8` horizontal compass arrows + `%`) and `Z` depth (`--^` / `--v`)
  3. `<turn>` -- bounded state-machine step, loop cap (`Turn = [ 0 . . N ]`), and multi-actor handoff
  4. `<peek>` -- read-only inspection at `@` (or `1` step along `<face>`) with zero movement and zero write
  5. `<seek>` -- directed motion along `<face>` (hardware prefetcher symmetry) or direct coordinate jump to `@`
  6. `<skip>` -- advance cleanly past non-target cells (`space`, `#` comments, `pad`) without side branches
  7. `<until>` -- explicit stop wall guaranteeing finite termination (`Law Four` / `ALLOC_ZERO_HEAP`)
  8. `<mark>` -- pin an `@` coordinate for zero-copy `CARVE` or `-1: ROLLBACK` rewind
  9. `<split>` -- zero-copy divide of `[ @ a . . b )` at `@` into `[ left | right ]`, or actor partition
  10. `<otherwise>` -- exhaustive catch-all branch arm preventing silent state-machine fallthrough

---

## 6. Scriptural Throughlines (Verified Track 3 KJV & WEB)

| Throughline | KJV / WEB Witness | Computational Cursor & Control Law |
| :--- | :--- | :--- |
| **1. Straight Gaze & Level Path** | Proverbs 4:25-26 | `<face>` looks straight (`Proverbs 4:25`) and `<peek>` weighs the path (`Proverbs 4:26`) before `<cursor>` steps. |
| **2. Bounded Course (No Swerve)** | Proverbs 4:27; Exodus 20:8-11 | Turn neither left nor right off verified rails; `<turn>` + `<until>` enforce `Law Four` termination walls. |
| **3. Lamp Before Every Step** | Psalms 119:105; Proverbs 16:9 | Illuminated `<cursor>` checks `=<God>=` laws (`manifest`) at each `<turn>`, never stumbling blindly into unprobed memory. |
| **4. Decently and in Order** | 1 Corinthians 14:40 | State machines (`<turn>`), non-overlapping dual-cursor slicing (`CARVE`), and selective `T4` rails guarantee orderly execution. |

---

## 7. The 5-Question Gate Evaluation

| Gate Question | Status | Evidence & Reasoning |
| :--- | :---: | :--- |
| **1. Irreducibility (Gall's Law)** | `Pass` | `10` lowercase concepts replace `17+` C/Rust control-flow & pragma tokens while reusing `tier_0` borders, `@`, `%`, `14` arrows, and `T4`. |
| **2. Standard-Keyboard Floor** | `Pass` | `100%` 7-bit printable ASCII across `360`-deg compass headings (`deg`, `%`), `trim_ascii`, `.tablet` lexer, and resource weights. |
| **3. Zero Semantic Collision** | `Pass` | Separating `<face>` (orientation) from `<turn>` honors existing Roll 4 `Turn = [ 0 . . 10 ]` in `manifest.omni`/`manifest.tape` cleanly. |
| **4. Compiler & Readability Payoff** | `Pass` | Unifies Movie (`Actor`), Game (`Player`), and OS (`Operator`/`CPI-SI`) under `<cursor>`, exposes `~13.8 um^2` L1 locality, and steers P/E cores without compiler pragmas. |
| **5. Reversibility & Quarantine** | `Pass` | Held strictly in `tier_2_quarantine` at `0:AWAIT` alongside `styles_and_shapes.omni`; zero `tier_0` or `tier_1` mutations. |

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Verification Against Omnicheck, Substrate Audit & Registry Parity )
================================================================================
-->

## Block 4 (Audit): Falsification & Registry Parity Checks

```bash
./target/release/omnicheck omni docs/archive/language/styles_and_shapes.omni && \
./.agents/tools/cpi-si/runners/run.sh audit
```

| T4 Verdict | Observed State | Next Action |
| :---: | :--- | :--- |
| **`+1:PROCEED`** | `omnicheck omni` + `cpi-si audit` green, Category 4 proven across `scan`/`tablet_reader` `.omni`/`.tape` | Advance Categories `1..4` toward Track 0 spec rewrites |
| **`0:AWAIT`** | Active Tier-2 Quarantine trial while walking into Category 5 (*Routines, Contracts & Faults*) | Hold promotion; keep testing across Categories `5..7` |
| **`-1:ROLLBACK`** | Overlapping mutable cursors on one slice, unbounded loop, or C `#pragma`/`break`/comparison/escape leaks | Restore `=`, `@ end`, `[ newline ]`, `<mark>`, `<until>`, `<otherwise>` immediately |
| **`NULL:HALT`** | Confusing `<face>` with `<turn>` in state machines or violating `< @ 1 : cache_line >` envelope | Hard stop against Roll 4 state integrity and silicon budget |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Category 4 Handoff, Category 5 Horizon & Seal )
================================================================================
-->

## Block 5 (Closing): Decision Handoff & Ledger Reel

### 1. Immediate Playbook (`PLAY`)

* Treat every runtime head as an explicit `<cursor>` actor carrying `WHO`, `@` site, `<face>` direction, active `T4` rails, and non-overlapping `[ @ mark . . @ end )` bounds; mark hardware locality directly with `< @ >`, `[ @ ]`, `{ @ }`, and `( why )`.

### 2. Outward Seams (`PROJECT`)

* `omnicode/docs/archive/language/styles_and_shapes.omni` (Families `12..14`) -- Big House `<cursor>` actors, `360`-deg `<face>` vs. `<turn>` state machine, zero-copy `trim_ascii`, and Markup-Assembly Resource Weight Ladder.
* [`RFC_2026-11-23_block_cell_shapes_and_styles.md`](./RFC_2026-11-23_block_cell_shapes_and_styles.md), [`RFC_2026-11-23_bit_level_dual_rail_and_bounded_math.md`](./RFC_2026-11-23_bit_level_dual_rail_and_bounded_math.md), [`RFC_2026-11-23_time_realms_scheduler_and_body_probing.md`](./RFC_2026-11-23_time_realms_scheduler_and_body_probing.md), & [`RFC_2026-11-24_routines_covenants_chambers_and_interjections.md`](./RFC_2026-11-24_routines_covenants_chambers_and_interjections.md) -- Categories `1..3` & `5` companions.
* [`quarantine_and_change_ledger.md`](./quarantine_and_change_ledger.md) & [`language_registry.json`](../language_registry.json) -- Tier-2 quarantine record and JSON SSOT.

### 3. Next Horizon (`RECORD`)

* **Category 5 (Settled in RFC 5):** Routines (`<work>`), `<COVENANT>`/`[contract]`/`{pact}`, `27` named register seams (`<seam>`/`<keep>`), graded chambers, `<defer>`, and `BAM`/`DING`/`IRQ` interjections.
* **Category 6:** Spatial Vault Geometry (`140`-col / `100`-col / `80`-col `Z`-planes) and Twin-Format Identity Parity.

### 4. Reconciliation (`COMMIT`)

* All Block 1 invariants verified: `5-Block` Markdown envelope (`<= 80`-col headers), `100%` plain 7-bit ASCII, `<face>` separated cleanly from `<turn>`, empirically grounded Intel 7 / Horowitz / CNTFET physics preserved, and zero `tier_0`/`tier_1` mutations (`0: AWAIT`).

<!--
================================================================================
END OF BLOCK 5: CLOSING SEAL
Status: CATEGORY_4_TIER2_QUARANTINE_RFC_ACTIVE (0:AWAIT)
================================================================================
-->