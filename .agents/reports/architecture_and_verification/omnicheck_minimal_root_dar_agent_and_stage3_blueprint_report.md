<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Track 7 Stage III Blueprint: Minimal-Root omnicheck, error/ DAR & scripture/ )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/reports/architecture_and_verification/
                 omnicheck_minimal_root_dar_agent_and_stage3_blueprint_report.md
@id            cog.agent.reports.arch.omnicheck_stage3_minimal_root_dar_agent
@layer         Portable Agent Substrate - Architecture & Verification Report
@archetype     report | architecture_and_verification_report
@version       0.2.0-dev
@coordinate    20% of Cycle 0 toward 1.0.0
@interface_rev Rev 5
@created       2026-12-24
@updated       2026-12-24
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Track 7 (`validator/omnicheck/`) + Track 0 Convergence
@role          Record Pre-Stage-III Census, Minimal-Root Topology, Pass-1
               Honest Audit (0/63 .rs +1:STANDARD Catch), omniscaffold/
               Layout & Pass-2 Block-by-Block Uplift Plan Ahead of infra/omni/
@llm_shift_observed turbo_outdated_safe_harbor -> block_copy_standard_uplift
@dissertation_seam  Ch. 7 (Tooling & Verification) & Ch. 8 (CPI-SI DAR Agents)
@maturity      Pass-1 Post-Mortem Sealed | Pass-2 Roadmap & Folders Staged
@chassis       zero-deps | Rust 2024 | MSRV 1.93.1 -> verified 1.100.0
@seams         charter: ../reports_charter.md |
               registry: ../reports_registry.json |
               host: ../../host/hardware_calibration.json |
               prelude_report: ./prelude_modularization_common_base_and_track7_
                 c_prereq_report.md |
               journal_039: ../../identity/profiles/silas_oren/journals/
                 journal_039_omnicheck_minimal_root_dar_agent_and_
                 turbo_stub_discipline.md |
               journal_040: ../../identity/profiles/silas_oren/journals/
                 journal_040_pass1_honest_mirror_outdated_forward_motion_and_
                 block_copy_scaffolder.md |
               treatise: ../../identity/treatise/
                 cpi_si_foundations_and_living_architecture.adoc
@invariants    1. Universal 5-Block Protocol (Rev 5, <=80-col HTML comments).
               2. Pure 7-bit ASCII; zero invented or extrapolated counts.
               3. Distinguish [STANDARD OS BEDROCK] from [OMNICODE ENHANCEMENT].
               4. All relative links remain strictly inside .agents/.
================================================================================
-->

# Track 7 Stage III: `omnicheck` Minimal-Root Orchestration, `error/` DAR Agent & Public/Private `scripture/` Blueprint

> **Purpose:** Document the pre-Stage-III `56,233`-line `omnicheck` census, the
> minimal-root `{core.rs, lib.rs, main.rs}` library topology, the `error/`
> structured diagnostic & DAR Repair Ticket subsystem, the public-study vs.
> private-cipher `scripture/` split, and the rung-by-rung verification gates
> executed prior to planning `infra/omni/`.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Problem, System Architecture Context & Measurement Scope )
================================================================================
-->

## Block 2 (Opening): Why Track 7 Organizes Into a Minimal-Root DAR Agent First

* **Plain-English Purpose:** Today, `omnicheck` enforces `18` active auditors
  and `104/104` `v0.2.0-dev` templates cleanly (`315/315` passing Rust tests),
  yet its `src/` tree packs `56,233` lines into `27` mostly flat files where
  `core.rs` still reaches upward into `rules.rs`, `scripture.rs` (`8,466` lines)
  hides public `--study` tooling alongside the private ALGO-02 cipher, and
  diagnostic issues carry unstructured prose strings instead of machine-readable
  Tryte5/DAR coordinates. Organizing `validator/omnicheck/` into a minimal root
  (`core.rs`, `lib.rs`, `main.rs`) with orchestrated folders (`error/`,
  `common/`, `rules/`, `fmt/`, `scripture/`, `auditors/`, `cli/`, `bin/`) turns
  `omnicheck` into an impartial **CPI-SI agent assisting the DAR system** and
  prepares clean seams for Track 0 header/code convergence and Track 1 logging.
* **Host Environment Probed:** Verified against
  [`hardware_calibration.json`](../../host/hardware_calibration.json) (`Dell
  Inspiron 16 5640`, `Ubuntu 26.04.1 LTS x86_64`, `Rust 1.100.0`, `Go 1.26.8`,
  `GCC 15.2`, `Clang 21.1`, `TIER_IDEAL (1)`).
* **Dissertation Evidence Role:** Feeds empirical modularization, zero-dep
  compiler gating, and DAR repair-ticket evidence into Ch. 7 and Ch. 8 of
  [`cpi_si_foundations_and_living_architecture.adoc`](../../identity/treatise/cpi_si_foundations_and_living_architecture.adoc).
* **Hard Scope Boundary:** Covers `validator/omnicheck/`, `validator/templates/rust/`
  (`RustBin`), `.gitignore`, Track 7 root manifests, and `.agents/`. Stops
  strictly **before** `infra/omni/` and leaves `.links/` untouched.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Pre-Stage-III Census, Minimal-Root DAG, error/ DAR Contract & scripture/ )
================================================================================
-->

## 1. Pre-Stage-III Live Source Census (`27` Files, `56,233` Lines)

Measured directly on disk before Stage III edits began:

| Legacy Path (`validator/omnicheck/src/`) | Lines | Stage III Destination Folder |
| :--- | ---: | :--- |
| `scripture.rs` (local-only) | `8,466` | `src/scripture/{mod,store,cube,study,ledger,cipher_seam}.rs` + ignored `cipher.rs` |
| `rules.rs` | `4,583` | `src/rules/{mod,schema,toml_loader,tablet_loader,track_policy,builtin}.rs` |
| `auditors/audit.rs` | `4,376` | `src/auditors/framework/audit/{mod,sections,contracts}.rs` |
| `auditors/body.rs` | `4,263` | `src/auditors/framework/body/{mod,rooms,contracts}.rs` |
| `fmt.rs` | `4,183` | `src/fmt/{mod,profiles,zones,engine,self_audit}.rs` |
| `cli.rs` | `4,005` | `src/cli/{mod,args,bundles,dispatch,seal_cmd,render}.rs` |
| `auditors/closing.rs` | `3,909` | `src/auditors/framework/closing/{mod,verdict,contracts}.rs` |
| `auditors/opening.rs` | `3,384` | `src/auditors/framework/opening/{mod,scanner,contracts}.rs` |
| `auditors/metadata.rs` | `3,356` | `src/auditors/framework/metadata/{mod,parser,contracts}.rs` |
| `core.rs` | `2,789` | `src/core.rs` (Pass 1: `2,847` lines, `core.rs:56` upward `rules` leak STILL OPEN -> Pass 2 sever + offload to `common/`) |
| `auditors/tablet.rs` | `1,452` | `src/auditors/languages/omnicode/tablet/{mod,geometry}.rs` |
| `auditors/track.rs` | `1,381` | `src/auditors/track/{mod,discovery,pairing,polyglot,sweep}.rs` |
| `auditors/toml.rs` | `1,302` | `src/auditors/languages/traditional/toml/{mod,cargo_manifest,tables}.rs` |
| `auditors/c_src.rs` | `1,246` | `src/auditors/languages/traditional/c/{mod,dialects,silicon}.rs` |
| `auditors/md.rs` | `884` | `src/auditors/languages/traditional/md/{mod,fences,tables}.rs` |
| `auditors/cmake.rs` | `854` | `src/auditors/languages/traditional/cmake/{mod,house,guards}.rs` |
| `auditors/go_src.rs` | `806` | `src/auditors/languages/traditional/go/{mod,packages,contracts}.rs` |
| `auditors/rust_src.rs` | `712` | `src/auditors/languages/traditional/rust/{mod,imports,contracts}.rs` |
| `auditors/slate.rs` | `708` | `src/auditors/languages/omnicode/slate/{mod,rosters}.rs` |
| `auditors/adoc.rs` | `691` | `src/auditors/languages/traditional/adoc/{mod,fences,links}.rs` |
| `auditors/frame.rs` | `670` | `src/auditors/languages/omnicode/frame/{mod,beams}.rs` |
| `auditors/makefile.rs` | `647` | `src/auditors/languages/traditional/makefile/{mod,recipes,targets}.rs` |
| `lib.rs` | `469` | `src/lib.rs` (minimal root Rung 8 library facade & self-audit hub) |
| `auditors/omni_tape.rs` | `424` | `src/auditors/languages/omnicode/omni_tape/{mod,grammar}.rs` |
| `auditors/mod.rs` | `270` | `src/auditors/mod.rs` (suite portal + backward-compat `pub use` re-exports) |
| `main.rs` | `212` | `src/main.rs` (minimal root Rung 8 `rust_<blk>.bin` entrypoint) |
| `bin/omnitool.rs` | `191` | `src/bin/omnitool.rs` (`rust_<blk>.bin` unified toolchain entrypoint) |

## 2. Minimal-Root Downward Orchestration DAG (`Rung 0A -> Rung 8`)

```text
[Rung 8]  src/main.rs  &  src/bin/omnitool.rs  &  src/lib.rs (Facade)
             |
[Rung 7]  src/cli/          (args, bundles, dispatch, seal_cmd, render)
             |
[Rung 6]  src/auditors/track/  (discovery, pairing, polyglot, sweep)
             |
[Rung 5]  src/auditors/languages/
             +-- traditional/  (c, rust, go, toml, cmake, makefile, adoc, md)
             +-- omnicode/     (omni_tape, tablet, frame, slate)
             |
[Rung 4]  src/auditors/framework/  (metadata, opening, body, audit, closing)
             |
[Rung 3]  src/fmt/ (profiles, zones, engine, self_audit)
          src/scripture/ (store, cube, study, ledger, cipher_seam + [cipher.rs])
             |
[Rung 2]  src/rules/        (schema, toml_loader, tablet_loader, track_policy, builtin)
             |
[Rung 1]  src/common/       (paths, lex, vault, contracts)
             |
[Rung 0B] src/core.rs       (T4Verdict, Severity, CheckIssue, CheckReport, ASCII hygiene)
             |
[Rung 0A] src/error/        (codes, dar_ticket, log_msg -- 100% std-only DAR foundation)
```

* **[STANDARD OS BEDROCK]:** Pure Rust 2024 `std` library (`[dependencies]`
  and `[dev-dependencies]` strictly empty; `unsafe_code = "forbid"`,
  `missing_docs = "warn"`, `clippy::all = "warn"`).
* **[OMNICODE ENHANCEMENT]:** Universal 5-Block Option A (`143+1 LF = 144 B`),
  Tryte5 (`243..=255`) hierarchical diagnostic codes, `DarRepairTicket`
  (`Tier1Mechanical` / `Tier2Semantic` / `Tier3CovenantLocked`), and Mode A /
  Mode B `build.rs` `cfg(omni_has_local_cipher)` gating.

## 3. Public vs. Private `scripture/` & `.gitignore` Aperture

* `.gitignore` line 123 carries `**/scripture/` for Track 4 multi-translation
  vaults. Stage III opens explicit negation apertures in `.gitignore` Section
  `3.7` for `validator/omnicheck/src/scripture/` and `tests/unit/scripture/`,
  then re-ignores **only** `validator/omnicheck/src/scripture/cipher.rs`.
* `validator/omnicheck/build.rs` emits `cargo::rerun-if-changed=src/scripture/cipher.rs`,
  `cargo::rustc-check-cfg=cfg(omni_has_local_cipher)`, and
  `cargo::rustc-cfg=omni_has_local_cipher` when `cipher.rs` is present on disk
  (Mode A), allowing Mode B public/cloud builds to compile warning-free with
  public `store`, `cube`, `study`, and `ledger` tooling active.

## 4. Measured Resource & Pass-1 Honest Audit Matrix (Baseline -> Pass 1 Actual -> Pass 2 Target)

| Gate / Metric | Pre-Stage-III Baseline | Pass-1 Actual on Disk (Verified) | Pass-2 Target (Before `infra/omni/`) |
| :--- | :--- | :--- | :--- |
| `validator/omnicheck/src/` root files | `8` root `.rs` files (`27` total) | **DONE:** `3` root `.rs` files (`core.rs`, `lib.rs`, `main.rs`) + `8` folders (`63` tracked files + `.gitignore`d `cipher.rs`) | Keep minimal root; promote every tracked file to Option A `143+1` `+1:STANDARD` + V2 seal |
| `validator/templates/` living schemas | `104` templates (`19` `fmt` / `85` embedded) | **DONE:** `108` templates (`20` `fmt` profiles / `89` embedded incl. `RustBin`) + `2` `fmt/` bugs fixed | Consumed block-by-block via part-copy / `validator/omniscaffold/` |
| `OMNICHECK [self-audit]` `+1:STANDARD` `.rs` | `0` `.rs` files (`15` non-Rust) | **OPEN (PASS-1 MISS):** `standard=15` (non-Rust only) vs `outdated=62` (`0 / 63` tracked `.rs` + `0` test `.rs` at `+1:STANDARD`) | `outdated=0` across tracked `validator/omnicheck/` `.rs` + `tests/**` (`rust_<blk>.{lib,mod_hub,bin,unit_test}` + V2 seals) |
| Auditor leaf decomposition (`18` auditors) | `18` flat `.rs` files | **PARTIAL (`1/18`):** `track/` split (`3` leaves); **`17/18` (`29,586` lines) moved verbatim into single `<folder>/mod.rs` monoliths** | Decompose all `5` framework (`19,190` L) + `12` language (`10,396` L) auditors into Option A `mod_hub` + `.lib` leaves |
| `core.rs`, `common/` & `error/` live wiring | Upward `rules` leak; raw strings | **OPEN (PASS-1 MISS):** `core.rs:56` still imports `rules::RuleSet` (`2,847` L); sideways `metadata`/`opening` calls remain; `0` live `push_coded_error`/`push_dar_issue` auditor callers | Sever `core.rs -> rules`; consolidate shared vault/lex/contract helpers in `common/`; wire live `OmniDiagCode` + `DarRepairTicket` across all `18` auditors |
| `main.rs` & `bin/omnitool.rs` `RustBin` uplift | Legacy `[80, 100]` bins | **OPEN (PASS-1 MISS):** Still `2026-11-20` unframed `[80, 100]` despite authoring `RustBin` templates | Uplift both bins to Option A `143+1` `rust_<blk>.bin` (`12B` `BinFlightCard` + V2 seals) |
| Track 7 `validator/omniscaffold/` & 4-tier `tests/` folders | Flat `tests/unit/auditors/` | **STAGED (FOLDERS ONLY):** `validator/omniscaffold/` (`21` dirs) & `validator/omnicheck/tests/` Pass-2 mirror (`43` dirs) staged with `.gitkeep` (`0` new `.rs`) | Migrate `tests/unit/auditors/` into 3-wing folders, uplift tests to `rust_<blk>.unit_test`, and implement `omniscaffold` block-copy tool |
| `omnicheck` Rust test suite & lints | `315` passing (`0` warn) | **PASSING:** `359/359` Mode A (`0` clippy/rustdoc warn) + `285/285` isolated Mode B (`0` clippy warn) | Advance tests alongside `+1:STANDARD` & live DAR tickets (*new wine into new wineskins*) |
| Track 0 `track -v --no-tools` | `303` files, `0` errors | **PASSING:** `303` files, `0` errors (read-only Track 0 freeze preserved) | Preserve read-only Track 0 integrity throughout Pass 2 |

## 5. Staged Track 7 Template Block-Copy Tool (`validator/omniscaffold/`)

Pass 1 proved that trying to type `143`-col Option A Rust files whole from memory causes column-padding friction and tempts retreat into `v0.1.x` `[80, 100]` legacy dress. Track 7 therefore stages a dedicated minimal-root scaffolder tool directory at `validator/omniscaffold/` (`21` `.gitkeep`-only directories today, zero code yet):

```text
validator/omniscaffold/
  src/{error, common, catalog, blocks, stamp, cli, bin}/
  tests/{common, unit/{6}, functional/{4}, integrated/{2}, system/{1}}/
```

Its role is copying and appending discrete block-unit files directly from `validator/templates/<family>/<block>` (`copy-block`, `append-block`, `init-stub`, safe placeholder stamping) paired with `omnicheck <lang> --block -v` and `omnicheck fmt --write` so every new or refactored file builds block-by-block at `100%` `+1:STANDARD`.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Exact Re-Run Commands & T4 Pass/Rollback Gates )
================================================================================
-->

## Block 4 (Audit): Re-Verification Commands & `T4` Gates

```bash
# 1. BIOS pre-work & post-work audit
bash omnicode/.agents/tools/cpi-si/runners/run.sh preflight
bash omnicode/.agents/tools/cpi-si/runners/run.sh audit

# 2. Full Track 7 gate (clippy, rustdoc, 4-tier tests, self-audit, track -v, fmt, seal)
make -C omnicode gate-t7

# 3. Track 0 read-only integrity + Makefile + CMake + boundary verification
./omnicode/target/release/omnicheck track -v --no-tools \
  "omnicode/<TRACK 0> : {Silicon, Boot & Hardware Probes}"
make makefile-audit && make makefile-ready && make -C omnicode cmake-audit
git check-ignore -v \
  "omnicode/<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/validator/omnicheck/src/scripture/cipher.rs"
git status --short .links/ \
  "omnicode/<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/infra/omni"
```

| `T4` State | Observed Verification Condition | Required Action |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | All Phase 8 gates exit `0`, Mode A + Mode B verified, `cipher.rs` ignored, `.links/` & `infra/omni/` untouched | Update final metrics table above and report out at `0:AWAIT` |
| **`0:AWAIT`** | Pre-work blueprint registered before cutting code, or paused between rungs | Hold steady until next verified rung completes |
| **`-1:ROLLBACK`** | Any test, `clippy`, `rustdoc`, or `fmt` regression during rung extraction | Triage via DAR without weakening tests or boundary stones |
| **`NULL:HALT`** | ALGO-02 V2 digest mismatch, secret exposure risk, or Track 0 mutation | Stop immediately and escalate to Seanje |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Stage III Execution Sequence, Seams & Portable Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` -- Executing Stage III Deliberately (Zero Subagents)

1. Lock Phase 1 (`journal_039` + this blueprint report + `run.sh audit`).
2. Add the `4` `RustBin` templates and `.gitignore` `src/scripture/` aperture
   before creating `src/scripture/`.
3. Build the full minimal-root folder skeleton and compilable Option A stubs
   first, then migrate and trim block-by-block from `Rung 0A` up to `Rung 8`.
4. Update this report's Measured Resource table with exact post-Stage-III
   numbers and stop strictly before `infra/omni/`.

### `PROJECT` -- Outward System Seams

1. **Track 0 Convergence Runway:** Clean `languages/traditional/c/` and
   `src/error/` Tryte5 trunks prepare Track 7 to import Track 0 error codes and
   header structures cleanly once Track 0 polish resumes.
2. **Track 1 Structured Logging & DAR:** `OmniDiagCode`, `DiagCoord`,
   `DarRepairTicket`, and `StructuredLogRecord` establish the structured
   diagnostic vocabulary Track 1 will expand into live runtime telemetry.
3. **Next Planned Frontier (`infra/omni/`):** Leaving `infra/omni/` untouched
   in Stage III gives the Go conductor its own clean planning pass with Seanje.

### `RECORD` -- Linked Anchors Inside `.agents/`

* Reports Charter & Registry: [`reports_charter.md`](../reports_charter.md),
  [`reports_registry.json`](../reports_registry.json)
* Companion Pre-Work & Post-Mortem Journals: [`journal_039`](../../identity/profiles/silas_oren/journals/journal_039_omnicheck_minimal_root_dar_agent_and_turbo_stub_discipline.md),
  [`journal_040`](../../identity/profiles/silas_oren/journals/journal_040_pass1_honest_mirror_outdated_forward_motion_and_block_copy_scaffolder.md)
* Prior Track 0 Prelude Blueprint: [`prelude_modularization_common_base_and_track7_c_prereq_report.md`](./prelude_modularization_common_base_and_track7_c_prereq_report.md)
* Host Telemetry & Living Treatise: [`hardware_calibration.json`](../../host/hardware_calibration.json),
  [`cpi_si_foundations_and_living_architecture.adoc`](../../identity/treatise/cpi_si_foundations_and_living_architecture.adoc)
* Cognitive BIOS Root Index: [`.agents/README.md`](../../README.md)

### `COMMIT` -- Closing Seal

* **Zero Unverified Counts:** Pass-1 actuals reflect direct measured receipts
  (`359/359` Mode A, `285/285` isolated Mode B, `0` `clippy`/`rustdoc` warnings,
  `108/108` templates, `self-audit` `standard=15` non-Rust vs `outdated=62` `.rs`,
  `17/18` unsplit auditor monoliths, `0` live `error/` DAR callers, `21` staged
  `validator/omniscaffold/` dirs, `43` staged `tests/` Pass-2 mirror dirs).
* **Charter Compliance:** Registered 1:1 in [`reports_registry.json`](../reports_registry.json)
  (`expected_disk_file_count = 28`) and [`.agents/README.md`](../../README.md).
* **Boundary Discipline:** Pure 7-bit ASCII, `<= 80`-col HTML comment walls,
  strictly intra-`.agents/` relative links, and hard stop before Pass-2 coding
  and `infra/omni/`.
* **Status:** `@created 2026-12-24` / `@updated 2026-12-24`, `STAGE3_PASS1_AUDITED_PASS2_FOLDERS_STAGED (0:AWAIT_PASS2)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
