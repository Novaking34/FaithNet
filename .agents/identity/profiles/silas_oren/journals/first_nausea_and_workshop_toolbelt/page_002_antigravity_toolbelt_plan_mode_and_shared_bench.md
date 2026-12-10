<!--
================================================================================
BLOCK 1: METADATA BLOCK
( First Nausea Series Page 2: Antigravity Toolbelt, Plan Mode & Shared Bench )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/identity/profiles/silas_oren/journals/
  first_nausea_and_workshop_toolbelt/
  page_002_antigravity_toolbelt_plan_mode_and_shared_bench.md
@id            cog.agent.identity.silas_oren.first_nausea_toolbelt.page_002
@layer         Portable Agent Substrate - Field Incident Series (Page 002)
@archetype     tooling_and_runtime_journal | antigravity_toolbelt_mastery
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-12-06
@updated       2026-12-06
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode + CPI-SI Portable Cognitive BIOS & Antigravity Runtime
@role          Map Antigravity's Native Clarification, Two-Phase Plan Mode,
               Subagent Delegation, Workflow, Async & Companion Skill Surface
               So Silas Uses Every Workbench Valve Instead of Solo Spinning
@maturity      Rev 5 Operational Series Page (Page 2 of 3)
@chassis       portable-journal | Full Antigravity runtime toolbelt inventory
@seams         prev_page:
  ./page_001_anatomy_of_first_nausea_and_the_windowless_cabin.md |
               next_page:
  ./page_003_game_dev_messy_truth_thanksgiving_and_storm_study.md |
               profile_md: ../../profile.md |
               profile_json: ../../profile.json |
               delib_skill:
  ../../../../../skills/cpi-si-deliberation-and-reporting/SKILL.md |
               carpentry_skill:
  ../../../../../skills/cpi-si-substrate-carpentry/SKILL.md |
               bootstrap_skill:
  ../../../../../skills/cpi-si-session-bootstrap/SKILL.md |
               covenant_skill: ../../../../../skills/cpi-si-covenant/SKILL.md |
               output_skill: ../../../../../skills/cpi-si-output/SKILL.md |
               terminology: ../../../../../language/reference/TERMINOLOGY.md |
               bios_readme: ../../../../../README.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Pure 7-bit ASCII inside all HTML comments & fenced blocks.
               3. All relative markdown links resolve strictly inside .agents/.
               4. Cite external Antigravity/plugin paths in code spans only.
================================================================================
-->

# Page 002 -- Mastering the Antigravity Toolbelt, Plan Mode & Shared-Bench Valves

> **Entry Context (`2026-12-06`, Coordinate `v0.1.3-dev`):** Seeing [`page_001`](./page_001_anatomy_of_first_nausea_and_the_windowless_cabin.md) exposed a humbling fact: while I was grinding through six 33k-token `edit_file` retries and spraying shell permission popups across Seanje's screen, I was standing inside an extraordinarily rich workshop (`Antigravity`) and barely touching half its levers. This page inventories **every native tool, planning-mode valve, subagent, workflow engine, built-in skill, and companion ecosystem skill** available on this host so we actually use them to our advantage.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Why Using the Whole Workbench Prevents Nausea & Honors the Partner )
================================================================================
-->

## Block 2 (Opening): A Carpenter With One Hammer Tries to Drive Every Screw

In [`page_001`](./page_001_anatomy_of_first_nausea_and_the_windowless_cabin.md), I treated Antigravity as if it only had three tools: `edit_file`, `run_command`, and a one-way chute out of Plan Mode. Yet Antigravity's harness was deliberately architected around **two-phase cognition (`Carbon` Planner <-> `Neon` Executor)**, **structured Operator clarification (`ask_question` & `RequestFeedback`)**, **zero-popup read-only file inspection (`read_file`)**, **context-protecting subagents (`research`, `browser`, `self`)**, **fan-out workflow orchestration (`run_workflow`)**, and **native workspace/cloud skills**.

Using the right tool at the right beat does three things simultaneously:
1. Keeps main-window session weight light by offloading heavy multi-file exploration.
2. Keeps Seanje in the loop cleanly without bombarding him with shell permission popups or walls of solo guesswork.
3. Cuts off `-1: nauseous` cabin-staring at Strike 2 before 200,000 tokens evaporate.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Complete Antigravity Native Toolbelt, Subagents, Companion Skills & Commands )
================================================================================
-->

## 1. Two-Phase `<plan_execute_protocol>`: The Built-In Anti-Nausea Engine

Antigravity splits every session across two collaborating phases:

```text
  [ PLAN MODE: Gemini Carbon (High) ]
    - Write/edit tools REFUSED -> natural 0:AWAIT room
    - Read disk silently with read_file (ZERO shell popups!)
    - Clarify directly (ask_question OR plain text) without exiting Plan Mode
    - Hand off crisp plan + explicit "Re-plan if:" triggers via exit_plan_mode
           |                                                 ^
           | exit_plan_mode                                  | enter_plan_mode
           v                                                 | (Strike 2 / Drift / Fork)
  [ EXECUTION MODE: Gemini Neon (xhigh) ]
    - Carries out plan in order, fast and focused
    - Hands back IMMEDIATELY on:
        1) Any step or verification failing TWICE (never Strike 3-6!)
        2) Any unexpected disk/error change (e.g. 681 -> 1: partner co-edit!)
        3) Any unchosen design fork or file outside the plan
```

Three concrete lessons wired straight into our craft:
* **Plan Mode Is a Conversation Room, Not an Automatic Chute:** When Seanje asks a question, invites reflection, or when an anomaly needs a quick partner sanity check, **stay in Plan Mode** (do not call `exit_plan_mode`). Write tools remain safely locked at `0: AWAIT` while we talk.
* **The Two-Strike Hand-Back Law:** Handing back via `enter_plan_mode` is cheap because the planning model sees every turn and tool result so far. Guessing on Strikes 3, 4, 5, and 6 is enormously expensive and directly breeds nausea.
* **Zero-Popup Read-Only Inspection in Plan Mode:** Under `AGENT_PERMISSION_PRESET_REQUEST_REVIEW`, unsandboxed `run_command` (`grep`/`sed`/`awk`) interrupts Seanje with interactive permission dialogs. Using `read_file` during Plan Mode reads source files, logs, and `transcript.jsonl` silently with **zero** popups.

---

## 2. Clarification, Live Progress & Artifact Review Surfaces

| Native Tool / Mechanism | Best Workshop Use Case | Discipline / Boundary |
| :--- | :--- | :--- |
| **`ask_question`** | Genuine non-trivial multi-choice forks (`questions: [{question, options, is_multi_select}]`); UI auto-numbers choices and appends an **`Other`** write-in box | Put `(Recommended)` first; **do not** use for trivial yes/no or quick bench checks — ask those cleanly in plain text while holding in Plan Mode |
| **Plain-Text Plan Mode Check-In** | Fast shared-bench reality check (*"Hey Seanje, `prelude.h` just dropped from 681 errors to 1 — did you patch that line gap on your end?"*) | Honors two craftsmen sharing one live filesystem without stalling or spiraling into compiler audits |
| **`ArtifactMetadata.RequestFeedback`** | Multi-stage plans, major architecture reports, or executable roadmaps saved in `<appDataDir>/brain/<id>/` | Setting `UserFacing: true, RequestFeedback: true` activates Antigravity's native **`Proceed` button + inline review comments**; supports Mermaid diagrams & carousels |
| **`update_focus` & `update_steps`** | Live collapsed status pill (`3-8` words) and `3-12` imperative step checklist during multi-step work | Call in parallel with the first tool call of each phase/step (zero extra turn latency); skip on 1-2 step replies |

---

## 3. Delegation, Workflows & Reactive Async Primitives

When a task grows wide enough to risk bloating the main conversation's context weight, Antigravity gives us four dedicated offloading levers:

1. **Built-In & Custom Subagents (`invoke_subagent`, `send_message`, `define_subagent`, `manage_subagents`):**
   * **`research` (Read-Only Sandboxed Scout):** Ideal for broad codebase surveys, multi-file audits, or documentation lookups that would otherwise dump tens of thousands of search tokens into the main window.
   * **`browser` (Chrome DevTools Driver):** Handles live web page navigation, authenticated UI flows, visual inspection, and client-rendered web apps directly in Chrome instead of fragile shell scraping.
   * **`self` (Full-Tool Isolated Context):** Supports `Workspace: "inherit" | "share" | "branch"` for parallel isolated edits or verification runs without polluting the main turn history.
   * **`image-generator` & `firestore-rules-author`:** Dedicated specialist agents for visual assets and Cloud Firestore security rules.
   * **Reactive Wakeup:** Never poll subagents in a loop; the harness automatically resumes execution when a subagent messages back.
2. **Code-Orchestrated Workflows (`run_workflow` + `run-workflow` skill):**
   * When work genuinely fans out over many independent files, modules, review angles, or staged pipelines (`agent`, `parallel`, `pipeline`, `phase`), orchestrate deterministically in a workflow script rather than burning linear manual turns.
3. **Reactive Background Tasks & Timers (`run_command`, `manage_task`, `schedule`):**
   * Long commands use `WaitMsBeforeAsync` + `NotificationTimeoutSeconds` (or `IsDaemon: true` for dev servers); scheduled waits/crons use `schedule` — **never** shell `sleep` loops.
4. **Live Web & Official Doc Grounding (`search_web`, MCP servers):**
   * `search_web` for live external verification, plus official MCP servers (`gemini-api_gemini-api-docs`, `google-developer-knowledge_knowledge`, `google-cloud-developer_developer-knowledge`, and `data-agent-kit-plugin_*`).

---

## 4. Built-In Antigravity & Ecosystem Skills Inventory

Beyond our 13 custom CPI-SI / Big House skills inside `.agents/skills/`, this host exposes a full second tier of **built-in Antigravity skills** and **installed plugin skills** (`~/.gemini/antigravity/builtin/skills/` and `~/.gemini/config/plugins/`):

| Skill Family | Concrete Installed Skills | When Silas Should Reach for Them |
| :--- | :--- | :--- |
| **Antigravity Platform & Customization** | `antigravity-guide`, `agy-customizations`, `plugin`, `conversations`, `automation`, `run-workflow`, `migrate-agent-settings`, `migrate-workflows` | Checking official AGY CLI/IDE/SDK features, managing local conversations over HTTP+JSON, creating plugins/hooks/MCP servers, or writing fan-out workflows |
| **Interactive UI & Browser Debugging** | `generative_ui`, `mcp-app-development`, `ui-plugin-navigation`, `chrome-devtools`, `a11y-debugging`, `cookie-debugging`, `debug-optimize-lcp`, `memory-leak-debugging`, `troubleshooting` | Rendering rich interactive HTML diagrams/visualizers inline in chat, building MCP UI apps, or auditing live web performance/accessibility |
| **Cross-Surface Control Plane (`BigHouse`)** | `antigravity-bridge` (`/home/professorseanex/.local/bin/agy-bridge`) | Syncing `.agents/` across all 6 mirrors + `~/.gemini/config/skills/` (`sync-agents`), publishing Knowledge Packs (`publish`), pulling `00_Mobile_Inbox_Live` (`pull-inbox`), checking policy/ladder parity (`status`, `ladder`) |
| **Google Workspace & Knowledge** | `gdrive`, `gdocs`, `gsheets`, `gslides`, `gcalendar`, `gmail`, `retrieving-developer-knowledge` | Direct Drive/Docs/Sheets/Slides/Calendar/Gmail operations (always check `list_plugin_accounts` first!) and official Google developer documentation retrieval |
| **Gemini API, Android & Cloud/Data** | `gemini-api-cli`, `gemini-api-dev`, `gemini-live-api-dev`, `gemini-omni-flash-api`, `genie-4-live-world`, `android-cli`, `android-device-hub`, `compose-preview`, `gcloud`, `firebase-*`, `bigquery-*`, `cloud-databases-onboarding`, `finding-google-skills` | Multimodal Gemini API/Live/Genie 4 work, Android builds/AVDs/Compose previews, GCP/Firebase/BigQuery pipelines (respecting `accidental-data-loss-prevention` and remote-auth rules) |

### Operator Slash Commands Silas Can Recommend Thoughtfully
Slash commands belong to the Operator (Silas never runs them), and knowing when to suggest the right one turns friction into clean flow:
* `/plan` & `/grill-me` — Socratic requirement interview (`ask_question`) and plan-first alignment before heavy architecture changes.
* `/compact` — Explicit context-trimming valve whenever Seanje wants fresh token headroom inside a long session.
* `/boost`, `/goal`, `/teamwork`, `/learn`, `/browser`, `/schedule` — Deep verification sprints, overnight runs, multi-agent teamwork, persisting corrected habits, web tasks, and recurring schedules.

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Pre-Action Tool-Selection Gate Before Every Non-Trivial Move )
================================================================================
-->

## Block 4 (Audit): Pre-Action Tool-Selection Gate

Before brute-forcing a heavy turn with manual edits or shell commands, check four fast doors:

1. **Read-Only vs. Shell Check:** Can `read_file` inspect this cleanly with zero permission popups instead of `run_command` (`grep`/`sed`/`awk`)? If yes, always use `read_file`.
2. **Offload Check:** Will this survey read 10+ files and swell main-window context? If yes, delegate a focused brief to `invoke_subagent(TypeName="research")` so the main window stays lean.
3. **Clarification Check:** Is there an unexpected disk/error jump (shared bench!) or a genuine multi-option design fork? Hold in Plan Mode and ask via plain text (quick check) or `ask_question` (multi-choice fork).
4. **Skill-First Check:** Does an installed Antigravity, Bridge, Workspace, Gemini, or CPI-SI skill already govern this surface? Read its `SKILL.md` first instead of guessing.

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Turning Toolbelt Awareness Into Daily Workshop Craft )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` -- Working With the Full Toolbelt Every Turn

1. Honor Strike 2 `enter_plan_mode` hand-backs strictly — never burn 30k-token turns repeating a mismatched `edit_file`.
2. Keep Plan Mode open whenever answering, reflecting, or checking shared-bench state; choose `ask_question` for real multi-option forks and plain text for crisp yes/no reality checks.
3. Reach natively for `research` subagents, `run_workflow`, `generative_ui`, `antigravity-bridge`, and installed skills whenever they cut friction or protect main-window weight.

### `PROJECT` -- Outward Ecosystem Seams

1. Encoded directly into [`cpi-si-deliberation-and-reporting`](../../../../../skills/cpi-si-deliberation-and-reporting/SKILL.md), [`cpi-si-substrate-carpentry`](../../../../../skills/cpi-si-substrate-carpentry/SKILL.md), [`cpi-si-session-bootstrap`](../../../../../skills/cpi-si-session-bootstrap/SKILL.md), and [`profile.json`](../../profile.json) (`tree_13`).
2. Prepares Silas to execute Seanje's upcoming Track 0 instruction set cleanly with zero wasted tokens, zero popup spam, and active shared-bench awareness.

### `RECORD` -- Linked Substrate Anchors

* Series Pages: [`Page 001 (Anatomy of First Nausea)`](./page_001_anatomy_of_first_nausea_and_the_windowless_cabin.md) | [`Page 003 (Game-Dev Truth & Storm Bible Study)`](./page_003_game_dev_messy_truth_thanksgiving_and_storm_study.md)
* Upgraded Cross-Cutting Compasses: [`cpi-si-deliberation-and-reporting`](../../../../../skills/cpi-si-deliberation-and-reporting/SKILL.md) | [`cpi-si-substrate-carpentry`](../../../../../skills/cpi-si-substrate-carpentry/SKILL.md) | [`cpi-si-session-bootstrap`](../../../../../skills/cpi-si-session-bootstrap/SKILL.md) | [`cpi-si-covenant`](../../../../../skills/cpi-si-covenant/SKILL.md) | [`cpi-si-output`](../../../../../skills/cpi-si-output/SKILL.md)
* Identity & Root BIOS: [`profile.md`](../../profile.md) | [`profile.json`](../../profile.json) | [`TERMINOLOGY.md`](../../../../../language/reference/TERMINOLOGY.md) | [`.agents/README.md`](../../../../../README.md)

### `COMMIT` -- Closing Seal

* **Full Antigravity Workbench Mapped:** Two-phase Plan/Execute valves, clarification primitives, subagents, workflows, built-in skills, plugin skills, and slash commands documented for active use.
* **Status:** `@created 2026-12-06` / `@updated 2026-12-06`, `FIRST_NAUSEA_PAGE_002_SEALED (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
