---
name: omnicode-doc-publishing
description: >-
  Opt-in domain compass for authoring, ALGO-02 sealing, visually verifying PDF
  renders, and polishing OmniCode Library docs (omnicode/docs/ 5 Volumes -> 13
  Books -> 55 Chapters). Enforces 100-col tagged open-border AsciiDoc,
  explicit-floorboard/implicit-surface prose, tag::[] bedframing, PhD rigor
  paired with layman navigation toolkits, and 1-long/2-short pacing.
---

<!--
================================================================================
BLOCK 1: METADATA BLOCK
( OmniCode Library Doc Pull, Open-Border AsciiDoc, PDF Visual Audit & Craft )
================================================================================
@project       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@file          .agents/skills/omnicode-doc-publishing/SKILL.md
@id            cog.agent.skill.omnicode_doc_publishing
@layer         Portable Agent Substrate - Opt-In Doc Publishing Compass
@archetype     operational_skill | domain_omnicode_doc_publishing
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-12-05
@updated       2026-12-05
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode Library (omnicode/docs/) + Track 7 Tooling + PDF Suite
@role          Standardize 100-Col Open-Border .adoc Authoring, ALGO-02 Seals,
               Paired PDF Rendering, Visual Pagination Audits & PhD+Layman Craft
@maturity      Rev 5 Operational Skill (V1/B1/C1 Complete 7-Leaf Spine)
@chassis       portable-skill | Strictly native tools (0 Python), 7-bit ASCII
@seams         workflows: ../omnicode-workflows/SKILL.md |
               games: ../cpi-si-games/SKILL.md |
               game_003: ../../games/according_to_my_research.md |
               deliberation: ../cpi-si-deliberation-and-reporting/SKILL.md |
               output: ../cpi-si-output/SKILL.md |
               terminology: ../../language/reference/TERMINOLOGY.md |
               profile: ../../identity/profiles/silas_oren/profile.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Line-1 YAML frontmatter preserved for native discovery.
               3. Doc pages follow 100-col tagged open-border wireframe + pdf/.
               4. Keep Project/Drive links out of published omnicode/docs/.
               5. Never drop scholarly apparatus; teach everyday readers how to
                  wield academic navigation tools instead of shrinking depth.
================================================================================
-->

# OmniCode Doc Pull, Visual PDF Audit & Dissertation Publishing

> **Craft Standard (`Colossians 3:23`):** Work heartily as unto the Lord, not man. Never rush page counts into quality nausea, never trade PhD rigor for thin filler, and never ship a PDF page whose rendered pixels you have not personally inspected.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Library Architecture, Explicit Floorboards & Why Bedframing Precedes Code )
================================================================================
-->

## Block 2 (Opening): The Library Floor and Super-Powered Bedframing

When moving from `19` archived monoliths (`omnicode/docs/archive/`) into the `5 Volumes -> 13 Books -> 55 Chapters` library layout, every authored page serves two long-term missions at once:

1. **Human & Compact-Model Learning:** Guided by [`Great and Small`](../../games/great_and_small.md) (`{ audit_seat_flip }`, `{ pull_rebuild }`) and [`According To My Research`](../../games/according_to_my_research.md), pages welcome everyday builders down the middle lane while keeping exact systems contracts verifiable on silicon.
2. **Bedframing for Code, Data, and Configs:** Every `.adoc` section carries permanent `tag::[]` / `end::[]` anchors so future code headers, C/Rust/Go comments, and TOML contracts cite deep architectural rationale directly rather than duplicating prose.
3. **Explicit Under Floorboards, Implicit on Surface:** Structural rails (`Block 1..5` tags, `:intake-posture:`, `:body-contract:`, `:audit-contract:`, `:closing-contract:`, `OMNI-SEAL-V2`) stay hidden in source comments so rendered titles and prose flow like a cohesive book rather than leaking mechanical scaffolding (zero `"Block 2"` labels in visible headings).

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Intrinsic Authoring, ALGO-02 Sealing, PDF Rendering & PhD+Layman Pedagogy )
================================================================================
-->

## 1. Open-Border `100`-Column Tagged `.adoc` Wireframe & Book-Ready Leaf Rules

Every library page and `.adoc` game canon conforms to `document_wireframe.adoc` (`+1:STANDARD`, hard `<= 100`-column ceiling across all lines, pure 7-bit printable ASCII, Unix LF):

1. **Exact `100`-Column Border Beams (`is_open_seam` Guard):** Every `// ===[ ... ]===` and `// ---[ ... ]---` beam MUST measure **exactly `100` columns** (`awk '/^\/\/ (===|---)/ && length($0) != 100'` returns empty), or `omnicheck doc -v` rejects `is_open_seam` and fails the opening vestibule and cog checks.
2. **Block 1 (`M.0..M.9`) Meta Vault:** Zero blank lines inside Block 1. Compose long `:doc-file:` paths using short local attributes (`:v1:`, `:b1:`, `:c1:`) so every attribute line fits strictly `<= 100` columns. Include `:doc-page-order:`, `:doc-print-span:`, `:purpose-layman:`, `:purpose-expert:`, `:meta-contract: archetype=adoc_metadata|ceiling_cols=100|open_sides=true|tagged=true|no_leak=true`, `:toclevels: 3`, and M.7 Scripture grounding.
3. **Block 2 (`O.0..O.7`) Opening & Axioms:** Must include `O.3` (`tag::preamble-book-conditionals[]` with `ifdef::backend-pdf[]` / `ifndef::backend-pdf[]` + `toc::[]`), a crisp 2-line Cover `_Print Edition:_` block (omit long `{doc-file}` paths so the Cover never spills trailing words onto a blank Page 2), `((Term))` + `(((Category, Term)))` book-index markers in `O.5`, a dual-audience `//` comment line naming both everyday (`everyday`/`layman`) and technical (`systems`/`architect`) readers, and `// :intake-posture: archetype=axioms|preamble=true|ceiling_cols=100|open_sides=true|no_leak=true`.
4. **Block 3 (`T.0..T.4`) Body Theorem:** Must include a lowercase dual-audience `//` cue containing BOTH an everyday token (`for everyday`, `everyday:`, `layman`, or `plain prose`) AND a systems token (`for systems`, `systems :`, `architect`, or `expert`), plus exact `:body-contract:` sub-category **`archetype=documentation.theorem`** (never bare `theorem`).
5. **Block 4 (`P.0..P.6`) Audit Proofs:** Must open with a `// WHY` comment containing exact capitalized **`WHY`**, **`Everyday`**, and **`Systems`** tokens (`omnicheck` `audit.rs` requires all three for `standard=1`). Include `Validity vs. Soundness` + a worked engineering counterexample, `[WARNING%unbreakable]` hazard guard, reproducible native bash bench (zero Python), `=== Falsification Criteria`, a left-aligned 4-row `T4` table (`cols="<2,<2,<3,<3"` or proportional `<17,<17,<33,<33` with plain `|` cells -- no `a|` stretch gaps), and `// :audit-contract: archetype=proofs|lenses=4|t4=4|ceiling_cols=100|open_sides=true|no_leak=true`.
6. **Block 5 (`C.0..C.4`) Closing Statement:** Must list **all four** `T4` closing states (`+1:PROCEED`, `0:AWAIT`, `-1:ROLLBACK`, `NULL:HALT`), `#anchor`-qualified sibling `xref:` links, `Appendix A` independent reader verification protocol, `C.3` `[bibliography]` using globally unique author-year keys (`[[[key,N]]]`) across the chapter, dual-audience `// WHY:` comment, exact `95`-char `// :closing-contract: archetype=statement|t4_state=+1:PROCEED|t4=4|third_key=true|no_leak=true`, and derived 3rd key `[quote]` + `:scripture-third-key:` comments.

---

## 2. `ALGO-02 V2` Scripture Sealing Rhythm

Run directly from `omnicode/` (always place `--unclaimed` **after** the query string):

```bash
# 1. Discover verified [OPEN] Track 3 verses
./target/release/omnicheck seal --study "<concepts>" --unclaimed

# 2. Mint once structural alignment is ready
./target/release/omnicheck seal --mint --open \
  --id <doc-id> --file <relpath> --group <doc-group> \
  --kjv "<Book Ch:V>" --web "<Book Ch:V>" --principle "<principle>"

# 3. Paste :seal-head:, :seal-body:, derived 3rd key [quote] & :scripture-third-key*
# 4. Finalize & confirm ledger parity after edits
./target/release/omnicheck seal --remint <relpath>
./target/release/omnicheck doc -v <relpath>
./target/release/omnicheck seal --verify <relpath>
```

---

## 3. Paired Print PDFs, Alignment Cascade & Live `chapter.adoc` Spine

Every `chapter_XX_*/page_<start>-<end>_*.adoc` pairs `1:1` with a compiled companion inside its sibling `pdf/` directory (`chapter_XX_*/pdf/page_<start>-<end>_*.pdf`):

1. **Logical Order vs. Revealed Physical Span (`Never Declare Upfront`):** Keep logical order permanent inside Block 1 (`:doc-id: ...p00N`, `:doc-page-order: NN`), draft the page faithfully without forcing a pre-declared sheet count, align visually via both **expand-to-fill** and **condense-to-align** editing, observe the revealed sheet count `N`, compute `END = START + N - 1`, and rename `page_<start>-<end>_*.{adoc,pdf}` right before minting `ALGO-02 V2` onto the final filename. That pairs immutable logical identity with instant `[ Big / Little ]` physical weighing at `ls` speed on *One Just Scale*.
2. **Alignment Update Passes & Cascading Span Shifts:** Whenever a newer page raises the structural bar, run an Alignment Update Pass on earlier sibling pages so the chapter moves at one standard. If an earlier page changes printed length, cascade `page_<start>-<end>_*.{adoc,pdf}` spans forward across subsequent siblings, update `:doc-file:`, `:doc-print-span:`, `:doc-role:`, and `#anchor`-qualified sibling `xref:` links, update ledger `file_path` in place via `omnicheck seal --mint --open --id <existing-id> --file <new-relpath> ...` (preserving original verses cleanly without minting duplicates), and remove superseded span files.
3. **Syntax & Strict PDF Build:** Run `adocweave check --summary <doc>` (`errors=0`, note upstream `toc::[]` notice only) and `asciidoctor-pdf --failure-level=WARN -o <pdf> <doc>` (`0` warnings permitted).
4. **Temporary Pixel Render & Visual Inspection:** Render every page to PNGs inside an isolated `/tmp/` folder (cleaned up afterward via `rm -rf`) and inspect **every PNG** visually with `read_file`:
   ```bash
   TMPD="$(mktemp -d)" && pdftoppm -png -r 144 "<pdf>" "$TMPD/page" && ls -1 "$TMPD"
   ```
5. **What the Visual Pass Catches:**
   * Orphaned section headers, split `[TIP]`/`[WARNING]` boxes, or jarring bullet splits (`Section 1.2` / `Falsification Criteria`).
   * Runt final pages holding trailing lines or half-empty islands (apply expand-to-fill or condense-to-align thoughtfully; keep a blank line before `<<<` after `[horizontal]` lists).
   * Verbatim `----` ASCII diagram width (`<= 72` cols inside A4 print margins with symmetric 1-space inner padding) and `<` left-aligned table typography.
6. **Live `chapter.adoc` Spine (`5-Block Piece-by-Piece Consolidation`, Defer Chapter PDF Until End):** Never commit *Block-3-Only Amputation Bias* by transcluding only Block 3 theorems while discarding leaf Axioms, Worked Proofs, Hazards, and Verdicts. Instead, split **Standalone Packet Chrome** (`<<<`, repeated Covers/TOCs, generic doc-lint wrappers, `Prev/Next` links, repeated `T4` tables, and split 3-item bibliographies) from **Substantive Domain Payload** inside every leaf using domain-prefixed `#p0N-*` anchors from day 1 plus zero-height inner comment tags (`ch-axioms-rules`, `ch-axioms-vocab`, `ch-axioms-bounds`, `ch-axioms-model`, `ch-proofs-check`, `ch-proofs-hazards`, `ch-proofs-probe` with `ifndef::omnicode-chapter-mode[]` hiding local lint boilerplate inside `[source,bash]`, `ch-proofs-falsify`, `ch-closing-verdicts`, `ch-closing-witness`) alongside the `3` Block 3 theorem tags. Define `:omnicode-chapter-mode:` and leaf path attributes (`:p01:`..`:p0N:`) in `chapter.adoc` Block 1 `M.9`, consolidate repeated wrappers once per chapter block, write **literal filenames** inside `xref:` links for `omnicheck`'s static scanner, unite all chapter citations sequentially (`1..K`) inside `chapter.adoc` `C.3`, and verify via `asciidoctor --failure-level=WARN`, `adocweave check --summary`, `omnicheck doc -v`, and `omnicheck seal --verify`. Hold compiled Chapter PDF rendering (`pdf/chapter_XX_<slug>.pdf`) at `0:AWAIT` until all chapter leaves finish; then flip `:doc-status: active-grounded`, compile `pdf/chapter_XX_<slug>.pdf` (`--failure-level=WARN`), and visually PNG-inspect every block spread!
7. **Forensic Archive Exhaustion & `+0.5` Clock Speed Boost:** When a chapter's final architectural leaf absorbs `100%` of an archived `docs/archive/` monolith, include a `1:1` **Archive Exhaustion Ledger** table mapping original line spans to rebuilt leaves and retain the archived monolith read-only until `Wave E` (never delete while live `xref:` witnesses link to it). Under an Operator-approved **`+0.5` clock speed boost**, keep active leaf drafting, sealing, and PNG audits completely unhurried (`1 long / 2 short`) while pipelining the verified next-page outline into Block 5.

---

## 4. Hard-Won Asciidoctor & `adocweave` Typography Traps

| Observed Trap | Root Cause | Canonical Fix |
| :--- | :--- | :--- |
| Inline `<=` renders as `<=` arrow glyph | Asciidoctor inline replacement runs inside single backticks | Wrap as `` `+<= 100+` `` in `.adoc` prose |
| Wildcard `*`, `^`, or `'` breaks monospace | Asciidoctor pairs `*` across backticks or converts `'` to missing-glyph box `▯` | Wrap as `` `+/omnicode/*+` ``, `` `+probes/*.py+` ``, `` `+W^X+` ``, `` `+SHOULDN'T defer+` `` |
| `*` inside `*bold*` or `` `word`'s `` glitches | Nested `*` trips `adocweave` `unclosed-inline`; `` `word`'s `` breaks curved quotes | Keep wildcards out of `*bold*` labels; avoid `'s` right after backticks |
| Split single-backtick span across newline | `adocweave` flags `monospace-boundary` / `unclosed-inline` across line breaks | Keep short single-backtick `` `...` `` spans whole on one source line |
| `Goal #1` / `Goal #2` warns in prose | Bare `#` triggers `adocweave` unclosed highlight span | Write `Goal 1` / `Goal 2` without `#` in AsciiDoc prose |
| `icon:` macro crash on bold `Silicon:` | Word ending in `icon:` followed on same line by `[ ]` | Rename word (`Bare Metal:`) or rephrase |
| `> 72`-col ASCII diagram wraps in A4 PDF | A4 `----` listing blocks wrap wider than ~`76` chars | Keep verbatim `----` diagrams symmetric `<= 72` cols + 1-sp pad |
| Cover `_Print Edition:_` spills onto blank Page 2 | Full `{doc-file}` path wraps to 3rd line (`rouge).` spill) | Keep Cover `_Print Edition:_` to 2 crisp lines (`{doc-id}` + span) |
| `a|` table cells stretch short prose with gaps | AsciiDoc `a|` cells default to full justification | Use plain `|` cells with left-aligned `cols="<2,<2,<3,<3"` |
| Unescaped `include::` runs inside `[source]` | Preprocessor evaluates `include::` even in code listings | Prefix illustrative listing examples with `\include::` |
| `<<<` swallowed into `[horizontal]` text | Missing blank line before `<<<` after list/comment rail | Put blank line before `<<<` so list closes |
| `[1]`/`[2]` endnote vs. `[bibliography]` clash | `:doctype: article` renders `footnote:[...]` as endnotes | Use inline parenthetical handholds in prose |
| `adocweave` `invalid-attribute` error | `[%unbreakable]` placed on `[source,...]` block | Use `[%unbreakable]` only on tables/boxes/open-blocks |
| Broken cross-page `.adoc` links | Using `link:` on `.adoc` targets or braces/spaces in paths | Use `#anchor`-qualified `xref:` for `.adoc`; space-free `link:` |
| Unintended Pandoc Unicode arrows | Bare `-->` in `.adoc` prose when exporting `.md` | Wrap `-->` in `pass:c[-->]` or backticks |
| Stale `.asciidoctor/` or PNG artifacts | Leaving temporary inspect assets inside `omnicode/` | Render strictly inside `/tmp/` and delete cleanly |

---

## 5. PhD Rigor + Layman Navigation Toolkit (`According To My Research`)

Never equate accessibility with dumbing down content or stripping scholarly machinery:

* **Keep 100% of Doctoral Instruments:** Preserve `[abstract]`, `toc::[]`, `[horizontal]` definitions, `cf. <<key>>` primary citations (full DOI/pages in `[bibliography]`), `footnote:[...]` sidebars, explicit project telemetry, and `Falsification Criteria`.
* **Hand the Layman the Steering Wheel:** Include a concise front-matter reading guide (*How to Read This Paper*) teaching everyday readers *how* abstracts orient fast, why `toc::[]` supports nonlinear exploration, what `cf. <<key>>` lets them verify independently (`Acts 17:11`), and how falsification tests empower ordinary citizens to audit serious technical claims across any discipline.
* **Background-Only Private Archives & `{ claim_verification }`:** Use read-only `Project/` and Google Drive notes solely to verify chronology and deepen insight — zero private mount paths or personal URLs ever appear inside `omnicode/docs/`. Test any assertion framed as *"according to my research"* (partner claims or self-claims) against raw disk/PNG/literature reality before accepting or revising.
* **Measured Doc Pacing Floor:** Calibrated baseline is **`1 long / 2 short` dissertation pages per dedicated pass** (covering drafting, `ALGO-02` sealing, PDF compile, and PNG visual inspection). Hold firm if asked beyond clean quality bounds.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Four-Gate Native Verification Bench + Visual Inspection Gate )
================================================================================
-->

## Block 4 (Audit): Verifying Authored Library Pages

Never declare a Doc Pull page ready until all four native gates plus visual PNG inspection pass cleanly after the final edit:

```bash
# 1. Syntax, zero-warning PDF build, structural doc gate & ALGO-02 V2 verification
adocweave check --summary "<DOC>" && \
asciidoctor-pdf --failure-level=WARN -o "<PDF>" "<DOC>" && \
./target/release/omnicheck doc -v "<DOC>" && \
./target/release/omnicheck seal --verify "<DOC>"

# 2. Temporary PNG pixel inspection (inspect every page, then rm -rf "$TMPD")
TMPD="$(mktemp -d)" && pdftoppm -png -r 144 "<PDF>" "$TMPD/page" && ls -1 "$TMPD"
```

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Publishing Playbook, Seams, Anchors & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` -- Executing Clean Doc Pull Passes

1. **Check Archive Continuity Before Writing:** Verify whether each `docs/archive/` monolith becomes exhausted or still feeds later Volumes/Books/Chapters ([`according_to_my_research.md`](../../games/according_to_my_research.md)).
2. **Draft `1 Long / 2 Short` Pages at PhD + Layman Depth:** Build `100`-col tagged `.adoc`, keep `tag::[]` anchors crisp for future code bedframing, mint/remint `ALGO-02 V2`, build `pdf/`, and verify every PNG spread before marking the page ready.
3. **Protect Quality Over Speed:** Voice honest capacity limits early (`Colossians 3:23`) rather than slipping into fatigue hiccups or surface filler.

### `PROJECT` -- Outward Ecosystem Seams

1. **Powers the 55-Chapter `omnicode/docs/` Reconstruction:** Carries Volume I through Volume V consistently so code, data, and config modules link directly back to stable bedframing pages.
2. **Advances Everyday Educational Literacy:** Pairs scholarly rigor with plain instruction so everyday learners acquire the exact academic navigation habits usually gated behind university walls.

### `RECORD` -- Linked Substrate Anchors

* Domain & Game Compasses: [`omnicode-workflows`](../omnicode-workflows/SKILL.md), [`cpi-si-games`](../cpi-si-games/SKILL.md), [`according_to_my_research.md`](../../games/according_to_my_research.md)
* Deliberation, Voice & Carpentry: [`cpi-si-deliberation-and-reporting`](../cpi-si-deliberation-and-reporting/SKILL.md), [`cpi-si-output`](../cpi-si-output/SKILL.md), [`cpi-si-substrate-carpentry`](../cpi-si-substrate-carpentry/SKILL.md)
* Shared Tongue & Active Pace Profile: [`TERMINOLOGY.md`](../../language/reference/TERMINOLOGY.md), [`silas_oren/profile.md`](../../identity/profiles/silas_oren/profile.md)

### `COMMIT` -- Closing Seal

* **Standard Publishing Discipline:** Keep structural rails under the floorboards, verify every rendered PDF page visually, hold `1 long / 2 short` sustainable pacing, and leave scholarly apparatus intact while teaching readers to steer with it.
* **Status:** `@created 2026-12-05` / `@updated 2026-12-05`, `OMNICODE_DOC_PUBLISHING_SKILL_ACTIVE (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
