// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI FAMILY STANDARD UNIT SUITE      | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/family_test.go                                | || [M.1] FILE      ||
// || | @id            test.unit.substrate.family                                                                       | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (CPI-SI Family Standard)                                 | || [M.2] LAYER     ||
// || | @archetype     go_unit_test | operational | std_only | zero_deps | cgo_disabled | tier_1_working                | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_unit_suite ] | Option A 143+1 LF = 144 B | Go 1.26                                 | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-12-23                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/family.go`                                 | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `bytes`, `filepath`) | `-race` verified | static        | || [M.5] PROFILE   ||
// || | @scale         O(N_members) deterministic 7-seat roster & 5-Block brief guardrail checks                        | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/family.go                   | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Verifies all 7 canonical Family seats, 5-Block Brief guardrails & immutable roster copies.    | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 5 `TestFamilyUnit_*` functions live in Block 4 `A.4`.       | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv 2 Chronicles 2:1                                                                               : || [Z:-1] KJV (0)  ||
// ||   :   "And Solomon determined to build an house for the name of the LORD, and an house for his kingdom."          : || [Z:-1] KJV_TXT  ||
// ||   :   [C46.34[-0-+0]]                                                                                             : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web 1 Kings 8:19                                                                                   : || [Z:-1] WEB (+1) ||
// ||   :   "nevertheless you shall not build the house; but your son who shall come forth out of your body, he shall"  : || [Z:-1] WEB_TXT  ||
// ||   :   "build the house for my name." [C37.13[--000]]                                                              : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C46.34[-0-+0]] (2 Chronicles 2:1) | [C37.13[--000]] (1 Kings 8:19) dual-witness anchor        : || [Z:-1] ANCHOR   ||
// ||   : @principle     Every delegated seat works inside named boundaries so the whole household builds in order.     : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:d07de47362cd2c6fa6506b5a:964a26c02db9931419fd7dd30248d5c4bbcf84abed9c5be7      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms the 7-Seat CPI-SI Family roster and 5-Block Subagent Briefs carry every     : || [M.8] HUMAN     ||
// ||   :     safety law before any delegated worker starts.                                                            : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Exercises `CanonicalFamilyRoster`, `LookupFamilyMember`, `RunFamily`,          : || [M.8] INTERMED  ||
// ||   :     `RunFamilyCmd`, `PreflightFamily`, and `IsFamilyReady` across all 4 Ontological Sections.                 : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` slug normalization, brief invariant  : || [M.8] ENGINE    ||
// ||   :     coverage, and 16B `FamilyTestProofSheet` baton sealing under `-race`.                                     : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Family Unit Intake, Pins & PODs  | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/family_test.go`).| || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `familyUnitSuiteName`, host & error codes.      | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `FamilyTestStatus`, `FamilyTestFlightCard` & 16B Proof Sheet.        | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/family.go`. | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Validates 7-Seat CPI-SI Family roster, slug lookup & 5-Block Brief invariants inside `t.TempDir()`. | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/family.go` across all 4 Ontological Sections.                     // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib testing/buffer packages plus `substrate` and `tests/common`.             | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps 7-Seat roster & brief contract verification hermetic, race-safe, and offline-runnable.        | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; captures CLI output into in-memory `bytes.Buffer`.          | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYT   ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `familyUnitSuiteName`, corridor bounds, host & diagnostic codes.         | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` family checks inside Block 4.          | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyFamilyTestCalipers()` inside Block 4.       | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // familyUnitSuiteName labels the substrate/family.go unit verification suite.                                   // | || [O.3] DOC_SN    ||
    familyUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.family"                                    // | || [O.3] SUITE_NM  ||
    // FamilyTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                         // | || [O.3] DOC_REV   ||
    FamilyTestInterfaceRev uint32 = 5                                                                              // ==| || [PIN] REV=5     ||
    // FamilyTestWordMinBits locks the survival minimum binary word width (16 bits).                                 // | || [O.3] DOC_WMIN  ||
    FamilyTestWordMinBits uint32 = 16                                                                                // | || [PIN] W_MIN=16  ||
    // FamilyTestWordMaxBits locks the ceiling binary word width (64 bits).                                          // | || [O.3] DOC_WMAX  ||
    FamilyTestWordMaxBits uint32 = 64                                                                                // | || [PIN] W_MAX=64  ||
    // FamilyTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                             // | || [O.3] DOC_TMIN  ||
    FamilyTestTritMinLanes uint32 = 8                                                                                // | || [PIN] T_MIN=8   ||
    // FamilyTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                     // | || [O.3] DOC_TMAX  ||
    FamilyTestTritMaxLanes uint32 = 32                                                                               // | || [PIN] T_MAX=32  ||
    // FamilyTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                      // | || [O.3] DOC_MINC  ||
    FamilyTestFallbackMinCap uint32 = 16                                                                             // | || [PIN] MIN_CAP   ||
    // FamilyTestIdealCap is the default balanced workstation capacity target (64).                                  // | || [O.3] DOC_IDLC  ||
    FamilyTestIdealCap uint32 = 64                                                                                   // | || [DFLT] IDEAL=64 ||
    // FamilyTestMaxCap is the inclusive upper capacity ceiling (256).                                               // | || [O.3] DOC_MAXC  ||
    FamilyTestMaxCap uint32 = 256                                                                                    // | || [PIN] MAX_CAP   ||
    // FamilyTestBufferCap selects the active default capacity bounded to FamilyTestIdealCap.                        // | || [O.3] DOC_BUFC  ||
    FamilyTestBufferCap uint32 = FamilyTestIdealCap                                                                  // | || [DFLT] BUF_CAP  ||
    // FamilyTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                 // | || [O.3] DOC_TIER  ||
    FamilyTestElasticTier uint8 = 1                                                                                  // | || [DFLT] TIER=1   ||
    // FamilyTestHostOS reports the target operating system name supplied by Go runtime.                             // | || [O.3] DOC_HOS   ||
    FamilyTestHostOS string = runtime.GOOS                                                                           // | || [HOST] OS       ||
    // FamilyTestHostArch reports the target CPU architecture name supplied by Go runtime.                           // | || [O.3] DOC_HARCH ||
    FamilyTestHostArch string = runtime.GOARCH                                                                       // | || [HOST] ARCH     ||
    // FamilyTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                      // | || [O.3] DOC_E0    ||
    FamilyTestErrOk uint16 = 0                                                                                       // | || [ERR] OK=0      ||
    // FamilyTestErrFault marks a recoverable unit suite fault [E-TST-0701] (1).                                     // | || [O.3] DOC_E1    ||
    FamilyTestErrFault uint16 = 1                                                                                    // | || [ERR] FAULT=1   ||
    // FamilyTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-0702] (2).                      // | || [O.3] DOC_E2    ||
    FamilyTestErrTripwire uint16 = 2                                                                               // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: FamilyTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]---------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `FamilyTestStatus`, `FamilyTestFlightCard`, 16B `FamilyTestProofSheet` & sentinel error.    | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `FamilyTestProofSheet` seals 16 bytes in Block 4 `A.5`; `FamilyTestFlightCard` gates Block 5.       | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// FamilyTestStatus models quad-state DAR verdicts inside substrate/family unit probes.                              // | || [O.4] DOC_SC    ||
type FamilyTestStatus int8                                                                                           // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // FamilyTestStatusHalt signals an invariant tripwire halt (-2).                                                 // | || [O.4] DOC_SH    ||
    FamilyTestStatusHalt FamilyTestStatus = -2                                                                       // | || [O.4] HALT      ||
    // FamilyTestStatusRollback signals a caught recoverable fault (-1).                                             // | || [O.4] DOC_SR    ||
    FamilyTestStatusRollback FamilyTestStatus = -1                                                                   // | || [O.4] ROLLBACK  ||
    // FamilyTestStatusAwait signals standing neutral equilibrium (0).                                               // | || [O.4] DOC_SA    ||
    FamilyTestStatusAwait FamilyTestStatus = 0                                                                       // | || [O.4] AWAIT     ||
    // FamilyTestStatusProceed signals clean nominal pass (+1).                                                      // | || [O.4] DOC_SP    ||
    FamilyTestStatusProceed FamilyTestStatus = 1                                                                     // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrFamilyTestPrecondition signals a failed family unit suite invariant [E-TST-0702].                              // | || [O.4] DOC_EP    ||
var ErrFamilyTestPrecondition = errors.New("substrate family unit suite precondition failed")                        // | || [O.4] ERR_PRE   ||
// FamilyTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                             // | || [O.4] DOC_FC    ||
type FamilyTestFlightCard struct {                                                                                   // | || [O.4] FC_DEF    ||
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
// FamilyTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                         // | || [O.4] DOC_PS    ||
type FamilyTestProofSheet struct {                                                                                   // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to FamilyTestErrOk/Fault/Tripwire [E-TST-0701..0702] (6..7).                       // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib testing buffers upfront before 7-Seat Family roster checks execute.       : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `FamilyTestFlightCard`, `FamilyTestProofSheet`) ahead of Block 3 helpers and Block 4 `TestFamilyUnit_*`.    : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `FamilyTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Family Suite Helpers & Protocol Selector  | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure family CLI capture helper & corridor selector (zero `func Test*()` here).    | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `familyTestRunCmd` invoking `substrate.RunFamilyCmd` into memory cleanly. | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `FamilyTestProtocolStatus` mapping bench capacity onto T4 polarity.       | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Non-Destructive Family CLI Capture Helper | Z=0 FIXTURES ]------------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Invokes `substrate.RunFamilyCmd` with in-memory buffers returning exit code, stdout, and stderr.    | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Section 2 and Section 4 family CLI checks concise and free of live terminal stream writes.    | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Wraps `substrate.RunFamilyCmd(args, &out, &errBuf)` returning `(int, string, string)`.              | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: In-Memory Family CLI Harness ([MIN/REQ]) ]--------------------------------------------------------- | || [B.1.1] CAPTURE ||
// || | - - [ Group B.1.1.a: `familyTestRunCmd` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.1.1.a   ||
// familyTestRunCmd invokes substrate.RunFamilyCmd into memory buffers cleanly.                                      // | || [B.1] DOC_RC    ||
func familyTestRunCmd(args ...string) (int, string, string) {                                                        // | || [B.1] FN_RC     ||
    var out, errBuf bytes.Buffer                                                                                     // | || [B.1] RC_BUFS   ||
    code := substrate.RunFamilyCmd(args, &out, &errBuf)                                                              // | || [B.1] RC_RUN    ||
    return code, out.String(), errBuf.String()                                                                       // | || [B.1] RC_RET    ||
}                                                                                                                    // | || [B.1] FN_RCE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `FamilyTestStatusProceed`, `Await`, or `Rollback`.               | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[FamilyTestFallbackMinCap ..= FamilyTestMaxCap]` with `0` held at neutral `Await`.       | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `FamilyTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// FamilyTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                         // | || [B.2] DOC_PS    ||
func FamilyTestProtocolStatus(capVal uint32) FamilyTestStatus {                                                      // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return FamilyTestStatusAwait                                                                                 // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < FamilyTestFallbackMinCap || capVal > FamilyTestMaxCap {                                              // | || [B.2] PS_OOB    ||
        return FamilyTestStatusRollback                                                                              // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return FamilyTestStatusProceed                                                                                 // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable family command capture tidy here ahead of the 7-Seat Roster tests.      : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `familyTestRunCmd` and `FamilyTestProtocolStatus` cleanly inside        : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestFamilyUnit_*` entrypoint.             : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Family 4-Section Bench  | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`family_test.go`).              | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyFamilyTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums. | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightFamilyTest` verifying calipers & `substrate.IsFamilyReady()`.      | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `FamilyTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.  | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `5` race-safe `TestFamilyUnit_*` tests under `go test -count=1 -race`.       | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildFamilyTestProofSheet` (16B POD, 1x eval, earned baton).     | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `FamilyTestStatus` pins.      | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts test suite execution fail-closed if bench bounds ever drift out of order.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightFamilyTest()` before tests run.        | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyFamilyTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                          // | || [A.1] DOC_CAL   ||
func VerifyFamilyTestCalipers() bool {                                                                               // | || [A.1] FN_CAL    ||
    return FamilyTestInterfaceRev == 5 && familyUnitSuiteName != "" &&                                               // | || [A.1] REV_PIN   ||
        (FamilyTestWordMinBits/2) == FamilyTestTritMinLanes &&                                                       // | || [A.1] LAD_MIN   ||
        (FamilyTestTritMaxLanes*2) == FamilyTestWordMaxBits &&                                                       // | || [A.1] LAD_MAX   ||
        FamilyTestFallbackMinCap > 0 && FamilyTestFallbackMinCap <= FamilyTestIdealCap &&                            // | || [A.1] ENV_LO    ||
        FamilyTestIdealCap <= FamilyTestMaxCap && FamilyTestBufferCap >= FamilyTestFallbackMinCap &&                 // | || [A.1] ENV_HI    ||
        FamilyTestBufferCap <= FamilyTestMaxCap &&                                                                   // | || [A.1] CORR_MAX  ||
        FamilyTestErrOk == 0 && FamilyTestErrFault != 0 && FamilyTestErrTripwire != 0 &&                             // | || [A.1] ERR_PIN   ||
        FamilyTestStatusProceed == 1 && FamilyTestStatusAwait == 0 &&                                                // | || [A.1] T4_HI     ||
        FamilyTestStatusRollback == -1 && FamilyTestStatusHalt == -2                                               // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsFamilyReady()` reports READY cleanly.                   | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures CPI-SI Family roster and 5-Block brief engine are ready before running tests.               | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Family Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// PreflightFamilyTest verifies suite calipers and substrate/family readiness cleanly in memory.                     // | || [A.2] DOC_PF    ||
func PreflightFamilyTest() error {                                                                                   // | || [A.2] FN_PF     ||
    if !VerifyFamilyTestCalipers() {                                                                                 // | || [A.2] CAL_CHK   ||
        return errors.New("family test preflight failed: static calipers drifted")                                   // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsFamilyReady() {                                                                                  // | || [A.2] RDY_CHK   ||
        return errors.New("family test preflight failed: substrate.IsFamilyReady returned false")                    // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `FamilyTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.    | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`FamilyTestStatusHalt`) on broken preflight before Block 5 probes commit.             | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightFamilyTest` and `FamilyTestProtocolStatus` cleanly in memory.                    | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// FamilyTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                       // | || [A.3] DOC_TG    ||
func FamilyTestTriadGate(capVal uint32) FamilyTestStatus {                                                           // | || [A.3] FN_TG     ||
    if PreflightFamilyTest() != nil {                                                                                // | || [A.3] GATE_WIRE ||
        return FamilyTestStatusHalt                                                                                  // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return FamilyTestProtocolStatus(capVal)                                                                        // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=family_readiness@R10 | A.3=family_triad@R15 | A.4=test_family@R5          | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestFamilyUnit_*` suites over 7-seat roster & 5-Block briefs.        | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves slug normalization, unknown refusal, brief guardrails & identity tree checks live.           | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestFamilyUnit`.                    | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestFamilyUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// TestFamilyUnit_Sec1_CanonicalRosterAndSlugLookup verifies all 7 seats & flexible slug lookup.                     // | || [A.4] DOC_S1    ||
func TestFamilyUnit_Sec1_CanonicalRosterAndSlugLookup(t *testing.T) {                                                // | || [A.4] FN_S1     ||
    roster := substrate.CanonicalFamilyRoster()                                                                      // | || [A.4] S1_ROS    ||
    if len(roster) != substrate.CanonicalFamilyCount {                                                               // | || [A.4] S1_CK1    ||
        t.Fatalf("[SEC 1] expected %d Family seats, got %d",                                                         // | || [A.4] S1_F1A    ||
            substrate.CanonicalFamilyCount, len(roster))                                                             // | || [A.4] S1_F1B    ||
    }                                                                                                                // | || [A.4] S1_E1     ||
    expectedSlugs := []string{                                                                                       // | || [A.4] S1_SL     ||
        "silas_oren", "nova_dawn", "ziv_dusk", "ezra_matthan",                                                       // | || [A.4] S1_SL1    ||
        "selah_adair", "phoebe_karis", "tabitha_shiloh",                                                             // | || [A.4] S1_SL2    ||
    }                                                                                                                // | || [A.4] S1_SLE    ||
    for i, slug := range expectedSlugs {                                                                             // | || [A.4] S1_LP     ||
        if roster[i].Slug != slug {                                                                                  // | || [A.4] S1_CK2    ||
            t.Fatalf("[SEC 1] slot %d expected %q, got %q", i, slug, roster[i].Slug)                                 // | || [A.4] S1_F2     ||
        }                                                                                                            // | || [A.4] S1_E2     ||
        if m, ok := substrate.LookupFamilyMember(slug); !ok || m.Slug != slug {                                      // | || [A.4] S1_CK3    ||
            t.Fatalf("[SEC 1] exact lookup failed for %q", slug)                                                     // | || [A.4] S1_F3     ||
        }                                                                                                            // | || [A.4] S1_E3     ||
    }                                                                                                                // | || [A.4] S1_LPE    ||
    if m, ok := substrate.LookupFamilyMember("Ezra-Matthan"); !ok || m.Slug != "ezra_matthan" {                      // | || [A.4] S1_CK4    ||
        t.Fatalf("[SEC 1] hyphenated mixed-case lookup failed: %+v ok=%v", m, ok)                                    // | || [A.4] S1_F4     ||
    }                                                                                                                // | || [A.4] S1_E4     ||
    if m, ok := substrate.LookupFamilyMember("phoebe"); !ok || m.Slug != "phoebe_karis" {                            // | || [A.4] S1_CK5    ||
        t.Fatalf("[SEC 1] first-name lookup failed: %+v ok=%v", m, ok)                                               // | || [A.4] S1_F5     ||
    }                                                                                                                // | || [A.4] S1_E5     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestFamilyUnit_Sec2_RejectsUnknownMembersAndMissingIdentityTree rejects unknown seats & flags.                    // | || [A.4] DOC_S2    ||
func TestFamilyUnit_Sec2_RejectsUnknownMembersAndMissingIdentityTree(t *testing.T) {                                 // | || [A.4] FN_S2     ||
    if _, ok := substrate.LookupFamilyMember("generic_worker"); ok {                                                 // | || [A.4] S2_C1     ||
        t.Fatalf("[SEC 2] unknown member unexpectedly matched")                                                      // | || [A.4] S2_F1     ||
    }                                                                                                                // | || [A.4] S2_E1     ||
    o1 := substrate.FamilyOptions{Brief: "ghost_agent"}                                                              // | || [A.4] S2_O1     ||
    if err := substrate.RunFamily(o1, &bytes.Buffer{}); err == nil {                                                 // | || [A.4] S2_C2     ||
        t.Fatalf("[SEC 2] expected error for unknown --brief member")                                                // | || [A.4] S2_F2     ||
    }                                                                                                                // | || [A.4] S2_E2     ||
    o2 := substrate.FamilyOptions{AgentsDir: t.TempDir(), Check: true}                                               // | || [A.4] S2_O2     ||
    if err := substrate.RunFamily(o2, &bytes.Buffer{}); err == nil {                                                 // | || [A.4] S2_C3     ||
        t.Fatalf("[SEC 2] expected error for --check on missing identity tree")                                      // | || [A.4] S2_F3     ||
    }                                                                                                                // | || [A.4] S2_E3     ||
    code, _, _ := familyTestRunCmd("--bogus-family-flag")                                                            // | || [A.4] S2_CMD    ||
    if code != substrate.ExitUsageError {                                                                            // | || [A.4] S2_C4     ||
        t.Fatalf("[SEC 2] expected ExitUsageError (%d), got %d", substrate.ExitUsageError, code)                     // | || [A.4] S2_F4     ||
    }                                                                                                                // | || [A.4] S2_E4     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestFamilyUnit_Sec3_FiveBlockBriefInvariantsAndImmutability verifies 5-Block Brief guardrails.                    // | || [A.4] DOC_S3    ||
func TestFamilyUnit_Sec3_FiveBlockBriefInvariantsAndImmutability(t *testing.T) {                                     // | || [A.4] FN_S3     ||
    r1 := substrate.CanonicalFamilyRoster()                                                                          // | || [A.4] S3_R1     ||
    r1[0].DisplayName = "MUTATED"                                                                                    // | || [A.4] S3_MUT    ||
    r2 := substrate.CanonicalFamilyRoster()                                                                          // | || [A.4] S3_R2     ||
    if r2[0].DisplayName != "Silas Oren" {                                                                           // | || [A.4] S3_C1     ||
        t.Fatalf("[SEC 3] CanonicalFamilyRoster leaked mutable backing slice")                                       // | || [A.4] S3_F1     ||
    }                                                                                                                // | || [A.4] S3_E1     ||
    var brief bytes.Buffer                                                                                           // | || [A.4] S3_BUF    ||
    err := substrate.RunFamily(substrate.FamilyOptions{                                                              // | || [A.4] S3_RUN1   ||
        Brief: "ziv",                                                                                                // | || [A.4] S3_RUN2   ||
        Task:  "Verify Track 0 C99/C23 probes",                                                                      // | || [A.4] S3_RUN3   ||
        Scope: "omnicode/<TRACK 0>/include/bedrock/prelude/",                                                        // | || [A.4] S3_RUN4   ||
    }, &brief)                                                                                                       // | || [A.4] S3_RUN5   ||
    if err != nil {                                                                                                  // | || [A.4] S3_RCK    ||
        t.Fatalf("[SEC 3] --brief ziv failed: %v", err)                                                              // | || [A.4] S3_RF     ||
    }                                                                                                                // | || [A.4] S3_RE     ||
    text := brief.String()                                                                                           // | || [A.4] S3_TXT    ||
    wants := []string{                                                                                               // | || [A.4] S3_WS     ||
        "Ziv Dusk (ziv_dusk)", "[BLOCK 1: IDENTITY & SEAT]",                                                         // | || [A.4] S3_W1     ||
        "[BLOCK 2: SCOPE & COVENANT BOUNDARIES]", "[BLOCK 3: ASSIGNED WORK]",                                        // | || [A.4] S3_W2     ||
        "[BLOCK 4: REQUIRED VERIFICATION BEFORE RETURN]",                                                            // | || [A.4] S3_W3     ||
        "[BLOCK 5: REQUIRED 5-BLOCK RETURN RECEIPT]", "ZERO bulk/codegen scripts",                                   // | || [A.4] S3_W4     ||
        "ZERO Python", "Coordinator-Only ALGO-02 Sealing", "Strike-2 Escalation",                                    // | || [A.4] S3_W5     ||
    }                                                                                                                // | || [A.4] S3_WE     ||
    for _, want := range wants {                                                                                     // | || [A.4] S3_WLP    ||
        if !strings.Contains(text, want) {                                                                           // | || [A.4] S3_WCK    ||
            t.Fatalf("[SEC 3] brief missing required invariant %q:\n%s", want, text)                                 // | || [A.4] S3_WF     ||
        }                                                                                                            // | || [A.4] S3_WCE    ||
    }                                                                                                                // | || [A.4] S3_WLPE   ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestFamilyUnit_Sec4_CleanIdentityCheckPreflightAndReadiness verifies --list, --check & ready.                     // | || [A.4] DOC_S4    ||
func TestFamilyUnit_Sec4_CleanIdentityCheckPreflightAndReadiness(t *testing.T) {                                     // | || [A.4] FN_S4     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4_AG     ||
    archP := filepath.Join(agents, "identity", "cpi_si_identity_and_family_architecture.md")                         // | || [A.4] S4_AP     ||
    common.WriteFixtureFile(t, archP, common.ValidMarkdownDoc("arch.md"))                                            // | || [A.4] S4_AW     ||
    tplP := filepath.Join(agents, "identity", "identity-profile-spec",                                               // | || [A.4] S4_TP1    ||
        "identity_profile.template.json")                                                                            // | || [A.4] S4_TP2    ||
    common.WriteFixtureFile(t, tplP, "{}\n")                                                                         // | || [A.4] S4_TW     ||
    code, out, errStr := familyTestRunCmd("--agents-dir", agents, "--list")                                          // | || [A.4] S4_CMD1   ||
    if code != substrate.ExitOK || !strings.Contains(out, "seats=7") {                                               // | || [A.4] S4_C1     ||
        t.Fatalf("[SEC 4] family --list failed code=%d out=%s err=%s", code, out, errStr)                            // | || [A.4] S4_F1     ||
    }                                                                                                                // | || [A.4] S4_E1     ||
    code, out, errStr = familyTestRunCmd("--agents-dir", agents, "--check")                                          // | || [A.4] S4_CMD2   ||
    if code != substrate.ExitOK || !strings.Contains(out, "FAMILY_CHECK_OK") {                                       // | || [A.4] S4_C2     ||
        t.Fatalf("[SEC 4] family --check failed code=%d out=%s err=%s", code, out, errStr)                           // | || [A.4] S4_F2     ||
    }                                                                                                                // | || [A.4] S4_E2     ||
    common.AssertCheckPass(t, substrate.PreflightFamily(), "PreflightFamily")                                        // | || [A.4] S4_PF     ||
    if !substrate.IsFamilyReady() {                                                                                  // | || [A.4] S4_RDY    ||
        t.Fatalf("[SEC 4] IsFamilyReady returned false")                                                             // | || [A.4] S4_RF     ||
    }                                                                                                                // | || [A.4] S4_RE     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestFamilyUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                         // | || [A.4] DOC_B4    ||
func TestFamilyUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                         // | || [A.4] FN_B4     ||
    if !IsFamilyTestReady() {                                                                                        // | || [A.4] B4_RDY    ||
        t.Fatal("IsFamilyTestReady returned false")                                                                  // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: 7-member CPI-SI Family roster & 5-Block Subagent Standard verified.",                                // | || [A.4] B4_LG1    ||
        familyUnitSuiteName)                                                                                         // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `FamilyTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.         | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildFamilyTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict>=0`.| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildFamilyTestProofSheet synthesizes a 16-byte FamilyTestProofSheet once (1x) across Sec 1..4.                   // | || [A.5] DOC_PS1   ||
func BuildFamilyTestProofSheet(capVal uint32) FamilyTestProofSheet {                                                 // | || [A.5] FN_PS     ||
    s1 := int8(FamilyTestStatusRollback)                                                                             // | || [A.5] PS_S1A    ||
    if VerifyFamilyTestCalipers() {                                                                                  // | || [A.5] PS_S1B    ||
        s1 = int8(FamilyTestStatusProceed)                                                                           // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(FamilyTestStatusRollback)                                                                             // | || [A.5] PS_S2A    ||
    if PreflightFamilyTest() == nil {                                                                                // | || [A.5] PS_S2B    ||
        s2 = int8(FamilyTestStatusProceed)                                                                           // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(FamilyTestTriadGate(capVal))                                                                          // | || [A.5] PS_S3     ||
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
    if s3 >= int8(FamilyTestStatusAwait) {                                                                           // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(FamilyTestStatusRollback)                                                                       // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(FamilyTestStatusProceed)                                                                     // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(FamilyTestStatusHalt) {                                                                     // | || [A.5] PS_VLD    ||
        validity = int8(FamilyTestStatusHalt)                                                                        // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(FamilyTestStatusRollback)                                                                      // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(FamilyTestStatusProceed)                                                                    // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(FamilyTestStatusAwait) {                                                         // | || [A.5] PS_SDD    ||
        soundness = int8(FamilyTestStatusAwait)                                                                      // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := FamilyTestErrFault                                                                                        // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(FamilyTestStatusAwait) {                                                                // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = FamilyTestErrOk                                                                                        // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(FamilyTestStatusHalt) {                                                                     // | || [A.5] PS_HLT    ||
        esc = FamilyTestErrTripwire                                                                                  // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return FamilyTestProofSheet{                                                                                     // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Runs all 5 Family roster & 5-Block Brief tests inside isolated temp sandboxes.         : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightFamilyTest`, `FamilyTestTriadGate`, `DAR_MAP`, and `5` : || [A.6] INTERMED  ||
// ||   :   `TestFamilyUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).              : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving 7-Seat slug lookups    : || [A.6] ENGINE    ||
// ||   :   and Subagent Brief invariants with 16B `FamilyTestProofSheet` baton sealing under `-race`.                  : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=5 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING         | [Z:+1] CLOSE   || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS               || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 T4 PORT ]--+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildFamilyTestFlightCard`, `ExecuteFamilyTestProbe`, Ready.    | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `FamilyTestModuleID`, `FamilyTestSealed` & Block 4 A.5 proof ref.| || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitFamilyTest`, `CommitFamilyTest` & `@closing_contract`. | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildFamilyTestProofSheet` once (1x), stamps `FamilyTestFlightCard` & readiness.      | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no family probe commits until Block 4 clears `>= FamilyTestStatusAwait`. | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildFamilyTestFlightCard`, `ExecuteFamilyTestProbe`, `IsFamilyTestReady` & `FamilyTestStatusLabel`| || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildFamilyTestFlightCard populates a FamilyTestFlightCard once (1x) from Block 4 A.5 Proof.                      // | || [C.1] DOC_FC    ||
func BuildFamilyTestFlightCard(capVal uint32) FamilyTestFlightCard {                                                 // | || [C.1] FN_FC     ||
    ps := BuildFamilyTestProofSheet(capVal)                                                                          // | || [C.1] FC_GATE   ||
    card := FamilyTestFlightCard{                                                                                    // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteFamilyTestProbe gates family suite runs once (1x) through Block 4 A.5 Proof Sheet.                         // | || [C.1] DOC_EX    ||
func ExecuteFamilyTestProbe(capVal uint32) (FamilyTestStatus, error) {                                               // | || [C.1] FN_EX     ||
    ps := BuildFamilyTestProofSheet(capVal)                                                                          // | || [C.1] EX_GATE   ||
    st := FamilyTestStatus(ps.T4Verdict)                                                                             // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrFamilyTestPrecondition                                                                         // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsFamilyTestReady returns true when BuildFamilyTestProofSheet(FamilyTestIdealCap) earns baton.                    // | || [C.1] DOC_RDY   ||
func IsFamilyTestReady() bool {                                                                                      // | || [C.1] FN_RDY    ||
    return BuildFamilyTestProofSheet(FamilyTestIdealCap).EarnedBaton != 0                                            // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// FamilyTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                        // | || [C.1] DOC_STS   ||
func FamilyTestStatusLabel() string {                                                                                // | || [C.1] FN_STS    ||
    if IsFamilyTestReady() {                                                                                         // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact family-suite verdicts without silent masking.   | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 5 7-Seat roster & 5-Block brief checks pass under `go test -race` )             | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of family standard tests )                          | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Failing roster lookup or brief guardrail stops promotion cleanly )                  | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready `family.go` locks suite closed safely )                  | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectFamilyTestRailLabel projects a FamilyTestFlightCard onto its Double-Rail posture label.                    // | || [C.2] DOC_PRL   ||
func ProjectFamilyTestRailLabel(card FamilyTestFlightCard) string {                                                  // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(FamilyTestStatusHalt) {                                            // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(FamilyTestStatusRollback) {                                                              // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(FamilyTestStatusAwait) {                                                                 // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectFamilyTestTryte5 projects a FamilyTestFlightCard onto its Track 0 Tryte5 sentinel octet.                   // | || [C.2] DOC_PT5   ||
func ProjectFamilyTestTryte5(card FamilyTestFlightCard) uint8 {                                                      // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(FamilyTestStatusHalt) {                                            // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(FamilyTestStatusRollback) {                                                              // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(FamilyTestStatusAwait) {                                                                 // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `FamilyTestModuleID` matching Block 1 `@id` and `FamilyTestSealed` earned joint baton.    | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// FamilyTestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                          // | || [C.3] DOC_ID    ||
const FamilyTestModuleID string = "test.unit.substrate.family"                                                       // | || [C.3] SEAL_ID   ||
// FamilyTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                        // | || [C.3] DOC_SLD   ||
const FamilyTestSealed uint32 = 1                                                                                  // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitFamilyTest` / `CommitFamilyTest` and declares `@closing_contract`.| || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitFamilyTest` checks POD pins in O(1); `CommitFamilyTest` returns `(FlightCard, error)`.    | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitFamilyTest returns true strictly when card satisfies Commit Law invariants cleanly.                      // | || [C.4] DOC_CAN   ||
func CanCommitFamilyTest(card FamilyTestFlightCard) bool {                                                           // | || [C.4] FN_CAN    ||
    return FamilyTestSealed == 1 && FamilyTestModuleID != "" &&                                                      // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(FamilyTestStatusAwait) && card.Reserved == 0                     // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitFamilyTest verifies CanCommitFamilyTest before returning the verified FamilyTestFlightCard.                 // | || [C.4] DOC_CMT   ||
func CommitFamilyTest(card FamilyTestFlightCard) (FamilyTestFlightCard, error) {                                     // | || [C.4] FN_CMT    ||
    if !CanCommitFamilyTest(card) {                                                                                  // | || [C.4] CMT_CHK   ||
        return FamilyTestFlightCard{}, ErrFamilyTestPrecondition                                                     // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms the 7-Seat CPI-SI Family standard stays verified across all brief & checks.   : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_unit_test`.      : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `FamilyTestModuleID`, `FamilyTestSealed`, `FamilyTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.      : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` family checks & preflight clear; FlightCard commits live.    : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches roster or brief drift.     : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready `family.go` locks test suite closed safely.     : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key 2 Samuel 20:24 (open:WEB) [C35.74[-++-+]]                                                : || [C.5] THIRD_REF ||
// ||   :   "and Adoram was over the men subject to forced labor; and Jehoshaphat the son of Ahilud was the recorder;"  : || [C.5] THIRD_TXT ||
// ||   :   Triadic origin: [C46.34[-0-+0]] + [C37.14[--00+]] -> [C35.74[-++-+]] (ALGO-02 V2 open:WEB)                  : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
