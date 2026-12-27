#!/usr/bin/env bash
# +=======================================================================================================================+===================+
# || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI CLI POSIX External-Cache Runner| [Z:+1] SOVEREIGN  || [Z:+1] METADATA ||
# || Level 2 Modules: [M.0] Index | M.1..M.3 Identity | M.4..M.6 Role/Seams | M.7 Grounding | M.8 Purpose | M.9 Contract  || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ M.0: METADATA INDEX & BLOCK-UNIT MAP (M.0 -> M.1..M.9 | METADATA --> OPENING) | Z=0 INDEX ]------------------+ || [M.0] INDEX     ||
# || | - [M.1..M.3] Identity & Lifecycle  : Project, file, @id, @group, @layer, @archetype, version, rev & dates.       | || [M.0] ITEM_1    ||
# || | - [M.4..M.6] Role, Chassis & Seams : Zero-clutter external OS cache compiler/launcher for `cpi-si`.              | || [M.0] ITEM_2    ||
# || | - [M.7..M.9] Grounding & Contract  : Tri-audience stewardship, 7-bit ASCII, POSIX/Bash 3.2+ safety & X-handoff.  | || [M.0] ITEM_3    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [M.0] END       ||
# || +---[ M.1: HEADER & LINEAGE | M.2: IDENTITY & ONTOLOGY | M.3: VERSION & LIFECYCLE ]--------------------------------+ || [Z:0] M.1..M.3  ||
# || | @project       OmniCode Framework / MillenniumOS (Big House Ecosystem)                                           | || [M.1] PROJECT   ||
# || | @file          omnicode/.agents/tools/cpi-si/runners/run.sh                                                      | || [M.1] FILE      ||
# || | @id            cog.agent.tools.cpi_si_cli.runner.posix                                                           | || [M.2] IDENTITY  ||
# || | @group         omnicode.agents.cpi_si                                                                            | || [M.2] GROUP     ||
# || | @layer         Layer 4: Cross-Platform Runner (Linux & Portable POSIX Bash 3.2+)                                 | || [M.2] LAYER     ||
# || | @archetype     operational | zero_clutter_runner | posix_bash_entrypoint                                         | || [M.2] KIND      ||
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
# || | @role          Compile & Exec Zero-Dep `cpi-si` Strictly Inside External OS Cache With Zero `.agents/` Clutter   | || [M.4] ROLE      ||
# || | @maturity      Option A Active (143+1 LF = 144 B; 0 Python; bash 3.2+ safe; atomic swap build)                   | || [M.4] MATURITY  ||
# || | @chassis       bash | zero-python | CGO_ENABLED=0 | external OS cache build                                      | || [M.5] CHASSIS   ||
# || | @scale         O(1) cached pass; O(N_go) atomic rebuild on `.go`/`go.mod` source changes                         | || [M.5] SCALE     ||
# || | @seams         builds: ../cmd/cpi-si/main.go | sets: CPI_SI_AGENTS_DIR | cache: XDG_CACHE_HOME / Library/Caches  | || [M.6] SEAMS     ||
# || | @invariants    1. Line 1 stays bare #!/usr/bin/env bash for Linux execve safety; lines 2..EOF stay 143 cols.     | || [M.6] INVAR 1   ||
# || |                2. Never writes compiled binaries inside `.agents/` or repository root; supports `--audit-only`.  | || [M.6] INVAR 2   ||
# || |                3. Compatible with POSIX bash 3.2+ (no bash 4+ extensions or GNU-only `find -quit`).              | || [M.6] INVAR 3   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
# ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE | M.9: @metadata_contract | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - + || [Z:-1] M.8/M.9  ||
# ||   : For Everyday Builders: Give this script any CLI verb (`boot`, `tail`, `audit`, `preflight`) cleanly.           : || [Z:-1] HUMAN    ||
# ||   : For Intermediate Developers: Picks OS cache dir (`~/.cache` or `~/Library/Caches`), checks `find -newer` &     : || [Z:-1] INTERMED ||
# ||   :   swaps the compiled `cpi-si` binary atomically without writing any residue into `.agents/`.                   : || [Z:-1] INTERMED+||
# ||   : For Senior Engineers & CPI-SI Agents: Zero-clutter POSIX Bash 3.2+ launcher framed in Option A 143+1 cols.     : || [Z:-1] ENGINE   ||
# ||   : @metadata_contract archetype=bash_runner | modules=9 | rev=5 | zero_python=true | no_secrets=true              : || [M.9] CONTRACT  ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [M.9] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Strict Shell Guards & External Cache Paths          || [Z:+1] OPENING  ||
# || Level 2 Chambers: [O.1] Shell Firewall | [O.2] Path Resolution | [O.3] Cache Target | [O.4] Intake Posture           || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ O.1: Strict POSIX/Bash 3.2+ Execution Guard | Z=0 FIREWALL ]-------------------------------------------------+ || [O.1] GUARDS    ||
# || | DOC: WHAT - Enables strict fail-fast execution (`set -euo pipefail`) ahead of path and cache calculations.       | || [O.1] DOC_WHAT  ||
# || | DOC: WHY  - Prevents silent unset-variable bugs or half-failed pipeline builds on Linux and macOS shells.        | || [O.1] DOC_WHY   ||
# || | DOC: HOW  - Uses pure POSIX/bash 3.2+ guards with zero bash 4+ extensions or GNU-only dependencies.              | || [O.1] DOC_HOW   ||
set -euo pipefail                                                                                                     # | || [O.1] STRICT    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
# || +---[ O.2: Relocatable Tool & `.agents/` Root Resolution | Z=0 PATHS ]---------------------------------------------+ || [O.2] PATHS     ||
# || | DOC: WHAT - Resolves `RUNNER_DIR`, `TOOL_ROOT`, `AGENTS_ROOT` and defaults `CPI_SI_AGENTS_DIR` cleanly.          | || [O.2] DOC_WHAT  ||
# || | DOC: WHY  - Lets any `.agents/` mirror invoke `runners/run.sh` from any working directory without hardcoding.    | || [O.2] DOC_WHY   ||
# || | DOC: HOW  - Uses quoted `cd`/`dirname`/`pwd` expansions compatible with bash 3.2+ on Linux and Darwin.           | || [O.2] DOC_HOW   ||
RUNNER_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"                                                            # | || [O.2] RUN_DIR   ||
TOOL_ROOT="$(cd "$RUNNER_DIR/.." && pwd)"                                                                             # | || [O.2] TOOL_RT   ||
AGENTS_ROOT="$(cd "$TOOL_ROOT/../.." && pwd)"                                                                         # | || [O.2] AGT_RT    ||
export CPI_SI_AGENTS_DIR="${CPI_SI_AGENTS_DIR:-$AGENTS_ROOT}"                                                         # | || [O.2] EXP_DIR   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
# || +---[ O.3: OS-Aware External Binary Cache Target | Z=0 CACHE ]-----------------------------------------------------+ || [O.3] CACHE     ||
# || | DOC: WHAT - Selects `$XDG_CACHE_HOME/cpi-si-cli` (Linux) or `~/Library/Caches/cpi-si-cli` (Darwin) for `BIN`.    | || [O.3] DOC_WHAT  ||
# || | DOC: WHY  - Keeps `.agents/` 100% free of compiled binaries across all six Big House mirrors.                    | || [O.3] DOC_WHY   ||
# || | DOC: HOW  - Inspects `uname -s` and honors explicit `CPI_SI_CACHE_DIR` override when provided.                   | || [O.3] DOC_HOW   ||
UNAME_S="$(uname -s 2>/dev/null || echo Linux)"                                                                       # | || [O.3] UNAME     ||
if [ "$UNAME_S" = "Darwin" ]; then                                                                                    # | || [O.3] DAR_IF    ||
    DEFAULT_CACHE="${XDG_CACHE_HOME:-$HOME/Library/Caches}/cpi-si-cli"                                                # | || [O.3] DAR_DIR   ||
else                                                                                                                  # | || [O.3] LNX_EL    ||
    DEFAULT_CACHE="${XDG_CACHE_HOME:-$HOME/.cache}/cpi-si-cli"                                                        # | || [O.3] LNX_DIR   ||
fi                                                                                                                    # | || [O.3] OS_FI     ||
CACHE_ROOT="${CPI_SI_CACHE_DIR:-$DEFAULT_CACHE}"                                                                      # | || [O.3] CACHE_RT  ||
BIN="$CACHE_ROOT/cpi-si"                                                                                              # | || [O.3] BIN_PATH  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
# ||   + - [ O.4: Tri-Audience Model & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - + || [O.4] POSTURE   ||
# ||   : For Everyday Builders: Picks your OS cache directory safely so compiled binaries never clutter `.agents/`.     : || [Z:-1] HUMAN    ||
# ||   : For Systems Programmers: Enforces strict Bash 3.2+ guards and external cache wiring ahead of Block 3 checks.   : || [Z:-1] ENGINE   ||
# ||   : @intake_posture class=bash_runner | zero_python=true | no_secrets=true | width_ceiling=143 | record_bytes=144  : || [O.4] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [O.4] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Non-Mutating Audit Option & Source-Staleness Check          || [Z:+1] BODY     ||
# || Level 2 Cogs: [B.0] Org | [B.1] --audit-only Mode | [B.2] Staleness Detection | [B.3] Body Contract                  || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ B.0: Internal Organization Map (class=bash_runner | B.0 -> B.1 -> B.2 -> B.3) | Z=0 MAP ]--------------------+ || [B.0] ORG CHART ||
# || | - [B.1] [Square] --audit-only Mode   : Verifies layout & Go presence cleanly without compiling or writing disk.  | || [B.0] COG_1     ||
# || | - [B.2] <Triangle> Staleness Check   : Stats `.go` and `go.mod` mtimes against `$BIN` (`CPI_SI_REBUILD` aware).  | || [B.0] COG_2     ||
# || | - [B.3] {Circle} Body Contract       : Hands `need_build` state into Block 4 atomic build verification.          | || [B.0] COG_3     ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
# || +---[ B.1: [Square] Non-Mutating Runner Self-Audit Mode | Z=0 AUDIT_MODE ]-----------------------------------------+ || [B.1] AUDIT_MOD ||
# || | DOC: WHAT - Handles `--audit-only` by validating `go.mod`, `cmd/cpi-si/main.go`, and `go` on `PATH`.             | || [B.1] DOC_WHAT  ||
# || | DOC: WHY  - Lets CI and BIOS audits verify launcher health without triggering a Go build or cache write.         | || [B.1] DOC_WHY   ||
# || | DOC: HOW  - Exits `0` on `[PASS]`, `1` on missing source files, or `127` when `go` is absent from `PATH`.        | || [B.1] DOC_HOW   ||
if [ "${1:-}" = "--audit-only" ]; then                                                                                # | || [B.1.1] AUD_IF  ||
    if [ ! -f "$TOOL_ROOT/go.mod" ] || [ ! -f "$TOOL_ROOT/cmd/cpi-si/main.go" ]; then                                 # | || [B.1.1] SRC_CHK ||
        echo "[FAIL] run.sh audit: missing go.mod or cmd/cpi-si/main.go under $TOOL_ROOT" >&2                         # | || [B.1.1] SRC_ERR ||
        exit 1                                                                                                        # | || [B.1.1] EX_1    ||
    fi                                                                                                                # | || [B.1.1] SRC_FI  ||
    if ! command -v go >/dev/null 2>&1; then                                                                          # | || [B.1.1] GO_CHK  ||
        echo "[FAIL] run.sh audit: 'go' compiler missing from PATH" >&2                                               # | || [B.1.1] GO_ERR  ||
        exit 127                                                                                                      # | || [B.1.1] EX_127  ||
    fi                                                                                                                # | || [B.1.1] GO_FI   ||
    echo "[PASS] runners/run.sh audit OK (tool_root=$TOOL_ROOT, cache_bin=$BIN)"                                      # | || [B.1.1] PASS_LN ||
    exit 0                                                                                                            # | || [B.1.1] EX_0    ||
fi                                                                                                                    # | || [B.1.1] AUD_FI  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
# || +---[ B.2: <Triangle> Source-Staleness Check (`find -newer`) | Z=0 STALE ]-----------------------------------------+ || [B.2] STALE     ||
# || | DOC: WHAT - Sets `need_build=1` if `$BIN` is missing, `CPI_SI_REBUILD=1`, or any `.go`/`go.mod` is newer.        | || [B.2] DOC_WHAT  ||
# || | DOC: WHY  - Keeps repeated CLI invocations instant while guaranteeing source edits compile automatically.        | || [B.2] DOC_WHY   ||
# || | DOC: HOW  - Runs POSIX `find -newer "$BIN"` over `$TOOL_ROOT` and checks for non-empty first match.              | || [B.2] DOC_HOW   ||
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
# ||   : @body_contract class=bash_runner | archetype=operational | zero_python=true | no_repo_bins=true | posix=true   : || [B.3] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [B.3] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Toolchain Guard & Atomic Binary Promotion || [Z:+1] AUDIT    ||
# || Level 2 Rooms: [A.0] Index | [A.1] Toolchain Guard & Atomic Build | [A.2] Audit Contract                             || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ A.0: Runner Verification Bench (A.0 -> A.1..A.2 | AUDIT --> CLOSING) | Z=0 BENCH ]---------------------------+ || [A.0] QA_INDEX  ||
# || | - [A.1] [VERIFY]   Toolchain & Atomic Build : Confirms `go` exists & promotes `$TMP_BIN` -> `$BIN` atomically.   | || [A.0] ITEM_1    ||
# || | - [A.2] [WHY]      @audit_contract          : Fail-closed pre-exec guard keeping zero binaries inside `.agents/`.| || [A.0] ITEM_2    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
# || +---[ A.1: [VERIFY] Go Toolchain Guard & Atomic Cache Build | Z=0 BUILD ]------------------------------------------+ || [A.1] BUILD     ||
# || | DOC: WHAT - Verifies `go` is on `PATH`, creates `$CACHE_ROOT`, builds `$BIN.tmp.$$`, and atomically `mv -f`s it. | || [A.1] DOC_WHAT  ||
# || | DOC: WHY  - Prevents concurrent hook or CLI sessions from seeing a half-written executable in `$CACHE_ROOT`.     | || [A.1] DOC_WHY   ||
# || | DOC: HOW  - Exits `127` when `go` is missing; runs `(cd "$TOOL_ROOT" && go build -o "$TMP_BIN" ./cmd/cpi-si)`.   | || [A.1] DOC_HOW   ||
if [ "$need_build" -eq 1 ]; then                                                                                      # | || [A.1.1] NB_IF   ||
    if ! command -v go >/dev/null 2>&1; then                                                                          # | || [A.1.1] GO_CHK  ||
        echo "cpi-si runner error: 'go' toolchain not found in PATH" >&2                                              # | || [A.1.1] GO_ERR  ||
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
# || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Exec Port               || [Z:+1] CLOSING  ||
# || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec Port | [C.2] PROJECT T4 Exits | [C.3] Closing Contract & Seal           || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ C.0: CLOSING INDEX (class=bash_runner | role=external_cache_launcher | AUDIT --> CLOSING) | Z=0 PORT ]-------+ || [C.0] INDEX     ||
# || | - [C.1] [PLAY]    Audit-Gated Dispatch : Hands control cleanly to `$BIN` passing all arguments `"$@"` untouched. | || [C.0] ITEM_1    ||
# || | - [C.2] [PROJECT] Quad-State Exit Map  : 0 (+1:PROCEED/0:AWAIT) | 1 (-1:ROLLBACK) | 127 (NULL:HALT missing go).  | || [C.0] ITEM_2    ||
# || | - [C.3] [COMMIT]  @closing_contract    : Zero-clutter external-cache launcher seal (`CPI_SI_POSIX_RUNNER`).      | || [C.0] ITEM_3    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
# || +---[ C.1: [PLAY] [EXEC] External Binary Hand-Off With Zero .agents/ Residue | Z=0 EXEC ]--------------------------+ || [C.1] EXEC      ||
# || | DOC: WHAT - Replaces the current shell process with `"$BIN" "$@"` after Block 4 atomic build verification.       | || [C.1] DOC_WHAT  ||
# || | DOC: WHY  - Propagates exact exit codes and OS signals cleanly without keeping an extra bash wrapper alive.      | || [C.1] DOC_WHY   ||
# || | DOC: HOW  - Invokes `exec "$BIN" "$@"` strictly from external `$CACHE_ROOT` outside `.agents/`.                  | || [C.1] DOC_HOW   ||
exec "$BIN" "$@"                                                                                                      # | || [C.1.1] EXEC_GO ||
# || +------------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
# ||   + - [ C.3: [COMMIT] & [WITNESS] Closing Contract & T4 Seal | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - -  + || [C.3] SEAL      ||
# ||   : @closing_contract class=bash_runner | t4_positions=4 | zero_python=true | zero_repo_bins=true | no_leak=true   : || [C.3] CONTRACT  ||
# ||   : Status: CPI_SI_POSIX_RUNNER_SEALED (+1:PROCEED) -> CPI- : -SI (CLEAR:AWAIT)                                    : || [C.3] WITNESS   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [C.3] FLOOR     ||
# +=======================================================================================================================+===================+
