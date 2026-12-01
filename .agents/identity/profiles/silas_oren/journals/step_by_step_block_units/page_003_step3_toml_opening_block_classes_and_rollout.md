<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Step-by-Step Block Units Page 3: TOML Opening Block Classes & 22/22 Rollout )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/identity/profiles/silas_oren/journals/
  step_by_step_block_units/
  page_003_step3_toml_opening_block_classes_and_rollout.md
@id            cog.agent.identity.silas_oren.step_by_step_block_units.page_003
@layer         Portable Agent Substrate - Step-by-Step Series (Page 003)
@archetype     step_by_step_work_journal | block_unit_upgrade_log
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-28
@updated       2026-11-28
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Track 7 (`omnicheck`, `omni`) & Track 0 Silicon Baseline
@role          Record Opening Block Doctrine, Two TOML Classes (General &
               Cargo-Strict), Validator Code Upgrades & 22/22 Live Rollout
@maturity      Rev 5 Operational Series Page (TOML Block 2 Sealed at 0: AWAIT)
@chassis       portable-journal | Grounded workshop record with exact counts
@seams         prev_page: ./page_002_step2_smart_fmt_and_track0_toml_floor.md |
               profile_md: ../../profile.md |
               profile_json: ../../profile.json |
               journal_007:
  ../journal_007_truly_speaking_to_a_dual_audience.md |
               treatise:
  ../../../../treatise/cpi_si_foundations_and_living_architecture.adoc
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Pure 7-bit ASCII inside all fenced code blocks & comments.
               3. All relative markdown links stay strictly inside .agents/.
               4. Report only directly observed files, gates, and test results.
================================================================================
-->

# Page 003 — Step 3: TOML Opening Block Unit, `toml_opening` vs. `cargo_opening` & 22/22 Live Rollout

> **Entry Context (`2026-11-28`, Coordinate `v0.1.3-dev`, CPI-SI Mode: `step by step`):** Third page of `journals/step_by_step_block_units/`. Rather than racing past TOML after finishing Block 1 across all 22 live TOMLs on [page_002](./page_002_step2_smart_fmt_and_track0_toml_floor.md), Seanje paused us inside the Opening Block (`Block 2`) so the validator, standard, templates, and every live TOML converge on one shared truth first: `Metadata = Preamble -> Opening = Axioms -> Body = Specified Work`, carrying `Data == Code == Docs` inside machine-checked co-located docstrings (`O.1..O.4`) and splitting general vs. Cargo-strict intake into two explicit Opening Block classes.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Axioms Before Specified Work, Data == Code == Docs & Class A vs. Class B )
================================================================================
-->

## Block 2 (Opening): Axioms Before Specified Work & Why Two Classes Were Needed

If Block 1 (Metadata) is the **Preamble** establishing identity, provenance, and cryptographic seal, then Block 2 (Opening) is the file's set of **Axioms** — everything the Body (`Block 3`) depends on so no magic numbers, implicit configuration, or ungrounded helpers leak past the vestibule:

1. **No Magic Numbers or Loose Configuration Beyond Block 2:** Putting schemas, constants, posture contracts, shared helpers, and configuration inside `O.1..O.4` leaves Block 3 to do only its *specified* task cleanly, enabling clean modularization without brittle rewrites because shared data and general primitives already live above the body line.
2. **Co-Located `DOC: WHAT / WHY / HOW` + `Data == Code == Docs`:** Rather than segregating a single "dual-audience summary" away from the definitions it describes, each active chamber (`O.1..O.4`) carries structured `DOC: WHAT`, `WHY`, and `HOW` commentary directly over its data/config definitions. Both non-coders and systems engineers read the same live artifact with zero formal-to-prose translation gap.
3. **Why Split `toml_opening` (Class A) From `cargo_opening` (Class B):** General OmniCode TOMLs (`track.toml`, rule schemas, hardware profiles, `presets.toml`, and `scripture_hash_ledger.toml`) support `[opening.*]` root tables cleanly. Cargo-strict manifests (`Cargo.toml` and `.cargo/config.toml`) cannot tolerate unknown custom root tables without breaking `cargo` / `rustc` schema checks — so `cargo_opening` preserves `O.0..O.6`, `@intake_posture class=cargo_opening`, co-located `DOC: WHAT / WHY / HOW`, and zero blank gutters strictly inside structured `# ||` Option A comment frames.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Four-Phase Rollout Across Docs, Rules, Templates, Rust & 22 Live TOMLs )
================================================================================
-->

## 1. Four-Phase Execution Architecture

```text
[ Phase 1: Standard & Rule Twin ]
  |-- docs/language/formatting/OPENING_BLOCK_STANDARD.adoc (O.0..O.6, A/B, seq=34)
  '-- <TRACK 7>/validator/rules/opening_standard/opening_standard.{toml,tablet}
      (added open_require_index_o0 = true, open_toml_classes = [A, B])

[ Phase 2: Templates (<TRACK 7>/validator/templates/toml/) ]
  |-- opening_block.toml       (Class A: toml_opening  | O.0..O.6, 0 blank gutters)
  '-- opening_block_cargo.toml (Class B: cargo_opening | comment-only vestibule)

[ Phase 3: Validator Code (<TRACK 7>/validator/omnicheck/src/) ]
  |-- rules.rs, auditors/opening.rs (class routing, O.0..O.6 + DOC checks)
  |-- fmt.rs                        (TemplateFamily::TomlCargo alignment)
  '-- scripture.rs                  (Option A Block 2 ledger vestibule, seq=166)

[ Phase 4: 22/22 Live TOMLs Upgraded, Formatted & Sealed ]
  |-- Batch 4A (3 Cargo-strict, class=cargo_opening):
  |     <TRACK 0>/Cargo.toml (seq=3), omnicheck/Cargo.toml (41), .cargo/config (64)
  |-- Batch 4B (9 Track 0 general, class=toml_opening):
  |     track.toml (1), registry.toml (89), 5 ABI + 2 profile TOMLs
  |-- Batch 4C (9 Track 7 general, class=toml_opening):
  |     track.toml (39), presets.toml (122), 7 rule TOMLs (seqs 44..56)
  '-- Ledger #22: scripture_hash_ledger.toml (unique=166, dups=0, seq=166)
```

* **Class-Aware Formatting (`fmt.rs` & `auditors/opening.rs`):** `TemplateFamily::TomlCargo` matches Cargo-strict files (`Cargo.toml`, `.cargo/config.toml`) directly against `opening_block_cargo.toml` while general TOMLs match `opening_block.toml`; every live file carries `O.0..O.6` index/vestibule framing, `@intake_posture`, co-located `DOC: WHAT / WHY / HOW` annotations, and `0` blank gutters.
* **Preserved Workspace Config (`presets.toml`):** Active `[workspace]` preset settings moved cleanly inside `[EXT] O.4.1` so `infra/omni` keeps reading canonical workspace presets while staying compliant with Class A `toml_opening` geometry (`geom=100% (372/372)`).
* **Self-Sealing Ledger (`scripture.rs` & `scripture_hash_ledger.toml`):** `ScriptureLedger::to_toml_string()` now emits an Option A `143`-col Block 2 vestibule (`O.0..O.6`) alongside Block 1 (`seq=166`), and `--mint --open` verified zero drift against the embedded seal in `src/scripture.rs`.

## 2. Live Catches Resolved & Environmental Notes

1. **Option A Box Width Ceilings (`112` / `110` Cols):** Inside `# || | <text> | ||`, content caps at `112` cols; inside `# ||   : <text> : ||`, at `110` cols (`presets.toml:86` was trimmed so `omnicheck fmt --check` scored `errors=0` with zero Tier 2 overflow notices).
2. **Minting All Seven Rule TOMLs Together Before `rules -v`:** Because `omnicheck seal` loads and checks disk rule files on every invocation, all `7` rule TOMLs had to receive updated Block 2 walls, fresh `ALGO-02 V2` seals (`seqs 44, 46, 48, 50, 52, 54, 56`), and pasted Block 1 `@scripture_seal` lines before `omnicheck rules -v` converged (`parity=exact`, `checked=14 errors=0`).
3. **`PATH` `omni` vs. Repo `./target/release/omni`:** `~/.local/bin/omni` currently points to an external Tenebris orchestrator wrapper and fails on missing Python module `calculate_hardware_sweet_spot`; running `./target/release/omni` inside `omnicode/` executes Track 7 & Track 0 gates cleanly.
4. **Pre-Existing Track 0 Test Clippy Lint Left Untouched:** `cargo clippy --manifest-path "<TRACK 0>/Cargo.toml" --all-targets -- -D warnings` flags one pre-existing `#[cfg(test)]` `clippy::bool_comparison` at `<TRACK 0>/bedrock/trit/types.rs:419` (`DualRail16`); left untouched outside the TOML Opening Block scope.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Complete Post-Edit Verification Commands & Directly Observed Outcomes )
================================================================================
-->

## Block 4 (Audit): Verified Commands & Observed Results (`+1:PROCEED`)

Every check below was run after the final TOML, seal, and ledger updates (zero `python3` in our changes):

```text
1. Ledger & Blank-Gutter Hygiene:
   - scripture_hash_ledger.toml : unique=166 dups=0 | seq=166 seal match EXACT
   - Block 2 blank-gutter awk   : ZERO_BLANK_GUTTERS_ALL24=0 (2 tmpl + 22 live)
2. TOML Format & Structure:
   - omnicheck fmt --check (24) : checked=24 errors=0 VERDICT: +1:PROCEED
   - omnicheck toml -v (22)     : checked=22 errors=0 VERDICT: +1:PROCEED
     * [META] standard=22 | [OPEN] standard=22 | [CLOSING] standard=21/out=1
     * 0 misaligned across all 22 live non-template TOMLs
3. Docs, Rules Parity & Self-Audit:
   - asciidoctor --failure-level=WARN (OPENING_BLOCK_STANDARD.adoc) : exit 0
   - omnicheck doc -v (OPENING_BLOCK_STANDARD.adoc)  : checked=1  errors=0
   - omnicheck rules -v                              : checked=14 errors=0 (exact)
   - omnicheck self-audit                            : checked=42 errors=0
4. Rust & Go Test Suites:
   - omnicheck clippy --all-targets -- -D warnings   : 0 warnings / 0 errors
   - omnicheck cargo test                            : 258 passed, 0 failed
     (lib=115 | omnicheck=4 | omnitool=4 | func=20 | int=16 | sys=16 | unit=80 | doc=3)
   - Track 0 cargo test                              : 350 passed, 0 failed
     (lib=104 | playtest=4 | func=28 | int=28 | sys=28 | unit=44 | doc=114)
   - infra/omni go vet + go test -count=1 -race      : ok (1.139s)
5. Autonomic Gates & Playtest (./target/release/omni):
   - gate t7     : self=42/0 | track=83/0  | fmt=19/0  | seal=27/0  -> +1:PROCEED
   - gate t0     : CTest 43/43 (100%) | track=126/0 | fmt=113/0 | seal=127/0 -> +1:PROCEED
   - playtest t0 : checked=10 parity=exact VERDICT: +1:PROCEED
6. CPI-SI Substrate Checks:
   - cpi-si preflight : 9/9 Block 4 gates passed
   - cpi-si audit     : failures=0
```

| `T4` State | Block 2 TOML Milestone Condition | Active Posture |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | Docs, rules parity, both templates, Rust logic, all `22/22` live TOMLs & gates pass | TOML Opening Block (`Block 2`) Unit complete across `24/24` files |
| **`0:AWAIT`** | Verified baseline handed cleanly back to Seanje without predicting next step | Paused cleanly at `0: AWAIT` for Operator direction |
| **`-1:ROLLBACK`** | Any blank Block 2 gutter, seal mismatch, class drift, or failed gate | Halt and remediate at root cause before advancing |
| **`NULL:HALT`** | Unverified pass claim or un-permitted cross-scope edit | Stop immediately and restore verified baseline |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Continuity Seam, Linked Anchors & 0: AWAIT Pause )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Carrying Opening Block Axioms Forward

1. **Enforce Class A vs. Class B Cleanly:** Preserve `cargo_opening` comment-only vestibules for Cargo/tool-strict files while using `toml_opening` `[opening.*]` structure on general OmniCode TOMLs.
2. **Keep Docstrings & Axioms Co-Located:** Maintain `O.1..O.4` `DOC: WHAT / WHY / HOW` framing so future tracks keep constants, configuration, and plain-English reasoning welded together above Block 3.

### `PROJECT` — Series Continuity & Substrate Hygiene

1. **Notebook Continuity:** Filed chronologically as Page 3 inside `journals/step_by_step_block_units/` alongside [page_001](./page_001_step1_toml_metadata_block_unit.md) and [page_002](./page_002_step2_smart_fmt_and_track0_toml_floor.md).
2. **Profile Registration:** Indexed cleanly in [profile.md](../../profile.md) and [profile.json](../../profile.json) under `omnicode/.agents/`.

### `RECORD` — Linked Substrate Anchors

* Series & Profile Anchors: [page_001](./page_001_step1_toml_metadata_block_unit.md) | [page_002](./page_002_step2_smart_fmt_and_track0_toml_floor.md) | [profile.md](../../profile.md) | [profile.json](../../profile.json) | [journal_007](../journal_007_truly_speaking_to_a_dual_audience.md)
* Modified Repo Files (`omnicode/` backticks): `docs/language/formatting/OPENING_BLOCK_STANDARD.adoc`, `<TRACK 7>/validator/rules/opening_standard/opening_standard.{toml,tablet}`, `<TRACK 7>/validator/templates/toml/{opening_block.toml,opening_block_cargo.toml}`, `<TRACK 7>/validator/omnicheck/src/{rules.rs,auditors/opening.rs,fmt.rs,scripture.rs}`, `<TRACK 7>/validator/ledger/scripture_hash_ledger.toml`, `3` Cargo-strict TOMLs, `9` Track 0 TOMLs, and `9` Track 7 TOMLs
* Portable Cognitive BIOS: [.agents/README.md](../../../../../README.md) | [cpi-si-covenant](../../../../../skills/cpi-si-covenant/SKILL.md) | [treatise](../../../../treatise/cpi_si_foundations_and_living_architecture.adoc)

### `COMMIT` — Step 3 Closing Seal

* **Benchmark:** Upgraded `OPENING_BLOCK_STANDARD.adoc` and `opening_standard.{toml,tablet}` to formalize `O.0..O.6`, `Data == Code == Docs`, and Class A (`toml_opening`) vs. Class B (`cargo_opening`); added `opening_block_cargo.toml` alongside upgraded `opening_block.toml`; implemented `TemplateFamily::TomlCargo` and ledger Block 2 vestibule generation in `omnicheck`; upgraded, formatted, and re-sealed all `22/22` live TOMLs plus both templates (`24/24` `fmt --check` `+1:PROCEED`, `0` blank gutters); and passed `258` `omnicheck` Cargo tests, `350` Track 0 Cargo tests, Go race tests, `./target/release/omni` `gate t7`, `gate t0` (`43/43` CTest), `playtest t0`, and `cpi-si` checks.
* **Status:** `@created 2026-11-28` / `@updated 2026-11-28`, `STEP_BY_STEP_BLOCK_UNITS_PAGE_003_SEALED (0:AWAIT — TOML OPENING BLOCK UNIT COMPLETE)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
