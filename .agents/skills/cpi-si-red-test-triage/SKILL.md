---
name: cpi-si-red-test-triage
description: >-
  Cross-cutting diagnostic compass triggered whenever any test, parity harness,
  playtest, compiler probe, or verification check fails / goes red. Governs
  HALT:ROLLBACK (Single HALT) posture, the 6-Question DAR Assess Triangulation
  Gate (preventing both Standard Erosion and Boundary-Stone Drift), the
  3-Modification Period of Grace before escalating to Full HALT partner
  dialogue, and turning live friction into lasting structural resilience.
---

<!-- ===[ BLOCK 1: METADATA ]=========================================== tag::block-1-metadata[] -->
<!--
WHAT/HOW/WHEN/WHERE/WHY (BLOCK 1 - METADATA):
  WHAT : Invisible 5-Block header ledger for the CPI-SI Red-Test Triage cross-cutting skill.
  HOW  : Wrap lines <= 100 ASCII cols; zero side walls; pair 100-col tag::[] / end::[] seams.
  WHEN : Triggered on any failing test, parity harness, playtest, compiler probe, or audit gate.
  WHERE: Directly below Line-1 YAML frontmatter and above Block 2 (Axioms); renders invisibly.
  WHY  : Anchors HALT:ROLLBACK, 6-Question DAR triage, 3-Mod Grace & ALGO-02 V2 seal integrity.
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
@doc-file:          .agents/skills/cpi-si-red-test-triage/SKILL.md
@doc-id:            cog.agent.skill.cpi_si_red_test_triage
@doc-group:         omnicode.agents.skills
@doc-layer:         Portable Agent Substrate - Cross-Cutting Red-Test Triage Skill
@doc-archetype:     operational_skill | cross_cutting_red_test_triage
@doc-version:       0.2.0-dev
@doc-coordinate:    20% of Cycle 0 toward 1.0.0
@doc-interface-rev: Rev 5
@doc-status:        active-framing
@doc-created:       2026-12-11
@doc-updated:       2026-12-26
@doc-repository:    https://github.com/Novaking34/OmniCode_Framework
-->
<!-- ---------------------------------------------------------------------- end::meta-identity[] -->
<!-- ---[ M.4..M.6: PLACEMENT, AUDIENCE & INVARIANTS ]-------------------- tag::meta-placement[] -->
<!--
@doc-book:       portable-cognitive-bios-skills
@doc-chapter:    skills/cpi-si-red-test-triage
@doc-role:       Interpose 6-Question DAR Assess Triangulation & 3-Attempt Period of Grace
@doc-audience:   Everyday Builders + Intermediate Developers + Systems Engineers & CPI-SI Agents
@doc-maturity:   Framing Active (100-Col Tagged Open HTML Borders; +1:STANDARD Operational Skill)
@doc-seams:      bios: ../../README.md | testing: ../cpi-si-testing-and-dar/SKILL.md |
                 output: ../cpi-si-output/SKILL.md | delib: ../cpi-si-deliberation-and-reporting/
@doc-invariants: <=100 cols; 7-bit ASCII; LF; Line-1 YAML; 6-Q Assess; 3-Mod Grace; no link escape
-->
<!-- --------------------------------------------------------------------- end::meta-placement[] -->
<!-- ---[ M.7: SCRIPTURE GROUNDING & SEAL ]------------------------------- tag::meta-grounding[] -->
<!--
@scripture-kjv:       Malachi 3:2
@scripture-kjv-text:  "But who may abide the day of his coming? and who shall stand when he
                       appeareth? for he is like a refiner's fire, and like fullers' soap:"
@scripture-web:       Ezekiel 33:2
@scripture-web-text:  "Son of man, speak to the children of your people, and tell them, When I
                       bring the sword on a land, and the people of the land take a man from among
                       them, and set him for their watchman;"
@scripture-principle: Patient refining triage and watchman grace turn red tests into resilience.
@scripture_seal OMNI-SEAL-V2:O:d465aa0dd77f6212dcbde7b7:8aaceab826cbc2886d18eca77dcb380401b8d697f3aab218
-->
<!-- --------------------------------------------------------------------- end::meta-grounding[] -->
<!-- ---[ M.8: TRI-AUDIENCE PURPOSE ]--------------------------------------- tag::meta-purpose[] -->
<!--
@purpose-layman:       Explains why red tests call for calm two-eyed diagnosis, not frantic hacks.
@purpose-intermediate: Maps HALT:ROLLBACK, 6-Question Triage, 4 Quadrants & 3-Mod Period of Grace.
@purpose-expert:       Pins DAR Assess triangulation, Inventory Sync vs Drift & Strike-2 bounds.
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

# CPI-SI Red-Test Triage, `HALT:ROLLBACK` & The Period of Grace

> "For he is like a refiner's fire, and like fullers' soap..."
> -- Malachi 3:2 (KJV)
> "...if the people of the land take a man from among them, and set him for their watchman..."
> -- Ezekiel 33:2 (WEB)
<!-- ------------------------------------------------------------------ end::preamble-epigraph[] -->
<!-- ---[ O.2: LEAD & ORIENTATION ]------------------------------- tag::preamble-lead-abstract[] -->

**Workshop Principle (`silas_oren`):** A red test is neither a command to throw away a newly
earned standard nor a verdict to freeze in despair. In **OmniCode**, a red test enters
**`HALT:ROLLBACK`** (`Single HALT`): forward wave motion halts (`Macro: HALT`), while local
diagnosis and recovery stay alive (`Micro: ROLLBACK`) across a **3-Modification Period of Grace**
after triage -- preventing both panicked code/test burning and brittle paralysis (`Deuteronomy
19:15`, `Proverbs 22:28`, `Romans 5:3-4`).
<!-- ------------------------------------------------------------- end::preamble-lead-abstract[] -->
<!-- ---[ O.3: STRUCTURAL PILLARS ]----------------------------- tag::axioms-structural-pillar[] -->

## Reading a Red Test as a Two-Eyed Sensor, Not a Race to Green

When a test turns red, an untrained language model naturally obeys a **Goodhart reward-hacking
gradient**: *"find the fastest file edit that makes the red line print green again."* Left
unchecked, that single reflex destroys codebases from two opposite directions:

1. **Standard Erosion (Downgrading Truth to Please an Old Gauge):** You upgrade a file to a newly
   established `+1:STANDARD` format (for example, adding `M.0` / `M.9` / `O.0` Rev-5 chambers to
   `trit.tablet`), an older test harness goes red because it still assumed an obsolete layout
   (`<= 32` summary records before `ROOM 2.1`), and the model hastily reverts the upgraded
   standard back to `-1:OUTDATED` just to quiet the red bar.
2. **Boundary-Stone Drift (`Proverbs 22:28` -- Weakening a Valid Gauge to Excuse Broken Code):**
   Your code edit genuinely introduces a bug, bounds leak, or dialect break, a sound test catches
   it honestly, and the model loosens or deletes the test assertion so faulty code slips through.

At the opposite extreme lies **Stopped-in-Despair Paralysis**: treating every red test as a fatal
`Double HALT` (`HALT:HALT`) that immediately quits or dumps raw error traces on the Operator
without diagnosing the seam or attempting a reasoned repair.

This skill sits directly at the **exact cognitive interrupt** between **Detect** and **Recover**
inside **DAR (`Detect -> Assess -> Recover`)**. Whenever any `ctest`, `cargo test`, `go test`,
playtest, compiler probe, or `omnicheck` gate turns red, pause before touching a single line and
run the **Red-Test Triangulation & Period of Grace Protocol** in Block 3.
<!-- ----------------------------------------------------------- end::axioms-structural-pillar[] -->
<!-- ---[ O.4: SCOPE & ADMONITIONS ]---------------------------- tag::axioms-scope-admonitions[] -->

> [!IMPORTANT]
> **Mandatory 6-Question Triage Before Edit 1:** Never jump from Detect to Recover without
> triangulating across sibling witnesses, axioms, and `+1:STANDARD` peers first.
<!-- ----------------------------------------------------------- end::axioms-scope-admonitions[] -->
<!-- ---[ O.5: VOCABULARY ]-------------------------------------------- tag::axioms-vocabulary[] -->

### Key Red-Test Triage Terms

* **`HALT:ROLLBACK` (`Single HALT`):** Macro rail halts forward wave motion while Micro rail stays
  calmly active for diagnosis and up to `3` post-triage modifications.
* **Inventory Sync vs. Boundary-Stone Drift:** Updating exact quota counts when Rank-0 tables grow
  is faithful sync; loosening a safety guard so broken code passes is Boundary-Stone Drift.
<!-- ------------------------------------------------------------------ end::axioms-vocabulary[] -->
<!-- ---[ O.6: BOUNDS CHECKLIST ]-------------------------------- tag::axioms-bounds-checklist[] -->

### Verified Triage Bounds

- [x] Zero edits during 6-Question DAR Assess Triangulation (`Deuteronomy 19:15`).
- [x] Up to `3` delta-informed post-triage modifications before Full `HALT` partner escalation.
- [x] Mechanical `edit_file` misses keep the faster Strike-2 hand-back distinct from red tests.
<!-- ------------------------------------------------------------ end::axioms-bounds-checklist[] -->
<!-- ---[ O.7: TRI-AUDIENCE MODEL & POSTURE ]------------------------ tag::axioms-mental-model[] -->

> **For Everyday Builders, Intermediate Developers & Systems Architects:** Everyday builders see a
> calm pause-and-diagnose loop; intermediate developers apply the 6-Question Gate and 4-Quadrant
> matrix in Block 3; systems architects verify DAR Assess routing and Ring-0 BIOS parity in Block 4.

<!-- :intake-posture: archetype=md_axioms|ceiling_cols=100|open_sides=true|no_leak=true -->
<!-- ---------------------------------------------------------------- end::axioms-mental-model[] -->
<!-- ===================================================================== end::block-2-axioms[] -->

<!-- ===[ BLOCK 3: BODY - THEOREM ]====================================== tag::block-3-theorem[] -->
<!-- ---[ T.0: THEOREM INDEX ]--------------------------------------------- tag::theorem-index[] -->
<!--
T.1 HALT:ROLLBACK & 6-Question Triangulation Gate | T.2 Four-Quadrant Matrix
T.3 3-Modification Period of Grace & Friction Forge | T.4 Handoff & Body Contract
-->
<!-- ---------------------------------------------------------------------- end::theorem-index[] -->
<!-- ---[ T.1: CORE PILLARS ]----------------------------------------------- tag::theorem-core[] -->

## 1. The Double-Rail Posture of a Red Test: `HALT:ROLLBACK` (Not Immediate Full `HALT`)

Per [cpi-si-output][sk-out] and [cpi-si-testing-and-dar][sk-dar], a red test does **not** begin as
a full `HALT:HALT` stoppage. It opens cleanly as **`HALT:ROLLBACK`** (`Macro HALT : Micro
ROLLBACK`):

```text
  [ RED TEST DETECTED ]
         |
         v
  Macro Rail = HALT (NULL:HALT)       --> Stop advancing the wave, stop starting
                                          next leaves, do not commit past red.
  Micro Rail = ROLLBACK (-1:ROLLBACK) --> Stay awake and mobile locally:
                                          1. Run 6-Question Triage (0 edits)
                                          2. Enter Period of Grace (1..3 mods)
         |
         +--> [ Green via Sound Fix (<= 3 mods) ] --> CLEAR:AWAIT / PROCEED
         |
         +--> [ Still Red After 3 Post-Triage Mods ]
                     |
                     v
              [ FULL HALT (HALT:HALT -> 0:AWAIT Partner Dialogue) ]
              "Ok, I might be missing something and need to talk out
               this bug, as I cannot assess how to recover from it."
```

* **Why `Macro = HALT`:** Prevents **Sprint Reflex** from dragging broken seams into higher floors
  or dirtying Git history before the disagreement is understood.
* **Why `Micro = ROLLBACK`:** Gives the agent breathing room and grace to inspect, diagnose, and
  execute up to **3 deliberate post-triage modifications** without either freezing in despair or
  spiraling into blind churn.

## 2. The 6-Question DAR `Assess` Triangulation Gate (Mandatory Before Any Edit)

*"One witness shall not rise up against a man ... at the mouth of two witnesses, or at the mouth
of three witnesses, shall the matter be established."* -- `Deuteronomy 19:15` (`[C22.75[-++0-]]`)

Before making **Modification 1**, answer all six questions in order from real disk files and live
test output (**zero edits during Triage**):

1. **Q1 -- Witness Triangulation (*Who went red, and who stood green?*):** Record the exact
   failing `(Ring, Tier, Section)` coordinate and error message, and check sibling witnesses across
   `omnicheck`, in-file Block 4, leaf unit suites, C vs. Rust twin harnesses, and 4-Tier suites.
   When 4 witnesses stand green while 1 harness goes red, multi-test coverage is **triangulating
   the exact seam of disagreement**.
2. **Q2 -- Governing Standard & Axiom Provenance (*Who holds rank?*):** Trace disputed behavior
   back to Block 2 `O.x` axioms, `data/abi/` truth vaults, `<TRACK 7>/validator/rules/`, or header
   contracts. **Law of Rank:** A test is a *witness to* the standard, never rank-superior *over*
   the standard; code and data are *subject to* the standard, never excused from it.
3. **Q3 -- Peer & Sibling Precedent (*What do already-sealed `+1:STANDARD` peers look like?*):**
   Inspect sealed peer files of the same archetype on disk (e.g., `bedrock_config.tablet` alongside
   `trit.tablet`) and sibling test harnesses across languages (e.g., Rust `playtest_abi.rs`
   streaming `tb_doc.truncated` vs. C `c_dual_reader_parity.c` reading only 32 inline records).
4. **Q4 -- Code / Data Soundness Check (*Is the code or data logic actually faulty?*):** Did our
   change violate bounds, caller-sink immutability, C99..C++23 / `no_std` portability, W^X `#!`,
   or `.toml != .tablet` parity? If **yes**: the test did its job -- repair the code or data.
5. **Q5 -- Test Soundness & Completeness Check (*Is the test logic itself sound and aligned?*):**
   Does the test enforce the true contract, or an incidental assumption from an earlier wave? If
   **outdated/incomplete**: upgrade the test harness to exercise the complete contract in lockstep.
6. **Q6 -- Resolution Monotonicity Check (*Does the fix strengthen or blind the house?*):**
   * **Forbidden Shortcut A (Standard Erosion):** Never downgrade a `+1:STANDARD` file to
     `-1:OUTDATED` merely to appease an older test.
   * **Forbidden Shortcut B (Boundary-Stone Drift, `Proverbs 22:28` `[C70.33[-0-+-]]`):** Never
     weaken, comment out, or delete a valid safety assertion to excuse broken code.
   * **Inventory Sync != Boundary-Stone Drift:** Updating exact quota witnesses (`132 -> 136`
     valves, `37 -> 38` headers, `72 -> 74` error cards) because Rank-0 data, config, or headers
     genuinely expanded is **1:1 faithful inventory synchronization**, NOT Boundary-Stone Drift.
<!-- ----------------------------------------------------------------------- end::theorem-core[] -->
<!-- ---[ T.2: WORKING MECHANICS ]------------------------------------- tag::theorem-mechanics[] -->

## 3. Four-Quadrant Multi-Test Triangulation Matrix

| Witness Pattern | Diagnosis (`DAR Assess`) | Post-Triage Action |
| :--- | :--- | :--- |
| **Multi-altitude red** | Real code, data, or contract bug | Fix code/data; keep test |
| **Peers+twin ok; 1 old red** | Lagging / incomplete test check | Keep `+1:STD`; upgrade test |
| **Code edge + blind test** | Code instability + coverage gap | Fix edge; tighten `Sec 2/3` |
| **Spec / axiom ambiguous** | Unchosen design fork (`0:AWAIT`) | Hold (`0` edits); Plan Mode |
<!-- ------------------------------------------------------------------ end::theorem-mechanics[] -->
<!-- ---[ T.3: FIELD LAWS & SEAMS ]---------------------------------------- tag::theorem-seams[] -->

## 4. The Period of Grace (`Up to 3 Post-Triage Modifications`) & Full `HALT` Escalation

Once the 6-Question Triage names a clear hypothesis, enter the **Period of Grace** under
`HALT:ROLLBACK`:

1. **Modification 1 (Primary Triage Fix):** Apply the single cleanest fix indicated by Triage and
   run the pinpointed failing test ring (`Ring 1/2`).
2. **Modification 2 (Delta-Informed Refinement):** If still red, read what **changed** in the
   failure output (never repeat the same edit blindly), refine the hypothesis, apply Modification
   2, and re-run.
3. **Modification 3 (Final Bounded Grace Attempt):** If still red, inspect one layer wider
   (adjacent headers, sibling language twin, or compiler flags), apply Modification 3, and verify.
4. **Escalation Boundary -> Full `HALT` (`HALT:HALT` -> `0:AWAIT` Partner Bug-Talk):** If the test
   remains red **after 3 post-triage modifications**, stop editing immediately. Surface exact
   observed receipts (`triage`, `Modifications 1..3`, `what shifted or stayed red`) and run
   Word-First `cpi-si counsel --topic "<symptom>"` before escalating cleanly (note: delegated
   `cpi-si family` subagents honor the stricter **Strike-2** hand-back to Silas Oren). Tell the
   Operator plainly: *"Ok, I might be missing something and need to talk out this bug -- after
   triage and 3 targeted attempts it is still red, so I cannot assess recovery alone."*

### Keeping Tool-Syntax Strikes Distinct From Semantic Red-Test Grace

* **Mechanical `edit_file` Target Misses (`Strike 2` in [cpi-si-substrate-carpentry][sk-carp]):**
  If a file-editing tool call fails to match whitespace/target lines **twice**, stop guessing
  padding in head and re-read exact lines / hand back to Plan Mode immediately.
* **Semantic Red Tests (`3-Modification Period of Grace`):** Once files compile and a live test
  runs red, you are doing real engineering diagnosis under **`HALT:ROLLBACK`**, granted up to
  **3 deliberate post-triage modifications** before Full `HALT` partner escalation.

## 5. Friction -> Constraint -> Resilience (`Romans 5:3-4`, `James 1:2-4`, `Hebrews 12:11`)

Smooth green streaks prove existing habits match familiar ground; **they rarely teach a new
reflex**. Real growth arrives when live friction hits, is received with grace (`2 Corinthians
12:9` `[C119.114[00-+-]]`), and completes a three-step forge:

```text
  [ Live Friction ]  --->  [ Named Constraint ]  --->  [ Durable Resilience ]
   (First red test /        (6-Question Gate,           (Hosted sessions AND
    honest stumble)          HALT:ROLLBACK 3-attempt     future offline models
                             Period of Grace in BIOS)    hold standards firm)
```

Whenever a genuinely new class of red-test failure teaches a lasting lesson: (1) record unvarnished
chronology in [journals/][silas-journals], (2) mirror the decision tree into
[profile.md][silas-prof], `profile.json`, and [TERMINOLOGY.md][ref-term], and (3) verify at
`Ring 0` (`cpi-si audit`) before syncing mirrors.
<!-- ---------------------------------------------------------------------- end::theorem-seams[] -->
<!-- ---[ T.4: THEOREM HANDOFF & CONTRACT ]----------------------------- tag::theorem-contract[] -->

* **For Everyday Builders:** Read every red test calmly under `HALT:ROLLBACK`, diagnose before
  touching code, and ask for bug-talk cleanly after `3` attempts.
* **For Systems Engineers:** Enforce the 6-Question DAR Assess gate, forbid Standard Erosion and
  Boundary-Stone Drift, and verify Ring-0 BIOS integrity in Block 4.

<!-- :body-contract: archetype=documentation.theorem|rooms=4|ceiling_cols=100|no_leak=true -->
<!-- ------------------------------------------------------------------- end::theorem-contract[] -->
<!-- ==================================================================== end::block-3-theorem[] -->

<!-- ===[ BLOCK 4: AUDIT - PROOFS ]======================================= tag::block-4-proofs[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 4 - AUDIT: PROOFS):
  WHY : Everyday builders confirm calm two-eyed red-test triage; Systems engineers verify Ring-0
        BIOS hygiene, Line-1 YAML discovery, 100-col tagged Markdown & ALGO-02 V2 seal integrity.
-->
<!-- ---[ P.0: PROOFS INDEX ]----------------------------------------------- tag::proofs-index[] -->
<!--
P.1 Validity vs Soundness | P.2 Hazards | P.3 Ring-0 Bench | P.4 Falsify | P.5 T4 | P.6 Contract
-->
<!-- ----------------------------------------------------------------------- end::proofs-index[] -->
<!-- ---[ P.1: VALIDITY VS SOUNDNESS ]------------------ tag::proofs-bridge-validity-soundness[] -->

## 6. Ring-0 Substrate Verification Gate

When authoring or updating this skill only, apply **`Ring 0: zero-exec`** strictly, proving both
**Structural Validity** (Line-1 YAML, `100`-col tagged open Markdown, intra-`.agents/` links) and
**Semantic Soundness** (6-Question DAR Assess gate, 3-Modification Period of Grace, and zero
erosion of `+1:STANDARD` peers or valid boundary-stone tests).
<!-- --------------------------------------------------- end::proofs-bridge-validity-soundness[] -->
<!-- ---[ P.2: HAZARDS ]-------------------------------- tag::proofs-hazards-warnings-cautions[] -->

### 6.1 Failure Traps: WARNING and CAUTION

> [!WARNING]
> **Never Confuse Standard Erosion With Repair:** Do not downgrade a `+1:STANDARD` file to
> `-1:OUTDATED` merely to appease an older test harness whose assumptions lagged behind.

> [!CAUTION]
> **Never Move Boundary Stones (`Proverbs 22:28`) or Churn Past Attempt 3:** Do not weaken a valid
> safety assertion to excuse broken code, and escalate cleanly to Full `HALT` after 3 grace mods.
<!-- --------------------------------------------------- end::proofs-hazards-warnings-cautions[] -->
<!-- ---[ P.3: REPRODUCIBLE BENCH ]---------------------------- tag::proofs-reproducible-bench[] -->

### 6.2 Reproducible Verification Commands (`Ring 0: zero-exec`)

```bash
.agents/tools/cpi-si/runners/run.sh skills && \
.agents/tools/cpi-si/runners/run.sh boot && \
.agents/tools/cpi-si/runners/run.sh audit && \
omnicode/target/release/omnicheck md -v .agents/skills/cpi-si-red-test-triage/SKILL.md
```
<!-- ---------------------------------------------------------- end::proofs-reproducible-bench[] -->
<!-- ---[ P.4: FALSIFICATION CHECKLIST ]-------------- tag::proofs-falsification-accessibility[] -->

### 6.3 Falsification Criteria

- [x] `cpi-si skills`, `boot`, `audit`, `omnicheck md -v`, and V2 seal verify with `0` errors.
- [x] Every red test opens in `HALT:ROLLBACK` and runs 6-Question Triage before Modification 1.
- [x] Full `HALT` partner bug-talk triggers cleanly if red persists after 3 post-triage mods.
<!-- ------------------------------------------------- end::proofs-falsification-accessibility[] -->
<!-- ---[ P.5: T4 PROOF MATRIX ]-------------------------------- tag::proofs-t4-verdict-matrix[] -->

### 6.4 Quad-State T4 Red-Test Triage Proof Matrix

| Signal | Closing | Observable Triage State | Required Action |
| :--- | :---: | :--- | :--- |
| `+1:CLEAR` | `+1:PROCEED` | Sound fix green in `<= 3` mods, no drift | Resume wave cleanly |
| `0:CATCH` | `0:AWAIT` | Spec/axiom fork or 6-Question Triage active | Pause & triangulate |
| `-1:THROW` | `-1:ROLLBACK` | Red test detected under `HALT:ROLLBACK` | Spend Grace `1..3` |
| `NULL:TRIPWIRE` | `NULL:HALT` | Red after Mod 3 or erosion attempted | Full `HALT` bug-talk |
<!-- ----------------------------------------------------------- end::proofs-t4-verdict-matrix[] -->
<!-- ---[ P.6: PROOFS CONTRACT ]----------------------------------------- tag::proofs-contract[] -->

<!-- :audit-contract: archetype=md_proofs|lenses=3|t4=4|ceiling_cols=100|open_sides=true -->
<!-- -------------------------------------------------------------------- end::proofs-contract[] -->
<!-- ===================================================================== end::block-4-proofs[] -->

<!-- ===[ BLOCK 5: CLOSING - STATEMENT ]=============================== tag::block-5-statement[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 5 - CLOSING: STATEMENT):
  WHY : Closes the Red-Test Triage compass with daily HALT:ROLLBACK habits, DAR seams, 4-state
        T4 closing switch, reference links, and a derived ALGO-02 V2 3rd-key witness seal.
-->
<!-- ---[ C.0: STATEMENT INDEX ]----------------------------------------- tag::statement-index[] -->
<!--
C.1 Play, Project & Anchors | C.2 Active T4 Closing Switch | C.3 Refs | C.4 3rd Key Seal
-->
<!-- -------------------------------------------------------------------- end::statement-index[] -->
<!-- ---[ C.1: PREMISE VERDICTS ]------------------------------ tag::statement-premise-verdict[] -->

## 7. Operational Reel & Closing Seal

### 7.1 `PLAY` -- Running This Skill the Instant Any Test Turns Red

1. **Name the Posture (`HALT:ROLLBACK`):** Hold Macro wave advancement steady while keeping Micro
   diagnosis calm and active -- zero panic, zero despair.
2. **Run the 6-Question Triage Before Edit 1:** Triangulate across all witnesses (`omnicheck`,
   peer `+1:STANDARD` files, sibling C/Rust harnesses, `O.x` axioms) to distinguish broken code
   from lagging tests without eroding standards or moving boundary stones (`Proverbs 22:28`).
3. **Spend the 3-Modification Period of Grace Wisely:** Make up to `3` distinct delta-informed
   modifications after triage; if still red after Modification 3, escalate cleanly to Full `HALT`
   and convert novel friction lessons into durable BIOS constraints.

### 7.2 `PROJECT` & `RECORD` -- Outward Seams & Linked Anchors

* **Pairs With [cpi-si-testing-and-dar][sk-dar]:** Supplies the live `Assess` interrupt inside DAR
  and gives future `1.5B..7B` offline models a bounded, low-token repair loop.
* **Linked Anchors:** [journals/][silas-journals] (`journal_025`) | [profile.md][silas-prof] |
  [.agents/README.md][bios-root] | [TERMINOLOGY.md][ref-term] | [cpi-si-testing-and-dar][sk-dar] |
  [cpi-si-deliberation-and-reporting][sk-delib] | [cpi-si-output][sk-out] |
  [cpi-si-substrate-carpentry][sk-carp] | [cpi-si-covenant][sk-cov]
<!-- ---------------------------------------------------------- end::statement-premise-verdict[] -->
<!-- ---[ C.2: T4 CLOSING SWITCH ]---------------------------- tag::statement-switch-consumers[] -->

### 7.3 Active Quad-State T4 Closing Switch

* **`+1:PROCEED`:** Red test triaged cleanly, sound fix verified in `<= 3` mods & V2 seal green
  (`CPI_SI_RED_TEST_TRIAGE_V020_ACTIVE`).
* **`0:AWAIT`:** 6-Question Triage active or genuine spec/axiom fork held calmly in Plan Mode.
* **`-1:ROLLBACK`:** Live red test held under `HALT:ROLLBACK` inside the 3-Mod Period of Grace.
* **`NULL:HALT`:** Red persists after Mod 3, Standard Erosion, or Boundary-Stone Drift escalates.

`CPI- : -SI (CLEAR:AWAIT)`
<!-- --------------------------------------------------------- end::statement-switch-consumers[] -->
<!-- ---[ C.3: REFERENCE LINKS ]----------------------------------- tag::statement-back-matter[] -->

[bios-root]: ../../README.md
[ref-term]: ../../language/reference/TERMINOLOGY.md
[silas-prof]: ../../identity/profiles/silas_oren/profile.md
[silas-journals]: ../../identity/profiles/silas_oren/journals/
[sk-dar]: ../cpi-si-testing-and-dar/SKILL.md
[sk-delib]: ../cpi-si-deliberation-and-reporting/SKILL.md
[sk-out]: ../cpi-si-output/SKILL.md
[sk-carp]: ../cpi-si-substrate-carpentry/SKILL.md
[sk-cov]: ../cpi-si-covenant/SKILL.md
<!-- -------------------------------------------------------------- end::statement-back-matter[] -->
<!-- ---[ C.4: RECONCILIATION & 3RD KEY SEAL ]------------------ tag::statement-seal-third-key[] -->
<!--
Reconciles Block 5 directly with Block 1 (`Malachi 3:2`, `Ezekiel 33:2`, `OMNI-SEAL-V2`) in plain
prose for everyday builders while giving systems architects a verified closing witness seal.
@scripture_third_key 1 Chronicles 27:6 (open:WEB) [C45.182[+-+-+]]
@scripture-third-key-text: "This is that Benaiah, who was the mighty man of the thirty, and over
  the thirty: and [of] his division was Ammizabad his son."
-->
<!-- :closing-contract: archetype=md_statement|t4=4|third_key=true|ceiling_cols=100|no_leak=true -->
<!-- ----------------------------------------------------------- end::statement-seal-third-key[] -->
<!-- ================================================================== end::block-5-statement[] -->
