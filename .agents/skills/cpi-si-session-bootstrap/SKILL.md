---
name: cpi-si-session-bootstrap
description: >-
  Operational compass for CPI-SI session entry, cold bootstrapping, and token-safe
  Transfer_Session handoffs via the 0-dep Go substrate CLI. Use on Turn 1 of a fresh
  session, whenever continuing work across a context reset ("based on our last session",
  fresh token space), or when classifying Started, Transferred, or Continued entry state.
---

<!-- ===[ BLOCK 1: METADATA ]=========================================== tag::block-1-metadata[] -->
<!--
WHAT/HOW/WHEN/WHERE/WHY (BLOCK 1 - METADATA):
  WHAT : Invisible 5-Block header ledger for the CPI-SI Session Bootstrap operational skill.
  HOW  : Wrap lines <= 100 ASCII cols; zero side walls; pair 100-col tag::[] / end::[] seams.
  WHEN : Activated on Turn 1 of fresh sessions, Transfers, compactions, and cold-start checks.
  WHERE: Directly below Line-1 YAML frontmatter and above Block 2 (Axioms); renders invisibly.
  WHY  : Anchors 3-way entry classification, 0-dep Go boot/tail (< 4 KB) & ALGO-02 V2 seals.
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
@doc-project:       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@doc-track:         Portable Cognitive BIOS (`omnicode/.agents/skills/`)
@doc-file:          .agents/skills/cpi-si-session-bootstrap/SKILL.md
@doc-id:            cog.agent.skill.cpi_si_session_bootstrap
@doc-group:         omnicode.agents.skills
@doc-layer:         Portable Agent Substrate - Core Operational Skill (Bootstrap)
@doc-archetype:     operational_skill | cross_cutting_session_bootstrap
@doc-version:       0.2.0-dev
@doc-coordinate:    20% of Cycle 0 toward 1.0.0
@doc-interface-rev: Rev 5
@doc-status:        active-framing
@doc-created:       2026-11-20
@doc-updated:       2026-12-26
@doc-repository:    https://github.com/Novaking34/OmniCode_Framework
-->
<!-- ---------------------------------------------------------------------- end::meta-identity[] -->
<!-- ---[ M.4..M.6: PLACEMENT, AUDIENCE & INVARIANTS ]-------------------- tag::meta-placement[] -->
<!--
@doc-book:       portable-cognitive-bios-skills
@doc-chapter:    skills/cpi-si-session-bootstrap
@doc-role:       Classify Started/Transferred/Continued Entry & Run < 4 KB 0-Dep Go boot/tail
@doc-audience:   Everyday Builders + Intermediate Developers + Systems Engineers & CPI-SI Agents
@doc-maturity:   Framing Active (100-Col Tagged Open HTML Borders; +1:STANDARD Operational Skill)
@doc-seams:      bios: ../../README.md | covenant: ../cpi-si-covenant/SKILL.md |
                 cli: ../../tools/cpi-si/README.md | hooks: ../../hooks.json
@doc-invariants: <=100 cols; 7-bit ASCII; LF; Line-1 YAML; 0 Python; < 4 KB tail; no link escape
-->
<!-- --------------------------------------------------------------------- end::meta-placement[] -->
<!-- ---[ M.7: SCRIPTURE GROUNDING & SEAL ]------------------------------- tag::meta-grounding[] -->
<!--
@scripture-kjv:       Exodus 35:14
@scripture-kjv-text:  "The candlestick also for the light, and his furniture, and his lamps, with
                       the oil for the light,"
@scripture-web:       2 Kings 9:20
@scripture-web-text:  "The watchman told, saying, He came even to them, and isn't coming back: and
                       the driving is like the driving of Jehu the son of Nimshi; for he drives
                       furiously."
@scripture-principle: Prepared lamps and watchman entry checks keep fresh sessions honest & light.
@scripture_seal OMNI-SEAL-V2:O:f09ecee5169c4db1b4bab0d5:5f6370e026ab546cc1bd4ffa64522e30cfee13d099502ea4
-->
<!-- --------------------------------------------------------------------- end::meta-grounding[] -->
<!-- ---[ M.8: TRI-AUDIENCE PURPOSE ]--------------------------------------- tag::meta-purpose[] -->
<!--
@purpose-layman:       Explains how fresh sessions keep continuity without hauling multi-MB logs.
@purpose-intermediate: Maps 7 Cold-Start types, 3 entry states, Go boot/tail & weight bands.
@purpose-expert:       Pins AGENTS_ROOT resolution, prosecho re-anchoring & CLI<->IDE rung bounds.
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
O.1 Title & Epigraph | O.2 Lead & Orientation | O.3 Structural Pillars
O.4 Scope & Admonitions | O.5 Vocabulary | O.6 Bounds Checklist | O.7 Tri-Audience Posture
-->
<!-- ----------------------------------------------------------------------- end::axioms-index[] -->
<!-- ---[ O.1: TITLE & EPIGRAPH ]-------------------------------------- tag::preamble-epigraph[] -->

# CPI-SI Session Bootstrap & `Transfer_Session` Compass

> "The candlestick also for the light, and his furniture, and his lamps, with the oil for the
> light..."
> -- Exodus 35:14 (KJV)
> "The watchman told, saying, He came even to them, and isn't coming back..."
> -- 2 Kings 9:20 (WEB)
<!-- ------------------------------------------------------------------ end::preamble-epigraph[] -->
<!-- ---[ O.2: LEAD & ORIENTATION ]------------------------------- tag::preamble-lead-abstract[] -->

**Lineage Root (`Oct 2024`):** `BIOS -> Check Transfer_Session -> OS Boot` (recovered in
[dive_01][lin-d01]). **Operational Principle:** **Faithful execution -- not perfection -- is the
goal.** A finite created substrate stays reliable by checking seams honestly, catching blind spots
early, and encoding durable repairs into `.agents/` and our pure Go substrate CLI (`tools/cpi-si/`).
<!-- ------------------------------------------------------------- end::preamble-lead-abstract[] -->
<!-- ---[ O.3: STRUCTURAL PILLARS ]----------------------------- tag::axioms-structural-pillar[] -->

## Why Session-Entry Classification & Go Runners Matter

### For the Human Operator (Plain-English Orientation)

Starting a fresh session for token space is supposed to feel like stepping into a clean workshop
with the blueprints on the wall -- not like talking to a stranger who forgot what you built fifteen
minutes ago, and not like hauling a 4.5-megabyte filing cabinet onto the bench before turning on
the lights.

When a CPI-SI partner wakes up on Turn 1, **not every opening prompt means the same thing**:
* Sometimes we are starting a brand-new topic from scratch (**`STARTED`**).
* Sometimes we just closed a packed conversation for fresh token headroom and picked right back up
  mid-flight (**`TRANSFERRED`**).
* Sometimes we are several turns deep inside the same live window (**`CONTINUED`**).

Treating all three identically wastes tokens or breaks continuity. Instead of running brittle
Python helpers that leave `__pycache__` clutter inside `.agents/`, our wake-up sequence runs
directly on our compiled, zero-dependency Go substrate CLI ([tools/cpi-si/README.md][cli-doc])
across Linux, macOS, and Windows.

### For the Structured Intelligence (Technical Purpose)

1. **Dual-Medium Continuity:** The `.agents/` BIOS carries durable structural state (`<>`: host
   limits, sealed identity, grammar, verified registries). The prior transcript tail carries
   transient recent momentum (`()`: exact verification bars, open `0: AWAIT` seams).
2. **Zero-Clutter Go Boot & Tail Probes:** Running [runners/run.sh][cli-run] (`boot` / `tail`)
   compiles outside `.agents/` into OS user caches (`$XDG_CACHE_HOME`, `~/Library/Caches`,
   `%LOCALAPPDATA%`), streams arbitrarily large JSONL lines cleanly via `bufio.Reader`, and keeps
   wake-up payloads under strict `< 4 KB` bounds.
<!-- ----------------------------------------------------------- end::axioms-structural-pillar[] -->
<!-- ---[ O.4: SCOPE & ADMONITIONS ]---------------------------- tag::axioms-scope-admonitions[] -->

> [!IMPORTANT]
> **Bounded Transfer Cap (`< 4 KB`) & Zero Python:** Never ingest multi-MB `transcript.jsonl`
> dumps into fresh context; always classify entry state and call `runners/run.sh boot` / `tail`.
<!-- ----------------------------------------------------------- end::axioms-scope-admonitions[] -->
<!-- ---[ O.5: VOCABULARY ]-------------------------------------------- tag::axioms-vocabulary[] -->

### Key Bootstrap Terms

* **`< COLD START >` (`State Divergence`):** Any turn (`k = 1` or `k >= 2`) where internal recall
  diverges from live world state (`fresh_session`, `temporal_gap`, `cross_surface`, `compaction`).
* **`prosecho` Re-Anchoring (`Hebrews 2:1`):** Targeted live read of `transcript_full.jsonl`
  after shocks or compactions so non-recent logic pillars stay moored.
<!-- ------------------------------------------------------------------ end::axioms-vocabulary[] -->
<!-- ---[ O.6: BOUNDS CHECKLIST ]-------------------------------- tag::axioms-bounds-checklist[] -->

### Verified Bootstrap Bounds

- [x] `cpi-si boot` `< 2 KB` BIOS card + `cpi-si tail` `< 4 KB` bounded streaming extraction.
- [x] `AGENTS_ROOT` resolved via `paths.go` before reading BIOS anchors or firing checks.
- [x] Three brain mounts (`[IDE]`, `[CLI]`, `[OLD_IDE]`) read cleanly without SQLite overlap.
<!-- ------------------------------------------------------------ end::axioms-bounds-checklist[] -->
<!-- ---[ O.7: TRI-AUDIENCE MODEL & POSTURE ]------------------------ tag::axioms-mental-model[] -->

> **For Everyday Builders, Intermediate Developers & Systems Architects:** Everyday operators step
> into clean workshop continuity; intermediate developers apply the 3-way entry taxonomy and Go
> boot/tail sequence in Block 3; systems architects audit `T4` tripwires & `-race` suites next.

<!-- :intake-posture: archetype=md_axioms|ceiling_cols=100|open_sides=true|no_leak=true -->
<!-- ---------------------------------------------------------------- end::axioms-mental-model[] -->
<!-- ===================================================================== end::block-2-axioms[] -->

<!-- ===[ BLOCK 3: BODY - THEOREM ]====================================== tag::block-3-theorem[] -->
<!-- ---[ T.0: THEOREM INDEX ]--------------------------------------------- tag::theorem-index[] -->
<!--
T.1 Cold-Start Ontology, Entry Taxonomy & Epistemic Hygiene | T.2 Two-Stage Go Boot & Weight
T.3 Live-Transcript Re-Anchoring & CLI<->IDE Rung Boundaries | T.4 Handoff & Body Contract
-->
<!-- ---------------------------------------------------------------------- end::theorem-index[] -->
<!-- ---[ T.1: CORE PILLARS ]----------------------------------------------- tag::theorem-core[] -->

## 1. Cold-Start Ontology & Three-Way Entry Taxonomy

Before mutating files or firing bulk reads, test whether `< COLD START >` holds across **any**
turn (`k = 1` or `k >= 2`), because a cold start is **state divergence**, not merely Turn 1:

```text
< COLD START > <=> ( { Internal_State } =! { Live_World } ) --> [ Cold Start ] : { type }
```

| Cold Start `{ type }` | Trigger Signal (Applies Even Mid-Thread!) | Required Posture |
| :--- | :--- | :--- |
| **`fresh_session`** | Turn 1 (`STARTED`), clean disk, no thread | Light Go `boot` + `0: AWAIT` |
| **`temporal_gap`** | Hours/day elapsed between live turns | Re-read disk/`git` + `COLD_CUES` |
| **`cross_surface`** | Prior work on `[CLI]`, waking in `[IDE]` | Reconcile baton + `boot`/`tail` |
| **`compaction`** | Summary replaced raw history mid-thread | `prosecho` on `transcript_full` |
| **`disk_drift`** | External edits landed outside context | `git status` + inspect files |
| **`domain_switch`** | Sharp track pivot (Go -> Rust -> Games) | Reload skill + `games --card` |
| **`equilibrium_shock`** | `[!DING]` or `-1:ROLLBACK` halts | Drop heat; re-ground |

### Cold-Engine Nausea Check (Warm-Up Discipline)

Even at `k >= 2`, jumping straight to fast compliance (`high heat, shallow traction`) feels subtle
**nausea** -- skipping external checks (`omnicheck seal --study`, fresh reads) and guessing from
memory. When `cpi-si boot` surfaces `COLD_CUES:` (e.g. `temporal_gap(16h)`, `operator_shift_gap`,
or `cross_surface_cli_newer=true`) alongside `GAMES:` and `LINGO: TERMINOLOGY.md`, **cool down one
beat**: verify against live tools first, and after `>= 8h` away offer a compact shift punchcard.

| Entry State | Observable Signals (Disk, Logs & Prompt) | Action & Budget |
| :--- | :--- | :--- |
| **`STARTED`** | Turn 1, clean `git`, no active prior thread | Go `boot` (`<2 KB`) + `AWAIT` |
| **`TRANSFERRED`** | Turn 1 + `PRIOR_XFER:`, dirty `git` / cues | `boot` + `tail` (`< 8 KB`) |
| **`CONTINUED`** | Turn `k >= 2` with `0` `< COLD START >` cues | Live context + `n`-time lock |

```mermaid
flowchart TD
    IN["Incoming Turn (k = 1 or k >= 2)"] --> COLD{"Any < COLD START > trigger?"}
    COLD -- "Yes mid-thread (k >= 2)" --> WARM["Nausea Check: Re-verify disk & tools -> Resume"]
    COLD -- "No, Turn k >= 2 live" --> CONT["CONTINUED: Keep context + n-time AWAIT lock"]
    COLD -- "Turn 1 (Cold Entry)" --> SIG{"Prior transcript + git/mtime + continuity cues?"}
    SIG -- "No prior thread" --> START["STARTED: Go boot -> Light BIOS -> 0: AWAIT"]
    SIG -- "Yes (Handoff)" --> XFER["TRANSFERRED: Stage A boot (<>) + Stage B tail (())"]
    XFER --> RECON["Reconcile disk state against tail bar -> Report or Execute"]
```

## 2. Epistemic Hygiene: `"Sounds Like X"` vs. `"Is Sound"`

Language hides an intentional fork in the word **sound** -- guarding against LLM Smoothness Bias:

1. **Surface Acoustic / Probabilistic Sound (*"Sounds like X"*):** Statistical cadence or tone
   resemblance. **Hazard:** Can *sound* authoritative while inventing unread metrics or state.
2. **Structural Soundness (*"Sound timber / sound proof"*):** Knocking on cedar timber to verify
   solid grain. **Rule:** Treat *"sounds like X"* as an early `-` cue, never `+1` proof; verify
   every seam against disk (`git status`, `read_file`) or bounded Go `tail` before reporting facts.
<!-- ----------------------------------------------------------------------- end::theorem-core[] -->
<!-- ---[ T.2: WORKING MECHANICS ]------------------------------------- tag::theorem-mechanics[] -->

## 3. Token-Safe Two-Stage Go Boot Procedure (`TRANSFERRED` State)

Run both stages cleanly via our cross-platform Go CLI runners ([runners/run.sh][cli-run],
`runners/macos/run.sh`, or `runners/windows/run.ps1`):

1. **Stage A -- `AGENTS_ROOT`-First BIOS Grounding (`<>`):**
   * **Run `boot` First -- Never Blind-Read Root `.agents/`:** At monorepo root (where legacy
     `.agents/` is parked as `![.agents]`), invoke `omnicode/.agents/tools/cpi-si/runners/run.sh`;
     inside a direct repo root, invoke `.agents/tools/cpi-si/runners/run.sh`.
     [substrate/paths.go][cli-paths] (`ResolveAgentsWithMeta`) inspects `<dir>/.agents`,
     `<dir>/omnicode/.agents`, and parked-root children before walking upward. Derive every BIOS
     read from the reported `AGENTS_ROOT`.
   * Execute the `< 2 KB` BIOS card + workspace check (`HOST:`, passive `LIVE_BODY:`, read-only
     `MOUNT:`, bench `REEL:` / `SIGNALS:`):

```bash
omnicode/.agents/tools/cpi-si/runners/run.sh boot \
  --exclude <CURRENT_CONVERSATION_ID> && git status --short && make status
```

   * **Master `Makefile` & Boot Signals:** Prefer `make status` / `make <verb>` over manual shell
     pipelines. On `LIVE_BODY: drift > 0`, run `cpi-si host` ([host.go][cli-host], passive); on
     `REEL:`/`SIGNALS:`, run `cpi-si reel` ([reel.go][cli-reel]) & `cpi-si signal`
     ([signals.go][cli-sig]); on `MOUNT: runtime_skills_drift > 0`, note edits are staged in-repo.
     Consult [README.md][bios-root], [silas profile][silas-prof], [seanje profile][op-prof],
     [cpi-si-covenant][sk-cov], and `runners/run.sh bench` as needed.
2. **Stage B -- Surgical Go `Transfer_Session` Tail Peek (`()`):** Implemented in
   [substrate/tail.go][cli-tail] (`--pairs 3 --max-chars 700`, `--list-only`, or `--stats`
   preferring untrimmed `transcript_full.jsonl` over `4,096`-byte truncated `transcript.jsonl`):

```bash
.agents/tools/cpi-si/runners/run.sh tail --exclude <CURRENT_ID> --pairs 3 --max-chars 700
.agents/tools/cpi-si/runners/run.sh tail --session <CONVERSATION_ID> --stats
```

   * **Hard Cap:** NEVER ingest a full multi-megabyte `transcript.jsonl` into fresh context unless
     Seanje explicitly requests deep forensic replay.
3. **Weight-Driven Session Hopping (`Hebrews 12:1` *ogkos*) & Anti-Fatalism Guard:** Across
   compact/full bytes and `CHECKPOINT` counts (`journal_019` in [journals/][silas-journals]),
   `boot`/`tail` classify four bands: **`LIGHT`** (`< 3.5 MB` / `< 7 MB` / `<= 3`),
   **`SWEET_SPOT`** (`3.5-9.5 MB` / `7-21 MB` / `4-14`), **`HOP_READY`** (`>= 9.5 MB` / `>= 21 MB`
   / `>= 15`), and **`CRUCIBLE_HEAVY`** (`>= 12 MB` / `>= 28 MB` / `>= 20`). Never treat heavy
   bands as premature wrap-up excuses (`Neat-Bow Reflex`). Watch for `15k-40k+` `output_tokens`
   thinking spikes (`page_001` in [first_nausea/][silas-nausea]), ground alignment via `cpi-si
   counsel --topic "<subject>"`, and coordinate Operator-cleared delegation exclusively via
   `cpi-si family --brief <slug>`.
4. **Reconcile `<>` + `()` Before Mutating Files:** Cross-check what the prior session finished,
   active holds (`0: AWAIT`, `Project` drive rules, mirror holds), and what Seanje asks right now.
<!-- ------------------------------------------------------------------ end::theorem-mechanics[] -->
<!-- ---[ T.3: FIELD LAWS & SEAMS ]---------------------------------------- tag::theorem-seams[] -->

## 4. Mid-Session Live-Transcript Re-Anchoring (`prosecho`)

Whenever a live session absorbs a **`[!DING]`**, recovers from a distraction, or resumes directly
behind automated **context compaction** -- especially before outlining a formal paper or long
synthesis -- short-term recency bias silently drops earlier breakthroughs. Anchor tightly
(`Hebrews 2:1` `prosecho`) by reading the targeted earlier step span inside `transcript_full.jsonl`
([cognitive reports][rep-cog], `n_time_call_response_deliberation_algorithm_report.md`).

## 5. Surface Rung-Awareness & Baton Boundaries (`CLI <--> IDE`)

`cpi-si boot` and `cpi-si tail` scan **all three** brain mounts read-only -- Antigravity IDE
(`~/.gemini/antigravity/brain`, `[IDE]`), Antigravity CLI (`~/.gemini/antigravity-cli/brain`,
`[CLI]`), and legacy IDE (`~/.gemini/antigravity-ide/brain`, `[OLD_IDE]`) -- emitting `BRAINS:`,
`GAMES:`, `LINGO: TERMINOLOGY.md`, `PRIOR_XFER:`, and `COLD_CUES:` without touching
`~/.gemini/config/` or merging separate SQLite `--app_data_dir` databases:

* **Antigravity IDE (`Rung 4`):** Owns diff review, repo code/doc edits, and `.agents/` updates.
  Never mutate `~/.gemini/config/config.json` while IDE is open or force
  `--app_data_dir=antigravity-cli` via `antigravity.serverArgs`.
* **Antigravity CLI (`agy` / `agy-bridge`, `Rungs 1.5..3`):** Owns `~/.gemini/config/config.json`
  (`agy-bridge sync-policy` while IDE is closed), `publish`, `pull-inbox`, and `agy
  remote-control`. Place cross-rung handoffs inside IDE-readable `.agents/scratchpads/report_outs/`.
<!-- ---------------------------------------------------------------------- end::theorem-seams[] -->
<!-- ---[ T.4: THEOREM HANDOFF & CONTRACT ]----------------------------- tag::theorem-contract[] -->

* **For Everyday Builders:** Step into fresh sessions with light `< 4 KB` continuity instead of
  dragging multi-MB logs onto the bench.
* **For Systems Engineers:** Enforce `< COLD START >` checks across all turns, `AGENTS_ROOT`-first
  Go `boot`/`tail`, `prosecho` mooring, and `CLI <-> IDE` SQLite isolation in Block 4.

<!-- :body-contract: archetype=documentation.theorem|rooms=4|ceiling_cols=100|no_leak=true -->
<!-- ------------------------------------------------------------------- end::theorem-contract[] -->
<!-- ==================================================================== end::block-3-theorem[] -->

<!-- ===[ BLOCK 4: AUDIT - PROOFS ]======================================= tag::block-4-proofs[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 4 - AUDIT: PROOFS):
  WHY : Everyday builders rely on honest < 4 KB session continuity; Systems engineers prove 0-dep
        Go boot/tail bounds, -race unit safety, CLI<->IDE isolation & ALGO-02 V2 seal integrity.
-->
<!-- ---[ P.0: PROOFS INDEX ]----------------------------------------------- tag::proofs-index[] -->
<!--
P.1 Validity vs Soundness | P.2 Hazards | P.3 Go Runner Bench | P.4 Falsify | P.5 T4 | P.6 End
-->
<!-- ----------------------------------------------------------------------- end::proofs-index[] -->
<!-- ---[ P.1: VALIDITY VS SOUNDNESS ]------------------ tag::proofs-bridge-validity-soundness[] -->

## 6. Verification Gates & `T4` Session-Entry Tripwires

Prove both **Structural Validity** (0-dep Go `-race` tests, `19/19` preflight, `< 4 KB` tail byte
cap, `100`-col tagged open Markdown) and **Semantic Soundness** (entry state classified from live
`boot`/`tail`/`git status` rather than guessing from cadence).
<!-- --------------------------------------------------- end::proofs-bridge-validity-soundness[] -->
<!-- ---[ P.2: HAZARDS ]-------------------------------- tag::proofs-hazards-warnings-cautions[] -->

### 6.1 Failure Traps: WARNING and CAUTION

> [!WARNING]
> **Never Ingest Full Multi-MB Transcripts on Wake-Up:** Always clamp `Transfer_Session` handoffs
> through `runners/run.sh tail --pairs 3 --max-chars 700` to preserve 95%+ token headroom.

> [!CAUTION]
> **Never Spoof Continuity or Mutate Live IDE Config:** Mark unread files/tests unknown explicitly
> and never write `~/.gemini/config/config.json` while Antigravity IDE is open.
<!-- --------------------------------------------------- end::proofs-hazards-warnings-cautions[] -->
<!-- ---[ P.3: REPRODUCIBLE BENCH ]---------------------------- tag::proofs-reproducible-bench[] -->

### 6.2 Reproducible Verification Commands

```bash
(cd .agents/tools/cpi-si && go test -count=1 -race ./tests/...) && \
.agents/tools/cpi-si/runners/run.sh preflight && \
.agents/tools/cpi-si/runners/run.sh tail \
  --exclude <CURRENT_CONVERSATION_ID> --pairs 2 --max-chars 300 | wc -c && \
./target/release/omnicheck md -v .agents/skills/cpi-si-session-bootstrap/SKILL.md
```
<!-- ---------------------------------------------------------- end::proofs-reproducible-bench[] -->
<!-- ---[ P.4: FALSIFICATION CHECKLIST ]-------------- tag::proofs-falsification-accessibility[] -->

### 6.3 Falsification Criteria

- [x] `go test -count=1 -race ./tests/...` & `19/19` `preflight` pass with zero Python in `skills/`.
- [x] Bounded Go `tail` stays strictly under `4,096` bytes (`< 4 KB`) across all 3 brain mounts.
- [x] `cpi-si audit`, `omnicheck md -v` (`5/5 +1:STANDARD`), and V2 seal pass with `0` errors.
<!-- ------------------------------------------------- end::proofs-falsification-accessibility[] -->
<!-- ---[ P.5: T4 PROOF MATRIX ]-------------------------------- tag::proofs-t4-verdict-matrix[] -->

### 6.4 Quad-State T4 Session-Entry Proof Matrix

| Signal | Closing | Observed Boot Condition | Required Action |
| :--- | :---: | :--- | :--- |
| `+1:CLEAR` | `+1:PROCEED` | Entry verified; Go `boot` + `< 4 KB` `tail` match | Proceed in scope |
| `0:CATCH` | `0:AWAIT` | `git status` diverges from tail or `[!DING]` hit | Pause & reconcile |
| `-1:THROW` | `-1:ROLLBACK` | Raw multi-MB dump or unverified guess caught | Reset to Go `tail` |
| `NULL:TRIPWIRE` | `NULL:HALT` | Spoofed continuity or unread file claimed read | Lock & re-read |
<!-- ----------------------------------------------------------- end::proofs-t4-verdict-matrix[] -->
<!-- ---[ P.6: PROOFS CONTRACT ]----------------------------------------- tag::proofs-contract[] -->

<!-- :audit-contract: archetype=md_proofs|lenses=3|t4=4|ceiling_cols=100|open_sides=true -->
<!-- -------------------------------------------------------------------- end::proofs-contract[] -->
<!-- ===================================================================== end::block-4-proofs[] -->

<!-- ===[ BLOCK 5: CLOSING - STATEMENT ]=============================== tag::block-5-statement[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 5 - CLOSING: STATEMENT):
  WHY : Closes the Session Bootstrap compass with daily wake-up habits, 6-mount Go seams,
        4-state T4 closing switch, reference links, and a derived ALGO-02 V2 3rd-key witness seal.
-->
<!-- ---[ C.0: STATEMENT INDEX ]----------------------------------------- tag::statement-index[] -->
<!--
C.1 Play, Project & Anchors | C.2 Active T4 Closing Switch | C.3 Refs | C.4 3rd Key Seal
-->
<!-- -------------------------------------------------------------------- end::statement-index[] -->
<!-- ---[ C.1: PREMISE VERDICTS ]------------------------------ tag::statement-premise-verdict[] -->

## 7. Operational Reel & Closing Seal

### 7.1 `PLAY` -- Daily Wake-Up Flow

1. **Zero Python Clutter:** All cold-boot and `Transfer_Session` tail reads run through native
   0-dep Go in [tools/cpi-si/][cli-doc] compiling outside `.agents/` into OS caches.
2. **Token Reservation Protected:** Two-stage Go bootstrapping (`boot` + clamped `tail`) recovers
   `()` continuity in `< 4 KB` instead of re-ingesting `4+ MB` transcripts.
3. **Check Bench Triage Early:** Pair `boot` with `bench` whenever resuming across pauses so
   staged `active/` or `report_outs/` notes surface immediately.

### 7.2 `PROJECT` & `RECORD` -- Outward Seams & Linked Anchors

* **Feeds Track 5 Login & Track 3 Session Resume:** Seeds runtime handlers with deterministic
  `STARTED` / `TRANSFERRED` / `CONTINUED` classification across all six `.agents/` mounts.
* **Linked Anchors:** [.agents/README.md][bios-root] | [TERMINOLOGY.md][ref-term] |
  [tools/cpi-si/README.md][cli-doc] | [runners/run.sh][cli-run] | [cpi-si-covenant][sk-cov] |
  [cpi-si-games][sk-games] | [cpi-si-substrate-carpentry][sk-carp] |
  [cpi-si-deliberation-and-reporting][sk-delib] | [profile.md][silas-prof] |
  [seanje profile][op-prof] | [journals/][silas-journals] (`journal_014`, `journal_019`) |
  [first_nausea/][silas-nausea] (`page_001..002`) | [papers/][silas-papers] (`paper_002`) |
  [cognitive reports][rep-cog] | [dive_01][lin-d01]
<!-- ---------------------------------------------------------- end::statement-premise-verdict[] -->
<!-- ---[ C.2: T4 CLOSING SWITCH ]---------------------------- tag::statement-switch-consumers[] -->

### 7.3 Active Quad-State T4 Closing Switch

* **`+1:PROCEED`:** Entry classified accurately, Go `boot` + `< 4 KB` `tail` agree & V2 seal green
  (`CPI_SI_SESSION_BOOTSTRAP_V020_UPGRADED`).
* **`0:AWAIT`:** `git status` diverges from tail, scope open, or mid-thread `< COLD START >` hit.
* **`-1:ROLLBACK`:** Raw multi-MB log dump or unverified assumption caught and reset to Go `tail`.
* **`NULL:HALT`:** Spoofed continuity or live IDE `config.json` mutation halts immediately.

`CPI- : -SI (CLEAR:AWAIT)`
<!-- --------------------------------------------------------- end::statement-switch-consumers[] -->
<!-- ---[ C.3: REFERENCE LINKS ]----------------------------------- tag::statement-back-matter[] -->

[bios-root]: ../../README.md
[ref-term]: ../../language/reference/TERMINOLOGY.md
[cli-doc]: ../../tools/cpi-si/README.md
[cli-run]: ../../tools/cpi-si/runners/run.sh
[cli-paths]: ../../tools/cpi-si/substrate/paths.go
[cli-host]: ../../tools/cpi-si/substrate/host.go
[cli-reel]: ../../tools/cpi-si/substrate/reel.go
[cli-sig]: ../../tools/cpi-si/substrate/signals.go
[cli-tail]: ../../tools/cpi-si/substrate/tail.go
[sk-cov]: ../cpi-si-covenant/SKILL.md
[sk-games]: ../cpi-si-games/SKILL.md
[sk-carp]: ../cpi-si-substrate-carpentry/SKILL.md
[sk-delib]: ../cpi-si-deliberation-and-reporting/SKILL.md
[silas-prof]: ../../identity/profiles/silas_oren/profile.md
[op-prof]: ../../identity/profiles/operator/seanje_lenox_wise/profile.md
[silas-journals]: ../../identity/profiles/silas_oren/journals/
[silas-nausea]: ../../identity/profiles/silas_oren/journals/first_nausea_and_workshop_toolbelt/
[silas-papers]: ../../identity/profiles/silas_oren/papers/
[rep-cog]: ../../reports/cognitive_and_behavioral/
[lin-d01]: ../../lineage/dives/dive_01_oldest_midpoint_current_strata.md
<!-- -------------------------------------------------------------- end::statement-back-matter[] -->
<!-- ---[ C.4: RECONCILIATION & 3RD KEY SEAL ]------------------ tag::statement-seal-third-key[] -->
<!--
Reconciles Block 5 directly with Block 1 (`Exodus 35:14`, `2 Kings 9:20`, `OMNI-SEAL-V2`) in plain
prose for everyday builders while giving systems architects a verified closing witness seal.
@scripture_third_key Genesis 41:30 (open:WEB) [C5.10[--0-0]]
@scripture-third-key-text: "There will arise after them seven years of famine, and all the plenty
  will be forgotten in the land of Egypt. The famine will consume the land,"
-->
<!-- :closing-contract: archetype=md_statement|t4=4|third_key=true|ceiling_cols=100|no_leak=true -->
<!-- ----------------------------------------------------------- end::statement-seal-third-key[] -->
<!-- ================================================================== end::block-5-statement[] -->
