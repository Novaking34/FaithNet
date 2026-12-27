// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI SUBSTRATE SANDBOX UNIT SUITE    | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/sandbox_test.go                               | || [M.1] FILE      ||
// || | @id            test.unit.substrate.sandbox                                                                      | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Level 2 Workbench)                                      | || [M.2] LAYER     ||
// || | @archetype     go_unit_test | operational | std_only | zero_deps | cgo_disabled | tier_1_working                | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_unit_suite ] | Option A 143+1 LF = 144 B | Go 1.26                                 | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-12-16                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/sandbox.go`                                | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `os`, `bytes`) | `-race` verified | static              | || [M.5] PROFILE   ||
// || | @scale         O(1) deterministic Zero-Brick, Tool-vs-Shell & Read-vs-Write probes                              | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/sandbox.go                  | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Strictly Go stdlib (`testing`); zero mutations outside `t.TempDir()`.                         | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 5 `TestSandboxUnit_*` functions live in Block 4 `A.4`.      | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Nahum 2:1                                                                                      : || [Z:-1] KJV (0)  ||
// ||   :   "He that dasheth in pieces is come up before thy face: keep the munition, watch the"                        : || [Z:-1] KJV_TXT  ||
// ||   :   "way, make thy loins strong, fortify thy power mightily." [C93.101[0-+-+]]                                  : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Jeremiah 52:24                                                                                 : || [Z:-1] WEB (+1) ||
// ||   :   "The captain of the guard took Seraiah the chief priest, and Zephaniah the second"                          : || [Z:-1] WEB_TXT  ||
// ||   :   "priest, and the three keepers of the threshold:" [C83.131[00+0+]]                                          : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C93.101[0-+-+]] (Nahum 2:1) | [C83.131[00+0+]] (Jeremiah 52:24) dual-witness anchor           : || [Z:-1] ANCHOR   ||
// ||   : @principle     Keepers of the threshold guard host silicon from bricking while leaving honest work free.      : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:0e03f8b11c1986c2134442ba:47a1eee02bdd2e2194662089ab7b52f139a4912ffc299bca      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms the Level-2 workbench blocks host-bricking commands without choking work.   : || [M.8] HUMAN     ||
// ||   :   For Intermediate Developers: Verifies `RunSandbox`, `CheckZeroBrickCommand`, `EvaluateToolVsShellWisdom`,   : || [M.8] INTERMED  ||
// ||   :     `EvaluateReadVsWriteWisdom`, and `BuildSandboxEnv` across all 4 Ontological Sections in Block 4 `A.4`.    : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` isolation on `sandbox.go`            : || [M.8] ENGINE    ||
// ||   :     3-Pillar Zero-Brick & low-RAM guards with 16B `SandboxTestProofSheet` baton sealing under `-race`.        : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Sandbox Unit Intake, Pins & PODs  | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`unit/substrate/sandbox_test.go`).     | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `sandboxUnitSuiteName`, host & error codes.     | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `SandboxTestStatus`, `SandboxTestFlightCard` & 16B ProofSheet.       | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/sandbox.go`.| || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Tests public 3-Pillar Zero-Brick workbench & wisdom advisors cleanly with zero internal coupling.   | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/sandbox.go` across all 4 Ontological Sections.                    // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib testing packages plus `substrate` and `tests/common`.                    | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Level-2 Zero-Brick & low-RAM guard tests hermetic and offline-runnable under `-race`.         | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines all workbench roots to `t.TempDir()`.              | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYT   ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `sandboxUnitSuiteName`, corridor bounds, host & diagnostic codes.        | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` sandbox checks inside Block 4.         | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifySandboxTestCalipers()` inside Block 4.      | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // sandboxUnitSuiteName labels the substrate/sandbox.go unit verification suite.                                 // | || [O.3] DOC_SN    ||
    sandboxUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.sandbox"                                  // | || [O.3] SUITE_NM  ||
    // SandboxTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                        // | || [O.3] DOC_REV   ||
    SandboxTestInterfaceRev uint32 = 5                                                                             // ==| || [PIN] REV=5     ||
    // SandboxTestWordMinBits locks the survival minimum binary word width (16 bits).                                // | || [O.3] DOC_WMIN  ||
    SandboxTestWordMinBits uint32 = 16                                                                               // | || [PIN] W_MIN=16  ||
    // SandboxTestWordMaxBits locks the ceiling binary word width (64 bits).                                         // | || [O.3] DOC_WMAX  ||
    SandboxTestWordMaxBits uint32 = 64                                                                               // | || [PIN] W_MAX=64  ||
    // SandboxTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                            // | || [O.3] DOC_TMIN  ||
    SandboxTestTritMinLanes uint32 = 8                                                                               // | || [PIN] T_MIN=8   ||
    // SandboxTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                    // | || [O.3] DOC_TMAX  ||
    SandboxTestTritMaxLanes uint32 = 32                                                                              // | || [PIN] T_MAX=32  ||
    // SandboxTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                     // | || [O.3] DOC_MINC  ||
    SandboxTestFallbackMinCap uint32 = 16                                                                            // | || [PIN] MIN_CAP   ||
    // SandboxTestIdealCap is the default balanced workstation capacity target (64).                                 // | || [O.3] DOC_IDLC  ||
    SandboxTestIdealCap uint32 = 64                                                                                  // | || [DFLT] IDEAL=64 ||
    // SandboxTestMaxCap is the inclusive upper capacity ceiling (256).                                              // | || [O.3] DOC_MAXC  ||
    SandboxTestMaxCap uint32 = 256                                                                                   // | || [PIN] MAX_CAP   ||
    // SandboxTestBufferCap selects the active default capacity bounded to SandboxTestIdealCap.                      // | || [O.3] DOC_BUFC  ||
    SandboxTestBufferCap uint32 = SandboxTestIdealCap                                                                // | || [DFLT] BUF_CAP  ||
    // SandboxTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                // | || [O.3] DOC_TIER  ||
    SandboxTestElasticTier uint8 = 1                                                                                 // | || [DFLT] TIER=1   ||
    // SandboxTestHostOS reports the target operating system name supplied by Go runtime.                            // | || [O.3] DOC_HOS   ||
    SandboxTestHostOS string = runtime.GOOS                                                                          // | || [HOST] OS       ||
    // SandboxTestHostArch reports the target CPU architecture name supplied by Go runtime.                          // | || [O.3] DOC_HARCH ||
    SandboxTestHostArch string = runtime.GOARCH                                                                      // | || [HOST] ARCH     ||
    // SandboxTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                     // | || [O.3] DOC_E0    ||
    SandboxTestErrOk uint16 = 0                                                                                      // | || [ERR] OK=0      ||
    // SandboxTestErrFault marks a recoverable unit suite fault [E-TST-1801] (1).                                    // | || [O.3] DOC_E1    ||
    SandboxTestErrFault uint16 = 1                                                                                   // | || [ERR] FAULT=1   ||
    // SandboxTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1802] (2).                     // | || [O.3] DOC_E2    ||
    SandboxTestErrTripwire uint16 = 2                                                                              // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: SandboxTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]--------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `SandboxTestStatus`, `SandboxTestFlightCard`, 16B `SandboxTestProofSheet` & error.          | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `SandboxTestProofSheet` seals 16 bytes in Block 4 `A.5`; `SandboxTestFlightCard` gates Block 5.     | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// SandboxTestStatus models quad-state DAR verdicts inside substrate/sandbox unit probes.                            // | || [O.4] DOC_SC    ||
type SandboxTestStatus int8                                                                                          // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // SandboxTestStatusHalt signals an invariant tripwire halt (-2).                                                // | || [O.4] DOC_SH    ||
    SandboxTestStatusHalt SandboxTestStatus = -2                                                                     // | || [O.4] HALT      ||
    // SandboxTestStatusRollback signals a caught recoverable fault (-1).                                            // | || [O.4] DOC_SR    ||
    SandboxTestStatusRollback SandboxTestStatus = -1                                                                 // | || [O.4] ROLLBACK  ||
    // SandboxTestStatusAwait signals standing neutral equilibrium (0).                                              // | || [O.4] DOC_SA    ||
    SandboxTestStatusAwait SandboxTestStatus = 0                                                                     // | || [O.4] AWAIT     ||
    // SandboxTestStatusProceed signals clean nominal pass (+1).                                                     // | || [O.4] DOC_SP    ||
    SandboxTestStatusProceed SandboxTestStatus = 1                                                                   // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrSandboxTestPrecondition signals a failed sandbox unit suite invariant [E-TST-1802].                            // | || [O.4] DOC_EP    ||
var ErrSandboxTestPrecondition = errors.New("substrate sandbox unit suite precondition failed")                      // | || [O.4] ERR_PRE   ||
// SandboxTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                            // | || [O.4] DOC_FC    ||
type SandboxTestFlightCard struct {                                                                                  // | || [O.4] FC_DEF    ||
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
// SandboxTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                        // | || [O.4] DOC_PS    ||
type SandboxTestProofSheet struct {                                                                                  // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to SandboxTestErrOk/Fault/Tripwire [E-TST-1801..1802] (6..7).                      // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib testing tools upfront before Zero-Brick & sudo-stewardship tests run.     : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `SandboxTestFlightCard`, `SandboxTestProofSheet`) ahead of Block 3 helpers and Block 4 `TestSandboxUnit_*`. : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `SandboxTest*` prefixing cleanly inside shared `package substrate_unit_test`.                               : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Sandbox Fixture Helpers & Protocol        | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure low-RAM `/proc/meminfo` fixture & corridor selector (zero `func Test*()`).   | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `sandboxTestLowRAMRoot` creating an isolated low-headroom `/proc` tree.   | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `SandboxTestProtocolStatus` mapping bench capacity onto T4 polarity.      | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Isolated Low-RAM Proc Fixture Builder | Z=0 FIXTURES ]----------------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Creates a synthetic `/proc/meminfo` under `t.TempDir()` reporting `2,048 MiB` available RAM.        | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Lets low-RAM guard tests verify heavy-command refusal vs read-only pass without touching `/proc`.   | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses `t.TempDir()` + `os.MkdirAll` + `os.WriteFile` with strictly hermetic disk writes.             | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Low-RAM Synthetic RootFS Helper ([MIN/REQ]) ]------------------------------------------------------ | || [B.1.1] LOW_RAM ||
// || | - - [ Group B.1.1.a: `sandboxTestLowRAMRoot` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// sandboxTestLowRAMRoot builds an isolated fake /proc/meminfo tree reporting low RAM headroom.                      // | || [B.1] DOC_LR    ||
func sandboxTestLowRAMRoot(t *testing.T) string {                                                                    // | || [B.1] FN_LR     ||
    t.Helper()                                                                                                       // | || [B.1] LR_01     ||
    root := t.TempDir()                                                                                              // | || [B.1] LR_02     ||
    procDir := filepath.Join(root, "proc")                                                                           // | || [B.1] LR_03     ||
    if err := os.MkdirAll(procDir, 0o755); err != nil {                                                              // | || [B.1] LR_04     ||
        t.Fatal(err)                                                                                                 // | || [B.1] LR_05     ||
    }                                                                                                                // | || [B.1] LR_06     ||
    mem := "MemTotal:       16000000 kB\nMemAvailable:    2097152 kB\n"                                              // | || [B.1] LR_07     ||
    if err := os.WriteFile(filepath.Join(procDir, "meminfo"), []byte(mem), 0o644); err != nil {                      // | || [B.1] LR_08     ||
        t.Fatal(err)                                                                                                 // | || [B.1] LR_09     ||
    }                                                                                                                // | || [B.1] LR_10     ||
    return root                                                                                                      // | || [B.1] LR_RET    ||
}                                                                                                                    // | || [B.1] FN_LRE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `SandboxTestStatusProceed`, `Await`, or `Rollback`.              | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[SandboxTestFallbackMinCap ..= SandboxTestMaxCap]` with `0` held at neutral `Await`.     | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `SandboxTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// SandboxTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                        // | || [B.2] DOC_PS    ||
func SandboxTestProtocolStatus(capVal uint32) SandboxTestStatus {                                                    // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return SandboxTestStatusAwait                                                                                // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < SandboxTestFallbackMinCap || capVal > SandboxTestMaxCap {                                            // | || [B.2] PS_OOB    ||
        return SandboxTestStatusRollback                                                                             // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return SandboxTestStatusProceed                                                                                // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps fake low-RAM `/proc` fixtures tidy ahead of the 3-Pillar Zero-Brick tests.       : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `sandboxTestLowRAMRoot` and `SandboxTestProtocolStatus` cleanly inside  : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestSandboxUnit_*` entrypoint.            : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Sandbox 4-Section Bench | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`sandbox_test.go`).             | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifySandboxTestCalipers` pinning Rev 5, width ladder & T4 enums.          | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightSandboxTest` verifying calipers & `substrate.IsSandboxReady()`.    | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `SandboxTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coords.      | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Emergence   : `5` race-safe `TestSandboxUnit_*` tests under `go test -count=1 -race`.      | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildSandboxTestProofSheet` (16B POD, 1x eval, earned baton).    | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `SandboxTestStatus` pins.     | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts sandbox-suite execution fail-closed if bench bounds ever drift out of order.                  | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightSandboxTest()` before tests run.       | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifySandboxTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                         // | || [A.1] DOC_CAL   ||
func VerifySandboxTestCalipers() bool {                                                                              // | || [A.1] FN_CAL    ||
    return SandboxTestInterfaceRev == 5 && sandboxUnitSuiteName != "" &&                                             // | || [A.1] REV_PIN   ||
        (SandboxTestWordMinBits/2) == SandboxTestTritMinLanes &&                                                     // | || [A.1] LAD_MIN   ||
        (SandboxTestTritMaxLanes*2) == SandboxTestWordMaxBits &&                                                     // | || [A.1] LAD_MAX   ||
        SandboxTestFallbackMinCap > 0 && SandboxTestFallbackMinCap <= SandboxTestIdealCap &&                         // | || [A.1] ENV_LO    ||
        SandboxTestIdealCap <= SandboxTestMaxCap &&                                                                  // | || [A.1] ENV_HI    ||
        SandboxTestBufferCap >= SandboxTestFallbackMinCap &&                                                         // | || [A.1] CORR_MIN  ||
        SandboxTestBufferCap <= SandboxTestMaxCap &&                                                                 // | || [A.1] CORR_MAX  ||
        SandboxTestErrOk == 0 && SandboxTestErrFault != 0 && SandboxTestErrTripwire != 0 &&                          // | || [A.1] ERR_PIN   ||
        SandboxTestStatusProceed == 1 && SandboxTestStatusAwait == 0 &&                                              // | || [A.1] T4_HI     ||
        SandboxTestStatusRollback == -1 && SandboxTestStatusHalt == -2                                             // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsSandboxReady()` reports READY cleanly.                  | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures Level-2 stewardship workbench is ready before running Zero-Brick unit tests.                | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Sandbox Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// PreflightSandboxTest verifies suite calipers and substrate sandbox readiness cleanly in memory.                   // | || [A.2] DOC_PF    ||
func PreflightSandboxTest() error {                                                                                  // | || [A.2] FN_PF     ||
    if !VerifySandboxTestCalipers() {                                                                                // | || [A.2] CAL_CHK   ||
        return errors.New("sandbox test preflight failed: static calipers drifted")                                  // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsSandboxReady() {                                                                                 // | || [A.2] RDY_CHK   ||
        return errors.New("sandbox test preflight failed: substrate.IsSandboxReady returned false")                  // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `SandboxTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + `DAR_MAP`.        | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`SandboxTestStatusHalt`) on broken preflight before Block 5 probes commit.            | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightSandboxTest` and `SandboxTestProtocolStatus` cleanly in memory.                  | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// SandboxTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                      // | || [A.3] DOC_TG    ||
func SandboxTestTriadGate(capVal uint32) SandboxTestStatus {                                                         // | || [A.3] FN_TG     ||
    if PreflightSandboxTest() != nil {                                                                               // | || [A.3] GATE_WIRE ||
        return SandboxTestStatusHalt                                                                                 // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return SandboxTestProtocolStatus(capVal)                                                                       // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=sandbox_readiness@R10 | A.3=sandbox_triad@R15 | A.4=test_sandbox@R5       | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Emergence (Four-Section Race-Safe Go Unit Tests) | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestSandboxUnit_*` suites over 3-Pillar Zero-Brick guards.           | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves hardware/radio blocks, low-RAM limits, sudo `--maint` & env redaction hold exact live.       | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestSandboxUnit`.                   | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestSandboxUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// TestSandboxUnit_Sec1_WorkbenchInitExecLogAndReset checks init, status, --cwd exec & reset.                        // | || [A.4] DOC_S1    ||
func TestSandboxUnit_Sec1_WorkbenchInitExecLogAndReset(t *testing.T) {                                               // | || [A.4] FN_S1     ||
    sbRoot := filepath.Join(t.TempDir(), "level2_sandbox")                                                           // | || [A.4] S1_01     ||
    customCwd := t.TempDir()                                                                                         // | || [A.4] S1_02     ||
    var out, errBuf bytes.Buffer                                                                                     // | || [A.4] S1_03     ||
    initOpts := substrate.SandboxOptions{Root: sbRoot, Init: true}                                                   // | || [A.4] S1_04A    ||
    code, err := substrate.RunSandbox("", initOpts, &out, &errBuf)                                                   // | || [A.4] S1_04     ||
    if err != nil || code != substrate.ExitOK ||                                                                     // | || [A.4] S1_05A    ||
        !strings.Contains(out.String(), "CPI_SI_SANDBOX_INIT_OK") {                                                  // | || [A.4] S1_05     ||
        t.Fatalf("[SEC 1] init failed: code=%d err=%v out=%s", code, err, out.String())                              // | || [A.4] S1_06     ||
    }                                                                                                                // | || [A.4] S1_07     ||
    out.Reset()                                                                                                      // | || [A.4] S1_08     ||
    statOpts := substrate.SandboxOptions{Root: sbRoot, Status: true}                                                 // | || [A.4] S1_09A    ||
    code, err = substrate.RunSandbox("", statOpts, &out, &errBuf)                                                    // | || [A.4] S1_09     ||
    if err != nil || code != substrate.ExitOK ||                                                                     // | || [A.4] S1_10     ||
        !strings.Contains(out.String(), "Zero-Brick Stewardship Workbench Status") {                                 // | || [A.4] S1_11     ||
        t.Fatalf("[SEC 1] status failed: code=%d err=%v out=%s", code, err, out.String())                            // | || [A.4] S1_12     ||
    }                                                                                                                // | || [A.4] S1_13     ||
    out.Reset()                                                                                                      // | || [A.4] S1_14     ||
    exOpts := substrate.SandboxOptions{                                                                              // | || [A.4] S1_15     ||
        Root: sbRoot, Cwd: customCwd, TimeoutSec: 15, Exec: true,                                                    // | || [A.4] S1_16     ||
        CmdArgs: []string{"/bin/sh", "-c", "printf workbench-ok > ./probe.txt && cat ./probe.txt"},                  // | || [A.4] S1_17     ||
    }                                                                                                                // | || [A.4] S1_18     ||
    code, err = substrate.RunSandbox("", exOpts, &out, &errBuf)                                                      // | || [A.4] S1_19     ||
    if err != nil || code != substrate.ExitOK || strings.TrimSpace(out.String()) != "workbench-ok" {                 // | || [A.4] S1_20     ||
        t.Fatalf("[SEC 1] --cwd exec failed: code=%d err=%v out=%s err=%s",                                          // | || [A.4] S1_21     ||
            code, err, out.String(), errBuf.String())                                                                // | || [A.4] S1_22     ||
    }                                                                                                                // | || [A.4] S1_23     ||
    out.Reset()                                                                                                      // | || [A.4] S1_24     ||
    logOpts := substrate.SandboxOptions{Root: sbRoot, Log: true, LogLimit: 10}                                       // | || [A.4] S1_25     ||
    code, err = substrate.RunSandbox("", logOpts, &out, &errBuf)                                                     // | || [A.4] S1_26     ||
    if err != nil || code != substrate.ExitOK || !strings.Contains(out.String(), "WORKBENCH_EXEC") {                 // | || [A.4] S1_27     ||
        t.Fatalf("[SEC 1] log failed: code=%d err=%v out=%s", code, err, out.String())                               // | || [A.4] S1_28     ||
    }                                                                                                                // | || [A.4] S1_29     ||
    scratch := filepath.Join(sbRoot, "work", "temp.txt")                                                             // | || [A.4] S1_30     ||
    note := filepath.Join(sbRoot, "notes", "stewardship.md")                                                         // | || [A.4] S1_31     ||
    if err := os.WriteFile(scratch, []byte("drop"), 0o644); err != nil {                                             // | || [A.4] S1_32     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_33     ||
    }                                                                                                                // | || [A.4] S1_34     ||
    if err := os.WriteFile(note, []byte("keep"), 0o644); err != nil {                                                // | || [A.4] S1_35     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_36     ||
    }                                                                                                                // | || [A.4] S1_37     ||
    out.Reset()                                                                                                      // | || [A.4] S1_38     ||
    rstOpts := substrate.SandboxOptions{Root: sbRoot, Reset: true}                                                   // | || [A.4] S1_39A    ||
    code, err = substrate.RunSandbox("", rstOpts, &out, &errBuf)                                                     // | || [A.4] S1_39     ||
    if err != nil || code != substrate.ExitOK ||                                                                     // | || [A.4] S1_40A    ||
        !strings.Contains(out.String(), "CPI_SI_SANDBOX_RESET_OK") {                                                 // | || [A.4] S1_40     ||
        t.Fatalf("[SEC 1] reset failed: code=%d err=%v out=%s", code, err, out.String())                             // | || [A.4] S1_41     ||
    }                                                                                                                // | || [A.4] S1_42     ||
    if _, err := os.Stat(scratch); !os.IsNotExist(err) {                                                             // | || [A.4] S1_43     ||
        t.Fatalf("[SEC 1] expected work/temp.txt to be removed by --reset")                                          // | || [A.4] S1_44     ||
    }                                                                                                                // | || [A.4] S1_45     ||
    if _, err := os.Stat(note); err != nil {                                                                         // | || [A.4] S1_46     ||
        t.Fatalf("[SEC 1] expected notes/stewardship.md to survive --reset")                                         // | || [A.4] S1_47     ||
    }                                                                                                                // | || [A.4] S1_48     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestSandboxUnit_Sec2_ZeroBrickGuardBlocksRealHardwareAndArchiveHarms blocks bricking & low RAM.                   // | || [A.4] DOC_S2    ||
func TestSandboxUnit_Sec2_ZeroBrickGuardBlocksRealHardwareAndArchiveHarms(t *testing.T) {                            // | || [A.4] FN_S2     ||
    badRoots := []string{                                                                                            // | || [A.4] S2_01     ||
        "", "/", "/etc/level2_sandbox", "/tmp/repo/.agents/level2_sandbox",                                          // | || [A.4] S2_02     ||
        "/tmp/repo/.git/level2_sandbox", "/tmp/repo/<TRACK 0> : {Silicon}/level2_sandbox",                           // | || [A.4] S2_03     ||
        "/run/media/professorseanex/Project/level2_sandbox",                                                         // | || [A.4] S2_04     ||
    }                                                                                                                // | || [A.4] S2_05     ||
    for _, r := range badRoots {                                                                                     // | || [A.4] S2_06     ||
        if err := substrate.ValidateSandboxRoot(r); err == nil {                                                     // | || [A.4] S2_07     ||
            t.Fatalf("[SEC 2] expected ValidateSandboxRoot to reject %q", r)                                         // | || [A.4] S2_08     ||
        }                                                                                                            // | || [A.4] S2_09     ||
    }                                                                                                                // | || [A.4] S2_10     ||
    brickCmds := [][]string{                                                                                         // | || [A.4] S2_11     ||
        {"mkfs.ext4", "/dev/nvme0n1p2"}, {"sudo", "wipefs", "-a", "/dev/nvme0n1"},                                   // | || [A.4] S2_12     ||
        {"dd", "if=/dev/zero", "of=/dev/nvme0n1", "bs=1M"}, {"sudo", "rm", "-rf", "/boot"},                          // | || [A.4] S2_13     ||
        {"nmcli", "radio", "wifi", "off"}, {"rfkill", "block", "wifi"},                                              // | || [A.4] S2_14     ||
        {"ip", "link", "set", "wlp3s0", "down"}, {"sudo", "modprobe", "-r", "rtw89_8852ce"},                         // | || [A.4] S2_15     ||
        {"rm", "-rf", "/run/media/professorseanex/Project/Iteration2"},                                              // | || [A.4] S2_16A    ||
        {"agy-bridge", "sync-policy"},                                                                               // | || [A.4] S2_16     ||
        {"bash", "-c", "echo hi && sudo mkfs.vfat /dev/sda1"},                                                       // | || [A.4] S2_17     ||
    }                                                                                                                // | || [A.4] S2_18     ||
    for _, c := range brickCmds {                                                                                    // | || [A.4] S2_19     ||
        if blocked, _ := substrate.CheckZeroBrickCommand(c); !blocked {                                              // | || [A.4] S2_20     ||
            t.Fatalf("[SEC 2] expected Zero-Brick guard to block %v", c)                                             // | || [A.4] S2_21     ||
        }                                                                                                            // | || [A.4] S2_22     ||
    }                                                                                                                // | || [A.4] S2_23     ||
    lowRAMRoot := sandboxTestLowRAMRoot(t)                                                                           // | || [A.4] S2_24     ||
    sbRoot := filepath.Join(t.TempDir(), "level2_sandbox")                                                           // | || [A.4] S2_25     ||
    var out, errBuf bytes.Buffer                                                                                     // | || [A.4] S2_26     ||
    hOpts := substrate.SandboxOptions{                                                                               // | || [A.4] S2_27     ||
        Root: sbRoot, HostRootFS: lowRAMRoot, Exec: true,                                                            // | || [A.4] S2_28A    ||
        CmdArgs: []string{"/bin/sh", "-c", "echo heavy"},                                                            // | || [A.4] S2_28     ||
    }                                                                                                                // | || [A.4] S2_29     ||
    if code, err := substrate.RunSandbox("", hOpts, &out, &errBuf); err == nil ||                                    // | || [A.4] S2_30     ||
        code != substrate.ExitRuntimeFail {                                                                          // | || [A.4] S2_31     ||
        t.Fatalf("[SEC 2] expected low-RAM refusal, got code=%d err=%v", code, err)                                  // | || [A.4] S2_32     ||
    }                                                                                                                // | || [A.4] S2_33     ||
    out.Reset()                                                                                                      // | || [A.4] S2_34     ||
    dOpts := substrate.SandboxOptions{                                                                               // | || [A.4] S2_35     ||
        Root: sbRoot, HostRootFS: lowRAMRoot, Exec: true, CmdArgs: []string{"uname", "-s"},                          // | || [A.4] S2_36     ||
    }                                                                                                                // | || [A.4] S2_37     ||
    if code, err := substrate.RunSandbox("", dOpts, &out, &errBuf); err != nil ||                                    // | || [A.4] S2_38     ||
        code != substrate.ExitOK {                                                                                   // | || [A.4] S2_39     ||
        t.Fatalf("[SEC 2] read-only diag should pass under low RAM: code=%d err=%v",                                 // | || [A.4] S2_40A    ||
            code, err)                                                                                               // | || [A.4] S2_40     ||
    }                                                                                                                // | || [A.4] S2_41     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestSandboxUnit_Sec3_ToolVsShellAndReadVsWriteWisdomInvariants checks Pillars 2 & 3 wisdom.                       // | || [A.4] DOC_S3    ||
func TestSandboxUnit_Sec3_ToolVsShellAndReadVsWriteWisdomInvariants(t *testing.T) {                                  // | || [A.4] FN_S3     ||
    stCmd := []string{"sudo", "systemctl", "status", "faithnet-ap.service"}                                          // | || [A.4] S3_01     ||
    if adv := substrate.EvaluateToolVsShellWisdom(stCmd, false); adv.Blocked || adv.NeedsMaint ||                    // | || [A.4] S3_02     ||
        adv.Verdict != substrate.VerdictShellFit {                                                                   // | || [A.4] S3_03     ||
        t.Fatalf("[SEC 3] read-first sudo status should pass cleanly, got %+v", adv)                                 // | || [A.4] S3_04     ||
    }                                                                                                                // | || [A.4] S3_05     ||
    nmCmd := []string{"nmcli", "device", "status"}                                                                   // | || [A.4] S3_06     ||
    if adv := substrate.EvaluateToolVsShellWisdom(nmCmd, false); adv.Blocked ||                                      // | || [A.4] S3_07     ||
        adv.Verdict != substrate.VerdictShellFit {                                                                   // | || [A.4] S3_08     ||
        t.Fatalf("[SEC 3] passive nmcli device status should pass cleanly, got %+v", adv)                            // | || [A.4] S3_09     ||
    }                                                                                                                // | || [A.4] S3_10     ||
    rsCmd := []string{"sudo", "systemctl", "restart", "faithnet-ap.service"}                                         // | || [A.4] S3_11     ||
    if adv := substrate.EvaluateToolVsShellWisdom(rsCmd, false); !adv.NeedsMaint ||                                  // | || [A.4] S3_12     ||
        adv.Verdict != substrate.VerdictStewardshipNeedsMaint {                                                      // | || [A.4] S3_13     ||
        t.Fatalf("[SEC 3] sudo mutation without --maint should pause at 0:AWAIT, got %+v", adv)                      // | || [A.4] S3_14     ||
    }                                                                                                                // | || [A.4] S3_15     ||
    if adv := substrate.EvaluateToolVsShellWisdom(rsCmd, true); adv.Blocked || adv.NeedsMaint ||                     // | || [A.4] S3_16     ||
        adv.Verdict != substrate.VerdictStewardshipMaintReady {                                                      // | || [A.4] S3_17     ||
        t.Fatalf("[SEC 3] sudo --maint should be STEWARDSHIP_SUDO_READY, got %+v", adv)                              // | || [A.4] S3_18     ||
    }                                                                                                                // | || [A.4] S3_19     ||
    prefs := [][]string{                                                                                             // | || [A.4] S3_20     ||
        {"python3", "-c", "print(1)"}, {"nvidia-smi"},                                                               // | || [A.4] S3_21     ||
        {"sed", "-i", "s/a/b/g", "omnicode/Makefile"},                                                               // | || [A.4] S3_22A    ||
        {"gdrive", "mutate", "update", "ID", "file.md"},                                                             // | || [A.4] S3_22     ||
    }                                                                                                                // | || [A.4] S3_23     ||
    for _, toolPref := range prefs {                                                                                 // | || [A.4] S3_24     ||
        adv := substrate.EvaluateToolVsShellWisdom(toolPref, false)                                                  // | || [A.4] S3_25     ||
        if adv.Blocked || adv.Verdict != substrate.VerdictToolPreferred {                                            // | || [A.4] S3_26     ||
            t.Fatalf("[SEC 3] expected non-blocking TOOL_PREFERRED for %v, got %+v", toolPref, adv)                  // | || [A.4] S3_27     ||
        }                                                                                                            // | || [A.4] S3_28     ||
    }                                                                                                                // | || [A.4] S3_29     ||
    if s := substrate.EvaluateReadVsWriteWisdom("/tmp/spike", "write"); !s.Allowed ||                                // | || [A.4] S3_30     ||
        s.Zone != substrate.ZoneScratchTrial {                                                                       // | || [A.4] S3_31     ||
        t.Fatalf("[SEC 3] expected /tmp writable SCRATCH_TRIAL_ZONE, got %+v", s)                                    // | || [A.4] S3_32     ||
    }                                                                                                                // | || [A.4] S3_33     ||
    etcP := "/etc/sysctl.d/99-zram-tuning.conf"                                                                      // | || [A.4] S3_34     ||
    if s := substrate.EvaluateReadVsWriteWisdom(etcP, "write"); !s.Allowed || !s.RequiresMaint ||                    // | || [A.4] S3_35     ||
        s.Zone != substrate.ZoneHostMaintenance {                                                                    // | || [A.4] S3_36     ||
        t.Fatalf("[SEC 3] expected /etc write to require --maint, got %+v", s)                                       // | || [A.4] S3_37     ||
    }                                                                                                                // | || [A.4] S3_38     ||
    projP := "/run/media/professorseanex/Project/TheVoid"                                                            // | || [A.4] S3_39     ||
    if s := substrate.EvaluateReadVsWriteWisdom(projP, "read"); !s.Allowed ||                                        // | || [A.4] S3_40     ||
        s.Zone != substrate.ZoneSacredArchiveOrBrick {                                                               // | || [A.4] S3_41     ||
        t.Fatalf("[SEC 3] expected Project archive read allowed, got %+v", s)                                        // | || [A.4] S3_42     ||
    }                                                                                                                // | || [A.4] S3_43     ||
    if s := substrate.EvaluateReadVsWriteWisdom(projP, "write"); s.Allowed ||                                        // | || [A.4] S3_44     ||
        s.Zone != substrate.ZoneSacredArchiveOrBrick {                                                               // | || [A.4] S3_45     ||
        t.Fatalf("[SEC 3] expected Project archive write blocked, got %+v", s)                                       // | || [A.4] S3_46     ||
    }                                                                                                                // | || [A.4] S3_47     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestSandboxUnit_Sec4_EnvModesRedactionAdvisorsAndPreflight checks env redaction & advisors.                       // | || [A.4] DOC_S4    ||
func TestSandboxUnit_Sec4_EnvModesRedactionAdvisorsAndPreflight(t *testing.T) {                                      // | || [A.4] FN_S4     ||
    sbRoot := filepath.Join(t.TempDir(), "level2_sandbox")                                                           // | || [A.4] S4_01     ||
    base := []string{"PATH=/usr/bin:/bin", "CARGO_HOME=/opt/cargo", "FIREBASE_TOKEN=tok-123"}                        // | || [A.4] S4_02     ||
    normEnv := strings.Join(substrate.BuildSandboxEnv(sbRoot, base, false), "\n")                                    // | || [A.4] S4_03     ||
    if !strings.Contains(normEnv, "CARGO_HOME=/opt/cargo") ||                                                        // | || [A.4] S4_04     ||
        !strings.Contains(normEnv, "CPI_SI_SANDBOX_LEVEL=2") {                                                       // | || [A.4] S4_05     ||
        t.Fatalf("[SEC 4] default workbench env dropped workstation tool vars")                                      // | || [A.4] S4_06     ||
    }                                                                                                                // | || [A.4] S4_07     ||
    isoEnv := strings.Join(substrate.BuildSandboxEnv(sbRoot, base, true), "\n")                                      // | || [A.4] S4_08     ||
    if strings.Contains(isoEnv, "tok-123") || !strings.Contains(isoEnv, "CPI_SI_SANDBOX_LEVEL=2") {                  // | || [A.4] S4_09     ||
        t.Fatalf("[SEC 4] --isolated-env leaked secret or dropped sandbox tag")                                      // | || [A.4] S4_10     ||
    }                                                                                                                // | || [A.4] S4_11     ||
    var out, errBuf bytes.Buffer                                                                                     // | || [A.4] S4_12     ||
    advOpts := substrate.SandboxOptions{                                                                             // | || [A.4] S4_13A    ||
        Advise: true, CmdArgs: []string{"python3", "-c", "print(42)"},                                               // | || [A.4] S4_13     ||
    }                                                                                                                // | || [A.4] S4_13E    ||
    if code, err := substrate.RunSandbox("", advOpts, &out, &errBuf); err != nil ||                                  // | || [A.4] S4_14     ||
        code != substrate.ExitOK ||                                                                                  // | || [A.4] S4_15A    ||
        !strings.Contains(out.String(), substrate.VerdictToolPreferred) {                                            // | || [A.4] S4_15     ||
        t.Fatalf("[SEC 4] --advise failed: code=%d err=%v out=%s", code, err, out.String())                          // | || [A.4] S4_16     ||
    }                                                                                                                // | || [A.4] S4_17     ||
    out.Reset()                                                                                                      // | || [A.4] S4_18     ||
    cpOpts := substrate.SandboxOptions{                                                                              // | || [A.4] S4_19A    ||
        CheckPath: "/run/media/professorseanex/Project/test.txt", Intent: "write",                                   // | || [A.4] S4_19     ||
    }                                                                                                                // | || [A.4] S4_19E    ||
    if code, err := substrate.RunSandbox("", cpOpts, &out, &errBuf); err != nil ||                                   // | || [A.4] S4_20     ||
        code != substrate.ExitRuntimeFail {                                                                          // | || [A.4] S4_21     ||
        t.Fatalf("[SEC 4] --check-path write on Project expected fail, code=%d err=%v",                              // | || [A.4] S4_22A    ||
            code, err)                                                                                               // | || [A.4] S4_22     ||
    }                                                                                                                // | || [A.4] S4_23     ||
    common.AssertCheckPass(t, substrate.PreflightSandbox(), "PreflightSandbox")                                      // | || [A.4] S4_24     ||
    if !substrate.IsSandboxReady() {                                                                                 // | || [A.4] S4_25     ||
        t.Fatalf("[SEC 4] IsSandboxReady returned false")                                                            // | || [A.4] S4_26     ||
    }                                                                                                                // | || [A.4] S4_27     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestSandboxUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                        // | || [A.4] DOC_B4    ||
func TestSandboxUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                        // | || [A.4] FN_B4     ||
    if !IsSandboxTestReady() {                                                                                       // | || [A.4] B4_RDY    ||
        t.Fatal("IsSandboxTestReady returned false")                                                                 // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: 3-Pillar Zero-Brick Stewardship Workbench, sudo --maint & flight log verified.",                     // | || [A.4] B4_LG1    ||
        sandboxUnitSuiteName)                                                                                        // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `SandboxTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.        | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildSandboxTestProofSheet` releases `EarnedBaton = 1` strictly on `Validity > 0 && T4Verdict>=0`. | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildSandboxTestProofSheet synthesizes a 16-byte SandboxTestProofSheet once (1x) across Sec 1..4.                 // | || [A.5] DOC_PS1   ||
func BuildSandboxTestProofSheet(capVal uint32) SandboxTestProofSheet {                                               // | || [A.5] FN_PS     ||
    s1 := int8(SandboxTestStatusRollback)                                                                            // | || [A.5] PS_S1A    ||
    if VerifySandboxTestCalipers() {                                                                                 // | || [A.5] PS_S1B    ||
        s1 = int8(SandboxTestStatusProceed)                                                                          // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(SandboxTestStatusRollback)                                                                            // | || [A.5] PS_S2A    ||
    if PreflightSandboxTest() == nil {                                                                               // | || [A.5] PS_S2B    ||
        s2 = int8(SandboxTestStatusProceed)                                                                          // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(SandboxTestTriadGate(capVal))                                                                         // | || [A.5] PS_S3     ||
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
    if s3 >= int8(SandboxTestStatusAwait) {                                                                          // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(SandboxTestStatusRollback)                                                                      // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(SandboxTestStatusProceed)                                                                    // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(SandboxTestStatusHalt) {                                                                    // | || [A.5] PS_VLD    ||
        validity = int8(SandboxTestStatusHalt)                                                                       // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(SandboxTestStatusRollback)                                                                     // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(SandboxTestStatusProceed)                                                                   // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(SandboxTestStatusAwait) {                                                        // | || [A.5] PS_SDD    ||
        soundness = int8(SandboxTestStatusAwait)                                                                     // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := SandboxTestErrFault                                                                                       // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(SandboxTestStatusAwait) {                                                               // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = SandboxTestErrOk                                                                                       // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(SandboxTestStatusHalt) {                                                                    // | || [A.5] PS_HLT    ||
        esc = SandboxTestErrTripwire                                                                                 // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return SandboxTestProofSheet{                                                                                    // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms Level-2 workbench guards stop hardware bricking while keeping work flowing.   : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightSandboxTest`, `SandboxTestTriadGate`, `DAR_MAP` & `5`  : || [A.6] INTERMED  ||
// ||   :   `TestSandboxUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).             : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving 3-Pillar Zero-Brick    : || [A.6] ENGINE    ||
// ||   :   & wisdom checks with 16B `SandboxTestProofSheet` baton sealing under `-race`.                               : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=5 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Sandbox Unit Port      || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec | [C.2] PROJECT T4 | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS       || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 PORT ]-----+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    Exec Port     : `BuildSandboxTestFlightCard`, `ExecuteSandboxTestProbe`, `IsSandboxTestReady`.| || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] Safe-Stop 4   : 4 T4 exit positions & Double-Rail/Tryte5 projections (`243..249`).            | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  Module Seal   : `SandboxTestModuleID` + `SandboxTestSealed` earned joint baton constant.      | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  Commit Gate   : `CanCommitSandboxTest` / `CommitSandboxTest` + `@closing_contract`.           | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] Witness & Key : Tri-audience WHY, 4 witness states & derived ALGO-02 V2 3rd key.              | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Gated Flight Card & Readiness Port | Z=0 EXEC ]---------------------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildSandboxTestProofSheet` once (1x), stamps `SandboxTestFlightCard` & readiness.    | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite commits until Block 4 clears `>= SandboxTestStatusAwait`.       | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildSandboxTestFlightCard`, `ExecuteSandboxTestProbe`, `IsSandboxTestReady`, `SandboxTestLabel`.  | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildSandboxTestFlightCard populates a SandboxTestFlightCard once (1x) from Block 4 A.5.                          // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running preflight.                             // | || [C.1] DOC_FC2   ||
func BuildSandboxTestFlightCard(capVal uint32) SandboxTestFlightCard {                                               // | || [C.1] FN_FC     ||
    ps := BuildSandboxTestProofSheet(capVal)                                                                         // | || [C.1] FC_GATE   ||
    card := SandboxTestFlightCard{                                                                                   // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteSandboxTestProbe gates suite runs once (1x) through Block 4 A.5 Proof Sheet.                               // | || [C.1] DOC_EX    ||
// Returns ErrSandboxTestPrecondition [E-SBOX-0901..0902] when Proof Sheet refuses baton.                            // | || [C.1] DOC_EX2   ||
func ExecuteSandboxTestProbe(capVal uint32) (SandboxTestStatus, error) {                                             // | || [C.1] FN_EX     ||
    ps := BuildSandboxTestProofSheet(capVal)                                                                         // | || [C.1] EX_GATE   ||
    st := SandboxTestStatus(ps.T4Verdict)                                                                            // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrSandboxTestPrecondition                                                                        // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsSandboxTestReady returns true when BuildSandboxTestProofSheet earns a non-zero baton.                           // | || [C.1] DOC_RDY   ||
func IsSandboxTestReady() bool {                                                                                     // | || [C.1] FN_RDY    ||
    return BuildSandboxTestProofSheet(SandboxTestIdealCap).EarnedBaton != 0                                          // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// SandboxTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                       // | || [C.1] DOC_STS   ||
func SandboxTestStatusLabel() string {                                                                               // | || [C.1] FN_STS    ||
    if IsSandboxTestReady() {                                                                                        // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( All 5 sandbox tests pass under `-race` proving Zero-Brick & env redaction )         | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Healthy MIN-cap fallback standby before live workbench execution )                  | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Failing Zero-Brick guard, sudo clamp, or redaction leak stops promotion )           | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken caliper or failed PreflightSandboxTest locks suite gate closed safely )      | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectSandboxTestRailLabel projects a SandboxTestFlightCard onto its Double-Rail posture.                        // | || [C.2] DOC_PRL   ||
func ProjectSandboxTestRailLabel(card SandboxTestFlightCard) string {                                                // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SandboxTestStatusHalt) {                                           // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(SandboxTestStatusRollback) {                                                             // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(SandboxTestStatusAwait) {                                                                // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectSandboxTestTryte5 projects a SandboxTestFlightCard onto its Tryte5 sentinel (243..249).                    // | || [C.2] DOC_PT5   ||
func ProjectSandboxTestTryte5(card SandboxTestFlightCard) uint8 {                                                    // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SandboxTestStatusHalt) {                                           // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(SandboxTestStatusRollback) {                                                             // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(SandboxTestStatusAwait) {                                                                // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `SandboxTestModuleID` matching Block 1 `@id` and `SandboxTestSealed` baton constant.      | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// SandboxTestModuleID publishes the dot-separated test bench identity matching Block 1 @id.                         // | || [C.3] DOC_ID    ||
const SandboxTestModuleID string = "test.unit.substrate.sandbox"                                                     // | || [C.3] SEAL_ID   ||
// SandboxTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                       // | || [C.3] DOC_SLD   ||
const SandboxTestSealed uint32 = 1                                                                                 // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitSandboxTest`/`CommitSandboxTest` and declares `@closing_contract`.| || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitSandboxTest` checks POD pins in O(1); `CommitSandboxTest` returns `(FlightCard, error)`.  | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitSandboxTest returns true strictly when card satisfies Commit Law invariants cleanly.                     // | || [C.4] DOC_CAN   ||
func CanCommitSandboxTest(card SandboxTestFlightCard) bool {                                                         // | || [C.4] FN_CAN    ||
    return SandboxTestSealed == 1 && SandboxTestModuleID != "" &&                                                    // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(SandboxTestStatusAwait) && card.Reserved == 0                    // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitSandboxTest verifies CanCommitSandboxTest before returning the verified FlightCard.                         // | || [C.4] DOC_CMT   ||
func CommitSandboxTest(card SandboxTestFlightCard) (SandboxTestFlightCard, error) {                                  // | || [C.4] FN_CMT    ||
    if !CanCommitSandboxTest(card) {                                                                                 // | || [C.4] CMT_CHK   ||
        return SandboxTestFlightCard{}, ErrSandboxTestPrecondition                                                   // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms Level-2 workbench guards stop hardware bricking while keeping work flowing.   : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_test`.           : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Go 1.26 unit-test closing port publishing `SandboxTestModuleID`: || [C.5] ENGINE    ||
// ||   :   `SandboxTestSealed`, `SandboxTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.                          : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` tests & preflight clear; SandboxTestFlightCard commits live. : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : MIN-cap fallback probe holds calmly at rest before workbench launch.       : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches guard or wisdom drift.     : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken caliper or failed PreflightSandboxTest locks suite closed safely.   : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Romans 8:29 (open:WEB) [C115.208[+0+-0]]                                                 : || [C.5] THIRD_REF ||
// ||   :   "For whom he foreknew, he also predestined to be conformed to the image of his Son, that he might be the    : || [C.5] THIRD_TXT ||
// ||   :   firstborn among many brothers."                                                                             : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
