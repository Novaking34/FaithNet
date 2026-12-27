# Mobile Inbox: Phone-to-PC Bridge Wiring Contract (Cloud Side Ready -> PC Side Handoff)

- **Created / Pulled:** `2026-12-17T13:03:28.828Z` / `2026-12-17` (`agy-bridge pull-inbox --force`)
- **Bay:** `active/` (CPI-SI Mobile Inbox -- never permanent canon)
- **Source:** `gemini_web` -> `BigHouse_Living_Bridge/Mobile_Inbox/` (`16MKcw0oyb-qjt3ZG87slid_n3IqQdL4dXchV7sJpMqw`)
- **Source Doc:** https://docs.google.com/document/d/16MKcw0oyb-qjt3ZG87slid_n3IqQdL4dXchV7sJpMqw/edit
- **Airlock Gate:** `0:AWAIT` (pulled into workbench scratchpad; no auto shell execution or direct canon edits)
- **Target Track / Repo:** `bridge` | `.agents` | `omnicode` (CPI-SI Lens: `Silas Oren`)
- **Staged Branch / PR:** `none`
- **Disposal:** `safe_to_delete_after_triage`

## Architectural Clarification (Phone-to-PC Link vs. Clawdbot)

- The goal **IS** a real phone-to-PC link (and scoped execution bridge) — **NOT** banning mobile-to-PC control.
- What CPI-SI + FaithNet specifically prevents from Clawdbot/OpenClaw is the **ungated lethal trifecta**:
  1. Untrusted/unfiltered external input going straight to execution (solved by `0:AWAIT` capture + `T4` Airlock).
  2. Arbitrary unbounded host shell & tracked-source writes (solved by `PreToolUse` / `W^X` / Level 2 Zero-Brick Sandbox / compiler-verified staging + Genesis 3 `+1/0/-1` Airlock).
  3. Client-held long-lived API keys & open public SSH/HTTP ports (solved by server-side `.env` + single-use ephemeral Live tokens + outbound-only `cloudflared` tunnel / local `FaithNet-HomeRoom ap0` Port `7777` + `:8077` / Antigravity reverse tunnel).

## Cloud-Side Wiring Completed (`2026-12-17`)

- `gemini-spark-instructions` skill updated (`v0.1.3-dev`, 5-Block voice, `CPI-` before `-SI`, exact Dell Inspiron 16 5640 Ollama bounds, ToS Clean-Room Guardrail).
- Persistent workspace memories updated (`topics/omnicode_and_millennium_os` and `workflows/assistant_collaboration`), including Offshoot C locked strictly to the operator's own 2-year verified OmniCode corpus (zero cloud-LLM distillation).
- Prior capture Doc verified & filed: `2026-12-17_capture_mobile-agent-calibration-and-flow` (`00_Mobile_Inbox_Live` untouched).
- Two static read-only review reports prepared in chat: `OmniCode v0.1.3-dev Calibration & Interconnectivity Flow` and `Mobile Agents in OmniCode v0.1.3-dev — Architecture & Report-Out`.

## PC-Side Wiring Checklist on Inspiron 16 5640 (`2026-12-17`)

1. [x] Run `agy-bridge pull-inbox` and land both `2026-12-17` capture Docs into `omnicode/.agents/scratchpads/active/`.
2. [x] Run `agy-bridge ladder` to verify Rungs `1..4` locally (all `READY`).
3. [ ] Confirm `Skill_Pack/` upload in Gemini Settings -> Skills (`12` `SKILL.md` files).
4. [ ] Select active live bridge track when ready (network daemons kept parked at `0:AWAIT` until operator flip):
   - **Track A (Zero Custom Code Today — Cloud Sandbox):** Antigravity Remote Agents (`agy --remote-agent`) + attached GitHub (`Novaking34/...`) and `BigHouse_Living_Bridge` Drive folder.
   - **Track B (Scoped Local Docs-Only Control):** `agy-docs --remote-control` (source writes blocked by `PreToolUse`).
   - **Track B+ (Guarded Local Sandbox Engineering — NEW TUI Workbench):** `scripts/cpi_si_tui.sh --agy-sandbox-remote` inside `Zellij` (`cpisi-agy.kdl`) + `Ghostty` + Level 2 Zero-Brick Stewardship Sandbox + mobile push-notification approval checkpoints (`PROCEED:CATCH`).
   - **Track C (Sovereign Bridge — Offshoot A):** `cpisi-companion-gateway` Go module (`google.golang.org/genai`, ephemeral Live token minter, FaithNet Genesis 3 Airlock, outbound `cloudflared` tunnel, optional remote MCP over streamable HTTP mapped in `~/.gemini/config/mcp_config.json`).
5. [ ] **PC-to-Cloud Return Signal (`0:AWAIT`):** Record which bridge track goes live and current `agy-bridge` / TUI workbench receipts back in Gemini Web/Mobile chat or `Mobile_Inbox/`.
