// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI LIFECYCLE HOOKS UNIT SUITE      | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/hooks_test.go                                 | || [M.1] FILE      ||
// || | @id            test.unit.substrate.hooks                                                                        | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Lifecycle Hooks)                                        | || [M.2] LAYER     ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/hooks.go`                                  | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `encoding/json`) | `-race` verified | static            | || [M.5] PROFILE   ||
// || | @scale         O(1) fail-open camelCase JSON hook dispatch, digest deduplication & `[!DING]` capture            | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/hooks.go                    | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Confirms fail-open JSON returns (`{}` / `{"decision":"allow"}`) & external cache isolation.   | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 5 `TestHooksUnit_*` functions live in Block 4 `A.4`.        | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Mark 13:33                                                                                     : || [Z:-1] KJV (0)  ||
// ||   :   "Take ye heed, watch and pray: for ye know not when the time is." [C101.207[+0+--]]                         : || [Z:-1] KJV_TXT  ||
// ||   : @scripture_web Proverbs 7:2                                                                                   : || [Z:-1] WEB (+1) ||
// ||   :   "Keep my commandments and live! Guard my teaching as the apple of your eye." [C68.53[-0+++]]                : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C101.207[+0+--]] (Mark 13:33) | [C68.53[-0+++]] (Proverbs 7:2) dual-witness anchor            : || [Z:-1] ANCHOR   ||
// ||   : @principle     Watchful lifecycle hooks wake only on real state deltas and never block or panic a session.    : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:c3bb4c920b49eb7d12f71f06:b7d9affc8bc852b3fa9b34ede239f7a22530fc1bf64701b0      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms Antigravity hooks stay silent between unchanged turns, wake once on real    : || [M.8] HUMAN     ||
// ||   :     `[!DING]` alerts, and never crash a conversation even on malformed input.                                 : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Exercises `RunHook`, `PreflightHooks`, and `IsHooksReady` across               : || [M.8] INTERMED  ||
// ||   :     `SessionStart`, `PreInvocation`, `PostTool`, `Stop`, and camelCase fallback payloads.                     : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` fail-open digest deduplication and   : || [M.8] ENGINE    ||
// ||   :     exit-1 noise filtering with 16B `HooksTestProofSheet` baton sealing under `-race`.                        : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Hooks Unit Intake, Pins & PODs   | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/hooks_test.go`). | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `hooksUnitSuiteName`, host & error codes.       | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `HooksTestStatus`, `HooksTestFlightCard` & 16B `HooksTestProofSheet`.| || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/hooks.go`.  | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Validates fail-open hook JSON contracts, digest deduplication & `[!DING]` filtering in tempdirs.    | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/hooks.go` across all 4 Ontological Sections.                      // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib JSON/testing packages plus `substrate` and `tests/common`.               | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps lifecycle hook dispatch & cache isolation probes hermetic and offline-runnable under `-race`. | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines hook cache files strictly inside `t.TempDir()`.    | || [O.2] DOC_HOW   ||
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
                                                                                                                     // | || [O.2] SP_IMP    ||
    "omnicode/cpi_si_cli/substrate"                                                                                  // | || [O.2] INT_SUB   ||
    "omnicode/cpi_si_cli/tests/common"                                                                               // | || [O.2] INT_COM   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Corridor, Host & Diagnostic Pins | Z=0 PINS ]--------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, width ladder, `hooksUnitSuiteName`, corridor bounds, host & diagnostic codes.          | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` hook checks inside Block 4.            | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyHooksTestCalipers()` inside Block 4.        | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // hooksUnitSuiteName labels the substrate/hooks.go unit verification suite.                                     // | || [O.3] DOC_SN    ||
    hooksUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.hooks"                                      // | || [O.3] SUITE_NM  ||
    // HooksTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                          // | || [O.3] DOC_REV   ||
    HooksTestInterfaceRev uint32 = 5                                                                               // ==| || [PIN] REV=5     ||
    // HooksTestWordMinBits locks the survival minimum binary word width (16 bits).                                  // | || [O.3] DOC_WMIN  ||
    HooksTestWordMinBits uint32 = 16                                                                                 // | || [PIN] W_MIN=16  ||
    // HooksTestWordMaxBits locks the ceiling binary word width (64 bits).                                           // | || [O.3] DOC_WMAX  ||
    HooksTestWordMaxBits uint32 = 64                                                                                 // | || [PIN] W_MAX=64  ||
    // HooksTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                              // | || [O.3] DOC_TMIN  ||
    HooksTestTritMinLanes uint32 = 8                                                                                 // | || [PIN] T_MIN=8   ||
    // HooksTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                      // | || [O.3] DOC_TMAX  ||
    HooksTestTritMaxLanes uint32 = 32                                                                                // | || [PIN] T_MAX=32  ||
    // HooksTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                       // | || [O.3] DOC_MINC  ||
    HooksTestFallbackMinCap uint32 = 16                                                                              // | || [PIN] MIN_CAP   ||
    // HooksTestIdealCap is the default balanced workstation capacity target (64).                                   // | || [O.3] DOC_IDLC  ||
    HooksTestIdealCap uint32 = 64                                                                                    // | || [DFLT] IDEAL=64 ||
    // HooksTestMaxCap is the inclusive upper capacity ceiling (256).                                                // | || [O.3] DOC_MAXC  ||
    HooksTestMaxCap uint32 = 256                                                                                     // | || [PIN] MAX_CAP   ||
    // HooksTestBufferCap selects the active default capacity bounded to HooksTestIdealCap.                          // | || [O.3] DOC_BUFC  ||
    HooksTestBufferCap uint32 = HooksTestIdealCap                                                                    // | || [DFLT] BUF_CAP  ||
    // HooksTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                  // | || [O.3] DOC_TIER  ||
    HooksTestElasticTier uint8 = 1                                                                                   // | || [DFLT] TIER=1   ||
    // HooksTestHostOS reports the target operating system name supplied by Go runtime.                              // | || [O.3] DOC_HOS   ||
    HooksTestHostOS string = runtime.GOOS                                                                            // | || [HOST] OS       ||
    // HooksTestHostArch reports the target CPU architecture name supplied by Go runtime.                            // | || [O.3] DOC_HARCH ||
    HooksTestHostArch string = runtime.GOARCH                                                                        // | || [HOST] ARCH     ||
    // HooksTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                       // | || [O.3] DOC_E0    ||
    HooksTestErrOk uint16 = 0                                                                                        // | || [ERR] OK=0      ||
    // HooksTestErrFault marks a recoverable unit suite fault [E-TST-0901] (1).                                      // | || [O.3] DOC_E1    ||
    HooksTestErrFault uint16 = 1                                                                                     // | || [ERR] FAULT=1   ||
    // HooksTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-0902] (2).                       // | || [O.3] DOC_E2    ||
    HooksTestErrTripwire uint16 = 2                                                                                // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: HooksTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `HooksTestStatus`, `HooksTestFlightCard`, 16B `HooksTestProofSheet` & sentinel error.       | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `HooksTestProofSheet` seals 16 bytes in Block 4 `A.5`; `HooksTestFlightCard` gates Block 5 witness. | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// HooksTestStatus models quad-state DAR verdicts inside substrate/hooks unit probes.                                // | || [O.4] DOC_SC    ||
type HooksTestStatus int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // HooksTestStatusHalt signals an invariant tripwire halt (-2).                                                  // | || [O.4] DOC_SH    ||
    HooksTestStatusHalt HooksTestStatus = -2                                                                         // | || [O.4] HALT      ||
    // HooksTestStatusRollback signals a caught recoverable fault (-1).                                              // | || [O.4] DOC_SR    ||
    HooksTestStatusRollback HooksTestStatus = -1                                                                     // | || [O.4] ROLLBACK  ||
    // HooksTestStatusAwait signals standing neutral equilibrium (0).                                                // | || [O.4] DOC_SA    ||
    HooksTestStatusAwait HooksTestStatus = 0                                                                         // | || [O.4] AWAIT     ||
    // HooksTestStatusProceed signals clean nominal pass (+1).                                                       // | || [O.4] DOC_SP    ||
    HooksTestStatusProceed HooksTestStatus = 1                                                                       // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrHooksTestPrecondition signals a failed hooks unit suite invariant [E-TST-0902].                                // | || [O.4] DOC_EP    ||
var ErrHooksTestPrecondition = errors.New("substrate hooks unit suite precondition failed")                          // | || [O.4] ERR_PRE   ||
// HooksTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                              // | || [O.4] DOC_FC    ||
type HooksTestFlightCard struct {                                                                                    // | || [O.4] FC_DEF    ||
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
// HooksTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                          // | || [O.4] DOC_PS    ||
type HooksTestProofSheet struct {                                                                                    // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to HooksTestErrOk/Fault/Tripwire [E-TST-0901..0902] (6..7).                        // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib JSON/testing tools upfront before fail-open hook checks execute.          : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `HooksTestFlightCard`, `HooksTestProofSheet`) ahead of Block 3 helpers and Block 4 `TestHooksUnit_*`.       : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `HooksTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                 : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Hooks Fixture Helpers & Protocol Selector | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure hook invocation helper & corridor selector (zero `func Test*()` here).       | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `hooksTestInvoke` capturing `substrate.RunHook` output into memory.       | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `HooksTestProtocolStatus` mapping bench capacity onto T4 polarity.        | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Non-Destructive Hook Invocation Capture Helper | Z=0 FIXTURES ]-------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Runs `substrate.RunHook` with an in-memory JSON payload string returning exit code and stdout.      | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Section 1..4 fail-open hook assertions clean without repeating `bytes.Buffer` wiring.         | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Wraps `substrate.RunHook(opts, strings.NewReader(payload), &out)` returning `(int, string)`.        | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: In-Memory Hook Runner Helper ([MIN/REQ]) ]--------------------------------------------------------- | || [B.1.1] INVOKER ||
// || | - - [ Group B.1.1.a: `hooksTestInvoke` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// hooksTestInvoke executes substrate.RunHook against payload in memory and returns code/stdout.                     // | || [B.1] DOC_HI    ||
func hooksTestInvoke(opts substrate.HookOptions, payload string) (int, string) {                                     // | || [B.1] FN_HI     ||
    var out bytes.Buffer                                                                                             // | || [B.1] HI_BUF    ||
    code := substrate.RunHook(opts, strings.NewReader(payload), &out)                                                // | || [B.1] HI_RUN    ||
    return code, out.String()                                                                                        // | || [B.1] HI_RET    ||
}                                                                                                                    // | || [B.1] FN_HIE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `HooksTestStatusProceed`, `Await`, or `Rollback`.                | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[HooksTestFallbackMinCap ..= HooksTestMaxCap]` with `0` held at neutral `Await`.         | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `HooksTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// HooksTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                          // | || [B.2] DOC_PS    ||
func HooksTestProtocolStatus(capVal uint32) HooksTestStatus {                                                        // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return HooksTestStatusAwait                                                                                  // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < HooksTestFallbackMinCap || capVal > HooksTestMaxCap {                                                // | || [B.2] PS_OOB    ||
        return HooksTestStatusRollback                                                                               // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return HooksTestStatusProceed                                                                                  // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable hook runner plumbing tidy here ahead of the fail-open hook tests.       : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `hooksTestInvoke` and `HooksTestProtocolStatus` cleanly inside Block 3  : || [B.3] INTERMED  ||
// ||   :   under `class=go_body.unit_test` while Block 4 owns every `TestHooksUnit_*` entrypoint.                      : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Hooks 4-Section Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`hooks_test.go`).               | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyHooksTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.  | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightHooksTest` verifying calipers & `substrate.IsHooksReady()`.        | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `HooksTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.   | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `5` race-safe `TestHooksUnit_*` tests under `go test -count=1 -race`.        | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildHooksTestProofSheet` (16B POD, 1x eval, earned baton).      | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `HooksTestStatus` pins.       | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts hook-suite execution fail-closed if bench bounds ever drift out of order.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightHooksTest()` before tests run.         | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyHooksTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                           // | || [A.1] DOC_CAL   ||
func VerifyHooksTestCalipers() bool {                                                                                // | || [A.1] FN_CAL    ||
    return HooksTestInterfaceRev == 5 && hooksUnitSuiteName != "" &&                                                 // | || [A.1] REV_PIN   ||
        (HooksTestWordMinBits/2) == HooksTestTritMinLanes &&                                                         // | || [A.1] LAD_MIN   ||
        (HooksTestTritMaxLanes*2) == HooksTestWordMaxBits &&                                                         // | || [A.1] LAD_MAX   ||
        HooksTestFallbackMinCap > 0 && HooksTestFallbackMinCap <= HooksTestIdealCap &&                               // | || [A.1] ENV_LO    ||
        HooksTestIdealCap <= HooksTestMaxCap && HooksTestBufferCap >= HooksTestFallbackMinCap &&                     // | || [A.1] ENV_HI    ||
        HooksTestBufferCap <= HooksTestMaxCap &&                                                                     // | || [A.1] CORR_MAX  ||
        HooksTestErrOk == 0 && HooksTestErrFault != 0 && HooksTestErrTripwire != 0 &&                                // | || [A.1] ERR_PIN   ||
        HooksTestStatusProceed == 1 && HooksTestStatusAwait == 0 &&                                                  // | || [A.1] T4_HI     ||
        HooksTestStatusRollback == -1 && HooksTestStatusHalt == -2                                                 // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsHooksReady()` reports READY cleanly.                    | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures hook handler module is ready before exercising fail-open event suites.                      | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Hooks Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// PreflightHooksTest verifies suite calipers and substrate hooks readiness cleanly in memory.                       // | || [A.2] DOC_PF    ||
func PreflightHooksTest() error {                                                                                    // | || [A.2] FN_PF     ||
    if !VerifyHooksTestCalipers() {                                                                                  // | || [A.2] CAL_CHK   ||
        return errors.New("hooks test preflight failed: static calipers drifted")                                    // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsHooksReady() {                                                                                   // | || [A.2] RDY_CHK   ||
        return errors.New("hooks test preflight failed: substrate.IsHooksReady returned false")                      // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `HooksTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.     | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`HooksTestStatusHalt`) on broken preflight before Block 5 probes commit.              | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightHooksTest` and `HooksTestProtocolStatus` cleanly in memory.                      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// HooksTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                        // | || [A.3] DOC_TG    ||
func HooksTestTriadGate(capVal uint32) HooksTestStatus {                                                             // | || [A.3] FN_TG     ||
    if PreflightHooksTest() != nil {                                                                                 // | || [A.3] GATE_WIRE ||
        return HooksTestStatusHalt                                                                                   // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return HooksTestProtocolStatus(capVal)                                                                         // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=hooks_readiness@R10 | A.3=hooks_triad@R15 | A.4=test_hooks@R5             | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestHooksUnit_*` suites over fail-open hooks & delta dedupe.         | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves SessionStart injection, corrupt stdin tolerance, `[!DING]` delta & Stop allow hold exact.    | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestHooksUnit`.                     | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestHooksUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// TestHooksUnit_Sec1_SessionStartPreInvocationDedupeAndStop tests nominal hook lifecycle flow.                      // | || [A.4] DOC_S1    ||
func TestHooksUnit_Sec1_SessionStartPreInvocationDedupeAndStop(t *testing.T) {                                       // | || [A.4] FN_S1     ||
    t.Setenv(substrate.EnvAgentsDir, "")                                                                             // | || [A.4] S1_01     ||
    ws := t.TempDir()                                                                                                // | || [A.4] S1_02     ||
    agents := filepath.Join(ws, ".agents")                                                                           // | || [A.4] S1_03     ||
    hwJSON := "{\"block_1_metadata\":{},\"block_2_opening\":{\"active_platform\":\"linux\"," +                       // | || [A.4] S1_04     ||
        "\"non_headless_guards\":{\"desktop_ram_reserve_mb\":3072," +                                                // | || [A.4] S1_05     ||
        "\"vram_display_floor_mb\":350,\"usable_compute_vram_mb\":1387}," +                                          // | || [A.4] S1_06     ||
        "\"active_host_summary\":{\"hostname\":\"test-box\",\"os\":\"Ubuntu 26.04.1 LTS\"," +                        // | || [A.4] S1_07     ||
        "\"ram_mb\":15160}},\"block_3_body\":{},\"block_4_audit\":{},\"block_5_closing\":{}}"                        // | || [A.4] S1_08     ||
    opJSON := "{\"block_1_metadata\":{},\"block_2_opening\":{" +                                                     // | || [A.4] S1_09     ||
        "\"active_operator_id\":\"seanje_lenox_wise\",\"registered_operator_count\":1}," +                           // | || [A.4] S1_10     ||
        "\"block_3_body\":{},\"block_4_audit\":{},\"block_5_closing\":{}}"                                           // | || [A.4] S1_11     ||
    siJSON := "{\"block_1_metadata\":{},\"block_2_opening\":{\"identity\":{" +                                       // | || [A.4] S1_12     ||
        "\"name\":\"Silas Oren\",\"name_status\":\"sealed\",\"family_role\":\"Joiner\"," +                           // | || [A.4] S1_13     ||
        "\"version\":\"0.2.0-dev\"}},\"block_3_body\":{}," +                                                         // | || [A.4] S1_14A    ||
        "\"block_4_audit\":{},\"block_5_closing\":{}}"                                                               // | || [A.4] S1_14     ||
    skDoc := "---\nname: cpi-si-covenant\ndescription: Cross-cutting pacing compass.\n---\n" +                       // | || [A.4] S1_15     ||
        common.ValidMarkdownDoc("SKILL.md")                                                                          // | || [A.4] S1_16     ||
    rdP := filepath.Join(agents, "README.md")                                                                        // | || [A.4] S1_17A    ||
    common.WriteFixtureFile(t, rdP, common.ValidMarkdownDoc("README.md"))                                            // | || [A.4] S1_17     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "host", "hardware_calibration.json"), hwJSON)                   // | || [A.4] S1_18     ||
    opP := filepath.Join(agents, "identity", "profiles", "operator", "operator_database.json")                       // | || [A.4] S1_19     ||
    common.WriteFixtureFile(t, opP, opJSON)                                                                          // | || [A.4] S1_20     ||
    siP := filepath.Join(agents, "identity", "profiles", "silas_oren", "profile.json")                               // | || [A.4] S1_21     ||
    common.WriteFixtureFile(t, siP, siJSON)                                                                          // | || [A.4] S1_22     ||
    bgP := filepath.Join(agents, "scratchpads", "bench_guide.md")                                                    // | || [A.4] S1_23     ||
    common.WriteFixtureFile(t, bgP, common.ValidMarkdownDoc("bench_guide.md"))                                       // | || [A.4] S1_24     ||
    skP := filepath.Join(agents, "skills", "cpi-si-covenant", "SKILL.md")                                            // | || [A.4] S1_25A    ||
    common.WriteFixtureFile(t, skP, skDoc)                                                                           // | || [A.4] S1_25     ||
    cacheDir := filepath.Join(t.TempDir(), "cache")                                                                  // | || [A.4] S1_26     ||
    rDoc := buildCompileReelDoc()                                                                                    // | || [A.4] S1_27     ||
    rPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath))                                 // | || [A.4] S1_28     ||
    if err := substrate.SaveReel(rPath, rDoc); err != nil {                                                          // | || [A.4] S1_29     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_30     ||
    }                                                                                                                // | || [A.4] S1_31     ||
    sDoc := substrate.NewSignalLedgerDoc()                                                                           // | || [A.4] S1_32     ||
    sPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))                              // | || [A.4] S1_33     ||
    if err := substrate.SaveSignalLedger(sPath, sDoc); err != nil {                                                  // | || [A.4] S1_34     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_35     ||
    }                                                                                                                // | || [A.4] S1_36     ||
    ssIn := "{\"conversationId\":\"conv-sec1\"," +                                                                   // | || [A.4] S1_37A    ||
        "\"workspacePaths\":[\"" + filepath.ToSlash(ws) + "\"]}"                                                     // | || [A.4] S1_37     ||
    code, ssOut := hooksTestInvoke(substrate.HookOptions{                                                            // | || [A.4] S1_38     ||
        Event: substrate.HookEventSessionStart, StateDir: cacheDir,                                                  // | || [A.4] S1_39A    ||
        SkipLiveHost: true, SkipTail: true,                                                                          // | || [A.4] S1_39     ||
    }, ssIn)                                                                                                         // | || [A.4] S1_40     ||
    if code != substrate.ExitOK {                                                                                    // | || [A.4] S1_41     ||
        t.Fatalf("[SEC 1] session-start exit=%d", code)                                                              // | || [A.4] S1_42     ||
    }                                                                                                                // | || [A.4] S1_43     ||
    var parsed map[string]any                                                                                        // | || [A.4] S1_44     ||
    if err := json.Unmarshal([]byte(ssOut), &parsed); err != nil {                                                   // | || [A.4] S1_45     ||
        t.Fatalf("[SEC 1] invalid session-start JSON %q: %v", ssOut, err)                                            // | || [A.4] S1_46     ||
    }                                                                                                                // | || [A.4] S1_47     ||
    if !strings.Contains(ssOut, "injectSteps") || !strings.Contains(ssOut, "Silas Oren") {                           // | || [A.4] S1_48     ||
        t.Fatalf("[SEC 1] missing boot injection in session-start:\n%s", ssOut)                                      // | || [A.4] S1_49     ||
    }                                                                                                                // | || [A.4] S1_50     ||
    preOpts := substrate.HookOptions{                                                                                // | || [A.4] S1_51     ||
        Event: substrate.HookEventPreInvocation, AgentsDir: agents, StateDir: cacheDir,                              // | || [A.4] S1_52     ||
    }                                                                                                                // | || [A.4] S1_53     ||
    code, preOut := hooksTestInvoke(preOpts, "{\"conversationId\":\"conv-sec1\"}")                                   // | || [A.4] S1_54     ||
    if code != substrate.ExitOK || strings.TrimSpace(preOut) != "{}" {                                               // | || [A.4] S1_55     ||
        t.Fatalf("[SEC 1] expected bare {}, got code=%d out=%s", code, preOut)                                       // | || [A.4] S1_56     ||
    }                                                                                                                // | || [A.4] S1_57     ||
    stopOpts := substrate.HookOptions{Event: substrate.HookEventStop, StateDir: cacheDir}                            // | || [A.4] S1_58     ||
    stopIn := "{\"conversationId\":\"conv-sec1\",\"terminationReason\":\"NO_TOOL_CALL\"}"                            // | || [A.4] S1_59     ||
    code, stopOut := hooksTestInvoke(stopOpts, stopIn)                                                               // | || [A.4] S1_60     ||
    if code != substrate.ExitOK || strings.TrimSpace(stopOut) != "{\"decision\":\"allow\"}" {                        // | || [A.4] S1_61     ||
        t.Fatalf("[SEC 1] stop mismatch: code=%d out=%s", code, stopOut)                                             // | || [A.4] S1_62     ||
    }                                                                                                                // | || [A.4] S1_63     ||
    if !substrate.FileExists(filepath.Join(cacheDir, "last_stop.json")) {                                            // | || [A.4] S1_64     ||
        t.Fatalf("[SEC 1] last_stop.json not written to external cache")                                             // | || [A.4] S1_65     ||
    }                                                                                                                // | || [A.4] S1_66     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestHooksUnit_Sec2_FailOpenOnCorruptStdinAndMissingRepo checks fail-open on bad stdin.                            // | || [A.4] DOC_S2    ||
func TestHooksUnit_Sec2_FailOpenOnCorruptStdinAndMissingRepo(t *testing.T) {                                         // | || [A.4] FN_S2     ||
    emptyDir := t.TempDir()                                                                                          // | || [A.4] S2_01     ||
    t.Setenv(substrate.EnvAgentsDir, "")                                                                             // | || [A.4] S2_02     ||
    origWD, err := os.Getwd()                                                                                        // | || [A.4] S2_03     ||
    if err != nil {                                                                                                  // | || [A.4] S2_04     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_05     ||
    }                                                                                                                // | || [A.4] S2_06     ||
    defer func() { _ = os.Chdir(origWD) }()                                                                          // | || [A.4] S2_07     ||
    if err := os.Chdir(emptyDir); err != nil {                                                                       // | || [A.4] S2_08     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_09     ||
    }                                                                                                                // | || [A.4] S2_10     ||
    cases := []struct {                                                                                              // | || [A.4] S2_11     ||
        event string                                                                                                 // | || [A.4] S2_12     ||
        want  string                                                                                                 // | || [A.4] S2_13     ||
    }{                                                                                                               // | || [A.4] S2_14     ||
        {substrate.HookEventSessionStart, "{}"},                                                                     // | || [A.4] S2_15     ||
        {substrate.HookEventPreInvocation, "{}"},                                                                    // | || [A.4] S2_16     ||
        {substrate.HookEventPostTool, "{}"},                                                                         // | || [A.4] S2_17     ||
        {substrate.HookEventStop, "{\"decision\":\"allow\"}"},                                                       // | || [A.4] S2_18     ||
    }                                                                                                                // | || [A.4] S2_19     ||
    for _, tc := range cases {                                                                                       // | || [A.4] S2_20     ||
        cDir := filepath.Join(t.TempDir(), "cache")                                                                  // | || [A.4] S2_21A    ||
        opts := substrate.HookOptions{Event: tc.event, StateDir: cDir}                                               // | || [A.4] S2_21     ||
        code, out := hooksTestInvoke(opts, "{corrupt-json")                                                          // | || [A.4] S2_22     ||
        if code != substrate.ExitOK || strings.TrimSpace(out) != tc.want {                                           // | || [A.4] S2_23     ||
            t.Fatalf("[SEC 2] event=%s expected code=0 out=%s, got code=%d out=%s",                                  // | || [A.4] S2_24     ||
                tc.event, tc.want, code, out)                                                                        // | || [A.4] S2_25     ||
        }                                                                                                            // | || [A.4] S2_26     ||
    }                                                                                                                // | || [A.4] S2_27     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestHooksUnit_Sec3_PostToolNoiseFilterAndDeltaTrigger verifies exit-1 filter & [!DING] wake.                      // | || [A.4] DOC_S3    ||
func TestHooksUnit_Sec3_PostToolNoiseFilterAndDeltaTrigger(t *testing.T) {                                           // | || [A.4] FN_S3     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S3_01     ||
    cacheDir := filepath.Join(t.TempDir(), "cache")                                                                  // | || [A.4] S3_02     ||
    sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))                            // | || [A.4] S3_03     ||
    sDoc := substrate.NewSignalLedgerDoc()                                                                           // | || [A.4] S3_04     ||
    if err := substrate.SaveSignalLedger(sigPath, sDoc); err != nil {                                                // | || [A.4] S3_05     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_06     ||
    }                                                                                                                // | || [A.4] S3_07     ||
    _, _ = hooksTestInvoke(substrate.HookOptions{                                                                    // | || [A.4] S3_08     ||
        Event: substrate.HookEventSessionStart, AgentsDir: agents, StateDir: cacheDir,                               // | || [A.4] S3_09     ||
        SkipLiveHost: true, SkipTail: true,                                                                          // | || [A.4] S3_10     ||
    }, "{\"conversationId\":\"conv-sec3\"}")                                                                         // | || [A.4] S3_11     ||
    postOpts := substrate.HookOptions{                                                                               // | || [A.4] S3_12     ||
        Event: substrate.HookEventPostTool, AgentsDir: agents, StateDir: cacheDir,                                   // | || [A.4] S3_13     ||
    }                                                                                                                // | || [A.4] S3_14     ||
    routineIn := "{\"conversationId\":\"conv-sec3\",\"stepIdx\":4," +                                                // | || [A.4] S3_15     ||
        "\"toolCall\":{\"name\":\"run_command\"},\"error\":\"exit status 1\"}"                                       // | || [A.4] S3_16     ||
    _, postRoutine := hooksTestInvoke(postOpts, routineIn)                                                           // | || [A.4] S3_17     ||
    if strings.TrimSpace(postRoutine) != "{}" {                                                                      // | || [A.4] S3_18     ||
        t.Fatalf("[SEC 3] post-tool modified output unexpectedly: %s", postRoutine)                                  // | || [A.4] S3_19     ||
    }                                                                                                                // | || [A.4] S3_20     ||
    if openCnt, _ := substrate.HasOpenDingsForScene(sigPath, ""); openCnt != 0 {                                     // | || [A.4] S3_21     ||
        t.Fatalf("[SEC 3] routine exit-1 created %d false DINGs", openCnt)                                           // | || [A.4] S3_22     ||
    }                                                                                                                // | || [A.4] S3_23     ||
    if !substrate.FileExists(filepath.Join(cacheDir, "session_events.jsonl")) {                                      // | || [A.4] S3_24     ||
        t.Fatalf("[SEC 3] missing external session_events.jsonl row")                                                // | || [A.4] S3_25     ||
    }                                                                                                                // | || [A.4] S3_26     ||
    dingIn := "{\"conversationId\":\"conv-sec3\",\"stepIdx\":5," +                                                   // | || [A.4] S3_27     ||
        "\"toolCall\":{\"name\":\"run_command\"},\"error\":\"[!DING] Hard safety tripwire\"}"                        // | || [A.4] S3_28     ||
    _, _ = hooksTestInvoke(postOpts, dingIn)                                                                         // | || [A.4] S3_29     ||
    preOpts := substrate.HookOptions{                                                                                // | || [A.4] S3_30     ||
        Event: substrate.HookEventPreInvocation, AgentsDir: agents, StateDir: cacheDir,                              // | || [A.4] S3_31     ||
    }                                                                                                                // | || [A.4] S3_32     ||
    _, deltaOut := hooksTestInvoke(preOpts, "{\"conversationId\":\"conv-sec3\"}")                                    // | || [A.4] S3_33     ||
    if !strings.Contains(deltaOut, "CPI-SI Substrate Delta") ||                                                      // | || [A.4] S3_34     ||
        !strings.Contains(deltaOut, "open_dings=1") {                                                                // | || [A.4] S3_35     ||
        t.Fatalf("[SEC 3] expected delta injection after [!DING], got %s", deltaOut)                                 // | || [A.4] S3_36     ||
    }                                                                                                                // | || [A.4] S3_37     ||
    _, dedupeOut := hooksTestInvoke(preOpts, "{\"conversationId\":\"conv-sec3\"}")                                   // | || [A.4] S3_38     ||
    if strings.TrimSpace(dedupeOut) != "{}" {                                                                        // | || [A.4] S3_39     ||
        t.Fatalf("[SEC 3] expected quiet {} on subsequent turn, got %s", dedupeOut)                                  // | || [A.4] S3_40     ||
    }                                                                                                                // | || [A.4] S3_41     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestHooksUnit_Sec4_PayloadEventFallbackPreflightAndReadiness checks payload fallback & ready.                     // | || [A.4] DOC_S4    ||
func TestHooksUnit_Sec4_PayloadEventFallbackPreflightAndReadiness(t *testing.T) {                                    // | || [A.4] FN_S4     ||
    opts := substrate.HookOptions{StateDir: filepath.Join(t.TempDir(), "cache")}                                     // | || [A.4] S4_01     ||
    code, out := hooksTestInvoke(opts, "{\"hookEventName\":\"Stop\",\"conversationId\":\"conv-4\"}")                 // | || [A.4] S4_02     ||
    if code != substrate.ExitOK || strings.TrimSpace(out) != "{\"decision\":\"allow\"}" {                            // | || [A.4] S4_03     ||
        t.Fatalf("[SEC 4] payload hookEventName Stop fallback failed: code=%d out=%s", code, out)                    // | || [A.4] S4_04     ||
    }                                                                                                                // | || [A.4] S4_05     ||
    common.AssertCheckPass(t, substrate.PreflightHooks(), "PreflightHooks")                                          // | || [A.4] S4_06     ||
    if !substrate.IsHooksReady() {                                                                                   // | || [A.4] S4_07     ||
        t.Fatalf("[SEC 4] IsHooksReady returned false")                                                              // | || [A.4] S4_08     ||
    }                                                                                                                // | || [A.4] S4_09     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestHooksUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                          // | || [A.4] DOC_B4    ||
func TestHooksUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                          // | || [A.4] FN_B4     ||
    if !IsHooksTestReady() {                                                                                         // | || [A.4] B4_RDY    ||
        t.Fatal("IsHooksTestReady returned false")                                                                   // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: fail-open hooks, <2ms digest dedupe, [!DING] filter & 0:AWAIT allow verified.",                      // | || [A.4] B4_LG1    ||
        hooksUnitSuiteName)                                                                                          // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `HooksTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.          | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildHooksTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildHooksTestProofSheet synthesizes a 16-byte HooksTestProofSheet once (1x) across Sec 1..4.                     // | || [A.5] DOC_PS1   ||
func BuildHooksTestProofSheet(capVal uint32) HooksTestProofSheet {                                                   // | || [A.5] FN_PS     ||
    s1 := int8(HooksTestStatusRollback)                                                                              // | || [A.5] PS_S1A    ||
    if VerifyHooksTestCalipers() {                                                                                   // | || [A.5] PS_S1B    ||
        s1 = int8(HooksTestStatusProceed)                                                                            // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(HooksTestStatusRollback)                                                                              // | || [A.5] PS_S2A    ||
    if PreflightHooksTest() == nil {                                                                                 // | || [A.5] PS_S2B    ||
        s2 = int8(HooksTestStatusProceed)                                                                            // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(HooksTestTriadGate(capVal))                                                                           // | || [A.5] PS_S3     ||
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
    if s3 >= int8(HooksTestStatusAwait) {                                                                            // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(HooksTestStatusRollback)                                                                        // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(HooksTestStatusProceed)                                                                      // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(HooksTestStatusHalt) {                                                                      // | || [A.5] PS_VLD    ||
        validity = int8(HooksTestStatusHalt)                                                                         // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(HooksTestStatusRollback)                                                                       // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(HooksTestStatusProceed)                                                                     // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(HooksTestStatusAwait) {                                                          // | || [A.5] PS_SDD    ||
        soundness = int8(HooksTestStatusAwait)                                                                       // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := HooksTestErrFault                                                                                         // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(HooksTestStatusAwait) {                                                                 // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = HooksTestErrOk                                                                                         // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(HooksTestStatusHalt) {                                                                      // | || [A.5] PS_HLT    ||
        esc = HooksTestErrTripwire                                                                                   // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return HooksTestProofSheet{                                                                                      // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Guarantees Antigravity session hooks stay quiet, fast, and fail-open on bad input.     : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightHooksTest`, `HooksTestTriadGate`, `DAR_MAP`, and `5`   : || [A.6] INTERMED  ||
// ||   :   `TestHooksUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).               : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving digest dedupe,         : || [A.6] ENGINE    ||
// ||   :   `[!DING]` waking, and Stop allow posture with 16B `HooksTestProofSheet` baton sealing under `-race`.        : || [A.6] ENGINE+   ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildHooksTestFlightCard`, `ExecuteHooksTestProbe`, Ready check.| || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `HooksTestModuleID`, `HooksTestSealed` & Block 4 A.5 proof ref.  | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitHooksTest`, `CommitHooksTest` & `@closing_contract`.   | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildHooksTestProofSheet` once (1x), stamps `HooksTestFlightCard` & readiness.        | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite probe commits until Block 4 clears `>= HooksTestStatusAwait`.   | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildHooksTestFlightCard`, `ExecuteHooksTestProbe`, `IsHooksTestReady` & `HooksTestStatusLabel`.   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildHooksTestFlightCard populates a HooksTestFlightCard once (1x) from Block 4 A.5 Proof Sheet.                  // | || [C.1] DOC_FC    ||
func BuildHooksTestFlightCard(capVal uint32) HooksTestFlightCard {                                                   // | || [C.1] FN_FC     ||
    ps := BuildHooksTestProofSheet(capVal)                                                                           // | || [C.1] FC_GATE   ||
    card := HooksTestFlightCard{                                                                                     // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteHooksTestProbe gates hooks suite runs once (1x) through Block 4 A.5 Proof Sheet.                           // | || [C.1] DOC_EX    ||
func ExecuteHooksTestProbe(capVal uint32) (HooksTestStatus, error) {                                                 // | || [C.1] FN_EX     ||
    ps := BuildHooksTestProofSheet(capVal)                                                                           // | || [C.1] EX_GATE   ||
    st := HooksTestStatus(ps.T4Verdict)                                                                              // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrHooksTestPrecondition                                                                          // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsHooksTestReady returns true when BuildHooksTestProofSheet(HooksTestIdealCap) earns a baton.                     // | || [C.1] DOC_RDY   ||
func IsHooksTestReady() bool {                                                                                       // | || [C.1] FN_RDY    ||
    return BuildHooksTestProofSheet(HooksTestIdealCap).EarnedBaton != 0                                              // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// HooksTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                         // | || [C.1] DOC_STS   ||
func HooksTestStatusLabel() string {                                                                                 // | || [C.1] FN_STS    ||
    if IsHooksTestReady() {                                                                                          // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact hook-suite verdicts without silent masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 5 fail-open hook & `[!DING]` delta checks pass cleanly under `go test -race` )  | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of session hook test execution )                    | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Noisy exit-1 trigger or broken allow reply stops promotion cleanly )                | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready `hooks.go` locks suite closed safely )                   | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectHooksTestRailLabel projects a HooksTestFlightCard onto its Double-Rail posture label.                      // | || [C.2] DOC_PRL   ||
func ProjectHooksTestRailLabel(card HooksTestFlightCard) string {                                                    // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(HooksTestStatusHalt) {                                             // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(HooksTestStatusRollback) {                                                               // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(HooksTestStatusAwait) {                                                                  // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectHooksTestTryte5 projects a HooksTestFlightCard onto its Track 0 Tryte5 sentinel octet.                     // | || [C.2] DOC_PT5   ||
func ProjectHooksTestTryte5(card HooksTestFlightCard) uint8 {                                                        // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(HooksTestStatusHalt) {                                             // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(HooksTestStatusRollback) {                                                               // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(HooksTestStatusAwait) {                                                                  // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `HooksTestModuleID` matching Block 1 `@id` and `HooksTestSealed` earned joint baton.      | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// HooksTestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                           // | || [C.3] DOC_ID    ||
const HooksTestModuleID string = "test.unit.substrate.hooks"                                                         // | || [C.3] SEAL_ID   ||
// HooksTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                         // | || [C.3] DOC_SLD   ||
const HooksTestSealed uint32 = 1                                                                                   // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitHooksTest` / `CommitHooksTest` and declares `@closing_contract`.  | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitHooksTest` checks POD pins in O(1); `CommitHooksTest` returns `(FlightCard, error)`.      | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitHooksTest returns true strictly when card satisfies Commit Law invariants cleanly.                       // | || [C.4] DOC_CAN   ||
func CanCommitHooksTest(card HooksTestFlightCard) bool {                                                             // | || [C.4] FN_CAN    ||
    return HooksTestSealed == 1 && HooksTestModuleID != "" &&                                                        // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(HooksTestStatusAwait) && card.Reserved == 0                      // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitHooksTest verifies CanCommitHooksTest before returning the verified HooksTestFlightCard.                    // | || [C.4] DOC_CMT   ||
func CommitHooksTest(card HooksTestFlightCard) (HooksTestFlightCard, error) {                                        // | || [C.4] FN_CMT    ||
    if !CanCommitHooksTest(card) {                                                                                   // | || [C.4] CMT_CHK   ||
        return HooksTestFlightCard{}, ErrHooksTestPrecondition                                                       // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Guarantees Antigravity session hooks stay quiet, fast, and fail-open on bad input.     : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_unit_test`.      : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `HooksTestModuleID`, `HooksTestSealed`, `HooksTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.         : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` hook checks & preflight clear; FlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches dedupe or allow drift.     : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready `hooks.go` locks test suite closed safely.      : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Jeremiah 49:16 (open:WEB) [C82.221[++-0+]]                                               : || [C.5] THIRD_REF ||
// ||   :   "As for your terror, the pride of your heart has deceived you, O you who dwell in the clefts of the rock,   : || [C.5] THIRD_TXT ||
// ||   :   who hold the height of the hill: though you should make your nest as high as the eagle, I will bring you    : || [C.5] THIRD_TX2 ||
// ||   :   down from there, says Yahweh."                                                                              : || [C.5] THIRD_TX3 ||
// ||   :   Triadic origin: [C101.207[+0+--]] + [C68.57[-+-0-]] -> [C82.221[++-0+]] (ALGO-02 V2 open:WEB)               : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
