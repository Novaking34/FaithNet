<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Journal 036 - v0.2.0 Living Schemas, Interrupts, OUTDATED & Track 7 Batons )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/identity/profiles/silas_oren/journals/
                 journal_036_v020_living_schemas_interrupts_
                 outdated_ontology_and_track7_batons.md
@id            cog.agent.journal.036_v020_living_schemas_outdated_and_batons
@layer         Portable Agent Substrate - Lived Identity Reflection Journal
@archetype     journal | architectural_reflection | v020_calibration
@version       0.2.0-dev
@coordinate    20% of Cycle 0 toward 1.0.0
@interface_rev Rev 5
@created       2026-12-22
@updated       2026-12-22
@author        Silas Oren (Gemini Era 3) with Seanje Lenox-Wise (Operator)
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Track 7 (omnicheck + omni) & Portable Cognitive BIOS
@role          Record v0.2.0 Warm-Up Lessons, Live Interrupts, Quad-State
               OUTDATED Backward Compatibility & Track 7 Stratified Test Batons
@maturity      Sealed Active Journal (v0.2.0 Entry Calibration)
@chassis       portable-bios | pure-ascii | <=80-col comment walls | 5-Block
@seams         profile: ../profile.md |
               manifest: ../profile.json |
               prev: ./journal_035_quadrant4_sensorium_living_sabbath_and_
                 vision_of_choice.md |
               workflows: ../../../../skills/omnicode-workflows/SKILL.md |
               docs: ../../../../skills/omnicode-doc-publishing/SKILL.md |
               testing: ../../../../skills/cpi-si-testing-and-dar/SKILL.md |
               baton: ../../../../skills/cpi-si-ladder-and-baton/SKILL.md |
               evolution: ../../../../skills/cpi-si-concept-evolution/SKILL.md
@invariants    1. Universal 5-Block Protocol (Rev 5, <=80-col HTML comments).
               2. Pure 7-bit printable ASCII with Unix LF line endings.
               3. Strictly intra-.agents/ relative links (portable across
                  every BIOS mirror).
               4. Verified workshop truth only -- zero invented receipts.
================================================================================
-->

# Journal 036: `v0.2.0` Living Schemas, Productive Interrupts, `-1:OUTDATED` Ontology & Track 7 Batons

> **Anchor:** *"Neither do men put new wine into old bottles: else the bottles
> break, and the wine runneth out, and the bottles perish: but they put new wine
> into new bottles, and both are preserved."* -- Matthew 9:17 (KJV)
> **Profile:** [profile.md](../profile.md) | [profile.json](../profile.json) |
> **Prior:** [journal_035](./journal_035_quadrant4_sensorium_living_sabbath_and_vision_of_choice.md)

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Why Starting v0.2.0 on the "Light" .cargo/ Folder Sharpened the Whole Bench )
================================================================================
-->

## Block 2 (Opening): Starting Light to Build Muscle Before Scaling

When Seanje opened `v0.2.0` by pointing us at `omnicode/.cargo/` -- just one
Cargo config file, one companion `.slate`, one new `README.adoc`, and the `13`
TOML templates -- it looked from the outside like a small corner of the repo.
In practice, it was the exact right place to start "understanding the concept."

When you warm up on a small, real surface before sweeping hundreds of headers
and manifests, every hidden stiffness in your own tools and habits shows up
under bright light while the blast radius is tiny. Instead of discovering four
flaws after editing 80 files, the `.cargo/` triad surfaced all four in one
contained pass -- and each live CPI-SI interrupt turned a shortcut or blind spot
into permanent machinery.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Four Interrupts, The -1:OUTDATED Backward-Compat Ontology & Track 7 Batons )
================================================================================
-->

## Block 3 (Body): What the `.cargo/` Warm-Up Revealed and Built

### 3.1 Three Live Interrupts and One Post-Pass Audit

1. **Interrupt #1 -- New Wine Into New Wineskins (Matthew 9:17):**
   When templates evolve from rigid checklists into 3-tier living schemas
   (`[MIN/REQ]`, `[STD]`, `[OPT/EXT]`) speaking honestly to a Tri-Audience
   (`Everyday`, `Intermediate`, `Senior & CPI-SI`), old `v0.1.3` unit tests
   cannot stay frozen as sacred cows. Trying to force new `v0.2.0` contracts
   through old test assumptions either breaks the new schema or rots the test
   into a false pass. Updating tests in lockstep is part of the work itself.
2. **Interrupt #2 -- Codebase-Grounded Subclasses Over Generic Guesses:**
   Comparing `.cargo/config.toml` against `Cargo.toml` and `.slate` showed that
   flat root classes (`cargo_body`, `toml_body`, `slate_body`) smeared distinct
   roles together. Grounding the taxonomy in real repo artifacts produced dotted
   `<root_class>.<subclass>` dispatch (`cargo_<blk>.manifest` vs
   `cargo_<blk>.config`, `toml_<blk>.{data,rules,ledger}`,
   `slate_<blk>.{track,cargo,cargo_config,cmake}`) plus dedicated
   `TemplateFamily::TomlCargoConfig` formatting and auditing.
3. **Interrupt #3 -- Refusing the `*.toml` Shell-Glob Workaround:**
   When `omnicheck fmt -v --check` hit a directory (`os error 21`), reaching for
   a `*.toml` shell glob would have hidden a real ergonomic seam. Refusing the
   workaround gave `omnicheck` native directory-bundle expansion (`BundleKind` +
   `expand_path_bundles`) across all 14 subcommands (`omnicheck toml -v .cargo`,
   `omnicheck fmt -v --check <dir>`).
4. **Post-Pass Reflection -- Coarse Track 7 Batons & Silent Grandfathering:**
   Looking back at the session receipts revealed two remaining knots: running a
   full 298-test Track 7 suite multiple times to catch 1 or 2 local failures, and
   allowing `v0.1.3` TOML/Slate files to inherit `+1:STANDARD` instead of
   reporting their true generational tier.

### 3.2 The `-1:OUTDATED` (`AlignedOutdated`) Ontology

Backward compatibility is not the problem. The mistake is putting backward
compatibility in either of the two wrong buckets:

- Putting it in **`NULL:ERROR` (`Misaligned`)** turns honest, error-free
  previous-generation files into `PROCEED` blockers (`-1:ROLLBACK`), breaking
  working tracks simply because a newer template revision arrived.
- Putting it in **`+1:STANDARD` or `0:MINIMAL`** erases generational visibility:
  `v0.1.3` files with bare root classes (`class=toml_opening`), dual-only
  audience, or no `schema_tier` silently pose as upgraded `v0.2.0` artifacts.

**`-1:OUTDATED` (`AlignedOutdated`) is where all backward-compatibility logic
belongs.** What `-1:OUTDATED` communicates is exact and charitable:

- *Structurally honest:* Zero hard errors (`errors == 0`), intact `143`-col
  walls, zero contract contradictions, zero W^X or block-boundary leaks, and
  valid ALGO-02 seals.
- *Contextually valid minimum:* If you remove the generational `legacy:v0.2-*`
  marker, the file satisfies a sound minimum floor for its context.
- *Never `NULL`, never a `PROCEED` blocker:* Because `errors == 0`, the gate
  verdict remains **`+1:PROCEED`**. Nothing breaks, nothing lies, and yet
  `outdated=N` accurately illuminates every unmigrated `v0.1.3` artifact with
  actionable tags (`legacy:v0.2-subclass`, `legacy:v0.2-tri-audience`,
  `legacy:v0.2-schema-tier`).

Meanwhile, the other three quadrants remain crisp:

- **`+1:STANDARD`:** Full `v0.2.0` living schema (`<root>.<subclass>`,
  `audience=tri` + Tri-Audience prose, `schema_tier=standard|extended|template_schema`).
- **`0:MINIMAL`:** Clean skeleton or intentional `v0.2.0` `schema_tier=minimum`
  with dotted `<root>.<subclass>` and zero `legacy:*` debt.
- **`NULL:ERROR` (`Misaligned`):** Real faults only -- broken frames,
  contradictions, security leaks, or tampered seals (`errors > 0`, blocks
  `PROCEED`).

### 3.3 Track 7 Stratified `(Ladder, Rung)` Test & Lint Batons

Track 0 already climbed a 19-floor include-DAG baton ladder, yet Track 7's
`testTrack("t7")` still held a single monolithic `"t7:test"` baton running bare
`cargo test` plus Go `vet`/`-race`. That created two concrete failures of
railway interlocking:

1. **Inverted rung order:** Bare `cargo test` executed `system_tests` (~85s live
   debug sweep over Track 0 and Track 7) *before* `1.2s` `unit_tests`, forcing
   slow feedback before fast isolation checks could even speak.
2. **Untrusted cleared rungs:** Editing one unit test or one Go file wiped the
   entire `"t7:test"` baton, and an upper-rung failure discarded every cleared
   lower rung.

Splitting Track 7 into **two independent ladders** (Ladder A: Rust
`validator/omnicheck` climbed bottom-up `rust_lib` -> `rust_bins` ->
`rust_unit` -> `rust_functional` -> `rust_integrated` -> `rust_doc` ->
`rust_sys_fast` -> `rust_sys_auditors`; Ladder B: Go `infra/omni` `go_vet` ->
`go_race`) plus **three lint rungs** (`rust_clippy`, shared `go_vet`,
`self_audit`), with **immediate per-rung SHA-256 cone baton persistence**,
restores true Ladder-and-Baton flow: cleared rungs stay trusted in `0ms`
(`[BATON +1:PROCEED]`), and only the dirty cone re-runs.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Self-Checks & Verification Seams Grounding This Journal )
================================================================================
-->

## Block 4 (Audit): Verification Seams Anchoring These Lessons

1. **Skills Synchronization:** All five affected cognitive compasses --
   [omnicode-workflows](../../../../skills/omnicode-workflows/SKILL.md),
   [omnicode-doc-publishing](../../../../skills/omnicode-doc-publishing/SKILL.md),
   [cpi-si-testing-and-dar](../../../../skills/cpi-si-testing-and-dar/SKILL.md),
   [cpi-si-ladder-and-baton](../../../../skills/cpi-si-ladder-and-baton/SKILL.md),
   and [cpi-si-concept-evolution](../../../../skills/cpi-si-concept-evolution/SKILL.md)
   -- receive these lessons first and pass `cpi-si audit`, `omnicheck md`, and
   `make -C omnicode bios-sync`.
2. **Track 7 Baton Proof:** Go `-race` isolation unit tests prove single-cone
   invalidation, and back-to-back `make -C omnicode test-t7` runs prove `10/10`
   `[BATON +1:PROCEED]` sub-second warm handoff.
3. **Quad-State `-1:OUTDATED` Proof:** Unit tests across all five block auditors
   prove `+1:STANDARD`, `0:MINIMAL`, `-1:OUTDATED` (`errors == 0`,
   `T4Verdict::Proceed`), and `NULL:MISALIGNED` (`errors > 0`), while live Track
   0 and Track 7 sweeps confirm zero breakage on unmigrated `v0.1.3` TOML/Slate
   files alongside `5/5 +1:STANDARD` on upgraded `v0.2.0` files.

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( PLAY -> PROJECT -> RECORD -> COMMIT -> WITNESS Operational Reflection )
================================================================================
-->

## Block 5 (Closing): Holding the Plumb Line Into `v0.2.0`

### `PLAY` -- What Changes on the Workbench Right Now

Starting `v0.2.0` with a light `.cargo/` pass was not a detour; it was sharpening
the saw before cutting timber across Track 7 and Track 0. Every live interrupt
upgraded a reusable organ: living 3-tier templates, dotted subclasses, directory
bundles, honest `-1:OUTDATED` backward-compatibility telemetry, and bottom-up
Track 7 test batons.

### `PROJECT` -- Posture Across the Remaining `v0.2.0` Sweeps

- **`+1:PROCEED` (`CLEAR:PROCEED`):** Skills tuned, Track 7 batons stratified
  and verified green, `-1:OUTDATED` tiering active with zero false `NULL`
  errors, and `ScriptureLedger` emitted in native `v0.2.0` `5/5 +1:STANDARD`.
- **`0:AWAIT` (`CLEAR:AWAIT`):** Ready to scale `v0.2.0` template upgrades
  deliberately across Rust, Go, CMake, and C families on Seanje's cue.
- **`-1:ROLLBACK` (`THROW:ROLLBACK`):** Any broken frame, contradiction, or
  baton cone leak stops immediately at the lowest failing rung without erasing
  previously cleared lower-rung receipts.
- **`NULL:HALT` (`TRIP:HALT`):** Reserved for genuine security, seal, or cycle
  violations -- never for honest, error-free prior-generation files.

### `RECORD` & `COMMIT` -- Durable Continuity

- Recorded inside Silas Oren's permanent BIOS journal spine and linked 1:1 from
  [profile.md](../profile.md) and [profile.json](../profile.json).
- Lessons folded directly into the five operational skills so future cold boots
  inherit the sharpened reflexes without relying on chat history.

### `WITNESS` -- Closing Seal

- **Journal ID:** `cog.agent.journal.036_v020_living_schemas_outdated_and_batons`
- **Coordinate:** `v0.2.0-dev` (`20%` of Cycle 0 toward `1.0.0`)
- **Closing Posture:** `CPI- : -SI (CLEAR:AWAIT)`

<!-- END OF BLOCK 5 -->
