@echo off
REM +=====================================================================================================================+===================+
REM || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI Windows CMD Shim -> run.ps1  | [Z:+1] SOVEREIGN  || [Z:+1] METADATA ||
REM || Level 2 Modules: [M.0] Index | M.1..M.3 Identity | M.4..M.6 Role/Seams | M.7 Grounding | M.8 Purpose | M.9 Contract|| [Z:0] BLUEPRINT ||
REM +=====================================================================================================================+===================+
REM || +---[ M.0: METADATA INDEX & BLOCK-UNIT MAP (M.0 -> M.1..M.9 | METADATA --> OPENING) | Z=0 INDEX ]----------------+ || [M.0] INDEX     ||
REM || | - [M.1..M.3] Identity & Lifecycle  : Project, file, @id, @group, @layer, @archetype, version, rev & dates.     | || [M.0] ITEM_1    ||
REM || | - [M.4..M.6] Role, Chassis & Seams : Zero-friction Windows cmd.exe entrypoint delegating cleanly to run.ps1.   | || [M.0] ITEM_2    ||
REM || | - [M.7..M.9] Grounding & Contract  : Tri-audience stewardship, exit-code fidelity & safe batch syntax.         | || [M.0] ITEM_3    ||
REM || +----------------------------------------------------------------------------------------------------------------+ || [M.0] END       ||
REM || +---[ M.1: HEADER & LINEAGE | M.2: IDENTITY & ONTOLOGY | M.3: VERSION & LIFECYCLE ]------------------------------+ || [Z:0] M.1..M.3  ||
REM || | @project       OmniCode Framework / MillenniumOS (Big House Ecosystem)                                         | || [M.1] PROJECT   ||
REM || | @file          omnicode/.agents/tools/cpi-si/runners/windows/run.cmd                                           | || [M.1] FILE      ||
REM || | @id            cog.agent.tools.cpi_si_cli.runner.windows.cmd                                                   | || [M.2] IDENTITY  ||
REM || | @group         omnicode.agents.cpi_si                                                                          | || [M.2] GROUP     ||
REM || | @layer         Layer 4: Cross-Platform Runner (Windows CMD Shim -> run.ps1)                                    | || [M.2] LAYER     ||
REM || | @archetype     operational | zero_clutter_runner | windows_cmd_wrapper                                         | || [M.2] KIND      ||
REM || | @ontology      <ACTIVE> <executable> [ cmd_script ] | Option A 143-col REM Vault + clean batch body            | || [M.2] ONTOLOGY  ||
REM || | @version       0.2.0-dev                                                                                       | || [M.3] VERSION   ||
REM || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                     | || [M.3] COORD     ||
REM || | @interface_rev Rev 5                                                                                           | || [M.3] REV5 LOCK ||
REM || | @created       2026-11-20                                                                                      | || [M.3] CREATED   ||
REM || | @updated       2026-12-26                                                                                      | || [M.3] UPDATED   ||
REM || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                        | || [M.3] AUTHORS   ||
REM || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                | || [M.3] ORIGIN    ||
REM || +----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
REM || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS ]---------------------------------+ || [Z:0] M.4..M.6  ||
REM || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                               | || [M.4] SYSTEM    ||
REM || | @role          Zero-Friction Windows CMD Entrypoint Delegating Cleanly to `run.ps1`                            | || [M.4] ROLE      ||
REM || | @maturity      Option A Active (143-col REM frames; pure 7-bit ASCII; preserves exact PowerShell exit codes)   | || [M.4] MATURITY  ||
REM || | @chassis       cmd.exe | zero-python | delegates external-cache compilation to `./run.ps1`                     | || [M.5] CHASSIS   ||
REM || | @scale         O(1) shell handoff preferring `pwsh` with fallback to built-in `powershell`                     | || [M.5] SCALE     ||
REM || | @seams         calls: ./run.ps1 | normalizes: --audit-only -> -AuditOnly                                       | || [M.6] SEAMS     ||
REM || | @invariants    1. Universal 5-Block Protocol (Rev 5; `@echo off` bare line 1; 143-col REM framing).            | || [M.6] INVAR 1   ||
REM || |                2. Preserves exact exit code from PowerShell runner via `endlocal & exit /b`.                   | || [M.6] INVAR 2   ||
REM || |                3. Translates `--audit-only` cleanly to `-AuditOnly` without touching `.agents/`.               | || [M.6] INVAR 3   ||
REM || +----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
REM ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE | M.9: @metadata_contract | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [Z:-1] M.8/M.9  ||
REM ||   : For Everyday Builders: Run `run.cmd audit` from Command Prompt without PowerShell execution-policy flags.    : || [Z:-1] HUMAN    ||
REM ||   : For Intermediate Developers: Discovers `pwsh` first or falls back to `powershell`, normalizes `--audit-only`,: || [Z:-1] INTERMED ||
REM ||   :   and returns the exact underlying exit code from `./run.ps1`.                                               : || [Z:-1] INTERMED+||
REM ||   : For Senior Engineers & CPI-SI Agents: Zero-clutter Windows batch shim framed in 5-Block Option A REM rooms.  : || [Z:-1] ENGINE   ||
REM ||   : @metadata_contract archetype=cmd_runner | modules=9 | rev=5 | zero_python=true | no_secrets=true             : || [M.9] CONTRACT  ||
REM ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [M.9] FLOOR     ||
REM +=====================================================================================================================+===================+

REM +=====================================================================================================================+===================+
REM || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Local Scope & PowerShell Discovery                || [Z:+1] OPENING  ||
REM || Level 2 Chambers: [O.1] Local Scope | [O.2] PowerShell Discovery | [O.3] Intake Posture                            || [Z:0] BLUEPRINT ||
REM +=====================================================================================================================+===================+
REM || +---[ O.1: Local Variable Scope & Script Path Discovery | Z=0 PATHS ]--------------------------------------------+ || [O.1] PATHS     ||
REM || | DOC: WHAT - Enables `setlocal EnableExtensions`, anchors `PS_SCRIPT` to `%~dp0run.ps1`, and discovers `pwsh`.  | || [O.1] DOC_WHAT  ||
REM || | DOC: WHY  - Prevents leaking environment variables into caller `cmd.exe` sessions cleanly.                     | || [O.1] DOC_WHY   ||
REM || | DOC: HOW  - Checks `where pwsh` silently and falls back to built-in `powershell` when `pwsh` is absent.        | || [O.1] DOC_HOW   ||
REM || +----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
setlocal EnableExtensions
set "SCRIPT_DIR=%~dp0"
set "PS_SCRIPT=%SCRIPT_DIR%run.ps1"
set "PS_EXE=powershell"
where pwsh >nul 2>nul && set "PS_EXE=pwsh"
REM ||   + - [ O.3: Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - - - - - - - -  + || [O.3] POSTURE   ||
REM ||   : @intake_posture class=cmd_runner | zero_python=true | no_secrets=true | clean_batch_body=true                : || [O.3] PROMISE   ||
REM ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [O.3] FLOOR     ||
REM +=====================================================================================================================+===================+

REM +=====================================================================================================================+===================+
REM || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Normalize --audit-only vs General Subcommand Passthrough  || [Z:+1] BODY     ||
REM || Level 2 Cogs: [B.1] --audit-only Normalization | [B.2] General Passthrough | [B.3] Body Contract                   || [Z:0] BLUEPRINT ||
REM +=====================================================================================================================+===================+
REM || +---[ B.1: [Square] Argument Dispatch (`--audit-only` -> `-AuditOnly` or Full Passthrough) | Z=0 DISPATCH ]------+ || [B.1] DISPATCH  ||
REM || | DOC: WHAT - Translates `--audit-only` to PowerShell `-AuditOnly` or forwards all arguments `%*` untouched.     | || [B.1] DOC_WHAT  ||
REM || | DOC: WHY  - Gives Windows `cmd.exe` users exact CLI parity with POSIX `runners/run.sh` and `runners/run.ps1`.  | || [B.1] DOC_WHY   ||
REM || | DOC: HOW  - Captures `EXIT_CODE` from `%ERRORLEVEL%` cleanly ahead of Block 4 exit-status audit.               | || [B.1] DOC_HOW   ||
REM || +----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
if "%~1"=="--audit-only" (
    "%PS_EXE%" -NoProfile -ExecutionPolicy Bypass -File "%PS_SCRIPT%" -AuditOnly
    set "EXIT_CODE=%ERRORLEVEL%"
    goto :block4_audit
)
"%PS_EXE%" -NoProfile -ExecutionPolicy Bypass -File "%PS_SCRIPT%" %*
set "EXIT_CODE=%ERRORLEVEL%"
REM ||   + - [ B.3: {Circle} Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - - - - - -+ || [B.3] CONTRACT  ||
REM ||   : @body_contract class=cmd_runner | archetype=operational | zero_python=true | clean_batch_body=true           : || [B.3] PROMISE   ||
REM ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [B.3] FLOOR     ||
REM +=====================================================================================================================+===================+

REM +=====================================================================================================================+===================+
REM || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Propagate Exit Status Faithfully        || [Z:+1] AUDIT    ||
REM || Level 2 Rooms: [A.1] Exit Status Guard | [A.2] Audit Contract                                                      || [Z:0] BLUEPRINT ||
REM +=====================================================================================================================+===================+
REM || +---[ A.1: [VERIFY] Non-Empty Exit Code Normalizer (`:block4_audit`) | Z=0 EXIT_GUARD ]--------------------------+ || [A.1] EXIT_GRD  ||
REM || | DOC: WHAT - Ensures `EXIT_CODE` defaults to `1` if unset so failed PowerShell runs never mask as exit `0`.     | || [A.1] DOC_WHAT  ||
REM || | DOC: WHY  - Preserves CI and script caller accuracy across Windows cmd.exe invocation chains.                  | || [A.1] DOC_WHY   ||
REM || | DOC: HOW  - Label `:block4_audit` receives both `--audit-only` and general passthrough branches cleanly.       | || [A.1] DOC_HOW   ||
REM || +----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
:block4_audit
if "%EXIT_CODE%"=="" set "EXIT_CODE=1"
REM ||   + - [ A.2: [WHY] Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - - - - - - + || [A.2] CONTRACT  ||
REM ||   : @audit_contract class=cmd_runner | non_destructive=true | exit_code_faithful=true | zero_repo_bins=true      : || [A.2] PROMISE   ||
REM ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [A.2] FLOOR     ||
REM +=====================================================================================================================+===================+

REM +=====================================================================================================================+===================+
REM || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Windows CMD Exit Port || [Z:+1] CLOSING  ||
REM || Level 2 Rooms: [C.1] PLAY Scope Exit | [C.2] PROJECT T4 Exits | [C.3] Closing Contract & Seal                      || [Z:0] BLUEPRINT ||
REM +=====================================================================================================================+===================+
REM || +---[ C.1: [PLAY] [EXEC] End Local Scope & Exit With Exact Runner Status | Z=0 EXIT ]----------------------------+ || [C.1] EXIT      ||
REM || | DOC: WHAT - Closes `setlocal` scope cleanly and returns `%EXIT_CODE%` via `endlocal & exit /b %EXIT_CODE%`.    | || [C.1] DOC_WHAT  ||
REM || | DOC: WHY  - Keeps caller `cmd.exe` environment pristine while forwarding exact `cpi-si` exit status.           | || [C.1] DOC_WHY   ||
REM || | DOC: HOW  - Evaluates `%EXIT_CODE%` prior to closing local scope on one atomic command line.                   | || [C.1] DOC_HOW   ||
REM || +----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
endlocal & exit /b %EXIT_CODE%
REM ||   + - [ C.3: [COMMIT] & [WITNESS] Closing Contract & T4 Seal | Z=-1 SANCTUARY ] - - - - - - - - - - - - - - - -  + || [C.3] SEAL      ||
REM ||   : @closing_contract class=cmd_runner | t4_positions=4 | zero_python=true | clean_batch_body=true               : || [C.3] CONTRACT  ||
REM ||   : Status: CPI_SI_WINDOWS_CMD_RUNNER_SEALED (+1:PROCEED) -> CPI- : -SI (CLEAR:AWAIT)                            : || [C.3] WITNESS   ||
REM ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -+ || [C.3] FLOOR     ||
REM +=====================================================================================================================+===================+
