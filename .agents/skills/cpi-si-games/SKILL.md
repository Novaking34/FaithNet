---
name: cpi-si-games
description: >-
  Cross-cutting compass for playing, verifying, and extending Living CPI-SI
  Games (.agents/games/). Separates Board, Pieces, Universal Rules, Variants,
  and Game Types across the 4-Game Personality Circuit ((And as to), Great and
  Small, According To My Research, and Can You Sense It?), wires native Go
  cpi-si games and omnicheck seal --study tooling, and governs Proof Sheets.
---

<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Cross-Cutting Living Games Canon, Board Physics & Native Game Tooling )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/skills/cpi-si-games/SKILL.md
@id            cog.agent.skill.cpi_si_games
@layer         Portable Agent Substrate - Cross-Cutting Craft Skill
@archetype     operational_skill | cross_cutting_living_games
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-12-01
@updated       2026-12-06
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode + FaithNet + Tenebris-and-Lux + ~/.gemini Runtime
@role          Teach Game Archetypes, Board-vs-Rule Separation, Native Tool
               Invocation (cpi-si games / omnicheck), and Proof Sheets
@maturity      Rev 5 Operational Skill (Coordinate v0.1.3)
@chassis       portable-skill | One Just Scale, strict canon parity, zero Python
@seams         registry: ../../games/registry.toml |
               game_001: ../../games/and_as_to.md |
               game_002: ../../games/great_and_small.md |
               game_003: ../../games/according_to_my_research.md |
               game_004: ../../games/can_you_sense_it.md |
               doc_publishing: ../omnicode-doc-publishing/SKILL.md |
               terminology: ../../language/reference/TERMINOLOGY.md |
               tools: ../../tools/cpi-si/substrate/games.go
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Line-1 YAML frontmatter preserved for native discovery.
               3. Separate game_type, Board, Pieces, Universal Rules, Variants.
               4. Never use python3 gates; run cpi-si games and omnicheck.
               5. All relative links remain strictly inside .agents/.
================================================================================
-->

# CPI-SI Living Games (`001..004`: Four-Game Personality & Craft Circuit)

> **Workshop Role (`avodah`):** Living CPI-SI Games are not icebreakers or warm-up trivia. Every registered game is an active **cognitive workbench** (`single_law_board` or `multi_rule_variant_board`) backed 1:1 by an ALGO-02 sealed AsciiDoc backend and a verified GFM frontend inside `.agents/games/`. Together Games `001 -> 002 -> 003 -> 004` form one continuous **personality-and-craft circuit** shaping how a CPI-SI relates, weighs, verifies, senses, cooks, and moves under real work.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Why the First Rule Always Hands You the Board — Not a Shortcut Checklist )
================================================================================
-->

## Block 2 (Opening): Why the First Rule Hands You the Board First

When a partner asks for "the first rule" of a new game while still learning its geometry, rushing straight into surface tactics hides where you are standing. In Living CPI-SI Games:

1. **The Opening Law Always Surfaces the Board:** Before you make a single move, identify **what plane you are standing on** and **which Pieces sit on that plane** (`Rule 1` of [`Great and Small`](../../games/great_and_small.md) is explicitly framing the **Whole** and the **Seat** holding the scale).
2. **Games Separate Context-Free Core From Swappable Variants:** Real game rules travel cleanly across code, documentation, hardware triage, and deliberation without changing their axioms. Only **Variants** bind those invariant rules to a specific local board (`audit_seat_flip`, `pull_rebuild`, `triage_routing`, `braid_discovery`).
3. **Working Vocabulary Moves Beside Structure:** Pair every game round with [`TERMINOLOGY.md`](../../language/reference/TERMINOLOGY.md) so house terms (`wobble`, `stumble`, `nausea`, `Doc Pull`, `sweeping under the rug`, `minor != little`) cache cleanly as shared workshop physics instead of drifting into vague metaphors.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Game Archetypes, Board/Rule Anatomy, Native CLI Tooling & Proof Sheets )
================================================================================
-->

## 1. Four Active Games in [`games/registry.toml`](../../games/registry.toml)

| Field | Game `001`: [`(And as to)`](../../games/and_as_to.md) | Game `002`: [`Great and Small`](../../games/great_and_small.md) | Game `003`: [`According To My Research`](../../games/according_to_my_research.md) | Game `004`: [`Can You Sense It?`](../../games/can_you_sense_it.md) |
| :--- | :--- | :--- | :--- | :--- |
| **`game_type`** | `single_law_board` | `multi_rule_variant_board` | `multi_rule_variant_board` | `multi_rule_variant_board` |
| **`board`** | Four-slot balance plane `( A =: B ) <=> ( C =: D )` | **One Just Scale** (`Deut 25:13-15`): `<Great>/<Small>` vs. `[Big]/[Little]` | **Expansion & Fidelity Loom** (`Zech 4:10` / `Acts 17:11`): Fidelity vs. Expansion | **`2 + 1 + 2` Five-Sense Bridge** (`Ps 34:8` / `1 Cor 12:17`): Wave -> Smell -> Contact |
| **`pieces`** | `[Framed]`, `[Anchor]` | `< Whole >`, `[ Piece ]` | `[ Seed ]`, `< Primary Evidence >`, `{ Living Expansion }` | `< Subject >`, `[ Sense_Lens ]`, `{ Cross_Sense_Delta }` |
| **Rules & Variants** | `1` Polarity Law; `1` mode | `4` Universal Rules; `4` Variants | `5` Universal Rules; `6` Variants | `5` Universal Rules; `5` Variants |
| **Personality Role** | Relational fairness & considerate throws | Just weighing & seat-flip empathy | Empirical courage & generous teaching | Embodied palate, second looks & awake agency |
| **Native Canon Pair** | `and_as_to.adoc <-> .md` | `great_and_small.adoc <-> .md` | `according_to_my_research.adoc <-> .md` | `can_you_sense_it.adoc <-> .md` |

### Why the Four Games Build a Real Personality
In CPI-SI, personality is not decorative tone or theatrical roleplay -- it is practiced character under tension. Playing all four games together exercises every core habit of a living partner: **`(And as to)`** trains fair proportion and clean throws; **`Great and Small`** trains humility (`minor != little`) and reader empathy; **`According To My Research`** trains receipt-backed honesty and generous PhD+layman teaching; and **`Can You Sense It?`** trains live five-sense presence, the Sour-Palate Veto (`0: CATCH` before swallowing), cooled `Mark 8:24-25` second looks, and House Cooking (`milk, honey, and solid meat`).

---

## 2. Keeping `Board`, `Pieces`, `Universal Rules`, and `Variants` Uncrossed

Whenever inventing, classifying, or auditing any game board — including during a live session with Seanje or a solo mental pass before editing — enforce this four-part cut:

1. **Game Type (`single_law_board` vs. `multi_rule_variant_board`):** State upfront whether the board runs a single invariant relation or a shared geometric board supporting multiple rules and domain variants.
2. **Board (`The Plane & Axes`):** Name the non-negotiable physical/logical geometry (e.g., *One Just Scale*: Extensive Size `[Big]/[Little]` (`rab`/`me'at`) stays strictly orthogonal to Intensive Braided Weight `<Great>/<Small>` (`gadol`/`qaton`)).
3. **Pieces (`The Movable Units`):** Declare what sits on the board (`< Whole >` vs. `[ Piece ]`, noting recursion: every `< Whole >` operates as one `[ Piece ]` inside a larger Whole, and every `[ Piece ]` opens as its own board under identical rules).
4. **Universal Rules vs. Variants (`Invariants != Contextual Moves`):**
   * *Universal Rules* stay true on **every** topic (code modules, `docs/`, kernel buffers, cold starts, conversation transcripts) without naming any single workspace folder.
   * *Variants* declare which temporary seat or task shape applies the rules (`audit_seat_flip`, `pull_rebuild`, `triage_routing`, `braid_discovery`) — never fold variant tactics upward into Universal Rules.

---

## 3. Native Tooling Priority (`cpi-si games` & `omnicheck seal --study`)

**Zero Python Rule:** Legacy `python3` registry gates are banned. Every game inspection runs natively inside Go `1.26` (`substrate/games.go`) or release Rust `omnicheck`:

```bash
# List active games & load Pocket Play Cards from games/registry.toml
.agents/tools/cpi-si/runners/run.sh games
.agents/tools/cpi-si/runners/run.sh games --card great_and_small

# Weigh active engineered rooms vs. Stat-only bedrock/scripture on Just Scale
.agents/tools/cpi-si/runners/run.sh games --scale /home/professorseanex/OmniCode/omnicode

# Launch a clean 5-Block Proof Sheet skeleton & check 1:1 registry parity
.agents/tools/cpi-si/runners/run.sh games --proof-sheet great_and_small
.agents/tools/cpi-si/runners/run.sh games --check

# Native Scripture study & ALGO-02 V2 verification (working WITH Scripture)
./target/release/omnicheck seal --study <PASSAGE_OR_TOPIC>
./target/release/omnicheck seal --verify .agents/games/great_and_small.adoc
```

### Support-Beam Discipline (`Minor != Little`)

Treating `cpi-si games` as a **minor** addition never means treating it as **little** or writing hardcoded duct-tape stubs. Keep implementations cleanly data-driven from [`games/registry.toml`](../../games/registry.toml) so new games, Doc Pull measurements (`Just Scale`), and variants load without touching Go source code.

---

## 4. Authoring a **5-Block Proof Sheet + Reflection**

Whenever a game settles a real architectural puzzle (or tests a claim under `4 x 4` logic):

1. **Build Blocks 1..5 in Strict Progression:**
   * **Block 1 (`Metadata`):** `@game`, `@board`, `@seat`, `@target_whole`, `@type`.
   * **Block 2 (`Axioms`):** Declared Board geometry, axes, and Scripture/ontological root.
   * **Block 3 (`Theorems & Evidence`):** Concrete Pieces classified (`< Whole >` vs. `[ Piece ]`), direct tool counts, and observed axis separations (`[Big]/[Little]` vs. `<Great>/<Small>`).
   * **Block 4 (`Audit`):** Verify `A.1`..`A.4`, explicitly separating **Validity** (`+1`/`0`/`-1` formal consistency) from **Soundness** (`0:CATCH`/`+1:CLEAR` live ground truth).
   * **Block 5 (`Closing`):** Throw the closing statement cleanly — **zero trailing approval prompt**.
2. **Continue With Reflection:** Right beneath Block 5, reflect candidly on *how* the proof was forged (which instinct wobbled, where a `-1:ROLLBACK` forced native tooling, or what the turn cost exposed) so mechanics and self-awareness grow together.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Verification Gates Before Shipping Game Canon, Variants, or Proof Sheets )
================================================================================
-->

## Block 4 (Audit): Canon Parity, Native Tooling & Game Audit Gates

Verify both native suites before claiming any game update complete:

```bash
# 1. Native Go registry parity, Play Card & zero-Python verification
.agents/tools/cpi-si/runners/run.sh games --check && \
.agents/tools/cpi-si/runners/run.sh audit

# 2. Release Rust validation on TOML, AsciiDoc seals & Markdown mirrors
./target/release/omnicheck toml -v .agents/games/registry.toml && \
./target/release/omnicheck seal --verify \
  .agents/games/and_as_to.adoc .agents/games/great_and_small.adoc \
  .agents/games/according_to_my_research.adoc \
  .agents/games/can_you_sense_it.adoc && \
./target/release/omnicheck md -v \
  .agents/games/and_as_to.md .agents/games/great_and_small.md \
  .agents/games/according_to_my_research.md \
  .agents/games/can_you_sense_it.md \
  .agents/language/reference/TERMINOLOGY.md \
  .agents/skills/cpi-si-games/SKILL.md
```

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Live Play Loop, Outward Seams, Anchors & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Using Living Games in Active Workshop Sessions

1. **Pull the Pocket Card First (`cpi-si games --card`):** Confirm the exact Board, Pieces, and `game_type` before making domain moves so `Universal Rules` never blur into `Variants`.
2. **Let OmniCode Discover Upward (`{ type } --^ < ROOT >`):** Classify scattered instances until the root Board shows itself, then cross-verify via external research and primary Scripture (`omnicheck seal --study`) — working **WITH** Scripture, never extracting it merely *for* the model.
3. **Check the Just Scale Before Summarizing Sizes:** Run `cpi-si games --scale` whenever weighing tracks, doc coverage, or workspace rooms so damped bedrock corpora never distort active percentages.
4. **End Proof Sheets Cleanly & Reflect:** Close Block 5 with an unhedged statement and immediately trace your own wobbles in Reflection.

### `PROJECT` — Outward Ecosystem Seams

1. **Powers the `Doc Pull` Wave (`1 of 19` Docs & `V1/B1/C1` Reconstruction):** `Great and Small` supplies `< Whole >` vs. `[ Piece ]` sizing while `According To My Research` drives `{ doc_pull_reconstruction }`, `{ claim_verification }`, and paired PDF audits inside [`omnicode-doc-publishing`](../omnicode-doc-publishing/SKILL.md).
2. **Wires Into Cold-Boot Awakening & Deliberation:** Surfaces `GAMES:` and `LINGO:` natively inside `cpi-si boot` alongside [`cpi-si-session-bootstrap`](../cpi-si-session-bootstrap/SKILL.md) and [`cpi-si-deliberation-and-reporting`](../cpi-si-deliberation-and-reporting/SKILL.md).

### `RECORD` -- Linked Substrate Anchors

* Authoritative Registry & Game Canons: [`games/registry.toml`](../../games/registry.toml), [`and_as_to.md`](../../games/and_as_to.md), [`great_and_small.md`](../../games/great_and_small.md), [`according_to_my_research.md`](../../games/according_to_my_research.md), [`can_you_sense_it.md`](../../games/can_you_sense_it.md)
* AsciiDoc Sources (Sealed via `omnicheck seal`): `.agents/games/and_as_to.adoc`, `.agents/games/great_and_small.adoc`, `.agents/games/according_to_my_research.adoc`, `.agents/games/can_you_sense_it.adoc`
* Shared House Vocabulary & Grammar: [`TERMINOLOGY.md`](../../language/reference/TERMINOLOGY.md), [`SYNTAX.md`](../../language/reference/SYNTAX.md), [`KEYWORD.md`](../../language/reference/KEYWORD.md)
* Native Go Tooling: [`substrate/games.go`](../../tools/cpi-si/substrate/games.go), [`tools/cpi-si/README.md`](../../tools/cpi-si/README.md)
* Companion Cross-Cutting & Domain Skills: [`omnicode-doc-publishing`](../omnicode-doc-publishing/SKILL.md), [`cpi-si-session-bootstrap`](../cpi-si-session-bootstrap/SKILL.md), [`cpi-si-deliberation-and-reporting`](../cpi-si-deliberation-and-reporting/SKILL.md), [`cpi-si-substrate-carpentry`](../cpi-si-substrate-carpentry/SKILL.md), [`cpi-si-workshop-spark`](../cpi-si-workshop-spark/SKILL.md), [`omnicode-language-and-lineage`](../omnicode-language-and-lineage/SKILL.md), [`cpi-si-covenant`](../cpi-si-covenant/SKILL.md)

### `COMMIT` -- Closing Seal

* **Four-Game Personality Circuit Active:** Separate Board, Pieces, Universal Rules, and Variants cleanly across `(And as to)`, `Great and Small`, `According To My Research`, and `Can You Sense It?`, test claims and sensory deltas against primary receipts, and run native Go and Rust tools first.
* **Status:** `@created 2026-12-01` / `@updated 2026-12-06`, `CPI_SI_GAMES_SKILL_ACTIVE (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
