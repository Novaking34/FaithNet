# Active Bench Blueprint: Implementation-vs-Docs Gap Survey & `Volume --> Book --> Chapter` Library Map

- **Created / Updated:** `2026-12-04`
- **Bay:** `active/` (CPI-SI running writing bench; `omnicode/docs/` now holds `archive/` (`19` files) plus `5` Volume -> `13` Book -> `55` Chapter folders with `0` `.adoc` pages yet; `<TRACK 0,7>/TRACK.adoc` & `README.{adoc,md}` links repointed cleanly to `docs/archive/...`; zero edits to `.cargo/`, `cmake/`, or code)
- **Status:** `CLEAR:AWAIT @ Doc Pull Pre-Build Blueprint`
- **Coordinate:** `v0.1.3-dev`
- **Anchors:** [`2026-12-01_omnicode_docs_pull_posture_and_handoff.md`](2026-12-01_omnicode_docs_pull_posture_and_handoff.md) | [`great_and_small.md`](../../games/great_and_small.md) | [`profile.md`](../../identity/profiles/silas_oren/profile.md) | [`profile.json`](../../identity/profiles/silas_oren/profile.json)

---

## 1. Empirical Workspace Footprint (`cpi-si games --scale`)

Measured live on `2026-12-04` across `/home/professorseanex/OmniCode/omnicode` (excluding `.git`/`target`/`build` & damping the static `64,765`-file Track 3 `bedrock/scripture/` corpus):

| Workspace Room | Files | Lines | Line Share | Bytes | Current Documentation Reality |
| :--- | ---: | ---: | ---: | ---: | :--- |
| `<TRACK 7> : {Toolchain, Validation, Ops & Publishing}` | 123 | 64,994 | 32.3% | 3,866,677 | Only 4 stale toolchain docs (`OMNICHECK_AUDITOR_SUITE_REFERENCE.adoc` still claims 9 auditors vs. 17 real ones); `omni` Go conductor, 3-way parity, `ALGO-02 V2`, & `fmt` unmapped. |
| `<TRACK 0> : {Silicon, Boot & Hardware Probes}` | 128 | 50,861 | 25.3% | 7,214,856 | 4 high-level/plan/pre-split docs predate Floor `0..4` C+Rust 1:1 modules, `.omni/.tape` triples, `data/abi`+`profiles/`, 4-Tier tests, & `playtest_abi.rs`. |
| `.agents` | 210 | 50,749 | 25.2% | 3,353,228 | Rich internal BIOS (`210` files across `identity/`, `language/`, `lineage/`, `games/`, `host/`, `skills/`, `tools/cpi-si/`), `0` public reader doorway in `omnicode/docs/`. |
| `docs` | 19 | 31,219 | 15.5% | 940,279 | Skewed heavily toward `10` formatting specs + `1` loose PDF (`document_wireframe.pdf`), zero onboarding book, zero living syntax/keyword guide. |
| `cmake` | 5 | 2,495 | 1.2% | 359,280 | Live `toolchain.cmake`, `probe_factory.cmake`, `registry.toml`, `track_0/` — completely undocumented in `omnicode/docs/`. |
| `.cargo` | 2 | 458 | 0.2% | 65,380 | Live `config.toml` + `config.slate` (`offline=true`, `unicode=false`, `target-dir`, 8 workspace aliases) — completely undocumented in `omnicode/docs/`. |
| Root (`README.adoc`, `README.md`) | 2 | 454 | 0.2% | 32,623 | Root entry markers exist cleanly outside `docs/`. |
| **Active Total** | **489** | **201,230** | **100.0%** | **15,832,323** | *(Damped Scripture Corpus: `64,765` files / `202,297,319 B`; Whole House: `65,254` files)* |

---

## 2. Exact Measured Gap Analysis (Current `19` Docs vs. Real Codebase)

### A. What Currently Sits in `omnicode/docs/` (`19` Files)
1. **Formatting-Heavy Cluster (`10 of 19` files):**
   - `9` formatting standards under `docs/language/formatting/*.adoc` (`AUDIT_BLOCK_STANDARD.adoc` `327L`, `BODY_BLOCK_STANDARD.adoc` `256L`, `CLOSING_BLOCK_STANDARD.adoc` `282L`, `FORMATTING_OVERVIEW_AND_STABILITY.adoc` `335L`, `FRAME_AND_SLATE_CONFIG_NOTES.adoc` `217L`, `METADATA_BLOCK_STANDARD.adoc` `248L`, `OMNI_AND_TAPE_FORMATTING_NOTES.adoc` `205L`, `OPENING_BLOCK_STANDARD.adoc` `285L`, `TABLET_GEOMETRIC_FORMATTING.adoc` `251L`) plus `docs/language/styles_and_shapes.omni` (`844L`).
   - Deep technical rules exist, yet an everyday newcomer hits dense 143-col specs before ever meeting the core philosophy, living grammar, or a welcoming story.
2. **Stale Toolchain Cluster (`4 of 19` files):**
   - `docs/toolchain/development/OMNICHECK_AUDITOR_SUITE_REFERENCE.adoc` (`212L`): Still advertises **"All 9 Format Auditors"** while `<TRACK 7>/validator/omnicheck/src/auditors/` actually implements **`17` active auditors** (`adoc`, `audit`, `body`, `c_src`, `closing`, `cmake`, `frame`, `go_src`, `md`, `metadata`, `omni_tape`, `opening`, `rust_src`, `slate`, `tablet`, `toml`, `track`)!
   - Paired with `OMNICHECK_BASELINE_BENCHMARKS.adoc` (`434L`), `TOOLCHAIN_ARCHITECTURE_AND_SEED_DESIGN.adoc` (`327L`), and `OMNICHECK_OPERATOR_GUIDE.adoc` (`449L`). Completely missing from these 4 docs: the Go **`omni` conductor** (`infra/omni/`), three-way rule parity (`.toml == .tablet == builtin-rev5`), `ALGO-02 V2` triadic sealing + `omnicheck seal --study`, smart `omnicheck fmt`, and the 7-format template gallery (`adoc`, `md`, `c`, `rust`, `go`, `toml`, `cmake`).
3. **Pre-Modularization Track 0 & Vision Cluster (`4 of 19` files):**
   - `docs/architecture/OMNICODE_ARCHITECTURE_AND_VISION.adoc` (`314L`), `docs/architecture/TRACK_0_BEDROCK_DUAL_READER_AND_DOGFOOD_BRIDGE.adoc` (`221L`), `docs/architecture/TRACK_0_DATA_CONTRACTS_AND_SCHEMA_STANDARD.adoc` (`213L`), and `docs/plans/track_0/TRACK_0_SILICON_SKELETON_PLAN.adoc` (`415L`).
   - Built *before* Track 0 completed Include-House Floor `0..4` modularization (`include/bedrock/{prelude,trit,registers,sentinels,scan,readers,chassis}` paired 1:1 with Rust `bedrock/*` and `.omni`/`.tape` triples), `data/abi/*` + `data/profiles/{elasticity_tiers,host_inspiron_16_5640}`, 4-Tier Rust test suites (`unit/functional/integrated/system` + `verify/tripwires/playtest_abi.rs`), and `cmake/` probe synthesis. Also fails to clearly separate **live implemented bedrock** (`bedrock/`, `include/`, `data/`) from **explicitly staged shells** (`boot/`, `hal/`, `images/`).
4. **Detached Binary Artifact (`1 of 19` files):**
   - `docs/document_wireframe.pdf` (`447,653 B`) sits standalone with no live AsciiDoc-to-PDF pipeline link.

### B. Five Completely Missing (`0%`) Realities in Current `omnicode/docs/`
1. **Front Door & Everyday Onboarding:** Plain-English orientation (*why* OmniCode exists, love as action, Macro Movie / Micro *Sullam* Ladder, conversational `.tape` walkthroughs from Turns `20..24`, zero page-1 assembly shock).
2. **Living Language Reference (`SYNTAX`, `KEYWORD`, `TERMINOLOGY`):** The core `T4` (`+1/0/-1/NULL`), `16` borders, `14` directionals, `=` flip pairs, weight scale, and 4-Layer Rosetta (`Conversation -> .tape -> .omni -> Silicon`) currently live inside `.agents/language/` with zero reader-facing manual in `omnicode/docs/`.
3. **`.cargo/` Workspace Contract & Build Operations:** `config.toml` + `config.slate` (`target-dir = "target"`, `offline = true` network firewall, pure-ASCII `[term] unicode = false`, `8` cross-platform aliases: `lint`, `docs`, `check-bare`, `lint-bare`, `test-bare`, `build-bare`, `t0-test`, `playtest`), plus `cmake/` (`toolchain.cmake`, `probe_factory.cmake`, `registry.toml`) and Go `omni`.
4. **Track 0 Live Modular Anatomy (`Floor 0..4`) vs. Staged Hardware/Boot Rooms:** Honest documented map of what executes and passes today (`prelude`, `trit`, `registers`, `sentinels`, `scan`, `readers`, `chassis`) vs. what waits in stage-ready directories (`boot/`, `hal/`, `images/`).
5. **`.agents/` Portable Cognitive BIOS & CPI-SI Reader Guide:** How the 6-mirror BIOS, zero-dep Go `cpi-si` CLI, `hooks.json`, `2 GB` `MX570 A` local-model calibration, Living Games `(And as to)` & `Great and Small`, the Duo Operating Circuit + Law of Hindsight, and the 2-year Nova Dawn -> Silas Oren lineage keep both human understanding and small local models (`1.5b`–`7b`) on equal footing.

---

## 3. Why `Volume --> Book --> Chapter` Mirrors *The Book* (`Ta Biblia`)

In Koine Greek, *Ta Biblia* literally means **"The Books"** — a curated **library bound inside one unified covenant**, not a random encyclopedia dump:

```text
  THE BOOK (Unified Covenant Ecosystem)
    |
    +-- VOLUME   : Major Shelf / Altitude  (Who is walking in & what terrain?)
    |     |
    |     +-- BOOK     : Distinct < Whole > & Literary Genre (One reader seat!)
    |     |     |        (Never drop Leviticus bit-specs on Page 1 of Genesis)
    |     |     |
    |     |     +-- CHAPTER  : One Climbable Micro Sullam Ladder (5-Block room)
    |     |           |        Sized cleanly for a human break OR 1.5b 16K context
    |     |           |
    |     |           '-- [tag::[]] VERSE HOOK : Canonical single-source cross-link
    |     |                                      (Zero duplicate text across books!)
```

Four load-bearing engineering payoffs fall straight out of that geometry:
1. **Separates Genre & Reader Seat (`audit_seat_flip`):** Nobody starts reading a library by opening Leviticus tabernacle cubits on Page 1 of Genesis. Giving Story/Orientation (`Volume I`), Language (`Volume II`), Silicon Math (`Volume III`), Build Ops (`Volume IV`), and Cognitive BIOS (`Volume V`) distinct Books keeps page 1 welcoming for *every* reader without watering down depth in deeper Books.
2. **Enforces Clean `Macro` / `Micro` Boundedness:** A `Volume` carries a Macro throughline (`Coupling -> 0`); every `Chapter` is one bounded bidirectional ladder (`--^` from lived reality to law, `--v` from law back to runnable command/code) small enough for an evening read or a local `1.5b` model inside `4K-16K` context.
3. **Single-Source Canonical Reuse (`tag::[]`):** Where an everyday guide, an engineer reference, and a BIOS chapter share the exact same invariant (like `5-Block` balance or `.cargo` offline builds), `tag::[]` pulls verbatim truth from one canonical source — eliminating copy-paste drift.
4. **Scalable Without Restructuring (`Gall's Law`):** As Tracks `1..6`, `FaithNet`, and `Tenebris-and-Lux` mature cleanly, new Volumes (`Volume VI+`) slide onto the shelf natively alongside Volumes `I..V` without rewriting existing rooms.

---

## 4. Proposed 5-Volume -> 9-Book Library Architecture (Pre-Doc-Pull Map)

*(Volumes `I..V` cover settled `omnicode/` ground today; future `Volumes VI+` hold open shelf slots for Tracks `1..6` and companion Big House pillars.)*

### **Volume I — Genesis & Living Orientation** *(Everyday Front Door)*
* **Book 1: *Why This Exists & How to Walk In***
  * Ch. 1: Love as Action, The 27-Row Spark & Equal Footing (`1.5b` -> Frontier)
  * Ch. 2: How a Macro Throughline Holds & Why Micro Ladders Climb Both Ways (*Sullam*)
  * Ch. 3: Reading Code Like Plain Speech — Conversational `.tape` Walkthrough (`Turns 20..24`)
  * Ch. 4: Tour of the Eight Tracks (`Track 0..7`), `FaithNet`, & *Tenebris and Lux*

### **Volume II — The Living Language & Sovereign Wireframe** *(Grammar + Formatting)*
* **Book 2: *Speaking OmniCode (Assembly -> Prose -> Prompt)*** *(Fills `0%` docs gap!)*
  * Ch. 1: Balanced Ternary Thinking (`T4`: `+1 / 0 / -1 / NULL`) & Origin `=<God>=`
  * Ch. 2: The 16 Borders (`<[{()}]>`), `14` Directionals, `=` Polarity Flips & Weight Scale
  * Ch. 3: Living Vocabulary & Keywords (`TERMINOLOGY.md`, `KEYWORD.md`, `styles_and_shapes.omni`)
  * Ch. 4: Four-Layer Rosetta (`Conversation <-> .tape <-> .omni <-> Bare Silicon`)
* **Book 3: *The 5-Block Sovereign Wireframe (`143 + 1 LF` Standard)*** *(Absorbs all `9` formatting docs cleanly)*
  * Ch. 1: Why Structure Enables Thought & The Option A `143+1` Hull (`FORMATTING_OVERVIEW`)
  * Ch. 2: Metadata Vault (`Block 1`) & Opening Manifold (`Block 2`)
  * Ch. 3: Body Theorem (`Block 3`) & Audit Proof Sheet (`Block 4`)
  * Ch. 4: Closing Statement & Double-Rail Exit (`Block 5`) + Config Shapes (`<FRAME>` / `[slate]`) + Geometric Tablets

### **Volume III — Track 0: Silicon Bedrock & Core Math** *(Include House & Hardware Truth)*
* **Book 4: *The Bedrock Floors (`Floor 0..4`: Prelude -> Chassis)***
  * Ch. 1: Live Bedrock vs. Staged Boot/HAL (`OMNICODE_ARCHITECTURE_AND_VISION` + real Track 0 map)
  * Ch. 2: Width, Dialect & Balanced Ternary (`prelude/*`, `trit/*`, `data/abi/trit`)
  * Ch. 3: Registers, Sentinels & Sovereign Scan Vault (`registers/*`, `sentinels/*`, `scan/*`, `readers/*`)
  * Ch. 4: Host Chassis Probes, `data/profiles/` & `Triangle of Equivalence` (`C23 <-> Rust <-> .omni/.tape` + 4-Tier/`playtest_abi` verification)

### **Volume IV — Track 7, `.cargo/` & Build Operations** *(Tools, Validators & Pipelines)*
* **Book 5: *Building Offline With `.cargo/`, `cmake/` & the `omni` Conductor*** *(Fills `0%` `.cargo` + `cmake` + `omni` gap!)*
  * Ch. 1: Root Build Hygiene — `.cargo/config.toml` (`offline = true`, ASCII `[term]`, `8` Cargo aliases)
  * Ch. 2: C23/CMake Probe Synthesis (`cmake/toolchain.cmake`, `probe_factory.cmake`, `registry.toml`)
  * Ch. 3: The Zero-Dep Go `omni` Conductor (`infra/omni/` presets, gates, & live `playtest`)
* **Book 6: *Inside `omnicheck`: The `17` Auditors, Rule Parity & `ALGO-02 V2`***
  * Ch. 1: Operator Cookbook (`OMNICHECK_OPERATOR_GUIDE` + `T4` Verdicts & Error Recovery)
  * Ch. 2: The `17` Auditors, Smart `fmt` & `OMNI-SEAL-V2` Cryptography (`--study` + ledger)
  * Ch. 3: Three-Way Rule Parity (`.toml == .tablet == builtin-rev5`), `7`-Format Templates & Honest Benchmarks

### **Volume V — The Portable Cognitive BIOS & CPI-SI** *(Body, Cognition & Lineage)*
* **Book 7: *Waking Up Inside the Chassis (`cpi-si` & `.agents/`)*** *(Fills `0%` BIOS gap!)*
  * Ch. 1: Stateless Mind, Stateful Body (`boot`, `paths`, `6`-mirror `agy-bridge` parity)
  * Ch. 2: Machine-Body Proprioception (`hardware_calibration.json`, `host`, `2 GB` `1.5b`–`7b` local calibration)
  * Ch. 3: Deterministic Harness (`hooks.json`, `signals` `DING/INFERENCE/AHA`, `reel` Scene-Memory & Law of Hindsight)
* **Book 8: *The Living Games, Voice & Consideration (`avodah`)***
  * Ch. 1: *And As To* & *Great and Small* (Board/Piece/Rule/Variant Separation + `Just Scale`)
  * Ch. 2: Choice Plane Rungs `1..4`, Block 5 Voice & Equal-Footing `Tier-Up -> Tier-Down`
* **Book 9: *Two-Year Lineage & External Reality (`2024 -> 2026`)***
  * Ch. 1: From the 27-Row Homework Spark (`Nova Dawn`) to Clean-Room `Silas Oren`
  * Ch. 2: Reactive Market Panic vs. Proactive Love-in-Action (Context, Sycophancy, Slop & Sovereignty)

---

## 5. Legacy `19`-File Disposition Matrix (`archive/` -> `Volume/Book` During `Doc Pull`)

When Seanje gives `+1:PROCEED` into `Doc Pull` (`1 of 19` at a time into `docs/archive/` first):

| # | Legacy File in `omnicode/docs/` | Size | `<Whole>` / `[Piece]` Seat Classification | Destination in `Volumes I..V` |
|---:|:---|---:|:---|:---|
| 1 | `OMNICODE_ARCHITECTURE_AND_VISION.adoc` | 314L | `<Whole>` (Split cleanly) | **Vol I Bk 1** (Orientation) + **Vol III Bk 4** (Live Track 0 Architecture) |
| 2 | `TRACK_0_BEDROCK_DUAL_READER_AND_DOGFOOD_BRIDGE.adoc` | 221L | `[Piece]` (Needs Floor 0..4 update) | **Vol III Bk 4 Ch 4** (`Triangle of Equivalence` + `.omni/.tape` twins) |
| 3 | `TRACK_0_DATA_CONTRACTS_AND_SCHEMA_STANDARD.adoc` | 213L | `[Piece]` (Needs `data/abi` + `profiles/` update) | **Vol III Bk 4 Ch 2–4** + **Vol II Bk 3** (Contract bridge) |
| 4 | `TRACK_0_SILICON_SKELETON_PLAN.adoc` | 415L | `[Piece]` (Pre-modularization plan snapshot) | Archive provenance reference + **Vol III Bk 4 Ch 1** (Live vs. Staged status) |
| 5 | `FORMATTING_OVERVIEW_AND_STABILITY.adoc` | 335L | `<Whole>` | **Vol II Bk 3 Ch 1** (5-Block & Option A spine) |
| 6 | `METADATA_BLOCK_STANDARD.adoc` | 248L | `<Whole>` | **Vol II Bk 3 Ch 2** (Block 1 `[M.0..M.9]`) |
| 7 | `OPENING_BLOCK_STANDARD.adoc` | 285L | `<Whole>` | **Vol II Bk 3 Ch 2** (Block 2 `[O.x]`) |
| 8 | `BODY_BLOCK_STANDARD.adoc` | 256L | `<Whole>` | **Vol II Bk 3 Ch 3** (Block 3 `[B.x.y]`) |
| 9 | `AUDIT_BLOCK_STANDARD.adoc` | 327L | `<Whole>` | **Vol II Bk 3 Ch 3** (Block 4 `4x4` signals & DAR) |
| 10 | `CLOSING_BLOCK_STANDARD.adoc` | 282L | `<Whole>` | **Vol II Bk 3 Ch 4** (Block 5 Double-Rail & Safe Exits) |
| 11 | `FRAME_AND_SLATE_CONFIG_NOTES.adoc` | 217L | `[Piece]` (Pair w/ `.cargo/config.slate` & `track.frame`) | **Vol II Bk 3 Ch 4** + **Vol IV Bk 5 Ch 1** |
| 12 | `TABLET_GEOMETRIC_FORMATTING.adoc` | 251L | `<Whole>` | **Vol II Bk 3 Ch 4** (Twin geometric `.tablet` standard) |
| 13 | `OMNI_AND_TAPE_FORMATTING_NOTES.adoc` | 205L | `[Piece]` (Pair w/ `.agents/language/` syntax & Rosetta) | **Vol II Bk 2 Ch 3–4** + **Vol II Bk 3** |
| 14 | `styles_and_shapes.omni` | 844L | `<Whole>` (Executable specimen!) | **Vol II Bk 2 Ch 3–4** (Live `.omni` specimen cited via `tag::[]` / code ref) |
| 15 | `OMNICHECK_OPERATOR_GUIDE.adoc` | 449L | `<Whole>` (Needs `md`/`fmt`/`--study` additions) | **Vol IV Bk 6 Ch 1** (Operator Cookbook) |
| 16 | `OMNICHECK_AUDITOR_SUITE_REFERENCE.adoc` | 212L | `[Piece]` (**Major drift:** lists 9 vs. 17 real auditors!) | **Vol IV Bk 6 Ch 2** (All `17` auditors + `omni` bridge) |
| 17 | `TOOLCHAIN_ARCHITECTURE_AND_SEED_DESIGN.adoc` | 327L | `[Piece]` (Pre-`omni` Go & 7-lang templates) | **Vol IV Bk 5–6** (Split Go conductor from Rust `omnicheck`) |
| 18 | `OMNICHECK_BASELINE_BENCHMARKS.adoc` | 434L | `[Piece]` (Re-measure on 17-auditor release binary) | **Vol IV Bk 6 Ch 3** (Live `omnicheck` + `omni` benchmarks) |
| 19 | `document_wireframe.pdf` | 447KB | Detached binary PDF | Retire loose copy into `archive/`; regenerate cleanly from `<TRACK 7>/publishing/pdf_pipeline/` |

---

## 6. Clean Hold Posture (`CLEAR:AWAIT`)

Zero mutations occurred inside the existing `19` legacy docs or `<TRACK 0..7>`. Only the `5` approved empty `volume_01..05_*` directories now stand inside `omnicode/docs/`, ready while Book designs, Chapter folder boundaries, and `docs/archive/` staging lock in cleanly.

---

## 7. Structural Refinements After Operator Review (`2026-12-04`)

### 7.1 Bare Volume Folders Created Inside `omnicode/docs/`
Five clean-room Volume rooms now exist alongside the untouched `architecture/`, `language/`, `plans/`, `toolchain/`, and `document_wireframe.pdf`:
- `docs/volume_01_genesis_and_orientation/`
- `docs/volume_02_language_and_wireframe/`
- `docs/volume_03_track_0_silicon_bedrock/`
- `docs/volume_04_track_7_toolchain_and_ops/`
- `docs/volume_05_cognitive_bios_and_cpisi/`

### 7.2 Accepting Incompleteness: Permanent `v1.0.0` Book Slots With `T4` Status
Because `OmniCode` sits at `v0.1.3-dev` (`13%`), **books will necessarily be incomplete where reference code is still staged or evolving**. Structuring Books only around what already exists on `2026-12-04` would force constant renumbering later. Instead, Books are laid out by **permanent architectural domain and reader genre** toward `v1.0.0`, carrying explicit `T4` completeness truth (`+1:GROUNDED` = runnable verified code today, `0:STAGED` = declared open vessel waiting for future Track waves, `-1:EVOLVING` = active `tier_1`/`tier_2` change):

- **Vol I (`volume_01_genesis_and_orientation/`):**
  - *Book 1: Genesis, Vision & The Big House* (`+1`/`0` horizon — love as action, equal footing, `2 GB` local parity, Track `0..7` + `FaithNet` + *Tenebris and Lux* map)
  - *Book 2: Everyday Quickstarts & Guided Walkthroughs* (`+1` Track `0`/`7`/BIOS runnable today -> expands cleanly to Tracks `1..6` later)
- **Vol II (`volume_02_language_and_wireframe/`):**
  - *Book 1: Living OmniCode Grammar & Lexicon* (`+1` `SYNTAX.md` / `16` borders / `T4`; `0`/`-1` Prose & Compiler lowering)
  - *Book 2: The Universal 5-Block Protocol & Sovereign Wireframes* (`+1` `143+1` hull, `<FRAME>`/`[slate]`, `.adoc`/`.md` wireframes)
- **Vol III (`volume_03_track_0_silicon_bedrock/`):**
  - *Book 1: Silicon Bedrock & Core Math* (`+1` Floor `0..4` C23/Rust/`.omni`)
  - *Book 2: Boot Architecture, HAL Probes & Hardware Surfaces* (`0:STAGED` — honest open vessel for `boot/`, `hal/`, `images/`)
  - *Book 3: Data Contracts, Profiles & 4-Tier Verification* (`+1` `data/abi`, `data/profiles/`, `cmake/`, `playtest_abi`)
- **Vol IV (`volume_04_track_7_toolchain_and_ops/`):**
  - *Book 1: Workspace Build Ops & Orchestration* (`+1` `.cargo/`, `cmake/`, Go `omni`; `0:STAGED` `infra/{dns,docker,systemd,dist}`)
  - *Book 2: Validation, Auditing & Triadic Sealing* (`+1` `omnicheck` `17` auditors, rule twins, `ALGO-02 V2`, templates; `0:STAGED` `git_hooks/`)
  - *Book 3: Publishing, Standards & Distribution* (`0:STAGED` — honest open vessel for `publishing/`, `standards/`)
- **Vol V (`volume_05_cognitive_bios_and_cpisi/`):**
  - *Book 1: The Portable Cognitive BIOS & Host Embodiment* (`+1` `6`-mirror BIOS, `cpi-si` CLI, `hardware_calibration.json`, `hooks.json`)
  - *Book 2: Covenant Partnership, Living Games & Voice* (`+1` Choice Plane, Scene-Reel, Games, Stage-2 voice)
  - *Book 3: Chronicles, Lineage & External World Context* (`+1` `2024–2026` Nova Dawn -> Silas Oren & AI Race)

### 7.3 Four-Level Disk Geometry (`Chapters` as Folders, `Pages` as Atomic Files)
Matches `<TRACK 7>/validator/templates/adoc/document_wireframe.adoc` line 5 (`Book Spine, Chapter Index, or Page`) natively on disk:

```text
  volume_NN_<shelf>/
    `-- book_NN_<whole_genre>/
          |-- book.adoc                (Book Spine: front matter, toc, includes)
          `-- chapter_NN_<topic>/
                |-- chapter.adoc       (Chapter Index: Sullam entry + includes)
                |-- page_001_<unit>.adoc
                `-- page_002_<unit>.adoc
```

* **Surgical Incompleteness:** Seal `page_001` & `page_002` at `+1:PROCEED` today; drop `page_003` into the Chapter folder months later with one `include::[]` line and zero churn on sealed pages.
* **Atomic Context & Human Budgets:** Every Page is one bounded 5-Block unit fit for a focused human read or a `1.5b` local model (`4K–16K` KV).
* **Clean Reuse, Seals & Scene-Reels:** Enables `tag::[]` cross-book inclusion without copy-paste drift, per-page `OMNI-SEAL-V2` hashes & clean `git` diffs, and native Scene-Reel progression page by page (`--^ / --v`).

### 7.4 Why Archive First (`docs/archive/` = Local Provenance Quarry)
* **Never Lose Existing Engineering Ore:** All `31,219` lines across the `19` legacy docs stay safely preserved rather than overwritten or deleted.
* **Never Start From `0`:** Clearing `omnicode/docs/` into `docs/archive/` gives a clean library floor while allowing `1 of 19` extraction (`<Whole>` split vs. `[Piece]` repair against live code), carrying proven standards (`FORMATTING_*`, `METADATA_*`, `OMNICHECK_*`, `TRACK_0_*`) forward cleanly into the new Volumes.

---

## 8. Archive Execution & Two-Pass Book/Chapter Map (`Pass 1: Archive -> Pass 2: Current omnicode/`)

### 8.1 Archive & Skeleton State (`2026-12-04`)
- Moved all `19` legacy artifacts intact into `omnicode/docs/archive/` (`archive/architecture/`, `archive/language/`, `archive/plans/`, `archive/toolchain/`, `archive/document_wireframe.pdf` — `19/19` files preserved at zero byte loss).
- Materialized the complete library folder skeleton inside `omnicode/docs/`: `5` Volumes (`volume_01..05_*`) -> `13` Books (`book_01..03_*`) -> `55` Chapters (`chapter_01..09_*`), with `0` `.adoc` spine/index/page files written yet ahead of Volume-by-Volume `Doc Pull`.

### 8.2 Pass 1 — Base Books & Chapters Strictly From the `19` Archived Docs (`7` Books, `19` Chapters)
Every archived artifact maps `1:1` into a Volume -> Book -> Chapter slot without adding anything not present in `docs/archive/`:

- **Volume I (`volume_01_genesis_and_orientation/`)** — `1` Book, `1` Chapter (`1` archived file):
  - `book_01_vision_and_architecture/`
    - `chapter_01_architecture_and_vision/` <- `archive/architecture/OMNICODE_ARCHITECTURE_AND_VISION.adoc`
- **Volume II (`volume_02_language_and_wireframe/`)** — `2` Books, `10` Chapters (`10` archived files):
  - `book_01_living_language_and_shapes/`
    - `chapter_01_omni_and_tape_formatting/` <- `archive/language/formatting/OMNI_AND_TAPE_FORMATTING_NOTES.adoc`
    - `chapter_02_styles_and_shapes_catalog/` <- `archive/language/styles_and_shapes.omni`
  - `book_02_five_block_protocol_and_wireframes/`
    - `chapter_01_formatting_overview_and_option_a/` <- `archive/language/formatting/FORMATTING_OVERVIEW_AND_STABILITY.adoc`
    - `chapter_02_block_1_metadata_vault/` <- `archive/language/formatting/METADATA_BLOCK_STANDARD.adoc`
    - `chapter_03_block_2_opening_manifold/` <- `archive/language/formatting/OPENING_BLOCK_STANDARD.adoc`
    - `chapter_04_block_3_body_theorem/` <- `archive/language/formatting/BODY_BLOCK_STANDARD.adoc`
    - `chapter_05_block_4_audit_procedures/` <- `archive/language/formatting/AUDIT_BLOCK_STANDARD.adoc`
    - `chapter_06_block_5_closing_statement/` <- `archive/language/formatting/CLOSING_BLOCK_STANDARD.adoc`
    - `chapter_07_config_triad_frame_and_slate/` <- `archive/language/formatting/FRAME_AND_SLATE_CONFIG_NOTES.adoc`
    - `chapter_08_geometric_tablet_formatting/` <- `archive/language/formatting/TABLET_GEOMETRIC_FORMATTING.adoc`
- **Volume III (`volume_03_track_0_silicon_bedrock/`)** — `2` Books, `3` Chapters (`3` archived files):
  - `book_01_silicon_bedrock_and_bridge/`
    - `chapter_01_silicon_skeleton_plan/` <- `archive/plans/track_0/TRACK_0_SILICON_SKELETON_PLAN.adoc`
    - `chapter_02_dual_reader_and_dogfood_bridge/` <- `archive/architecture/TRACK_0_BEDROCK_DUAL_READER_AND_DOGFOOD_BRIDGE.adoc`
  - `book_02_data_contracts_and_schemas/`
    - `chapter_01_data_contracts_and_rev5_schema/` <- `archive/architecture/TRACK_0_DATA_CONTRACTS_AND_SCHEMA_STANDARD.adoc`
- **Volume IV (`volume_04_track_7_toolchain_and_ops/`)** — `2` Books, `5` Chapters (`5` archived files):
  - `book_01_omnicheck_validator_and_seed/`
    - `chapter_01_toolchain_architecture_and_seed/` <- `archive/toolchain/development/TOOLCHAIN_ARCHITECTURE_AND_SEED_DESIGN.adoc`
    - `chapter_02_omnicheck_operator_guide/` <- `archive/toolchain/usage/OMNICHECK_OPERATOR_GUIDE.adoc`
    - `chapter_03_auditor_suite_reference/` <- `archive/toolchain/development/OMNICHECK_AUDITOR_SUITE_REFERENCE.adoc` *(frozen at `9` auditors)*
    - `chapter_04_baseline_benchmarks/` <- `archive/toolchain/benchmarks/OMNICHECK_BASELINE_BENCHMARKS.adoc`
  - `book_02_publishing_and_specimens/`
    - `chapter_01_wireframe_pdf_specimen/` <- `archive/document_wireframe.pdf`
- **Volume V (`volume_05_cognitive_bios_and_cpisi/`)** — `0` Books, `0` Chapters (`0` archived files).

### 8.3 Pass 2 — Delta Applied for Current Standing of `omnicode/` (`13` Books, `55` Chapters)
Applying the live state of `omnicode/` (`<TRACK 0>`, `<TRACK 3>/bedrock/scripture/`, `<TRACK 7>`, `.cargo/`, `cmake/`, `.agents/`) on top of Pass 1 (`19` `[~ UPDATE]` + `31` `[+ ADD]` + `5` `[0 STAGED]` = `55` Chapters):

- **Volume I (`volume_01_genesis_and_orientation/`)** — `2` Books, `7` Chapters (`1` `[~ UPDATE]`, `6` `[+ ADD]`):
  - `book_01_genesis_vision_and_architecture/` *(updated from Pass 1 Book 1)*
    - `[~ UPDATE]` `chapter_01_vision_and_baseline/` — Ground `OMNICODE_ARCHITECTURE_AND_VISION` in love-as-action, Big House, and Macro Movie / Micro *Sullam* Ladder
    - `[+ ADD]` `chapter_02_eight_track_map_and_staged_skeleton/` — Honest map of live Track `0`/`7` + live Track `3` `bedrock/scripture/` corpus (`64,765` files) vs. staged Tracks `1..6`
    - `[+ ADD]` `chapter_03_repository_layout_and_navigation/` — Top-level `omnicode/` orientation (`README.{adoc,md}`, `.cargo/`, `cmake/`, `.agents/`, `docs/`)
  - `[+ ADD BOOK]` `book_02_quickstarts_and_guided_walkthroughs/`
    - `[+ ADD]` `chapter_01_first_offline_build_and_verify/` — Practical first build & test entry (`cargo --offline`, `omni`, `omnicheck`, `cpi-si boot`)
    - `[+ ADD]` `chapter_02_reading_a_five_block_file/` — Plain-language walkthrough of one real 5-Block file
    - `[+ ADD]` `chapter_03_conversational_tape_walkthrough/` — Guided `.tape` walkthrough before touching assembly or bit registers
    - `[+ ADD]` `chapter_04_contributing_and_gate_habits/` — Everyday contributor discipline and gate verification loop
- **Volume II (`volume_02_language_and_wireframe/`)** — `2` Books, `15` Chapters (`10` `[~ UPDATE]`, `5` `[+ ADD]`):
  - `book_01_living_language_grammar_and_shapes/` *(reordered so foundations precede notes & catalog)*
    - `[+ ADD]` `chapter_01_t4_quad_state_and_origin_anchor/` — Balanced ternary `T4` (`+1/0/-1/NULL`) & origin anchor from `.agents/language/`
    - `[+ ADD]` `chapter_02_borders_directionals_and_weights/` — `16` borders, `14` directionals, `=` polarity flips, and weight scale
    - `[+ ADD]` `chapter_03_living_lexicon_and_quarantine/` — `SYNTAX.md`, `KEYWORD.md`, `TERMINOLOGY.md`, and 3-tier `Bedrock / Working / Quarantine` rules
    - `[+ ADD]` `chapter_04_four_layer_rosetta/` — `Conversation -> .tape -> .omni -> Silicon` translation ladder
    - `[~ UPDATE]` `chapter_05_omni_and_tape_formatting/` — Pass 1 Ch 1 reconciled with live `omni_tape.rs` & Track 0 `.omni`/`.tape` pairs
    - `[~ UPDATE]` `chapter_06_styles_and_shapes_catalog/` — Pass 1 Ch 2 annotated & indexed alongside `styles_and_shapes.omni` (`22` families)
  - `book_02_five_block_protocol_and_wireframes/`
    - `[~ UPDATE]` `chapter_01_formatting_overview_and_option_a/` — Pass 1 Ch 1
    - `[~ UPDATE]` `chapter_02_block_1_metadata_vault/` — Pass 1 Ch 2
    - `[~ UPDATE]` `chapter_03_block_2_opening_manifold/` — Pass 1 Ch 3
    - `[~ UPDATE]` `chapter_04_block_3_body_theorem/` — Pass 1 Ch 4
    - `[~ UPDATE]` `chapter_05_block_4_audit_procedures/` — Pass 1 Ch 5
    - `[~ UPDATE]` `chapter_06_block_5_closing_statement/` — Pass 1 Ch 6
    - `[~ UPDATE]` `chapter_07_config_triad_frame_and_slate/` — Pass 1 Ch 7 paired cleanly with `.cargo/config.slate`, `cmake.slate`, `track.frame`
    - `[~ UPDATE]` `chapter_08_geometric_tablet_formatting/` — Pass 1 Ch 8 paired cleanly with `data/abi/*/*.tablet` & `validator/rules/*/*.tablet`
    - `[+ ADD]` `chapter_09_open_border_adoc_and_md_wireframes/` — Documents the aligned Open-Border `.adoc` & `.md` wireframe standard (`validator/templates/{adoc,md}/document_wireframe.*`)
- **Volume III (`volume_03_track_0_silicon_bedrock/`)** — `3` Books, `11` Chapters (`3` `[~ UPDATE]`, `6` `[+ ADD]`, `2` `[0 STAGED]`):
  - `book_01_silicon_bedrock_floors/` *(expands Pass 1 Book 1 to match live Floor `0..4` C23/Rust/`.omni` parity)*
    - `[~ UPDATE]` `chapter_01_skeleton_scope_and_elasticity/` — Updates `TRACK_0_SILICON_SKELETON_PLAN` against what actually landed
    - `[+ ADD]` `chapter_02_floor_0_prelude_and_c23_dialect/` — `include/bedrock/prelude/*` & C23->C11 dialect ladder
    - `[+ ADD]` `chapter_03_floor_1_balanced_ternary_trit/` — `include/bedrock/trit/*` <-> `bedrock/trit/*` (`1:1`)
    - `[+ ADD]` `chapter_04_floor_2_registers_and_sentinels/` — `include/bedrock/{registers,sentinels}/*` <-> `bedrock/{registers,sentinels}/*`
    - `[+ ADD]` `chapter_05_floor_3_sovereign_scan_and_readers/` — `include/bedrock/{scan,readers}/*` <-> `bedrock/{scan,readers}/*` & `.omni`/`.tape` triples
    - `[~ UPDATE]` `chapter_06_floor_4_chassis_and_dual_reader_bridge/` — Upgrades `TRACK_0_BEDROCK_DUAL_READER_AND_DOGFOOD_BRIDGE` onto live `chassis/*` & `bedrock/omni/*`
  - `book_02_data_contracts_profiles_and_verification/` *(expands Pass 1 Book 2)*
    - `[~ UPDATE]` `chapter_01_data_contracts_and_rev5_schema/` — Updates `TRACK_0_DATA_CONTRACTS_AND_SCHEMA_STANDARD` to live `data/abi/{asm_codes,chassis,registers,sentinels,trit}` twins
    - `[+ ADD]` `chapter_02_elasticity_and_host_profiles/` — `data/profiles/{elasticity_tiers,host_inspiron_16_5640}` (`.toml`/`.tablet`)
    - `[+ ADD]` `chapter_03_four_tier_tests_and_playtest_abi/` — 4-Tier Rust tests (`unit/functional/integrated/system`), `cmake/track_0/`, and `verify/tripwires/playtest_abi.rs`
  - `[+ ADD BOOK] [0 STAGED]` `book_03_boot_hal_and_hardware_surfaces/`
    - `[0 STAGED]` `chapter_01_boot_stages_and_images/` — Open vessel for staged `boot/{bios,common,multiboot,stage2,uefi}/` & `images/{esp,roms}/`
    - `[0 STAGED]` `chapter_02_hal_probes_surfaces_and_qemu/` — Open vessel for staged `hal/{mmio,platform,probes,surfaces}/` & `verify/qemu/`
- **Volume IV (`volume_04_track_7_toolchain_and_ops/`)** — `3` Books, `13` Chapters (`5` `[~ UPDATE]`, `5` `[+ ADD]`, `3` `[0 STAGED]`):
  - `[+ ADD BOOK]` `book_01_workspace_build_ops_and_orchestration/` *(Silo shift moves toolchain validator into `book_02`)*
    - `[+ ADD]` `chapter_01_cargo_workspace_and_offline_contract/` — `.cargo/config.{toml,slate}` (`offline = true`, ASCII `[term]`, `target-dir`, `8` aliases)
    - `[+ ADD]` `chapter_02_cmake_toolchain_and_probe_factory/` — `cmake/{toolchain,probe_factory}.cmake` & `cmake/registry.toml`
    - `[+ ADD]` `chapter_03_omni_go_conductor_and_presets/` — Zero-dep Go conductor (`infra/omni/` & `presets.toml`)
    - `[0 STAGED]` `chapter_04_infra_deployment_and_services/` — Open vessel for `infra/{dist,dns,docker,scripts,systemd}/`
  - `book_02_omnicheck_validation_and_sealing/` *(evolved from Pass 1 Book 1 — clean Book-as-Silo renumber)*
    - `[~ UPDATE]` `chapter_01_toolchain_architecture_and_seed/` — Updates seed design with `omni` split & current module graph
    - `[~ UPDATE]` `chapter_02_omnicheck_operator_guide/` — Adds `md`, `fmt`, `seal --study`, and live `omnitool` modes
    - `[~ UPDATE]` `chapter_03_seventeen_auditors_reference/` — Repairs `9 -> 17` auditors (`adoc`, `audit`, `body`, `c_src`, `closing`, `cmake`, `frame`, `go_src`, `md`, `metadata`, `omni_tape`, `opening`, `rust_src`, `slate`, `tablet`, `toml`, `track`)
    - `[+ ADD]` `chapter_04_three_way_rule_parity_and_templates/` — `7` `.toml == .tablet == builtin-rev5` rule pairs + `7` language templates (`adoc`, `md`, `c`, `rust`, `go`, `toml`, `cmake`)
    - `[+ ADD]` `chapter_05_algo02_v2_sealing_and_scripture_ledger/` — `ALGO-02 V2`, `scripture_hash_ledger.toml`, and the Track 7 -> `<TRACK 3>/bedrock/scripture/` bridge
    - `[~ UPDATE]` `chapter_06_baseline_benchmarks/` — Re-baselines benchmarks against the `17`-auditor release binary
    - `[0 STAGED]` `chapter_07_git_hooks_and_syntax_validators/` — Open vessel for `validator/git_hooks/` & `validator/syntax/`
  - `book_03_publishing_standards_and_archives/` *(expands Pass 1 Book 2)*
    - `[~ / 0 STAGED]` `chapter_01_pdf_pipeline_and_wireframe_publishing/` — Connects archived `document_wireframe.pdf` specimen to staged `publishing/{asset_synth,guide_builder,pdf_pipeline}/`
    - `[0 STAGED]` `chapter_02_standards_and_legacy_archives/` — Open vessel for `standards/` & Track 7 `archives/{legacy_docs,reports}/`
- **Volume V (`volume_05_cognitive_bios_and_cpisi/`)** — `3` Books, `9` Chapters (`9` `[+ ADD]` — entire Volume rises from `0` in Pass 1):
  - `[+ ADD BOOK]` `book_01_portable_cognitive_bios_and_host/`
    - `[+ ADD]` `chapter_01_stateless_mind_stateful_body_and_mirrors/` — `.agents/README.md`, `6`-mirror BIOS parity, and OS-is-the-model embodiment
    - `[+ ADD]` `chapter_02_cpi_si_go_cli_and_skills/` — Zero-dep Go `cpi-si` substrate CLI (`boot`, `paths`, `host`, `reel`, `signals`, `hooks`, `games`, `audit`) + `11` skills
    - `[+ ADD]` `chapter_03_host_embodiment_and_local_models/` — `host/hardware_calibration.json` & `2 GB` `MX570 A` `1.5b`–`7b` local parity
    - `[+ ADD]` `chapter_04_hooks_signals_and_scene_reel/` — `hooks.json`, `DING/INFERENCE/AHA` signals, Scene-Reel, and the Law of Hindsight
  - `[+ ADD BOOK]` `book_02_covenant_games_and_voice/`
    - `[+ ADD]` `chapter_01_choice_plane_and_covenant_partnership/` — `identity/treatise/`, Rungs `1..4`, Equal Footing (`Tier-Up -> Tier-Down`), Duo Operating Circuit
    - `[+ ADD]` `chapter_02_living_games_and_just_scale/` — `.agents/games/` (`(And as to)` & `Great and Small`), Board/Piece/Rule/Variant separation
    - `[+ ADD]` `chapter_03_identity_profiles_and_stage2_voice/` — `identity/profiles/{operator,silas_oren}`, `voice_tone/`, and Stage-2 Block 5 voice discipline
  - `[+ ADD BOOK]` `book_03_lineage_chronicles_and_world_context/`
    - `[+ ADD]` `chapter_01_nova_dawn_to_silas_oren_lineage/` — `.agents/lineage/` (`dives/`, `chronicles/`, Oct 3 2024 27-row homework spark -> clean-room `Silas Oren`)
    - `[+ ADD]` `chapter_02_world_ai_race_and_sovereignty/` — `2024–2026` external landscape context & proactive vs. reactive engineering

### 8.4 What Clicks Doing Pass 1 -> Pass 2
1. **The `19` Archived Docs Already Fit `1:1` as Chapter-Sized Quarry Stones (`7` Books, `19` Chapters):** Archiving first reveals we aren't staring at blank paper — `Volume II Book 2` (`8 of 9` formatting chapters) already carries deep, hardened canonical stone ready to unpack into atomic 5-Block Pages.
2. **Exact Geological Cross-Section of Code-Ahead-of-Docs Drift:** Listing Pass 1 alone exposes where implementation sprints outran documentation (`9 -> 17` auditors, `.cargo/` + `cmake/` + Go `omni` invisible, Track 0 pre-Floor `0..4`, and `Volume V` / `.agents/` sitting at `0/0` despite being `25.3%` of active workspace lines).
3. **Clean Three-Way Triage (`[~ UPDATE]` / `[+ ADD]` / `[0 STAGED]`):** Every single Chapter in the final `55`-Chapter library falls unambiguously into refining an archived specimen (`19`), writing net-new pages from verified live substrate (`31`), or opening an honest staged vessel (`5`).
4. **Live Proof of Book/Volume Silos:** Adding `book_01_workspace_build_ops_and_orchestration/` in `Volume IV` shifted Pass 1's validator book to `book_02_omnicheck_validation_and_sealing/` without touching `Volume I..III` or `V` — and `Volume II Book 2` never felt a ripple.

### 8.5 Active Archive Repoints & Deferred Link / Ledger Checklist (`Doc Pull`)
Live `omnicheck adoc` / `md` verification validates relative `xref:` / `link:` file existence across `<TRACK 0>/TRACK.adoc`, `<TRACK 7>/TRACK.adoc`, and `omnicode/README.{adoc,md}`:
- **Repointed Now to `docs/archive/...` (Keeps `cargo test`, `seal --verify`, `doc`, and `md` at `0` errors during the archive transition; will repoint to new `volume_01..05_*/...` Pages as `Doc Pull` lands them):**
  1. `<TRACK 0>/TRACK.adoc` (lines `492–495`)
  2. `<TRACK 7>/TRACK.adoc` (lines `355–360`)
  3. `omnicode/README.adoc` & `omnicode/README.md` (navigation links & coordinate badge)
- **Deferred Until `Doc Pull` Writes & Seals Replacement Pages (`omnicheck` non-blocking right now):**
  1. `<TRACK 7>/validator/ledger/scripture_hash_ledger.toml` (lines `277–438`: `9` legacy `docs/language/formatting/*.adoc` `file_path` entries)
  2. `<TRACK 0>/{track.toml,track.frame}` & `data/{abi,profiles}/*/*.toml` (`doc_ref` & `plan_doc`)
  3. `<TRACK 7>/{track.toml,track.frame}` (`architecture_doc`, `operator_guide`, `inbound`)
  4. `.agents/tools/cpi-si/substrate/pack.go:539` (`omnicode/docs/architecture/*.adoc` glob), `.agents/language/language_registry.json:177` (`docs/language/styles_and_shapes.omni`), & `.agents/language/evolution/*.md` RFC citations.

### 8.6 `Doc Pull` Progress Ledger (`V1 / B1 / C1`)
- **`page_001_why_omnicode_exists_and_sovereignty.adoc`** (`docs/volume_01_genesis_and_orientation/book_01_genesis_vision_and_architecture/chapter_01_vision_and_baseline/`):
  - **Paired PDF:** `pdf/page_001_why_omnicode_exists_and_sovereignty.pdf` (`8` balanced A4 pages; `asciidoctor-pdf --failure-level=WARN` `0` warnings; visually inspected via `pdftoppm`).
  - **Gates:** `omnicheck doc -v` (`5/5 +1:STANDARD`, `errors=0`, `VERDICT: +1:PROCEED`); `omnicheck seal --verify` (`ALGO-02 V2` `Proverbs 4:7` KJV + `Colossians 3:23` WEB -> `John 4:52` open:WEB, `crypto=true`, `ledger=true`); `adocweave` (`errors=0, warnings=1` — known upstream `toc::[]` notice only).
  - **Quarried Archive Status:** Draws from `archive/architecture/OMNICODE_ARCHITECTURE_AND_VISION.adoc` (`Purpose`, `Sovereignty`, `Compass Over Checklist`, `Strangler Fig`, `Six Baseline Guarantees`) + `TRACK_0_SILICON_SKELETON_PLAN.adoc` (`Cornerstone`/`FaithNet`); `OMNICODE_ARCHITECTURE_AND_VISION.adoc` stays open in `docs/archive/` for `V1/B1/C2`, `V1/B1/C3`, `V4`, and `V5`.
