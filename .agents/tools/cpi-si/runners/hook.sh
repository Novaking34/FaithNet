#!/usr/bin/env bash
# ==============================================================================
# BLOCK 1: METADATA BLOCK
# ( Identity, Provenance, Scaling Telemetry & Architectural Boundary Contracts )
# ==============================================================================
# @project       OmniCode Framework / Big House Ecosystem
# @file          runners/hook.sh
# @id            cog.agent.tools.cpi_si_cli.runner.hook
# @layer         Layer 4: Synchronous Fail-Open Antigravity Hook Launcher
# @archetype     zero_clutter_runner | fail_open_hook_shim
# @version       0.1.3-dev
# @interface_rev Rev 5
# @created       2026-12-03
# @updated       2026-12-03
# @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
# @repository    https://github.com/Novaking34/OmniCode_Framework
# @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
# @role          Launch Pre-Compiled cpi-si hook in <25ms With Fail-Open Safety
# @maturity      Rev 5 Operational Baseline | Scene A Lifecycle Persistence
# @chassis       stateless-wrapper | Zero find scans on warm hook fast path
# @scale         O(1) exec into external cache binary (~2-15ms)
# @seams         in: hooks.json | invokes: cpi-si hook | cache: XDG_CACHE_HOME
# @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
#                2. Never write compiled binaries inside .agents/.
#                3. Compatible with POSIX bash 3.2+ (no bash 4+ extensions).
#                4. Fail-open Iron Law: always emits valid JSON and exits 0.
#
# PURPOSE & ARCHITECTURAL ROLE:
#   Fast-path synchronous shim invoked by `.agents/hooks.json`. Executes the
#   pre-built external Go cache binary directly without running directory scans
#   on warm turns, builds silently if absent, and fails open on error.
#
#   ### For Architects, Operators & Non-Programmers:
#   Keeps Antigravity hooks instantaneous (<25ms) so persistence never creates
#   lag or blocks your turn flow.
#
#   ### For Systems Programmers & Engine Architects:
#   Avoids `run.sh`'s `find -newer` pass on hot invocation paths and guarantees
#   valid JSON (`{}` or `{"decision":"allow"}` on stop) if toolchain is absent.
# ==============================================================================

# ==============================================================================
# BLOCK 2: OPENING BLOCK
# ==============================================================================
RUNNER_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL_ROOT="$(cd "$RUNNER_DIR/.." && pwd)"
AGENTS_ROOT="$(cd "$TOOL_ROOT/../.." && pwd)"
export CPI_SI_AGENTS_DIR="${CPI_SI_AGENTS_DIR:-$AGENTS_ROOT}"

UNAME_S="$(uname -s 2>/dev/null || echo Linux)"
if [ "$UNAME_S" = "Darwin" ]; then
    DEFAULT_CACHE="${XDG_CACHE_HOME:-$HOME/Library/Caches}/cpi-si-cli"
else
    DEFAULT_CACHE="${XDG_CACHE_HOME:-$HOME/.cache}/cpi-si-cli"
fi
CACHE_ROOT="${CPI_SI_CACHE_DIR:-$DEFAULT_CACHE}"
BIN="$CACHE_ROOT/cpi-si"

# ==============================================================================
# BLOCK 3: BODY BLOCK (Fast Path & Fail-Open Cold Build Fallback)
# ==============================================================================
fail_open() {
    case " $* " in
        *" stop "*) printf '{"decision":"allow"}\n' ;;
        *) printf '{}\n' ;;
    esac
    exit 0
}

if [ ! -x "$BIN" ]; then
    if ! command -v go >/dev/null 2>&1; then
        fail_open "$@"
    fi
    mkdir -p "$CACHE_ROOT" >/dev/null 2>&1 || fail_open "$@"
    TMP_BIN="$BIN.hook.tmp.$$"
    (cd "$TOOL_ROOT" && go build -o "$TMP_BIN" ./cmd/cpi-si >/dev/null 2>&1) || fail_open "$@"
    mv -f "$TMP_BIN" "$BIN" >/dev/null 2>&1 || fail_open "$@"
fi

# ==============================================================================
# BLOCK 4 & 5: AUDIT & HANDOFF SEAL
# ==============================================================================
exec "$BIN" hook --agents-dir "$AGENTS_ROOT" "$@" 2>/dev/null || fail_open "$@"
# END OF BLOCK 5: CLOSING SEAL
