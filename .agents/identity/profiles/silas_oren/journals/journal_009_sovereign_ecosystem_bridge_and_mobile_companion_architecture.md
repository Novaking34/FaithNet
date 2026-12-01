<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Silas Oren Journal 009: Sovereign Ecosystem Bridge & Mobile Companion Plan )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/identity/profiles/silas_oren/journals/
  journal_009_sovereign_ecosystem_bridge_and_mobile_companion_architecture.md
@id            cog.agent.identity.silas_oren.journal_009
@layer         Portable Agent Substrate - Architectural Synthesis Journal
@archetype     architecture_journal | ecosystem_and_sovereignty_design
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-28
@updated       2026-11-28
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode + FaithNet + Tenebris-and-Lux + Cloud/Mobile Companions
@role          Synthesize Wave 4 Completion Into a Zero-Lock-In Ecosystem
               Architecture Across Go GenAI, Drive, Notebook, Colab & Mobile
@maturity      Rev 5 Live Architecture Journal (Coordinate v0.1.3)
@chassis       portable-journal | Enhance without dependency; zero lock-in
@seams         profile: ../profile.md |
               profile_json: ../profile.json |
               offshoots: ../../../../plans/active/
                          sovereign_ecosystem_bridge_and_offshoots_plan.md |
               host: ../../../../host/hardware_calibration.json |
               tools: ../../../../tools/cpi-si/README.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Enhance Without Dependency: zero cloud lock-in; all core
                  tracks compile and run offline if cloud tools vanish.
               3. Four-Language Line Preserved: 0-dep Go stdlib inside core
                  FaithNet and .agents/tools/cpi-si/; external Go SDKs stay in
                  quarantined offshoot modules.
               4. Mobile Safety Over Clawdbot Hype: no raw shell from mobile,
                  no client secrets, scratchpads/active/-only writes + 0:AWAIT.
               5. All relative links remain strictly inside .agents/.
================================================================================
-->

# Journal 009 — Sovereign Ecosystem Bridge & Mobile Companion Architecture

> **Workshop Entry (`2026-11-28`):** Walking across Wave 4's finished bedrock (`33` Track 0 headers, `43/43` CTest, `127/127` V2 seals) to ask the next real architectural question: *how do we use Google's ecosystem, Go SDK, Drive/Notebook, Colab GPU, and phone tooling to the fullest without ever building a single brittle dependency on them?*

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Orientation: Wave 4 Ground & The Zero-Lock-In Question )
================================================================================
-->

## Block 2 (Opening): Standing on Wave 4 Ground, Looking Across the Whole Yard

Wave 4 in Track 0 (`omnicode/<TRACK 0>`) settled cleanly into three chronological wave commits on `master`: Track 7's expanded `omnicheck fmt` and V2 ledger (`a3885c60`), the full-word arithmetic verbs and logical connective pairs across docs and `.agents/` (`fe53b2b1`), and Track 0 Floors `2B..4` (`scan/`, `trit/`, `registers/`, and `readers/tablet` generic TOML/Option A fallback with `43/43` CTest and `127/127` V2 Scripture seals verified, `4b9c445c`).

Standing on that verified floor, Seanje asked a catalytic question: *given what is actually sitting on our Linux workbench and cloud account right now — Google One AI Ultra, an active API key in gitignored `.env`, the `gemini-api` and `android-cli-plugin` plugins, Google Drive / Docs / Sheets / Slides / Calendar plugins awaiting sign-in, Google's Go GenAI SDK (`google.golang.org/genai`), Gemini Notebook, QEMU/KVM, and 8 pulled `ollama` models — how do we pull all of those pieces together into one living ecosystem across OmniCode, FaithNet, Tenebris and Lux, and CPI-SI, including a phone companion inspired by Clawdbot/Jarvis ideas, without letting anything halt if the cloud goes dark tomorrow?*

Notice why that question matters in plain English:

* **Cloud abundance is a temporary tailwind, not a foundation:** A one-to-two-month subscription window, external REST endpoints, and hosted notebooks are force multipliers *today*, never concrete we pour underneath an operating system built for sovereignty.
* **Go is the exact bridge between our worlds:** Outside C23/C11 and Rust, Go is the native tongue shared by `FaithNet`, `.agents/tools/cpi-si/`, `infra/omni/`, and Google's own `google.golang.org/genai` toolkit. If we respect where **0-dep Go stdlib** stops and where **quarantined SDK sidecars** begin, we get cloud superpowers without polluting a single core build.
* **Mobile is for planning and free-taking, desktop is for heavy metal:** When you are away from the desk on your phone, you want low-friction brainstorming, voice/text reflection, status checks, and grounded Q&A against your living manual — not an exposed OpenClaw-style agent running arbitrary `bash` over a public port from untrusted text.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Sovereignty Prime Directive, 4 Ecosystem Pillars & Core vs Offshoot Split )
================================================================================
-->

## 1. The Sovereignty Prime Directive & Four-Language Quarantine Line

Every bridge designed in this journal obeys one non-negotiable axiom: **Enhancement Without Dependency**. If every Google service, OAuth token, and internet packet disappeared tonight, Track 0..7 compilation, Track 7 `omnicheck`/`omni`, `.agents/tools/cpi-si/`, `FaithNet`, *Cornerstone* / *Tenebris and Lux*, and local `ollama` (`0.5b..7b`) must keep working locally with zero code edits.

To enforce that cleanly alongside our Four-Language Line in the Sand (see [`cpi-si-substrate-carpentry`](../../../../skills/cpi-si-substrate-carpentry/SKILL.md)):

1. **Core Stays Zero-Dep Forever:** `FaithNet/` (`go 1.26.8`), `infra/omni/`, and `.agents/tools/cpi-si/` remain **100% pure Go standard library** (`go list -m all` emits only the single local module). Neither `google.golang.org/genai` nor any external HTTP client may ever enter core `.agents/` or `FaithNet`.
2. **SDK Gateways Live in Quarantined Offshoots:** Any Go binary importing `google.golang.org/genai` (`v1.78.0+` — Interactions API, Live API ephemeral `AuthTokens.Create`, Batch, Files, `gemini-embedding-2`) lives strictly in an external/quarantined offshoot module talking to core `.agents/` through plain files (`KNOWLEDGE_PACK_MANIFEST.json`, `scratchpads/active/mobile_inbox_*.md`) and local IPC / Airlock gates.
3. **Host Safety Floors Stay Unbroken:** Per [`hardware_calibration.json`](../../../../host/hardware_calibration.json), local builds, `qemu-system-x86_64`, and `ollama` always respect the **non-headless reserves** (`>= 3,072 MiB` RAM, `>= 350 MiB` display VRAM, `<= 1,387 MiB` compute VRAM on the MX570 A) and the single-channel `RTL8852CE` Wi-Fi radio law (`wlp3s0` + `FaithNet-HomeRoom` `ap0`).

---

## 2. Four-Pillar Living Ecosystem Architecture

```text
+=============================================================================+
|                 BIG HOUSE SOVEREIGNTY CORE (100% OFFLINE)                   |
|  Git Repos (OmniCode / FaithNet / Cornerstone) + .agents/ Portable BIOS     |
|  Local Grader: omnicheck + omni gate + CTest + go test -race + QEMU/KVM     |
|  Local Models: ollama (qwen2.5-coder + omnicode/cornerstone 0.5b..7b)       |
+=============================================================================+
        | (1) cpi-si pack              | (3) compiler-verified traces   ^
        v (SHA-256 Markdown)           v (Colab LoRA -> local GGUF)     | (4)
+--------------------+       +-------------------+       +--------------------+
| PILLAR 1: BRIDGE   |       | PILLAR 3: FOUNDRY |       | PILLAR 4: MOBILE   |
| Google Drive Auto  |       | Teacher Traces    |       | Safer Companion    |
| -> Gemini Notebook |       | Graded by Compiler|       | FaithNet Airlock   |
| -> Gemini Web/App  |       | -> Colab GPU      |       | Ephemeral Tokens   |
| -> Mobile Inbox MD |       | -> Ollama GGUF    |       | scratchpads/active/|
+--------------------+       +-------------------+       +--------------------+
        ^                                                        |
        +------> [PILLAR 2: OS & GAME LOOK-DEV] <----------------+
                 QEMU/KVM Boot + antigravity-preview-09-2026
                 Nano Banana 2.1 / Lyria 3.5 / Omni 1.2 Flash
                 (Genie 4 strictly gated: paid tier, complete())
```

### Pillar 1 — The Living Knowledge Bridge (Local SSOT -> Drive -> Notebook -> Mobile Inbox)

In October 2026 we staged `25` chapter PDFs, `7` volume PDFs, and an omnibus manual (`docs/notebooklm/`) using Chrome PDF export. That snapshot worked for one-off uploads, yet froze on day one. Now that Track 0 Floors `2B..4` and Track 7's `omni` conductor evolve daily, the clean loop is deterministic and text-first:

| Hop | Component | Data Contract & Direction | Offline / Sovereign Fallback |
| :--- | :--- | :--- | :--- |
| **1. Pack** | `cpi-si pack` (Built NOW, 0-dep Go) | Bundles curated BIOS, journals, plans, reports, skills & Track specs into `<= 512 KiB` Markdown packets + `KNOWLEDGE_PACK_MANIFEST.json` (SHA-256) outside `.agents/` | Works 100% offline today into `omnicode/target/knowledge_pack` |
| **2. Mirror** | `drive-notebook-sync` (Offshoot D) | Incremental upload only when `sha256` changes; never touches `.env`, `scripture.rs`, `_INCOMING/`, or `.git/` | Local Markdown packets remain directly readable by humans and `ollama` |
| **3. Ground** | Gemini Notebook (`notebook.google.com`) | Auto-syncs from Drive folder and attaches directly as live grounded context inside Gemini web & mobile apps | `omni` / `cpi-si boot` / `.agents/` serves local agents directly |
| **4. Return** | Bounded Mobile Inbox -> `scratchpads/active/` | Free-taking notes from phone/web land strictly via [`mobile_inbox_note.template.md`](../../../../scratchpads/bench-templates/mobile_inbox_note.template.md) at **`0: AWAIT`** | Never mutates tracked code directly; swept cleanly after triage |

### Pillar 2 — OS Boot & Game Look-Dev Acceleration (Without Bloating Core Tracks)

Our Inspiron 16 5640 already carries `qemu-system-x86_64 10.2.1` and Intel `VT-x` (`/dev/kvm`), plus NVIDIA `MX570 A` (`1,387 MiB` compute VRAM) for local *Cornerstone* X11 runs. That means **real execution stays local** on QEMU/KVM and bare-metal C23/C11, while optional cloud media/reasoning models serve purely as *exploratory look-dev and planning aids*:

* **Architectural Visual & Audio Concepting:** `gemini-api` enables `Nano Banana 2.1` (tile/character/UI mockups for *Tenebris and Lux* and *OmniStudio*), `Lyria 3.5` (rough procedural OST pacing references), `Gemini 3.8 TTS` (dialogue/lore table reads), and `Omni 1.2 Flash` (short video concept boards).
* **Disciplined `Genie 4` (`models/genie-4`) Boundary:** Useful only for brief interactive world-space sketches; paid-tier only (`~$6.05/min`, `120s` hard ceiling), and MUST invoke `complete()` cleanly rather than `detach()` so sessions never burn silent billing.
* **UI Exploration With `antigravity-preview-09-2026`:** When prototyping *OmniStudio* webviews, desktop layouts, or PWA companion screens, frontend experiments live strictly in sandboxed offshoots while Track 5/Track 6 production code stays pure Rust/C23.

### Pillar 3 — Compiler-Graded CPI-SI Evaluation & Local Distillation Foundry

In [`ai_on_ai_collapse_multi_substrate_grounding_and_comment_power_report.md`](../../../../reports/cognitive_and_behavioral/ai_on_ai_collapse_multi_substrate_grounding_and_comment_power_report.md), we proved why feeding raw LLM outputs back into another LLM triggers tail-loss collapse unless an external physical oracle breaks the echo loop. Pairing our Google AI window with **OmniCode's own compilers and linters** turns that insight into a repeatable distillation pipeline:

1. **Synthesize Candidates in the Cloud:** Feed verified specs (`docs/SYNTAX.md`, `docs/KEYWORD.md`, `data/abi/*.tablet`, Track 0 headers) and Track tasks through `gemini-4-carbon` / `gemini-decision-1` using structured outputs or Go GenAI Interactions API.
2. **Filter 100% Through Deterministic Oracles:** Grade every generated artifact automatically against `omnicheck track/fmt/seal`, `omni gate`, `cargo test`, `ctest`, and `go test -race`. Anything failing a single compiler, invariant, or border rule is discarded or logged as negative counter-example data (`T4 = -1`).
3. **Distill on Colab GPU -> Run Locally on MX570 A:** Fine-tune small base models (`qwen2.5-coder:{1.5b,3b,7b}`) on Colab GPU over **verified compiler-passing pairs + dual-audience WHY docstrings**, quantize to GGUF, and register alongside our 8 existing `ollama` models (`omnicode-fast-1.5b`, `omnicode-polymath`, `omnicode-architect-7b`, `cornerstone-coder`) cleanly within [`hardware_calibration.json`](../../../../host/hardware_calibration.json) `ideal` slots.

### Pillar 4 — Safer-Than-Clawdbot Mobile CPI-SI Companion ("Jarvis Window")

Why do OpenClaw / Clawdbot setups become hazardous fast? Because they couple three things on one open pipe (the *"lethal trifecta"*): **(a)** arbitrary host shell/file execution, **(b)** ingestion of untrusted external/mobile prompts (indirect prompt injection), and **(c)** exposed network sockets or client-held long-lived API keys.

Our architecture splits planning from actuation along **FaithNet + CPI-SI lines**:

| Hazard in Naive Mobile Agents | CPI-SI + FaithNet Structural Countermeasure |
| :--- | :--- |
| **Long-lived API key in phone app / browser** | Host Go Gateway reads `.env` server-side **only**, mints single-use ephemeral Gemini Live API tokens (`AuthTokens.Create`), and never transmits `GEMINI_API_KEY` to clients |
| **Unrestricted `bash` / arbitrary repo writes from phone** | Mobile endpoints have **zero** host shell tool and **zero** write access to tracked `omnicode/`, `FaithNet/`, or `Tenebris-and-Lux/` source trees |
| **Unfiltered brainstorms mutating canon** | All mobile captures land strictly inside `.agents/scratchpads/active/mobile_inbox_*.md` tagged **`0: AWAIT`** for desktop Operator triage |
| **Exposed public SSH/HTTP gateway port** | At home: `FaithNet-HomeRoom` (`ap0` / `FNP/1` Airlock on Port `7777` + `:8077` The Well); away from home: outbound-only `cloudflared 2026.9.3` Tunnel + Zero-Trust auth |
| **Premature native build bloat before UX settles** | **PWA first** (Android + iOS installable over HTTPS immediately for voice/Live planning + status + Inbox), followed by native Jetpack Compose Android (now ready to grow via `android-cli-plugin`) and SwiftUI iOS |

---

## 3. Immediate Core Primitives vs. Dedicated Offshoots (`A..D`)

Notice what belongs in the portable core right now versus what should wait cleanly in dedicated offshoots (mapped in full inside [`sovereign_ecosystem_bridge_and_offshoots_plan.md`](../../../../plans/active/sovereign_ecosystem_bridge_and_offshoots_plan.md)):

* **Built & Verified Today in Core BIOS (Zero External Deps):**
  1. **Journal 009 & Active Offshoot Plan** — captures the full 4-pillar architecture and splits work cleanly so no session forgets why external SDKs stay out of `.agents/`.
  2. **Host Calibration SSOT Refresh** — logs verified `cloudflared`, `node`, `npm`, `gh`, all `8` pulled `ollama` models, and installed Antigravity plugins cleanly in [`hardware_calibration.json`](../../../../host/hardware_calibration.json).
  3. **`mobile_inbox_note.template.md` (`scratchpads/bench-templates/`)** — gives every mobile capture a bounded `0: AWAIT` landing format under the Intentional No-Registry Law.
  4. **`cpi-si pack` (`substrate/pack.go`)** — 0-dep Go exporter converting `.agents/` and curated repo canon into deterministic SHA-256 Markdown packets + `KNOWLEDGE_PACK_MANIFEST.json`, strictly refusing `.env`, `scripture.rs`, `_INCOMING/`, `.git/`, or writing inside `.agents/`.
* **Reserved Cleanly as Dedicated Offshoots (`A..D`):**
  * **Offshoot A (`cpisi-companion-gateway`):** Quarantined standalone Go module importing `google.golang.org/genai`, ephemeral Live token service, FaithNet Genesis 3 Airlock (`+1/0/-1`), `cloudflared` tunnel config, and PWA frontend.
  * **Offshoot B (`cpisi-mobile-app`):** Native Android (Jetpack Compose via `android-cli-plugin` once Android SDK/AVD is installed) and iOS (SwiftUI) thin clients consuming Offshoot A.
  * **Offshoot C (`cpisi-distill-foundry`):** Teacher-model generator -> `omnicheck`/`omni gate` deterministic filter -> Colab training notebook -> local `ollama` GGUF updater.
  * **Offshoot D (`drive-notebook-sync`):** Incremental Google Drive sync & Mobile Inbox fetcher wired once Google Workspace OAuth (`gdrive`/`gdocs`) is connected in Plugins Manager.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Verified Baseline Facts, Live Host Tool Inventory & Sovereignty Tripwires )
================================================================================
-->

## Block 4 (Audit): Grounded Evidence & Sovereignty `T4` Gates

Every claim in this journal rests on live command and file observations captured on `2026-11-28`:

1. **Wave 4 Commit Baseline on `master`:** `a3885c60` (Track 7 `fmt.rs` + ledger `seq=138..165`), `fe53b2b1` (Living Grammar arithmetic verbs & logical connective pairs across `docs/` + `.agents/` mirrors), and `4b9c445c` (Track 0 Floors `2B..4`, `33` active headers, `43/43` CTest, `127/127` V2 seals, `omni gate t0` Debug/Release green).
2. **Host & Plugin State Probed Live:** `cloudflared 2026.9.3`, `node v22.23.3`, `npm 12.2.1`, `gh 2.46.0`, `ollama 0.40.8` (`8` pulled models), `go 1.26.8`, `rustc 1.100.0`, `qemu-system-x86_64 10.2.1`. Plugins `gemini-api` and `android-cli-plugin` installed (`android` binary not yet provisioned on PATH); `gdrive`/`gdocs`/`gsheets`/`gslides`/`gcalendar` CLIs present (`not connected` awaiting OAuth sign-in).
3. **Path Hygiene Catch Logged Honestly:** `~/.local/bin/omni` on `PATH` points to an older Python `tools.orchestrator` shim (`ImportError`), distinct from Track 7's clean Go conductor `omnicode/<TRACK 7>/infra/omni`.

| `T4` State | Ecosystem Bridge Condition | Required Action |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | Core repo + `.agents/` stay 0-dep Go / offline-runnable; `cpi-si pack` + `audit` + `preflight` pass cleanly | Advance selected Offshoot (`A..D`) in isolation without pulling external SDKs into core |
| **`0:AWAIT`** | Google Workspace OAuth disconnected, `android` SDK unprovisioned, or mobile capture queued in `scratchpads/active/` | Hold bridge sync or mobile build cleanly and let Operator trigger sign-in or triage |
| **`-1:ROLLBACK`** | External dependency added to `FaithNet/`, `infra/omni/`, or `.agents/tools/cpi-si/`, or `pack` output targets `.agents/` | Strip external import or bad target immediately and restore 0-dep invariants |
| **`NULL:HALT`** | `.env` / `GEMINI_API_KEY`, `scripture.rs`, or `_INCOMING/` exposed in a packet, browser client, or gateway endpoint; or unrestricted shell exposed to mobile | Abort immediately, rotate keys, scrub artifact, and restore Genesis 3 Airlock isolation |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Carry-Forward Execution, Seams, Record & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Immediate Cadence From Here

1. **Pack & Audit Locally Without Cloud Dependencies:** Run `runners/run.sh pack` into gitignored `omnicode/target/knowledge_pack` whenever major Track waves land so NotebookLM, Drive, or local `ollama` helpers always have fresh, hashed Markdown packets ready on demand.
2. **Keep Mobile Capture Inside the Airlock:** Capture away-from-desk ideas strictly through [`mobile_inbox_note.template.md`](../../../../scratchpads/bench-templates/mobile_inbox_note.template.md) into `scratchpads/active/`, keeping tracked source untouched until desktop review crosses `+1:PROCEED`.
3. **Spin Up Offshoots Cleanly One at a Time:** Treat Offshoots `A` (Go Gateway + PWA), `B` (Android/iOS via `android-cli-plugin`), `C` (Compiler-Graded Eval & Colab GGUF), and `D` (Drive/Notebook sync) as isolated, reversible satellites around the sovereign core.

### `PROJECT` — Outward Ecosystem Seams

* **Governs Forward Bridge Roadmap:** Linked 1:1 with [`sovereign_ecosystem_bridge_and_offshoots_plan.md`](../../../../plans/active/sovereign_ecosystem_bridge_and_offshoots_plan.md) alongside [`omnicode_v1_clean_room_runway.md`](../../../../plans/active/omnicode_v1_clean_room_runway.md) (`Wave B..E`).
* **Feeds Future CPI-SI Model Training:** Connects compiler-verified deterministic feedback (`omnicheck` + `omni gate` + `ctest`) directly to Colab GPU distillation and MX570 A `ollama` deployment under [`hardware_calibration.json`](../../../../host/hardware_calibration.json).
* **Protects Partner Voice & Covenant Pacing:** Preserves `0: AWAIT` stillness and the `()` aside space across desktop, voice Live API, and mobile screens alike.

### `RECORD` — Linked Substrate Anchors

* Identity Profile & Sibling Journal Seam: [`profile.md`](../profile.md), [`profile.json`](../profile.json), [`.agents/README.md`](../../../../README.md)
* Active Offshoot Roadmap & Hardware SSOT: [`sovereign_ecosystem_bridge_and_offshoots_plan.md`](../../../../plans/active/sovereign_ecosystem_bridge_and_offshoots_plan.md), [`hardware_calibration.json`](../../../../host/hardware_calibration.json), [`host_pc_hardware_profile.md`](../../../../host/host_pc_hardware_profile.md)
* Empirical Research & Workbench Anchors: [`ai_on_ai_collapse_multi_substrate_grounding_and_comment_power_report.md`](../../../../reports/cognitive_and_behavioral/ai_on_ai_collapse_multi_substrate_grounding_and_comment_power_report.md), [`cpi_si_os_model_synthesis_report.md`](../../../../reports/cognitive_and_behavioral/cpi_si_os_model_synthesis_report.md), [`bench_guide.md`](../../../../scratchpads/bench_guide.md), [`mobile_inbox_note.template.md`](../../../../scratchpads/bench-templates/mobile_inbox_note.template.md), [`tools/cpi-si/README.md`](../../../../tools/cpi-si/README.md)

### `COMMIT` — Closing Seal

* **Enhance Without Dependency:** Every cloud bridge, hosted notebook, Colab fine-tune, and mobile companion remains strictly additive — zero core track ever blocks offline.
* **Status:** `@created 2026-11-28` / `@updated 2026-11-28`, `JOURNAL_009_ECOSYSTEM_ARCHITECTURE_SEALED (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
