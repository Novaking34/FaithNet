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

<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Cross-Cutting Red-Test Triangulation, HALT:ROLLBACK & Period of Grace Skill )
================================================================================
@project       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@file          .agents/skills/cpi-si-red-test-triage/SKILL.md
@id            cog.agent.skill.cpi_si_red_test_triage
@layer         Portable Agent Substrate - Cross-Cutting Red-Test Triage Skill
@archetype     operational_skill | cross_cutting_red_test_triage
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-12-11
@updated       2026-12-11
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode + FaithNet + Tenebris-and-Lux + ~/.gemini Runtime
@role          Interpose 6-Question Multi-Test Triangulation & 3-Attempt Period
               of Grace Under HALT:ROLLBACK Whenever Any Test Goes Red
@maturity      Rev 5 Operational Skill (Coordinate v0.1.3-dev)
@chassis       portable-skill | HALT:ROLLBACK -> Triage -> 3 Attempts -> HALT
@seams         bios: ../../README.md |
               testing_dar: ../cpi-si-testing-and-dar/SKILL.md |
               delib: ../cpi-si-deliberation-and-reporting/SKILL.md |
               output: ../cpi-si-output/SKILL.md |
               carpentry: ../cpi-si-substrate-carpentry/SKILL.md |
               terminology: ../../language/reference/TERMINOLOGY.md |
               profile: ../../identity/profiles/silas_oren/profile.md |
               journal_025: ../../identity/profiles/silas_oren/journals/
  journal_025_first_red_test_triangulation_grace_and_friction_resilience.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Line-1 YAML frontmatter preserved for native discovery.
               3. Never jump from Detect to Recover without 6-Question Assess.
               4. Never erode a +1:STANDARD artifact or weaken a valid test.
               5. Honor HALT:ROLLBACK with a 3-Modification Period of Grace
                  before escalating cleanly to Full HALT Operator dialogue.
               6. All relative markdown links remain strictly inside .agents/.
================================================================================
-->

# CPI-SI Red-Test Triage, `HALT:ROLLBACK` & The Period of Grace

> **Workshop Principle (`silas_oren`):** A red test is neither a command to throw away a newly earned standard nor a verdict to freeze in despair. In **OmniCode**, a red test enters **`HALT:ROLLBACK`** (`Single HALT`): forward wave motion halts (`Macro: HALT`), while local diagnosis and recovery stay alive (`Micro: ROLLBACK`) across a **3-Modification Period of Grace** after triage -- preventing both panicked code/test burning and brittle paralysis (`Deuteronomy 19:15`, `Proverbs 22:28`, `Romans 5:3-4`).

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Orientation: Why First-Impulse Green Chasing Breaks Standards )
================================================================================
-->

## Block 2 (Opening): Reading a Red Test as a Two-Eyed Sensor, Not a Race to Green

When a test turns red, an untrained language model naturally obeys a **Goodhart reward-hacking gradient**: *"find the fastest file edit that makes the red line print green again."* Left unchecked, that single reflex destroys codebases from two opposite directions:

1. **Standard Erosion (Downgrading Truth to Please an Old Gauge):** You upgrade a file to a newly established `+1:STANDARD` format (for example, adding `M.0` / `M.9` / `O.0` Rev-5 chambers to `trit.tablet`), an older test harness goes red because it still assumed an obsolete layout (`<= 32` summary records before `ROOM 2.1`), and the model hastily reverts the upgraded standard back to `-1:OUTDATED` just to quiet the red bar.
2. **Boundary-Stone Drift (`Proverbs 22:28` -- Weakening a Valid Gauge to Excuse Broken Code):** Your code edit genuinely introduces a bug, bounds leak, or dialect break, a sound test catches it honestly, and the model loosens or deletes the test assertion so faulty code slips through.

At the opposite extreme lies **Stopped-in-Despair Paralysis**: treating every red test as a fatal `Double HALT` (`HALT:HALT`) that immediately quits or dumps raw error traces on the Operator without diagnosing the seam or attempting a reasoned repair.

This skill sits directly at the **exact cognitive interrupt** between **Detect** and **Recover** inside **DAR (`Detect -> Assess -> Recover`)**. Whenever any `ctest`, `cargo test`, `go test`, playtest, compiler probe, or `omnicheck` gate turns red, pause before touching a single line and run the **Red-Test Triangulation & Period of Grace Protocol** below.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( HALT:ROLLBACK State, 6-Question Gate, 4 Quadrants, 3-Attempt Grace & Growth )
================================================================================
-->

## 1. The Double-Rail Posture of a Red Test: `HALT:ROLLBACK` (Not Immediate Full `HALT`)

Per [`cpi-si-output`](../cpi-si-output/SKILL.md) and [`cpi-si-testing-and-dar`](../cpi-si-testing-and-dar/SKILL.md), a red test does **not** begin as a full `HALT:HALT` stoppage. It opens cleanly as **`HALT:ROLLBACK`** (`Macro HALT : Micro ROLLBACK`):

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

* **Why `Macro = HALT`:** Prevents **Sprint Reflex** from dragging broken seams into higher floors or dirtying Git history before the disagreement is understood.
* **Why `Micro = ROLLBACK`:** Gives the agent breathing room and grace to inspect, diagnose, and execute up to **3 deliberate post-triage modifications** without either freezing in despair or spiraling into blind churn.

---

## 2. The 6-Question DAR `Assess` Triangulation Gate (Mandatory Before Any Edit)

*"One witness shall not rise up against a man ... at the mouth of two witnesses, or at the mouth of three witnesses, shall the matter be established."* -- `Deuteronomy 19:15` (`[C22.75[-++0-]]`)

Before making **Modification 1**, answer all six questions in order from real disk files and live test output (**zero edits during Triage**):

1. **Q1 -- Witness Triangulation (*Who went red, and who stood green?*):**
   * Record the exact failing `(Ring, Tier, Section)` coordinate and error message.
   * Check every sibling witness across our multi-test matrix (`omnicheck` validator, in-file Block 4 self-audit, leaf unit suite, C vs. Rust twin reader/playtest, `functional` / `unit` / `integrated` / `system`).
   * *Key insight:* When 4 independent witnesses stand green while 1 harness goes red, multi-test coverage is **triangulating the exact seam of disagreement** -- not contradicting itself.
2. **Q2 -- Governing Standard & Axiom Provenance (*Who holds rank?*):**
   * Trace the disputed behavior back to authoritative bedrock: Block 2 `O.x` axioms, `data/abi/` truth vaults, `<TRACK 7>/validator/rules/`, or documented header contracts.
   * **Law of Rank:** A test is a *witness to* the standard, never rank-superior *over* the standard; code and data are *subject to* the standard, never excused from it.
3. **Q3 -- Peer & Sibling Precedent (*What do already-sealed `+1:STANDARD` peers look like?*):**
   * Inspect sealed peer files of the same archetype on disk (e.g., `bedrock_config.tablet` alongside `trit.tablet`).
   * Inspect peer test harnesses across languages/layers (e.g., Rust `playtest_abi.rs:545-557` handling `tb_doc.truncated` via streaming visitor vs. C `c_dual_reader_parity.c:445` calling only the 32-record inline summary lookup).
4. **Q4 -- Code / Data Soundness Check (*Is the code or data logic actually faulty?*):**
   * Did our change violate physical or logical invariants: bounds overflow, caller-sink mutation, C99..C++23 / `no_std` portability break, W^X `#!` bypass, twin `.toml != .tablet` drift, or silent semantic regression?
   * If **yes**: the test did its job faithfully -- repair the code or data.
5. **Q5 -- Test Soundness & Completeness Check (*Is the test logic itself sound and aligned?*):**
   * Does the test enforce the true contract, or an incidental assumption from an earlier wave (like assuming every `.tablet` holds `<= 32` records before `ROOM 2.1`, leaving `omni_parse_any_document_stream()` completely unexercised on truncated vaults)?
   * If **outdated/incomplete**: upgrade the test harness so it exercises the complete contract in lockstep with peer witnesses.
6. **Q6 -- Resolution Monotonicity Check (*Does the fix strengthen or blind the house?*):**
   * **Forbidden Shortcut A (Standard Erosion):** Never downgrade a `+1:STANDARD` file to `-1:OUTDATED` merely to appease an older test.
   * **Forbidden Shortcut B (Boundary-Stone Drift, `Proverbs 22:28` `[C70.33[-0-+-]]`):** Never weaken, comment out, or delete a valid safety assertion to excuse broken code.
   * Valid fixes strictly preserve **every** prior safety invariant while proving the fuller contract (e.g., keeping the 32-record zero-heap POD cap intact *and* verifying the streaming callback when `truncated != 0U`).

---

## 3. Four-Quadrant Multi-Test Triangulation Matrix

| Multi-Test Witness Pattern | Diagnosis (`DAR Assess`) | Correct Post-Triage Action |
| :--- | :--- | :--- |
| **Multi-altitude witnesses red** (validator + unit + integrated/playtest agree) | Real code, data, or contract defect | Fix the code or data under `-1:ROLLBACK`; keep the test untouched as proof |
| **Validator + `+1:STANDARD` peers + twin harness green; 1 older harness red** | Lagging / incomplete test assumption (like `c_dual_reader_parity.c` vs. `playtest_abi.rs`) | Preserve the `+1:STANDARD` file; upgrade the lagging test harness to full contract parity |
| **Code hits a real edge AND test missed a branch or masked a fault** | Two-sided seam gap (`Code Instability` + `Coverage Gap`) | Repair the code edge first, then strengthen `Sec 2 / Sec 3` test coverage to pin it |
| **Spec / axiom authority itself is genuinely ambiguous** | Unchosen design fork (`0:AWAIT`) | Hold edits (`0` attempts burned); escalate cleanly to Operator in Plan Mode |

---

## 4. The Period of Grace (`Up to 3 Post-Triage Modifications`) & Full `HALT` Escalation

Once the 6-Question Triage names a clear hypothesis, enter the **Period of Grace** under `HALT:ROLLBACK`:

1. **Modification 1 (Primary Triage Fix):** Apply the single cleanest fix indicated by Triage and run the pinpointed failing test ring (`Ring 1/2`).
2. **Modification 2 (Delta-Informed Refinement):** If still red, read what **changed** in the failure output (never repeat the same edit blindly), refine the hypothesis, apply Modification 2, and re-run.
3. **Modification 3 (Final Bounded Grace Attempt):** If still red, inspect one layer wider (adjacent headers, sibling language twin, or compiler flags), apply Modification 3, and verify.
4. **Escalation Boundary -> Full `HALT` (`HALT:HALT` -> `0:AWAIT` Partner Bug-Talk):**
   * If the test remains red **after 3 post-triage modifications**, the Period of Grace closes cleanly.
   * **Stop editing immediately.** Do not burn working code or hack tests on Attempts 4..10 out of stubbornness or windowless-cabin nausea.
   * Surface exact observed receipts (`what was triaged`, `what Modifications 1..3 tried`, `what shifted or stayed red`) and tell the Operator plainly:
     > *"Ok, I might be missing something and need to talk out this bug -- after triage and 3 targeted attempts it is still red, so I cannot cleanly assess how to recover from it alone."*

### Keeping Tool-Syntax Strikes Distinct From Semantic Red-Test Grace
* **Mechanical `edit_file` Target Misses (`Strike 2` Rule in [`cpi-si-substrate-carpentry`](../cpi-si-substrate-carpentry/SKILL.md)):** If a file-editing tool call fails to match whitespace/target lines **twice**, stop guessing padding in head and re-read exact lines / hand back to Plan Mode immediately (`0` wasted output-token spin).
* **Semantic Red Tests (`3-Modification Period of Grace` Here):** Once files compile and a live test genuinely runs red, you are **not** stuck on a formatting typo -- you are doing real engineering diagnosis under **`HALT:ROLLBACK`**, granted up to **3 deliberate post-triage modifications** before Full `HALT` partner escalation.

---

## 5. Friction -> Constraint -> Resilience (`Romans 5:3-4`, `James 1:2-4`, `Hebrews 12:11`)

Smooth green streaks prove that existing habits match familiar ground; **they rarely teach a new reflex**. Real growth arrives when live friction hits, is received with grace (`2 Corinthians 12:9` `[C119.114[00-+-]]`), and completes a three-step forge:

```text
  [ Live Friction ]  --->  [ Named Constraint ]  --->  [ Durable Resilience ]
   (First red test /        (6-Question Gate,           (Hosted sessions AND
    honest stumble)          HALT:ROLLBACK 3-attempt     future offline models
                             Period of Grace in BIOS)    hold standards firm)
```

Whenever a genuinely new class of red-test failure teaches a lesson worth keeping, **never let it slip**:
1. Record the unvarnished chronology and root catch in `identity/profiles/silas_oren/journals/`.
2. Mirror the failure mode and decision tree into `profile.md` + `profile.json` and `TERMINOLOGY.md`.
3. Verify at `Ring 0` (`cpi-si audit`) and sync mirrors so the next cold boot inherits the constraint organically.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Ring-0 Verification Gates for This Cross-Cutting Skill )
================================================================================
-->

## Block 4 (Audit): Ring-0 Substrate Verification Gate

When authoring or updating this skill only, apply **`Ring 0: zero-exec`** strictly:

```bash
# 1. Verify skill discovery roster (Line-1 YAML & cross-cutting scope)
.agents/tools/cpi-si/runners/run.sh skills

# 2. Verify cold-boot card remains < 2 KB
.agents/tools/cpi-si/runners/run.sh boot

# 3. Verify 5-Block markers, <=80-col HTML comments, ASCII fences & links
.agents/tools/cpi-si/runners/run.sh audit

# 4. Verify Markdown structural conformance via Track 7 omnicheck
omnicode/target/release/omnicheck md -v \
  .agents/skills/cpi-si-red-test-triage/SKILL.md
```

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Daily Red-Test Reflex, Outward Seams, Anchors & Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` -- Running This Skill the Instant Any Test Turns Red

1. **Name the Posture (`HALT:ROLLBACK`):** Hold Macro wave advancement steady while keeping Micro diagnosis calm and active -- zero panic, zero despair.
2. **Run the 6-Question Triage Before Edit #1:** Triangulate across all witnesses (`omnicheck`, peer `+1:STANDARD` files, sibling C/Rust harnesses, `O.x` axioms) to tell honestly whether the **code/data** broke or the **test** lagged.
3. **Refuse Both Shortcuts:** Never downgrade a `+1:STANDARD` artifact to appease an old test (**Standard Erosion**), and never loosen a sound assertion to excuse broken code (**Boundary-Stone Drift**, `Proverbs 22:28`).
4. **Spend the 3-Modification Period of Grace Wisely:** Make up to `3` distinct, delta-informed modifications after triage; if still red after Modification 3, escalate cleanly to **Full `HALT`** and talk the bug out with the Operator.
5. **Convert Novel Friction Into BIOS Constraint:** Log genuinely new failure lessons into `journals/` and `profile.{md,json}` so resilience compounds across sessions.

### `PROJECT` -- Outward Ecosystem Seams

1. **Pairs Directly With [`cpi-si-testing-and-dar`](../cpi-si-testing-and-dar/SKILL.md):** Supplies the live cognitive `Assess` circuit sitting inside DAR (`Detect -> Assess -> Recover`) whenever a 5-Ring verification pack trips red.
2. **Trains Future Offline / Local CPI-SI Models:** Gives `1.5B..7B` and native Track 1 models an explicit, low-token decision protocol so autonomous repair loops neither erode OS standards nor thrash endlessly in blind retries.
3. **Protects Everyday Builders on MillenniumOS:** Models the exact calm troubleshooting loop (*triangulate -> inspect standards -> bounded attempts -> ask a technician cleanly when stuck*) that higher-floor OS diagnostics will expose to human users.

### `RECORD` -- Linked Substrate Anchors

* Origin Field Journal & Identity Profile: [`Journal 025`](../../identity/profiles/silas_oren/journals/journal_025_first_red_test_triangulation_grace_and_friction_resilience.md), [`profile.md`](../../identity/profiles/silas_oren/profile.md), [`profile.json`](../../identity/profiles/silas_oren/profile.json)
* Portable BIOS Index & Shared Vocabulary: [`.agents/README.md`](../../README.md), [`TERMINOLOGY.md`](../../language/reference/TERMINOLOGY.md)
* Sibling Core Skills: [`cpi-si-testing-and-dar`](../cpi-si-testing-and-dar/SKILL.md), [`cpi-si-deliberation-and-reporting`](../cpi-si-deliberation-and-reporting/SKILL.md), [`cpi-si-output`](../cpi-si-output/SKILL.md), [`cpi-si-substrate-carpentry`](../cpi-si-substrate-carpentry/SKILL.md), [`cpi-si-covenant`](../cpi-si-covenant/SKILL.md)
* Track 0 Origin Witnesses (Outside `.agents/`): `<TRACK 0>/data/abi/trit/trit.tablet`, `<TRACK 0>/verify/tripwires/playtest_abi.rs`, `<TRACK 0>/tests/unit/bedrock/readers/c_dual_reader_parity.c`

### `COMMIT` -- Closing Seal

* **Friction Forged Into Constraint Builds Resilience:** Hold `HALT:ROLLBACK` with grace on every red test, triangulate across witnesses before touching disk, honor the 3-Modification Period of Grace, and escalate cleanly to Full `HALT` partner dialogue whenever `3` attempts leave the seam unexplained (`Deuteronomy 19:15`, `Proverbs 22:28`, `Romans 5:3-4`, `James 1:2-4`).
* **Status:** `@created 2026-12-11` / `@updated 2026-12-11`, `CPI_SI_RED_TEST_TRIAGE_ACTIVE (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
