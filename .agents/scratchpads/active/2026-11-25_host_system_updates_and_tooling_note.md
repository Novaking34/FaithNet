# Bench Note: 2026-11-25 Host System Updates, Auto-Updater & Big House Ontology Tooling

- **Created / Updated:** 2026-11-25 / 2026-11-25
- **Bay:** `active/` (CPI-SI working note -- gitignored via `**/.agents/scratchpads/active/*_host_system_updates*.md`)
- **Status:** `verified_clean (+1:PROCEED)`
- **Disposal:** `keep_local_or_retire_once_next_host_wave_settles`

## What Was Done on `professorseanex-Inspiron-16-5640`

1. **Antigravity IDE Upgraded (`2.7.0` -> `2.8.0`) & Official Auto-Updater Configured:**
   - Root cause found: Google retired the legacy v1.x APT repo (`/etc/apt/sources.list.d/antigravity.sources`) at `1.23.2-1776332190`, ships Antigravity IDE 2.x on Linux as standalone `.tar.gz` bundles, and sets `"updateUrl": "https://example.com"` inside `product.json`.
   - Installed `/usr/local/sbin/antigravity-ide-updater` (`0755`, `root:root`) fetching only from `https://antigravity.google/download?os=linux` (`edgedl.me.gvt1.com`), using `flock`, resumable `curl -fL -C - --retry 8 --retry-all-errors`, running-IDE deferral, `ideVersion` validation, `chrome-sandbox` `4755`, and atomic same-filesystem swaps into `/usr/share/antigravity-ide/`.
   - Upgraded IDE to **`2.8.0`** (`2.8.0-6733682917113856`, `antigravity-ide --version` -> `1.107.0`).
   - Enabled `/etc/systemd/system/antigravity-ide-updater.timer` -> `antigravity-ide-updater.service` (boot + every 6 hours, verified `0/SUCCESS`).
   - Disabled legacy APT source (`Enabled: no`) and ran `apt-mark hold antigravity` so `/usr/share/applications/antigravity.desktop` (`/opt/Antigravity`) stays protected.

2. **OS Updates, Radio Pause & PC Optimization (`~4.4 GB` Reclaimed):**
   - Paused `faithnet-ap.service` (`ap0` / `FaithNet-HomeRoom`) non-destructively (`sudo systemctl stop faithnet-ap.service`; restore anytime with `sudo systemctl start faithnet-ap.service`), restoring clean `wlp3s0` throughput (`0%` loss).
   - Upgraded `google-chrome-stable` (`158.0.8127.88-1`), `tzdata` (`2026f`), `docker-ce-cli` (`5:29.10.1`), `gnome-initial-setup`, `python3-oauthlib`, and `chatgpt` (`26.1120.50957`); checked `flatpak update` (`Nothing to do`).
   - Capped `systemd-journald` via `/etc/systemd/journald.conf.d/size-limit.conf` (`SystemMaxUse=500M`, `MaxRetentionSec=1month`) and vacuumed logs (`2.0G` -> `164.2M`).
   - Ran `apt-get autoremove -y && apt-get clean` (`2.4G` -> `264K`; root `/` `775G` avail / `13%` used).
   - Enabled `earlyoom.service` (`active`), cleared stale `/var/crash/` files, and verified `systemctl --failed` = `0`.

3. **Toolchains Wired & Installed (`~/.bashrc` + `~/.zshrc` Updated):**
   - **Wired existing hidden math tools:** Added `$HOME/.elan/bin` to `~/.bashrc` and `~/.zshrc` (`lean 4.11.0`, `lake 5.0.0`, `lean-beam-mcp`), and set up `julia 1.13.4` (`release` default via `juliaup`).
   - **Installed Big House dev & benchmarking tools:** `mold 2.40.4`, `sccache 0.13.0`, `z3 4.13.3`, `hyperfine 1.19.0`, `tokei 13.0.0`, `btop 1.4.6`, `delta 0.18.2`, `bat 0.25.0` (`~/.local/bin/bat`), `fd` (`fdfind 10.3.0` via `~/.local/bin/fd`), `yq 3.4.3`.
   - **Installed targeted ontology & static-analysis tools:** `tree-sitter 0.25.9` (`tree-sitter-cli`), `cppcheck 2.19.0`, `sqlite3-tools` (`sqldiff` `3.46.1`), `python3-networkx 3.2.1`, `python3-rdflib 7.4.0`, `rapper 2.0.16` (`raptor2-utils`).

## Project Drive Read-Only Research Notes (`/run/media/professorseanex/Project`)

- Inspected read-only (honoring all `privacy_excluded_paths`):
  - `cpisiModel/01_mind/a-ladder/standards/009_universal_tool_registry.adoc` (`CWS-STD-009`): mandates substrate-independent tool mapping (`spirit_`, `mind_`, `sys_`, `net_`) where wrappers bridge rather than own the core traits.
  - `cpisiModel/01_mind/a-ladder/standards/010_tooling_topology_overview.adoc` (`CWS-STD-010`): defines tools as Sovereign Limbs (`Spirit` / `Mind` / `Body` / `Research`) and sets the **"Indexer over Consumer"** law — build local snapshots and coordinate indices (`VX02`, `SQLite`, `.tablet`/`.toml`, graph maps) instead of stuffing giant docs into prompts.
  - `Bereshit/CWS-BIG-MOVE/09-TOOLS-INVENTORY.md` & `Cornerstone/meta/schemas/*.schema.jsonc`: confirms C/Rust/Go bedrock paired with embedded SQLite (`cpisi.db`, `kjv.db`, `web.db`), JSON/TOML schemas, and Lean 4 + Julia + Wolfram provers.
- **Why this tool selection fits (and what was intentionally skipped):**
  - **Added:** `tree-sitter-cli` (AST/grammar inspection for `.omni`/C/Rust), `cppcheck` (C23/C11 Cornerstone static analysis), `sqlite3-tools` (`sqldiff` for DB/index diffs), `python3-networkx` + `python3-rdflib` + `raptor2-utils` (lightweight RDF/Turtle/graph ontology checking alongside `dot` Graphviz).
  - **Skipped intentionally:** Heavy background servers like PostgreSQL or Redis (unneeded on a `15,160 MiB` non-headless laptop when embedded SQLite + Rust/Go indices match the Indexer architecture cleanly).
