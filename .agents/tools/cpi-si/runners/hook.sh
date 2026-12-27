#!/usr/bin/env bash
# +=======================================================================================================================+===================+
# || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI Fail-Open Hook Fast Launcher   | [Z:+1] SOVEREIGN  || [Z:+1] METADATA ||
# || Level 2 Modules: [M.0] Index | M.1..M.3 Identity | M.4..M.6 Role/Seams | M.7 Grounding | M.8 Purpose | M.9 Contract  || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ M.0: METADATA INDEX & BLOCK-UNIT MAP (M.0 -> M.1..M.9 | METADATA --> OPENING) | Z=0 INDEX ]------------------+ || [M.0] INDEX     ||
# || | - [M.1..M.3] Identity & Lifecycle  : Project, file, @id, @group, @layer, @archetype, version, rev & dates.       | || [M.0] ITEM_1    ||
# || | - [M.4..M.6] Role, Chassis & Seams : Sub-25ms fail-open hook shim launching cached `cpi-si hook` binary.         | || [M.0] ITEM_2    ||
# || | - [M.7..M.9] Grounding & Contract  : Tri-audience stewardship, 7-bit ASCII, fail-open JSON iron law & X-handoff. | || [M.0] ITEM_3    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [M.0] END       ||
# || +---[ M.1: HEADER & LINEAGE | M.2: IDENTITY & ONTOLOGY | M.3: VERSION & LIFECYCLE ]--------------------------------+ || [Z:0] M.1..M.3  ||
# || | @project       OmniCode Framework / MillenniumOS (Big House Ecosystem)                                           | || [M.1] PROJECT   ||
# || | @file          omnicode/.agents/tools/cpi-si/runners/hook.sh                                                     | || [M.1] FILE      ||
# || | @id            cog.agent.tools.cpi_si_cli.runner.hook                                                            | || [M.2] IDENTITY  ||
# || | @group         omnicode.agents.cpi_si                                                                            | || [M.2] GROUP     ||
# || | @layer         Layer 4: Synchronous Fail-Open Antigravity Hook Launcher                                          | || [M.2] LAYER     ||
# || | @archetype     operational | zero_clutter_runner | fail_open_hook_shim                                           | || [M.2] KIND      ||
# || | @ontology      <ACTIVE> <executable> [ bash_script ] | Option A 143+1 LF = 144 B (shebang bare line 1)           | || [M.2] ONTOLOGY  ||
# || | @version       0.2.0-dev                                                                                         | || [M.3] VERSION   ||
# || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                       | || [M.3] COORD     ||
# || | @interface_rev Rev 5                                                                                             | || [M.3] REV5 LOCK ||
# || | @created       2026-12-03                                                                                        | || [M.3] CREATED   ||
# || | @updated       2026-12-26                                                                                        | || [M.3] UPDATED   ||
# || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                          | || [M.3] AUTHORS   ||
# || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                  | || [M.3] ORIGIN    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
# || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS ]-----------------------------------+ || [Z:0] M.4..M.6  ||
# || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                 | || [M.4] SYSTEM    ||
# || | @role          Launch Pre-Compiled `cpi-si hook` in <25ms With Unconditional Fail-Open JSON Safety               | || [M.4] ROLE      ||
# || | @maturity      Option A Active (143+1 LF = 144 B; 0 Python; bash 3.2+ safe; zero hot-path find scans)            | || [M.4] MATURITY  ||
# || | @chassis       bash | zero-python | fail-open JSON | external OS cache build                                     | || [M.5] CHASSIS   ||
# || | @scale         O(1) direct `exec` into cached binary (~2-15ms); silent cold build only if absent                 | || [M.5] SCALE     ||
# || | @seams         in: hooks.json | invokes: cpi-si hook | cache: XDG_CACHE_HOME / Library/Caches                    | || [M.6] SEAMS     ||
# || | @invariants    1. Line 1 stays bare #!/usr/bin/env bash for Linux execve safety; lines 2..EOF stay 143 cols.     | || [M.6] INVAR 1   ||
# || |                2. Never writes compiled binaries inside `.agents/`; compatible with POSIX bash 3.2+.             | || [M.6] INVAR 2   ||
# || |                3. Fail-open Iron Law: always emits valid JSON (`{}` or `{"decision":"allow"}`) and exits 0.      | || [M.6] INVAR 3   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
# ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE | M.9: @metadata_contract | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - + || [Z:-1] M.8/M.9  ||
# ||   : For Everyday Builders: Keeps Antigravity hooks instantaneous (<25ms) so persistence never blocks turn flow.    : || [Z:-1] HUMAN    ||
# ||   : For Intermediate Developers: Skips `find -newer` on warm turns, builds silently into OS cache on cold start,   : || [Z:-1] INTERMED ||
# ||   :   and guarantees valid JSON (`{}` or `{"decision":"allow"}` on stop) even if the `go` toolchain is absent.     : || [Z:-1] INTERMED+||
# ||   : For Senior Engineers & CPI-SI Agents: Synchronous fail-open Bash 3.2+ hook shim framed in Option A 143+1 cols. : || [Z:-1] ENGINE   ||
# ||   : @metadata_contract archetype=bash_runner | modules=9 | rev=5 | zero_python=true | no_secrets=true              : || [M.9] CONTRACT  ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [M.9] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Relocatable Hook Paths & OS Cache Target            || [Z:+1] OPENING  ||
# || Level 2 Chambers: [O.1] Path Resolution | [O.2] Cache Target | [O.3] Intake Posture                                  || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ O.1: Relocatable Tool & `.agents/` Root Resolution | Z=0 PATHS ]---------------------------------------------+ || [O.1] PATHS     ||
# || | DOC: WHAT - Resolves `RUNNER_DIR`, `TOOL_ROOT`, `AGENTS_ROOT` and exports `CPI_SI_AGENTS_DIR` cleanly.           | || [O.1] DOC_WHAT  ||
# || | DOC: WHY  - Keeps `.agents/hooks.json` invocations completely portable across all six Big House mirrors.         | || [O.1] DOC_WHY   ||
# || | DOC: HOW  - Uses pure bash 3.2+ `cd`/`dirname`/`pwd` without `set -e` so fail-open fallback always executes.     | || [O.1] DOC_HOW   ||
RUNNER_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"                                                            # | || [O.1] RUN_DIR   ||
TOOL_ROOT="$(cd "$RUNNER_DIR/.." && pwd)"                                                                             # | || [O.1] TOOL_RT   ||
AGENTS_ROOT="$(cd "$TOOL_ROOT/../.." && pwd)"                                                                         # | || [O.1] AGT_RT    ||
export CPI_SI_AGENTS_DIR="${CPI_SI_AGENTS_DIR:-$AGENTS_ROOT}"                                                         # | || [O.1] EXP_DIR   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
# || +---[ O.2: OS-Aware External Binary Cache Target | Z=0 CACHE ]-----------------------------------------------------+ || [O.2] CACHE     ||
# || | DOC: WHAT - Selects `$XDG_CACHE_HOME/cpi-si-cli` (Linux) or `~/Library/Caches/cpi-si-cli` (Darwin) for `BIN`.    | || [O.2] DOC_WHAT  ||
# || | DOC: WHY  - Reuses the exact external binary compiled by `run.sh` with zero hot-path directory scans.            | || [O.2] DOC_WHY   ||
# || | DOC: HOW  - Inspects `uname -s` and honors `CPI_SI_CACHE_DIR` override cleanly.                                  | || [O.2] DOC_HOW   ||
UNAME_S="$(uname -s 2>/dev/null || echo Linux)"                                                                       # | || [O.2] UNAME     ||
if [ "$UNAME_S" = "Darwin" ]; then                                                                                    # | || [O.2] DAR_IF    ||
    DEFAULT_CACHE="${XDG_CACHE_HOME:-$HOME/Library/Caches}/cpi-si-cli"                                                # | || [O.2] DAR_DIR   ||
else                                                                                                                  # | || [O.2] LNX_EL    ||
    DEFAULT_CACHE="${XDG_CACHE_HOME:-$HOME/.cache}/cpi-si-cli"                                                        # | || [O.2] LNX_DIR   ||
fi                                                                                                                    # | || [O.2] OS_FI     ||
CACHE_ROOT="${CPI_SI_CACHE_DIR:-$DEFAULT_CACHE}"                                                                      # | || [O.2] CACHE_RT  ||
BIN="$CACHE_ROOT/cpi-si"                                                                                              # | || [O.2] BIN_PATH  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
# ||   + - [ O.3: Tri-Audience Model & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - + || [O.3] POSTURE   ||
# ||   : For Everyday Builders: Finds the cached `cpi-si` binary quickly so session hooks never slow down your chat.    : || [Z:-1] HUMAN    ||
# ||   : For Systems Programmers: Avoids `set -e` traps ahead of Block 3 `fail_open()` so hooks always emit valid JSON. : || [Z:-1] ENGINE   ||
# ||   : @intake_posture class=bash_runner | zero_python=true | fail_open=true | width_ceiling=143 | record_bytes=144   : || [O.3] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [O.3] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Fail-Open JSON Guard & Cold Cache Build Fallback            || [Z:+1] BODY     ||
# || Level 2 Cogs: [B.0] Org | [B.1] fail_open() Guard | [B.2] Cold Build Fallback | [B.3] Body Contract                  || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ B.0: Internal Organization Map (class=bash_runner | B.0 -> B.1 -> B.2 -> B.3) | Z=0 MAP ]--------------------+ || [B.0] ORG CHART ||
# || | - [B.1] [Square] fail_open()         : Emits valid JSON (`{}` or `{"decision":"allow"}`) and exits `0` safely.   | || [B.0] COG_1     ||
# || | - [B.2] <Triangle> Cold Build Guard  : Compiles `$BIN` atomically if absent; falls back to `fail_open` on error. | || [B.0] COG_2     ||
# || | - [B.3] {Circle} Body Contract       : Preserves sub-25ms cached hook speed with zero repo binary writes.        | || [B.0] COG_3     ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
# || +---[ B.1: [Square] Fail-Open JSON Responder (`fail_open()`) | Z=0 FAIL_OPEN ]-------------------------------------+ || [B.1] FAIL_OPEN ||
# || | DOC: WHAT - Emits `{"decision":"allow"}` for `stop` hooks or `{}` otherwise, then exits `0`.                     | || [B.1] DOC_WHAT  ||
# || | DOC: WHY  - Ensures Antigravity lifecycle hooks never freeze or block a partner session on missing Go tooling.   | || [B.1] DOC_WHY   ||
# || | DOC: HOW  - Matches `" stop "` against `" $* "` using POSIX `case` with zero external subprocesses.              | || [B.1] DOC_HOW   ||
fail_open() {                                                                                                         # | || [B.1.1] FN_FO   ||
    case " $* " in                                                                                                    # | || [B.1.1] CASE_OP ||
        *" stop "*) printf '{"decision":"allow"}\n' ;;                                                                # | || [B.1.1] STOP_OK ||
        *) printf '{}\n' ;;                                                                                           # | || [B.1.1] DEF_OK  ||
    esac                                                                                                              # | || [B.1.1] CASE_CL ||
    exit 0                                                                                                            # | || [B.1.1] EX_0    ||
}                                                                                                                     # | || [B.1.1] FN_END  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
# || +---[ B.2: <Triangle> Fast-Path Presence Check & Cold Atomic Build | Z=0 COLD_BLD ]--------------------------------+ || [B.2] COLD_BLD  ||
# || | DOC: WHAT - Skips directly to Block 4/5 when `$BIN` exists; otherwise builds atomically into `$CACHE_ROOT`.      | || [B.2] DOC_WHAT  ||
# || | DOC: WHY  - Keeps hot hook calls under 25ms while still recovering gracefully on a clean workstation cache.      | || [B.2] DOC_WHY   ||
# || | DOC: HOW  - Redirects build noise and chains `|| fail_open "$@"` on every step so stdout stays pure JSON.        | || [B.2] DOC_HOW   ||
if [ ! -x "$BIN" ]; then                                                                                              # | || [B.2.1] BIN_IF  ||
    if ! command -v go >/dev/null 2>&1; then                                                                          # | || [B.2.1] GO_IF   ||
        fail_open "$@"                                                                                                # | || [B.2.1] GO_FO   ||
    fi                                                                                                                # | || [B.2.1] GO_FI   ||
    mkdir -p "$CACHE_ROOT" >/dev/null 2>&1 || fail_open "$@"                                                          # | || [B.2.1] MK_DIR  ||
    TMP_BIN="$BIN.hook.tmp.$$"                                                                                        # | || [B.2.1] TMP_SET ||
    (cd "$TOOL_ROOT" && go build -o "$TMP_BIN" ./cmd/cpi-si >/dev/null 2>&1) || fail_open "$@"                        # | || [B.2.1] GO_BLD  ||
    mv -f "$TMP_BIN" "$BIN" >/dev/null 2>&1 || fail_open "$@"                                                         # | || [B.2.1] MV_BIN  ||
fi                                                                                                                    # | || [B.2.1] BIN_FI  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
# ||   + - [ B.3: {Circle} Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - - - - - - -+ || [B.3] CONTRACT  ||
# ||   : @body_contract class=bash_runner | archetype=operational | fail_open=true | zero_python=true | no_repo_bins=1  : || [B.3] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [B.3] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Fail-Open Executable Pre-Check            || [Z:+1] AUDIT    ||
# || Level 2 Rooms: [A.0] Index | [A.1] Executable Gate | [A.2] Audit Contract                                            || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ A.0: Hook Verification Bench (A.0 -> A.1..A.2 | AUDIT --> CLOSING) | Z=0 BENCH ]-----------------------------+ || [A.0] QA_INDEX  ||
# || | - [A.1] [VERIFY]   Executable Gate : Confirms `$BIN` is executable and `$AGENTS_ROOT` exists before `exec`.      | || [A.0] ITEM_1    ||
# || | - [A.2] [WHY]      @audit_contract : Never blocks partner workflow; falls open cleanly on any missing artifact.  | || [A.0] ITEM_2    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
# || +---[ A.1: [VERIFY] Non-Blocking Binary & Agents Root Gate | Z=0 GATE ]--------------------------------------------+ || [A.1] GATE      ||
# || | DOC: WHAT - Verifies `-x "$BIN"` and `-d "$AGENTS_ROOT"` cleanly before delegating to Block 5 `exec`.            | || [A.1] DOC_WHAT  ||
# || | DOC: WHY  - Guarantees a broken cache path triggers `fail_open` JSON rather than raw shell stderr noise.         | || [A.1] DOC_WHY   ||
# || | DOC: HOW  - Uses pure POSIX `[ ! -x "$BIN" ] || [ ! -d "$AGENTS_ROOT" ]` with zero external subprocesses.        | || [A.1] DOC_HOW   ||
if [ ! -x "$BIN" ] || [ ! -d "$AGENTS_ROOT" ]; then                                                                   # | || [A.1.1] CHK_OK  ||
    fail_open "$@"                                                                                                    # | || [A.1.1] DO_FO   ||
fi                                                                                                                    # | || [A.1.1] CHK_FI  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
# ||   + - [ A.2: [WHY] Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - - - - - - + || [A.2] CONTRACT  ||
# ||   : @audit_contract class=bash_runner | fail_open=true | zero_repo_bins=true | non_blocking=true                   : || [A.2] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [A.2] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Fail-Open Hook Port     || [Z:+1] CLOSING  ||
# || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec Port | [C.2] PROJECT T4 Exits | [C.3] Closing Contract & Seal           || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ C.0: CLOSING INDEX (class=bash_runner | role=fail_open_hook_launcher | AUDIT --> CLOSING) | Z=0 PORT ]-------+ || [C.0] INDEX     ||
# || | - [C.1] [PLAY]    Fail-Open Dispatch   : Runs `exec "$BIN" hook --agents-dir "$AGENTS_ROOT" "$@"` or fails open. | || [C.0] ITEM_1    ||
# || | - [C.2] [PROJECT] Quad-State Exit Map  : 0 (+1:PROCEED / 0:AWAIT fail-open JSON); never stalls partner hooks.    | || [C.0] ITEM_2    ||
# || | - [C.3] [COMMIT]  @closing_contract    : Zero-clutter sub-25ms cached hook seal (`CPI_SI_HOOK_RUNNER`).          | || [C.0] ITEM_3    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
# || +---[ C.1: [PLAY] [EXEC] Cached Hook Invocation With Fail-Open Fallback | Z=0 EXEC ]-------------------------------+ || [C.1] EXEC      ||
# || | DOC: WHAT - Execs `$BIN hook --agents-dir "$AGENTS_ROOT" "$@"` suppressing stderr and falling back to fail_open. | || [C.1] DOC_WHAT  ||
# || | DOC: WHY  - Guarantees Antigravity hook JSON contract stays valid even if the cached binary fails at exec time.  | || [C.1] DOC_WHY   ||
# || | DOC: HOW  - Chains `exec ... 2>/dev/null || fail_open "$@"` as the final POSIX command cleanly.                  | || [C.1] DOC_HOW   ||
exec "$BIN" hook --agents-dir "$AGENTS_ROOT" "$@" 2>/dev/null || fail_open "$@"                                       # | || [C.1.1] EXEC_GO ||
# || +------------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
# ||   + - [ C.3: [COMMIT] & [WITNESS] Closing Contract & T4 Seal | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - -  + || [C.3] SEAL      ||
# ||   : @closing_contract class=bash_runner | t4_positions=4 | fail_open=true | zero_repo_bins=true | no_leak=true     : || [C.3] CONTRACT  ||
# ||   : Status: CPI_SI_HOOK_RUNNER_SEALED (+1:PROCEED) -> CPI- : -SI (CLEAR:AWAIT)                                     : || [C.3] WITNESS   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [C.3] FLOOR     ||
# +=======================================================================================================================+===================+
