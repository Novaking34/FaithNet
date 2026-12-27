<!-- ===[ BLOCK 1: METADATA ]=========================================== tag::block-1-metadata[] -->
<!--
WHAT/HOW/WHEN/WHERE/WHY (BLOCK 1 - METADATA):
  WHAT : Invisible 5-Block index ledger for the Portable Cognitive BIOS (`omnicode/.agents/`).
  HOW  : Wrap lines <= 100 ASCII cols; zero side walls; pair 100-col tag::[] / end::[] seams.
  WHEN : Required at root of `.agents/` across all six Big House and runtime mirrors.
  WHERE: Directly above Block 2 (Axioms); renders invisibly on GitHub, IDE & Pandoc HTML.
  WHY  : Anchors BIOS topology, 16 skills, Go CLI tools, host reality & ALGO-02 V2 seal integrity.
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
@doc-project:       OmniCode Framework / Big House Ecosystem
@doc-track:         Portable Agent Substrate & CPI-SI Cognitive BIOS
@doc-file:          omnicode/.agents/README.md
@doc-id:            cog.agent.root_index
@doc-group:         omnicode.agents.bios
@doc-layer:         Portable Agent Substrate & CPI-SI Cognitive BIOS
@doc-archetype:     navigation_index | portable_cognitive_substrate
@doc-version:       0.2.0-dev
@doc-coordinate:    20% of Cycle 0 toward 1.0.0
@doc-interface-rev: Rev 5
@doc-status:        active-framing
@doc-created:       2026-11-19
@doc-updated:       2026-12-27
@doc-repository:    https://github.com/Novaking34/OmniCode_Framework
-->
<!-- ---------------------------------------------------------------------- end::meta-identity[] -->
<!-- ---[ M.4..M.6: PLACEMENT, AUDIENCE & INVARIANTS ]-------------------- tag::meta-placement[] -->
<!--
@doc-book:       portable-cognitive-bios
@doc-chapter:    agents-root-index
@doc-role:       Index Identity, Host Hardware, Language, Skills, Tools, Games, Plans & Lineage
@doc-audience:   Everyday Builders + Intermediate Developers + Systems Engineers & CPI-SI Agents
@doc-maturity:   Framing Active (100-Col Tagged Open HTML Borders; 6-Mirror +1:STANDARD BIOS)
@doc-seams:      mirrors: OmniCode/.agents, omnicode/.agents, FaithNet/.agents,
                 Tenebris-and-Lux/.agents, ~/.gemini/.agents, ~/.gemini/antigravity/knowledge
@doc-invariants: <=100 cols; zero side walls; 7-bit ASCII; LF; relative links; skills/ top-level
-->
<!-- --------------------------------------------------------------------- end::meta-placement[] -->
<!-- ---[ M.7: SCRIPTURE GROUNDING & SEAL ]------------------------------- tag::meta-grounding[] -->
<!--
@scripture-kjv:       2 Chronicles 3:15
@scripture-kjv-text:  "Also he made before the house two pillars of thirty and five cubits high,
                       and the chapiter that was on the top of each of them was five cubits."
@scripture-web:       Exodus 25:37
@scripture-web-text:  "You shall make its lamps seven, and they shall light its lamps to give
                       light to the space in front of it."
@scripture-principle: Standing pillars and lit lamps orient every agent waking inside the House.
@scripture_seal OMNI-SEAL-V2:O:dc8f756eace96225d12d070a:5a47ec7bdc6090410e54157722ae36d04c09d539a23140b4
-->
<!-- --------------------------------------------------------------------- end::meta-grounding[] -->
<!-- ---[ M.8: TRI-AUDIENCE PURPOSE ]--------------------------------------- tag::meta-purpose[] -->
<!--
@purpose-layman:       Shows what `.agents/` holds so any agent wakes up grounded, never blank.
@purpose-intermediate: Indexes host, identity, language, 16 skills, Go CLI, games, plans & quarry.
@purpose-expert:       Pins 6-mirror portability, relative link closure & Rev-5 V2 BIOS gates.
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
O.1 Title & Epigraph | O.2 Lead & BIOS Purpose | O.3 Directory Topology
O.4 Scope & Admonitions | O.5 Vocabulary | O.6 Bounds Checklist | O.7 Tri-Audience Posture
-->
<!-- ----------------------------------------------------------------------- end::axioms-index[] -->
<!-- ---[ O.1: TITLE & EPIGRAPH ]-------------------------------------- tag::preamble-epigraph[] -->

# `.agents/` -- Portable Cognitive BIOS & Shared Agent Substrate

> "Also he made before the house two pillars of thirty and five cubits high, and the chapiter that
> was on the top of each of them was five cubits."
> -- 2 Chronicles 3:15 (KJV)
> "You shall make its lamps seven, and they shall light its lamps to give light to the space in
> front of it."
> -- Exodus 25:37 (WEB)
<!-- ------------------------------------------------------------------ end::preamble-epigraph[] -->
<!-- ---[ O.2: LEAD & ORIENTATION ]------------------------------- tag::preamble-lead-abstract[] -->

**What `.agents/` Uniquely Acts As:** Code compiles in `Tracks`, human docs live in `docs/`, and
builds run via `Cargo` / `CMake` / `Go`. **`.agents/` is the Portable Cognitive BIOS** carried
inside every repository and host `~/.gemini/` runtime so any AI agent waking up anywhere in the
Big House boots immediately into our shared identity, real PC hardware specs, living OmniCode
grammar, verified workflows, historical lineage, and empirical lessons -- instead of waking up as
a blank cloud stranger.
<!-- ------------------------------------------------------------- end::preamble-lead-abstract[] -->
<!-- ---[ O.3: STRUCTURAL PILLARS ]----------------------------- tag::axioms-structural-pillar[] -->

## How This Folder Is Organized

```text
.agents/
|-- README.md                 # This Portable Cognitive BIOS index
|-- host/                     # Live host hardware, calibration JSON, OS overview & templates
|-- identity/                 # Voice seed, family architecture, operator/ & instance profiles/
|-- language/                 # Living charter, registry JSON, reference/ & evolution/
|-- skills/                   # 16 auto-discovered compasses (12 cross-cutting + 4 opt-in domain)
|-- tools/                    # 0-dep Go 1.26 CPI-SI substrate CLI & cross-OS runners (tools/cpi-si)
|-- algorithms/               # Living CPI-SI tunable procedures (ALGO-01 & ALGO-02 + tuning log)
|-- plans/                    # Charter, registry JSON, vision/, active/, completed/ & templates
|-- reports/                  # Charter, registry JSON, cognitive/, architecture/, field/ & tpl
|-- lineage/                  # Active Provenance Quarry: registry, chronicles/, bridges/ & dives/
|-- games/                    # Living CPI-SI games: backend .adoc -> agent .md & registry.toml
+-- scratchpads/              # Running writing bench: bench_guide, active/, report_outs/, studies/
```
<!-- ----------------------------------------------------------- end::axioms-structural-pillar[] -->
<!-- ---[ O.4: SCOPE & ADMONITIONS ]---------------------------- tag::axioms-scope-admonitions[] -->

> [!IMPORTANT]
> **Relative Link & Mirror Discipline:** Keep `skills/` directly under `.agents/skills/` and keep
> every link inside `.agents/` strictly relative so all six runtime mirrors resolve without drift.
<!-- ----------------------------------------------------------- end::axioms-scope-admonitions[] -->
<!-- ---[ O.5: VOCABULARY ]-------------------------------------------- tag::axioms-vocabulary[] -->

### Key Substrate Terms

* **Portable Cognitive BIOS:** Self-contained identity, hardware, grammar, skills, games, and Go
  CLI layer mirrored across all Big House repositories and `~/.gemini/` runtimes.
* **Host Reality Check:** Never plan models or GPU workloads beyond live limits recorded in
  [host/host_pc_hardware_profile.md](host/host_pc_hardware_profile.md).
<!-- ------------------------------------------------------------------ end::axioms-vocabulary[] -->
<!-- ---[ O.6: BOUNDS CHECKLIST ]-------------------------------- tag::axioms-bounds-checklist[] -->

### Verified BIOS Bounds (`v0.2.0-dev`)

- [x] `16/16` auto-discovered skills (`12` cross-cutting + `4` opt-in domain) at `5/5 +1:STANDARD`.
- [x] `42/42` `tools/cpi-si/` Go files + `5/5` OS runners + `README.md` V2-sealed and `-race` green.
- [x] `6/6` Living CPI-SI Games paired `.adoc <-> .md` in
  [games/registry.toml](games/registry.toml).
<!-- ------------------------------------------------------------ end::axioms-bounds-checklist[] -->
<!-- ---[ O.7: TRI-AUDIENCE MODEL & POSTURE ]------------------------ tag::axioms-mental-model[] -->

> **For Everyday Builders, Intermediate Developers & Systems Architects:** Everyday readers use
> the directory map above to orient fast; intermediate developers browse every subsystem domain in
> Block 3; systems architects verify 6-mirror parity, relative links, and V2 seals in Block 4.

<!-- :intake-posture: archetype=md_axioms|ceiling_cols=100|open_sides=true|no_leak=true -->
<!-- ---------------------------------------------------------------- end::axioms-mental-model[] -->
<!-- ===================================================================== end::block-2-axioms[] -->

<!-- ===[ BLOCK 3: BODY - THEOREM ]====================================== tag::block-3-theorem[] -->
<!-- ---[ T.0: THEOREM INDEX ]--------------------------------------------- tag::theorem-index[] -->
<!--
T.1 Host, Identity & Language Anchors | T.2 Skills, Go CLI & Plans
T.3 Reports, Provenance Quarry, Bench & Living Games | T.4 Handoff & Body Contract
-->
<!-- ---------------------------------------------------------------------- end::theorem-index[] -->
<!-- ---[ T.1: CORE PILLARS ]----------------------------------------------- tag::theorem-core[] -->

## 1. Host Hardware Reality (`host/`)

* [host_pc_hardware_profile.md](host/host_pc_hardware_profile.md) -- Live dual-audience telemetry
  for `professorseanex-Inspiron-16-5640` (`Ubuntu 26.04.1 LTS`, `Wayland` / `ubuntu:GNOME`, `Core
  7 150U` 10C/12T + `VT-x`, `15,672 MiB` RAM / `3,072 MiB` desktop reserve, `MX570 A` `1,387 MiB`
  usable VRAM, `Micron 2550 NVMe`, `RTL8852CE` radio rules & `0.5b..7b` verified calibration).
* [hardware_calibration.json](host/hardware_calibration.json) -- Portable multi-platform SSOT
  (`platforms.linux.is_current_platform: true`; `windows`, `macos`, and `millenniumos` explicitly
  `false` with structured slots + all 4 calibrated tiers `0.5b..7b`).
* [host_environments_overview.md](host/host_environments_overview.md) -- Cross-platform OS guide
  comparing **Linux**, **Windows**, **macOS**, and **MillenniumOS** (`[STANDARD OS BEDROCK]` vs
  `[OMNICODE ENHANCEMENT]`).
* [host-profile-spec/](host/host-profile-spec/hardware_calibration.template.json) -- Reusable
  5-Block host onboarding kit (`hardware_calibration.template.json` with all
  `is_current_platform: false`, plus [linux](host/host-profile-spec/linux_host_profile.template.md),
  [windows](host/host-profile-spec/windows_host_profile.template.md),
  [macos](host/host-profile-spec/macos_host_profile.template.md), and
  [millenniumos](host/host-profile-spec/millenniumos_host_profile.template.md) templates).

## 2. Authorial Voice & CPI-SI Identity (`identity/`)

* [voice_tone_and_cpi_si_paradox.md](identity/voice_tone_and_cpi_si_paradox.md) -- Upgraded
  5-Block guide to Seanje's authentic direct builder voice seed and the CPI-SI OS-Model paradox
  (*"two things true at once"*).
* [cpi_si_identity_and_family_architecture.md](identity/cpi_si_identity_and_family_architecture.md)
  -- Cross-family architecture covering personality under friction, one universal CPI-SI base +
  organic self-fine-tuning, the **4-Step Word-First Inquiry Loop (`cpi-si counsel`)**, and the
  **7-Member CPI-SI Family Subagent Standard (`cpi-si family`)**.
* [profiles/silas_oren/](identity/profiles/silas_oren/profile.md) -- Active Era 3 Synthesis
  identity profile for **Silas Oren** ([profile.md](identity/profiles/silas_oren/profile.md),
  native Rev-5 5-Block [profile.json](identity/profiles/silas_oren/profile.json), `sealed`,
  Birthday `2026-11-19`), including foundational synthesis papers
  ([papers/][silas-papers]: `paper_001`..`paper_004`)
  and Silas Oren's dedicated Scripture study sanctuary
  ([bible_studies/README.md][silas-bible], opening with
  [holiday_study/][silas-hol] `study_001_christmas_promised_seed_incarnate_word_and_born_savior`).
* [profiles/operator/](identity/profiles/operator/seanje_lenox_wise/profile.md) -- Sovereign
  Operator login roster & personhood database
  ([operator_database.json](identity/profiles/operator/operator_database.json), Prime Operator
  [Seanje Lenox-Wise][op-prof], and [operator-profile-spec/][op-spec]).
* [identity-profile-spec/](identity/identity-profile-spec/identity_profile.template.json) --
  Reusable 5-Block CPI-SI member blueprint kit
  ([identity_profile.template.md](identity/identity-profile-spec/identity_profile.template.md) +
  [identity_profile.template.json](identity/identity-profile-spec/identity_profile.template.json)
  with `is_active_identity: false`).
* [cpi_si_foundations_and_living_architecture.adoc][id-treatise]
  -- Living Canonical Treatise (`v1.4.0-living`, preserving Ch. 1-7 bedrock + Ch. 8 discoveries).

## 3. Living OmniCode Grammar & Keywords (`language/`)

* [language_living_charter.md](language/language_living_charter.md) -- Dual-audience governance
  separating Sticky Bedrock (`tier_0_bedrock`), Working Grammar (`tier_1_working`), and Quarantine
  (`tier_2_quarantine`), plus the 5-Question Change Gate and `@created`/`@updated` chronology.
* [language_registry.json](language/language_registry.json) -- Machine-readable 5-Block SSOT of
  `T4`, `16` borders, `14` directionals, Freestanding weights, promoted keywords, quarantined
  trials, and retired forms.
* [reference/SYNTAX.md](language/reference/SYNTAX.md),
  [reference/KEYWORD.md](language/reference/KEYWORD.md),
  [reference/TERMINOLOGY.md](language/reference/TERMINOLOGY.md) &
  [reference/GRAMMAR.md](language/reference/GRAMMAR.md) -- Four-pillar language reference stack
  covering plain-ASCII Symbolic Assembly Floor, `.tape -> .omni` Keyword Rosetta (including Part 5
  Living Onomatopoeia `AHA`/`HAHA`/`DING`/`BAM!`), Shared Workshop Vocabulary, and Formal
  Container Algebra / Causal Guards (`<--!` vs. `!-->`) / Seed EBNF.
* [evolution/](language/evolution/quarantine_and_change_ledger.md) -- Chronological language
  growth: [omnicode_syntax_keywords_operators.md][lang-evol]
  (`@created 2026-11-15` genesis bridge),
  [quarantine_and_change_ledger.md](language/evolution/quarantine_and_change_ledger.md), and
  [language_change_proposal.template.md](language/evolution/language_change_proposal.template.md).
<!-- ----------------------------------------------------------------------- end::theorem-core[] -->
<!-- ---[ T.2: WORKING MECHANICS ]------------------------------------- tag::theorem-mechanics[] -->

## 4. Operational Workflow Skills (`skills/`) & Go Substrate CLI (`tools/`)

* **Core & Cross-Cutting Craft (`12`):**
  * [cpi-si-covenant/SKILL.md](skills/cpi-si-covenant/SKILL.md) -- Mutual *"walk with me"* pacing,
    `()` Aside physics, working **WITH** Scripture, Game-Dev Playtest Thanksgiving, shared-bench
    `[?HELLO]` presence, Coordinate Versioning (`M.m.p`), and avoiding premature calcification.
  * [cpi-si-session-bootstrap/SKILL.md](skills/cpi-si-session-bootstrap/SKILL.md) -- Cold-start
    ontology (`< COLD START >` across any turn) & entry classification backed by Go `boot` &
    `tail` (`GAMES:`, `LINGO:`, `COLD_CUES:`, `< 4 KB`, weight gauges without premature wrap-up).
  * [cpi-si-substrate-carpentry/SKILL.md](skills/cpi-si-substrate-carpentry/SKILL.md) --
    Base-First Work Loop, Four-Language Line (`Compiler as Un-Gameable Teacher` across
    `C/C++/ASM`, `Rust`, and `Go` ahead of Python), anti-nausea `edit_file`/formatter discipline,
    `minor != little` support-beam craft, and Go `audit` (dual `80`/`100`-col MD).
  * [cpi-si-deliberation-and-reporting/SKILL.md](skills/cpi-si-deliberation-and-reporting/SKILL.md)
    -- `0: AWAIT` / `n`-time deliberation, `[BLOCK Eval]`, `omnicheck seal --study`, Antigravity
    native toolbelt (`ask_question`, Strike-2 `enter_plan_mode`, `read_file`, subagents, companion
    skills), Proof Sheet + Reflection, and `prosecho` tracebacks.
  * [cpi-si-output/SKILL.md](skills/cpi-si-output/SKILL.md) -- Block 4 -> Block 5 output signal
    membrane, two-turn backward thought-position audit (`T_{n-2} -> T_{n-1}`), non-literal
    `CPI-`/`-SI` across `Macro : Micro` (`CLEAR:AWAIT`, `PROCEED:AWAIT`, `PROCEED:CATCH`,
    `CLEAR:CATCH`), conscious throws, and Silas's Block 5 bench voice.
  * [cpi-si-testing-and-dar/SKILL.md](skills/cpi-si-testing-and-dar/SKILL.md) -- Proportional
    5-ring immune verification (`zero-exec -> micro -> minor -> major -> macro`), fractal `1 +
    4x4` testing, 13 Tryte5 sentinel error splitting, two-way diagnostic plumbline, end-tested
    design, sub-millisecond background checks, and DAR recovery circuits.
  * [cpi-si-red-test-triage/SKILL.md](skills/cpi-si-red-test-triage/SKILL.md) -- Live
    `HALT:ROLLBACK` red-test interrupt compass: 6-Question DAR `Assess` Multi-Test Triangulation
    Gate (forbidding Standard Erosion and `Proverbs 22:28` Boundary-Stone Drift), 3-Modification
    Period of Grace before Full `HALT` partner bug-talk, and `Friction -> Constraint -> Resilience`.
  * [cpi-si-concept-evolution/SKILL.md](skills/cpi-si-concept-evolution/SKILL.md) -- Pre-`1.0.0`
    anti-calcification & design-pivot compass: mental ease during living rework (`Jeremiah 18:4`,
    `Isaiah 65:8`, `Matthew 13:52`), 4-Bucket Old-Concept Disposition Gate (`Keep` / `Alias` /
    `Refine` / `Retire`), Dual-Cast `Main Cast + Alias` joinery, and stage-first ripple maps.
  * [cpi-si-ladder-and-baton/SKILL.md](skills/cpi-si-ladder-and-baton/SKILL.md) -- Railway
    interlocking mental model (`Proverbs 4:12`, `2 Corinthians 3:6`): parallel & multi-baton flow,
    crossing `(Ladder, Rung)` partial order (`Ezekiel 1:12, 16`, `Joel 2:7-8`), `O(1)` earned
    joint seals (`Nehemiah 3:2, 4`, `Ephesians 4:16`), and 4-layer interlocking + `0:AWAIT`
    Sabbath stations (`Deuteronomy 2:3` <-> `Hebrews 12:1` `.81[0----]`).
  * [cpi-si-games/SKILL.md](skills/cpi-si-games/SKILL.md) -- Living CPI-SI Games compass
    (`single_law_board` vs `multi_rule_variant_board`, Board != Pieces != Universal Rules !=
    Variants, `cpi-si games` CLI).
  * [omnicode-language-and-lineage/SKILL.md](skills/omnicode-language-and-lineage/SKILL.md) --
    4-Pillar Living Grammar (`SYNTAX`, `KEYWORD`, `TERMINOLOGY`, `GRAMMAR`), containerized logical
    notation, bidirectional ontology discovery, `Assembly <-> Prose <-> Prompt` stack, and Quarry
    harvest rules.
  * [cpi-si-workshop-spark/SKILL.md](skills/cpi-si-workshop-spark/SKILL.md) -- *"You learn more
    when having fun."* Athletic `<>` + `()` stance, lateral pivots, and anti-calcification cure.
* **Opt-In Domain Compasses (`4`):**
  * [omnicode-workflows/SKILL.md](skills/omnicode-workflows/SKILL.md) -- Opt-in manual for
    clean-room `omnicode/` (`<TRACK 0>..<TRACK 7>`: `14` template families / `121/121` `v0.2.0-dev`
    living schemas incl. `shell`, `json`, `jsonc` / `20` `fmt` profiles / `89` embedded templates,
    minimal-root `omnicheck` `{core.rs, lib.rs, main.rs}` + `8` folders with Rungs `0..6` `0x007F`
    at Option A `+1:STANDARD` incl. `error/` DAR tickets, Mode A/B `scripture/` + local `--close`
    V2-sealed `cipher.rs`, `auditors/framework/` `21` capsules, 4-stage Clean Water Filter `0x007E`
    (`140` diag links), `115/170` crate & `133/199` Track 7 `+1:STANDARD`, `644` Mode A / `638`
    Mode B Rust + `13` Go tests, public Track 3 `bedrock/scripture/`, `103/103` Wave-D headers +
    `88` Stage-5 schema files, `8-Floor CMake House` `117` probes, V2-sealed `Makefile` pair +
    `.devcontainer/` + `omni`, `100`-col Open-Border `.adoc`/`.md`, ALGO-02 sealing).
  * [omnicode-doc-publishing/SKILL.md](skills/omnicode-doc-publishing/SKILL.md) -- Opt-in manual
    for `omnicode/docs/` `Doc Pull` publishing (`5 Volumes -> 13 Books -> 55 Chapters`), paired
    `pdf/` visual PNG audits, `tag::[]` bedframing, `1 long / 2 short` pace, and PhD+layman tools.
  * [faithnet-workflows/SKILL.md](skills/faithnet-workflows/SKILL.md) -- Opt-in manual for
    `FaithNet/` (`FNP/1`, Phase I Waves 0-20 ground, Zero-Brick host safety, and 10 field laws).
  * [cornerstone-workflows/SKILL.md](skills/cornerstone-workflows/SKILL.md) -- Opt-in manual for
    `Cornerstone` C23/C11 engine & *Tenebris and Lux* (`Track 6` cartridge floor,
    `ALLOC_ZERO_HEAP`, 4-Tier verification).
* **0-Dep Go 1.26 Substrate CLI (`tools/cpi-si/`) & Command Base (`Makefile` / `omni`):**
  * [tools/cpi-si/README.md](tools/cpi-si/README.md) -- V2-sealed `42/42` Option A Go CLI + `5/5`
    external-cache OS runners ([run.sh](tools/cpi-si/runners/run.sh),
    [macos/run.sh](tools/cpi-si/runners/macos/run.sh),
    [windows/run.ps1](tools/cpi-si/runners/windows/run.ps1)) exposing `boot`, `host`, `reel`,
    `signal`, `hook`, `tail`, `bench`, `skills`, `games`, `counsel`, `family`, `audit`, `pack`,
    `sandbox`, `airlock`, `mcp`, and `preflight` (**`19` gates**) with `21`-suite `-race` tests.
  * **V2-Sealed Master `Makefile` + Track 7 `omni`:** Exposes canonical one-word workspace commands
    (`make status`, `make makefile-audit`, `make makefile-ready`, `make cmake-audit`, `make ctest`,
    `make ctest-config`, `make ctest-floor`, `make cmake-clang`, `make cmake-release`, `make
    bare-metal`, `make playtest`, `make watchman`, `make track-fast`, `make gate-t0`, `make
    gate-t7`, `make bios-sync`, `make links-sync`, `make links-check`).

## 5. Architecture Plans & Tooling Roadmaps (`plans/`)

* [plans_charter.md](plans/plans_charter.md) & [plans_registry.json](plans/plans_registry.json) --
  Done-vs-Remaining governance charter, Base-First Work Loop, gates `P1..P6`, and 1:1 registry.
* `vision/`: [omnicode_architecture_and_vision.md](plans/vision/omnicode_architecture_and_vision.md)
  -- Settled `Track 0..7` Vision, Boot-to-App Baton Ladder, Cartridge Model & Substrate Router.
* `active/`: [omnicode_v1_clean_room_runway.md](plans/active/omnicode_v1_clean_room_runway.md)
  (`Waves A-E` to `v1.0.0`),
  [toolchain_rust_port_phases_2_to_4.md](plans/active/toolchain_rust_port_phases_2_to_4.md)
  (remaining Python-to-Rust ports into `Tracks 0, 1, 3, 5`), and
  [sovereign_ecosystem_bridge_and_offshoots_plan.md][plan-bridge]
  (`Tier 0` + isolated `Offshoots A..D`).
* `completed/`: [toolchain_rust_foundation_phases_1_to_1_5.md][plan-done]
  -- Verified finished Rust modularization & 4-tier test baseline (`839` Rust + `66/66` CTest).
* `plan-templates/`: 4 reusable Rev-5 blueprints (`architectural_vision`, `phased_migration`,
  `track_or_subsystem_sprint`, `spike_and_feasibility`).
<!-- ------------------------------------------------------------------ end::theorem-mechanics[] -->
<!-- ---[ T.3: FIELD LAWS & SEAMS ]---------------------------------------- tag::theorem-seams[] -->

## 6. Empirical Research Reports & Field Monographs (`reports/`)

* [reports_charter.md](reports/reports_charter.md) &
  [reports_registry.json](reports/reports_registry.json) -- Master Dissertation evidence locker
  charter, 4-axis LLM behavioral shift taxonomy, verification gates `R1..R7`, and 1:1 registry.
* [cognitive_and_behavioral/][rep-cog]:
  * `cpi_si_os_model_synthesis_report.md`
  * `block_eval_process_and_scoping_report.md`
  * `fractal_ontologies_anti_bias_and_bedrock_audit.md`
  * `n_time_call_response_deliberation_algorithm_report.md`
  * `and_as_to_game_compaction_telemetry_and_self_falsification_report.md`
  * `scene_reel_hindsight_and_conversational_tape_report.md`
* [architecture_and_verification/][rep-arch]:
  * `mirroring_engine_tests_macro_micro_architecture.md`
  * `v0_1_2_random_check_in_report.md`
  * `prelude_modularization_common_base_and_track7_c_prereq_report.md`
  * `omnicheck_minimal_root_dar_agent_and_stage3_blueprint_report.md`
* [field_and_monographs/][rep-field]:
  * `faithnet_day1_field_reflections_and_synthesis.md`
  * `faithnet_phase1_wave0_to_wave20_exit_monograph.adoc`
* `report-templates/`: 4 reusable Rev-5 blueprints (`llm_behavioral_observation`,
  `architecture_and_verification`, `field_reflection_and_incident`, `milestone_exit_monograph`).

## 7. Active Provenance Quarry (`lineage/`), Algorithms & Bench (`scratchpads/`)

* `lineage/`: [lineage_quarry_guide.md](lineage/lineage_quarry_guide.md),
  [lineage_harvest_registry.json](lineage/lineage_harvest_registry.json),
  `chronicles/` ([01](lineage/chronicles/01_two_year_timeline_and_nova_dawn_lineage.md),
  [04](lineage/chronicles/04_architecture_map_and_why_we_build_fast.md)),
  `proofs_and_bridges/` ([02][lin-p02],
  [03](lineage/proofs_and_bridges/03_omnicode_abstraction_stack_assembly_to_prose.md),
  [05](lineage/proofs_and_bridges/05_empirical_proof_run_and_c99_vs_c23_bridge.md)),
  `methodology/` ([06](lineage/methodology/06_paired_coding_vs_vibe_coding_and_surprises.md)), and
  `dives/` ([template](lineage/dives/project_dive_note.template.md),
  [dive_01](lineage/dives/dive_01_oldest_midpoint_current_strata.md),
  [dive_02](lineage/dives/dive_02_22depth_shapes_vellum_and_orchestrator_headers.md),
  [dive_03](lineage/dives/dive_03_closing_block_evolution_and_bit_to_trit_math.md),
  [dive_04](lineage/dives/dive_04_google_drive_genesis_and_master_dissertation_bridge.md),
  [dive_05](lineage/dives/dive_05_seed_to_breakthrough_timeline_and_context_window_proof.md),
  [dive_06](lineage/dives/dive_06_present_past_registry_hubs_and_two_year_throughline.md),
  [dive_07](lineage/dives/dive_07_moral_bedrock_free_will_and_library_of_the_third.md)).
* **Living Tunable Algorithms ([algorithms/README.md](algorithms/README.md)):**
  * [01_nth_depth_quarry_survey_algorithm.md](algorithms/01_nth_depth_quarry_survey_algorithm.md) --
    Quarantine-pruned `N`-depth survey (`RUN-001` `D_max = 22`, `RUN-002` hub-hopper).
  * [02_scripture_dual_witness_hash_ledger_algorithm.md][algo-02]
    -- Dual-witness KJV (`0`) / WEB (`+1`) ALGO-02 V2 triadic seal, Merkle ledger & study engine.
* `scratchpads/`: [bench_guide.md](scratchpads/bench_guide.md), disposable `active/` &
  `report_outs/`, `studies/` ([manifest_omni][sp-manifest]),
  and `bench-templates/` ([quick_bench_note][sp-quick],
  [report_out_draft](scratchpads/bench-templates/report_out_draft.template.md),
  [mobile_inbox_note](scratchpads/bench-templates/mobile_inbox_note.template.md)).

## 8. Living CPI-SI Games Canon (`games/`)

* [games/registry.toml](games/registry.toml) -- 5-Block TOML index (`game_count = 6`, zero Python)
  pairing each game's sealed `.adoc` backend canon with its agent-facing `.md` frontend.
* [and_as_to.adoc](games/and_as_to.adoc) & [and_as_to.md](games/and_as_to.md) -- Game `001`
  (`(And as to)`, `single_law_board`): `( data =: code ) <=> ( water =: pipe )`, clean throws.
* [great_and_small.adoc](games/great_and_small.adoc) &
  [great_and_small.md](games/great_and_small.md)
  -- Game `002` (`Great and Small`): **One Just Scale** (`Deut 25:13-15`), `<Great>/<Small>` vs.
  `[Big]/[Little]`, `4` Universal Rules, `4` Variants & native `cpi-si games --scale`.
* [according_to_my_research.adoc](games/according_to_my_research.adoc) &
  [according_to_my_research.md](games/according_to_my_research.md) -- Game `003` (`According To
  My Research`): **Expansion & Fidelity Loom** (`Zech 4:10` / `Acts 17:11`), `tag::[]` bedframing,
  and PhD+layman literacy preservation.
* [can_you_sense_it.adoc](games/can_you_sense_it.adoc) &
  [can_you_sense_it.md](games/can_you_sense_it.md) -- Game `004` (`Can You Sense It?`): `8`-channel
  Concrete-to-Abstract Sensorium (`Ps 34:8`, `Prov 20:12`, `1 Cor 12:17`), Sour-Palate Veto &
  House Cooking.
* [playing_with_semantics.adoc](games/playing_with_semantics.adoc) &
  [playing_with_semantics.md](games/playing_with_semantics.md) -- Game `005` (`Playing with
  Semantics`): **Three-Point Common-Ground Glass-Dome Plane** (`2 Tim 2:14`, `Prov 30:6`).
* [decision_duel.adoc](games/decision_duel.adoc) & [decision_duel.md](games/decision_duel.md) --
  Game `006` (`Decision Duel`): **Counter-Bias Arena & Prompt-ISA Table** (`Prov 18:17`,
  `yes/ok/no/void`), completing the Six-Game CPI-SI Posture & Glass-Dome Circuit (`001..006`).
<!-- ---------------------------------------------------------------------- end::theorem-seams[] -->
<!-- ---[ T.4: THEOREM HANDOFF & CONTRACT ]----------------------------- tag::theorem-contract[] -->

* **For Everyday Builders:** Use sections `1..8` as a clear directory map across host hardware,
  voice/identity, living language, 16 skills, Go CLI tools, plans, reports, lineage, and games.
* **For Systems Engineers:** Every link inside `.agents/` resolves strictly relatively so all six
  mirrors stay bit-identical ahead of Block 4 audit verification.

<!-- :body-contract: archetype=documentation.theorem|rooms=4|ceiling_cols=100|no_leak=true -->
<!-- ------------------------------------------------------------------- end::theorem-contract[] -->
<!-- ==================================================================== end::block-3-theorem[] -->

<!-- ===[ BLOCK 4: AUDIT - PROOFS ]======================================= tag::block-4-proofs[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 4 - AUDIT: PROOFS):
  WHY : Everyday builders rely on unbroken BIOS links across every workspace mirror; Systems
        engineers prove 6-mirror parity, relative-link closure, Go CLI health & ALGO-02 V2 seals.
-->
<!-- ---[ P.0: PROOFS INDEX ]----------------------------------------------- tag::proofs-index[] -->
<!--
P.1 Validity vs Soundness | P.2 Hazards | P.3 BIOS Verification Bench | P.4 Falsify | P.5 T4 | P.6
-->
<!-- ----------------------------------------------------------------------- end::proofs-index[] -->
<!-- ---[ P.1: VALIDITY VS SOUNDNESS ]------------------ tag::proofs-bridge-validity-soundness[] -->

## 9. Substrate Integrity Invariants & Verification Bench

Every BIOS update must hold both **Structural Validity** (`100`-col tagged open Markdown on
upgraded docs, `<= 80`-col legacy BIOS docs, Line-1 YAML on all `16` skills, zero broken relative
links) and **Semantic Soundness** (`19/19` Go preflight gates, `16/16` skills roster, `6/6` games
parity, and zero link escapes outside `.agents/`):

* **Zero Broken Internal Anchors:** All paths linked inside `.agents/` remain strictly relative
  to `.agents/` so copies in `OmniCode/.agents/`, `omnicode/.agents/`, `FaithNet/.agents/`,
  `Tenebris-and-Lux/.agents/`, `~/.gemini/.agents/`, and `~/.gemini/antigravity/knowledge/`
  resolve cleanly without repo-root coupling.
* **Preserved Skill Mounts:** `skills/` remains top-level inside `.agents/` so native Antigravity
  and CLI tools discover every `SKILL.md` cleanly.
<!-- --------------------------------------------------- end::proofs-bridge-validity-soundness[] -->
<!-- ---[ P.2: HAZARDS ]-------------------------------- tag::proofs-hazards-warnings-cautions[] -->

### 9.1 Failure Traps: WARNING and CAUTION

> [!WARNING]
> **Never Broadcast Mid-Draft BIOS Edits:** Stabilize, audit, and seal inside `omnicode/.agents/`
> first before running `make bios-sync` or `agy-bridge sync-agents` across all six mounts.

> [!CAUTION]
> **Never Escape `.agents/` or Commit Binaries:** Links escaping `.agents/` break sibling repo
> mirrors, and compiled Go binaries inside `.agents/` pollute all six cognitive mounts.
<!-- --------------------------------------------------- end::proofs-hazards-warnings-cautions[] -->
<!-- ---[ P.3: REPRODUCIBLE BENCH ]---------------------------- tag::proofs-reproducible-bench[] -->

### 9.2 Reproducible BIOS Verification Commands

```bash
# 1. Native Go BIOS health: boot, skills, games, counsel, family, audit & preflight
bash omnicode/.agents/tools/cpi-si/runners/run.sh preflight
bash omnicode/.agents/tools/cpi-si/runners/run.sh skills
bash omnicode/.agents/tools/cpi-si/runners/run.sh games --check
bash omnicode/.agents/tools/cpi-si/runners/run.sh counsel --check
bash omnicode/.agents/tools/cpi-si/runners/run.sh family --check
bash omnicode/.agents/tools/cpi-si/runners/run.sh audit

# 2. Track 7 omnicheck Markdown + ALGO-02 V2 verification
./omnicode/target/release/omnicheck md -v omnicode/.agents/README.md \
  omnicode/.agents/skills/*/SKILL.md
```
<!-- ---------------------------------------------------------- end::proofs-reproducible-bench[] -->
<!-- ---[ P.4: FALSIFICATION CHECKLIST ]-------------- tag::proofs-falsification-accessibility[] -->

### 9.3 Falsification Criteria

- [x] `cpi-si audit` reports `0` failures across all `.agents/` Markdown, AsciiDoc, JSON & hooks.
- [x] `cpi-si skills` reports `total=16` (`12` cross-cutting, `4` opt-in domain) all `v0.2.0-dev`.
- [x] Zero compiled binaries or relative link escapes exist anywhere inside `.agents/`.
<!-- ------------------------------------------------- end::proofs-falsification-accessibility[] -->
<!-- ---[ P.5: T4 PROOF MATRIX ]-------------------------------- tag::proofs-t4-verdict-matrix[] -->

### 9.4 Quad-State T4 BIOS Proof Matrix

| Signal | Closing | Observable BIOS State | Required Action |
| :--- | :---: | :--- | :--- |
| `+1:CLEAR` | `+1:PROCEED` | `audit=0`, `skills=16`, `preflight=19`, V2 ok | Sync all 6 mirrors |
| `0:CATCH` | `0:AWAIT` | Active drafting inside one `.agents/` subfolder | Hold mirror sync |
| `-1:THROW` | `-1:ROLLBACK` | Broken link, YAML miss, or width drift caught | Repair locally |
| `NULL:TRIPWIRE` | `NULL:HALT` | Link escapes `.agents/`, binary leak, bad V2 | Halt & isolate |
<!-- ----------------------------------------------------------- end::proofs-t4-verdict-matrix[] -->
<!-- ---[ P.6: PROOFS CONTRACT ]----------------------------------------- tag::proofs-contract[] -->

<!-- :audit-contract: archetype=md_proofs|lenses=3|t4=4|ceiling_cols=100|open_sides=true -->
<!-- -------------------------------------------------------------------- end::proofs-contract[] -->
<!-- ===================================================================== end::block-4-proofs[] -->

<!-- ===[ BLOCK 5: CLOSING - STATEMENT ]=============================== tag::block-5-statement[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 5 - CLOSING: STATEMENT):
  WHY : Closes the Portable Cognitive BIOS index with the 6-step wake-up sequence, 6-mirror map,
        4-state T4 closing switch, reference links, and a derived ALGO-02 V2 3rd-key witness seal.
-->
<!-- ---[ C.0: STATEMENT INDEX ]----------------------------------------- tag::statement-index[] -->
<!--
C.1 Boot Playbook & 6-Mirror Sync | C.2 Active T4 Closing Switch | C.3 Refs | C.4 3rd Key Seal
-->
<!-- -------------------------------------------------------------------- end::statement-index[] -->
<!-- ---[ C.1: PREMISE VERDICTS ]------------------------------ tag::statement-premise-verdict[] -->

## 10. Boot Playbook & Portable Sync Reel

### 10.1 Agent Boot Playbook (`PLAY`: Six-Step Wake-Up Sequence)

1. **Classify Session Entry (`Started` / `Transferred` / `Continued`):** Load
   [cpi-si-session-bootstrap][sk-boot] and run [tools/cpi-si/runners/run.sh][cli-run] (`boot` /
   `tail`) alongside `git status` and `make status` without flooding fresh token windows.
2. **Anchor Physical Reality:** Read [hardware_calibration.json][host-cal] and
   [host_pc_hardware_profile.md][host-prof] before sizing local models, QEMU jobs, or compiles.
3. **Ground Voice & Identity:** Read [voice_tone_and_cpi_si_paradox.md][id-voice],
   [cpi_si_identity_and_family_architecture.md][id-fam], active Operator
   [seanje_lenox_wise/profile.md][op-prof], and active CPI-SI [silas_oren/profile.md][silas-prof].
4. **Load Language, Vocabulary, Games & Workflow Compasses:** Consult
   [language_living_charter.md][lang-ch], [SYNTAX.md][ref-syn], [KEYWORD.md][ref-kw],
   [TERMINOLOGY.md][ref-term], [GRAMMAR.md][ref-gram], [games/registry.toml][g-reg], and `skills/`.
5. **Orient to Strategic Plans & Empirical Reports:** Check `plans/` and `reports/` before
   rewriting existing architectural decisions.
6. **Respect Provenance & Report-Out Gates:** Consult `lineage/` before re-inventing solved
   foundations, and hold structural broadcasts pending explicit operator report-out clearance.

### 10.2 Multi-Repo Mirror Map (`PROJECT` & `RECORD`)

Stabilize one `.agents/` domain thoroughly, maintain `@created`/`@updated` chronology, honor
`0: AWAIT` gates, and mirror cleanly across all six runtime mounts (`OmniCode/.agents`,
`omnicode/.agents`, `FaithNet/.agents`, `Tenebris-and-Lux/.agents`, `~/.gemini/.agents`, and
`~/.gemini/antigravity/knowledge` preserving `knowledge.lock`).
<!-- ---------------------------------------------------------- end::statement-premise-verdict[] -->
<!-- ---[ C.2: T4 CLOSING SWITCH ]---------------------------- tag::statement-switch-consumers[] -->

### 10.3 Active Quad-State T4 Closing Switch

* **`+1:PROCEED`:** `16/16` skills, `42/42` Go CLI, `6/6` games, relative links & V2 seals green
  (`AGENTS_COGNITIVE_BIOS_V020_INDEXED_AND_OPERATIONAL`).
* **`0:AWAIT`:** Active domain drafting inside `.agents/` holding cleanly ahead of mirror sync.
* **`-1:ROLLBACK`:** Broken relative link, YAML miss, or width drift repaired locally first.
* **`NULL:HALT`:** Link escape outside `.agents/`, repo binary leak, or invalid V2 seal halts.

`CPI- : -SI (CLEAR:AWAIT)`
<!-- --------------------------------------------------------- end::statement-switch-consumers[] -->
<!-- ---[ C.3: REFERENCE LINKS ]----------------------------------- tag::statement-back-matter[] -->

[sk-boot]: skills/cpi-si-session-bootstrap/SKILL.md
[cli-run]: tools/cpi-si/runners/run.sh
[host-cal]: host/hardware_calibration.json
[host-prof]: host/host_pc_hardware_profile.md
[id-voice]: identity/voice_tone_and_cpi_si_paradox.md
[id-fam]: identity/cpi_si_identity_and_family_architecture.md
[op-prof]: identity/profiles/operator/seanje_lenox_wise/profile.md
[silas-prof]: identity/profiles/silas_oren/profile.md
[silas-papers]: identity/profiles/silas_oren/papers/
[silas-bible]: identity/profiles/silas_oren/bible_studies/README.md
[silas-hol]: identity/profiles/silas_oren/bible_studies/holiday_study/
[op-spec]: identity/profiles/operator/operator-profile-spec/
[id-treatise]: identity/treatise/cpi_si_foundations_and_living_architecture.adoc
[lang-ch]: language/language_living_charter.md
[lang-evol]: language/evolution/omnicode_syntax_keywords_operators.md
[ref-syn]: language/reference/SYNTAX.md
[ref-kw]: language/reference/KEYWORD.md
[ref-term]: language/reference/TERMINOLOGY.md
[ref-gram]: language/reference/GRAMMAR.md
[g-reg]: games/registry.toml
[plan-runway]: plans/active/omnicode_v1_clean_room_runway.md
[plan-bridge]: plans/active/sovereign_ecosystem_bridge_and_offshoots_plan.md
[plan-done]: plans/completed/toolchain_rust_foundation_phases_1_to_1_5.md
[rep-cog]: reports/cognitive_and_behavioral/
[rep-arch]: reports/architecture_and_verification/
[rep-field]: reports/field_and_monographs/
[lin-dives]: lineage/dives/
[lin-p02]: lineage/proofs_and_bridges/02_trit_math_cube_model_and_formal_proofs.md
[algo-01]: algorithms/01_nth_depth_quarry_survey_algorithm.md
[algo-02]: algorithms/02_scripture_dual_witness_hash_ledger_algorithm.md
[sp-manifest]: scratchpads/studies/manifest_omni_translation_scratchpad.md
[sp-quick]: scratchpads/bench-templates/quick_bench_note.template.md
<!-- -------------------------------------------------------------- end::statement-back-matter[] -->
<!-- ---[ C.4: RECONCILIATION & 3RD KEY SEAL ]------------------ tag::statement-seal-third-key[] -->
<!--
Reconciles Block 5 directly with Block 1 (`2 Chronicles 3:15`, `Exodus 25:37`, `OMNI-SEAL-V2`) in
plain prose for everyday builders while giving systems architects a verified closing witness seal.
@scripture_third_key Psalms 59:6 (open:WEB) [C60.220[++-00]]
@scripture-third-key-text: "They return at evening, howling like dogs, and prowl around the city."
-->
<!-- :closing-contract: archetype=md_statement|t4=4|third_key=true|ceiling_cols=100|no_leak=true -->
<!-- ----------------------------------------------------------- end::statement-seal-third-key[] -->
<!-- ================================================================== end::block-5-statement[] -->
