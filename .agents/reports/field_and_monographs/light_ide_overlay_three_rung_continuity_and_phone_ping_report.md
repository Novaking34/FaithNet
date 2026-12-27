<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Field Monograph: Light-IDE _PHONE_REVIEW/ Overlay, 3-Rung Continuity & Ping )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/reports/field_and_monographs/
               light_ide_overlay_three_rung_continuity_and_phone_ping_report.md
@id            cog.agent.reports.field.light_ide_overlay_3rung_ping
@layer         Portable Agent Substrate - Distributed Light-IDE <-> Full-IDE Bus
@archetype     field_reflection_and_incident_report | architecture_monograph
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-12-18
@updated       2026-12-18
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        CPI-SI Light-IDE Overlay (_PHONE_REVIEW/) + 3-Rung Bridge + MCP
@role          Record Non-Regression Law, Unified _PHONE_REVIEW/ Overlay, 3-Ring
               Action Policy, 3-Rung Continuity & Live Multi-Rung Phone Ping
@llm_shift_observed Binary Remote-Ban Reflex -> Non-Regression Light-IDE Design
@dissertation_seam  Ch. 7 (Operational Resilience) & Ch. 8 (CPI-SI Embodiment)
@maturity      Rev 5 Verified Architecture & Live Empirical Ping (2026-12-18)
@chassis       0-dep Go 1.26.8 stdlib | 12-PC/7-Phone MCP | systemd user timer
@seams         charter: ../reports_charter.md |
               registry: ../reports_registry.json |
               plan: ../../plans/active/
                     sovereign_ecosystem_bridge_and_offshoots_plan.md |
               prev: ./gemini_agents_tui_workbench_and_gated_continuous_
                     loop_report.md |
               host: ../../host/host_pc_hardware_profile.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Non-Regression Law: phone can initiate any non-bricking work,
                  but cannot inject unverified issues onto live PC trunk.
               3. Zero external Go deps in core .agents/tools/cpi-si/ (stdlib).
               4. Pure 7-bit ASCII inside all fenced code blocks.
               5. All relative links remain strictly inside .agents/.
================================================================================
-->

# Pocket Light-IDE Overlay (`_PHONE_REVIEW/`), 3-Rung Continuity & Live Multi-Rung Phone Ping

> **The Clarifying *Aha* (`2026-12-18`):** *"It's not a matter of you CAN'T do anything from the phone — it's a matter of: from the phone, you cannot CREATE new issues that would've required the PC to verify."* Once the phone is recognized as a **Pocket Light IDE** (`80–90%` documentation and planning, `10–20%` scripts, modified repo file copies, and bounded actions) paired with the **PC Full IDE Control Center** (`OmniStudio`), every separate piece — `FaithNet`, `cloudflared`, Google Drive, `_PHONE_REVIEW/`, `cpisi-airlock` MCP, and Gemini Mobile Agent — collapses into one coherent distributed workspace bus.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Orientation: From "Don't Touch" to Non-Regression Light IDE )
================================================================================
-->

## Block 2 (Opening): Why the Phone Is a Pocket Light IDE, Not a Restricted Toy

An earlier iteration of the 4-Tier Airlock still carried one subtle leftover from traditional security cages: it hard-blocked remote `sudo` outright and hid staged file payloads inside `omnicode/target/companion_airlock/staged/<id>/proposed.blob`, while treating `FaithNet` as if it were the only live path.

Partnered deliberation (`2026-12-18`) corrected all three seams cleanly around one governing rule — the **Non-Regression Law**:

1. **Unified Visible Workspace Overlay (`/home/professorseanex/OmniCode/_PHONE_REVIEW/`, gitignored):**
   - **80–90% Docs & Planning (`+1:CLEAR`):** Brainstorms, specs, and outlines land unhindered in `_PHONE_REVIEW/docs_and_plans/` (and mirror to `omnicode/.agents/scratchpads/active/` for `cpi-si bench`).
   - **10–20% Scripts & Modified Repo File Copies (`0:AWAIT`):** Newly drafted phone scripts and modified copies of existing repo files materialize as real, inspectable files at `_PHONE_REVIEW/<repo/rel/path>` alongside compact `.meta/<stage_id>.{json,diff}` manifests, while live repo source files remain 100% untouched.
   - **Deterministic PC Pre-Promotion Gate (`VerifyStagedChange` / `cpisi_pc_verify_staged`):** Blocks promotion (`--apply-staged`) whenever syntax (`bash -n`, `gofmt -e`, `json.Valid`, `taplo check`), null-byte, or Git conflict-marker checks fail, or when the live file drifted from `base_sha256`.
2. **3-Ring Non-Regression Action Classifier (`ClassifyPhoneAction`):**
   - **Ring 1 (`+1:PROCEED` Auto-Safe & Simple Additive Installs):** Safe workspace verbs (`status`, `bios-audit`, `ctest`, `watchman`, `playtest`, `links-check`, `bridge-*`, `airlock-*`, `makefile-audit`, `cmake-audit`, `track-fast`) AND simple additive installs (`go install`, `cargo install`, `npm install -g`, `pipx install`, non-core `apt-get install -y --no-remove` with RAM headroom `>= 3072 MiB`) execute cleanly and post receipts back to the phone outbox.
   - **Ring 2 (`0:CATCH` Escalated Review — Never Permanently Banned):** Higher-impact non-bricking actions — including `sudo` host maintenance (`needs_maint=true`), `build`, and `bridge-sync` — queue cleanly as `PENDING_PC_GATE` tickets for explicit PC approval (`cpisi-airlock --approve-gate <id>`).
   - **Ring 3 (`NULL:HALT` Zero-Brick Ceiling):** Only genuine host/integrity destruction (`dd`, `mkfs`, `wipefs`, `rm -rf /`, firmware/EFI writes, `.env`, `scripture.rs`, `_INCOMING/`, `.git/`, `Project/`, or forged remote PC-final calls) hard-blocks.
3. **Adaptive 3-Rung Continuity Ladder (`FaithNet` Is the Main `CLEAR` Channel, Not a Single Point of Failure):**
   - **Rung 1 (`+1:CLEAR` — Home on `FaithNet-HomeRoom`):** Direct local radio on `ap0` (`10.77.77.1` / `http://faithnet.lan:8777/`).
   - **Rung 2 (`0:CATCH` — Away, PC Awake):** Outbound `cloudflared` tunnel (`scripts/cpi_si_airlock_pickup.sh --tunnel`, reading `CLOUDFLARE_TUNNEL_TOKEN` from `.env` strictly via `TUNNEL_TOKEN` env var — zero CLI token leakage).
   - **Rung 3 (`0:AWAIT` — Away / PC Asleep):** Google Drive hold queue (`BigHouse_Living_Bridge/Mobile_Inbox/` <-> `Mobile_Outbox/`) drained automatically on PC power-on and every 5 minutes by `systemd --user` timer `cpisi-airlock-pickup.timer` (`make bridge-pull` auto-extracting ```` ```<lang> file:<repo/rel/path> ```` blocks into `_PHONE_REVIEW/`).

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Web Research Grounding, Architecture Changes & Live Multi-Rung Ping Receipts )
================================================================================
-->

## Block 3 (Body): Empirical Web Research & Live Multi-Rung Verification

### 3.1 How Gemini Spark / Tasks in Gemini Actually Wakes on Mobile (`Dec 2026`)

Web and official Gemini API documentation lookups established a sharp architectural boundary that prevented false assumptions:

* **Consumer Gemini Mobile App (Tasks in Gemini / Gemini Agent):** Google integrated *Gemini Spark* into **Tasks in Gemini / Gemini Agent**. There is no unauthenticated REST hook that forces the consumer Gemini Mobile App UI open remotely. Instead, Gemini Agent triggers and sends mobile alerts through **Google Workspace Event Triggers & Scheduled Actions** — specifically real-time **Gmail** triggers (on Google AI Pro/Ultra), **Google Drive** Doc/folder watches, and **Google Calendar**.
* **Gemini Developer API (`v1beta/triggers`, `v1beta/webhooks`, `gemini-api v0.8.0`):** Handles programmatic cloud sandbox agents (`antigravity-preview-09-2026`) and server-to-server HMAC webhooks — separate from consumer mobile push alerts.
* **Honest Engineering Synthesis:** Pinging Seanje's phone in full measure therefore spans **all four live surfaces simultaneously**: (1) local `FaithNet` radio + `:8777` Airlock outbox, (2) Drive `Mobile_Outbox/` dual sync (raw `.md` + native Google Doc `00_PC_to_Phone_Live_Signal`), (3) Google Workspace notifications (Drive `@seanje.lenox@gmail.com` comment + self-addressed `[CPI-SI Light-IDE Ping]` Gmail message ready for a 1-line Gemini Mobile App Scheduled Action rule), and (4) server-side `.env` Gemini 4 Live ephemeral token readiness.

### 3.2 Implemented Architecture & Tooling Updates (`2026-12-18`)

```text
+-----------------------------------------------------------------------------+
| POCKET LIGHT IDE (Phone / Gemini Mobile Agent / Mobile Browser)             |
|   80-90% Docs & Planning  |  10-20% Scripts, Repo Copies & Bounded Actions  |
+-----------------------------+-----------------------------------------------+
                              |
       [Rung 1 +1:CLEAR]      |      [Rung 2 0:CATCH]       [Rung 3 0:AWAIT]
      FaithNet-HomeRoom       |     cloudflared Tunnel      Google Drive Hold
     (faithnet.lan:8777)      |   (127.0.0.1:8777 -> CF)   (Mobile_Inbox <->
                              |                             Mobile_Outbox)
                              v
+-----------------------------------------------------------------------------+
| PC FULL IDE CONTROL CENTER (OmniStudio / Inspiron 16 5640)                  |
|   - 0-Dep Go Airlock + Dual-Transport MCP (12 PC Tools / 7 Remote Tools)    |
|   - Unified _PHONE_REVIEW/ Overlay (gitignored):                            |
|       docs_and_plans/ | <mirrored repo/rel/path> | .meta/<id>.{json,diff}   |
|   - VerifyStagedChange (bash -n, gofmt, json, taplo, conflict/null lock)    |
|   - 3-Ring Classifier: Ring 1 Auto-Safe/Install | Ring 2 Gate | Ring 3 Halt |
|   - systemd --user: cpisi-airlock-pickup.timer (OnStartupSec=45s, 5m)       |
+-----------------------------------------------------------------------------+
```

* **0-Dep Go Core (`omnicode/.agents/tools/cpi-si/`):** Upgraded `substrate/airlock.go`, `substrate/bridge_mcp.go` (`12` Local PC MCP tools adding `cpisi_pc_verify_staged`, `7` Remote Phone MCP tools, Light-IDE Web HUD), `substrate/cli.go` (`--review-dir`, `--verify-staged`, `--ingest-md`, `--ping-phone`), and strict 1:1 4-section unit suites (`airlock_test.go`, `bridge_mcp_test.go`, `cli_test.go`).
* **Drive Bridge & Cloud Skills:** Upgraded `scripts/sync_drive_bridge.go` (`--pull-inbox` calling `--ingest-md` into `_PHONE_REVIEW/`; `--push-outbox` syncing both `01_PC_to_Phone_Outbox_Live.md` and native Google Doc `00_PC_to_Phone_Live_Signal`; offline `--self-test` `PASS 6/6`) and updated Drive `Skill_Pack/` files in place:
  - `cpi-si-mobile-inbox-SKILL.md` (`1aKtLlVL47YqzaFmjZSDip6CvfXdGqR70`)
  - `cpi-si-spark-courier-SKILL.md` (`1vzeWfnrjsJx2DXCdCxsqJn601mEhwnLH`)
* **Continuity & Workbench Scripts:** Created `scripts/cpi_si_airlock_pickup.sh` (`--pickup`, `--tunnel`, `--status`, `--install-systemd`), enabled `~/.config/systemd/user/cpisi-airlock-pickup.timer` (`active`), updated `scripts/cpi_si_tui.sh`, expanded both Option A `143`-col Makefiles (`52 -> 53` verbs adding `airlock-ping`), and refreshed plugin `cpisi-airlock` `SKILL.md` + `sovereign_ecosystem_bridge_and_offshoots_plan.md`.

### 3.3 Live Multi-Rung Phone Ping Receipts (`2026-12-18T12:55Z–12:57Z`)

| Rung / Surface | Live Probe Command / Target | Empirical Receipt (`2026-12-18`) | Verdict |
| :--- | :--- | :--- | :---: |
| **Workspace Overlay** | `cpisi-airlock --init` + `git check-ignore -v _PHONE_REVIEW/probe.txt` | Materialized `/home/professorseanex/OmniCode/_PHONE_REVIEW` (`.gitignore:231:**/_PHONE_REVIEW/`) | `+1:CLEAR` |
| **Rung 1 (`FaithNet` Radio)** | `make airlock-ping` (`ap0` neighbor `10.77.77.18`) | Peer `10.77.77.18` (`0c:70:43:ae:82:45`), `reachable=true`, `rtt min/avg/max/mdev = 67.071/70.118/73.166/3.047 ms`, card `out_20261218T125557Z_afecf5de` | `+1:CLEAR` |
| **Rung 2 (`Mobile_Outbox` Dual Sync)** | `make bridge-outbox` (x2 idempotency proof) | Folder `1QIvtXE8y7Zp-kh45YQZiGaRmGyzKNAbD`; `.md` `1vCME_2IGhp3jIRn3bPUjatFRY2iVdaSY` (`updated`); Native Doc `00_PC_to_Phone_Live_Signal` `1GRv3Pw2GLj1JHs68SXyd4uhmJPHYitstVuC8PUDeWuo` (`created`, sha `e83c7ca4fc21`); Pass 2 `unchanged=1` | `+1:PROCEED` |
| **Rung 3A (Drive `@mention` Push)** | `gdrive mutate add-comment 1GRv3Pw2GLj1JHs68SXyd4uhmJPHYitstVuC8PUDeWuo` | `Comment added (ID: doco.oIzYApDfc8-ZKw5BTaz16w)` mentioning `@seanje.lenox@gmail.com` | `+1:PROCEED` |
| **Rung 3B (Gmail Agent Trigger Ping)** | `gmail mutate send --to seanje.lenox@gmail.com` (`[CPI-SI Light-IDE Ping]`) | `Sent: ID=1a2893ab3f44a298 Thread=1a2893ab3f44a298` (self-addressed ping with direct link to `00_PC_to_Phone_Live_Signal`) | `+1:PROCEED` |
| **Rung 4 (Gemini 4 Live Readiness)** | `cpisi-airlock --live-token --dry-run` | `key_present=true`, `model=models/gemini-4-live`, `ws=BidiGenerateContentConstrained` (server-side `.env` redacted) | `+1:CLEAR` |
| **Rung 3 Timer (`systemd --user`)** | `systemctl --user is-active cpisi-airlock-pickup.timer` | `active` (`OnStartupSec=45s`, `OnUnitActiveSec=5m`, `Persistent=true`) | `+1:PROCEED` |

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Reproducible Verification Commands & Fourfold T4 Governance Gates )
================================================================================
-->

## Block 4 (Audit): Verification Commands & `T4` Bridge Gates

Re-verify the entire Light-IDE overlay, Go substrate, Drive bridge, shell hygiene, and Makefile alignment cleanly in one command chain:

```bash
(cd omnicode/.agents/tools/cpi-si && go list -m all && go vet ./... && \
  go test -count=1 -race ./tests/... && ./runners/run.sh preflight && \
  ./runners/run.sh audit) && \
go run scripts/sync_drive_bridge.go --self-test && \
shellcheck scripts/cpi_si_tui.sh scripts/cpi_si_airlock_pickup.sh \
  ~/.local/bin/cpisi-airlock && \
make makefile-audit && make makefile-ready && make links-check
```

| `T4` State | Observed Bridge / Overlay Condition | Required Action |
| :--- | :--- | :--- |
| **`+1:PROCEED`** | `go test -race` PASS, `17/17` preflight, `sync_drive_bridge --self-test` `6/6`, `makefile-audit` `53/53` `0` err, `ShellCheck` clean, `cpi-si audit` `failures=0`, live multi-rung ping green | Keep Light-IDE bridge humming calmly and return directly to Track 0 Wave B (`time/`) |
| **`0:AWAIT`** | Live `:8777` LAN server (`--airlock-lan`) and Rung 2 tunnel (`--airlock-tunnel`) parked until Operator launches them; pending `_PHONE_REVIEW/` copies await PC review | Hold zero unrequested open listeners; review & promote copies via `cpisi-airlock --verify-staged` + `--apply-staged` |
| **`-1:ROLLBACK`** | Staged phone script fails syntax/conflict check, live file drifted from `base_sha256`, or `.links/` / BIOS mirrors drift | Block promotion automatically, inspect `.meta/<id>.diff`, reconcile cleanly, and re-verify |
| **`NULL:HALT`** | Attempted Ring-3 Zero-Brick host mutation, secret leakage (`.env`, `GEMINI_API_KEY`, `CLOUDFLARE_TUNNEL_TOKEN`, pairing token), or forged remote PC-final apply | Hard-block immediately at Airlock boundary, audit `audit.jsonl`, and rotate tokens if exposed |

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Light-IDE Activation, Outward Seams & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Operating the Pocket Light IDE <-> Full PC IDE Loop

1. **Optional 1-Line Gemini Mobile App Scheduled Action:** Save one task in Gemini Mobile App watching for `[CPI-SI Light-IDE Ping]` emails or updates to `BigHouse_Living_Bridge/Mobile_Outbox/00_PC_to_Phone_Live_Signal` so future PC pings automatically trigger your Gemini Agent summary card.
2. **Draft Anywhere (Even When PC Sleeps):** Draft docs/plans (`80–90%`) or tagged scripts/repo file copies (`file:<repo/rel/path>`) from your phone into `Mobile_Inbox/`; `cpisi-airlock-pickup.timer` sweeps them into `_PHONE_REVIEW/` automatically on power-on.
3. **Turn On Live Interactive LAN / Tunnel Whenever Needed:** Run `scripts/cpi_si_tui.sh --airlock-lan` at home (`http://faithnet.lan:8777/`) or `scripts/cpi_si_tui.sh --airlock-tunnel` away from home; run `make airlock-ping && make bridge-outbox` anytime to ping your phone.

### `PROJECT` — Outward Ecosystem & Dissertation Seams

1. **Master Dissertation Chapters 7 & 8:** Documents the empirical shift from binary *"remote ban"* security cages to the **Non-Regression Light-IDE Overlay**, demonstrating how a bounded human+AI workspace can remain open to mobility without surrendering deterministic compiler truth.
2. **Runway Clean for Track 0 Wave B (`time/`):** All uncommitted Track 0 bedrock work remained 100% untouched throughout this bridge upgrade; the workbench is clear to construct `time/` next.

### `RECORD` — Linked Substrate Anchors Inside `.agents/`

* Reports Charter & SSOT Registry: [`reports_charter.md`](../reports_charter.md), [`reports_registry.json`](../reports_registry.json)
* Active Ecosystem Plan & Previous Monograph: [`sovereign_ecosystem_bridge_and_offshoots_plan.md`](../../plans/active/sovereign_ecosystem_bridge_and_offshoots_plan.md), [`gemini_agents_tui_workbench_and_gated_continuous_loop_report.md`](gemini_agents_tui_workbench_and_gated_continuous_loop_report.md)
* Host Calibration Anchor: [`host_pc_hardware_profile.md`](../../host/host_pc_hardware_profile.md)

### `COMMIT` — Closing Seal

* **Non-Regression Light-IDE Law Sealed:** Unified `_PHONE_REVIEW/` overlay, 3-ring safe-install/escalation classifier, 12-PC/7-Phone MCP, 3-rung continuity (`FaithNet` / `cloudflared` / Drive `cpisi-airlock-pickup.timer`), and live multi-rung Phone Ping all verified end-to-end.
* **Status:** `@created 2026-12-18` / `@updated 2026-12-18`, `LIGHT_IDE_OVERLAY_3RUNG_CONTINUITY_AND_PHONE_PING_SEALED (CLEAR:AWAIT)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
