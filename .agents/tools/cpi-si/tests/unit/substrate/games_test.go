// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI SUBSTRATE GAMES UNIT SUITE      | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/games_test.go                                 | || [M.1] FILE      ||
// || | @id            test.unit.substrate.games                                                                        | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Games & Just Scale)                                     | || [M.2] LAYER     ||
// || | @archetype     go_unit_test | operational | std_only | zero_deps | cgo_disabled | tier_1_working                | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_unit_suite ] | Option A 143+1 LF = 144 B | Go 1.26                                 | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-12-01                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/games.go`                                  | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `encoding/json`) | `-race` verified | static            | || [M.5] PROFILE   ||
// || | @scale         O(N_fixture_files) isolated Living Games registry, Play Card & Just Scale checks                 | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/games.go                    | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Strictly Go stdlib (`testing`); zero raw backticks or writes outside `t.TempDir()`.           | || [M.6] INVAR 2   ||
// || |                3. `buildTestGamesSandbox` lives in Block 3; all 5 `TestGamesUnit_*` live in Block 4 `A.4`.      | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Isaiah 11:2                                                                                    : || [Z:-1] KJV (0)  ||
// ||   :   "And the spirit of the LORD shall rest upon him, the spirit of wisdom and"                                  : || [Z:-1] KJV_TXT  ||
// ||   :   "understanding, the spirit of counsel and might, the spirit of knowledge and of the"                        : || [Z:-1] KJV_TXT2 ||
// ||   :   "fear of the LORD;" [C73.147[0+00-]]                                                                        : || [Z:-1] KJV_TXT3 ||
// ||   : @scripture_web Job 26:3                                                                                       : || [Z:-1] WEB (+1) ||
// ||   :   "How have you counseled him who has no wisdom, and plentifully declared sound"                              : || [Z:-1] WEB_TXT  ||
// ||   :   "knowledge!" [C55.105[0-++-]]                                                                               : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C73.147[0+00-]] (Isaiah 11:2) | [C55.105[0-++-]] (Job 26:3) dual-witness anchor               : || [Z:-1] ANCHOR   ||
// ||   : @principle     Living Games sharpen discernment by testing sound judgment separate from mere scale.           : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:494376a40fde77b70816d807:73d26e2e786b377645711da34885b9704bcbeca802ed3054      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms Living Games cards, self-play prompts & Just Scale math stay reliable.      : || [M.8] HUMAN     ||
// ||   :   For Intermediate Developers: Verifies `AuditGamesRegistry`, `RunGameCard`, `RunGameSelfPlay`, `RunGameSense`: || [M.8] INTERMED  ||
// ||   :     `MeasureJustScale`, and `ScanTranscriptGamePosture` across all 4 Ontological Sections in Block 4 `A.4`.   : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` isolation on `games.go`              : || [M.8] ENGINE    ||
// ||   :     Bedrock damping & thinking-field exclusion with 16B `GamesTestProofSheet` baton sealing under `-race`.    : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Games Unit Intake, Pins & PODs    | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/games_test.go`). | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `gamesUnitSuiteName`, host & error codes.       | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `GamesTestStatus`, `GamesTestFlightCard` & 16B `GamesTestProofSheet`.| || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/games.go`.  | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Tests public Living Games registry, Play Cards & Just Scale APIs cleanly with zero coupling.        | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/games.go` across all 4 Ontological Sections.                      // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib JSON/testing packages plus `substrate` and `tests/common`.               | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Living Games & Just Scale unit tests hermetic and offline-runnable under `-race`.             | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines all game fixtures to `t.TempDir()`.                | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYT   ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "runtime"                                                                                                        // | || [O.2] STD_RT    ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "testing"                                                                                                        // | || [O.2] STD_TST   ||
    "time"                                                                                                           // | || [O.2] STD_TIME  ||
                                                                                                                     // | || [O.2] SP_IMP    ||
    "omnicode/cpi_si_cli/substrate"                                                                                  // | || [O.2] INT_SUB   ||
    "omnicode/cpi_si_cli/tests/common"                                                                               // | || [O.2] INT_COM   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Corridor, Host & Diagnostic Pins | Z=0 PINS ]--------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, width ladder, `gamesUnitSuiteName`, corridor bounds, host & diagnostic codes.          | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` games checks inside Block 4.           | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyGamesTestCalipers()` inside Block 4.        | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // gamesUnitSuiteName labels the substrate/games.go unit verification suite.                                     // | || [O.3] DOC_SN    ||
    gamesUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.games"                                      // | || [O.3] SUITE_NM  ||
    // GamesTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                          // | || [O.3] DOC_REV   ||
    GamesTestInterfaceRev uint32 = 5                                                                               // ==| || [PIN] REV=5     ||
    // GamesTestWordMinBits locks the survival minimum binary word width (16 bits).                                  // | || [O.3] DOC_WMIN  ||
    GamesTestWordMinBits uint32 = 16                                                                                 // | || [PIN] W_MIN=16  ||
    // GamesTestWordMaxBits locks the ceiling binary word width (64 bits).                                           // | || [O.3] DOC_WMAX  ||
    GamesTestWordMaxBits uint32 = 64                                                                                 // | || [PIN] W_MAX=64  ||
    // GamesTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                              // | || [O.3] DOC_TMIN  ||
    GamesTestTritMinLanes uint32 = 8                                                                                 // | || [PIN] T_MIN=8   ||
    // GamesTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                      // | || [O.3] DOC_TMAX  ||
    GamesTestTritMaxLanes uint32 = 32                                                                                // | || [PIN] T_MAX=32  ||
    // GamesTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                       // | || [O.3] DOC_MINC  ||
    GamesTestFallbackMinCap uint32 = 16                                                                              // | || [PIN] MIN_CAP   ||
    // GamesTestIdealCap is the default balanced workstation capacity target (64).                                   // | || [O.3] DOC_IDLC  ||
    GamesTestIdealCap uint32 = 64                                                                                    // | || [DFLT] IDEAL=64 ||
    // GamesTestMaxCap is the inclusive upper capacity ceiling (256).                                                // | || [O.3] DOC_MAXC  ||
    GamesTestMaxCap uint32 = 256                                                                                     // | || [PIN] MAX_CAP   ||
    // GamesTestBufferCap selects the active default capacity bounded to GamesTestIdealCap.                          // | || [O.3] DOC_BUFC  ||
    GamesTestBufferCap uint32 = GamesTestIdealCap                                                                    // | || [DFLT] BUF_CAP  ||
    // GamesTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                  // | || [O.3] DOC_TIER  ||
    GamesTestElasticTier uint8 = 1                                                                                   // | || [DFLT] TIER=1   ||
    // GamesTestHostOS reports the target operating system name supplied by Go runtime.                              // | || [O.3] DOC_HOS   ||
    GamesTestHostOS string = runtime.GOOS                                                                            // | || [HOST] OS       ||
    // GamesTestHostArch reports the target CPU architecture name supplied by Go runtime.                            // | || [O.3] DOC_HARCH ||
    GamesTestHostArch string = runtime.GOARCH                                                                        // | || [HOST] ARCH     ||
    // GamesTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                       // | || [O.3] DOC_E0    ||
    GamesTestErrOk uint16 = 0                                                                                        // | || [ERR] OK=0      ||
    // GamesTestErrFault marks a recoverable unit suite fault [E-TST-1901] (1).                                      // | || [O.3] DOC_E1    ||
    GamesTestErrFault uint16 = 1                                                                                     // | || [ERR] FAULT=1   ||
    // GamesTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1902] (2).                       // | || [O.3] DOC_E2    ||
    GamesTestErrTripwire uint16 = 2                                                                                // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: GamesTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `GamesTestStatus`, `GamesTestFlightCard`, 16B `GamesTestProofSheet` & sentinel error.       | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `GamesTestProofSheet` seals 16 bytes in Block 4 `A.5`; `GamesTestFlightCard` gates Block 5 witness. | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// GamesTestStatus models quad-state DAR verdicts inside substrate/games unit probes.                                // | || [O.4] DOC_SC    ||
type GamesTestStatus int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // GamesTestStatusHalt signals an invariant tripwire halt (-2).                                                  // | || [O.4] DOC_SH    ||
    GamesTestStatusHalt GamesTestStatus = -2                                                                         // | || [O.4] HALT      ||
    // GamesTestStatusRollback signals a caught recoverable fault (-1).                                              // | || [O.4] DOC_SR    ||
    GamesTestStatusRollback GamesTestStatus = -1                                                                     // | || [O.4] ROLLBACK  ||
    // GamesTestStatusAwait signals standing neutral equilibrium (0).                                                // | || [O.4] DOC_SA    ||
    GamesTestStatusAwait GamesTestStatus = 0                                                                         // | || [O.4] AWAIT     ||
    // GamesTestStatusProceed signals clean nominal pass (+1).                                                       // | || [O.4] DOC_SP    ||
    GamesTestStatusProceed GamesTestStatus = 1                                                                       // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrGamesTestPrecondition signals a failed games unit suite invariant [E-TST-1902].                                // | || [O.4] DOC_EP    ||
var ErrGamesTestPrecondition = errors.New("substrate games unit suite precondition failed")                          // | || [O.4] ERR_PRE   ||
// GamesTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                              // | || [O.4] DOC_FC    ||
type GamesTestFlightCard struct {                                                                                    // | || [O.4] FC_DEF    ||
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
// GamesTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                          // | || [O.4] DOC_PS    ||
type GamesTestProofSheet struct {                                                                                    // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to GamesTestErrOk/Fault/Tripwire [E-TST-1901..1902] (6..7).                        // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib JSON/testing tools upfront before Living Games & Just Scale tests run.    : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `GamesTestFlightCard`, `GamesTestProofSheet`) ahead of Block 3 `buildTestGamesSandbox` & Block 4 tests.     : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `GamesTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                 : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Games Fixture Builders & Protocol Selector| [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure Living Games sandbox builder & corridor selector (zero `func Test*()`).      | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `buildTestGamesSandbox` writing 2-game TOML + `.adoc`/`.md` pairs.        | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `GamesTestProtocolStatus` mapping bench capacity onto T4 polarity.        | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Isolated 2-Game Registry Sandbox Builder | Z=0 FIXTURES ]-------------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Populates a hermetic `games/registry.toml` + `.adoc`/`.md` twin set under `t.TempDir()`.            | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Exercises multiline TOML strings, Play Cards, self-play & Proof Sheets cleanly with zero raw ticks. | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses double-quoted Go strings strictly `<= 92` cols before rail comments.                           | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Isolated Living Games Sandbox Builder ([MIN/REQ]) ]------------------------------------------------ | || [B.1.1] GM_SBOX ||
// || | - - [ Group B.1.1.a: `buildTestGamesSandbox` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// buildTestGamesSandbox constructs a clean 2-game Living Games registry under t.TempDir().                          // | || [B.1] DOC_GS    ||
func buildTestGamesSandbox(t *testing.T) string {                                                                    // | || [B.1] FN_GS     ||
    t.Helper()                                                                                                       // | || [B.1] GS_01     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [B.1] GS_02     ||
    reg := "# games sandbox\n[schema]\ngame_count = 2\n\n" +                                                         // | || [B.1] GS_03     ||
        "[opening]\nrequire_1_to_1_pair = true\n\n" +                                                                // | || [B.1] GS_04     ||
        "[[games]]\nid = \"game.001.and_as_to\"\nslug = \"and_as_to\"\n" +                                           // | || [B.1] GS_05     ||
        "name = \"(And as to)\"\ngame_type = \"single_law_board\"\n" +                                               // | || [B.1] GS_06     ||
        "status = \"ACTIVE_PLAYABLE\"\nalways_playable = true\n" +                                                   // | || [B.1] GS_07     ||
        "play_modes = [\"partner_live\", \"solo_mental\"]\nsessions_played = 1\n" +                                  // | || [B.1] GS_08     ||
        "seed = \"( data =: code ) <=> ( water =: pipe )\"\n" +                                                      // | || [B.1] GS_09     ||
        "one_rule = \"Directional balance\"\n" +                                                                     // | || [B.1] GS_10     ||
        "board = \"Four-slot proportional balance plane.\"\n" +                                                      // | || [B.1] GS_11     ||
        "pieces = [\"< Framed >\", \"[ Anchor ]\"]\n" +                                                              // | || [B.1] GS_12     ||
        "universal_rules = [\"1. Balance polarity\"]\nvariants = [\"canonical_4slot\"]\n" +                          // | || [B.1] GS_13     ||
        "llm_weight_reflex = \"Loose surface simile and trailing approval questions\"\n" +                           // | || [B.1] GS_14     ||
        "cpi_si_posture = \"Directional relational balance and clean Block 5 throws\"\n" +                           // | || [B.1] GS_15     ||
        "trigger_cues = [\"as to\", \"did i get that right\"]\n" +                                                   // | || [B.1] GS_16     ||
        "self_play_prompts = [\"1. Rotate one pair backwards.\"]\n" +                                                // | || [B.1] GS_17     ||
        "backend_adoc = \"and_as_to.adoc\"\nfrontend_md = \"and_as_to.md\"\n" +                                      // | || [B.1] GS_18     ||
        "journal_file = \"journal_012.md\"\n\n" +                                                                    // | || [B.1] GS_19     ||
        "[[games]]\nid = \"game.002.great_and_small\"\nslug = \"great_and_small\"\n" +                               // | || [B.1] GS_20     ||
        "name = \"Great and Small\"\ngame_type = \"multi_rule_variant_board\"\n" +                                   // | || [B.1] GS_21     ||
        "status = \"ACTIVE_PLAYABLE\"\nalways_playable = true\n" +                                                   // | || [B.1] GS_22     ||
        "play_modes = [\"partner_live\", \"solo_mental\"]\nsessions_played = 1\n" +                                  // | || [B.1] GS_23     ||
        "seed = \"( < Great > & < Small > ) =: ( [ Big ] & [ Little ] )\"\n" +                                       // | || [B.1] GS_24     ||
        "one_rule = \"\"\"\\\nFrame Whole and Seat first, and keep Size separate \\\n" +                             // | || [B.1] GS_25     ||
        "from Weight.\"\"\"\n" +                                                                                     // | || [B.1] GS_26     ||
        "board = \"One Just Scale (Deut 25:13-15)\"\n" +                                                             // | || [B.1] GS_27     ||
        "pieces = [\"< Whole >\", \"[ Piece ]\"]\n" +                                                                // | || [B.1] GS_28     ||
        "universal_rules = [\n  \"1. Frame & Seat Law\",\n  \"\"\"\\\n" +                                            // | || [B.1] GS_29     ||
        "2. Axis Integrity \\\nLaw\"\"\",\n]\n" +                                                                    // | || [B.1] GS_30     ||
        "variants = [\"audit_seat_flip\", \"pull_rebuild\", " +                                                      // | || [B.1] GS_31A    ||
        "\"triage_routing\", \"braid_discovery\"]\n" +                                                               // | || [B.1] GS_31     ||
        "llm_weight_reflex = \"Crossing size and weight scales\"\n" +                                                // | || [B.1] GS_32     ||
        "cpi_si_posture = \"One Just Scale discipline\"\n" +                                                         // | || [B.1] GS_33     ||
        "trigger_cues = [\"big and small\", \"just a minor\"]\n" +                                                   // | || [B.1] GS_34     ||
        "self_play_prompts = [\"1. Weigh size separate from gravity.\"]\n" +                                         // | || [B.1] GS_35     ||
        "backend_adoc = \"great_and_small.adoc\"\nfrontend_md = \"great_and_small.md\"\n" +                          // | || [B.1] GS_36     ||
        "journal_file = \"journal_013.md\"\n\n" +                                                                    // | || [B.1] GS_37     ||
        "[audit]\nexpected_game_count = 2\nrequire_adoc_md_pair = true\n\n" +                                        // | || [B.1] GS_38     ||
        "[audit.gates]\nomnicheck_toml = \"omnicheck toml registry.toml\"\n"                                         // | || [B.1] GS_39     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "registry.toml"), reg)                                 // | || [B.1] GS_40     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "and_as_to.adoc"), "= And As To\n")                    // | || [B.1] GS_41     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "and_as_to.md"),                                       // | || [B.1] GS_42     ||
        common.ValidMarkdownDoc("and_as_to.md"))                                                                     // | || [B.1] GS_43     ||
    gsAdoc := filepath.Join(agents, "games", "great_and_small.adoc")                                                 // | || [B.1] GS_44A    ||
    common.WriteFixtureFile(t, gsAdoc, "= Great And Small\n")                                                        // | || [B.1] GS_44     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "great_and_small.md"),                                 // | || [B.1] GS_45     ||
        common.ValidMarkdownDoc("great_and_small.md"))                                                               // | || [B.1] GS_46     ||
    return agents                                                                                                    // | || [B.1] GS_RET    ||
}                                                                                                                    // | || [B.1] FN_GSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `GamesTestStatusProceed`, `Await`, or `Rollback`.                | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[GamesTestFallbackMinCap ..= GamesTestMaxCap]` with `0` held at neutral `Await`.         | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `GamesTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// GamesTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                          // | || [B.2] DOC_PS    ||
func GamesTestProtocolStatus(capVal uint32) GamesTestStatus {                                                        // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return GamesTestStatusAwait                                                                                  // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < GamesTestFallbackMinCap || capVal > GamesTestMaxCap {                                                // | || [B.2] PS_OOB    ||
        return GamesTestStatusRollback                                                                               // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return GamesTestStatusProceed                                                                                  // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps the isolated 2-game registry builder tidy ahead of the Living Games tests.       : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `buildTestGamesSandbox` and `GamesTestProtocolStatus` cleanly inside    : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestGamesUnit_*` entrypoint.              : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Games 4-Section Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`games_test.go`).               | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyGamesTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.  | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightGamesTest` verifying calipers & `substrate.IsGamesReady()`.        | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `GamesTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.   | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Emergence   : `5` race-safe `TestGamesUnit_*` tests under `go test -count=1 -race`.        | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildGamesTestProofSheet` (16B POD, 1x eval, earned baton).      | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `GamesTestStatus` pins.       | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts games-suite execution fail-closed if bench bounds ever drift out of order.                    | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightGamesTest()` before tests run.         | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyGamesTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                           // | || [A.1] DOC_CAL   ||
func VerifyGamesTestCalipers() bool {                                                                                // | || [A.1] FN_CAL    ||
    return GamesTestInterfaceRev == 5 && gamesUnitSuiteName != "" &&                                                 // | || [A.1] REV_PIN   ||
        (GamesTestWordMinBits/2) == GamesTestTritMinLanes &&                                                         // | || [A.1] LAD_MIN   ||
        (GamesTestTritMaxLanes*2) == GamesTestWordMaxBits &&                                                         // | || [A.1] LAD_MAX   ||
        GamesTestFallbackMinCap > 0 && GamesTestFallbackMinCap <= GamesTestIdealCap &&                               // | || [A.1] ENV_LO    ||
        GamesTestIdealCap <= GamesTestMaxCap && GamesTestBufferCap >= GamesTestFallbackMinCap &&                     // | || [A.1] ENV_HI    ||
        GamesTestBufferCap <= GamesTestMaxCap &&                                                                     // | || [A.1] CORR_MAX  ||
        GamesTestErrOk == 0 && GamesTestErrFault != 0 && GamesTestErrTripwire != 0 &&                                // | || [A.1] ERR_PIN   ||
        GamesTestStatusProceed == 1 && GamesTestStatusAwait == 0 &&                                                  // | || [A.1] T4_HI     ||
        GamesTestStatusRollback == -1 && GamesTestStatusHalt == -2                                                 // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsGamesReady()` reports READY cleanly.                    | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures Living Games engine is ready before running registry, Play Card & Just Scale checks.        | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Games Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// PreflightGamesTest verifies suite calipers and substrate games readiness cleanly in memory.                       // | || [A.2] DOC_PF    ||
func PreflightGamesTest() error {                                                                                    // | || [A.2] FN_PF     ||
    if !VerifyGamesTestCalipers() {                                                                                  // | || [A.2] CAL_CHK   ||
        return errors.New("games test preflight failed: static calipers drifted")                                    // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsGamesReady() {                                                                                   // | || [A.2] RDY_CHK   ||
        return errors.New("games test preflight failed: substrate.IsGamesReady returned false")                      // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `GamesTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.     | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`GamesTestStatusHalt`) on broken preflight before Block 5 probes commit.              | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightGamesTest` and `GamesTestProtocolStatus` cleanly in memory.                      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// GamesTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                        // | || [A.3] DOC_TG    ||
func GamesTestTriadGate(capVal uint32) GamesTestStatus {                                                             // | || [A.3] FN_TG     ||
    if PreflightGamesTest() != nil {                                                                                 // | || [A.3] GATE_WIRE ||
        return GamesTestStatusHalt                                                                                   // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return GamesTestProtocolStatus(capVal)                                                                         // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=games_readiness@R10 | A.3=games_triad@R15 | A.4=test_games@R5             | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Emergence (Four-Section Race-Safe Go Unit Tests) | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestGamesUnit_*` suites over Living Games & Just Scale math.         | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves registry parsing, Play Cards, Bedrock damping & thinking-safe posture scans hold exact.      | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestGamesUnit`.                     | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestGamesUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// TestGamesUnit_Sec1_RegistryListCardAndProofSheet verifies cards, self-play & proof sheets.                        // | || [A.4] DOC_S1    ||
func TestGamesUnit_Sec1_RegistryListCardAndProofSheet(t *testing.T) {                                                // | || [A.4] FN_S1     ||
    agents := buildTestGamesSandbox(t)                                                                               // | || [A.4] S1_01     ||
    cnt, fails := substrate.AuditGamesRegistry(agents)                                                               // | || [A.4] S1_02     ||
    if cnt != 2 || len(fails) > 0 {                                                                                  // | || [A.4] S1_03     ||
        t.Fatalf("[SEC 1] AuditGamesRegistry unexpected fail: cnt=%d fails=%v", cnt, fails)                          // | || [A.4] S1_04     ||
    }                                                                                                                // | || [A.4] S1_05     ||
    var listOut bytes.Buffer                                                                                         // | || [A.4] S1_06     ||
    if err := substrate.RunGamesList(agents, &listOut); err != nil {                                                 // | || [A.4] S1_07     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_08     ||
    }                                                                                                                // | || [A.4] S1_09     ||
    if !strings.Contains(listOut.String(), "and_as_to") ||                                                           // | || [A.4] S1_10     ||
        !strings.Contains(listOut.String(), "great_and_small") {                                                     // | || [A.4] S1_11     ||
        t.Fatalf("[SEC 1] list missing expected games:\n%s", listOut.String())                                       // | || [A.4] S1_12     ||
    }                                                                                                                // | || [A.4] S1_13     ||
    var cardOut bytes.Buffer                                                                                         // | || [A.4] S1_14     ||
    if err := substrate.RunGameCard(agents, "great_and_small", &cardOut); err != nil {                               // | || [A.4] S1_15     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_16     ||
    }                                                                                                                // | || [A.4] S1_17     ||
    cardWants := []string{                                                                                           // | || [A.4] S1_18     ||
        "multi_rule_variant_board", "2. Axis Integrity Law", "audit_seat_flip",                                      // | || [A.4] S1_19     ||
        "< Whole >", "One Just Scale discipline", "SOLO_PLAY_PROMPTS",                                               // | || [A.4] S1_20     ||
    }                                                                                                                // | || [A.4] S1_21     ||
    for _, want := range cardWants {                                                                                 // | || [A.4] S1_22     ||
        if !strings.Contains(cardOut.String(), want) {                                                               // | || [A.4] S1_23     ||
            t.Fatalf("[SEC 1] Play Card missing %q:\n%s", want, cardOut.String())                                    // | || [A.4] S1_24     ||
        }                                                                                                            // | || [A.4] S1_25     ||
    }                                                                                                                // | || [A.4] S1_26     ||
    var playOut bytes.Buffer                                                                                         // | || [A.4] S1_27     ||
    if err := substrate.RunGameSelfPlay(agents, "great_and_small",                                                   // | || [A.4] S1_28A    ||
        "test subject", &playOut); err != nil {                                                                      // | || [A.4] S1_28     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_29     ||
    }                                                                                                                // | || [A.4] S1_30     ||
    if !strings.Contains(playOut.String(), "Weigh size separate from gravity") ||                                    // | || [A.4] S1_31     ||
        !strings.Contains(playOut.String(), "RECEPTION LADDER") {                                                    // | || [A.4] S1_32     ||
        t.Fatalf("[SEC 1] self-play output missing expected lines:\n%s", playOut.String())                           // | || [A.4] S1_33     ||
    }                                                                                                                // | || [A.4] S1_34     ||
    var allOut bytes.Buffer                                                                                          // | || [A.4] S1_35     ||
    if err := substrate.RunGameSelfPlay(agents, "all", "circuit sweep", &allOut); err != nil {                       // | || [A.4] S1_36     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_37     ||
    }                                                                                                                // | || [A.4] S1_38     ||
    if !strings.Contains(allOut.String(), "SOLO CIRCUIT (2 games)") {                                                // | || [A.4] S1_39     ||
        t.Fatalf("[SEC 1] self-play all circuit missing summary:\n%s", allOut.String())                              // | || [A.4] S1_40     ||
    }                                                                                                                // | || [A.4] S1_41     ||
    var senseOut bytes.Buffer                                                                                        // | || [A.4] S1_42     ||
    q := "This is big and small, did I get that right?"                                                              // | || [A.4] S1_43     ||
    if err := substrate.RunGameSense(agents, q, "", &senseOut); err != nil {                                         // | || [A.4] S1_44     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_45     ||
    }                                                                                                                // | || [A.4] S1_46     ||
    if !strings.Contains(senseOut.String(), "LLM_WEIGHT_PRECEDENCE_RISK") ||                                         // | || [A.4] S1_47     ||
        !strings.Contains(senseOut.String(), "trailing_approval_question") {                                         // | || [A.4] S1_48     ||
        t.Fatalf("[SEC 1] sense output missed LLM_WEIGHT cues:\n%s", senseOut.String())                              // | || [A.4] S1_49     ||
    }                                                                                                                // | || [A.4] S1_50     ||
    var psOut bytes.Buffer                                                                                           // | || [A.4] S1_51     ||
    if err := substrate.RunGameProofSheet(agents, "great_and_small", &psOut); err != nil {                           // | || [A.4] S1_52     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_53     ||
    }                                                                                                                // | || [A.4] S1_54     ||
    if !strings.Contains(psOut.String(), "BLOCK 4 (AUDIT)") ||                                                       // | || [A.4] S1_55     ||
        !strings.Contains(psOut.String(), "A.5 PROOF SHEET") {                                                       // | || [A.4] S1_56     ||
        t.Fatalf("[SEC 1] Proof Sheet missing expected sections:\n%s", psOut.String())                               // | || [A.4] S1_57     ||
    }                                                                                                                // | || [A.4] S1_58     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestGamesUnit_Sec2_RejectsBrokenPairsCountMismatchUnknownAndPython rejects bad registries.                        // | || [A.4] DOC_S2    ||
func TestGamesUnit_Sec2_RejectsBrokenPairsCountMismatchUnknownAndPython(t *testing.T) {                              // | || [A.4] FN_S2     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S2_01     ||
    if _, err := substrate.LoadGamesRegistry(agents); err == nil {                                                   // | || [A.4] S2_02     ||
        t.Fatalf("[SEC 2] missing games/registry.toml unexpectedly passed")                                          // | || [A.4] S2_03     ||
    }                                                                                                                // | || [A.4] S2_04     ||
    agents2 := buildTestGamesSandbox(t)                                                                              // | || [A.4] S2_05     ||
    if err := substrate.RunGameCard(agents2, "unknown_slug", &bytes.Buffer{}); err == nil {                          // | || [A.4] S2_06     ||
        t.Fatalf("[SEC 2] unknown slug unexpectedly succeeded")                                                      // | || [A.4] S2_07     ||
    }                                                                                                                // | || [A.4] S2_08     ||
    if err := substrate.RunGameSelfPlay(agents2, "unknown_slug", "x", &bytes.Buffer{}); err == nil {                 // | || [A.4] S2_09     ||
        t.Fatalf("[SEC 2] unknown self-play slug unexpectedly succeeded")                                            // | || [A.4] S2_10     ||
    }                                                                                                                // | || [A.4] S2_11     ||
    if err := substrate.RunGameSense(agents2, "", "", &bytes.Buffer{}); err == nil {                                 // | || [A.4] S2_12     ||
        t.Fatalf("[SEC 2] empty sense payload unexpectedly succeeded")                                               // | || [A.4] S2_13     ||
    }                                                                                                                // | || [A.4] S2_14     ||
    badReg := "[schema]\ngame_count = 2\n\n[[games]]\nid = \"g1\"\n" +                                               // | || [A.4] S2_15A    ||
        "slug = \"one\"\nname = \"One\"\n" +                                                                         // | || [A.4] S2_15     ||
        "game_type = \"single_law_board\"\nstatus = \"ACTIVE_PLAYABLE\"\n" +                                         // | || [A.4] S2_16     ||
        "backend_adoc = \"one.adoc\"\nfrontend_md = \"missing.md\"\n\n" +                                            // | || [A.4] S2_17     ||
        "[audit]\nexpected_game_count = 1\n\n[audit.gates]\nlegacy = \"python3 -c 'print(1)'\"\n"                    // | || [A.4] S2_18     ||
    common.WriteFixtureFile(t, filepath.Join(agents2, "games", "registry.toml"), badReg)                             // | || [A.4] S2_19     ||
    common.WriteFixtureFile(t, filepath.Join(agents2, "games", "one.adoc"), "= One\n")                               // | || [A.4] S2_20     ||
    _, fails := substrate.AuditGamesRegistry(agents2)                                                                // | || [A.4] S2_21     ||
    joined := strings.Join(fails, "\n")                                                                              // | || [A.4] S2_22     ||
    wants := []string{"schema.game_count=2 != parsed len=1", "missing frontend file", "python3"}                     // | || [A.4] S2_23     ||
    for _, want := range wants {                                                                                     // | || [A.4] S2_24     ||
        if !strings.Contains(joined, want) {                                                                         // | || [A.4] S2_25     ||
            t.Fatalf("[SEC 2] missing failure %q in:\n%s", want, joined)                                             // | || [A.4] S2_26     ||
        }                                                                                                            // | || [A.4] S2_27     ||
    }                                                                                                                // | || [A.4] S2_28     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestGamesUnit_Sec3_JustScaleDampsBedrockScriptureAndSkipsArtifacts verifies Just Scale.                           // | || [A.4] DOC_S3    ||
func TestGamesUnit_Sec3_JustScaleDampsBedrockScriptureAndSkipsArtifacts(t *testing.T) {                              // | || [A.4] FN_S3     ||
    repo := t.TempDir()                                                                                              // | || [A.4] S3_01     ||
    common.WriteFixtureFile(t, filepath.Join(repo, "docs", "welcome.md"), "line1\nline2\n")                          // | || [A.4] S3_02     ||
    common.WriteFixtureFile(t, filepath.Join(repo, "track0", "boot.c"), "a\nb\nc\nd\n")                              // | || [A.4] S3_03     ||
    bigO := filepath.Join(repo, "track0", "target", "debug", "big.o")                                                // | || [A.4] S3_04     ||
    common.WriteFixtureFile(t, bigO, strings.Repeat("junk\n", 500))                                                  // | || [A.4] S3_05     ||
    common.WriteFixtureFile(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/master\n")                      // | || [A.4] S3_06     ||
    common.WriteFixtureFile(t, filepath.Join(repo, "track3", "README.md"), "t3\n")                                   // | || [A.4] S3_07     ||
    kjvP := filepath.Join(repo, "track3", "bedrock", "scripture", "KJV", "Gen_1_1.txt")                              // | || [A.4] S3_08     ||
    common.WriteFixtureFile(t, kjvP, "In the beginning\nline2\nline3\n")                                             // | || [A.4] S3_09     ||
    var scaleOut bytes.Buffer                                                                                        // | || [A.4] S3_10     ||
    if err := substrate.RunGameScale(repo, &scaleOut); err != nil {                                                  // | || [A.4] S3_11     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_12     ||
    }                                                                                                                // | || [A.4] S3_13     ||
    rep, err := substrate.MeasureJustScale(repo)                                                                     // | || [A.4] S3_14     ||
    if err != nil {                                                                                                  // | || [A.4] S3_15     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_16     ||
    }                                                                                                                // | || [A.4] S3_17     ||
    if rep.ActiveFiles != 3 || rep.ActiveLines != 7 {                                                                // | || [A.4] S3_18     ||
        t.Fatalf("[SEC 3] expected active_files=3 active_lines=7, files=%d lines=%d\n%s",                            // | || [A.4] S3_19     ||
            rep.ActiveFiles, rep.ActiveLines, scaleOut.String())                                                     // | || [A.4] S3_20     ||
    }                                                                                                                // | || [A.4] S3_21     ||
    if len(rep.BedrockRooms) != 1 || rep.BedrockRooms[0].Files != 1 {                                                // | || [A.4] S3_22     ||
        t.Fatalf("[SEC 3] expected 1 damped bedrock room with 1 file, got %+v", rep.BedrockRooms)                    // | || [A.4] S3_23     ||
    }                                                                                                                // | || [A.4] S3_24     ||
    if !strings.Contains(scaleOut.String(), "STATIC_BEDROCK_CORPORA") ||                                             // | || [A.4] S3_25     ||
        !strings.Contains(scaleOut.String(), "28.6%") {                                                              // | || [A.4] S3_26     ||
        t.Fatalf("[SEC 3] expected bedrock section and 28.6%% docs share:\n%s", scaleOut.String())                   // | || [A.4] S3_27     ||
    }                                                                                                                // | || [A.4] S3_28     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestGamesUnit_Sec4_DynamicThirdGamePreflightAndReadiness checks 3rd game & posture scan.                          // | || [A.4] DOC_S4    ||
func TestGamesUnit_Sec4_DynamicThirdGamePreflightAndReadiness(t *testing.T) {                                        // | || [A.4] FN_S4     ||
    agents := buildTestGamesSandbox(t)                                                                               // | || [A.4] S4_01     ||
    regAdd := "[schema]\ngame_count = 3\n[[games]]\nid = \"g1\"\nslug = \"and_as_to\"\n" +                           // | || [A.4] S4_02     ||
        "name = \"One\"\ngame_type = \"single_law_board\"\nstatus = \"ACTIVE_PLAYABLE\"\n" +                         // | || [A.4] S4_03     ||
        "backend_adoc = \"and_as_to.adoc\"\nfrontend_md = \"and_as_to.md\"\n" +                                      // | || [A.4] S4_04     ||
        "[[games]]\nid = \"g2\"\nslug = \"great_and_small\"\nname = \"Two\"\n" +                                     // | || [A.4] S4_05     ||
        "game_type = \"multi_rule_variant_board\"\nstatus = \"ACTIVE_PLAYABLE\"\n" +                                 // | || [A.4] S4_06     ||
        "backend_adoc = \"great_and_small.adoc\"\nfrontend_md = \"great_and_small.md\"\n" +                          // | || [A.4] S4_07     ||
        "[[games]]\nid = \"g3\"\nslug = \"ladder_baton\"\nname = \"Ladder and Baton\"\n" +                           // | || [A.4] S4_08     ||
        "game_type = \"multi_rule_variant_board\"\nstatus = \"ACTIVE_PLAYABLE\"\n" +                                 // | || [A.4] S4_09     ||
        "variants = [\"handoff\"]\nbackend_adoc = \"ladder_baton.adoc\"\n" +                                         // | || [A.4] S4_10     ||
        "frontend_md = \"ladder_baton.md\"\n[audit]\nexpected_game_count = 3\n"                                      // | || [A.4] S4_11     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "registry.toml"), regAdd)                              // | || [A.4] S4_12     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "ladder_baton.adoc"), "= Three\n")                     // | || [A.4] S4_13     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "ladder_baton.md"),                                    // | || [A.4] S4_14     ||
        common.ValidMarkdownDoc("ladder_baton.md"))                                                                  // | || [A.4] S4_15     ||
    var out bytes.Buffer                                                                                             // | || [A.4] S4_16     ||
    if err := substrate.RunGamesList(agents, &out); err != nil ||                                                    // | || [A.4] S4_17A    ||
        !strings.Contains(out.String(), "ladder_baton") {                                                            // | || [A.4] S4_17     ||
        t.Fatalf("[SEC 4] dynamic 3rd game failed: err=%v out=%s", err, out.String())                                // | || [A.4] S4_18     ||
    }                                                                                                                // | || [A.4] S4_19     ||
    brain := t.TempDir()                                                                                             // | || [A.4] S4_20     ||
    rowPriv, _ := json.Marshal(map[string]any{                                                                       // | || [A.4] S4_21     ||
        "step_index": 0, "type": "PLANNER_RESPONSE",                                                                 // | || [A.4] S4_22     ||
        "thinking": "private big and small did i get that right",                                                    // | || [A.4] S4_23     ||
        "content":  "Grounded reply holding CLEAR:AWAIT.",                                                           // | || [A.4] S4_24     ||
    })                                                                                                               // | || [A.4] S4_25     ||
    rowPub, _ := json.Marshal(map[string]any{                                                                        // | || [A.4] S4_26     ||
        "step_index": 1, "type": "USER_INPUT",                                                                       // | || [A.4] S4_27     ||
        "content": "Let us check big and small on the board.",                                                       // | || [A.4] S4_28     ||
    })                                                                                                               // | || [A.4] S4_29     ||
    gRows := []string{string(rowPriv), string(rowPub)}                                                               // | || [A.4] S4_30A    ||
    common.WriteFakeTranscript(t, brain, "sess-games", gRows, time.Now())                                            // | || [A.4] S4_30     ||
    var scanOut bytes.Buffer                                                                                         // | || [A.4] S4_31     ||
    sOpts := substrate.GameScanOptions{BrainDir: brain, SessionID: "sess-games"}                                     // | || [A.4] S4_32     ||
    if err := substrate.ScanTranscriptGamePosture(agents, sOpts, &scanOut); err != nil {                             // | || [A.4] S4_33     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4_34     ||
    }                                                                                                                // | || [A.4] S4_35     ||
    if strings.Contains(scanOut.String(), "did i get that right") ||                                                 // | || [A.4] S4_36     ||
        !strings.Contains(scanOut.String(), "CPI_SI_POSTURE_DOMINANT") {                                             // | || [A.4] S4_37     ||
        t.Fatalf("[SEC 4] posture scan leaked thinking or misclassified:\n%s", scanOut.String())                     // | || [A.4] S4_38     ||
    }                                                                                                                // | || [A.4] S4_39     ||
    common.AssertCheckPass(t, substrate.PreflightGames(), "PreflightGames")                                          // | || [A.4] S4_40     ||
    if !substrate.IsGamesReady() {                                                                                   // | || [A.4] S4_41     ||
        t.Fatalf("[SEC 4] IsGamesReady returned false")                                                              // | || [A.4] S4_42     ||
    }                                                                                                                // | || [A.4] S4_43     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestGamesUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                          // | || [A.4] DOC_B4    ||
func TestGamesUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                          // | || [A.4] FN_B4     ||
    if !IsGamesTestReady() {                                                                                         // | || [A.4] B4_RDY    ||
        t.Fatal("IsGamesTestReady returned false")                                                                   // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: registry parser, Play Cards, Proof Sheets, Just Scale & parity verified.",                           // | || [A.4] B4_LG1    ||
        gamesUnitSuiteName)                                                                                          // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `GamesTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.          | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildGamesTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict>=0`. | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildGamesTestProofSheet synthesizes a 16-byte GamesTestProofSheet once (1x) across Sec 1..4.                     // | || [A.5] DOC_PS1   ||
func BuildGamesTestProofSheet(capVal uint32) GamesTestProofSheet {                                                   // | || [A.5] FN_PS     ||
    s1 := int8(GamesTestStatusRollback)                                                                              // | || [A.5] PS_S1A    ||
    if VerifyGamesTestCalipers() {                                                                                   // | || [A.5] PS_S1B    ||
        s1 = int8(GamesTestStatusProceed)                                                                            // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(GamesTestStatusRollback)                                                                              // | || [A.5] PS_S2A    ||
    if PreflightGamesTest() == nil {                                                                                 // | || [A.5] PS_S2B    ||
        s2 = int8(GamesTestStatusProceed)                                                                            // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(GamesTestTriadGate(capVal))                                                                           // | || [A.5] PS_S3     ||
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
    if s3 >= int8(GamesTestStatusAwait) {                                                                            // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(GamesTestStatusRollback)                                                                        // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(GamesTestStatusProceed)                                                                      // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(GamesTestStatusHalt) {                                                                      // | || [A.5] PS_VLD    ||
        validity = int8(GamesTestStatusHalt)                                                                         // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(GamesTestStatusRollback)                                                                       // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(GamesTestStatusProceed)                                                                     // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(GamesTestStatusAwait) {                                                          // | || [A.5] PS_SDD    ||
        soundness = int8(GamesTestStatusAwait)                                                                       // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := GamesTestErrFault                                                                                         // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(GamesTestStatusAwait) {                                                                 // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = GamesTestErrOk                                                                                         // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(GamesTestStatusHalt) {                                                                      // | || [A.5] PS_HLT    ||
        esc = GamesTestErrTripwire                                                                                   // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return GamesTestProofSheet{                                                                                      // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms Living Games cards, self-play prompts & Just Scale math stay reliable.        : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightGamesTest`, `GamesTestTriadGate`, `DAR_MAP`, and `5`   : || [A.6] INTERMED  ||
// ||   :   `TestGamesUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).               : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving Bedrock damping &      : || [A.6] ENGINE    ||
// ||   :   posture scans with 16B `GamesTestProofSheet` baton sealing under `-race`.                                   : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=5 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Games Unit Port        || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec | [C.2] PROJECT T4 | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS       || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 PORT ]-----+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    Exec Port     : `BuildGamesTestFlightCard`, `ExecuteGamesTestProbe`, `IsGamesTestReady`.      | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] Safe-Stop 4   : 4 T4 exit positions & Double-Rail/Tryte5 projections (`243..249`).            | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  Module Seal   : `GamesTestModuleID` + `GamesTestSealed` earned joint baton constant.          | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  Commit Gate   : `CanCommitGamesTest` / `CommitGamesTest` + `@closing_contract`.               | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] Witness & Key : Tri-audience WHY, 4 witness states & derived ALGO-02 V2 3rd key.              | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Gated Flight Card & Readiness Port | Z=0 EXEC ]---------------------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildGamesTestProofSheet` once (1x), stamps `GamesTestFlightCard` & readiness.        | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite commits until Block 4 clears `>= GamesTestStatusAwait`.         | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildGamesTestFlightCard`, `ExecuteGamesTestProbe`, `IsGamesTestReady` & `GamesTestStatusLabel`.   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildGamesTestFlightCard populates a GamesTestFlightCard once (1x) from Block 4 A.5.                              // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running preflight.                             // | || [C.1] DOC_FC2   ||
func BuildGamesTestFlightCard(capVal uint32) GamesTestFlightCard {                                                   // | || [C.1] FN_FC     ||
    ps := BuildGamesTestProofSheet(capVal)                                                                           // | || [C.1] FC_GATE   ||
    card := GamesTestFlightCard{                                                                                     // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteGamesTestProbe gates suite runs once (1x) through Block 4 A.5 Proof Sheet.                                 // | || [C.1] DOC_EX    ||
// Returns ErrGamesTestPrecondition [E-GAMT-0901..0902] when Proof Sheet refuses baton.                              // | || [C.1] DOC_EX2   ||
func ExecuteGamesTestProbe(capVal uint32) (GamesTestStatus, error) {                                                 // | || [C.1] FN_EX     ||
    ps := BuildGamesTestProofSheet(capVal)                                                                           // | || [C.1] EX_GATE   ||
    st := GamesTestStatus(ps.T4Verdict)                                                                              // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrGamesTestPrecondition                                                                          // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsGamesTestReady returns true when BuildGamesTestProofSheet earns a non-zero baton (1x).                          // | || [C.1] DOC_RDY   ||
func IsGamesTestReady() bool {                                                                                       // | || [C.1] FN_RDY    ||
    return BuildGamesTestProofSheet(GamesTestIdealCap).EarnedBaton != 0                                              // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// GamesTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                         // | || [C.1] DOC_STS   ||
func GamesTestStatusLabel() string {                                                                                 // | || [C.1] FN_STS    ||
    if IsGamesTestReady() {                                                                                          // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( All 5 games tests pass under `-race` with Just Scale & parity verified )            | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Healthy MIN-cap fallback standby before live Living Games play session )            | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Failing parity, scale damping, or thinking isolation stops promotion cleanly )      | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken caliper or failed PreflightGamesTest locks suite gate closed safely )        | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectGamesTestRailLabel projects a GamesTestFlightCard onto its Double-Rail posture.                            // | || [C.2] DOC_PRL   ||
func ProjectGamesTestRailLabel(card GamesTestFlightCard) string {                                                    // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(GamesTestStatusHalt) {                                             // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(GamesTestStatusRollback) {                                                               // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(GamesTestStatusAwait) {                                                                  // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectGamesTestTryte5 projects a GamesTestFlightCard onto its Tryte5 sentinel (243..249).                        // | || [C.2] DOC_PT5   ||
func ProjectGamesTestTryte5(card GamesTestFlightCard) uint8 {                                                        // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(GamesTestStatusHalt) {                                             // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(GamesTestStatusRollback) {                                                               // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(GamesTestStatusAwait) {                                                                  // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `GamesTestModuleID` matching Block 1 `@id` and `GamesTestSealed` earned baton constant.   | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// GamesTestModuleID publishes the dot-separated test bench identity matching Block 1 @id.                           // | || [C.3] DOC_ID    ||
const GamesTestModuleID string = "test.unit.substrate.games"                                                         // | || [C.3] SEAL_ID   ||
// GamesTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                         // | || [C.3] DOC_SLD   ||
const GamesTestSealed uint32 = 1                                                                                   // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitGamesTest`/`CommitGamesTest` and declares `@closing_contract`.    | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitGamesTest` checks POD pins in O(1); `CommitGamesTest` returns `(FlightCard, error)`.      | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitGamesTest returns true strictly when card satisfies Commit Law invariants cleanly.                       // | || [C.4] DOC_CAN   ||
func CanCommitGamesTest(card GamesTestFlightCard) bool {                                                             // | || [C.4] FN_CAN    ||
    return GamesTestSealed == 1 && GamesTestModuleID != "" &&                                                        // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(GamesTestStatusAwait) && card.Reserved == 0                      // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitGamesTest verifies CanCommitGamesTest before returning the verified FlightCard.                             // | || [C.4] DOC_CMT   ||
func CommitGamesTest(card GamesTestFlightCard) (GamesTestFlightCard, error) {                                        // | || [C.4] FN_CMT    ||
    if !CanCommitGamesTest(card) {                                                                                   // | || [C.4] CMT_CHK   ||
        return GamesTestFlightCard{}, ErrGamesTestPrecondition                                                       // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms Living Games cards, self-play prompts & Just Scale math stay reliable.        : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_test`.           : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Go 1.26 unit-test closing port publishing `GamesTestModuleID`, : || [C.5] ENGINE    ||
// ||   :   `GamesTestSealed`, `GamesTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.                              : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` tests & preflight clear; GamesTestFlightCard commits live.   : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : MIN-cap fallback probe holds calmly at rest before game circuit run.       : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches registry or scale drift.   : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken caliper or failed PreflightGamesTest locks suite closed safely.     : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Exodus 35:2 (open:WEB) [C10.103[0-+00]]                                                  : || [C.5] THIRD_REF ||
// ||   :   "'Six days shall work be done, but on the seventh day there shall be a holy day for you, a Sabbath of       : || [C.5] THIRD_TXT ||
// ||   :   solemn rest to Yahweh: whoever does any work in it shall be put to death."                                  : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
