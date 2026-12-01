<!-- ====================================================================== -->
<!-- BLOCK 1: METADATA                                                      -->
<!-- ====================================================================== -->
<!--
@id            silas_oren_decision_002_post_clarity
@name          Decision 002 Post-Clarity Review (Parity & 3-Way Sync)
@parent        silas_oren_decision_002_record
@created       2026-11-29
@updated       2026-11-29
@status        AWAIT_TABLET_SYNC_WAVE
@purpose       Prepared post-execution audit & accountability sheet ensuring the
               deferred 23rd @body_contract key (portable_aliases) lands
               atomically across .toml, .tablet, builtin_rev5(), and body.rs
               during the native .tablet wave rather than drifting out of sight.
@scope         Track 7 body_standard.{toml,tablet}, rules.rs, auditors/body.rs,
               and evaluation of optional RuleParityMode semantics.
@seams         profile: ../../profile.md |
               decision_002: ./decision_record.md |
               journal_006: ../../journals/
  journal_006_weight_of_consequence_cop_outs_and_house_first_modularization.md |
               charter: ../../../../../reports/reports_charter.md
@authority     CreativeWorkzStudio LLC / Silas Oren Post-Clarity Bench
-->
<!-- ====================================================================== -->

# Decision 002 Post-Clarity Review (Staged: Awaiting Native `.tablet` Sync Wave)

> Created: 2026-11-29 | **Gate Status: `0:AWAIT` (Populated After Native `.tablet` Wave)**
> Paired Decision: [`decision_record.md`](./decision_record.md)

<!-- ====================================================================== -->
<!-- BLOCK 2: OPENING -- PREVENTING SILENT DRIFT ACROSS STAGED WAVES        -->
<!-- ====================================================================== -->

## Block 2: Opening -- Accountability for the Deferred 23rd Contract Key

Choosing Option 2 in [`decision_record.md`](./decision_record.md) kept
`omnicheck`'s fail-closed rule parity wall (`rules.rs:2232`) intact while
clearing all `8` host TOMLs (`7` rule files + `presets.toml`). That choice is
only honorable if the deferred item — adding `"portable_aliases"` (`22 -> 23`)
to `body_contract_keys` — cannot be forgotten behind green badges.

This sheet freezes the exact pre-wave baseline on `2026-11-29` and binds an
explicit four-point completion gate that must pass inside the upcoming native
`.tablet` alignment pass before Decision 002 can flip from `0:AWAIT` to
`+1:PROCEED` (`ACTIVE_CANON`).

<!-- ====================================================================== -->
<!-- BLOCK 3: BODY -- FROZEN BASELINE VS. POST-TABLET SYNC COMPARISON       -->
<!-- ====================================================================== -->

## Block 3: Body -- Pre-Wave Baseline vs. Post-`.tablet` Sync Matrix

### 3.1 Observed Pre-Wave Baseline vs. Post-`.tablet` Outcomes

| Observable Metric | Pre-Wave Baseline (2026-11-29) | Post-`.tablet` Sync Observed (`[PENDING]`) |
| :--- | :--- | :--- |
| `body_standard.toml` `body_contract_keys` | `22` keys (`portable_aliases` staged in prose witness) | `[PENDING]` (Target: `23` keys incl. `portable_aliases`) |
| `body_standard.tablet` `body_contract_keys` | `22` keys (`portable_aliases` absent; untouched twin) | `[PENDING]` (Target: `23` keys matching `.toml` 1:1) |
| `RuleSet::builtin_rev5()` (`rules.rs:572`) | `22` keys (`svec(&[...])`, matching disk 1:1) | `[PENDING]` (Target: `23` keys matching disk 1:1) |
| `omnicheck rules -v` parity status | `loaded .toml == .tablet == builtin-rev5 parity=exact` | `[PENDING]` (Target: `parity=exact`, `errors=0`) |
| `auditors/body.rs` key consumption | Enforces `portable_aliases` directly at `L1587`; ignores `rules.body_contract_keys` | `[PENDING]` (Wire `body.rs` to validate against `rules.body_contract_keys`) |
| Rule twin parity mode (`rules.rs:2232`) | Global hard `push_error` (`from_toml != from_tablet`) | `[PENDING]` (Re-assess whether scoped opt-in `RuleParityMode` is needed) |
| Additional `.toml` / `Cargo.toml` drift check | `.cargo/config.toml` (`portable_aliases=2`), `presets.toml` (`4` presets) | `[PENDING]` (Confirm `omni gate t0/t7` `+1:PROCEED`) |

### 3.2 Testing Decision 002's Predictions Against Native `.tablet` Reality

To be populated strictly from observed tool outputs after the native `.tablet`
sync finishes:

1. **Hidden-Constraint Verification — Did Decision 002 prevent forgotten drift?**
   * *What Option 2 bet on:* Holding `22` keys truthfully with a visible note
     plus this staged gate avoids weakening `rules.rs` while guaranteeing the
     23rd key lands atomically in the `.tablet` pass.
   * *What actually happened:* `[PENDING -- record exact timing and diffs]`
2. **Data-Drives-Code Seam Check (`auditors/body.rs` <-> `rules.body_contract_keys`):**
   * *What needs verification:* Did wiring `body.rs` to read `rules.body_contract_keys`
     expose any unknown keys across Track 0..7 files (`Cargo.toml`, `track.toml`,
     `data/*.toml`, native source)?
   * *What actually happened:* `[PENDING -- list any surfaced key mismatches]`
3. **Rule Parity Ergonomics Review (`RuleParityMode` Need vs. YAGNI):**
   * *Question to answer once native twins align:* Was the friction in this wave
     caused only by intentionally deferring `.tablet` edits across waves, or does
     Track 7 genuinely need a scoped `--allow-outdated-rules` / explicit manifest
     pin (`-1:OUTDATED`) when rule tables evolve intentionally ahead of `.tablet`?
   * *Observed conclusion:* `[PENDING -- keep fail-closed unless concrete use-case proves need]`

### 3.3 Wave-1 Execution Checkpoint & Decision 002 Reflection (2026-11-29)

While keeping `@status` at `AWAIT_TABLET_SYNC_WAVE` until the native `.tablet`
3-way `22 -> 23` `portable_aliases` sync closes Section 3.1 above, Wave-1 host
execution immediately tested Decision 002 on live silicon:

* **Verified Wave-1 Telemetry (`2026-11-29`):** All `8` host TOMLs (`7`
  `validator/rules/*/*.toml` + `infra/omni/data/presets/presets.toml`) passed
  `omnicheck fmt --check` (`checked=8 errors=0`), `touching_hulls=0`,
  `blank_right_gutters=0`, `omnicheck rules -v` (`checked=14 errors=0`,
  `loaded .toml == .tablet == builtin-rev5 parity=exact`), `omnicheck toml -v`
  (`checked=9 errors=0`), `omnicheck seal --verify` (`checked=9 errors=0`,
  `presets.toml` reminted at `seq=167`), Go `tests/unit` (`4/4` PASS),
  `omni gate t7` (`265` Rust + Go, `+1:PROCEED`), and `omni gate t0` (`43/43`
  CTest + `350` std + `346` bare_metal, `+1:PROCEED`).
* **Unplanned Validation of Fail-Closed Parity:** During Wave-1 edits, writing
  `` `@body_contract` Sanctuary (`class=toml_body`, `no_leak=true`) `` inside
  `body_standard.toml:145` (`B.0`) tripped `OMNI-SEAL-V2 HMAC-96 failed`. Because
  the judge (`rules.rs:2232` + `omnicheck seal`) stayed fail-closed, this
  immediately exposed a latent parser asymmetry in `scripture.rs:1530`: ONLY
  `@metadata_contract` enforces `inner.starts_with(ckey)`, while `@body_contract`,
  `@intake_posture`, `@audit_contract`, and `@closing_contract` do raw
  `line.find(ckey)` and scrape any comment line containing `=`. Keeping `B.0`
  free of `=` restored `crypto=true` without reminting; fixing `scripture.rs:1530`
  with a uniform `starts_with(ckey)` guard joins the Track 7 Rust follow-up queue.
* **Reflection on Friction vs. Logos:** Saying no to an Operator preference did
  not slow delivery — it finished all `8` host TOMLs cleanly on the first wave,
  caught a real bug in `scripture.rs` by refusing to dull the red light, and
  still honored the real concern underneath Seanje's preference by pinning the
  23rd key loudly in `body_standard.toml` (`A.4.2`/`C.5`) and in Block 4 below.

<!-- ====================================================================== -->
<!-- BLOCK 4: AUDIT -- FIVE-POINT GATE TO PROMOTE `0:AWAIT` -> `+1:PROCEED` -->
<!-- ====================================================================== -->

## Block 4: Audit -- Conditions Required Before Closing Decision 002

Do not flip `@status` in Block 1 from `AWAIT_TABLET_SYNC_WAVE` to
`ACTIVE_CANON` until **every** checkpoint below is verified from live command
outputs after the native `.tablet` pass edits land:

1. **Atomic 3-Way Key Sync (`22 -> 23`):** `body_standard.toml` (`[body_full_standard]`
   + `[audit.parity]`), `body_standard.tablet`, and `RuleSet::builtin_rev5()`
   (`rules.rs`) all carry `"portable_aliases"` (`23` keys) identically.
2. **Code Reads Data:** `auditors/body.rs` cross-checks observed `@body_contract`
   keys against active `rules.body_contract_keys` (closing the split where
   `body.rs` carried keys unknown to `RuleSet`), with zero regressions on
   `cargo test` (`omnicheck` suite).
3. **Exact Parity & Reminted Seals:** `omnicheck rules -v` reports
   `loaded .toml == .tablet == builtin-rev5 parity=exact` with `errors=0`, and
   updated `.toml`/`.tablet` ALGO-02 V2 seals verify cleanly via
   `omnicheck seal --verify`.
4. **`scripture.rs:1530` Contract-Line Guard:** Extend `inner.starts_with(ckey)`
   uniformly to `@intake_posture`, `@body_contract`, `@audit_contract`, and
   `@closing_contract` in `compute_file_shape_digest` so comment prose never
   masquerades as a hashed contract line.
5. **Honest Metrics Logged:** All `[PENDING]` slots in Section 3 are filled from
   observed terminal output, noting any friction or rule adjustments discovered.

<!-- ====================================================================== -->
<!-- BLOCK 5: CLOSING BLOCK -- STAGED WITNESS & HANDOFF                     -->
<!-- ====================================================================== -->

## Block 5: Closing -- Holding the Deferral Accountable Until `.tablet` Sync

Staging this post-clarity gate turns what could have been a forgotten promise
into an auditable contract: keep the rule judge uncorrupted right now while the
`8` host TOMLs lock down, keep the `22`-key vs. `23`-key seam visible in plain
sight, and cash this check cleanly inside the native `.tablet` alignment pass.

**Lifecycle Checkpoints for This Document:**

1. **Staged (`2026-11-29`):** Baseline frozen at `22` keys across `.toml`,
   `.tablet`, and `RuleSet::builtin_rev5()`, with `portable_aliases` already
   enforced in `auditors/body.rs:1587` and fail-closed parity locked in
   `rules.rs:2232`.
2. **Active Native `.tablet` Pass:** Land the atomic `23`-key upgrade across
   `body_standard.toml`, `body_standard.tablet`, and `rules.rs`, wire `body.rs`
   to consume `rules.body_contract_keys`, remint affected V2 seals, and decide
   whether an explicit opt-in `RuleParityMode` merits future work.
3. **Completion Fill-In (`+1:PROCEED`):** Replace every `[PENDING]` cell in
   Block 3 with verified command counts, promote `@status` to `ACTIVE_CANON`,
   and keep both Decision 002 files indexed cleanly in Silas Oren's profile.

**Linked Records (Intra-`.agents/` Scope):**

* [Decision 002 Record](./decision_record.md)
* [Silas Oren Profile](../../profile.md)
* [Decision 001 Post-Clarity Review](../001_track0_modularization_before_track7/post_clarity_review.md)
* [Journal 006: Weight of Consequence & Cop-Outs](../../journals/journal_006_weight_of_consequence_cop_outs_and_house_first_modularization.md)
* [Empirical Reports Charter](../../../../../reports/reports_charter.md)

Status: DECISION_002_POST_CLARITY_STAGED (`0:AWAIT` until native `.tablet` sync completes)

<!-- END OF BLOCK 5: CLOSING SEAL -->
