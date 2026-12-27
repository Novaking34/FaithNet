// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI SUBSTRATE CLI ENTRYPOINT BINARY | [Z:+1] METADATA || [Z:+1] METADATA ||
// || Level 2 Modules: [M.0] Index | M.1..M.3 Identity | M.4..M.6 Role/Seams | M.7 V2 Seal | M.8 Purpose | M.9 Contract   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// ||                                                                                                                     || [M.0] OPEN      ||
// || +---[ M.0: METADATA INDEX & BLOCK-UNIT MAP (M.0 -> M.1..M.9 | METADATA --> OPENING) | Z=0 INDEX ]-----------------+ || [REQ] M.0 INDEX ||
// || | - [M.1..M.3] [MIN/REQ] Identity & Lifecycle : Project, file, @id, @group, @layer, bounded @archetype & dates.   | || [M.0] ITEM_1    ||
// || | - [M.4..M.6] [MIN/REQ] Role, Chassis & Seams: System, role, maturity, 0-dep Go 1.26 stdlib chassis & seams.     | || [M.0] ITEM_2    ||
// || | - [M.7]      [MIN/REQ] Triadic V2 Seal      : Track 3 KJV (0) + WEB (+1) witness pair + ALGO-02 V2 HMAC96.      | || [M.0] ITEM_3    ||
// || | - [M.8]      [STD]     Tri-Audience Purpose : Everyday Builders + Intermediate Devs + Senior/CPI-SI Agents.     | || [M.0] ITEM_4    ||
// || | - [M.9]      [STD]     @metadata_contract   : Block 1 handoff lock (`METADATA --> OPENING`) & schema tier.      | || [M.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [M.0] END       ||
// ||                                                                                                                     || [M.1] OPEN      ||
// || +---[ M.1: HEADER & LINEAGE | M.2: IDENTITY & ONTOLOGY | M.3: VERSION & LIFECYCLE | Z=0 IDENTITY ]----------------+ || [REQ] M.1..M.3  ||
// || | ---[ M.1.1: Project, File, Identity & Lifecycle Coordinates ([MIN/REQ]) ]-------------------------------------- | || [M.1.1] ID_LIFE ||
// || | - - [ Group M.1.1.a: Header Lineage & Bounded Go Identity Ontology ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.1.1.a   ||
// || | @project       OmniCode Framework / MillenniumOS (Big House Ecosystem)                                          | || [M.1] PROJECT   ||
// || | @file          omnicode/.agents/tools/cpi-si/cmd/cpi-si/main.go                                                 | || [M.1] FILE      ||
// || | @id            cmd.cpi_si.cli                                                                                   | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 4 - Thin OS Executable Entrypoint                                 | || [M.2] LAYER     ||
// || | @archetype     go_cmd | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_cli_conductor ] | Option A 143+1 LF = 144 B | Go 1.26                              | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-11-20                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Thin OS Process Entrypoint Binding OS Args Cleanly Into `substrate.RunCLI`                       | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | CGO_ENABLED=0 | external OS cache binary                     | || [M.5] PROFILE   ||
// || | @scale         O(1) CLI startup dispatch delegating directly into `omnicode/cpi_si_cli/substrate`               | || [M.5] SCALE     ||
// || | @format        go_cli_conductor                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:cli class:go_metadata.cmd schema_tier:standard binary:cpi_si cgo:false                    | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: os.Args + stdin | out: omnicode/cpi_si_cli/substrate | run_by: runners/                      | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Strictly Go stdlib + dot-free local `omnicode/cpi_si_cli/substrate` (`CGO_ENABLED=0`).        | || [M.6] INVAR 2   ||
// || |                3. `func main()` sits strictly inside Block 5 `C.1 [PLAY]` gated by `BuildMainProofSheet`.       | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Proverbs 8:34                                                                                  : || [Z:-1] KJV (0)  ||
// ||   :   "Blessed is the man that heareth me, watching daily at my gates, waiting at the posts of my doors."         : || [Z:-1] KJV_TXT  ||
// ||   :   [C68.112[00-00]]                                                                                            : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Nehemiah 11:19                                                                                 : || [Z:-1] WEB (+1) ||
// ||   :   "Moreover the porters, Akkub, Talmon, and their brothers, who kept watch at the gates, were one hundred     : || [Z:-1] WEB_TXT  ||
// ||   :   seventy-two." [C51.214[+0++0]]                                                                              : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C68.112[00-00]] (Proverbs 8:34) | [C51.214[+0++0]] (Nehemiah 11:19) dual-witness anchor       : || [Z:-1] ANCHOR   ||
// ||   : @principle     Watchful gatekeepers verify every argument and preflight baton before opening CLI dispatch.    : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:df83096de89d8c5329811277:46d2f7edf836d95c459f11cd754b36d2ea8a78f40c636d2f      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Compiles into the `cpi-si` command inside your OS cache so Linux, macOS, and Windows : || [M.8] HUMAN     ||
// ||   :     runners launch BIOS boot, audit, counsel, family, and airlock commands with zero binary clutter in Git.   : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Keeps `package main` thin under `go_metadata.cmd`, routing args into           : || [M.8] INTERMED  ||
// ||   :     `substrate.RunCLI` while preserving `PreflightMain`, `IsMainReady`, and `ExecuteToolSpecCard`.            : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Gates Block 5 `func main()` behind Block 4 `BuildMainProofSheet`      : || [M.8] ENGINE    ||
// ||   :     (16B POD, 1x eval) and delegates all operational logic cleanly into tested `substrate` cogs.              : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.cmd | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Go CLI Conductor Intake & Types   | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Main/Doc | O.2 Stdlib | O.3 Exit Pins | O.4 CLI PODs | O.5 Model | O.6 Gate     || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go CLI Conductor Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.cmd : Zero-dep Go 1.26 CLI conductor binary (`cmd/cpi-si/main.go`).                       | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Main Package & Doc : Package doc comment + `package main` inside Block 2 (zero orphans).   | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall    : Strictly Go stdlib + local `omnicode/cpi_si_cli/substrate`; zero CGO. | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] CLI & Exit Pins    : Rev 5, `ModuleIDMain`, deterministic POSIX exits & corridor caps.     | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     CLI Card & Proof   : `MainStatusCode`, `LaunchCfg`, `MainFlightCard` & 16B `MainProofSheet`| || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate: Everyday/Intermediate/Systems model + verified `@intake_posture`.     | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Main Package Declaration & GoDoc | Z=0 THRESHOLD ]-----------------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package main` with CLI GoDoc cleanly inside Block 2 (zero active preamble before Block 2).| || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps CLI entrypoints (`cmd/cpi-si/main.go`) cleanly separated from Block 1 and Block 5 `main()`.   | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Uses 4-space Option A framing (`0` hard tabs) and pure `//` GoDoc comments before right rails.      | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Executable Package Header ([MIN/REQ]) ]------------------------------------------------------------ | || [O.1.1] MAIN_PKG||
// || | - - [ Group O.1.1.a: Main Package GoDoc & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Command cpi-si launches the CPI-SI Portable Cognitive BIOS CLI and substrate audit tooling.                       // | || [O.1] DOC_PKG   ||
package main                                                                                                         // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep CLI Import Firewall | Z=0 FIREWALL ]--------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib primitives plus dot-free local `omnicode/cpi_si_cli/substrate`.          | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Eliminates third-party CLI frameworks so `cpi-si` compiles fast and offline into OS cache.          | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and dotted remote imports across the entire binary boundary.                   | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Substrate Imports ([MIN/REQ]) ]------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only CLI Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "omnicode/cpi_si_cli/substrate"                                                                                  // | || [O.2] INT_SUB   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable CLI Revision, Logical Anchor, Exit Codes & Bound Pins | Z=0 PINS ]---------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDMain`, width ladder, POSIX exit codes (`0/0/1/2`), bounds & error tags.       | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives shell runners deterministic exit codes and preserves `ModuleIDMain` for unit test contracts.  | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Verified statically by `VerifyMainCalipers()` inside Block 4 before any CLI subcommand dispatches.  | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, Logical ID, Exit Codes & Corridor Constants ([MIN/REQ]) ]---------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Logical Anchor, Exit Map, Width Ladder & Diagnostic Pins ] - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDMain is the canonical logical ID for cmd/cpi-si/main.                                                 // | || [O.3] DOC_MID   ||
    ModuleIDMain string = "cmd.cpi_si.cli"                                                                         // ==| || [PIN] MOD_ID    ||
    // MainInterfaceRev locks the canonical OmniCode CLI ABI revision (Rev 5).                                       // | || [O.3] DOC_REV   ||
    MainInterfaceRev uint32 = 5                                                                                    // ==| || [PIN] REV=5     ||
    // MainWordMinBits locks the survival minimum binary word width (16 bits).                                       // | || [O.3] DOC_WMIN  ||
    MainWordMinBits uint32 = 16                                                                                      // | || [PIN] W_MIN=16  ||
    // MainWordMaxBits locks the ceiling binary word width (64 bits).                                                // | || [O.3] DOC_WMAX  ||
    MainWordMaxBits uint32 = 64                                                                                      // | || [PIN] W_MAX=64  ||
    // MainTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                                   // | || [O.3] DOC_TMIN  ||
    MainTritMinLanes uint32 = 8                                                                                      // | || [PIN] T_MIN=8   ||
    // MainTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                           // | || [O.3] DOC_TMAX  ||
    MainTritMaxLanes uint32 = 32                                                                                     // | || [PIN] T_MAX=32  ||
    // MainFallbackMinCap is the bare-minimum rescue capacity floor (16).                                            // | || [O.3] DOC_MINC  ||
    MainFallbackMinCap uint32 = 16                                                                                   // | || [PIN] MIN=16    ||
    // MainIdealCap is the default balanced workstation capacity target (64).                                        // | || [O.3] DOC_IDLC  ||
    MainIdealCap uint32 = 64                                                                                         // | || [DFLT] IDEAL=64 ||
    // MainMaxCap is the inclusive upper capacity ceiling (256).                                                     // | || [O.3] DOC_MAXC  ||
    MainMaxCap uint32 = 256                                                                                          // | || [PIN] MAX=256   ||
    // MainBufferCap selects the active default capacity bounded to MainIdealCap (64).                               // | || [O.3] DOC_BUFC  ||
    MainBufferCap uint32 = 64                                                                                        // | || [DFLT] BUF=64   ||
    // MainExitProceed is the POSIX exit code for +1:PROCEED (0).                                                    // | || [O.3] DOC_EP    ||
    MainExitProceed int = 0                                                                                        // ==| || [EXIT] PROCEED  ||
    // MainExitAwait is the POSIX exit code for 0:AWAIT clean rest (0).                                              // | || [O.3] DOC_EA    ||
    MainExitAwait int = 0                                                                                            // | || [EXIT] AWAIT    ||
    // MainExitRollback is the POSIX exit code for -1:ROLLBACK validation failure (1).                               // | || [O.3] DOC_ER    ||
    MainExitRollback int = 1                                                                                         // | || [EXIT] ROLLBACK ||
    // MainExitHalt is the POSIX exit code for NULL:HALT internal preflight tripwire (2).                            // | || [O.3] DOC_EH    ||
    MainExitHalt int = 2                                                                                             // | || [EXIT] HALT     ||
    // MainErrOk marks a clean zero-error CLI diagnostic code (0).                                                   // | || [O.3] DOC_E0    ||
    MainErrOk uint16 = 0                                                                                             // | || [ERR] OK=0      ||
    // MainErrFault marks a recoverable CLI launch fault [E-CLI-0001] (1).                                           // | || [O.3] DOC_E1    ||
    MainErrFault uint16 = 1                                                                                          // | || [ERR] FAULT=1   ||
    // MainErrTripwire marks a fail-closed CLI preflight tripwire halt [E-CLI-0002] (2).                             // | || [O.3] DOC_E2    ||
    MainErrTripwire uint16 = 2                                                                                     // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: CLI Quad-State Status, Launch Config, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]-------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `MainStatusCode`, `LaunchCfg`, `MainFlightCard`, 16B `MainProofSheet` & `ErrMainHalt`.      | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Plain value structs mirror C/Rust POD contracts without mutating global flag state at startup.      | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `LaunchCfg` flows cleanly from Block 3 normalizer -> Block 4 Proof Sheet -> Block 5 `func main()`.  | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: CLI T4 Enum, Launch Config, Flight Card & Proof Sheet ([STD]) ]------------------------------------ | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed CLI Ontology & 16B Proof Sheet ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.4.1.a   ||
// MainStatusCode models Block 4 triad verdicts gating binary startup execution.                                     // | || [O.4] DOC_SC    ||
type MainStatusCode int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // MainStatusHalt (NULL:HALT) indicates broken CLI preflight invariant fail-closed (-2).                         // | || [O.4] ST_D4     ||
    MainStatusHalt MainStatusCode = -2                                                                               // | || [NULL] HALT     ||
    // MainStatusRollback (-1:ROLLBACK) indicates invalid launch arguments caught (-1).                              // | || [O.4] ST_D3     ||
    MainStatusRollback MainStatusCode = -1                                                                           // | || [-1] ROLLBACK   ||
    // MainStatusAwait (0:AWAIT) indicates clean MIN-floor standby (0).                                              // | || [O.4] ST_D2     ||
    MainStatusAwait MainStatusCode = 0                                                                               // | || [0] AWAIT       ||
    // MainStatusProceed (+1:PROCEED) indicates calipers, preflight & launch cleared (+1).                           // | || [O.4] ST_D1     ||
    MainStatusProceed MainStatusCode = 1                                                                           // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// LaunchCfg pairs caller CLI arguments with an envelope guard value.                                                // | || [O.4] DOC_LC    ||
type LaunchCfg struct {                                                                                              // | || [O.4] TYPE_LC   ||
    // Cap bounds the startup capacity inside [MainFallbackMinCap ..= MainMaxCap].                                   // | || [O.4] LC_D1     ||
    Cap uint32                                                                                                       // | || [POD] LC_CAP    ||
    // Args holds caller CLI arguments forwarded cleanly into substrate.RunCLI.                                      // | || [O.4] LC_D2     ||
    Args []string                                                                                                    // | || [POD] LC_ARGS   ||
}                                                                                                                    // | || [POD] LC_END    ||
// MainFlightCard captures Block 5 CLI execution telemetry & POSIX exit mapping.                                     // | || [O.4] DOC_FC    ||
type MainFlightCard struct {                                                                                         // | || [O.4] FC_DEF    ||
    // Config holds the normalized LaunchCfg applied during startup.                                                 // | || [O.4] FC_D1     ||
    Config LaunchCfg                                                                                                 // | || [POD] CONFIG    ||
    // ExitCode holds the deterministic POSIX exit status (0, 1, or 2).                                              // | || [O.4] FC_D2     ||
    ExitCode int                                                                                                     // | || [POD] EXIT      ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner CLI verdict (+1, 0, -1, -2).                                                             // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// MainProofSheet is a 16-byte value POD sealing Block 4 CLI criteria & earned ladder baton.                         // | || [O.4] DOC_PS    ||
type MainProofSheet struct {                                                                                         // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to MainErrOk/Fault/Tripwire [E-CLI-0001..0002] (6..7).                             // | || [O.4] PS_D3     ||
    EscalationCode uint16                                                                                            // | || [POD] PS_ESC    ||
    // Sec1Verify records Section 1 Always-Pass caliper verdict (+1/-1/-2; byte 8).                                  // | || [O.4] PS_D4     ||
    Sec1Verify int8                                                                                                  // | || [POD] PS_SEC1   ||
    // Sec2Validate records Section 2 Never-Fail preflight verdict (+1/-1; byte 9).                                  // | || [O.4] PS_D5     ||
    Sec2Validate int8                                                                                                // | || [POD] PS_SEC2   ||
    // Sec3Triad records Section 3 Triad-Gate live verdict (+1/0/-1/-2; byte 10).                                    // | || [O.4] PS_D6     ||
    Sec3Triad int8                                                                                                   // | || [POD] PS_SEC3   ||
    // Sec4Emerge records Section 4 Emergence readiness verdict (+1/-1; byte 11).                                    // | || [O.4] PS_D7     ||
    Sec4Emerge int8                                                                                                  // | || [POD] PS_SEC4   ||
    // Validity records structural validity (+1 valid, -1 invalid, -2 halt; byte 12).                                // | || [O.4] PS_D8     ||
    Validity int8                                                                                                    // | || [POD] PS_VALID  ||
    // Soundness records runtime soundness (+1 full, 0 await, -1 fault; byte 13).                                    // | || [O.4] PS_D9     ||
    Soundness int8                                                                                                   // | || [POD] PS_SOUND  ||
    // T4Verdict holds the monotone meet across all four sections (+1/0/-1/-2; byte 14).                             // | || [O.4] PS_D10    ||
    T4Verdict int8                                                                                                   // | || [POD] PS_T4     ||
    // Reserved stays 0 to preserve explicit 16-byte alignment symmetry (byte 15).                                   // | || [O.4] PS_D11    ||
    Reserved uint8                                                                                                   // | || [POD] PS_PAD    ||
}                                                                                                                  // ==| || [POD] END_PS    ||
// ErrMainHalt signals the binary halted fail-closed at startup preflight [E-CLI-0002].                              // | || [O.4] DOC_ERR   ||
var ErrMainHalt = errors.New("cpi-si binary halted at startup preflight")                                            // | || [O.4] ERR_HALT  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Sets pure stdlib imports, safe limits & exit codes upfront before any command runs.    : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `package main`, stdlib imports, `ModuleIDMain`, `LaunchCfg`,            : || [O.5] INTERMED  ||
// ||   :   `MainFlightCard`, and 16B `MainProofSheet` cleanly inside Block 2 ahead of Block 3 normalization.           : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 CLI conductor intake (`CGO_ENABLED=0`)        : || [O.5] ENGINE    ||
// ||   :   aligned 1:1 with Track 7 `go_opening.cmd` and delegating all runtime work cleanly into `substrate`.         : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.cmd | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | CLI Launch Normalization & Protocol       | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] NormalizeLaunch | [B.2] ValidateLaunch | [B.3] Protocol | [B.4] WHY/Gate     || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.cmd : Pure stateless launch normalization & protocol selection (zero `func main()`, no Exit). | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   NormalizeLaunchCfg   : Clamps nil or out-of-corridor caps safely to `MainFallbackMinCap`.    | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> ValidateLaunchCfg    : Verifies `*LaunchCfg` sits cleanly inside `[MIN..MAX]` corridor.      | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   LaunchProtocolStatus : Evaluates caller launch envelope cleanly to Quad-State `MainStatus`.  | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Pure CLI Body free of `func main()`, `os.Exit`, and `func Test*()`.   | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Launch Config Normalizer | Z=0 NORMALIZER ]---------------------------------------------------+ || [B.1] NORM      ||
// || | DOC: WHAT - Normalizes optional `*LaunchCfg` pointers into safe bounded launch structures cleanly.              | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Eliminates nil pointer dereferences or zero-capacity launches before startup preflight executes.    | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Pure value normalizer returning `MainFallbackMinCap` when input is nil or out of `[MIN..MAX]`.      | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Nil-Safe Startup Config Normalizer ([MIN/REQ]) ]--------------------------------------------------- | || [B.1.1] NORM_FN ||
// || | - - [ Group B.1.1.a: Safe LaunchCap Defaulting ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// NormalizeLaunchCfg returns valid defaults when raw is nil or out of [MainFallbackMinCap..Max].                    // | || [B.1] DOC_NLC   ||
// Never mutates caller state; invalid inputs clamp safely to MainFallbackMinCap [E-CLI-0001].                       // | || [B.1] DOC_NLC2  ||
func NormalizeLaunchCfg(raw *LaunchCfg) LaunchCfg {                                                                  // | || [B.1] FN_NLC    ||
    if raw == nil || raw.Cap < MainFallbackMinCap || raw.Cap > MainMaxCap {                                          // | || [B.1] CHK_RAW   ||
        return LaunchCfg{Cap: MainFallbackMinCap}                                                                    // | || [B.1] RET_DEF   ||
    }                                                                                                                // | || [B.1] END_RAW   ||
    return LaunchCfg{Cap: raw.Cap, Args: raw.Args}                                                                   // | || [B.1] RET_NORM  ||
}                                                                                                                    // | || [B.1] NLC_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Startup Envelope Validation | Z=0 VALIDATE ]------------------------------------------------+ || [B.2] VALIDATE  ||
// || | DOC: WHAT - Validates `*LaunchCfg` capacity strictly against `[MainFallbackMinCap ..= MainMaxCap]`.             | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Rejects corrupted launch structs upfront instead of allowing unchecked caps into Block 5 dispatch.  | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Returns `MainStatusProceed (+1)` when bounded or `MainStatusRollback (-1)` on violation.            | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Corridor Bounds Guard ([MIN/REQ]) ]---------------------------------------------------------------- | || [B.2.1] VAL_FN  ||
// || | - - [ Group B.2.1.a: Startup Capacity Validation Predicate ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// ValidateLaunchCfg verifies cap sits cleanly inside [MainFallbackMinCap ..= MainMaxCap].                           // | || [B.2] DOC_VLC   ||
// Returns MainStatusProceed (+1) on match or MainStatusRollback (-1) [E-CLI-0001] on breach.                        // | || [B.2] DOC_VLC2  ||
func ValidateLaunchCfg(cfg *LaunchCfg) MainStatusCode {                                                              // | || [B.2] FN_VLC    ||
    if cfg == nil || cfg.Cap < MainFallbackMinCap || cfg.Cap > MainMaxCap {                                        // ==| || [B.2] CHK_VLC   ||
        return MainStatusRollback                                                                                    // | || [B.2] RET_VRBK  ||
    }                                                                                                                // | || [B.2] END_VLC   ||
    return MainStatusProceed                                                                                         // | || [B.2] RET_VOK   ||
}                                                                                                                    // | || [B.2] VLC_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Launch Protocol Selector | Z=0 DISPATCH ]------------------------------------------------+ || [B.3] DISPATCH  ||
// || | DOC: WHAT - Evaluates caller launch intent into Quad-State `MainStatusCode` cleanly with zero OS side effects.  | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Keeps launch posture decisions pure and race-safe while Block 5 owns `func main()` and `os.Exit`.   | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `NormalizeLaunchCfg` and `ValidateLaunchCfg` distinguishing explicit vs fallback startup.  | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Stateless Launch Posture Evaluator ([MIN/REQ]) ]--------------------------------------------------- | || [B.3.1] RUN_FN  ||
// || | - - [ Group B.3.1.a: Quad-State Launch Selector ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.3.1.a   ||
// LaunchProtocolStatus maps an optional LaunchCfg to MainStatusProceed, Await, or Rollback.                         // | || [B.3] DOC_LPS   ||
// Returns MainStatusAwait (0) on nil/fallback config or MainStatusRollback (-1) [E-CLI-0001].                       // | || [B.3] DOC_LPS2  ||
func LaunchProtocolStatus(cfg *LaunchCfg) MainStatusCode {                                                           // | || [B.3] FN_LPS    ||
    if cfg == nil {                                                                                                  // | || [B.3] LPS_NIL   ||
        return MainStatusAwait                                                                                       // | || [B.3] LPS_NAW   ||
    }                                                                                                                // | || [B.3] LPS_NEND  ||
    if ValidateLaunchCfg(cfg) != MainStatusProceed {                                                                 // | || [B.3] LPS_VAL   ||
        return MainStatusRollback                                                                                    // | || [B.3] LPS_RBK   ||
    }                                                                                                                // | || [B.3] LPS_VEND  ||
    return MainStatusProceed                                                                                       // ==| || [B.3] LPS_OK    ||
}                                                                                                                    // | || [B.3] FN_LPSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Keeps the binary executable thin so every command stays tested inside `substrate`.     : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Confines `NormalizeLaunchCfg`, `ValidateLaunchCfg`, and `LaunchProtocolStatus`   : || [B.4] INTERMED  ||
// ||   :   cleanly inside Block 3 so Block 5 owns `func main()` and deterministic POSIX `os.Exit` exclusively.         : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Go 1.26 `go_body.cmd` Y-Space separating pure launch checks    : || [B.4] ENGINE    ||
// ||   :   from Block 4 cascading preflight gates and Block 5 POSIX exit orchestration (`no_leak=true`).               : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.cmd | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Go CLI Conductor DAR QA | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Go CLI 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]----------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.cmd : Zero-dep Go 1.26 CLI conductor 4x4 DAR bench, Signal Triad, DAR map & Proof Sheet.     | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyMainCalipers` pinning Rev 5, exits, width ladder & MIN..MAX bounds.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `MainBoundsProbe` & `PreflightMain` verifying CLI & cascaded `substrate`.    | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `MainTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` fault coordinates.  | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/cmd/main_cli_test.go`).        | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildMainProofSheet` (16B POD, 1x eval, earned baton).           | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_cmd_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (fallback) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).           | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (CLI Exit & Limit Calipers) | Z=0 CALIBERS ]--------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDMain`, bit/trit ladder, POSIX exit codes (`0/0/1/2`), corridor & T4 pins.  | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Prevents ambiguous exit codes or inverted startup bounds from reaching live `cpi-si` dispatch.      | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `BuildMainProofSheet` before command dispatch.   | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable CLI Caliper Verification Predicate ([MIN/REQ]) ]----------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Exit Map, Corridor & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifyMainCalipers returns true iff all immutable Block 2 CLI bounds remain consistent.                           // | || [A.1] DOC_CAL   ||
// Drift halts Block 4 preflight fail-closed under MainErrTripwire [E-CLI-0002].                                     // | || [A.1] DOC_CAL2  ||
func VerifyMainCalipers() bool {                                                                                     // | || [A.1] FN_CAL    ||
    return MainInterfaceRev == 5 && ModuleIDMain != "" &&                                                            // | || [A.1] REV_PIN   ||
        (MainWordMinBits/2) == MainTritMinLanes &&                                                                   // | || [A.1] LAD_MIN   ||
        (MainTritMaxLanes*2) == MainWordMaxBits &&                                                                   // | || [A.1] LAD_MAX   ||
        MainFallbackMinCap > 0 && MainFallbackMinCap <= MainIdealCap &&                                              // | || [A.1] ENV_LO    ||
        MainIdealCap <= MainMaxCap && MainBufferCap >= MainFallbackMinCap &&                                         // | || [A.1] ENV_HI    ||
        MainBufferCap <= MainMaxCap &&                                                                               // | || [A.1] CORR_MAX  ||
        MainExitProceed == 0 && MainExitAwait == 0 &&                                                                // | || [A.1] EX_OK     ||
        MainExitRollback == 1 && MainExitHalt == 2 &&                                                                // | || [A.1] EX_ERR    ||
        MainErrOk == 0 && MainErrFault != 0 && MainErrTripwire != 0 &&                                               // | || [A.1] ERR_PIN   ||
        MainStatusProceed == 1 && MainStatusAwait == 0 &&                                                            // | || [A.1] T4_HI     ||
        MainStatusRollback == -1 && MainStatusHalt == -2                                                           // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Bounds Probe & Layer-4 Preflight) | Z=0 VALIDATION ]----------------+ || [A.2] VALIDATE  ||
// || | DOC: WHAT - Runs `MainBoundsProbe` and 4-section `PreflightMain()` over Layer-3 `substrate.IsCLIReady()`.       | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves the CLI dispatcher and 60-col spec card pass cleanly before the OS process executes.         | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Preserves `PreflightMain() substrate.CheckResult` contract consumed by `main_cli_test.go`.          | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Layer-4 Preflight Gate ([MIN/REQ]) ]--------------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Nominal Pass & Adversarial Boundary Checks ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// MainBoundsProbe verifies caller capacity lies inside [MainFallbackMinCap ..= MainMaxCap].                         // | || [A.2] DOC_BP    ||
func MainBoundsProbe(capVal uint32) MainStatusCode {                                                                 // | || [A.2] FN_BP     ||
    if capVal < MainFallbackMinCap || capVal > MainMaxCap {                                                          // | || [A.2] BP_CHK    ||
        return MainStatusRollback                                                                                    // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return MainStatusProceed                                                                                         // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightMain verifies CLI Layer-4 readiness over Layer-3 substrate and the 60-col spec card.                     // | || [A.2] DOC_PM    ||
// @triggers tests/unit/cmd/main_cli_test.go                                                                         // | || [A.2] DOC_PM2   ||
func PreflightMain() substrate.CheckResult {                                                                         // | || [A.2] FN_PM     ||
    const check = "main_cli_preflight_4section"                                                                      // | || [A.2] PM_CHK    ||
    if !substrate.IsCLIReady() {                                                                                     // | || [A.2] PM_S1     ||
        return substrate.CheckFail(substrate.SeverityCritical, ModuleIDMain, check,                                  // | || [A.2] PM_S1F1   ||
            "Sec 1 substrate.IsCLIReady returned false")                                                             // | || [A.2] PM_S1F2   ||
    }                                                                                                                // | || [A.2] PM_S1E    ||
    card := ExecuteToolSpecCard()                                                                                    // | || [A.2] PM_S2     ||
    if strings.TrimSpace(card) == "" {                                                                               // | || [A.2] PM_S2C    ||
        return substrate.CheckFail(substrate.SeverityCritical, ModuleIDMain, check,                                  // | || [A.2] PM_S2F1   ||
            "Sec 2 ExecuteToolSpecCard returned empty string")                                                       // | || [A.2] PM_S2F2   ||
    }                                                                                                                // | || [A.2] PM_S2E    ||
    if !strings.Contains(card, "cpi-si-cli") || !strings.Contains(card, "0-Deps") {                                  // | || [A.2] PM_S3     ||
        return substrate.CheckFail(substrate.SeverityCritical, ModuleIDMain, check,                                  // | || [A.2] PM_S3F1   ||
            "Sec 3 spec card missing identity or 0-Deps badge")                                                      // | || [A.2] PM_S3F2   ||
    }                                                                                                                // | || [A.2] PM_S3E    ||
    return substrate.CheckPass(ModuleIDMain, check,                                                                  // | || [A.2] PM_OK1    ||
        "Thin Layer-4 cmd/cpi-si entrypoint verified over Layer-3 substrate.")                                     // ==| || [A.2] PM_OK2    ||
}                                                                                                                    // | || [A.2] FN_PME    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `MainTriadGate` (`Catch`/`Throw`/`Tripwire`) and pins 4-Signal Quad + O(1) `DAR_MAP`.          | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`MainStatusHalt`) on caliper drift before Block 5 `func main()` executes.             | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyMainCalipers` and `LaunchProtocolStatus` cleanly without blocking CLI startup.      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// MainTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                             // | || [A.3] DOC_TG    ||
func MainTriadGate(cfg *LaunchCfg) MainStatusCode {                                                                  // | || [A.3] FN_TG     ||
    if !VerifyMainCalipers() {                                                                                       // | || [A.3] TG_WIRE   ||
        return MainStatusHalt                                                                                        // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return LaunchProtocolStatus(cfg)                                                                               // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_exits@R20 | A.2=preflight_main@R10 | A.3=main_triad_gate@R15 | A.4=main_cli_test@R5          | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-4 CLI entrypoint cleanly to `tests/unit/cmd/main_cli_test.go` under `-race`.            | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of the OS cache binary while exercising all 4 sections under `-race`.           | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `main_cli_test.go` Command & Scope ] - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/cmd/...`                          | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Assertions | Emergence (BuildMainFlightCard + SpecCard)      | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `MainProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.        | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 `func main()` checks one baton before CLI dispatch.     | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildMainProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.    | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildMainProofSheet synthesizes a 16-byte MainProofSheet once (1x) across Sec 1..Sec 4.                           // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= MainStatusAwait (0).                  // | || [A.5] DOC_PS2   ||
func BuildMainProofSheet(cfg *LaunchCfg) MainProofSheet {                                                            // | || [A.5] FN_PS     ||
    s1 := int8(MainStatusRollback)                                                                                   // | || [A.5] PS_S1A    ||
    if VerifyMainCalipers() {                                                                                        // | || [A.5] PS_S1B    ||
        s1 = int8(MainStatusProceed)                                                                                 // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(MainStatusRollback)                                                                                   // | || [A.5] PS_S2A    ||
    if MainBoundsProbe(MainIdealCap) == MainStatusProceed && ExecuteToolSpecCard() != "" {                           // | || [A.5] PS_S2B    ||
        s2 = int8(MainStatusProceed)                                                                                 // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(MainTriadGate(cfg))                                                                                   // | || [A.5] PS_S3     ||
    s4 := s2                                                                                                         // | || [A.5] PS_S4     ||
    validOK := s1 > 0 && s2 > 0 && s4 > 0                                                                            // | || [A.5] PS_VOK    ||
    t4 := s1                                                                                                         // | || [A.5] PS_T4A    ||
    if s2 < t4 {                                                                                                     // | || [A.5] PS_M2A    ||
        t4 = s2                                                                                                      // | || [A.5] PS_M2B    ||
    }                                                                                                                // | || [A.5] PS_M2E    ||
    if s3 < t4 {                                                                                                     // | || [A.5] PS_M3A    ||
        t4 = s3                                                                                                      // | || [A.5] PS_M3B    ||
    }                                                                                                                // | || [A.5] PS_M3E    ||
    if s4 < t4 {                                                                                                     // | || [A.5] PS_M4A    ||
        t4 = s4                                                                                                      // | || [A.5] PS_M4B    ||
    }                                                                                                                // | || [A.5] PS_M4E    ||
    var mask uint16                                                                                                  // | || [A.5] PS_MSK    ||
    if s1 > 0 {                                                                                                      // | || [A.5] PS_B1A    ||
        mask |= 0x0001                                                                                               // | || [A.5] PS_B1B    ||
    }                                                                                                                // | || [A.5] PS_B1E    ||
    if s2 > 0 {                                                                                                      // | || [A.5] PS_B2A    ||
        mask |= 0x0002                                                                                               // | || [A.5] PS_B2B    ||
    }                                                                                                                // | || [A.5] PS_B2E    ||
    if s3 >= int8(MainStatusAwait) {                                                                                 // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(MainStatusRollback)                                                                             // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(MainStatusProceed)                                                                           // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(MainStatusHalt) {                                                                           // | || [A.5] PS_VLD    ||
        validity = int8(MainStatusHalt)                                                                              // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(MainStatusRollback)                                                                            // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(MainStatusProceed)                                                                          // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(MainStatusAwait) {                                                               // | || [A.5] PS_SDD    ||
        soundness = int8(MainStatusAwait)                                                                            // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := MainErrFault                                                                                              // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(MainStatusAwait) {                                                                      // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = MainErrOk                                                                                              // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(MainStatusHalt) {                                                                           // | || [A.5] PS_HLT    ||
        esc = MainErrTripwire                                                                                        // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return MainProofSheet{                                                                                           // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies CLI exit codes and Layer-3 readiness cleanly before running any subcommand.   : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifyMainCalipers`, `PreflightMain`, `MainTriadGate`, `DAR_MAP`, and     : || [A.6] INTERMED  ||
// ||   :   16B `BuildMainProofSheet` under `class=go_audit.cmd` (`archetype=go_cmd_qa`).                               : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 CLI conductor DAR airlock gating Block 5      : || [A.6] ENGINE    ||
// ||   :   `func main()` behind O(1) earned baton synthesis and deterministic POSIX exit semantics.                    : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.cmd | archetype=go_cmd_qa | domain=cli | subsystems=3                          : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5                : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING         | [Z:+1] CLOSE   || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS               || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.cmd | role=cli_entrypoint | AUDIT --> CLOSING) | Z=0 T4 PORT ]---------+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    [MIN/REQ] CLI Entry & Card : `BuildMainFlightCard`, `ExecuteMain`, `IsMainReady` & `main()`.  | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + POSIX `0/0/1/2` exits.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Conductor Seal   : `MainModuleID`, `MainSealed` & Block 4 A.5 Proof Card reference. | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitMain`, `CommitMainExit` & `@closing_contract`.         | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect CLI Flight Card, Spec Card, ExecuteMain & `main()` | Z=0 EXEC ]----------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildMainProofSheet` once (1x), stamps `MainFlightCard`, runs `ExecuteMain` & `main`. | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeping `main()` a 1-line `os.Exit(ExecuteMain(...))` delegate makes startup 100% unit-testable.    | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - Maps `MainStatusProceed`/`Await` -> `0`, `Rollback` -> `1`, and `Halt` -> `2` deterministically.    | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live CLI Flight Card, 60-Col Spec Card & OS Entrypoint ([MIN/REQ]) ]------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich CLI Dispatch, Readiness & `func main()` ] - - - - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildMainFlightCard populates a MainFlightCard once (1x) from Block 4 A.5 BuildMainProofSheet.                    // | || [C.1] DOC_FC    ||
// Maps T4 verdicts to deterministic POSIX exit codes (0/0/1/2) in O(1) without blocking startup.                    // | || [C.1] DOC_FC2   ||
func BuildMainFlightCard(cfg *LaunchCfg) MainFlightCard {                                                            // | || [C.1] FN_FC     ||
    norm := NormalizeLaunchCfg(cfg)                                                                                  // | || [C.1] FC_NORM   ||
    ps := BuildMainProofSheet(cfg)                                                                                   // | || [C.1] FC_GATE   ||
    exitCode := MainExitHalt                                                                                         // | || [C.1] FC_EX0    ||
    if ps.T4Verdict == int8(MainStatusProceed) {                                                                     // | || [C.1] FC_EXP    ||
        exitCode = MainExitProceed                                                                                   // | || [C.1] FC_EX1    ||
    } else if ps.T4Verdict == int8(MainStatusAwait) {                                                                // | || [C.1] FC_EXA    ||
        exitCode = MainExitAwait                                                                                     // | || [C.1] FC_EX2    ||
    } else if ps.T4Verdict == int8(MainStatusRollback) {                                                             // | || [C.1] FC_EXR    ||
        exitCode = MainExitRollback                                                                                  // | || [C.1] FC_EX3    ||
    }                                                                                                                // | || [C.1] FC_EXEND  ||
    return MainFlightCard{                                                                                           // | || [C.1] FC_RET    ||
        Config: norm, ExitCode: exitCode, MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                          // | || [C.1] FC_FIELDS ||
    }                                                                                                                // | || [C.1] FC_REND   ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteMain gates once (1x) via BuildMainFlightCard and dispatches substrate.RunCLI cleanly.                      // | || [C.1] DOC_EX    ||
func ExecuteMain(args []string) int {                                                                                // | || [C.1] FN_EX     ||
    cfg := LaunchCfg{Cap: MainIdealCap, Args: args}                                                                  // | || [C.1] MK_CFG    ||
    card := BuildMainFlightCard(&cfg)                                                                                // | || [C.1] EX_CARD   ||
    if !CanCommitMain(card) {                                                                                        // | || [C.1] EX_GCHK   ||
        _, _ = fmt.Fprintf(os.Stderr, "CPI-SI [NULL:HALT] %v\n", ErrMainHalt)                                        // | || [C.1] PRT_HLT   ||
        return substrate.ExitUsageError                                                                              // | || [C.1] EX_GERR   ||
    }                                                                                                                // | || [C.1] EX_GEND   ||
    return substrate.RunCLI(card.Config.Args, os.Stdout, os.Stderr)                                                  // | || [C.1] DO_EXIT   ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsMainReady reports whether cmd/cpi-si passes its Layer-4 preflight gate.                                         // | || [C.1] DOC_RDY   ||
func IsMainReady() bool {                                                                                            // | || [C.1] FN_RDY    ||
    return PreflightMain().IsPass()                                                                                  // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// MainStatusLabel returns "READY" or "UNAVAILABLE" for CLI binary diagnostics.                                      // | || [C.1] DOC_STS   ||
func MainStatusLabel() string {                                                                                      // | || [C.1] FN_STS    ||
    if IsMainReady() {                                                                                               // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// ExecuteToolSpecCard renders a compact 60-column CPI-SI CLI spec card.                                             // | || [C.1] DOC_SPC   ||
func ExecuteToolSpecCard() string {                                                                                  // | || [C.1] FN_SPC    ||
    card := "+------------------------------------------------------------+\n" +                                     // | || [C.1] SPC_L1    ||
        "| CPI-SI PORTABLE SUBSTRATE CLI (cpi-si-cli)                 |\n" +                                         // | || [C.1] SPC_L2    ||
        "+------------------------------------------------------------+\n" +                                         // | || [C.1] SPC_L3    ||
        "| Module:   %-48s |\n" +                                                                                    // | || [C.1] SPC_L4    ||
        "| Deps:     0-Deps Pure Go Stdlib (Linux / macOS / Windows)  |\n" +                                         // | || [C.1] SPC_L5    ||
        "| Verbs:    boot | host | reel | signal | hook | tail        |\n" +                                         // | || [C.1] SPC_L6    ||
        "|           bench | games | skills | counsel | family        |\n" +                                         // | || [C.1] SPC_L7    ||
        "|           audit | pack | sandbox | airlock | mcp | preflgt |\n" +                                         // | || [C.1] SPC_L8    ||
        "+------------------------------------------------------------+"                                             // | || [C.1] SPC_L9    ||
    return fmt.Sprintf(card, ModuleIDMain+" (v0.2.0-dev, zero deps)")                                                // | || [C.1] SPC_RET   ||
}                                                                                                                    // | || [C.1] FN_SPCE   ||
// main delegates directly to ExecuteMain so OS process exit codes mirror T4 verdicts 1:1.                           // | || [C.1] DOC_MAIN  ||
func main() {                                                                                                        // | || [C.1] FN_MAIN   ||
    os.Exit(ExecuteMain(os.Args[1:]))                                                                              // ==| || [C.1] MAIN_EXIT ||
}                                                                                                                    // | || [C.1] FN_MAINE  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 CLI proof onto 4 safe-stop POSIX exit codes and Macro/Micro diagnostics.           | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Operators and runners rely on deterministic `0`/`1`/`2` exit codes with zero panics.                | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` exits reverse-walk `Closing <-- Audit <-- Body` to isolate the exact fault.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( Exit 0: binary clears preflight triad and finishes `substrate` verb cleanly )       | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Exit 0: healthy dry standby or usage display held calmly at rest )                  | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Exit 1: failing audit, corrupt JSON, or gate failure returns cleanly )              | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Exit 2: failed startup preflight tripwire or invalid verb locks fail-closed )       | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectMainRailLabel projects a MainFlightCard onto its Double-Rail posture label string.                         // | || [C.2] DOC_PRL   ||
// Maps MacroCPI <= 0 or MicroSI <= -2 -> "TRIP:HALT" [E-CLI-0002], -1 -> "THROW:ROLLBACK" [0001].                   // | || [C.2] DOC_PRL2  ||
func ProjectMainRailLabel(card MainFlightCard) string {                                                              // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(MainStatusHalt) {                                                  // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(MainStatusRollback) {                                                                    // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(MainStatusAwait) {                                                                       // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectMainTryte5 projects a MainFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                    // | || [C.2] DOC_PT5   ||
func ProjectMainTryte5(card MainFlightCard) uint8 {                                                                  // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(MainStatusHalt) {                                                  // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(MainStatusRollback) {                                                                    // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(MainStatusAwait) {                                                                       // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Conductor Seal & Proof Card Reference | Z=0 RECORD ]--------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `MainModuleID` matching Block 1 `@id` and `MainSealed` earned joint baton constant.       | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Identifies the `cpi-si` binary cleanly in logs, telemetry & `omnicheck` audits.                     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit lock.            | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Conductor Identity Constant & Earned Baton ([MIN/REQ]) ]------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Conductor ID & Baton ] - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// MainModuleID publishes the canonical dot-separated binary identity matching Block 1 @id.                          // | || [C.3] DOC_ID    ||
const MainModuleID string = "cmd.cpi_si.cli"                                                                         // | || [C.3] SEAL_ID   ||
// MainSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                              // | || [C.3] DOC_SLD   ||
const MainSealed uint32 = 1                                                                                        // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic CLI Commit Gate & @closing_contract | Z=0 COMMIT ]-------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitMain` / `CommitMainExit` and declares `@closing_contract`.        | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures CLI actions commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with clean POSIX exit code.   | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitMain` checks sealed baton & rail invariants; `CommitMainExit` returns `(int, error)`.     | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic POSIX Exit Emitter ([STD]) ]----------------------------------------- | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic CLI Commit Gate ] - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitMain returns true strictly when card satisfies CLI Commit Law invariants cleanly.                        // | || [C.4] DOC_CAN   ||
// Requires MainSealed == 1, MainModuleID non-empty, MacroCPI > 0, MicroSI >= 0 & ExitCode == 0.                     // | || [C.4] DOC_CAN2  ||
func CanCommitMain(card MainFlightCard) bool {                                                                       // | || [C.4] FN_CAN    ||
    return MainSealed == 1 && MainModuleID != "" &&                                                                  // | || [C.4] CAN_SLD   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(MainStatusAwait) &&                                                // | || [C.4] CAN_PAD1  ||
        card.ExitCode == MainExitProceed                                                                           // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitMainExit verifies CanCommitMain before returning the deterministic POSIX exit code.                         // | || [C.4] DOC_CMT   ||
// Returns (card.ExitCode, ErrMainHalt) [E-CLI-0002] whenever Commit Law refuses execution.                          // | || [C.4] DOC_CMT2  ||
func CommitMainExit(card MainFlightCard) (int, error) {                                                              // | || [C.4] FN_CMT    ||
    if !CanCommitMain(card) {                                                                                        // | || [C.4] CMT_CHK   ||
        return card.ExitCode, ErrMainHalt                                                                            // | || [C.4] CMT_ERR   ||
    }                                                                                                                // | || [C.4] CMT_END   ||
    return card.ExitCode, nil                                                                                      // ==| || [C.4] CMT_OK    ||
}                                                                                                                    // | || [C.4] FN_CMTE   ||
// || | Commit Law: Commits ONLY on pass_on (+1:PROCEED) or rest (0:AWAIT); refuses -1/NULL back to Block 1 ruler.      | || [C.4] CMT_LAW   ||
// || | @closing_contract class=go_closing.cmd | archetype=go_cli_entry | role=cli_entrypoint                           | || [C.4] CONTRACT  ||
// || | @closing_contract+ lifecycle=cmd_main | flight_card=true | readiness_probe=true | module_id=true                | || [C.4] CONTRACT+ ||
// || | @closing_contract+ t4_state=+1:PROCEED | t4_positions=4 | double_rail=true | triple_rail=true                   | || [C.4] CONTR_3   ||
// || | @closing_contract+ proof_bound=true | commit_mode=pass_on | witness_states=4 | third_key=true                   | || [C.4] CONTR_4   ||
// || | @closing_contract+ zero_deps=true | cgo=false | no_leak=true | audience=tri | schema_tier=standard              | || [C.4] CONTR_5   ||
// || | @closing_contract+ subsections=4 | groups=4                                                                     | || [C.4] CONTR_6   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.4] END       ||
// ||   + - [ C.5: [WITNESS] Tri-Audience WHY, 4 Witness Statements & 3rd Key | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [C.5] WITNESS   ||
// ||   : For Everyday Builders: Launches `cpi-si`, checks startup health automatically, and returns clean exits.       : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps `func main()` as a one-line `ExecuteMain` delegate so startup calipers,    : || [C.5] INTERMED  ||
// ||   :   60-col spec cards, and POSIX exit codes stay 100% testable under `go test -race`.                           : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 `cmd_main` closing port publishing            : || [C.5] ENGINE    ||
// ||   :   `MainModuleID`, `MainSealed`, `MainFlightCard`, POSIX exit map & derived ALGO-02 V2 3rd key cleanly.        : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Exit 0; calipers, preflight & triad clear and `substrate` CLI finishes ok. : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Exit 0; healthy dry standby or usage display holds calmly at rest.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Exit 1; failing audit, corrupt JSON, or gate failure exits cleanly.        : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Exit 2; failed startup tripwire or invalid verb locks fail-closed.         : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Deuteronomy 31:13 (open:WEB) [C23.153[0++--]]                                            : || [C.5] THIRD_REF ||
// ||   :   "and that their children, who have not known, may hear, and learn to fear Yahweh your God, as long as       : || [C.5] THIRD_TXT ||
// ||   :   you live in the land where you go over the Jordan to possess it."                                           : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
