<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Identity, Charter, Registry Index & Compartment Boundaries )
================================================================================
-->

# CPI-SI Living Algorithms Registry

@title         CPI-SI Living Algorithms & Empirical Search Registry
@subtitle      Tunable Analytical Procedures for Provenance Excavation & Code Shaping
@document_id   OMNI-ALGO-000
@version       0.2.0-dev
@interface_rev Rev 5
@created       2026-11-21
@updated       2026-12-22
@author        CreativeWorkzStudio LLC / ProfessorSeanEX (Seanje Lenox-Wise) & Silas Oren
@status        CANONICAL | Tunable CPI-SI Living Algorithm Index (Rev 5)
@audience      Dual Audience — Operator Research Log & Reproducible Procedure Registry

---

## 1. Purpose of `.agents/algorithms/`

The `.agents/algorithms/` compartment holds **living, tunable procedural algorithms**
that complement static chronicles (`lineage/`), architectural plans (`plans/`),
verified reports (`reports/`), and binary audit runners (`tools/`).

Unlike one-off scratch scripts, every entry here obeys three rules:

1. **Measurable Inputs & Outputs:** Every run records concrete parameters,
   pruning fences, counts, and empirical timing or yield telemetry.
2. **Explicit Tuning Levers:** Weights, decay curves, and selection thresholds
   stay exposed in tables so future iterations can tune rather than rewrite.
3. **Quarantine & Read-Only Safety:** Any external archive traversal enforces
   the same hard exclusion list documented in [`../lineage/lineage_quarry_guide.md`](../lineage/lineage_quarry_guide.md).

<!--
================================================================================
BLOCK 2: COMPARTMENT BOUNDARY & ARCHITECTURE DIAGRAM
================================================================================
-->

## 2. How `algorithms/` Fits Into the Portable Cognitive BIOS

```text
  [.agents/lineage/]          [.agents/algorithms/]         [.agents/tools/cpi-si/]
   What Was Found      <--->   How We Survey & Tune  <--->   Deterministic Go Gates
   (chronicles, dives)         (weights, decay, logs)        (audit, preflight, bench)
         |                             |                               |
         +-----------------------------+-------------------------------+
                                       v
                [omnicode/<TRACK 0..7> & docs/ Production Craft]
```

### Boundaries vs. Peer Compartments

| Compartment | What Lives There | What Stays Out |
| :--- | :--- | :--- |
| **`algorithms/`** | Tunable multi-step procedures, scoring formulas & tuning logs | Compiled binaries, secret paths, unverified guesses |
| **`lineage/`** | Dated primary-source dives, truth proofs & narrative timelines | Runtime tooling code or mutable experiment scratch |
| **`skills/`** | Behavioral operational compasses (`SKILL.md`) | Python helper scripts or empirical data dumps |
| **`scratchpads/`** | Working writing bench (`active/`) & milestone `report_outs/` | Durable mathematical procedures needed across sessions |

<!--
================================================================================
BLOCK 3: ACTIVE ALGORITHM REGISTRY
================================================================================
-->

## 3. Active Registry

| ID | File | Domain | Current Calibration Baseline | Status |
| :--- | :--- | :--- | :--- | :--- |
| `ALGO-01` | [`01_nth_depth_quarry_survey_algorithm.md`](01_nth_depth_quarry_survey_algorithm.md) | Pruned `N`-depth archive census & weighted provenance ranking | `D_max = 22`, `39,567` dirs, `708,576` files (`Project` drive `2026-11-21`) | `TUNING_BASELINE_V1` |
| `ALGO-02` | [`02_scripture_dual_witness_hash_ledger_algorithm.md`](02_scripture_dual_witness_hash_ledger_algorithm.md) | 3-regime KJV/WEB combinator, V2.1 HKDF-Tuple cipher, formal proofs & grounding | `15.04T` Depth-1 + `13` `243..255` cross-locks, Theorems 1..6, `BM25`+`PMI` | `V2.1_HKDF_COMBINATOR` |

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES & INVARIANTS BLOCK
================================================================================
-->

## 4. Verification & Calibration Laws

1. Every recorded count, max depth (`D_max`), extension total, and file path inside an
   algorithm document must originate from a verified tool run — never extrapolated.
2. All Markdown diagrams stay pure 7-bit ASCII; all HTML comment blocks fit `<= 80`
   columns; all Markdown links resolve strictly inside `.agents/`.
3. Every change to this folder must keep `.agents/tools/cpi-si/runners/run.sh audit`
   at `failures=0` before cross-repository mirror sync.

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( Cross-References, Active Tuning Queue & Closing Seal )
================================================================================
-->

## 5. Active Transition Reel & Closing Seal

### PLAY — Current Compartment State

1. **First Living Algorithm Landed:** `ALGO-01` captures the 22-depth `Project` drive
   census and the weighted retrieval model developed alongside the Track 0 modular
   orchestrator header work on `2026-11-21`.
2. **Registered With Go Auditor:** `.agents/tools/cpi-si/substrate/audit.go` includes
   `algorithms/` as a durable Rev-5 audited BIOS compartment requiring `>= 20` non-empty
   Block 5 lines.
3. **Ready for Iterative Tuning:** Every subsequent deep dive logs its parameter tweaks
   and signal-to-noise yield inside `ALGO-01` Section 6 ("Tuning Ledger").

### PROJECT — Next Tuning Iterations

1. Calibrate vendored-hub damping against `Bereshit/millenniumos/tools/` (`41,204`
   files at `d >= 15`) versus architectural header hubs (`d = 3..11`).
2. Compare `.omni` / `.omnicode` / `.omnicog` / `.logos` co-occurrence yield against
   `.adoc` lexicon yield across `THE_GAME/` and `Bereshit/word/`.
3. Fold future CMake/bedrock structural pattern finders into `ALGO-02` only after
   `ALGO-01` completes two tuning passes.

### RECORD — Companion Anchors

* Primary Algorithm Specifications: [`01_nth_depth_quarry_survey_algorithm.md`](01_nth_depth_quarry_survey_algorithm.md), [`02_scripture_dual_witness_hash_ledger_algorithm.md`](02_scripture_dual_witness_hash_ledger_algorithm.md)
* Substrate Root Index: [`../README.md`](../README.md)
* Active Provenance Quarry Charter: [`../lineage/lineage_quarry_guide.md`](../lineage/lineage_quarry_guide.md)
* Latest Excavation Dive: [`../lineage/dives/dive_02_22depth_shapes_vellum_and_orchestrator_headers.md`](../lineage/dives/dive_02_22depth_shapes_vellum_and_orchestrator_headers.md)
* Substrate Go Auditor: [`../tools/cpi-si/substrate/audit.go`](../tools/cpi-si/substrate/audit.go)

### COMMIT — Closing Seal

* **Compartment Rule:** Measure before ranking, tune with recorded runs, and keep every
  excluded quarantine branch sealed.
* **Status:** `ALGORITHMS_COMPARTMENT_ACTIVE_REV5 (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
