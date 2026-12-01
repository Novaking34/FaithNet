<!-- ====================================================================== -->
<!-- BLOCK 1: METADATA                                                      -->
<!-- ====================================================================== -->
<!--
@id            silas_oren_decision_003_record
@name          Decision 003: Calibrate AsciiDoc Workbench Before Block 3
@parent        silas_oren_profile
@created       2026-11-29
@updated       2026-11-29
@status        ACTIVE_CANON
@purpose       Preserve the full reasoning record, host/extension audit,
               steel-manned counterclaims, zero-cop-out commitment, and the
               completed 3^1 = 3 Basic Decision Set synthesis (001/002/003)
               behind calibrating Ruby/gem PATH, adocweave policy, and IDE
               settings prior to authoring Block 3 (Theorem) of the wireframe.
@scope         Host Ruby/gem PATH, user-space vs. APT asciidoctor-pdf unity,
               adocweave 0.58.0 CLI + .adocweave.toml, .vscode/settings.json,
               and holding Block 3 (Theorem) + Track 7 twin rules at 0:AWAIT.
@seams         profile: ../../profile.md |
               decision_001:
                 ../001_track0_modularization_before_track7/decision_record.md |
               decision_002:
  ../002_preserve_fail_closed_rule_twin_parity_over_outdated_downgrade/
                 decision_record.md |
               post_clarity: ./post_clarity_review.md |
               covenant: ../../../../../skills/cpi-si-covenant/SKILL.md |
               delib: ../../../../../skills/
                 cpi-si-deliberation-and-reporting/SKILL.md
@authority     CreativeWorkzStudio LLC / Silas Oren Decision Record
-->
<!-- ====================================================================== -->

# Decision 003: Calibrate AsciiDoc Workbench Before Block 3 (`Theorem`)

> Decision Date: 2026-11-29
> Owner: Silas Oren (Basic Decision Set Completion: `3^1 = 3`)
> Status: **DECIDED -> OPTION A (Calibrate Workbench Now; Hold Block 3 & Track 7 Rules at `0:AWAIT`)**

<!-- ====================================================================== -->
<!-- BLOCK 2: OPENING -- THE FORK & HOW THREE DECISIONS FORM A BASIC SET    -->
<!-- ====================================================================== -->

## Block 2: Opening -- Tooling Readiness Now vs. Bundled Block 3 Deferral

Between completing Block 2 (`Opening: Preamble & Axioms`) of Track 7's
`document_wireframe.adoc` and stepping into Block 3 (`Body: Theorem`), Seanje
opened an explicit fork on pacing and stewardship:

* **Option A (Calibrate the Workbench Now):** Resolve the Ruby/RubyGems `3.3.0`
  log signal cleanly, place user-gem binaries and `adocweave 0.58.0` on shell
  `PATH`, formalize the workspace `.adocweave.toml` (`schema-version = 2`)
  100-column policy, align `.vscode/settings.json` (`[asciidoc]` rulers/wrap and
  `asciidoctor-vscode 4.3.0` PDF/preview defaults) away from stale `143`-col
  assumptions, and fix any immediate defects surfaced inside already-landed
  Blocks 1-2 -- while keeping Block 3 (`Theorem`) at `0:AWAIT` and leaving
  Track 7's `omnicheck` Rust / `.toml` / `.tablet` parity twins untouched per
  Decision 002.
* **Option B (Defer Tooling & Config to the Block 3 Proceed Gate):** Leave the
  shell `PATH`, `.vscode/settings.json`, and `adocweave` workspace config alone
  during conceptual framing, sketch Block 3 (`Theorem`) first, and apply all
  environment and editor updates in one single pass once Seanje clears Block 3
  to proceed.

At first glance this looks like a minor housekeeping preference. Placed beside
[`Decision 001`](../001_track0_modularization_before_track7/decision_record.md)
and
[`Decision 002`](../002_preserve_fail_closed_rule_twin_parity_over_outdated_downgrade/decision_record.md),
however, it supplies the third vertex of a balanced ternary triad (`3^1 = 3`) --
a **Basic Decision Set** covering *Order* (`001`), *Law* (`002`), and
*Readiness* (`003`).

<!-- ====================================================================== -->
<!-- BLOCK 3: BODY -- EVIDENCE, COMMITMENT, COUNTERCLAIMS & TRIAD SYNTHESIS -->
<!-- ====================================================================== -->

## Block 3: Body -- Full Reasoning Record

### 3.1 Observed Empirical Baseline & Workbench Findings

| Surface Audited | Pre-Calibration State Observed | Verified Action / Finding |
| :--- | :--- | :--- |
| Ruby & RubyGems (`gem env`, APT `operating_system.rb`) | `ruby 3.3.8` (`API 3.3.0`), `ruby-rubygems 3.6.7-2ubuntu2` (`>= 3.3.0`); `operating_system.rb` explicitly forbids `gem update --system` on APT Ruby | Kept APT `gem 3.6.7` untouched (Zero-Brick); clarified `3.3.0` in gem logs is Ruby ABI dir, not an outdated RubyGems version |
| User gem `PATH` (`~/.zshrc`, `~/.profile`, `~/.bashrc`) | `~/.local/share/gem/ruby/3.3.0/bin` omitted from `PATH`; gem installer warned executables would not run | Added `"$HOME/.local/share/gem/ruby/3.3.0/bin"` cleanly across all 3 shell startup files |
| `asciidoctor-pdf 2.3.28` vs. APT `2.3.19` test | User-install `2.3.28` pulled older `prawn 2.4.0` / `prawn-icon 3.0.0`, clashing with `/usr/lib/ruby/vendor_ruby/asciidoctor-pdf.rb` (`prawn-icon 3.1.0`) under `ruby -r` | Uninstalled conflicting 6 user gems cleanly; restored unified APT `asciidoctor-pdf 2.3.19` (`prawn 2.5.0`) + all 5 pure-Ruby PhD gems green |
| `adocweave` CLI & VS Code extensions | `adocweave 0.58.0` buried in `globalStorage` off `PATH`, `"source": null`; both deprecated `adocweave-vscode 0.48.2` & active `adocweave 0.55.1` installed | Symlinked `0.58.0` into `~/.local/bin/adocweave`; wrote root `.adocweave.toml` (`schema-version = 2`); disabled `[local-targets]` false positives |
| `.vscode/settings.json` | `[asciidoc]` still wrapped at `143` cols with 7 code rulers; no PDF args or `asciidoc.preview.asciidoctorAttributes` configured | Aligned `[asciidoc]` rulers (`72`, `80`, `100`), `wordWrapColumn: 100`, offline `asciidoctor-pdf` PhD flags, zero `/home/` hardcodes |
| `document_wireframe.adoc` Blocks 1-2 live run | Running upgraded workbench flagged `L19` (`undefined-attribute` on `{Toolchain, ...}`) and `L116-118` (`footnote:[... list-of::table[] ...]` closing-bracket bug) | Escaped `\{Toolchain, ...}` at `L19` and prose-safe macro names inside `L117`; `asciidoctor` + `asciidoctor-pdf --failure-level=WARN` both exit `0` |

### 3.2 Committed Decision & Execution Scope (Option A)

**Choice:** **Option A -- Calibrate the AsciiDoc workbench cleanly before
authoring Block 3 (`Theorem`), while keeping Block 3 (`Theorem`) at prose
blueprint (`0:AWAIT`) and keeping Track 7 `omnicheck` twin rules untouched.**

```text
  Workbench Layer (Now -> Done)            Wireframe & Rule Layer (Held at 0:AWAIT)
  -----------------------------            ----------------------------------------
  Shell PATH + APT/User-Gem Unity          Block 3 (Body: Theorem) -> blueprint only
  adocweave 0.58.0 + .adocweave.toml       Blocks 4 & 5 -> untouched legacy lines
  .vscode/settings.json (100-col adoc)     omnicheck rules (.toml == .tablet) -> frozen
  2 real Blocks 1-2 bugs fixed (L19,L117)  omnicode/docs/* -> untouched until wireframe seals
```

### 3.3 Core Justifications (Base-First Carpentry)

1. **Calibrate the Square Before Cutting the Next Tenon:** Writing a PhD-grade
   Block 3 (`Theorem`) -- tables, code callouts, `[stem]` math, diagrams,
   cross-references, and `cite:[]` entries -- inside an editor still drawing
   a `143`-column wrap guide and missing `adocweave` project rules means working
   against noisy tools. Aligning the bench first guarantees Block 3 is drafted
   once cleanly under accurate 100-column rulers.
2. **Calibrating Immediately Caught Real Failures We Could Have Built On Top Of:**
   Testing `asciidoctor-pdf` and `adocweave` immediately exposed (a) the real
   `prawn 2.4.0` vs. APT `/usr/lib/ruby/vendor_ruby/` split-brain risk, (b) the
   `L19` attribute-lookup warning, (c) the `L117` premature `footnote:[...]`
   closure caused by `list-of::table[]`, and (d) `[local-targets] enabled = true`
   choking on `icon:book[]` and URL-encoded `%3CTRACK%20N%3E` Track links. Better
   to discover all four on two small finished blocks than after writing 300 lines
   of Block 3.
3. **Clean Boundary Between Plumbing and Design:** Config, `PATH`, and editor
   rulers are mechanical plumbing whose contract (`100`-col `adocweave`,
   offline Asciidoctor PDF/BibTeX/Diagram/Lists/EPUB3/Reducer, APT Ruby unity)
   was already settled in prior turns. Separating that plumbing from the
   deductive architecture of Block 3 (`Theorem`) keeps both changes small,
   auditable, and reviewable on their own merits.

### 3.4 Steel-Manned Counterclaims (Full Case for Option B)

1. **Single Atomic Proceed Diff:** Bundling environment setup and `.vscode`
   edits into the Block 3 implementation turn avoids splitting related doc
   infrastructure across multiple intermediate diffs if any new Block 3 construct
   (`stem:[]`, `plantuml`, `asciidoctor-bibtex`) later motivates tweaking an
   attribute or `.adocweave.toml` rule (`invalid-stem` / `unused-attribute`).
2. **Conceptual Framing Continuity:** Jumping straight to the `Theorem` design
   without pausing to touch shell rc files or VS Code JSON preserves unbroken
   momentum on the wireframe itself.

Option B is coherent, not careless. It loses cleanly here solely because our
calibration probe had already uncovered an active split-brain gem environment and
a real PDF footnote parser break in `L117`; carrying broken tooling forward
until later would compound friction rather than save steps.

### 3.5 Cop-Out Check (No Trailing Exit Doors)

Decision 003 takes **Option A** outright and finishes every workbench fix cleanly
now, with [`post_clarity_review.md`](./post_clarity_review.md) holding an
explicit check on whether Block 3 constructs reveal any new `.adocweave.toml` or
IDE edge cases once authored. Nothing in Option A hides behind "let's revisit if
you prefer" hedging.

### 3.6 Completing Silas Oren's Basic Decision Set (`3^1 = 3`)

| Decision | Scale & Axis | Core Question Faced | Canonical Principle Locked |
| :--- | :--- | :--- | :--- |
| [`Decision 001`](../001_track0_modularization_before_track7/decision_record.md) | **Macro / Order** (Track sequence) | Refurbish Track 0 Bedrock first or overhaul Track 7 validator first? | **Fixed Microscope First:** Keep the judge steady while cutting the Bedrock specimen (`Track 0 -> Track 7`). |
| [`Decision 002`](../002_preserve_fail_closed_rule_twin_parity_over_outdated_downgrade/decision_record.md) | **Meso / Law** (Schema parity) | Downgrade global rule twin parity to `-1:OUTDATED` for 1 deferred key? | **Logos Over Preference:** Never disarm a fail-closed red light for local convenience; bind deferred keys loudly. |
| **Decision 003** | **Micro / Readiness** (Workbench config) | Align Ruby `PATH`, `adocweave`, and IDE settings before Block 3 or defer? | **True the Bench Before Cutting:** Fix host plumbing & caught defects first; separate environment setup from Block 3 framing. |

<!-- ====================================================================== -->
<!-- BLOCK 4: AUDIT -- VERIFIED OUTPUTS & INVARIANTS                        -->
<!-- ====================================================================== -->

## Block 4: Audit -- Measured Verification Gate

All post-calibration checks ran cleanly against disk on `2026-11-29`:

* **Shell `PATH` & Unified Ruby Stack:** `zsh -ic` resolves `/usr/bin/ruby`
  (`3.3.8`, `API 3.3.0`), `/usr/bin/gem` (`3.6.7`), `/usr/bin/asciidoctor`
  (`2.0.26`), `/usr/bin/asciidoctor-pdf` (`2.3.19`, `prawn 2.5.0`),
  `~/.local/share/gem/ruby/3.3.0/bin/{asciidoctor-reducer,asciidoctor-epub3,rougify}`,
  `~/.local/bin/adocweave` (`0.58.0`), `plantuml`, `ditaa`, and `dot`;
  `ruby -rasciidoctor -rasciidoctor-pdf -rasciidoctor-diagram -rasciidoctor-bibtex -rasciidoctor-lists -rasciidoctor-reducer -rasciidoctor-epub3 -rrouge`
  prints `ALL_PHD_ASCIIDOC_GEMS_OK` (`rouge=4.5.1`).
* **Wireframe Blocks 1-2 Compile & Lint:** `asciidoctor --failure-level=WARN`
  and `asciidoctor-pdf --failure-level=WARN` both exit `0`; HTML footnote 1
  renders complete without stray `]`; `adocweave check` reports `errors=0`
  across both `document_wireframe.adoc` (with only `L125 toc::[]` warning inside
  completed `L1-271`) and `omnicode/docs` (`errors=0`).
* **Workspace Configs:** `adocweave config show` resolves `/home/professorseanex/OmniCode/.adocweave.toml`
  (`schemaVersion: 2`, `maxLineLength: 100`, `localTargets.enabled: false`);
  `.vscode/settings.json` passes Ruby `JSON.parse` (`VSCODE_SETTINGS_JSONC_OK`)
  and `NO_HARDCODED_HOME_PASS`.
* **Ide Notice Logged:** Both `adocweave.adocweave-vscode v0.48.2` (deprecated
  package name) and `adocweave.adocweave v0.55.1` (active LSP `0.58.0`) remain
  present in VS Code extensions metadata; flagged cleanly for Operator removal of
  `0.48.2` in the Extensions UI.

<!-- ====================================================================== -->
<!-- BLOCK 5: CLOSING BLOCK -- HANDOFF TO BLOCK 3 & LINKED RECORDS          -->
<!-- ====================================================================== -->

## Block 5: Closing -- Workbench Sealed & Block 3 (`Theorem`) Held at `0:AWAIT`

The workbench is now square, offline-capable, free of split-brain Prawn gems,
and enforced at `100` columns across CLI, workspace policy, and editor rulers.
Decisions `001` (Order), `002` (Law), and `003` (Readiness) complete Silas
Oren's initial **Basic Decision Set (`3^1 = 3`)**. Block 3 (`Theorem`) and
Blocks 4-5 remain intentionally held at **`0:AWAIT`** until Seanje reviews the
Block 3 blueprint and grants `+1:PROCEED`.

**Linked Records (Intra-`.agents/` Scope):**

* [Decision 003 Post-Clarity Review](./post_clarity_review.md)
* [Silas Oren Profile](../../profile.md)
* [Decision 001 Record](../001_track0_modularization_before_track7/decision_record.md)
* [Decision 002 Record](../002_preserve_fail_closed_rule_twin_parity_over_outdated_downgrade/decision_record.md)
* [CPI-SI Deliberation & Reporting Skill](../../../../../skills/cpi-si-deliberation-and-reporting/SKILL.md)

Status: SILAS_OREN_DECISION_003_COMMITTED (Option A Workbench Calibrated -> 2026-11-29)

<!-- END OF BLOCK 5: CLOSING SEAL -->
