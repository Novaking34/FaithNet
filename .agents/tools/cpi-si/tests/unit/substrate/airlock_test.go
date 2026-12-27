// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI SUBSTRATE AIRLOCK UNIT SUITE    | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/airlock_test.go                               | || [M.1] FILE      ||
// || | @id            test.unit.substrate.airlock                                                                      | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Phone <-> PC Airlock)                                   | || [M.2] LAYER     ||
// || | @archetype     go_unit_test | operational | std_only | zero_deps | cgo_disabled | tier_1_working                | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_unit_suite ] | Option A 143+1 LF = 144 B | Go 1.26                                 | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-12-17                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Companion Control Plane (`cpi-si`)                          | || [M.4] SYSTEM    ||
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/airlock.go`                                | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `net/http/httptest`) | `-race` verified | static        | || [M.5] PROFILE   ||
// || | @scale         O(1) hermetic 4-Tier T4 hygiene, staging, token & outbox checks                                  | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/airlock.go                  | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Strictly Go stdlib (`httptest`); zero external egress or writes outside `t.TempDir()`.        | || [M.6] INVAR 2   ||
// || |                3. Shared `newTestAirlockCfg` lives in Block 3; all 5 `TestAirlockUnit_*` live in Block 4 `A.4`. | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv 1 Peter 4:12                                                                                   : || [Z:-1] KJV (0)  ||
// ||   :   "Beloved, think it not strange concerning the fiery trial which is to try you, as"                          : || [Z:-1] KJV_TXT  ||
// ||   :   "though some strange thing happened unto you:" [C125.83[0---+]]                                             : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Matthew 27:65                                                                                  : || [Z:-1] WEB (+1) ||
// ||   :   "Pilate said to them, \"You have a guard. Go, make it as secure as you can.\""                              : || [Z:-1] WEB_TXT  ||
// ||   :   [C99.137[0+--+]]                                                                                            : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C125.83[0---+]] (1 Peter 4:12) | [C99.137[0+--+]] (Matthew 27:65) dual-witness anchor         : || [Z:-1] ANCHOR   ||
// ||   : @principle     Every staged proposal endures airlock testing cleanly before PC authority commits it live.     : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:85e2ceb1d838667853c0ddef:c707e1a428624d7374772b21105d0cdf0b63dfc48b2767bc      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms phone requests stage safely in `_PHONE_REVIEW/` and never leak secrets.     : || [M.8] HUMAN     ||
// ||   :   For Intermediate Developers: Verifies `SubmitPhoneRequest`, `VerifyStagedChange`, `DecideStagedChange`,     : || [M.8] INTERMED  ||
// ||   :     `DecideGateTicket`, `EnsureAirlockToken`, and `MintGeminiLiveEphemeralToken` inside Block 4 `A.4`.        : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` isolation on `airlock.go`            : || [M.8] ENGINE    ||
// ||   :     4-Tier T4 gating & base-SHA256 drift locks with 16B `AirlockTestProofSheet` baton sealing under `-race`.  : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Airlock Unit Intake, Pins & PODs  | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`unit/substrate/airlock_test.go`).     | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `airlockUnitSuiteName`, host & error codes.     | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `AirlockTestStatus`, `AirlockTestFlightCard` & 16B ProofSheet.       | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/airlock.go`.| || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Tests public 4-Tier T4 Phone <-> PC airlock, staging & token APIs cleanly with zero coupling.       | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/airlock.go` across all 4 Ontological Sections.                    // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib `httptest`/testing packages plus `substrate` and `tests/common`.         | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps 4-Tier T4 Airlock & ephemeral token tests hermetic and offline-runnable under `-race`.        | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines all staging and HTTP mocks to `t.TempDir()`.       | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "net/http"                                                                                                       // | || [O.2] STD_HTTP  ||
    "net/http/httptest"                                                                                              // | || [O.2] STD_HTST  ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "runtime"                                                                                                        // | || [O.2] STD_RT    ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "testing"                                                                                                        // | || [O.2] STD_TST   ||
                                                                                                                     // | || [O.2] SP_IMP    ||
    "omnicode/cpi_si_cli/substrate"                                                                                  // | || [O.2] INT_SUB   ||
    "omnicode/cpi_si_cli/tests/common"                                                                               // | || [O.2] INT_COM   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Corridor, Host & Diagnostic Pins | Z=0 PINS ]--------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, width ladder, `airlockUnitSuiteName`, corridor bounds, host & diagnostic codes.        | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` airlock checks inside Block 4.         | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyAirlockTestCalipers()` inside Block 4.      | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // airlockUnitSuiteName labels the substrate/airlock.go unit verification suite.                                 // | || [O.3] DOC_SN    ||
    airlockUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.airlock"                                  // | || [O.3] SUITE_NM  ||
    // AirlockTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                        // | || [O.3] DOC_REV   ||
    AirlockTestInterfaceRev uint32 = 5                                                                             // ==| || [PIN] REV=5     ||
    // AirlockTestWordMinBits locks the survival minimum binary word width (16 bits).                                // | || [O.3] DOC_WMIN  ||
    AirlockTestWordMinBits uint32 = 16                                                                               // | || [PIN] W_MIN=16  ||
    // AirlockTestWordMaxBits locks the ceiling binary word width (64 bits).                                         // | || [O.3] DOC_WMAX  ||
    AirlockTestWordMaxBits uint32 = 64                                                                               // | || [PIN] W_MAX=64  ||
    // AirlockTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                            // | || [O.3] DOC_TMIN  ||
    AirlockTestTritMinLanes uint32 = 8                                                                               // | || [PIN] T_MIN=8   ||
    // AirlockTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                    // | || [O.3] DOC_TMAX  ||
    AirlockTestTritMaxLanes uint32 = 32                                                                              // | || [PIN] T_MAX=32  ||
    // AirlockTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                     // | || [O.3] DOC_MINC  ||
    AirlockTestFallbackMinCap uint32 = 16                                                                            // | || [PIN] MIN_CAP   ||
    // AirlockTestIdealCap is the default balanced workstation capacity target (64).                                 // | || [O.3] DOC_IDLC  ||
    AirlockTestIdealCap uint32 = 64                                                                                  // | || [DFLT] IDEAL=64 ||
    // AirlockTestMaxCap is the inclusive upper capacity ceiling (256).                                              // | || [O.3] DOC_MAXC  ||
    AirlockTestMaxCap uint32 = 256                                                                                   // | || [PIN] MAX_CAP   ||
    // AirlockTestBufferCap selects the active default capacity bounded to AirlockTestIdealCap.                      // | || [O.3] DOC_BUFC  ||
    AirlockTestBufferCap uint32 = AirlockTestIdealCap                                                                // | || [DFLT] BUF_CAP  ||
    // AirlockTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                // | || [O.3] DOC_TIER  ||
    AirlockTestElasticTier uint8 = 1                                                                                 // | || [DFLT] TIER=1   ||
    // AirlockTestHostOS reports the target operating system name supplied by Go runtime.                            // | || [O.3] DOC_HOS   ||
    AirlockTestHostOS string = runtime.GOOS                                                                          // | || [HOST] OS       ||
    // AirlockTestHostArch reports the target CPU architecture name supplied by Go runtime.                          // | || [O.3] DOC_HARCH ||
    AirlockTestHostArch string = runtime.GOARCH                                                                      // | || [HOST] ARCH     ||
    // AirlockTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                     // | || [O.3] DOC_E0    ||
    AirlockTestErrOk uint16 = 0                                                                                      // | || [ERR] OK=0      ||
    // AirlockTestErrFault marks a recoverable unit suite fault [E-TST-2001] (1).                                    // | || [O.3] DOC_E1    ||
    AirlockTestErrFault uint16 = 1                                                                                   // | || [ERR] FAULT=1   ||
    // AirlockTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-2002] (2).                     // | || [O.3] DOC_E2    ||
    AirlockTestErrTripwire uint16 = 2                                                                              // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: AirlockTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]--------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `AirlockTestStatus`, `AirlockTestFlightCard`, 16B `AirlockTestProofSheet` & error.          | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `AirlockTestProofSheet` seals 16 bytes in Block 4 `A.5`; `AirlockTestFlightCard` gates Block 5.     | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// AirlockTestStatus models quad-state DAR verdicts inside substrate/airlock unit probes.                            // | || [O.4] DOC_SC    ||
type AirlockTestStatus int8                                                                                          // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // AirlockTestStatusHalt signals an invariant tripwire halt (-2).                                                // | || [O.4] DOC_SH    ||
    AirlockTestStatusHalt AirlockTestStatus = -2                                                                     // | || [O.4] HALT      ||
    // AirlockTestStatusRollback signals a caught recoverable fault (-1).                                            // | || [O.4] DOC_SR    ||
    AirlockTestStatusRollback AirlockTestStatus = -1                                                                 // | || [O.4] ROLLBACK  ||
    // AirlockTestStatusAwait signals standing neutral equilibrium (0).                                              // | || [O.4] DOC_SA    ||
    AirlockTestStatusAwait AirlockTestStatus = 0                                                                     // | || [O.4] AWAIT     ||
    // AirlockTestStatusProceed signals clean nominal pass (+1).                                                     // | || [O.4] DOC_SP    ||
    AirlockTestStatusProceed AirlockTestStatus = 1                                                                   // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrAirlockTestPrecondition signals a failed airlock unit suite invariant [E-TST-2002].                            // | || [O.4] DOC_EP    ||
var ErrAirlockTestPrecondition = errors.New("substrate airlock unit suite precondition failed")                      // | || [O.4] ERR_PRE   ||
// AirlockTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                            // | || [O.4] DOC_FC    ||
type AirlockTestFlightCard struct {                                                                                  // | || [O.4] FC_DEF    ||
    // BatonMask records earned readiness bits (`0x01` when Block 4 proof clears).                                   // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode stores 0 on clean pass or a non-zero diagnostic code on refusal.                                      // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner bench verdict (+1, 0, -1, -2).                                                           // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit struct alignment symmetry.                                              // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// AirlockTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                        // | || [O.4] DOC_PS    ||
type AirlockTestProofSheet struct {                                                                                  // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to AirlockTestErrOk/Fault/Tripwire [E-TST-2001..2002] (6..7).                      // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib `httptest` & testing tools upfront before 4-Tier T4 airlock tests run.    : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `AirlockTestFlightCard`, `AirlockTestProofSheet`) ahead of Block 3 `newTestAirlockCfg` & Block 4 tests.     : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `AirlockTest*` prefixing cleanly inside shared `package substrate_unit_test`.                               : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Airlock Fixture Builder & Protocol        | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure shared `newTestAirlockCfg` builder & corridor selector (zero `Test*()`).     | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `newTestAirlockCfg` shared by `airlock` and `bridge_mcp` unit suites.     | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `AirlockTestProtocolStatus` mapping bench capacity onto T4 polarity.      | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Shared Hermetic Airlock Configuration Builder | Z=0 FIXTURES ]--------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Constructs an isolated `substrate.AirlockConfig` rooted strictly inside `t.TempDir()` with mock.    | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Lets `airlock_test.go` and `bridge_mcp_test.go` exercise 4-Tier gating without mutating host disk.  | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Injects a pure in-memory `SafeVerbRunner` stub recording `maint=true|false` & verb args cleanly.    | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Shared Airlock Config Helper ([MIN/REQ]) ]--------------------------------------------------------- | || [B.1.1] AL_CFG  ||
// || | - - [ Group B.1.1.a: `newTestAirlockCfg` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// newTestAirlockCfg constructs an isolated t.TempDir() AirlockConfig with stubbed verb runner.                      // | || [B.1] DOC_AC    ||
func newTestAirlockCfg(t *testing.T) substrate.AirlockConfig {                                                       // | || [B.1] FN_AC     ||
    t.Helper()                                                                                                       // | || [B.1] AC_01     ||
    repoRoot := t.TempDir()                                                                                          // | || [B.1] AC_02     ||
    agentsDir := filepath.Join(repoRoot, "omnicode", ".agents")                                                      // | || [B.1] AC_03     ||
    if err := os.MkdirAll(filepath.Join(agentsDir, "scratchpads", "active"), 0o755); err != nil {                    // | || [B.1] AC_04     ||
        t.Fatal(err)                                                                                                 // | || [B.1] AC_05     ||
    }                                                                                                                // | || [B.1] AC_06     ||
    alRoot := filepath.Join(repoRoot, "omnicode", "target", "companion_airlock")                                     // | || [B.1] AC_07     ||
    cfg, err := substrate.ResolveAirlockConfig(agentsDir, repoRoot, alRoot)                                          // | || [B.1] AC_08     ||
    if err != nil {                                                                                                  // | || [B.1] AC_09     ||
        t.Fatalf("ResolveAirlockConfig failed: %v", err)                                                             // | || [B.1] AC_10     ||
    }                                                                                                                // | || [B.1] AC_11     ||
    cfg.SafeVerbRunner = func(                                                                                       // | || [B.1] AC_12A    ||
        verb string, args []string, maint bool, _ substrate.AirlockConfig,                                           // | || [B.1] AC_12B    ||
    ) (string, int, error) {                                                                                         // | || [B.1] AC_12     ||
        tag := "maint=false"                                                                                         // | || [B.1] AC_13     ||
        if maint {                                                                                                   // | || [B.1] AC_14     ||
            tag = "maint=true"                                                                                       // | || [B.1] AC_15     ||
        }                                                                                                            // | || [B.1] AC_16     ||
        if verb != "" {                                                                                              // | || [B.1] AC_17     ||
            return "sandbox-ok:" + tag + ":" + verb, 0, nil                                                          // | || [B.1] AC_18     ||
        }                                                                                                            // | || [B.1] AC_19     ||
        return "sandbox-ok:" + tag + ":" + strings.Join(args, " "), 0, nil                                           // | || [B.1] AC_20     ||
    }                                                                                                                // | || [B.1] AC_21     ||
    return cfg                                                                                                       // | || [B.1] AC_RET    ||
}                                                                                                                    // | || [B.1] FN_ACE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `AirlockTestStatusProceed`, `Await`, or `Rollback`.              | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[AirlockTestFallbackMinCap ..= AirlockTestMaxCap]` with `0` held at neutral `Await`.     | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `AirlockTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// AirlockTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                        // | || [B.2] DOC_PS    ||
func AirlockTestProtocolStatus(capVal uint32) AirlockTestStatus {                                                    // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return AirlockTestStatusAwait                                                                                // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < AirlockTestFallbackMinCap || capVal > AirlockTestMaxCap {                                            // | || [B.2] PS_OOB    ||
        return AirlockTestStatusRollback                                                                             // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return AirlockTestStatusProceed                                                                                // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps the shared fake airlock sandbox tidy ahead of the 4-Tier airlock tests.          : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `newTestAirlockCfg` and `AirlockTestProtocolStatus` cleanly inside      : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestAirlockUnit_*` entrypoint.            : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Airlock 4-Section Bench | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`airlock_test.go`).             | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyAirlockTestCalipers` pinning Rev 5, width ladder & T4 enums.          | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightAirlockTest` verifying calipers & `substrate.IsAirlockReady()`.    | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `AirlockTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coords.      | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Emergence   : `5` race-safe `TestAirlockUnit_*` tests under `go test -count=1 -race`.      | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildAirlockTestProofSheet` (16B POD, 1x eval, earned baton).    | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `AirlockTestStatus` pins.     | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts airlock-suite execution fail-closed if bench bounds ever drift out of order.                  | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightAirlockTest()` before tests run.       | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyAirlockTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                         // | || [A.1] DOC_CAL   ||
func VerifyAirlockTestCalipers() bool {                                                                              // | || [A.1] FN_CAL    ||
    return AirlockTestInterfaceRev == 5 && airlockUnitSuiteName != "" &&                                             // | || [A.1] REV_PIN   ||
        (AirlockTestWordMinBits/2) == AirlockTestTritMinLanes &&                                                     // | || [A.1] LAD_MIN   ||
        (AirlockTestTritMaxLanes*2) == AirlockTestWordMaxBits &&                                                     // | || [A.1] LAD_MAX   ||
        AirlockTestFallbackMinCap > 0 && AirlockTestFallbackMinCap <= AirlockTestIdealCap &&                         // | || [A.1] ENV_LO    ||
        AirlockTestIdealCap <= AirlockTestMaxCap &&                                                                  // | || [A.1] ENV_HI    ||
        AirlockTestBufferCap >= AirlockTestFallbackMinCap &&                                                         // | || [A.1] CORR_MIN  ||
        AirlockTestBufferCap <= AirlockTestMaxCap &&                                                                 // | || [A.1] CORR_MAX  ||
        AirlockTestErrOk == 0 && AirlockTestErrFault != 0 && AirlockTestErrTripwire != 0 &&                          // | || [A.1] ERR_PIN   ||
        AirlockTestStatusProceed == 1 && AirlockTestStatusAwait == 0 &&                                              // | || [A.1] T4_HI     ||
        AirlockTestStatusRollback == -1 && AirlockTestStatusHalt == -2                                             // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsAirlockReady()` reports READY cleanly.                  | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures Phone <-> PC Airlock engine is ready before running 4-Tier staging & hygiene suites.        | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Airlock Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// PreflightAirlockTest verifies suite calipers and substrate airlock readiness cleanly in memory.                   // | || [A.2] DOC_PF    ||
func PreflightAirlockTest() error {                                                                                  // | || [A.2] FN_PF     ||
    if !VerifyAirlockTestCalipers() {                                                                                // | || [A.2] CAL_CHK   ||
        return errors.New("airlock test preflight failed: static calipers drifted")                                  // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsAirlockReady() {                                                                                 // | || [A.2] RDY_CHK   ||
        return errors.New("airlock test preflight failed: substrate.IsAirlockReady returned false")                  // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `AirlockTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + `DAR_MAP`.        | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`AirlockTestStatusHalt`) on broken preflight before Block 5 probes commit.            | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightAirlockTest` and `AirlockTestProtocolStatus` cleanly in memory.                  | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// AirlockTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                      // | || [A.3] DOC_TG    ||
func AirlockTestTriadGate(capVal uint32) AirlockTestStatus {                                                         // | || [A.3] FN_TG     ||
    if PreflightAirlockTest() != nil {                                                                               // | || [A.3] GATE_WIRE ||
        return AirlockTestStatusHalt                                                                                 // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return AirlockTestProtocolStatus(capVal)                                                                       // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=airlock_readiness@R10 | A.3=airlock_triad@R15 | A.4=test_airlock@R5       | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Emergence (Four-Section Race-Safe Go Unit Tests) | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestAirlockUnit_*` suites over 4-Tier T4 Phone <-> PC airlock.       | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves hygiene blocks, base-SHA256 drift locks, PC-final authority & live token mint hold exact.    | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestAirlockUnit`.                   | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestAirlockUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// TestAirlockUnit_Sec1_PassThroughOutboxAndAck tests Tier-1 notes, queries, outbox & ACK.                           // | || [A.4] DOC_S1    ||
func TestAirlockUnit_Sec1_PassThroughOutboxAndAck(t *testing.T) {                                                    // | || [A.4] FN_S1     ||
    cfg := newTestAirlockCfg(t)                                                                                      // | || [A.4] S1_01     ||
    st, err := substrate.InitAirlock(cfg)                                                                            // | || [A.4] S1_02     ||
    if err != nil || st.T4Posture != "CLEAR:AWAIT" {                                                                 // | || [A.4] S1_03     ||
        t.Fatalf("[SEC 1] InitAirlock failed: err=%v st=%+v", err, st)                                               // | || [A.4] S1_04     ||
    }                                                                                                                // | || [A.4] S1_05     ||
    noteReq := substrate.PhoneIngressRequest{                                                                        // | || [A.4] S1_06     ||
        Kind: "note", Title: "Walk Thought",                                                                         // | || [A.4] S1_07     ||
        Body: "Remember to wire FaithNet LAN HUD.", DeviceID: "pixel-9",                                             // | || [A.4] S1_08     ||
    }                                                                                                                // | || [A.4] S1_09     ||
    rec, err := substrate.SubmitPhoneRequest(cfg, noteReq)                                                           // | || [A.4] S1_10     ||
    if err != nil || rec.Tier != substrate.AirlockTierPassThrough || rec.T4State != "+1:CLEAR" ||                    // | || [A.4] S1_11     ||
        !substrate.FileExists(rec.ScratchpadPath) || !substrate.FileExists(rec.ReviewCopyPath) {                     // | || [A.4] S1_12     ||
        t.Fatalf("[SEC 1] Tier 1 note failed: err=%v rec=%+v", err, rec)                                             // | || [A.4] S1_13     ||
    }                                                                                                                // | || [A.4] S1_14     ||
    qRec, err := substrate.SubmitPhoneRequest(cfg, substrate.PhoneIngressRequest{                                    // | || [A.4] S1_15     ||
        Kind: "query", DeviceID: "pixel-9",                                                                          // | || [A.4] S1_16     ||
    })                                                                                                               // | || [A.4] S1_17     ||
    if err != nil || qRec.Tier != substrate.AirlockTierPassThrough ||                                                // | || [A.4] S1_18     ||
        !strings.Contains(qRec.Output, "\"inbox_count\":1") {                                                        // | || [A.4] S1_19     ||
        t.Fatalf("[SEC 1] Tier 1 query failed: err=%v rec=%+v", err, qRec)                                           // | || [A.4] S1_20     ||
    }                                                                                                                // | || [A.4] S1_21     ||
    outCard := substrate.OutboxMessage{                                                                              // | || [A.4] S1_22     ||
        Kind: "status_update", T4State: "+1:PROCEED", Priority: "high",                                              // | || [A.4] S1_23     ||
        Title: "Track 0 Green", Body: "189/189 CTest passed.",                                                       // | || [A.4] S1_24     ||
    }                                                                                                                // | || [A.4] S1_25     ||
    msg, err := substrate.SendPCMessageToPhone(cfg, substrate.OriginLocalPC, outCard)                                // | || [A.4] S1_26     ||
    if err != nil || msg.ID == "" {                                                                                  // | || [A.4] S1_27     ||
        t.Fatalf("[SEC 1] SendPCMessageToPhone failed: %v", err)                                                     // | || [A.4] S1_28     ||
    }                                                                                                                // | || [A.4] S1_29     ||
    ackReq := substrate.PhoneIngressRequest{                                                                         // | || [A.4] S1_30     ||
        Kind: "ack", OutboxID: msg.ID, DeviceID: "pixel-9", Body: "copy that",                                       // | || [A.4] S1_31     ||
    }                                                                                                                // | || [A.4] S1_32     ||
    ackRec, err := substrate.SubmitPhoneRequest(cfg, ackReq)                                                         // | || [A.4] S1_33     ||
    if err != nil || ackRec.T4State != "+1:CLEAR" || ackRec.Status != "ACKED" {                                      // | || [A.4] S1_34     ||
        t.Fatalf("[SEC 1] phone ack failed: err=%v rec=%+v", err, ackRec)                                            // | || [A.4] S1_35     ||
    }                                                                                                                // | || [A.4] S1_36     ||
    unacked, err := substrate.ListOutboxMessages(cfg, true, 10)                                                      // | || [A.4] S1_37     ||
    if err != nil || len(unacked) != 0 {                                                                             // | || [A.4] S1_38     ||
        t.Fatalf("[SEC 1] expected 0 unacked outbox cards, got %d err=%v", len(unacked), err)                        // | || [A.4] S1_39     ||
    }                                                                                                                // | || [A.4] S1_40     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestAirlockUnit_Sec2_BlocksSecretsTraversalZeroBrickAndRemoteApply enforces hygiene blocks.                       // | || [A.4] DOC_S2    ||
func TestAirlockUnit_Sec2_BlocksSecretsTraversalZeroBrickAndRemoteApply(t *testing.T) {                              // | || [A.4] FN_S2     ||
    cfg := newTestAirlockCfg(t)                                                                                      // | || [A.4] S2_01     ||
    if _, err := substrate.InitAirlock(cfg); err != nil {                                                            // | || [A.4] S2_02     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_03     ||
    }                                                                                                                // | || [A.4] S2_04     ||
    badRoots := []string{                                                                                            // | || [A.4] S2_05     ||
        "", "/", "/etc/airlock", "/tmp/repo/.agents/airlock",                                                        // | || [A.4] S2_06     ||
        "/tmp/repo/.git/airlock", "/run/media/professorseanex/Project/airlock",                                      // | || [A.4] S2_07     ||
    }                                                                                                                // | || [A.4] S2_08     ||
    for _, bad := range badRoots {                                                                                   // | || [A.4] S2_09     ||
        if err := substrate.ValidateAirlockRoot(bad); err == nil {                                                   // | || [A.4] S2_10     ||
            t.Fatalf("[SEC 2] expected ValidateAirlockRoot to reject %q", bad)                                       // | || [A.4] S2_11     ||
        }                                                                                                            // | || [A.4] S2_12     ||
    }                                                                                                                // | || [A.4] S2_13     ||
    badTargets := []string{                                                                                          // | || [A.4] S2_14     ||
        ".env", ".env.local", "../outside.txt", "/etc/passwd",                                                       // | || [A.4] S2_15     ||
        "scripture.rs", "src/scripture/cipher.rs", "_INCOMING/raw.txt", ".git/config",                               // | || [A.4] S2_16     ||
    }                                                                                                                // | || [A.4] S2_17     ||
    for _, target := range badTargets {                                                                              // | || [A.4] S2_18     ||
        req := substrate.PhoneIngressRequest{                                                                        // | || [A.4] S2_19A    ||
            Kind: "stage", TargetPath: target, ProposedContent: "payload",                                           // | || [A.4] S2_19     ||
        }                                                                                                            // | || [A.4] S2_19E    ||
        if rec, err := substrate.SubmitPhoneRequest(cfg, req); err != nil ||                                         // | || [A.4] S2_20     ||
            rec.Tier != substrate.AirlockTierBlocked {                                                               // | || [A.4] S2_21     ||
            t.Fatalf("[SEC 2] expected target %q blocked, got err=%v rec=%+v", target, err, rec)                     // | || [A.4] S2_22     ||
        }                                                                                                            // | || [A.4] S2_23     ||
    }                                                                                                                // | || [A.4] S2_24     ||
    nReq := substrate.PhoneIngressRequest{Kind: "note", Body: "clean\x00hidden"}                                     // | || [A.4] S2_25     ||
    if nullRec, err := substrate.SubmitPhoneRequest(cfg, nReq); err != nil ||                                        // | || [A.4] S2_26     ||
        nullRec.Tier != substrate.AirlockTierBlocked || nullRec.T4State != "NULL:HALT" {                             // | || [A.4] S2_27     ||
        t.Fatalf("[SEC 2] null byte smuggling not halted: %+v", nullRec)                                             // | || [A.4] S2_28     ||
    }                                                                                                                // | || [A.4] S2_29     ||
    bigReq := substrate.PhoneIngressRequest{                                                                         // | || [A.4] S2_30     ||
        Kind: "note", Body: strings.Repeat("A", substrate.DefaultAirlockMaxBytes+64),                                // | || [A.4] S2_31     ||
    }                                                                                                                // | || [A.4] S2_32     ||
    if bigRec, err := substrate.SubmitPhoneRequest(cfg, bigReq); err != nil ||                                       // | || [A.4] S2_33     ||
        bigRec.Tier != substrate.AirlockTierBlocked {                                                                // | || [A.4] S2_34     ||
        t.Fatalf("[SEC 2] oversize payload not blocked: %+v", bigRec)                                                // | || [A.4] S2_35     ||
    }                                                                                                                // | || [A.4] S2_36     ||
    bReq := substrate.PhoneIngressRequest{                                                                           // | || [A.4] S2_37A    ||
        Kind: "action", CmdArgs: []string{"wipefs", "-a", "/dev/nvme0n1"},                                           // | || [A.4] S2_37     ||
    }                                                                                                                // | || [A.4] S2_37E    ||
    brickRec, _ := substrate.SubmitPhoneRequest(cfg, bReq)                                                           // | || [A.4] S2_38     ||
    if brickRec.Tier != substrate.AirlockTierBlocked ||                                                              // | || [A.4] S2_39     ||
        brickRec.ActionRing != substrate.ActionRingZeroBrickCeiling {                                                // | || [A.4] S2_40     ||
        t.Fatalf("[SEC 2] Zero-Brick disk tool must be blocked in Ring 3: %+v", brickRec)                            // | || [A.4] S2_41     ||
    }                                                                                                                // | || [A.4] S2_42     ||
    sReq := substrate.PhoneIngressRequest{                                                                           // | || [A.4] S2_43A    ||
        Kind: "action", CmdArgs: []string{"sudo", "systemctl", "restart", "nginx"},                                  // | || [A.4] S2_43     ||
    }                                                                                                                // | || [A.4] S2_43E    ||
    sudoRec, err := substrate.SubmitPhoneRequest(cfg, sReq)                                                          // | || [A.4] S2_44     ||
    if err != nil || sudoRec.Tier != substrate.AirlockTierGatedAction ||                                             // | || [A.4] S2_45     ||
        sudoRec.ActionRing != substrate.ActionRingEscalationReview ||                                                // | || [A.4] S2_46     ||
        sudoRec.Status != substrate.GateStatusPending {                                                              // | || [A.4] S2_47     ||
        t.Fatalf("[SEC 2] non-bricking sudo must escalate to Ring 2: err=%v rec=%+v", err, sudoRec)                  // | || [A.4] S2_48     ||
    }                                                                                                                // | || [A.4] S2_49     ||
    sApr, err := substrate.DecideGateTicket(cfg, substrate.OriginLocalPC,                                            // | || [A.4] S2_50A    ||
        sudoRec.GateID, "approve", "ok")                                                                             // | || [A.4] S2_50     ||
    if err != nil || sApr.Status != substrate.GateStatusApproved ||                                                  // | || [A.4] S2_51A    ||
        !strings.Contains(sApr.Output, "maint=true") {                                                               // | || [A.4] S2_51     ||
        t.Fatalf("[SEC 2] PC approval of escalated sudo failed: err=%v rec=%+v", err, sApr)                          // | || [A.4] S2_52     ||
    }                                                                                                                // | || [A.4] S2_53     ||
    badSh := substrate.PhoneIngressRequest{                                                                          // | || [A.4] S2_54     ||
        Kind: "stage", Title: "Broken shell helper", TargetPath: "scripts/broken_probe.sh",                          // | || [A.4] S2_55     ||
        ProposedContent: "#!/usr/bin/env bash\nif true; then\n  echo missing_fi\n",                                  // | || [A.4] S2_56     ||
    }                                                                                                                // | || [A.4] S2_57     ||
    badRec, err := substrate.SubmitPhoneRequest(cfg, badSh)                                                          // | || [A.4] S2_58     ||
    if err != nil || badRec.Tier != substrate.AirlockTierStagedReview || badRec.Verified {                           // | || [A.4] S2_59     ||
        t.Fatalf("[SEC 2] broken script must stage verified=false: err=%v rec=%+v", err, badRec)                     // | || [A.4] S2_60     ||
    }                                                                                                                // | || [A.4] S2_61     ||
    liveSh := filepath.Join(cfg.RepoRoot, "scripts", "broken_probe.sh")                                              // | || [A.4] S2_62     ||
    if !substrate.FileExists(badRec.ReviewCopyPath) || substrate.FileExists(liveSh) {                                // | || [A.4] S2_63     ||
        t.Fatalf("[SEC 2] broken script must live in _PHONE_REVIEW/ only, never live repo")                          // | || [A.4] S2_64     ||
    }                                                                                                                // | || [A.4] S2_65     ||
    if vBad, err := substrate.VerifyStagedChange(cfg, badRec.StageID); err != nil || vBad.Passed {                   // | || [A.4] S2_66     ||
        t.Fatalf("[SEC 2] VerifyStagedChange must reject broken bash: err=%v rec=%+v", err, vBad)                    // | || [A.4] S2_67     ||
    }                                                                                                                // | || [A.4] S2_68     ||
    if _, err := substrate.DecideStagedChange(cfg, substrate.OriginLocalPC, badRec.StageID,                          // | || [A.4] S2_69     ||
        "apply", "should fail verify", false); err == nil {                                                          // | || [A.4] S2_70     ||
        t.Fatalf("[SEC 2] non-forced apply must fail when VerifyStagedChange fails")                                 // | || [A.4] S2_71     ||
    }                                                                                                                // | || [A.4] S2_72     ||
    cReq := substrate.PhoneIngressRequest{                                                                           // | || [A.4] S2_73     ||
        Kind: "stage", TargetPath: "docs/conflict_note.md",                                                          // | || [A.4] S2_74     ||
        ProposedContent: "<<<<<<< HEAD\nold\n=======\nnew\n>>>>>>> phone\n",                                         // | || [A.4] S2_75     ||
    }                                                                                                                // | || [A.4] S2_76     ||
    if cRec, err := substrate.SubmitPhoneRequest(cfg, cReq); err != nil || cRec.Verified {                           // | || [A.4] S2_77     ||
        t.Fatalf("[SEC 2] conflict markers must fail verification: err=%v rec=%+v", err, cRec)                       // | || [A.4] S2_78     ||
    }                                                                                                                // | || [A.4] S2_79     ||
    rem := substrate.OriginRemotePhone                                                                               // | || [A.4] S2_80     ||
    forged := substrate.OutboxMessage{Title: "forged"}                                                               // | || [A.4] S2_81A    ||
    if _, err := substrate.SendPCMessageToPhone(cfg, rem, forged); err == nil {                                      // | || [A.4] S2_81     ||
        t.Fatalf("[SEC 2] remote phone must not send PC outbox cards")                                               // | || [A.4] S2_82     ||
    }                                                                                                                // | || [A.4] S2_83     ||
    if _, err := substrate.DecideStagedChange(cfg, rem, "stg_1", "apply", "", false); err == nil {                   // | || [A.4] S2_84     ||
        t.Fatalf("[SEC 2] remote phone must not apply staged changes")                                               // | || [A.4] S2_85     ||
    }                                                                                                                // | || [A.4] S2_86     ||
    if _, err := substrate.DecideGateTicket(cfg, rem, "gate_1", "approve", ""); err == nil {                         // | || [A.4] S2_87     ||
        t.Fatalf("[SEC 2] remote phone must not approve gate tickets")                                               // | || [A.4] S2_88     ||
    }                                                                                                                // | || [A.4] S2_89     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestAirlockUnit_Sec3_BaseSHA256ConflictLockAndConstantTimeToken verifies token & drift lock.                      // | || [A.4] DOC_S3    ||
func TestAirlockUnit_Sec3_BaseSHA256ConflictLockAndConstantTimeToken(t *testing.T) {                                 // | || [A.4] FN_S3     ||
    cfg := newTestAirlockCfg(t)                                                                                      // | || [A.4] S3_01     ||
    if _, err := substrate.InitAirlock(cfg); err != nil {                                                            // | || [A.4] S3_02     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_03     ||
    }                                                                                                                // | || [A.4] S3_04     ||
    raw1, mask1, err := substrate.EnsureAirlockToken(cfg.AirlockRoot, false)                                         // | || [A.4] S3_05     ||
    if err != nil || !strings.HasPrefix(raw1, "cpisi_") || !strings.Contains(mask1, "...") {                         // | || [A.4] S3_06     ||
        t.Fatalf("[SEC 3] token init failed: err=%v mask=%s", err, mask1)                                            // | || [A.4] S3_07     ||
    }                                                                                                                // | || [A.4] S3_08     ||
    if !substrate.VerifyAirlockToken(cfg.AirlockRoot, raw1) ||                                                       // | || [A.4] S3_09     ||
        substrate.VerifyAirlockToken(cfg.AirlockRoot, raw1+"x") {                                                    // | || [A.4] S3_10     ||
        t.Fatalf("[SEC 3] VerifyAirlockToken mismatch")                                                              // | || [A.4] S3_11     ||
    }                                                                                                                // | || [A.4] S3_12     ||
    raw2, _, err := substrate.EnsureAirlockToken(cfg.AirlockRoot, true)                                              // | || [A.4] S3_13     ||
    if err != nil || raw2 == raw1 || substrate.VerifyAirlockToken(cfg.AirlockRoot, raw1) ||                          // | || [A.4] S3_14     ||
        !substrate.VerifyAirlockToken(cfg.AirlockRoot, raw2) {                                                       // | || [A.4] S3_15     ||
        t.Fatalf("[SEC 3] token rotation failed")                                                                    // | || [A.4] S3_16     ||
    }                                                                                                                // | || [A.4] S3_17     ||
    tracked := filepath.Join(cfg.RepoRoot, "docs", "spec.txt")                                                       // | || [A.4] S3_18     ||
    if err := os.MkdirAll(filepath.Dir(tracked), 0o755); err != nil {                                                // | || [A.4] S3_19     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_20     ||
    }                                                                                                                // | || [A.4] S3_21     ||
    if err := os.WriteFile(tracked, []byte("original-v1\n"), 0o644); err != nil {                                    // | || [A.4] S3_22     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_23     ||
    }                                                                                                                // | || [A.4] S3_24     ||
    stReq := substrate.PhoneIngressRequest{                                                                          // | || [A.4] S3_25     ||
        Kind: "stage", Title: "Update spec", TargetPath: "docs/spec.txt",                                            // | || [A.4] S3_26     ||
        ProposedContent: "phone-v2\n", Rationale: "clarify paragraph",                                               // | || [A.4] S3_27     ||
    }                                                                                                                // | || [A.4] S3_28     ||
    stgRec, err := substrate.SubmitPhoneRequest(cfg, stReq)                                                          // | || [A.4] S3_29     ||
    if err != nil || stgRec.Tier != substrate.AirlockTierStagedReview ||                                             // | || [A.4] S3_30     ||
        stgRec.BaseSHA256 == "" || !stgRec.Verified {                                                                // | || [A.4] S3_31     ||
        t.Fatalf("[SEC 3] stage failed: err=%v rec=%+v", err, stgRec)                                                // | || [A.4] S3_32     ||
    }                                                                                                                // | || [A.4] S3_33     ||
    revSlash := filepath.ToSlash(stgRec.ReviewCopyPath)                                                              // | || [A.4] S3_34     ||
    if !substrate.FileExists(stgRec.ReviewCopyPath) ||                                                               // | || [A.4] S3_35A    ||
        !strings.HasSuffix(revSlash, "_PHONE_REVIEW/docs/spec.txt") {                                                // | || [A.4] S3_35     ||
        t.Fatalf("[SEC 3] expected _PHONE_REVIEW/docs/spec.txt overlay, got %q",                                     // | || [A.4] S3_36A    ||
            stgRec.ReviewCopyPath)                                                                                   // | || [A.4] S3_36     ||
    }                                                                                                                // | || [A.4] S3_37     ||
    if liveBefore, _ := os.ReadFile(tracked); string(liveBefore) != "original-v1\n" {                                // | || [A.4] S3_38     ||
        t.Fatalf("[SEC 3] staging modified live repo file unexpectedly: %q", string(liveBefore))                     // | || [A.4] S3_39     ||
    }                                                                                                                // | || [A.4] S3_40     ||
    if err := os.WriteFile(tracked, []byte("pc-concurrent-edit\n"), 0o644); err != nil {                             // | || [A.4] S3_41     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_42     ||
    }                                                                                                                // | || [A.4] S3_43     ||
    det, err := substrate.InspectStagedChange(cfg, stgRec.StageID)                                                   // | || [A.4] S3_44     ||
    if err != nil || !det.BaseDrifted || !strings.Contains(det.DiffPreview, "live:docs/spec.txt") {                  // | || [A.4] S3_45     ||
        t.Fatalf("[SEC 3] expected BaseDrifted=true + diff preview, got err=%v det=%+v", err, det)                   // | || [A.4] S3_46     ||
    }                                                                                                                // | || [A.4] S3_47     ||
    if _, err := substrate.DecideStagedChange(cfg, substrate.OriginLocalPC, stgRec.StageID,                          // | || [A.4] S3_48     ||
        "apply", "no-force", false); err == nil {                                                                    // | || [A.4] S3_49     ||
        t.Fatalf("[SEC 3] expected drift conflict refusal without force")                                            // | || [A.4] S3_50     ||
    }                                                                                                                // | || [A.4] S3_51     ||
    appRec, err := substrate.DecideStagedChange(cfg, substrate.OriginLocalPC, stgRec.StageID,                        // | || [A.4] S3_52     ||
        "apply", "verified merge", true)                                                                             // | || [A.4] S3_53     ||
    if err != nil || appRec.Status != substrate.StageStatusApplied || appRec.OutboxID == "" {                        // | || [A.4] S3_54     ||
        t.Fatalf("[SEC 3] forced PC apply failed: err=%v rec=%+v", err, appRec)                                      // | || [A.4] S3_55     ||
    }                                                                                                                // | || [A.4] S3_56     ||
    if diskNow, _ := os.ReadFile(tracked); string(diskNow) != "phone-v2\n" {                                         // | || [A.4] S3_57     ||
        t.Fatalf("[SEC 3] applied disk content mismatch: %q", string(diskNow))                                       // | || [A.4] S3_58     ||
    }                                                                                                                // | || [A.4] S3_59     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestAirlockUnit_Sec4_GatedVerbsEphemeralTokenAndPreflight checks Ring-1/2B & live token.                          // | || [A.4] DOC_S4    ||
func TestAirlockUnit_Sec4_GatedVerbsEphemeralTokenAndPreflight(t *testing.T) {                                       // | || [A.4] FN_S4     ||
    cfg := newTestAirlockCfg(t)                                                                                      // | || [A.4] S4_01     ||
    if _, err := substrate.InitAirlock(cfg); err != nil {                                                            // | || [A.4] S4_02     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4_03     ||
    }                                                                                                                // | || [A.4] S4_04     ||
    safeReq := substrate.PhoneIngressRequest{                                                                        // | || [A.4] S4_05A    ||
        Kind: "action", ActionVerb: "watchman", DeviceID: "pixel-9",                                                 // | || [A.4] S4_05     ||
    }                                                                                                                // | || [A.4] S4_05E    ||
    safeRec, err := substrate.SubmitPhoneRequest(cfg, safeReq)                                                       // | || [A.4] S4_06     ||
    if err != nil || safeRec.Tier != substrate.AirlockTierGatedAction ||                                             // | || [A.4] S4_07     ||
        safeRec.ActionRing != substrate.ActionRingAutoSafeOrInstall ||                                               // | || [A.4] S4_08     ||
        safeRec.T4State != "+1:PROCEED" || safeRec.OutboxID == "" {                                                  // | || [A.4] S4_09     ||
        t.Fatalf("[SEC 4] Ring-1 safe verb failed: err=%v rec=%+v", err, safeRec)                                    // | || [A.4] S4_10     ||
    }                                                                                                                // | || [A.4] S4_11     ||
    instReq := substrate.PhoneIngressRequest{                                                                        // | || [A.4] S4_12     ||
        Kind: "action", DeviceID: "pixel-9",                                                                         // | || [A.4] S4_13A    ||
        CmdArgs: []string{"go", "install", "golang.org/x/tools/gopls@latest"},                                       // | || [A.4] S4_13     ||
    }                                                                                                                // | || [A.4] S4_14     ||
    instRec, err := substrate.SubmitPhoneRequest(cfg, instReq)                                                       // | || [A.4] S4_15     ||
    if err != nil || instRec.ActionRing != substrate.ActionRingAutoSafeOrInstall ||                                  // | || [A.4] S4_16     ||
        instRec.T4State != "+1:PROCEED" {                                                                            // | || [A.4] S4_17     ||
        t.Fatalf("[SEC 4] Ring-1 additive install failed: err=%v rec=%+v", err, instRec)                             // | || [A.4] S4_18     ||
    }                                                                                                                // | || [A.4] S4_19     ||
    inboxMD := filepath.Join(cfg.RepoRoot, "mobile_drop.md")                                                         // | || [A.4] S4_20     ||
    mdBody := "# Phone Drop\n\n```bash file:scripts/mobile_probe.sh\n" +                                             // | || [A.4] S4_21     ||
        "#!/usr/bin/env bash\necho hello_from_light_ide\n```\n"                                                      // | || [A.4] S4_22     ||
    if err := os.WriteFile(inboxMD, []byte(mdBody), 0o644); err != nil {                                             // | || [A.4] S4_23     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4_24     ||
    }                                                                                                                // | || [A.4] S4_25     ||
    ext1, err := substrate.IngestMarkdownFilesIntoAirlock(cfg, inboxMD, "mobile-inbox")                              // | || [A.4] S4_26     ||
    if err != nil || len(ext1) != 1 || !ext1[0].Verified ||                                                          // | || [A.4] S4_27A    ||
        !substrate.FileExists(ext1[0].ReviewCopyPath) {                                                              // | || [A.4] S4_27     ||
        t.Fatalf("[SEC 4] IngestMarkdownFiles first pass failed: err=%v recs=%+v",                                   // | || [A.4] S4_28A    ||
            err, ext1)                                                                                               // | || [A.4] S4_28     ||
    }                                                                                                                // | || [A.4] S4_29     ||
    ext2, err := substrate.IngestMarkdownFilesIntoAirlock(cfg, inboxMD, "mobile-inbox")                              // | || [A.4] S4_30     ||
    if err != nil || len(ext2) != 0 {                                                                                // | || [A.4] S4_31     ||
        t.Fatalf("[SEC 4] IngestMarkdownFilesIntoAirlock dedupe failed: err=%v recs=%+v", err, ext2)                 // | || [A.4] S4_32     ||
    }                                                                                                                // | || [A.4] S4_33     ||
    gReq := substrate.PhoneIngressRequest{                                                                           // | || [A.4] S4_34     ||
        Kind: "action", ActionVerb: "bridge-sync",                                                                   // | || [A.4] S4_35A    ||
        Rationale: "sync drive docs", DeviceID: "pixel-9",                                                           // | || [A.4] S4_35     ||
    }                                                                                                                // | || [A.4] S4_36     ||
    gateRec, err := substrate.SubmitPhoneRequest(cfg, gReq)                                                          // | || [A.4] S4_37     ||
    if err != nil || gateRec.T4State != "0:CATCH" || gateRec.Status != substrate.GateStatusPending {                 // | || [A.4] S4_38     ||
        t.Fatalf("[SEC 4] Tier-2B gate queue failed: err=%v rec=%+v", err, gateRec)                                  // | || [A.4] S4_39     ||
    }                                                                                                                // | || [A.4] S4_40     ||
    aprRec, err := substrate.DecideGateTicket(cfg, substrate.OriginLocalPC,                                          // | || [A.4] S4_41A    ||
        gateRec.GateID, "approve", "cleared")                                                                        // | || [A.4] S4_41     ||
    if err != nil || aprRec.Status != substrate.GateStatusApproved || aprRec.ExitCode != 0 {                         // | || [A.4] S4_42     ||
        t.Fatalf("[SEC 4] PC gate approve failed: err=%v rec=%+v", err, aprRec)                                      // | || [A.4] S4_43     ||
    }                                                                                                                // | || [A.4] S4_44     ||
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {                        // | || [A.4] S4_45     ||
        if r.Header.Get("x-goog-api-key") != "test-secret-only-on-pc" {                                              // | || [A.4] S4_46     ||
            w.WriteHeader(http.StatusUnauthorized)                                                                   // | || [A.4] S4_47     ||
            return                                                                                                   // | || [A.4] S4_48     ||
        }                                                                                                            // | || [A.4] S4_49     ||
        w.Header().Set("Content-Type", "application/json")                                                           // | || [A.4] S4_50     ||
        _, _ = w.Write([]byte("{\"name\":\"auth_tokens/ephemeral_test_123\"}"))                                      // | || [A.4] S4_51     ||
    }))                                                                                                              // | || [A.4] S4_52     ||
    defer srv.Close()                                                                                                // | || [A.4] S4_53     ||
    envP := filepath.Join(cfg.RepoRoot, ".env")                                                                      // | || [A.4] S4_54     ||
    _ = os.WriteFile(envP, []byte("GEMINI_API_KEY=test-secret-only-on-pc\n"), 0o600)                                 // | || [A.4] S4_55     ||
    t.Setenv("GEMINI_API_KEY", "")                                                                                   // | || [A.4] S4_56     ||
    cfg.LiveTokenEndpoint = srv.URL                                                                                  // | || [A.4] S4_57     ||
    cfg.HTTPClient = srv.Client()                                                                                    // | || [A.4] S4_58     ||
    dryRec, err := substrate.MintGeminiLiveEphemeralToken(cfg, true)                                                 // | || [A.4] S4_59     ||
    if err != nil || !dryRec.KeyPresent || dryRec.T4State != "+1:CLEAR" ||                                           // | || [A.4] S4_60     ||
        strings.Contains(dryRec.Note, "test-secret-only-on-pc") {                                                    // | || [A.4] S4_61     ||
        t.Fatalf("[SEC 4] live token dry-run failed or leaked secret: err=%v rec=%+v", err, dryRec)                  // | || [A.4] S4_62     ||
    }                                                                                                                // | || [A.4] S4_63     ||
    liveRec, err := substrate.MintGeminiLiveEphemeralToken(cfg, false)                                               // | || [A.4] S4_64     ||
    if err != nil || liveRec.TokenName != "auth_tokens/ephemeral_test_123" ||                                        // | || [A.4] S4_65     ||
        liveRec.T4State != "+1:PROCEED" {                                                                            // | || [A.4] S4_66     ||
        t.Fatalf("[SEC 4] live token mint failed: err=%v rec=%+v", err, liveRec)                                     // | || [A.4] S4_67     ||
    }                                                                                                                // | || [A.4] S4_68     ||
    common.AssertCheckPass(t, substrate.PreflightAirlock(), "PreflightAirlock")                                      // | || [A.4] S4_69     ||
    if !substrate.IsAirlockReady() {                                                                                 // | || [A.4] S4_70     ||
        t.Fatalf("[SEC 4] IsAirlockReady returned false")                                                            // | || [A.4] S4_71     ||
    }                                                                                                                // | || [A.4] S4_72     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestAirlockUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                        // | || [A.4] DOC_B4    ||
func TestAirlockUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                        // | || [A.4] FN_B4     ||
    if !IsAirlockTestReady() {                                                                                       // | || [A.4] B4_RDY    ||
        t.Fatal("IsAirlockTestReady returned false")                                                                 // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: 4-tier gating, hygiene, base_sha256 lock, PC-only actions & live token verified.",                   // | || [A.4] B4_LG1    ||
        airlockUnitSuiteName)                                                                                        // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `AirlockTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.        | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildAirlockTestProofSheet` releases `EarnedBaton = 1` strictly on `Validity > 0 && T4Verdict>=0`. | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildAirlockTestProofSheet synthesizes a 16-byte AirlockTestProofSheet once (1x) across Sec 1..4.                 // | || [A.5] DOC_PS1   ||
func BuildAirlockTestProofSheet(capVal uint32) AirlockTestProofSheet {                                               // | || [A.5] FN_PS     ||
    s1 := int8(AirlockTestStatusRollback)                                                                            // | || [A.5] PS_S1A    ||
    if VerifyAirlockTestCalipers() {                                                                                 // | || [A.5] PS_S1B    ||
        s1 = int8(AirlockTestStatusProceed)                                                                          // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(AirlockTestStatusRollback)                                                                            // | || [A.5] PS_S2A    ||
    if PreflightAirlockTest() == nil {                                                                               // | || [A.5] PS_S2B    ||
        s2 = int8(AirlockTestStatusProceed)                                                                          // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(AirlockTestTriadGate(capVal))                                                                         // | || [A.5] PS_S3     ||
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
    if s3 >= int8(AirlockTestStatusAwait) {                                                                          // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(AirlockTestStatusRollback)                                                                      // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(AirlockTestStatusProceed)                                                                    // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(AirlockTestStatusHalt) {                                                                    // | || [A.5] PS_VLD    ||
        validity = int8(AirlockTestStatusHalt)                                                                       // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(AirlockTestStatusRollback)                                                                     // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(AirlockTestStatusProceed)                                                                   // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(AirlockTestStatusAwait) {                                                        // | || [A.5] PS_SDD    ||
        soundness = int8(AirlockTestStatusAwait)                                                                     // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := AirlockTestErrFault                                                                                       // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(AirlockTestStatusAwait) {                                                               // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = AirlockTestErrOk                                                                                       // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(AirlockTestStatusHalt) {                                                                    // | || [A.5] PS_HLT    ||
        esc = AirlockTestErrTripwire                                                                                 // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return AirlockTestProofSheet{                                                                                    // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms phone staging stays inside `_PHONE_REVIEW/` and never mutates live repo.      : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightAirlockTest`, `AirlockTestTriadGate`, `DAR_MAP` & `5`  : || [A.6] INTERMED  ||
// ||   :   `TestAirlockUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).             : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving 4-Tier airlock,        : || [A.6] ENGINE    ||
// ||   :   drift locks & live token mint with 16B `AirlockTestProofSheet` baton sealing under `-race`.                 : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=5 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Airlock Unit Port      || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec | [C.2] PROJECT T4 | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS       || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 PORT ]-----+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    Exec Port     : `BuildAirlockTestFlightCard`, `ExecuteAirlockTestProbe`, `IsAirlockTestReady`.| || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] Safe-Stop 4   : 4 T4 exit positions & Double-Rail/Tryte5 projections (`243..249`).            | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  Module Seal   : `AirlockTestModuleID` + `AirlockTestSealed` earned joint baton constant.      | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  Commit Gate   : `CanCommitAirlockTest` / `CommitAirlockTest` + `@closing_contract`.           | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] Witness & Key : Tri-audience WHY, 4 witness states & derived ALGO-02 V2 3rd key.              | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Gated Flight Card & Readiness Port | Z=0 EXEC ]---------------------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildAirlockTestProofSheet` once (1x), stamps `AirlockTestFlightCard` & readiness.    | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite commits until Block 4 clears `>= AirlockTestStatusAwait`.       | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildAirlockTestFlightCard`, `ExecuteAirlockTestProbe`, `IsAirlockTestReady`, `AirlockTestLabel`.  | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildAirlockTestFlightCard populates an AirlockTestFlightCard once (1x) from Block 4 A.5.                         // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running preflight.                             // | || [C.1] DOC_FC2   ||
func BuildAirlockTestFlightCard(capVal uint32) AirlockTestFlightCard {                                               // | || [C.1] FN_FC     ||
    ps := BuildAirlockTestProofSheet(capVal)                                                                         // | || [C.1] FC_GATE   ||
    card := AirlockTestFlightCard{                                                                                   // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteAirlockTestProbe gates suite runs once (1x) through Block 4 A.5 Proof Sheet.                               // | || [C.1] DOC_EX    ||
// Returns ErrAirlockTestPrecondition [E-AIRT-0901..0902] when Proof Sheet refuses baton.                            // | || [C.1] DOC_EX2   ||
func ExecuteAirlockTestProbe(capVal uint32) (AirlockTestStatus, error) {                                             // | || [C.1] FN_EX     ||
    ps := BuildAirlockTestProofSheet(capVal)                                                                         // | || [C.1] EX_GATE   ||
    st := AirlockTestStatus(ps.T4Verdict)                                                                            // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrAirlockTestPrecondition                                                                        // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsAirlockTestReady returns true when BuildAirlockTestProofSheet earns a non-zero baton.                           // | || [C.1] DOC_RDY   ||
func IsAirlockTestReady() bool {                                                                                     // | || [C.1] FN_RDY    ||
    return BuildAirlockTestProofSheet(AirlockTestIdealCap).EarnedBaton != 0                                          // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// AirlockTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                       // | || [C.1] DOC_STS   ||
func AirlockTestStatusLabel() string {                                                                               // | || [C.1] FN_STS    ||
    if IsAirlockTestReady() {                                                                                        // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact unit-bench verdicts without silent masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 5 airlock tests pass under `-race` proving 4-Tier staging & token safety )      | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Healthy MIN-cap fallback standby before live Airlock HTTP/LAN operation )           | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Failing staging overlay, drift lock, or token check stops promotion cleanly )       | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken caliper or failed PreflightAirlockTest locks suite gate closed safely )      | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectAirlockTestRailLabel projects an AirlockTestFlightCard onto its Double-Rail label.                         // | || [C.2] DOC_PRL   ||
func ProjectAirlockTestRailLabel(card AirlockTestFlightCard) string {                                                // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(AirlockTestStatusHalt) {                                           // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(AirlockTestStatusRollback) {                                                             // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(AirlockTestStatusAwait) {                                                                // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectAirlockTestTryte5 projects an AirlockTestFlightCard onto its Tryte5 sentinel (243..249).                   // | || [C.2] DOC_PT5   ||
func ProjectAirlockTestTryte5(card AirlockTestFlightCard) uint8 {                                                    // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(AirlockTestStatusHalt) {                                           // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(AirlockTestStatusRollback) {                                                             // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(AirlockTestStatusAwait) {                                                                // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `AirlockTestModuleID` matching Block 1 `@id` and `AirlockTestSealed` baton constant.      | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// AirlockTestModuleID publishes the dot-separated test bench identity matching Block 1 @id.                         // | || [C.3] DOC_ID    ||
const AirlockTestModuleID string = "test.unit.substrate.airlock"                                                     // | || [C.3] SEAL_ID   ||
// AirlockTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                       // | || [C.3] DOC_SLD   ||
const AirlockTestSealed uint32 = 1                                                                                 // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitAirlockTest`/`CommitAirlockTest` and declares `@closing_contract`.| || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitAirlockTest` checks POD pins in O(1); `CommitAirlockTest` returns `(FlightCard, error)`.  | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitAirlockTest returns true strictly when card satisfies Commit Law invariants cleanly.                     // | || [C.4] DOC_CAN   ||
func CanCommitAirlockTest(card AirlockTestFlightCard) bool {                                                         // | || [C.4] FN_CAN    ||
    return AirlockTestSealed == 1 && AirlockTestModuleID != "" &&                                                    // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(AirlockTestStatusAwait) && card.Reserved == 0                    // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitAirlockTest verifies CanCommitAirlockTest before returning the verified FlightCard.                         // | || [C.4] DOC_CMT   ||
func CommitAirlockTest(card AirlockTestFlightCard) (AirlockTestFlightCard, error) {                                  // | || [C.4] FN_CMT    ||
    if !CanCommitAirlockTest(card) {                                                                                 // | || [C.4] CMT_CHK   ||
        return AirlockTestFlightCard{}, ErrAirlockTestPrecondition                                                   // | || [C.4] CMT_ERR   ||
    }                                                                                                                // | || [C.4] CMT_END   ||
    return card, nil                                                                                               // ==| || [C.4] CMT_OK    ||
}                                                                                                                    // | || [C.4] FN_CMTE   ||
// || | Commit Law: Commits ONLY on pass_on (+1:PROCEED) or rest (0:AWAIT); refuses -1/NULL back to Block 1 ruler.      | || [C.4] CMT_LAW   ||
// || | @closing_contract class=go_closing.unit_test | archetype=go_test_suite | role=unit_test_suite                   | || [C.4] CONTRACT  ||
// || | @closing_contract+ lifecycle=test_runner | flight_card=true | readiness_probe=true | module_id=true             | || [C.4] CONTRACT+ ||
// || | @closing_contract+ t4_state=+1:PROCEED | t4_positions=4 | double_rail=true | triple_rail=true                   | || [C.4] CONTR_3   ||
// || | @closing_contract+ proof_bound=true | commit_mode=pass_on | witness_states=4 | third_key=true                   | || [C.4] CONTR_4   ||
// || | @closing_contract+ zero_deps=true | cgo=false | no_leak=true | audience=tri | schema_tier=standard              | || [C.4] CONTR_5   ||
// || | @closing_contract+ subsections=4 | groups=4                                                                     | || [C.4] CONTR_6   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.4] END       ||
// ||   + - [ C.5: [WITNESS] Tri-Audience WHY, 4 Witness Statements & 3rd Key | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [C.5] WITNESS   ||
// ||   : For Everyday Builders: Confirms phone staging stays inside `_PHONE_REVIEW/` and never mutates live repo.      : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_test`.           : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Go 1.26 unit-test closing port publishing `AirlockTestModuleID`: || [C.5] ENGINE    ||
// ||   :   `AirlockTestSealed`, `AirlockTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.                          : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` tests & preflight clear; AirlockTestFlightCard commits live. : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : MIN-cap fallback probe holds calmly at rest before live airlock run.       : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches drift or token violation.  : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken caliper or failed PreflightAirlockTest locks suite closed safely.   : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Nehemiah 13:20 (open:WEB) [C52.58[-+-00]]                                                : || [C.5] THIRD_REF ||
// ||   :   "So the merchants and sellers of all kind of wares lodged outside of Jerusalem once or twice."              : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
