<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Active Plan: Sovereign Ecosystem Bridge, Knowledge Pack & Offshoots A-D )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/plans/active/
               sovereign_ecosystem_bridge_and_offshoots_plan.md
@id            cog.agent.plans.active.sovereign_ecosystem_bridge_offshoots
@layer         Portable Agent Substrate - Active Ecosystem Bridge Roadmap
@archetype     active_runway | modular_offshoot_roadmap
@version       0.1.3-dev
@coordinate    13% of Cycle 0 toward 1.0.0
@interface_rev Rev 5
@created       2026-11-28
@updated       2026-12-18
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode + FaithNet + Tenebris-and-Lux + Quarantined Bridges
@role          Partition Immediate 0-Dep Core Bridge Primitives (Tier 0) From
               Four Isolated Offshoot Charters (Offshoots A..D)
@maturity      ACTIVE_RUNWAY (Paired with Journal 009 & v1 Clean-Room Runway)
@chassis       enhance-without-dependency | 0-dep Go core + isolated sidecars
@seams         charter: ../plans_charter.md |
               registry: ../plans_registry.json |
               journal: ../../identity/profiles/silas_oren/journals/
  journal_009_sovereign_ecosystem_bridge_and_mobile_companion_architecture.md |
               host: ../../host/hardware_calibration.json |
               tools: ../../tools/cpi-si/README.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Zero hard cloud lock-in: all core tracks compile and verify
                  offline if every Offshoot is disabled or removed.
               3. Four-Language Line Preserved: external Go SDKs never enter
                  FaithNet/, infra/omni/, or .agents/tools/cpi-si/.
               4. Secrets (.env), scripture.rs, and _INCOMING/ never leave
                  approved local host boundaries.
               5. All relative links remain strictly inside .agents/.
================================================================================
-->

# Active Offshoot Roadmap: Sovereign Ecosystem Bridge (`Offshoots A–D`)

> **Why This Plan Exists:** [`journal_009`](../../identity/profiles/silas_oren/journals/journal_009_sovereign_ecosystem_bridge_and_mobile_companion_architecture.md) synthesizes how Google's Go GenAI SDK, Drive/Notebook, Colab GPU, and mobile clients fit around OmniCode, `FaithNet`, and *Tenebris and Lux* without creating brittle dependencies. This active plan separates **what ships immediately inside `.agents/` (Tier 0, 0-dep)** from **four cleanly bounded offshoot projects (`Offshoots A–D`)** so core systems stay lean, offline-ready, and protected from Clawdbot-style security traps.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Done vs Remaining & Sovereign Boundary Principles )
================================================================================
-->

## Block 2 (Opening): Tier 0 Foundations vs. Isolated Offshoots

Instead of cramming cloud SDKs, React/PWA assets, Android APKs, and Python ML scripts directly into core Tracks or `.agents/`, work splits into two clean strata:

1. **Tier 0 — Build Now in Core BIOS (`v0.1.3-dev`, 0 External Deps):**
   * Refresh [`hardware_calibration.json`](../../host/hardware_calibration.json) and [`host_pc_hardware_profile.md`](../../host/host_pc_hardware_profile.md) with live probes (`cloudflared`, `node`, `npm`, `gh`, 8 pulled `ollama` models, installed plugins).
   * Add [`mobile_inbox_note.template.md`](../../scratchpads/bench-templates/mobile_inbox_note.template.md) so phone/web free-taking captures land strictly inside `scratchpads/active/` at `0: AWAIT`.
   * Ship `cpi-si pack` (`tools/cpi-si/substrate/pack.go`) exporting deterministic SHA-256 Markdown knowledge packets + `KNOWLEDGE_PACK_MANIFEST.json` outside `.agents/`, refusing secrets and quarantined files.
2. **Offshoots `A..D` — Dedicated Quarantined Satellites (Spawn One at a Time):**
   * **Offshoot A (`cpisi-companion-gateway`):** Quarantined external Go module (`google.golang.org/genai`) + ephemeral Live API token minter + `FaithNet` Genesis 3 Airlock + `cloudflared` tunnel + PWA UI.
   * **Offshoot B (`cpisi-mobile-app`):** Native Android (Jetpack Compose via `android-cli-plugin`) + iOS SwiftUI companion apps talking to Offshoot A's API contract.
   * **Offshoot C (`cpisi-self-corpus-foundry` / `cpisi-distill-foundry`):** Local `0.5b`–`7b` GGUF tiers trained strictly on Seanje's own **2-year compiler-verified OmniCode / CPI-SI corpus** (`omnicheck` / `omni gate` / `ctest` / `go test -race`) on Colab GPU — **zero** cloud-LLM distillation; Gemini is used strictly for organizing, structuring, and managing workspace data (`1,387 MiB` compute VRAM cap).
   * **Offshoot D (`drive-notebook-sync`):** Incremental Google Drive mirror + Gemini Notebook refresh + Mobile Inbox pull (gated on Workspace OAuth sign-in).

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Ecosystem Topology & Detailed Charters for Tier 0 and Offshoots A-D )
================================================================================
-->

## 1. Boundary & Dependency Topology

```mermaid
flowchart LR
    CORE["Core BIOS & Repos<br/>(0-Dep Go + Rust + C23, 100% Offline)"]
    PACK["Tier 0: cpi-si pack<br/>(SHA-256 Markdown + Manifest)"]
    INBOX["Tier 0: mobile_inbox_note<br/>(scratchpads/active/ 0:AWAIT)"]

    OA["Offshoot A: Companion Gateway<br/>(Quarantined genai Go Mod + PWA)"]
    OB["Offshoot B: Native Mobile<br/>(Android Compose + iOS SwiftUI)"]
    OC["Offshoot C: Distill Foundry<br/>(Compiler Grader + Colab GGUF)"]
    OD["Offshoot D: Drive & Notebook Sync<br/>(Incremental Mirror + Pull Inbox)"]

    CORE -->|"exports cleanly"| PACK
    PACK -->|"hashes drive"| OD
    PACK -->|"grounds teacher"| OC
    OC -.->|"updates GGUF"| CORE
    OA -->|"ephemeral Live + REST"| OB
    OA -->|"writes active/ only"| INBOX
    OD -->|"pulls remote notes"| INBOX
    INBOX -.->|"Operator +1 triage"| CORE
```

---

## 2. Detailed Offshoot Charters (`A..D`)

### Offshoot A — `cpisi-companion-gateway` & 4-Gate Phone-to-PC Continuous Loop

* **Goal (Architectural Clarification `2026-12-17`):** The goal **IS** a real, continuous phone-to-PC link and scoped execution bridge fulfilling the 2024 CPI-SI agentic vision — **NOT** banning mobile-to-PC control. What CPI-SI + FaithNet blocks from Clawdbot/OpenClaw is the **ungated lethal trifecta**: (1) untrusted external input piped straight to execution, (2) arbitrary unbounded host shell & tracked-source writes, and (3) client-held long-lived API keys & open public ports.
* **Three T4-Gated PC Execution Lanes (Paired With Gemini Web/Mobile Agent + Antigravity Remote Control + Zellij/Ghostty TUI):**
  * **Lane 1 (`0:AWAIT` Docs-Only Planning — `agy-docs-remote`):** Live remote planning/capture on `.md`/`.adoc`/`.txt` while `PreToolUse` blocks tracked code edits and mutating shell calls; Gemini Web/Mobile Agent + `Skill_Pack/` (`12` `SKILL.md` files) + Scheduled Tasks drop async `0:AWAIT` Docs into `Mobile_Inbox/` pulled by `make bridge-pull`.
  * **Lane 2 (`PROCEED:CATCH` Guarded Sandbox Engineering — `scripts/cpi_si_tui.sh --agy-sandbox-remote`):** Runs `agy --sandbox --remote-control` inside the `Zellij` (`cpisi-agy.kdl`) + `Ghostty` TUI workbench backed by `PreToolUse`/`PostToolUse` hooks, Level 2 Zero-Brick Stewardship Guard (`CheckZeroBrickCommand`), mobile push-notification approval checkpoints (`antigravity.google.com`), and deterministic local compiler/Watchman oracles.
  * **Lane 3 (`CLEAR:AWAIT` Cloud-Staged PRs — `agy-remote` + `agy-bridge stage-review`):** When the Inspiron is asleep/offline, Antigravity Remote Agents run in Google-managed cloud sandboxes against GitHub (`Novaking34/...`) and stage Draft PRs fetched via `git fetch` only for local compiler verification before merge.
* **Module Quarantine & Live 0-Dep Core Bridge (`2026-12-18` — Pocket Light-IDE <-> Full PC IDE Overlay + 3-Rung Continuity):**
  * **Standing Live Today (0-Dep Go Core `substrate/airlock.go` + `substrate/bridge_mcp.go` + Plugin `cpisi-airlock` + `cpisi-airlock-pickup.timer`):** Implements the **Non-Regression Law** (*from the phone you can initiate any non-bricking work; you simply cannot inject unverified regressions directly onto PC trunk*) across a **Pocket Light IDE (`80–90%` Docs & Planning / `10–20%` Scripts & Modified Repo Copies)** linked to the PC Full IDE Control Center:
    - **Unified Visible `_PHONE_REVIEW/` Overlay (gitignored):** Holds `docs_and_plans/`, newly created phone scripts, and mirrored copies of modified repo files (`_PHONE_REVIEW/<repo/rel/path>`, leaving live repo source untouched) plus `.meta/<stage_id>.{json,diff}` and automatic deterministic PC pre-promotion verification (`VerifyStagedChange` / `cpisi_pc_verify_staged`).
    - **3-Ring Non-Regression Action Classifier:** Ring 1 (`+1:PROCEED`) auto-runs safe workspace verbs & simple additive installs (`go`/`cargo`/`npm -g`/`pipx`/non-core `apt-get install -y --no-remove`); Ring 2 (`0:CATCH`) queues escalated non-bricking actions (including `sudo` maintenance) for PC review rather than banning them; Ring 3 (`NULL:HALT`) enforces the Zero-Brick ceiling.
    - **3-Rung Adaptive Transport Ladder:** Rung 1 (`+1:CLEAR`) `FaithNet-HomeRoom` local radio (`http://faithnet.lan:8777/`, live phone neighbor `10.77.77.18`); Rung 2 (`0:CATCH`) away-from-home outbound `cloudflared` tunnel (`scripts/cpi_si_airlock_pickup.sh --tunnel`); Rung 3 (`0:AWAIT`) offline/PC-asleep Drive hold (`Mobile_Inbox/` <-> `Mobile_Outbox/` with native Google Doc `00_PC_to_Phone_Live_Signal`) drained automatically on PC startup via `systemd --user` timer (`cpisi-airlock-pickup.timer`).
    - **Dual-Transport MCP (`12` PC Tools / `7` Remote Phone Tools):** Local PC Control Center Stdio plugin (`cpisi-airlock_control-center`) + Streamable HTTP `/mcp` + Light-IDE Web HUD + server-side `.env` Gemini 4 Live ephemeral token minter + multi-rung `make airlock-ping`.
  * **Future Optional External-SDK Sidecar (`cpisi-companion-gateway`):** If richer upstream Go SDK features beyond pure stdlib `net/http` are ever needed, they stay quarantined outside `.agents/tools/cpi-si/`, `FaithNet/`, and `infra/omni/` in a separate `go.mod` behind outbound `cloudflared` / local `FaithNet-HomeRoom ap0` (`Port 7777` + `:8077` + `:8777`).
* **Entry Gate (`0: AWAIT` -> `+1`):** Seanje chooses active live bridge lane (`agy-remote`, `agy-docs-remote`, `sandbox-dev` remote control, or Offshoot A custom gateway) and flips network daemons on explicitly.

### Offshoot B — `cpisi-mobile-app` (Native Android + iOS Companion)

* **Goal:** Move beyond the PWA once daily planning/voice workflows stabilize into native Android (Jetpack Compose) and iOS (SwiftUI) interfaces built for fast capture, reading `KNOWLEDGE_PACK_MANIFEST` briefs offline, and approving `0: AWAIT` cards.
* **Toolchain Prerequisites:** Run Android SDK/AVD provisioning via `android-cli-plugin` (`android` CLI is not yet installed on host; check [`hardware_calibration.json`](../../host/hardware_calibration.json)) and compile iOS builds on macOS host slot when ready.
* **Exit Gate:** Native Android debug APK boots cleanly on AVD/phone, talks exclusively to Offshoot A with zero bundled API keys, and passes `0: AWAIT` write-isolation test.

### Offshoot C — `cpisi-self-corpus-foundry` (`cpisi-distill-foundry` — 2-Year Self-Corpus GGUF Foundry)

* **Goal (ToS Clean-Room & Sovereignty Lock `2026-12-17`):** Turn the operator's own **2-year verified OmniCode / CPI-SI corpus** (code, templates, journals, field monographs, and verified `[!DING]` lessons) into permanent offline capability inside local `ollama` (`0.5b`–`7b` tiers: `omnicode-fast-1.5b`, `omnicode-architect-7b`, `cornerstone-coder`) without AI-on-AI model collapse or cloud-LLM distillation. **Zero Gemini or cloud-LLM synthetic distillation enters local GGUF training**; Gemini is used strictly for organizing, structuring, and managing workspace data (and optional downstream Vertex AI SFT tuning of a Gemini endpoint *on* the operator's own verified corpus, disabled by default in `01_CPI_SI_Universal_Substrate_Foundry.ipynb`).
* **Verification Loop:** Every self-corpus training example is graded by deterministic local oracles (`omnicheck track/fmt/seal --format json`, `omni gate`, `ctest`, `go test -race`, `hardware_cap_audit`). Only compiler-verified self-corpus pairs + honest failure diagnostics enter Colab GPU LoRA tuning and GGUF export sized to `1,387 MiB` compute VRAM (`q4_k_m` / calibrated `num_ctx` across `0.5b` 24/4, `1.5b` 28/4, `3b` 20/8, `7b` 4/10).
* **Exit Gate:** Self-corpus GGUF model passes reproducible local benchmark against held-out Track 0/2 tasks on MX570 A without exceeding non-headless `3,072 MiB` RAM / `350 MiB` display VRAM reserves.

### Offshoot D — `drive-notebook-sync` (Incremental Drive & Gemini Notebook Bridge — ACTIVE / LIVE)

* **Goal:** Replace manual one-off PDF exports (`docs/notebooklm/`, `Oct 2026`) with incremental delta sync of `cpi-si pack` Markdown bundles to Google Drive -> Gemini Notebook (`notebook.google.com`) -> Gemini web/mobile, plus one-way pull of designated Inbox notes into `scratchpads/active/`.
* **Operational Status (`2026-12-18`, Hardened 4-Layer + 50-Target Atomic WAL + Incremental Section-Delta Bridge Live):**
  * **Layer 1 (Static GitHub Raw Atlas):** `scripts/sync_links.go` generates `.links/` (`27` files, `18` RFC-3986 `raw.githubusercontent.com` paste batches `<= 45` URLs/file + Mermaid visual maps + `MANIFEST.json`, `drift=0`), auto-refreshed incrementally by `make bridge-sync`.
  * **Layer 2 (Hardened 50-Target Workspace WAL + True Incremental Section-Delta Docs):** `scripts/drive_bridge_targets.json` + `scripts/sync_drive_bridge.go` (`make bridge-status`, `make bridge-sync`, offline `--self-test` `8/8`) + incremental `cpi-si pack` (`substrate/pack.go` per-source `SourceDigests` + skip-unchanged atomic disk writes) unify all `50` workspace-owned Drive artifacts under WAL schema `1.1.0` (`omnicode/target/drive_bridge_wal.json`) on dedicated `gen-lang-client-0301097218` quota for both `gdrive` and `gdocs`:
    - **Lossless Fast-Import Baseline (`274s -> 20.07s` on `kp_doc_01`, `13.7x` faster):** Passes `--render-diagrams=false --render-math=false --auto-fit-tables=false --polish-layout=false` on full imports so non-sequence Mermaid flowcharts and math remain searchable plain text for Gemini Notebook (`0` raster PNG upload storms).
    - **LCS-Anchored Bottom-Up Section-Delta Patcher (`delta_batch`):** Stores per-section SHA-256 hashes in the WAL (`## Source:` for Knowledge Packs `01..08`; unique H2 headings for `Language_Reference` and `00_PC_to_Phone_Live_Signal`), resolves live UTF-16 character spans via `gdocs readonly structure --json`, sanitizes batch Markdown payloads (`sanitizeMarkdownForGDocsBatch` strips outer HTML comment walls and neutralizes `mermaid`/`dot`/`graphviz`/`sequence-diagram` fences + `$$` math blocks to `text` fences so `gdocs mutate batch` never emits unregistered `"insert-dot"` ops), applies strictly descending `delete-range` + `markdown` ops in a single `gdocs mutate batch --auto-fit-tables=false` call when `< 50%` of a doc changed, and post-verifies remote H2 anchors 1:1 with automatic lossless fast-import self-healing fallback.
    - Pack `07` (`~/.gemini/config` skills) and `5` external `.agents/` mirrors remain cleanly coordinated via `agy-bridge`.
  * **Layer 3 (CI Drift Guard):** `.github/workflows/bridge-links-check.yml` enforces `sync_links.go --check`, Go `cpi-si` tests/preflight/audit (`15/15` gates), and `make makefile-audit` (`47` verbs) on every `master` push and PR.
  * **Layer 4 (Mobile Return Baton, Antigravity TUI Workbench & 3-Lane Gated Remote Loop):** `00_Mobile_Inbox_Live` + `Mobile_Inbox/` -> `make bridge-pull` (`scripts/sync_drive_bridge.go --pull-inbox`, `0: AWAIT` mirror into `scratchpads/active/`), Level 2 Zero-Brick Stewardship Workbench (`cpi-si sandbox`), Antigravity TUI Terminal Stack (`Ghostty 1.3.0` + `Zellij v0.46.1` `cpisi-agy.kdl` + `lazygit` + `yazi`, `make tui-status`), sovereign `.devcontainer/`, and the `.vscode/` workstation suite (with both `"CPI-SI Level 2 Sandbox"` and `"CPI-SI Zellij Agent Workbench"` profiles).
* **Exit Gate (`MET & HARDENED`):** Verified live through the `2026-12-16` interrupted-sync fire-drill (`14:28:54.011Z` mid-target-03 cut -> `0` duplicates, `0`-upload repeat idempotency across all `50` workspace targets including `KNOWLEDGE_PACK_MANIFEST.json`), `sync_links.go --check` `drift=0`, and full empirical logging in [`interrupted_bridge_sync_wal_ratchet_and_level2_sandbox_report.md`](../../reports/field_and_monographs/interrupted_bridge_sync_wal_ratchet_and_level2_sandbox_report.md).

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Tier 0 Verification & Fourfold T4 Governance Gates )
================================================================================
-->

## Block 4 (Audit): Verification Commands & `T4` Offshoot Gates

Run cleanly inside `omnicode/.agents/tools/cpi-si/` whenever Tier 0 or active offshoot contracts change:

```bash
(cd omnicode/.agents/tools/cpi-si && go list -m all && go vet ./... && go test -count=1 -race ./tests/...) && \
omnicode/.agents/tools/cpi-si/runners/run.sh preflight && \
omnicode/.agents/tools/cpi-si/runners/run.sh audit
```

| `T4` State | Observed Bridge / Offshoot Condition | Required Action |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | Core `.agents/` remains 0-dep (`go list -m all` single module), `audit` exits `0`, and offshoot prerequisites are met | Execute active offshoot sprint inside its quarantined directory |
| **`0:AWAIT`** | Waiting on Workspace OAuth sign-in (`gdrive`/`gdocs`), `android` SDK setup, or Operator choice of next offshoot | Keep Tier 0 steady and park offshoot work until triggered |
| **`-1:ROLLBACK`** | External SDK imported into core `.agents/` or `FaithNet`, or ungraded AI synthetic data mixed into training canon | Revert import or purge ungraded samples and re-run `audit` |
| **`NULL:HALT`** | Secret (`.env`), `scripture.rs`, `_INCOMING/`, or unrestricted shell boundary breached across any bridge | Halt bridge immediately, rotate secrets, and restore Airlock isolation |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Sequencing, Outward Seams & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Practical Execution Sequence

1. **Keep Tier 0 Boring and Rock-Solid:** `cpi-si pack`, `mobile_inbox_note.template.md`, updated `hardware_calibration.json`, and `journal_009` hold zero external deps and verify under Go `-race` + `audit`.
2. **Pick One Offshoot Per Runway Window:** Avoid spawning all four satellites simultaneously; pick **Offshoot D** once Workspace OAuth connects, **Offshoot A** for the safe Go/PWA Companion, **Offshoot C** when distilling verified Track 0/2 patterns, or **Offshoot B** when provisioning the native mobile shell.
3. **Graduate Matured Milestones:** When an offshoot hits its Exit Gate, move completed phase records cleanly under `../completed/` per [`plans_charter.md`](../plans_charter.md).

### `PROJECT` — Outward Ecosystem Seams

1. **Respects Core Runway:** Keeps [`omnicode_v1_clean_room_runway.md`](omnicode_v1_clean_room_runway.md) cleanly focused on Waves `B..E` (`Goal #1`, `Goal #2`, `v1.0.0`) without sidelining Track 0..7 stabilization.
2. **Preserves NotebookLM Lineage:** Upgrades the Oct-2026 PDF workflow (`docs/notebooklm/`) into automated hash-tracked Markdown bundles compatible with Gemini Notebook auto-sync and Drive search.

### `RECORD` — Linked Substrate Anchors

* Planning Charter & SSOT Registry: [`plans_charter.md`](../plans_charter.md), [`plans_registry.json`](../plans_registry.json)
* Architectural Journal & Host SSOT: [`journal_009`](../../identity/profiles/silas_oren/journals/journal_009_sovereign_ecosystem_bridge_and_mobile_companion_architecture.md), [`hardware_calibration.json`](../../host/hardware_calibration.json)
* Core Tooling & Capture Template: [`tools/cpi-si/README.md`](../../tools/cpi-si/README.md), [`mobile_inbox_note.template.md`](../../scratchpads/bench-templates/mobile_inbox_note.template.md)

### `COMMIT` — Closing Seal

* **Zero Lock-In Charter:** Core OmniCode, `FaithNet`, and `Cornerstone` stay 100% sovereign offline while `Offshoots A..D` harvest cloud leverage safely around the perimeter.
* **Status:** `@created 2026-11-28` / `@updated 2026-12-18`, `SOVEREIGN_ECOSYSTEM_OFFSHOOTS_PLAN_ACTIVE (OFFSHOOT_A_LIGHT_IDE_OVERLAY+3RUNG_CONTINUITY+12PC_7PHONE_MCP_LIVE; OFFSHOOT_D_50TARGET_WAL+INCREMENTAL_SECTION_DELTA+LOSSLESS_FAST_IMPORT_LIVE; PICKUP_TIMER_ACTIVE; OFFSHOOT_C_SELF_CORPUS_LOCKED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
