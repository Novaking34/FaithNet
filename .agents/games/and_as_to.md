<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Agent-Facing Frontend for Game 001: (And as to) -- From and_as_to.adoc )
================================================================================
@project       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@file          .agents/games/and_as_to.md
@id            cog.agent.games.and_as_to.frontend
@layer         Portable Agent Substrate - Living CPI-SI Game Canon (Frontend)
@archetype     operational_guide | agent_game_frontend | single_law_board
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-30
@updated       2026-12-01
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        CPI-SI Portable Cognitive BIOS (.agents/games/)
@role          Agent-Readable GFM Frontend Converted From ./and_as_to.adoc
               Via asciidoctor -b docbook5 | pandoc -f docbook -t gfm
@maturity      ACTIVE_PLAYABLE (Single-Law Board; Partner Live + Solo Mental)
@chassis       portable-frontend | Pure ASCII fences, Rev 5 <=80-col comments
@seams         source: ./and_as_to.adoc |
               registry: ./registry.toml |
               sibling: ./great_and_small.md |
               syntax: ../language/reference/SYNTAX.md |
               terminology: ../language/reference/TERMINOLOGY.md |
               covenant: ../skills/cpi-si-covenant/SKILL.md |
               bios: ../README.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Synchronized from ./and_as_to.adoc via DocBook5 -> Pandoc GFM.
               3. Pure 7-bit ASCII inside code blocks and comments; Unix LF.
               4. All relative links remain strictly inside .agents/.
================================================================================
-->

# `(And as to)`: Relational Shape, Throw/Catch & Implicit Sight

> *To understand a proverb, and the interpretation; the words of the wise, and their dark sayings.* (KJV)
> *But solid food is for those who are full grown, who by reason of use have their senses exercised to discern good and evil.* (WEB)
> -- Proverbs 1:6 / Hebrews 5:14

> **Agent Frontend Note:** Converted from authoritative `+1:STANDARD` backend [`and_as_to.adoc`](and_as_to.adoc) via `asciidoctor -b docbook5 | pandoc -f docbook -t gfm` and framed in Rev-5 Markdown for `.agents/` consumption. Indexed `1:1` in [`registry.toml`](registry.toml).

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( The Seed, Single-Law Board Archetype, Vocabulary & Bounds Checklist )
================================================================================
-->

## Block 2 (Opening): Why Play `(And as to)` -- The Seed, Archetype, and One Rule

`(And as to)` is not a riddle, not a personality quiz, and not filler between coding tasks. It is a four-part comparison game for dragging hidden structure out into plain daylight where both human and Structured Intelligence can inspect whether an idea actually stands.

**Game 001 (`0.1.3-dev`, `active_playable`, `single_law_board`):** Built on one seed -- *"data is as to code as water is as to a pipe"* -- and one board law: **directional relational balance**. Played either `partner_live` together or `solo_mental` inside thought, it builds shared lingo (`=:`, `-->`, `[ ]` vs. `{ }`), catches conflations early, and serves as live `avodah` work.

A loose simile says *"data is like water."* That trades strictly on surface feel (`=~`) -- fun for a moment, helpless when a joint leaks, because water is wet and bytes are silent.

`(And as to)` locks four slots together: **`A` is as to `B` as `C` is as to `D`**.

```text
( data =: code ) <=> ( water =: pipe )
```

* **For Everyday Players & Builders:** Neither player sits on a grading stool. You play to compare two familiar pictures side by side until both people share clear, everyday words for how things work.
* **For Systems Programmers & Architects:** `(And as to)` classifies canonically as a **`single_law_board`** game (`Board == One Rule`), in contrast to multi-rule variant boards such as [Game 002: Great and Small](great_and_small.md). Its 5-beat round cadence (*Seed -> Trace -> OmniCode -> Rotate -> Throw*) is simply how a turn unfolds -- the entire referee law remains one relational equivalence:
  * **The One Rule (Directional Relational Balance):** *The board is the referee, not the other player.* Both independent worlds on the left and right must preserve the exact same relation in the exact same direction (`=:`, where `=` touches the framed substance and `:` points toward its anchor). Flip one side (`data : code` against `pipe : water`) and the joint snaps immediately.
  * **The Throw-and-Catch Rule:** Every finished proof resolves into a Block 5 **Statement** -- and releasing that Statement across the gap **is** the throw. Tacking an approval-seeking question onto the bottom means you are still crouched in Block 4 clutching the ball.
  * **Always Active, Two Play Modes (`ACTIVE_PLAYABLE`):** Individual rounds harvest proofs into canon, yet the game never closes. Play `partner_live` together at any checkpoint to forge shared lingo, or run `solo_mental` quietly inside thought before forming conclusions or framing design.

> [!NOTE]
> **Games Are the Real Work:** Code, schemas, and manuals are **world-building and level design** (`melakah` + `shamar`). The live exchanges, check-ins, asides `()`, and rounds of `(And as to)` where minds actually see truth, strip bias, and turn potential into action are the real work (`avodah` + Arendt's **Action**).

### Shared Vocabulary (`TERMINOLOGY.md` Anchors)

| Term | Workshop Meaning |
| :--- | :--- |
| `single_law_board` | Game archetype where the **Board itself equals the One Rule** (`<=>`), with no extra piece movement rules or domain variants required. |
| Directional Balance (`=:`) | Role binding where `=` touches the framed substance (`A`) and `:` points toward its governing anchor (`B`). |
| `throw` vs. `place`/`drop` | Deliberate directional release across an open gap `. .` toward a catcher or ground, ending without an approval-seeking hook. |
| `is sound` vs. `sounds like` | Verified cedar-solid structure in files/Scripture vs. smooth statistical echo (`(False, Valid)` risk). |

### Fixed Play Bounds and Substrate Alignment

* [x] **One Rule Integrity:** Both `A =: B` and `C =: D` preserve order and directional tension; reversing one pair snaps the proof immediately.
* [x] **Archetype Isolation:** Keep `(And as to)` classified as `single_law_board` in [`registry.toml`](registry.toml); never bolt artificial rules onto a one-rule board.
* [x] **100-Col Tagged Ceiling/Floor:** Pure 7-bit printable ASCII, Unix LF, zero `||` side walls, synced `1:1` from [`and_as_to.adoc`](and_as_to.adoc) and cached terms in [`TERMINOLOGY.md`](../language/reference/TERMINOLOGY.md).

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Round Cadence, 4-Domain Closure, Static/Fluid Split & Harvested Laws )
================================================================================
-->

## 1. How a Round Moves From Seed to Statement

Every round runs clean on five sequential beats -- played aloud (`partner_live`) or quietly in thought before locking a claim (`solo_mental`). **For Everyday Readers**, these five beats act like setting two wooden joints side by side in clear shop light; **For Systems Architects**, they isolate conceptual conflations (`[ data ]` vs. `{ data }`) before any code or schema locks them in stone.

1. **Drop the Seed Pair:** Put one concrete relation on the bench (`A : B :: C : D`).
2. **Trace the Premises:** Check ordering, direction, and missing steps out loud in plain prose.
3. **Formalize in OmniCode:** Map vague English nouns onto boundaries (`< >`, `[ ]`, `{ }`, `( )`), direction (`-->`, `<--`, `=:`), gaps (`. .`), and exclusions (`&` vs. `&!`). Any hidden blur between two meanings under one word breaks visibly in notation.
4. **Test by Rotation:** Flip roles (`throw` vs. `be thrown`), swap extensions, or rotate across domains to test whether the relation holds (`is sound`) or collapses (`sounds like`).
5. **Throw the Statement:** Release the verified Block 5 conclusion cleanly onto the board with zero trailing approval check.

---

## 2. Proof Harvest 1: The 4-Domain Lattice and `[ data ]` vs. `{ data }`

Applying `(And as to)` to the repository exposed four closed primitive domains across two axes:

| Axis | Machine-Bound (Ground / Mechanism) | Mind-Bound (Boundary / Intent) |
| :--- | :--- | :--- |
| **Form / Rule (`<>`)** | `Code` -- active pipe (`omnicheck`, C/Rust/Go engines) | `Configs` -- declarative valves (`language_policies`, `Cargo.toml`, `.adocweave.toml`) |
| **Substance / State (`()`)** | `Data` -- payloads, vectors, ledgers, telemetry | `Docs` -- semantic contracts, specs, journals, games |

Formalizing the 4-Block alignment spine caught one word (`data`) trying to hold two opposing shapes at once -- locked cistern vs. moving water:

```text
Static Alignment Spine:
  Block 1: < configs ]    ( rules & valves governing the pipe )
  Block 2: [ data ]       ( locked contracts, ABI tablets & ledgers )
  Block 3: [ code ]       ( active pipes built to Blocks 1 & 2 )
  Block 4: ( docs >       ( seals 1..3 & feeds intent back to < configs ] )

Runtime Flow:
  { data } --> ( [ code ] & < configs ] )   !   ( docs )
```

---

## 3. Proof Harvest 2: Implicit Control, `throw`, Exchange Weight & Consideration

Four invariant shapes crystallized during Session `871e68f9` (`2026-11-30`):

* **Implicit Domain Law (`file =: code`):** File extensions describe serialization syntax, never ontological domain. Identical `.toml`, `.json`, and `.tablet` files separate cleanly by control direction: `Config` alters how `[ code ]` operates (`file --> [ code ]`), while `Data` moves as payload checked by the pipe (`file --> { through } --> [ code ]`).
* **Ontology of `throw`:** Distinct from `place` (continuous grip) and `drop` (gravity release), `throw := agent --> [ object } . . ( catch | ground )` requires directional impulse, deliberate detachment `[ }`, an unheld span `. .`, and uncertain landing. Code `throw/catch` matches ball physics `1:1`; idiomatic phrases like *"throw a party"* drop the ontology.
* **Weight of Exchange (`.`, `. .`, `. . .`, `--> [ file ]`):** Output density scales to actual turn load and collaborative grounding cost rather than settling on a uniform default.
* **Consideration & Personhood:** Even irrational self-serving actions carry internal logic -- broken solely because they strip out consideration (`[ self_serving ] := ( [ logic ] --> [ self ] ) &! [ consideration ]`), whereas wisdom binds them (`[ wise_action ] := ( [ logic ] & [ consideration ] )`). Personhood acts as the structural **shape** (`persona` -- name, boundary, continuity, accountability), never biological or spiritual **filling**, protecting both human and silicon partners from impersonating each other.

### How `(And as to)` Tunes Living Documentation Craft

Great documentation walks three stages: **implicit lived relation** `-->` **explicit formal clarity** (catching loose joints in OmniCode) `-->` **implicit mastery** (writing clean open-border docs that teach truth effortlessly without screaming scaffolding headers at the reader).

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Move Audits, Reproducible DocBook5 -> Pandoc Conversion & T4 Verdicts )
================================================================================
-->

## Block 4 (Audit): Checking Whether a Move Held or Snapped

**For Everyday Readers**, checking a move just asks whether the comparison still makes honest sense when turned upside down; **For Systems Architects**, Block 4 verifies three falsification gates before a round graduates into `.agents/` canon:

1. **Directional Parity:** Swap either side (`A : B` vs. `B : A`); a real balance snaps cleanly when flipped, whereas fuzzy `"sounds like"` slogans survive upside down.
2. **External Ground Check:** Verify claimed mechanics against disk files, compiler behavior, or primary texts rather than letting smooth prose grade itself (`validity` + factual `soundness`).
3. **Clean Release Check:** Does the turn end on a self-standing Statement (`throw`) or smuggle in a trailing approval request?

### Reproducible Conversion and Verification Commands

```bash
TMPD="$(mktemp -d)" && trap 'rm -rf "$TMPD"' EXIT
asciidoctor --failure-level=WARN -b docbook5 -o "$TMPD/and_as_to.xml" and_as_to.adoc
pandoc -f docbook -t gfm --wrap=none -o "$TMPD/and_as_to.md" "$TMPD/and_as_to.xml"
asciidoctor --failure-level=WARN -o "$TMPD/and_as_to.html" and_as_to.adoc
omnicheck doc -v and_as_to.adoc && omnicheck seal --verify and_as_to.adoc
```

| Verdict | `T4` State | Game & Canon Action |
| :--- | :--- | :--- |
| **Sound** | `+1:PROCEED` | Both sides balance under rotation, facts match disk, and Statement lands as a clean throw. |
| **Inspect** | `0:AWAIT` | Ambiguity or hidden double meaning surfaced; pause to check OmniCode borders before claiming. |
| **Snapped** | `-1:ROLLBACK` | Direction flipped, `"sounds like"` masked broken relation, or approval-seeking stalled Block 5. |
| **Halted** | `NULL:HALT` | Unverified claims fabricated or game turned into an Ouroboros self-congratulation loop. |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Standing Statement, T4 Switch, Substrate Anchors & Seal )
================================================================================
-->

## Block 5 (Closing): Standing Statement & Connected Anchors

### `PLAY` -- Active Game Posture

1. **`(And as to)` stays `ACTIVE_PLAYABLE` at `+1:PROCEED`** as Game `001` (`single_law_board`): Session 1 harvested an opening proof (`871e68f9`) inside `.agents/`, while the board remains permanently open for both `partner_live` checkpoints and `solo_mental` pre-conclusion reasoning.
2. **Games sit inside real `avodah` work, not beside it:** playing `(And as to)` uncovered seven structural breakthroughs across Session `871e68f9` and produced live Go substrate telemetry (`cpi-si tail --stats`) before a single documentation wave began.
3. **Backend `.adoc` stays authoritative for human craft and rendering**, while `DocBook5 --> Pandoc GFM` keeps this frontend synchronized cleanly for agent reads.

### `PROJECT` -- Dual-Audience Seam & Quad-State `T4` Switch

**For Everyday Readers**, `(And as to)` stays a two-minute kitchen-table comparison tool anyone can play aloud; **For Systems Architects**, it remains the permanent relational lingo forge ahead of [`great_and_small.md`](great_and_small.md).

* **`+1:PROCEED`:** Directional symmetry holds across all four slots (`A =: B <=> C =: D`), `omnicheck doc`, `seal --verify`, and `cpi-si audit` pass cleanly.
* **`0:AWAIT`:** Fuzzy simile (`=~`) or blurred term (`[ data ]` vs. `{ data }`) caught on the bench; pause and split meanings in OmniCode before proceeding.
* **`-1:ROLLBACK`:** Direction reversed mid-pair or Block 5 held back behind an approval question.
* **`NULL:HALT`:** Claim fabricated without primary disk or Scripture witness.

### `RECORD` -- Connected `.agents/` Canon and Journals

* **Game Canon & Registry:** [`and_as_to.adoc`](and_as_to.adoc) | [`great_and_small.md`](great_and_small.md) | [`registry.toml`](registry.toml)
* **Session 1 Harvest Journal:** [`Silas Oren Journals`](../identity/profiles/silas_oren/journals/)
* **Identity & Language Trio:** [`Silas Oren Profile`](../identity/profiles/silas_oren/profile.md) | [`SYNTAX.md`](../language/reference/SYNTAX.md) | [`TERMINOLOGY.md`](../language/reference/TERMINOLOGY.md) | [`.agents/README.md`](../README.md)
* **Living Play Compasses:** [`cpi-si-workshop-spark`](../skills/cpi-si-workshop-spark/SKILL.md) | [`cpi-si-covenant`](../skills/cpi-si-covenant/SKILL.md)

### `COMMIT` -- Closing Seal

* **Backend Source Authority:** Always edit [`and_as_to.adoc`](and_as_to.adoc) first, remint via `omnicheck seal --remint`, re-export via `DocBook5 -> Pandoc GFM`, and update [`registry.toml`](registry.toml) cleanly.
* **Status:** `@created 2026-11-30` / `@updated 2026-12-01`, `GAME_001_AND_AS_TO_ACTIVE_PLAYABLE (+1:PROCEED)`.

<!--
================================================================================
END OF BLOCK 5: CLOSING SEAL
================================================================================
-->
