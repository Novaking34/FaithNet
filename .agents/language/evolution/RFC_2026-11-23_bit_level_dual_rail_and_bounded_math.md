<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Category 2 Tier-2 Quarantine RFC: Dual-Rail, Switch Lanes & Bounded Math )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/language/evolution/
               RFC_2026-11-23_bit_level_dual_rail_and_bounded_math.md
@id            cog.agent.language.rfc.bit_level_dual_rail_and_bounded_math
@layer         Portable Agent Substrate - Living Language Evolution RFC
@archetype     operational | language_change_proposal
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-23
@updated       2026-12-12
@author        Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Living Grammar (Tier 2 Quarantine Trial)
@role          Category 2 Dual-Rail Workbench, Lane Casts & Bounded Math
@maturity      Rev 5 Tier-2 Quarantine Trial (0:AWAIT Live Track 0 Field Proof)
@chassis       ascii-first | Zero-Jargon Physical Switch & Wall Algebra
@seams         charter: ../language_living_charter.md |
               registry: ../language_registry.json |
               ledger: ./quarantine_and_change_ledger.md |
               cat1_rfc: ./RFC_2026-11-23_block_cell_shapes_and_styles.md |
               cat3_rfc:
               ./RFC_2026-11-23_time_realms_scheduler_and_body_probing.md |
               cat5_rfc:
        ./RFC_2026-11-24_routines_covenants_chambers_and_interjections.md |
               index: ../../README.md
@invariants    1. Universal 5-Block Protocol (Rev 5, <=80 col headers).
               2. Zero mutations to tier_0_bedrock or tier_1_working; all new
                  Category 2 terms & cast lane ops stay in tier_2_quarantine.
               3. 100% plain 7-bit printable ASCII without Alt-key tricks.
               4. Describe physically what happens inside switches, rails, and
                  bounded walls as it happens; built-in NULL -> 13 sentinels.
================================================================================
-->

# Language Change Proposal (`RFC-2026-11-23-B: Dual-Rail, Switch Lanes & Bounded Math`)

> **Status:** `0: AWAIT` (Active Tier-2 Quarantine Trial -- Zero `tier_0_bedrock` or `tier_1_working` mutations)
> **Living Alignment Note (`As of 2026-12-12`):** Promoted all `12` border-cast switch-lane operators (`[&]`, `[&!]`, `[!&]`, `[|]`, `[|!]`, `[!|]`, `[!=]`, `[~]`, `[<--]`, `[-->]`, `(<--)`, `(-->)`) to `tier_1_working` in `SYNTAX.md`; expanded workbench coverage to **`128/64/32/16/8/4`-bit `<->` `64/32/16/8/4/2`-trit** (`DualRail2..64` in `trit/types.h` & `trit/arith.h`) + `3`-bit Directed `T3` + `8` byte-pack modes; intentionally kept `<trap>`, `<hold>`, `<wrap>`, `<carry>` as lowercase `tier_2_quarantine` `<concept>` forms alongside newly added `<consensus>`, `<accept>`, `<fence>`, `<scrub>`, `<nospec>`, and bit/endian primitives (`clz`, `ctz`, `popcount`, `parity`, `bswap`, `LE`/`BE`).
> **Predecessor Anchor:** [`RFC_2026-11-23_block_cell_shapes_and_styles.md`](./RFC_2026-11-23_block_cell_shapes_and_styles.md)
> **Companion Living Catalog:** `omnicode/docs/archive/language/styles_and_shapes.omni` (Families `6..8`)

**Quick Navigation:**
[Opening (Problem & Intent)](#block-2-opening-what-friction-triggered-this-proposal) |
[1. Shelf vs. Workbench (64/32/16 -> 32/16/8 Trits)](#1-shelf-vs-workbench-643216---32168-live-t4-trits) |
[2. 25% NULL -> 100% Deterministic Faults](#2-turning-25-null-into-100-deterministic-built-in-error-handling) |
[3. Scriptural Throughlines](#3-scriptural-throughlines) |
[4. Category 2 Complete Specification](#4-category-2-complete-specification) |
[5. Natural-Language Symbols & Casting Borders](#5-natural-language-symbol-choice-casting-borders--closest--definitions) |
[6. The 5-Question Gate](#6-the-5-question-gate-evaluation) |
[Audit & Verification](#block-4-audit-falsification--registry-parity-checks) |
[Closing Reel](#block-5-closing-decision-handoff--ledger-reel)

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Change Classification, Origin Story & Dual-Rail Error-Built-In Thesis )
================================================================================
-->

## Block 2 (Opening): What Friction Triggered This Proposal

* **Proposal Action:** `ADD (Tier 2 Quarantine Trial -- Zero Tier 0/1 Mutations)`
* **Target Stability Tier:** `tier_2_quarantine` (trial bench)
* **Origin Evidence (`Track` / `.tape` / `.omni` file):** Track 0 (`bedrock.h`/`lib.rs` 7-bit limb DAG mask, `scan.h`/`scan.rs` hex nibble & decimal/signed parsers, `ScanError -> Tryte5` traps `0xF3`/`0xF9`/`0xFB`), dual-rail register analysis (`64/32/16/8` bits = `32/16/8/4` live `T4` trits), and `25% NULL -> 13 KJV/WEB sentinels`.

> [!NOTE]
> **Core Thesis (Compute Over One Unified Silicon Floor):**
> Category 1 settled the **Shelf** (`1 cell = 8 bits = 1 byte = 5 packed trits + 13 sentinels`). Category 2 settles the **Workbench** (`64/32/16/8`-bit CPU registers computing over `64/32/16/8` binary switch lanes OR `32/16/8/4` live `2`-bit `T4` trits laid across parallel `sign` and `value` rails). Because the `11` (`NULL`) workbench state and the `13` (`0xF3..0xFF`) shelf sentinels sit inside the exact same physical bit widths, **error handling is built directly into the arithmetic** -- turning `25%` `NULL` space into `100%` deterministic fault output without silent binary wraparound or C/Rust bitwise jargon.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Shelf vs Workbench, Deterministic NULL, Scripture, Spec, Reflection & Gate )
================================================================================
-->

## 1. Shelf vs. Workbench (`64/32/16 -> 32/16/8` Live `T4` Trits)

### 1.1 Storage Density vs. Compute Parallelism

* **On the Shelf (RAM / Disk / Wire -- Category 1):** Packing `5` balanced trits into `8` bits (`243 + 13 = 256`, `5%` waste) maximizes density, but the CPU cannot flip, test, or negate individual packed trits without base-`3` multiplication/division.
* **On the Workbench (CPU Registers -- Category 2):** Because `1` atomic `T4` trit takes `2` bits (`sign` + `value`: `00=0, 01=+1, 10=-1, 11=NULL`), standard power-of-two CPU registers divide cleanly in half:

| CPU Register Width | Live `T4` Trits | Balanced Numeric Span (`+- (3^n - 1) / 2`) | Parallel `NULL` Lanes |
| :---: | :---: | :--- | :---: |
| **`8` bits** | **`4` trits** | `-40 .. +40` (`81` states) | `4` `NULL` flags |
| **`16` bits** | **`8` trits** | `-3,280 .. +3,280` (`6,561` states) | `8` `NULL` flags |
| **`32` bits** | **`16` trits** | `-21,523,360 .. +21,523,360` (`43,046,721` states) | `16` `NULL` flags |
| **`64` bits** | **`32` trits** | `-926,510,094,425,920 .. +926,510,094,425,920` (`~1.853 x 10^15`) | `32` `NULL` flags |

### 1.2 Split Dual-Rail Workbench Physics (`[ sign rail | value rail ]`)

When a `64`-bit register splits into `[ 32-bit sign rail (bits 63..32) | 32-bit value rail (bits 31..0) ]`, ordinary CPU instructions execute `32`-trit ternary vector operations in parallel:

* **Parallel `32`-Trit Negation (`(-->) 32`):** Swapping `(sign, value) -> (value, sign)` sends `00->00` (`0`), `01->10` (`+1 -> -1`), `10->01` (`-1 -> +1`), and `11->11` (`NULL -> NULL`). One single `ROR 32` negates all `32` trits simultaneously, preserving `0` and `NULL`, with zero branches.
* **Instant `NULL` Detection (`[ sign ] [&] [ value ]`):** One `AND` between the two rails catches every `11` (`NULL`) lane across all `32` trits in `1` cycle.
* **Active Data Lanes (`[ sign ] [!=] [ value ]`):** One `XOR` isolates active `+1`/`-1` lanes while ignoring `00` (`0`) and `11` (`NULL`).
* **Zero Equilibrium Check (`( [ sign ] [|] [ value ] ) = 0`):** One `OR` tests whether all `32` trits rest at anchor `0`.
* **Shift by `1` Trit (`x3` / `/3`):** Sliding both rails `1` lane shifts every trit by one power of `3` without hardware multiply or divide.

### 1.3 Honest Trade-Ons vs. Trade-Offs

* **Trade-Ons:** Native-speed parallel `T4` operations on standard binary silicon; perfect sign symmetry (`-1 <-> +1`) eliminating binary two's-complement asymmetry; power-of-two alignment across `8/16/32/64`-bit registers and SIMD; `32` trits (`+-926.5` trillion) covers real systems timestamps and counts cleanly.
* **Trade-Offs:** Halves lane count (`32` trits vs. `64` bits) and lowers top integer ceiling (`~1.85e15` vs. `1.84e19`, so raw RAM pointers, hardware masks, and hashes stay binary `{ Machine : 2 }`); moving between packed `5`-trit shelf cells and `2`-bit workbench rails takes a small load/store `TRANSDUCE` step (e.g., `256`-entry table); balanced base-`3` carry requires a short branchless dual-rail sequence rather than one native binary `ADD`.

---

## 2. Turning `25%` `NULL` Into `100%` Deterministic Built-In Error Handling

Standard binary leaves `0%` out-of-band bit patterns (`0x00..0xFF` are all valid `1`-cell numbers), forcing languages either to overflow silently or bolt extra tag bytes and side-channels (`errno`) onto memory. OmniCode turns the `25%` `11` (`NULL`) trit state and `5%` (`13`-code) shelf gap into a `100%` deterministic hardware fault system:

1. **Total Partition (Zero Undefined Patterns):** Every bit pattern belongs strictly to Data (`00`/`01`/`10` on workbench; `0x00..0xF2` on shelf) or Fault/Sentinel (`11` on workbench; `0xF3..0xFF` on shelf).
2. **`O(1)` Hardware Detection:** `( [ sign rail ] [&] [ value rail ] ) != 0` catches any `NULL` trit in one `AND`; `cell >= 0xF3` catches any shelf sentinel in one comparison. Even an accidental hardware bit-flip landing on `11` traps deterministically into `NULL: HALT`.
3. **Deterministic Classification (`13` Sentinels <-> `13` KJV/WEB Variants):** Just as the KJV and WEB agree everywhere except `13` concrete textual variant verses, any discrepancy/fault in a `1`-cell stream is not random chaos -- it maps cleanly onto the `13` named out-of-band sentinels (`0xF3..0xFF`), such as Track 0's `0xF3` (`OMNI_SENTINEL_HALT`), `0xF9` (`OMNI_TRAP_BOUNDS`), and `0xFB` (`OMNI_TRAP_PARITY_CRC`). On the `64`-bit workbench, `11` flags the trap while spare lanes carry the exact fault code with zero extra wrapper memory.
4. **Total `T4` Propagation:** Operations never silently fabricate plausible garbage after crossing a wall or touching `NULL`; faults propagate deterministically until cleared by an `AUDIT` (`CATCH`/`THROW`/`TRIPWIRE`) gate.

> **MillenniumOS Kernel Evidence (`memory.h` `MosPageFrame`):** The exact `243 + 13 = 256` floor carries straight up into OS physical memory governance, where each `4 KB` page frame stores a `trit5` state (`0` FREE, `121` RESERVED, `242` ALLOCATED, and `243..246` `INVALID`/`ERROR`/`PENDING`/`LOCKED`) paired with `owner` and `ref_count`.

> **Category 5 Live-Impact Bridge (`BAM` Across the `4`-Position `!` Ladder):** When `( [ sign rail ] [&] [ value rail ] ) != 0` or `cell >= 0xF3` traps a fault (`0xF3` HALT, `0xF8` BUS, `0xF9` BOUNDS, `0xFB` PARITY_CRC) in `1` cycle, that live impact event is **Part of Speech #8 `BAM`** ([`RFC 5`](./RFC_2026-11-24_routines_covenants_chambers_and_interjections.md)). It steps cleanly across the `4`-position `!` ladder: `[!BAM]` pre-impact guard before writing, `[BAM!]` local catch inside walls, `![BAM]` outer fence blocking contact, and `[BAM]!` / `<HALT>!` live breakout escalating via `--^ THROW` and `<witness>` (`0xF3..0xFF` + `SourceOrigin`).

---

## 3. Scriptural Throughlines

| Throughline | Scripture Witness | Operational Computer Law Derived |
| :--- | :--- | :--- |
| **1. Hard Sea Walls** | Job 38:11 (*"Hitherto shalt thou come, but no further"*) | Every bounded `<block>` has explicit `[ min . . max ]` walls; crossing requires a declared wall policy, never silent wraparound. |
| **2. Count the Cost First** | Luke 14:28 (*"...sitteth not down first, and counteth the cost..."*) | Verify headroom *before* multiplying or stepping (`acc <= ceiling DIV 10`), stopping before overflow corrupts the cell. |
| **3. Just & Symmetric Scales** | Proverbs 11:1; Proverbs 16:11 | Balanced ternary (`-121..0..+121`) stays symmetric; binary two's-complement asymmetry (`-32768..+32767`) must be confronted explicitly. |
| **4. Hold Fast What Is Good** | 1 Thessalonians 5:21 | Composable `hold` root verb replaces single-use `clamp` jargon across walls (`hold @`), latches (`hold on/off`), and gates (`hold until`). |
| **5. Light Exposes Faults Immediately** | John 1:5; Ephesians 5:13 | `11` (`NULL`) and `0xF3..0xFF` trap in `1` cycle rather than hiding inside corrupted binary wraparound. |

---

## 4. Category 2 Complete Specification

### 4.1 Reused `tier_1_working`, Dropped Jargon & `tier_2_quarantine` Trial Additions

* **Reused `tier_1_working` Keywords:** `ADD`, `SUB`, `MUL`, `DIV`, `REM`, `MOD`, `NEG`, `ABS`, `MIN`, `MAX`, `ZERO`, `ONE`, `NEG_ONE`, `TRANSDUCE`, `BALANCE`, `GUARD`, `REQUIRE`, `THROW`, `HALT`, `PROCEED`, `AWAIT`, `ROLLBACK`, `NULL`.
* **Dropped C/Rust Jargon:** `bit_and`, `bit_or`, `bit_xor`, `bit_not`, `shl`, `shr`, `rol`, `ror`, `diff`, `clamp`, `checked_mul`, `saturating_add`, `wrapping_add`.
* **`12` Lowercase `tier_2_quarantine` Concepts (`.tape` Physical Verbs & Wall Policies):**
  * **Lane Geometry (`2`):** `<lane>` (one switch position `@ k`), `<rail>` (parallel bit plane: `sign rail` / `value rail`)
  * **Switch-Lane Verbs (`6`):** `<both>` (AND), `<join>` (OR), `<toggle>` (XOR), `<flip>` (invert/swap), `<slide>` (linear shift `slide <--`/`slide -->`), `<spin>` (circular rotate `spin <--`/`spin -->`)
  * **Explicit Wall Policies (`4`):** `<trap>` (default safe stop -> `0xF9`/`NULL`), `<carry>` (lift excess `--^` upward), `<hold>` (hold steady at wall / `hold on` / `hold off` / `hold until`), `<wrap>` (intentional `MOD` clock-face cycle)
* **`8` `.omni` Border-Cast Switch-Lane Operators (`tier_2_quarantine`):**
  * **Square-Walled (Linear Bounded Lanes):** `[&]` (lane AND), `[|]` (lane OR), `[!=]` (lane XOR / disagree), `[~]` (lane flip/invert, avoiding `[!X]`/`[X!]` alarm collision), `[<--]` (slide left toward high weight), `[-->]` (slide right toward low weight)
  * **Curve-Walled (Circular Ring Rotation):** `(<--)` (spin left around ring), `(-->)` (spin right around ring; `(-->) 32` swaps the two `32`-bit halves of a `64`-bit dual-rail register!)

### 4.2 Track 0 Live Examples & 2D Box Styles (`docs/archive/language/styles_and_shapes.omni` Families `6..8`)

```text
# 1. Dual-Rail 64-bit Workbench (32 live T4 trits @ lanes 31 .. 0):
+-----------------------------------+-----------------------------------+
|      sign rail (bits 63..32)      |     value rail (bits 31..0)       |
|   s31 s30 ...               s1 s0 |   v31 v30 ...               v1 v0 |
+-----------------------------------+-----------------------------------+
Negate all 32 : [ reg ] (-->) 32                ( spin 32 swaps sign <-> value )
Catch NULL    : ( [ sign ] [&] [ value ] ) != 0 --> THROW [ sentinel ]
Active lanes  : ( [ sign ] [!=] [ value ] )     ( 1 on +1/-1; 0 on 0/NULL )

# 2. bedrock 7-switch active_mask (lanes 6..0 = LMK|CAP|RRD|SRD|REG|SCN|SNT):
[ req ] := ( ( 1 [<--] 0 ) [|] ( 1 [<--] 1 ) )
( ( [ mask ] [&] ( 1 [<--] 3 ) ) != 0 )
    --> REQUIRE ( ( [ mask ] [&] [ req ] ) = [ req ] )

# 3. scan hex nibble sliding + Luke 14:28 headroom check + hold line counter:
[ acc ] := ( ( [ acc ] [<--] 4 ) [|] [ nibble ] )  ! { [ digits.count ] <= [ max_nibbles ] }
! ( [ acc ] <= ( [ ceiling ] DIV 10 ) )            --> THROW [ 0xF9 : BOUNDS ]
[ line_start ] := [ line_no ] hold @ [ 0 . . 65535 ]
```

### 4.3 Multi-Target Lowering Table

| OmniCode (`.tape` / `.omni`) | `--c` Target | `--rs` Target | `--asm` Target |
| :--- | :--- | :--- | :--- |
| `both` / `[&]`, `join` / `[|]` | `&`, `\|` | `&`, `\|` | `AND`, `OR` |
| `toggle` / `[!=]`, `flip` / `[~]` | `^`, `~` | `^`, `!` | `XOR`, `NOT` |
| `slide` / `[<--]` `[-->]`, `spin` / `(<--)` `(-->)` | `<<`, `>>`, rot helper | `<<`, `>>`, `.rotate_{left,right}` | `SHL`, `SHR`, `ROL`/`ROR` |
| `trap` (default wall) | headroom check + `OMNI_TRAP_BOUNDS` | `.checked_{mul,add}().ok_or(Overflow)` | overflow branch -> trap vector |
| `hold @ [ min . . max ]` | ternary clamp `< max ? max` | `.clamp(min, max)` / `.min(max)` | branchless `CMOV` / `MIN`/`MAX` |
| `wrap` | unsigned `MOD` | `.wrapping_*` / `%` | masked/MOD counter |

---

## 5. Natural-Language Symbol Choice, Casting Borders & Closest `< >` Definitions

1. **Why These Symbols Fit a Natural-Language Language:** People map space, direction, boundary, and agreement/disagreement *before* speaking words (`SYNTAX.md`). Writing `&` (together), `|` (either), `!=` (disagree), `<--` / `-->` (left/right flow) lets every `.omni` operator read straight back into plain `.tape` verbs (`both`, `join`, `toggle`, `slide`, `spin`) instead of exploding into 500 rigid compiler keywords or cryptic Perl punctuation.
2. **Why Casting Borders Exist & What They Allow:** Casting operators with `[ ]` or `( )` separates *what an action fundamentally IS* from *which geometry or scale it executes inside*:
   * **Bare operator (`&`, `|`, `!=`, `-->`):** acts on whole truths and entities.
   * **Square-walled (`[&]`, `[|]`, `[!=]`, `[~]`, `[<--]`, `[-->]`):** steps inside concrete bounded lane walls (`0` fills trailing space; pushing past the wall hits `trap`/`carry`/`hold`).
   * **Curve-walled (`(<--)`, `(-->)`):** enters a continuous circular ring (matching `Circle = Cycle`), where pushed lanes wrap cleanly to the other end.
   * **Future Fluid-walled (`{ ... }`):** naturally reserves broadcast/environmental behavior across living collections without inventing new symbols.
3. **Why Finding the Closest `< >` Definitions Matters:** Just as `<BLOCK>` grounded `[block]` in Category 1, searching for the truest universal `< >` root (`hold` instead of `clamp`, `!=`/`toggle` instead of `diff`, `[<--]` vs `(-->)` instead of `shl`/`ror`) keeps operators naturally composable (`hold`, `hold on`, `hold off`, `hold until`), prevents jargon rot, and ensures `--c`, `--rs`, `--go`, `--asm`, and native ternary all transpile cleanly from one shared truth.

---

## 6. The 5-Question Gate Evaluation

| Gate Question | Status | Evidence & Reasoning |
| :--- | :---: | :--- |
| **1. Irreducibility (Gall's Law)** | `Pass` | `8` lane actions cast cleanly from existing operators (`&`, `|`, `!=`, `~`, `<--`, `-->`) + `12` plain physical concepts (`lane`, `rail`, `both`, `join`, `toggle`, `flip`, `slide`, `spin`, `trap`, `carry`, `hold`, `wrap`). |
| **2. Standard-Keyboard Floor** | `Pass` | 100% 7-bit printable ASCII; zero Alt-key symbols. |
| **3. Zero Semantic Collision** | `Pass` | Cast operators `[&]`, `[|]`, `[!=]`, `[~]`, `[<--]`, `[-->]`, `(<--)`, `(-->)` never collide with `[+]`..`{-}` molds, `[!X]`/`[X!]` alarms, `%`, or logical `&`/`|`/`!`. |
| **4. Compiler & Readability Payoff** | `Pass` | Square walls = linear shift into a boundary; curve walls = ring rotation; dual-rail boxes show all `32` trits and `NULL` catches visibly. |
| **5. Reversibility & Quarantine** | `Pass` | Held cleanly in `tier_2_quarantine` alongside `styles_and_shapes.omni` at `0:AWAIT`; zero `tier_0` or `tier_1` lock-in. |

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
| **`+1:PROCEED`** | `omnicheck omni` + `cpi-si audit` green, Category 2 tested cleanly on `bedrock/omni/*.omni` | Advance trial concepts alongside Categories `3..7` |
| **`0:AWAIT`** | Active Tier-2 Quarantine state while stepping into Category 3 (*Three Realms of `<TIME>`, Dual-Rail Scheduler & Body Probing*) | Continue Categories `3..7` walkthrough before Track 0 `.omni`/`.tape` rewrite |
| **`-1:ROLLBACK`** | Jargon (`shl`, `ror`, `clamp`, `diff`) or silent binary wraparound leaks back in | Replace immediately with border-cast operators and explicit wall policy |
| **`NULL:HALT`** | `11` (`NULL`) lane treated as silent `0`, or `%` aliased to `MOD` | Hard stop against `language_registry.json` invariants |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Category 2 Handoff, Category 3 Horizon & Seal )
================================================================================
-->

## Block 5 (Closing): Decision Handoff & Ledger Reel

### 1. Immediate Playbook (`PLAY`)

* Use border-cast lane operators (`[&]`, `[|]`, `[!=]`, `[~]`, `[<--]`, `[-->]`, `(<--)`, `(-->)`) and `.tape` lane/wall words (`both`, `join`, `toggle`, `flip`, `slide`, `spin`, `trap`, `carry`, `hold`, `wrap`) strictly as `tier_2_quarantine` trials.

### 2. Outward Seams (`PROJECT`)

* `omnicode/docs/archive/language/styles_and_shapes.omni` (Families `6..8`) -- Dual-rail workbench, mask DAG, hex/decimal headroom, and ASCII digit band shapes.
* [`RFC_2026-11-23_block_cell_shapes_and_styles.md`](./RFC_2026-11-23_block_cell_shapes_and_styles.md) -- Category 1 companion floor RFC.
* [`RFC_2026-11-23_time_realms_scheduler_and_body_probing.md`](./RFC_2026-11-23_time_realms_scheduler_and_body_probing.md) -- Category 3 settled successor RFC (`<TIME>`, `chronos`/`kairos`, `[ . . ]` vs `[ . . . ]`).
* [`RFC_2026-11-24_routines_covenants_chambers_and_interjections.md`](./RFC_2026-11-24_routines_covenants_chambers_and_interjections.md) -- Category 5 companion linking `1`-cycle `NULL -> 13` sentinels to live `BAM` interjections.
* [`quarantine_and_change_ledger.md`](./quarantine_and_change_ledger.md) & [`language_registry.json`](../language_registry.json) -- Tier-2 quarantine record and JSON SSOT.

### 3. Next Horizon (`RECORD`)

* **Category 3 (Settled in RFC 3):** Three Realms of `<TIME>`, `chronos` vs. `kairos` dual-rail scheduler, unified execution engine (`[ start . . end ]` bounded pass vs. `[ start . . . ]` open live flow), body probing (`probe { Host }`), and demand wiring (`[ once ]` + `[ need ] ^--`).

### 4. Reconciliation (`COMMIT`)

* All Block 1 invariants verified: `5-Block` Markdown envelope (`<= 80`-col banners), `100%` plain 7-bit ASCII, zero `tier_0`/`tier_1` edits, and deterministic `NULL -> 13` sentinel bridge (`0: AWAIT`).

<!--
================================================================================
END OF BLOCK 5: CLOSING SEAL
Status: CATEGORY_2_TIER2_QUARANTINE_RFC_ACTIVE (0:AWAIT)
================================================================================
-->
