<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Identity, Problem Statement, Calibration Corpus & Hard Quarantines )
================================================================================
-->

# ALGO-01: Nth-Depth Quarantine-Pruned Quarry Survey & Weighted Ranker

@title         Nth-Depth Quarry Survey & Weighted Multi-Axis Retrieval Algorithm
@subtitle      Privacy-Pruned Recursive Census + Signal-Weighted Search Across Deep Archives
@algorithm_id  ALGO-01
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-21
@updated       2026-11-21
@author        CreativeWorkzStudio LLC / ProfessorSeanEX (Seanje Lenox-Wise) & Silas Oren
@status        TUNING_BASELINE_V1 | Calibrated on Project Drive D_max=22 (2026-11-21)
@audience      Dual Audience — Intuitive Workshop Explanation & Tunable Formal Specification

---

## 1. Why This Algorithm Exists

Multi-year creative archives accumulate **deep strata** (`D_max = 22` on `/run/media/professorseanex/Project`,
spanning `39,567` directories and `708,576` regular files after privacy/VCS pruning).
Blind shallow globs miss genuine design jewels at `d = 6..11`, while naive full-tree
`grep` stalls inside huge vendored subtrees such as `Bereshit/millenniumos/tools`
(`41,204` files clustering at `d >= 15`).

**Core Goal:** Survey the full topological depth first with hard quarantine fences, then
score candidate files along four orthogonal axes so high-signal primary sources float
immediately to the top — and expose every weight so each session sharpens the filter.

<!--
================================================================================
BLOCK 2: ARCHITECTURAL PIPELINE & EMPIRICAL CENSUS BASELINE
================================================================================
-->

## 2. Pipeline Architecture & Verified `D_max = 22` Census Baseline

```text
  [Target Archive Root (RO)]
             |
             v  (Step 1: Prune Quarantine + Build/VCS Noise Before Descent)
  [Pruned N-Depth Tree Walk] ---> [Exact Branch + Depth + Extension Histograms]
             |
             v  (Step 2: Score Non-Vendored Candidates Across 4 Weighted Axes)
  S(p) = w_ext * E(ext) * D(d, path) * [w_term * T(name, p) + w_era * R(era) + w_pair * P(p)]
             |
             v  (Step 3: Read-Only Verification + Log Empirical Tweaks in Ledger)
  [dives/dive_XX.md] <----------> [ALGO-01 Section 6: Tuning Ledger]
```

### Verified Pruned Census Baseline (`2026-11-21`)

* **Verified Scale:** `D_max = 22` | `39,567` directories | `708,576` files.

| Top-Level Branch on `Project` | Verified Files | Max Depth | Primary Signal Role |
| :--- | :---: | :---: | :--- |
| `Everything/Bereshit/` | `293,031` | `22` | `libtrit`, `MillenniumOS`, `word/` seeds, `.omni`/`omnifold` *(contains `tools/` hub `41,204` files at `d >= 15`)* |
| `Everything/Iteration of Project Nova Dawn/` | `192,395` | `15` | Multi-generation Nova Dawn IDE, CWS/OS & CPI-SI precursors |
| `Everything/CreativeWorkzStudio_LLC/` | `132,193` | `17` | Studio-wide specs, engines & shared creative architecture |
| `Everything/cpisiModel/` | `66,020` | `15` | `THE_GAME/`, `BASICS/SHAPES/`, `Sovereign Vellum`, `millennium/docs/` |
| `Everything/claude-global-archived/` | `11,202` | `12` | Historical operator reflections (`orchestrator-pattern`, `structure-side-shapes`) |
| `Everything/Cornerstone/` | `5,897` | `10` | Cornerstone engine modular headers (`orchestrator.mgr.h`, `hal.h`, `types.h`) |
| `Everything/CWS-backup-2025-12-06/` | `4,852` | `13` | Midpoint December 2025 backup snapshot |
| `Everything/Tenebris_and_Lux/` | `310` | `8` | Archived RPG lineage snapshot |
| `The Master Dissertation and Live Research/00 - Root/` | `160` | `6` | Active philosophical/CPI-SI thesis corpus |
| `Everything/The Void [Everything]/` | `53` | `8` | Exploratory void/origin notes |
| `Learning_to_program/` / `cpisiModel_real/` / `bin/` / root guide | `5` total | `2..3` | `2` / `1` / `1` / `1` (`LINUX-FRESH-INSTALL-GUIDE.md`) |

### Custom Extension Histogram Across All 22 Depths (`2026-11-21`)

* `.health`: `10,419` | `.adoc`: `1,015` | `.s`: `371` | `.omni`: `298` | `.inc`: `192` | `.asm`: `148`
* `.lean`: `35` | `.jl`: `30` | `.omnicode`: `28` | `.omnicog`: `27` | `.ofd`: `21` | `.wl`: `13`
* `.logos`: `12` | `.gen`: `4` | `.rev`: `2`

<!--
================================================================================
BLOCK 3: FORMAL SPECIFICATION & FOUR TUNING LEVERS
================================================================================
-->

## 3. Formal Two-Pass Procedure

### Pass A — Quarantine-First Pruned Walk

1. Reject before `readdir()` / stat traversal on any path segment matching:
   `removal/`, `secrets/`, `Letter of Explaination*`, `USER_INFORMATION.json`, `11 - Delete/`
   plus mechanical noise dirs (`.git/`, `node_modules/`, `target/` when excluded by sweep).
2. Track per-node `(depth d, dir_count, file_count, ext_counts[])` without ever opening
   quarantined paths or writing timestamps/files on the mounted medium.
3. Flag any directory whose subtree contributes `> 5%` of total files at `d >= 15` as a
   **Vendored Noise Hub Candidate** (e.g., `Bereshit/millenniumos/tools/` with `41,204`
   files at `d >= 15`).

### Pass B — Weighted Multi-Axis Ranking `S(p)`

```text
  S(p) = w_ext * E(ext(p)) * D(depth(p), p)
       * [ w_term * T(query, p) + w_era * R(era(p)) + w_pair * P(siblings(p)) ]
```

Where:

* **`E(ext)` (Extension Authority):** Elevates sovereign primary formats (`.omni`, `.omnicode`,
  `.omnicog`, `.logos`, `.adoc`, `.h`, `.inc`, `.s`, `.asm`, `.lean`) over generic build logs.
* **`D(d, p)` (Depth-Bell & Hub Damper):** Peaking on architectural design depths (`d = 3..11`),
  and applying multiplicative attenuation `gamma_vendor << 1` whenever `p` sits beneath a
  flagged `d >= 15` vendored/third-party hub unless the query explicitly names vendored tooling.
* **`T(query, p)` (Lexical + Phonetic/Root Match):** Weights exact identifier hits
  (`orchestrator`, `vellum`, `vault`, `shapes`, `trit`, `omnifold`) in filename + path segments
  higher than prose body coincidence.
* **`P(siblings)` (Companion Pairing Boost):** Boosts `.h` files that have sibling module docs,
  `.omni` files paired with grammars (`omnifold.tmLanguage.json`) or format maps, and `2D/3D`
  shape pairs (`BASICS/SHAPES` + `Sovereign Vellum`).

## 4. Four Tunable Knobs (What We Adjust Between Sessions)

| Knob | Baseline Setting (`Run 001`) | Over-Triggers When... | Under-Triggers When... |
| :--- | :--- | :--- | :--- |
| **`L1: gamma_vendor`** | `0.05` on `d >= 15` flagged hubs (`tools/`) | Missing EDK2/OpenSSL build shim clues | Vendored headers flood `.h` search results |
| **`L2: D(d)` bell band** | Peak `[3..11]`, soft tail `[12..14]` | Genuine user code lives at `d = 12..14` | Nested SDK trees (`millennium/sdk`) drown shallow roots |
| **`L3: E(ext)` cohort weights** | `.omni/.omnicode/.logos/.adoc/.h` high | Query targets assembly/Lean (`s/asm/lean`) | Generic `.txt`/`.log` noise outweighs primary source |
| **`L4: P(siblings)` boost** | `+0.35` when twin doc/grammar exists nearby | Searching lone one-off experiment fragments | Header + companion `.omni`/`.adoc` must surface together |

<!--
================================================================================
BLOCK 4: AUDIT INVARIANTS & TUNING LEDGER
================================================================================
-->

## 5. Safety & Calibration Verification

1. **Zero-Write Guarantee:** Never open `Project` paths for write, never strip quarantine
   exclusions to raise recall, and never infer missing directory counts from partial reads.
2. **Evidence Binding:** Any promoted finding enters [`../lineage/dives/`](../lineage/dives/dive_02_22depth_shapes_vellum_and_orchestrator_headers.md)
   only after direct `read_file` verification of every cited line.

## 6. Tuning Ledger

| Run ID | Date | Target Question | Key Adjustment Applied | Measured Outcome / Lesson |
| :--- | :--- | :--- | :--- | :--- |
| `RUN-001` | `2026-11-21` | Shape/Z-axis + modular `.h` + `.omni` lineage survey across full depth | Initial `D_max=22` census + vendored-hub identification (`Bereshit/millenniumos/tools`: `41,204` at `d >= 15`) + co-ranking `BASICS/SHAPES`, `Sovereign Vellum`, `Cornerstone/orchestrator.mgr.h`, `trit.h`/`kernel.h`, and `interface.omni` | Surfaced the exact `Square/Triangle/Circle + Z` geometry and split-guard orchestrator lesson (`kernel.h` vs `trit.h`), proving `gamma_vendor` prevents `41k` vendored headers from drowning core architecture |

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( Cross-References, Next Tuning Targets & Closing Seal )
================================================================================
-->

## 7. Active Transition Reel & Closing Seal

### PLAY — Baseline Locked

1. **Full 22-Depth Map Recorded:** `ALGO-01` now anchors the `2026-11-21` census (`39,567`
   dirs, `708,576` files, `D_max = 22`) and fifteen verified custom extension totals.
2. **Four Explicit Tuning Levers Live:** `gamma_vendor`, `D(d)` depth-bell, `E(ext)`
   cohorts, and `P(siblings)` are documented and ready for empirical adjustment in `RUN-002`.
3. **Proven Immediately Useful:** `RUN-001` directly guided Stage 2–4 upgrades in
   OmniCode Track 0 (`bedrock.h`, `scan.h`, `Z`-axis relief, and shape-formatted `.omni`/`.tape`).

### PROJECT — Upcoming `RUN-002` Experiments

1. Measure true signal density at `d = 12..14` inside `Iteration of Project Nova Dawn/` and
   `CreativeWorkzStudio_LLC/` to verify whether `L2` tail should shift from `11` to `13`.
2. Benchmark `.omnicode` / `.omnicog` / `.logos` file retrieval precision when paired with
   Track 1–3 keyword/grammar convergence checks.
3. Add structural AST/5-Block header signature terms once `omnicheck` expands to parse
   Z-relief cues across `.omni`, `.tape`, `.slate`, `.frame`, and `.tablet`.

### RECORD — Companion Anchors

* Algorithm Registry Home: [`README.md`](README.md)
* Dive-02 Evidence Companion: [`../lineage/dives/dive_02_22depth_shapes_vellum_and_orchestrator_headers.md`](../lineage/dives/dive_02_22depth_shapes_vellum_and_orchestrator_headers.md)
* Quarry Charter & Harvest Registry: [`../lineage/lineage_quarry_guide.md`](../lineage/lineage_quarry_guide.md), [`../lineage/lineage_harvest_registry.json`](../lineage/lineage_harvest_registry.json)
* Architecture Why-We-Build-Fast Map: [`../lineage/chronicles/04_architecture_map_and_why_we_build_fast.md`](../lineage/chronicles/04_architecture_map_and_why_we_build_fast.md)
* Substrate Root Index: [`../README.md`](../README.md)

### COMMIT — Closing Seal

* **First Law of Search:** Know how deep the quarry actually goes before weighting what floats up.
* **Status:** `ALGO_01_CALIBRATED_D22 (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
