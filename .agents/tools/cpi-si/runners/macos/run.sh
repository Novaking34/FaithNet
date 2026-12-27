#!/usr/bin/env bash
# +=======================================================================================================================+===================+
# || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI CLI macOS External-Cache Runner| [Z:+1] SOVEREIGN  || [Z:+1] METADATA ||
# || Level 2 Modules: [M.0] Index | M.1..M.3 Identity | M.4..M.6 Role/Seams | M.7 Grounding | M.8 Purpose | M.9 Contract  || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ M.0: METADATA INDEX & BLOCK-UNIT MAP (M.0 -> M.1..M.9 | METADATA --> OPENING) | Z=0 INDEX ]------------------+ || [M.0] INDEX     ||
# || | - [M.1..M.3] Identity & Lifecycle  : Project, file, @id, @group, @layer, @archetype, version, rev & dates.       | || [M.0] ITEM_1    ||
# || | - [M.4..M.6] Role, Chassis & Seams : Dedicated macOS bash 3.2+ launcher caching strictly under ~/Library/Caches. | || [M.0] ITEM_2    ||
# || | - [M.7..M.9] Grounding & Contract  : Tri-audience stewardship, 7-bit ASCII, BSD-safe find & X-handoff.           | || [M.0] ITEM_3    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [M.0] END       ||
# || +---[ M.1: HEADER & LINEAGE | M.2: IDENTITY & ONTOLOGY | M.3: VERSION & LIFECYCLE ]--------------------------------+ || [Z:0] M.1..M.3  ||
# || | @project       OmniCode Framework / MillenniumOS (Big House Ecosystem)                                           | || [M.1] PROJECT   ||
# || | @file          omnicode/.agents/tools/cpi-si/runners/macos/run.sh                                                | || [M.1] FILE      ||
# || | @id            cog.agent.tools.cpi_si_cli.runner.macos                                                           | || [M.2] IDENTITY  ||
# || | @group         omnicode.agents.cpi_si                                                                            | || [M.2] GROUP     ||
# || | @layer         Layer 4: Cross-Platform Runner (macOS Apple Silicon / Intel Bash 3.2+)                            | || [M.2] LAYER     ||
# || | @archetype     operational | zero_clutter_runner | macos_bash32_entrypoint                                       | || [M.2] KIND      ||
# || | @ontology      <ACTIVE> <executable> [ bash_script ] | Option A 143+1 LF = 144 B (shebang bare line 1)           | || [M.2] ONTOLOGY  ||
# || | @version       0.2.0-dev                                                                                         | || [M.3] VERSION   ||
# || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                       | || [M.3] COORD     ||
# || | @interface_rev Rev 5                                                                                             | || [M.3] REV5 LOCK ||
# || | @created       2026-11-20                                                                                        | || [M.3] CREATED   ||
# || | @updated       2026-12-26                                                                                        | || [M.3] UPDATED   ||
# || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                          | || [M.3] AUTHORS   ||
# || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                  | || [M.3] ORIGIN    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
# || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS ]-----------------------------------+ || [Z:0] M.4..M.6  ||
# || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                 | || [M.4] SYSTEM    ||
# || | @role          Dedicated macOS Launcher Caching `./cmd/cpi-si` Under `~/Library/Caches/cpi-si-cli`               | || [M.4] ROLE      ||
# || | @maturity      Option A Active (143+1 LF = 144 B; 0 Python; macOS /bin/bash 3.2 safe; BSD find safe)             | || [M.4] MATURITY  ||
# || | @chassis       bash | zero-python | CGO_ENABLED=0 | ~/Library/Caches external build                              | || [M.5] CHASSIS   ||
# || | @scale         O(1) cached pass; O(N_go) atomic rebuild on `.go`/`go.mod` source changes                         | || [M.5] SCALE     ||
# || | @seams         builds: ../../cmd/cpi-si/main.go | sets: CPI_SI_AGENTS_DIR | cache: ~/Library/Caches              | || [M.6] SEAMS     ||
# || | @invariants    1. Line 1 stays bare #!/usr/bin/env bash for Darwin execve safety; lines 2..EOF stay 143 cols.    | || [M.6] INVAR 1   ||
# || |                2. Strictly bash 3.2+ compatible; avoids GNU-only `find -quit` or `-printf`.                      | || [M.6] INVAR 2   ||
# || |                3. Never writes binaries inside `.agents/`; supports `--audit-only` cross-OS verification.        | || [M.6] INVAR 3   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
# ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE | M.9: @metadata_contract | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - + || [Z:-1] M.8/M.9  ||
# ||   : For Everyday Builders: Gives Apple Silicon & Intel Macs a first-class launcher respecting `~/Library/Caches`.  : || [Z:-1] HUMAN    ||
# ||   : For Intermediate Developers: Uses BSD-safe `find ... | head -n 1` and pure POSIX `cd`/`pwd` so default macOS   : || [Z:-1] INTERMED ||
# ||   :   `/bin/bash` (3.2) compiles and runs `./cmd/cpi-si` cleanly without Homebrew bash or `.agents/` clutter.      : || [Z:-1] INTERMED+||
# ||   : For Senior Engineers & CPI-SI Agents: Zero-clutter macOS Bash 3.2+ launcher framed in Option A 143+1 cols.     : || [Z:-1] ENGINE   ||
# ||   : @metadata_contract archetype=bash_runner | modules=9 | rev=5 | zero_python=true | no_secrets=true              : || [M.9] CONTRACT  ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [M.9] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Strict Guards & macOS Library/Caches Target         || [Z:+1] OPENING  ||
# || Level 2 Chambers: [O.1] Shell Firewall | [O.2] Path Resolution | [O.3] macOS Cache | [O.4] Intake Posture            || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ O.1: Strict macOS `/bin/bash` 3.2+ Execution Guard | Z=0 FIREWALL ]------------------------------------------+ || [O.1] GUARDS    ||
# || | DOC: WHAT - Enables strict fail-fast execution (`set -euo pipefail`) ahead of macOS path resolution.             | || [O.1] DOC_WHAT  ||
# || | DOC: WHY  - Prevents unbound variables or silent build failures on Apple Silicon and Intel Darwin hosts.         | || [O.1] DOC_WHY   ||
# || | DOC: HOW  - Uses pure bash 3.2+ semantics requiring zero Homebrew bash upgrades.                                 | || [O.1] DOC_HOW   ||
set -euo pipefail                                                                                                     # | || [O.1] STRICT    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
# || +---[ O.2: Relocatable Tool & `.agents/` Root Resolution | Z=0 PATHS ]---------------------------------------------+ || [O.2] PATHS     ||
# || | DOC: WHAT - Resolves `SCRIPT_DIR`, `TOOL_ROOT`, `AGENTS_ROOT` and exports `CPI_SI_AGENTS_DIR` cleanly.           | || [O.2] DOC_WHAT  ||
# || | DOC: WHY  - Keeps `runners/macos/run.sh` relocatable from any working directory across every `.agents/` mirror.  | || [O.2] DOC_WHY   ||
# || | DOC: HOW  - Uses pure POSIX `cd`/`dirname`/`pwd` climbs (`../..` to `tools/cpi-si`, then `../..` to `.agents`).  | || [O.2] DOC_HOW   ||
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"                                                            # | || [O.2] SCR_DIR   ||
TOOL_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"                                                                          # | || [O.2] TOOL_RT   ||
AGENTS_ROOT="$(cd "$TOOL_ROOT/../.." && pwd)"                                                                         # | || [O.2] AGT_RT    ||
export CPI_SI_AGENTS_DIR="${CPI_SI_AGENTS_DIR:-$AGENTS_ROOT}"                                                         # | || [O.2] EXP_DIR   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
# || +---[ O.3: Dedicated macOS `~/Library/Caches` Target | Z=0 CACHE ]-------------------------------------------------+ || [O.3] CACHE     ||
# || | DOC: WHAT - Pins `CACHE_ROOT` to `~/Library/Caches/cpi-si-cli` (or `CPI_SI_CACHE_DIR` / `XDG_CACHE_HOME`).       | || [O.3] DOC_WHAT  ||
# || | DOC: WHY  - Respects macOS user cache conventions and keeps `.agents/` 100% binary-free.                         | || [O.3] DOC_WHY   ||
# || | DOC: HOW  - Expands nested parameter defaults cleanly inside bash 3.2+.                                          | || [O.3] DOC_HOW   ||
CACHE_ROOT="${CPI_SI_CACHE_DIR:-${XDG_CACHE_HOME:-$HOME/Library/Caches}/cpi-si-cli}"                                  # | || [O.3] CACHE_RT  ||
BIN="$CACHE_ROOT/cpi-si"                                                                                              # | || [O.3] BIN_PATH  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
# ||   + - [ O.4: Tri-Audience Model & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - + || [O.4] POSTURE   ||
# ||   : For Everyday Builders: Routes macOS builds cleanly into `~/Library/Caches` so `.agents/` stays clutter-free.   : || [Z:-1] HUMAN    ||
# ||   : For Systems Programmers: Enforces strict Darwin bash 3.2+ guards ahead of Block 3 audit and staleness checks.  : || [Z:-1] ENGINE   ||
# ||   : @intake_posture class=bash_runner | zero_python=true | no_secrets=true | width_ceiling=143 | record_bytes=144  : || [O.4] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [O.4] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Audit Mode & BSD-Compatible Staleness Detection             || [Z:+1] BODY     ||
# || Level 2 Cogs: [B.0] Org | [B.1] --audit-only Mode | [B.2] BSD Staleness Check | [B.3] Body Contract                  || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ B.0: Internal Organization Map (class=bash_runner | B.0 -> B.1 -> B.2 -> B.3) | Z=0 MAP ]--------------------+ || [B.0] ORG CHART ||
# || | - [B.1] [Square] --audit-only Mode   : Validates `go.mod`, `cmd/cpi-si/main.go`, and `go` on Darwin `PATH`.      | || [B.0] COG_1     ||
# || | - [B.2] <Triangle> Staleness Check   : BSD `find -newer` over `.go`/`go.mod` against cached macOS binary.        | || [B.0] COG_2     ||
# || | - [B.3] {Circle} Body Contract       : Hands `need_build` cleanly into Block 4 atomic build verification.        | || [B.0] COG_3     ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
# || +---[ B.1: [Square] Non-Mutating Darwin Self-Audit Mode | Z=0 AUDIT_MODE ]-----------------------------------------+ || [B.1] AUDIT_MOD ||
# || | DOC: WHAT - Handles `--audit-only` by validating `go.mod`, `cmd/cpi-si/main.go`, and `go` presence on macOS.     | || [B.1] DOC_WHAT  ||
# || | DOC: WHY  - Lets BIOS audits verify the Darwin launcher cleanly without compiling or touching disk caches.       | || [B.1] DOC_WHY   ||
# || | DOC: HOW  - Exits `0` on `[PASS]`, `1` on missing Go sources, or `127` when `go` is absent from `PATH`.          | || [B.1] DOC_HOW   ||
if [ "${1:-}" = "--audit-only" ]; then                                                                                # | || [B.1.1] AUD_IF  ||
    if [ ! -f "$TOOL_ROOT/go.mod" ] || [ ! -f "$TOOL_ROOT/cmd/cpi-si/main.go" ]; then                                 # | || [B.1.1] SRC_CHK ||
        echo "[FAIL] macos/run.sh audit: missing go.mod or cmd/cpi-si/main.go" >&2                                    # | || [B.1.1] SRC_ERR ||
        exit 1                                                                                                        # | || [B.1.1] EX_1    ||
    fi                                                                                                                # | || [B.1.1] SRC_FI  ||
    if ! command -v go >/dev/null 2>&1; then                                                                          # | || [B.1.1] GO_CHK  ||
        echo "[FAIL] macos/run.sh audit: 'go' compiler missing from PATH" >&2                                         # | || [B.1.1] GO_ERR  ||
        exit 127                                                                                                      # | || [B.1.1] EX_127  ||
    fi                                                                                                                # | || [B.1.1] GO_FI   ||
    echo "[PASS] runners/macos/run.sh audit OK (tool_root=$TOOL_ROOT, cache_bin=$BIN)"                                # | || [B.1.1] PASS_LN ||
    exit 0                                                                                                            # | || [B.1.1] EX_0    ||
fi                                                                                                                    # | || [B.1.1] AUD_FI  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
# || +---[ B.2: <Triangle> BSD-Compatible Source-Staleness Check | Z=0 STALE ]------------------------------------------+ || [B.2] STALE     ||
# || | DOC: WHAT - Sets `need_build=1` if `$BIN` is missing, `CPI_SI_REBUILD=1`, or any `.go`/`go.mod` is newer.        | || [B.2] DOC_WHAT  ||
# || | DOC: WHY  - Works identically under macOS stock Bash 3.2 and BSD `find` with zero GNU extensions required.       | || [B.2] DOC_WHY   ||
# || | DOC: HOW  - Filters BSD `find -newer "$BIN"` via `grep -E '\.(go|mod)$'` and takes first hit cleanly.            | || [B.2] DOC_HOW   ||
need_build=0                                                                                                          # | || [B.2.1] NB_0    ||
if [ ! -x "$BIN" ] || [ "${CPI_SI_REBUILD:-0}" = "1" ]; then                                                          # | || [B.2.1] NB_IF   ||
    need_build=1                                                                                                      # | || [B.2.1] NB_1A   ||
else                                                                                                                  # | || [B.2.1] NB_EL   ||
    new_all="$(find "$TOOL_ROOT" -type f -newer "$BIN" -print 2>/dev/null || true)"                                   # | || [B.2.1] FND_ALL ||
    newer_file="$(printf '%s\n' "$new_all" | grep -E '\.(go|mod)$' | head -n 1 || true)"                              # | || [B.2.1] FND_GO  ||
    if [ -n "$newer_file" ]; then                                                                                     # | || [B.2.1] NEW_IF  ||
        need_build=1                                                                                                  # | || [B.2.1] NB_1B   ||
    fi                                                                                                                # | || [B.2.1] NEW_FI  ||
fi                                                                                                                    # | || [B.2.1] NB_FI   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
# ||   + - [ B.3: {Circle} Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - - - - - - -+ || [B.3] CONTRACT  ||
# ||   : @body_contract class=bash_runner | archetype=operational | zero_python=true | no_repo_bins=true | darwin=true  : || [B.3] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [B.3] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Go Compiler Check & Atomic Cache Build    || [Z:+1] AUDIT    ||
# || Level 2 Rooms: [A.0] Index | [A.1] Toolchain Guard & Atomic Build | [A.2] Audit Contract                             || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ A.0: Runner Verification Bench (A.0 -> A.1..A.2 | AUDIT --> CLOSING) | Z=0 BENCH ]---------------------------+ || [A.0] QA_INDEX  ||
# || | - [A.1] [VERIFY]   Toolchain & Atomic Build : Confirms `go` exists & promotes `$TMP_BIN` -> `$BIN` on macOS.     | || [A.0] ITEM_1    ||
# || | - [A.2] [WHY]      @audit_contract          : Fail-closed pre-exec guard keeping zero binaries inside `.agents/`.| || [A.0] ITEM_2    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
# || +---[ A.1: [VERIFY] Go Compiler Check & Atomic Darwin Cache Build | Z=0 BUILD ]------------------------------------+ || [A.1] BUILD     ||
# || | DOC: WHAT - Verifies `go` is on `PATH`, creates `$CACHE_ROOT`, builds `$BIN.tmp.$$`, and atomically `mv -f`s it. | || [A.1] DOC_WHAT  ||
# || | DOC: WHY  - Prevents partial executables in `~/Library/Caches/cpi-si-cli` across parallel terminal launches.     | || [A.1] DOC_WHY   ||
# || | DOC: HOW  - Exits `127` when `go` is absent; compiles `./cmd/cpi-si` cleanly under quoted `$TOOL_ROOT`.          | || [A.1] DOC_HOW   ||
if [ "$need_build" -eq 1 ]; then                                                                                      # | || [A.1.1] NB_IF   ||
    if ! command -v go >/dev/null 2>&1; then                                                                          # | || [A.1.1] GO_CHK  ||
        echo "cpi-si macos runner error: 'go' toolchain not found in PATH" >&2                                        # | || [A.1.1] GO_ERR  ||
        exit 127                                                                                                      # | || [A.1.1] EX_127  ||
    fi                                                                                                                # | || [A.1.1] GO_FI   ||
    mkdir -p "$CACHE_ROOT"                                                                                            # | || [A.1.1] MK_DIR  ||
    TMP_BIN="$BIN.tmp.$$"                                                                                             # | || [A.1.1] TMP_SET ||
    (cd "$TOOL_ROOT" && go build -o "$TMP_BIN" ./cmd/cpi-si)                                                          # | || [A.1.1] GO_BLD  ||
    mv -f "$TMP_BIN" "$BIN"                                                                                           # | || [A.1.1] MV_BIN  ||
fi                                                                                                                    # | || [A.1.1] NB_FI   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
# ||   + - [ A.2: [WHY] Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - - - - - - + || [A.2] CONTRACT  ||
# ||   : @audit_contract class=bash_runner | atomic_promote=true | zero_repo_bins=true | t4_tripwires=true              : || [A.2] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [A.2] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | macOS Exec Port         || [Z:+1] CLOSING  ||
# || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec Port | [C.2] PROJECT T4 Exits | [C.3] Closing Contract & Seal           || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ C.0: CLOSING INDEX (class=bash_runner | role=macos_cache_launcher | AUDIT --> CLOSING) | Z=0 PORT ]----------+ || [C.0] INDEX     ||
# || | - [C.1] [PLAY]    Audit-Gated Dispatch : Hands control cleanly to `$BIN` passing all arguments `"$@"` untouched. | || [C.0] ITEM_1    ||
# || | - [C.2] [PROJECT] Quad-State Exit Map  : 0 (+1:PROCEED/0:AWAIT) | 1 (-1:ROLLBACK) | 127 (NULL:HALT missing go).  | || [C.0] ITEM_2    ||
# || | - [C.3] [COMMIT]  @closing_contract    : Zero-clutter macOS cache launcher seal (`CPI_SI_MACOS_RUNNER`).         | || [C.0] ITEM_3    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
# || +---[ C.1: [PLAY] [EXEC] External Darwin Binary Hand-Off With Zero .agents/ Residue | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
# || | DOC: WHAT - Replaces the current shell process with `"$BIN" "$@"` from `~/Library/Caches/cpi-si-cli`.            | || [C.1] DOC_WHAT  ||
# || | DOC: WHY  - Propagates exact exit codes and signals cleanly under macOS Bash 3.2+ without extra wrapper shells.  | || [C.1] DOC_WHY   ||
# || | DOC: HOW  - Invokes `exec "$BIN" "$@"` strictly from external `$CACHE_ROOT` outside `.agents/`.                  | || [C.1] DOC_HOW   ||
exec "$BIN" "$@"                                                                                                      # | || [C.1.1] EXEC_GO ||
# || +------------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
# ||   + - [ C.3: [COMMIT] & [WITNESS] Closing Contract & T4 Seal | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - -  + || [C.3] SEAL      ||
# ||   : @closing_contract class=bash_runner | t4_positions=4 | zero_python=true | zero_repo_bins=true | darwin=true    : || [C.3] CONTRACT  ||
# ||   : Status: CPI_SI_MACOS_RUNNER_SEALED (+1:PROCEED) -> CPI- : -SI (CLEAR:AWAIT)                                    : || [C.3] WITNESS   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [C.3] FLOOR     ||
# +=======================================================================================================================+===================+
