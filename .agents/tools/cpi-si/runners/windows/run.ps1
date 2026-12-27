# +=======================================================================================================================+===================+
# || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI Windows PowerShell Cache Runner| [Z:+1] SOVEREIGN  || [Z:+1] METADATA ||
# || Level 2 Modules: [M.0] Index | M.1..M.3 Identity | M.4..M.6 Role/Seams | M.7 Grounding | M.8 Purpose | M.9 Contract  || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ M.0: METADATA INDEX & BLOCK-UNIT MAP (M.0 -> M.1..M.9 | METADATA --> OPENING) | Z=0 INDEX ]------------------+ || [M.0] INDEX     ||
# || | - [M.1..M.3] Identity & Lifecycle  : Project, file, @id, @group, @layer, @archetype, version, rev & dates.       | || [M.0] ITEM_1    ||
# || | - [M.4..M.6] Role, Chassis & Seams : Windows PowerShell 5.1/7+ launcher caching under `%LOCALAPPDATA%\cpi-si-cli`| || [M.0] ITEM_2    ||
# || | - [M.7..M.9] Grounding & Contract  : Tri-audience stewardship, StrictMode-clean, zero `.agents/` clutter & gate. | || [M.0] ITEM_3    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [M.0] END       ||
# || +---[ M.1: HEADER & LINEAGE | M.2: IDENTITY & ONTOLOGY | M.3: VERSION & LIFECYCLE ]--------------------------------+ || [Z:0] M.1..M.3  ||
# || | @project       OmniCode Framework / MillenniumOS (Big House Ecosystem)                                           | || [M.1] PROJECT   ||
# || | @file          omnicode/.agents/tools/cpi-si/runners/windows/run.ps1                                             | || [M.1] FILE      ||
# || | @id            cog.agent.tools.cpi_si_cli.runner.windows.ps1                                                     | || [M.2] IDENTITY  ||
# || | @group         omnicode.agents.cpi_si                                                                            | || [M.2] GROUP     ||
# || | @layer         Layer 4: Cross-Platform Runner (Windows PowerShell 5.1 / pwsh 7+)                                 | || [M.2] LAYER     ||
# || | @archetype     operational | zero_clutter_runner | windows_powershell_entrypoint                                 | || [M.2] KIND      ||
# || | @ontology      <ACTIVE> <executable> [ pwsh_script ] | Option A 143+1 LF = 144 B (param block first statement)   | || [M.2] ONTOLOGY  ||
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
# || | @role          Windows PowerShell Runner Caching `cpi-si.exe` Strictly Under `%LOCALAPPDATA%\cpi-si-cli`         | || [M.4] ROLE      ||
# || | @maturity      Option A Active (143+1 LF = 144 B; StrictMode-Latest clean; supports `-AuditOnly` & `-Rebuild`)   | || [M.4] MATURITY  ||
# || | @chassis       pwsh | zero-python | CGO_ENABLED=0 | %LOCALAPPDATA% external build                                | || [M.5] CHASSIS   ||
# || | @scale         O(1) cached pass; O(N_go) atomic rebuild on `.go`/`go.mod` timestamp drift                        | || [M.5] SCALE     ||
# || | @seams         builds: ../../cmd/cpi-si/main.go | wrapped_by: ./run.cmd | sets: CPI_SI_AGENTS_DIR                | || [M.6] SEAMS     ||
# || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; zero backtick continuations before #).  | || [M.6] INVAR 1   ||
# || |                2. StrictMode-clean on Windows PowerShell 5.1 & cross-platform pwsh 7+.                           | || [M.6] INVAR 2   ||
# || |                3. Never writes `.exe` binaries inside `.agents/`; supports `-AuditOnly` dry verification.        | || [M.6] INVAR 3   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
# ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE | M.9: @metadata_contract | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - + || [Z:-1] M.8/M.9  ||
# ||   : For Everyday Builders: Run `.\runners\windows\run.ps1 boot` on Windows with zero `.exe` clutter in `.agents/`. : || [Z:-1] HUMAN    ||
# ||   : For Intermediate Developers: Queries `[Environment]::GetEnvironmentVariable` cleanly under StrictMode Latest   : || [Z:-1] INTERMED ||
# ||   :   and builds `./cmd/cpi-si` atomically into `%LOCALAPPDATA%\cpi-si-cli` whenever Go sources change.            : || [Z:-1] INTERMED+||
# ||   : For Senior Engineers & CPI-SI Agents: Zero-clutter PowerShell runner framed in Option A 143+1 columns.         : || [Z:-1] ENGINE   ||
# ||   : @metadata_contract archetype=pwsh_runner | modules=9 | rev=5 | zero_python=true | no_secrets=true              : || [M.9] CONTRACT  ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [M.9] FLOOR     ||
# +=======================================================================================================================+===================+
# +=======================================================================================================================+===================+
# || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | PowerShell Params, StrictMode & Cache Paths         || [Z:+1] OPENING  ||
# || Level 2 Chambers: [O.1] Params & StrictMode | [O.2] Path Resolution | [O.3] Cache Target | [O.4] Intake Posture      || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ O.1: Cmdlet Parameters & StrictMode Firewall | Z=0 FIREWALL ]------------------------------------------------+ || [O.1] PARAMS    ||
# || | DOC: WHAT - Declares `-AuditOnly`, `-Rebuild`, and passthrough `$CliArgs` then enables StrictMode Latest.        | || [O.1] DOC_WHAT  ||
# || | DOC: WHY  - PowerShell requires `[CmdletBinding()] param(...)` as the first executable statement cleanly.        | || [O.1] DOC_WHY   ||
# || | DOC: HOW  - Sets `Set-StrictMode -Version Latest` and `$ErrorActionPreference = "Stop"` immediately after param. | || [O.1] DOC_HOW   ||
[CmdletBinding()]                                                                                                     # | || [O.1] CMD_BIND  ||
param(                                                                                                                # | || [O.1] PRM_OPEN  ||
    [switch]$AuditOnly,                                                                                               # | || [O.1] PRM_AUD   ||
    [switch]$Rebuild,                                                                                                 # | || [O.1] PRM_RBLD  ||
    [Parameter(ValueFromRemainingArguments = $true)]                                                                  # | || [O.1] PRM_REM   ||
    [string[]]$CliArgs = @()                                                                                          # | || [O.1] PRM_ARGS  ||
)                                                                                                                     # | || [O.1] PRM_END   ||
Set-StrictMode -Version Latest                                                                                        # | || [O.1] STRICT    ||
$ErrorActionPreference = "Stop"                                                                                       # | || [O.1] ERR_STOP  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
# || +---[ O.2: Relocatable Tool & `.agents/` Root Resolution | Z=0 PATHS ]---------------------------------------------+ || [O.2] PATHS     ||
# || | DOC: WHAT - Resolves `$ToolRoot`, `$AgentsRoot` and sets process `CPI_SI_AGENTS_DIR` when unset.                 | || [O.2] DOC_WHAT  ||
# || | DOC: WHY  - Keeps PowerShell launcher relocatable across all six `.agents/` mirrors under StrictMode Latest.     | || [O.2] DOC_WHY   ||
# || | DOC: HOW  - Uses `[Environment]::GetEnvironmentVariable` instead of raw `$env:` probes to stay StrictMode-clean. | || [O.2] DOC_HOW   ||
$ToolRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path                                                     # | || [O.2] TOOL_RT   ||
$AgentsRoot = (Resolve-Path (Join-Path $ToolRoot "..\..")).Path                                                       # | || [O.2] AGT_RT    ||
$CurAgentsEnv = [Environment]::GetEnvironmentVariable("CPI_SI_AGENTS_DIR")                                            # | || [O.2] GET_ENV   ||
if ([string]::IsNullOrWhiteSpace($CurAgentsEnv)) {                                                                    # | || [O.2] ENV_IF    ||
    [Environment]::SetEnvironmentVariable("CPI_SI_AGENTS_DIR", $AgentsRoot, "Process")                                # | || [O.2] ENV_SET   ||
}                                                                                                                     # | || [O.2] ENV_FI    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
# || +---[ O.3: External `%LOCALAPPDATA%` Binary Cache Target | Z=0 CACHE ]---------------------------------------------+ || [O.3] CACHE     ||
# || | DOC: WHAT - Resolves `$CacheRoot` (`CPI_SI_CACHE_DIR` -> `%LOCALAPPDATA%\cpi-si-cli` -> Temp) and `$BinPath`.    | || [O.3] DOC_WHAT  ||
# || | DOC: WHY  - Isolates `cpi-si.exe` strictly outside `.agents/` on Windows and cross-platform pwsh 7+.             | || [O.3] DOC_WHY   ||
# || | DOC: HOW  - Detects Windows via `OS == Windows_NT` to choose `cpi-si.exe` vs `cpi-si` cleanly.                   | || [O.3] DOC_HOW   ||
$CacheOverride = [Environment]::GetEnvironmentVariable("CPI_SI_CACHE_DIR")                                            # | || [O.3] OVR_GET   ||
if (-not [string]::IsNullOrWhiteSpace($CacheOverride)) {                                                              # | || [O.3] OVR_IF    ||
    $CacheRoot = $CacheOverride                                                                                       # | || [O.3] OVR_SET   ||
} else {                                                                                                              # | || [O.3] OVR_EL    ||
    $LocalApp = [Environment]::GetEnvironmentVariable("LOCALAPPDATA")                                                 # | || [O.3] LA_GET    ||
    if (-not [string]::IsNullOrWhiteSpace($LocalApp)) {                                                               # | || [O.3] LA_IF     ||
        $CacheRoot = Join-Path $LocalApp "cpi-si-cli"                                                                 # | || [O.3] LA_SET    ||
    } else {                                                                                                          # | || [O.3] LA_EL     ||
        $CacheRoot = Join-Path ([System.IO.Path]::GetTempPath()) "cpi-si-cli"                                         # | || [O.3] TMP_SET   ||
    }                                                                                                                 # | || [O.3] LA_FI     ||
}                                                                                                                     # | || [O.3] OVR_FI    ||
$IsWinOS = ([Environment]::GetEnvironmentVariable("OS") -eq "Windows_NT")                                             # | || [O.3] WIN_CHK   ||
$BinName = if ($IsWinOS) { "cpi-si.exe" } else { "cpi-si" }                                                           # | || [O.3] BIN_NM    ||
$BinPath = Join-Path $CacheRoot $BinName                                                                              # | || [O.3] BIN_PATH  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
# ||   + - [ O.4: Tri-Audience Model & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - + || [O.4] POSTURE   ||
# ||   : For Everyday Builders: Routes Windows builds into `%LOCALAPPDATA%` so `.exe` binaries never clutter `.agents/`.: || [Z:-1] HUMAN    ||
# ||   : For Systems Programmers: Enforces StrictMode Latest and external cache targeting ahead of Block 3 staleness.   : || [Z:-1] ENGINE   ||
# ||   : @intake_posture class=pwsh_runner | zero_python=true | no_secrets=true | width_ceiling=143 | record_bytes=144  : || [O.4] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [O.4] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Audit Mode & UTC Timestamp Staleness Verification           || [Z:+1] BODY     ||
# || Level 2 Cogs: [B.0] Org | [B.1] -AuditOnly Mode | [B.2] UTC Staleness Loop | [B.3] Body Contract                     || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ B.0: Internal Organization Map (class=pwsh_runner | B.0 -> B.1 -> B.2 -> B.3) | Z=0 MAP ]--------------------+ || [B.0] ORG CHART ||
# || | - [B.1] [Square] -AuditOnly Mode     : Verifies `go.mod`, `cmd/cpi-si/main.go`, and `go` without compiling.      | || [B.0] COG_1     ||
# || | - [B.2] <Triangle> UTC Staleness     : Compares `.go`/`go.mod` `LastWriteTimeUtc` against `$BinPath` cleanly.    | || [B.0] COG_2     ||
# || | - [B.3] {Circle} Body Contract       : Hands `$NeedBuild` cleanly into Block 4 atomic build verification.        | || [B.0] COG_3     ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
# || +---[ B.1: [Square] Source Layout Paths & Non-Mutating -AuditOnly Gate | Z=0 AUDIT_MODE ]--------------------------+ || [B.1] AUDIT_MOD ||
# || | DOC: WHAT - Resolves `$GoModPath`/`$MainGoPath` and validates repo sources + `go` presence on `-AuditOnly`.      | || [B.1] DOC_WHAT  ||
# || | DOC: WHY  - Enables Windows/pwsh verification without mutating caches or emitting binary files into `.agents/`.  | || [B.1] DOC_WHY   ||
# || | DOC: HOW  - Exits `0` on `[PASS]`, `1` on missing Go sources, or `127` when `go` is absent from `PATH`.          | || [B.1] DOC_HOW   ||
$GoModPath = Join-Path $ToolRoot "go.mod"                                                                             # | || [B.1.1] GOMOD   ||
$CmdCpiDir = Join-Path (Join-Path $ToolRoot "cmd") "cpi-si"                                                           # | || [B.1.1] CMD_DIR ||
$MainGoPath = Join-Path $CmdCpiDir "main.go"                                                                          # | || [B.1.1] MAIN_GO ||
if ($AuditOnly) {                                                                                                     # | || [B.1.1] AUD_IF  ||
    if (-not (Test-Path $GoModPath) -or -not (Test-Path $MainGoPath)) {                                               # | || [B.1.1] SRC_CHK ||
        Write-Error "[FAIL] windows/run.ps1 audit: missing go.mod or cmd/cpi-si/main.go under $ToolRoot"              # | || [B.1.1] SRC_ERR ||
        exit 1                                                                                                        # | || [B.1.1] EX_1    ||
    }                                                                                                                 # | || [B.1.1] SRC_FI  ||
    $GoCmd = Get-Command "go" -ErrorAction SilentlyContinue                                                           # | || [B.1.1] GO_GET  ||
    if ($null -eq $GoCmd) {                                                                                           # | || [B.1.1] GO_CHK  ||
        Write-Error "[FAIL] windows/run.ps1 audit: 'go' compiler missing from PATH"                                   # | || [B.1.1] GO_ERR  ||
        exit 127                                                                                                      # | || [B.1.1] EX_127  ||
    }                                                                                                                 # | || [B.1.1] GO_FI   ||
    Write-Output "[PASS] runners/windows/run.ps1 audit OK (tool_root=$ToolRoot, cache_bin=$BinPath)"                  # | || [B.1.1] PASS_LN ||
    exit 0                                                                                                            # | || [B.1.1] EX_0    ||
}                                                                                                                     # | || [B.1.1] AUD_FI  ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
# || +---[ B.2: <Triangle> UTC Timestamp Staleness Loop (Zero Line Continuations) | Z=0 STALE ]-------------------------+ || [B.2] STALE     ||
# || | DOC: WHAT - Sets `$NeedBuild = $true` on `-Rebuild`, `CPI_SI_REBUILD=1`, missing `$BinPath`, or newer source.    | || [B.2] DOC_WHAT  ||
# || | DOC: WHY  - Avoids fragile trailing pipe/backtick continuations ahead of Option A `# | ||` rail comments.        | || [B.2] DOC_WHY   ||
# || | DOC: HOW  - Iterates `Get-ChildItem -Recurse -File` comparing `.go`/`go.mod` `LastWriteTimeUtc` to `$BinTime`.   | || [B.2] DOC_HOW   ||
$RebuildEnv = [Environment]::GetEnvironmentVariable("CPI_SI_REBUILD")                                                 # | || [B.2.1] REB_ENV ||
$NeedBuild = $false                                                                                                   # | || [B.2.1] NB_0    ||
if ($Rebuild -or ($RebuildEnv -eq "1") -or (-not (Test-Path $BinPath))) {                                             # | || [B.2.1] NB_IF   ||
    $NeedBuild = $true                                                                                                # | || [B.2.1] NB_1A   ||
} else {                                                                                                              # | || [B.2.1] NB_EL   ||
    $BinTime = (Get-Item $BinPath).LastWriteTimeUtc                                                                   # | || [B.2.1] BIN_TM  ||
    $AllFiles = Get-ChildItem -Path $ToolRoot -Recurse -File                                                          # | || [B.2.1] FILES   ||
    foreach ($SrcFile in $AllFiles) {                                                                                 # | || [B.2.1] LOOP    ||
        $IsGoSrc = ($SrcFile.Extension -eq ".go") -or ($SrcFile.Name -eq "go.mod")                                    # | || [B.2.1] IS_GO   ||
        if ($IsGoSrc -and ($SrcFile.LastWriteTimeUtc -gt $BinTime)) {                                                 # | || [B.2.1] NEW_CHK ||
            $NeedBuild = $true                                                                                        # | || [B.2.1] NB_1B   ||
            break                                                                                                     # | || [B.2.1] BRK     ||
        }                                                                                                             # | || [B.2.1] NEW_FI  ||
    }                                                                                                                 # | || [B.2.1] LOOP_E  ||
}                                                                                                                     # | || [B.2.1] NB_FI   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
# ||   + - [ B.3: {Circle} Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - - - - - - -+ || [B.3] CONTRACT  ||
# ||   : @body_contract class=pwsh_runner | archetype=operational | zero_python=true | no_repo_bins=true | ps51_ok=true : || [B.3] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [B.3] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Go Compiler Check & Atomic Cache Build    || [Z:+1] AUDIT    ||
# || Level 2 Rooms: [A.0] Index | [A.1] Toolchain Guard & Atomic Build | [A.2] Audit Contract                             || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ A.0: Runner Verification Bench (A.0 -> A.1..A.2 | AUDIT --> CLOSING) | Z=0 BENCH ]---------------------------+ || [A.0] QA_INDEX  ||
# || | - [A.1] [VERIFY]   Toolchain & Atomic Build : Confirms `go` exists & promotes `$TmpBin` -> `$BinPath` cleanly.   | || [A.0] ITEM_1    ||
# || | - [A.2] [WHY]      @audit_contract          : Fail-closed pre-exec guard keeping zero `.exe` files in `.agents/`.| || [A.0] ITEM_2    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
# || +---[ A.1: [VERIFY] Go Compiler Verification & Atomic External Cache Build | Z=0 BUILD ]---------------------------+ || [A.1] BUILD     ||
# || | DOC: WHAT - Verifies `go` is on `PATH`, creates `$CacheRoot`, builds `$TmpBin`, and moves it into `$BinPath`.    | || [A.1] DOC_WHAT  ||
# || | DOC: WHY  - Prevents partial executables in `%LOCALAPPDATA%\cpi-si-cli` and restores working dir via `finally`.  | || [A.1] DOC_WHY   ||
# || | DOC: HOW  - Exits `127` on missing `go` or exact `$LASTEXITCODE` on build failure before `Move-Item -Force`.     | || [A.1] DOC_HOW   ||
if ($NeedBuild) {                                                                                                     # | || [A.1.1] NB_IF   ||
    $GoCmd = Get-Command "go" -ErrorAction SilentlyContinue                                                           # | || [A.1.1] GO_GET  ||
    if ($null -eq $GoCmd) {                                                                                           # | || [A.1.1] GO_CHK  ||
        Write-Error "cpi-si windows runner error: 'go' toolchain not found in PATH"                                   # | || [A.1.1] GO_ERR  ||
        exit 127                                                                                                      # | || [A.1.1] EX_127  ||
    }                                                                                                                 # | || [A.1.1] GO_FI   ||
    New-Item -ItemType Directory -Path $CacheRoot -Force | Out-Null                                                   # | || [A.1.1] MK_DIR  ||
    $TmpBin = "$BinPath.tmp.$PID"                                                                                     # | || [A.1.1] TMP_SET ||
    Push-Location $ToolRoot                                                                                           # | || [A.1.1] PUSH_D  ||
    try {                                                                                                             # | || [A.1.1] TRY_OP  ||
        & go build -o $TmpBin ./cmd/cpi-si                                                                            # | || [A.1.1] GO_BLD  ||
        if ($LASTEXITCODE -ne 0) {                                                                                    # | || [A.1.1] EX_CHK  ||
            exit $LASTEXITCODE                                                                                        # | || [A.1.1] EX_BAD  ||
        }                                                                                                             # | || [A.1.1] EX_FI   ||
    } finally {                                                                                                       # | || [A.1.1] FIN_OP  ||
        Pop-Location                                                                                                  # | || [A.1.1] POP_D   ||
    }                                                                                                                 # | || [A.1.1] FIN_CL  ||
    Move-Item -Path $TmpBin -Destination $BinPath -Force                                                              # | || [A.1.1] MV_BIN  ||
}                                                                                                                     # | || [A.1.1] NB_FI   ||
# || +------------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
# ||   + - [ A.2: [WHY] Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - - - - - - + || [A.2] CONTRACT  ||
# ||   : @audit_contract class=pwsh_runner | atomic_promote=true | zero_repo_bins=true | t4_tripwires=true              : || [A.2] PROMISE   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [A.2] FLOOR     ||
# +=======================================================================================================================+===================+

# +=======================================================================================================================+===================+
# || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Windows Exec Port       || [Z:+1] CLOSING  ||
# || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec Port | [C.2] PROJECT T4 Exits | [C.3] Closing Contract & Seal           || [Z:0] BLUEPRINT ||
# +=======================================================================================================================+===================+
# || +---[ C.0: CLOSING INDEX (class=pwsh_runner | role=windows_cache_launcher | AUDIT --> CLOSING) | Z=0 PORT ]--------+ || [C.0] INDEX     ||
# || | - [C.1] [PLAY]    Audit-Gated Dispatch : Invokes `& $BinPath @CliArgs` and returns exact `$LASTEXITCODE`.        | || [C.0] ITEM_1    ||
# || | - [C.2] [PROJECT] Quad-State Exit Map  : 0 (+1:PROCEED/0:AWAIT) | 1 (-1:ROLLBACK) | 127 (NULL:HALT missing go).  | || [C.0] ITEM_2    ||
# || | - [C.3] [COMMIT]  @closing_contract    : Zero-clutter Windows cache launcher seal (`CPI_SI_WINDOWS_PS1_RUNNER`). | || [C.0] ITEM_3    ||
# || +------------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
# || +---[ C.1: [PLAY] [EXEC] External Binary Invocation & Exit Propagation | Z=0 EXEC ]--------------------------------+ || [C.1] EXEC      ||
# || | DOC: WHAT - Runs `& $BinPath @CliArgs` from `%LOCALAPPDATA%\cpi-si-cli` and exits with `$LASTEXITCODE`.          | || [C.1] DOC_WHAT  ||
# || | DOC: WHY  - Propagates exact CLI return status cleanly to PowerShell 5.1+, pwsh 7+, and `run.cmd` callers.       | || [C.1] DOC_WHY   ||
# || | DOC: HOW  - Splats `@CliArgs` verbatim without quoting mutation and terminates via `exit $LASTEXITCODE`.         | || [C.1] DOC_HOW   ||
& $BinPath @CliArgs                                                                                                   # | || [C.1.1] EXEC_GO ||
exit $LASTEXITCODE                                                                                                    # | || [C.1.1] EXIT_CD ||
# || +------------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
# ||   + - [ C.3: [COMMIT] & [WITNESS] Closing Contract & T4 Seal | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - -  + || [C.3] SEAL      ||
# ||   : @closing_contract class=pwsh_runner | t4_positions=4 | zero_python=true | zero_repo_bins=true | ps51_ok=true   : || [C.3] CONTRACT  ||
# ||   : Status: CPI_SI_WINDOWS_PS1_RUNNER_SEALED (+1:PROCEED) -> CPI- : -SI (CLEAR:AWAIT)                              : || [C.3] WITNESS   ||
# ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [C.3] FLOOR     ||
# +=======================================================================================================================+===================+
