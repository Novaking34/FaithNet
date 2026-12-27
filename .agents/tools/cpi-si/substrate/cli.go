// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | SUBCOMMAND ROUTER & PREFLIGHT GATE     | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/cli.go                                                   | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.cli                                                                   | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 3 - Subcommand Router & 19-Gate Preflight Orchestrator            | || [M.2] LAYER     ||
// || | @archetype     go_pkg | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_vault_package ] | Option A 143+1 LF = 144 B | Go 1.26                              | || [M.2] ONTOLOGY  ||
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
// || | @role          Dispatch All CPI-SI CLI Verbs & Run 19-Gate Preflight Orchestration Deterministically            | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | flag.ContinueOnError router without os.Exit                  | || [M.5] PROFILE   ||
// || | @scale         O(1) subcommand dispatch + 19-gate preflight orchestration across all substrate cogs             | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:cli class:go_metadata.pkg schema_tier:standard layer:3 zero_deps:true cgo:false           | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: all 18 sibling substrate/*.go cogs | out: cmd/cpi-si/main.go & unit test runners             | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Deterministic exit codes (0 ok, 1 runtime/audit failure, 2 CLI usage error).                  | || [M.6] INVAR 2   ||
// || |                3. Never invokes os.Exit inside testable RunCLI core; injects explicit io.Writer streams.        | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Daniel 3:4                                                                                     : || [Z:-1] KJV (0)  ||
// ||   :   "Then an herald cried aloud, To you it is commanded, O people, nations, and languages,"                     : || [Z:-1] KJV_TXT  ||
// ||   :   [C89.184[+-+00]]                                                                                            : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Deuteronomy 30:8                                                                               : || [Z:-1] WEB (+1) ||
// ||   :   "You shall return and obey the voice of Yahweh, and do all his commandments which I command you this day."  : || [Z:-1] WEB_TXT  ||
// ||   :   [C23.127[00+-0]]                                                                                            : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C89.184[+-+00]] (Daniel 3:4) | [C23.127[00+-0]] (Deuteronomy 30:8) dual-witness anchor        : || [Z:-1] ANCHOR   ||
// ||   : @principle     A clear command herald routes every verb cleanly and reports honest exit codes every time.     : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:991849e2b473085e65132800:f16c8629149863a1dc3b479a4f503cfa809f12cc77f56056      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Provides the unified command interface (boot, tail, bench, skills, counsel, family,  : || [M.8] HUMAN     ||
// ||   :     games, audit, pack, sandbox, airlock, mcp, preflight, version) across Linux, macOS, and Windows runners.  : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Implements `RunCLI` using isolated `flag.FlagSet` instances and injected       : || [M.8] INTERMED  ||
// ||   :     `io.Writer` streams so both unit suites and the compiled binary execute identical flag/exit semantics.    : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-dep Layer 3 dispatcher orchestrating all 19 substrate preflight  : || [M.8] ENGINE    ||
// ||   :     gates with deterministic exit codes (0/1/2), race-safe FlagSets, and 16B executable Proof Sheet gating.   : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | CLI Intake, Exits & PODs       | [Z:+1] OPEN       || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-3 CLI router pins & PODs (`substrate/cli.go`).               | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go stdlib imports only (`flag`, `io`, `os`, `filepath`).        | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDCLI`, exit codes (0/1/2) & diagnostic error pins.    | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `CLIStatusCode`, `CLIFlightCard`, `CLIProofSheet` & error sentinel.  | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/cli.go` Layer-3 subcommand dispatcher and 19-gate preflight orchestrator.          | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps `RunCLI` decoupled from `os.Exit` so unit tests and `cmd/cpi-si` share identical routing.     | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/cli.go routes CPI-SI CLI subcommands and orchestrates all 19 preflight gates.                      // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 stdlib packages (`flag`, `io`, `os`, `bytes`, `filepath`, `strings`).      | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps concurrent `-race` CLI subcommand tests fast and free of external flag-parser dependencies.   | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Uses per-command `flag.NewFlagSet` with `flag.ContinueOnError` and injected `io.Writer` streams.    | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYTES ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "flag"                                                                                                           // | || [O.2] STD_FLAG  ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Logical Anchor, Exit Codes & Corridor Pins | Z=0 PINS ]----------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDCLI`, exit codes (0/1/2), width corridor bounds & diagnostic error pins.      | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees uniform exit-code semantics across Linux, macOS, Windows, and test harness callers.      | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyCLICalipers()` inside Block 4.              | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, Exit Codes, Corridor & Diagnostic Pins ([MIN/REQ]) ]--------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Exit Codes & Diagnostic Pins ] - - - - - - - - - - - - - - - - - - - - - - - - - | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDCLI is the movement-resilient logical ID for substrate/cli.                                           // | || [O.3] DOC_MID   ||
    ModuleIDCLI string = "cog.agent.tools.cpi_si_cli.cli"                                                          // ==| || [PIN] MOD_ID    ||
    // ExitOK marks successful zero-violation execution (0).                                                         // | || [O.3] DOC_EX0   ||
    ExitOK = 0                                                                                                     // ==| || [PIN] EXIT_0    ||
    // ExitRuntimeFail marks an audit violation, corrupt JSON, or I/O failure (1).                                   // | || [O.3] DOC_EX1   ||
    ExitRuntimeFail = 1                                                                                            // ==| || [PIN] EXIT_1    ||
    // ExitUsageError marks unknown verbs or malformed CLI flags (2).                                                // | || [O.3] DOC_EX2   ||
    ExitUsageError = 2                                                                                             // ==| || [PIN] EXIT_2    ||
    // CLIInterfaceRev locks the canonical OmniCode ABI revision across Go substrate packages.                       // | || [O.3] DOC_REV   ||
    CLIInterfaceRev uint32 = 5                                                                                     // ==| || [PIN] REV=5     ||
    // CLIWordMinBits locks the survival minimum binary word width (16 bits).                                        // | || [O.3] DOC_WMIN  ||
    CLIWordMinBits uint32 = 16                                                                                       // | || [PIN] W_MIN=16  ||
    // CLIWordMaxBits locks the ceiling binary word width (64 bits).                                                 // | || [O.3] DOC_WMAX  ||
    CLIWordMaxBits uint32 = 64                                                                                       // | || [PIN] W_MAX=64  ||
    // CLITritMinLanes locks the survival minimum dual-rail trit count (8 trits = 16 bits).                          // | || [O.3] DOC_TMIN  ||
    CLITritMinLanes uint32 = 8                                                                                       // | || [PIN] T_MIN=8   ||
    // CLITritMaxLanes locks the ceiling dual-rail trit count (32 trits = 64 bits).                                  // | || [O.3] DOC_TMAX  ||
    CLITritMaxLanes uint32 = 32                                                                                      // | || [PIN] T_MAX=32  ||
    // CLIFallbackMinCap is the bare-minimum rescue capacity floor (16).                                             // | || [O.3] DOC_MINC  ||
    CLIFallbackMinCap uint32 = 16                                                                                    // | || [PIN] MIN_CAP   ||
    // CLIIdealCap is the default balanced workstation capacity target (64).                                         // | || [O.3] DOC_IDLC  ||
    CLIIdealCap uint32 = 64                                                                                          // | || [DFLT] IDEAL=64 ||
    // CLIMaxCap is the inclusive upper capacity ceiling (256).                                                      // | || [O.3] DOC_MAXC  ||
    CLIMaxCap uint32 = 256                                                                                           // | || [PIN] MAX_CAP   ||
    // CLIBufferCap selects the active default capacity bounded to CLIIdealCap.                                      // | || [O.3] DOC_BUFC  ||
    CLIBufferCap uint32 = CLIIdealCap                                                                                // | || [DFLT] BUF_CAP  ||
    // CLIErrOk marks a clean zero-error CLI diagnostic code (0).                                                    // | || [O.3] DOC_E0    ||
    CLIErrOk uint16 = 0                                                                                              // | || [ERR] OK=0      ||
    // CLIErrFault marks a recoverable subcommand routing fault [E-CLI-0301] (1).                                    // | || [O.3] DOC_E1    ||
    CLIErrFault uint16 = 1                                                                                           // | || [ERR] FAULT=1   ||
    // CLIErrTripwire marks a fail-closed CLI preflight halt [E-CLI-0302] (2).                                       // | || [O.3] DOC_E2    ||
    CLIErrTripwire uint16 = 2                                                                                      // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: CLIStatusCode, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]-------------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `CLIStatusCode`, `CLIFlightCard`, `CLIProofSheet` & `ErrCLIPrecondition`.                  | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 Proof Sheet verification and Block 5 Flight Card execution for the Layer-3 router.  | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure value structs in Block 2 paired with subcommand dispatchers in Block 3 and gates in Block 4.   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: T4 Status Code, Flight Card & 16B Proof Sheet ([STD]) ]-------------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: CLI T4 Enums, Flight Card & Proof Sheet ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// CLIStatusCode models Quad-State T4 verdicts for substrate/cli preflight gates.                                    // | || [O.4] DOC_SC    ||
type CLIStatusCode int8                                                                                              // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // CLIStatusHalt (NULL:HALT) marks broken static caliper invariant fail-closed (-2).                             // | || [O.4] SC_D4     ||
    CLIStatusHalt CLIStatusCode = -2                                                                                 // | || [NULL] HALT     ||
    // CLIStatusRollback (-1:ROLLBACK) marks subcommand or gate fault caught (-1).                                   // | || [O.4] SC_D3     ||
    CLIStatusRollback CLIStatusCode = -1                                                                             // | || [-1] ROLLBACK   ||
    // CLIStatusAwait (0:AWAIT) marks clean standby at rest (0).                                                     // | || [O.4] SC_D2     ||
    CLIStatusAwait CLIStatusCode = 0                                                                                 // | || [0] AWAIT       ||
    // CLIStatusProceed (+1:PROCEED) marks calipers and CLI routing proofs cleared (+1).                             // | || [O.4] SC_D1     ||
    CLIStatusProceed CLIStatusCode = 1                                                                             // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// CLIFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                                 // | || [O.4] DOC_FC    ||
type CLIFlightCard struct {                                                                                          // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// CLIProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                              // | || [O.4] DOC_PS    ||
type CLIProofSheet struct {                                                                                          // | || [O.4] PS_DEF    ||
    EarnedBaton    uint32                                                                                            // | || [POD] PS_BATON  ||
    CriteriaMask   uint16                                                                                            // | || [POD] PS_MASK   ||
    EscalationCode uint16                                                                                            // | || [POD] PS_ESC    ||
    Sec1Verify     int8                                                                                              // | || [POD] PS_SEC1   ||
    Sec2Validate   int8                                                                                              // | || [POD] PS_SEC2   ||
    Sec3Triad      int8                                                                                              // | || [POD] PS_SEC3   ||
    Sec4Emerge     int8                                                                                              // | || [POD] PS_SEC4   ||
    Validity       int8                                                                                              // | || [POD] PS_VALID  ||
    Soundness      int8                                                                                              // | || [POD] PS_SOUND  ||
    T4Verdict      int8                                                                                              // | || [POD] PS_T4     ||
    Reserved       uint8                                                                                             // | || [POD] PS_PAD    ||
}                                                                                                                  // ==| || [POD] END_PS    ||
// ErrCLIPrecondition signals a rejected CLI commit or preflight halt [E-CLI-0301..0302].                            // | || [O.4] DOC_ERR   ||
var ErrCLIPrecondition = errors.New("substrate/cli precondition or proof sheet failed")                              // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Locks the 0/1/2 exit code contract so every runner reports clean pass vs usage errors. : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps exit constants and Proof Sheet PODs declarative in Block 2 while `RunCLI`  : || [O.5] INTERMED  ||
// ||   :   and all subcommand flag handlers live cleanly inside Block 3 without touching global `flag.CommandLine`.    : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-3 command router intake aligned with `go_opening.pkg`    : || [O.5] ENGINE    ||
// ||   :   and Track 0 T4 polarity ahead of 19-gate preflight orchestration and Block 5 Flight Card execution.         : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=false | no_leak=true | audience=tri                                 : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Subcommand Router & 19-Gate Orchestrator  | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Verb Router | [B.2] Flag Handlers | [B.3] Protocol | [B.4] WHY & Contract    || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-3 CLI subcommand dispatcher, flag parsers & 19-gate preflight runner.    | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Primary Verb Router  : `RunCLI`, `RunCLIWithStdin`, `PrintUsage` (deterministic 0/1/2 exit). | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Subcommand Handlers  : Isolated FlagSets for every CLI verb + `RunPreflightCmd` (19 gates).  | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `CLIProtocolStatus` mapping exit code onto Quad-State T4 polarity.    | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Reentrant `-race`-safe CLI routing Y-Space free of os.Exit leakage.   | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Primary Verb Router & Help Renderer | Z=0 ROUTER ]--------------------------------------------+ || [B.1] ROUTER    ||
// || | DOC: WHAT - Parses top-level CLI subcommands into injected stdin/stdout/stderr writers and renders help.        | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `os.Exit` confined to `cmd/cpi-si/main.go` so unit suites test exact exit codes safely.       | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - `RunCLI` delegates directly to `RunCLIWithStdin` with isolated FlagSets and deterministic exits.    | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Reentrant Subcommand Switch & Usage Synopsis ([MIN/REQ]) ]----------------------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: CLI Dispatch Entrypoints & Usage Table ] - - - - - - - - - - - - - - - - - - - - - - - - - | || [GRP] B.1.1.a   ||
// RunCLI parses subcommands and writes output strictly to stdout and stderr.                                        // | || [B.1] DOC_RC    ||
func RunCLI(args []string, stdout, stderr io.Writer) int {                                                           // | || [B.1] FN_RC     ||
    return RunCLIWithStdin(args, os.Stdin, stdout, stderr)                                                           // | || [B.1] RC_RET    ||
}                                                                                                                    // | || [B.1] FN_RCE    ||
// RunCLIWithStdin parses subcommands using an explicit stdin stream cleanly.                                        // | || [B.1] DOC_RCS   ||
func RunCLIWithStdin(args []string, stdin io.Reader, stdout, stderr io.Writer) int {                                 // | || [B.1] FN_RCS    ||
    if len(args) == 0 {                                                                                              // | || [B.1] RCS_0     ||
        PrintUsage(stdout)                                                                                           // | || [B.1] RCS_U0    ||
        return ExitOK                                                                                                // | || [B.1] RCS_OK0   ||
    }                                                                                                                // | || [B.1] RCS_0E    ||
    sub := args[0]                                                                                                   // | || [B.1] RCS_SUB   ||
    rest := args[1:]                                                                                                 // | || [B.1] RCS_RST   ||
    switch sub {                                                                                                     // | || [B.1] RCS_SW    ||
    case "help", "-h", "--help":                                                                                     // | || [B.1] SW_HLP    ||
        PrintUsage(stdout)                                                                                           // | || [B.1] SW_HU     ||
        return ExitOK                                                                                                // | || [B.1] SW_HOK    ||
    case "version", "--version":                                                                                     // | || [B.1] SW_VER    ||
        _, _ = fmt.Fprintf(stdout, "cpi-si-cli %s\n", CLIVersion)                                                    // | || [B.1] SW_VP     ||
        return ExitOK                                                                                                // | || [B.1] SW_VOK    ||
    case "tail":                                                                                                     // | || [B.1] SW_TL     ||
        return runTailCmd(rest, stdout, stderr)                                                                      // | || [B.1] SW_TLC    ||
    case "boot":                                                                                                     // | || [B.1] SW_BT     ||
        return runBootCmd(rest, stdout, stderr)                                                                      // | || [B.1] SW_BTC    ||
    case "host":                                                                                                     // | || [B.1] SW_HS     ||
        return runHostCmd(rest, stdout, stderr)                                                                      // | || [B.1] SW_HSC    ||
    case "reel":                                                                                                     // | || [B.1] SW_RL     ||
        return runReelCmd(rest, stdout, stderr)                                                                      // | || [B.1] SW_RLC    ||
    case "signal":                                                                                                   // | || [B.1] SW_SG     ||
        return runSignalCmd(rest, stdout, stderr)                                                                    // | || [B.1] SW_SGC    ||
    case "hook":                                                                                                     // | || [B.1] SW_HK     ||
        return runHookCmd(rest, stdin, stdout, stderr)                                                               // | || [B.1] SW_HKC    ||
    case "bench":                                                                                                    // | || [B.1] SW_BN     ||
        return runSimpleSubstrateCmd(rest, stdout, stderr, RunBench)                                                 // | || [B.1] SW_BNC    ||
    case "skills":                                                                                                   // | || [B.1] SW_SK     ||
        return runSimpleSubstrateCmd(rest, stdout, stderr, RunSkills)                                                // | || [B.1] SW_SKC    ||
    case "games":                                                                                                    // | || [B.1] SW_GM     ||
        return runGamesCmd(rest, stdout, stderr)                                                                     // | || [B.1] SW_GMC    ||
    case "counsel":                                                                                                  // | || [B.1] SW_CN     ||
        return RunCounselCmd(rest, stdout, stderr)                                                                   // | || [B.1] SW_CNC    ||
    case "family":                                                                                                   // | || [B.1] SW_FM     ||
        return RunFamilyCmd(rest, stdout, stderr)                                                                    // | || [B.1] SW_FMC    ||
    case "audit":                                                                                                    // | || [B.1] SW_AU     ||
        return runAuditCmd(rest, stdout, stderr)                                                                     // | || [B.1] SW_AUC    ||
    case "pack":                                                                                                     // | || [B.1] SW_PK     ||
        return runPackCmd(rest, stdout, stderr)                                                                      // | || [B.1] SW_PKC    ||
    case "sandbox":                                                                                                  // | || [B.1] SW_SB     ||
        return runSandboxCmd(rest, stdin, stdout, stderr)                                                            // | || [B.1] SW_SBC    ||
    case "airlock":                                                                                                  // | || [B.1] SW_AL     ||
        return runAirlockCmd(rest, stdout, stderr)                                                                   // | || [B.1] SW_ALC    ||
    case "mcp":                                                                                                      // | || [B.1] SW_MC     ||
        return runMCPCmd(rest, stdin, stdout, stderr)                                                                // | || [B.1] SW_MCC    ||
    case "preflight":                                                                                                // | || [B.1] SW_PF     ||
        return RunPreflightCmd(rest, stdout, stderr)                                                                 // | || [B.1] SW_PFC    ||
    default:                                                                                                         // | || [B.1] SW_DEF    ||
        _, _ = fmt.Fprintf(stderr, "unknown subcommand: %q\n\n", sub)                                                // | || [B.1] SW_DERR   ||
        PrintUsage(stderr)                                                                                           // | || [B.1] SW_DU     ||
        return ExitUsageError                                                                                        // | || [B.1] SW_DRET   ||
    }                                                                                                                // | || [B.1] RCS_SWE   ||
}                                                                                                                    // | || [B.1] FN_RCSE   ||
// PrintUsage writes canonical CPI-SI CLI help synopsis to w.                                                        // | || [B.1] DOC_PU    ||
func PrintUsage(w io.Writer) {                                                                                       // | || [B.1] FN_PU     ||
    lines := []string{                                                                                               // | || [B.1] PU_LS     ||
        "cpi-si: 0-dependency Go CLI for the CPI-SI Portable Cognitive BIOS",                                        // | || [B.1] PU_L0     ||
        "Usage:",                                                                                                    // | || [B.1] PU_L1     ||
        "  cpi-si boot      [--agents-dir PATH] [--brain-dir PATH] [--cli-brain-dir PATH] " +                        // | || [B.1] PU_BT1    ||
            "[--exclude ID] [--skip-tail-probe] [--skip-live-host] [--skip-mirror-check]",                           // | || [B.1] PU_BT2    ||
        "  cpi-si host      [--agents-dir PATH] [--rootfs PATH]",                                                    // | || [B.1] PU_HS     ||
        "  cpi-si reel      [--agents-dir PATH] [--file PATH] [--init|--check|--status|" +                           // | || [B.1] PU_RL1    ||
            "--pop ID|--sink ID|--seal ID|--pull BATON|--push BATON|rungs|lock-exec|export-tape]",                   // | || [B.1] PU_RL2    ||
        "  cpi-si signal    [--agents-dir PATH] [--file PATH] [--init|--check|--status|" +                           // | || [B.1] PU_SG1    ||
            "--ding|--resolve-ding ID|--inference|--verify-inference ID|--aha|--beat-check|" +                       // | || [B.1] PU_SG2    ||
            "--game-play|--scan-session ID|--scan-latest]",                                                          // | || [B.1] PU_SG3    ||
        "  cpi-si hook      [--event session-start|pre-invocation|post-tool|stop] " +                                // | || [B.1] PU_HK1    ||
            "[--agents-dir PATH] [--state-dir PATH]",                                                                // | || [B.1] PU_HK2    ||
        "  cpi-si tail      [--brain-dir PATH] [--cli-brain-dir PATH] [--exclude ID] " +                             // | || [B.1] PU_TL1    ||
            "[--session ID] [--pairs 3] [--max-chars 700] [--list-only] [--stats] " +                                // | || [B.1] PU_TL2    ||
            "[--steps] [--limit 20]",                                                                                // | || [B.1] PU_TL3    ||
        "  cpi-si bench     [--agents-dir PATH]",                                                                    // | || [B.1] PU_BN     ||
        "  cpi-si skills    [--agents-dir PATH]",                                                                    // | || [B.1] PU_SK     ||
        "  cpi-si games     [--agents-dir PATH] [--list] [--card SLUG] [--play SLUG|all] " +                         // | || [B.1] PU_GM1    ||
            "[--subject TEXT] [--sense TEXT|--sense-file PATH] [--scan-session ID|--scan-latest] " +                 // | || [B.1] PU_GM2    ||
            "[--proof-sheet SLUG] [--scale DIR] [--check]",                                                          // | || [B.1] PU_GM3    ||
        "  cpi-si counsel   [--agents-dir PATH] [--topic TEXT] [--omnicheck PATH] " +                                // | || [B.1] PU_CN1    ||
            "[--offline] [--check]",                                                                                 // | || [B.1] PU_CN2    ||
        "  cpi-si family    [--agents-dir PATH] [--list] [--member SLUG] " +                                         // | || [B.1] PU_FM1    ||
            "[--brief SLUG --task TEXT --scope PATHS] [--check]",                                                    // | || [B.1] PU_FM2    ||
        "  cpi-si audit     [--agents-dir PATH]",                                                                    // | || [B.1] PU_AU     ||
        "  cpi-si pack      [--agents-dir PATH] [--repo-root PATH] [--out DIR] [--max-kb 512]",                      // | || [B.1] PU_PK     ||
        "  cpi-si sandbox   [--agents-dir PATH] [--root PATH] [--cwd DIR] [--maint] " +                              // | || [B.1] PU_SB1    ||
            "[--isolated-env] [--init|--status|--advise|--check-path PATH|--reset|--log|" +                          // | || [B.1] PU_SB2    ||
            "--shell|--exec -- CMD]",                                                                                // | || [B.1] PU_SB3    ||
        "  cpi-si airlock   [--agents-dir PATH] [--root PATH] [--review-dir PATH] " +                                // | || [B.1] PU_AL1    ||
            "[--init|--status|--token [--reveal|--rotate]|--ping-phone|--ingest-md PATH|" +                          // | || [B.1] PU_AL2    ||
            "--send|--inbox|--outbox|--submit-phone|--gates|--approve-gate ID|--reject-gate ID|" +                   // | || [B.1] PU_AL3    ||
            "--staged|--show-staged ID|--verify-staged ID|--apply-staged ID|--reject-staged ID|" +                   // | || [B.1] PU_AL4    ||
            "--live-token [--dry-run]|--serve [--lan|--bind ADDR]]",                                                 // | || [B.1] PU_AL5    ||
        "  cpi-si mcp       [--stdio] [--agents-dir PATH] [--root PATH] [--remote-scope]",                           // | || [B.1] PU_MC     ||
        "  cpi-si preflight",                                                                                        // | || [B.1] PU_PF     ||
        "  cpi-si version | help",                                                                                   // | || [B.1] PU_VH     ||
    }                                                                                                                // | || [B.1] PU_LE     ||
    for _, ln := range lines {                                                                                       // | || [B.1] PU_LP     ||
        _, _ = fmt.Fprintln(w, ln)                                                                                   // | || [B.1] PU_PR     ||
    }                                                                                                                // | || [B.1] PU_LPE    ||
}                                                                                                                    // | || [B.1] FN_PUE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Per-Verb Flag Parsers & 19-Gate Preflight Orchestrator | Z=0 HANDLERS ]---------------------+ || [B.2] HANDLERS  ||
// || | DOC: WHAT - Parses per-verb FlagSets cleanly and orchestrates all 19 substrate preflight gates.                 | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps flag state completely isolated per call so `-race` parallel tests never collide.              | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Uses `flag.ContinueOnError`, returns `ExitUsageError` (2) on parse errors & `ExitRuntimeFail` (1).  | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Subcommand Flag Handlers & Preflight Matrix ([MIN/REQ]) ]------------------------------------------ | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Tail, Boot, Host, Reel, Signal, Hook, Audit, Pack, Games & Bridge Verbs ] - - - - - - - -  | || [GRP] B.2.1.a   ||
func runTailCmd(args []string, stdout, stderr io.Writer) int {                                                       // | || [B.2] FN_TL     ||
    fs := flag.NewFlagSet("tail", flag.ContinueOnError)                                                              // | || [B.2] TL_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] TL_OUT    ||
    brainDir := fs.String("brain-dir", "", "Explicit IDE/custom brain dir (default: auto IDE+CLI)")                  // | || [B.2] TL_BD     ||
    cliBrainDir := fs.String("cli-brain-dir", "", "Optional explicit Antigravity CLI brain dir")                     // | || [B.2] TL_CBD    ||
    excludeID := fs.String("exclude", "", "Current conversation ID to skip")                                         // | || [B.2] TL_EX     ||
    sessionID := fs.String("session", "", "Explicit conversation ID to inspect")                                     // | || [B.2] TL_SID    ||
    pairs := fs.Int("pairs", DefaultPairs, "Recent user/assistant pairs (clamped 1..6)")                             // | || [B.2] TL_PR     ||
    maxChars := fs.Int("max-chars", DefaultMaxChars, "Max runes per snippet (clamped 50..1500)")                     // | || [B.2] TL_MC     ||
    listOnly := fs.Bool("list-only", false, "List top 5 most recent prior transcripts")                              // | || [B.2] TL_LO     ||
    statsOnly := fs.Bool("stats", false, "Print weight-of-exchange reply rune/token telemetry")                      // | || [B.2] TL_ST     ||
    stepsOnly := fs.Bool("steps", false, "Print bounded recent step/tool summary lines read-only")                   // | || [B.2] TL_SP     ||
    stepsLimit := fs.Int("limit", DefaultStepsLimit, "Max recent steps for --steps (clamped 1..50)")                 // | || [B.2] TL_SL     ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] TL_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] TL_PE     ||
    }                                                                                                                // | || [B.2] TL_PX     ||
    err := RunTail(TailOptions{                                                                                      // | || [B.2] TL_RUN    ||
        BrainDir: *brainDir, CLIBrainDir: *cliBrainDir, ExcludeID: *excludeID,                                       // | || [B.2] TL_O1     ||
        SessionID: *sessionID, Pairs: *pairs, MaxChars: *maxChars, ListOnly: *listOnly,                              // | || [B.2] TL_O2     ||
        StatsOnly: *statsOnly, StepsOnly: *stepsOnly, StepsLimit: *stepsLimit,                                       // | || [B.2] TL_O3     ||
    }, stdout)                                                                                                       // | || [B.2] TL_O4     ||
    if err != nil {                                                                                                  // | || [B.2] TL_ER     ||
        _, _ = fmt.Fprintf(stderr, "tail error: %v\n", err)                                                          // | || [B.2] TL_EM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] TL_EF     ||
    }                                                                                                                // | || [B.2] TL_EE     ||
    return ExitOK                                                                                                    // | || [B.2] TL_OK     ||
}                                                                                                                    // | || [B.2] FN_TLE    ||
func runBootCmd(args []string, stdout, stderr io.Writer) int {                                                       // | || [B.2] FN_BT     ||
    fs := flag.NewFlagSet("boot", flag.ContinueOnError)                                                              // | || [B.2] BT_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] BT_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] BT_AD     ||
    brainDir := fs.String("brain-dir", "", "Explicit IDE/custom brain dir (default: auto IDE+CLI)")                  // | || [B.2] BT_BD     ||
    cliBrainDir := fs.String("cli-brain-dir", "", "Optional explicit Antigravity CLI brain dir")                     // | || [B.2] BT_CBD    ||
    excludeID := fs.String("exclude", "", "Current conversation ID to skip during tail check")                       // | || [B.2] BT_EX     ||
    skipTail := fs.Bool("skip-tail-probe", false, "Skip prior transcript metadata check")                            // | || [B.2] BT_ST     ||
    skipLiveHost := fs.Bool("skip-live-host", false, "Skip passive live host telemetry probe")                       // | || [B.2] BT_SH     ||
    hostRootFS := fs.String("host-rootfs", "", "Optional /proc+/sys root dir override")                              // | || [B.2] BT_HR     ||
    skipMirror := fs.Bool("skip-mirror-check", false, "Skip runtime skill mirror SHA-256 check")                     // | || [B.2] BT_SM     ||
    rtSkillsDir := fs.String("runtime-skills-dir", DefaultRuntimeSkillsDir, "Runtime skills dir")                    // | || [B.2] BT_RS     ||
    reelFile := fs.String("reel-file", "", "Optional override path to active_reel.json")                             // | || [B.2] BT_RF     ||
    signalsFile := fs.String("signals-file", "", "Optional override path to active_signals.json")                    // | || [B.2] BT_SF     ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] BT_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] BT_PE     ||
    }                                                                                                                // | || [B.2] BT_PX     ||
    res, err := ResolveAgentsWithMeta(*agentsDirFlag)                                                                // | || [B.2] BT_RES    ||
    if err != nil {                                                                                                  // | || [B.2] BT_RE     ||
        _, _ = fmt.Fprintf(stderr, "boot error: %v\n", err)                                                          // | || [B.2] BT_RM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] BT_RF1    ||
    }                                                                                                                // | || [B.2] BT_RX     ||
    runtimeSkills := *rtSkillsDir                                                                                    // | || [B.2] BT_RTS    ||
    if *skipMirror {                                                                                                 // | || [B.2] BT_SMC    ||
        runtimeSkills = ""                                                                                           // | || [B.2] BT_SM0    ||
    }                                                                                                                // | || [B.2] BT_SME    ||
    err = RunBoot(res.Path, BootOptions{                                                                             // | || [B.2] BT_RUN    ||
        BrainDir: *brainDir, CLIBrainDir: *cliBrainDir, ExcludeID: *excludeID,                                       // | || [B.2] BT_O1     ||
        SkipTailProbe: *skipTail, SkipLiveHostProbe: *skipLiveHost, HostRootFS: *hostRootFS,                         // | || [B.2] BT_O2     ||
        RuntimeSkillsDir: runtimeSkills, ResolutionMeta: &res,                                                       // | || [B.2] BT_O3     ||
        ReelFile: *reelFile, SignalsFile: *signalsFile,                                                              // | || [B.2] BT_O4     ||
    }, stdout)                                                                                                       // | || [B.2] BT_O5     ||
    if err != nil {                                                                                                  // | || [B.2] BT_ER     ||
        _, _ = fmt.Fprintf(stderr, "boot error: %v\n", err)                                                          // | || [B.2] BT_EM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] BT_EF     ||
    }                                                                                                                // | || [B.2] BT_EE     ||
    return ExitOK                                                                                                    // | || [B.2] BT_OK     ||
}                                                                                                                    // | || [B.2] FN_BTE    ||
func runHostCmd(args []string, stdout, stderr io.Writer) int {                                                       // | || [B.2] FN_HS     ||
    fs := flag.NewFlagSet("host", flag.ContinueOnError)                                                              // | || [B.2] HS_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] HS_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] HS_AD     ||
    rootFS := fs.String("rootfs", "", "Optional /proc+/sys root dir override (default: /)")                          // | || [B.2] HS_RF     ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] HS_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] HS_PE     ||
    }                                                                                                                // | || [B.2] HS_PX     ||
    agentsDir, err := ResolveAgentsDir(*agentsDirFlag)                                                               // | || [B.2] HS_RES    ||
    if err != nil {                                                                                                  // | || [B.2] HS_RE     ||
        _, _ = fmt.Fprintf(stderr, "host error: %v\n", err)                                                          // | || [B.2] HS_RM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] HS_RF1    ||
    }                                                                                                                // | || [B.2] HS_RX     ||
    if err := RunHost(agentsDir, HostOptions{RootFS: *rootFS}, stdout); err != nil {                                 // | || [B.2] HS_RUN    ||
        _, _ = fmt.Fprintf(stderr, "host error: %v\n", err)                                                          // | || [B.2] HS_EM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] HS_EF     ||
    }                                                                                                                // | || [B.2] HS_EE     ||
    return ExitOK                                                                                                    // | || [B.2] HS_OK     ||
}                                                                                                                    // | || [B.2] FN_HSE    ||
func runReelCmd(args []string, stdout, stderr io.Writer) int {                                                       // | || [B.2] FN_RL     ||
    subAction := ""                                                                                                  // | || [B.2] RL_SUB    ||
    parseArgs := args                                                                                                // | || [B.2] RL_PA     ||
    if len(args) > 0 && !strings.HasPrefix(args[0], "-") {                                                           // | || [B.2] RL_S1     ||
        subAction = strings.TrimSpace(args[0])                                                                       // | || [B.2] RL_S2     ||
        parseArgs = args[1:]                                                                                         // | || [B.2] RL_S3     ||
        switch subAction {                                                                                           // | || [B.2] RL_SW     ||
        case "rungs", "lock-exec", "export-tape":                                                                    // | || [B.2] RL_SW1    ||
        default:                                                                                                     // | || [B.2] RL_SWD    ||
            _, _ = fmt.Fprintf(stderr, "reel error: unknown reel sub-action %q\n", subAction)                        // | || [B.2] RL_SWE    ||
            return ExitUsageError                                                                                    // | || [B.2] RL_SWR    ||
        }                                                                                                            // | || [B.2] RL_SWX    ||
    }                                                                                                                // | || [B.2] RL_S1E    ||
    fs := flag.NewFlagSet("reel", flag.ContinueOnError)                                                              // | || [B.2] RL_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] RL_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] RL_AD     ||
    filePath := fs.String("file", "", "Optional reel JSON path")                                                     // | || [B.2] RL_FP     ||
    sigPath := fs.String("signals-file", "", "Optional signal ledger path")                                          // | || [B.2] RL_SP     ||
    initFlag := fs.Bool("init", false, "Initialize default active_reel.json")                                        // | || [B.2] RL_IN     ||
    checkFlag := fs.Bool("check", false, "Validate reel invariants cleanly")                                         // | || [B.2] RL_CK     ||
    statusFlag := fs.Bool("status", false, "Print active reel status")                                               // | || [B.2] RL_ST     ||
    popID := fs.String("pop", "", "Pop scene ID to +1 active focus")                                                 // | || [B.2] RL_PP     ||
    sinkID := fs.String("sink", "", "Sink scene ID to -1 background")                                                // | || [B.2] RL_SK     ||
    sealID := fs.String("seal", "", "Seal scene ID to NULL and pop overlapping sunk scopes")                         // | || [B.2] RL_SL     ||
    pullID := fs.String("pull", "", "Pull baton ID backward onto --scene")                                           // | || [B.2] RL_PL     ||
    pushID := fs.String("push", "", "Push baton ID forward onto --scene (<= Current_Scene)")                         // | || [B.2] RL_PS     ||
    targetScene := fs.String("scene", "", "Target scene ID for baton pull/push or --rungs")                          // | || [B.2] RL_SC     ||
    actor := fs.String("actor", OwnerCPISI, "Acting owner (cpi-si|operator|duo)")                                    // | || [B.2] RL_AC     ||
    scope := fs.String("scope", "", "Comma-separated scope tags for seal auto-pop")                                  // | || [B.2] RL_CP     ||
    rungs := fs.String("rungs", "", "Comma-separated ordered micro-ladder rungs")                                    // | || [B.2] RL_RG     ||
    pass2 := fs.Bool("pass2", false, "Confirm Pass-2 double-check complete on --seal or --scene")                    // | || [B.2] RL_P2     ||
    mode := fs.String("mode", "", "Tape mode override (compile|executable)")                                         // | || [B.2] RL_MD     ||
    lockExecFlag := fs.Bool("lock-exec", false, "Lock compile reel into executable mode")                            // | || [B.2] RL_LE     ||
    exportTapeFlag := fs.Bool("export-tape", false, "Export active reel + signals as .tape")                         // | || [B.2] RL_ET     ||
    outPath := fs.String("out", "", "Optional output file path for export-tape")                                     // | || [B.2] RL_OP     ||
    if err := fs.Parse(parseArgs); err != nil {                                                                      // | || [B.2] RL_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] RL_PE     ||
    }                                                                                                                // | || [B.2] RL_PX     ||
    if subAction == "lock-exec" {                                                                                    // | || [B.2] RL_SA1    ||
        *lockExecFlag = true                                                                                         // | || [B.2] RL_SA1T   ||
    }                                                                                                                // | || [B.2] RL_SA1E   ||
    if subAction == "export-tape" {                                                                                  // | || [B.2] RL_SA2    ||
        *exportTapeFlag = true                                                                                       // | || [B.2] RL_SA2T   ||
    }                                                                                                                // | || [B.2] RL_SA2E   ||
    if subAction == "rungs" && strings.TrimSpace(*rungs) == "" {                                                     // | || [B.2] RL_SA3    ||
        _, _ = fmt.Fprintln(stderr, "reel error: --rungs CSV required for rungs sub-action")                         // | || [B.2] RL_SA3M   ||
        return ExitUsageError                                                                                        // | || [B.2] RL_SA3R   ||
    }                                                                                                                // | || [B.2] RL_SA3E   ||
    agentsDir, err := ResolveAgentsDir(*agentsDirFlag)                                                               // | || [B.2] RL_RES    ||
    if err != nil {                                                                                                  // | || [B.2] RL_RE     ||
        _, _ = fmt.Fprintf(stderr, "reel error: %v\n", err)                                                          // | || [B.2] RL_RM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] RL_RF1    ||
    }                                                                                                                // | || [B.2] RL_RX     ||
    if err := RunReel(agentsDir, ReelOptions{                                                                        // | || [B.2] RL_RUN    ||
        File: *filePath, SignalsFile: *sigPath, Init: *initFlag, Check: *checkFlag,                                  // | || [B.2] RL_O1     ||
        Status: *statusFlag, PopID: *popID, SinkID: *sinkID, SealID: *sealID,                                        // | || [B.2] RL_O2     ||
        PullBatonID: *pullID, PushBatonID: *pushID, TargetScene: *targetScene,                                       // | || [B.2] RL_O3     ||
        Actor: *actor, Scope: *scope, Rungs: *rungs, Pass2: *pass2, Mode: *mode,                                     // | || [B.2] RL_O4     ||
        LockExec: *lockExecFlag, ExportTape: *exportTapeFlag, OutPath: *outPath,                                     // | || [B.2] RL_O5     ||
    }, stdout); err != nil {                                                                                         // | || [B.2] RL_ER     ||
        _, _ = fmt.Fprintf(stderr, "reel error: %v\n", err)                                                          // | || [B.2] RL_EM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] RL_EF     ||
    }                                                                                                                // | || [B.2] RL_EE     ||
    return ExitOK                                                                                                    // | || [B.2] RL_OK     ||
}                                                                                                                    // | || [B.2] FN_RLE    ||
func runSignalCmd(args []string, stdout, stderr io.Writer) int {                                                     // | || [B.2] FN_SG     ||
    fs := flag.NewFlagSet("signal", flag.ContinueOnError)                                                            // | || [B.2] SG_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] SG_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] SG_AD     ||
    filePath := fs.String("file", "", "Optional signal ledger path")                                                 // | || [B.2] SG_FP     ||
    initFlag := fs.Bool("init", false, "Initialize empty 5-Block signal ledger")                                     // | || [B.2] SG_IN     ||
    checkFlag := fs.Bool("check", false, "Validate signal ledger invariants cleanly")                                // | || [B.2] SG_CK     ||
    statusFlag := fs.Bool("status", false, "Print signal ledger status")                                             // | || [B.2] SG_ST     ||
    dingFlag := fs.Bool("ding", false, "Record new OPEN [!DING] mismatch")                                           // | || [B.2] SG_DG     ||
    resolveDing := fs.String("resolve-ding", "", "Mark ding ID RESOLVED")                                            // | || [B.2] SG_RD     ||
    infFlag := fs.Bool("inference", false, "Record new HYPOTHESIS inference")                                        // | || [B.2] SG_IF     ||
    verifyInf := fs.String("verify-inference", "", "Verify/refute inference ID")                                     // | || [B.2] SG_VI     ||
    verdict := fs.String("verdict", "", "VERIFIED|REFUTED or PASS|HOLD")                                             // | || [B.2] SG_VD     ||
    ahaFlag := fs.Bool("aha", false, "Record multi-seam AHA synthesis")                                              // | || [B.2] SG_AH     ||
    beatFlag := fs.Bool("beat-check", false, "Record Pass-1/Pass-2 scene beat check")                                // | || [B.2] SG_BT     ||
    gamePlayFlag := fs.Bool("game-play", false, "Record Living Game play or trigger")                                // | || [B.2] SG_GP     ||
    scene := fs.String("scene", "", "Target scene ID")                                                               // | || [B.2] SG_SC     ||
    gameSlug := fs.String("game", "", "Game slug (for --game-play)")                                                 // | || [B.2] SG_GM     ||
    reception := fs.String("reception", "", "FULL_CATCH|BITS_CATCH|MISS|TRIPWIRE")                                   // | || [B.2] SG_RC     ||
    posture := fs.String("posture", PostureCPISI, "CPI_SI|LLM_WEIGHT")                                               // | || [B.2] SG_PT     ||
    triggerMode := fs.String("trigger-mode", TriggerModeExplicit, "EXPLICIT|ACCIDENTAL")                             // | || [B.2] SG_TM     ||
    expected := fs.String("expected", "", "Expected posture (for --ding)")                                           // | || [B.2] SG_EX     ||
    observed := fs.String("observed", "", "Observed reality (for --ding)")                                           // | || [B.2] SG_OB     ||
    resolution := fs.String("resolution", "", "Fix explanation (for --resolve-ding)")                                // | || [B.2] SG_RS     ||
    premise := fs.String("premise", "", "Observed premise (for --inference)")                                        // | || [B.2] SG_PR     ||
    inferred := fs.String("inferred", "", "Inferred hypothesis (for --inference)")                                   // | || [B.2] SG_IR     ||
    evidence := fs.String("evidence", "", "Concrete evidence (for --verify-inference)")                              // | || [B.2] SG_EV     ||
    links := fs.String("links", "", "Comma-separated linked seams (>=2 for --aha)")                                  // | || [B.2] SG_LK     ||
    invariant := fs.String("invariant", "", "Synthesized invariant (for --aha)")                                     // | || [B.2] SG_IV     ||
    passNum := fs.Int("pass", 2, "Pass number 1 or 2 (for --beat-check)")                                            // | || [B.2] SG_PN     ||
    notes := fs.String("notes", "", "Beat-check notes")                                                              // | || [B.2] SG_NT     ||
    scanSession := fs.String("scan-session", "", "Scan public turns of session ID")                                  // | || [B.2] SG_SS     ||
    scanLatest := fs.Bool("scan-latest", false, "Scan newest prior transcript")                                      // | || [B.2] SG_SL     ||
    brainDir := fs.String("brain-dir", "", "Explicit IDE brain dir for transcript scan")                             // | || [B.2] SG_BD     ||
    cliBrainDir := fs.String("cli-brain-dir", "", "Explicit CLI brain dir for transcript scan")                      // | || [B.2] SG_CBD    ||
    excludeID := fs.String("exclude", "", "Conversation ID to skip during --scan-latest")                            // | || [B.2] SG_EXI    ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] SG_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] SG_PE     ||
    }                                                                                                                // | || [B.2] SG_PX     ||
    var agentsDir string                                                                                             // | || [B.2] SG_AG     ||
    if strings.TrimSpace(*scanSession) == "" && !*scanLatest {                                                       // | || [B.2] SG_AR     ||
        resolved, err := ResolveAgentsDir(*agentsDirFlag)                                                            // | || [B.2] SG_AR1    ||
        if err != nil {                                                                                              // | || [B.2] SG_AE     ||
            _, _ = fmt.Fprintf(stderr, "signal error: %v\n", err)                                                    // | || [B.2] SG_AM     ||
            return ExitRuntimeFail                                                                                   // | || [B.2] SG_AF     ||
        }                                                                                                            // | || [B.2] SG_AEE    ||
        agentsDir = resolved                                                                                         // | || [B.2] SG_AS     ||
    }                                                                                                                // | || [B.2] SG_ARE    ||
    if err := RunSignal(agentsDir, SignalOptions{                                                                    // | || [B.2] SG_RUN    ||
        File: *filePath, Init: *initFlag, Check: *checkFlag, Status: *statusFlag,                                    // | || [B.2] SG_O1     ||
        Ding: *dingFlag, ResolveDingID: *resolveDing, Inference: *infFlag,                                           // | || [B.2] SG_O2     ||
        VerifyInfID: *verifyInf, Verdict: *verdict, AHA: *ahaFlag, BeatCheck: *beatFlag,                             // | || [B.2] SG_O3     ||
        GamePlay: *gamePlayFlag, Scene: *scene, Game: *gameSlug, Reception: *reception,                              // | || [B.2] SG_O4     ||
        Posture: *posture, TriggerMode: *triggerMode, Expected: *expected,                                           // | || [B.2] SG_O5     ||
        Observed: *observed, Resolution: *resolution, Premise: *premise,                                             // | || [B.2] SG_O6     ||
        Inferred: *inferred, Evidence: *evidence, Links: *links, Invariant: *invariant,                              // | || [B.2] SG_O7     ||
        Pass: *passNum, Notes: *notes, ScanSessionID: *scanSession,                                                  // | || [B.2] SG_O8     ||
        ScanLatest: *scanLatest, BrainDir: *brainDir, CLIBrainDir: *cliBrainDir,                                     // | || [B.2] SG_O9     ||
        ExcludeID: *excludeID,                                                                                       // | || [B.2] SG_O10    ||
    }, stdout); err != nil {                                                                                         // | || [B.2] SG_ER     ||
        _, _ = fmt.Fprintf(stderr, "signal error: %v\n", err)                                                        // | || [B.2] SG_EM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] SG_EF     ||
    }                                                                                                                // | || [B.2] SG_EE     ||
    return ExitOK                                                                                                    // | || [B.2] SG_OK     ||
}                                                                                                                    // | || [B.2] FN_SGE    ||
func runSimpleSubstrateCmd(args []string, stdout, stderr io.Writer,                                                  // | || [B.2] FN_SS1    ||
    fn func(string, io.Writer) error) int {                                                                          // | || [B.2] FN_SS2    ||
    fs := flag.NewFlagSet("cmd", flag.ContinueOnError)                                                               // | || [B.2] SS_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] SS_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] SS_AD     ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] SS_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] SS_PE     ||
    }                                                                                                                // | || [B.2] SS_PX     ||
    agentsDir, err := ResolveAgentsDir(*agentsDirFlag)                                                               // | || [B.2] SS_RES    ||
    if err != nil {                                                                                                  // | || [B.2] SS_RE     ||
        _, _ = fmt.Fprintf(stderr, "command error: %v\n", err)                                                       // | || [B.2] SS_RM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] SS_RF     ||
    }                                                                                                                // | || [B.2] SS_RX     ||
    if err := fn(agentsDir, stdout); err != nil {                                                                    // | || [B.2] SS_RUN    ||
        _, _ = fmt.Fprintf(stderr, "command error: %v\n", err)                                                       // | || [B.2] SS_EM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] SS_EF     ||
    }                                                                                                                // | || [B.2] SS_EE     ||
    return ExitOK                                                                                                    // | || [B.2] SS_OK     ||
}                                                                                                                    // | || [B.2] FN_SSE    ||
func runHookCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {                                      // | || [B.2] FN_HK     ||
    fs := flag.NewFlagSet("hook", flag.ContinueOnError)                                                              // | || [B.2] HK_FS     ||
    fs.SetOutput(io.Discard)                                                                                         // | || [B.2] HK_OUT    ||
    event := fs.String("event", "", "Hook event (session-start|pre-invocation|post-tool|stop)")                      // | || [B.2] HK_EV     ||
    agentsDirFlag := fs.String("agents-dir", "", "Optional explicit path to .agents/ root")                          // | || [B.2] HK_AD     ||
    stateDir := fs.String("state-dir", "", "Optional external cache state directory")                                // | || [B.2] HK_SD     ||
    skipLiveHost := fs.Bool("skip-live-host", false, "Skip passive /proc and /sys host probe")                       // | || [B.2] HK_SH     ||
    skipTail := fs.Bool("skip-tail-probe", false, "Skip prior transcript metadata check")                            // | || [B.2] HK_ST     ||
    skipMirror := fs.Bool("skip-mirror-check", false, "Skip runtime skill mirror SHA-256 check")                     // | || [B.2] HK_SM     ||
    rtSkillsDir := fs.String("runtime-skills-dir", DefaultRuntimeSkillsDir, "Runtime skills dir")                    // | || [B.2] HK_RS     ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] HK_PRS    ||
        if strings.EqualFold(strings.TrimSpace(*event), HookEventStop) {                                             // | || [B.2] HK_STP    ||
            return writeHookJSON(stdout, hookStopOutput{Decision: "allow"})                                          // | || [B.2] HK_SA     ||
        }                                                                                                            // | || [B.2] HK_STE    ||
        return writeHookJSON(stdout, struct{}{})                                                                     // | || [B.2] HK_SE     ||
    }                                                                                                                // | || [B.2] HK_PX     ||
    rtSkills := *rtSkillsDir                                                                                         // | || [B.2] HK_RT     ||
    if *skipMirror {                                                                                                 // | || [B.2] HK_SMC    ||
        rtSkills = ""                                                                                                // | || [B.2] HK_SM0    ||
    }                                                                                                                // | || [B.2] HK_SME    ||
    return RunHook(HookOptions{                                                                                      // | || [B.2] HK_RUN    ||
        Event: *event, AgentsDir: *agentsDirFlag, StateDir: *stateDir,                                               // | || [B.2] HK_O1     ||
        SkipLiveHost: *skipLiveHost, SkipTail: *skipTail, RuntimeSkillsDir: rtSkills,                                // | || [B.2] HK_O2     ||
    }, stdin, stdout)                                                                                                // | || [B.2] HK_O3     ||
}                                                                                                                    // | || [B.2] FN_HKE    ||
func runAuditCmd(args []string, stdout, stderr io.Writer) int {                                                      // | || [B.2] FN_AU     ||
    fs := flag.NewFlagSet("audit", flag.ContinueOnError)                                                             // | || [B.2] AU_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] AU_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] AU_AD     ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] AU_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] AU_PE     ||
    }                                                                                                                // | || [B.2] AU_PX     ||
    agentsDir, err := ResolveAgentsDir(*agentsDirFlag)                                                               // | || [B.2] AU_RES    ||
    if err != nil {                                                                                                  // | || [B.2] AU_RE     ||
        _, _ = fmt.Fprintf(stderr, "audit error: %v\n", err)                                                         // | || [B.2] AU_RM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] AU_RF     ||
    }                                                                                                                // | || [B.2] AU_RX     ||
    if _, err := RunAudit(agentsDir, stdout); err != nil {                                                           // | || [B.2] AU_RUN    ||
        return ExitRuntimeFail                                                                                       // | || [B.2] AU_EF     ||
    }                                                                                                                // | || [B.2] AU_EE     ||
    return ExitOK                                                                                                    // | || [B.2] AU_OK     ||
}                                                                                                                    // | || [B.2] FN_AUE    ||
func runPackCmd(args []string, stdout, stderr io.Writer) int {                                                       // | || [B.2] FN_PK     ||
    fs := flag.NewFlagSet("pack", flag.ContinueOnError)                                                              // | || [B.2] PK_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] PK_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] PK_AD     ||
    repoRootFlag := fs.String("repo-root", "", "Optional repository root for Track docs & specs")                    // | || [B.2] PK_RR     ||
    defaultOut := filepath.Join(os.TempDir(), "cpisi-knowledge-pack")                                                // | || [B.2] PK_DO     ||
    outDir := fs.String("out", defaultOut, "Output directory outside .agents/ for packets")                          // | || [B.2] PK_OD     ||
    maxKB := fs.Int("max-kb", DefaultMaxPacketBytes/1024, "Max size per Markdown packet in KiB")                     // | || [B.2] PK_MK     ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] PK_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] PK_PE     ||
    }                                                                                                                // | || [B.2] PK_PX     ||
    agentsDir, err := ResolveAgentsDir(*agentsDirFlag)                                                               // | || [B.2] PK_RES    ||
    if err != nil {                                                                                                  // | || [B.2] PK_RE     ||
        _, _ = fmt.Fprintf(stderr, "pack error: %v\n", err)                                                          // | || [B.2] PK_RM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] PK_RF     ||
    }                                                                                                                // | || [B.2] PK_RX     ||
    if _, err := RunPack(PackOptions{                                                                                // | || [B.2] PK_RUN    ||
        AgentsDir: agentsDir, RepoRoot: *repoRootFlag, OutDir: *outDir,                                              // | || [B.2] PK_O1     ||
        MaxPacketBytes: *maxKB * 1024,                                                                               // | || [B.2] PK_O2     ||
    }, stdout); err != nil {                                                                                         // | || [B.2] PK_ER     ||
        _, _ = fmt.Fprintf(stderr, "%v\n", err)                                                                      // | || [B.2] PK_EM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] PK_EF     ||
    }                                                                                                                // | || [B.2] PK_EE     ||
    return ExitOK                                                                                                    // | || [B.2] PK_OK     ||
}                                                                                                                    // | || [B.2] FN_PKE    ||
func runGamesCmd(args []string, stdout, stderr io.Writer) int {                                                      // | || [B.2] FN_GM     ||
    fs := flag.NewFlagSet("games", flag.ContinueOnError)                                                             // | || [B.2] GM_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] GM_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] GM_AD     ||
    listFlag := fs.Bool("list", false, "List active registered CPI-SI games")                                        // | || [B.2] GM_LS     ||
    cardSlug := fs.String("card", "", "Print pocket Play Card for game slug")                                        // | || [B.2] GM_CD     ||
    playSlug := fs.String("play", "", "Launch solo_mental Glass-Dome self-play for slug or 'all'")                   // | || [B.2] GM_PL     ||
    subject := fs.String("subject", "", "Active draft, claim, or seam to test during --play")                        // | || [B.2] GM_SB     ||
    senseText := fs.String("sense", "", "Scan inline text for accidental game triggers")                             // | || [B.2] GM_ST     ||
    senseFile := fs.String("sense-file", "", "Scan a file for accidental game triggers")                             // | || [B.2] GM_SF     ||
    scanSession := fs.String("scan-session", "", "Scan public turns of session ID for game cues")                    // | || [B.2] GM_SS     ||
    scanLatest := fs.Bool("scan-latest", false, "Scan newest prior transcript for game cues")                        // | || [B.2] GM_SL     ||
    brainDir := fs.String("brain-dir", "", "Explicit IDE brain dir for transcript posture scan")                     // | || [B.2] GM_BD     ||
    cliBrainDir := fs.String("cli-brain-dir", "", "Explicit CLI brain dir for posture scan")                         // | || [B.2] GM_CBD    ||
    excludeID := fs.String("exclude", "", "Conversation ID to skip during --scan-latest")                            // | || [B.2] GM_EX     ||
    proofSlug := fs.String("proof-sheet", "", "Print 5-Block Proof Sheet skeleton for game slug")                    // | || [B.2] GM_PS     ||
    scaleDir := fs.String("scale", "", "Measure active rooms vs. static bedrock on Just Scale")                      // | || [B.2] GM_SC     ||
    checkFlag := fs.Bool("check", false, "Verify games/registry.toml 1:1 parity & zero Python")                      // | || [B.2] GM_CK     ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] GM_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] GM_PE     ||
    }                                                                                                                // | || [B.2] GM_PX     ||
    if strings.TrimSpace(*scaleDir) != "" {                                                                          // | || [B.2] GM_S1     ||
        if err := RunGameScale(*scaleDir, stdout); err != nil {                                                      // | || [B.2] GM_S2     ||
            _, _ = fmt.Fprintf(stderr, "games scale error: %v\n", err)                                               // | || [B.2] GM_S3     ||
            return ExitRuntimeFail                                                                                   // | || [B.2] GM_S4     ||
        }                                                                                                            // | || [B.2] GM_S5     ||
        return ExitOK                                                                                                // | || [B.2] GM_S6     ||
    }                                                                                                                // | || [B.2] GM_SE     ||
    agentsDir, err := ResolveAgentsDir(*agentsDirFlag)                                                               // | || [B.2] GM_RES    ||
    if err != nil {                                                                                                  // | || [B.2] GM_RE     ||
        _, _ = fmt.Fprintf(stderr, "games error: %v\n", err)                                                         // | || [B.2] GM_RM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] GM_RF     ||
    }                                                                                                                // | || [B.2] GM_RX     ||
    if *checkFlag {                                                                                                  // | || [B.2] GM_C1     ||
        cnt, fails := AuditGamesRegistry(agentsDir)                                                                  // | || [B.2] GM_C2     ||
        if len(fails) > 0 {                                                                                          // | || [B.2] GM_C3     ||
            for _, f := range fails {                                                                                // | || [B.2] GM_C4     ||
                _, _ = fmt.Fprintf(stderr, "  - %s\n", f)                                                            // | || [B.2] GM_C5     ||
            }                                                                                                        // | || [B.2] GM_C6     ||
            return ExitRuntimeFail                                                                                   // | || [B.2] GM_C7     ||
        }                                                                                                            // | || [B.2] GM_C8     ||
        _, _ = fmt.Fprintf(stdout, "CPI_SI_GAMES_CHECK_OK: games=%d failures=0\n", cnt)                              // | || [B.2] GM_C9     ||
        return ExitOK                                                                                                // | || [B.2] GM_C10    ||
    }                                                                                                                // | || [B.2] GM_CE     ||
    if strings.TrimSpace(*playSlug) != "" {                                                                          // | || [B.2] GM_P1     ||
        if err := RunGameSelfPlay(agentsDir, *playSlug, *subject, stdout); err != nil {                              // | || [B.2] GM_P2     ||
            _, _ = fmt.Fprintf(stderr, "games play error: %v\n", err)                                                // | || [B.2] GM_P3     ||
            return ExitRuntimeFail                                                                                   // | || [B.2] GM_P4     ||
        }                                                                                                            // | || [B.2] GM_P5     ||
        return ExitOK                                                                                                // | || [B.2] GM_P6     ||
    }                                                                                                                // | || [B.2] GM_PE2    ||
    if strings.TrimSpace(*senseText) != "" || strings.TrimSpace(*senseFile) != "" {                                  // | || [B.2] GM_SN1    ||
        if err := RunGameSense(agentsDir, *senseText, *senseFile, stdout); err != nil {                              // | || [B.2] GM_SN2    ||
            _, _ = fmt.Fprintf(stderr, "games sense error: %v\n", err)                                               // | || [B.2] GM_SN3    ||
            return ExitRuntimeFail                                                                                   // | || [B.2] GM_SN4    ||
        }                                                                                                            // | || [B.2] GM_SN5    ||
        return ExitOK                                                                                                // | || [B.2] GM_SN6    ||
    }                                                                                                                // | || [B.2] GM_SNE    ||
    if strings.TrimSpace(*scanSession) != "" || *scanLatest {                                                        // | || [B.2] GM_SC1    ||
        opts := GameScanOptions{                                                                                     // | || [B.2] GM_SC2    ||
            SessionID: *scanSession, BrainDir: *brainDir,                                                            // | || [B.2] GM_SC3    ||
            CLIBrainDir: *cliBrainDir, ExcludeID: *excludeID,                                                        // | || [B.2] GM_SC4    ||
        }                                                                                                            // | || [B.2] GM_SC5    ||
        if err := ScanTranscriptGamePosture(agentsDir, opts, stdout); err != nil {                                   // | || [B.2] GM_SC6    ||
            _, _ = fmt.Fprintf(stderr, "games scan error: %v\n", err)                                                // | || [B.2] GM_SC7    ||
            return ExitRuntimeFail                                                                                   // | || [B.2] GM_SC8    ||
        }                                                                                                            // | || [B.2] GM_SC9    ||
        return ExitOK                                                                                                // | || [B.2] GM_SC10   ||
    }                                                                                                                // | || [B.2] GM_SCE    ||
    if strings.TrimSpace(*cardSlug) != "" {                                                                          // | || [B.2] GM_CD1    ||
        if err := RunGameCard(agentsDir, *cardSlug, stdout); err != nil {                                            // | || [B.2] GM_CD2    ||
            _, _ = fmt.Fprintf(stderr, "games card error: %v\n", err)                                                // | || [B.2] GM_CD3    ||
            return ExitRuntimeFail                                                                                   // | || [B.2] GM_CD4    ||
        }                                                                                                            // | || [B.2] GM_CD5    ||
        return ExitOK                                                                                                // | || [B.2] GM_CD6    ||
    }                                                                                                                // | || [B.2] GM_CDE    ||
    if strings.TrimSpace(*proofSlug) != "" {                                                                         // | || [B.2] GM_PR1    ||
        if err := RunGameProofSheet(agentsDir, *proofSlug, stdout); err != nil {                                     // | || [B.2] GM_PR2    ||
            _, _ = fmt.Fprintf(stderr, "games proof-sheet error: %v\n", err)                                         // | || [B.2] GM_PR3    ||
            return ExitRuntimeFail                                                                                   // | || [B.2] GM_PR4    ||
        }                                                                                                            // | || [B.2] GM_PR5    ||
        return ExitOK                                                                                                // | || [B.2] GM_PR6    ||
    }                                                                                                                // | || [B.2] GM_PRE    ||
    _ = *listFlag                                                                                                    // | || [B.2] GM_LF     ||
    if err := RunGamesList(agentsDir, stdout); err != nil {                                                          // | || [B.2] GM_LS1    ||
        _, _ = fmt.Fprintf(stderr, "games list error: %v\n", err)                                                    // | || [B.2] GM_LS2    ||
        return ExitRuntimeFail                                                                                       // | || [B.2] GM_LS3    ||
    }                                                                                                                // | || [B.2] GM_LS4    ||
    return ExitOK                                                                                                    // | || [B.2] GM_OK     ||
}                                                                                                                    // | || [B.2] FN_GME    ||
func runSandboxCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {                                   // | || [B.2] FN_SB     ||
    flagArgs := args                                                                                                 // | || [B.2] SB_FA     ||
    var cmdArgs []string                                                                                             // | || [B.2] SB_CA     ||
    for i, a := range args {                                                                                         // | || [B.2] SB_LP     ||
        if a == "--" {                                                                                               // | || [B.2] SB_DD     ||
            flagArgs = args[:i]                                                                                      // | || [B.2] SB_F1     ||
            cmdArgs = args[i+1:]                                                                                     // | || [B.2] SB_C1     ||
            break                                                                                                    // | || [B.2] SB_BK     ||
        }                                                                                                            // | || [B.2] SB_DDE    ||
    }                                                                                                                // | || [B.2] SB_LPE    ||
    fs := flag.NewFlagSet("sandbox", flag.ContinueOnError)                                                           // | || [B.2] SB_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] SB_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] SB_AD     ||
    rootFlag := fs.String("root", "", "Override scratch root directory")                                             // | || [B.2] SB_RT     ||
    cwdFlag := fs.String("cwd", "", "Working directory for --exec or --shell")                                       // | || [B.2] SB_CW     ||
    hostRootFS := fs.String("host-rootfs", "", "Optional /proc root dir override")                                   // | || [B.2] SB_HR     ||
    minRAM := fs.Int64("min-ram-mib", DefaultSandboxMinRAMMiB, "Min MemAvailable MiB floor")                         // | || [B.2] SB_MR     ||
    timeoutSec := fs.Int("timeout-sec", DefaultSandboxTimeoutSec, "Timeout in sec (1..600)")                         // | || [B.2] SB_TO     ||
    maintFlag := fs.Bool("maint", false, "Confirm deliberate read-first host stewardship")                           // | || [B.2] SB_MN     ||
    isolatedEnvFlag := fs.Bool("isolated-env", false, "Opt-in clean-room trial env")                                 // | || [B.2] SB_IE     ||
    initFlag := fs.Bool("init", false, "Initialize Level 2 Zero-Brick Workbench")                                    // | || [B.2] SB_IN     ||
    statusFlag := fs.Bool("status", false, "Show Level 2 workbench posture & RAM headroom")                          // | || [B.2] SB_ST     ||
    adviseFlag := fs.Bool("advise", false, "Evaluate a command via Pillars 1 & 2")                                   // | || [B.2] SB_AV     ||
    checkPathFlag := fs.String("check-path", "", "Evaluate a path via Pillar 3")                                     // | || [B.2] SB_CP     ||
    intentFlag := fs.String("intent", "read", "Intent for --check-path (read|write)")                                // | || [B.2] SB_IT     ||
    resetFlag := fs.Bool("reset", false, "Wipe work/tmp/cache while keeping notes & log")                            // | || [B.2] SB_RS     ||
    logFlag := fs.Bool("log", false, "Display recent redacted flight_recorder.jsonl entries")                        // | || [B.2] SB_LG     ||
    logLimit := fs.Int("limit", DefaultSandboxLogLimit, "Max flight_recorder.jsonl lines")                           // | || [B.2] SB_LL     ||
    shellFlag := fs.Bool("shell", false, "Open interactive Level 2 Stewardship shell")                               // | || [B.2] SB_SH     ||
    execFlag := fs.Bool("exec", false, "Run one bounded command under Zero-Brick Pillars")                           // | || [B.2] SB_EX     ||
    if err := fs.Parse(flagArgs); err != nil {                                                                       // | || [B.2] SB_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] SB_PE     ||
    }                                                                                                                // | || [B.2] SB_PX     ||
    if len(cmdArgs) == 0 && len(fs.Args()) > 0 {                                                                     // | || [B.2] SB_REM    ||
        cmdArgs = fs.Args()                                                                                          // | || [B.2] SB_RA     ||
    }                                                                                                                // | || [B.2] SB_REME   ||
    var agentsDir string                                                                                             // | || [B.2] SB_AG     ||
    needAgents := !*adviseFlag && strings.TrimSpace(*checkPathFlag) == "" &&                                         // | || [B.2] SB_NA1    ||
        strings.TrimSpace(*rootFlag) == ""                                                                           // | || [B.2] SB_NA2    ||
    if needAgents {                                                                                                  // | || [B.2] SB_NAC    ||
        resolved, err := ResolveAgentsDir(*agentsDirFlag)                                                            // | || [B.2] SB_RES    ||
        if err != nil {                                                                                              // | || [B.2] SB_RE     ||
            _, _ = fmt.Fprintf(stderr, "sandbox error: %v\n", err)                                                   // | || [B.2] SB_RM     ||
            return ExitRuntimeFail                                                                                   // | || [B.2] SB_RF     ||
        }                                                                                                            // | || [B.2] SB_RX     ||
        agentsDir = resolved                                                                                         // | || [B.2] SB_AS     ||
    } else if strings.TrimSpace(*agentsDirFlag) != "" {                                                              // | || [B.2] SB_EL     ||
        agentsDir = *agentsDirFlag                                                                                   // | || [B.2] SB_AS2    ||
    }                                                                                                                // | || [B.2] SB_NAE    ||
    code, err := RunSandbox(agentsDir, SandboxOptions{                                                               // | || [B.2] SB_RUN    ||
        Root: *rootFlag, Cwd: *cwdFlag, HostRootFS: *hostRootFS, MinRAMMiB: *minRAM,                                 // | || [B.2] SB_O1     ||
        TimeoutSec: *timeoutSec, Maint: *maintFlag, IsolatedEnv: *isolatedEnvFlag,                                   // | || [B.2] SB_O2     ||
        Init: *initFlag, Status: *statusFlag, Advise: *adviseFlag, CheckPath: *checkPathFlag,                        // | || [B.2] SB_O3     ||
        Intent: *intentFlag, Reset: *resetFlag, Log: *logFlag, LogLimit: *logLimit,                                  // | || [B.2] SB_O4     ||
        Shell: *shellFlag, Exec: *execFlag, CmdArgs: cmdArgs, Stdin: stdin,                                          // | || [B.2] SB_O5     ||
    }, stdout, stderr)                                                                                               // | || [B.2] SB_O6     ||
    if err != nil {                                                                                                  // | || [B.2] SB_ER     ||
        _, _ = fmt.Fprintf(stderr, "sandbox error: %v\n", err)                                                       // | || [B.2] SB_EM     ||
        if code == ExitOK {                                                                                          // | || [B.2] SB_EC     ||
            return ExitRuntimeFail                                                                                   // | || [B.2] SB_EF     ||
        }                                                                                                            // | || [B.2] SB_ECE    ||
        return code                                                                                                  // | || [B.2] SB_ER2    ||
    }                                                                                                                // | || [B.2] SB_EE     ||
    return code                                                                                                      // | || [B.2] SB_OK     ||
}                                                                                                                    // | || [B.2] FN_SBE    ||
func runAirlockCmd(args []string, stdout, stderr io.Writer) int {                                                    // | || [B.2] FN_AL     ||
    flagArgs := args                                                                                                 // | || [B.2] AL_FA     ||
    var cmdArgs []string                                                                                             // | || [B.2] AL_CA     ||
    for i, a := range args {                                                                                         // | || [B.2] AL_LP     ||
        if a == "--" {                                                                                               // | || [B.2] AL_DD     ||
            flagArgs = args[:i]                                                                                      // | || [B.2] AL_F1     ||
            cmdArgs = args[i+1:]                                                                                     // | || [B.2] AL_C1     ||
            break                                                                                                    // | || [B.2] AL_BK     ||
        }                                                                                                            // | || [B.2] AL_DDE    ||
    }                                                                                                                // | || [B.2] AL_LPE    ||
    fs := flag.NewFlagSet("airlock", flag.ContinueOnError)                                                           // | || [B.2] AL_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] AL_OUT    ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] AL_AD     ||
    repoRootFlag := fs.String("repo-root", "", "Explicit path to workspace repository root")                         // | || [B.2] AL_RR     ||
    rootFlag := fs.String("root", "", "Override companion_airlock runtime directory")                                // | || [B.2] AL_RT     ||
    reviewDirFlag := fs.String("review-dir", "", "Override unified _PHONE_REVIEW/ directory")                        // | || [B.2] AL_RV     ||
    sandboxRootFlag := fs.String("sandbox-root", "", "Override Level 2 sandbox directory")                           // | || [B.2] AL_SB     ||
    hostRootFS := fs.String("host-rootfs", "", "Optional /proc root dir override")                                   // | || [B.2] AL_HR     ||
    initFlag := fs.Bool("init", false, "Initialize companion airlock directories & token")                           // | || [B.2] AL_IN     ||
    statusFlag := fs.Bool("status", false, "Show bidirectional Phone <-> PC airlock status")                         // | || [B.2] AL_ST     ||
    jsonFlag := fs.Bool("json", false, "Emit structured JSON output")                                                // | || [B.2] AL_JS     ||
    tokenFlag := fs.Bool("token", false, "Show masked pairing token fingerprint")                                    // | || [B.2] AL_TK     ||
    revealFlag := fs.Bool("reveal", false, "Reveal raw pairing token locally for phone setup")                       // | || [B.2] AL_RL     ||
    rotateFlag := fs.Bool("rotate", false, "Rotate pairing token secret")                                            // | || [B.2] AL_RO     ||
    sendFlag := fs.Bool("send", false, "Send a PC -> Phone card into the outbox")                                    // | || [B.2] AL_SN     ||
    inboxFlag := fs.Bool("inbox", false, "List recent Phone -> PC inbox entries")                                    // | || [B.2] AL_IB     ||
    outboxFlag := fs.Bool("outbox", false, "List recent PC -> Phone outbox cards")                                   // | || [B.2] AL_OB     ||
    unackedFlag := fs.Bool("unacked", false, "Filter --outbox to unacknowledged cards only")                         // | || [B.2] AL_UA     ||
    submitPhoneFlag := fs.Bool("submit-phone", false, "Submit a Phone -> PC request")                                // | || [B.2] AL_SP     ||
    ingestMDFlag := fs.String("ingest-md", "", "Extract fenced blocks from Mobile_Inbox md")                         // | || [B.2] AL_IM     ||
    gatesFlag := fs.Bool("gates", false, "List Tier-2B pending & historical gate tickets")                           // | || [B.2] AL_GT     ||
    approveGate := fs.String("approve-gate", "", "PC-FINAL: approve & execute gate ticket ID")                       // | || [B.2] AL_AG     ||
    rejectGate := fs.String("reject-gate", "", "PC-FINAL: reject pending gate ticket ID")                            // | || [B.2] AL_RG     ||
    stagedFlag := fs.Bool("staged", false, "List Tier-3 staged incoming phone changes")                              // | || [B.2] AL_SG     ||
    showStaged := fs.String("show-staged", "", "Inspect staged change manifest & drift")                             // | || [B.2] AL_SS     ||
    verifyStaged := fs.String("verify-staged", "", "PC-ONLY: verify staged _PHONE_REVIEW/ copy")                     // | || [B.2] AL_VS     ||
    applyStaged := fs.String("apply-staged", "", "PC-FINAL: apply staged change ID to disk")                         // | || [B.2] AL_AS     ||
    rejectStaged := fs.String("reject-staged", "", "PC-FINAL: reject staged change ID")                              // | || [B.2] AL_RS     ||
    forceFlag := fs.Bool("force", false, "PC-FINAL override for base_sha256 drift")                                  // | || [B.2] AL_FC     ||
    liveTokenFlag := fs.Bool("live-token", false, "Mint single-use Gemini 4 Live token")                             // | || [B.2] AL_LT     ||
    pingPhoneFlag := fs.Bool("ping-phone", false, "Probe FaithNet Rung 1 peer RTT & ping card")                      // | || [B.2] AL_PP     ||
    dryRunFlag := fs.Bool("dry-run", false, "Offline dry-run check for --live-token")                                // | || [B.2] AL_DR     ||
    serveFlag := fs.Bool("serve", false, "Serve bidirectional HTTP REST API, HUD & /mcp")                            // | || [B.2] AL_SV     ||
    bindAddr := fs.String("bind", "", "Explicit listen address (default 127.0.0.1:8777)")                            // | || [B.2] AL_BA     ||
    lanFlag := fs.Bool("lan", false, "Bind 0.0.0.0:8777 for FaithNet-HomeRoom LAN")                                  // | || [B.2] AL_LN     ||
    limit := fs.Int("limit", airlockDefaultLimit, "Max entries for --inbox / --outbox")                              // | || [B.2] AL_LM     ||
    kind := fs.String("kind", "", "Request/card kind (note|query|ack|action|stage)")                                 // | || [B.2] AL_KD     ||
    title := fs.String("title", "", "Title or headline")                                                             // | || [B.2] AL_TT     ||
    body := fs.String("body", "", "Message body text")                                                               // | || [B.2] AL_BD     ||
    t4State := fs.String("t4", "", "Explicit T4 state tag for --send")                                               // | || [B.2] AL_T4     ||
    priority := fs.String("priority", "normal", "Outbox priority (normal|high)")                                     // | || [B.2] AL_PR     ||
    actionVerb := fs.String("verb", "", "Action verb for --submit-phone --kind action")                              // | || [B.2] AL_VB     ||
    targetPath := fs.String("target-path", "", "Repo-relative target path for --kind stage")                         // | || [B.2] AL_TP     ||
    content := fs.String("content", "", "Inline proposed file content for --kind stage")                             // | || [B.2] AL_CT     ||
    contentFile := fs.String("content-file", "", "Read proposed file content from local file")                       // | || [B.2] AL_CF     ||
    rationale := fs.String("rationale", "", "Rationale for gated action or staged change")                           // | || [B.2] AL_RA     ||
    deviceID := fs.String("device-id", "cli-phone", "Device label for --submit-phone")                               // | || [B.2] AL_DV     ||
    outboxID := fs.String("outbox-id", "", "Outbox message ID for --kind ack")                                       // | || [B.2] AL_OI     ||
    reason := fs.String("reason", "", "Decision rationale for approve/reject/apply")                                 // | || [B.2] AL_RN     ||
    if err := fs.Parse(flagArgs); err != nil {                                                                       // | || [B.2] AL_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] AL_PE     ||
    }                                                                                                                // | || [B.2] AL_PX     ||
    if len(cmdArgs) == 0 && len(fs.Args()) > 0 {                                                                     // | || [B.2] AL_REM    ||
        cmdArgs = fs.Args()                                                                                          // | || [B.2] AL_RMA    ||
    }                                                                                                                // | || [B.2] AL_REME   ||
    agentsDir := strings.TrimSpace(*agentsDirFlag)                                                                   // | || [B.2] AL_AGD    ||
    if agentsDir == "" {                                                                                             // | || [B.2] AL_A0     ||
        if resolved, err := ResolveAgentsDir(""); err == nil {                                                       // | || [B.2] AL_AR     ||
            agentsDir = resolved                                                                                     // | || [B.2] AL_AS2    ||
        }                                                                                                            // | || [B.2] AL_ARE    ||
    }                                                                                                                // | || [B.2] AL_A0E    ||
    code, err := RunAirlock(AirlockCLIOptions{                                                                       // | || [B.2] AL_RUN    ||
        AgentsDir: agentsDir, RepoRoot: *repoRootFlag, AirlockRoot: *rootFlag,                                       // | || [B.2] AL_O1     ||
        ReviewDir: *reviewDirFlag, SandboxRoot: *sandboxRootFlag, HostRootFS: *hostRootFS,                           // | || [B.2] AL_O2     ||
        Init: *initFlag, Status: *statusFlag, JSONOut: *jsonFlag, Token: *tokenFlag,                                 // | || [B.2] AL_O3     ||
        RevealToken: *revealFlag, RotateToken: *rotateFlag, Send: *sendFlag,                                         // | || [B.2] AL_O4     ||
        Inbox: *inboxFlag, Outbox: *outboxFlag, UnackedOnly: *unackedFlag,                                           // | || [B.2] AL_O5     ||
        SubmitPhone: *submitPhoneFlag, IngestMD: *ingestMDFlag, Gates: *gatesFlag,                                   // | || [B.2] AL_O6     ||
        ApproveGate: *approveGate, RejectGate: *rejectGate, Staged: *stagedFlag,                                     // | || [B.2] AL_O7     ||
        ShowStaged: *showStaged, VerifyStaged: *verifyStaged, ApplyStaged: *applyStaged,                             // | || [B.2] AL_O8     ||
        RejectStage: *rejectStaged, Force: *forceFlag, LiveToken: *liveTokenFlag,                                    // | || [B.2] AL_O9     ||
        PingPhone: *pingPhoneFlag, DryRun: *dryRunFlag, Serve: *serveFlag,                                           // | || [B.2] AL_O10    ||
        BindAddr: *bindAddr, LAN: *lanFlag, Limit: *limit, Kind: *kind, Title: *title,                               // | || [B.2] AL_O11    ||
        Body: *body, T4State: *t4State, Priority: *priority, ActionVerb: *actionVerb,                                // | || [B.2] AL_O12    ||
        TargetPath: *targetPath, Content: *content, ContentFile: *contentFile,                                       // | || [B.2] AL_O13    ||
        Rationale: *rationale, DeviceID: *deviceID, OutboxID: *outboxID,                                             // | || [B.2] AL_O14    ||
        Reason: *reason, CmdArgs: cmdArgs,                                                                           // | || [B.2] AL_O15    ||
    }, stdout, stderr)                                                                                               // | || [B.2] AL_O16    ||
    if err != nil {                                                                                                  // | || [B.2] AL_ER     ||
        _, _ = fmt.Fprintf(stderr, "airlock error: %v\n", err)                                                       // | || [B.2] AL_EM     ||
        if code == ExitOK {                                                                                          // | || [B.2] AL_EC     ||
            return ExitRuntimeFail                                                                                   // | || [B.2] AL_EF     ||
        }                                                                                                            // | || [B.2] AL_ECE    ||
        return code                                                                                                  // | || [B.2] AL_ER2    ||
    }                                                                                                                // | || [B.2] AL_EE     ||
    return code                                                                                                      // | || [B.2] AL_OK     ||
}                                                                                                                    // | || [B.2] FN_ALE    ||
func runMCPCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {                                       // | || [B.2] FN_MCP    ||
    fs := flag.NewFlagSet("mcp", flag.ContinueOnError)                                                               // | || [B.2] MC_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] MC_OUT    ||
    stdioFlag := fs.Bool("stdio", true, "Serve MCP JSON-RPC 2.0 over stdin/stdout")                                  // | || [B.2] MC_ST     ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] MC_AD     ||
    repoRootFlag := fs.String("repo-root", "", "Explicit path to repository root")                                   // | || [B.2] MC_RR     ||
    rootFlag := fs.String("root", "", "Override companion_airlock runtime directory")                                // | || [B.2] MC_RT     ||
    remoteScope := fs.Bool("remote-scope", false, "Restrict Stdio server to remote_phone scope")                     // | || [B.2] MC_RS     ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] MC_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] MC_PE     ||
    }                                                                                                                // | || [B.2] MC_PX     ||
    _ = *stdioFlag                                                                                                   // | || [B.2] MC_US     ||
    agentsDir := strings.TrimSpace(*agentsDirFlag)                                                                   // | || [B.2] MC_AG     ||
    if agentsDir == "" {                                                                                             // | || [B.2] MC_A0     ||
        if resolved, err := ResolveAgentsDir(""); err == nil {                                                       // | || [B.2] MC_AR     ||
            agentsDir = resolved                                                                                     // | || [B.2] MC_AS     ||
        }                                                                                                            // | || [B.2] MC_ARE    ||
    }                                                                                                                // | || [B.2] MC_A0E    ||
    cfg, err := ResolveAirlockConfig(agentsDir, *repoRootFlag, *rootFlag)                                            // | || [B.2] MC_CFG    ||
    if err != nil {                                                                                                  // | || [B.2] MC_CE     ||
        _, _ = fmt.Fprintf(stderr, "mcp error: %v\n", err)                                                           // | || [B.2] MC_CM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] MC_CF     ||
    }                                                                                                                // | || [B.2] MC_CX     ||
    origin := OriginLocalPC                                                                                          // | || [B.2] MC_OR     ||
    if *remoteScope {                                                                                                // | || [B.2] MC_RO     ||
        origin = OriginRemotePhone                                                                                   // | || [B.2] MC_ROP    ||
    }                                                                                                                // | || [B.2] MC_ROE    ||
    if err := ServeMCPStdio(cfg, origin, stdin, stdout); err != nil {                                                // | || [B.2] MC_SRV    ||
        _, _ = fmt.Fprintf(stderr, "mcp error: %v\n", err)                                                           // | || [B.2] MC_SM     ||
        return ExitRuntimeFail                                                                                       // | || [B.2] MC_SF     ||
    }                                                                                                                // | || [B.2] MC_SX     ||
    return ExitOK                                                                                                    // | || [B.2] MC_OK     ||
}                                                                                                                    // | || [B.2] FN_MCPE   ||
// RunPreflightCmd executes all 19 substrate Block 4 self-audit cogs cleanly.                                        // | || [B.2] DOC_PFC   ||
func RunPreflightCmd(args []string, stdout, stderr io.Writer) int {                                                  // | || [B.2] FN_PFC    ||
    fs := flag.NewFlagSet("preflight", flag.ContinueOnError)                                                         // | || [B.2] PF_FS     ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] PF_OUT    ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] PF_PRS    ||
        return ExitUsageError                                                                                        // | || [B.2] PF_PE     ||
    }                                                                                                                // | || [B.2] PF_PX     ||
    checks := []func() CheckResult{                                                                                  // | || [B.2] PF_LS     ||
        PreflightTypes, PreflightPaths, PreflightHost, PreflightSignals,                                             // | || [B.2] PF_L1     ||
        PreflightReel, PreflightHooks, PreflightTail, PreflightBench,                                                // | || [B.2] PF_L2     ||
        PreflightSkills, PreflightGames, PreflightCounsel, PreflightFamily,                                          // | || [B.2] PF_L3     ||
        PreflightBoot, PreflightAudit, PreflightPack, PreflightSandbox,                                              // | || [B.2] PF_L4     ||
        PreflightAirlock, PreflightBridgeMCP, PreflightCLI,                                                          // | || [B.2] PF_L5     ||
    }                                                                                                                // | || [B.2] PF_LE     ||
    passed := 0                                                                                                      // | || [B.2] PF_CNT    ||
    for _, fn := range checks {                                                                                      // | || [B.2] PF_LP     ||
        res := fn()                                                                                                  // | || [B.2] PF_CALL   ||
        _, _ = fmt.Fprintln(stdout, res.FormatLine())                                                                // | || [B.2] PF_PR     ||
        if res.IsPass() {                                                                                            // | || [B.2] PF_CK     ||
            passed++                                                                                                 // | || [B.2] PF_INC    ||
        }                                                                                                            // | || [B.2] PF_CKE    ||
    }                                                                                                                // | || [B.2] PF_LPE    ||
    _, _ = fmt.Fprintf(stdout, "PREFLIGHT_SUMMARY: %d/%d Block 4 gates passed\n",                                    // | || [B.2] PF_SM1    ||
        passed, len(checks))                                                                                         // | || [B.2] PF_SM2    ||
    if passed != len(checks) {                                                                                       // | || [B.2] PF_FAIL   ||
        return ExitRuntimeFail                                                                                       // | || [B.2] PF_FR     ||
    }                                                                                                                // | || [B.2] PF_FE     ||
    return ExitOK                                                                                                    // | || [B.2] PF_OK     ||
}                                                                                                                    // | || [B.2] FN_PFCE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure CLI Protocol Selector | Z=0 PROTOCOL ]---------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Evaluates an optional CLI exit code cleanly onto Quad-State `CLIStatusCode`.                        | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Feeds Block 4 `CLITriadGate` & 16B `CLIProofSheet` without re-invoking subcommands.                 | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; `ExitOK` yields `+1:PROCEED`; non-zero yields `-1:ROLLBACK`.                  | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State CLI Exit Evaluator ([MIN/REQ]) ]-------------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: Exit Code to T4 Polarity Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// CLIProtocolStatus projects an optional CLI exit code onto Quad-State CLIStatusCode cleanly.                       // | || [B.3] DOC_CPS   ||
func CLIProtocolStatus(exitCode *int) CLIStatusCode {                                                                // | || [B.3] FN_CPS    ||
    if exitCode == nil {                                                                                             // | || [B.3] CHK_NIL   ||
        return CLIStatusAwait                                                                                        // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if *exitCode != ExitOK {                                                                                         // | || [B.3] CHK_BAD   ||
        return CLIStatusRollback                                                                                     // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_BAD   ||
    return CLIStatusProceed                                                                                        // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_CPSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Routes every CPI-SI verb cleanly with plain help and consistent 0/1/2 exit codes.      : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Keeps all subcommand FlagSets isolated and runs all 19 Block 4 preflight gates   : || [B.4] INTERMED  ||
// ||   :   cleanly inside Block 3 `B.1..B.3` with explicit `stdin`/`stdout`/`stderr` stream injection.                 : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-3 Y-Space command dispatcher (`class=go_body.pkg`,       : || [B.4] ENGINE    ||
// ||   :   `no_leak=true`, zero `func main()`, zero `func Test*()`) feeding Block 4 calipers & 16B Proof Sheets.       : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | CLI 4x4 DAR Bench       | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-3 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyCLICalipers` pinning Rev 5, exit codes (0/1/2) & T4 bounds.           | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `CLIBoundsProbe` & `PreflightCLI` proving help, version, exit 2 & verbs.     | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `CLITriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.         | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/cli_test.go`).       | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildCLIProofSheet` (16B POD, 1x eval, earned baton).            | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil exitCode) | -1:ROLLBACK (non-zero exit) | NULL:HALT (pin/preflight).    | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static CLI Calipers) | Z=0 CALIBERS ]--------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDCLI`, exit codes (0/1/2), corridor bounds & T4 polarity pins.              | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees exit-code contract invariance before routing any CLI verb in memory.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildCLIProofSheet` without touching disk.                   | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Exit Codes & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifyCLICalipers returns true iff all immutable Block 2 CLI bounds remain consistent.                            // | || [A.1] DOC_CAL   ||
func VerifyCLICalipers() bool {                                                                                      // | || [A.1] FN_CAL    ||
    return CLIInterfaceRev == 5 && ModuleIDCLI != "" &&                                                              // | || [A.1] REV_PIN   ||
        ExitOK == 0 && ExitRuntimeFail == 1 && ExitUsageError == 2 &&                                                // | || [A.1] EX_PIN    ||
        (CLIWordMinBits/2) == CLITritMinLanes &&                                                                     // | || [A.1] LAD_MIN   ||
        (CLITritMaxLanes*2) == CLIWordMaxBits &&                                                                     // | || [A.1] LAD_MAX   ||
        CLIFallbackMinCap > 0 && CLIFallbackMinCap <= CLIIdealCap &&                                                 // | || [A.1] ENV_LO    ||
        CLIIdealCap <= CLIMaxCap && CLIBufferCap >= CLIFallbackMinCap &&                                             // | || [A.1] ENV_HI    ||
        CLIBufferCap <= CLIMaxCap && CLIErrOk == 0 &&                                                                // | || [A.1] CORR_MAX  ||
        CLIErrFault != 0 && CLIErrTripwire != 0 &&                                                                   // | || [A.1] ERR_PIN   ||
        CLIStatusProceed == 1 && CLIStatusAwait == 0 &&                                                              // | || [A.1] T4_HI     ||
        CLIStatusRollback == -1 && CLIStatusHalt == -2                                                             // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (In-Memory CLI Self-Audit) | Z=0 RUNTIME PROBE ]---------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `CLIBoundsProbe` and 4-section `PreflightCLI()` strictly in memory via `bytes.Buffer`.         | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves empty args, `version`, invalid verbs, bad flags & help verbs match exact exit contracts.     | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Zero recursion into `RunPreflightCmd` and zero filesystem writes during preflight.                  | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & In-Memory CLI Preflight ([MIN/REQ]) ]-------------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Exit-Code Matrix & Subcommand Usage Verification ] - - - - - - - - - - - - - - - - - - - - | || [GRP] A.2.1.a   ||
// CLIBoundsProbe verifies caller capacity lies inside [CLIFallbackMinCap ..= CLIMaxCap].                            // | || [A.2] DOC_BP    ||
func CLIBoundsProbe(capVal uint32) CLIStatusCode {                                                                   // | || [A.2] FN_BP     ||
    if capVal < CLIFallbackMinCap || capVal > CLIMaxCap {                                                            // | || [A.2] BP_CHK    ||
        return CLIStatusRollback                                                                                     // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return CLIStatusProceed                                                                                          // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightCLI executes a 4-section pre-flight self-audit for substrate/cli in memory.                              // | || [A.2] DOC_PC    ||
// @triggers tests/unit/substrate/cli_test.go                                                                        // | || [A.2] DOC_PC2   ||
func PreflightCLI() CheckResult {                                                                                    // | || [A.2] FN_PC     ||
    const check = "cli_preflight_4section"                                                                           // | || [A.2] PC_CHK    ||
    var out, errBuf bytes.Buffer                                                                                     // | || [A.2] PC_BUFS   ||
    if code := RunCLI(nil, &out, &errBuf); code != ExitOK ||                                                         // | || [A.2] PC_S1A    ||
        !strings.Contains(out.String(), "Usage:") {                                                                  // | || [A.2] PC_S1B    ||
        msg := fmt.Sprintf("Sec 1 help exit mismatch: %d", code)                                                     // | || [A.2] PC_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDCLI, check, msg)                                                  // | || [A.2] PC_S1F    ||
    }                                                                                                                // | || [A.2] PC_S1E    ||
    out.Reset()                                                                                                      // | || [A.2] PC_R1     ||
    if code := RunCLI([]string{"version"}, &out, &errBuf); code != ExitOK ||                                         // | || [A.2] PC_S1V1   ||
        !strings.Contains(out.String(), CLIVersion) {                                                                // | || [A.2] PC_S1V2   ||
        msg := fmt.Sprintf("Sec 1 version exit mismatch: %d", code)                                                  // | || [A.2] PC_S1VM   ||
        return CheckFail(SeverityCritical, ModuleIDCLI, check, msg)                                                  // | || [A.2] PC_S1VF   ||
    }                                                                                                                // | || [A.2] PC_S1VE   ||
    out.Reset()                                                                                                      // | || [A.2] PC_R2     ||
    errBuf.Reset()                                                                                                   // | || [A.2] PC_R2E    ||
    if code := RunCLI([]string{"bogus-verb"}, &out, &errBuf); code != ExitUsageError {                               // | || [A.2] PC_S2     ||
        msg := fmt.Sprintf("Sec 2 unknown verb expected 2, got %d", code)                                            // | || [A.2] PC_S2M    ||
        return CheckFail(SeverityCritical, ModuleIDCLI, check, msg)                                                  // | || [A.2] PC_S2F    ||
    }                                                                                                                // | || [A.2] PC_S2E    ||
    out.Reset()                                                                                                      // | || [A.2] PC_R3     ||
    errBuf.Reset()                                                                                                   // | || [A.2] PC_R3E    ||
    if code := RunCLI([]string{"tail", "--unknown-flag"}, &out, &errBuf); code != ExitUsageError {                   // | || [A.2] PC_S3     ||
        msg := fmt.Sprintf("Sec 3 bad flag expected 2, got %d", code)                                                // | || [A.2] PC_S3M    ||
        return CheckFail(SeverityCritical, ModuleIDCLI, check, msg)                                                  // | || [A.2] PC_S3F    ||
    }                                                                                                                // | || [A.2] PC_S3E    ||
    out.Reset()                                                                                                      // | || [A.2] PC_R4     ||
    PrintUsage(&out)                                                                                                 // | || [A.2] PC_PU     ||
    usage := out.String()                                                                                            // | || [A.2] PC_US     ||
    verbs := []string{                                                                                               // | || [A.2] PC_VS     ||
        "boot", "host", "reel", "signal", "hook", "tail", "bench", "skills",                                         // | || [A.2] PC_V1     ||
        "games", "counsel", "family", "audit", "pack", "sandbox", "airlock",                                         // | || [A.2] PC_V2     ||
        "mcp", "preflight", "version",                                                                               // | || [A.2] PC_V3     ||
    }                                                                                                                // | || [A.2] PC_VE     ||
    for _, verb := range verbs {                                                                                     // | || [A.2] PC_VLP    ||
        if !strings.Contains(usage, verb) {                                                                          // | || [A.2] PC_VCK    ||
            msg := fmt.Sprintf("Sec 4 PrintUsage missing verb %q", verb)                                             // | || [A.2] PC_VM     ||
            return CheckFail(SeverityCritical, ModuleIDCLI, check, msg)                                              // | || [A.2] PC_VF     ||
        }                                                                                                            // | || [A.2] PC_VCE    ||
    }                                                                                                                // | || [A.2] PC_VLPE   ||
    return CheckPass(ModuleIDCLI, check,                                                                             // | || [A.2] PC_OK1    ||
        "CLI dispatcher & exit-code matrix passed all 4 micro gates.")                                             // ==| || [A.2] PC_OK2    ||
}                                                                                                                    // | || [A.2] FN_PCE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `CLITriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.           | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`CLIStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.         | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyCLICalipers`, `PreflightCLI` & `CLIProtocolStatus` cleanly.                         | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// CLITriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                              // | || [A.3] DOC_TG    ||
func CLITriadGate(exitCode *int) CLIStatusCode {                                                                     // | || [A.3] FN_TG     ||
    if !VerifyCLICalipers() || !PreflightCLI().IsPass() {                                                            // | || [A.3] TG_WIRE   ||
        return CLIStatusHalt                                                                                         // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return CLIProtocolStatus(exitCode)                                                                             // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_cli@R10 | A.3=cli_triad_gate@R15 | A.4=cli_test@R5                  | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-3 CLI dispatcher cleanly to `tests/unit/substrate/cli_test.go` under `-race`.           | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `cli_test.go` Command & Scope ] - - - - - - - - - - - - - - - - - - | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestCLI`       | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildCLIFlightCard + IsCLIReady)         | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `CLIProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.         | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildCLIProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.     | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildCLIProofSheet synthesizes a 16-byte CLIProofSheet once (1x) across Sec 1..Sec 4.                             // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= CLIStatusAwait (0).                   // | || [A.5] DOC_PS2   ||
func BuildCLIProofSheet(exitCode *int) CLIProofSheet {                                                               // | || [A.5] FN_PS     ||
    s1 := int8(CLIStatusRollback)                                                                                    // | || [A.5] PS_S1A    ||
    if VerifyCLICalipers() {                                                                                         // | || [A.5] PS_S1B    ||
        s1 = int8(CLIStatusProceed)                                                                                  // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(CLIStatusRollback)                                                                                    // | || [A.5] PS_S2A    ||
    if PreflightCLI().IsPass() {                                                                                     // | || [A.5] PS_S2B    ||
        s2 = int8(CLIStatusProceed)                                                                                  // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(CLIProtocolStatus(exitCode))                                                                          // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(CLIStatusHalt)                                                                                     // | || [A.5] PS_S3HV   ||
    }                                                                                                                // | || [A.5] PS_S3E    ||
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
    if s3 >= int8(CLIStatusAwait) {                                                                                  // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(CLIStatusRollback)                                                                              // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(CLIStatusProceed)                                                                            // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(CLIStatusHalt) {                                                                            // | || [A.5] PS_VLD    ||
        validity = int8(CLIStatusHalt)                                                                               // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(CLIStatusRollback)                                                                             // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(CLIStatusProceed)                                                                           // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(CLIStatusAwait) {                                                                // | || [A.5] PS_SDD    ||
        soundness = int8(CLIStatusAwait)                                                                             // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := CLIErrFault                                                                                               // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(CLIStatusAwait) {                                                                       // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = CLIErrOk                                                                                               // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(CLIStatusHalt) {                                                                            // | || [A.5] PS_HLT    ||
        esc = CLIErrTripwire                                                                                         // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return CLIProofSheet{                                                                                            // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                                // | || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies CLI help, version, and error exit codes in memory before launching verbs.     : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifyCLICalipers()`, `PreflightCLI()`, `CLITriadGate()`, and the         : || [A.6] INTERMED  ||
// ||   :   16B `BuildCLIProofSheet()` cleanly under `go_audit.pkg` with zero filesystem or `os.Exit` side effects.     : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Complete Layer-3 4x4 DAR cell with O(1) `DAR_MAP`, Signal Triad,        : || [A.6] ENGINE    ||
// ||   :   strict non-recursive in-memory probes, and monotone T4 Proof Sheet ahead of Block 5 Flight Card execution.  : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.pkg | archetype=go_pkg_qa | domain=cli | subsystems=3                          : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ zero_deps=true | cgo=false | no_leak=true | audience=tri | schema_tier=standard              : || [A.6] CONTR_5   ||
// ||   : @audit_contract+ subsections=5 | groups=5                                                                     : || [A.6] CONTR_6   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | CLI Flight Card & V2 3rd Key       | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-3 Sandwich Flight Card, Commit Gate & 3rd Key (`cli.go`).     | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildCLIFlightCard`, `ExecuteCLIProcedure`, `IsCLIReady`.       | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `CLIModuleID`, `CLISealed` & Block 4 A.5 proof ref.              | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitCLI`, `CommitCLI` & `@closing_contract`.               | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildCLIProofSheet` once (1x), stamps `CLIFlightCard` & exposes readiness probes.     | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no CLI exit verdict commits until Block 4 clears `>= CLIStatusAwait`.    | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildCLIFlightCard`, `ExecuteCLIProcedure`, `IsCLIReady` & `CLIStatusLabel`.                       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildCLIFlightCard populates a CLIFlightCard once (1x) from Block 4 A.5 Proof Sheet.                              // | || [C.1] DOC_FC    ||
func BuildCLIFlightCard(exitCode *int) CLIFlightCard {                                                               // | || [C.1] FN_FC     ||
    ps := BuildCLIProofSheet(exitCode)                                                                               // | || [C.1] FC_GATE   ||
    card := CLIFlightCard{                                                                                           // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteCLIProcedure gates CLI exitCode validation once (1x) via Block 4 A.5 Proof Sheet.                          // | || [C.1] DOC_EX    ||
func ExecuteCLIProcedure(exitCode *int) (int, error) {                                                               // | || [C.1] FN_EX     ||
    ps := BuildCLIProofSheet(exitCode)                                                                               // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return ExitRuntimeFail, ErrCLIPrecondition                                                                   // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if exitCode == nil {                                                                                             // | || [C.1] NIL_CHK   ||
        return ExitOK, nil                                                                                           // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *exitCode, nil                                                                                            // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsCLIReady reports whether substrate/cli passes its 4-section Proof Sheet (1x).                                   // | || [C.1] DOC_RDY   ||
func IsCLIReady() bool {                                                                                             // | || [C.1] FN_RDY    ||
    return BuildCLIProofSheet(nil).EarnedBaton != 0                                                                  // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// CLIStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                              // | || [C.1] DOC_STS   ||
func CLIStatusLabel() string {                                                                                       // | || [C.1] FN_STS    ||
    if IsCLIReady() {                                                                                                // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so callers observe exact exit states without silent fallback masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( Verified CLI dispatch exit=0 with all 19 preflight gates cleanly wired )            | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil exitCode standby holds calmly at rest ahead of verb dispatch )                  | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Non-zero usage/runtime exit code caught cleanly without os.Exit panics )            | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken CLI caliper or in-memory preflight failure locks Layer-3 closed )            | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectCLIRailLabel projects a CLIFlightCard onto its Double-Rail posture label string.                           // | || [C.2] DOC_PRL   ||
func ProjectCLIRailLabel(card CLIFlightCard) string {                                                                // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(CLIStatusHalt) {                                                   // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(CLIStatusRollback) {                                                                     // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(CLIStatusAwait) {                                                                        // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectCLITryte5 projects a CLIFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                      // | || [C.2] DOC_PT5   ||
func ProjectCLITryte5(card CLIFlightCard) uint8 {                                                                    // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(CLIStatusHalt) {                                                   // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(CLIStatusRollback) {                                                                     // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(CLIStatusAwait) {                                                                        // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `CLIModuleID` matching Block 1 `@id` and `CLISealed` earned joint baton constant.         | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives `cmd/cpi-si/main.go` an O(1) compile-time baton and unique telemetry identity string.         | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// CLIModuleID publishes the dot-separated module identity matching Block 1 @id.                                     // | || [C.3] DOC_ID    ||
const CLIModuleID string = "cog.agent.tools.cpi_si_cli.cli"                                                          // | || [C.3] SEAL_ID   ||
// CLISealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                               // | || [C.3] DOC_SLD   ||
const CLISealed uint32 = 1                                                                                         // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitCLI` / `CommitCLI` and declares `@closing_contract`.              | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures CLI exit cards commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.         | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitCLI` checks POD pins in O(1); `CommitCLI` returns `(CLIFlightCard, error)`.               | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitCLI returns true strictly when card satisfies Commit Law invariants cleanly.                             // | || [C.4] DOC_CAN   ||
func CanCommitCLI(card CLIFlightCard) bool {                                                                         // | || [C.4] FN_CAN    ||
    return CLISealed == 1 && CLIModuleID != "" &&                                                                    // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(CLIStatusAwait) && card.Reserved == 0                            // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitCLI verifies CanCommitCLI before returning the verified CLIFlightCard cleanly.                              // | || [C.4] DOC_CMT   ||
func CommitCLI(card CLIFlightCard) (CLIFlightCard, error) {                                                          // | || [C.4] FN_CMT    ||
    if !CanCommitCLI(card) {                                                                                         // | || [C.4] CMT_CHK   ||
        return CLIFlightCard{}, ErrCLIPrecondition                                                                   // | || [C.4] CMT_ERR   ||
    }                                                                                                                // | || [C.4] CMT_END   ||
    return card, nil                                                                                               // ==| || [C.4] CMT_OK    ||
}                                                                                                                    // | || [C.4] FN_CMTE   ||
// || | Commit Law: Commits ONLY on pass_on (+1:PROCEED) or rest (0:AWAIT); refuses -1/NULL back to Block 1 ruler.      | || [C.4] CMT_LAW   ||
// || | @closing_contract class=go_closing.pkg | archetype=go_closing_port | role=library_package                       | || [C.4] CONTRACT  ||
// || | @closing_contract+ lifecycle=pkg_exec | flight_card=true | readiness_probe=true | module_id=true                | || [C.4] CONTRACT+ ||
// || | @closing_contract+ t4_state=+1:PROCEED | t4_positions=4 | double_rail=true | triple_rail=true                   | || [C.4] CONTR_3   ||
// || | @closing_contract+ proof_bound=true | commit_mode=pass_on | witness_states=4 | third_key=true                   | || [C.4] CONTR_4   ||
// || | @closing_contract+ zero_deps=true | cgo=false | no_leak=true | audience=tri | schema_tier=standard              | || [C.4] CONTR_5   ||
// || | @closing_contract+ subsections=4 | groups=4                                                                     | || [C.4] CONTR_6   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.4] END       ||
// ||   + - [ C.5: [WITNESS] Tri-Audience WHY, 4 Witness Statements & 3rd Key | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [C.5] WITNESS   ||
// ||   : For Everyday Builders: Confirms the entire CPI-SI command surface routes cleanly across all 3 platforms.      : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsCLIReady()`,     : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-3 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `CLIModuleID`, `CLISealed`, `CLIFlightCard` & derived ALGO-02 V2 3rd key cleanly.                           : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; CLIFlightCard commits live.        : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil exitCode standby holds calmly at rest ahead of verb dispatch.          : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches non-zero CLI exits.        : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken CLI caliper or failed PreflightCLI locks Layer-3 closed.            : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Romans 9:29 (open:WEB) [C116.4[---00]]                                                   : || [C.5] THIRD_REF ||
// ||   :   "As Isaiah has said before, "Unless the Lord of Armies had left us a seed, we would have become like        : || [C.5] THIRD_TXT ||
// ||   :   Sodom, and would have been made like Gomorrah.""                                                            : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
