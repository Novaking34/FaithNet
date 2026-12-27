// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI FOUNDATION TYPES & VERDICTS     | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/types.go                                                 | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.types                                                                 | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 0 - Pure Verdict Types & Preflight Receipts                       | || [M.2] LAYER     ||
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
// || | @role          Define Shared Severity Enums, CheckResult Receipts, Status Helpers & CLI Version Pins            | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | zero OS/net/CGO I/O in Layer 0 types                         | || [M.5] PROFILE   ||
// || | @scale         O(1) stack-allocated value structs & deterministic receipt formatting                            | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:0 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: Go stdlib `fmt` | out: all 18 sibling substrate/*.go cogs & 20 unit test suites              | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Zero external dependencies, zero OS/network I/O in Layer 0 verdict types (`CGO_ENABLED=0`).   | || [M.6] INVAR 2   ||
// || |                3. Every Block 4 `Preflight*` cog across `substrate` returns a typed `CheckResult` receipt.      | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Psalms 78:5                                                                                    : || [Z:-1] KJV (0)  ||
// ||   :   "For he established a testimony in Jacob, and appointed a law in Israel, which he commanded our fathers,    : || [Z:-1] KJV_TXT  ||
// ||   :   that they should make them known to their children:" [C62.52[-0++0]]                                        : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Numbers 17:7                                                                                   : || [Z:-1] WEB (+1) ||
// ||   :   "Moses laid up the rods before Yahweh in the tent of the testimony." [C17.120[0000-]]                       : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C62.52[-0++0]] (Psalms 78:5) | [C17.120[0000-]] (Numbers 17:7) dual-witness anchor            : || [Z:-1] ANCHOR   ||
// ||   : @principle     An established testimony gives every preflight check one clear, honest verdict schema.         : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:d26e36ba92a0597748a532d2:d1874a5ae575ce05cb76c7f253a15c2e6bb658e4e340b228      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Gives every CPI-SI health check one plain-English pass/warn/critical/fatal receipt   : || [M.8] HUMAN     ||
// ||   :     instead of cryptic booleans or silent failures across the six .agents/ mirrors.                           : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Defines `AuditSeverity`, `CheckResult`, `CheckPass`, `CheckFail`, and          : || [M.8] INTERMED  ||
// ||   :     `CLIVersion` cleanly at Layer 0 with zero OS coupling under `go_metadata.pkg`.                            : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Pure value verdict ontology mirroring FaithNet `AuditResult` and      : || [M.8] ENGINE    ||
// ||   :     Track 0 Quad-State T4 semantics (`OK/+1`, `WARN/0`, `CRITICAL/-1`, `FATAL/NULL`) with 16B Proof Sheet.    : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Layer-0 Intake, Pins & PODs     | [Z:+1] OPEN      || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-0 shared verdict types & pins (`substrate/types.go`).        | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Strictly Go stdlib `errors` & `fmt` (zero OS/net/CGO imports).       | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDTypes`, `CLIVersion`, severity bounds & error pins.  | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `AuditSeverity`, `CheckResult`, `TypesFlightCard` & 16B Proof Sheet. | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Introduces `package substrate` Layer-0 shared severity enums, verdict receipts & version pins.      | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments so Go doc tools parse package metadata with zero orphan lines above B2. | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Uses stdlib-only Go 1.26 declarations shared cleanly across all 19 `substrate` cogs and tests.      | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate implements the zero-dependency Go 1.26 CPI-SI Portable Cognitive BIOS CLI                       // | || [O.1] PKG_DOC1  ||
// and substrate verification cogs shared across all six Big House `.agents/` mirrors.                               // | || [O.1] PKG_DOC2  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Restricts Layer-0 imports strictly to `errors` and `fmt` with zero OS, file, or network coupling.   | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees pure stack-valued verdict structs compile everywhere with zero runtime side effects.     | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external module paths across all Layer-0 verdict definitions.              | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Logical Anchor, Severity & Corridor Pins | Z=0 PINS ]------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, width ladder, `ModuleIDTypes`, `CLIVersion`, corridor caps & diagnostic error codes.   | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors canonical severity ceilings and CLI version telemetry statically ahead of preflight gates.  | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyTypesCalipers()` inside Block 4.            | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, Logical ID, Corridor & Error Constants ([MIN/REQ]) ]--------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Width Ladder, Version & Diagnostic Pins ] - - - - - - - - - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDTypes is the movement-resilient logical ID for substrate/types.                                       // | || [O.3] DOC_MID   ||
    ModuleIDTypes string = "cog.agent.tools.cpi_si_cli.types"                                                      // ==| || [PIN] MOD_ID    ||
    // CLIVersion identifies the active CPI-SI CLI substrate build coordinate.                                       // | || [O.3] DOC_VER   ||
    CLIVersion string = "0.2.0-dev (go1.26.8 stdlib, zero external deps)"                                            // | || [DFLT] CLI_VER  ||
    // TypesInterfaceRev locks the canonical OmniCode ABI revision across Go substrate packages.                     // | || [O.3] DOC_REV   ||
    TypesInterfaceRev uint32 = 5                                                                                   // ==| || [PIN] REV=5     ||
    // TypesWordMinBits locks the survival minimum binary word width (16 bits).                                      // | || [O.3] DOC_WMIN  ||
    TypesWordMinBits uint32 = 16                                                                                     // | || [PIN] W_MIN=16  ||
    // TypesWordMaxBits locks the ceiling binary word width (64 bits).                                               // | || [O.3] DOC_WMAX  ||
    TypesWordMaxBits uint32 = 64                                                                                     // | || [PIN] W_MAX=64  ||
    // TypesTritMinLanes locks the survival minimum dual-rail trit count (8 trits = 16 bits).                        // | || [O.3] DOC_TMIN  ||
    TypesTritMinLanes uint32 = 8                                                                                     // | || [PIN] T_MIN=8   ||
    // TypesTritMaxLanes locks the ceiling dual-rail trit count (32 trits = 64 bits).                                // | || [O.3] DOC_TMAX  ||
    TypesTritMaxLanes uint32 = 32                                                                                    // | || [PIN] T_MAX=32  ||
    // TypesFallbackMinCap is the bare-minimum rescue capacity floor (16).                                           // | || [O.3] DOC_MINC  ||
    TypesFallbackMinCap uint32 = 16                                                                                  // | || [PIN] MIN_CAP   ||
    // TypesIdealCap is the default balanced workstation capacity target (64).                                       // | || [O.3] DOC_IDLC  ||
    TypesIdealCap uint32 = 64                                                                                        // | || [DFLT] IDEAL=64 ||
    // TypesMaxCap is the inclusive upper capacity ceiling (256).                                                    // | || [O.3] DOC_MAXC  ||
    TypesMaxCap uint32 = 256                                                                                         // | || [PIN] MAX_CAP   ||
    // TypesBufferCap selects the active default capacity bounded to TypesIdealCap.                                  // | || [O.3] DOC_BUFC  ||
    TypesBufferCap uint32 = TypesIdealCap                                                                            // | || [DFLT] BUF_CAP  ||
    // TypesErrOk marks a clean zero-error verdict diagnostic code (0).                                              // | || [O.3] DOC_E0    ||
    TypesErrOk uint16 = 0                                                                                            // | || [ERR] OK=0      ||
    // TypesErrFault marks a recoverable verdict invariant fault [E-SUB-0001] (1).                                   // | || [O.3] DOC_E1    ||
    TypesErrFault uint16 = 1                                                                                         // | || [ERR] FAULT=1   ||
    // TypesErrTripwire marks a fail-closed preflight tripwire halt [E-SUB-0002] (2).                                // | || [O.3] DOC_E2    ||
    TypesErrTripwire uint16 = 2                                                                                    // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: AuditSeverity, CheckResult, StatusCode, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `AuditSeverity`, `CheckResult`, `TypesStatusCode`, `TypesFlightCard`, `TypesProofSheet`.   | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Every preflight cog across `substrate` emits one uniform signed inspection receipt & T4 posture.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure value structs in Block 2 paired with O(1) predicates and constructors in Block 3.              | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Verdict Enums, Receipt Struct, Flight Card & 16B Proof Sheet ([STD]) ]----------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Severity Enumeration, CheckResult & 16B Proof Sheet ] - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// AuditSeverity classifies the seriousness of a preflight or audit receipt across four T4 bands.                    // | || [O.4] DOC_AS    ||
type AuditSeverity int                                                                                               // | || [O.4] TYPE_AS   ||
const (                                                                                                              // | || [O.4] AS_B      ||
    // SeverityOK indicates nominal verified health (+1:PROCEED).                                                    // | || [O.4] SEV_D0    ||
    SeverityOK AuditSeverity = iota                                                                                  // | || [O.4] SEV_OK    ||
    // SeverityWarn indicates a non-fatal advisory (0:AWAIT review).                                                 // | || [O.4] SEV_D1    ||
    SeverityWarn                                                                                                     // | || [O.4] SEV_WARN  ||
    // SeverityCritical indicates a contract breach (-1:ROLLBACK / repair).                                          // | || [O.4] SEV_D2    ||
    SeverityCritical                                                                                                 // | || [O.4] SEV_CRIT  ||
    // SeverityFatal indicates an unrecoverable structural halt (NULL:HALT).                                         // | || [O.4] SEV_D3    ||
    SeverityFatal                                                                                                    // | || [O.4] SEV_FAT   ||
)                                                                                                                    // | || [O.4] AS_E      ||
// MaxSeverityCeiling bounds valid AuditSeverity enumerations cleanly.                                               // | || [O.4] DOC_MSC   ||
const MaxSeverityCeiling = SeverityFatal                                                                           // ==| || [PIN] MAX_SEV   ||
// CheckResult captures a single deterministic preflight outcome receipt.                                            // | || [O.4] DOC_CR    ||
type CheckResult struct {                                                                                            // | || [O.4] TYPE_CR   ||
    // Passed is true strictly when the gate succeeded without critical or fatal failure.                            // | || [O.4] CR_D1     ||
    Passed bool                                                                                                      // | || [POD] CR_PASS   ||
    // Severity classifies the receipt across OK, WARN, CRITICAL, or FATAL.                                          // | || [O.4] CR_D2     ||
    Severity AuditSeverity                                                                                           // | || [POD] CR_SEV    ||
    // ModuleID names the owning logical module identifier.                                                          // | || [O.4] CR_D3     ||
    ModuleID string                                                                                                  // | || [POD] CR_MID    ||
    // Check names the specific preflight or audit check executed.                                                   // | || [O.4] CR_D4     ||
    Check string                                                                                                     // | || [POD] CR_CHK    ||
    // Message records the plain-English verification outcome or failure cause.                                      // | || [O.4] CR_D5     ||
    Message string                                                                                                   // | || [POD] CR_MSG    ||
}                                                                                                                    // | || [POD] CR_END    ||
// TypesStatusCode models Quad-State T4 verdicts for substrate/types preflight gates.                                // | || [O.4] DOC_SC    ||
type TypesStatusCode int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // TypesStatusHalt (NULL:HALT) indicates broken static caliper invariant fail-closed (-2).                       // | || [O.4] SC_D4     ||
    TypesStatusHalt TypesStatusCode = -2                                                                             // | || [NULL] HALT     ||
    // TypesStatusRollback (-1:ROLLBACK) indicates invalid severity or receipt fault caught (-1).                    // | || [O.4] SC_D3     ||
    TypesStatusRollback TypesStatusCode = -1                                                                         // | || [-1] ROLLBACK   ||
    // TypesStatusAwait (0:AWAIT) indicates clean standby at rest (0).                                               // | || [O.4] SC_D2     ||
    TypesStatusAwait TypesStatusCode = 0                                                                             // | || [0] AWAIT       ||
    // TypesStatusProceed (+1:PROCEED) indicates calipers and verdict proofs cleared (+1).                           // | || [O.4] SC_D1     ||
    TypesStatusProceed TypesStatusCode = 1                                                                         // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// TypesFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                               // | || [O.4] DOC_FC    ||
type TypesFlightCard struct {                                                                                        // | || [O.4] FC_DEF    ||
    // BatonMask holds non-zero earned baton bit 0x01 when Block 4 Proof Sheet clears.                               // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode holds the diagnostic code (0 clean, 1 fault, 2 tripwire).                                             // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner types verdict (+1, 0, -1, -2).                                                           // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit alignment symmetry.                                                     // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// TypesProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                            // | || [O.4] DOC_PS    ||
type TypesProofSheet struct {                                                                                        // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to TypesErrOk/Fault/Tripwire [E-SUB-0001..0002] (6..7).                            // | || [O.4] PS_D3     ||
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
// ErrTypesPrecondition signals a rejected types commit or preflight halt [E-SUB-0001..0002].                        // | || [O.4] DOC_ERR   ||
var ErrTypesPrecondition = errors.New("substrate/types precondition or proof sheet failed")                          // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Defines clear health receipt badges (`OK`, `WARN`, `CRITICAL`, `FATAL`) for every cog. : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps `AuditSeverity`, `CheckResult`, `CLIVersion`, and `TypesProofSheet` purely : || [O.5] INTERMED  ||
// ||   :   declarative in Block 2 while placing predicates and receipt constructors cleanly inside Block 3.            : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-0 Go 1.26 value ontology aligned with `go_opening.pkg`   : || [O.5] ENGINE    ||
// ||   :   and Track 0 T4 polarity ahead of Block 4 calipers and Block 5 Sandwich Flight Card execution.               : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Verdict Predicates, Builders & Formatters | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Predicates/Ctors | [B.2] Renderers | [B.3] Protocol | [B.4] WHY & Contract   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Pure O(1) verdict predicates, constructors, formatters & T4 status selector.            | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Predicates & Ctors : `IsPass`, `IsValidSeverity`, `CheckPass`, `CheckFail` receipt builders. | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Receipt Formatters : `(AuditSeverity).String` & `(CheckResult).FormatLine` badge output.     | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector  : `TypesProtocolStatus` mapping `*CheckResult` cleanly to T4 verdicts.    | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY   : Zero-I/O Layer-0 verdict core free of test/main leakage.                | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Verdict Predicates & Canonical Constructors | Z=0 CONSTRUCTORS ]------------------------------+ || [B.1] CTORS     ||
// || | DOC: WHAT - Evaluates pass/severity invariants and constructs passing or failing `CheckResult` receipts.        | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees failing receipts never masquerade as `SeverityOK` and keeps checks O(1) stack-safe.      | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - `IsPass`, `IsValidSeverity`, `CheckPass`, and `CheckFail` clamp invalid fail severities upward.     | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: O(1) Predicates & Receipt Builders ([MIN/REQ]) ]--------------------------------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Severity Guards & CheckResult Constructors ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.1.1.a   ||
// IsPass reports whether the check verdict passed cleanly at SeverityOK.                                            // | || [B.1] DOC_IP    ||
func (r CheckResult) IsPass() bool {                                                                                 // | || [B.1] FN_IP     ||
    return r.Passed && r.Severity == SeverityOK                                                                      // | || [B.1] IP_RET    ||
}                                                                                                                    // | || [B.1] IP_END    ||
// IsValidSeverity reports whether sev falls cleanly inside [SeverityOK..MaxSeverityCeiling].                        // | || [B.1] DOC_IVS   ||
func IsValidSeverity(sev AuditSeverity) bool {                                                                       // | || [B.1] FN_IVS    ||
    return sev >= SeverityOK && sev <= MaxSeverityCeiling                                                            // | || [B.1] IVS_RET   ||
}                                                                                                                    // | || [B.1] IVS_END   ||
// CheckPass builds a passing CheckResult receipt for a verified module gate.                                        // | || [B.1] DOC_CP    ||
func CheckPass(moduleID, check, msg string) CheckResult {                                                            // | || [B.1] FN_CP     ||
    return CheckResult{                                                                                              // | || [B.1] CP_LIT    ||
        Passed:   true,                                                                                              // | || [B.1] CP_P      ||
        Severity: SeverityOK,                                                                                        // | || [B.1] CP_S      ||
        ModuleID: moduleID,                                                                                          // | || [B.1] CP_M      ||
        Check:    check,                                                                                             // | || [B.1] CP_C      ||
        Message:  msg,                                                                                               // | || [B.1] CP_MSG    ||
    }                                                                                                                // | || [B.1] CP_END    ||
}                                                                                                                    // | || [B.1] FN_CPE    ||
// CheckFail builds a failing CheckResult receipt preserving failure severity.                                       // | || [B.1] DOC_CF    ||
// Normalizes SeverityOK or out-of-range inputs up to SeverityCritical [E-SUB-0001].                                 // | || [B.1] DOC_CF2   ||
func CheckFail(sev AuditSeverity, moduleID, check, msg string) CheckResult {                                         // | || [B.1] FN_CF     ||
    if sev <= SeverityOK || sev > MaxSeverityCeiling {                                                               // | || [B.1] CF_CHK    ||
        sev = SeverityCritical                                                                                       // | || [B.1] CF_NORM   ||
    }                                                                                                                // | || [B.1] CF_CHKE   ||
    return CheckResult{                                                                                              // | || [B.1] CF_LIT    ||
        Passed:   false,                                                                                             // | || [B.1] CF_P      ||
        Severity: sev,                                                                                               // | || [B.1] CF_S      ||
        ModuleID: moduleID,                                                                                          // | || [B.1] CF_M      ||
        Check:    check,                                                                                             // | || [B.1] CF_C      ||
        Message:  msg,                                                                                               // | || [B.1] CF_MSG    ||
    }                                                                                                                // | || [B.1] CF_END    ||
}                                                                                                                    // | || [B.1] FN_CFE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Deterministic Receipt Rendering | Z=0 RENDERERS ]-------------------------------------------+ || [B.2] RENDER    ||
// || | DOC: WHAT - Formats `AuditSeverity` enums and `CheckResult` receipts into single-line uppercase status badges.  | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `cpi-si preflight` and CI logs uniform, scannable, and strictly 7-bit ASCII across OSes.      | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Implements `fmt.Stringer` with `UNKNOWN` fallback and deterministic `FormatLine()` output.          | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Severity Stringer & Single-Line Receipt Formatter ([MIN/REQ]) ]------------------------------------ | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Compact Badge Formatting ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// String formats an AuditSeverity into its compact uppercase badge (OK, WARN, CRITICAL, FATAL).                     // | || [B.2] DOC_STR   ||
func (s AuditSeverity) String() string {                                                                             // | || [B.2] FN_STR    ||
    switch s {                                                                                                       // | || [B.2] SW_B      ||
    case SeverityOK:                                                                                                 // | || [B.2] SW_OK     ||
        return "OK"                                                                                                  // | || [B.2] RET_OK    ||
    case SeverityWarn:                                                                                               // | || [B.2] SW_WARN   ||
        return "WARN"                                                                                                // | || [B.2] RET_WARN  ||
    case SeverityCritical:                                                                                           // | || [B.2] SW_CRIT   ||
        return "CRITICAL"                                                                                            // | || [B.2] RET_CRIT  ||
    case SeverityFatal:                                                                                              // | || [B.2] SW_FAT    ||
        return "FATAL"                                                                                               // | || [B.2] RET_FAT   ||
    default:                                                                                                         // | || [B.2] SW_DEF    ||
        return "UNKNOWN"                                                                                             // | || [B.2] RET_UNK   ||
    }                                                                                                                // | || [B.2] SW_E      ||
}                                                                                                                    // | || [B.2] FN_STRE   ||
// FormatLine renders a CheckResult as one scannable single-line status receipt.                                     // | || [B.2] DOC_FL    ||
func (r CheckResult) FormatLine() string {                                                                           // | || [B.2] FN_FL     ||
    status := "FAIL"                                                                                                 // | || [B.2] FL_ST     ||
    if r.IsPass() {                                                                                                  // | || [B.2] FL_CHK    ||
        status = "PASS"                                                                                              // | || [B.2] FL_PASS   ||
    }                                                                                                                // | || [B.2] FL_CHKE   ||
    return fmt.Sprintf("[%s:%s] %-34s | %s", status, r.Severity.String(), r.ModuleID, r.Message)                     // | || [B.2] FL_RET    ||
}                                                                                                                    // | || [B.2] FN_FLE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Types Protocol Selector | Z=0 PROTOCOL ]-------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Projects an optional `*CheckResult` cleanly onto Quad-State `TypesStatusCode`.                      | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Layer-0 `CheckResult` receipts directly into Block 4 `TypesTriadGate` & 16B Proof Sheets.   | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `TypesStatusAwait`; valid passes yield `+1:PROCEED`; fatal yields `TypesStatusHalt`.     | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Receipt Verdict Evaluator ([MIN/REQ]) ]------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: CheckResult to T4 Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.3.1.a   ||
// TypesProtocolStatus maps an optional CheckResult onto Quad-State TypesStatusCode cleanly.                         // | || [B.3] DOC_PS    ||
func TypesProtocolStatus(r *CheckResult) TypesStatusCode {                                                           // | || [B.3] FN_PS     ||
    if r == nil {                                                                                                    // | || [B.3] CHK_NIL   ||
        return TypesStatusAwait                                                                                      // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if !IsValidSeverity(r.Severity) || r.Severity == SeverityFatal {                                                 // | || [B.3] CHK_FAT   ||
        return TypesStatusHalt                                                                                       // | || [B.3] RET_HLT   ||
    }                                                                                                                // | || [B.3] END_FAT   ||
    if !r.IsPass() {                                                                                                 // | || [B.3] CHK_FAIL  ||
        return TypesStatusRollback                                                                                   // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_FAIL  ||
    return TypesStatusProceed                                                                                      // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Turns internal status checks into clean `[PASS:OK]` and `[FAIL:CRITICAL]` lines.       : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Keeps `IsPass`, `IsValidSeverity`, `CheckPass`, `CheckFail`, `FormatLine`, and   : || [B.4] INTERMED  ||
// ||   :   `TypesProtocolStatus` pure and allocation-minimal inside Block 3 under `class=go_body.pkg`.                 : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-I/O Layer-0 Y-Space verdict algebra bridging `CheckResult`         : || [B.4] ENGINE    ||
// ||   :   receipts directly to Quad-State T4 gates (`no_leak=true`, zero `func main()`, zero `func Test*()`).         : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Layer-0 4x4 DAR Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-0 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyTypesCalipers` pinning Rev 5, width ladder, severities & T4 bounds.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `TypesBoundsProbe` & `PreflightTypes` exercising pass + fail normalization.  | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `TypesTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.       | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/types_test.go`).     | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildTypesProofSheet` (16B POD, 1x eval, earned baton).          | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil receipt) | -1:ROLLBACK (fail/bounds) | NULL:HALT (fatal/pin drift).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Parameter Calipers) | Z=0 CALIBERS ]--------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDTypes`, bit/trit ladder, severity ordering & T4 polarity pins.             | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Refuses to trust downstream preflight receipts if Layer-0 severity bounds ever drift.               | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure zero-allocation predicate evaluated first inside `BuildTypesProofSheet`.                       | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Severity Ceiling & T4 Calipers ] - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyTypesCalipers returns true iff all immutable Block 2 Layer-0 bounds remain consistent.                      // | || [A.1] DOC_CAL   ||
func VerifyTypesCalipers() bool {                                                                                    // | || [A.1] FN_CAL    ||
    return TypesInterfaceRev == 5 && ModuleIDTypes != "" && CLIVersion != "" &&                                      // | || [A.1] REV_PIN   ||
        (TypesWordMinBits/2) == TypesTritMinLanes &&                                                                 // | || [A.1] LAD_MIN   ||
        (TypesTritMaxLanes*2) == TypesWordMaxBits &&                                                                 // | || [A.1] LAD_MAX   ||
        TypesFallbackMinCap > 0 && TypesFallbackMinCap <= TypesIdealCap &&                                           // | || [A.1] ENV_LO    ||
        TypesIdealCap <= TypesMaxCap && TypesBufferCap >= TypesFallbackMinCap &&                                     // | || [A.1] ENV_HI    ||
        TypesBufferCap <= TypesMaxCap &&                                                                             // | || [A.1] CORR_MAX  ||
        SeverityOK == 0 && MaxSeverityCeiling == SeverityFatal &&                                                    // | || [A.1] SEV_PIN   ||
        TypesErrOk == 0 && TypesErrFault != 0 && TypesErrTripwire != 0 &&                                            // | || [A.1] ERR_PIN   ||
        TypesStatusProceed == 1 && TypesStatusAwait == 0 &&                                                          // | || [A.1] T4_HI     ||
        TypesStatusRollback == -1 && TypesStatusHalt == -2                                                         // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Non-Destructive Cell Self-Audit) | Z=0 RUNTIME PROBE ]--------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs in-memory `TypesBoundsProbe` and 4-section `PreflightTypes()` receipt self-audit.              | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves `CheckPass`, `CheckFail` severity normalization, bounds, and `FormatLine` hold in memory.    | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Zero-allocation checks returning canonical `CheckResult` consumed by `cpi-si preflight`.            | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Preflight Self-Audit ([MIN/REQ]) ]----------------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Nominal Pass & Adversarial Severity Normalization ] - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// TypesBoundsProbe verifies caller capacity lies inside [TypesFallbackMinCap ..= TypesMaxCap].                      // | || [A.2] DOC_BP    ||
func TypesBoundsProbe(capVal uint32) TypesStatusCode {                                                               // | || [A.2] FN_BP     ||
    if capVal < TypesFallbackMinCap || capVal > TypesMaxCap {                                                        // | || [A.2] BP_CHK    ||
        return TypesStatusRollback                                                                                   // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return TypesStatusProceed                                                                                        // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightTypes executes a 4-section pre-flight self-audit for Layer 0 foundation types.                           // | || [A.2] DOC_PT    ||
// @triggers tests/unit/substrate/types_test.go                                                                      // | || [A.2] DOC_PT2   ||
func PreflightTypes() CheckResult {                                                                                  // | || [A.2] FN_PT     ||
    const check = "types_preflight_4section"                                                                         // | || [A.2] PT_CHK    ||
    pass := CheckPass(ModuleIDTypes, check, "nominal ok")                                                            // | || [A.2] PT_S1     ||
    if !pass.IsPass() {                                                                                              // | || [A.2] PT_S1C    ||
        return CheckFail(SeverityFatal, ModuleIDTypes, check, "Sec 1 CheckPass failed IsPass()")                     // | || [A.2] PT_S1F    ||
    }                                                                                                                // | || [A.2] PT_S1E    ||
    fail := CheckFail(SeverityOK, ModuleIDTypes, check, "forced failure")                                            // | || [A.2] PT_S2     ||
    if fail.IsPass() || fail.Severity != SeverityCritical {                                                          // | || [A.2] PT_S2C    ||
        return CheckFail(SeverityCritical, ModuleIDTypes, check,                                                     // | || [A.2] PT_S2F1   ||
            "Sec 2 CheckFail did not normalize OK severity")                                                         // | || [A.2] PT_S2F2   ||
    }                                                                                                                // | || [A.2] PT_S2E    ||
    if IsValidSeverity(AuditSeverity(-1)) || IsValidSeverity(AuditSeverity(99)) {                                    // | || [A.2] PT_S3     ||
        return CheckFail(SeverityCritical, ModuleIDTypes, check,                                                     // | || [A.2] PT_S3F1   ||
            "Sec 3 IsValidSeverity accepted out-of-range value")                                                     // | || [A.2] PT_S3F2   ||
    }                                                                                                                // | || [A.2] PT_S3E    ||
    line := pass.FormatLine()                                                                                        // | || [A.2] PT_S4     ||
    if line == "" || fail.FormatLine() == line {                                                                     // | || [A.2] PT_S4C    ||
        return CheckFail(SeverityCritical, ModuleIDTypes, check,                                                     // | || [A.2] PT_S4F1   ||
            "Sec 4 FormatLine produced ambiguous or empty receipt")                                                  // | || [A.2] PT_S4F2   ||
    }                                                                                                                // | || [A.2] PT_S4E    ||
    return CheckPass(ModuleIDTypes, check,                                                                           // | || [A.2] PT_OK1    ||
        "Layer 0 CheckResult and severity math passed all 4 micro gates.")                                         // ==| || [A.2] PT_OK2    ||
}                                                                                                                    // | || [A.2] FN_PTE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Executes `TypesTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.     | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`TypesStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.       | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyTypesCalipers`, `PreflightTypes` & `TypesProtocolStatus` cleanly in memory.         | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// TypesTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                            // | || [A.3] DOC_TG    ||
func TypesTriadGate(r *CheckResult) TypesStatusCode {                                                                // | || [A.3] FN_TG     ||
    if !VerifyTypesCalipers() || !PreflightTypes().IsPass() {                                                        // | || [A.3] TG_WIRE   ||
        return TypesStatusHalt                                                                                       // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return TypesProtocolStatus(r)                                                                                  // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_sev@R20 | A.2=preflight_types@R10 | A.3=types_triad_gate@R15 | A.4=types_test@R5             | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-0 verdict types cleanly to `tests/unit/substrate/types_test.go` under `-race`.          | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `types_test.go` Command & Scope ] - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestTypes`     | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildTypesFlightCard + IsTypesReady)     | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `TypesProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.       | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildTypesProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.   | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildTypesProofSheet synthesizes a 16-byte TypesProofSheet once (1x) across Sec 1..Sec 4.                         // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= TypesStatusAwait (0).                 // | || [A.5] DOC_PS2   ||
func BuildTypesProofSheet(r *CheckResult) TypesProofSheet {                                                          // | || [A.5] FN_PS     ||
    s1 := int8(TypesStatusRollback)                                                                                  // | || [A.5] PS_S1A    ||
    if VerifyTypesCalipers() {                                                                                       // | || [A.5] PS_S1B    ||
        s1 = int8(TypesStatusProceed)                                                                                // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(TypesStatusRollback)                                                                                  // | || [A.5] PS_S2A    ||
    if PreflightTypes().IsPass() {                                                                                   // | || [A.5] PS_S2B    ||
        s2 = int8(TypesStatusProceed)                                                                                // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(TypesProtocolStatus(r))                                                                               // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(TypesStatusHalt)                                                                                   // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(TypesStatusAwait) {                                                                                // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(TypesStatusRollback)                                                                            // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(TypesStatusProceed)                                                                          // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(TypesStatusHalt) {                                                                          // | || [A.5] PS_VLD    ||
        validity = int8(TypesStatusHalt)                                                                             // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(TypesStatusRollback)                                                                           // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(TypesStatusProceed)                                                                         // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(TypesStatusAwait) {                                                              // | || [A.5] PS_SDD    ||
        soundness = int8(TypesStatusAwait)                                                                           // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := TypesErrFault                                                                                             // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(TypesStatusAwait) {                                                                     // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = TypesErrOk                                                                                             // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(TypesStatusHalt) {                                                                          // | || [A.5] PS_HLT    ||
        esc = TypesErrTripwire                                                                                       // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return TypesProofSheet{                                                                                          // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Proves health receipt pass/fail math stays honest before higher CLI tools depend on it.: || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightTypes`, `TypesTriadGate`, `DAR_MAP`, and 16B           : || [A.6] INTERMED  ||
// ||   :   `BuildTypesProofSheet` cleanly under `class=go_audit.pkg` (`archetype=go_pkg_qa`).                          : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-I/O Layer-0 Go 1.26 DAR airlock locking 4-Signal Quad, Valid /     : || [A.6] ENGINE    ||
// ||   :   Sound Proof Sheet & fail-closed preflight ahead of Block 5 Sandwich Flight Card execution.                  : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.pkg | archetype=go_pkg_qa | domain=substrate | subsystems=3                    : || [A.6] CONTRACT  ||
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
// || +---[ C.0: CLOSING INDEX (class=go_closing.pkg | role=library_package | AUDIT --> CLOSING) | Z=0 T4 PORT ]--------+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildTypesFlightCard`, `ExecuteTypesProcedure`, `IsTypesReady`. | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `TypesModuleID`, `TypesSealed` & Block 4 A.5 proof ref.          | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitTypes`, `CommitTypes` & `@closing_contract`.           | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildTypesProofSheet` once (1x), stamps `TypesFlightCard` & exposes readiness probes. | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no Layer-0 receipt commits until Block 4 clears `>= TypesStatusAwait`.   | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildTypesFlightCard`, `ExecuteTypesProcedure`, `IsTypesReady` & `TypesStatusLabel`.               | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildTypesFlightCard populates a TypesFlightCard once (1x) from Block 4 A.5 BuildTypesProofSheet.                 // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running PreflightTypes.                        // | || [C.1] DOC_FC2   ||
func BuildTypesFlightCard(r *CheckResult) TypesFlightCard {                                                          // | || [C.1] FN_FC     ||
    ps := BuildTypesProofSheet(r)                                                                                    // | || [C.1] FC_GATE   ||
    card := TypesFlightCard{                                                                                         // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteTypesProcedure gates CheckResult validation once (1x) through Block 4 A.5 Proof Sheet.                     // | || [C.1] DOC_EX    ||
// Returns verified CheckResult on earned baton or ErrTypesPrecondition [E-SUB-0001..0002].                          // | || [C.1] DOC_EX2   ||
func ExecuteTypesProcedure(r *CheckResult) (CheckResult, error) {                                                    // | || [C.1] FN_EX     ||
    ps := BuildTypesProofSheet(r)                                                                                    // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return CheckResult{}, ErrTypesPrecondition                                                                   // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if r == nil {                                                                                                    // | || [C.1] NIL_CHK   ||
        return CheckPass(ModuleIDTypes, "types_standby", "Layer 0 standby clear."), nil                              // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *r, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsTypesReady reports whether Layer 0 foundation types pass their 4-gate Proof Sheet (1x).                         // | || [C.1] DOC_RDY   ||
func IsTypesReady() bool {                                                                                           // | || [C.1] FN_RDY    ||
    return BuildTypesProofSheet(nil).EarnedBaton != 0                                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// TypesStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                            // | || [C.1] DOC_STS   ||
func TypesStatusLabel() string {                                                                                     // | || [C.1] FN_STS    ||
    if IsTypesReady() {                                                                                              // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified Layer-0 types: CheckPass/CheckFail/Severity math pass preflight )          | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil CheckResult standby holds calmly at rest on O.3 foundation defaults )           | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Failing non-fatal receipt or invalid capacity caught cleanly without panic )        | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( SeverityFatal or broken caliper locks downstream CLI modules closed safely )        | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectTypesRailLabel projects a TypesFlightCard onto its Double-Rail posture label string.                       // | || [C.2] DOC_PRL   ||
// Maps MacroCPI <= 0 or MicroSI <= -2 -> "TRIP:HALT" [E-SUB-0002], -1 -> "THROW:ROLLBACK" [0001].                   // | || [C.2] DOC_PRL2  ||
func ProjectTypesRailLabel(card TypesFlightCard) string {                                                            // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(TypesStatusHalt) {                                                 // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(TypesStatusRollback) {                                                                   // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(TypesStatusAwait) {                                                                      // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectTypesTryte5 projects a TypesFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                  // | || [C.2] DOC_PT5   ||
func ProjectTypesTryte5(card TypesFlightCard) uint8 {                                                                // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(TypesStatusHalt) {                                                 // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(TypesStatusRollback) {                                                                   // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(TypesStatusAwait) {                                                                      // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `TypesModuleID` matching Block 1 `@id` and `TypesSealed` earned joint baton constant.     | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// TypesModuleID publishes the dot-separated module identity matching Block 1 @id.                                   // | || [C.3] DOC_ID    ||
const TypesModuleID string = "cog.agent.tools.cpi_si_cli.types"                                                      // | || [C.3] SEAL_ID   ||
// TypesSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                             // | || [C.3] DOC_SLD   ||
const TypesSealed uint32 = 1                                                                                       // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitTypes` / `CommitTypes` and declares `@closing_contract`.          | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures Layer-0 receipts commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.       | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitTypes` checks POD pins in O(1); `CommitTypes` returns `(TypesFlightCard, error)`.         | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitTypes returns true strictly when card satisfies Commit Law invariants cleanly.                           // | || [C.4] DOC_CAN   ||
// Requires TypesSealed == 1, BatonMask != 0, DarCode == 0, MacroCPI > 0 & MicroSI >= 0.                             // | || [C.4] DOC_CAN2  ||
func CanCommitTypes(card TypesFlightCard) bool {                                                                     // | || [C.4] FN_CAN    ||
    return TypesSealed == 1 && TypesModuleID != "" &&                                                                // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(TypesStatusAwait) && card.Reserved == 0                          // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitTypes verifies CanCommitTypes before returning the verified TypesFlightCard cleanly.                        // | || [C.4] DOC_CMT   ||
// Returns ErrTypesPrecondition [E-SUB-0001..0002] whenever Commit Law refuses downstream commit.                    // | || [C.4] DOC_CMT2  ||
func CommitTypes(card TypesFlightCard) (TypesFlightCard, error) {                                                    // | || [C.4] FN_CMT    ||
    if !CanCommitTypes(card) {                                                                                       // | || [C.4] CMT_CHK   ||
        return TypesFlightCard{}, ErrTypesPrecondition                                                               // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Guarantees status badges stay honest before any higher BIOS check reports green.       : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsTypesReady()`,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-0 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `TypesModuleID`, `TypesSealed`, `TypesFlightCard` & derived ALGO-02 V2 3rd key cleanly.                     : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; TypesFlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil CheckResult standby holds calmly at rest on Layer-0 defaults.          : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches non-fatal check faults.    : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : SeverityFatal or broken caliper locks Layer-0 closed safely.               : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Leviticus 27:28 (open:WEB) [C14.196[+0-+0]]                                              : || [C.5] THIRD_REF ||
// ||   :   ""'Notwithstanding, no devoted thing, that a man shall devote to Yahweh of all that he has, whether of      : || [C.5] THIRD_TXT ||
// ||   :   man or animal, or of the field of his possession, shall be sold or redeemed: every devoted thing is most    : || [C.5] THIRD_TX2 ||
// ||   :   holy to Yahweh."                                                                                            : || [C.5] THIRD_TX3 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
