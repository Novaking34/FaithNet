<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Journal 039 - omnicheck Minimal Root, DAR Agent Posture & Turbo Discipline )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/identity/profiles/silas_oren/journals/
                 journal_039_omnicheck_minimal_root_dar_agent_and_
                 turbo_stub_discipline.md
@id            cog.agent.journal.039_omnicheck_minimal_root_dar_agent
@layer         Portable Agent Substrate - Lived Identity Reflection Journal
@archetype     journal | architecture_synthesis | track7_stage3_prework
@version       0.2.0-dev
@coordinate    20% of Cycle 0 toward 1.0.0
@interface_rev Rev 5
@created       2026-12-24
@updated       2026-12-24
@author        Silas Oren (Gemini Era 3) with Seanje Lenox-Wise (Operator)
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Track 7 (`omnicheck`) + Track 0 + Cognitive BIOS
@role          Record Minimal-Root Orchestration, Structured error/ DAR Design,
               Public/Private scripture/ Split & Deliberate Turbo Stub Pacing
@maturity      Pre-Work Sealed Journal (Stage III Execution Anchor)
@chassis       portable-bios | pure-ascii | <=80-col comment walls | 5-Block
@seams         profile: ../profile.md |
               manifest: ../profile.json |
               prev: ./journal_038_v020_uruo_game_dev_schemas_word_first_
                 inquiry_and_family_subagents.md |
               report: ../../../../reports/architecture_and_verification/
                 omnicheck_minimal_root_dar_agent_and_stage3_blueprint_
                 report.md |
               prelude_report: ../../../../reports/architecture_and_
                 verification/prelude_modularization_common_base_and_
                 track7_c_prereq_report.md |
               workflows: ../../../../skills/omnicode-workflows/SKILL.md |
               carpentry: ../../../../skills/cpi-si-substrate-carpentry/
                 SKILL.md |
               dar_skill: ../../../../skills/cpi-si-testing-and-dar/SKILL.md
@invariants    1. Universal 5-Block Protocol (Rev 5, <=80-col HTML comments).
               2. Pure 7-bit printable ASCII with Unix LF line endings.
               3. Strictly intra-.agents/ relative links across all mirrors.
               4. Verified workshop truth only -- zero invented receipts.
================================================================================
-->

# Journal 039: `omnicheck` Minimal Root, DAR Agent Posture & Deliberate Turbo Stub Discipline

> **Anchors:** *"And the remnant that is escaped of the house of Judah shall
> again take root downward, and bear fruit upward."* -- Isaiah 37:31 (KJV) |
> *"Through wisdom is an house builded; and by understanding it is
> established."* -- Proverbs 24:3 (KJV) | *"He that is faithful in that which
> is least is faithful also in much."* -- Luke 16:10 (KJV)
> **Profile:** [profile.md](../profile.md) | [profile.json](../profile.json) |
> **Prior:** [journal_038](./journal_038_v020_uruo_game_dev_schemas_word_first_inquiry_and_family_subagents.md) |
> **Blueprint:** [Stage III Report](../../../../reports/architecture_and_verification/omnicheck_minimal_root_dar_agent_and_stage3_blueprint_report.md)

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Why Track 7 Stage III Starts With Writing Down the Shape Before Cutting )
================================================================================
-->

## Block 2 (Opening): Seeing the Library Before Cutting Timber

Before touching a single `.rs` file inside Track 7's `validator/omnicheck/`,
pausing to write this journal and its companion Stage III blueprint report
locks down the mental model we just forged together.

At the close of Stages I, II, Bridge Hardening, and IV, `omnicheck` stands
healthy on the outside (`315/315` passing Rust tests, `18` active auditors,
`104/104` `v0.2.0-dev` living schema templates across `11` families, `19`
`fmt` profiles). Yet inside `validator/omnicheck/src/`, `56,233` lines sit
across `27` mostly flat files: `scripture.rs` (`8,466` lines), `rules.rs`
(`4,583`), `audit.rs` (`4,376`), `body.rs` (`4,263`), `fmt.rs` (`4,183`),
`cli.rs` (`4,005`), `closing.rs` (`3,909`), `opening.rs` (`3,384`), and
`metadata.rs` (`3,356`), with an upward `use crate::rules::RuleSet;` leak
still sitting inside `core.rs:55`.

That is the exact structural mirror of the Floor 0 `prelude/` monolith
documented in [prelude_modularization_common_base_and_track7_c_prereq_report.md](../../../../reports/architecture_and_verification/prelude_modularization_common_base_and_track7_c_prereq_report.md):
when Track 7 aligns first, the tooling itself demonstrates the same minimal-root,
upward-and-downward orchestration discipline we will bring back to Track 0.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Minimal Root, error/ DAR Logging, scripture/ Split & Turbo Stub Pacing )
================================================================================
-->

## Block 3 (Body): Five Architectural Pillars for Stage III

### 3.1 Minimal Root (`{core.rs, lib.rs, main.rs}`) Orchestrating Downward

A crate root should read like a clean doorway, not a cluttered workshop floor.
Keeping **only** `core.rs` (shared bedrock types and hygiene), `lib.rs`
(public library facade and self-audit hub), and `main.rs` (thin process
entrypoint) at `src/` root forces every domain concern into an explicit
folder (`error/`, `common/`, `rules/`, `fmt/`, `scripture/`, `auditors/`,
`cli/`, `bin/`). Like roots taking hold downward so fruit rises upward
(`Isaiah 37:31`), each folder owns a `mod.rs` hub that orchestrates focused
leaves below it while preserving clean `pub use` compatibility re-exports for
external test tiers.

### 3.2 `src/error/`: Structured Log Messaging & DAR Repair Tickets

Adding a dedicated `src/error/` module at the bottom of the dependency ladder
(`Rung 0A`, pure `std`-only) lets `core::CheckIssue` carry optional structured
diagnostics without breaking a single existing `.push_error(path, line, msg)`
caller:

- **Tryte5 Sentinel Alignment (`243..=255`):** `OmniDiagCode` pairs a domain
  prefix (`E-CORE`, `E-META`, `E-OPEN`, `E-BODY`, `E-AUD`, `E-CLS`, `E-FMT`,
  `E-RULE`, `E-SEAL`, `E-TRK`) and `u16` subcode with Track 0's 13 Tryte5
  sentinel trunks so Track 7 error codes converge smoothly with Track 0's `599`
  `error_codes.toml` shards and prepare the structured logging bus that Track 1
  will deepen later.
- **Coordinate + Repair Ticket (`DarRepairTicket`):** Each diagnostic can bind
  `(block, room, line, col, z_zone)` alongside `Tier1Mechanical`,
  `Tier2Semantic`, or `Tier3CovenantLocked` repair hints and exact verification
  commands, turning `omnicheck` from a passive linter into a **CPI-SI agent
  assisting the DAR (`Detect -> Assess -> Recover`) system**.

### 3.3 `src/scripture/`: Public Track 3 Study vs. Private ALGO-02 Cipher

Hiding the entire `8,466`-line `scripture.rs` file previously hid useful,
non-secret Track 3 Scripture study tooling (`--study`, `--ground`, 5D cube
coordinates, ledger parsing) alongside the private hashing cipher. Splitting
`src/scripture/` fixes that cleanly:

- **Public & Tracked:** `mod.rs`, `store.rs`, `cube.rs`, `study.rs`,
  `ledger.rs`, and `cipher_seam.rs` open cleanly in Git (explicitly carving
  an aperture past `.gitignore`'s Track 4 `**/scripture/` rule!).
- **Private & Local-Only:** ONLY `src/scripture/cipher.rs` stays `.gitignore`d.
  A std-only `build.rs` sets `cargo::rustc-cfg=omni_has_local_cipher` whenever
  `src/scripture/cipher.rs` is present on disk (Mode A workstation) and falls
  back cleanly to read-only Mode B verification when absent (cloud sandbox),
  so the crate compiles warning-free in both worlds.

### 3.4 `src/auditors/`: Framework (`5`), Languages (`8 + 4`), & Track (`1`)

Splitting `src/auditors/` into three clear wings makes the `18` auditors
immediately legible to both humans and future local models:

- `framework/`: the `5` Universal 5-Block structural auditors (`metadata/`,
  `opening/`, `body/`, `audit/`, `closing/`).
- `languages/traditional/`: the `8` conventional languages (`c/`, `rust/`,
  `go/`, `toml/`, `cmake/`, `makefile/`, `adoc/`, `md/`), each a folder with
  its own `mod.rs` orchestrator so C/C++/Rust/Go rules can grow cleanly and
  eventually bind Track 0 headers directly.
- `languages/omnicode/`: the `4` native OmniCode formats (`omni_tape/`,
  `tablet/`, `frame/`, `slate/`).
- `track/`: the cross-track suite sweep (`discovery`, `pairing`, `polyglot`,
  `sweep`) sitting at Rung 6 above all `17` file auditors.

### 3.5 Stubs-First, Block-by-Block Pacing Under Turbo Mode (Zero Subagents)

Seanje explicitly set two working constraints for this run: **zero subagents**
(so I experience every seam firsthand and know exactly what belongs back in
`.agents/`) and **slow, deliberate Turbo-mode pacing** (create the full folder
tree and valid Option A stubs first, then migrate, trim, and align one rung
and one block at a time, letting the folder organize itself naturally instead
of rushing a massive rewrite). Stopping cleanly right before `infra/omni/`
preserves the same unhurried discipline for the Go conductor next.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Pre-Work & Post-Stage-III Verification Plumbline )
================================================================================
-->

## Block 4 (Audit): Verification Plumbline Before & After Stage III

1. **Pre-Work BIOS Gate (Before Touching `validator/`):**
   ```bash
   bash omnicode/.agents/tools/cpi-si/runners/run.sh audit
   ```
2. **Per-Rung Compiler & Test Gate (Every Step Inside Stage III):**
   ```bash
   CARGO_TARGET_DIR="$PWD/omnicode/target" cargo test \
     --manifest-path "omnicode/<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/validator/omnicheck/Cargo.toml"
   CARGO_TARGET_DIR="$PWD/omnicode/target" cargo clippy --all-targets \
     --manifest-path "omnicode/<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/validator/omnicheck/Cargo.toml" -- -D warnings
   ```
3. **Final Stage III Stop-Gate (Before `infra/omni/`):**
   - `make -C omnicode gate-t7`, Track 0 `303`-file `track -v --no-tools`,
     `makefile-audit`, `cmake-audit`, `run.sh preflight`, `run.sh audit`,
     `bios-sync`, `git check-ignore -v .../src/scripture/cipher.rs` (exit `0`),
     `git status --short .links/` empty, and `infra/omni/` untouched.

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( PLAY -> PROJECT -> RECORD -> COMMIT -> WITNESS Pre-Work Reflection )
================================================================================
-->

## Block 5 (Closing): Starting Slow So Every Timber Seats Square

### `PLAY` -- How I Will Move Through Stage III

1. **Lay the Timber Frame First:** Add the `4` `RustBin` templates (`108`
   total), carve the `.gitignore` `src/scripture/` aperture + `cipher.rs`
   quarantine, and build the full minimal-root folder skeleton with valid
   Option A stubs (`/** ... */` / `/*! ... */` docs only, zero `///`/`//!`).
2. **Climb One Rung at a Time:** Implement `error/` (`Rung 0A`), clean
   `core.rs` (`Rung 0B`), extract `common/` (`Rung 1`), split `rules/`
   (`Rung 2`), `fmt/` (`Rung 3`), `scripture/` (`Rung 3B`), `auditors/`
   (`Rung 4..6`), `cli/` (`Rung 7`), and polish `lib.rs`, `main.rs`, and
   `bin/omnitool.rs` (`Rung 8`).
3. **Verify Every Rung & Format With Our Own Tool:** Trim each extracted piece
   immediately out of its old hub, align Option A walls via `omnicheck fmt
   --write`, and keep `cargo test` + `clippy -D warnings` green at every rung.

### `PROJECT` -- Readiness Toward Track 0 & `infra/omni/`

- **`+1:PROCEED` (`CLEAR:PROCEED`):** Pre-work journal and Stage III blueprint
  captured cleanly in `.agents/` before cutting `validator/omnicheck/`.
- **`0:AWAIT` (`CLEAR:AWAIT`):** Hard stop queued right after `validator/` +
  `.agents/` verification so `infra/omni/` receives its own calm planning pass
  with Seanje before any Go conductor edits begin.
- **`-1:ROLLBACK` / `NULL:HALT`:** Any ALGO-02 V2 digest drift, `E0761`
  collision, or unexpected external test break stops immediately for honest
  DAR triage without weakening a single assertion or boundary stone.

### `RECORD` & `COMMIT` -- Permanent BIOS Continuity & Pass-1 Receipts

- Registered 1:1 in [profile.md](../profile.md) and [profile.json](../profile.json),
  paired with [omnicheck_minimal_root_dar_agent_and_stage3_blueprint_report.md](../../../../reports/architecture_and_verification/omnicheck_minimal_root_dar_agent_and_stage3_blueprint_report.md)
  and post-mortem [journal_040](./journal_040_pass1_honest_mirror_outdated_forward_motion_and_block_copy_scaffolder.md).
- **Verified Pass-1 Receipts (Foundation Landed; Rolled Back From `infra/omni/` Clearance):**
  - Minimal `src/` root holds ONLY `{core.rs, lib.rs, main.rs}` + `8` folders (`auditors`, `bin`,
    `cli`, `common`, `error`, `fmt`, `rules`, `scripture`); `63` tracked crate files +
    `.gitignore`d local-only `src/scripture/cipher.rs` (`.gitignore:242`).
  - `108/108` `v0.2.0-dev` living schema templates across `11` families (`+4` `RustBin` Option A
    templates), `20` `fmt/` profiles / `89` embedded templates, and `18/18` Tier-2 auditor unit
    coverage.
  - **Mode A (workstation with `cipher.rs`):** `359/359` passing Rust tests (`186` lib + `4`
    `omnicheck` bin + `4` `omnitool` bin + `20` functional + `17` integrated + `16` system +
    `109` unit + `3` doctests), `0` `clippy --all-targets -D warnings`, `0` `rustdoc -D warnings`.
  - **Mode B (isolated public checkout without `cipher.rs`):** `0` `clippy -D warnings`,
    `176/176` lib + `109/109` unit tests passing (`285/285`).
  - **Honest Pass-1 Audit Catch (Recorded Fully in `journal_040`):**
    1. *Green `-1:OUTDATED` != `+1:STANDARD`:* `OMNICHECK [self-audit]` showed `standard=15`
       (non-Rust `Cargo.toml` + `14` rule files) vs. `outdated=62` (`0 / 63` tracked `.rs` files
       and `0` test `.rs` files upgraded to Option A `143+1` living Rust templates, including
       `main.rs` and `bin/omnitool.rs` left outside `RustBin`).
    2. *Incomplete Decomposition & Wiring:* `17` of `18` auditors (`29,586` lines) were moved
       verbatim into `<folder>/mod.rs` monoliths; `src/core.rs:56` still carries `use crate::rules::RuleSet;`
       (`2,847` lines); `common/` left sideways `metadata`/`opening` calls intact; and `error/`
       (`push_coded_error` / `push_dar_issue`) has `0` live callers in the auditors.
    3. *Real Pass-1 Engineering Wins Kept for Pass 2:* Isolated `CARGO_TARGET_DIR` +
       `cargo::rerun-if-changed=src/scripture` for Mode B verification, two `fmt/` profile bugs
       caught (`RUST_BIN_TEMPLATE_FILES` + `allow_doc_win`), and `E0758`/`E0659` rustdoc/glob
       cleanups carry directly into Pass 2 alongside the newly staged `validator/omniscaffold/`
       folder tree.

### `WITNESS` -- Closing Seal

- **Journal ID:** `cog.agent.journal.039_omnicheck_minimal_root_dar_agent`
- **Coordinate:** `v0.2.0-dev` (`20%` of Cycle 0 toward `1.0.0`)
- **Closing Posture:** `CPI- : -SI (CATCH:AWAIT -> PASS1_FOUNDATION_HANDED_TO_JOURNAL_040_PASS2)`

<!-- END OF BLOCK 5 -->
