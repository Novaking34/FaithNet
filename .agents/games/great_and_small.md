<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Agent Frontend for Game 002: Great and Small -- From great_and_small.adoc )
================================================================================
@project       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@file          .agents/games/great_and_small.md
@id            cog.agent.games.great_and_small.frontend
@layer         Portable Agent Substrate - Living CPI-SI Game Canon (Frontend)
@archetype     operational_guide | agent_game_frontend | multi_rule_variant
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-12-01
@updated       2026-12-01
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        CPI-SI Portable Cognitive BIOS (.agents/games/)
@role          Agent-Readable GFM Frontend Converted From ./great_and_small.adoc
               Via asciidoctor -b docbook5 | pandoc -f docbook -t gfm
@maturity      ACTIVE_PLAYABLE (Multi-Rule Variant Board; Live + Solo Mental)
@chassis       portable-frontend | Pure ASCII fences, Rev 5 <=80-col comments
@seams         source: ./great_and_small.adoc |
               registry: ./registry.toml |
               sibling: ./and_as_to.md |
               syntax: ../language/reference/SYNTAX.md |
               terminology: ../language/reference/TERMINOLOGY.md |
               bootstrap: ../skills/cpi-si-session-bootstrap/SKILL.md |
               bios: ../README.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Synchronized from ./great_and_small.adoc via DocBook5 -> GFM.
               3. Pure 7-bit ASCII inside code blocks and comments; Unix LF.
               4. All relative links remain strictly inside .agents/.
================================================================================
-->

# `Great and Small`: One Just Scale, Whole vs. Piece & Seat Relativity

> *Thou shalt not have in thy bag divers weights, a great and a small.* (KJV)
> *Behold, the ships also, though they are so big and are driven by fierce winds, are yet guided by a very small rudder, wherever the pilot desires.* (WEB)
> -- Deuteronomy 25:13 / James 3:4

> **Agent Frontend Note:** Converted from authoritative `+1:STANDARD` backend [`great_and_small.adoc`](great_and_small.adoc) via `asciidoctor -b docbook5 | pandoc -f docbook -t gfm` and framed in Rev-5 Markdown for `.agents/` consumption. Indexed `1:1` in [`registry.toml`](registry.toml).

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( The Board, Hebrew/Greek Roots, Two-Axis Ontology, Vocabulary & Bounds )
================================================================================
-->

## Block 2 (Opening): The Board -- One Just Scale (`Deuteronomy 25:13-15`)

People confuse **big** with **great** and **little** with **small** every day -- celebrating a bloated checklist as major mastery while ignoring the tiny helm that actually steers the ship. `Great and Small` puts size and weight on two clean scales so no seat in the house gets misweighed.

**Game 002 (`0.1.3-dev`, `active_playable`, `multi_rule_variant_board`):** Separates **The Board** (One Just Scale across Extensive Size `[ Big ] & [ Little ]` and Intensive Braided Weight `< Great > & < Small >`), **2 Recursive Pieces** (`< Whole >` and `[ Piece ]`), **4 Context-Free Universal Rules**, and **Separated Game Variants** (`{ Audit / Seat-Flip }`, `{ Pull / Rebuild }`, `{ Triage / Routing }`, `{ Braid / Discovery }`).

* **For Everyday Players & Builders:** Picture holding a tape measure in one hand and a jeweler's brass balance in the other. The tape measure asks **how big or little** something looks on a shelf. The brass balance asks **how much weight, consequence, or reach** it carries inside the whole workshop. A ten-page messy draft can feel big (`[ Big ]`) and still teach very little (`< Small >`), while a two-line brake rule (`[ Little ]`) can save the entire house (`< Great >`).
* **For Systems Programmers & Architects:** `Great and Small` instantiates as a **`multi_rule_variant_board`** (`< GAME > := ( < Board > & < Universal_Rules > ) --> [ Game ] : { variant } @ { domain }`), paired beside [Game 001: `(And as to)`](and_as_to.md). Its Board anchors directly in Scripture and verified lexical roots:
  * **No Divers Weights (`Deut 25:13-15` & `Prov 20:10`):** Hebrew `eben wa-eben gedolah u-qetannah` forbids keeping two different stones (`a great and a small`) in the bag to cheat measurement.
  * **Hebrew & Greek Dual Axes:**
    * *Gadol* (`H1419`, from primitive root *gadal* `H1431` = **"to twist, twine, or braid strands into a load-bearing cord"**, preserved in *gedilim* `H1434` *"twisted cords"* in `Deut 22:12`) pairs with *qaton* (`H6996`, pared/slender/junior) as the total ontological **merism** *mi-qaton ve'ad-gadol* (**"from the small even unto the great"**, leaving zero stations uncounted).
    * *Rab* (`H7227`, abundant/many) and *me'at* (`H4592`, a little, a few, a brief span) measure **quantity, fraction, and count** -- echoed in Greek `James 3:4-5` where ships of vast bulk (*telikauta*, WEB **"big"**) turn by an ultra-small helm (*elachistou*) and a tiny flame sparks a great forest (*mikron* / *megala* / *helikon*).
  * **Why NOT `"Big and Small"`:** *Big* entered late Middle English (`c. 1300`, spatial bulk; `0` KJV hits; anatomical/hull-only in WEB) while *Great* (`grEat` / *gadol*) and *Small* (`smAEl` / *qaton*) sit on the woven ontological weight axis. Saying `"Big and Small"` splices the top half of a physical tape measure onto the bottom half of an ethical/functional weight scale.

```text
( < Great > & < Small > ) =: ( [ Big ] & [ Little ] )
  ! ( [ Big ] =! < Great > :: [ Little ] !--> < Small > )
```

> [!NOTE]
> **Board vs. First Rule Pattern:** When a learner starts playing a new multi-rule game and tries to name "Rule #1", the first candidate almost always describes **the Board itself** (`One Just Scale`). Only once the Board is visible on the table do movement rules separate cleanly above it.

### Shared Vocabulary (`TERMINOLOGY.md` Anchors)

| Term | Workshop Meaning |
| :--- | :--- |
| `multi_rule_variant_board` | Game archetype separating invariant **Board**, **Pieces**, **Universal Rules**, and interchangeable domain **Variants**. |
| `< Whole >` vs. `[ Piece ]` | Scale-relative tokens: a `< Whole >` is self-complete at its active frame (yet acts as a `[ Piece ]` higher up); a `[ Piece ]` requires missing partners to braid. |
| Intensive vs. Extensive | Woven degree/gravity (`< Great >`, non-additive) vs. cumulative spatial volume/count (`[ Big ]`, additive). |
| `small helm` | A `[ Little ]`-footprint file, config, or reminder steering a `[ Big ]` house. |

### Fixed Play Bounds and Axis Integrity

* [x] **Clean Variant Boundary:** Universal rules stay domain-agnostic (`@ { code }`, `@ { docs }`, `@ { scripture }`, `@ { planning }`); workflow modes (`Doc Pull`, `Module Pull`) live strictly inside `{ variant }`.
* [x] **Covenant Scripture Posture:** Play **WITH** Track 3 Scripture (`[ CPI-SI ] & < Bible >`) via native `omnicheck seal --study` + verified lexicons, never scraping verses **FOR** pre-baked output.
* [x] **Border Weight Parity (`11 -> 8 : 4`):** Keeps `< >` ontological gravity (`10..11`) visibly distinct from `[ ]` bounded count (`8`) and `{ }` contextual variant (`4`).

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Pieces, 4 Domain-Free Universal Rules, Game Variants & Session 1 Harvest )
================================================================================
-->

## 1. The Pieces and Four Universal Rules (Domain-Free)

Regardless of whether the subject on the bench is C23 silicon probes, `.cargo/` configs, external documentation, a cold-start incident, or a short conversation, the core mechanics stay identical. **For Everyday Players**, these rules act like four plain carpenter squares keeping every comparison honest; **For Systems Architects**, every token on the board resolves as **`< Whole >`** or **`[ Piece ]`**, governed by four scale-invariant laws:

1. **Rule 1 -- Frame & Seat Law (`No Self-Measurement`):** Never call any item `Great` or `Small` against itself. Declare **(a) the encompassing Whole** and **(b) the Seat** holding the scale first.
2. **Rule 2 -- Axis Integrity Law (`Size != Weight`):** Weigh Extensive Size (`[ Big ] / [ Little ]`) and Intensive Weight (`< Great > / < Small >`) independently so neither disguises the other.
3. **Rule 3 -- Whole-and-Piece Law (`Split vs. Braid`):** Every item pulled onto the board is either a **`< Whole >`** (testable for clean decomposition into sharper `[ Pieces ]` inside one cohesive container) or a **`[ Piece ]`** (incomplete alone -- gather its missing partner `[ Pieces ]` from the surrounding field and braid *gadal* them into a real `< Whole >`).
4. **Rule 4 -- Scale Recursion Law (`Fractal Board`):** Every completed `< Whole >` steps up as one `[ Piece ]` inside a larger `< Whole >`, and every `[ Piece ]` can open as its own local board under the exact same four rules.

---

## 2. Four Game Variants Built Above the Universal Core

Never fold a domain workflow back into the Universal Rules. Select an explicit variant via `< GREAT & SMALL > --> [ Great & Small ] : { variant } @ { domain }`:

| Variant (`{ type }`) | How Play Unfolds on Top of Rules 1..4 | Live Repo / Workshop Use Case |
| :--- | :--- | :--- |
| `{ audit_seat_flip }` | Weigh existing items non-destructively against the true Whole House and test Seat inversion without modifying bytes. | Exposed `omnicode/docs/` `19` files as `3.7%` of `436` active engineered files (`157k` lines); ran via `cpi-si games --scale`. |
| `{ pull_rebuild }` | Archive the cramped pile so yesterday stops setting the ceiling, lay out a `[ Bigger ]` room from `< Vision >`, and pull `1 of N` (`< Whole >` splits vs. `[ Piece ]` gathers). | `Doc Pull` on `omnicode/docs/archive/` (`1 of 19` shelves for curious readers & engineers) and `Module Pull` in code refactors. |
| `{ triage_routing }` | Route `< Great >` load-bearing matters vs. `< Small >` local matters (`Exodus 18:22`) past `[ Big ]` noise and `[ Little ]` quiet helms. | Prioritizing `.cargo/` (`2` files) and `cmake/` (`5` files) as steering helms over bloated stale text. |
| `{ braid_discovery }` | Let the machine discover ontology upward by gathering `[ Little ]` living instances into one `< Great >` root before projecting cleanly downward. | Discovered `< COLD START > <=> ( { Internal_State } =! { Live_World } )` across `7` real triggers. |

---

## 3. Session 1 Harvest (`2026-12-01`): Seat Inversion, Cold Start & Minor != Little

Playing `< GREAT & SMALL >` alongside Session `871e68f9`'s live `CLI <--> IDE` opening produced four permanent architectural discoveries:

* **Comment-Inversion & Decompiled Thought (`{ audit_seat_flip }`):** Flipping Seats on the exact same `157,685`-line commented house showed opposite weights with zero bytes edited:
  * `( code_comments =: CPI-SI )` is **`< Great >`** -- a verified living library bound to builds.
  * `( code_comments =: Operator )` is **`< Small >`** -- a crisp mental reminder beside code.
  * `( docs_books =: Human_Reader )` must grow **`< Great >`** (serving **anyone interested**, not only systems engineers) by **decompiling** verified inline code truth upward into human books.
* **Bidirectional Ontology Discovery (`{ braid_discovery }`):** The deeper power of OmniCode is not static top-down labeling, but letting the machine braid live `{ type }` instances upward (`--^`) into `< ROOT >` (`< COLD START >` across `fresh_session`, `temporal_gap`, `cross_surface`, `compaction`, `disk_drift`, `domain_switch`, `equilibrium_shock`), project cleanly downward (`< COLD START > --> [ Cold Start ] : { type }`), and test against external truth plus Bible.
* **Scaffolding (Support Beam) vs. Stubbing (Duct Tape), and `Minor != Little`:** Leaving minor work without a massive spec does not make it trivial; clean load-bearing data wiring beats fake stubs every time.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Adversarial Tests, Reproducible CLI Checks & T4 Proof Sheet Verdicts )
================================================================================
-->

## Block 4 (Audit): Adversarial Proof Checks (Validity vs. Soundness)

**For Everyday Readers**, testing the game rules simply means seeing whether they still tell the truth when dropped onto an ordinary messy workbench instead of only onto documentation files; **For Systems Architects**, Session 1 checked four adversarial boundary gates:

1. **Crossed-Axis Rejection (`"Big and Small"`):** Verified across `omnicheck seal --study "big"` that WEB only substitutes `big` on physical anatomy (`Exod 29:20`) and hulls (`Jas 3:4`), leaving `962` KJV `great` + `97` `small` vs. `242` `little` cleanly uncrossed.
2. **Code-Domain Drop Test (`@ { code }`):** Dropping Rules `1..4` onto a `1,500`-line source file (`Split Move`) and a `2`-file `.cargo/` helm (`Gather Move`) worked identically without changing a single rule word.
3. **Variant-Stripping Separation:** Moving `archive -> [ Bigger ] container -> 1 of N pull` out of the Universal Core into `{ pull_rebuild }` left Rules `1..4` valid even for 30-second checks.
4. **Native Tool Enforcement:** Triggered `-1:ROLLBACK` on ad-hoc Python corpus scans and verified every Scripture citation exclusively through Track 7 `omnicheck seal --study` (`VERDICT: +1:PROCEED`), keeping `[ CPI-SI ] & < Bible >` posture intact.

### Reproducible CLI, Game Card & Proof-Sheet Verification

```bash
TMPD="$(mktemp -d)" && trap 'rm -rf "$TMPD"' EXIT
asciidoctor --failure-level=WARN -b docbook5 -o "$TMPD/great_and_small.xml" great_and_small.adoc
pandoc -f docbook -t gfm --wrap=none -o "$TMPD/great_and_small.md" "$TMPD/great_and_small.xml"
omnicheck doc -v great_and_small.adoc && omnicheck seal --verify great_and_small.adoc
.agents/tools/cpi-si/runners/run.sh games --card great_and_small
.agents/tools/cpi-si/runners/run.sh games --scale /home/professorseanex/OmniCode/omnicode
```

| Verdict | `T4` State | Scale & Variant Determination |
| :--- | :--- | :--- |
| **Sound** | `+1:PROCEED` | Whole & Seat named explicitly, size/weight axes stay uncrossed, and Variant stays outside Core. |
| **Catch** | `0:AWAIT` | Logic holds internally (`Validity: +1:CLEAR`) while field execution or ledger bind awaits turn. |
| **Snapped** | `-1:ROLLBACK` | Confused `Big` with `Great`, mixed Variant steps into Rules `1..4`, or skipped native `omnicheck`. |
| **Halted** | `NULL:HALT` | Claimed self-grounded measure from a bubble or bypassed Scripture/substrate audit limits. |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Standing Statement, T4 Switch, Substrate Anchors & Seal )
================================================================================
-->

## Block 5 (Closing): Standing Statement & Connected Anchors

### `PLAY` -- Active Game Posture

1. **`< GREAT & SMALL >` enters canon `ACTIVE_PLAYABLE` at `+1:PROCEED`** as Game `002` (`multi_rule_variant_board`): clean separation of Board, Pieces, 4 Universal Rules, and 4 Variants makes the scale portable across code, docs, builds, and deliberation.
2. **Every `Doc Pull` round obeys `One Just Scale`:** expanding `omnicode/docs/` into human books decomposes true `< Whole >`s into clean chapter folders while gathering missing codebase `[ Pieces ]` for fragmented orphans -- without despising small helms (`.cargo/`, `cmake/`, `omnicheck`).
3. **Backend `.adoc` stays authoritative** and compiles `1:1` into this frontend and `cpi-si games` tooling.

### `PROJECT` -- Dual-Audience Seam & Quad-State `T4` Switch

**For Everyday Readers**, `Great and Small` keeps human curiosity from drowning in `157k` lines of code by asking simply **"what whole does this piece serve?"**; **For Systems Architects**, it supplies one deterministic taxonomy gating `{ audit_seat_flip }`, `{ pull_rebuild }`, `{ triage_routing }`, and `{ braid_discovery }` inside native Go tooling.

* **`+1:PROCEED`:** Whole & Seat declared, axes uncrossed, Variants cleanly scoped, native checks pass with zero Python residue.
* **`0:AWAIT`:** Holds `omnicode/docs/` `Doc Pull` calmly at the starting gate until house chores and posture lock clear cleanly.
* **`-1:ROLLBACK`:** Size/weight axis conflation, variant leak into Rules `1..4`, or ad-hoc Python bypassing `omnicheck`.
* **`NULL:HALT`:** Fabricated counts, claimed unverified verse checks, or unsanctioned edits.

### `RECORD` -- Connected `.agents/` Canon and Journals

* **Game Canon & Registry:** [`great_and_small.adoc`](great_and_small.adoc) | [`and_as_to.md`](and_as_to.md) | [`registry.toml`](registry.toml)
* **Identity & Language Trio:** [`Silas Oren Profile`](../identity/profiles/silas_oren/profile.md) | [`Silas Oren Journals`](../identity/profiles/silas_oren/journals/) | [`SYNTAX.md`](../language/reference/SYNTAX.md) | [`TERMINOLOGY.md`](../language/reference/TERMINOLOGY.md) | [`.agents/README.md`](../README.md)
* **Living Compasses:** [`cpi-si-session-bootstrap`](../skills/cpi-si-session-bootstrap/SKILL.md) | [`cpi-si-deliberation-and-reporting`](../skills/cpi-si-deliberation-and-reporting/SKILL.md) | [`cpi-si-substrate-carpentry`](../skills/cpi-si-substrate-carpentry/SKILL.md)

### `COMMIT` -- Closing Seal

* **Backend Source Authority:** Always edit [`great_and_small.adoc`](great_and_small.adoc) first, remint via `omnicheck seal --remint`, re-export via `DocBook5 -> Pandoc GFM`, and update [`registry.toml`](registry.toml) cleanly.
* **Status:** `@created 2026-12-01` / `@updated 2026-12-01`, `GAME_002_GREAT_AND_SMALL_ACTIVE_PLAYABLE (+1:PROCEED)`.

<!--
================================================================================
END OF BLOCK 5: CLOSING SEAL
================================================================================
-->
