<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Category 1 Tier-2 Quarantine RFC: Block, Cell, Data Shapes & Spatial Styles )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/language/evolution/
               RFC_2026-11-23_block_cell_shapes_and_styles.md
@id            cog.agent.language.rfc.block_cell_shapes_and_styles
@layer         Portable Agent Substrate - Living Language Evolution RFC
@archetype     operational | language_change_proposal
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-23
@updated       2026-12-12
@author        Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Living Grammar (Tier 2 Quarantine Trial)
@role          Category 1 Physical Floor, Spatial Styles & Language Pillars
@maturity      Rev 5 Tier-2 Quarantine Trial (0:AWAIT Live Track 0 Field Proof)
@chassis       ascii-first | Zero-Jargon Physical Machine Description
@seams         charter: ../language_living_charter.md |
               registry: ../language_registry.json |
               ledger: ./quarantine_and_change_ledger.md |
               cat5_rfc:
        ./RFC_2026-11-24_routines_covenants_chambers_and_interjections.md |
               cat6_rfc:
        ./RFC_2026-11-24_spatial_vault_geometry_and_twin_parity.md |
               catalog: omnicode/docs/archive/language/
                 styles_and_shapes.omni (repo) |
               index: ../../README.md
@invariants    1. Universal 5-Block Protocol (Rev 5, <=80 col headers).
               2. Zero mutations to tier_0_bedrock or tier_1_working; all new
                  Category 1 words stay lowercase in tier_2_quarantine.
               3. 100% plain 7-bit printable ASCII without Alt-key tricks.
               4. Describe what physically happens on the computer as it
                  happens rather than importing C/Rust attribute jargon.
================================================================================
-->

# Language Change Proposal (`RFC-2026-11-23: Block, Cell, Data Shapes & Spatial Styles`)

> **Status:** `0: AWAIT` (Active Tier-2 Quarantine Trial -- Zero `tier_0_bedrock` or `tier_1_working` mutations)
> **Living Alignment Note (`As of 2026-12-12`):** Corrected `<trite>` typo to `<tryte>` (`5` balanced trits = `243` values + `13` sentinels across `4` bands: `0xF3..0xF6` T4 verdicts, `0xF7 ESCAPE_DOMAIN`, `0xF8..0xFE` hardware traps, `0xFF` NULL anchor), added companion `<tribble>` (`3` trits, `-13..+13`) and `<word27>` concepts, extended the width ladder to `128/64/32/16/8/4`-bit `<->` `64/32/16/8/4/2`-trit (`DualRail2..64`) + `2/4/8/16`-cell CHERI pointers + `3`-bit Directed `T3` + `8` canonical byte-pack modes (`trit/codec.h`).
> **Companion Living Catalog:** `omnicode/docs/archive/language/styles_and_shapes.omni`

**Quick Navigation:**
[Opening (Problem & Intent)](#block-2-opening-what-friction-triggered-this-proposal) |
[1. Physical Bit-to-Trit-to-Cell Floor](#1-physical-bit-to-trit-to-cell-floor--2-3-4-5-7-8-ladder) |
[2. Ontological Ranking & Building Block Method](#2-ontological-ranking-block-vs-cell--building-block-method) |
[3. Six Scriptural Throughlines](#3-six-scriptural-throughlines-kjvweb-structural-anchors) |
[4. Category 1 Specification](#4-category-1-complete-specification-keywords-syntax-styles--dropped-jargon) |
[5. The 5-Question Gate](#5-the-5-question-gate-evaluation) |
[6. Beyond Syntax & Keywords](#6-beyond-syntax--keywords-building-a-brand-new-language) |
[Audit & Verification](#block-4-audit-falsification--registry-parity-checks) |
[Closing Reel](#block-5-closing-decision-handoff--ledger-reel)

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Change Classification, Origin Story & Physical Machine Thesis )
================================================================================
-->

## Block 2 (Opening): What Friction Triggered This Proposal

* **Proposal Action:** `ADD (Tier 2 Quarantine Trial -- Zero Tier 0/1 Mutations)`
* **Target Stability Tier:** `tier_2_quarantine` (trial bench)
* **Origin Evidence (`Track` / `.tape` / `.omni` file):** Track 0 Bedrock upgrade (`include/bedrock/{bedrock,scan}.h`, `bedrock/{lib,scan}.rs`, `data/{abi,profiles}/*`), Building Block Method (`anchor(0) + sum(build_up) + sum(break_down) = distilled`), and companion `omnicode/docs/archive/language/styles_and_shapes.omni`.

> [!NOTE]
> **Core Thesis ("Describe -> Render" Over Load-Bearing Constraints):**
> Reaching into Track 0's `bedrock` and `scan` layers initially tempted importing programmer labels (`u8`, `abi`, `repr_c`, `copyable`, `zero_heap`, `borrowed`). Stepping back proved that OmniCode works on **"Describe -> Render"**: using plain human terms and **load-bearing constraints** (*Genesis 1* *Badal* separation -- walls create form, safety, and motion rather than bureaucratic cages) to describe **what is physically happening on the computer as it happens**, then letting the machine render atomic `1`-bit/`2`-bit switches, `8`-bit `byte = tryte` cells, exact `@` addresses, `<pad>` spacers, read-only spans, `4` memory places, and `13` trap stops cleanly.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Floor Math, Ontology, Scripture, Category 1 Spec, 5-Gate & Language Pillars )
================================================================================
-->

## 1. Physical Bit-to-Trit-to-Cell Floor & `{2, 3, 4, 5, 7, 8}` Ladder

### 1.1 Atomic `2`-Bit `T4` Trit Physics

The lowest hardware switch is `1 bit` (`0` or `1`). Because balanced ternary requires a true center (`0`) plus opposite poles (`-1`, `+1`) and out-of-band absence (`NULL`), the lowest binary expression of `1 trit` requires `2 bits` (`sign` = bit 1, `value` = bit 2):

| Bit 1 (`sign`) | Bit 2 (`value`) | Binary Pair | `T4` State | Physical Meaning |
| :---: | :---: | :---: | :---: | :--- |
| `0` (positive/unfilled) | `0` (unfilled) | `00` | `0` (`AWAIT`) | Present neutral ground / resting zero |
| `0` (positive/unfilled) | `1` (filled) | `01` | `+1` (`PROCEED`) | Positive active commitment |
| `1` (negative/filled) | `0` (unfilled) | `10` | `-1` (`ROLLBACK`) | Negative polarity / opposition |
| `1` (negative/filled) | `1` (filled) | `11` | `NULL` (`HALT`) | Out-of-band fracture or void trap |

### 1.2 Why `{2, 3, 4, 5, 7, 8}` Exists and Why `6` Is Skipped

When `1` bit holds `sign` (`0` = `+`, `1` = `-`) and the remaining `k` bits hold magnitude, the signed magnitude ceiling is `+- (2^k - 1)` (plus the negative-zero / `NULL` slot). Because `n` balanced trits center symmetrically around `0` across `+- (3^n - 1) / 2`, only specific bit widths fit cleanly:

| Bit Width | Split (`sign + mag`) | Signed Ceiling `+- (2^k - 1)` | Balanced Trits Fitting (`n`) | Balanced Span `+- (3^n - 1)/2` | Role in Ladder |
| :---: | :---: | :---: | :---: | :---: | :--- |
| **`2`** | `1 + 1` | `+- 1` (`+ NULL`) | **`1` trit** (`3^1 = 3`) | **`-1 .. +1`** (`1 <= 1`) | Atomic `T4` floor (`00=0, 01=+1, 10=-1, 11=NULL`) |
| **`3`** | `1 + 2` | `+- 3` (`+ NULL`) | *(bridge rung)* | `-3 .. +3` (`7` zones + `NULL`) | Ternary base (`3`) & centered `7`-zone confidence scale |
| **`4`** | `1 + 3` | `+- 7` (`+ NULL`) | **`2` trits** (`3^2 = 9`) | **`-4 .. +4`** (`4 <= 7`) | `1` hex nibble or `2` unpacked `T4` trits |
| **`5`** | `1 + 4` | `+- 15` (`+ NULL`) | **`3` trits** (`3^3 = 27`) | **`-13 .. +13`** (`13 <= 15`) | `1` Triad / complete `3D` cube (`27` states + `5` spare) |
| *`6`* | *`1 + 5`* | *`+- 31`* | *fails 4 trits (`40 > 31`)* | *dead gap* | **Skipped** (`58%` waste on `3` trits; too tight for `4`) |
| **`7`** | `1 + 6` | `+- 63` (`+ NULL`) | **`4` trits** (`3^4 = 81`) | **`-40 .. +40`** (`40 <= 63`) | Minimum signed fit for `4` trits; `7` value lanes of a byte |
| **`8`** | `1 + 7` | **`+- 127`** (`-128..+127`) | **`5` trits** (`3^5 = 243`) | **`-121 .. +121`** (`121 <= 127`) | **`1 cell` = `1 byte` = `1 tryte`**: `243` states + `13` sentinels |

> **Fibonacci Reconciling Stack Bridge (`01_FIBONACCI_LAYERS.adoc`):** Notice how the hardware bit-width ladder (`2 -> 3 -> 5 -> 8`) matches the first four Fibonacci logic steps verbatim (`2` Nucleus -> `3` Envelope -> `5` Limb -> `8` Word / Shalem Byte), skipping `6` (`4`-trit gap) and opening cleanly into Category 5's `13`-bit Soul (`RECONCILE`) and `16`-bit Action (`MANIFEST`).

### 1.3 Four Equivalent Views of `1` Physical `cell` (`8 bits = 1 byte = 1 tryte`)

1. **Packed `tryte` view:** `5` packed balanced trits (`-121 .. +121` = `243` states) + `13` spare trap/sentinel codes (`0xF3 .. 0xFF`, `243 .. 255`) = `256` states (`5%` waste).
2. **Signed-magnitude / ASCII view:** `1` sign bit (`bit 7`) + `7` value bits (`bits 0..6`): positive `+0..+121` leaves `122..127` (`6` spare); negative `-1..-121` leaves `-122..-128` (`7` spare, totaling `13`). With `sign = 0`, `32..126` carries printable 7-bit ASCII.
3. **Direct `T4` view:** `4` unpacked `2`-bit `T4` trits (`4 * 2 = 8` bits).
4. **Shared-sign polarity view:** `1` shared sign bit (`+` or `-`) governing `7` value lanes across the remaining bits.

---

## 2. Ontological Ranking, `<block>` vs. `<cell>`, & Building Block Method

### 2.1 Why `<BLOCK>` -> `[block]` -> `{block}` -> `(block)` Has Zero Naming Collision

Conventional languages force distinct, flat names (`bit`, `byte`, `struct`, `slice`, `section`) because one token can only sit at one level. OmniCode ranks the **same root concept across four ontological weights**:

| Rank | Border Form | Scale & Meaning | Concrete Examples |
| :---: | :--- | :--- | :--- |
| **1** | **`<BLOCK>`** | **Universal Essence:** What every bounded, composable unit shares regardless of scale | Walls, unit, measure, content, site, law |
| **2** | **`[block]`** | **Concrete Particular:** One bounded instance stepped down (`< ... ]`) into hardware | `[ 1 : bit ]`, `[ 1 : cell ]`, `[ ChassisProbe ]`, `[ BLOCK 3 ]` |
| **3** | **`{block}`** | **Active Environment:** Which substrate, scale, or room interprets the unit | `{ Machine : 2 }`, `{ Machine : 3 }`, `{ Track 0 }`, `{ 5-Block File }` |
| **4** | **`(block)`** | **Personal Aside:** The human *why* explaining purpose and trade-offs | `( 12 cells laid side by side, never rearranged )` |

Moving upward (`[ ... >`) lifts concrete instances to verify universal law (`<BLOCK>`). Moving downward (`< ... ]`) steps universal law down into exact measured hardware (`[block]`).

### 2.2 `<block>` vs. `<cell>` (Why `1 cell/block` Uses `/`)

* **`<block>` (Construction & Transfer):** The structural unit you **build up (`+1`)** from smaller bricks and **break down (`-1`)** into reusable parts. It emphasizes outer walls, field ordering, alignment steps, and composition.
* **`<cell>` (Containment & Addressing `@`):** The spatial slot that **holds** state inside its walls (`0` resting/empty, `+1`/`-1` active, `NULL` out-of-band). It emphasizes address `@`, capacity, and live content.
* **Where They Meet:** The exact `8`-bit floor (`1 byte = 1 tryte`) is `1 <block>` looking downward (packed out of `8 bits` or `5 trits`) and `1 <cell>` looking upward (the atomic addressable slot in RAM/tape).

### 2.3 Building Block Method Grounding

Per `Building Block Method` (`anchor(0) + sum(build_up) + sum(break_down) = distilled`):

* **`0` (Anchor):** Immutable ground truth halting infinite drift (`0` center in balanced ternary, `len = 0` at rest, `=<God>=` origin).
* **`-1` (Break Down):** Extracting smaller blocks to inspect root cause or transfer components.
* **`+1` (Build Up):** Stacking verified blocks into larger assemblies while proving every layer beneath holds.

---

## 3. Six Scriptural Throughlines (KJV/WEB Structural Anchors)

| Throughline | Scripture Witness | Structural Computer Law Derived |
| :--- | :--- | :--- |
| **1. Form Before Filling (*Badal*)** | Genesis 1:1-4 (Days 1-3 containers before Days 4-6 filling) | Carve bounded `<block>` walls and `<cell>` capacity before filling state; resting `0` is lawful form, distinct from `NULL`. |
| **2. Pattern -> Pre-Cut Stones -> Rock** | Exodus 25:40; 1 Kings 6:7; Matthew 7:24 | Universal `<block>` pattern guides concrete `[block]` stones measured at `t = 0` (`ALLOC_ZERO_HEAP`, zero runtime hammering) anchored on immutable `0`. |
| **3. Just Weights & Named Standards** | Proverbs 16:11; Isaiah 28:17; Ezekiel 40:5 | Every measure names its unit (`bit`, `trit`, `cell`); balanced packings satisfy `<=>`; unchecked narrowing trips `0xF9`. |
| **4. Measured Provision (*Manna*)** | Exodus 16:16-18 | Explicit capacity vs. active count (`count <= cap`), zero unbounded hoarding, crisp overflow stop. |
| **5. Ancient Landmarks & Two Witnesses** | Proverbs 22:28; 2 Corinthians 13:1 | Read-only `@ start .. count` windows never shift owner walls; twin `.toml`/`.tablet` contracts match regardless of line numbers. |
| **6. Precept Upon Precept** | Isaiah 28:10 | Recursive composition: `1 bit`, `1 trit`, `1 cell`, `ChassisProbe`, `140`-col rows, and `BLOCK 1..5` obey one shared architecture. |

---

## 4. Category 1 Complete Specification (Keywords, Syntax, Styles & Dropped Jargon)

### 4.1 Keywords: Reused `tier_1_working` vs. 12 Lowercase `tier_2_quarantine` Floor Words

* **Reused `tier_1_working` Keywords (Zero New `ALL CAPS` Lock-In):**
  `ALLOCATE`, `PARTITION`, `CARVE`, `DEFINE`, `BIND`, `ANCHOR`, `INSCRIBE`, `ESTABLISH`, `BALANCE`, `TRANSDUCE`, `REQUIRE`, `FORBID`, `GUARD`, `LOCK`, `SEAL`, `THROW`, `HALT`, `MIN`, `MAX`, `ZERO`, `ONE`, `NEG_ONE`, `AT` (`@`), `AS` (`:`), `WITH` (`&`), `OR` (`|`), `FROM`, `IS` (`=`), `NOT` (`!`).
* **12 Lowercase `tier_2_quarantine` Trial Concepts:**
  1. Floor units (`5`): `<block>`, `<cell>`, `<bit>`, `<trit>`, `<tryte>`
  2. Physical machine actions/roles (`7`):
     * `<sign>`: polarity bit / positive-or-negative rail
     * `<value>`: magnitude bits / payload rail
     * `<step>`: even address stride required by CPU reads (`2`, `4`, `8` cells)
     * `<pad>`: explicit empty spacer cell placed to reach the next even `<step>`
     * `<window>`: `@ start` plus `count` reading existing cells without copying or writing
     * `<sentinel>`: reserved out-of-range stop-sign byte (`0xF3..0xFF` or `255` unset)
     * `<direct>`: cells wired straight to physical hardware silicon (never cached or elided)

### 4.2 Programmer Jargon Dropped & Physical Machine Replacement

| Dropped Jargon | What Physically Happens on the Computer Instead |
| :--- | :--- |
| `abi`, `repr_c` | Cells placed in exact order at unmovable offsets `@ 0`, `@ 1`, ..., `@ 6..7`, `@ 8..11`. |
| `align` | Starting address is an even multiple of CPU read width (`step 2`, `step 4`, `step 8`), inserting `<pad>` if needed. |
| `u8..u64`, `i8..i64`, `usize` | Explicit cell counts (`[ 1 : cell : + ]`, `[ 2 : cell : +- ]`, `[ host : cell : + ]`). |
| `slice`, `borrowed`, `zero_copy`, `read_only` | `[ @ start . . start + count )` holds two numbers (`start`, `count`), reads only, copies zero cells. |
| `fixed`, `zero_heap` | Ground all **4 physical `T4` places** memory lives (`entry.asm`/`memory.c`/`memory.h` + Track 0 `registers.toml`): **`0` Hands** (`27` registers `@-13..@+13` `{-}`), **`+1` Bolted Wall Shelves** (`StaticRoom` `[-]` `.rodata`/`.data`/`.bss`), **`-1` Unwinding Clipboard Stack** (`CallFrame`/`<frame>` @ `@+2 home`/`RSP`, `16`-cell aligned), and **`NULL` Back Warehouse Pool** (`RuntimePool`/`<pool>` bounded `4 KB` `trit5` frames governed by centered `[-100 .. +100]` `7`-window balance gates + `NULL` voltage matching Cat 1's `3`-bit `7 + NULL` rung -- absent `NULL` in Track 0 boot, explicit in Track 1+). |
| `text`, `ascii` | Contiguous `1`-cell numbers `32..126` with `sign = 0`; any other byte traps `0xF3`. |
| `domain`, `anchor` | Allowed `[ min . . max ]` number range and resting `0` state (`count = 0`). |
| `volatile` | `<direct>` silicon partition `{-}` whose reads/writes hit physical hardware immediately. |

### 4.3 Plain-ASCII Syntax Using Existing `SYNTAX.md` + 6 Boundary Casting Molds

| Need | Exact Pattern (`100%` Plain ASCII) | Physical Effect |
| :--- | :--- | :--- |
| Machine legend | `{ Machine : 2 } --> < block > =: [ bit ]` | Binds atomic `<block>` to active silicon base |
| Cell bridge | `<-> [ cell ] <=> [ 8 : bit ] <=> [ 5 : trit :: 13 : sentinel @ 0xF3 . . 0xFF ]` | Pins `1 byte = 1 tryte` equivalence |
| Width & polarity | `[ 1 : cell : + ]`, `[ 2 : cell : +- ]`, `[ 1 : cell : T4 ]`, `[ host : cell : + ]` | Exact cell width + polarity (`+`, `+-`, `T4`) |
| Blueprint -> Vessel | `[+] [ Buffer : N ]` then `[-] [ IdBuffer ] < Buffer : 64 ]` | Sized pattern instantiated into physical cells |
| Physical placement | `@ 0`, `@ 5 : [ pad : 1 : cell ]`, `@ 6 . . 7 : [ 2 : cell : + ]` | Exact unmovable cell addresses & spacers |
| Read window | `[ @ start . . start + count )` | Half-open non-owning read span |
| Writable out-slot | `[ target ] <-- [ source ]` (requires exclusive target) | Writes into distinct non-overlapping cells |
| Direct silicon | `{-} [ RegBank @ 0 . . 207 ]` | Live physical register surface |

### 4.4 The Four Spatial Styles (`docs/archive/language/styles_and_shapes.omni`)

1. **Style 1 -- Linear Process Ribbon (`.tape`, `80`-col friendly):** Plain English verb cadence (`CARVE`, `AT`, `WITH`) for narrow rescue TTYs and linear reading.
2. **Style 2 -- Symbolic Assembly Lines (`.omni`, `100`-col compact):** Concise borders, casting molds, `@` sites, and directional flow operators (`-->`, `<=>`, `:=`).
3. **Style 3 -- 2D Physical Box / Cell-Map Style:** ASCII strip boxes drawn to exact physical byte/bit order -- exposing hardware spacers (like `SourceOrigin`'s `@ 5` `pad` cell) and zero-copy slice cursor shifts directly on screen:

```text
[-] SourceOrigin (10 cells @ 0 .. 9 -- @ 5 spacer visible on the floor):
@  0     1      2      3      4      5      6    7     8    9
+-----+------+------+------+------+------+-----------+-----------+
| fmt | zone | blk  | rmaj | rmin | pad  | line_strt | line_end  |
| 1c+ | 1c + | 1c + | 1c + | 1c + |  --  |   2c +    |   2c +    |
+-----+------+------+------+------+------+-----------+-----------+
                                  ^      ^
                               spacer  step 2
```

4. **Style 4 -- Sovereign Vellum Vault (`140`-col Unified `2`-Channel House):** Outer `+===+` hull (`Z:+1`), inner chambers (`Z:0`, keeping active payload ergonomically `<= 100` cols inside `120`), recessed `( )` / Scripture sanctuaries (`Z:-1`), and right column-`120..140` Control `<gutter>` (`O(1)` byte-indexed). Per [`RFC 6`](./RFC_2026-11-24_spatial_vault_geometry_and_twin_parity.md), `80`/`100` ceilings slowly phase out (`0:PASSED_OUTDATED`) toward `140` (with `143` visible + `1` LF = `144 B = 2^4 * 3^2` harmonic stride evaluated for zero-multiply L1/sector sync).

### 4.5 Complete 10-Point Category 1 Coverage Checklist

| # | Sub-Category | How OmniCode Physical Floor Expresses It |
| :-: | :--- | :--- |
| 1 | Scale & width units | `bit` (`1b`), `trit` (`2b T4`), `triad` (`5b`), `cell` (`8b`), `host` (`4`/`8` cells) |
| 2 | Encoding & polarity | `+` (unsigned), `+-` (signed), `T4` / `tryte` (ternary), `sign = 0 & 32..126` (7-bit ASCII) |
| 3 | Data shapes | Scalar cell, fixed inline run (`N * cell`), ordered strip (`@ 0..11`), closed state set, state + payload |
| 4 | Physical layout | Unmovable `@ offset`, `<step>` strides (`2`/`4`/`8`), explicit `<pad>` spacers, byte order |
| 5 | Residency & windowing | `4`-place `T4` map (`0` Hands `@-13..@+13`, `+1` `StaticRoom`, `-1` `<frame>`, `NULL` Track 1+ `trit5` `<pool>` + `[-100..+100]` `7`-gate balance & `NULL` voltage), `@ start..count` `<window>`, and doorway rules (`Cat 5`) |
| 6 | Anchor, range & traps | Resting `0`, allowed `[ min . . max ]`, reserved `<sentinel>` (`0xF3..0xFF`, `255` unset) |
| 7 | Pack vs. narrow | Lossless equivalence `<=>` vs. checked narrowing `--> ... ! THROW` |
| 8 | Width templates | `[+] [ Name : N ]` instantiated at compile time via `< ... ]` (`64`/`32`/`24` cells) |
| 9 | Copying & equality | Bitwise cell copy vs. span byte match vs. contract equivalence (`<=>` ignoring line origin) |
| 10 | Aliasing & hardware | Exclusive non-overlapping destination for `<--`, `<direct>` `{-}` for live hardware cells |

---

## 5. The 5-Question Gate Evaluation

| Gate Question | Status | Evidence & Reasoning |
| :--- | :---: | :--- |
| **1. Irreducibility (Gall's Law)** | `Pass` | Dropped `u8..u64`, `abi`, `repr_c`, `borrowed`, etc.; kept only the 12 irreducible physical concepts (`block`, `cell`, `bit`, `trit`, `tryte`, `sign`, `value`, `step`, `pad`, `window`, `sentinel`, `direct`). |
| **2. Standard-Keyboard Floor** | `Pass` | 100% 7-bit printable ASCII across all equations, molds, and 2D ASCII strip boxes. |
| **3. Zero Semantic Collision** | `Pass` | Reuses existing `SYNTAX.md` borders (`<[{()}]>`) and 6 Casting Molds (`[+]`..`{-}`) without touching `%`, `--`, or `ALL CAPS` Tier-1 keywords. |
| **4. Compiler & Readability Payoff** | `Pass` | Lets a human see exact byte layout and zero-copy slicing on screen while giving Track 1's transpiler deterministic `--c` (`struct` + `OMNI_STATIC_ASSERT`), `--rs` (`#[repr(C)]`), and `--asm` offsets. |
| **5. Reversibility & Quarantine** | `Pass` | All 12 terms remain strictly lowercase in `tier_2_quarantine` alongside `omnicode/docs/archive/language/styles_and_shapes.omni`; can be tuned or pruned cleanly before Track 0->1 promotion. |

---

## 6. Beyond Syntax & Keywords: Building a Brand-New Language

Because OmniCode is **both a living language (for minds) and a programming language (for machines)**, designing it requires 16 pillars beyond syntax and keywords:

### Part A: As a Living Language (Cognition, Meaning & Growth)

1. **Semantics & Ground Truth:** Meaning of `T4` truth (`0 / +1 / -1 / NULL`), essence vs. context, and self-grounded origin (`=<God>=`) breaking circular definitions.
2. **Pragmatics & Context Physics:** How context `{ ... }` shapes action meaning, audience dual-layering (everyday + systems), border weight (`< >` down to `( )`), and `( why )` intent.
3. **Morphology & Combinatorics:** Composing infinite expression from tiny bases (`4x4 = 16` borders, `14` arrows, Building Block `-1 / 0 / +1`) instead of vocabulary bloat.
4. **Speakability & Visual Reading:** Read-aloud cadence, zero Alt-key typing, and 2D spatial layout readable at a glance.
5. **Living Governance & Chronology:** 3-Tier stability separation, 5-Question Gate, `@created` vs. `@updated` honesty, and explicit retirement history.
6. **Pedagogy & Teaching by Doing:** Preserving the step-by-step *method* alongside distilled *concepts* so learners build real intuition.

### Part B: As a Programming Language (Silicon, Execution & Ecosystem)

1. **Operational / Execution Model:** Unified execution engine (`[ start . . end ]` bounded pass vs. `[ start . . . ]` open live execution over `< >` timeless laws), deterministic evaluation, bounded loops (Law Four), and `BODY` staging before `REEL`.
2. **Memory, Ownership & Lifespan:** Complete `4`-place `T4` map (`0` Hands `@-13..@+13`, `+1` `StaticRoom`, `-1` `<frame>` stack, `NULL` Track 1+ bounded `trit5` `<pool>` + centered `[-100 .. +100]` `7`-window balance gates & `NULL` voltage) plus read-only `<window>` spans and Category 5 `<own>`/`<lend>`/`<share>` doorways.
3. **Type, Unit & Invariant Soundness:** Named width units, lossless vs. guarded conversions, explicit `0` vs. `NULL`, compile-time pins (`1 Kings 6:7`).
4. **Error, Recovery & Diagnostics:** `THROW`, `CATCH`, `0: AWAIT`, `-1: ROLLBACK`, `NULL: HALT`, and pinpointing exact block/room/line provenance.
5. **Scoping, Modularity & Composition:** Cross-room visibility, demand-driven loading (`Split-Guard`), strict top-down dependency trees.
6. **Compilation, Spatial Parsing & Multi-Target Lowering:** Parsing both linear ribbons and 2D spatial boxes into one Unified IR lowering cleanly to `--c`, `--rs`, `--go`, `--asm`, and native ternary.
7. **Concurrency, Hardware I/O & Clock Synchronization:** External stimulus `{ ]` entry, race-free sync, hardware registers, and cooperative `0: AWAIT` yields.
8. **Verification, Testing & Formal Proofs:** First-class `BLOCK 4: AUDIT`, falsification anti-proofs, exhaustive sweeps, and bridges to Lean 4 / Julia / Wolfram.
9. **Standard Lexicon & Idioms:** Shared tested building blocks (math, trit/byte codecs, scanners, probes) across tracks.
10. **Tooling & Developer Experience:** Spatial box formatter/aligner, `omnicheck`, adaptive `80`/`100`/`140`-col views, live cell/trit stepper, doc extraction from `( ... )`.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Verification Against Living Grammar Registry & Substrate Audit )
================================================================================
-->

## Block 4 (Audit): Falsification & Registry Parity Checks

Run from `/home/professorseanex/OmniCode/omnicode`:

```bash
./target/release/omnicheck omni docs/archive/language/styles_and_shapes.omni && \
./.agents/tools/cpi-si/runners/run.sh audit
```

| T4 Verdict | Observed State | Next Action |
| :---: | :--- | :--- |
| **`+1:PROCEED`** | `omnicheck omni` + `cpi-si audit` green, Category 1 applied cleanly across `bedrock/omni/*.omni` | Advance trial concepts toward Track 1 parser & `tier_1` review |
| **`0:AWAIT`** | Current active quarantine state; Category 1 documented while advancing to Category 2..7 | Hold `0: AWAIT` on promotion while walking Category 2 (*Bit-Level & Bounded Arithmetic*) |
| **`-1:ROLLBACK`** | Jargon attribute or unguarded `ALL CAPS` token leaks into Category 1 specs | Strip jargon immediately and describe the physical machine event instead |
| **`NULL:HALT`** | `1 byte = 1 tryte` balance broken, or non-ASCII symbols enter `.omni` bedrock | Hard stop and reconcile against `SYNTAX.md` and `language_registry.json` |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Category 1 Handoff, Next Categories & Ledger Seal )
================================================================================
-->

## Block 5 (Closing): Decision Handoff & Ledger Reel

### 1. Immediate Playbook (`PLAY`)

* Keep all Category 1 terms lowercase in `tier_2_quarantine` while walking Categories 2 through 7 across Track 0 (`bedrock`, `scan`, `sentinels`, `registers`).
* Use `docs/archive/language/styles_and_shapes.omni` as the live spatial reference when updating `bedrock/omni/{bedrock,scan,tablet_reader}.{omni,tape}`.

### 2. Outward Seams (`PROJECT`)

* `omnicode/docs/archive/language/styles_and_shapes.omni` -- Living `.omni` catalog of spatial styles, bit-strips, and physical memory boxes.
* [`RFC_2026-11-24_routines_covenants_chambers_and_interjections.md`](./RFC_2026-11-24_routines_covenants_chambers_and_interjections.md) -- Category 5 companion detailing `4`-place memory balance, doorways, routines, and interjections.
* [`RFC_2026-11-24_spatial_vault_geometry_and_twin_parity.md`](./RFC_2026-11-24_spatial_vault_geometry_and_twin_parity.md) -- Category 6 companion elevating `140`-col Style 4, transistor funnel, and `2^4 * 3^2` harmonic stride math.
* [`quarantine_and_change_ledger.md`](./quarantine_and_change_ledger.md) & [`language_registry.json`](../language_registry.json) -- Tier-2 quarantine record and JSON SSOT.
* `Track 0` (`<TRACK 0>/bedrock/omni/*.{omni,tape}`) & `Track 1` / `Track 7` -- Downstream consumers once Categories 1..7 complete.

### 3. Next Horizon (`RECORD`)

* **Category 2:** Bit-level switching, shifts, Horner trit packing, overflow-bounded arithmetic, binary vs. ternary sign asymmetry, and ASCII symbol <-> number conversion.

### 4. Reconciliation (`COMMIT`)

* All Block 1 invariants verified: `5-Block` Markdown envelope (`<= 80`-col banners), `100%` plain 7-bit ASCII, zero `tier_0`/`tier_1` edits, and faithful grounding in the `243 + 13 = 256` physical floor (`0: AWAIT`).

<!--
================================================================================
END OF BLOCK 5: CLOSING SEAL
Status: CATEGORY_1_TIER2_QUARANTINE_RFC_ACTIVE (0:AWAIT)
================================================================================
-->
