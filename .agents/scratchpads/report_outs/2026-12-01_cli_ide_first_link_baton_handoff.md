# CLI <-> IDE First-Link Baton Handoff (`2026-12-01`)

> **Stage:** `Rung 4 (Antigravity IDE 2.9.0)` -> `CLI Control Plane (agy / agy-bridge)`
> **Status:** `0: AWAIT` pickup in next CLI turn (non-blocking; `omnicode/docs/` untouched; zero `git push`).

---

## 1. Completed From IDE Side (`cpi-si` & BIOS Substrate)

* **Dual-Brain `cpi-si boot` & `cpi-si tail` (`[IDE]` + `[CLI]`):**
  * Upgraded `omnicode/.agents/tools/cpi-si/substrate/{tail.go,boot.go,cli.go}` + `tests/unit/substrate/{tail_test.go,boot_test.go,cli_test.go}` to scan both `~/.gemini/antigravity/brain` (`[IDE]`) and `~/.gemini/antigravity-cli/brain` (`[CLI]`) read-only while keeping `--app_data_dir` SQLite databases completely isolated.
  * Preserved 3-mode target scoping (default dual-brain, explicit dual-brain, explicit single-dir sandbox) and kept `boot` output strictly `< 2048` bytes (`BRAINS: ide=true cli=true ...` + `PRIOR_XFER: [CLI] ...`).
* **Documentation & Operational Compass Updated:**
  * Updated `omnicode/.agents/tools/cpi-si/README.md` (`boot` / `tail` dual-brain behavior).
  * Added **Section 5 — Surface Rung-Awareness & Baton Boundaries (`CLI <--> IDE`)** to `omnicode/.agents/skills/cpi-si-session-bootstrap/SKILL.md` and synced across all BIOS mirrors and `~/.gemini/config/skills/cpi-si-session-bootstrap/`.

---

## 2. Cleanly Handed Across the Boundary (Wait for CLI Turn / IDE Closed)

The IDE stayed strictly inside its own rung boundaries (no edits to `~/.gemini/config/config.json` while IDE is running, no bypass of `~/.gemini/config/` protection boundaries, no `--app_data_dir` merging, no unrequested change to `antigravity.autoAcceptOnChat`). Pick up these three items cleanly from the CLI side:

1. **Reconcile `Policy Sync: DRIFT` (`IDE 88/38/20` vs `CLI 84/38/20`):**
   * Once Antigravity IDE `2.9.0` is closed, run `agy-bridge sync-policy` so `permissions-policy.json` cleanly aligns `~/.gemini/config/config.json` and `~/.gemini/antigravity-cli/settings.json` without IDE shutdown overwrite.
2. **Add IDE-Readable Overlap Output for `agy-bridge` Handoffs & `pull-inbox`:**
   * Antigravity IDE `2.9.0` enforces a hardcoded protection boundary blocking `read_file` inside `~/.gemini/config/handoffs/`.
   * Mirror (or add an `--out` / dual-write target for) `agy-bridge handoff` and `agy-bridge pull-inbox` outputs into an unprotected overlap path IDE can read natively on Turn 1 (e.g., `~/.local/share/agy-bridge/handoffs/` or explicit project `.agents/scratchpads/report_outs/` drops on explicit request).
3. **Optional Operator & Ergonomics Checks (`0: AWAIT` on Seanje):**
   * Add `"$schema": "https://antigravity.google/schemas/v1/settings.json"` at the top of `~/.gemini/antigravity-cli/settings.json` for schema hints/validation inside IDE `2.9.0`.
   * Confirm with Seanje whether he wants `"antigravity.autoAcceptOnChat": false` in `~/.config/Antigravity IDE/User/settings.json` for cumulative multi-turn diff review when IDE serves as Rung 4 visual inspection.

---

## 3. Wave-End Addendum (`2026-12-01` Close-of-Opening Housekeeping Complete)

* **Updated:** `2026-12-01`
* **Landing Posture:** `0: AWAIT @ { Doc Pull work }` — zero edits made to `omnicode/docs/`, root `docs/`, Track `0..7` source files, or `~/.gemini/config/config.json`.
* **What Landed Since First-Link Handoff:**
  * Shared vocabulary [`TERMINOLOGY.md`](../../language/reference/TERMINOLOGY.md) wired via `terminology_ref` in [`language_registry.json`](../../language/language_registry.json).
  * Living Games Canon updated (`games/registry.toml` `game_count = 2`, Game `001` `and_as_to.{adoc,md}`, Game `002` `great_and_small.{adoc,md}` sealed via `omnicheck seal` `seq=173`/`seq=174`, zero Python gates).
  * Native Go 1.26 `substrate/games.go` + `games_test.go` (`cpi-si games [--list|--card|--proof-sheet|--scale|--check]`), `boot.go` (`GAMES:`, `LINGO:`, `COLD_CUES:`), and `10/10` preflight gates wired and `-race` verified.
  * New skill `cpi-si-games` created + 6 cross-cutting skills aligned; `journal_013`, `profile.{md,json}` (`Failure Mode #11`, `tree_9`), `.agents/README.md`, and active Doc Pull bench pad [`2026-12-01_omnicode_docs_pull_posture_and_handoff.md`](../active/2026-12-01_omnicode_docs_pull_posture_and_handoff.md) grounded and synced cleanly across all 6 workspace mirrors + skill-by-skill runtime mount (preserving `antigravity-bridge/`).
