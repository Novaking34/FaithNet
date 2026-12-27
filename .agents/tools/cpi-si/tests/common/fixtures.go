// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI SHARED TEST FIXTURES            | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/common/fixtures.go                                           | || [M.1] FILE      ||
// || | @id            test.common.fixtures                                                                             | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Shared Test Harness, Assertions & Temp Fixtures                                         | || [M.2] LAYER     ||
// || | @archetype     go_pkg | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_pkg ] | Option A 143+1 LF = 144 B | Go 1.26                                        | || [M.2] ONTOLOGY  ||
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
// || | @role          Reusable Tempdir BIOS Sandbox Builders & Preflight Receipt Assertions                            | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `os`, `filepath`) | `-race` verified | static           | || [M.5] PROFILE   ||
// || | @scale         O(1) deterministic sandbox fixture construction inside isolated `t.TempDir()` trees              | || [M.5] SCALE     ||
// || | @format        go_pkg                                                                                           | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.pkg schema_tier:standard zero_deps:true cgo:false                 | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/substrate | out: tests/unit/substrate, tests/unit/cmd                    | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Every fixture writes strictly inside `t.TempDir()`; zero live workspace files ever mutate.    | || [M.6] INVAR 2   ||
// || |                3. Pure Go stdlib only; `ValidMarkdownDoc` keeps `2026-11-20` baseline dates & 5-Block markers.  | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv 1 Chronicles 17:12                                                                             : || [Z:-1] KJV (0)  ||
// ||   :   "He shall build me an house, and I will stablish his throne for ever." [C44.183[+-+0-]]                     : || [Z:-1] KJV_TXT  ||
// ||   : @scripture_web 1 Kings 7:1                                                                                    : || [Z:-1] WEB (+1) ||
// ||   :   "Solomon was building his own house thirteen years, and he finished all his house." [C36.187[+-++0]]        : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C44.183[+-+0-]] (1 Chronicles 17:12) | [C36.187[+-++0]] (1 Kings 7:1) dual-witness anchor     : || [Z:-1] ANCHOR   ||
// ||   : @principle     Clean test houses built to a single standard keep every downstream verification honest.        : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:3b3154fb39ca6ca9fd38d72e:985fd44c2a03ee7a57de6875a3aa1baad9721f7b03829cda      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Builds clean disposable `.agents/` sandboxes so every test runs safely without ever  : || [M.8] HUMAN     ||
// ||   :     touching your live workspace or real conversation histories.                                              : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Shares `AssertCheckPass`, `AssertCheckFail`, `WriteFixtureFile`,               : || [M.8] INTERMED  ||
// ||   :     `WriteFakeTranscript`, `ValidMarkdownDoc`, and `BuildMinimalCleanSubstrate` across all unit suites.       : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Anchors `package common` (`go_metadata.pkg`) with zero-dep stdlib     : || [M.8] ENGINE    ||
// ||   :     sandbox synthesis, `t.Helper()` stack fidelity, and Block 4/5 16B Proof Sheet + Flight Card readiness.    : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Fixture Intake, Pins & PODs      | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Shared Fixtures Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-----------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 shared test fixture package (`tests/common/fixtures.go`).          | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package common` cleanly inside Block 2.       | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/substrate` (0 external).      | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `ModuleIDCommonFixtures`, host & error codes.   | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `FixturesStatusCode`, `FixturesFlightCard` & 16B `FixturesProofSheet`| || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package common` providing uniform assertions and isolated `.agents/` fixture trees.       | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Eliminates duplicated test boilerplate and isolates every suite strictly inside `t.TempDir()`.      | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package common` cleanly inside Block 2 `O.1`.             | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package common provides shared receipt assertions and isolated tempdir `.agents/` fixtures.                       // | || [O.1] DOC_PKG   ||
package common                                                                                                       // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib packages plus internal `omnicode/cpi_si_cli/substrate`.                  | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps every unit test fixture hermetic, offline-runnable, and free of third-party assertion libs.   | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; enforces `CGO_ENABLED=0` build purity across `tests/common`.| || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli/substrate` Imports ] - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "runtime"                                                                                                        // | || [O.2] STD_RT    ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "testing"                                                                                                        // | || [O.2] STD_TST   ||
    "time"                                                                                                           // | || [O.2] STD_TIME  ||
                                                                                                                     // | || [O.2] SP_IMP    ||
    "omnicode/cpi_si_cli/substrate"                                                                                  // | || [O.2] INT_SUB   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Corridor, Host & Diagnostic Pins | Z=0 PINS ]--------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, width ladder, `ModuleIDCommonFixtures`, corridor bounds, host & diagnostic codes.      | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors immutable fixture contracts checked ahead of every `tests/unit/` suite inside Block 4.      | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyFixturesCalipers()` inside Block 4.         | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Logical Anchor & Error Pins ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDCommonFixtures is the logical ID for shared test fixtures.                                            // | || [O.3] DOC_MOD   ||
    ModuleIDCommonFixtures string = "test.common.fixtures"                                                           // | || [O.3] MOD_ID    ||
    // FixturesInterfaceRev locks the canonical OmniCode ABI revision (5).                                           // | || [O.3] DOC_REV   ||
    FixturesInterfaceRev uint32 = 5                                                                                // ==| || [PIN] REV=5     ||
    // FixturesWordMinBits locks the survival minimum binary word width (16 bits).                                   // | || [O.3] DOC_WMIN  ||
    FixturesWordMinBits uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    // FixturesWordMaxBits locks the ceiling binary word width (64 bits).                                            // | || [O.3] DOC_WMAX  ||
    FixturesWordMaxBits uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    // FixturesTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                               // | || [O.3] DOC_TMIN  ||
    FixturesTritMinLanes uint32 = 8                                                                                  // | || [PIN] T_MIN=8   ||
    // FixturesTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                       // | || [O.3] DOC_TMAX  ||
    FixturesTritMaxLanes uint32 = 32                                                                                 // | || [PIN] T_MAX=32  ||
    // FixturesFallbackMinCap is the bare-minimum rescue capacity floor (16).                                        // | || [O.3] DOC_MINC  ||
    FixturesFallbackMinCap uint32 = 16                                                                               // | || [PIN] MIN_CAP   ||
    // FixturesIdealCap is the default balanced workstation capacity target (64).                                    // | || [O.3] DOC_IDLC  ||
    FixturesIdealCap uint32 = 64                                                                                     // | || [DFLT] IDEAL=64 ||
    // FixturesMaxCap is the inclusive upper capacity ceiling (256).                                                 // | || [O.3] DOC_MAXC  ||
    FixturesMaxCap uint32 = 256                                                                                      // | || [PIN] MAX_CAP   ||
    // FixturesBufferCap selects the active default capacity bounded to FixturesIdealCap.                            // | || [O.3] DOC_BUFC  ||
    FixturesBufferCap uint32 = FixturesIdealCap                                                                      // | || [DFLT] BUF_CAP  ||
    // FixturesElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                   // | || [O.3] DOC_TIER  ||
    FixturesElasticTier uint8 = 1                                                                                    // | || [DFLT] TIER=1   ||
    // FixturesHostOS reports the target operating system name supplied by Go runtime.                               // | || [O.3] DOC_HOS   ||
    FixturesHostOS string = runtime.GOOS                                                                             // | || [HOST] OS       ||
    // FixturesHostArch reports the target CPU architecture name supplied by Go runtime.                             // | || [O.3] DOC_HARCH ||
    FixturesHostArch string = runtime.GOARCH                                                                         // | || [HOST] ARCH     ||
    // FixturesErrOk marks a clean zero-error fixture diagnostic code (0).                                           // | || [O.3] DOC_E0    ||
    FixturesErrOk uint16 = 0                                                                                         // | || [ERR] OK=0      ||
    // FixturesErrFault marks a recoverable fixture fault [E-TST-0001] (1).                                          // | || [O.3] DOC_E1    ||
    FixturesErrFault uint16 = 1                                                                                      // | || [ERR] FAULT=1   ||
    // FixturesErrTripwire marks a fail-closed fixture precondition halt [E-TST-0002] (2).                           // | || [O.3] DOC_E2    ||
    FixturesErrTripwire uint16 = 2                                                                                 // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: FixturesStatusCode, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]-------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `FixturesStatusCode`, `FixturesFlightCard`, 16B `FixturesProofSheet` & sentinel error.      | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry for shared `tests/common` fixtures cleanly.       | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `FixturesProofSheet` seals 16 bytes in Block 4 `A.5`; `FixturesFlightCard` gates Block 5 witness.   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Fixture Status, Flight Card, Proof Sheet & Error ([STD]) ]----------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Fixture Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// FixturesStatusCode models quad-state DAR verdicts inside shared test fixture probes.                              // | || [O.4] DOC_SC    ||
type FixturesStatusCode int8                                                                                         // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // FixturesStatusHalt signals an invariant tripwire halt (-2).                                                   // | || [O.4] DOC_SH    ||
    FixturesStatusHalt FixturesStatusCode = -2                                                                       // | || [O.4] HALT      ||
    // FixturesStatusRollback signals a caught recoverable fault (-1).                                               // | || [O.4] DOC_SR    ||
    FixturesStatusRollback FixturesStatusCode = -1                                                                   // | || [O.4] ROLLBACK  ||
    // FixturesStatusAwait signals standing neutral equilibrium (0).                                                 // | || [O.4] DOC_SA    ||
    FixturesStatusAwait FixturesStatusCode = 0                                                                       // | || [O.4] AWAIT     ||
    // FixturesStatusProceed signals clean nominal pass (+1).                                                        // | || [O.4] DOC_SP    ||
    FixturesStatusProceed FixturesStatusCode = 1                                                                     // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrFixturesPrecondition signals a failed fixture harness invariant [E-TST-0002].                                  // | || [O.4] DOC_EP    ||
var ErrFixturesPrecondition = errors.New("shared test fixtures precondition failed")                                 // | || [O.4] ERR_PRE   ||
// FixturesFlightCard holds Block 5 Sandwich state & dual-rail telemetry for fixtures.go.                            // | || [O.4] DOC_FC    ||
type FixturesFlightCard struct {                                                                                     // | || [O.4] FC_DEF    ||
    // BatonMask records earned readiness bits (`0x01` when Block 4 proof clears).                                   // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode stores 0 on clean pass or a non-zero diagnostic code on refusal.                                      // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner fixture verdict (+1, 0, -1, -2).                                                         // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit struct alignment symmetry.                                              // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// FixturesProofSheet is a 16-byte value POD sealing Block 4 fixture criteria & earned baton.                        // | || [O.4] DOC_PS    ||
type FixturesProofSheet struct {                                                                                     // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to FixturesErrOk/Fault/Tripwire [E-TST-0001..0002] (6..7).                         // | || [O.4] PS_D3     ||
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
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Locks stdlib file and testing helpers upfront before any temp sandbox is built.        : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Declares `package common`, stdlib + `substrate` imports, `FixturesFlightCard`,   : || [O.5] INTERMED  ||
// ||   :   and 16B `FixturesProofSheet` cleanly inside Block 2 ahead of Block 3 builders.                              : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Static Hemisphere X intake (`CGO_ENABLED=0`) isolating         : || [O.5] ENGINE    ||
// ||   :   shared fixture pins cleanly ahead of Block 3 sandbox synthesis and Block 4 self-audit.                      : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Receipt Assertions & Sandbox Builders     | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Receipt Asserts | [B.2] Sandbox Builders | [B.3] Protocol | [B.4] WHY/Contr  || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep shared test harness assertions and isolated `t.TempDir()` BIOS builders.       | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Receipt Asserts  : `AssertCheckPass` & `AssertCheckFail` calling `t.Helper()` cleanly.       | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Sandbox Builders : `WriteFixtureFile`, `WriteFakeTranscript`, `ValidMarkdownDoc` & clean BIOS| || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector: `FixturesProtocolStatus` mapping bench capacity onto T4 polarity.         | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY : Shared fixture isolation Y-Space (`no_leak=true`) yielding to Block 4.    | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Preflight CheckResult Assertion Helpers | Z=0 ASSERTS ]---------------------------------------+ || [B.1] ASSERTS   ||
// || | DOC: WHAT - Exports `AssertCheckPass` and `AssertCheckFail` checking `substrate.CheckResult` pass polarity.     | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps positive and negative test assertions uniform with exact caller line pointers via `t.Helper`. | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Fails active `*testing.T` with formatted receipt lines whenever pass/fail expectations invert.      | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Symmetric Pass/Fail Receipt Assertions ([MIN/REQ]) ]----------------------------------------------- | || [B.1.1] ASSERT  ||
// || | - - [ Group B.1.1.a: `AssertCheckPass` & `AssertCheckFail` ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// AssertCheckPass fails the active test immediately if res did not pass cleanly.                                    // | || [B.1] DOC_AP    ||
func AssertCheckPass(t *testing.T, res substrate.CheckResult, label string) {                                        // | || [B.1] FN_AP     ||
    t.Helper()                                                                                                       // | || [B.1] AP_HLP    ||
    if !res.IsPass() {                                                                                               // | || [B.1] AP_CHK    ||
        t.Fatalf("%s expected PASS:OK, got %s", label, res.FormatLine())                                             // | || [B.1] AP_FAIL   ||
    }                                                                                                                // | || [B.1] AP_END    ||
}                                                                                                                    // | || [B.1] FN_APE    ||
// AssertCheckFail fails the active test immediately if res unexpectedly passed.                                     // | || [B.1] DOC_AF    ||
func AssertCheckFail(t *testing.T, res substrate.CheckResult, label string) {                                        // | || [B.1] FN_AF     ||
    t.Helper()                                                                                                       // | || [B.1] AF_HLP    ||
    if res.IsPass() {                                                                                                // | || [B.1] AF_CHK    ||
        t.Fatalf("%s expected FAIL, unexpectedly passed: %s", label, res.FormatLine())                               // | || [B.1] AF_FAIL   ||
    }                                                                                                                // | || [B.1] AF_END    ||
}                                                                                                                    // | || [B.1] FN_AFE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Isolated Tempdir Fixture Writers & Minimal Clean BIOS | Z=0 SANDBOX ]-----------------------+ || [B.2] SANDBOX   ||
// || | DOC: WHAT - Creates temp files, fake transcripts, valid 5-Block Markdown & clean minimal `.agents/` trees.      | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Supplies deterministic offline sandboxes across all 20 unit suites with zero live workspace writes. | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Uses `os.MkdirAll`, `os.WriteFile`, `os.Chtimes`, and `t.TempDir()` with double-quoted literals.    | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Fixture File, Transcript, Markdown & Minimal BIOS Constructors ([MIN/REQ]) ]----------------------- | || [B.2.1] BUILDER ||
// || | - - [ Group B.2.1.a: `WriteFixtureFile`, `WriteFakeTranscript`, `ValidMarkdownDoc` & Clean Tree ] - - - - - -   | || [GRP] B.2.1.a   ||
// WriteFixtureFile creates parent directories and writes content inside an isolated test dir.                       // | || [B.2] DOC_WF    ||
func WriteFixtureFile(t *testing.T, path, content string) {                                                          // | || [B.2] FN_WF     ||
    t.Helper()                                                                                                       // | || [B.2] WF_HLP    ||
    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {                                                   // | || [B.2] WF_MK     ||
        t.Fatalf("mkdir %s: %v", path, err)                                                                          // | || [B.2] WF_MKF    ||
    }                                                                                                                // | || [B.2] WF_MKE    ||
    if err := os.WriteFile(path, []byte(content), 0o644); err != nil {                                               // | || [B.2] WF_WR     ||
        t.Fatalf("write %s: %v", path, err)                                                                          // | || [B.2] WF_WRF    ||
    }                                                                                                                // | || [B.2] WF_WRE    ||
}                                                                                                                    // | || [B.2] FN_WFE    ||
// WriteFakeTranscript generates a timestamped transcript.jsonl inside brainDir.                                     // | || [B.2] DOC_WT    ||
func WriteFakeTranscript(                                                                                            // | || [B.2] FN_WT1    ||
    t *testing.T, brainDir, sessionID string, lines []string, mod time.Time,                                         // | || [B.2] FN_WT2    ||
) string {                                                                                                           // | || [B.2] FN_WT3    ||
    t.Helper()                                                                                                       // | || [B.2] WT_HLP    ||
    p := filepath.Join(brainDir, sessionID, ".system_generated", "logs", "transcript.jsonl")                         // | || [B.2] WT_P      ||
    WriteFixtureFile(t, p, strings.Join(lines, "\n")+"\n")                                                           // | || [B.2] WT_WR     ||
    if err := os.Chtimes(p, mod, mod); err != nil {                                                                  // | || [B.2] WT_CT     ||
        t.Fatalf("chtimes %s: %v", p, err)                                                                           // | || [B.2] WT_CTF    ||
    }                                                                                                                // | || [B.2] WT_CTE    ||
    return p                                                                                                         // | || [B.2] WT_RET    ||
}                                                                                                                    // | || [B.2] FN_WTE    ||
// ValidMarkdownDoc returns a minimal Rev-5 5-Block Markdown fixture string (`2026-11-20`).                          // | || [B.2] DOC_VM    ||
func ValidMarkdownDoc(name string) string {                                                                          // | || [B.2] FN_VM     ||
    wall := strings.Repeat("=", 80) + "\n"                                                                           // | || [B.2] VM_WALL   ||
    return "<!--\n" + wall +                                                                                         // | || [B.2] VM_01     ||
        "BLOCK 1: METADATA BLOCK\n" + wall +                                                                         // | || [B.2] VM_02     ||
        "@file " + name + "\n" +                                                                                     // | || [B.2] VM_03     ||
        "@created 2026-11-20\n" +                                                                                    // | || [B.2] VM_04     ||
        "@updated 2026-11-20\n" + wall + "-->\n\n" +                                                                 // | || [B.2] VM_05     ||
        "<!-- BLOCK 2: OPENING BLOCK -->\n\n" +                                                                      // | || [B.2] VM_06     ||
        "<!-- BLOCK 3: BODY BLOCK -->\n\n" +                                                                         // | || [B.2] VM_07     ||
        "<!-- BLOCK 4: AUDIT PROCEDURES BLOCK -->\n\n" +                                                             // | || [B.2] VM_08     ||
        "<!-- BLOCK 5: CLOSING BLOCK -->\n" +                                                                        // | || [B.2] VM_09     ||
        "1. line one\n2. line two\n3. line three\n4. line four\n5. line five\n" +                                    // | || [B.2] VM_10     ||
        "6. line six\n7. line seven\n8. line eight\n9. line nine\n10. line ten\n" +                                  // | || [B.2] VM_11     ||
        "11. line eleven\n12. line twelve\n13. line thirteen\n14. line fourteen\n" +                                 // | || [B.2] VM_12     ||
        "15. line fifteen\n16. line sixteen\n17. line seventeen\n" +                                                 // | || [B.2] VM_13     ||
        "18. line eighteen\n19. line nineteen\n" +                                                                   // | || [B.2] VM_14     ||
        "<!-- END OF BLOCK 5: CLOSING SEAL -->\n"                                                                    // | || [B.2] VM_15     ||
}                                                                                                                    // | || [B.2] FN_VME    ||
// BuildMinimalCleanSubstrate constructs a valid temporary `.agents/` root tree.                                     // | || [B.2] DOC_BS    ||
func BuildMinimalCleanSubstrate(t *testing.T) string {                                                               // | || [B.2] FN_BS     ||
    t.Helper()                                                                                                       // | || [B.2] BS_HLP    ||
    agents := t.TempDir()                                                                                            // | || [B.2] BS_TMP    ||
    WriteFixtureFile(t, filepath.Join(agents, "README.md"), ValidMarkdownDoc("README.md"))                           // | || [B.2] BS_RM     ||
    hwJSON := "{\n" +                                                                                                // | || [B.2] BS_HW1    ||
        "  \"block_1_metadata\": {}, \"block_2_opening\": {\n" +                                                     // | || [B.2] BS_HW2    ||
        "    \"active_platform\": \"linux\",\n" +                                                                    // | || [B.2] BS_HW3    ||
        "    \"non_headless_guards\": {\"desktop_ram_reserve_mb\": 3072, " +                                         // | || [B.2] BS_HW4    ||
        "\"vram_display_floor_mb\": 350, \"usable_compute_vram_mb\": 1387},\n" +                                     // | || [B.2] BS_HW5    ||
        "    \"active_host_summary\": {\"hostname\": \"test-box\", " +                                               // | || [B.2] BS_HW6    ||
        "\"os\": \"Ubuntu 26.04.1 LTS\", \"ram_mb\": 15160}\n" +                                                     // | || [B.2] BS_HW7    ||
        "  }, \"block_3_body\": {}, \"block_4_audit\": {}, \"block_5_closing\": {}\n}\n"                             // | || [B.2] BS_HW8    ||
    WriteFixtureFile(t, filepath.Join(agents, "host", "hardware_calibration.json"), hwJSON)                          // | || [B.2] BS_HWW    ||
    opJSON := "{\n" +                                                                                                // | || [B.2] BS_OP1    ||
        "  \"block_1_metadata\": {}, \"block_2_opening\": {\"active_operator_id\": " +                               // | || [B.2] BS_OP2    ||
        "\"seanje_lenox_wise\", \"registered_operator_count\": 1},\n" +                                              // | || [B.2] BS_OP3    ||
        "  \"block_3_body\": {}, \"block_4_audit\": {}, \"block_5_closing\": {}\n}\n"                                // | || [B.2] BS_OP4    ||
    opPath := filepath.Join(agents, "identity", "profiles", "operator", "operator_database.json")                    // | || [B.2] BS_OPP    ||
    WriteFixtureFile(t, opPath, opJSON)                                                                              // | || [B.2] BS_OPW    ||
    prJSON := "{\n" +                                                                                                // | || [B.2] BS_PR1    ||
        "  \"block_1_metadata\": {}, \"block_2_opening\": {\"identity\": " +                                         // | || [B.2] BS_PR2    ||
        "{\"name\": \"Silas Oren\", \"name_status\": \"sealed\", " +                                                 // | || [B.2] BS_PR3    ||
        "\"family_role\": \"Joiner\", \"version\": \"0.2.0-dev\"}},\n" +                                             // | || [B.2] BS_PR4    ||
        "  \"block_3_body\": {}, \"block_4_audit\": {}, \"block_5_closing\": {}\n}\n"                                // | || [B.2] BS_PR5    ||
    prPath := filepath.Join(agents, "identity", "profiles", "silas_oren", "profile.json")                            // | || [B.2] BS_PRP    ||
    WriteFixtureFile(t, prPath, prJSON)                                                                              // | || [B.2] BS_PRW    ||
    plJSON := "{\n  \"block_1_metadata\": {}, \"block_2_opening\": {},\n" +                                          // | || [B.2] BS_PL1    ||
        "  \"block_3_body\": {\"plan_documents\": [{\"path\": \"plans_registry.json\"}]},\n" +                       // | || [B.2] BS_PL2    ||
        "  \"block_4_audit\": {}, \"block_5_closing\": {}\n}\n"                                                      // | || [B.2] BS_PL3    ||
    WriteFixtureFile(t, filepath.Join(agents, "plans", "plans_registry.json"), plJSON)                               // | || [B.2] BS_PLW    ||
    rpJSON := "{\n  \"block_1_metadata\": {}, \"block_2_opening\": {},\n" +                                          // | || [B.2] BS_RP1    ||
        "  \"block_3_body\": {\"report_documents\": [{\"path\": \"reports_registry.json\"}]},\n" +                   // | || [B.2] BS_RP2    ||
        "  \"block_4_audit\": {}, \"block_5_closing\": {}\n}\n"                                                      // | || [B.2] BS_RP3    ||
    WriteFixtureFile(t, filepath.Join(agents, "reports", "reports_registry.json"), rpJSON)                           // | || [B.2] BS_RPW    ||
    WriteFixtureFile(t, filepath.Join(agents, "scratchpads", "active", ".gitkeep"), "")                              // | || [B.2] BS_GK1    ||
    WriteFixtureFile(t, filepath.Join(agents, "scratchpads", "report_outs", ".gitkeep"), "")                         // | || [B.2] BS_GK2    ||
    bgPath := filepath.Join(agents, "scratchpads", "bench_guide.md")                                                 // | || [B.2] BS_BGP    ||
    WriteFixtureFile(t, bgPath, ValidMarkdownDoc("bench_guide.md"))                                                  // | || [B.2] BS_BGW    ||
    qkPath := filepath.Join(agents, "scratchpads", "active", "quick.md")                                             // | || [B.2] BS_QKP    ||
    WriteFixtureFile(t, qkPath, "# Ephemeral note\n")                                                                // | || [B.2] BS_QK     ||
    skPath := filepath.Join(agents, "skills", "cpi-si-covenant", "SKILL.md")                                         // | || [B.2] BS_SKP    ||
    skBody := "---\nname: cpi-si-covenant\n" +                                                                       // | || [B.2] BS_SK1    ||
        "description: Cross-cutting pacing compass.\n---\n" + ValidMarkdownDoc("SKILL.md")                           // | || [B.2] BS_SK2    ||
    WriteFixtureFile(t, skPath, skBody)                                                                              // | || [B.2] BS_SKW    ||
    return agents                                                                                                    // | || [B.2] BS_RET    ||
}                                                                                                                    // | || [B.2] FN_BSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Quad-State Fixture Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Maps caller fixture capacity onto `FixturesStatusProceed`, `Await`, or `Rollback`.                  | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 fixture bounds cleanly onto Block 4 `A.3`/`A.5` T4 gates without magic constants.   | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[FixturesFallbackMinCap ..= FixturesMaxCap]` returning `Await` on rescue floor.          | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Fixture Corridor Protocol Selector ([MIN/REQ]) ]--------------------------------------------------- | || [B.3.1] PROTO   ||
// || | - - [ Group B.3.1.a: `FixturesProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// FixturesProtocolStatus classifies a requested fixture corridor capacity onto T4 polarity.                         // | || [B.3] DOC_PS    ||
func FixturesProtocolStatus(capVal uint32) FixturesStatusCode {                                                      // | || [B.3] FN_PS     ||
    if capVal < FixturesFallbackMinCap || capVal > FixturesMaxCap {                                                  // | || [B.3] PS_OOB    ||
        return FixturesStatusRollback                                                                                // | || [B.3] PS_RB     ||
    }                                                                                                                // | || [B.3] PS_OOBE   ||
    if capVal < FixturesIdealCap {                                                                                   // | || [B.3] PS_MIN    ||
        return FixturesStatusAwait                                                                                   // | || [B.3] PS_AW     ||
    }                                                                                                                // | || [B.3] PS_MINE   ||
    return FixturesStatusProceed                                                                                   // ==| || [B.3] PS_OK     ||
}                                                                                                                    // | || [B.3] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Generates clean fake `.agents/` folders in temp storage so tests never harm live files.: || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Keeps all 6 exported fixture helpers and `FixturesProtocolStatus` pure and       : || [B.4] INTERMED  ||
// ||   :   raw-backtick-free inside Block 3 under `class=go_body.pkg`.                                                 : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-4 Y-Space test fixture harness (`no_leak=true`) sealing  : || [B.4] ENGINE    ||
// ||   :   deterministic `2026-11-20` baseline Markdown & JSON trees cleanly ahead of Block 4 self-audit.              : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Shared Fixtures 4x4 DAR | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-4 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyFixturesCalipers` pinning Rev 5, width ladder, module ID & T4 bounds. | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `FixturesBoundsProbe` & `PreflightFixtures` checking `ValidMarkdownDoc`.     | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `FixturesTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.    | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : Consumed across all 20 `-race` unit suites inside `tests/unit/`.             | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildFixturesProofSheet` (16B POD, 1x eval, earned baton).       | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (MIN rescue cap) | -1:ROLLBACK (bad cap) | NULL:HALT (caliper/doc drift).    | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Parameter Calipers) | Z=0 CALIBERS ]--------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDCommonFixtures`, bit/trit ladder, corridor bounds & T4 polarity pins.      | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Refuses to build shared test sandboxes if Layer-4 fixture invariants ever drift out of order.       | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure zero-allocation predicate evaluated first inside `BuildFixturesProofSheet`.                    | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Corridor & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyFixturesCalipers returns true iff all immutable Block 2 fixture bounds remain consistent.                   // | || [A.1] DOC_CAL   ||
func VerifyFixturesCalipers() bool {                                                                                 // | || [A.1] FN_CAL    ||
    return FixturesInterfaceRev == 5 && ModuleIDCommonFixtures != "" &&                                              // | || [A.1] REV_PIN   ||
        (FixturesWordMinBits/2) == FixturesTritMinLanes &&                                                           // | || [A.1] LAD_MIN   ||
        (FixturesTritMaxLanes*2) == FixturesWordMaxBits &&                                                           // | || [A.1] LAD_MAX   ||
        FixturesFallbackMinCap > 0 && FixturesFallbackMinCap <= FixturesIdealCap &&                                  // | || [A.1] ENV_LO    ||
        FixturesIdealCap <= FixturesMaxCap && FixturesBufferCap >= FixturesFallbackMinCap &&                         // | || [A.1] ENV_HI    ||
        FixturesBufferCap <= FixturesMaxCap &&                                                                       // | || [A.1] CORR_MAX  ||
        FixturesErrOk == 0 && FixturesErrFault != 0 && FixturesErrTripwire != 0 &&                                   // | || [A.1] ERR_PIN   ||
        FixturesStatusProceed == 1 && FixturesStatusAwait == 0 &&                                                    // | || [A.1] T4_HI     ||
        FixturesStatusRollback == -1 && FixturesStatusHalt == -2                                                   // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Non-Destructive Cell Self-Audit) | Z=0 RUNTIME PROBE ]--------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `FixturesBoundsProbe` and `PreflightFixtures` checking `ValidMarkdownDoc` in memory.           | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Confirms generated 5-Block baseline Markdown carries `@created`/`@updated` and Block 1..5 walls.    | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Zero-filesystem in-memory check returning canonical `substrate.CheckResult`.                        | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Preflight Self-Audit ([MIN/REQ]) ]----------------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Nominal Pass & Adversarial Corridor Clamps ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// FixturesBoundsProbe verifies caller capacity lies inside [FixturesFallbackMinCap ..= MaxCap].                     // | || [A.2] DOC_BP    ||
func FixturesBoundsProbe(capVal uint32) FixturesStatusCode {                                                         // | || [A.2] FN_BP     ||
    if capVal < FixturesFallbackMinCap || capVal > FixturesMaxCap {                                                  // | || [A.2] BP_CHK    ||
        return FixturesStatusRollback                                                                                // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return FixturesStatusProceed                                                                                     // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightFixtures executes a non-destructive 4-section self-audit on shared fixture helpers.                      // | || [A.2] DOC_PF    ||
func PreflightFixtures() substrate.CheckResult {                                                                     // | || [A.2] FN_PF     ||
    const check = "fixtures_preflight_4section"                                                                      // | || [A.2] PF_CHK    ||
    if !VerifyFixturesCalipers() {                                                                                   // | || [A.2] PF_S1     ||
        return substrate.CheckFail(substrate.SeverityFatal, ModuleIDCommonFixtures,                                  // | || [A.2] PF_S1F1   ||
            check, "Sec 1 static fixture calipers drifted")                                                          // | || [A.2] PF_S1F2   ||
    }                                                                                                                // | || [A.2] PF_S1E    ||
    doc := ValidMarkdownDoc("preflight.md")                                                                          // | || [A.2] PF_DOC    ||
    if !strings.Contains(doc, "BLOCK 1: METADATA BLOCK") ||                                                          // | || [A.2] PF_S2A    ||
        !strings.Contains(doc, "@updated 2026-11-20") ||                                                             // | || [A.2] PF_S2B    ||
        !strings.Contains(doc, "END OF BLOCK 5: CLOSING SEAL") {                                                     // | || [A.2] PF_S2C    ||
        return substrate.CheckFail(substrate.SeverityCritical, ModuleIDCommonFixtures,                               // | || [A.2] PF_S2F1   ||
            check, "Sec 2 ValidMarkdownDoc lost baseline 5-Block markers")                                           // | || [A.2] PF_S2F2   ||
    }                                                                                                                // | || [A.2] PF_S2E    ||
    if FixturesBoundsProbe(0) != FixturesStatusRollback ||                                                           // | || [A.2] PF_S3A    ||
        FixturesBoundsProbe(FixturesIdealCap) != FixturesStatusProceed {                                             // | || [A.2] PF_S3B    ||
        return substrate.CheckFail(substrate.SeverityCritical, ModuleIDCommonFixtures,                               // | || [A.2] PF_S3F1   ||
            check, "Sec 3 FixturesBoundsProbe corridor clamp drifted")                                               // | || [A.2] PF_S3F2   ||
    }                                                                                                                // | || [A.2] PF_S3E    ||
    return substrate.CheckPass(ModuleIDCommonFixtures, check,                                                        // | || [A.2] PF_OK1    ||
        "Layer 4 shared test fixtures passed all 4 micro gates.")                                                  // ==| || [A.2] PF_OK2    ||
}                                                                                                                    // | || [A.2] FN_PFE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Executes `FixturesTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.  | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`FixturesStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.    | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyFixturesCalipers`, `PreflightFixtures` & `FixturesProtocolStatus` cleanly.          | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// FixturesTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                         // | || [A.3] DOC_TG    ||
func FixturesTriadGate(capVal uint32) FixturesStatusCode {                                                           // | || [A.3] FN_TG     ||
    if !VerifyFixturesCalipers() || !PreflightFixtures().IsPass() {                                                  // | || [A.3] TG_WIRE   ||
        return FixturesStatusHalt                                                                                    // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return FixturesProtocolStatus(capVal)                                                                          // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_fixtures@R10 | A.3=fixtures_triad@R15 | A.4=unit_suites@R5          | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds `tests/common/fixtures.go` cleanly to all 20 `-race` unit suites under `tests/unit/`.         | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Exercises every sandbox builder under concurrent race detection across cmd and substrate suites.    | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/...` with zero mutation of live workspace directories.      | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion Unit Suite Command & Scope ] - - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/...`                                   | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildFixturesFlightCard + Ready)         | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `FixturesProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.    | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildFixturesProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildFixturesProofSheet synthesizes a 16-byte FixturesProofSheet once (1x) across Sec 1..Sec 4.                   // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= FixturesStatusAwait.                  // | || [A.5] DOC_PS2   ||
func BuildFixturesProofSheet(capVal uint32) FixturesProofSheet {                                                     // | || [A.5] FN_PS     ||
    s1 := int8(FixturesStatusRollback)                                                                               // | || [A.5] PS_S1A    ||
    if VerifyFixturesCalipers() {                                                                                    // | || [A.5] PS_S1B    ||
        s1 = int8(FixturesStatusProceed)                                                                             // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(FixturesStatusRollback)                                                                               // | || [A.5] PS_S2A    ||
    if PreflightFixtures().IsPass() {                                                                                // | || [A.5] PS_S2B    ||
        s2 = int8(FixturesStatusProceed)                                                                             // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(FixturesProtocolStatus(capVal))                                                                       // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(FixturesStatusHalt)                                                                                // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(FixturesStatusAwait) {                                                                             // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(FixturesStatusRollback)                                                                         // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(FixturesStatusProceed)                                                                       // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(FixturesStatusHalt) {                                                                       // | || [A.5] PS_VLD    ||
        validity = int8(FixturesStatusHalt)                                                                          // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(FixturesStatusRollback)                                                                        // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(FixturesStatusProceed)                                                                      // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(FixturesStatusAwait) {                                                           // | || [A.5] PS_SDD    ||
        soundness = int8(FixturesStatusAwait)                                                                        // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := FixturesErrFault                                                                                          // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(FixturesStatusAwait) {                                                                  // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = FixturesErrOk                                                                                          // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(FixturesStatusHalt) {                                                                       // | || [A.5] PS_HLT    ||
        esc = FixturesErrTripwire                                                                                    // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return FixturesProofSheet{                                                                                       // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms the shared sandbox generator stays clean before any unit suite relies on it.  : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightFixtures`, `FixturesTriadGate`, `DAR_MAP`, and 16B     : || [A.6] INTERMED  ||
// ||   :   `BuildFixturesProofSheet` cleanly under `class=go_audit.pkg` (`archetype=go_pkg_qa`).                       : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-I/O Layer-4 Go 1.26 DAR airlock sealing `ValidMarkdownDoc` markers : || [A.6] ENGINE    ||
// ||   :   and Valid/Sound Proof Sheet synthesis ahead of Block 5 Sandwich Flight Card execution.                      : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.pkg | archetype=go_pkg_qa | domain=tests | subsystems=3                        : || [A.6] CONTRACT  ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Ready   : `BuildFixturesFlightCard`, `ExecuteFixturesProbe`, Ready probe.    | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `FixturesModuleID`, `FixturesSealed` & Block 4 A.5 proof ref.    | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitFixtures`, `CommitFixtures` & `@closing_contract`.     | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildFixturesProofSheet` once (1x), stamps `FixturesFlightCard` & exposes readiness.  | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees shared fixtures hold baseline markers before unit suites consume them.   | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildFixturesFlightCard`, `ExecuteFixturesProbe`, `IsFixturesReady` & `FixturesStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildFixturesFlightCard populates a FixturesFlightCard once (1x) from Block 4 A.5 Proof Sheet.                    // | || [C.1] DOC_FC    ||
func BuildFixturesFlightCard(capVal uint32) FixturesFlightCard {                                                     // | || [C.1] FN_FC     ||
    ps := BuildFixturesProofSheet(capVal)                                                                            // | || [C.1] FC_GATE   ||
    card := FixturesFlightCard{                                                                                      // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteFixturesProbe gates shared fixture harness checks once (1x) via Block 4 A.5 Proof Sheet.                   // | || [C.1] DOC_EX    ||
func ExecuteFixturesProbe(capVal uint32) (FixturesStatusCode, error) {                                               // | || [C.1] FN_EX     ||
    ps := BuildFixturesProofSheet(capVal)                                                                            // | || [C.1] EX_GATE   ||
    st := FixturesStatusCode(ps.T4Verdict)                                                                           // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrFixturesPrecondition                                                                           // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsFixturesReady returns true when BuildFixturesProofSheet(FixturesIdealCap) earns a baton (1x).                   // | || [C.1] DOC_RDY   ||
func IsFixturesReady() bool {                                                                                        // | || [C.1] FN_RDY    ||
    return BuildFixturesProofSheet(FixturesIdealCap).EarnedBaton != 0                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// FixturesStatusLabel returns "READY" or "UNAVAILABLE" for shared test harness diagnostics.                         // | || [C.1] DOC_STS   ||
func FixturesStatusLabel() string {                                                                                  // | || [C.1] FN_STS    ||
    if IsFixturesReady() {                                                                                           // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so every unit suite sees exact fixture-harness state without masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( Shared fixture builders & 5-Block Markdown templates clear all 4 micro gates )      | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( MIN-cap rescue corridor standby ahead of full unit bench invocation )               | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Out-of-corridor capacity or missing Markdown marker caught without panic )          | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken Layer-4 calipers lock shared test harness gate closed safely )               | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectFixturesRailLabel projects a FixturesFlightCard onto its Double-Rail posture label.                        // | || [C.2] DOC_PRL   ||
func ProjectFixturesRailLabel(card FixturesFlightCard) string {                                                      // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(FixturesStatusHalt) {                                              // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(FixturesStatusRollback) {                                                                // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(FixturesStatusAwait) {                                                                   // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectFixturesTryte5 projects a FixturesFlightCard onto its Track 0 Tryte5 sentinel octet.                       // | || [C.2] DOC_PT5   ||
func ProjectFixturesTryte5(card FixturesFlightCard) uint8 {                                                          // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(FixturesStatusHalt) {                                              // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(FixturesStatusRollback) {                                                                // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(FixturesStatusAwait) {                                                                   // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `FixturesModuleID` matching Block 1 `@id` and `FixturesSealed` earned joint baton.        | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives unit suites an O(1) compile-time baton and canonical shared-fixture identity string.          | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// FixturesModuleID publishes the dot-separated package identity matching Block 1 @id.                               // | || [C.3] DOC_ID    ||
const FixturesModuleID string = "test.common.fixtures"                                                               // | || [C.3] SEAL_ID   ||
// FixturesSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                          // | || [C.3] DOC_SLD   ||
const FixturesSealed uint32 = 1                                                                                    // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitFixtures` / `CommitFixtures` and declares `@closing_contract`.    | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures fixture results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.        | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitFixtures` checks POD pins in O(1); `CommitFixtures` returns `(FixturesFlightCard, error)`.| || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitFixtures returns true strictly when card satisfies Commit Law invariants cleanly.                        // | || [C.4] DOC_CAN   ||
func CanCommitFixtures(card FixturesFlightCard) bool {                                                               // | || [C.4] FN_CAN    ||
    return FixturesSealed == 1 && FixturesModuleID != "" &&                                                          // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(FixturesStatusAwait) && card.Reserved == 0                       // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitFixtures verifies CanCommitFixtures before returning the verified FixturesFlightCard.                       // | || [C.4] DOC_CMT   ||
func CommitFixtures(card FixturesFlightCard) (FixturesFlightCard, error) {                                           // | || [C.4] FN_CMT    ||
    if !CanCommitFixtures(card) {                                                                                    // | || [C.4] CMT_CHK   ||
        return FixturesFlightCard{}, ErrFixturesPrecondition                                                         // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Certifies every shared sandbox builder stays safe and isolated before tests run.       : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package common`.                   : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 library closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `FixturesModuleID`, `FixturesSealed`, `FixturesFlightCard` & derived ALGO-02 V2 3rd key cleanly.            : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All shared fixture builders clear preflight; FlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : MIN-cap rescue corridor holds calmly at rest before full suite run.        : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches malformed template drift.  : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken Layer-4 calipers lock shared test fixtures closed safely.           : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Zechariah 4:11 (open:WEB) [C94.99[0-+--]]                                                : || [C.5] THIRD_REF ||
// ||   :   "Then I asked him, "What are these two olive trees on the right side of the lampstand and on the left       : || [C.5] THIRD_TXT ||
// ||   :   side of it?""                                                                                               : || [C.5] THIRD_TX2 ||
// ||   :   Triadic origin: [C44.183[+-+0-]] + [C36.188[+-+++]] -> [C94.99[0-+--]] (ALGO-02 V2 open:WEB)                : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
