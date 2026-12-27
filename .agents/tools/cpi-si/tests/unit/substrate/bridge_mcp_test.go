// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI BRIDGE MCP DUAL-TRANSPORT SUITE | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/bridge_mcp_test.go                            | || [M.1] FILE      ||
// || | @id            test.unit.substrate.bridge_mcp                                                                   | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Dual-Transport MCP)                                     | || [M.2] LAYER     ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/bridge_mcp.go`                             | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `net/http/httptest`) | `-race` verified | static        | || [M.5] PROFILE   ||
// || | @scale         O(1) hermetic Stdio JSON-RPC, Streamable HTTP /mcp & Bearer auth checks                          | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/bridge_mcp.go               | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Strictly Go stdlib (`httptest`); zero external egress or writes outside `t.TempDir()`.        | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 5 `TestBridgeMCPUnit_*` functions live in Block 4 `A.4`.    | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Isaiah 43:16                                                                                   : || [Z:-1] KJV (0)  ||
// ||   :   "Thus saith the LORD, which maketh a way in the sea, and a path in the mighty waters;"                      : || [Z:-1] KJV_TXT  ||
// ||   :   [C76.53[-0+++]]                                                                                             : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web 1 John 5:10                                                                                    : || [Z:-1] WEB (+1) ||
// ||   :   "He who believes in the Son of God has the testimony in himself. He who doesn't"                            : || [Z:-1] WEB_TXT  ||
// ||   :   "believe God has made him a liar, because he has not believed in the testimony that"                        : || [Z:-1] WEB_TXT2 ||
// ||   :   "God has given concerning his Son." [C126.16[--0+0]]                                                        : || [Z:-1] WEB_TXT3 ||
// ||   :   Coordinates: [C76.53[-0+++]] (Isaiah 43:16) | [C126.16[--0+0]] (1 John 5:10) dual-witness anchor            : || [Z:-1] ANCHOR   ||
// ||   : @principle     Bridged channels stay safe when remote phone paths remain bounded and PC witness stays final.  : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:796a758ff8c9bb741063e7ff:2775aee3bac845d70701c59203439e73e4924aea4fb86ed8      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms Phone-to-PC bridge calls require tokens and never let phone apply live.     : || [M.8] HUMAN     ||
// ||   :   For Intermediate Developers: Verifies `ServeMCPStdio`, `NewAirlockHTTPMux`, Bearer 401 checks, 7-tool       : || [M.8] INTERMED  ||
// ||   :     remote asymmetry, batch 202 handling, and full Phone HTTP <-> PC Stdio loops inside Block 4 `A.4`.        : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` isolation on `bridge_mcp.go`         : || [M.8] ENGINE    ||
// ||   :     asymmetric tool boundaries with 16B `BridgeMCPTestProofSheet` baton sealing under `-race`.                : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | BridgeMCP Unit Intake, Pins & PODs| [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`unit/substrate/bridge_mcp_test.go`).  | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `bridgeMCPUnitSuiteName`, host & error codes.   | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `BridgeMCPTestStatus`, `BridgeMCPTestFlightCard` & 16B ProofSheet.   | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `bridge_mcp.go`.       | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Tests public Stdio MCP, Streamable HTTP `/mcp` & REST API asymmetry cleanly with zero coupling.     | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/bridge_mcp.go` across all 4 Ontological Sections.                 // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib `httptest`/JSON/testing packages plus `substrate` and `tests/common`.    | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Phone <-> PC MCP transport unit tests hermetic and offline-runnable under `-race`.            | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines HTTP loopback to `httptest.NewServer`.             | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYT   ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `bridgeMCPUnitSuiteName`, corridor bounds, host & diagnostic codes.      | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` MCP transport checks in Block 4.       | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyBridgeMCPTestCalipers()` inside Block 4.    | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // bridgeMCPUnitSuiteName labels the substrate/bridge_mcp.go unit verification suite.                            // | || [O.3] DOC_SN    ||
    bridgeMCPUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.bridge_mcp"                             // | || [O.3] SUITE_NM  ||
    // BridgeMCPTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                      // | || [O.3] DOC_REV   ||
    BridgeMCPTestInterfaceRev uint32 = 5                                                                           // ==| || [PIN] REV=5     ||
    // BridgeMCPTestWordMinBits locks the survival minimum binary word width (16 bits).                              // | || [O.3] DOC_WMIN  ||
    BridgeMCPTestWordMinBits uint32 = 16                                                                             // | || [PIN] W_MIN=16  ||
    // BridgeMCPTestWordMaxBits locks the ceiling binary word width (64 bits).                                       // | || [O.3] DOC_WMAX  ||
    BridgeMCPTestWordMaxBits uint32 = 64                                                                             // | || [PIN] W_MAX=64  ||
    // BridgeMCPTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                          // | || [O.3] DOC_TMIN  ||
    BridgeMCPTestTritMinLanes uint32 = 8                                                                             // | || [PIN] T_MIN=8   ||
    // BridgeMCPTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                  // | || [O.3] DOC_TMAX  ||
    BridgeMCPTestTritMaxLanes uint32 = 32                                                                            // | || [PIN] T_MAX=32  ||
    // BridgeMCPTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                   // | || [O.3] DOC_MINC  ||
    BridgeMCPTestFallbackMinCap uint32 = 16                                                                          // | || [PIN] MIN_CAP   ||
    // BridgeMCPTestIdealCap is the default balanced workstation capacity target (64).                               // | || [O.3] DOC_IDLC  ||
    BridgeMCPTestIdealCap uint32 = 64                                                                                // | || [DFLT] IDEAL=64 ||
    // BridgeMCPTestMaxCap is the inclusive upper capacity ceiling (256).                                            // | || [O.3] DOC_MAXC  ||
    BridgeMCPTestMaxCap uint32 = 256                                                                                 // | || [PIN] MAX_CAP   ||
    // BridgeMCPTestBufferCap selects the active default capacity bounded to BridgeMCPTestIdealCap.                  // | || [O.3] DOC_BUFC  ||
    BridgeMCPTestBufferCap uint32 = BridgeMCPTestIdealCap                                                            // | || [DFLT] BUF_CAP  ||
    // BridgeMCPTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                              // | || [O.3] DOC_TIER  ||
    BridgeMCPTestElasticTier uint8 = 1                                                                               // | || [DFLT] TIER=1   ||
    // BridgeMCPTestHostOS reports the target operating system name supplied by Go runtime.                          // | || [O.3] DOC_HOS   ||
    BridgeMCPTestHostOS string = runtime.GOOS                                                                        // | || [HOST] OS       ||
    // BridgeMCPTestHostArch reports the target CPU architecture name supplied by Go runtime.                        // | || [O.3] DOC_HARCH ||
    BridgeMCPTestHostArch string = runtime.GOARCH                                                                    // | || [HOST] ARCH     ||
    // BridgeMCPTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                   // | || [O.3] DOC_E0    ||
    BridgeMCPTestErrOk uint16 = 0                                                                                    // | || [ERR] OK=0      ||
    // BridgeMCPTestErrFault marks a recoverable unit suite fault [E-TST-1601] (1).                                  // | || [O.3] DOC_E1    ||
    BridgeMCPTestErrFault uint16 = 1                                                                                 // | || [ERR] FAULT=1   ||
    // BridgeMCPTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1602] (2).                   // | || [O.3] DOC_E2    ||
    BridgeMCPTestErrTripwire uint16 = 2                                                                            // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: BridgeMCPTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `BridgeMCPTestStatus`, `BridgeMCPTestFlightCard`, 16B `BridgeMCPTestProofSheet` & error.    | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `BridgeMCPTestProofSheet` seals 16 bytes in Block 4 `A.5`; `BridgeMCPTestFlightCard` gates Block 5. | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// BridgeMCPTestStatus models quad-state DAR verdicts inside substrate/bridge_mcp unit probes.                       // | || [O.4] DOC_SC    ||
type BridgeMCPTestStatus int8                                                                                        // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // BridgeMCPTestStatusHalt signals an invariant tripwire halt (-2).                                              // | || [O.4] DOC_SH    ||
    BridgeMCPTestStatusHalt BridgeMCPTestStatus = -2                                                                 // | || [O.4] HALT      ||
    // BridgeMCPTestStatusRollback signals a caught recoverable fault (-1).                                          // | || [O.4] DOC_SR    ||
    BridgeMCPTestStatusRollback BridgeMCPTestStatus = -1                                                             // | || [O.4] ROLLBACK  ||
    // BridgeMCPTestStatusAwait signals standing neutral equilibrium (0).                                            // | || [O.4] DOC_SA    ||
    BridgeMCPTestStatusAwait BridgeMCPTestStatus = 0                                                                 // | || [O.4] AWAIT     ||
    // BridgeMCPTestStatusProceed signals clean nominal pass (+1).                                                   // | || [O.4] DOC_SP    ||
    BridgeMCPTestStatusProceed BridgeMCPTestStatus = 1                                                               // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrBridgeMCPTestPrecondition signals a failed bridge_mcp unit suite invariant [E-TST-1602].                       // | || [O.4] DOC_EP    ||
var ErrBridgeMCPTestPrecondition = errors.New("substrate bridge_mcp unit suite precondition failed")                 // | || [O.4] ERR_PRE   ||
// BridgeMCPTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                          // | || [O.4] DOC_FC    ||
type BridgeMCPTestFlightCard struct {                                                                                // | || [O.4] FC_DEF    ||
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
// BridgeMCPTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                      // | || [O.4] DOC_PS    ||
type BridgeMCPTestProofSheet struct {                                                                                // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to BridgeMCPTestErrOk/Fault/Tripwire [E-TST-1601..1602] (6..7).                    // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks local `httptest` & JSON tools upfront before Phone <-> PC MCP tests execute.     : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `BridgeMCPTestFlightCard`, `BridgeMCPTestProofSheet`) ahead of Block 3 helpers & Block 4 tests.             : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `BridgeMCPTest*` prefixing cleanly inside shared `package substrate_unit_test`.                             : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | BridgeMCP Fixture Helpers & Protocol      | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure Bearer-auth HTTP helper & corridor selector (zero `func Test*()`).           | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `bridgeMCPAuthDo` posting Bearer-signed requests to local `httptest`.     | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `BridgeMCPTestProtocolStatus` mapping bench capacity onto T4 polarity.    | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Hermetic Bearer-Authenticated HTTP Helper | Z=0 FIXTURES ]------------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Issues a Bearer-authenticated loopback HTTP request against an `httptest.Server` & returns body.    | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Streamable HTTP `/mcp` and REST endpoint tests concise, readable, and strictly `<= 92` cols.  | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses `srv.Client().Do` with zero external traffic; closes response bodies deterministically.        | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Loopback Bearer Request Helper ([MIN/REQ]) ]------------------------------------------------------- | || [B.1.1] AUTH_DO ||
// || | - - [ Group B.1.1.a: `bridgeMCPAuthDo` Pure Loopback Helper ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.1.1.a   ||
// bridgeMCPAuthDo sends a Bearer-authenticated request to a local httptest.Server cleanly.                          // | || [B.1] DOC_AD    ||
func bridgeMCPAuthDo(                                                                                                // | || [B.1] FN_AD1    ||
    t *testing.T, srv *httptest.Server, method, path, tok, body string,                                              // | || [B.1] FN_AD2    ||
) (int, string) {                                                                                                    // | || [B.1] FN_AD     ||
    t.Helper()                                                                                                       // | || [B.1] AD_01     ||
    var rdr *strings.Reader                                                                                          // | || [B.1] AD_02     ||
    if body != "" {                                                                                                  // | || [B.1] AD_03     ||
        rdr = strings.NewReader(body)                                                                                // | || [B.1] AD_04     ||
    }                                                                                                                // | || [B.1] AD_05     ||
    var req *http.Request                                                                                            // | || [B.1] AD_06     ||
    if rdr != nil {                                                                                                  // | || [B.1] AD_07     ||
        req, _ = http.NewRequest(method, srv.URL+path, rdr)                                                          // | || [B.1] AD_08     ||
    } else {                                                                                                         // | || [B.1] AD_09     ||
        req, _ = http.NewRequest(method, srv.URL+path, nil)                                                          // | || [B.1] AD_10     ||
    }                                                                                                                // | || [B.1] AD_11     ||
    if tok != "" {                                                                                                   // | || [B.1] AD_12     ||
        req.Header.Set("Authorization", "Bearer "+tok)                                                               // | || [B.1] AD_13     ||
    }                                                                                                                // | || [B.1] AD_14     ||
    resp, err := srv.Client().Do(req)                                                                                // | || [B.1] AD_15     ||
    if err != nil {                                                                                                  // | || [B.1] AD_16     ||
        t.Fatal(err)                                                                                                 // | || [B.1] AD_17     ||
    }                                                                                                                // | || [B.1] AD_18     ||
    var buf bytes.Buffer                                                                                             // | || [B.1] AD_19     ||
    _, _ = buf.ReadFrom(resp.Body)                                                                                   // | || [B.1] AD_20     ||
    _ = resp.Body.Close()                                                                                            // | || [B.1] AD_21     ||
    return resp.StatusCode, buf.String()                                                                             // | || [B.1] AD_RET    ||
}                                                                                                                    // | || [B.1] FN_ADE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `BridgeMCPTestStatusProceed`, `Await`, or `Rollback`.            | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[BridgeMCPTestFallbackMinCap ..= BridgeMCPTestMaxCap]` with `0` held at neutral `Await`. | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `BridgeMCPTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// BridgeMCPTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                      // | || [B.2] DOC_PS    ||
func BridgeMCPTestProtocolStatus(capVal uint32) BridgeMCPTestStatus {                                                // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return BridgeMCPTestStatusAwait                                                                              // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < BridgeMCPTestFallbackMinCap || capVal > BridgeMCPTestMaxCap {                                        // | || [B.2] PS_OOB    ||
        return BridgeMCPTestStatusRollback                                                                           // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return BridgeMCPTestStatusProceed                                                                              // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable local HTTP helper plumbing tidy ahead of the MCP bridge tests.          : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `bridgeMCPAuthDo` and `BridgeMCPTestProtocolStatus` cleanly inside      : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestBridgeMCPUnit_*` entrypoint.          : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | BridgeMCP 4-Sec Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`bridge_mcp_test.go`).          | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyBridgeMCPTestCalipers` pinning Rev 5, width ladder & T4 enums.        | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightBridgeMCPTest` verifying calipers & `IsBridgeMCPReady()`.          | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `BridgeMCPTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coords.    | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Emergence   : `5` race-safe `TestBridgeMCPUnit_*` tests under `go test -count=1 -race`.    | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildBridgeMCPTestProofSheet` (16B POD, 1x eval, earned baton).  | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `BridgeMCPTestStatus` pins.   | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts MCP bridge-suite execution fail-closed if bench bounds ever drift out of order.               | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightBridgeMCPTest()` before tests run.     | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyBridgeMCPTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                       // | || [A.1] DOC_CAL   ||
func VerifyBridgeMCPTestCalipers() bool {                                                                            // | || [A.1] FN_CAL    ||
    return BridgeMCPTestInterfaceRev == 5 && bridgeMCPUnitSuiteName != "" &&                                         // | || [A.1] REV_PIN   ||
        (BridgeMCPTestWordMinBits/2) == BridgeMCPTestTritMinLanes &&                                                 // | || [A.1] LAD_MIN   ||
        (BridgeMCPTestTritMaxLanes*2) == BridgeMCPTestWordMaxBits &&                                                 // | || [A.1] LAD_MAX   ||
        BridgeMCPTestFallbackMinCap > 0 && BridgeMCPTestFallbackMinCap <= BridgeMCPTestIdealCap &&                   // | || [A.1] ENV_LO    ||
        BridgeMCPTestIdealCap <= BridgeMCPTestMaxCap &&                                                              // | || [A.1] ENV_HI    ||
        BridgeMCPTestBufferCap >= BridgeMCPTestFallbackMinCap &&                                                     // | || [A.1] CORR_LO   ||
        BridgeMCPTestBufferCap <= BridgeMCPTestMaxCap &&                                                             // | || [A.1] CORR_MAX  ||
        BridgeMCPTestErrOk == 0 && BridgeMCPTestErrFault != 0 && BridgeMCPTestErrTripwire != 0 &&                    // | || [A.1] ERR_PIN   ||
        BridgeMCPTestStatusProceed == 1 && BridgeMCPTestStatusAwait == 0 &&                                          // | || [A.1] T4_HI     ||
        BridgeMCPTestStatusRollback == -1 && BridgeMCPTestStatusHalt == -2                                         // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsBridgeMCPReady()` reports READY cleanly.                | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures dual-transport MCP module is ready before spinning up loopback `httptest` servers.          | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without opening sockets or writing files.    | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & BridgeMCP Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// PreflightBridgeMCPTest verifies suite calipers and substrate MCP bridge readiness cleanly.                        // | || [A.2] DOC_PF    ||
func PreflightBridgeMCPTest() error {                                                                                // | || [A.2] FN_PF     ||
    if !VerifyBridgeMCPTestCalipers() {                                                                              // | || [A.2] CAL_CHK   ||
        return errors.New("bridge_mcp test preflight failed: static calipers drifted")                               // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsBridgeMCPReady() {                                                                               // | || [A.2] RDY_CHK   ||
        return errors.New("bridge_mcp test preflight failed: IsBridgeMCPReady returned false")                       // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `BridgeMCPTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + `DAR_MAP`.      | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`BridgeMCPTestStatusHalt`) on broken preflight before Block 5 probes commit.          | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightBridgeMCPTest` and `BridgeMCPTestProtocolStatus` cleanly in memory.              | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// BridgeMCPTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                    // | || [A.3] DOC_TG    ||
func BridgeMCPTestTriadGate(capVal uint32) BridgeMCPTestStatus {                                                     // | || [A.3] FN_TG     ||
    if PreflightBridgeMCPTest() != nil {                                                                             // | || [A.3] GATE_WIRE ||
        return BridgeMCPTestStatusHalt                                                                               // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return BridgeMCPTestProtocolStatus(capVal)                                                                     // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=mcp_readiness@R10 | A.3=mcp_triad@R15 | A.4=test_bridge_mcp@R5            | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Emergence (Four-Section Race-Safe Go Unit Tests) | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestBridgeMCPUnit_*` suites over Stdio & HTTP MCP transports.        | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves JSON-RPC framing, 401 auth, 7-tool remote asymmetry & Phone <-> PC loop hold exact live.     | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestBridgeMCPUnit`.                 | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestBridgeMCPUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// TestBridgeMCPUnit_Sec1_StdioFramingAndToolDispatch tests JSONL & Content-Length Stdio MCP.                        // | || [A.4] DOC_S1    ||
func TestBridgeMCPUnit_Sec1_StdioFramingAndToolDispatch(t *testing.T) {                                              // | || [A.4] FN_S1     ||
    cfg := newTestAirlockCfg(t)                                                                                      // | || [A.4] S1_01     ||
    var out bytes.Buffer                                                                                             // | || [A.4] S1_02     ||
    call3 := "{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"tools/call\"," +                                            // | || [A.4] S1_03     ||
        "\"params\":{\"name\":\"cpisi_pc_send_to_phone\"," +                                                         // | || [A.4] S1_04     ||
        "\"arguments\":{\"title\":\"Hello Phone\",\"body\":\"PC ready\"}}}"                                          // | || [A.4] S1_05     ||
    call4 := "{\"jsonrpc\":\"2.0\",\"id\":4,\"method\":\"resources/read\"," +                                        // | || [A.4] S1_06     ||
        "\"params\":{\"uri\":\"cpisi://airlock/outbox\"}}"                                                           // | || [A.4] S1_07     ||
    reqs := []string{                                                                                                // | || [A.4] S1_08     ||
        "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\"," +                                                 // | || [A.4] S1_09     ||
            "\"params\":{\"protocolVersion\":\"2025-03-26\"}}",                                                      // | || [A.4] S1_10     ||
        "{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}",                                            // | || [A.4] S1_11     ||
        "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\"}",                                                  // | || [A.4] S1_12     ||
        call3,                                                                                                       // | || [A.4] S1_13     ||
        call4,                                                                                                       // | || [A.4] S1_14     ||
    }                                                                                                                // | || [A.4] S1_15     ||
    inJSONL := strings.Join(reqs, "\n") + "\n"                                                                       // | || [A.4] S1_16     ||
    err := substrate.ServeMCPStdio(cfg, substrate.OriginLocalPC, strings.NewReader(inJSONL), &out)                   // | || [A.4] S1_17     ||
    if err != nil {                                                                                                  // | || [A.4] S1_18     ||
        t.Fatalf("[SEC 1] ServeMCPStdio JSONL failed: %v", err)                                                      // | || [A.4] S1_19     ||
    }                                                                                                                // | || [A.4] S1_20     ||
    lines := strings.Split(strings.TrimSpace(out.String()), "\n")                                                    // | || [A.4] S1_21     ||
    if len(lines) != 4 {                                                                                             // | || [A.4] S1_22     ||
        t.Fatalf("[SEC 1] expected 4 responses, got %d:\n%s", len(lines), out.String())                              // | || [A.4] S1_23     ||
    }                                                                                                                // | || [A.4] S1_24     ||
    if !strings.Contains(lines[1], "cpisi_pc_verify_staged") ||                                                      // | || [A.4] S1_25     ||
        !strings.Contains(lines[1], "cpisi_pc_decide_staged") ||                                                     // | || [A.4] S1_26     ||
        !strings.Contains(lines[2], "Hello Phone") ||                                                                // | || [A.4] S1_27     ||
        !strings.Contains(lines[3], "CPI-SI PC-to-Phone Live Signal") {                                              // | || [A.4] S1_28     ||
        t.Fatalf("[SEC 1] unexpected Stdio responses:\n%s", out.String())                                            // | || [A.4] S1_29     ||
    }                                                                                                                // | || [A.4] S1_30     ||
    payload := "{\"jsonrpc\":\"2.0\",\"id\":9,\"method\":\"ping\"}"                                                  // | || [A.4] S1_31     ||
    framed := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(payload), payload)                                     // | || [A.4] S1_32     ||
    var outF bytes.Buffer                                                                                            // | || [A.4] S1_33     ||
    err = substrate.ServeMCPStdio(cfg, substrate.OriginLocalPC, strings.NewReader(framed), &outF)                    // | || [A.4] S1_34     ||
    if err != nil {                                                                                                  // | || [A.4] S1_35     ||
        t.Fatalf("[SEC 1] ServeMCPStdio Content-Length failed: %v", err)                                             // | || [A.4] S1_36     ||
    }                                                                                                                // | || [A.4] S1_37     ||
    if !strings.HasPrefix(outF.String(), "Content-Length:") ||                                                       // | || [A.4] S1_38A    ||
        !strings.Contains(outF.String(), "\"id\":9") {                                                               // | || [A.4] S1_38     ||
        t.Fatalf("[SEC 1] unexpected Content-Length response: %q", outF.String())                                    // | || [A.4] S1_39     ||
    }                                                                                                                // | || [A.4] S1_40     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestBridgeMCPUnit_Sec2_UnauthorizedHTTPAndRemoteMCPAsymmetry enforces 401 & 7-tool scope.                         // | || [A.4] DOC_S2    ||
func TestBridgeMCPUnit_Sec2_UnauthorizedHTTPAndRemoteMCPAsymmetry(t *testing.T) {                                    // | || [A.4] FN_S2     ||
    cfg := newTestAirlockCfg(t)                                                                                      // | || [A.4] S2_01     ||
    if _, err := substrate.InitAirlock(cfg); err != nil {                                                            // | || [A.4] S2_02     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_03     ||
    }                                                                                                                // | || [A.4] S2_04     ||
    tok, _, err := substrate.EnsureAirlockToken(cfg.AirlockRoot, false)                                              // | || [A.4] S2_05     ||
    if err != nil {                                                                                                  // | || [A.4] S2_06     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_07     ||
    }                                                                                                                // | || [A.4] S2_08     ||
    srv := httptest.NewServer(substrate.NewAirlockHTTPMux(cfg))                                                      // | || [A.4] S2_09     ||
    defer srv.Close()                                                                                                // | || [A.4] S2_10     ||
    eps := []string{"/api/v1/status", "/api/v1/pc-to-phone", "/api/v1/staged", "/api/v1/gates"}                      // | || [A.4] S2_11     ||
    for _, ep := range eps {                                                                                         // | || [A.4] S2_12     ||
        if code, _ := bridgeMCPAuthDo(t, srv, http.MethodGet, ep, "", "");                                           // | || [A.4] S2_13A    ||
            code != http.StatusUnauthorized {                                                                        // | || [A.4] S2_13     ||
            t.Fatalf("[SEC 2] %s without Bearer expected 401, got %d", ep, code)                                     // | || [A.4] S2_14     ||
        }                                                                                                            // | || [A.4] S2_15     ||
    }                                                                                                                // | || [A.4] S2_16     ||
    listReq := "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\"}"                                            // | || [A.4] S2_17     ||
    _, listBody := bridgeMCPAuthDo(t, srv, http.MethodPost, "/mcp", tok, listReq)                                    // | || [A.4] S2_18     ||
    var listEnv struct {                                                                                             // | || [A.4] S2_19     ||
        Result struct {                                                                                              // | || [A.4] S2_20     ||
            Tools []struct {                                                                                         // | || [A.4] S2_21     ||
                Name string `json:"name"`                                                                            // | || [A.4] S2_22     ||
            } `json:"tools"`                                                                                         // | || [A.4] S2_23     ||
        } `json:"result"`                                                                                            // | || [A.4] S2_24     ||
    }                                                                                                                // | || [A.4] S2_25     ||
    if err := json.Unmarshal([]byte(listBody), &listEnv); err != nil {                                               // | || [A.4] S2_26     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_27     ||
    }                                                                                                                // | || [A.4] S2_28     ||
    if len(listEnv.Result.Tools) != 7 {                                                                              // | || [A.4] S2_29     ||
        t.Fatalf("[SEC 2] expected 7 phone-safe tools on remote /mcp, got %d",                                       // | || [A.4] S2_30A    ||
            len(listEnv.Result.Tools))                                                                               // | || [A.4] S2_30     ||
    }                                                                                                                // | || [A.4] S2_31     ||
    for _, tool := range listEnv.Result.Tools {                                                                      // | || [A.4] S2_32     ||
        if strings.HasPrefix(tool.Name, "cpisi_pc_") {                                                               // | || [A.4] S2_33     ||
            t.Fatalf("[SEC 2] PC-only tool %q leaked to remote /mcp", tool.Name)                                     // | || [A.4] S2_34     ||
        }                                                                                                            // | || [A.4] S2_35     ||
    }                                                                                                                // | || [A.4] S2_36     ||
    deny1 := "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/call\"," +                                            // | || [A.4] S2_37     ||
        "\"params\":{\"name\":\"cpisi_pc_decide_staged\"," +                                                         // | || [A.4] S2_38     ||
        "\"arguments\":{\"stage_id\":\"stg_1\",\"decision\":\"apply\"}}}"                                            // | || [A.4] S2_39     ||
    deny2 := "{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"tools/call\"," +                                            // | || [A.4] S2_40     ||
        "\"params\":{\"name\":\"cpisi_pc_verify_staged\",\"arguments\":{\"stage_id\":\"stg_1\"}}}"                   // | || [A.4] S2_41     ||
    for _, toolCall := range []string{deny1, deny2} {                                                                // | || [A.4] S2_42     ||
        _, denyBody := bridgeMCPAuthDo(t, srv, http.MethodPost, "/mcp", tok, toolCall)                               // | || [A.4] S2_43     ||
        if !strings.Contains(denyBody, "\"isError\":true") ||                                                        // | || [A.4] S2_44A    ||
            !strings.Contains(denyBody, "PC_FINAL_ONLY") {                                                           // | || [A.4] S2_44     ||
            t.Fatalf("[SEC 2] remote /mcp did not reject PC-only tool: %s", denyBody)                                // | || [A.4] S2_45     ||
        }                                                                                                            // | || [A.4] S2_46     ||
    }                                                                                                                // | || [A.4] S2_47     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestBridgeMCPUnit_Sec3_StreamableHTTPBatchNotificationAndHUD checks HUD, 202 & batching.                          // | || [A.4] DOC_S3    ||
func TestBridgeMCPUnit_Sec3_StreamableHTTPBatchNotificationAndHUD(t *testing.T) {                                    // | || [A.4] FN_S3     ||
    cfg := newTestAirlockCfg(t)                                                                                      // | || [A.4] S3_01     ||
    if _, err := substrate.InitAirlock(cfg); err != nil {                                                            // | || [A.4] S3_02     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_03     ||
    }                                                                                                                // | || [A.4] S3_04     ||
    tok, _, _ := substrate.EnsureAirlockToken(cfg.AirlockRoot, false)                                                // | || [A.4] S3_05     ||
    srv := httptest.NewServer(substrate.NewAirlockHTTPMux(cfg))                                                      // | || [A.4] S3_06     ||
    defer srv.Close()                                                                                                // | || [A.4] S3_07     ||
    if code, _ := bridgeMCPAuthDo(t, srv, http.MethodGet, "/healthz", "", "");                                       // | || [A.4] S3_08A    ||
        code != http.StatusOK {                                                                                      // | || [A.4] S3_08     ||
        t.Fatalf("[SEC 3] /healthz expected 200, got %d", code)                                                      // | || [A.4] S3_09     ||
    }                                                                                                                // | || [A.4] S3_10     ||
    code, hudBody := bridgeMCPAuthDo(t, srv, http.MethodGet, "/", "", "")                                            // | || [A.4] S3_11     ||
    if code != http.StatusOK || !strings.Contains(hudBody, "CPI-SI Light IDE Companion") {                           // | || [A.4] S3_12     ||
        t.Fatalf("[SEC 3] HUD HTML missing Light IDE title (code=%d)", code)                                         // | || [A.4] S3_13     ||
    }                                                                                                                // | || [A.4] S3_14     ||
    notif := "{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}"                                        // | || [A.4] S3_15     ||
    if nCode, _ := bridgeMCPAuthDo(t, srv, http.MethodPost, "/mcp", tok, notif);                                     // | || [A.4] S3_16     ||
        nCode != http.StatusAccepted {                                                                               // | || [A.4] S3_17     ||
        t.Fatalf("[SEC 3] expected 202 Accepted for notification, got %d", nCode)                                    // | || [A.4] S3_18     ||
    }                                                                                                                // | || [A.4] S3_19     ||
    batch := "[{\"jsonrpc\":\"2.0\",\"id\":10,\"method\":\"ping\"}," +                                               // | || [A.4] S3_20     ||
        "{\"jsonrpc\":\"2.0\",\"id\":11,\"method\":\"resources/list\"}]"                                             // | || [A.4] S3_21     ||
    bCode, bBody := bridgeMCPAuthDo(t, srv, http.MethodPost, "/mcp", tok, batch)                                     // | || [A.4] S3_22     ||
    if bCode != http.StatusOK || !strings.Contains(bBody, "\"id\":10") ||                                            // | || [A.4] S3_23     ||
        !strings.Contains(bBody, "cpisi://airlock/staged") {                                                         // | || [A.4] S3_24     ||
        t.Fatalf("[SEC 3] unexpected batch response (code=%d): %s", bCode, bBody)                                    // | || [A.4] S3_25     ||
    }                                                                                                                // | || [A.4] S3_26     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestBridgeMCPUnit_Sec4_FullBidirectionalPhoneHTTPToPCStdioMCPLoop runs Phone <-> PC loop.                         // | || [A.4] DOC_S4    ||
func TestBridgeMCPUnit_Sec4_FullBidirectionalPhoneHTTPToPCStdioMCPLoop(t *testing.T) {                               // | || [A.4] FN_S4     ||
    cfg := newTestAirlockCfg(t)                                                                                      // | || [A.4] S4_01     ||
    if _, err := substrate.InitAirlock(cfg); err != nil {                                                            // | || [A.4] S4_02     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4_03     ||
    }                                                                                                                // | || [A.4] S4_04     ||
    tok, _, _ := substrate.EnsureAirlockToken(cfg.AirlockRoot, false)                                                // | || [A.4] S4_05     ||
    srv := httptest.NewServer(substrate.NewAirlockHTTPMux(cfg))                                                      // | || [A.4] S4_06     ||
    defer srv.Close()                                                                                                // | || [A.4] S4_07     ||
    stageBody := "{\"kind\":\"stage\",\"title\":\"Propose bridge doc\"," +                                           // | || [A.4] S4_08     ||
        "\"target_path\":\"docs/mobile_proposal.txt\"," +                                                            // | || [A.4] S4_09     ||
        "\"proposed_content\":\"staged-from-phone\\n\"," +                                                           // | || [A.4] S4_10     ||
        "\"rationale\":\"field note promotion\",\"device_id\":\"pixel-9\"}"                                          // | || [A.4] S4_11     ||
    sCode, sResp := bridgeMCPAuthDo(t, srv, http.MethodPost, "/api/v1/phone-to-pc", tok, stageBody)                  // | || [A.4] S4_12     ||
    if sCode != http.StatusAccepted {                                                                                // | || [A.4] S4_13     ||
        t.Fatalf("[SEC 4] expected 202 Accepted for Tier-3 stage, got %d", sCode)                                    // | || [A.4] S4_14     ||
    }                                                                                                                // | || [A.4] S4_15     ||
    var stgRec substrate.AirlockReceipt                                                                              // | || [A.4] S4_16     ||
    _ = json.Unmarshal([]byte(sResp), &stgRec)                                                                       // | || [A.4] S4_17     ||
    livePath := filepath.Join(cfg.RepoRoot, "docs", "mobile_proposal.txt")                                           // | || [A.4] S4_18     ||
    if stgRec.StageID == "" || substrate.FileExists(livePath) {                                                      // | || [A.4] S4_19     ||
        t.Fatalf("[SEC 4] staged file must not exist on disk yet: %+v", stgRec)                                      // | || [A.4] S4_20     ||
    }                                                                                                                // | || [A.4] S4_21     ||
    verifyCall := fmt.Sprintf("{\"jsonrpc\":\"2.0\",\"id\":4,\"method\":\"tools/call\","+                            // | || [A.4] S4_22     ||
        "\"params\":{\"name\":\"cpisi_pc_verify_staged\",\"arguments\":{\"stage_id\":%q}}}",                         // | || [A.4] S4_23A    ||
        stgRec.StageID)                                                                                              // | || [A.4] S4_23     ||
    applyCall := fmt.Sprintf("{\"jsonrpc\":\"2.0\",\"id\":5,\"method\":\"tools/call\","+                             // | || [A.4] S4_24     ||
        "\"params\":{\"name\":\"cpisi_pc_decide_staged\","+                                                          // | || [A.4] S4_25     ||
        "\"arguments\":{\"stage_id\":%q,\"decision\":\"apply\",\"reason\":\"looks solid\"}}}",                       // | || [A.4] S4_26A    ||
        stgRec.StageID)                                                                                              // | || [A.4] S4_26     ||
    var stdioOut bytes.Buffer                                                                                        // | || [A.4] S4_27     ||
    inCalls := strings.NewReader(verifyCall + "\n" + applyCall + "\n")                                               // | || [A.4] S4_28     ||
    if err := substrate.ServeMCPStdio(cfg, substrate.OriginLocalPC,                                                  // | || [A.4] S4_29A    ||
        inCalls, &stdioOut); err != nil {                                                                            // | || [A.4] S4_29     ||
        t.Fatalf("[SEC 4] PC Stdio verify+apply failed: %v", err)                                                    // | || [A.4] S4_30     ||
    }                                                                                                                // | || [A.4] S4_31     ||
    sOut := stdioOut.String()                                                                                        // | || [A.4] S4_32     ||
    if !strings.Contains(sOut, "\"passed\": true") && !strings.Contains(sOut, "\"passed\":true") {                   // | || [A.4] S4_33     ||
        t.Fatalf("[SEC 4] expected cpisi_pc_verify_staged passed=true: %s", sOut)                                    // | || [A.4] S4_34     ||
    }                                                                                                                // | || [A.4] S4_35     ||
    rawFinal, err := os.ReadFile(livePath)                                                                           // | || [A.4] S4_36     ||
    if err != nil || string(rawFinal) != "staged-from-phone\n" {                                                     // | || [A.4] S4_37     ||
        t.Fatalf("[SEC 4] expected applied file, err=%v content=%q", err, string(rawFinal))                          // | || [A.4] S4_38     ||
    }                                                                                                                // | || [A.4] S4_39     ||
    outEp := "/api/v1/pc-to-phone?unacked_only=true"                                                                 // | || [A.4] S4_40A    ||
    pCode, pBody := bridgeMCPAuthDo(t, srv, http.MethodGet, outEp, tok, "")                                          // | || [A.4] S4_40     ||
    if pCode != http.StatusOK || !strings.Contains(pBody, "Staged Change Applied on PC") {                           // | || [A.4] S4_41     ||
        t.Fatalf("[SEC 4] phone missing PC staged_verdict outbox card (code=%d): %s", pCode, pBody)                  // | || [A.4] S4_42     ||
    }                                                                                                                // | || [A.4] S4_43     ||
    common.AssertCheckPass(t, substrate.PreflightBridgeMCP(), "PreflightBridgeMCP")                                  // | || [A.4] S4_44     ||
    if !substrate.IsBridgeMCPReady() {                                                                               // | || [A.4] S4_45     ||
        t.Fatalf("[SEC 4] IsBridgeMCPReady returned false")                                                          // | || [A.4] S4_46     ||
    }                                                                                                                // | || [A.4] S4_47     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestBridgeMCPUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                      // | || [A.4] DOC_B4    ||
func TestBridgeMCPUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                      // | || [A.4] FN_B4     ||
    if !IsBridgeMCPTestReady() {                                                                                     // | || [A.4] B4_RDY    ||
        t.Fatal("IsBridgeMCPTestReady returned false")                                                               // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: Stdio MCP, HTTP /mcp, Bearer REST, HUD & asymmetric PC-final authority verified.",                   // | || [A.4] B4_LG1    ||
        bridgeMCPUnitSuiteName)                                                                                      // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `BridgeMCPTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.      | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildBridgeMCPTestProofSheet` releases `EarnedBaton=1` strictly on `Validity>0 && T4Verdict>=0`.   | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildBridgeMCPTestProofSheet synthesizes a 16-byte BridgeMCPTestProofSheet once (1x).                             // | || [A.5] DOC_PS1   ||
func BuildBridgeMCPTestProofSheet(capVal uint32) BridgeMCPTestProofSheet {                                           // | || [A.5] FN_PS     ||
    s1 := int8(BridgeMCPTestStatusRollback)                                                                          // | || [A.5] PS_S1A    ||
    if VerifyBridgeMCPTestCalipers() {                                                                               // | || [A.5] PS_S1B    ||
        s1 = int8(BridgeMCPTestStatusProceed)                                                                        // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(BridgeMCPTestStatusRollback)                                                                          // | || [A.5] PS_S2A    ||
    if PreflightBridgeMCPTest() == nil {                                                                             // | || [A.5] PS_S2B    ||
        s2 = int8(BridgeMCPTestStatusProceed)                                                                        // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(BridgeMCPTestTriadGate(capVal))                                                                       // | || [A.5] PS_S3     ||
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
    if s3 >= int8(BridgeMCPTestStatusAwait) {                                                                        // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(BridgeMCPTestStatusRollback)                                                                    // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(BridgeMCPTestStatusProceed)                                                                  // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(BridgeMCPTestStatusHalt) {                                                                  // | || [A.5] PS_VLD    ||
        validity = int8(BridgeMCPTestStatusHalt)                                                                     // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(BridgeMCPTestStatusRollback)                                                                   // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(BridgeMCPTestStatusProceed)                                                                 // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(BridgeMCPTestStatusAwait) {                                                      // | || [A.5] PS_SDD    ||
        soundness = int8(BridgeMCPTestStatusAwait)                                                                   // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := BridgeMCPTestErrFault                                                                                     // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(BridgeMCPTestStatusAwait) {                                                             // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = BridgeMCPTestErrOk                                                                                     // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(BridgeMCPTestStatusHalt) {                                                                  // | || [A.5] PS_HLT    ||
        esc = BridgeMCPTestErrTripwire                                                                               // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return BridgeMCPTestProofSheet{                                                                                  // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms remote Phone MCP stays strictly bounded while PC Control Center approves.     : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightBridgeMCPTest`, `BridgeMCPTestTriadGate`, `DAR_MAP`    : || [A.6] INTERMED  ||
// ||   :   and `5` `TestBridgeMCPUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).   : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving Stdio/HTTP MCP         : || [A.6] ENGINE    ||
// ||   :   asymmetry & round-trips with 16B `BridgeMCPTestProofSheet` baton sealing under `-race`.                     : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=5 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Bridge MCP Unit Port   || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec | [C.2] PROJECT T4 | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS       || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 PORT ]-----+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    Exec Port     : `BuildBridgeMCPTestFlightCard`, `ExecuteBridgeMCPTestProbe`, Ready probe.     | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] Safe-Stop 4   : 4 T4 exit positions & Double-Rail/Tryte5 projections (`243..249`).            | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  Module Seal   : `BridgeMCPTestModuleID` + `BridgeMCPTestSealed` earned joint baton constant.  | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  Commit Gate   : `CanCommitBridgeMCPTest` / `CommitBridgeMCPTest` + `@closing_contract`.       | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] Witness & Key : Tri-audience WHY, 4 witness states & derived ALGO-02 V2 3rd key.              | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Gated Flight Card & Readiness Port | Z=0 EXEC ]---------------------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildBridgeMCPTestProofSheet` once (1x), stamps `BridgeMCPTestFlightCard` & ready.    | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite commits until Block 4 clears `>= BridgeMCPTestStatusAwait`.     | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildBridgeMCPTestFlightCard`, `ExecuteBridgeMCPTestProbe`, `IsBridgeMCPTestReady`, StatusLabel.   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildBridgeMCPTestFlightCard populates a BridgeMCPTestFlightCard once (1x) from A.5.                              // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running preflight.                             // | || [C.1] DOC_FC2   ||
func BuildBridgeMCPTestFlightCard(capVal uint32) BridgeMCPTestFlightCard {                                           // | || [C.1] FN_FC     ||
    ps := BuildBridgeMCPTestProofSheet(capVal)                                                                       // | || [C.1] FC_GATE   ||
    card := BridgeMCPTestFlightCard{                                                                                 // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteBridgeMCPTestProbe gates suite runs once (1x) through Block 4 A.5 Proof Sheet.                             // | || [C.1] DOC_EX    ||
// Returns ErrBridgeMCPTestPrecondition [E-MCPT-0901..0902] when Proof Sheet refuses baton.                          // | || [C.1] DOC_EX2   ||
func ExecuteBridgeMCPTestProbe(capVal uint32) (BridgeMCPTestStatus, error) {                                         // | || [C.1] FN_EX     ||
    ps := BuildBridgeMCPTestProofSheet(capVal)                                                                       // | || [C.1] EX_GATE   ||
    st := BridgeMCPTestStatus(ps.T4Verdict)                                                                          // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrBridgeMCPTestPrecondition                                                                      // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsBridgeMCPTestReady returns true when BuildBridgeMCPTestProofSheet earns a baton (1x).                           // | || [C.1] DOC_RDY   ||
func IsBridgeMCPTestReady() bool {                                                                                   // | || [C.1] FN_RDY    ||
    return BuildBridgeMCPTestProofSheet(BridgeMCPTestIdealCap).EarnedBaton != 0                                      // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// BridgeMCPTestStatusLabel returns "READY" or "UNAVAILABLE" for verification diagnostics.                           // | || [C.1] DOC_STS   ||
func BridgeMCPTestStatusLabel() string {                                                                             // | || [C.1] FN_STS    ||
    if IsBridgeMCPTestReady() {                                                                                      // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( All 5 MCP tests pass under `-race` proving PC-final authority & REST auth )         | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Healthy MIN-cap fallback standby before live MCP transport launch )                 | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Failing auth check, remote PC-tool leak, or batch error stops promotion )           | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken caliper or failed PreflightBridgeMCPTest locks suite gate closed safely )    | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectBridgeMCPTestRailLabel projects a BridgeMCPTestFlightCard onto Double-Rail label.                          // | || [C.2] DOC_PRL   ||
func ProjectBridgeMCPTestRailLabel(card BridgeMCPTestFlightCard) string {                                            // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BridgeMCPTestStatusHalt) {                                         // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(BridgeMCPTestStatusRollback) {                                                           // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(BridgeMCPTestStatusAwait) {                                                              // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectBridgeMCPTestTryte5 projects a BridgeMCPTestFlightCard onto Tryte5 (243..249).                             // | || [C.2] DOC_PT5   ||
func ProjectBridgeMCPTestTryte5(card BridgeMCPTestFlightCard) uint8 {                                                // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BridgeMCPTestStatusHalt) {                                         // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(BridgeMCPTestStatusRollback) {                                                           // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(BridgeMCPTestStatusAwait) {                                                              // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `BridgeMCPTestModuleID` matching Block 1 `@id` and `BridgeMCPTestSealed` baton constant.  | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// BridgeMCPTestModuleID publishes the dot-separated test bench identity matching Block 1 @id.                       // | || [C.3] DOC_ID    ||
const BridgeMCPTestModuleID string = "test.unit.substrate.bridge_mcp"                                                // | || [C.3] SEAL_ID   ||
// BridgeMCPTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                     // | || [C.3] DOC_SLD   ||
const BridgeMCPTestSealed uint32 = 1                                                                               // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitBridgeMCPTest`/`CommitBridgeMCPTest` and `@closing_contract`.     | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitBridgeMCPTest` checks POD pins in O(1); `CommitBridgeMCPTest` returns `(Card, error)`.    | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitBridgeMCPTest returns true strictly when card satisfies Commit Law invariants.                           // | || [C.4] DOC_CAN   ||
func CanCommitBridgeMCPTest(card BridgeMCPTestFlightCard) bool {                                                     // | || [C.4] FN_CAN    ||
    return BridgeMCPTestSealed == 1 && BridgeMCPTestModuleID != "" &&                                                // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(BridgeMCPTestStatusAwait) && card.Reserved == 0                  // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitBridgeMCPTest verifies CanCommitBridgeMCPTest before returning the verified Card.                           // | || [C.4] DOC_CMT   ||
func CommitBridgeMCPTest(card BridgeMCPTestFlightCard) (BridgeMCPTestFlightCard, error) {                            // | || [C.4] FN_CMT    ||
    if !CanCommitBridgeMCPTest(card) {                                                                               // | || [C.4] CMT_CHK   ||
        return BridgeMCPTestFlightCard{}, ErrBridgeMCPTestPrecondition                                               // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms Phone HTTP/MCP and PC Stdio MCP stay safe and properly separated.             : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_test`.           : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Go 1.26 unit-test closing port publishing `BridgeMCPTestModuleID`|| [C.5] ENGINE    ||
// ||   :   `BridgeMCPTestSealed`, `BridgeMCPTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.                      : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` tests & preflight clear; FlightCard commits live.            : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : MIN-cap fallback probe holds calmly at rest before MCP loop run.           : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches MCP auth or scope drift.   : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken caliper or failed PreflightBridgeMCPTest locks suite closed safely. : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Deuteronomy 16:12 (open:WEB) [C22.9[--0--]]                                              : || [C.5] THIRD_REF ||
// ||   :   "You shall remember that you were a bondservant in Egypt: and you shall observe and do these statutes."     : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
