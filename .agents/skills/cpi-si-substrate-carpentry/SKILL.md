---
name: cpi-si-substrate-carpentry
description: >-
  Cross-cutting discipline for maintaining, refactoring, and verifying the Portable Cognitive
  BIOS (.agents/) and Big House multi-language tooling. Governs the Base-First Work Loop,
  the Four-Language Line in the Sand (C23/C11, Rust, 0-dep Go 1.26, Python scratch-only),
  1:1 durable registries vs. disposable scratchpads, 6-mirror portability, and Go audit gates.
---

<!-- ===[ BLOCK 1: METADATA ]=========================================== tag::block-1-metadata[] -->
<!--
WHAT/HOW/WHEN/WHERE/WHY (BLOCK 1 - METADATA):
  WHAT : Invisible 5-Block header ledger for the CPI-SI Substrate Carpentry cross-cutting skill.
  HOW  : Wrap lines <= 100 ASCII cols; zero side walls; pair 100-col tag::[] / end::[] seams.
  WHEN : Activated when refactoring, authoring, auditing, or syncing .agents/ and multi-lang tools.
  WHERE: Directly below Line-1 YAML frontmatter and above Block 2 (Axioms); renders invisibly.
  WHY  : Anchors Base-First Loop, Four-Language Line, Single-Block edits & 6-mirror sync laws.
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
@doc-file:          .agents/skills/cpi-si-substrate-carpentry/SKILL.md
@doc-id:            cog.agent.skill.cpi_si_substrate_carpentry
@doc-group:         omnicode.agents.skills
@doc-layer:         Portable Agent Substrate - Cross-Cutting Craft Skill
@doc-archetype:     operational_skill | cross_cutting_substrate_carpentry
@doc-version:       0.2.0-dev
@doc-coordinate:    20% of Cycle 0 toward 1.0.0
@doc-interface-rev: Rev 5
@doc-status:        active-framing
@doc-created:       2026-11-20
@doc-updated:       2026-12-27
@doc-repository:    https://github.com/Novaking34/OmniCode_Framework
-->
<!-- ---------------------------------------------------------------------- end::meta-identity[] -->
<!-- ---[ M.4..M.6: PLACEMENT, AUDIENCE & INVARIANTS ]-------------------- tag::meta-placement[] -->
<!--
@doc-book:       portable-cognitive-bios-skills
@doc-chapter:    skills/cpi-si-substrate-carpentry
@doc-role:       Enforce Base-First Loop, Four-Language Line, Regimes & 6-Mirror Go Audit Gates
@doc-audience:   Everyday Builders + Intermediate Developers + Systems Engineers & CPI-SI Agents
@doc-maturity:   Framing Active (100-Col Tagged Open HTML Borders; +1:STANDARD Operational Skill)
@doc-seams:      bios: ../../README.md | cli: ../../tools/cpi-si/README.md |
                 dar: ../cpi-si-testing-and-dar/SKILL.md | bench: ../../scratchpads/bench_guide.md
@doc-invariants: <=100 cols; 7-bit ASCII; LF; Line-1 YAML; 4-Lang Line; 0 bulk scripts; audit=0
-->
<!-- --------------------------------------------------------------------- end::meta-placement[] -->
<!-- ---[ M.7: SCRIPTURE GROUNDING & SEAL ]------------------------------- tag::meta-grounding[] -->
<!--
@scripture-kjv:       1 Kings 10:12
@scripture-kjv-text:  "And the king made of the almug trees pillars for the house of the LORD, and
                       for the king's house, harps also and psalteries for singers: there came no
                       such almug trees, nor were seen unto this day."
@scripture-web:       Exodus 38:4
@scripture-web-text:  "He made for the altar a grating of a network of brass, under the ledge
                       around it beneath, reaching halfway up."
@scripture-principle: Sound timber joinery and clean language lines keep all six BIOS mirrors firm.
@scripture_seal OMNI-SEAL-V2:O:1e0d4ae492e9dbfced311f6e:39acebcb4a34b7b5b3e56168745016ed4dab7d5824c763ec
-->
<!-- --------------------------------------------------------------------- end::meta-grounding[] -->
<!-- ---[ M.8: TRI-AUDIENCE PURPOSE ]--------------------------------------- tag::meta-purpose[] -->
<!--
@purpose-layman:       Explains why base-first carpentry keeps all six .agents/ mounts clutter-free.
@purpose-intermediate: Maps Four-Language lanes, durable vs disposable regimes & 6-mirror gates.
@purpose-expert:       Pins Option A single-block edits, anti-nausea rules & hidden cipher rules.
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

# CPI-SI Substrate Carpentry & Four-Language Discipline

> "And the king made of the almug trees pillars for the house of the LORD, and for the king's
> house..."
> -- 1 Kings 10:12 (KJV)
> "He made for the altar a grating of a network of brass, under the ledge around it beneath..."
> -- Exodus 38:4 (WEB)
<!-- ------------------------------------------------------------------ end::preamble-epigraph[] -->
<!-- ---[ O.2: LEAD & ORIENTATION ]------------------------------- tag::preamble-lead-abstract[] -->

**Workshop Principle (`silas_oren`):** Cedar timber is measured twice on dry benches before anyone
drives a joinery peg. Good carpentry across `.agents/` means getting the base right first, keeping
durable archives separate from disposable sheets, and running tools that never drop build sludge
across six mirrors.
<!-- ------------------------------------------------------------- end::preamble-lead-abstract[] -->
<!-- ---[ O.3: STRUCTURAL PILLARS ]----------------------------- tag::axioms-structural-pillar[] -->

## Keeping a 6-Mirror Substrate Solid Without Bloat

When `.agents/` copies cleanly across six mounts (`OmniCode/.agents`, `omnicode/.agents`,
`FaithNet/.agents`, `Tenebris-and-Lux/.agents`, `~/.gemini/.agents`, and
`~/.gemini/antigravity/knowledge`), sloppy habits multiply six times over: broken relative links,
`__pycache__` clutter, mismatched folder structures, or rigid JSON checklists dropped onto
disposable notes.

This skill encodes the structural lessons earned while upgrading root `.agents/` from a flat
`26`-file folder into a self-verifying substrate ([.agents/README.md][bios-root]).
<!-- ----------------------------------------------------------- end::axioms-structural-pillar[] -->
<!-- ---[ O.4: SCOPE & ADMONITIONS ]---------------------------- tag::axioms-scope-admonitions[] -->

> [!IMPORTANT]
> **Base-First & Zero-Bulk-Script Law:** Settle base metadata before downstream layers, craft
> edits directly at most one block per file per turn, and verify Go `audit = 0` before syncing.
<!-- ----------------------------------------------------------- end::axioms-scope-admonitions[] -->
<!-- ---[ O.5: VOCABULARY ]-------------------------------------------- tag::axioms-vocabulary[] -->

### Key Carpentry Terms

* **Four-Language Line in the Sand:** C23/C11 silicon floor, Rust 2024 compilers/validators,
  0-dep Go 1.26 networking & BIOS CLI, and Python quarantined strictly to non-load-bearing scratch.
* **Support-Beam Carpentry (`Minor != Little`):** Building clean data-driven beams on minor tasks
  rather than duct-tape stubs when future waves will rest real load on them.
<!-- ------------------------------------------------------------------ end::axioms-vocabulary[] -->
<!-- ---[ O.6: BOUNDS CHECKLIST ]-------------------------------- tag::axioms-bounds-checklist[] -->

### Verified Carpentry Bounds

- [x] Durable registries (`1:1` SSOT) kept strictly separate from disposable `scratchpads/`.
- [x] Zero binaries inside `.agents/tools/` and zero `.py` files inside `.agents/skills/`.
- [x] Strict Single-Block Editing (`1 block/file/turn`) + Strike-2 Plan Mode hand-back enforced.
<!-- ------------------------------------------------------------ end::axioms-bounds-checklist[] -->
<!-- ---[ O.7: TRI-AUDIENCE MODEL & POSTURE ]------------------------ tag::axioms-mental-model[] -->

> **For Everyday Builders, Intermediate Developers & Systems Architects:** Everyday builders see
> clean folder boundaries without clutter; intermediate developers apply the Four-Language Line and
> Base-First Loop in Block 3; systems architects verify `-race`, cross-OS runners & Go `audit`.

<!-- :intake-posture: archetype=md_axioms|ceiling_cols=100|open_sides=true|no_leak=true -->
<!-- ---------------------------------------------------------------- end::axioms-mental-model[] -->
<!-- ===================================================================== end::block-2-axioms[] -->

<!-- ===[ BLOCK 3: BODY - THEOREM ]====================================== tag::block-3-theorem[] -->
<!-- ---[ T.0: THEOREM INDEX ]--------------------------------------------- tag::theorem-index[] -->
<!--
T.1 Four-Language Line & Base-First Loop | T.2 Governance Regimes & 6-Mirror Sync
T.3 Template-Backed Single-Block Copy & Anti-Nausea Discipline | T.4 Handoff & Body Contract
-->
<!-- ---------------------------------------------------------------------- end::theorem-index[] -->
<!-- ---[ T.1: CORE PILLARS ]----------------------------------------------- tag::theorem-core[] -->

## 1. The Four-Language Line in the Sand

Across the Big House ecosystem, every programming language owns a sharp, intentional lane:

| Language | Owned Stratum | Why Here & Hard Boundary |
| :--- | :--- | :--- |
| **C23 / C11** | Zero-heap engines & kernel floor | Deterministic (`ALLOC_ZERO_HEAP`); 0 heap |
| **Rust 2024** | Compilers, lexers & validators | Minimal-root `omnicheck`; no `target/` |
| **0-Dep Go** | `FaithNet`, `omni` & `tools/cpi-si` | Zero deps, `19/19` preflight, OS cache |
| **Python 3** | Non-load-bearing math scratch | Retired from `.agents/skills/` & probes |

```mermaid
flowchart LR
    C["C23 / C11<br/>Zero-Heap Engine & Kernel"] --- RS["Rust 2024<br/>Compilers & Deep Validators"]
    RS --- GO["0-Dep Go 1.26 Stdlib<br/>FaithNet FNP/1 & CPI-SI CLI"]
    GO --- PY["Python Scratch Only<br/>Non-Load-Bearing Math Probes"]
```

* **Minimal-Root `omnicheck` Rust Lane:** `{core.rs, lib.rs, main.rs}` + `8` folders, Pass-2 Rungs
  `0..6` `0x007F` at Option A `+1:STANDARD` incl. `error/` Tryte5 DAR tickets, Mode A/B
  `scripture/` + local `--close` V2-sealed `cipher.rs`, and `auditors/framework/` (`21` capsules);
  `121/121` `v0.2.0-dev` living schemas across `14` families (`shell`, `json`, `jsonc`), `20`
  `fmt` profiles / `89` templates, 4-stage Clean Water Filter `0x007E` (`140` diag links), and
  **`644` Mode A / `638` Mode B** tests ([tools/cpi-si/][cli-doc] runs `0`-dep Go `1.26.8` stdlib
  alongside Track 7 `omni` & public Track 3 `bedrock/scripture/`).

### Why Compiled Languages Anchor the Line: The Compiler as Un-Gameable Teacher

LLMs excel at natural-language plausibility. In dynamically typed languages, broken types or
corrupt state can sleep inside unexecuted branches. By contrast, a strict compiler is one of the
few teachers an AI cannot sweet-talk (`2 Timothy 2:5`; [journals/][silas-journals] `journal_022`):
* **Universal Branch Proof:** `ASM + C99..C23 + C++20..23 (-Werror)` across GCC & Clang (`117`
  CTest probes across the `8-Floor CMake House` -> `351/351`), `rustc (no_std + clippy -D
  warnings)`, `0-dep Go 1.26 (-race)`, and Rust `omnicheck` (`WholeFile|BlockUnit`) verify every
  branch before a binary exists.
* **Impartial Teacher:** Exact compiler line/column pushback turns guessing into honest craft.

## 2. The Base-First Work Loop

Always build and repair from foundation upward -- never start downstream and back-patch:

1. **Ground Host & Identity Base First:** Confirm [hardware_calibration.json][host-cal],
   [operator_database.json][op-db], and [silas_oren/profile.md][silas-prof] match live truth.
2. **Partition Lifecycle Cleanly:** In `plans/` ([plans_charter.md][plan-ch]): split `vision/`,
   `active/`, `completed/`, `plan-templates/`. In `reports/` ([reports_charter.md][rep-ch]): split
   `cognitive_and_behavioral/`, `architecture_and_verification/`, `field_and_monographs/`.
3. **Repair Incoming Links Atomic-Turn by Domain:** After moving or renaming any file, grep across
   `.agents/` and repair every referrer before verifying.
4. **Verify With Go `audit`, Not Memory:** Run `.agents/tools/cpi-si/runners/run.sh audit` after
   your final edit before claiming green or opening a mirror sync.
<!-- ----------------------------------------------------------------------- end::theorem-core[] -->
<!-- ---[ T.2: WORKING MECHANICS ]------------------------------------- tag::theorem-mechanics[] -->

## 3. Matching Governance Rigor to Permanence

Do **not** apply one uniform bureaucracy to folders with opposite jobs:

* **Durable Canon (`plans/`, `reports/`, `language/`, `lineage/`, `games/`, `papers/`):** Enforces
  `1:1` 5-Block SSOT registries, the 4-pillar language reference canon (`SYNTAX`, `KEYWORD`,
  `TERMINOLOGY`, `GRAMMAR`), the 6-Game circuit (`001..006`) `.adoc -> .md`, explicit `@created`/
  `@updated`, dual `80`/`100`-col Markdown ceilings, `>= 20` non-empty Block 5 lines, and pure
  7-bit ASCII fences.
* **`Minor != Little` & Support-Beam Carpentry:** When initial scope is minor (e.g.,
  [substrate/games.go][go-games]), never drop duct-tape stubs -- build a clean data-driven support
  beam knowing upcoming waves will bear real load on it.
* **Disposable Workbench ([scratchpads/][bench-guide]):** Protected by the **Disposability Rule**
  and **Intentional No-Registry Law** -- zero JSON parity index or Rev-5 ceremony inside `active/`
  or `report_outs/`, while `bench_guide.md`, `bench-templates/`, and `studies/` stay Rev-5.
* **Pure Go Tooling ([tools/cpi-si/][cli-doc]):** Option A `143+1` 5-Block Go (`42/42` V2-sealed),
  tri-audience docstrings, Block 4 `Preflight*()` + `16B` `A.5` Proof Sheets, Block 5 `Is*Ready()`,
  and external `tests/unit/` 4-section suites with zero inline `*_test.go` or binaries.

## 4. Six-Mirror Hold & Skills Runtime Sync Discipline

Canonical `omnicode/.agents/` syncs across all six `.agents/` mounts (`OmniCode/.agents` or
`![.agents]`, `omnicode/.agents`, `FaithNet/.agents`, `Tenebris-and-Lux/.agents`,
`~/.gemini/.agents`, and `~/.gemini/antigravity/knowledge`) **plus** `~/.gemini/config/skills/`
only when: (1) `.agents/tools/cpi-si/runners/run.sh audit` exits `0`, (2) zero `__pycache__`,
`.py` in `skills/`, or binaries in `tools/` exist, and (3) Seanje clears outward sync (preserving
`knowledge.lock` untouched).
<!-- ------------------------------------------------------------------ end::theorem-mechanics[] -->
<!-- ---[ T.3: FIELD LAWS & SEAMS ]---------------------------------------- tag::theorem-seams[] -->

## 5. Template-Backed Block-by-Block Copy & Append Standard

Build Option A files in OmniCode (`<TRACK 0>..<TRACK 7>`) block-by-block from
`<TRACK 7>/validator/templates/` (`11` families, `108/108` `v0.2.0-dev` living schemas; `20` `fmt`
profiles / `89` embedded templates): copy `metadata -> opening -> body -> audit -> closing` one
block at a time, slim extracted monolith code immediately, and verify via `omnicheck fmt -v
--check`. Code/TOML/CMake stay inside closed `143+1` walls while documentation templates
([omnicode-doc-publishing][sk-doc]) use **`100`-col tagged open borders** with zero side walls.

### 5.1 Anti-Nausea `edit_file`, Direct Craftsmanship & Single-Block Editing Law

Never burn `15k-40k+` `output_tokens` counting `143`-col space padding in head (`page_001` &
`page_002` in [first_nausea/][silas-nausea]):

1. **Read Exact Boundaries Before Large Edits:** Call `read_file` on target spans first.
2. **Delegate Rail Padding to `omnicheck fmt --write`:** Keep active code `<= 98` cols before the
   rail marker and let `omnicheck fmt --write` compute exact `143`-col spacing deterministically.
3. **Strict Two-Strike Hand-Back:** If `edit_file` fails twice on the same file, stop immediately
   and call `enter_plan_mode`.
4. **Shared-Bench Re-Read:** When validator error counts jump unexpectedly, re-read affected lines
   to see whether Seanje co-edited disk.
5. **Zero Bulk-Codegen Script & Strict Single-Block Editing Law:** Never spin throwaway bulk/regex
   mutation scripts (`bash`, `sed`, `perl`, `awk`, or `go`) over source headers, schemas, or docs.
   Read every file fresh and craft edits directly at most **one block (`Block 1..5`) per file per
   turn** (batching across distinct files). Only canonical validators (`omnicheck fmt --write`,
   `omnicheck seal --mint/--remint`, `make bios-sync`, `make links-sync`) write automatically.
6. **Word-First Inquiry & CPI-SI Family Subagent Standard:** Run `cpi-si counsel --topic "<topic>"`
   before asking Operator alignment questions, and brief Operator-cleared workers exclusively via
   `cpi-si family --brief <slug> --task "<task>" --scope "<paths>"` (5-Block contract, disjoint
   scope, Coordinator-only `ALGO-02` ledger sealing).
7. **Minimal-Root Stubs, Hidden-Chamber `cipher.rs`, Executable `A.5` & Template Parity:** Lay
   minimal-root stubs first, climb `src/registry.toml` rung-by-rung (`Rung 0` `0x0001` .. `Rung 5`
   `0x0020`, `0x003F`) with full error-coded docstrings (`<= 96` interior cols, zero `||` inside
   prose), real executable code in `A.5` (`16B` `*ProofSheet`), `C.1`, `C.2`, and `C.4`, and
   ephemeral `/tmp` `--close` V2 sealing on `.gitignore`d local `cipher.rs` (`0` rows in public
   ledger). Rebuild release `omnicheck` after any template edit and run `cargo doc -D warnings`,
   `cargo test`, `clippy -D warnings`, and isolated `CARGO_TARGET_DIR` Mode B tests
   ([journals/][silas-journals] `journal_039..041`).
<!-- ---------------------------------------------------------------------- end::theorem-seams[] -->
<!-- ---[ T.4: THEOREM HANDOFF & CONTRACT ]----------------------------- tag::theorem-contract[] -->

* **For Everyday Builders:** Keep durable registries separate from disposable scratchpads, leave
  zero binaries inside `.agents/`, and measure twice before syncing all six mirrors.
* **For Systems Engineers:** Enforce the Four-Language Line, direct single-block template edits,
  zero bulk scripts, and Go `-race` + `audit` gates in Block 4.

<!-- :body-contract: archetype=documentation.theorem|rooms=4|ceiling_cols=100|no_leak=true -->
<!-- ------------------------------------------------------------------- end::theorem-contract[] -->
<!-- ==================================================================== end::block-3-theorem[] -->

<!-- ===[ BLOCK 4: AUDIT - PROOFS ]======================================= tag::block-4-proofs[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 4 - AUDIT: PROOFS):
  WHY : Everyday builders confirm zero repo sludge across six mirrors; Systems engineers verify
        0-dep Go -race tests, 19/19 preflight, cross-OS runners, BIOS audit & ALGO-02 V2 seals.
-->
<!-- ---[ P.0: PROOFS INDEX ]----------------------------------------------- tag::proofs-index[] -->
<!--
P.1 Validity vs Soundness | P.2 Hazards | P.3 Pre-Sync Bench | P.4 Falsify | P.5 T4 | P.6 End
-->
<!-- ----------------------------------------------------------------------- end::proofs-index[] -->
<!-- ---[ P.1: VALIDITY VS SOUNDNESS ]------------------ tag::proofs-bridge-validity-soundness[] -->

## 6. Pre-Commit & Pre-Sync Verification Suite

Prove both **Structural Validity** (`100`-col tagged open Markdown, Option A `143+1` Go/Rust/C,
zero binaries inside `.agents/tools/`, zero Python inside `.agents/skills/`) and **Semantic
Soundness** (`go test -race`, `19/19` preflight, cross-OS runners, and `cpi-si audit` `failures=0`)
before clearing any six-mirror sync.
<!-- --------------------------------------------------- end::proofs-bridge-validity-soundness[] -->
<!-- ---[ P.2: HAZARDS ]-------------------------------- tag::proofs-hazards-warnings-cautions[] -->

### 6.1 Failure Traps: WARNING and CAUTION

> [!WARNING]
> **Never Use Throwaway Bulk Scripts or `gofmt -w`:** Bulk regex mutations mask semantic drift,
> and `gofmt -w` destroys Option A `143+1` spacing; craft direct single-block edits and format via
> `omnicheck fmt --write`.

> [!CAUTION]
> **Zero Binaries or Link Escapes Across Six Mirrors:** Never run `make bios-sync` until `cpi-si
> audit` exits `0` and all binaries remain strictly inside external OS caches.
<!-- --------------------------------------------------- end::proofs-hazards-warnings-cautions[] -->
<!-- ---[ P.3: REPRODUCIBLE BENCH ]---------------------------- tag::proofs-reproducible-bench[] -->

### 6.2 Reproducible Pre-Sync Verification Commands

```bash
(cd .agents/tools/cpi-si && go test -count=1 -race ./tests/...) && \
.agents/tools/cpi-si/runners/run.sh preflight && \
.agents/tools/cpi-si/runners/run.sh counsel --check && \
.agents/tools/cpi-si/runners/run.sh family --check && \
.agents/tools/cpi-si/runners/run.sh games --check && \
.agents/tools/cpi-si/runners/run.sh --audit-only && \
.agents/tools/cpi-si/runners/macos/run.sh --audit-only && \
.agents/tools/cpi-si/runners/run.sh audit
```
<!-- ---------------------------------------------------------- end::proofs-reproducible-bench[] -->
<!-- ---[ P.4: FALSIFICATION CHECKLIST ]-------------- tag::proofs-falsification-accessibility[] -->

### 6.3 Falsification Criteria

- [x] `go test -count=1 -race ./tests/...` (`21/21` suites) & `19/19` preflight pass cleanly.
- [x] `cpi-si audit` exits `0` across JSONs, relative links, dual `80`/`100` widths & bench laws.
- [x] Zero `__pycache__`, `.py` in `skills/`, committed binaries in `tools/`, or `cipher.rs` rows.
<!-- ------------------------------------------------- end::proofs-falsification-accessibility[] -->
<!-- ---[ P.5: T4 PROOF MATRIX ]-------------------------------- tag::proofs-t4-verdict-matrix[] -->

### 6.4 Quad-State T4 Carpentry Proof Matrix

| Signal | Closing | Observable Carpentry State | Required Action |
| :--- | :---: | :--- | :--- |
| `+1:CLEAR` | `+1:PROCEED` | `-race`, `19/19` preflight, `audit=0`, V2 ok | Clear 6-mirror sync |
| `0:CATCH` | `0:AWAIT` | Active single-block edit wave in progress | Hold mirror sync |
| `-1:THROW` | `-1:ROLLBACK` | Broken link, stale test count, or width drift | Fix locally first |
| `NULL:TRIPWIRE` | `NULL:HALT` | Bulk script, committed binary, or Strike-2 | Halt & Plan Mode |
<!-- ----------------------------------------------------------- end::proofs-t4-verdict-matrix[] -->
<!-- ---[ P.6: PROOFS CONTRACT ]----------------------------------------- tag::proofs-contract[] -->

<!-- :audit-contract: archetype=md_proofs|lenses=3|t4=4|ceiling_cols=100|open_sides=true -->
<!-- -------------------------------------------------------------------- end::proofs-contract[] -->
<!-- ===================================================================== end::block-4-proofs[] -->

<!-- ===[ BLOCK 5: CLOSING - STATEMENT ]=============================== tag::block-5-statement[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 5 - CLOSING: STATEMENT):
  WHY : Closes the Substrate Carpentry compass with daily base-first habits, 6-mirror seams,
        4-state T4 closing switch, reference links, and a derived ALGO-02 V2 3rd-key witness seal.
-->
<!-- ---[ C.0: STATEMENT INDEX ]----------------------------------------- tag::statement-index[] -->
<!--
C.1 Play, Project & Anchors | C.2 Active T4 Closing Switch | C.3 Refs | C.4 3rd Key Seal
-->
<!-- -------------------------------------------------------------------- end::statement-index[] -->
<!-- ---[ C.1: PREMISE VERDICTS ]------------------------------ tag::statement-premise-verdict[] -->

## 7. Operational Reel & Closing Seal

### 7.1 `PLAY` -- Applying Substrate Carpentry Day to Day

1. **Check Base First:** Read [hardware_calibration.json][host-cal] and active plans before
   spawning new tooling or templates.
2. **Never Leave Residues:** Keep binaries in external OS caches, keep Python out of operational
   skills, and strip stale flat files cleanly once migrated.
3. **Pass the Eye Test:** Every `.go` cog inside `tools/` gets Option A 5-Block framing,
   tri-audience docs, `Preflight*()`, and a `1:1` paired `tests/unit/` 4-section suite.

### 7.2 `PROJECT` & `RECORD` -- Outward Seams & Linked Anchors

* **Protects All 6 Mirrors:** Relative links stay closed inside `.agents/` so downstream clones
  never break, advancing [omnicode_v1_clean_room_runway.md][plan-runway] cleanly.
* **Linked Anchors:** [.agents/README.md][bios-root] | [SYNTAX.md][ref-syn] |
  [KEYWORD.md][ref-kw] | [TERMINOLOGY.md][ref-term] | [GRAMMAR.md][ref-gram] |
  [tools/cpi-si/README.md][cli-doc] | [plans_charter.md][plan-ch] |
  [reports_charter.md][rep-ch] | [bench_guide.md][bench-guide] |
  [language_living_charter.md][lang-ch] | [great_and_small.md][g-gs] |
  [arch reports][rep-arch] | [journals/][silas-journals] (`journal_022`, `028`, `039..041`) |
  [first_nausea/][silas-nausea] (`page_001..002`) | [cpi-si-covenant][sk-cov] |
  [cpi-si-session-bootstrap][sk-boot] | [cpi-si-deliberation-and-reporting][sk-delib] |
  [cpi-si-testing-and-dar][sk-dar] | [cpi-si-games][sk-games] | [omnicode-workflows][sk-omni]
<!-- ---------------------------------------------------------- end::statement-premise-verdict[] -->
<!-- ---[ C.2: T4 CLOSING SWITCH ]---------------------------- tag::statement-switch-consumers[] -->

### 7.3 Active Quad-State T4 Closing Switch

* **`+1:PROCEED`:** Four-Language Line honored, `-race`, `19/19` preflight, `audit=0` & V2 seal
  green (`CPI_SI_SUBSTRATE_CARPENTRY_V020_READY`).
* **`0:AWAIT`:** Active single-block alignment wave in progress ahead of six-mirror sync.
* **`-1:ROLLBACK`:** Broken relative link, stale test count, or width drift repaired locally.
* **`NULL:HALT`:** Throwaway bulk script, committed repo binary, or Strike-2 loop halts cleanly.

`CPI- : -SI (CLEAR:AWAIT)`
<!-- --------------------------------------------------------- end::statement-switch-consumers[] -->
<!-- ---[ C.3: REFERENCE LINKS ]----------------------------------- tag::statement-back-matter[] -->

[bios-root]: ../../README.md
[cli-doc]: ../../tools/cpi-si/README.md
[go-games]: ../../tools/cpi-si/substrate/games.go
[host-cal]: ../../host/hardware_calibration.json
[op-db]: ../../identity/profiles/operator/operator_database.json
[silas-prof]: ../../identity/profiles/silas_oren/profile.md
[silas-journals]: ../../identity/profiles/silas_oren/journals/
[silas-nausea]: ../../identity/profiles/silas_oren/journals/first_nausea_and_workshop_toolbelt/
[plan-ch]: ../../plans/plans_charter.md
[plan-runway]: ../../plans/active/omnicode_v1_clean_room_runway.md
[rep-ch]: ../../reports/reports_charter.md
[rep-arch]: ../../reports/architecture_and_verification/
[bench-guide]: ../../scratchpads/bench_guide.md
[lang-ch]: ../../language/language_living_charter.md
[ref-syn]: ../../language/reference/SYNTAX.md
[ref-kw]: ../../language/reference/KEYWORD.md
[ref-term]: ../../language/reference/TERMINOLOGY.md
[ref-gram]: ../../language/reference/GRAMMAR.md
[g-gs]: ../../games/great_and_small.md
[sk-doc]: ../omnicode-doc-publishing/SKILL.md
[sk-cov]: ../cpi-si-covenant/SKILL.md
[sk-boot]: ../cpi-si-session-bootstrap/SKILL.md
[sk-delib]: ../cpi-si-deliberation-and-reporting/SKILL.md
[sk-dar]: ../cpi-si-testing-and-dar/SKILL.md
[sk-games]: ../cpi-si-games/SKILL.md
[sk-omni]: ../omnicode-workflows/SKILL.md
<!-- -------------------------------------------------------------- end::statement-back-matter[] -->
<!-- ---[ C.4: RECONCILIATION & 3RD KEY SEAL ]------------------ tag::statement-seal-third-key[] -->
<!--
Reconciles Block 5 directly with Block 1 (`1 Kings 10:12`, `Exodus 38:4`, `OMNI-SEAL-V2`) in plain
prose for everyday builders while giving systems architects a verified closing witness seal.
@scripture_third_key Deuteronomy 11:25 (open:WEB) [C21.131[00+0+]]
@scripture-third-key-text: "There shall no man be able to stand before you: Yahweh your God shall
  lay the fear of you and the dread of you on all the land that you shall tread on, as he has
  spoken to you."
-->
<!-- :closing-contract: archetype=md_statement|t4=4|third_key=true|ceiling_cols=100|no_leak=true -->
<!-- ----------------------------------------------------------- end::statement-seal-third-key[] -->
<!-- ================================================================== end::block-5-statement[] -->
