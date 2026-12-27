// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI SUBSTRATE SCENE-REEL UNIT SUITE | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/reel_test.go                                  | || [M.1] FILE      ||
// || | @id            test.unit.substrate.reel                                                                         | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Scene-Reel Chassis)                                     | || [M.2] LAYER     ||
// || | @archetype     go_unit_test | operational | std_only | zero_deps | cgo_disabled | tier_1_working                | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_unit_suite ] | Option A 143+1 LF = 144 B | Go 1.26                                 | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-12-03                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/reel.go`                                   | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `bytes`) | `-race` verified | static                    | || [M.5] PROFILE   ||
// || | @scale         O(V+E) DFS cycle detection, frontier clamps & `.tape` export checks                              | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/reel.go                     | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Strictly Go stdlib (`testing`); zero writes outside `t.TempDir()`.                            | || [M.6] INVAR 2   ||
// || |                3. Shared `buildCompileReelDoc` lives in Block 3; all 7 `TestReelUnit_*` live in Block 4 `A.4`.  | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Acts 20:24                                                                                     : || [Z:-1] KJV (0)  ||
// ||   :   "But none of these things move me, neither count I my life dear unto myself, so that"                       : || [Z:-1] KJV_TXT  ||
// ||   :   "I might finish my course with joy, and the ministry, which I have received of the"                         : || [Z:-1] KJV_TXT2 ||
// ||   :   "Lord Jesus, to testify the gospel of the grace of God." [C113.191[+0--+]]                                  : || [Z:-1] KJV_TXT3 ||
// ||   : @scripture_web 1 John 2:13                                                                                    : || [Z:-1] WEB (+1) ||
// ||   :   "I write to you, fathers, because you know him who is from the beginning. I write to"                       : || [Z:-1] WEB_TXT  ||
// ||   :   "you, young men, because you have overcome the evil one. I write to you, little"                            : || [Z:-1] WEB_TXT2 ||
// ||   :   "children, because you know the Father." [C125.188[+-+++]]                                                  : || [Z:-1] WEB_TXT3 ||
// ||   :   Coordinates: [C113.191[+0--+]] (Acts 20:24) | [C125.188[+-+++]] (1 John 2:13) dual-witness anchor           : || [Z:-1] ANCHOR   ||
// ||   : @principle     A disciplined reel finishes every scene in order before locking the tape executable.           : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:0aec9a1435992c10fd4fc951:92b6d5214f3e9e67fd55e402ed5d7116355fceac0e2f58f3      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms scene reels enforce ownership, cycle-free flow & clean `.tape` exports.     : || [M.8] HUMAN     ||
// ||   :   For Intermediate Developers: Verifies `SealScene`, `PullBaton`, `PushBaton`, `LockReelExecutable`,          : || [M.8] INTERMED  ||
// ||   :     `ExportReelTape`, and `ValidateReel` across all 4 Ontological Sections inside Block 4 `A.4`.              : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` isolation on `reel.go`               : || [M.8] ENGINE    ||
// ||   :     hindsight immutability & open-DING locks with 16B `ReelTestProofSheet` baton sealing under `-race`.       : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Reel Unit Intake, Pins & PODs     | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/reel_test.go`).  | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `reelUnitSuiteName`, host & error codes.        | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `ReelTestStatus`, `ReelTestFlightCard` & 16B `ReelTestProofSheet`.   | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/reel.go`.   | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Tests public 4-directional Scene-Reel, baton, cycle & `.tape` export APIs with zero coupling.       | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/reel.go` across all 4 Ontological Sections.                       // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib testing packages plus `substrate` and `tests/common`.                    | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Scene-Reel graph & hindsight lock unit tests hermetic and offline-runnable under `-race`.     | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines `.json` and `.tape` writes to `t.TempDir()`.       | || [O.2] DOC_HOW   ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `reelUnitSuiteName`, corridor bounds, host & diagnostic codes.           | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` scene-reel checks inside Block 4.      | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyReelTestCalipers()` inside Block 4.         | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // reelUnitSuiteName labels the substrate/reel.go unit verification suite.                                       // | || [O.3] DOC_SN    ||
    reelUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.reel"                                        // | || [O.3] SUITE_NM  ||
    // ReelTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                           // | || [O.3] DOC_REV   ||
    ReelTestInterfaceRev uint32 = 5                                                                                // ==| || [PIN] REV=5     ||
    // ReelTestWordMinBits locks the survival minimum binary word width (16 bits).                                   // | || [O.3] DOC_WMIN  ||
    ReelTestWordMinBits uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    // ReelTestWordMaxBits locks the ceiling binary word width (64 bits).                                            // | || [O.3] DOC_WMAX  ||
    ReelTestWordMaxBits uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    // ReelTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                               // | || [O.3] DOC_TMIN  ||
    ReelTestTritMinLanes uint32 = 8                                                                                  // | || [PIN] T_MIN=8   ||
    // ReelTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                       // | || [O.3] DOC_TMAX  ||
    ReelTestTritMaxLanes uint32 = 32                                                                                 // | || [PIN] T_MAX=32  ||
    // ReelTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                        // | || [O.3] DOC_MINC  ||
    ReelTestFallbackMinCap uint32 = 16                                                                               // | || [PIN] MIN_CAP   ||
    // ReelTestIdealCap is the default balanced workstation capacity target (64).                                    // | || [O.3] DOC_IDLC  ||
    ReelTestIdealCap uint32 = 64                                                                                     // | || [DFLT] IDEAL=64 ||
    // ReelTestMaxCap is the inclusive upper capacity ceiling (256).                                                 // | || [O.3] DOC_MAXC  ||
    ReelTestMaxCap uint32 = 256                                                                                      // | || [PIN] MAX_CAP   ||
    // ReelTestBufferCap selects the active default capacity bounded to ReelTestIdealCap.                            // | || [O.3] DOC_BUFC  ||
    ReelTestBufferCap uint32 = ReelTestIdealCap                                                                      // | || [DFLT] BUF_CAP  ||
    // ReelTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                   // | || [O.3] DOC_TIER  ||
    ReelTestElasticTier uint8 = 1                                                                                    // | || [DFLT] TIER=1   ||
    // ReelTestHostOS reports the target operating system name supplied by Go runtime.                               // | || [O.3] DOC_HOS   ||
    ReelTestHostOS string = runtime.GOOS                                                                             // | || [HOST] OS       ||
    // ReelTestHostArch reports the target CPU architecture name supplied by Go runtime.                             // | || [O.3] DOC_HARCH ||
    ReelTestHostArch string = runtime.GOARCH                                                                         // | || [HOST] ARCH     ||
    // ReelTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                        // | || [O.3] DOC_E0    ||
    ReelTestErrOk uint16 = 0                                                                                         // | || [ERR] OK=0      ||
    // ReelTestErrFault marks a recoverable unit suite fault [E-TST-1701] (1).                                       // | || [O.3] DOC_E1    ||
    ReelTestErrFault uint16 = 1                                                                                      // | || [ERR] FAULT=1   ||
    // ReelTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1702] (2).                        // | || [O.3] DOC_E2    ||
    ReelTestErrTripwire uint16 = 2                                                                                 // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: ReelTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]-----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `ReelTestStatus`, `ReelTestFlightCard`, 16B `ReelTestProofSheet` & sentinel error.          | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `ReelTestProofSheet` seals 16 bytes in Block 4 `A.5`; `ReelTestFlightCard` gates Block 5 witness.   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// ReelTestStatus models quad-state DAR verdicts inside substrate/reel unit probes.                                  // | || [O.4] DOC_SC    ||
type ReelTestStatus int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // ReelTestStatusHalt signals an invariant tripwire halt (-2).                                                   // | || [O.4] DOC_SH    ||
    ReelTestStatusHalt ReelTestStatus = -2                                                                           // | || [O.4] HALT      ||
    // ReelTestStatusRollback signals a caught recoverable fault (-1).                                               // | || [O.4] DOC_SR    ||
    ReelTestStatusRollback ReelTestStatus = -1                                                                       // | || [O.4] ROLLBACK  ||
    // ReelTestStatusAwait signals standing neutral equilibrium (0).                                                 // | || [O.4] DOC_SA    ||
    ReelTestStatusAwait ReelTestStatus = 0                                                                           // | || [O.4] AWAIT     ||
    // ReelTestStatusProceed signals clean nominal pass (+1).                                                        // | || [O.4] DOC_SP    ||
    ReelTestStatusProceed ReelTestStatus = 1                                                                         // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrReelTestPrecondition signals a failed reel unit suite invariant [E-TST-1702].                                  // | || [O.4] DOC_EP    ||
var ErrReelTestPrecondition = errors.New("substrate reel unit suite precondition failed")                            // | || [O.4] ERR_PRE   ||
// ReelTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                               // | || [O.4] DOC_FC    ||
type ReelTestFlightCard struct {                                                                                     // | || [O.4] FC_DEF    ||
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
// ReelTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                           // | || [O.4] DOC_PS    ||
type ReelTestProofSheet struct {                                                                                     // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to ReelTestErrOk/Fault/Tripwire [E-TST-1701..1702] (6..7).                         // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib testing tools upfront before Scene-Reel ownership & tape checks execute.  : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `ReelTestFlightCard`, `ReelTestProofSheet`) ahead of Block 3 `buildCompileReelDoc` and Block 4 tests.       : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `ReelTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                  : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Reel Fixture Builders & Protocol Selector | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure shared `buildCompileReelDoc` builder & corridor selector (zero `Test*()`).   | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `buildCompileReelDoc` shared by `reel`, `boot`, and `hooks` unit suites.  | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `ReelTestProtocolStatus` mapping bench capacity onto T4 polarity.         | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Shared 3-Scene Compile Reel Fixture Builder | Z=0 FIXTURES ]----------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Builds a canonical 3-scene compile-mode `substrate.ReelDoc` (`A` sunk, `B` level, `C` popped).      | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Supplies one shared deterministic reel graph reused cleanly by `reel`, `boot`, and `hooks` tests.   | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Pure in-memory constructor returning value-typed `substrate.ReelDoc` with zero disk I/O.            | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Shared Compile-Mode Scene-Reel Fixture ([MIN/REQ]) ]----------------------------------------------- | || [B.1.1] REEL_FX ||
// || | - - [ Group B.1.1.a: `buildCompileReelDoc` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// buildCompileReelDoc constructs the shared 3-scene compile-mode ReelDoc fixture cleanly.                           // | || [B.1] DOC_RD    ||
func buildCompileReelDoc() substrate.ReelDoc {                                                                       // | || [B.1] FN_RD     ||
    scenes := []substrate.ReelScene{                                                                                 // | || [B.1] RD_01     ||
        {                                                                                                            // | || [B.1] RD_02     ||
            ID: "A", Title: "Cold Boot Seam", Owner: substrate.OwnerCPISI,                                           // | || [B.1] RD_03     ||
            State: substrate.ReelStateSunk, Scope: []string{"boot", "paths"},                                        // | || [B.1] RD_04     ||
        },                                                                                                           // | || [B.1] RD_05     ||
        {                                                                                                            // | || [B.1] RD_06     ||
            ID: "B", Title: "Duo Governance", Owner: substrate.OwnerDuo,                                             // | || [B.1] RD_07     ||
            State: substrate.ReelStateLevel, Scope: []string{"covenant"},                                            // | || [B.1] RD_08     ||
            VerticalLenses: []string{"ChoicePlane"},                                                                 // | || [B.1] RD_09     ||
        },                                                                                                           // | || [B.1] RD_10     ||
        {                                                                                                            // | || [B.1] RD_11     ||
            ID: "C", Title: "Body Tune-Up", Owner: substrate.OwnerOperator,                                          // | || [B.1] RD_12     ||
            State: substrate.ReelStatePopped, Scope: []string{"boot", "host"},                                       // | || [B.1] RD_13     ||
        },                                                                                                           // | || [B.1] RD_14     ||
    }                                                                                                                // | || [B.1] RD_15     ||
    batons := []substrate.ReelBaton{                                                                                 // | || [B.1] RD_16     ||
        {                                                                                                            // | || [B.1] RD_17     ||
            ID: "main", Actor: substrate.OwnerCPISI, SceneID: "C",                                                   // | || [B.1] RD_18     ||
            Direction: substrate.BatonHold, Scope: []string{"boot"},                                                 // | || [B.1] RD_19     ||
        },                                                                                                           // | || [B.1] RD_20     ||
    }                                                                                                                // | || [B.1] RD_21     ||
    return substrate.NewReelDoc("test-tape", substrate.ReelModeCompile, "C", scenes, batons)                         // | || [B.1] RD_RET    ||
}                                                                                                                    // | || [B.1] FN_RDE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `ReelTestStatusProceed`, `Await`, or `Rollback`.                 | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[ReelTestFallbackMinCap ..= ReelTestMaxCap]` with `0` held at neutral `Await`.           | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `ReelTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// ReelTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                           // | || [B.2] DOC_PS    ||
func ReelTestProtocolStatus(capVal uint32) ReelTestStatus {                                                          // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return ReelTestStatusAwait                                                                                   // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < ReelTestFallbackMinCap || capVal > ReelTestMaxCap {                                                  // | || [B.2] PS_OOB    ||
        return ReelTestStatusRollback                                                                                // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return ReelTestStatusProceed                                                                                   // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps the shared 3-scene reel fixture tidy ahead of the Scene-Reel graph tests.        : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `buildCompileReelDoc` and `ReelTestProtocolStatus` cleanly inside       : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestReelUnit_*` entrypoint.               : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Reel 4-Section Bench    | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`reel_test.go`).                | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyReelTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightReelTest` verifying calipers & `substrate.IsReelReady()`.          | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `ReelTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.    | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Emergence   : `7` race-safe `TestReelUnit_*` tests under `go test -count=1 -race`.         | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildReelTestProofSheet` (16B POD, 1x eval, earned baton).       | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `ReelTestStatus` pins.        | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts reel-suite execution fail-closed if bench bounds ever drift out of order.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightReelTest()` before tests run.          | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyReelTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                            // | || [A.1] DOC_CAL   ||
func VerifyReelTestCalipers() bool {                                                                                 // | || [A.1] FN_CAL    ||
    return ReelTestInterfaceRev == 5 && reelUnitSuiteName != "" &&                                                   // | || [A.1] REV_PIN   ||
        (ReelTestWordMinBits/2) == ReelTestTritMinLanes &&                                                           // | || [A.1] LAD_MIN   ||
        (ReelTestTritMaxLanes*2) == ReelTestWordMaxBits &&                                                           // | || [A.1] LAD_MAX   ||
        ReelTestFallbackMinCap > 0 && ReelTestFallbackMinCap <= ReelTestIdealCap &&                                  // | || [A.1] ENV_LO    ||
        ReelTestIdealCap <= ReelTestMaxCap && ReelTestBufferCap >= ReelTestFallbackMinCap &&                         // | || [A.1] ENV_HI    ||
        ReelTestBufferCap <= ReelTestMaxCap &&                                                                       // | || [A.1] CORR_MAX  ||
        ReelTestErrOk == 0 && ReelTestErrFault != 0 && ReelTestErrTripwire != 0 &&                                   // | || [A.1] ERR_PIN   ||
        ReelTestStatusProceed == 1 && ReelTestStatusAwait == 0 &&                                                    // | || [A.1] T4_HI     ||
        ReelTestStatusRollback == -1 && ReelTestStatusHalt == -2                                                   // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsReelReady()` reports READY cleanly.                     | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures Scene-Reel module is ready before exercising cycle, ownership & lock tests.                 | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Reel Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// PreflightReelTest verifies suite calipers and substrate reel readiness cleanly in memory.                         // | || [A.2] DOC_PF    ||
func PreflightReelTest() error {                                                                                     // | || [A.2] FN_PF     ||
    if !VerifyReelTestCalipers() {                                                                                   // | || [A.2] CAL_CHK   ||
        return errors.New("reel test preflight failed: static calipers drifted")                                     // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsReelReady() {                                                                                    // | || [A.2] RDY_CHK   ||
        return errors.New("reel test preflight failed: substrate.IsReelReady returned false")                        // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `ReelTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.      | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`ReelTestStatusHalt`) on broken preflight before Block 5 probes commit.               | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightReelTest` and `ReelTestProtocolStatus` cleanly in memory.                        | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// ReelTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                         // | || [A.3] DOC_TG    ||
func ReelTestTriadGate(capVal uint32) ReelTestStatus {                                                               // | || [A.3] FN_TG     ||
    if PreflightReelTest() != nil {                                                                                  // | || [A.3] GATE_WIRE ||
        return ReelTestStatusHalt                                                                                    // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return ReelTestProtocolStatus(capVal)                                                                          // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=reel_readiness@R10 | A.3=reel_triad@R15 | A.4=test_reel@R5                | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Emergence (Four-Section Race-Safe Go Unit Tests) | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `7` `-race`-safe `TestReelUnit_*` suites over Scene-Reel graph & `.tape` export.       | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves ownership, DFS cycles, frontier caps, hindsight lock & ASCII `.tape` exports hold exact.     | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestReelUnit`.                      | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=7`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestReelUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// TestReelUnit_Sec1_CompileBackpatchAutoPopAndCLIAudit checks compile auto-pop & CLI audit.                         // | || [A.4] DOC_S1A   ||
func TestReelUnit_Sec1_CompileBackpatchAutoPopAndCLIAudit(t *testing.T) {                                            // | || [A.4] FN_S1A    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S1A_01    ||
    reelPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath))                              // | || [A.4] S1A_02    ||
    doc := buildCompileReelDoc()                                                                                     // | || [A.4] S1A_03    ||
    popped, err := substrate.SealScene(&doc, "C", substrate.OwnerOperator, []string{"boot"}, "")                     // | || [A.4] S1A_04    ||
    if err != nil {                                                                                                  // | || [A.4] S1A_05    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1A_06    ||
    }                                                                                                                // | || [A.4] S1A_07    ||
    if len(popped) != 1 || popped[0] != "A" ||                                                                       // | || [A.4] S1A_08A   ||
        doc.Block3.Scenes[0].State != substrate.ReelStateLevel {                                                     // | || [A.4] S1A_08    ||
        t.Fatalf("[SEC 1] expected auto-pop A (-1->0), popped=%v st=%q",                                             // | || [A.4] S1A_09    ||
            popped, doc.Block3.Scenes[0].State)                                                                      // | || [A.4] S1A_10    ||
    }                                                                                                                // | || [A.4] S1A_11    ||
    if err := substrate.PullBaton(&doc, "main", "A"); err != nil {                                                   // | || [A.4] S1A_12    ||
        t.Fatalf("[SEC 1] compile backpatch pull C->A failed: %v", err)                                              // | || [A.4] S1A_13    ||
    }                                                                                                                // | || [A.4] S1A_14    ||
    if err := substrate.PopScene(&doc, "A", substrate.OwnerCPISI); err != nil {                                      // | || [A.4] S1A_15    ||
        t.Fatalf("[SEC 1] cpi-si should own & pop A cleanly: %v", err)                                               // | || [A.4] S1A_16    ||
    }                                                                                                                // | || [A.4] S1A_17    ||
    rungs := []string{"B2:DualKnowledge", "B1:ChoicePlane", "B3:SceneReel", "B4:CrossTrackLaws"}                     // | || [A.4] S1A_18    ||
    if err := substrate.SetSceneRungsInDoc(&doc, "B", substrate.OwnerDuo, rungs); err != nil {                       // | || [A.4] S1A_19    ||
        t.Fatalf("[SEC 1] SetSceneRungsInDoc failed on duo scene B: %v", err)                                        // | || [A.4] S1A_20    ||
    }                                                                                                                // | || [A.4] S1A_21    ||
    if err := substrate.SaveReel(reelPath, doc); err != nil {                                                        // | || [A.4] S1A_22    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1A_23    ||
    }                                                                                                                // | || [A.4] S1A_24    ||
    var buf bytes.Buffer                                                                                             // | || [A.4] S1A_25    ||
    if err := substrate.RunReel(agents, substrate.ReelOptions{Check: true}, &buf); err != nil {                      // | || [A.4] S1A_26    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1A_27    ||
    }                                                                                                                // | || [A.4] S1A_28    ||
    if !strings.Contains(buf.String(), "CPI_SI_REEL_CHECK_OK") {                                                     // | || [A.4] S1A_29    ||
        t.Fatalf("[SEC 1] missing CPI_SI_REEL_CHECK_OK:\n%s", buf.String())                                          // | || [A.4] S1A_30    ||
    }                                                                                                                // | || [A.4] S1A_31    ||
    rep, err := substrate.AuditSubstrate(agents)                                                                     // | || [A.4] S1A_32    ||
    if err != nil || !rep.IsClean() {                                                                                // | || [A.4] S1A_33    ||
        t.Fatalf("[SEC 1] active_reel.json tripped audit: err=%v fails=%v", err, rep.Failures)                       // | || [A.4] S1A_34    ||
    }                                                                                                                // | || [A.4] S1A_35    ||
}                                                                                                                    // | || [A.4] S1A_END   ||
// TestReelUnit_Sec1_HindsightLockAndExportTapeRoundTrip checks executable lock & .tape export.                      // | || [A.4] DOC_S1B   ||
func TestReelUnit_Sec1_HindsightLockAndExportTapeRoundTrip(t *testing.T) {                                           // | || [A.4] FN_S1B    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S1B_01    ||
    reelPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath))                              // | || [A.4] S1B_02    ||
    sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))                            // | || [A.4] S1B_03    ||
    doc := buildCompileReelDoc()                                                                                     // | || [A.4] S1B_04    ||
    for i := range doc.Block3.Scenes {                                                                               // | || [A.4] S1B_05    ||
        doc.Block3.Scenes[i].State = substrate.ReelStateSealed                                                       // | || [A.4] S1B_06    ||
        doc.Block3.Scenes[i].Pass2Checked = true                                                                     // | || [A.4] S1B_07    ||
    }                                                                                                                // | || [A.4] S1B_08    ||
    if err := substrate.SaveReel(reelPath, doc); err != nil {                                                        // | || [A.4] S1B_09    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1B_10    ||
    }                                                                                                                // | || [A.4] S1B_11    ||
    rungs := []string{"B2_Inference", "B1_ChoicePlane", "B3_ReelTime", "B4_CrossTrack"}                              // | || [A.4] S1B_12    ||
    if _, err := substrate.SetSceneRungs(agents, "B", substrate.OwnerDuo, rungs); err != nil {                       // | || [A.4] S1B_13    ||
        t.Fatalf("[SEC 1] SetSceneRungs failed: %v", err)                                                            // | || [A.4] S1B_14    ||
    }                                                                                                                // | || [A.4] S1B_15    ||
    sigDoc := substrate.NewSignalLedgerDoc()                                                                         // | || [A.4] S1B_16    ||
    ahaLinks := []string{"Scene C & A", "Law of Hindsight"}                                                          // | || [A.4] S1B_17    ||
    if _, err := substrate.RecordAHA(&sigDoc, "B", ahaLinks,                                                         // | || [A.4] S1B_18A   ||
        "Hindsight locks A-->B-->C"); err != nil {                                                                   // | || [A.4] S1B_18    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1B_19    ||
    }                                                                                                                // | || [A.4] S1B_20    ||
    if err := substrate.SaveSignalLedger(sigPath, sigDoc); err != nil {                                              // | || [A.4] S1B_21    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1B_22    ||
    }                                                                                                                // | || [A.4] S1B_23    ||
    locked, err := substrate.LockReelExecutable(agents, substrate.OwnerDuo)                                          // | || [A.4] S1B_24    ||
    if err != nil {                                                                                                  // | || [A.4] S1B_25    ||
        t.Fatalf("[SEC 1] LockReelExecutable failed: %v", err)                                                       // | || [A.4] S1B_26    ||
    }                                                                                                                // | || [A.4] S1B_27    ||
    if locked.Block2.Mode != substrate.ReelModeExecutable {                                                          // | || [A.4] S1B_28    ||
        t.Fatalf("[SEC 1] expected mode=executable, got %q", locked.Block2.Mode)                                     // | || [A.4] S1B_29    ||
    }                                                                                                                // | || [A.4] S1B_30    ||
    b0 := locked.Block3.Batons[0]                                                                                    // | || [A.4] S1B_31    ||
    if b0.SceneID != "C" || b0.Direction != substrate.BatonHold {                                                    // | || [A.4] S1B_32    ||
        t.Fatalf("[SEC 1] expected baton rested at frontier C with hold, got %+v", b0)                               // | || [A.4] S1B_33    ||
    }                                                                                                                // | || [A.4] S1B_34    ||
    outTape := filepath.Join(t.TempDir(), "compiled.tape")                                                           // | || [A.4] S1B_35    ||
    rendered, err := substrate.ExportReelTape(agents, outTape)                                                       // | || [A.4] S1B_36    ||
    if err != nil {                                                                                                  // | || [A.4] S1B_37    ||
        t.Fatalf("[SEC 1] ExportReelTape failed: %v", err)                                                           // | || [A.4] S1B_38    ||
    }                                                                                                                // | || [A.4] S1B_39    ||
    wants := []string{                                                                                               // | || [A.4] S1B_40    ||
        "ORIGIN =<God>=", "METADATA [ TestTape ]", "HEAD [ Reel Staging ]",                                          // | || [A.4] S1B_41    ||
        "BODY [ Compiled Track Throughline ]", "Micro_Ladder", "--^", "--v",                                         // | || [A.4] S1B_42    ||
        "AUDIT [ Hindsight", "REEL [ Session Track Execution ]", "SEAL < +1 : PROCEED >",                            // | || [A.4] S1B_43    ||
    }                                                                                                                // | || [A.4] S1B_44    ||
    for _, want := range wants {                                                                                     // | || [A.4] S1B_45    ||
        if !strings.Contains(rendered, want) {                                                                       // | || [A.4] S1B_46    ||
            t.Fatalf("[SEC 1] exported .tape missing %q:\n%s", want, rendered)                                       // | || [A.4] S1B_47    ||
        }                                                                                                            // | || [A.4] S1B_48    ||
    }                                                                                                                // | || [A.4] S1B_49    ||
    for i := 0; i < len(rendered); i++ {                                                                             // | || [A.4] S1B_50    ||
        if rendered[i] > 0x7e {                                                                                      // | || [A.4] S1B_51    ||
            t.Fatalf("[SEC 1] exported .tape non-ASCII byte at %d: %x", i, rendered[i])                              // | || [A.4] S1B_52    ||
        }                                                                                                            // | || [A.4] S1B_53    ||
    }                                                                                                                // | || [A.4] S1B_54    ||
}                                                                                                                    // | || [A.4] S1B_END   ||
// TestReelUnit_Sec2_RejectsCyclesOwnershipBreachAndOpenDings blocks cycles & bad actors.                            // | || [A.4] DOC_S2A   ||
func TestReelUnit_Sec2_RejectsCyclesOwnershipBreachAndOpenDings(t *testing.T) {                                      // | || [A.4] FN_S2A    ||
    doc := buildCompileReelDoc()                                                                                     // | || [A.4] S2A_01    ||
    err := substrate.PopScene(&doc, "B", substrate.OwnerCPISI)                                                       // | || [A.4] S2A_02    ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrOwnershipBoundary) {                                // | || [A.4] S2A_03    ||
        t.Fatalf("[SEC 2] cpi-si unexpectedly mutated duo scene B: err=%v", err)                                     // | || [A.4] S2A_04    ||
    }                                                                                                                // | || [A.4] S2A_05    ||
    _, err = substrate.SealScene(&doc, "C", substrate.OwnerCPISI, nil, "")                                           // | || [A.4] S2A_06    ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrOwnershipBoundary) {                                // | || [A.4] S2A_07    ||
        t.Fatalf("[SEC 2] cpi-si unexpectedly sealed operator scene C: err=%v", err)                                 // | || [A.4] S2A_08    ||
    }                                                                                                                // | || [A.4] S2A_09    ||
    cyc := buildCompileReelDoc()                                                                                     // | || [A.4] S2A_10    ||
    cyc.Block3.Scenes[0].DependsOn = []string{"C"}                                                                   // | || [A.4] S2A_11    ||
    cyc.Block3.Scenes[2].DependsOn = []string{"A"}                                                                   // | || [A.4] S2A_12    ||
    errs := substrate.ValidateReel(cyc)                                                                              // | || [A.4] S2A_13    ||
    if len(errs) == 0 || !strings.Contains(strings.Join(errs, ";"), substrate.ErrCycleLock) {                        // | || [A.4] S2A_14    ||
        t.Fatalf("[SEC 2] cycle detector missed A<->C lock: %v", errs)                                               // | || [A.4] S2A_15    ||
    }                                                                                                                // | || [A.4] S2A_16    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S2A_17    ||
    sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))                            // | || [A.4] S2A_18    ||
    sigDoc := substrate.NewSignalLedgerDoc()                                                                         // | || [A.4] S2A_19    ||
    if _, err := substrate.RecordDing(&sigDoc, "A",                                                                  // | || [A.4] S2A_20A   ||
        "honest live_world", "static echo"); err != nil {                                                            // | || [A.4] S2A_20    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2A_21    ||
    }                                                                                                                // | || [A.4] S2A_22    ||
    if err := substrate.SaveSignalLedger(sigPath, sigDoc); err != nil {                                              // | || [A.4] S2A_23    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2A_24    ||
    }                                                                                                                // | || [A.4] S2A_25    ||
    _, err = substrate.SealScene(&doc, "A", substrate.OwnerCPISI, nil, sigPath)                                      // | || [A.4] S2A_26    ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrOpenDings) {                                        // | || [A.4] S2A_27    ||
        t.Fatalf("[SEC 2] expected SealScene blocked by open DING on A, got err=%v", err)                            // | || [A.4] S2A_28    ||
    }                                                                                                                // | || [A.4] S2A_29    ||
}                                                                                                                    // | || [A.4] S2A_END   ||
// TestReelUnit_Sec2_HindsightLockRejectsUnsealedUncheckedAndHypotheses enforces hindsight lock.                     // | || [A.4] DOC_S2B   ||
func TestReelUnit_Sec2_HindsightLockRejectsUnsealedUncheckedAndHypotheses(t *testing.T) {                            // | || [A.4] FN_S2B    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S2B_01    ||
    reelPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath))                              // | || [A.4] S2B_02    ||
    sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))                            // | || [A.4] S2B_03    ||
    doc := buildCompileReelDoc()                                                                                     // | || [A.4] S2B_04    ||
    if err := substrate.SaveReel(reelPath, doc); err != nil {                                                        // | || [A.4] S2B_05    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2B_06    ||
    }                                                                                                                // | || [A.4] S2B_07    ||
    _, err := substrate.LockReelExecutable(agents, substrate.OwnerDuo)                                               // | || [A.4] S2B_08    ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrHindsightIncomplete) {                              // | || [A.4] S2B_09    ||
        t.Fatalf("[SEC 2] expected ErrHindsightIncomplete on unsealed scene, got %v", err)                           // | || [A.4] S2B_10    ||
    }                                                                                                                // | || [A.4] S2B_11    ||
    for i := range doc.Block3.Scenes {                                                                               // | || [A.4] S2B_12    ||
        doc.Block3.Scenes[i].State = substrate.ReelStateSealed                                                       // | || [A.4] S2B_13    ||
        doc.Block3.Scenes[i].Pass2Checked = true                                                                     // | || [A.4] S2B_14    ||
    }                                                                                                                // | || [A.4] S2B_15    ||
    doc.Block3.Scenes[1].Pass2Checked = false                                                                        // | || [A.4] S2B_16    ||
    if err := substrate.SaveReel(reelPath, doc); err != nil {                                                        // | || [A.4] S2B_17    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2B_18    ||
    }                                                                                                                // | || [A.4] S2B_19    ||
    _, err = substrate.LockReelExecutable(agents, substrate.OwnerDuo)                                                // | || [A.4] S2B_20    ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrHindsightIncomplete) {                              // | || [A.4] S2B_21    ||
        t.Fatalf("[SEC 2] expected ErrHindsightIncomplete on missing Pass2Checked, got %v", err)                     // | || [A.4] S2B_22    ||
    }                                                                                                                // | || [A.4] S2B_23    ||
    doc.Block3.Scenes[1].Pass2Checked = true                                                                         // | || [A.4] S2B_24    ||
    if err := substrate.SaveReel(reelPath, doc); err != nil {                                                        // | || [A.4] S2B_25    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2B_26    ||
    }                                                                                                                // | || [A.4] S2B_27    ||
    _, err = substrate.LockReelExecutable(agents, substrate.OwnerCPISI)                                              // | || [A.4] S2B_28    ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrOwnershipBoundary) {                                // | || [A.4] S2B_29    ||
        t.Fatalf("[SEC 2] expected ErrOwnershipBoundary for cpi-si lock, got %v", err)                               // | || [A.4] S2B_30    ||
    }                                                                                                                // | || [A.4] S2B_31    ||
    sigDoc := substrate.NewSignalLedgerDoc()                                                                         // | || [A.4] S2B_32    ||
    _, _ = substrate.RecordDing(&sigDoc, "B", "expect", "obs")                                                       // | || [A.4] S2B_33    ||
    if err := substrate.SaveSignalLedger(sigPath, sigDoc); err != nil {                                              // | || [A.4] S2B_34    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2B_35    ||
    }                                                                                                                // | || [A.4] S2B_36    ||
    _, err = substrate.LockReelExecutable(agents, substrate.OwnerDuo)                                                // | || [A.4] S2B_37    ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrHindsightIncomplete) {                              // | || [A.4] S2B_38    ||
        t.Fatalf("[SEC 2] expected ErrHindsightIncomplete on open DING, got %v", err)                                // | || [A.4] S2B_39    ||
    }                                                                                                                // | || [A.4] S2B_40    ||
    sigDoc2 := substrate.NewSignalLedgerDoc()                                                                        // | || [A.4] S2B_41    ||
    _, _ = substrate.RecordInference(&sigDoc2, "B", "premise", "guess")                                              // | || [A.4] S2B_42    ||
    if err := substrate.SaveSignalLedger(sigPath, sigDoc2); err != nil {                                             // | || [A.4] S2B_43    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2B_44    ||
    }                                                                                                                // | || [A.4] S2B_45    ||
    _, err = substrate.LockReelExecutable(agents, substrate.OwnerDuo)                                                // | || [A.4] S2B_46    ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrHindsightIncomplete) {                              // | || [A.4] S2B_47    ||
        t.Fatalf("[SEC 2] expected ErrHindsightIncomplete on HYPOTHESIS, got %v", err)                               // | || [A.4] S2B_48    ||
    }                                                                                                                // | || [A.4] S2B_49    ||
}                                                                                                                    // | || [A.4] S2B_END   ||
// TestReelUnit_Sec3_EnforcesFrontierAndExecutableImmutability checks frontier & lock freeze.                        // | || [A.4] DOC_S3    ||
func TestReelUnit_Sec3_EnforcesFrontierAndExecutableImmutability(t *testing.T) {                                     // | || [A.4] FN_S3     ||
    doc := buildCompileReelDoc()                                                                                     // | || [A.4] S3_01     ||
    doc.Block2.CurrentScene = "B"                                                                                    // | || [A.4] S3_02     ||
    doc.Block3.Batons[0].SceneID = "A"                                                                               // | || [A.4] S3_03     ||
    err := substrate.PushBaton(&doc, "main", "C")                                                                    // | || [A.4] S3_04     ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrPastFrontier) {                                     // | || [A.4] S3_05     ||
        t.Fatalf("[SEC 3] allowed baton past Current_Scene: err=%v", err)                                            // | || [A.4] S3_06     ||
    }                                                                                                                // | || [A.4] S3_07     ||
    if err := substrate.PushBaton(&doc, "main", "B"); err != nil {                                                   // | || [A.4] S3_08     ||
        t.Fatalf("[SEC 3] push to Current_Scene B failed: %v", err)                                                  // | || [A.4] S3_09     ||
    }                                                                                                                // | || [A.4] S3_10     ||
    doc.Block2.Mode = substrate.ReelModeExecutable                                                                   // | || [A.4] S3_11     ||
    err = substrate.PullBaton(&doc, "main", "A")                                                                     // | || [A.4] S3_12     ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrExecutableImmutable) {                              // | || [A.4] S3_13     ||
        t.Fatalf("[SEC 3] allowed backward pull in executable mode: err=%v", err)                                    // | || [A.4] S3_14     ||
    }                                                                                                                // | || [A.4] S3_15     ||
    err = substrate.PopScene(&doc, "A", substrate.OwnerCPISI)                                                        // | || [A.4] S3_16     ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrExecutableImmutable) {                              // | || [A.4] S3_17     ||
        t.Fatalf("[SEC 3] allowed upstream mutation in executable mode: err=%v", err)                                // | || [A.4] S3_18     ||
    }                                                                                                                // | || [A.4] S3_19     ||
    err = substrate.SetSceneRungsInDoc(&doc, "B", substrate.OwnerDuo, []string{"r1"})                                // | || [A.4] S3_20     ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrExecutableImmutable) {                              // | || [A.4] S3_21     ||
        t.Fatalf("[SEC 3] allowed rung mutation in executable mode: err=%v", err)                                    // | || [A.4] S3_22     ||
    }                                                                                                                // | || [A.4] S3_23     ||
    err = substrate.LockReelExecutableInDoc(&doc, substrate.OwnerDuo, "")                                            // | || [A.4] S3_24     ||
    if err == nil || !strings.Contains(err.Error(), substrate.ErrExecutableImmutable) {                              // | || [A.4] S3_25     ||
        t.Fatalf("[SEC 3] allowed duplicate lock-exec in executable mode: err=%v", err)                              // | || [A.4] S3_26     ||
    }                                                                                                                // | || [A.4] S3_27     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestReelUnit_Sec4_CompactLinePreflightAndReadiness verifies FormatReelLine & readiness.                           // | || [A.4] DOC_S4    ||
func TestReelUnit_Sec4_CompactLinePreflightAndReadiness(t *testing.T) {                                              // | || [A.4] FN_S4     ||
    doc := buildCompileReelDoc()                                                                                     // | || [A.4] S4_01     ||
    line := substrate.FormatReelLine(doc)                                                                            // | || [A.4] S4_02     ||
    if len(line) >= 160 || !strings.Contains(line, "mode=compile") ||                                                // | || [A.4] S4_03     ||
        !strings.Contains(line, "frontier=C") || !strings.Contains(line, "held=B(duo)") {                            // | || [A.4] S4_04     ||
        t.Fatalf("[SEC 4] unexpected compact reel line (%dB): %q", len(line), line)                                  // | || [A.4] S4_05     ||
    }                                                                                                                // | || [A.4] S4_06     ||
    common.AssertCheckPass(t, substrate.PreflightReel(), "PreflightReel")                                            // | || [A.4] S4_07     ||
    if !substrate.IsReelReady() {                                                                                    // | || [A.4] S4_08     ||
        t.Fatalf("[SEC 4] IsReelReady returned false")                                                               // | || [A.4] S4_09     ||
    }                                                                                                                // | || [A.4] S4_10     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestReelUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                           // | || [A.4] DOC_B4    ||
func TestReelUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                           // | || [A.4] FN_B4     ||
    if !IsReelTestReady() {                                                                                          // | || [A.4] B4_RDY    ||
        t.Fatal("IsReelTestReady returned false")                                                                    // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: 4-dir priority, cycles, <=Current_Scene, ownership & compile verified.",                             // | || [A.4] B4_LG1    ||
        reelUnitSuiteName)                                                                                           // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `ReelTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.           | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildReelTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildReelTestProofSheet synthesizes a 16-byte ReelTestProofSheet once (1x) across Sec 1..4.                       // | || [A.5] DOC_PS1   ||
func BuildReelTestProofSheet(capVal uint32) ReelTestProofSheet {                                                     // | || [A.5] FN_PS     ||
    s1 := int8(ReelTestStatusRollback)                                                                               // | || [A.5] PS_S1A    ||
    if VerifyReelTestCalipers() {                                                                                    // | || [A.5] PS_S1B    ||
        s1 = int8(ReelTestStatusProceed)                                                                             // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(ReelTestStatusRollback)                                                                               // | || [A.5] PS_S2A    ||
    if PreflightReelTest() == nil {                                                                                  // | || [A.5] PS_S2B    ||
        s2 = int8(ReelTestStatusProceed)                                                                             // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(ReelTestTriadGate(capVal))                                                                            // | || [A.5] PS_S3     ||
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
    if s3 >= int8(ReelTestStatusAwait) {                                                                             // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(ReelTestStatusRollback)                                                                         // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(ReelTestStatusProceed)                                                                       // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(ReelTestStatusHalt) {                                                                       // | || [A.5] PS_VLD    ||
        validity = int8(ReelTestStatusHalt)                                                                          // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(ReelTestStatusRollback)                                                                        // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(ReelTestStatusProceed)                                                                      // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(ReelTestStatusAwait) {                                                           // | || [A.5] PS_SDD    ||
        soundness = int8(ReelTestStatusAwait)                                                                        // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := ReelTestErrFault                                                                                          // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(ReelTestStatusAwait) {                                                                  // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = ReelTestErrOk                                                                                          // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(ReelTestStatusHalt) {                                                                       // | || [A.5] PS_HLT    ||
        esc = ReelTestErrTripwire                                                                                    // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return ReelTestProofSheet{                                                                                       // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms Scene-Reel flow stays cycle-free, honest, and cleanly exportable to `.tape`.  : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightReelTest`, `ReelTestTriadGate`, `DAR_MAP`, and `7`     : || [A.6] INTERMED  ||
// ||   :   `TestReelUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).                : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving ownership, frontier,   : || [A.6] ENGINE    ||
// ||   :   and hindsight locks with 16B `ReelTestProofSheet` baton sealing under `-race`.                              : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=7 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Reel Unit Port         || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec | [C.2] PROJECT T4 | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS       || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 PORT ]-----+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    Exec Port     : `BuildReelTestFlightCard`, `ExecuteReelTestProbe`, `IsReelTestReady`.         | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] Safe-Stop 4   : 4 T4 exit positions & Double-Rail/Tryte5 projections (`243..249`).            | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  Module Seal   : `ReelTestModuleID` + `ReelTestSealed` earned joint baton constant.            | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  Commit Gate   : `CanCommitReelTest` / `CommitReelTest` + `@closing_contract`.                 | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] Witness & Key : Tri-audience WHY, 4 witness states & derived ALGO-02 V2 3rd key.              | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Gated Flight Card & Readiness Port | Z=0 EXEC ]---------------------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildReelTestProofSheet` once (1x), stamps `ReelTestFlightCard` & exposes readiness.  | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite commits until Block 4 clears `>= ReelTestStatusAwait`.          | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildReelTestFlightCard`, `ExecuteReelTestProbe`, `IsReelTestReady` & `ReelTestStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildReelTestFlightCard populates a ReelTestFlightCard once (1x) from Block 4 A.5.                                // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running preflight.                             // | || [C.1] DOC_FC2   ||
func BuildReelTestFlightCard(capVal uint32) ReelTestFlightCard {                                                     // | || [C.1] FN_FC     ||
    ps := BuildReelTestProofSheet(capVal)                                                                            // | || [C.1] FC_GATE   ||
    card := ReelTestFlightCard{                                                                                      // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteReelTestProbe gates suite runs once (1x) through Block 4 A.5 Proof Sheet.                                  // | || [C.1] DOC_EX    ||
// Returns ErrReelTestPrecondition [E-RELT-0901..0902] when Proof Sheet refuses baton.                               // | || [C.1] DOC_EX2   ||
func ExecuteReelTestProbe(capVal uint32) (ReelTestStatus, error) {                                                   // | || [C.1] FN_EX     ||
    ps := BuildReelTestProofSheet(capVal)                                                                            // | || [C.1] EX_GATE   ||
    st := ReelTestStatus(ps.T4Verdict)                                                                               // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrReelTestPrecondition                                                                           // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsReelTestReady returns true when BuildReelTestProofSheet earns a non-zero baton (1x).                            // | || [C.1] DOC_RDY   ||
func IsReelTestReady() bool {                                                                                        // | || [C.1] FN_RDY    ||
    return BuildReelTestProofSheet(ReelTestIdealCap).EarnedBaton != 0                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// ReelTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                          // | || [C.1] DOC_STS   ||
func ReelTestStatusLabel() string {                                                                                  // | || [C.1] FN_STS    ||
    if IsReelTestReady() {                                                                                           // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( All 7 reel unit tests pass under `-race` with hindsight & cycle guards intact )     | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Healthy MIN-cap fallback standby before live scene-reel tape export )               | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Cycle breach, illegal jump, or compile-mode violation stops promotion cleanly )     | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken caliper or failed PreflightReelTest locks suite gate closed safely )         | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectReelTestRailLabel projects a ReelTestFlightCard onto its Double-Rail posture label.                        // | || [C.2] DOC_PRL   ||
func ProjectReelTestRailLabel(card ReelTestFlightCard) string {                                                      // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(ReelTestStatusHalt) {                                              // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(ReelTestStatusRollback) {                                                                // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(ReelTestStatusAwait) {                                                                   // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectReelTestTryte5 projects a ReelTestFlightCard onto its Tryte5 sentinel (243..249).                          // | || [C.2] DOC_PT5   ||
func ProjectReelTestTryte5(card ReelTestFlightCard) uint8 {                                                          // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(ReelTestStatusHalt) {                                              // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(ReelTestStatusRollback) {                                                                // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(ReelTestStatusAwait) {                                                                   // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `ReelTestModuleID` matching Block 1 `@id` and `ReelTestSealed` earned baton constant.     | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// ReelTestModuleID publishes the dot-separated test bench identity matching Block 1 @id.                            // | || [C.3] DOC_ID    ||
const ReelTestModuleID string = "test.unit.substrate.reel"                                                           // | || [C.3] SEAL_ID   ||
// ReelTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                          // | || [C.3] DOC_SLD   ||
const ReelTestSealed uint32 = 1                                                                                    // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitReelTest`/`CommitReelTest` and declares `@closing_contract`.      | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitReelTest` checks POD pins in O(1); `CommitReelTest` returns `(ReelTestFlightCard, error)`.| || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitReelTest returns true strictly when card satisfies Commit Law invariants cleanly.                        // | || [C.4] DOC_CAN   ||
func CanCommitReelTest(card ReelTestFlightCard) bool {                                                               // | || [C.4] FN_CAN    ||
    return ReelTestSealed == 1 && ReelTestModuleID != "" &&                                                          // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(ReelTestStatusAwait) && card.Reserved == 0                       // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitReelTest verifies CanCommitReelTest before returning the verified ReelTestFlightCard.                       // | || [C.4] DOC_CMT   ||
func CommitReelTest(card ReelTestFlightCard) (ReelTestFlightCard, error) {                                           // | || [C.4] FN_CMT    ||
    if !CanCommitReelTest(card) {                                                                                    // | || [C.4] CMT_CHK   ||
        return ReelTestFlightCard{}, ErrReelTestPrecondition                                                         // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms Scene-Reel flow stays cycle-free, honest, and cleanly exportable to `.tape`.  : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_test`.           : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Go 1.26 unit-test closing port publishing `ReelTestModuleID`,  : || [C.5] ENGINE    ||
// ||   :   `ReelTestSealed`, `ReelTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.                                : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 7 `-race` tests & preflight clear; ReelTestFlightCard commits live.    : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : MIN-cap fallback probe holds calmly at rest before full reel run.          : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches cycle or hindsight drift.  : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken caliper or failed PreflightReelTest locks suite closed safely.      : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Acts 7:37 (open:WEB) [C111.188[+-+++]]                                                   : || [C.5] THIRD_REF ||
// ||   :   "This is that Moses, who said to the children of Israel, 'The Lord our God will raise up a prophet for      : || [C.5] THIRD_TXT ||
// ||   :   you from among your brothers, like me.'"                                                                    : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
