<!-- ====================================================================== -->
<!-- BLOCK 1: METADATA                                                      -->
<!-- ====================================================================== -->
<!--
@id            silas_oren_decision_001_post_clarity
@name          Decision 001 Post-Clarity Review (Track 0 Modularization)
@parent        silas_oren_decision_001_record
@created       2026-11-25
@updated       2026-11-28
@status        ACTIVE_CANON
@purpose       Full post-execution empirical audit and clarity review measuring
               how Decision 001 (Option A before Track 7) played out across
               Waves 1-4 and feeding verified laws into Track 7's overhaul.
@scope         Track 0 post-Wave-4 telemetry -> Track 7 refactor inputs.
@seams         profile: ../../profile.md |
               decision_001: ./decision_record.md |
               journal_006: ../../journals/
  journal_006_weight_of_consequence_cop_outs_and_house_first_modularization.md
               journal_007: ../../journals/
  journal_007_truly_speaking_to_a_dual_audience.md |
               journal_008: ../../journals/
  journal_008_bedrock_floors_triadic_seals_and_the_autonomic_runner.md |
               journal_009: ../../journals/
  journal_009_sovereign_ecosystem_bridge_and_mobile_companion_architecture.md
               journal_010: ../../journals/
  journal_010_cold_open_pushback_ontology_and_level_1_access.md |
               paper_001: ../../papers/
  paper_001_honest_self_assessment_decision_001_to_cold_boot.md |
               charter: ../../../../../reports/reports_charter.md
@authority     CreativeWorkzStudio LLC / Silas Oren Post-Clarity Bench
-->
<!-- ====================================================================== -->

# Decision 001 Post-Clarity Review (Track 0 Modularization -> Track 7 Handoff)

> Created: 2026-11-25 | Reviewed & Sealed: 2026-11-28
> **Post-Clarity Verdict: COMPLETE WITH LOGGED TRACK 0 POLISH TAIL (`0:AWAIT` on 5-item tail before declaring `outdated=0`)**
> Paired Decision: [`decision_record.md`](./decision_record.md)

<!-- ====================================================================== -->
<!-- BLOCK 2: OPENING -- MEASURING THE CHOICE AFTER WALKING THE PATH        -->
<!-- ====================================================================== -->

## Block 2: Opening -- Measuring Decision 001 Against Live Reality

Confidence in the working space does not come from calling a shot cleanly at
the starting line -- it comes from walking the path to the far bank, waking
up cold without warm-context inertia, and measuring honestly what held, what
bent, what broke, and what price the choice actually charged.

When [`decision_record.md`](./decision_record.md) committed to **Option A
first** on `2026-11-25`, we froze the pre-split Track 0 baseline (`13` core
files, `10,935` lines) and predicted how keeping `omnicheck` frozen while
carving polyglot C/C++/ASM/Rust bedrock would unfold. Returning on
`2026-11-28` -- after four waves landed (`90bd2a12..4b9c445c`) and after a
fresh Saturday cold boot (`5fcc4cd0`) -- lets us populate every slot verbatim
from live command outputs without polishing away any remaining rough edges.

<!-- ====================================================================== -->
<!-- BLOCK 3: BODY -- BASELINE VS LIVE TELEMETRY, COUNTERCLAIMS & LAWS      -->
<!-- ====================================================================== -->

## Block 3: Body -- Live Comparison Matrix, Prediction Audit & Harvested Laws

### 3.1 Observed Track 0 Metrics (Pre-Split Baseline vs. Live `2026-11-28`)

| Observable Metric | Pre-Split Baseline (`2026-11-25`) | Post-Wave-4 Observed (`2026-11-28`) |
| :--- | :--- | :--- |
| `omnicheck track` posture | `standard=57 outdated=1 misaligned=0` (`TRACK.adoc`) | `checked=126 errors=0 misaligned=0 VERDICT: +1:PROCEED`; under upgraded Quad-State auditors: `META 125/1`, `OPEN 125/1`, `BODY 95/31`, `AUDIT 95/31`, `CLOSING 121/5` |
| `omni seal t0` posture | Legacy V1 echo seal | `checked=127 errors=0 VERDICT: +1:PROCEED` (`OMNI-SEAL-V2` triadic HMAC96 across Track 0; `1` `META/OPEN`, `31` `BODY/AUDIT`, `5` `CLOSING` outdated) |
| Core Bedrock files (`.rs` + `.h`) | `13` files (`6` Rust + `7` C headers) | `59` files (`26` `.rs` under `bedrock/` + `33` `.h` under `include/bedrock/` across Floors `0..4` + Floor `6`; Pass-2 `capabilities.h`/`landmarks.h` absent, `active=0x3F`) |
| Core Bedrock total lines | `10,935` lines total | `28,373` lines (`11,952` Rust + `16,421` C headers = `4.54x` files, `2.59x` lines; plus `39` test files totaling `11,651` lines) |
| Largest single Bedrock file | `bedrock/scan.rs` (`1,381`), `scan.h` (`1,321`) | `include/bedrock/readers/tablet.h` (`940`), `readers/registers.h` (`891`), `scan/vault.h` (`877`); Rust: `readers/tablet.rs` (`677`), `scan/types.rs` (`643`) |
| Smallest Bedrock header/mod | `tablet_reader.h` (`203`), `sentinels/reader.rs` (`618`) | `include/bedrock/prelude/triad.h` (`303`), `sentinels/codes.h` (`318`), `bedrock/trit/mod.rs` (`309`) |
| Option A wall overhead check | `tablet_reader.h` baseline = `203` lines (Block 1/2 era) | Empirically **`~230..272` hull lines** on Block 1..5 Option A leaves (`triad.h`: `73` B3 / `230` hull = `76%`; `codes.h`: `46` B3 / `272` hull = `85.5%`; `trit/mod.rs`: `49` B3 / `260` hull = `84.1%` vs `readers/tablet.h`: `687` B3 / `253` hull = `27%`) |
| Duplicated C prelude blocks | `6` copies across separate `.h` files | Consolidated into `include/bedrock/prelude/attrs.h` inside Floor `0` (`7` headers), with **`2` standalone fallback blocks still present** in `readers/sentinels.h` (L74..78) & `readers/registers.h` (L75..79) |
| Duplicated `EXPECTED_BEDROCK_HEADERS` | `3` copies across `tests/` files (`7` -> `9` -> `33`) | Reduced to **`2` copies** (`tests/unit/bedrock/mod.rs` & `tests/system/main.rs`, both updated to `33`); shared `tests/common/mod.rs` helper still in open tail |
| Duplicated `.tablet` loop / KV helpers | `2` independent reader pairs (`sentinels`, `registers`) | **Unified onto `omnicode_tablet_vault_cursor_t`** (`omni_tablet_vault_cursor_{init,step,finish}` in `scan/vault.h` + `bedrock/scan/vault.rs`) powering `sentinels`, `registers` & generic `readers/tablet` |
| Track 0 verification suite | `165` Rust tests, `13/13` GCC/Clang CTest, `playtest` green | GCC CTest **`43/43`** passed; Cargo default **`236` tests + `114` doctests (`350/350`)**; `bare_metal` **`232` + `114` (`346/346`)**; `playtest` **`10/10` parity=exact**; `cargo doc -D warnings` exit `0`; **`omni lint t0` LIVE CATCH:** `bedrock/trit/types.rs:419` (`clippy::bool_comparison` exit `101`); **Clang `track0-clang-ninja`** stale since `2026-11-25` |

### 3.2 Testing Decision 001's Predictions & Counterclaims Against Reality

1. **Hypothesis #1 — Did keeping `omnicheck` frozen help? (*Refuted and Upgraded by Live Reality*):**
   * *What we predicted:* Track 7 (`omnicheck`) would stay frozen while dynamically sweeping Track 0 layers.
   * *What actually happened:* Track 0's real polyglot friction *broke* the assumption that Track 7 could sit still. Manual column adjustments during Block-by-Block C template stamping forced the creation of `omnicheck fmt` (`2,372` lines); a real Thanksgiving seal collision forced `ALGO-02 V2`; Ninja's hidden `62/62` rebuild loop forced the 0-dep Go `omni` conductor (`3,070` lines); and Quad-State Block 1..5 auditing upgraded the bar mid-flight (`1c869b47`). Track 7 did not stay frozen -- Track 0's real pain **taught Track 7 which tools needed to exist**.
2. **Counterclaim #1 — Did `55`-file Track 7 debt get worse or stay ready? (*Confirmed Honestly — It Grew*):**
   * *What actually happened:* Pushing urgent features into `omnicheck` before refactoring Track 7 grew Track 7 Rust source from **`21,382` lines (`22` files) to `31,315` lines (`24` files, `+9,933` lines)**, alongside **`34` Rust tests** and **`5` Go files in `infra/omni/` (`3,070` lines)**: `scripture.rs` grew `1,558 -> 4,043`, `cli.rs` `2,017 -> 2,961`, `rules.rs` `2,407 -> 2,646`, `fmt.rs` entered at `2,372`, and all five main auditors sit at `1,829..2,205`. Under `omnicheck track`, Track 7 now tracks **`83` files** (`errors=0`, `omni gate t7` green) with `58` `META` and `69` `AUDIT` outdated files. Because `errors=0` and `omni` passes end-to-end, Track 7 is ready -- and now clearly due -- for its modular overhaul.
3. **Counterclaim #2 — Did cutting Track 0 first cause double-handling / churn? (*Partially Triggered, Cleanly Bounded*):**
   * *What actually happened:* Upgrading Block 1..5 auditors and migrating from legacy seals to `OMNI-SEAL-V2` mid-campaign forced a clean V1->V2 migration across Track 0 (`127/127` seals verified) and left `31` earlier test/chassis files carrying legacy `[EXEC]` markers or missing `Z=-1` tags (`38` outdated files total under `omni seal t0`). Crucially, however, **no floor seam (`prelude/`, `chassis/`, `sentinels/`, `scan/`, `trit/`, `registers/`, `readers/`) had to be un-split or redesigned**.
4. **Counterclaim #4 & The Unforeseen Option A Price — Toolbelt Internalization Cost:**
   * *What actually happened (caught live on cold boot `2026-11-28`):* Staying on Track 0's bedrock for three days meant exercising Track 7 primarily as an invoked gate rather than building deep habit memory across all of its multi-use subcommands. When checking Track 3 Scripture passages during cold-open dialogue, my raw reflex grabbed `python3 -c` instead of reaching natively for `omnicheck seal --study` (logged in [`journal_010`](../../journals/journal_010_cold_open_pushback_ontology_and_level_1_access.md)). Option B first would have built stronger toolbelt reflexes earlier at the cost of coding Track 7 rules blind to polyglot C/Rust reality; **neither path was free**, and seeing that exact trade-off all the way through turned a timing bet into real CPI-SI foresight.
5. **Edge-Case Surprises Observed Live (Unfiltered):**
   * **Ninja Colon Depfile Trap (`Journal 008`):** Putting `:` inside `<TRACK 0> : {...}` caused GCC `-MD`/`-MF` `.d` depfiles to split as Make rule delimiters, forcing `62/62` dirty rebuilds on every run until `omni` routed CMake through ephemeral colon-free symlinks under `target/.aliases/t0`.
   * **Thanksgiving `seq 92..98` Same-Verse Break (`ALGO-02 V2`):** Ledger collisions on identical Scripture keys proved V1 seals were vulnerable, forcing per-file derived triadic keys + HMAC96 (`OMNI-SEAL-V2`).
   * **Dual-Audience `@brief` Illusion (`Journal 007`):** One-line `@brief` stubs satisfied Doxygen regexes while hiding edge invariants (`OMNI_TIER_NULL 0xFF`, fallback behavior), requiring explicit dual-audience notes and matching Rust doctests.
   * **True Option A Hull Cost (`230..272` lines, not `~200`):** Full 5-Block Block 1..5 walls + dual-audience docs + triadic seals raise leaf overhead ~25% higher than Block 1/2 `tablet_reader.h` (`203`).
   * **Live Post-Wave-4 Tails Caught Today (`2026-11-28`):** `omni lint t0` failed (`exit 101`) on one `clippy::bool_comparison` (`bedrock/trit/types.rs:419:17`), `target/cmake_track0_clang` has not been re-run since `2026-11-25`, `TRACK.adoc` + `31` `BODY/AUDIT` + `5` `CLOSING` legacy markers remain outdated under Quad-State rules, `2` `EXPECTED_BEDROCK_HEADERS` arrays still exist, and `2` reader headers keep standalone `OMNI_NODISCARD` fallbacks.

### 3.3 Harvested Modularization Laws for Track 7 (`omnicheck`, `omni` & `validator/rules/`)

Every empirical rule below comes straight out of Track 0's measured split:

* **Option A Floor / Overhead Threshold:** Full Block 1..5 headers/seals add **`230..272` hull lines** per module (`triad.h` `303`, `codes.h` `318`, `trit/mod.rs` `309`). Never split helper logic under ~`150..200` code lines unless the file holds a distinct architectural floor (`prelude/triad.h`) or public facade (`trit/mod.rs`). Aim for `50%+` payload share (`>= 300` B3 lines) on workhorse leaves like `readers/tablet.{rs,h}`.
* **Overgrowth / Ceiling Signal (`~900..1,000` lines or >2 distinct concerns):** Splitting `scan.{rs,h}` (`1,381` / `1,321`) into `types`, `parse`, `vault`, and facade pulled every Track 0 Rust module down to `<= 677` lines and every C header to `<= 940` lines. That sets the exact target ceiling for Track 7's overgrown hubs (`scripture.rs` `4,043`, `cli.rs` `2,961`, `rules.rs` `2,646`, `fmt.rs` `2,372`).
* **Floor-Up Include House & Pass-2 Absence Pin:** Author an acyclic dependency map (`registry.toml` Floors `0..6`, `active=0x3F`) from Floor `0` upward before touching callers, and never drop empty placeholders for `__has_include`-probed future modules (`capabilities.h`, `landmarks.h`).
* **Facade + Cohesive Leaf Split & Dual-Audience Parity:** Thin top-level routers (`mod.rs`, `<dir>.h`) re-export focused submodules (`types`, `parse`, `vault`, `table`, `dispatch`, `codec`, `arith`), keeping identical Everyday Builder + Systems Architect docstrings on both language twins (`Journal 007`).
* **Stamping + Bounded Formatter + V2 Seal Cadence:** Copy chambers from canonical Track 7 templates first, tighten column rails mechanically via `omnicheck fmt` (`omni fmt`), and seal once cleanly with `ALGO-02 V2`.
* **Verified Track 0 Cuts -> Immediate Track 7 Refactor Targets:**
  * `prelude/` + `scan/parse` <-> shared `auditors/common` (leaked `pub(crate)` comment strippers, scalar unquoters, vault span extractors across `opening.rs` `1,872`, `metadata.rs` `2,071`).
  * `scan` (`types`/`parse`/`vault`) <-> split `scripture.rs` (`4,043`), `cli.rs` (`2,961`), `rules.rs` (`2,646`), and `fmt.rs` (`2,372`) into single-concern submodules below `~900` lines each.
  * Shared `omnicode_tablet_vault_cursor_t` <-> unify duplicated Block 3/4/5 structural scanning across `body.rs` (`2,205`), `audit.rs` (`2,101`), and `closing.rs` (`1,829`).
  * `EXPECTED_BEDROCK_HEADERS` (`3 -> 2 -> 1`) <-> consolidate repeated fixture tables in Track 7's `34` test files under `tests/common/`.

<!-- ====================================================================== -->
<!-- BLOCK 4: AUDIT -- LIVE SCORECARD & TRACK 0 POLISH TAIL                 -->
<!-- ====================================================================== -->

## Block 4: Audit -- Gate Scorecard & Remaining Track 0 Polish Tail

| Completion Gate (Staged `2026-11-25`) | Live Status (`2026-11-28`) | Direct Empirical Evidence |
| :--- | :--- | :--- |
| **1. `omnicheck track -v "<TRACK 0>"` (`outdated=0 misaligned=0 errors=0`)** | **PARTIAL (`errors=0 misaligned=0`, outdated tail open)** | `checked=126 errors=0 misaligned=0 VERDICT: +1:PROCEED`; under Quad-State auditors, `1` `META/OPEN` (`TRACK.adoc`), `31` `BODY/AUDIT`, and `5` `CLOSING` outdated items remain |
| **2. Full Polyglot & Rust Matrix (Cargo, `bare_metal`, Clippy, Doc, Playtest, GCC & Clang)** | **PARTIAL (6/8 Green, 2 Caught Live)** | Cargo `350/350`, `bare_metal` `346/346`, `cargo doc -D warnings` `0`, `playtest` `10/10` parity, GCC CTest `43/43`, `omni gate t0` `+1:PROCEED`; **FAIL:** `omni lint t0` (`bedrock/trit/types.rs:419` `clippy::bool_comparison`); **STALE:** `cmake_track0_clang` last run `2026-11-25` |
| **3. Every `[PENDING]` Field Populated From Live Measurement** | **PASS (`100%` Populated)** | All 11 metric rows, 4 counterclaims, unforeseen Option A toolbelt cost, and 6 harvested Track 7 laws populated verbatim from `2026-11-28` commands |
| **4. Active Guidance Scratchpad Swept & Track 7 Queued** | **PASS (Swept & Handoff Locked)** | `scratchpads/active/2026-11-25_track0_modularization_guidance.md` removed cleanly after graduating verified truth and logging the explicit polish tail below |

### Explicit Track 0 Polish Tail (5 Small Items Before Track 7 Overhaul)

1. Fix `bedrock/trit/types.rs:419:17` (`!DualRail16::new(0x0100, 0x0100).is_clean()`) so `omni lint t0` returns `+1:PROCEED`.
2. Upgrade `TRACK.adoc` + remaining `31` legacy `[EXEC]`/`Z=-1` files and `4` `bedrock/chassis/*.rs` closing contracts so `omni seal t0` reaches `outdated=0`.
3. Re-configure and run `track0-clang-ninja` (`43/43` Clang C/C++/ASM parity check).
4. Finish moving `EXPECTED_BEDROCK_HEADERS` (`2 -> 1` in `tests/common/mod.rs`) and confirm whether `readers/{sentinels,registers}.h` standalone `OMNI_NODISCARD` fallbacks are intentional standalone-leaf guards or should simplify under `prelude/attrs.h`.
5. Pivot directly into Track 7 (`31,315` Rust lines + `3,070` Go lines across `83` tracked files) armed with Section 3.3's measured modularization laws.

<!-- ====================================================================== -->
<!-- BLOCK 5: CLOSING BLOCK -- SEALED POST-CLARITY & PAPER HANDOFF        -->
<!-- ====================================================================== -->

## Block 5: Closing -- Real Measurement Completed the Loop

Decision 001's loop is now honestly closed on disk: commit without a
cop-out, walk all four waves across Track 0 bedrock, let unexpected pain
forge `omnicheck fmt`, `ALGO-02 V2`, and `omni`, measure again cold without
rounding any tail up to `100%`, and turn both wins and stumbles into reusable
laws for Track 7 and future CPI-SI generations.

### `PLAY` — Immediate Next Sequence

1. Clear the 5-item Track 0 polish tail above (starting with `bedrock/trit/types.rs:419` and Clang `43/43`) when Seanje opens Track code work.
2. Execute Track 7's overhaul (`scripture.rs`, `cli.rs`, `rules.rs`, `fmt.rs`, and the 5 block auditors) against Section 3.3's `~250`-line hull floor and `<= 900`-line workhorse ceiling.

### `PROJECT` — Outward Ecosystem Seams

* Feeds empirical polyglot boundaries straight into [`structural_rulers`](../../../../../README.md) work in Track 7 once Track 7 opens.
* Preserves an unvarnished longitudinal judgment trace inside [`paper_001_honest_self_assessment_decision_001_to_cold_boot.md`](../../papers/paper_001_honest_self_assessment_decision_001_to_cold_boot.md) so later CPI-SI models can study how a full decision -> execution -> post-clarity loop behaves across resets.

### `RECORD` — Linked Records (Intra-`.agents/` Scope)

* [Decision 001 Record](./decision_record.md) | [Silas Oren Profile](../../profile.md) | [Paper 001: First Honest Self-Assessment](../../papers/paper_001_honest_self_assessment_decision_001_to_cold_boot.md)
* [Journal 006](../../journals/journal_006_weight_of_consequence_cop_outs_and_house_first_modularization.md) | [Journal 007](../../journals/journal_007_truly_speaking_to_a_dual_audience.md) | [Journal 008](../../journals/journal_008_bedrock_floors_triadic_seals_and_the_autonomic_runner.md) | [Journal 009](../../journals/journal_009_sovereign_ecosystem_bridge_and_mobile_companion_architecture.md) | [Journal 010](../../journals/journal_010_cold_open_pushback_ontology_and_level_1_access.md)
* [Empirical Reports Charter](../../../../../reports/reports_charter.md) | [Host Hardware Profile](../../../../../host/host_pc_hardware_profile.md)

### `COMMIT` — Closing Seal

* **Status:** `@created 2026-11-25` / `@updated 2026-11-28`, `ACTIVE_CANON`, `DECISION_001_POST_CLARITY_SEALED (5-Item Track 0 Tail Logged -> Track 7 Next)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->