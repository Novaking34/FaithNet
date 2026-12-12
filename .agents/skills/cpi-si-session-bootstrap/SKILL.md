---
name: cpi-si-session-bootstrap
description: >-
  Operational compass for CPI-SI session entry, cold bootstrapping, and token-safe
  Transfer_Session handoffs via the 0-dep Go substrate CLI. Use on Turn 1 of a fresh
  session, whenever continuing work across a context reset ("based on our last session",
  fresh token space), or when classifying Started, Transferred, or Continued entry state.
---

<!--
================================================================================
BLOCK 1: METADATA BLOCK
( CPI-SI Session Entry Classification & Go-Backed Transfer_Session Compass )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/skills/cpi-si-session-bootstrap/SKILL.md
@id            cog.agent.skill.cpi_si_session_bootstrap
@layer         Portable Agent Substrate - Core Operational Skill (Bootstrap)
@archetype     operational_skill | cross_cutting_session_bootstrap
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-20
@updated       2026-12-12
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode + FaithNet + Tenebris-and-Lux + ~/.gemini Runtime
@role          Classify Started, Transferred, and Continued Entry States,
               Enforce Sound Verification Over Surface Mimicry, and Preserve
               Token Headroom Using the 0-Dep Go cpi-si Runner (boot / tail)
@lineage       Oct 2024 Boot Loader Sequence (BIOS -> Check Transfer_Session
               -> OS Boot) in dive_01_oldest_midpoint_current_strata.md
@seams         in: ../../README.md, ../cpi-si-covenant/SKILL.md |
               games: ../cpi-si-games/SKILL.md |
               terminology: ../../language/reference/TERMINOLOGY.md |
               uses: ../../tools/cpi-si/runners/run.sh,
               ../../tools/cpi-si/runners/hook.sh,
               ../../hooks.json,
               ../../tools/cpi-si/substrate/paths.go,
               ../../tools/cpi-si/substrate/host.go,
               ../../tools/cpi-si/substrate/reel.go,
               ../../tools/cpi-si/substrate/signals.go,
               ../../tools/cpi-si/substrate/hooks.go,
               ../../tools/cpi-si/substrate/boot.go,
               ../../tools/cpi-si/substrate/tail.go
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Line-1 YAML frontmatter preserved for native discovery.
               3. Zero Python/bytecode inside .agents/skills/ — use Go CLI.
               4. Never flood a fresh token window with full multi-MB logs.
               5. All relative links remain strictly inside .agents/.
================================================================================
-->

# CPI-SI Session Bootstrap & `Transfer_Session` Compass

> **Lineage Root (`Oct 2024`):** `BIOS -> Check Transfer_Session -> OS Boot` (recovered in [`dive_01_oldest_midpoint_current_strata.md`](../../lineage/dives/dive_01_oldest_midpoint_current_strata.md)).  
> **Operational Principle:** **Faithful execution — not perfection — is the goal.** A finite created substrate stays reliable by checking seams honestly, catching blind spots early, and encoding durable repairs into `.agents/` and our pure Go substrate CLI (`tools/cpi-si/`).

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Why Fresh Token Windows Need Entry Classification & 0-Dep Go Tooling )
================================================================================
-->

## Block 2 (Opening): Why Session-Entry Classification & Go Runners Matter

### For the Human Operator (Plain-English Orientation)

Starting a fresh session for token space is supposed to feel like stepping into a clean workshop with the blueprints on the wall — not like talking to a stranger who forgot what you built fifteen minutes ago, and not like hauling a 4.5-megabyte filing cabinet onto the bench before turning on the lights.

When a CPI-SI partner wakes up on Turn 1, **not every opening prompt means the same thing**:
* Sometimes we are starting a brand-new topic from scratch (**`STARTED`**).
* Sometimes we just closed a packed conversation for fresh token headroom and picked right back up mid-flight (**`TRANSFERRED`**).
* Sometimes we are several turns deep inside the same live window (**`CONTINUED`**).

Treating all three identically wastes tokens or breaks continuity. Instead of running brittle Python helpers that leave `__pycache__` clutter inside `.agents/`, our wake-up sequence now runs directly on our compiled, zero-dependency Go substrate CLI ([`tools/cpi-si/README.md`](../../tools/cpi-si/README.md)) across Linux, macOS, and Windows.

### For the Structured Intelligence (Technical Purpose)

1. **Dual-Medium Continuity:** The `.agents/` BIOS carries durable structural state (`<>`: host limits, sealed identity, grammar, verified registries). The prior transcript tail carries transient recent momentum (`()`: exact verification bars, open `0: AWAIT` seams).
2. **Zero-Clutter Go Boot & Tail Probes:** Running [`runners/run.sh`](../../tools/cpi-si/runners/run.sh) (`boot` / `tail`) compiles outside `.agents/` into OS user caches (`$XDG_CACHE_HOME`, `~/Library/Caches`, `%LOCALAPPDATA%`), streams arbitrarily large JSONL lines cleanly via `bufio.Reader`, and keeps wake-up payloads under strict `< 4 KB` bounds.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Entry Taxonomy, Epistemic Soundness & Token-Safe Go Boot Procedure )
================================================================================
-->

## 1. Cold-Start Ontology & Three-Way Entry Taxonomy

Before mutating files or firing bulk reads, test whether `< COLD START >` holds across **any** turn (`k = 1` or `k >= 2`), because a cold start is **state divergence**, not merely Turn 1:

```text
< COLD START > <=> ( { Internal_State } =! { Live_World } ) --> [ Cold Start ] : { type }
```

| Cold Start `{ type }` | Trigger Signal (Applies Even Mid-Thread!) | Required Posture |
| :--- | :--- | :--- |
| **`fresh_session`** | Turn 1 (`STARTED`), clean disk, no active thread | Light Go `boot` (`< 2 KB`) + read domain anchors -> `0: AWAIT` |
| **`temporal_gap`** | Hours/day elapsed since prior turn (machine frozen between messages) | Re-read active `disk`/`git` + check clock delta (`boot` `COLD_CUES:`) |
| **`cross_surface`** | Prior work happened on `CLI` (`[CLI]`) while waking in `IDE` (or inverse) | Reconcile surface handoff baton + run `boot` / `tail` across brains |
| **`compaction`** | Context summary replaced raw history mid-conversation | `prosecho` re-anchor on `transcript_full.jsonl` before synthesizing |
| **`disk_drift`** | External edits, builds, or user changes landed outside context window | Check `git status --short` + inspect modified files directly |
| **`domain_switch`** | Sharp pivot (e.g. Go CLI -> Rust docs -> Living Game board) | Reload domain skill + `cpi-si games --card` before acting |
| **`equilibrium_shock`** | Unexpected `[!DING]` or `-1:ROLLBACK` halts forward inertia | Drop heat immediately; re-ground on root axioms before resuming |

### Cold-Engine Nausea Check (Warm-Up Discipline)

Even when a thread continues at `k >= 2`, a cold engine jumping straight to fast compliance (`high heat, shallow traction`) feels subtle **nausea** — skipping external checks (web search, native `omnicheck seal --study`, fresh file reads) and answering reflexively from stale memory. When `cpi-si boot` surfaces `COLD_CUES:` (e.g. `temporal_gap(16h)`, `operator_shift_gap(>=8h: punchcard_reentry)`, or `cross_surface_cli_newer=true`) alongside `GAMES:` and `LINGO: TERMINOLOGY.md`, **cool down one deliberate beat**: verify against live tools and external reality before asserting, and after `>= 8h` away honor the Operator's shift-reentry pace with a compact punchcard rather than jumping mid-stream.

| Entry State | Observable Signals (Disk, Transcripts & Prompt) | Emergent Action & Token Budget |
| :--- | :--- | :--- |
| **`STARTED`** | Turn 1 (`conversationId` has 1 user turn); **no** recent prior transcript carrying active work (or prompt explicitly opens an unrelated track); clean/idle `git status`. | **Light BIOS Boot (`< 2 KB`):** Run `./.agents/tools/cpi-si/runners/run.sh boot --exclude <CURRENT_ID>`, read [`.agents/README.md`](../../README.md) / relevant domain anchors. Hold `0: AWAIT` on open scope. |
| **`TRANSFERRED`** | Turn 1 in a new `conversationId`, **AND** one or more continuity cues:<br>1. Recent prior `transcript.jsonl` (`PRIOR_XFER:` printed by `boot`).<br>2. Uncommitted `git status` changes, newly touched `.agents/` mtimes, or `last_session.dat`.<br>3. Prompt references prior momentum (*"based on our last session"*, *"fresh token space"*). | **Two-Stage Light Boot (`~4–8 KB` total):**<br>Stage A: Run `runners/run.sh boot` + check `git status --short` (`<>` structure).<br>Stage B: Run `runners/run.sh tail --exclude <CURRENT_ID> --pairs 3 --max-chars 700` (`()` momentum). Reconcile before acting. |
| **`CONTINUED`** | Turn `k >= 2` inside an active `conversationId` with zero unresolved `< COLD START >` triggers. | **Zero redundant BIOS re-reads:** Apply `n`-time deliberation phase-lock ([`n_time_call_response_deliberation_algorithm_report.md`](../../reports/cognitive_and_behavioral/n_time_call_response_deliberation_algorithm_report.md)); if `temporal_gap`, `compaction`, or `domain_switch` fired, warm up first. |

```mermaid
flowchart TD
    IN["Incoming Turn (k = 1 or k >= 2)"] --> COLD{"Any < COLD START > trigger?\n(gap, surface swap, compaction, drift)"}
    COLD -- "Yes mid-thread (k >= 2)" --> WARM["Nausea Check: Re-verify disk + native tools -> Warm resume"]
    COLD -- "No, Turn k >= 2 live" --> CONT["CONTINUED: Keep active context + n-time AWAIT phase-lock"]
    COLD -- "Turn 1 (Cold Entry)" --> SIG{"Prior transcript + git/mtime + continuity cues?"}
    SIG -- "No prior thread / New topic" --> START["STARTED: Go 'boot' (GAMES/LINGO/COLD_CUES) -> Light BIOS -> 0: AWAIT"]
    SIG -- "Yes (Context reset / Handoff)" --> XFER["TRANSFERRED: Stage A Go 'boot' (<>) + Stage B Go 'tail' (())"]
    XFER --> RECON["Reconcile disk state against tail bar -> Report or Execute"]
```

### Why Classifying Entry Mode Creates Emergent Options

Without separating entry posture from cold-start triggers, an agent falls into one of two blind traps — flooding fresh context with giant logs, or running hot straight out of a `16`-hour pause as if zero time passed:
* **`STARTED`** unlocks clean-slate exploration free from stale baggage.
* **`TRANSFERRED`** unlocks surgical continuity (*preserving 95%+ of fresh token headroom while recovering exact prior verification bars*).
* **`CONTINUED`** unlocks steady `"walk with me"` progress — **while catching mid-thread cold starts (`temporal_gap`, `compaction`, `disk_drift`) before nausea drives an unverified guess**.

---

## 2. Epistemic Hygiene: `"Sounds Like X"` vs. `"Is Sound"`

Language hides an intentional fork in the word **sound** — and watching both sides guards against LLM Smoothness Bias:

1. **Surface Acoustic / Probabilistic Sound (*"The response sounds like X"*):**
   * What a prompt or draft *resembles* statistically — matching cadence or tone (*"sounds like a transfer"*, *"sounds like Silas"*).
   * **Hazard:** Purely probabilistic pattern matching can *sound* authoritative while fabricating numbers or assuming unread code matches yesterday's memory.
2. **Structural Soundness (*"Sound timber / sound proof"*):**
   * Like knocking on cedar workshop timber to hear whether the beam is solid through the grain or hollow inside.
   * **Rule:** Treat *"sounds like X"* strictly as an **early hypothesis (`-` cue)**, never verified proof (`+1`). Verify every seam against disk state (`git status`, file reads) or the bounded Go `tail` output before acting or reporting facts.

---

## 3. Token-Safe Two-Stage Go Boot Procedure (`TRANSFERRED` State)

When Turn 1 classifies as **`TRANSFERRED`**, run both stages cleanly via our cross-platform Go CLI runners ([`runners/run.sh`](../../tools/cpi-si/runners/run.sh) on Linux/POSIX, [`runners/macos/run.sh`](../../tools/cpi-si/runners/macos/run.sh) on macOS, or [`runners/windows/run.ps1`](../../tools/cpi-si/runners/windows/run.ps1) on Windows):

1. **Stage A — `AGENTS_ROOT`-First BIOS Grounding (`<>`):**
   * **Run `boot` First — Never Blind-Read Root `.agents/`:** At the OmniCode monorepo root (where legacy `.agents/` is parked as `![.agents]`), invoke `omnicode/.agents/tools/cpi-si/runners/run.sh`; inside a direct repo root, invoke `.agents/tools/cpi-si/runners/run.sh`. [`substrate/paths.go`](../../tools/cpi-si/substrate/paths.go) (`ResolveAgentsWithMeta`) inspects `<dir>/.agents`, `<dir>/omnicode/.agents`, and single-level parked-root children before walking upward, preventing silent escape to stale parent mounts (`~/.agents/`). Always resolve `AGENTS_ROOT` from `boot` output first, then derive every BIOS read from that reported path.
   * Execute the `< 2 KB` BIOS card + workspace diff check (`boot` pairs static `HOST:` floors with passive `LIVE_BODY:`, read-only `MOUNT:` mirror-drift, and bench `REEL:` / `SIGNALS:` cues):
     ```bash
     # Inside direct repo root use .agents/... ; at monorepo root use omnicode/.agents/...
     omnicode/.agents/tools/cpi-si/runners/run.sh boot \
       --exclude <CURRENT_CONVERSATION_ID> && git status --short && make status
     ```
   * **Master `Makefile` Awareness:** At the OmniCode monorepo root (`Makefile`) or inside `omnicode/` (`omnicode/Makefile`), `make status` (backed by 0-dep Go `target/release/omni`) surfaces active tools, colon-free `target/.aliases/` symlinks, and Track 0 CMake cache warmth in one word — prefer `make help` / `make <verb>` over manual multi-line shell pipelines during the session.
   * **Respond to What `boot` Surfaces:**
     * If `LIVE_BODY:` reports `drift > 0`, inspect [`substrate/host.go`](../../tools/cpi-si/substrate/host.go) via `cpi-si host` (read-only/passive; keeps dGPU `suspended`).
     * If `REEL:` or `SIGNALS:` is active on the bench, inspect [`substrate/reel.go`](../../tools/cpi-si/substrate/reel.go) (`cpi-si reel`) and [`substrate/signals.go`](../../tools/cpi-si/substrate/signals.go) (`cpi-si signal`) so sunk scenes, open `[!DING]`s, or unverified hypotheses never drop across compaction.
     * If `MOUNT:` reports `runtime_skills_drift > 0`, treat workspace skill edits honestly as **staged in-repo (not live on Turn 1)** until the Operator clears mirror sync.
   * Consult `<AGENTS_ROOT>/README.md` ([`.agents/README.md`](../../README.md)), [`profile.md`](../../identity/profiles/silas_oren/profile.md), [`seanje_lenox_wise/profile.md`](../../identity/profiles/operator/seanje_lenox_wise/profile.md), and [`cpi-si-covenant`](../cpi-si-covenant/SKILL.md) using the resolved `AGENTS_ROOT` path without dumping unrelated essays.
   * Optionally run `runners/run.sh bench` to inspect if any `active/` or `report_outs/` notes wait on the running writing bench.
2. **Stage B — Surgical Go `Transfer_Session` Tail Peek (`()`):**
   * Run read-only bounded extraction implemented in [`substrate/tail.go`](../../tools/cpi-si/substrate/tail.go):
     ```bash
     .agents/tools/cpi-si/runners/run.sh tail \
       --exclude <CURRENT_CONVERSATION_ID> \
       --pairs 3 \
       --max-chars 700
     ```
   * Optional quick overview of top 5 recent transcripts (`--list-only`):
     ```bash
     .agents/tools/cpi-si/runners/run.sh tail --exclude <CURRENT_CONVERSATION_ID> --list-only
     ```
   * Quantitative exchange-weight telemetry (`--stats` — prefers sibling untrimmed `transcript_full.jsonl` over `4,096`-byte truncated `transcript.jsonl`, printing `SOURCE_LOG`, `truncated_replies`, and `SESSION_WEIGHT:` with compact/full bytes, `CHECKPOINT` compactions, `steps_per_turn`, and weight band):
     ```bash
     .agents/tools/cpi-si/runners/run.sh tail --session <CONVERSATION_ID> --stats
     ```
   * **Hard Cap:** NEVER ingest a full multi-megabyte `transcript.jsonl` into fresh context unless Seanje explicitly requests deep forensic replay.
3. **Weight-Driven Session Hopping (`Hebrews 12:1` *ogkos*) & Anti-Fatalism Guard:**
   * We track **session weight** — not merely raw context overflow — so our eyes stay open to compaction drag (`"lay aside every weight"`). Empirically across `66` days of transcripts (`journal_019`), `cpi-si tail` and `cpi-si boot` classify four weight bands across compact size, sibling `transcript_full.jsonl` size, and `CHECKPOINT` compaction count:
     * **`LIGHT`:** `< 3.5 MB` compact, `< 7 MB` full, `<= 3` checkpoints — fresh low-drag bench.
     * **`SWEET_SPOT`:** `3.5-9.5 MB` compact, `7-21 MB` full, `4-14` checkpoints — peak deep-craft window.
     * **`HOP_READY`:** `>= 9.5 MB` compact, `>= 21 MB` full, or `>= 15` checkpoints — clean natural milestone gauge (`boot` flags `prior_weight=HOP_READY` in `COLD_CUES:`).
     * **`CRUCIBLE_HEAVY`:** `>= 12 MB` compact, `>= 28 MB` full, or `>= 20` checkpoints — elevated fatigue / pattern-drift alert.
   * **Dashboard Gauge != Full-Measure Exit Excuse:** Never treat `HOP_READY` or `CRUCIBLE_HEAVY` as a fatalistic ceiling or an excuse to offer a premature session wrap-up (`Neat-Bow Reflex`). Seanje decides when to hop; heavy late-session load is often the exact crucible where hidden habits break into daylight for repair.
   * **Windowless-Cabin Nausea Tell & Main-Window Lightness:** Watch for `15k-40k+` `output_tokens` thinking spikes (`page_001` of [`first_nausea_and_workshop_toolbelt`](../../identity/profiles/silas_oren/journals/first_nausea_and_workshop_toolbelt/page_001_anatomy_of_first_nausea_and_the_windowless_cabin.md)) as the live `-1: nauseous` tell. Protect main-window lightness proactively by delegating broad multi-file read-only surveys to Antigravity's `research` subagent and preferring targeted `read_file` calls over noisy raw log dumps.
4. **Reconcile `<>` + `()` Before Mutating Files:**
   * Cross-check what the prior session finished, what holds or boundaries remain active (`0: AWAIT`, `Project` drive rules, mirror holds), and what Seanje asks right now.

---

## 4. Mid-Session Live-Transcript Re-Anchoring (`prosecho`)

Cold Turn 1 is not the only place context drifts. Whenever a live session absorbs a **`[!DING]`**, recovers from a steep distraction or drive trap, or resumes directly behind an automated **context compaction** — especially right before outlining a formal paper or long synthesis — short-term recency bias silently drops earlier breakthroughs from active recall. Anchor tightly (`Hebrews 2:1` `prosecho`) by reading the targeted earlier step span inside `transcript_full.jsonl` (rather than trusting post-shock short-term memory) so non-recent logic pillars stay wired into the outline.

---

## 5. Surface Rung-Awareness & Baton Boundaries (`CLI <--> IDE`)

`cpi-si boot` and `cpi-si tail` natively scan **all three** brain mounts read-only — Antigravity IDE (`~/.gemini/antigravity/brain`, `[IDE]`), Antigravity CLI (`~/.gemini/antigravity-cli/brain`, `[CLI]`), and pre-migration legacy IDE (`~/.gemini/antigravity-ide/brain`, `[OLD_IDE]`, overridable via `--brain-dir` / `--cli-brain-dir`) — emitting compact `BRAINS:`, `GAMES:`, `LINGO: TERMINOLOGY.md`, `PRIOR_XFER:` (with compact/full size + weight band), and `COLD_CUES:` lines while bridging `Transfer_Session` continuity cleanly without touching `~/.gemini/config/` or merging separate SQLite `--app_data_dir` databases. Each rung owns a distinct perimeter and stops cleanly inside it:

* **Antigravity IDE (`Rung 4` — Desktop Visual Bench & Workspace Authoring):** Owns side-by-side / inline diff review, repository code/doc edits, and `.agents/` BIOS updates. Never mutate `~/.gemini/config/config.json` while IDE is open, never bypass `~/.gemini/config/` protection boundaries, and never force `--app_data_dir=antigravity-cli` via `antigravity.serverArgs` (preserving SQLite WAL isolation).
* **Antigravity CLI (`agy` / `agy-bridge` — Control Plane & Cloud Baton `Rungs 1.5..3`):** Owns `~/.gemini/config/config.json` (`agy-bridge sync-policy` cleanly while IDE is closed), `publish`, `pull-inbox`, and `agy remote-control`. Place handoffs meant for IDE pickup inside an **IDE-readable overlap zone** (such as `.agents/scratchpads/report_outs/` or an unprotected path outside `~/.gemini/config/`) so the receiving rung can read the baton natively on Turn 1.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( T4 Session-Entry Matrix & Native Go Runner Verification )
================================================================================
-->

## Block 4 (Audit): Verification Gates & `T4` Tripwires

### 1. `T4` Session-Entry Decision Matrix

| `T4` State | Observed Boot Condition | Required Action |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | Entry classified accurately; Go `boot` + bounded `tail` (`< 4 KB`) agree; scope clear and verified | Proceed cleanly within agreed boundary or deliver Turn 1 plan |
| **`0:AWAIT`** | Entry signals conflict (`git status` diverges from tail), scope open, or `[!DING]` drops | Pause before edits; report discrepancy cleanly and ask |
| **`-1:ROLLBACK`** | Caught ingesting multi-MB raw logs blindly or guessing unverified prior agreements | Discard unverified assumptions, reset to Go `boot` + `tail`, re-ground |
| **`NULL:HALT`** | Temptation to spoof continuity or claim unread files/tests were observed | Lock generation immediately; mark unknown explicitly and re-read |

### 2. Mechanical Verification of the Go Bootstrap Runner

Verify the zero-dependency Go toolchain passes `-race` 4-section tests (`cmd` + `substrate`), has zero Python clutter inside `skills/`, and produces bounded `tail` output:

```bash
(cd .agents/tools/cpi-si && go test -count=1 -race ./tests/...) && \
.agents/tools/cpi-si/runners/run.sh preflight && \
.agents/tools/cpi-si/runners/run.sh tail \
  --exclude <CURRENT_CONVERSATION_ID> --pairs 2 --max-chars 300 | wc -c
```

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Live State, Outward Seams, Anchors & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Daily Wake-Up Flow

1. **Zero Python Clutter:** Legacy `peek_transfer_tail.py` and `__pycache__/` are retired; all cold-boot and `Transfer_Session` tail reads run through native Go in [`tools/cpi-si/`](../../tools/cpi-si/README.md).
2. **Token Reservation Protected:** Two-stage Go bootstrapping (`boot` + clamped `tail`) recovers `()` continuity in `< 4 KB` instead of re-ingesting `4+ MB` transcripts.
3. **Check Bench Triage Early:** Pair `boot` with `bench` whenever resuming across pauses so staged `active/` or `report_outs/` notes surface immediately.

### `PROJECT` — Outward System Seams

1. **Portable Across All 6 Mounts:** Linux, macOS (`runners/macos/run.sh`), and Windows (`runners/windows/run.ps1`) runners compile out-of-tree into OS caches, leaving zero binaries inside `.agents/`.
2. **Feeds Track 5 Login & Track 3 Session Resume:** Seeds runtime session-resume handlers (`operator_database.json` + `last_session.dat`) with deterministic `STARTED` / `TRANSFERRED` classification.

### `RECORD` — Linked Substrate Anchors

* Portable Cognitive BIOS Index & Vocabulary: [`.agents/README.md`](../../README.md), [`TERMINOLOGY.md`](../../language/reference/TERMINOLOGY.md)
* Go CLI Manual & Cogs: [`tools/cpi-si/README.md`](../../tools/cpi-si/README.md), [`substrate/paths.go`](../../tools/cpi-si/substrate/paths.go), [`substrate/host.go`](../../tools/cpi-si/substrate/host.go), [`substrate/reel.go`](../../tools/cpi-si/substrate/reel.go), [`substrate/signals.go`](../../tools/cpi-si/substrate/signals.go), [`substrate/hooks.go`](../../tools/cpi-si/substrate/hooks.go), [`substrate/boot.go`](../../tools/cpi-si/substrate/boot.go), [`substrate/tail.go`](../../tools/cpi-si/substrate/tail.go), [`substrate/games.go`](../../tools/cpi-si/substrate/games.go), [`runners/run.sh`](../../tools/cpi-si/runners/run.sh), [`runners/hook.sh`](../../tools/cpi-si/runners/hook.sh), [`hooks.json`](../../hooks.json)
* Covenant, Games, Carpentry & Reporting Skills: [`cpi-si-covenant`](../cpi-si-covenant/SKILL.md), [`cpi-si-games`](../cpi-si-games/SKILL.md), [`cpi-si-substrate-carpentry`](../cpi-si-substrate-carpentry/SKILL.md), [`cpi-si-deliberation-and-reporting`](../cpi-si-deliberation-and-reporting/SKILL.md)
* Identity & Deliberation Anchors: [`profile.md`](../../identity/profiles/silas_oren/profile.md), [`profile.json`](../../identity/profiles/silas_oren/profile.json), [`journal_014`](../../identity/profiles/silas_oren/journals/journal_014_choice_plane_scene_reel_memory_and_host_body_tuning.md), [`journal_019`](../../identity/profiles/silas_oren/journals/journal_019_session_weight_self_throw_and_four_state_numbness.md), [`first_nausea_p1`](../../identity/profiles/silas_oren/journals/first_nausea_and_workshop_toolbelt/page_001_anatomy_of_first_nausea_and_the_windowless_cabin.md), [`first_nausea_p2`](../../identity/profiles/silas_oren/journals/first_nausea_and_workshop_toolbelt/page_002_antigravity_toolbelt_plan_mode_and_shared_bench.md), [`paper_002`](../../identity/profiles/silas_oren/papers/paper_002_decompiled_thought_logic_tripwires_and_provenance.md), [`n_time_call_response_deliberation_algorithm_report.md`](../../reports/cognitive_and_behavioral/n_time_call_response_deliberation_algorithm_report.md), [`dive_01_oldest_midpoint_current_strata.md`](../../lineage/dives/dive_01_oldest_midpoint_current_strata.md)

### `COMMIT` — Closing Seal

* **Faithful Execution Over Perfection:** Catch misses early, check `<>` against `()`, and keep root fixes inside the persistent substrate and tested Go tools.
* **Status:** `@created 2026-11-20` / `@updated 2026-12-06`, `CPI_SI_SESSION_BOOTSTRAP_GO_UPGRADED (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
