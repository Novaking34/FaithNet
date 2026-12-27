// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI TRANSCRIPT TAIL UNIT SUITE      | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/tail_test.go                                  | || [M.1] FILE      ||
// || | @id            test.unit.substrate.tail                                                                         | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Tail Peek Reader)                                       | || [M.2] LAYER     ||
// || | @archetype     go_unit_test | operational | std_only | zero_deps | cgo_disabled | tier_1_working                | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_unit_suite ] | Option A 143+1 LF = 144 B | Go 1.26                                 | || [M.2] ONTOLOGY  ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/tail.go`                                   | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `encoding/json`, `unicode/utf8`) | `-race` verified     | || [M.5] PROFILE   ||
// || | @scale         O(N_lines) streaming JSONL peek, >64KB UTF-8 truncation, weight bands & dual-brain checks        | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/tail.go                     | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Proves >64KB JSONL streaming, valid UTF-8 rune cuts & IDE/CLI surface ordering in tempdirs.   | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 9 `TestTailUnit_*` functions live in Block 4 `A.4`.         | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv 2 Corinthians 1:23                                                                             : || [Z:-1] KJV (0)  ||
// ||   :   "Moreover I call God for a record upon my soul, that to spare you I came not as yet unto Corinth."          : || [Z:-1] KJV_TXT  ||
// ||   :   [C118.149[0+00+]]                                                                                           : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web 3 John 1:13                                                                                    : || [Z:-1] WEB (+1) ||
// ||   :   "I had many things to write to you, but I am unwilling to write to you with ink and pen;" [C126.53[-0+++]]  : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C118.149[0+00+]] (2 Corinthians 1:23) | [C126.53[-0+++]] (3 John 1:13) dual-witness anchor    : || [Z:-1] ANCHOR   ||
// ||   : @principle     Bounded transcript peeks carry prior-session truth cleanly across transfers without bloat.     : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:64defdc3705673b636bf77b4:6d7ef01854fa9ee8f2ef104afe0a611bbf0032eb2dafd775      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms `cpi-si tail` reads prior conversation logs safely even when lines exceed   : || [M.8] HUMAN     ||
// ||   :     64 KB or contain corrupt JSON, while tracking session weight and IDE/CLI transfer order cleanly.          : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Exercises `RunTail`, `ExtractTailTurns`, `ClampTailBounds`, `FormatAge`,       : || [M.8] INTERMED  ||
// ||   :     `ClassifySessionWeight`, `PreflightTail`, and `IsTailReady` across 9 race-safe unit tests.                : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` dual-brain discovery, UTF-8 rune     : || [M.8] ENGINE    ||
// ||   :     truncation, and `--steps` bounds with 16B `TailTestProofSheet` baton sealing under `-race`.               : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Tail Unit Intake, Pins & PODs    | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/tail_test.go`).  | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `tailUnitSuiteName`, host & error codes.        | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `TailTestStatus`, `TailTestFlightCard` & 16B `TailTestProofSheet`.   | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/tail.go`.   | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Validates JSONL streaming, >64KB UTF-8 truncation, weight bands & dual-brain discovery in tempdirs. | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/tail.go` across all 4 Ontological Sections.                       // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib JSON/UTF-8/testing packages plus `substrate` and `tests/common`.         | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps streaming transcript peek & dual-brain probes hermetic and offline-runnable under `-race`.    | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines all fake transcript logs strictly to `t.TempDir()`.| || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYT   ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "runtime"                                                                                                        // | || [O.2] STD_RT    ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "testing"                                                                                                        // | || [O.2] STD_TST   ||
    "time"                                                                                                           // | || [O.2] STD_TIME  ||
    "unicode/utf8"                                                                                                   // | || [O.2] STD_UTF8  ||
                                                                                                                     // | || [O.2] SP_IMP    ||
    "omnicode/cpi_si_cli/substrate"                                                                                  // | || [O.2] INT_SUB   ||
    "omnicode/cpi_si_cli/tests/common"                                                                               // | || [O.2] INT_COM   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Corridor, Host & Diagnostic Pins | Z=0 PINS ]--------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, width ladder, `tailUnitSuiteName`, corridor bounds, host & diagnostic codes.           | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` tail checks inside Block 4.            | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyTailTestCalipers()` inside Block 4.         | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // tailUnitSuiteName labels the substrate/tail.go unit verification suite.                                       // | || [O.3] DOC_SN    ||
    tailUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.tail"                                        // | || [O.3] SUITE_NM  ||
    // TailTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                           // | || [O.3] DOC_REV   ||
    TailTestInterfaceRev uint32 = 5                                                                                // ==| || [PIN] REV=5     ||
    // TailTestWordMinBits locks the survival minimum binary word width (16 bits).                                   // | || [O.3] DOC_WMIN  ||
    TailTestWordMinBits uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    // TailTestWordMaxBits locks the ceiling binary word width (64 bits).                                            // | || [O.3] DOC_WMAX  ||
    TailTestWordMaxBits uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    // TailTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                               // | || [O.3] DOC_TMIN  ||
    TailTestTritMinLanes uint32 = 8                                                                                  // | || [PIN] T_MIN=8   ||
    // TailTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                       // | || [O.3] DOC_TMAX  ||
    TailTestTritMaxLanes uint32 = 32                                                                                 // | || [PIN] T_MAX=32  ||
    // TailTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                        // | || [O.3] DOC_MINC  ||
    TailTestFallbackMinCap uint32 = 16                                                                               // | || [PIN] MIN_CAP   ||
    // TailTestIdealCap is the default balanced workstation capacity target (64).                                    // | || [O.3] DOC_IDLC  ||
    TailTestIdealCap uint32 = 64                                                                                     // | || [DFLT] IDEAL=64 ||
    // TailTestMaxCap is the inclusive upper capacity ceiling (256).                                                 // | || [O.3] DOC_MAXC  ||
    TailTestMaxCap uint32 = 256                                                                                      // | || [PIN] MAX_CAP   ||
    // TailTestBufferCap selects the active default capacity bounded to TailTestIdealCap.                            // | || [O.3] DOC_BUFC  ||
    TailTestBufferCap uint32 = TailTestIdealCap                                                                      // | || [DFLT] BUF_CAP  ||
    // TailTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                   // | || [O.3] DOC_TIER  ||
    TailTestElasticTier uint8 = 1                                                                                    // | || [DFLT] TIER=1   ||
    // TailTestHostOS reports the target operating system name supplied by Go runtime.                               // | || [O.3] DOC_HOS   ||
    TailTestHostOS string = runtime.GOOS                                                                             // | || [HOST] OS       ||
    // TailTestHostArch reports the target CPU architecture name supplied by Go runtime.                             // | || [O.3] DOC_HARCH ||
    TailTestHostArch string = runtime.GOARCH                                                                         // | || [HOST] ARCH     ||
    // TailTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                        // | || [O.3] DOC_E0    ||
    TailTestErrOk uint16 = 0                                                                                         // | || [ERR] OK=0      ||
    // TailTestErrFault marks a recoverable unit suite fault [E-TST-1401] (1).                                       // | || [O.3] DOC_E1    ||
    TailTestErrFault uint16 = 1                                                                                      // | || [ERR] FAULT=1   ||
    // TailTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1402] (2).                        // | || [O.3] DOC_E2    ||
    TailTestErrTripwire uint16 = 2                                                                                 // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: TailTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]-----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `TailTestStatus`, `TailTestFlightCard`, 16B `TailTestProofSheet` & sentinel error.          | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `TailTestProofSheet` seals 16 bytes in Block 4 `A.5`; `TailTestFlightCard` gates Block 5 witness.   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// TailTestStatus models quad-state DAR verdicts inside substrate/tail unit probes.                                  // | || [O.4] DOC_SC    ||
type TailTestStatus int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // TailTestStatusHalt signals an invariant tripwire halt (-2).                                                   // | || [O.4] DOC_SH    ||
    TailTestStatusHalt TailTestStatus = -2                                                                           // | || [O.4] HALT      ||
    // TailTestStatusRollback signals a caught recoverable fault (-1).                                               // | || [O.4] DOC_SR    ||
    TailTestStatusRollback TailTestStatus = -1                                                                       // | || [O.4] ROLLBACK  ||
    // TailTestStatusAwait signals standing neutral equilibrium (0).                                                 // | || [O.4] DOC_SA    ||
    TailTestStatusAwait TailTestStatus = 0                                                                           // | || [O.4] AWAIT     ||
    // TailTestStatusProceed signals clean nominal pass (+1).                                                        // | || [O.4] DOC_SP    ||
    TailTestStatusProceed TailTestStatus = 1                                                                         // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrTailTestPrecondition signals a failed tail unit suite invariant [E-TST-1402].                                  // | || [O.4] DOC_EP    ||
var ErrTailTestPrecondition = errors.New("substrate tail unit suite precondition failed")                            // | || [O.4] ERR_PRE   ||
// TailTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                               // | || [O.4] DOC_FC    ||
type TailTestFlightCard struct {                                                                                     // | || [O.4] FC_DEF    ||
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
// TailTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                           // | || [O.4] DOC_PS    ||
type TailTestProofSheet struct {                                                                                     // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to TailTestErrOk/Fault/Tripwire [E-TST-1401..1402] (6..7).                         // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib JSON/UTF-8 tools upfront before transcript tail checks execute.           : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `TailTestFlightCard`, `TailTestProofSheet`) ahead of Block 3 helpers and Block 4 `TestTailUnit_*`.          : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `TailTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                  : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Tail Fixture Helpers & Protocol Selector  | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure JSONL row encoder & corridor selector (zero `func Test*()` here).            | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `tailTestRow` marshaling transcript JSONL map records cleanly.            | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `TailTestProtocolStatus` mapping bench capacity onto T4 polarity.         | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Deterministic JSONL Transcript Row Encoder | Z=0 FIXTURES ]-----------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Marshals a `map[string]any` transcript step into a single compact JSONL string cleanly.             | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Section 1..4 streaming, stats, checkpoint & dual-brain test rows concise under 92 cols.       | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Wraps stdlib `encoding/json.Marshal(fields)` returning `string(raw)`.                               | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Transcript Row JSONL Encoder ([MIN/REQ]) ]--------------------------------------------------------- | || [B.1.1] ROW_ENC ||
// || | - - [ Group B.1.1.a: `tailTestRow` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// tailTestRow marshals a transcript step record into a single JSONL line string.                                    // | || [B.1] DOC_TR    ||
func tailTestRow(step int, kind, ts, content string) string {                                                        // | || [B.1] FN_TR     ||
    raw, _ := json.Marshal(map[string]any{                                                                           // | || [B.1] TR_MAR    ||
        "step_index": step, "type": kind, "created_at": ts, "content": content,                                      // | || [B.1] TR_MAP    ||
    })                                                                                                               // | || [B.1] TR_END    ||
    return string(raw)                                                                                               // | || [B.1] TR_RET    ||
}                                                                                                                    // | || [B.1] FN_TRE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `TailTestStatusProceed`, `Await`, or `Rollback`.                 | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[TailTestFallbackMinCap ..= TailTestMaxCap]` with `0` held at neutral `Await`.           | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `TailTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// TailTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                           // | || [B.2] DOC_PS    ||
func TailTestProtocolStatus(capVal uint32) TailTestStatus {                                                          // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return TailTestStatusAwait                                                                                   // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < TailTestFallbackMinCap || capVal > TailTestMaxCap {                                                  // | || [B.2] PS_OOB    ||
        return TailTestStatusRollback                                                                                // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return TailTestStatusProceed                                                                                   // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable JSONL transcript builders tidy here ahead of the tail peek tests.       : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `tailTestRow` and `TailTestProtocolStatus` cleanly inside Block 3 under : || [B.3] INTERMED  ||
// ||   :   `class=go_body.unit_test` while Block 4 owns every `TestTailUnit_*` entrypoint.                             : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Tail 4-Section Bench    | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`tail_test.go`).                | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyTailTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightTailTest` verifying calipers & `substrate.IsTailReady()`.          | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `TailTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.    | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `9` race-safe `TestTailUnit_*` tests under `go test -count=1 -race`.         | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildTailTestProofSheet` (16B POD, 1x eval, earned baton).       | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `TailTestStatus` pins.        | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts tail-suite execution fail-closed if bench bounds ever drift out of order.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightTailTest()` before tests run.          | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyTailTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                            // | || [A.1] DOC_CAL   ||
func VerifyTailTestCalipers() bool {                                                                                 // | || [A.1] FN_CAL    ||
    return TailTestInterfaceRev == 5 && tailUnitSuiteName != "" &&                                                   // | || [A.1] REV_PIN   ||
        (TailTestWordMinBits/2) == TailTestTritMinLanes &&                                                           // | || [A.1] LAD_MIN   ||
        (TailTestTritMaxLanes*2) == TailTestWordMaxBits &&                                                           // | || [A.1] LAD_MAX   ||
        TailTestFallbackMinCap > 0 && TailTestFallbackMinCap <= TailTestIdealCap &&                                  // | || [A.1] ENV_LO    ||
        TailTestIdealCap <= TailTestMaxCap && TailTestBufferCap >= TailTestFallbackMinCap &&                         // | || [A.1] ENV_HI    ||
        TailTestBufferCap <= TailTestMaxCap &&                                                                       // | || [A.1] CORR_MAX  ||
        TailTestErrOk == 0 && TailTestErrFault != 0 && TailTestErrTripwire != 0 &&                                   // | || [A.1] ERR_PIN   ||
        TailTestStatusProceed == 1 && TailTestStatusAwait == 0 &&                                                    // | || [A.1] T4_HI     ||
        TailTestStatusRollback == -1 && TailTestStatusHalt == -2                                                   // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsTailReady()` reports READY cleanly.                     | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures transcript tailer module is ready before streaming JSONL unit fixtures.                     | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Tail Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// PreflightTailTest verifies suite calipers and substrate tail readiness cleanly in memory.                         // | || [A.2] DOC_PF    ||
func PreflightTailTest() error {                                                                                     // | || [A.2] FN_PF     ||
    if !VerifyTailTestCalipers() {                                                                                   // | || [A.2] CAL_CHK   ||
        return errors.New("tail test preflight failed: static calipers drifted")                                     // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsTailReady() {                                                                                    // | || [A.2] RDY_CHK   ||
        return errors.New("tail test preflight failed: substrate.IsTailReady returned false")                        // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `TailTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.      | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`TailTestStatusHalt`) on broken preflight before Block 5 probes commit.               | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightTailTest` and `TailTestProtocolStatus` cleanly in memory.                        | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// TailTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                         // | || [A.3] DOC_TG    ||
func TailTestTriadGate(capVal uint32) TailTestStatus {                                                               // | || [A.3] FN_TG     ||
    if PreflightTailTest() != nil {                                                                                  // | || [A.3] GATE_WIRE ||
        return TailTestStatusHalt                                                                                    // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return TailTestProtocolStatus(capVal)                                                                          // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=tail_readiness@R10 | A.3=tail_triad@R15 | A.4=test_tail@R5                | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `9` `-race`-safe `TestTailUnit_*` suites over JSONL streaming, stats & dual-brain.     | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves >64KB line safety, UTF-8 rune caps, weight bands, checkpoints & `--steps` hold exact.        | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestTailUnit`.                      | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=9`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestTailUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// TestTailUnit_Sec1_DiscoverListAndExtractTail verifies discovery, list-only & pair tailing.                        // | || [A.4] DOC_S1    ||
func TestTailUnit_Sec1_DiscoverListAndExtractTail(t *testing.T) {                                                    // | || [A.4] FN_S1     ||
    brain := t.TempDir()                                                                                             // | || [A.4] S1_01     ||
    now := time.Now()                                                                                                // | || [A.4] S1_02     ||
    u1 := tailTestRow(0, "USER_INPUT", "2026-11-20T10:00:00Z", "first ask")                                          // | || [A.4] S1_03     ||
    a1 := tailTestRow(1, "PLANNER_RESPONSE", "2026-11-20T10:00:05Z", "first answer")                                 // | || [A.4] S1_04     ||
    emptyA := tailTestRow(2, "PLANNER_RESPONSE", "2026-11-20T10:00:06Z", "")                                         // | || [A.4] S1_05     ||
    u2 := tailTestRow(3, "USER_INPUT", "2026-11-20T10:01:00Z", "second ask")                                         // | || [A.4] S1_06     ||
    a2 := tailTestRow(4, "PLANNER_RESPONSE", "2026-11-20T10:01:05Z", "second answer")                                // | || [A.4] S1_07     ||
    common.WriteFakeTranscript(t, brain, "sess-old", []string{u1}, now.Add(-2*time.Hour))                            // | || [A.4] S1_08     ||
    priorRows := []string{u1, a1, emptyA, u2, a2}                                                                    // | || [A.4] S1_09     ||
    common.WriteFakeTranscript(t, brain, "sess-prior", priorRows, now.Add(-3*time.Minute))                           // | || [A.4] S1_10     ||
    common.WriteFakeTranscript(t, brain, "sess-cur", []string{u1}, now)                                              // | || [A.4] S1_11     ||
    var listBuf bytes.Buffer                                                                                         // | || [A.4] S1_12     ||
    lOpts := substrate.TailOptions{BrainDir: brain, ExcludeID: "sess-cur", ListOnly: true}                           // | || [A.4] S1_13     ||
    if err := substrate.RunTail(lOpts, &listBuf); err != nil {                                                       // | || [A.4] S1_14     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_15     ||
    }                                                                                                                // | || [A.4] S1_16     ||
    if !strings.Contains(listBuf.String(), "sess-prior") ||                                                          // | || [A.4] S1_17     ||
        strings.Contains(listBuf.String(), "sess-cur") {                                                             // | || [A.4] S1_18     ||
        t.Fatalf("[SEC 1] unexpected list output:\n%s", listBuf.String())                                            // | || [A.4] S1_19     ||
    }                                                                                                                // | || [A.4] S1_20     ||
    var tailBuf bytes.Buffer                                                                                         // | || [A.4] S1_21     ||
    tOpts := substrate.TailOptions{BrainDir: brain, ExcludeID: "sess-cur", Pairs: 1}                                 // | || [A.4] S1_22     ||
    if err := substrate.RunTail(tOpts, &tailBuf); err != nil {                                                       // | || [A.4] S1_23     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_24     ||
    }                                                                                                                // | || [A.4] S1_25     ||
    out := tailBuf.String()                                                                                          // | || [A.4] S1_26     ||
    if !strings.Contains(out, "SESSION_ID: sess-prior") ||                                                           // | || [A.4] S1_27     ||
        !strings.Contains(out, "second answer") || strings.Contains(out, "first answer") {                           // | || [A.4] S1_28     ||
        t.Fatalf("[SEC 1] unexpected tail excerpt:\n%s", out)                                                        // | || [A.4] S1_29     ||
    }                                                                                                                // | || [A.4] S1_30     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestTailUnit_Sec2_GracefulMissingBrainAndCorruptJSONL tolerates missing dirs & bad JSONL.                         // | || [A.4] DOC_S2    ||
func TestTailUnit_Sec2_GracefulMissingBrainAndCorruptJSONL(t *testing.T) {                                           // | || [A.4] FN_S2     ||
    var buf bytes.Buffer                                                                                             // | || [A.4] S2_01     ||
    absOpts := substrate.TailOptions{BrainDir: filepath.Join(t.TempDir(), "absent")}                                 // | || [A.4] S2_02     ||
    if err := substrate.RunTail(absOpts, &buf); err != nil {                                                         // | || [A.4] S2_03     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_04     ||
    }                                                                                                                // | || [A.4] S2_05     ||
    if strings.TrimSpace(buf.String()) != "NO_PRIOR_TRANSCRIPT_FOUND" {                                              // | || [A.4] S2_06     ||
        t.Fatalf("[SEC 2] expected NO_PRIOR_TRANSCRIPT_FOUND, got %q", buf.String())                                 // | || [A.4] S2_07     ||
    }                                                                                                                // | || [A.4] S2_08     ||
    brain := t.TempDir()                                                                                             // | || [A.4] S2_09     ||
    good := tailTestRow(7, "USER_INPUT", "2026-11-20T12:00:00Z", "valid row")                                        // | || [A.4] S2_10     ||
    common.WriteFakeTranscript(t, brain, "sess-noisy", []string{"{not-json", "", good}, time.Now())                  // | || [A.4] S2_11     ||
    logP := filepath.Join(brain, "sess-noisy", ".system_generated", "logs", "transcript.jsonl")                      // | || [A.4] S2_12     ||
    steps, turns, err := substrate.ExtractTailTurns(logP, 3, 200)                                                    // | || [A.4] S2_13     ||
    if err != nil || steps != 3 || len(turns) != 1 || turns[0].Snippet != "valid row" {                              // | || [A.4] S2_14     ||
        t.Fatalf("[SEC 2] expected corrupt JSONL resilience, steps=%d turns=%+v err=%v",                             // | || [A.4] S2_15     ||
            steps, turns, err)                                                                                       // | || [A.4] S2_16     ||
    }                                                                                                                // | || [A.4] S2_17     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestTailUnit_Sec3_ContextClampsHugeLinesAndUTF8Runes verifies clamps & >64KB UTF-8 runes.                         // | || [A.4] DOC_S3    ||
func TestTailUnit_Sec3_ContextClampsHugeLinesAndUTF8Runes(t *testing.T) {                                            // | || [A.4] FN_S3     ||
    p, c := substrate.ClampTailBounds(999, 999999)                                                                   // | || [A.4] S3_01     ||
    if p != substrate.MaxPairsCap || c != substrate.MaxCharsCap {                                                    // | || [A.4] S3_02     ||
        t.Fatalf("[SEC 3] upper clamp expected (%d,%d), got (%d,%d)",                                                // | || [A.4] S3_03     ||
            substrate.MaxPairsCap, substrate.MaxCharsCap, p, c)                                                      // | || [A.4] S3_04     ||
    }                                                                                                                // | || [A.4] S3_05     ||
    p, c = substrate.ClampTailBounds(0, 5)                                                                           // | || [A.4] S3_06     ||
    if p != substrate.DefaultPairs || c != substrate.MinCharsFloor {                                                 // | || [A.4] S3_07     ||
        t.Fatalf("[SEC 3] lower clamp expected (%d,%d), got (%d,%d)",                                                // | || [A.4] S3_08     ||
            substrate.DefaultPairs, substrate.MinCharsFloor, p, c)                                                   // | || [A.4] S3_09     ||
    }                                                                                                                // | || [A.4] S3_10     ||
    brain := t.TempDir()                                                                                             // | || [A.4] S3_11     ||
    giantUTF8 := strings.Repeat("\xcf\x80", 72000)                                                                   // | || [A.4] S3_12     ||
    line := tailTestRow(0, "USER_INPUT", "2026-11-20T12:00:00Z", giantUTF8)                                          // | || [A.4] S3_13     ||
    path := common.WriteFakeTranscript(t, brain, "sess-huge", []string{line}, time.Now())                            // | || [A.4] S3_14     ||
    _, turns, err := substrate.ExtractTailTurns(path, 1, 80)                                                         // | || [A.4] S3_15     ||
    if err != nil || len(turns) != 1 {                                                                               // | || [A.4] S3_16     ||
        t.Fatalf("[SEC 3] huge JSONL line failed: %v", err)                                                          // | || [A.4] S3_17     ||
    }                                                                                                                // | || [A.4] S3_18     ||
    if !utf8.ValidString(turns[0].Snippet) ||                                                                        // | || [A.4] S3_19A    ||
        !strings.HasSuffix(turns[0].Snippet, "... [TRUNCATED]") {                                                    // | || [A.4] S3_19     ||
        t.Fatalf("[SEC 3] rune truncation invalid UTF-8 or missed marker: %q", turns[0].Snippet)                     // | || [A.4] S3_20     ||
    }                                                                                                                // | || [A.4] S3_21     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestTailUnit_Sec4_AgeFormattingPreflightAndReadiness checks FormatAge & tail readiness.                           // | || [A.4] DOC_S4A   ||
func TestTailUnit_Sec4_AgeFormattingPreflightAndReadiness(t *testing.T) {                                            // | || [A.4] FN_S4A    ||
    now := time.Now()                                                                                                // | || [A.4] S4A_01    ||
    if got := substrate.FormatAge(now.Add(-90*time.Minute), now); got != "1h 30m ago" {                              // | || [A.4] S4A_02    ||
        t.Fatalf("[SEC 4] FormatAge mismatch: %q", got)                                                              // | || [A.4] S4A_03    ||
    }                                                                                                                // | || [A.4] S4A_04    ||
    common.AssertCheckPass(t, substrate.PreflightTail(), "PreflightTail")                                            // | || [A.4] S4A_05    ||
    if !substrate.IsTailReady() {                                                                                    // | || [A.4] S4A_06    ||
        t.Fatalf("[SEC 4] IsTailReady returned false")                                                               // | || [A.4] S4A_07    ||
    }                                                                                                                // | || [A.4] S4A_08    ||
}                                                                                                                    // | || [A.4] S4A_END   ||
// TestTailUnit_Sec4_ExchangeStatsTelemetryAndMissingSession checks --stats & full fallback.                         // | || [A.4] DOC_S4B   ||
func TestTailUnit_Sec4_ExchangeStatsTelemetryAndMissingSession(t *testing.T) {                                       // | || [A.4] FN_S4B    ||
    brain := t.TempDir()                                                                                             // | || [A.4] S4B_01    ||
    now := time.Now()                                                                                                // | || [A.4] S4B_02    ||
    u1, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "content": "ping"})                  // | || [A.4] S4B_03    ||
    p1, _ := json.Marshal(map[string]any{                                                                            // | || [A.4] S4B_04    ||
        "step_index": 1, "type": "PLANNER_RESPONSE", "content": strings.Repeat("a", 200),                            // | || [A.4] S4B_05    ||
        "output_tokens": 60,                                                                                         // | || [A.4] S4B_06    ||
    })                                                                                                               // | || [A.4] S4B_07    ||
    emptyP, _ := json.Marshal(map[string]any{                                                                        // | || [A.4] S4B_08    ||
        "step_index": 2, "type": "PLANNER_RESPONSE", "content": "", "output_tokens": 999,                            // | || [A.4] S4B_09    ||
    })                                                                                                               // | || [A.4] S4B_10    ||
    u2, _ := json.Marshal(map[string]any{                                                                            // | || [A.4] S4B_11A   ||
        "step_index": 3, "type": "USER_INPUT", "content": "stride",                                                  // | || [A.4] S4B_11    ||
    })                                                                                                               // | || [A.4] S4B_11E   ||
    p2, _ := json.Marshal(map[string]any{                                                                            // | || [A.4] S4B_12    ||
        "step_index": 4, "type": "PLANNER_RESPONSE", "content": strings.Repeat("b", 4100),                           // | || [A.4] S4B_13    ||
        "output_tokens": 900,                                                                                        // | || [A.4] S4B_14    ||
    })                                                                                                               // | || [A.4] S4B_15    ||
    u3, _ := json.Marshal(map[string]any{"step_index": 5, "type": "USER_INPUT", "content": "deep"})                  // | || [A.4] S4B_16    ||
    p3, _ := json.Marshal(map[string]any{                                                                            // | || [A.4] S4B_17    ||
        "step_index": 6, "type": "PLANNER_RESPONSE", "content": strings.Repeat("c", 5000),                           // | || [A.4] S4B_18    ||
        "output_tokens": 1400,                                                                                       // | || [A.4] S4B_19    ||
    })                                                                                                               // | || [A.4] S4B_20    ||
    sRows := []string{                                                                                               // | || [A.4] S4B_21A   ||
        string(u1), string(p1), string(emptyP), string(u2), string(p2), string(u3), string(p3),                      // | || [A.4] S4B_21    ||
    }                                                                                                                // | || [A.4] S4B_21E   ||
    common.WriteFakeTranscript(t, brain, "sess-stats", sRows, now)                                                   // | || [A.4] S4B_22    ||
    var statsBuf bytes.Buffer                                                                                        // | || [A.4] S4B_23    ||
    stOpts := substrate.TailOptions{BrainDir: brain, SessionID: "sess-stats", StatsOnly: true}                       // | || [A.4] S4B_24    ||
    if err := substrate.RunTail(stOpts, &statsBuf); err != nil {                                                     // | || [A.4] S4B_25    ||
        t.Fatalf("[SEC 4] RunTail --stats failed: %v", err)                                                          // | || [A.4] S4B_26    ||
    }                                                                                                                // | || [A.4] S4B_27    ||
    out := statsBuf.String()                                                                                         // | || [A.4] S4B_28    ||
    wants := []string{                                                                                               // | || [A.4] S4B_29    ||
        "SESSION_ID: sess-stats", "SOURCE_LOG: transcript.jsonl (truncated_replies=0)",                              // | || [A.4] S4B_30    ||
        "TOTAL_STEPS: 7 | USER_TURNS: 3 | REPLY_TURNS: 3",                                                           // | || [A.4] S4B_31    ||
        "REPLY_RUNES: min=200 max=5000 avg=3100 | TOTAL_OUT_TOKENS: 2360",                                           // | || [A.4] S4B_32    ||
        "TIERS: ping(.)=1 stride(. .)=1 synthesis(. . .)=1",                                                         // | || [A.4] S4B_33    ||
        "SESSION_WEIGHT: compact=", "| checkpoints=0 | steps_per_turn=2.3 | band=LIGHT",                             // | || [A.4] S4B_34    ||
    }                                                                                                                // | || [A.4] S4B_35    ||
    for _, want := range wants {                                                                                     // | || [A.4] S4B_36    ||
        if !strings.Contains(out, want) {                                                                            // | || [A.4] S4B_37    ||
            t.Fatalf("[SEC 4] expected %q in stats output:\n%s", want, out)                                          // | || [A.4] S4B_38    ||
        }                                                                                                            // | || [A.4] S4B_39    ||
    }                                                                                                                // | || [A.4] S4B_40    ||
    tCU, _ := json.Marshal(map[string]any{                                                                           // | || [A.4] S4B_41A   ||
        "step_index": 0, "type": "USER_INPUT", "content": "synth",                                                   // | || [A.4] S4B_41    ||
    })                                                                                                               // | || [A.4] S4B_41E   ||
    tCP, _ := json.Marshal(map[string]any{                                                                           // | || [A.4] S4B_42    ||
        "step_index": 1, "type": "PLANNER_RESPONSE", "content": strings.Repeat("x", 4096),                           // | || [A.4] S4B_43    ||
        "truncated_fields": []string{"content"}, "output_tokens": 4200,                                              // | || [A.4] S4B_44    ||
    })                                                                                                               // | || [A.4] S4B_45    ||
    tFP, _ := json.Marshal(map[string]any{                                                                           // | || [A.4] S4B_46    ||
        "step_index": 1, "type": "PLANNER_RESPONSE", "content": strings.Repeat("y", 6500),                           // | || [A.4] S4B_47    ||
        "output_tokens": 4200,                                                                                       // | || [A.4] S4B_48    ||
    })                                                                                                               // | || [A.4] S4B_49    ||
    cPath := common.WriteFakeTranscript(t, brain, "sess-full",                                                       // | || [A.4] S4B_50A   ||
        []string{string(tCU), string(tCP)}, now)                                                                     // | || [A.4] S4B_50    ||
    fullP := filepath.Join(filepath.Dir(cPath), "transcript_full.jsonl")                                             // | || [A.4] S4B_51    ||
    if err := os.WriteFile(fullP, []byte(string(tCU)+"\n"+string(tFP)+"\n"), 0o644); err != nil {                    // | || [A.4] S4B_52    ||
        t.Fatalf("[SEC 4] write transcript_full.jsonl failed: %v", err)                                              // | || [A.4] S4B_53    ||
    }                                                                                                                // | || [A.4] S4B_54    ||
    var fullBuf bytes.Buffer                                                                                         // | || [A.4] S4B_55    ||
    fOpts := substrate.TailOptions{BrainDir: brain, SessionID: "sess-full", StatsOnly: true}                         // | || [A.4] S4B_56    ||
    if err := substrate.RunTail(fOpts, &fullBuf); err != nil {                                                       // | || [A.4] S4B_57    ||
        t.Fatalf("[SEC 4] RunTail --stats sess-full failed: %v", err)                                                // | || [A.4] S4B_58    ||
    }                                                                                                                // | || [A.4] S4B_59    ||
    fWants := []string{                                                                                              // | || [A.4] S4B_60    ||
        "SESSION_ID: sess-full", "SOURCE_LOG: transcript_full.jsonl (truncated_replies=0)",                          // | || [A.4] S4B_61    ||
        "REPLY_RUNES: min=6500 max=6500 avg=6500 | TOTAL_OUT_TOKENS: 4200",                                          // | || [A.4] S4B_62    ||
        "TIERS: ping(.)=0 stride(. .)=0 synthesis(. . .)=1",                                                         // | || [A.4] S4B_63    ||
    }                                                                                                                // | || [A.4] S4B_64    ||
    for _, want := range fWants {                                                                                    // | || [A.4] S4B_65    ||
        if !strings.Contains(fullBuf.String(), want) {                                                               // | || [A.4] S4B_66    ||
            t.Fatalf("[SEC 4] expected %q in full stats output:\n%s", want, fullBuf.String())                        // | || [A.4] S4B_67    ||
        }                                                                                                            // | || [A.4] S4B_68    ||
    }                                                                                                                // | || [A.4] S4B_69    ||
    trRows := []string{string(tCU), string(tCP)}                                                                     // | || [A.4] S4B_70A   ||
    common.WriteFakeTranscript(t, brain, "sess-trunc", trRows, now)                                                  // | || [A.4] S4B_70    ||
    var truncBuf bytes.Buffer                                                                                        // | || [A.4] S4B_71    ||
    trOpts := substrate.TailOptions{BrainDir: brain, SessionID: "sess-trunc", StatsOnly: true}                       // | || [A.4] S4B_72    ||
    if err := substrate.RunTail(trOpts, &truncBuf); err != nil {                                                     // | || [A.4] S4B_73    ||
        t.Fatalf("[SEC 4] RunTail --stats sess-trunc failed: %v", err)                                               // | || [A.4] S4B_74    ||
    }                                                                                                                // | || [A.4] S4B_75    ||
    wantLog := "SOURCE_LOG: transcript.jsonl (truncated_replies=1)"                                                  // | || [A.4] S4B_76A   ||
    if !strings.Contains(truncBuf.String(), wantLog) {                                                               // | || [A.4] S4B_76    ||
        t.Fatalf("[SEC 4] expected truncated_replies=1 on fallback:\n%s", truncBuf.String())                         // | || [A.4] S4B_77    ||
    }                                                                                                                // | || [A.4] S4B_78    ||
    var missBuf bytes.Buffer                                                                                         // | || [A.4] S4B_79    ||
    mOpts := substrate.TailOptions{BrainDir: brain, SessionID: "sess-missing", StatsOnly: true}                      // | || [A.4] S4B_80    ||
    if err := substrate.RunTail(mOpts, &missBuf); err != nil {                                                       // | || [A.4] S4B_81    ||
        t.Fatalf("[SEC 4] missing explicit session errored: %v", err)                                                // | || [A.4] S4B_82    ||
    }                                                                                                                // | || [A.4] S4B_83    ||
    if strings.TrimSpace(missBuf.String()) != "NO_PRIOR_TRANSCRIPT_FOUND" {                                          // | || [A.4] S4B_84    ||
        t.Fatalf("[SEC 4] expected NO_PRIOR_TRANSCRIPT_FOUND, got %q", missBuf.String())                             // | || [A.4] S4B_85    ||
    }                                                                                                                // | || [A.4] S4B_86    ||
}                                                                                                                    // | || [A.4] S4B_END   ||
// TestTailUnit_Sec4_SessionWeightBandsCheckpointsAndListFull checks session weight bands.                           // | || [A.4] DOC_S4C   ||
func TestTailUnit_Sec4_SessionWeightBandsCheckpointsAndListFull(t *testing.T) {                                      // | || [A.4] FN_S4C    ||
    cases := []struct {                                                                                              // | || [A.4] S4C_01    ||
        name        string                                                                                           // | || [A.4] S4C_02    ||
        compact     int64                                                                                            // | || [A.4] S4C_03    ||
        full        int64                                                                                            // | || [A.4] S4C_04    ||
        checkpoints int                                                                                              // | || [A.4] S4C_05    ||
        want        string                                                                                           // | || [A.4] S4C_06    ||
    }{                                                                                                               // | || [A.4] S4C_07    ||
        {"light", 1024, 2048, 0, substrate.WeightBandLight},                                                         // | || [A.4] S4C_08    ||
        {"sweet_compact", 3500 * 1024, 0, 0, substrate.WeightBandSweetSpot},                                         // | || [A.4] S4C_09    ||
        {"sweet_full", 1024, 7 * 1024 * 1024, 0, substrate.WeightBandSweetSpot},                                     // | || [A.4] S4C_10    ||
        {"sweet_ckpts", 1024, 0, 4, substrate.WeightBandSweetSpot},                                                  // | || [A.4] S4C_11    ||
        {"hop_compact", 9500 * 1024, 0, 0, substrate.WeightBandHopReady},                                            // | || [A.4] S4C_12    ||
        {"hop_full", 1024, 21 * 1024 * 1024, 0, substrate.WeightBandHopReady},                                       // | || [A.4] S4C_13    ||
        {"hop_ckpts", 1024, 0, 15, substrate.WeightBandHopReady},                                                    // | || [A.4] S4C_14    ||
        {"crucible_compact", 12 * 1024 * 1024, 0, 0, substrate.WeightBandCrucibleHeavy},                             // | || [A.4] S4C_15    ||
        {"crucible_full", 1024, 28 * 1024 * 1024, 0, substrate.WeightBandCrucibleHeavy},                             // | || [A.4] S4C_16    ||
        {"crucible_ckpts", 1024, 0, 20, substrate.WeightBandCrucibleHeavy},                                          // | || [A.4] S4C_17    ||
    }                                                                                                                // | || [A.4] S4C_18    ||
    for _, tc := range cases {                                                                                       // | || [A.4] S4C_19    ||
        if got := substrate.ClassifySessionWeight(tc.compact, tc.full, tc.checkpoints);                              // | || [A.4] S4C_20A   ||
            got != tc.want {                                                                                         // | || [A.4] S4C_20    ||
            t.Fatalf("[SEC 4] ClassifySessionWeight(%s) = %q, want %q", tc.name, got, tc.want)                       // | || [A.4] S4C_21    ||
        }                                                                                                            // | || [A.4] S4C_22    ||
    }                                                                                                                // | || [A.4] S4C_23    ||
    brain := t.TempDir()                                                                                             // | || [A.4] S4C_24    ||
    now := time.Now()                                                                                                // | || [A.4] S4C_25    ||
    u1, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "content": "start"})                 // | || [A.4] S4C_26    ||
    ckpt, _ := json.Marshal(map[string]any{                                                                          // | || [A.4] S4C_27A   ||
        "step_index": 1, "type": "CHECKPOINT", "content": "compacted",                                               // | || [A.4] S4C_27    ||
    })                                                                                                               // | || [A.4] S4C_27E   ||
    p1, _ := json.Marshal(map[string]any{                                                                            // | || [A.4] S4C_28    ||
        "step_index": 2, "type": "PLANNER_RESPONSE", "content": "done", "output_tokens": 42,                         // | || [A.4] S4C_29    ||
    })                                                                                                               // | || [A.4] S4C_30    ||
    cRows := []string{string(u1), string(ckpt), string(p1)}                                                          // | || [A.4] S4C_31    ||
    cPath := common.WriteFakeTranscript(t, brain, "sess-ckpt", cRows, now)                                           // | || [A.4] S4C_32    ||
    fullP := filepath.Join(filepath.Dir(cPath), "transcript_full.jsonl")                                             // | || [A.4] S4C_33    ||
    fullBody := []byte(string(u1) + "\n" + string(ckpt) + "\n" + string(p1) + "\n")                                  // | || [A.4] S4C_34    ||
    if err := os.WriteFile(fullP, fullBody, 0o644); err != nil {                                                     // | || [A.4] S4C_35    ||
        t.Fatalf("[SEC 4] write sibling transcript_full.jsonl failed: %v", err)                                      // | || [A.4] S4C_36    ||
    }                                                                                                                // | || [A.4] S4C_37    ||
    var listBuf bytes.Buffer                                                                                         // | || [A.4] S4C_38    ||
    loOpts := substrate.TailOptions{BrainDir: brain, ListOnly: true}                                                 // | || [A.4] S4C_39A   ||
    if err := substrate.RunTail(loOpts, &listBuf); err != nil {                                                      // | || [A.4] S4C_39    ||
        t.Fatalf("[SEC 4] --list-only failed: %v", err)                                                              // | || [A.4] S4C_40    ||
    }                                                                                                                // | || [A.4] S4C_41    ||
    listOut := listBuf.String()                                                                                      // | || [A.4] S4C_42    ||
    if !strings.Contains(listOut, "(full ") || !strings.Contains(listOut, "| LIGHT | sess-ckpt") {                   // | || [A.4] S4C_43    ||
        t.Fatalf("[SEC 4] expected full bytes and weight band in --list-only:\n%s", listOut)                         // | || [A.4] S4C_44    ||
    }                                                                                                                // | || [A.4] S4C_45    ||
    var statsBuf bytes.Buffer                                                                                        // | || [A.4] S4C_46    ||
    stOpts := substrate.TailOptions{BrainDir: brain, SessionID: "sess-ckpt", StatsOnly: true}                        // | || [A.4] S4C_47    ||
    if err := substrate.RunTail(stOpts, &statsBuf); err != nil {                                                     // | || [A.4] S4C_48    ||
        t.Fatalf("[SEC 4] --stats failed: %v", err)                                                                  // | || [A.4] S4C_49    ||
    }                                                                                                                // | || [A.4] S4C_50    ||
    statsOut := statsBuf.String()                                                                                    // | || [A.4] S4C_51    ||
    sWants := []string{                                                                                              // | || [A.4] S4C_52A   ||
        "SESSION_WEIGHT: compact=", " full=",                                                                        // | || [A.4] S4C_52B   ||
        "| checkpoints=1 | steps_per_turn=3.0 | band=LIGHT",                                                         // | || [A.4] S4C_52    ||
    }                                                                                                                // | || [A.4] S4C_52E   ||
    for _, want := range sWants {                                                                                    // | || [A.4] S4C_53    ||
        if !strings.Contains(statsOut, want) {                                                                       // | || [A.4] S4C_54    ||
            t.Fatalf("[SEC 4] expected %q in checkpoint stats output:\n%s", want, statsOut)                          // | || [A.4] S4C_55    ||
        }                                                                                                            // | || [A.4] S4C_56    ||
    }                                                                                                                // | || [A.4] S4C_57    ||
}                                                                                                                    // | || [A.4] S4C_END   ||
// TestTailUnit_Sec4_DualBrainIDEAndCLIDiscoveryAndResolve verifies IDE + CLI transcript merge.                      // | || [A.4] DOC_S4D   ||
func TestTailUnit_Sec4_DualBrainIDEAndCLIDiscoveryAndResolve(t *testing.T) {                                         // | || [A.4] FN_S4D    ||
    ideBrain := t.TempDir()                                                                                          // | || [A.4] S4D_01    ||
    cliBrain := t.TempDir()                                                                                          // | || [A.4] S4D_02    ||
    now := time.Now()                                                                                                // | || [A.4] S4D_03    ||
    ideU := tailTestRow(0, "USER_INPUT", "2026-12-01T10:00:00Z", "ide prompt")                                       // | || [A.4] S4D_04    ||
    ideA, _ := json.Marshal(map[string]any{                                                                          // | || [A.4] S4D_05    ||
        "step_index": 1, "type": "PLANNER_RESPONSE", "created_at": "2026-12-01T10:00:05Z",                           // | || [A.4] S4D_06    ||
        "content": "ide reply", "output_tokens": 120,                                                                // | || [A.4] S4D_07    ||
    })                                                                                                               // | || [A.4] S4D_08    ||
    cliU := tailTestRow(0, "USER_INPUT", "2026-12-01T14:00:00Z", "cli prompt")                                       // | || [A.4] S4D_09    ||
    cliA, _ := json.Marshal(map[string]any{                                                                          // | || [A.4] S4D_10    ||
        "step_index": 1, "type": "PLANNER_RESPONSE", "created_at": "2026-12-01T14:00:05Z",                           // | || [A.4] S4D_11    ||
        "content": "cli reply", "output_tokens": 240,                                                                // | || [A.4] S4D_12    ||
    })                                                                                                               // | || [A.4] S4D_13    ||
    ideRows := []string{ideU, string(ideA)}                                                                          // | || [A.4] S4D_14A   ||
    cliRows := []string{cliU, string(cliA)}                                                                          // | || [A.4] S4D_15A   ||
    common.WriteFakeTranscript(t, ideBrain, "ide-sess", ideRows, now.Add(-2*time.Hour))                              // | || [A.4] S4D_14    ||
    common.WriteFakeTranscript(t, cliBrain, "cli-sess", cliRows, now.Add(-10*time.Minute))                           // | || [A.4] S4D_15    ||
    common.WriteFakeTranscript(t, ideBrain, "cur-ide", []string{ideU}, now)                                          // | || [A.4] S4D_16    ||
    var listBuf bytes.Buffer                                                                                         // | || [A.4] S4D_17    ||
    lOpts := substrate.TailOptions{                                                                                  // | || [A.4] S4D_18    ||
        BrainDir: ideBrain, CLIBrainDir: cliBrain, ExcludeID: "cur-ide", ListOnly: true,                             // | || [A.4] S4D_19    ||
    }                                                                                                                // | || [A.4] S4D_20    ||
    if err := substrate.RunTail(lOpts, &listBuf); err != nil {                                                       // | || [A.4] S4D_21    ||
        t.Fatalf("[SEC 4] dual-brain --list-only failed: %v", err)                                                   // | || [A.4] S4D_22    ||
    }                                                                                                                // | || [A.4] S4D_23    ||
    listOut := listBuf.String()                                                                                      // | || [A.4] S4D_24    ||
    idxCLI := strings.Index(listOut, "[CLI]")                                                                        // | || [A.4] S4D_25    ||
    idxIDE := strings.Index(listOut, "[IDE]")                                                                        // | || [A.4] S4D_26    ||
    if idxCLI == -1 || idxIDE == -1 || idxCLI > idxIDE || strings.Contains(listOut, "cur-ide") {                     // | || [A.4] S4D_27    ||
        t.Fatalf("[SEC 4] unexpected dual-brain ordering/tags:\n%s", listOut)                                        // | || [A.4] S4D_28    ||
    }                                                                                                                // | || [A.4] S4D_29    ||
    var tailBuf bytes.Buffer                                                                                         // | || [A.4] S4D_30    ||
    tOpts := substrate.TailOptions{                                                                                  // | || [A.4] S4D_31    ||
        BrainDir: ideBrain, CLIBrainDir: cliBrain, ExcludeID: "cur-ide", Pairs: 1,                                   // | || [A.4] S4D_32    ||
    }                                                                                                                // | || [A.4] S4D_33    ||
    if err := substrate.RunTail(tOpts, &tailBuf); err != nil {                                                       // | || [A.4] S4D_34    ||
        t.Fatalf("[SEC 4] dual-brain tail failed: %v", err)                                                          // | || [A.4] S4D_35    ||
    }                                                                                                                // | || [A.4] S4D_36    ||
    if !strings.Contains(tailBuf.String(), "SESSION_ID: cli-sess") ||                                                // | || [A.4] S4D_37    ||
        !strings.Contains(tailBuf.String(), "SURFACE: CLI") {                                                        // | || [A.4] S4D_38    ||
        t.Fatalf("[SEC 4] expected CLI session tail excerpt:\n%s", tailBuf.String())                                 // | || [A.4] S4D_39    ||
    }                                                                                                                // | || [A.4] S4D_40    ||
    sMap := map[string]string{"cli-sess": "SURFACE: CLI", "ide-sess": "SURFACE: IDE"}                                // | || [A.4] S4D_41    ||
    for sid, wantSurface := range sMap {                                                                             // | || [A.4] S4D_42    ||
        var statsBuf bytes.Buffer                                                                                    // | || [A.4] S4D_43    ||
        sOpts := substrate.TailOptions{                                                                              // | || [A.4] S4D_44    ||
            BrainDir: ideBrain, CLIBrainDir: cliBrain, SessionID: sid, StatsOnly: true,                              // | || [A.4] S4D_45    ||
        }                                                                                                            // | || [A.4] S4D_46    ||
        if err := substrate.RunTail(sOpts, &statsBuf); err != nil {                                                  // | || [A.4] S4D_47    ||
            t.Fatalf("[SEC 4] dual-brain stats %s failed: %v", sid, err)                                             // | || [A.4] S4D_48    ||
        }                                                                                                            // | || [A.4] S4D_49    ||
        if !strings.Contains(statsBuf.String(), wantSurface) {                                                       // | || [A.4] S4D_50    ||
            t.Fatalf("[SEC 4] expected %q for %s:\n%s", wantSurface, sid, statsBuf.String())                         // | || [A.4] S4D_51    ||
        }                                                                                                            // | || [A.4] S4D_52    ||
    }                                                                                                                // | || [A.4] S4D_53    ||
}                                                                                                                    // | || [A.4] S4D_END   ||
// TestTailUnit_Sec4_StepsSummaryBoundedAndCLIDispatch checks --steps --limit bounded tailing.                       // | || [A.4] DOC_S4E   ||
func TestTailUnit_Sec4_StepsSummaryBoundedAndCLIDispatch(t *testing.T) {                                             // | || [A.4] FN_S4E    ||
    brain := t.TempDir()                                                                                             // | || [A.4] S4E_01    ||
    now := time.Now()                                                                                                // | || [A.4] S4E_02    ||
    s0 := tailTestRow(0, "USER_INPUT", "2026-12-12T01:00:00Z", "start task")                                         // | || [A.4] S4E_03    ||
    s1 := tailTestRow(1, "TOOL_CALL", "2026-12-12T01:00:01Z", "read_file alpha")                                     // | || [A.4] S4E_04    ||
    s2 := tailTestRow(2, "PLANNER_RESPONSE", "2026-12-12T01:00:02Z", "all done")                                     // | || [A.4] S4E_05    ||
    common.WriteFakeTranscript(t, brain, "subagent-1", []string{s0, s1, s2}, now)                                    // | || [A.4] S4E_06    ||
    var out, errBuf bytes.Buffer                                                                                     // | || [A.4] S4E_07    ||
    args := []string{                                                                                                // | || [A.4] S4E_08A   ||
        "tail", "--brain-dir", brain, "--session", "subagent-1", "--steps", "--limit", "2",                          // | || [A.4] S4E_08    ||
    }                                                                                                                // | || [A.4] S4E_08E   ||
    code := substrate.RunCLI(args, &out, &errBuf)                                                                    // | || [A.4] S4E_09    ||
    if code != substrate.ExitOK {                                                                                    // | || [A.4] S4E_10    ||
        t.Fatalf("[SEC 4] tail --steps failed code=%d err=%s", code, errBuf.String())                                // | || [A.4] S4E_11    ||
    }                                                                                                                // | || [A.4] S4E_12    ||
    txt := out.String()                                                                                              // | || [A.4] S4E_13    ||
    wants := []string{                                                                                               // | || [A.4] S4E_14    ||
        "=== TRANSCRIPT STEPS TAIL ===", "SESSION_ID: subagent-1",                                                   // | || [A.4] S4E_15    ||
        "TOTAL_STEPS: 3 | SHOWN: 2", "TOOL_CALL", "read_file alpha", "all done",                                     // | || [A.4] S4E_16    ||
    }                                                                                                                // | || [A.4] S4E_17    ||
    for _, want := range wants {                                                                                     // | || [A.4] S4E_18    ||
        if !strings.Contains(txt, want) {                                                                            // | || [A.4] S4E_19    ||
            t.Fatalf("[SEC 4] missing %q in tail --steps output:\n%s", want, txt)                                    // | || [A.4] S4E_20    ||
        }                                                                                                            // | || [A.4] S4E_21    ||
    }                                                                                                                // | || [A.4] S4E_22    ||
    if strings.Contains(txt, "start task") {                                                                         // | || [A.4] S4E_23    ||
        t.Fatalf("[SEC 4] expected --limit 2 to drop step 0, got:\n%s", txt)                                         // | || [A.4] S4E_24    ||
    }                                                                                                                // | || [A.4] S4E_25    ||
}                                                                                                                    // | || [A.4] S4E_END   ||
// TestTailUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                           // | || [A.4] DOC_B4    ||
func TestTailUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                           // | || [A.4] FN_B4     ||
    if !IsTailTestReady() {                                                                                          // | || [A.4] B4_RDY    ||
        t.Fatal("IsTailTestReady returned false")                                                                    // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: >64KB JSONL streaming, UTF-8 rune truncation & caps verified.",                                      // | || [A.4] B4_LG1    ||
        tailUnitSuiteName)                                                                                           // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `TailTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.           | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildTailTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildTailTestProofSheet synthesizes a 16-byte TailTestProofSheet once (1x) across Sec 1..4.                       // | || [A.5] DOC_PS1   ||
func BuildTailTestProofSheet(capVal uint32) TailTestProofSheet {                                                     // | || [A.5] FN_PS     ||
    s1 := int8(TailTestStatusRollback)                                                                               // | || [A.5] PS_S1A    ||
    if VerifyTailTestCalipers() {                                                                                    // | || [A.5] PS_S1B    ||
        s1 = int8(TailTestStatusProceed)                                                                             // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(TailTestStatusRollback)                                                                               // | || [A.5] PS_S2A    ||
    if PreflightTailTest() == nil {                                                                                  // | || [A.5] PS_S2B    ||
        s2 = int8(TailTestStatusProceed)                                                                             // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(TailTestTriadGate(capVal))                                                                            // | || [A.5] PS_S3     ||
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
    if s3 >= int8(TailTestStatusAwait) {                                                                             // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(TailTestStatusRollback)                                                                         // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(TailTestStatusProceed)                                                                       // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(TailTestStatusHalt) {                                                                       // | || [A.5] PS_VLD    ||
        validity = int8(TailTestStatusHalt)                                                                          // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(TailTestStatusRollback)                                                                        // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(TailTestStatusProceed)                                                                      // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(TailTestStatusAwait) {                                                           // | || [A.5] PS_SDD    ||
        soundness = int8(TailTestStatusAwait)                                                                        // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := TailTestErrFault                                                                                          // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(TailTestStatusAwait) {                                                                  // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = TailTestErrOk                                                                                          // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(TailTestStatusHalt) {                                                                       // | || [A.5] PS_HLT    ||
        esc = TailTestErrTripwire                                                                                    // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return TailTestProofSheet{                                                                                       // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms prior-session transcript tailing stays token-bounded and never crashes.       : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightTailTest`, `TailTestTriadGate`, `DAR_MAP`, and `9`     : || [A.6] INTERMED  ||
// ||   :   `TestTailUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).                : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving >64KB JSONL streaming, : || [A.6] ENGINE    ||
// ||   :   UTF-8 rune truncation & dual-brain stats with 16B `TailTestProofSheet` baton sealing under `-race`.         : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=9 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING         | [Z:+1] CLOSE   || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS               || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 T4 PORT ]--+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildTailTestFlightCard`, `ExecuteTailTestProbe`, Ready check.  | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `TailTestModuleID`, `TailTestSealed` & Block 4 A.5 proof ref.    | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitTailTest`, `CommitTailTest` & `@closing_contract`.     | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildTailTestProofSheet` once (1x), stamps `TailTestFlightCard` & readiness.          | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite probe commits until Block 4 clears `>= TailTestStatusAwait`.    | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildTailTestFlightCard`, `ExecuteTailTestProbe`, `IsTailTestReady` & `TailTestStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildTailTestFlightCard populates a TailTestFlightCard once (1x) from Block 4 A.5 Proof Sheet.                    // | || [C.1] DOC_FC    ||
func BuildTailTestFlightCard(capVal uint32) TailTestFlightCard {                                                     // | || [C.1] FN_FC     ||
    ps := BuildTailTestProofSheet(capVal)                                                                            // | || [C.1] FC_GATE   ||
    card := TailTestFlightCard{                                                                                      // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteTailTestProbe gates tail suite runs once (1x) through Block 4 A.5 Proof Sheet.                             // | || [C.1] DOC_EX    ||
func ExecuteTailTestProbe(capVal uint32) (TailTestStatus, error) {                                                   // | || [C.1] FN_EX     ||
    ps := BuildTailTestProofSheet(capVal)                                                                            // | || [C.1] EX_GATE   ||
    st := TailTestStatus(ps.T4Verdict)                                                                               // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrTailTestPrecondition                                                                           // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsTailTestReady returns true when BuildTailTestProofSheet(TailTestIdealCap) earns a baton.                        // | || [C.1] DOC_RDY   ||
func IsTailTestReady() bool {                                                                                        // | || [C.1] FN_RDY    ||
    return BuildTailTestProofSheet(TailTestIdealCap).EarnedBaton != 0                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// TailTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                          // | || [C.1] DOC_STS   ||
func TailTestStatusLabel() string {                                                                                  // | || [C.1] FN_STS    ||
    if IsTailTestReady() {                                                                                           // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact tail-suite verdicts without silent masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 9 JSONL tail, rune-cap & dual-brain checks pass cleanly under `go test -race` ) | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of transcript tailer test execution )               | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( UTF-8 corruption or weight-band drift stops promotion cleanly )                     | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready `tail.go` locks suite closed safely )                    | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectTailTestRailLabel projects a TailTestFlightCard onto its Double-Rail posture label.                        // | || [C.2] DOC_PRL   ||
func ProjectTailTestRailLabel(card TailTestFlightCard) string {                                                      // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(TailTestStatusHalt) {                                              // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(TailTestStatusRollback) {                                                                // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(TailTestStatusAwait) {                                                                   // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectTailTestTryte5 projects a TailTestFlightCard onto its Track 0 Tryte5 sentinel octet.                       // | || [C.2] DOC_PT5   ||
func ProjectTailTestTryte5(card TailTestFlightCard) uint8 {                                                          // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(TailTestStatusHalt) {                                              // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(TailTestStatusRollback) {                                                                // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(TailTestStatusAwait) {                                                                   // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `TailTestModuleID` matching Block 1 `@id` and `TailTestSealed` earned joint baton.        | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// TailTestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                            // | || [C.3] DOC_ID    ||
const TailTestModuleID string = "test.unit.substrate.tail"                                                           // | || [C.3] SEAL_ID   ||
// TailTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                          // | || [C.3] DOC_SLD   ||
const TailTestSealed uint32 = 1                                                                                    // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitTailTest` / `CommitTailTest` and declares `@closing_contract`.    | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitTailTest` checks POD pins in O(1); `CommitTailTest` returns `(TailTestFlightCard, err)`.  | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitTailTest returns true strictly when card satisfies Commit Law invariants cleanly.                        // | || [C.4] DOC_CAN   ||
func CanCommitTailTest(card TailTestFlightCard) bool {                                                               // | || [C.4] FN_CAN    ||
    return TailTestSealed == 1 && TailTestModuleID != "" &&                                                          // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(TailTestStatusAwait) && card.Reserved == 0                       // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitTailTest verifies CanCommitTailTest before returning the verified TailTestFlightCard.                       // | || [C.4] DOC_CMT   ||
func CommitTailTest(card TailTestFlightCard) (TailTestFlightCard, error) {                                           // | || [C.4] FN_CMT    ||
    if !CanCommitTailTest(card) {                                                                                    // | || [C.4] CMT_CHK   ||
        return TailTestFlightCard{}, ErrTailTestPrecondition                                                         // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms prior-session tailing stays token-safe, UTF-8 clean, and resilient.           : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_unit_test`.      : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `TailTestModuleID`, `TailTestSealed`, `TailTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.            : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 9 `-race` tail checks & preflight clear; FlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches UTF-8 or stats drift.      : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready `tail.go` locks test suite closed safely.       : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Joshua 22:10 (open:WEB) [C26.119[000-+]]                                                 : || [C.5] THIRD_REF ||
// ||   :   "When they came to the region about the Jordan, that is in the land of Canaan, the children of Reuben and   : || [C.5] THIRD_TXT ||
// ||   :   the children of Gad and the half-tribe of Manasseh built there an altar by the Jordan, a great altar to     : || [C.5] THIRD_TX2 ||
// ||   :   look on."                                                                                                   : || [C.5] THIRD_TX3 ||
// ||   :   Triadic origin: [C118.149[0+00+]] + [C126.65[-+0-+]] -> [C26.119[000-+]] (ALGO-02 V2 open:WEB)              : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
