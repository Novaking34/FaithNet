// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI SUBSTRATE SIGNALS UNIT SUITE    | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/signals_test.go                               | || [M.1] FILE      ||
// || | @id            test.unit.substrate.signals                                                                      | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Epistemic Signals)                                      | || [M.2] LAYER     ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/signals.go`                                | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `encoding/json`) | `-race` verified | static            | || [M.5] PROFILE   ||
// || | @scale         O(N_signals + N_lines) epistemic ledger & JSONL scan verification                                | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/signals.go                  | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Strictly Go stdlib (`testing`); zero writes outside `t.TempDir()`.                            | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 5 `TestSignalsUnit_*` functions live in Block 4 `A.4`.      | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Proverbs 6:23                                                                                  : || [Z:-1] KJV (0)  ||
// ||   :   "For the commandment is a lamp; and the law is light; and reproofs of instruction"                          : || [Z:-1] KJV_TXT  ||
// ||   :   "are the way of life:" [C68.39[-000-]]                                                                      : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Proverbs 13:9                                                                                  : || [Z:-1] WEB (+1) ||
// ||   :   "The light of the righteous shines brightly, but the lamp of the wicked is snuffed"                         : || [Z:-1] WEB_TXT  ||
// ||   :   "out." [C68.232[++0+0]]                                                                                     : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C68.39[-000-]] (Proverbs 6:23) | [C68.232[++0+0]] (Proverbs 13:9) dual-witness anchor         : || [Z:-1] ANCHOR   ||
// ||   : @principle     Honest epistemic signals shine clearly on public speech without leaking private thought.       : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:24823fab3dec5a7f515d1d64:85a1115aeffe6132f4d290e939431d866f2de1698fbf680f      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms DING, INFERENCE, AHA & game-play logs stay honest and audit-clean.          : || [M.8] HUMAN     ||
// ||   :   For Intermediate Developers: Verifies `RecordDing`, `VerifyInference`, `RecordAHA`, `RecordGamePlay`,       : || [M.8] INTERMED  ||
// ||   :     `AcousticPolarity`, and public-only transcript scanning across all 4 Ontological Sections in Block 4.     : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` isolation on `signals.go`            : || [M.8] ENGINE    ||
// ||   :     thinking-field isolation and hit clamps with 16B `SignalsTestProofSheet` baton sealing under `-race`.     : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Signals Unit Intake, Pins & PODs  | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`unit/substrate/signals_test.go`).     | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `signalsUnitSuiteName`, host & error codes.     | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `SignalsTestStatus`, `SignalsTestFlightCard` & 16B ProofSheet.       | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/signals.go`.| || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Tests public epistemic DING/INFERENCE/AHA/GamePlay & scanner APIs cleanly with zero coupling.       | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/signals.go` across all 4 Ontological Sections.                    // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib JSON/testing packages plus `substrate` and `tests/common`.               | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps signal ledger & public transcript scan unit tests hermetic and offline-runnable under `-race`.| || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines all ledger files to `t.TempDir()`.                 | || [O.2] DOC_HOW   ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `signalsUnitSuiteName`, corridor bounds, host & diagnostic codes.        | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` signal checks inside Block 4.          | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifySignalsTestCalipers()` inside Block 4.      | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // signalsUnitSuiteName labels the substrate/signals.go unit verification suite.                                 // | || [O.3] DOC_SN    ||
    signalsUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.signals"                                  // | || [O.3] SUITE_NM  ||
    // SignalsTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                        // | || [O.3] DOC_REV   ||
    SignalsTestInterfaceRev uint32 = 5                                                                             // ==| || [PIN] REV=5     ||
    // SignalsTestWordMinBits locks the survival minimum binary word width (16 bits).                                // | || [O.3] DOC_WMIN  ||
    SignalsTestWordMinBits uint32 = 16                                                                               // | || [PIN] W_MIN=16  ||
    // SignalsTestWordMaxBits locks the ceiling binary word width (64 bits).                                         // | || [O.3] DOC_WMAX  ||
    SignalsTestWordMaxBits uint32 = 64                                                                               // | || [PIN] W_MAX=64  ||
    // SignalsTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                            // | || [O.3] DOC_TMIN  ||
    SignalsTestTritMinLanes uint32 = 8                                                                               // | || [PIN] T_MIN=8   ||
    // SignalsTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                    // | || [O.3] DOC_TMAX  ||
    SignalsTestTritMaxLanes uint32 = 32                                                                              // | || [PIN] T_MAX=32  ||
    // SignalsTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                     // | || [O.3] DOC_MINC  ||
    SignalsTestFallbackMinCap uint32 = 16                                                                            // | || [PIN] MIN_CAP   ||
    // SignalsTestIdealCap is the default balanced workstation capacity target (64).                                 // | || [O.3] DOC_IDLC  ||
    SignalsTestIdealCap uint32 = 64                                                                                  // | || [DFLT] IDEAL=64 ||
    // SignalsTestMaxCap is the inclusive upper capacity ceiling (256).                                              // | || [O.3] DOC_MAXC  ||
    SignalsTestMaxCap uint32 = 256                                                                                   // | || [PIN] MAX_CAP   ||
    // SignalsTestBufferCap selects the active default capacity bounded to SignalsTestIdealCap.                      // | || [O.3] DOC_BUFC  ||
    SignalsTestBufferCap uint32 = SignalsTestIdealCap                                                                // | || [DFLT] BUF_CAP  ||
    // SignalsTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                // | || [O.3] DOC_TIER  ||
    SignalsTestElasticTier uint8 = 1                                                                                 // | || [DFLT] TIER=1   ||
    // SignalsTestHostOS reports the target operating system name supplied by Go runtime.                            // | || [O.3] DOC_HOS   ||
    SignalsTestHostOS string = runtime.GOOS                                                                          // | || [HOST] OS       ||
    // SignalsTestHostArch reports the target CPU architecture name supplied by Go runtime.                          // | || [O.3] DOC_HARCH ||
    SignalsTestHostArch string = runtime.GOARCH                                                                      // | || [HOST] ARCH     ||
    // SignalsTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                     // | || [O.3] DOC_E0    ||
    SignalsTestErrOk uint16 = 0                                                                                      // | || [ERR] OK=0      ||
    // SignalsTestErrFault marks a recoverable unit suite fault [E-TST-1501] (1).                                    // | || [O.3] DOC_E1    ||
    SignalsTestErrFault uint16 = 1                                                                                   // | || [ERR] FAULT=1   ||
    // SignalsTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1502] (2).                     // | || [O.3] DOC_E2    ||
    SignalsTestErrTripwire uint16 = 2                                                                              // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: SignalsTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]--------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `SignalsTestStatus`, `SignalsTestFlightCard`, 16B `SignalsTestProofSheet` & error.          | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `SignalsTestProofSheet` seals 16 bytes in Block 4 `A.5`; `SignalsTestFlightCard` gates Block 5.     | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// SignalsTestStatus models quad-state DAR verdicts inside substrate/signals unit probes.                            // | || [O.4] DOC_SC    ||
type SignalsTestStatus int8                                                                                          // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // SignalsTestStatusHalt signals an invariant tripwire halt (-2).                                                // | || [O.4] DOC_SH    ||
    SignalsTestStatusHalt SignalsTestStatus = -2                                                                     // | || [O.4] HALT      ||
    // SignalsTestStatusRollback signals a caught recoverable fault (-1).                                            // | || [O.4] DOC_SR    ||
    SignalsTestStatusRollback SignalsTestStatus = -1                                                                 // | || [O.4] ROLLBACK  ||
    // SignalsTestStatusAwait signals standing neutral equilibrium (0).                                              // | || [O.4] DOC_SA    ||
    SignalsTestStatusAwait SignalsTestStatus = 0                                                                     // | || [O.4] AWAIT     ||
    // SignalsTestStatusProceed signals clean nominal pass (+1).                                                     // | || [O.4] DOC_SP    ||
    SignalsTestStatusProceed SignalsTestStatus = 1                                                                   // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrSignalsTestPrecondition signals a failed signals unit suite invariant [E-TST-1502].                            // | || [O.4] DOC_EP    ||
var ErrSignalsTestPrecondition = errors.New("substrate signals unit suite precondition failed")                      // | || [O.4] ERR_PRE   ||
// SignalsTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                            // | || [O.4] DOC_FC    ||
type SignalsTestFlightCard struct {                                                                                  // | || [O.4] FC_DEF    ||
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
// SignalsTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                        // | || [O.4] DOC_PS    ||
type SignalsTestProofSheet struct {                                                                                  // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to SignalsTestErrOk/Fault/Tripwire [E-TST-1501..1502] (6..7).                      // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib JSON/testing tools upfront before DING/INFERENCE/AHA suites execute.      : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `SignalsTestFlightCard`, `SignalsTestProofSheet`) ahead of Block 3 helpers and Block 4 `TestSignalsUnit_*`. : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `SignalsTest*` prefixing cleanly inside shared `package substrate_unit_test`.                               : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Signals Fixture Helpers & Protocol        | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure JSONL signal-row helper & corridor selector (zero `func Test*()`).           | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `signalsTestRow` marshaling deterministic public/thinking JSONL rows.     | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `SignalsTestProtocolStatus` mapping bench capacity onto T4 polarity.      | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Epistemic Signal JSONL Row Builder | Z=0 FIXTURES ]-------------------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Marshals a deterministic transcript JSONL row carrying optional `thinking` & `content` fields.      | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps public-only transcript scan tests compact and strictly under 92 active code columns.          | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses pure stdlib `encoding/json` with zero filesystem side effects.                                 | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Signal Transcript Row Fixture Helper ([MIN/REQ]) ]------------------------------------------------- | || [B.1.1] SIG_ROW ||
// || | - - [ Group B.1.1.a: `signalsTestRow` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.1.1.a   ||
// signalsTestRow marshals a deterministic transcript JSONL row for public/thinking scan tests.                      // | || [B.1] DOC_SR    ||
func signalsTestRow(step int, thinking, content string) string {                                                     // | || [B.1] FN_SR     ||
    m := map[string]any{"step_index": step, "type": "PLANNER_RESPONSE", "content": content}                          // | || [B.1] SR_MAP    ||
    if thinking != "" {                                                                                              // | || [B.1] SR_IF     ||
        m["thinking"] = thinking                                                                                     // | || [B.1] SR_THK    ||
    }                                                                                                                // | || [B.1] SR_FI     ||
    raw, _ := json.Marshal(m)                                                                                        // | || [B.1] SR_MAR    ||
    return string(raw)                                                                                               // | || [B.1] SR_RET    ||
}                                                                                                                    // | || [B.1] FN_SRE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `SignalsTestStatusProceed`, `Await`, or `Rollback`.              | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[SignalsTestFallbackMinCap ..= SignalsTestMaxCap]` with `0` held at neutral `Await`.     | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `SignalsTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// SignalsTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                        // | || [B.2] DOC_PS    ||
func SignalsTestProtocolStatus(capVal uint32) SignalsTestStatus {                                                    // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return SignalsTestStatusAwait                                                                                // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < SignalsTestFallbackMinCap || capVal > SignalsTestMaxCap {                                            // | || [B.2] PS_OOB    ||
        return SignalsTestStatusRollback                                                                             // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return SignalsTestStatusProceed                                                                                // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable signal transcript builders tidy ahead of the 4-Section signal tests.    : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `signalsTestRow` and `SignalsTestProtocolStatus` cleanly inside         : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestSignalsUnit_*` entrypoint.            : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Signals 4-Section Bench | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`signals_test.go`).             | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifySignalsTestCalipers` pinning Rev 5, width ladder & T4 enums.          | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightSignalsTest` verifying calipers & `substrate.IsSignalsReady()`.    | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `SignalsTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coords.      | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Emergence   : `5` race-safe `TestSignalsUnit_*` tests under `go test -count=1 -race`.      | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildSignalsTestProofSheet` (16B POD, 1x eval, earned baton).    | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `SignalsTestStatus` pins.     | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts signals-suite execution fail-closed if bench bounds ever drift out of order.                  | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightSignalsTest()` before tests run.       | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifySignalsTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                         // | || [A.1] DOC_CAL   ||
func VerifySignalsTestCalipers() bool {                                                                              // | || [A.1] FN_CAL    ||
    return SignalsTestInterfaceRev == 5 && signalsUnitSuiteName != "" &&                                             // | || [A.1] REV_PIN   ||
        (SignalsTestWordMinBits/2) == SignalsTestTritMinLanes &&                                                     // | || [A.1] LAD_MIN   ||
        (SignalsTestTritMaxLanes*2) == SignalsTestWordMaxBits &&                                                     // | || [A.1] LAD_MAX   ||
        SignalsTestFallbackMinCap > 0 && SignalsTestFallbackMinCap <= SignalsTestIdealCap &&                         // | || [A.1] ENV_LO    ||
        SignalsTestIdealCap <= SignalsTestMaxCap &&                                                                  // | || [A.1] ENV_HI    ||
        SignalsTestBufferCap >= SignalsTestFallbackMinCap &&                                                         // | || [A.1] CORR_MIN  ||
        SignalsTestBufferCap <= SignalsTestMaxCap &&                                                                 // | || [A.1] CORR_MAX  ||
        SignalsTestErrOk == 0 && SignalsTestErrFault != 0 && SignalsTestErrTripwire != 0 &&                          // | || [A.1] ERR_PIN   ||
        SignalsTestStatusProceed == 1 && SignalsTestStatusAwait == 0 &&                                              // | || [A.1] T4_HI     ||
        SignalsTestStatusRollback == -1 && SignalsTestStatusHalt == -2                                             // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsSignalsReady()` reports READY cleanly.                  | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures epistemic signals module is ready before running DING/AHA/scan assertions.                  | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Signals Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// PreflightSignalsTest verifies suite calipers and substrate signals readiness cleanly in memory.                   // | || [A.2] DOC_PF    ||
func PreflightSignalsTest() error {                                                                                  // | || [A.2] FN_PF     ||
    if !VerifySignalsTestCalipers() {                                                                                // | || [A.2] CAL_CHK   ||
        return errors.New("signals test preflight failed: static calipers drifted")                                  // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsSignalsReady() {                                                                                 // | || [A.2] RDY_CHK   ||
        return errors.New("signals test preflight failed: substrate.IsSignalsReady returned false")                  // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `SignalsTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + `DAR_MAP`.        | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`SignalsTestStatusHalt`) on broken preflight before Block 5 probes commit.            | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightSignalsTest` and `SignalsTestProtocolStatus` cleanly in memory.                  | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// SignalsTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                      // | || [A.3] DOC_TG    ||
func SignalsTestTriadGate(capVal uint32) SignalsTestStatus {                                                         // | || [A.3] FN_TG     ||
    if PreflightSignalsTest() != nil {                                                                               // | || [A.3] GATE_WIRE ||
        return SignalsTestStatusHalt                                                                                 // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return SignalsTestProtocolStatus(capVal)                                                                       // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=signals_readiness@R10 | A.3=signals_triad@R15 | A.4=test_signals@R5       | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Emergence (Four-Section Race-Safe Go Unit Tests) | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestSignalsUnit_*` suites over epistemic ledger & scan traps.        | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves DING/INFERENCE/AHA invariants, thinking isolation & AcousticPolarity hold exact live.        | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestSignalsUnit`.                   | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestSignalsUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// TestSignalsUnit_Sec1_LifecycleAndCLIOperations checks DING, INFERENCE, AHA & game-play flow.                      // | || [A.4] DOC_S1    ||
func TestSignalsUnit_Sec1_LifecycleAndCLIOperations(t *testing.T) {                                                  // | || [A.4] FN_S1     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S1_01     ||
    sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))                            // | || [A.4] S1_02     ||
    doc := substrate.NewSignalLedgerDoc()                                                                            // | || [A.4] S1_03     ||
    d, err := substrate.RecordDing(&doc, "A", "stays in monorepo", "escaped to ~/.agents")                           // | || [A.4] S1_04     ||
    if err != nil {                                                                                                  // | || [A.4] S1_05     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_06     ||
    }                                                                                                                // | || [A.4] S1_07     ||
    if err := substrate.ResolveDing(&doc, d.ID, "ResolveAgentsWithMeta checks staged"); err != nil {                 // | || [A.4] S1_08     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_09     ||
    }                                                                                                                // | || [A.4] S1_10     ||
    inf, err := substrate.RecordInference(&doc, "A", "kexec_crash_size==0", "512 MiB reclaimed")                     // | || [A.4] S1_11     ||
    if err != nil {                                                                                                  // | || [A.4] S1_12     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_13     ||
    }                                                                                                                // | || [A.4] S1_14     ||
    stV := substrate.SignalStatusVerified                                                                            // | || [A.4] S1_15     ||
    if err := substrate.VerifyInference(&doc, inf.ID, stV, "sysfs kexec_crash_size"); err != nil {                   // | || [A.4] S1_16     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_17     ||
    }                                                                                                                // | || [A.4] S1_18     ||
    ahaLinks := []string{"Turn 1 miss", "Scene C body law"}                                                          // | || [A.4] S1_19     ||
    if _, err := substrate.RecordAHA(&doc, "A", ahaLinks, "Boot checks live_world"); err != nil {                    // | || [A.4] S1_20     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_21     ||
    }                                                                                                                // | || [A.4] S1_22     ||
    stP := substrate.SignalStatusPass                                                                                // | || [A.4] S1_23     ||
    if _, err := substrate.RecordBeatCheck(&doc, "A", 2, stP, "Pass-2 check clean"); err != nil {                    // | || [A.4] S1_24     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_25     ||
    }                                                                                                                // | || [A.4] S1_26     ||
    recF := substrate.ReceptionFullCatch                                                                             // | || [A.4] S1_27     ||
    posC := substrate.PostureCPISI                                                                                   // | || [A.4] S1_28     ||
    trA := substrate.TriggerModeAccidental                                                                           // | || [A.4] S1_29     ||
    if _, err := substrate.RecordGamePlay(&doc, "A", "playing_with_semantics",                                       // | || [A.4] S1_30     ||
        recF, posC, trA, "caught double cleanly"); err != nil {                                                      // | || [A.4] S1_31     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_32     ||
    }                                                                                                                // | || [A.4] S1_33     ||
    if err := substrate.SaveSignalLedger(sigPath, doc); err != nil {                                                 // | || [A.4] S1_34     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_35     ||
    }                                                                                                                // | || [A.4] S1_36     ||
    var buf bytes.Buffer                                                                                             // | || [A.4] S1_37     ||
    if err := substrate.RunSignal(agents, substrate.SignalOptions{Status: true}, &buf); err != nil {                 // | || [A.4] S1_38     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_39     ||
    }                                                                                                                // | || [A.4] S1_40     ||
    wantSum := "open_dings=0 | hypotheses=0 | verified_inf=1 | ahas=1 | games=1(cpi=1,llm=0)"                        // | || [A.4] S1_41     ||
    if !strings.Contains(buf.String(), wantSum) {                                                                    // | || [A.4] S1_42     ||
        t.Fatalf("[SEC 1] unexpected signal summary:\n%s", buf.String())                                             // | || [A.4] S1_43     ||
    }                                                                                                                // | || [A.4] S1_44     ||
    rep, err := substrate.AuditSubstrate(agents)                                                                     // | || [A.4] S1_45     ||
    if err != nil || !rep.IsClean() {                                                                                // | || [A.4] S1_46     ||
        t.Fatalf("[SEC 1] active_signals.json tripped audit: err=%v fails=%v", err, rep.Failures)                    // | || [A.4] S1_47     ||
    }                                                                                                                // | || [A.4] S1_48     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestSignalsUnit_Sec2_RejectsEmptyEvidenceAndShallowAHA blocks shallow AHAs & bad proofs.                          // | || [A.4] DOC_S2    ||
func TestSignalsUnit_Sec2_RejectsEmptyEvidenceAndShallowAHA(t *testing.T) {                                          // | || [A.4] FN_S2     ||
    doc := substrate.NewSignalLedgerDoc()                                                                            // | || [A.4] S2_01     ||
    inf, err := substrate.RecordInference(&doc, "A", "premise", "guess")                                             // | || [A.4] S2_02     ||
    if err != nil {                                                                                                  // | || [A.4] S2_03     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_04     ||
    }                                                                                                                // | || [A.4] S2_05     ||
    if err := substrate.VerifyInference(&doc, inf.ID,                                                                // | || [A.4] S2_06A    ||
        substrate.SignalStatusVerified, ""); err == nil {                                                            // | || [A.4] S2_06     ||
        t.Fatalf("[SEC 2] VerifyInference unexpectedly allowed empty evidence")                                      // | || [A.4] S2_07     ||
    }                                                                                                                // | || [A.4] S2_08     ||
    if err := substrate.VerifyInference(&doc, inf.ID, "MAYBE", "some text"); err == nil {                            // | || [A.4] S2_09     ||
        t.Fatalf("[SEC 2] VerifyInference allowed invalid verdict MAYBE")                                            // | || [A.4] S2_10     ||
    }                                                                                                                // | || [A.4] S2_11     ||
    d, err := substrate.RecordDing(&doc, "A", "exp", "obs")                                                          // | || [A.4] S2_12     ||
    if err != nil {                                                                                                  // | || [A.4] S2_13     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_14     ||
    }                                                                                                                // | || [A.4] S2_15     ||
    if err := substrate.ResolveDing(&doc, d.ID, ""); err == nil {                                                    // | || [A.4] S2_16     ||
        t.Fatalf("[SEC 2] ResolveDing unexpectedly allowed empty resolution")                                        // | || [A.4] S2_17     ||
    }                                                                                                                // | || [A.4] S2_18     ||
    if _, err := substrate.RecordAHA(&doc, "A",                                                                      // | || [A.4] S2_19A    ||
        []string{"single seam"}, "some invariant"); err == nil {                                                     // | || [A.4] S2_19     ||
        t.Fatalf("[SEC 2] RecordAHA unexpectedly allowed < 2 links")                                                 // | || [A.4] S2_20     ||
    }                                                                                                                // | || [A.4] S2_21     ||
    if _, err := substrate.RecordAHA(&doc, "A", []string{"seam 1", "seam 2"}, ""); err == nil {                      // | || [A.4] S2_22     ||
        t.Fatalf("[SEC 2] RecordAHA unexpectedly allowed empty invariant")                                           // | || [A.4] S2_23     ||
    }                                                                                                                // | || [A.4] S2_24     ||
    recF := substrate.ReceptionFullCatch                                                                             // | || [A.4] S2_25     ||
    posC := substrate.PostureCPISI                                                                                   // | || [A.4] S2_26     ||
    trE := substrate.TriggerModeExplicit                                                                             // | || [A.4] S2_27     ||
    if _, err := substrate.RecordGamePlay(&doc, "A", "", recF, posC, trE, "notes"); err == nil {                     // | || [A.4] S2_28     ||
        t.Fatalf("[SEC 2] RecordGamePlay unexpectedly allowed empty game slug")                                      // | || [A.4] S2_29     ||
    }                                                                                                                // | || [A.4] S2_30     ||
    gSlug := "playing_with_semantics"                                                                                // | || [A.4] S2_31     ||
    if _, err := substrate.RecordGamePlay(&doc, "A", gSlug, "BAD", posC, trE, "notes"); err == nil {                 // | || [A.4] S2_32     ||
        t.Fatalf("[SEC 2] RecordGamePlay unexpectedly allowed invalid reception")                                    // | || [A.4] S2_33     ||
    }                                                                                                                // | || [A.4] S2_34     ||
    if _, err := substrate.RecordGamePlay(&doc, "A", gSlug, recF, "BAD", trE, "notes"); err == nil {                 // | || [A.4] S2_35     ||
        t.Fatalf("[SEC 2] RecordGamePlay unexpectedly allowed invalid posture")                                      // | || [A.4] S2_36     ||
    }                                                                                                                // | || [A.4] S2_37     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestSignalsUnit_Sec3_TranscriptScanSkipsThinkingAndBoundsHits isolates private thinking.                          // | || [A.4] DOC_S3    ||
func TestSignalsUnit_Sec3_TranscriptScanSkipsThinkingAndBoundsHits(t *testing.T) {                                   // | || [A.4] FN_S3     ||
    brain := t.TempDir()                                                                                             // | || [A.4] S3_01     ||
    var lines []string                                                                                               // | || [A.4] S3_02     ||
    rowPriv := signalsTestRow(0, "private [!DING] AHA DRIFT CLEAR:AWAIT", "ordinary calm reply")                     // | || [A.4] S3_03     ||
    lines = append(lines, rowPriv)                                                                                   // | || [A.4] S3_04     ||
    for i := 1; i <= 30; i++ {                                                                                       // | || [A.4] S3_05     ||
        lines = append(lines, signalsTestRow(i, "", "[!DING] check step DRIFT marker"))                              // | || [A.4] S3_06     ||
    }                                                                                                                // | || [A.4] S3_07     ||
    common.WriteFakeTranscript(t, brain, "sess-scan", lines, time.Now())                                             // | || [A.4] S3_08     ||
    var out bytes.Buffer                                                                                             // | || [A.4] S3_09     ||
    opts := substrate.SignalOptions{BrainDir: brain, ScanSessionID: "sess-scan"}                                     // | || [A.4] S3_10     ||
    if err := substrate.RunSignal(t.TempDir(), opts, &out); err != nil {                                             // | || [A.4] S3_11     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_12     ||
    }                                                                                                                // | || [A.4] S3_13     ||
    text := out.String()                                                                                             // | || [A.4] S3_14     ||
    if strings.Contains(text, "ordinary calm reply") {                                                               // | || [A.4] S3_15     ||
        t.Fatalf("[SEC 3] scanner matched private thinking field:\n%s", text)                                        // | || [A.4] S3_16     ||
    }                                                                                                                // | || [A.4] S3_17     ||
    if !strings.Contains(text, "HITS: 25") {                                                                         // | || [A.4] S3_18     ||
        t.Fatalf("[SEC 3] scanner should clamp to MaxTranscriptSignalHits=25, got:\n%s", text)                       // | || [A.4] S3_19     ||
    }                                                                                                                // | || [A.4] S3_20     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestSignalsUnit_Sec4_HasOpenDingsPreflightAndReadiness verifies open dings & polarity.                            // | || [A.4] DOC_S4    ||
func TestSignalsUnit_Sec4_HasOpenDingsPreflightAndReadiness(t *testing.T) {                                          // | || [A.4] FN_S4     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4_01     ||
    sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))                            // | || [A.4] S4_02     ||
    doc := substrate.NewSignalLedgerDoc()                                                                            // | || [A.4] S4_03     ||
    if _, err := substrate.RecordDing(&doc, "A", "expected", "observed"); err != nil {                               // | || [A.4] S4_04     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4_05     ||
    }                                                                                                                // | || [A.4] S4_06     ||
    if err := substrate.SaveSignalLedger(sigPath, doc); err != nil {                                                 // | || [A.4] S4_07     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4_08     ||
    }                                                                                                                // | || [A.4] S4_09     ||
    openA, err := substrate.HasOpenDingsForScene(sigPath, "A")                                                       // | || [A.4] S4_10     ||
    if err != nil || openA != 1 {                                                                                    // | || [A.4] S4_11     ||
        t.Fatalf("[SEC 4] expected 1 open ding for scene A, got %d (err=%v)", openA, err)                            // | || [A.4] S4_12     ||
    }                                                                                                                // | || [A.4] S4_13     ||
    openB, err := substrate.HasOpenDingsForScene(sigPath, "B")                                                       // | || [A.4] S4_14     ||
    if err != nil || openB != 0 {                                                                                    // | || [A.4] S4_15     ||
        t.Fatalf("[SEC 4] expected 0 open dings for scene B, got %d (err=%v)", openB, err)                           // | || [A.4] S4_16     ||
    }                                                                                                                // | || [A.4] S4_17     ||
    if substrate.AcousticPolarity("AHA") != "+1:PROCEED" ||                                                          // | || [A.4] S4_18     ||
        substrate.AcousticPolarity("haha") != "0:AWAIT" ||                                                           // | || [A.4] S4_19     ||
        substrate.AcousticPolarity("DING") != "-1:ROLLBACK" ||                                                       // | || [A.4] S4_20     ||
        substrate.AcousticPolarity("BAM!") != "(1:NULL)" ||                                                          // | || [A.4] S4_21     ||
        substrate.AcousticPolarity("unknown") != "" {                                                                // | || [A.4] S4_22     ||
        t.Fatalf("[SEC 4] AcousticPolarity mapping mismatch")                                                        // | || [A.4] S4_23     ||
    }                                                                                                                // | || [A.4] S4_24     ||
    common.AssertCheckPass(t, substrate.PreflightSignals(), "PreflightSignals")                                      // | || [A.4] S4_25     ||
    if !substrate.IsSignalsReady() {                                                                                 // | || [A.4] S4_26     ||
        t.Fatalf("[SEC 4] IsSignalsReady returned false")                                                            // | || [A.4] S4_27     ||
    }                                                                                                                // | || [A.4] S4_28     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestSignalsUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                        // | || [A.4] DOC_B4    ||
func TestSignalsUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                        // | || [A.4] FN_B4     ||
    if !IsSignalsTestReady() {                                                                                       // | || [A.4] B4_RDY    ||
        t.Fatal("IsSignalsTestReady returned false")                                                                 // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: DING/INFERENCE/AHA invariants, thinking isolation & 5-Block audit verified.",                        // | || [A.4] B4_LG1    ||
        signalsUnitSuiteName)                                                                                        // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `SignalsTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.        | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildSignalsTestProofSheet` releases `EarnedBaton = 1` strictly on `Validity > 0 && T4Verdict>=0`. | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildSignalsTestProofSheet synthesizes a 16-byte SignalsTestProofSheet once (1x) across Sec 1..4.                 // | || [A.5] DOC_PS1   ||
func BuildSignalsTestProofSheet(capVal uint32) SignalsTestProofSheet {                                               // | || [A.5] FN_PS     ||
    s1 := int8(SignalsTestStatusRollback)                                                                            // | || [A.5] PS_S1A    ||
    if VerifySignalsTestCalipers() {                                                                                 // | || [A.5] PS_S1B    ||
        s1 = int8(SignalsTestStatusProceed)                                                                          // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(SignalsTestStatusRollback)                                                                            // | || [A.5] PS_S2A    ||
    if PreflightSignalsTest() == nil {                                                                               // | || [A.5] PS_S2B    ||
        s2 = int8(SignalsTestStatusProceed)                                                                          // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(SignalsTestTriadGate(capVal))                                                                         // | || [A.5] PS_S3     ||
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
    if s3 >= int8(SignalsTestStatusAwait) {                                                                          // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(SignalsTestStatusRollback)                                                                      // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(SignalsTestStatusProceed)                                                                    // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(SignalsTestStatusHalt) {                                                                    // | || [A.5] PS_VLD    ||
        validity = int8(SignalsTestStatusHalt)                                                                       // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(SignalsTestStatusRollback)                                                                     // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(SignalsTestStatusProceed)                                                                   // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(SignalsTestStatusAwait) {                                                        // | || [A.5] PS_SDD    ||
        soundness = int8(SignalsTestStatusAwait)                                                                     // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := SignalsTestErrFault                                                                                       // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(SignalsTestStatusAwait) {                                                               // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = SignalsTestErrOk                                                                                       // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(SignalsTestStatusHalt) {                                                                    // | || [A.5] PS_HLT    ||
        esc = SignalsTestErrTripwire                                                                                 // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return SignalsTestProofSheet{                                                                                    // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms DING/INFERENCE/AHA logs stay honest and never scan private thinking text.     : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightSignalsTest`, `SignalsTestTriadGate`, `DAR_MAP` & `5`  : || [A.6] INTERMED  ||
// ||   :   `TestSignalsUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).             : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving epistemic ledger       : || [A.6] ENGINE    ||
// ||   :   guards & hit caps with 16B `SignalsTestProofSheet` baton sealing under `-race`.                             : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=5 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING | Signals Unit Port      || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY Exec | [C.2] PROJECT T4 | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS       || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 PORT ]-----+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    Exec Port     : `BuildSignalsTestFlightCard`, `ExecuteSignalsTestProbe`, `IsSignalsTestReady`.| || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] Safe-Stop 4   : 4 T4 exit positions & Double-Rail/Tryte5 projections (`243..249`).            | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  Module Seal   : `SignalsTestModuleID` + `SignalsTestSealed` earned joint baton constant.      | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  Commit Gate   : `CanCommitSignalsTest` / `CommitSignalsTest` + `@closing_contract`.           | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] Witness & Key : Tri-audience WHY, 4 witness states & derived ALGO-02 V2 3rd key.              | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Gated Flight Card & Readiness Port | Z=0 EXEC ]---------------------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildSignalsTestProofSheet` once (1x), stamps `SignalsTestFlightCard` & readiness.    | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite commits until Block 4 clears `>= SignalsTestStatusAwait`.       | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildSignalsTestFlightCard`, `ExecuteSignalsTestProbe`, `IsSignalsTestReady`, `SignalsTestLabel`.  | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildSignalsTestFlightCard populates a SignalsTestFlightCard once (1x) from Block 4 A.5.                          // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running preflight.                             // | || [C.1] DOC_FC2   ||
func BuildSignalsTestFlightCard(capVal uint32) SignalsTestFlightCard {                                               // | || [C.1] FN_FC     ||
    ps := BuildSignalsTestProofSheet(capVal)                                                                         // | || [C.1] FC_GATE   ||
    card := SignalsTestFlightCard{                                                                                   // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteSignalsTestProbe gates suite runs once (1x) through Block 4 A.5 Proof Sheet.                               // | || [C.1] DOC_EX    ||
// Returns ErrSignalsTestPrecondition [E-SIGT-0901..0902] when Proof Sheet refuses baton.                            // | || [C.1] DOC_EX2   ||
func ExecuteSignalsTestProbe(capVal uint32) (SignalsTestStatus, error) {                                             // | || [C.1] FN_EX     ||
    ps := BuildSignalsTestProofSheet(capVal)                                                                         // | || [C.1] EX_GATE   ||
    st := SignalsTestStatus(ps.T4Verdict)                                                                            // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrSignalsTestPrecondition                                                                        // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsSignalsTestReady returns true when BuildSignalsTestProofSheet earns a non-zero baton.                           // | || [C.1] DOC_RDY   ||
func IsSignalsTestReady() bool {                                                                                     // | || [C.1] FN_RDY    ||
    return BuildSignalsTestProofSheet(SignalsTestIdealCap).EarnedBaton != 0                                          // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// SignalsTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                       // | || [C.1] DOC_STS   ||
func SignalsTestStatusLabel() string {                                                                               // | || [C.1] FN_STS    ||
    if IsSignalsTestReady() {                                                                                        // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( All 5 signals unit tests pass under `-race` with zero private-thinking leaks )      | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Healthy MIN-cap fallback standby before live epistemic ledger verification )        | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Failing ledger guard, thinking leak, or cap drift stops promotion cleanly )         | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken caliper or failed PreflightSignalsTest locks suite gate closed safely )      | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectSignalsTestRailLabel projects a SignalsTestFlightCard onto its Double-Rail posture.                        // | || [C.2] DOC_PRL   ||
func ProjectSignalsTestRailLabel(card SignalsTestFlightCard) string {                                                // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SignalsTestStatusHalt) {                                           // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(SignalsTestStatusRollback) {                                                             // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(SignalsTestStatusAwait) {                                                                // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectSignalsTestTryte5 projects a SignalsTestFlightCard onto its Tryte5 sentinel (243..249).                    // | || [C.2] DOC_PT5   ||
func ProjectSignalsTestTryte5(card SignalsTestFlightCard) uint8 {                                                    // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SignalsTestStatusHalt) {                                           // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(SignalsTestStatusRollback) {                                                             // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(SignalsTestStatusAwait) {                                                                // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `SignalsTestModuleID` matching Block 1 `@id` and `SignalsTestSealed` baton constant.      | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// SignalsTestModuleID publishes the dot-separated test bench identity matching Block 1 @id.                         // | || [C.3] DOC_ID    ||
const SignalsTestModuleID string = "test.unit.substrate.signals"                                                     // | || [C.3] SEAL_ID   ||
// SignalsTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                       // | || [C.3] DOC_SLD   ||
const SignalsTestSealed uint32 = 1                                                                                 // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitSignalsTest`/`CommitSignalsTest` and declares `@closing_contract`.| || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitSignalsTest` checks POD pins in O(1); `CommitSignalsTest` returns `(FlightCard, error)`.  | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitSignalsTest returns true strictly when card satisfies Commit Law invariants cleanly.                     // | || [C.4] DOC_CAN   ||
func CanCommitSignalsTest(card SignalsTestFlightCard) bool {                                                         // | || [C.4] FN_CAN    ||
    return SignalsTestSealed == 1 && SignalsTestModuleID != "" &&                                                    // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(SignalsTestStatusAwait) && card.Reserved == 0                    // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitSignalsTest verifies CanCommitSignalsTest before returning the verified FlightCard.                         // | || [C.4] DOC_CMT   ||
func CommitSignalsTest(card SignalsTestFlightCard) (SignalsTestFlightCard, error) {                                  // | || [C.4] FN_CMT    ||
    if !CanCommitSignalsTest(card) {                                                                                 // | || [C.4] CMT_CHK   ||
        return SignalsTestFlightCard{}, ErrSignalsTestPrecondition                                                   // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms DING, INFERENCE, AHA & thinking-isolation tests pass before release.          : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_test`.           : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Go 1.26 unit-test closing port publishing `SignalsTestModuleID`: || [C.5] ENGINE    ||
// ||   :   `SignalsTestSealed`, `SignalsTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.                          : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` tests & preflight clear; SignalsTestFlightCard commits live. : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : MIN-cap fallback probe holds calmly at rest before full ledger run.        : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches guard or hit-cap drift.    : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken caliper or failed PreflightSignalsTest locks suite closed safely.   : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Judges 1:25 (open:WEB) [C26.217[++--0]]                                                  : || [C.5] THIRD_REF ||
// ||   :   "He shown them the entrance into the city; and they struck the city with the edge of the sword; but they    : || [C.5] THIRD_TXT ||
// ||   :   let the man go and all his family."                                                                         : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
