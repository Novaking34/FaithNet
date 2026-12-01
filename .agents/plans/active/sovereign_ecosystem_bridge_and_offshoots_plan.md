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
@updated       2026-11-28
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
   * **Offshoot C (`cpisi-distill-foundry`):** Compiler-graded synthetic synthesis (`omnicheck` / `omni gate` / `ctest` filter) + Colab GPU fine-tuning into local `ollama` GGUF tiers (`1,387 MiB` VRAM cap).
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

### Offshoot A — `cpisi-companion-gateway` (Quarantined Go Gateway + PWA)

* **Goal:** Provide a safe "Jarvis planning & free-taking window" usable from phone/tablet without Clawdbot's open-shell attack surface.
* **Module Quarantine:** Lives strictly outside `.agents/tools/cpi-si/`, `FaithNet/`, and `infra/omni/` (separate `go.mod` allowed to import `google.golang.org/genai v1.78.0+`).
* **Hard Security Contract:** Reads `.env` server-side only; exposes ephemeral single-use Live API tokens via `AuthTokens.Create`; exposes **zero** host `exec`/shell endpoint; restricts writes strictly to `scratchpads/active/mobile_inbox_*.md`; enforces FaithNet Genesis 3 Airlock (`+1/0/-1`) and `FaithNet-HomeRoom` LAN / `cloudflared` Zero-Trust transport away from home.
* **Entry Gate (`0: AWAIT` -> `+1`):** Seanje approves gateway directory location and PWA-first launch.

### Offshoot B — `cpisi-mobile-app` (Native Android + iOS Companion)

* **Goal:** Move beyond the PWA once daily planning/voice workflows stabilize into native Android (Jetpack Compose) and iOS (SwiftUI) interfaces built for fast capture, reading `KNOWLEDGE_PACK_MANIFEST` briefs offline, and approving `0: AWAIT` cards.
* **Toolchain Prerequisites:** Run Android SDK/AVD provisioning via `android-cli-plugin` (`android` CLI is not yet installed on host; check [`hardware_calibration.json`](../../host/hardware_calibration.json)) and compile iOS builds on macOS host slot when ready.
* **Exit Gate:** Native Android debug APK boots cleanly on AVD/phone, talks exclusively to Offshoot A with zero bundled API keys, and passes `0: AWAIT` write-isolation test.

### Offshoot C — `cpisi-distill-foundry` (Compiler-Graded Eval & Colab GGUF)

* **Goal:** Turn cloud reasoning capacity (`gemini-4-carbon`, `gemini-decision-1`) into permanent offline capability inside local `ollama` (`omnicode-fast-1.5b`, `omnicode-architect-7b`, `cornerstone-coder`) without AI-on-AI model collapse.
* **Verification Loop:** Every synthetic code/spec example generated by cloud models is graded by deterministic local oracles (`omnicheck track/fmt/seal --format json`, `omni gate`, `ctest`, `go test -race`). Only verified examples + honest failure diagnostics enter training sets for Colab GPU LoRA tuning and GGUF export sized to `1,387 MiB` compute VRAM (`q4_k_m` / calibrated `num_ctx`).
* **Exit Gate:** Distilled GGUF model passes reproducible local benchmark against held-out Track 0/2 tasks on MX570 A without exceeding non-headless `3,072 MiB` RAM / `350 MiB` display VRAM reserves.

### Offshoot D — `drive-notebook-sync` (Incremental Drive & Gemini Notebook Bridge)

* **Goal:** Replace manual one-off PDF exports (`docs/notebooklm/`, `Oct 2026`) with incremental delta sync of `cpi-si pack` Markdown bundles to Google Drive -> Gemini Notebook (`notebook.google.com`) -> Gemini web/mobile, plus one-way pull of designated Inbox notes into `scratchpads/active/`.
* **Prerequisite Gate (`0: AWAIT`):** Seanje signs into Google OAuth for `gdrive` / `gdocs` in Plugins Manager and designates target Drive folder IDs (read-only Drive audit first).
* **Exit Gate:** Repeat `pack` + sync skips unchanged SHA-256 packets (`0` redundant uploads) and verified Inbox notes arrive under `scratchpads/active/` cleanly passing `runners/run.sh audit`.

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
* **Status:** `@created 2026-11-28` / `@updated 2026-11-28`, `SOVEREIGN_ECOSYSTEM_OFFSHOOTS_PLAN_ACTIVE (0:AWAIT ON OFFSHOOT LAUNCH)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
