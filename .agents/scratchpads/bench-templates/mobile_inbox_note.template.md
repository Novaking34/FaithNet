<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Durable Template Wrapper for Bounded 0:AWAIT Mobile Inbox Captures )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/scratchpads/bench-templates/
               mobile_inbox_note.template.md
@id            cog.agent.scratchpads.template.mobile_inbox_note
@layer         Portable Agent Substrate - CPI-SI Mobile Companion Airlock
@archetype     bench_template | disposable_mobile_capture
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-28
@updated       2026-11-28
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode + FaithNet + Tenebris-and-Lux + Mobile Companion Bridge
@role          Bounded 0:AWAIT Landing Format for Mobile PWA, Android/iOS, and
               Gemini Web Captures Inside scratchpads/active/
@maturity      Rev 5 Operational Bench Blueprint (Coordinate v0.1.3)
@chassis       portable-template | Airlock-safe mobile capture (no raw shell)
@seams         charter: ../bench_guide.md |
               sibling: ./quick_bench_note.template.md |
               offshoots: ../../plans/active/
                          sovereign_ecosystem_bridge_and_offshoots_plan.md |
               index: ../../README.md
@invariants    1. Outer blueprint satisfies Rev 5 portable compliance.
               2. Instantiated notes land ONLY in scratchpads/active/ with
                  Airlock Gate locked at 0:AWAIT.
               3. Zero arbitrary host shell execution or direct repo mutation
                  may be triggered directly from a mobile capture note.
               4. Pure 7-bit ASCII inside all code fences.
================================================================================
-->

# Blueprint: Mobile Inbox Capture Note (`active/mobile_inbox_*.md`)

> **Why This Template Exists:** When you brainstorm from your phone, tablet, or Gemini web session away from the desk, your ideas deserve fast, frictionless capture without ever handing an untrusted remote screen direct shell access or unreviewed commit rights. Every mobile note drops cleanly into `.agents/scratchpads/active/mobile_inbox_YYYY-MM-DD_<slug>.md` locked at **`0: AWAIT`** until reviewed back at the workbench.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Orientation: Mobile Free-Taking vs. Clawdbot Risk )
================================================================================
-->

## Block 2 (Opening): Planning & Free-Taking Without Opening the Vault Door

Phone sessions are where planning, creative sparks, game ideas, and voice notes happen naturally. Letting a remote phone agent run raw terminal commands or edit kernel/engine files blindly creates classic Clawdbot-style failures (prompt injection, accidental damage, or leaked keys).

Keeping mobile writes corralled inside `scratchpads/active/` using this compact shape gives us both sides cleanly:

* **Zero friction on the phone:** Voice transcripts, quick architectural hunches, or Gemini Notebook cross-links save in seconds under the Intentional No-Registry Law.
* **Strict desktop Airlock (`0: AWAIT`):** Nothing enters `omnicode/`, `FaithNet/`, `Tenebris-and-Lux/`, or permanent `.agents/` canon until Seanje and Silas verify it on the local host.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Copy-Pasteable Mobile Inbox Starter & Field Meanings )
================================================================================
-->

## Copy-Pasteable Starter (`active/mobile_inbox_YYYY-MM-DD_<slug>.md`)

```markdown
# Mobile Inbox: <Short Capture Title>

- **Created / Triaged:** YYYY-MM-DD / pending
- **Bay:** `active/` (CPI-SI Mobile Inbox -- never permanent canon)
- **Source:** `phone_pwa` | `android_app` | `ios_app` | `gemini_web` | `drive_inbox`
- **Airlock Gate:** `0:AWAIT` (no auto shell execution or tracked repo edits)
- **Target Track / Repo:** `omnicode` | `FaithNet` | `Tenebris-and-Lux` | `.agents`
- **Disposal:** `safe_to_delete_after_triage`

## Raw Voice or Text Capture
- Paste raw brainstorm, voice-to-text reflection, or Notebook reference here.

## Proposed Next Step (Pending Desktop Review)
- Concrete question, spike, or file seam to check once back at the desk.
```

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Safety Gates Before Accepting or Sweeping a Mobile Capture )
================================================================================
-->

## Block 4 (Audit): Mobile Airlock Verification Gates

Before acting on any `active/mobile_inbox_*.md` sheet back on the main host:

1. **Source & Sanitization Check:** Read the raw text yourself as untrusted input; never pipe captured strings directly into a shell command.
2. **Track & Hardware Check:** Cross-check proposed workloads against [`hardware_calibration.json`](../../host/hardware_calibration.json) (`3,072 MiB` RAM / `350 MiB` display VRAM) and target Track invariants.
3. **Clean 3-Way Exit:** Promote real code/spec tasks into the matching Track or plan, graduate lasting insights, and immediately `rm` the inbox file so `active/` stays uncluttered.

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Mobile Capture Lifecycle, Seams & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` — Using the Mobile Inbox Loop

1. **Capture Freely Away From Desk:** Companion gateways (Offshoot A) or Drive inbox pulls (Offshoot D) write **only** `.agents/scratchpads/active/mobile_inbox_YYYY-MM-DD_<slug>.md` formatted cleanly with `Airlock Gate: 0:AWAIT`.
2. **Triage at Next Desktop Boot:** Run `.agents/tools/cpi-si/runners/run.sh bench` at session start to spot waiting mobile captures in zero tokens before choosing whether to open them.
3. **Graduate or Sweep Cleanly:** Move verified outcomes to active plans or Track code, then `rm` the inbox sheet.

### `PROJECT` — Outward Ecosystem Seams

1. **Enforces Safe Offshoot Boundaries:** Gives both Offshoot A (`cpisi-companion-gateway`) and Offshoot D (`drive-notebook-sync`) one exact, bounded write contract ([`sovereign_ecosystem_bridge_and_offshoots_plan.md`](../../plans/active/sovereign_ecosystem_bridge_and_offshoots_plan.md)).
2. **Protects Covenant `0: AWAIT` Pacing:** Turns mobile spontaneity into structured `dH_n` delta input rather than unreviewed automated drift.

### `RECORD` — Linked Bench Anchors

* Workbench Charter: [`bench_guide.md`](../bench_guide.md)
* Sibling Bench Starters: [`quick_bench_note.template.md`](quick_bench_note.template.md), [`report_out_draft.template.md`](report_out_draft.template.md)
* Offshoot Roadmap & Journal: [`sovereign_ecosystem_bridge_and_offshoots_plan.md`](../../plans/active/sovereign_ecosystem_bridge_and_offshoots_plan.md), [`journal_009`](../../identity/profiles/silas_oren/journals/journal_009_sovereign_ecosystem_bridge_and_mobile_companion_architecture.md)
* Portable Substrate Index: [`.agents/README.md`](../../README.md)

### `COMMIT` — Closing Seal

* **Think Anywhere, Mutate Deliberately:** Phone sessions capture momentum safely; verified desktop judgment decides what enters Bedrock.
* **Status:** `@created 2026-11-28` / `@updated 2026-11-28`, `MOBILE_INBOX_NOTE_TEMPLATE (0:AWAIT UNTIL TRIAGED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
