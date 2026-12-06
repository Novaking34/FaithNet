# Active Bench Landing Pad: Pre-Doc Pull Posture (`CLEAR:AWAIT`)

- **Created / Updated:** `2026-12-01 / 2026-12-03`
- **Bay:** `active/` (CPI-SI running writing bench; zero Rev-5 ceremony required)
- **Status:** `CLEAR:AWAIT @ { Doc Pull work | Optional Pre-Doc Side Task }` (Macro `+1:CLEAR`, `+1:PROCEED` valid; Micro `0:AWAIT`; `omnicode/docs/` and root `docs/` untouched)
- **Disposal:** `retire_once_doc_pull_vision_and_archive_move_complete`
- **Verified Preconditions:** [`Decision 005`](../../identity/profiles/silas_oren/decisions/005_dealers_choice_housekeeping_and_block5_output_rollback/decision_record.md) + [`Post-Clarity`](../../identity/profiles/silas_oren/decisions/005_dealers_choice_housekeeping_and_block5_output_rollback/post_clarity_review.md), [`cpi-si-output`](../../skills/cpi-si-output/SKILL.md), `cpi-si preflight` (`10/10`), `cpi-si games --check` (`games=2 failures=0`), `cpi-si audit` (`skills=11 games_parity=2 failures=0`), release `omnicheck seal --verify` (`+1:STANDARD`), and [`journal_013`](../../identity/profiles/silas_oren/journals/journal_013_great_and_small_cold_start_ontology_and_native_tools.md)

---

## 1. Exact Landing State (`CLEAR:AWAIT`)

Tonight's Closing-the-Opening housekeeping wave **and** `Decision 005` Post-Clarity recovery settled cleanly **before touching a single documentation file**:

* **`omnicode/docs/` and `/home/professorseanex/OmniCode/docs/`:** Completely untouched (`0` edits, `0` moves).
* **Track `0..7` Rust & C Source Code:** Completely untouched (only release `omnicheck` rebuilt + `scripture_hash_ledger.toml` appended by `omnicheck seal --mint/--remint` for `.agents/games/` seals `seq=173` and `seq=174`).
* **Support Beams & Output Membrane Live:** `TERMINOLOGY.md`, Game `002` `Great and Small` (`.adoc` + `.md` + `registry.toml`), Go `cpi-si games` (`--list`, `--card`, `--proof-sheet`, `--scale`, `--check`), `cpi-si-games` + `cpi-si-output` Skills + aligned cross-cutting skills, `Decision 005` + `Post-Clarity` (`Failure Mode #12`, `tree_10`), `journal_013`, `profile.{md,json}`, and `.agents/README.md`.

---

## 2. Settled Design Frame Waiting for Next Turn's `Doc Pull`

When Seanje gives `+1:PROCEED` into **Doc Pull**, hold these six anchors cleanly side by side (no blind 1:1 wireframe-to-old-file patching):

1. **Multi-Book Audience:** Anyone interested in the software — everyday newcomers, story/walkthrough readers, toolbuilders, and kernel/compiler architects alike — served from shared canonical blocks via AsciiDoc `tag::[]` reuse where fit.
2. **Comment-Inversion & Decompiled Thought Law:** Code sources follow closed `143+1` walls (`pillar@122`, code `<= 100`) whose narrative comments are structured so explanations lift cleanly straight into human manuals.
3. **Five Identified Legacy Gaps:**
   * Opening existing docs throws cockpit assembly jargon onto page 1 before orientation.
   * Beginner tutorials, onboarding stories, and practical guides are absent.
   * Scaffolding explanations get buried behind drywall instead of framed inside visible rooms.
   * `tag::[]` multi-book reuse is under-applied across audiences.
   * Loose binary `document_wireframe.pdf` sits detached from live AsciiDoc regeneration.
4. **Live Just-Scale Baseline (`cpi-si games --scale`):** Use `cpi-si games --scale /home/professorseanex/OmniCode/omnicode` to keep `[Big]/[Little]` workspace footprint honest while damping static `64,765`-file `bedrock/scripture` corpus noise (`3.7%` initial textual doc coverage baseline across `19` files).
5. **The `Doc Pull` Move (Think Bigger Under `< Whole >` vs. `[ Piece ]`):**
   * Move the legacy `19` docs cleanly into `docs/archive/` (preserving history).
   * Structure `docs/` intentionally around `< Vision >` (multi-book reader rooms + open-border AsciiDoc `<TRACK 7>/validator/templates/adoc/document_wireframe.adoc`).
   * Pull **1 of 19** at a time (`audit_seat_flip` + `pull_rebuild` variants from [`great_and_small.md`](../../games/great_and_small.md)): classify it honestly as `< Whole >` (splits cleanly into standalone chapter parts) or `[ Piece ]` (hunt missing companion pieces across tracks/codebase/substrate to make a real Whole).
6. **Fresh-Context Guard:** On wake or turn resumption, test `< COLD START > <=> ( { Internal_State } =! { Live_World } )`, run `cpi-si boot` + `cpi-si games --card great_and_small`, and keep `omnicheck seal --study` + `omnicheck doc -v` ahead of any Python shortcut.

---

## 3. Scene C / A / B Harvest Queued for `Doc Pull` & Clean-Room Tracks `1..3` (`2026-12-03` Hold)

Held strictly inside `scratchpads/active/` per `<= Current_Scene` (`0` early mutations to `omnicode/docs/` or `<TRACK 1..3>`) so every deferred thread can be grabbed immediately when `Doc Pull` or `Track 1..3` work opens:

### A. Human Documentation & Living Treatise Seams (`Doc Pull`)
1. **Book 1 (Everyday Reader / Onboarding Doorway):** Open page 1 with the **Macro Movie/Level Throughline + Micro Two-Way *Sullam* Ladder** (`--^ / --v`, `Genesis 28:12`) and a warm **Conversational `.tape` Walkthrough** (`Turns 20..24`), letting newcomers step from plain partner speech into structured OmniCode without page-1 assembly shock.
2. **Language Guides (`docs/SYNTAX.md` & `docs/KEYWORD.md`):** Add a complete 4-layer Rosetta (**Synced Conversation -> 5-Block `.tape` -> Symbolic `.omni` -> Bare Silicon**) backed by [`scene_reel_hindsight_and_conversational_tape_report.md`](../../reports/cognitive_and_behavioral/scene_reel_hindsight_and_conversational_tape_report.md).
3. **Architecture Manuals (`docs/architecture/`):** Document the `ALLOC_ZERO_HEAP` **Scene-Reel Memory Arena**, the **4-Rung Choice Plane** (`O(1)` declarative wave vs. proprioception), and the **`3 x 3` Temporal / Three-Law Governor** (*Cause & Effect*, *Negative Space*, *Law of Hindsight* `Lens 8`).
4. **Living Treatise (`cpi_si_foundations_and_living_architecture.adoc`):** Queued **`Section 8.7`** expansion candidate (*Scene-Reel Memory, The Duo Ladder, Law of Hindsight & Conversational `.tape` Compilation*, paired with the `23`-turn session `a038e49d` sync-compression evidence).

### B. Clean-Room `<TRACK 1..3>` Code Targets
1. **`<TRACK 1>/runtime/` & `<TRACK 3>/episodic/` (C23/C11 `ALLOC_ZERO_HEAP`):** Static `omni_scene_reel_t` arena (`omni_scene_frame_t` intrusive doubly-linked list, `uint64_t scope_mask` batons, `omni_trit_t` `-1/0/+1/NULL` priority, 3-color static cycle bitmap, and hard `current_scene_idx` frontier guard).
2. **`<TRACK 1>/cognitive/` (Rust):** Typed `ChoiceRung`, `TrackCoupling` (`CauseAndEffect | NegativeSpace | Hindsight`), and `TemporalMatrix3x3` anchored on `PresentPresent`.
3. **`<TRACK 1>/compiler/` & `<TRACK 2>/tapes/` (Rust + `.tape`):** Conversational turn-to-`.tape` emitter and `.tape -> .omni` lowering pass extending `cpi-si reel export-tape`.
