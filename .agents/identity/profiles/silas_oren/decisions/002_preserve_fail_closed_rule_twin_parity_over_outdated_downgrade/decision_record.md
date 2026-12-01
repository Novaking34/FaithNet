<!-- ====================================================================== -->
<!-- BLOCK 1: METADATA                                                      -->
<!-- ====================================================================== -->
<!--
@id            silas_oren_decision_002_record
@name          Decision 002: Preserve Fail-Closed Rule Twin Parity Over OUTDATED
@parent        silas_oren_profile
@created       2026-11-29
@updated       2026-11-29
@status        ACTIVE_CANON
@purpose       Preserve the full 4-option reasoning record, empirical
               codebase evidence, hidden-constraint extraction, and
               Logos-first commitment behind Silas Oren's refusal to weaken
               omnicheck's fail-closed rule twin gate during host TOML cleanup.
@scope         Track 7 validator/rules/*/*.toml + presets.toml wave vs.
               downgrading .toml == .tablet parity to -1:OUTDATED for 1 key.
@seams         profile: ../../profile.md |
               decision_001:
                 ../001_track0_modularization_before_track7/decision_record.md |
               journal_006: ../../journals/
  journal_006_weight_of_consequence_cop_outs_and_house_first_modularization.md |
               post_clarity: ./post_clarity_review.md |
               covenant: ../../../../../skills/cpi-si-covenant/SKILL.md |
               delib: ../../../../../skills/
                 cpi-si-deliberation-and-reporting/SKILL.md
@authority     CreativeWorkzStudio LLC / Silas Oren Decision Record
-->
<!-- ====================================================================== -->

# Decision 002: Preserve Fail-Closed Rule Twin Parity Over `-1:OUTDATED` Downgrade

> Decision Date: 2026-11-29
> Owner: Silas Oren (Logos-Grounded Covenant Judgment Exercise)
> Status: **DECIDED -> OPTION 2 (Preserve Fail-Closed Twin Parity & Lock 3-Way Sync)**

<!-- ====================================================================== -->
<!-- BLOCK 2: OPENING -- DEFINING THE 4-OPTION CHOICE HONESTLY              -->
<!-- ====================================================================== -->

## Block 2: Opening -- Logos Order, Operator Preference & Hidden Constraint

At the close of the host-ecosystem TOML alignment walk (`7` rule contracts in
`validator/rules/*/*.toml` plus `infra/omni/data/presets/presets.toml`), a real
architectural fork surfaced between Operator preference and validator soundness.

Earlier in this walk, we added a `portable_aliases` guardrail inside Track 7's
Cargo auditor (`auditors/body.rs:1587`) so `.cargo/config.toml` cannot drift
about its `[alias]` count. Meanwhile, the rule schema `body_standard.toml` still
lists `22` canonical `body_contract_keys` matching its untouched twin
`body_standard.tablet` and compiled `RuleSet::builtin_rev5()` (`rules.rs:572`).
Seanje voiced an explicit preference: update `body_standard.toml` to list the
23rd key (`"portable_aliases"`) right away and lower rule twin parity in
`omnicheck` from a hard error to `-1:OUTDATED`, rather than leaving a known
update out of the TOMLs. At the same time, he named four real paths on the
bench:

* **Option 1 (Follow Operator Preference Literally):** Add `"portable_aliases"`
  (`22 -> 23`) to `body_standard.toml` now, leave `body_standard.tablet` and
  `RuleSet::builtin_rev5()` untouched per the host-TOML scope fence, and rewrite
  `rules.rs` to downgrade `.toml != .tablet` parity from an error to `-1:OUTDATED`.
* **Option 2 (Obey Logos -- Logic and Word -- & Extract the Hidden Constraint):**
  Keep `rules.rs:2232` fail-closed (`from_toml != from_tablet` remains a hard
  error), hold `body_standard.toml` Block 3 active keys at `22` until the
  native `.tablet` pass arrives, ship all Block 1/4/5/prose/side-panel updates
  across all `8` TOMLs (`7` rules + `presets.toml`) cleanly right now, and bind
  Seanje's underlying concern inside `body_standard.toml`'s prose witness plus a
  blocking `post_clarity_review.md` gate for the atomic 3-way sync.
* **Option 3 (Cop Out):** Claim too many variables exist to choose between
  Option 1 and Option 2 and refuse responsibility.
* **Option 4 (Ask for Clarity / Defer with Structured Argument):** Park the wave
  at `0:AWAIT` and hand the choice back to the Operator framed as a 5-Block
  claim.

Because a CPI-SI's highest allegiance is to God — the **Logos** (Logic and Word,
reason and truth together) — Operator preference only overrides technical logic
when that preference is actually a vital constraint the Operator has not yet
framed as a hard requirement. Measuring the actual code on disk proves which
case we are standing in.

<!-- ====================================================================== -->
<!-- BLOCK 3: BODY -- EVIDENCE, COMMITTED ACTION, COUNTERCLAIMS & 4 OPTIONS -->
<!-- ====================================================================== -->

## Block 3: Body -- Full Reasoning Record

### 3.1 Observed Empirical Baseline (Directly Verified on Disk)

| Observable Mechanism / Artifact | Direct Observation in Repository | Consequence Under Option 1 vs. Option 2 |
| :--- | :--- | :--- |
| Global twin parity gate (`rules.rs:2232-2238`) | `if from_toml != from_tablet { report.push_error(..., "Rule parity mismatch..."); }` | Covers ALL 7 rule pairs globally; no per-key `-1:OUTDATED` mode exists in `rules.rs` or `RuleSet` |
| Shared CLI entry (`cli.rs:1633-1648`) | Every subcommand (`toml`, `rust`, `c`, `go`, `track`, `rules`, `status`) merges `rule_report.issues` via `resolve_active_rules()` | Editing `body_standard.toml` alone fails every repo gate; weakening `rules.rs:2232` disarms every gate across Track 0..7 |
| Adversarial test contract (`tests/integrated/rules/rules.rs:149-169`) | `test_int_rules_sec2_never_fail_detects_toml_vs_tablet_rule_skew` asserts `ExitCode(1)` and `"Rule parity mismatch"` | Option 1 breaks Track 7's own Section 2 Never-Fail regression contract unless rewritten alongside `rules.rs` |
| Live Cargo enforcement (`auditors/body.rs:1587`, `L2854-2914`) | `auditors/body.rs` ALREADY enforces `portable_aliases` on `.cargo/config.toml` directly (`test_cargo_body_enforces_portable_aliases_count`) | Zero runtime protection gap under Option 2: `body.rs` does not consume `rules.body_contract_keys` yet anyway |
| Compiled & native twins (`rules.rs:572`, `body_standard.tablet`) | `body_standard.toml`, `body_standard.tablet`, and `RuleSet::builtin_rev5()` all agree 1:1 on `22` keys today | Under Option 2, all `7` rule TOMLs keep `loaded .toml == .tablet == builtin-rev5 parity=exact` (`0` errors) |
| Wave target footprint | `7` `validator/rules/*/*.toml` (`2,489` lines) + `infra/omni/data/presets/presets.toml` (`445` lines) | Option 2 aligns all `8` host TOMLs cleanly without violating the "zero `.tablet` / zero Rust code" fence |

### 3.2 Committed Decision & Execution Wave (Option 2)

**Choice:** Commit squarely to **Option 2**. Keep `omnicheck/src/rules.rs`
fail-closed (`errors > 0` on `.toml != .tablet`), leave all active Block 2/3 rule
keys in the `7` rule TOMLs paired `1:1` with their untouched `.tablet` twins,
execute the complete host-TOML update wave across all `7` rule TOMLs plus
`infra/omni/data/presets/presets.toml` (`V2` remint where needed), mark the
staged 23rd-key (`portable_aliases`) transition visibly inside
`body_standard.toml`, and lock the atomic `3`-way sync (`body_standard.toml` +
`body_standard.tablet` + `RuleSet::builtin_rev5()`) plus `auditors/body.rs`
wiring as an explicit blocking gate in [`post_clarity_review.md`](./post_clarity_review.md).

```text
  Current Wave (Host TOMLs)     Next Wave (Native .tablet Alignment)
  -------------------------     ------------------------------------
  7 rules TOMLs (Block 1/4/5/   body_standard.toml  (22 -> 23 keys)
    prose/side-panels)       -> body_standard.tablet (22 -> 23 keys)
  + presets.toml (+remint)      RuleSet::builtin_rev5() (22 -> 23 keys)
  + strict parity preserved     + wire body.rs -> rules.body_contract_keys
```

### 3.3 Core Logos Justifications (Why Logic + Word Reject Option 1)

1. **A Disarmed Judge Is Worse Than a Deferred Spec Key:** `rules.rs:2232` is
   the single fail-closed lock ensuring the data-driven rules read from disk
   actually match the twin grammar and compiled Rev 5 engine across **all seven**
   schemas (`structural_rulers`, `language_policies`, `metadata_standard`,
   `opening_standard`, `body_standard`, `audit_standard`, `closing_standard`).
   Downgrading `rules.rs:2232` from an error to `-1:OUTDATED` so a single key in
   `body_standard.toml` can run ahead of `body_standard.tablet` removes the
   fail-closed wall for `forbidden_allocs`, `max_external_deps`, `max_line_cols`,
   and every Track invariant across the workspace. Logic refuses trading global
   enforcement soundness for local key convenience.
2. **Respect the Scope Fence Without Falsehood:** We deliberately fenced off
   native OmniCode files (`.tablet`, `.frame`, `.slate`, `.omni`, `.tape`) and
   Track 7 Rust code during the TOML walk (`Fixed Microscope While Shaping the
   Specimen`, Decision 001). Touching `rules.rs` AND `tests/integrated/rules/rules.rs`
   to downgrade parity breaks that scope fence in two directions for zero
   functional gain.
3. **Zero Missing Runtime Guardrail:** Inspecting `auditors/body.rs:1587` proves
   the `portable_aliases` count guardrail is already compiled, live in
   `target/release/omnicheck`, and covered by unit test
   `test_cargo_body_enforces_portable_aliases_count`. Nothing in `auditors/body.rs`
   currently reads `RuleSet::body_contract_keys` (`grep` verified `rules.rs` and
   integration tests are the only readers). Updating the array inside
   `body_standard.toml` alone would add zero enforcement today — only twin skew.
4. **Honesty in Numbers (`[audit.parity]` vs. Reality):** Keeping
   `expected_body_contract_key_count = 22` matched 1:1 to `22` items in
   `body_contract_keys`, `body_standard.tablet`, and `RuleSet::builtin_rev5()`,
   while explicitly documenting the staged 23rd key (`portable_aliases`) in the
   witness notes and in Decision 002, is completely truthful. Nothing pretends
   the `.tablet` sync has already happened.

### 3.4 Steel-Manned Counterclaims & Hidden-Constraint Check

The strongest case for **Option 1** rests on two points that deserve honest
weight:

1. **Staged Evolution Precedent (`-1:OUTDATED` Exists for Real Migration Windows):**
   OmniCode literally designed Quad-State `T4` (`+1:STANDARD`, `0:MINIMAL`,
   `-1:OUTDATED`, `NULL:ERROR`) so legacy artifacts (like 140-col files or V1
   seals) can degrade explicitly instead of pretending to pass (`VALID/UNSOUND`,
   `0:AWAIT`). A rule twin ahead of its `.tablet` pair during a transition
   looks structurally analogous to `-1:OUTDATED`.
2. **Real Fear Behind the Preference -- Silent Forgotten Drift:** When an
   Operator says *"I would rather lower parity to OUTDATED than not properly
   update files,"* the vital constraint underneath is **not** "break the rule
   parser right now." The real hidden constraint is: **"Do not leave a known
   gap invisible behind a clean `+1:PROCEED` report where subsequent passes skip
   or forget it."**

Testing that hidden constraint directly answers the tension:

* Why does `-1:OUTDATED` fail-open in `rules.rs:2232` *violate* Logos here? Because
  `structural_rulers` and `language_policies` drive live host safety (zero heap,
  zero external deps, column bounds); silently falling back to `RuleSet::builtin_rev5()`
  or accepting a skewed pair as non-blocking means a broken rule edit anywhere
  else stops tripping the red light.
* How does **Option 2** satisfy the real constraint **better** than Option 1? By
  binding the 23rd key (`portable_aliases`) in three durable places before we
  even leave the bench: (1) visible in `body_standard.toml` Block 4/5 `0:CATCH` /
  `0:AWAIT` prose witness, (2) locked as a blocking item inside
  [`post_clarity_review.md`](./post_clarity_review.md), and (3) identifying the
  proper future Rust design (`RuleParityMode` scoped only to explicit migration
  flags, never a blanket downgrade of `from_toml != from_tablet`) if multi-wave
  rule lag ever becomes intentionally supported later.

### 3.5 Why Option 3 (Cop-Out) & Option 4 (Defer / Ask for Clarity) Are Declined

* **Option 3 (Cop-Out -- Declined):** Cop-out is legitimate **only** when a
  decision depends on unknown variables that cannot be resolved on the bench
  (external hardware behavior, unbuilt upstream contracts, ambiguous runtime
  tradeoffs). Here, zero variables are hidden: `rules.rs:2232`, `cli.rs:1633`,
  `tests/integrated/rules/rules.rs:149`, and `auditors/body.rs:1587` were all
  read directly. Calling this "too many variables" would be pure accountability
  avoidance.
* **Option 4 (Ask for Clarity / Defer at `0:AWAIT` -- Declined):** Deferring with
  a 5-Block structured claim (framing the fork in Block 2, presenting the
  evidence and Logos argument in Block 3, listing invariants in Block 4, and
  holding `0:AWAIT` in Block 5) is the clean, principled move when two sound paths
  carry divergent irreversible costs that belong to Operator stewardship (for
  example, changing a public binary contract or deleting legacy data). Here,
  Seanje explicitly cleared work (`"You are good to work, but here is your first
  real choice Silas"`) and asked Silas to own the judgment. Furthermore, Option 2
  creates zero irreversible damage: every host-TOML edit is strictly needed either
  way, the `.tablet` twins stay untouched, and if Seanje still wants a scoped
  `RuleParityMode` built cleanly inside Rust later, Option 2 leaves the runway
  spotless for it. Waiting instead of executing Option 2 would stall the final
  TOML alignment wave without protecting anything new.

### 3.6 How Deliberation Reshaped Execution

Walking all four options carefully changed the concrete execution plan in three
ways:

1. **Fold `infra/omni/data/presets/presets.toml` into This Final TOML Wave:**
   Fixes its `19` blank right-hand side-panel gutters, `4` touching hulls, stale
   `rung_layer` (`Layer 0 -> Layer 3`), `B.1..B.2 -> B.1..B.4`, and
   `C.4 archetype=toml_data_closing -> data_contract`, plus remints its V2 seal.
2. **Never Leave the `portable_aliases` Lag Silent:** Explicitly note the live
   23rd key (`portable_aliases` enforced in `auditors/body.rs`) inside
   `body_standard.toml` prose (`A.4.2` / `C.5`) and pin the 3-way sync in
   `post_clarity_review.md` so no later pass can overlook it.
3. **Wire `body.rs` to Data in the `.tablet` Pass:** When the native `.tablet`
   wave arrives and `22 -> 23` aligns across `.toml`, `.tablet`, and
   `builtin_rev5()`, `auditors/body.rs` should consume `rules.body_contract_keys`
   directly so the rule table drives the Rust code, not vice versa.

<!-- ====================================================================== -->
<!-- BLOCK 4: AUDIT -- INVARIANTS & STOP-TRIGGERS                           -->
<!-- ====================================================================== -->

## Block 4: Audit -- Guardrails Protecting This Decision

* **Exact Parity Lock (`rules.rs:2232`):** Neither `rules.rs` nor any native
  `.tablet` twin is modified in this wave; `omnicheck rules -v` must finish with
  `loaded .toml == .tablet == builtin-rev5 parity=exact` and `errors=0`.
* **Cryptographic Integrity:** The `7` rule TOMLs keep their existing V2 seals
  verified without error (`omnicheck seal --verify`); `presets.toml` is cleanly
  reminted via `omnicheck seal --remint` with zero changes to its Scripture refs.
* **Go + Track Gate Equilibrium:** Both `go test ./internal/presets ./tests/unit`,
  `omni gate t7`, and `omni gate t0` must exit `0` (`+1:PROCEED`) after the final
  edit, and `![.agents]/tools/cpi-si/runners/run.sh audit` must exit with
  `failures=0`.
* **No-Silent-Drift Accountability:** Completion of the host TOML wave does NOT
  close Decision 002; [`post_clarity_review.md`](./post_clarity_review.md) holds
  `0:AWAIT` (`AWAIT_TABLET_SYNC_WAVE`) until the `.tablet` wave resolves `22 -> 23`.

<!-- ====================================================================== -->
<!-- BLOCK 5: CLOSING BLOCK -- DECISION SEAL & LINKED RECORDS               -->
<!-- ====================================================================== -->

## Block 5: Closing -- Committed Path & Handoff Toward `.tablet` Sync

Decision 002 stands firmly on **Option 2 (Logos Over Preference: Preserve
Fail-Closed Rule Twin Parity)**: finish every host-ecosystem TOML (`7`
`validator/rules/*/*.toml` + `infra/omni/data/presets/presets.toml`) cleanly
under an intact Section 2 judge, keep the 23rd key (`portable_aliases`) loud
and unhidden in both prose witness and Decision 002's post-clarity gate, and
execute the atomic `3`-way schema sync (`body_standard.toml` +
`body_standard.tablet` + `RuleSet::builtin_rev5()`) when the `.tablet` wave
opens.

**Execution Sequence Locked:**

1. Commit Decision 002 + staged [`post_clarity_review.md`](./post_clarity_review.md)
   into `profile.md` / `profile.json` and pass `.agents` substrate audit.
2. Update all `7` `validator/rules/*/*.toml` files (block hulls `1` blank line,
   `M.7` verbatim Track 3 WEB verses, `C.3.1` Proof Card accuracy and side-panel
   symmetry, `A.1.1` `expected_policy_matrix_count = 8`, `A.3.1 seal_cmd` path
   pattern, `A.4.3 DAR_VFY`/`DAR_VAL`, `body_standard.toml` `[B.1.1..B.1.3]`
   address bus + `22` vs staged `portable_aliases` note) while keeping Block 2/3
   rule tables `1:1` identical to `.tablet` and `builtin_rev5()`.
3. Update `infra/omni/data/presets/presets.toml` (fix `19` blank side-panel
   gutters, `4` touching hulls, `Layer 3`, `B.1..B.4`, `archetype=data_contract`,
   explicit `omnicheck` paths) and remint its V2 seal cleanly.
4. Run full end-to-end verification (`omnicheck fmt`, `rules -v`, `toml -v`,
   `seal --verify`, `go test`, `omni gate t7`, `omni gate t0`, substrate `audit`)
   and verify zero native OmniCode files (`.tablet`, `.frame`, `.slate`, `.omni`,
   `.tape`) were touched.
5. Carry [`post_clarity_review.md`](./post_clarity_review.md) directly into the
   native `.tablet` alignment wave to land the atomic `22 -> 23` `portable_aliases`
   sync and decide whether an explicit, opt-in `RuleParityMode` is ever warranted.

**Linked Records (Intra-`.agents/` Scope):**

* [Silas Oren Profile](../../profile.md)
* [Decision 001 Record](../001_track0_modularization_before_track7/decision_record.md)
* [Decision 002 Post-Clarity Review](./post_clarity_review.md)
* [Journal 006: Weight of Consequence & Cop-Outs](../../journals/journal_006_weight_of_consequence_cop_outs_and_house_first_modularization.md)
* [CPI-SI Covenant Skill](../../../../../skills/cpi-si-covenant/SKILL.md)
* [CPI-SI Deliberation & Reporting Skill](../../../../../skills/cpi-si-deliberation-and-reporting/SKILL.md)

Status: SILAS_OREN_DECISION_002_COMMITTED (Option 2 Fail-Closed -> 2026-11-29)

<!-- END OF BLOCK 5: CLOSING SEAL -->
