<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Report: .adoc Wireframe Alignment & .adoc -> .pdf Textbook Process Record )
================================================================================
@project       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@file          .agents/reports/architecture_and_verification/
               adoc_wireframe_alignment_and_pdf_textbook_process_report.md
@id            cog.agent.reports.arch.adoc_wireframe_pdf_process
@layer         Portable Agent Substrate - Quantitative Process Report
@archetype     report | architecture_and_verification_report
@version       0.1.3-dev
@coordinate    16% of Cycle 0 toward 1.0.0
@interface_rev Rev 5
@created       2026-11-29
@updated       2026-11-29
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        Track 7 AsciiDoc Wireframe + Offline Publishing Toolchain
@role          Preserve Empirical Alignment Traps, Host Unity Fixes, Textbook
               PDF Re-Balancing, Page Labeling & Chapter 0 Discovery Lessons
@llm_shift_observed 1D Scroll -> Multi-Backend Proof & 2D PDF Page Rhythm
@dissertation_seam  Ch. 6 (Dual-Audience Docs) & Ch. 8 (Spatial Feedback)
@maturity      VERIFIED_EMPIRICAL_RECORD (Post-Final-Edit Checks Passed)
@chassis       zero-bloat | Observed counts, byte sizes, fill % & exit codes
@seams         charter: ../reports_charter.md |
               registry: ../reports_registry.json |
               host: ../../host/hardware_calibration.json |
               treatise: ../../identity/treatise/
                 cpi_si_foundations_and_living_architecture.adoc |
               plan: ../../plans/completed/
                 track7_adoc_and_md_validator_alignment_plan.md |
               decision_003: ../../identity/profiles/silas_oren/decisions/
                 003_calibrate_asciidoc_workbench_before_block3_theorem/
                 decision_record.md |
               decision_004: ../../identity/profiles/silas_oren/decisions/
                 004_record_track7_doc_alignment_plan_before_md_wireframe/
                 decision_record.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Never extrapolate unprinted timings, sizes, or test counts.
               3. Separate OS bedrock tools from OmniCode enhancements.
               4. All relative links remain strictly inside .agents/.
================================================================================
-->

# `.adoc` Wireframe Alignment & `.adoc -> .pdf` Textbook Process Report

> **Empirical Scope (`2026-11-29`):** Captures the end-to-end engineering process, real syntax/toolchain bugs caught, and spatial breakthroughs earned while sealing `validator/templates/adoc/document_wireframe.adoc` (`1033` lines) and compiling `omnicode/docs/document_wireframe.pdf` (`16` pages A4, `445,213` B).

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Story, Chapter 0 Premise & Dual-Layer Substrate Lens )
================================================================================
-->

## Block 2 (Opening): Why Backend `.adoc` Needed Frontend PDF Eyes

When you write documentation strictly in plain `.adoc`, you look through a `1D` straw: attributes, `tag::[]` markers, prose paragraphs, tables, and headings scroll vertically with no visual frame showing how a human reader actually turns pages. Compiling `document_wireframe.adoc` directly into `omnicode/docs/document_wireframe.pdf` created **Chapter 0** of the OmniCode documentation shelf — putting the rendered **frontend (PDF textbook)** directly beside the **backend (`.adoc` source)**.

* **Plain-English Purpose:** Record every concrete failure mode caught during workbench setup, Block 1–5 authoring, two-pass visual PDF inspection, textbook whitespace re-alignment (`17 -> 16` pages), `// [PAGE NN: ...]` labeling, Unix `man` page synthesis, and offline `.adoc -> docbook5 -> pandoc gfm` verification so downstream Track 7 and Track `0..6` work never repeats these mistakes.
* **Host Environment Probed:** Verified against [`hardware_calibration.json`](../../host/hardware_calibration.json) (`Ubuntu 26.04.1 LTS`, `ruby 3.3.8`, `ruby-rubygems 3.6.7`, APT `asciidoctor 2.0.26` + `asciidoctor-pdf 2.3.19` / `prawn 2.5.0`, user PhD gems, `adocweave 0.58.0`, `pandoc 3.7.0.2`).
* **Dissertation Evidence Role:** Feeds Ch. 6 & Ch. 8 empirical evidence on closing the `1D source <-> 2D spatial layout` feedback loop for both human authors and CPI-SI partners.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Process Topology, Caught Traps, PDF Textbook Passes & Track 7 Baseline )
================================================================================
-->

## 1. Closed-Loop Document Engineering Topology

```text
+----------------------------------+     asciidoctor-pdf (-r diagram/lists)     +------------------------------+
| 1D Backend (.adoc Source)        | -----------------------------------------> | 2D Frontend (Chapter 0 PDF)  |
|  - 100-col tag::[] / end::[]     |                                            |  - A4 textbook spreads (16p) |
|  - // [PAGE 01..16: ...] labels  | <----------------------------------------- |  - Visual inspection + bbox  |
+----------------------------------+     rebalance orphans/runts & label 1:1    +------------------------------+
        |
        +--> Same 1D Source also emits: Bare HTML5 | Full SVG HTML5 | Unix manpage (-b manpage)
        +--> Offline DocBook5 Bridge: asciidoctor -b docbook5 | pandoc -f docbook -t gfm (536L GFM)
```

---

## 2. Part A — `.adoc` Wireframe Alignment & Real Traps Caught

### 2.1 Structural Shift & Unified Offline Workbench
Before finalizing Block 3 (`Theorem`), workbench calibration ([`Decision 003`](../../identity/profiles/silas_oren/decisions/003_calibrate_asciidoc_workbench_before_block3_theorem/decision_record.md)) unified two layers:
* **`[STANDARD OS BEDROCK]` Ruby & Packaging Unity:** Installing `asciidoctor-pdf 2.3.28` under `~/.local` pulled older `prawn 2.4.0` / `prawn-icon 3.0.0`, clashing with APT `/usr/lib/ruby/vendor_ruby/asciidoctor-pdf.rb` (`prawn 2.5.0` / `prawn-icon 3.1.0`). Removing the conflicting 6 user gems restored one clean APT `asciidoctor-pdf 2.3.19` provider paired with pure-Ruby user extensions (`asciidoctor-bibtex 0.9.0`, `asciidoctor-diagram 3.2.1`, `asciidoctor-lists 1.1.2`, `asciidoctor-reducer 1.1.2`, `asciidoctor-epub3 2.3.0`, `rouge 4.5.1`).
* **`[OMNICODE ENHANCEMENT]` `100`-Col Open-Border Policy:** Replaced rigid `143`-col `||` code walls with exact `100`-col horizontal `// ===` / `// ---` Ceilings & Floors carrying `tag::[]` / `end::[]` lookup seams and completely open side margins (`80/80` exact `100`-col borders across `40` balanced rooms, `0` lines `> 100`, `0` blank lines inside Block 1 header `L1..71`), enforced via root `.adocweave.toml` (`schema-version = 2`, `max-line-length = 100`) and `.vscode/settings.json`.

### 2.2 Nine Empirical `.adoc` Traps Caught Live

| Trap / Bug Observed | Symptom Under Tooling | Exact Root Cause & Verified Fix |
| :--- | :--- | :--- |
| **1. `{Toolchain, ...}` in `:doc-track:`** | `adocweave(undefined-attribute)` warning | Asciidoctor evaluated `{...}` inside header attr value; fixed via backslash escape `\{Toolchain, Validation, Ops & Publishing}`. |
| **2. `[local-targets] enabled = true` noise** | False `local-target-missing` / `unverifiable` on `icon:book[]` & `%3CTRACK%20N%3E` paths | `adocweave` could not resolve virtual icon targets or URL-encoded Track paths; set `local-targets.enabled = false` cleanly (Track 7 validator owns disk paths). |
| **3. `list-of::table[]` inside `footnote:[...]`** | Bare HTML exited `0` while silently severing the footnote at `]`; `asciidoctor-pdf --failure-level=WARN` failed cleanly | Inner `]` closed `footnote:[` early. **Proved permissive HTML compiles mask real bracket errors.** Replaced with safe prose names `list-of::table`, verifying `divs=1 refs=1`. |
| **4. Unescaped `include::` inside `[source,asciidoc]`** | Preprocessor tried opening sample chapter inside verbatim block | Even inside `----`, unescaped `include::` executes; prefixed cleanly with `\include::chapters/01_syntax.adoc[...]`. |
| **5. Backtick inline macro & `+...+` leaks** | Backticks did NOT suppress `footnote:[...]` or `<<anchor>>` (`2` bogus footnotes + dead xref), and `+...+` inside backticks rendered `...` | Replaced bare backticked macros with `` `+footnote:[...]+` `` / `` `+<<anchor>>+` `` and literal passthrough syntax with `` `pass:[+...+]` `` (`MISSING_INTERNAL_ANCHORS=[]`). |
| **6. Table 1 `2+\|` column bleed** | `"Legacy Closed .adoc Docs"` bled visually into `Border Style` | Replaced partial row span with explicit 4 aligned cells + full `4+a\|` summary row (`TABLE_1_ZERO_BLEED_OK`). |
| **7. Named entity `&times;` & bare `<=`** | Bare `<=` became double arrow glyph; `&times;` failed Prawn XML inline parser in PDF | Wrapped literal operators (`+<=+`) and used numeric XML entity `&#215;` inside PDF conditionals. |
| **8. `[source%unbreakable]` & diagram clutter** | `%unbreakable` on `[source]` triggered `adocweave(invalid-attribute)`; bare `-r asciidoctor-diagram` wrote `.asciidoctor/` + `.svg` into source tree | Kept `%unbreakable` on blocks (`[WARNING%unbreakable]`, tables, literals) and isolated all renders cleanly using `/tmp` `-a imagesoutdir` / `-a imagesdir` / `-a diagram-cachedir`. |
| **9. `88`-char `OMNI-SEAL-V2` in `100`-col header** | Full `:scripture-seal: OMNI-SEAL-V2:...` blew past `100` columns if unbroken | Split into `:seal-head:` + `:seal-body:` composed cleanly via `:scripture-seal: {seal-head}:{seal-body}`. |

---

## 3. Part B — `.adoc -> .pdf` Textbook Pagination, `// [PAGE NN]` & Chapter 0

### 3.1 Pass 1 Visual Defects -> Pass 2 Textbook Balance (`17 -> 16` Pages)
Simply compiling PDF cleanly at `exit 0` was only half the craft; reading the rendered `17`-page PDF (`439,448` B) page-by-page via `read_file` and `pdftotext -bbox` exposed two distinct failure layers:
1. **Pass 1 Layout & Typography Fixes:** Eliminated a split Table of Contents across two pages (`P02` now unbroken), widened the Admonition column grid (`cols="2,3,3,4"`) to stop `"Admonitio / n"` hyphenation, scaled the wireframe geometry schematic to a clean `74`-col print silhouette so lines stayed unbroken inside A4 margins, split math cleanly via `ifndef::backend-pdf[]` / `ifdef::backend-pdf[]` so raw TeX never printed into PDF, moved `3.3` bash `# <1>..<4>` callouts inward to stop gutter wrapping, and marked Table 3 `[%unbreakable]`.
2. **Pass 2 Textbook Whitespace Balance (Bringhurst Anti-Runt Rule):** Three sections spilled just `9–11` trailing lines onto mostly empty next sheets (`P09` `24.9%`, `P13` `20.9%`, `P16` `22.5%`). Grouping each claim with its companion table/bench/witness into **bounded cognitive spreads** and tightening wrapped prose cut those 3 ghost pages down cleanly to **`16` balanced pages (`445,213` B, `52.4%`–`99.7%` vertical fill, zero orphan headings or split blocks)**:
   * `P08` (`2.5` + `2.6` Fig. 1 SVG = `70.5%`) -> `<<<` -> `P09` (all of `2.7` + `T.8` = `61.3%`).
   * `P12` (all of `3.3` bench + callouts + witness = `76.5%`) -> `<<<` -> `P13` (`3.4` + `3.5` + Table 3 + `P.6` combined cleanly = `93.8%`, `46.7pt` bottom margin).
   * `P14` (`4.` Statements `1..4` = `52.4%`) -> `<<<` -> `P15` (`4.1` Consumers + all 4 `T4` Switch items + `1 Kings 15:9` seal = `78.3%`) -> `<<<` -> `P16` (`Appendix A` + `References` + Footnote `[1]` = `99.7%`).

### 3.2 `// [PAGE 01..16]` + Unix `man` Page Lineage + `.adoc -> .md` Bridge Discovery
* **Why `// [PAGE NN: ...]` Comments Matter:** Adding hidden `100`-col-safe `// [PAGE 01: ...]`..`// [PAGE 16: ...]` markers directly into `.adoc` binds `1D` source lines `1:1` to `2D` printed pages — giving humans surgical page navigation (`grep`), future CI spatial regression verification (`pdftotext -bbox`), and clean `1:1` training alignment for CPI-SI substrates.
* **Unix `man` Page Upgrade:** Pairing a fixed 5-Block slot contract (`Metadata -> Axioms -> Theorem -> Proofs -> Statement`) with single-source multi-target output (`HTML5`, `PDF`, `EPUB3`, `manpage`) mirrors McIlroy & Ossanna's original `nroff`/`troff` dual-output discipline while preserving dual-audience clarity.
* **Offline `.adoc -> .md` Probe (`asciidoctor` + `pandoc`):** Testing `asciidoctor -b docbook5` (`50,386` B XML, `exit 0`) piped into `pandoc 3.7.0.2 -f docbook -t gfm --wrap=none` (`536` lines, `30,871` B, `exit 0`) converted quotes, GFM alerts, pipe tables, task lists, footnotes, and sub/superscripts cleanly — while proving why a dedicated native Markdown wireframe (`validator/templates/md/document_wireframe.md`) + Rust `md.rs` auditor remain essential (Pandoc dropped `:attr:` Block 1 headers, `tag::[]`/`// [PAGE NN]` seams, and emitted raw `<div class="sidebar">`, `<span class="indexterm">`, and smart punctuation).

---

## 4. Measured Post-Final-Edit Verification Matrix

| Gate / Surface Checked | Observed Result | Exact Scope & Notes |
| :--- | :--- | :--- |
| Source hygiene & `100`-col open borders | `lines=1033`, `over100=0`, `cr=0`, `non_ascii=0`, `b1_blanks=0`, `STRUCTURAL_BORDER_COUNT=80` (`40/40` `tag::[]`/`end::[]` pairs), `PAGE_COMMENTS=16` | Verified directly across `validator/templates/adoc/document_wireframe.adoc` after final edit (`L71` closes Block 1) |
| `adocweave check --summary` | `errors=0`, `warnings=1`, `information=0`, `hints=0` | Sole warning is upstream `toc::[]` `L137 invalid-url-scheme` |
| Bare + `-r` HTML5 compile & purity | Bare `exit 0`, full `-r asciidoctor-diagram -r asciidoctor-lists` `exit 0`; `FOOTNOTE_COUNT_OK divs=1 refs=1`, `MISSING_INTERNAL_ANCHORS=[]` | Isolated via `mktemp -d`; zero `.asciidoctor/` or `.svg` files left in workspace |
| Chapter 0 PDF build + `read_file` audit | `PDF_EXIT=0`, `Pages: 16`, `Page size: 595.28 x 841.89 pts (A4)`, `File size: 445215 bytes`; all `16/16` pages inspected visually & matched `1:1` to `// [PAGE 01..16]` | Rendered at `omnicode/docs/document_wireframe.pdf` |
| Offline `docbook5 -> pandoc gfm` probe | `DOCBOOK_EXIT=0` (`50,386` B), `PANDOC_EXIT=0` (`536` lines, `30,871` B GFM) | Executed read-only in `/tmp` prior to Sprint Plan (`Decision 004`) |
| Pre-update Track 7 `omnicheck doc -v` | `checked=1 errors=12`, `VERDICT: -1:ROLLBACK` | Expected parity gap (`143`-col/`////`/`BLOCK N:` rules + `L309` single-line `//` comment link check) handing cleanly into Track 7 sprint plan |

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Exact Commands to Reproduce Process Telemetry & T4 Gates )
================================================================================
-->

## Block 4 (Audit): Re-Verification Commands & `T4` Gates

Run from `<OmniCode>/omnicode/` to reproduce every `.adoc`, HTML5, `adocweave`, and PDF metric recorded above (using isolated temp build outputs):

```bash
DOC="<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/validator/templates/adoc/document_wireframe.adoc"
TMPD="$(mktemp -d)" && trap 'rm -rf "$TMPD"' EXIT
adocweave check --summary "$DOC" || true
asciidoctor --failure-level=WARN -o "$TMPD/bare.html" "$DOC"
asciidoctor -r asciidoctor-diagram -r asciidoctor-lists \
  -a imagesoutdir="$TMPD/img" -a imagesdir="$TMPD/img" -a diagram-cachedir="$TMPD/cache" \
  --failure-level=WARN -o "$TMPD/full.html" "$DOC"
asciidoctor-pdf -r asciidoctor-diagram -r asciidoctor-lists \
  -a imagesoutdir="$TMPD/pdf" -a imagesdir="$TMPD/pdf" -a diagram-cachedir="$TMPD/cache" \
  --failure-level=WARN -o "docs/document_wireframe.pdf" "$DOC"
pdfinfo "docs/document_wireframe.pdf" | grep -E 'Pages:|Page size:|File size:'
```

| `T4` State | Observed Process Condition | Required Action |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | All structural, HTML, PDF, and `pdftotext` metrics match reported outputs after final edit | Lock in [`reports_registry.json`](../reports_registry.json) and feed Track 7 sprint execution |
| **`0:AWAIT`** | `omnicheck doc -v` reports legacy-policy mismatches pending Track 7 sprint execution | Keep Track 7 `errors=12` gap explicitly pinned until [`track7_adoc_and_md_validator_alignment_plan.md`](../../plans/completed/track7_adoc_and_md_validator_alignment_plan.md) runs |
| **`-1:ROLLBACK`** | `.asciidoctor/` clutter dropped in repo, broken footnote bracket, or `> 100`-col drift reappears | Clean stray artifacts immediately and re-run isolated Block 4 gate |
| **`NULL:HALT`** | Extrapolated page metrics or conflicting APT/user-gem Prawn libraries installed | Halt publishing; restore unified Ruby stack and re-measure live output |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Instantiation Ledger, Dissertation Seams & Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Using This Empirical Record Going Forward

1. **Author `.adoc` With PDF Eyes Open:** Always run isolated `asciidoctor-pdf --failure-level=WARN` alongside `adocweave check`, inspect visual spreads via `read_file` and `pdftotext -bbox`, and keep `// [PAGE NN: ...]` landmarks aligned before sealing multi-page guides.
2. **Respect Track Separation:** Reference this report directly during Stride 1 (`validator/templates/md/document_wireframe.md`) and Strides 2–6 of [`track7_adoc_and_md_validator_alignment_plan.md`](../../plans/completed/track7_adoc_and_md_validator_alignment_plan.md).

### `PROJECT` — Outward Dissertation & System Seams

1. **Feeds Master Dissertation Ch. 6 & Ch. 8:** Grounds dual-audience documentation architecture, multi-backend verification (`HTML` permissiveness vs. `PDF` strictness), Chapter 0 frontend/backend pairing, and CPI-SI `1D <-> 2D` spatial alignment inside [`cpi_si_foundations_and_living_architecture.adoc`](../../identity/treatise/cpi_si_foundations_and_living_architecture.adoc).
2. **Guides Active Track 7 Sprint Alignment:** Supplies the exact trap taxonomy (including single-line `//` comment link scanning and composed `OMNI-SEAL-V2` headers) for [`track7_adoc_and_md_validator_alignment_plan.md`](../../plans/completed/track7_adoc_and_md_validator_alignment_plan.md).
3. **Preserves Decision Context:** Connects [`Decision 003`](../../identity/profiles/silas_oren/decisions/003_calibrate_asciidoc_workbench_before_block3_theorem/decision_record.md) and [`Decision 004`](../../identity/profiles/silas_oren/decisions/004_record_track7_doc_alignment_plan_before_md_wireframe/decision_record.md) end-to-end without re-discovering workbench pitfalls.

### `RECORD` — Linked Anchors Inside `.agents/`

* Reports Charter & Registry: [`reports_charter.md`](../reports_charter.md), [`reports_registry.json`](../reports_registry.json)
* Graduated Plan & Decisions: [`track7_adoc_and_md_validator_alignment_plan.md`](../../plans/completed/track7_adoc_and_md_validator_alignment_plan.md), [`Decision 003`](../../identity/profiles/silas_oren/decisions/003_calibrate_asciidoc_workbench_before_block3_theorem/decision_record.md), [`Decision 004`](../../identity/profiles/silas_oren/decisions/004_record_track7_doc_alignment_plan_before_md_wireframe/decision_record.md)
* Host Telemetry & Treatise: [`hardware_calibration.json`](../../host/hardware_calibration.json), [`cpi_si_foundations_and_living_architecture.adoc`](../../identity/treatise/cpi_si_foundations_and_living_architecture.adoc)
* Cognitive BIOS Root Index: [`.agents/README.md`](../../README.md)

### `COMMIT` — Closing Seal

* **Zero Unverified Counts:** Every line count, byte size, fill percentage, and exit code above comes straight from observed session outputs.
* **No Stray Repo Artifacts:** Isolated `-a imagesoutdir` / `-a diagram-cachedir` paths remain mandatory for every diagram-enabled build.
* **Backend-to-Frontend Fidelity:** Treat rendered PDFs as Chapter 0 visual truth checking `1D` source craft.
* **Status:** `@created 2026-11-29` / `@updated 2026-11-29`, `VERIFIED_EMPIRICAL_RECORD (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
