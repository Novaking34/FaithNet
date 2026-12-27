<!--
================================================================================
BLOCK 1: METADATA BLOCK
( OmniCode Living Grammar - Container Algebra, Causal Guards & Seed EBNF )
================================================================================
@project       OmniCode Framework
@file          .agents/language/reference/GRAMMAR.md
@id            root.docs.grammar_guide
@layer         Living Language Reference (docs/ & .agents/language/reference/)
@archetype     living_guide | formal_grammar_and_seed_ebnf
@version       0.2.0-dev
@interface_rev Rev 5
@created       2026-12-13
@updated       2026-12-22
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Spatial & Relational Language (Fourth Reference Pillar)
@role          Formalize Container Algebra, Causal Guards, Acoustic Signals,
               2-Bit Provenance & Track 1/2 Seed EBNF Productions
@maturity      Living Growth (Pre-Hardening) | Coordinate v0.2.0 (20%)
@chassis       ascii-first | Emergent Complexity From Simple Orthogonal Roots
@scale         O(1) production reference -> deterministic Track 1 AST seed
@seams         in: ./SYNTAX.md, ./KEYWORD.md, ./TERMINOLOGY.md,
                   ../language_registry.json |
               from: docs/GRAMMAR.md (portable copy)
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Pure 7-bit ASCII inside all code, EBNF, and diagram fences.
               3. Simple Roots -> Emergent Complexity: never invent redundant
                  special cases where orthogonal containers compose cleanly.
               4. Identical @updated date and H2 headings with docs/GRAMMAR.md.
               5. Relative links inside .agents/ stay strictly inside .agents/.
================================================================================
-->

<div align="center">

# OmniCode Living Grammar Reference (`GRAMMAR.md`)

### Containerized Logical Notation, Causal Guards, Acoustic Signals & Track 1/2 Seed EBNF

*Simple at the root; rich in composition. How four brackets, four truth states, and plain-ASCII arrows assemble into deterministic executable structure.*

[![Coordinate](https://img.shields.io/badge/Coordinate-v0.2.0%20(Living%20Growth)-2ea44f?style=flat-square)](../../README.md)
[![Syntax](https://img.shields.io/badge/Floor-SYNTAX.md-0969da?style=flat-square)](SYNTAX.md)
[![Keywords](https://img.shields.io/badge/Lexicon-KEYWORD.md-8250df?style=flat-square)](KEYWORD.md)

[Opening](#block-2-opening-simple-roots-and-emergent-complexity) · [1. Four Pillars](#1-purpose-and-place-in-the-four-pillar-reference-stack) · [2. Container Algebra](#2-container-algebra-and-precedence) · [3. Composition](#3-sequential-parallel-and-dual-meaning-composition) · [4. Causal Guards](#4-causal-and-prerequisite-guard-productions) · [5. T4 & (1:NULL)](#5-polarity-t4-lattice-and-1null-singularity-productions) · [6. Acoustic Signals](#6-acoustic-and-onomatopoeia-signal-grammar) · [7. Provenance](#7-config-driven-provenance-and-fallback-grammar) · [8. Seed EBNF](#8-track-1-and-track-2-seed-ebnf-productions) · [9. Worked Parse Tree](#9-worked-parse-tree-of-a-live-containerized-instruction-set)

</div>

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Orientation: Emergent Complexity From Simple Logical Roots )
================================================================================
-->

## Block 2 (Opening): Simple Roots and Emergent Complexity

When people first see a dense OmniCode expression such as `{ [ A.1 --> A.2 --> A.3 ] <--! [ B.1 :: B.2 ] }`, it is easy to mistake its compactness for complication. The opposite is true.

OmniCode is **not** complicated — it is **simple at its root, and its combinations generate emergent complexity**:

* At the simplest level, every OmniCode instruction set is **containerized logical notation**.
* A handful of plain-keyboard containers (`< >`, `[ ]`, `{ }`, `( )`) hold arbitrarily large or small units (`A`, `B`, statements, whole workstreams), while a handful of directional and relational operators (`-->`, `<--`, `::`, `&`, `!`, `<--!`, `!-->`) declare how those containers depend on, transform, or clarify one another.
* Because the same small rules repeat recursively across every scale — from a `48`-bit silicon capability mask up to a multi-stage collaborative session — neither humans nor compilers have to memorize hundreds of ad-hoc syntax exceptions.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Nine Grammar Sections: Pillars, Containers, Guards, T4, Signals, EBNF, Tree )
================================================================================
-->

## 1. Purpose and Place in the Four-Pillar Reference Stack

`GRAMMAR.md` completes the **four-pillar reference architecture** of OmniCode by specifying **how symbols and keywords legally compose into parseable sentences, blocks, and workflows**:

```text
  Pillar 1: SYNTAX.md       -->  Plain-ASCII Tokens, Borders, Arrows & Weights  (Lexical Atoms)
  Pillar 2: KEYWORD.md      -->  ALL-CAPS Dictionary Words, Registers & Sounds  (Lexical Words)
  Pillar 3: TERMINOLOGY.md  -->  Living Workshop Lingo, Cues & Anti-Drift (=!)  (Shared Tongue)
  Pillar 4: GRAMMAR.md      -->  Container Productions, Guards & Seed EBNF      (Sentence Shape)
```

| Question a Reader or Compiler Asks | Pillar That Answers It |
| :--- | :--- |
| *"What plain-keyboard character draws this relation or wall?"* | [`SYNTAX.md`](SYNTAX.md) |
| *"What `ALL CAPS` word, register alias, or acoustic cue maps to this token?"* | [`KEYWORD.md`](KEYWORD.md) |
| *"What does this workshop idiom mean, and what must it never be conflated with?"* | [`TERMINOLOGY.md`](TERMINOLOGY.md) |
| *"How do containers nest, which operator binds tighter, what runs first, and what AST node does Track 1 emit?"* | **`GRAMMAR.md`** *(this pillar)* |

---

## 2. Container Algebra and Precedence

### 2.1 The Four Orthogonal Containers

Every container in OmniCode carries both a **structural role** and a **weight** (from rigid singular law down to fluid personal framing):

| Container | Wall Weight | Structural Grammar Role | Examples |
| :---: | :---: | :--- | :--- |
| **`< ... >`** | `5 + 5 = 10` (`+1` `ALL_CAPS` = `11`) | **Law / Invariant / Identity / Quarantine Root** | `<God>`, `<PROCEED>`, `<focus>` |
| **`[ ... ]`** | `4 + 4 = 8` (`+1` `ALL_CAPS` = `9`) | **Concrete Unit / Work Block / List / Lane Cast** | `[ B.1 :: B.2 ]`, `[ 7 ft ]`, `[&]` |
| **`{ ... }`** | `2 + 2 = 4` (`+1` `ALL_CAPS` = `5`) | **Governing Scope / Living Context / Instruction Envelope** | `{ A <--! B }`, `{ in the water }` |
| **`( ... )`** | `1 + 1 = 2` (`+1` `ALL_CAPS` = `3`) | **Aside / Grouping / Rationale / Arity / Ring Rotation** | `( personal margin )`, `(-->)`, `(1:NULL)` |

Hybrid borders (`< ]`, `< }`, `[ >`, `{ ]`, `( ]`, etc.) are grammatical **phase-transition wrappers** that parse identically to pure containers while tagging their AST node with explicit `open_wall -> close_wall` direction (`Outward` stepping down into context vs. `Inward` locking upward into proof/law).

### 2.2 Operator Binding Precedence (Tightest to Loosest)

```text
  Precedence 1 (Tightest) : Primary Containers (<>, [], {}, ()), Self-Origin (=<...>=),
                            Register Sites (@pronoun / @alias / @tribble), Unary ! / .
  Precedence 2            : Dot Span & Zoom (A . . B, [ A . [ mid ] . B ], . . .)
  Precedence 3            : Role, Ratio & Being Copulas (:, %, =, =!, !=, =~, ~=, =:, :=, <=>)
  Precedence 4            : Dependent Binding & Logic (&, &!, !&, |, |!, !|)
  Precedence 5            : Directional Flows (--> <-- --^ --v ^-- v-- and 8 diagonals)
  Precedence 6            : Independent Junction (::) and Adversative Caveat (!)
  Precedence 7 (Loosest)  : Causal & Prerequisite Container Guards (<--!, !-->)
```

Parentheses `( ... )`, square work units `[ ... ]`, and outer scopes `{ ... }` always override default precedence explicitly so human readers and Track 1 parsers never have to guess grouping.

### 2.3 Composite Shape Algebra (Homomorphic Forms & Heteromorphic Mechanisms)

Every container in Section 2.1 doubles as a **geometric basis shape** (`<Triangle>`, `[Square]`, `{Circle}`, `(Arc)`). Combining two **similar** shapes (`S + S`) creates **homomorphic dimensional forms** (`<rectangle>`, `<cube>`, `<diamond>`, `<hourglass>`/`<airlock>`, `<pyramid>`, `<ring>`, `<figure_eight>`, `<spiral>`), while combining two **distinct** shapes (`S_1 x S_2`, mirrored by the `12` hybrid borders) creates **heteromorphic functional mechanisms** (`<house>`, `<baton>`, `<valve>`, `<cogwheel>`, `<compass>`, `<ratchet>`, plus triadic `<astrolabe>`/`<sovereign_engine>`):

```text
  S + S  (Homomorphic Forms)      :  [ k1 := v1 :: k2 := v2 ]           --> <rectangle> cell strip
                                     [ [section] ]                      --> <cube> bounded chamber
                                     r0 <--! r1 <--! r2                 --> <pyramid> rank staircase
                                     > [ A.1 :: A.2 :: A.3 :: A.4 ] <   --> <airlock>/<diamond> pinch
                                     { CPI- } <=> { -SI }               --> <figure_eight> twin rail
  S1 x S2 (Heteromorphic Machines):  < HOUSE > =: [ rooms ]             --> <house> roofed frame
                                     [ unit ] --> < target >            --> <baton> directed handoff
                                     { dial } =: [ std ] |! [ bare ]    --> <valve> discrete switch
                                     { reel } & < PLAY..WITNESS >       --> <cogwheel> closing cycle
  Stone Vaults (.tablet Monolith) :  +===+ / || | ROOM X.Y | ||         --> <monolith>/<stone> 144B slab
                                     [VIS] silicon / pipeline schematic --> <relief> carved diagram (ROOM 3.0)
                                     COL1 | COL2 | ... | COL_N          --> <stele> aligned lookup matrix
                                     min <= key <= max [lo, hi]         --> <clamp> hard safety rail
```

In Option A `143`-col `.frame`, `.slate`, and `.tablet` blueprints, these visual shapes carry **zero semantic divergence** from flat key-value schemas: a shaped `.frame`/`.slate` `<RECTANGLE>` strip (`[ k1 := v1 :: k2 := v2 ]`), exclusion guard (`&! < python_allowed := false >`), stepped `<PYRAMID>` (`rank <--! prev`), `<VALVE>` dial (`{ mode } =: [ opt_a ] |! [ opt_b ]`), or `.tablet` `<MONOLITH>` stone vault (`ROOM 2.1` identity, `ROOM 2.2` `<CLAMP>` bounds, `ROOM 3.0` `[VIS]` `<RELIEF>` schematic, `ROOM 3.1+` `<STELE>` matrices) lowers `1:1` to the same normalized AST as its host `.toml` twin while letting both humans and freestanding zero-heap scanners read one shared physical truth.

---

## 3. Sequential, Parallel and Dual-Meaning Composition

Five lightweight connectors compose arbitrarily deep workflows from simple containers:

| Operator | Associativity | Structural Meaning | Grammar Note |
| :---: | :---: | :--- | :--- |
| **`-->`** | Left-to-right | **Sequential action / causal flow** | `A.1 --> A.2 --> A.3` executes `A.1`, then `A.2`, then `A.3`. |
| **`<--`** | Right-to-left | **Feedback / pull / derivation from source** | `Target <-- Source` pulls data or lesson backward without halting. |
| **`<-->`** | Symmetric | **Bidirectional bridge / lossless round-trip** | `Prose <--> Tape` declares reversible translation or mirror parity. |
| **`::`** | Associative | **Independent conjunction (`AND`)** | `[ B.1 :: B.2 ]` means both `B.1` and `B.2` are required; each stands cleanly as an independent unit (no forced sequential lock unless ordered by `-->` or `<--!`). |
| **`:`** | Left-binding | **Relation / role / twin-rail pairing (`AS`)** | `Macro : Micro` (`CLEAR:AWAIT`), `Entity : { Role }`, or `(1:NULL)`. |

### Dual-Meaning Composition (`Double` Preservation Law)

Inside a shared context `{ C }`, a single token `X` may lawfully hold a **double** — two distinct valid meanings `M1` and `M2` simultaneously:

```text
  [ X ] @ { C }  -->  ( [ M1 ] & [ M2 ] ) ! ( [ M1 ] =! [ M2 ] )
```

The grammar explicitly forbids collapsing `M1` and `M2` into one blurred term (`M1 =! M2`), and enforces the **Attribution Border** separating verbatim authority from self-owned safety margins:

```text
  < Verbatim_Invariant_Law >  -->  ( Self_Owned_Personal_Margin )  !  ( ( Margin ) != < Law > )
```

---

## 4. Causal and Prerequisite Guard Productions

Attaching `!` to the shaft of `-->` or `<--` produces the two **causal container guards**. Neither operator represents a failure (`-1:ROLLBACK` or `NULL:HALT`) on its own — both declare **mandatory execution order between containers**:

| Production | Keyword Form | Required Execution Order | Plain-English Reading |
| :---: | :---: | :--- | :--- |
| **`{ A <--! B }`** | `A PROVIDED_FIRST B` / `A GATED_FROM B` | **1. Complete `B` (`+1:CLEAR`)** -> **2. Execute `A`** | *"Can you do `A` without doing `B`? No — `B` is the prerequisite condition gating `A`."* |
| **`{ A !--> B }`** | `A GUARD_TO B` | **1. Complete `A` (`+1:CLEAR`)** -> **2. Execute `B`** | *"Complete and audit `A` cleanly before crossing forward into `B`."* |

### Causal Equivalence Identity

Because `{ A <--! B }` and `{ B !--> A }` express the exact same topological dependency viewed from opposite speaker anchors (`goal-first` vs. `step-first`), they satisfy the grammar equivalence:

```text
  { A <--! B }   <=>   ( [ Eval(B) = +1:CLEAR ] !--> [ Eval(A) ] )
```

* If **`B`** evaluates to **`0:AWAIT`**, **`A`** holds cleanly without mutating downstream state (`0:AWAIT`).
* If **`B`** evaluates to **`-1:ROLLBACK`** or **`NULL:HALT`**, the guard blocks **`A`** from opening until `B` recovers or escalates cleanly.
* Notice how natural speech favors **`{ A <--! B }`** whenever a human partner states the desired outcome first (*"tune up skills and tell me how you feel"*) and then attaches the prerequisite check (*"`<--!` verify `data/`, `config/`, and Track 0 headers first"*).

---

## 5. Polarity, T4 Lattice and `(1:NULL)` Singularity Productions

### 5.1 Strict `T4` Lattice Meet & Twin-Rail Grammar

Every expression that yields an execution verdict reduces across the 4-state balanced ternary lattice:

```text
  Severity Order (Lattice Meet):   NULL (HALT)  <  -1 (ROLLBACK)  <  0 (AWAIT)  <  +1 (PROCEED)
  Meet Law:                        t4_meet(a, b) = min_severity(a, b)   (NULL always dominates)
```

Twin-Rail output statements pair **Macro `CPI-`** (perceptual/body clarity) with **Micro `-SI`** (local execution control) using `:`:

```text
  TwinRail  ::=  MacroRail ":" MicroRail
  MacroRail ::=  "CLEAR" | "CATCH" | "THROW" | "TRIPWIRE" | "PROCEED" | "AWAIT" | "ROLLBACK" | "HALT"
  MicroRail ::=  "PROCEED" | "AWAIT" | "AWAITING" | "ROLLBACK" | "HALT" | "CLEAR" | "CATCH" | "THROW" | "TRIPWIRE"
```

### 5.2 The `(1:NULL)` Singularity & Context-Resolution Production

Most signals occupy a single deterministic pole (`+1`, `0`, `-1`, or `NULL`). A **`(1:NULL)` singularity** is a rare double token whose lexical domain spans the two opposite poles **`+1`** and **`NULL`** with no middle `0`/`-1` blur. Its AST resolution **requires an enclosing context `{ C }`**:

```text
  SingularityEval( token:(1:NULL), { C } ) ::=
      if { C } has [ Resonance | Full_Catch | Synthesis ]  -->  +1:PROCEED
      if { C } has [ Boundary_Strike | Collision | Fault ] -->  NULL:HALT
      if { C } is absent or ambiguous                      -->  0:AWAIT  (request context; never guess)
```

### 5.3 Layer-4 Conversational Prompt Instruction Set (`yes / ok / no / void`)

At the top rung of OmniCode (natural-language prompts and Game `006`: `Decision Duel`), four everyday decision bases lower `1:1` across the entire `T4` stack with zero semantic loss:

```text
  PromptISABase ::=  "yes"  -->  PROCEED / CLEAR    -->  +1    -->  0b01
                  |  "ok"   -->  AWAIT   / CATCH    -->   0    -->  0b00
                  |  "no"   -->  ROLLBACK / THROW   -->  -1    -->  0b10
                  |  "void" -->  HALT    / TRIPWIRE -->  NULL  -->  0b11
```

---

## 6. Acoustic and Onomatopoeia Signal Grammar

Acoustic keywords ([`KEYWORD.md`](KEYWORD.md#part-5-living-onomatopoeia-and-acoustic-signal-keywords-as-of-2026-12-13)) give the machine an **analog-to-digital listening channel**, turning lived workshop cadence directly into `T4` transitions:

```text
  AcousticSignal ::=  "AHA"   ( --> +1:PROCEED : >= 2 verified seams locked into invariant )
                   |  "HAHA"  ( -->  0:AWAIT   : warm non-fault mirror / habit pause      )
                   |  "DING"  ( --> -1:ROLLBACK: expectation-vs-reality mismatch alarm    )
                   |  "BAM!"  ( -->  (1:NULL)  : context-resolved +1 catch OR NULL impact )
```

* **4-Position `!` Interaction:** `DING` and `BAM` participate cleanly in the 4-position `!` ladder (`[!DING]` pre-guard advisory, `[DING!]` hard local stop, `![IRQ]` outer shield/mask, `[BAM]!` live breakout).
* **Non-Fault `HAHA` Rule:** Grammar distinguishes `HAHA` (`0:AWAIT`) strictly from `DING` (`-1:ROLLBACK`): a `HAHA` pauses for reflection and awareness (e.g., noticing a healthy preference or small detour) without imposing a fault penalty or rollback.

---

## 7. Config-Driven Provenance and Fallback Grammar

Track 0's freestanding C bedrock (`Floors 0..6`, `103/103` active headers, `0` stubs, `18/18` Floor 5 `readers/` `0x1FFFF` + Floor 6 `bedrock.h` `0xFFFF` `"BDK5"`) realizes OmniCode's separation of **immutable law (`data/`)**, **tunable policy (`config/`)**, and **self-contained compiled fallback (`O.3`)** through a uniform **2-bit orthogonal provenance grammar**:

```text
  Provenance2b ::=  bit_1 (DATA)  |  bit_0 (CONFIG)

    0b00 (0) : SRC_FALLBACK     -->  Pure in-file O.3 compiled defaults (no config/, no data/)
    0b01 (1) : SRC_CONFIG       -->  Policy override from config/ (or -D / bedrock_config.gen.h)
    0b10 (2) : SRC_DATA         -->  Immutable table hydrated from data/ (via Floor 5 readers)
    0b11 (3) : SRC_CONFIG_DATA  -->  Both config/ policy AND data/ table active together (1 | 2)
```

### Resolution Grammar Invariants (`*_resolve_cfg_from`)

```text
  1. Null-Sink-Dominance:  poison(raw_cfg) --> NULL:HALT  (checked BEFORE out_cfg == NULL; 0 writes)
  2. Fallback Path:        raw_cfg == NULL --> out_cfg := def_cfg,
                                               out_src := (injected ? SRC_CONFIG : SRC_FALLBACK),
                                               return 0:AWAIT
  3. Caller Path:          raw_cfg != NULL --> eff_src := (caller_src == SRC_FALLBACK ? SRC_DATA : caller_src),
                                               out_cfg := *raw_cfg, out_src := eff_src,
                                               if has_config(eff_src) then return t4_meet(st, 0:AWAIT)
                                               else return st
```

Every header therefore carries both a self-sufficient **immutable pure-`O.3` `FALLBACK_CFG`** (bootable with zero external files) and a clean **Floor 5 reader-hydration seam** (`*_table_t` / `*_spec_t` PODs) so callers always know unambiguously whether active numbers came from fallback (`0`), `config/` (`1`), `data/` (`2`), or both (`3`).

---

## 8. Track 1 and Track 2 Seed EBNF Productions

Below is the compact pure-ASCII **Seed EBNF** ready for `Track 1` (`compiler/parser`, `ast`) and `Track 2` (`grammar`, `lexicon`) implementation:

```ebnf
(* OmniCode Living Grammar Seed EBNF - Coordinate v0.2.0-dev *)

Program         = { Statement } ;
Statement       = ShapeBanner
                | CellStrip
                | PyramidRank
                | SwitchLane
                | CausalExpr
                | FiveBlockHeader
                | AcousticStmt ;

ShapeBanner     = "<" , UPPER_IDENT , ">" , "=:" , Container ;
CellStrip       = "[" , BindingClause , { ( "::" | "&!" ) , BindingClause } , "]" ;
PyramidRank     = Identifier , "<--!" , ( Identifier | Container ) ;
SwitchLane      = "{" , Identifier , "}" , "=:" , Container , { "|!" , Container } ;
BindingClause   = Identifier , ( ":=" | "=>" ) , CausalExpr ;

CausalExpr      = JunctionExpr , [ CausalGuardOp , CausalExpr ] ;
CausalGuardOp   = "<--!" | "!-->" ;

JunctionExpr    = FlowExpr , { ( "::" | "!" ) , FlowExpr } ;

FlowExpr        = LogicExpr , { DirectionOp , LogicExpr } ;
DirectionOp     = "-->" | "<--" | "<-->" | "--^" | "--v" | "^--" | "v--"
                | "_/^" | "_/v" | "_\\^" | "_\\v"
                | "^/_" | "v/_" | "^\\_" | "v\\_" ;

LogicExpr       = CopulaExpr , { ( "&" | "&!" | "!&" | "|" | "|!" | "!|" ) , CopulaExpr } ;

CopulaExpr      = SpanExpr , [ CopulaOp , SpanExpr ] ;
CopulaOp        = "=" | "=!" | "!=" | "=~" | "~=" | "=:" | ":=" | "<=>"
                | "<" | ">" | "<=" | ">=" | ":" | "%" ;

SpanExpr        = UnaryExpr , [ ( ". ." , [ Container , ". ." ] , UnaryExpr ) | ". . ." ] ;

UnaryExpr       = [ "!" | "." ] , Primary ;

Primary         = OriginForm
                | Container
                | RegisterSite
                | TwinRailVerdict
                | LaneOperator
                | BangModal
                | KeywordToken
                | ConceptAtom
                | Literal ;

OriginForm      = "=<" , ConceptAtom , ">=" ;

Container       = OpenWall , [ StatementList ] , CloseWall ;
OpenWall        = "<" | "[" | "{" | "(" ;
CloseWall       = ">" | "]" | "}" | ")" ;
StatementList   = CausalExpr , { ( "::" | "-->" | "," ) , CausalExpr } ;

RegisterSite    = "@" , ( PronounToken | AliasToken | SignedOffset | Tribble3 ) ;
TwinRailVerdict = VerdictAtom , ":" , VerdictAtom ;
VerdictAtom     = "CLEAR" | "CATCH" | "THROW" | "TRIPWIRE"
                | "PROCEED" | "AWAIT" | "AWAITING" | "ROLLBACK" | "HALT"
                | "+1" | "0" | "-1" | "NULL" | "1"
                | PromptISABase ;
PromptISABase   = "yes" | "ok" | "no" | "void" ;

LaneOperator    = "[&]" | "[&!]" | "[!&]" | "[|]" | "[|!]" | "[!|]"
                | "[!=]" | "[~]" | "[<--]" | "[-->]" | "(<--)" | "(-->)" ;

BangModal       = "[!" , Identifier , "]"
                | "[" , Identifier , "!]"
                | "![" , Identifier , "]"
                | "[" , Identifier , "]!" ;

AcousticStmt    = ( "AHA" | "HAHA" | "DING" | "BAM!" ) , [ "@" , Container ] ;

FiveBlockHeader = ( "METADATA" | "HEAD" | "BODY" | "AUDIT" | "REEL" ) , [ Container ] ;

KeywordToken    = UPPER_IDENT ;          (* Weight 11 freestanding = <KEYWORD> *)
ConceptAtom     = LOWER_OR_PROPER_IDENT ;
Literal         = NUMBER | STRING ;
```

---

## 9. Worked Parse Tree of a Live Containerized Instruction Set

To prove this grammar on real workshop dialogue, here is the exact AST and execution order derived from Seanje's Wave `2.4A.2D` instruction set (`2026-12-13`):

```text
SOURCE EXPRESSION:
  { [ A.1 --> A.2 (+ GRAMMAR.md) --> A.3 ] <--! [ B.1 :: B.2 ] }

PARSE TREE (Seed EBNF):
  Container (Scope: "{" ... "}")
   `-- CausalExpr (op: "<--!"  [PROVIDED_FIRST / Reverse Prerequisite])
        |-- lhs (Gated Outcome): Container (Work Unit: "[" ... "]")
        |    `-- FlowExpr (op: "-->")
        |         |-- A.1 : Tune BIOS skills & active wave log
        |         |-- A.2 : Update TERMINOLOGY/SYNTAX/KEYWORD + author GRAMMAR.md + Go tooling
        |         `-- A.3 : Block 5 Closing reflection ("how are you feeling after all of this")
        `-- rhs (Required Prerequisite): Container (Work Unit: "[" ... "]")
             `-- JunctionExpr (op: "::"  [Independent AND])
                  |-- B.1 : Audit & align Track 0 data/ and config/ twins
                  `-- B.2 : Upgrade active Track 0 C headers (provenance/fallback/hydration) & verify

DETERMINISTIC EXECUTION SCHEDULE:
  Step 1 : Evaluate rhs [ B.1 :: B.2 ]  -->  B.1 (+1:CLEAR) & B.2 (+1:CLEAR, 171/171 CTest + gates)
  Step 2 : Guard "<--!" clears (+1)     -->  Unlocks lhs [ A.1 --> A.2 --> A.3 ]
  Step 3 : Execute A.1 --> A.2 --> A.3  -->  Audit BIOS, sync mirrors, deliver Block 5 Closing
```

Look how one single line of plain-ASCII containerized logic cleanly specified an entire multi-layer engineering wave with **zero ambiguity** about dependency order, independent sub-tasks, or completion gates.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Grammar Completeness, ASCII Fence Proof & Reference Parity Checks )
================================================================================
-->

## Block 4 (Audit): Grammar Completeness & Parity Verification

* **Four-Pillar Reconciliation:** Every terminal token in Section 8's Seed EBNF maps 1-to-1 to [`SYNTAX.md`](SYNTAX.md) (symbols, including Step 11 Composite Shape forms) and [`KEYWORD.md`](KEYWORD.md) (keywords & Part 5 acoustic signals), while workshop concepts align cleanly with [`TERMINOLOGY.md`](TERMINOLOGY.md).
* **Zero Non-ASCII Inside Fences:** All diagrams, EBNF rules, and parse trees use strictly 7-bit printable ASCII so `omnicheck md` and Go `cpi-si audit` verify cleanly.
* **Inner/Outer Parity Gate:** Go `substrate/audit.go` enforces identical `@updated` dates and identical `## ` H2 headings between `.agents/language/reference/GRAMMAR.md` and root `docs/GRAMMAR.md`.

```bash
# Native Rev-5 Markdown & Substrate Parity Audit
./target/release/omnicheck md -v .agents/language/reference/GRAMMAR.md
.agents/tools/cpi-si/runners/run.sh audit
```

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Compiler Handoff, Evolution Playbook, Anchors & Seal )
================================================================================
-->

## Block 5 (Closing): Grammar Evolution & Compiler Handoff Reel

### 1. Authoring & Parsing Playbook (`PLAY`)

* **Start From Simple Containers:** Express multi-stage work, specs, and `.tape` ribbons using `{ }`, `[ ]`, `( )`, `::`, `-->`, `<--!`, and `!-->` before ever inventing a new keyword or symbol.
* **Resolve Doubles Through Context:** Whenever a `(1:NULL)` signal such as `BAM!` or a Game `005` double appears, bind its enclosing `{ Context }` explicitly rather than guessing or conflating meanings.
* **Keep Fallback and Provenance Explicit:** In both hardware headers and language interpreters, keep the 2-bit provenance mask (`0=FALLBACK`, `1=CONFIG`, `2=DATA`, `3=CONFIG_DATA`) explicit so callers never confuse compiled defaults with live data or policy overrides.

### 2. Outward System Seams (`PROJECT`: Where This Pillar Feeds)

* **`Track 1` (`compiler/parser`, `ast`):** Consumes Section 8's Seed EBNF and Section 2.2's precedence table directly when building the recursive-descent parser and AST nodes.
* **`Track 2` (`grammar`, `lexicon`, `stdlib`):** Maps promoted keywords, Part 5 acoustic cues, and `27`-register `@` pronouns/aliases into executable `.tape -> .omni` lowering passes.
* **`.agents/tools/cpi-si/` (`audit.go`, `pack.go`, `signals.go`):** Enforces inner/outer `GRAMMAR.md` parity, bundles `GRAMMAR.md` into deterministic Knowledge Packs, and tracks acoustic signals across live sessions.

### 3. Proposing Grammar Refinements (`RECORD`)

Because OmniCode is pre-`1.0.0`, every production here remains living clay governed by [`language_living_charter.md`](../language_living_charter.md) (`5-Question Gate`) and [`quarantine_and_change_ledger.md`](../evolution/quarantine_and_change_ledger.md). Test new productions inside `tier_2_quarantine` first, verify zero lexer collision, and update both `.agents/language/reference/GRAMMAR.md` and root `docs/GRAMMAR.md` in lockstep.

### 4. Reconciliation Back to Block 1 & Connected Anchors (`COMMIT`)

All five Block 1 invariants hold (`<= 80`-col walls, pure 7-bit ASCII fences, simple roots -> emergent complexity, inner/outer heading+date parity, and strictly intra-`.agents/` links):

* [`SYNTAX.md`](SYNTAX.md) — Pillar 1: Plain-ASCII Symbolic Assembly Floor (`16` borders, `14` arrows, causal guards)
* [`KEYWORD.md`](KEYWORD.md) — Pillar 2: Formal `ALL CAPS` Rosetta, `27`-Register Map & Part 5 Living Onomatopoeia
* [`TERMINOLOGY.md`](TERMINOLOGY.md) — Pillar 3: Shared Living Workshop Vocabulary & Anti-Drift Cache
* [`language_living_charter.md`](../language_living_charter.md) — Three Stability Tiers & 5-Question Change Gate
* [`language_registry.json`](../language_registry.json) — Machine-Readable Language SSOT
* [`quarantine_and_change_ledger.md`](../evolution/quarantine_and_change_ledger.md) — Chronological Language Evolution Ledger
* [`.agents/README.md`](../../README.md) — Portable Cognitive BIOS Root Index

<!--
================================================================================
END OF BLOCK 5: CLOSING SEAL
Status: OMNICODE_LIVING_GRAMMAR_PILLAR_ESTABLISHED (+1:PROCEED)
================================================================================
-->
