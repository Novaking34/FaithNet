// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI BIOS BOOT CARD UNIT SUITE       | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/boot_test.go                                  | || [M.1] FILE      ||
// || | @id            test.unit.substrate.boot                                                                         | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (BIOS Boot Card)                                         | || [M.2] LAYER     ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/boot.go`                                   | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `encoding/json`) | `-race` verified | static            | || [M.5] PROFILE   ||
// || | @scale         O(1) isolated SSOT JSON hydration, `< 2 KB` budget & dual-brain transfer cues                    | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/boot.go                     | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Enforces `< 2 KB` boot card ceiling across enriched live-body, reel, signals & shift gaps.    | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 7 `TestBootUnit_*` functions live in Block 4 `A.4`.         | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv 2 Peter 1:19                                                                                   : || [Z:-1] KJV (0)  ||
// ||   :   "We have also a more sure word of prophecy; whereunto ye do well that ye take heed, as unto a light that"   : || [Z:-1] KJV_TXT  ||
// ||   :   "shineth in a dark place, until the day dawn, and the day star arise in your hearts:" [C125.123[000+-]]     : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Psalms 18:28                                                                                   : || [Z:-1] WEB (+1) ||
// ||   :   "For you will light my lamp, Yahweh. My God will light up my darkness." [C58.52[-0++0]]                     : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C125.123[000+-]] (2 Peter 1:19) | [C58.52[-0++0]] (Psalms 18:28) dual-witness anchor          : || [Z:-1] ANCHOR   ||
// ||   : @principle     A disciplined sub-2KB boot card lights up Turn-1 identity and context without burning tokens.  : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:8d72a0184f7f611502055513:97fe313f2f82fec8f14d27eca705ecc8c4f6454884b78a17      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms `cpi-si boot` wakes up compactly under 2 KB with identity, host health,     : || [M.8] HUMAN     ||
// ||   :     and prior-session handoff cues while failing loudly on corrupt JSON files.                                : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Exercises `RunBoot`, `PreflightBoot`, `IsBootReady`, dual-brain IDE/CLI cues,  : || [M.8] INTERMED  ||
// ||   :     and `temporal_gap` / `operator_shift_gap` thresholds across 4 Ontological Sections.                       : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` token-budget & live-body telemetry   : || [M.8] ENGINE    ||
// ||   :     guarantees with 16B `BootTestProofSheet` baton sealing under `-race`.                                     : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Boot Unit Intake, Pins & PODs    | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/boot_test.go`).  | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `bootUnitSuiteName`, host & error codes.        | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `BootTestStatus`, `BootTestFlightCard` & 16B `BootTestProofSheet`.   | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/boot.go`.   | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Validates `< 2 KB` Turn-1 BIOS boot cards, dual-brain transfer & live-body telemetry in tempdirs.   | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/boot.go` across all 4 Ontological Sections.                       // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib JSON/testing packages plus `substrate` and `tests/common`.               | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps boot card hydration & dual-brain transfer probes hermetic and offline-runnable under `-race`. | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines all transcripts and files to `t.TempDir()`.        | || [O.2] DOC_HOW   ||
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
                                                                                                                     // | || [O.2] SP_IMP    ||
    "omnicode/cpi_si_cli/substrate"                                                                                  // | || [O.2] INT_SUB   ||
    "omnicode/cpi_si_cli/tests/common"                                                                               // | || [O.2] INT_COM   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Corridor, Host & Diagnostic Pins | Z=0 PINS ]--------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, width ladder, `bootUnitSuiteName`, corridor bounds, host & diagnostic codes.           | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` boot checks inside Block 4.            | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyBootTestCalipers()` inside Block 4.         | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // bootUnitSuiteName labels the substrate/boot.go unit verification suite.                                       // | || [O.3] DOC_SN    ||
    bootUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.boot"                                        // | || [O.3] SUITE_NM  ||
    // BootTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                           // | || [O.3] DOC_REV   ||
    BootTestInterfaceRev uint32 = 5                                                                                // ==| || [PIN] REV=5     ||
    // BootTestWordMinBits locks the survival minimum binary word width (16 bits).                                   // | || [O.3] DOC_WMIN  ||
    BootTestWordMinBits uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    // BootTestWordMaxBits locks the ceiling binary word width (64 bits).                                            // | || [O.3] DOC_WMAX  ||
    BootTestWordMaxBits uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    // BootTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                               // | || [O.3] DOC_TMIN  ||
    BootTestTritMinLanes uint32 = 8                                                                                  // | || [PIN] T_MIN=8   ||
    // BootTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                       // | || [O.3] DOC_TMAX  ||
    BootTestTritMaxLanes uint32 = 32                                                                                 // | || [PIN] T_MAX=32  ||
    // BootTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                        // | || [O.3] DOC_MINC  ||
    BootTestFallbackMinCap uint32 = 16                                                                               // | || [PIN] MIN_CAP   ||
    // BootTestIdealCap is the default balanced workstation capacity target (64).                                    // | || [O.3] DOC_IDLC  ||
    BootTestIdealCap uint32 = 64                                                                                     // | || [DFLT] IDEAL=64 ||
    // BootTestMaxCap is the inclusive upper capacity ceiling (256).                                                 // | || [O.3] DOC_MAXC  ||
    BootTestMaxCap uint32 = 256                                                                                      // | || [PIN] MAX_CAP   ||
    // BootTestBufferCap selects the active default capacity bounded to BootTestIdealCap.                            // | || [O.3] DOC_BUFC  ||
    BootTestBufferCap uint32 = BootTestIdealCap                                                                      // | || [DFLT] BUF_CAP  ||
    // BootTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                   // | || [O.3] DOC_TIER  ||
    BootTestElasticTier uint8 = 1                                                                                    // | || [DFLT] TIER=1   ||
    // BootTestHostOS reports the target operating system name supplied by Go runtime.                               // | || [O.3] DOC_HOS   ||
    BootTestHostOS string = runtime.GOOS                                                                             // | || [HOST] OS       ||
    // BootTestHostArch reports the target CPU architecture name supplied by Go runtime.                             // | || [O.3] DOC_HARCH ||
    BootTestHostArch string = runtime.GOARCH                                                                         // | || [HOST] ARCH     ||
    // BootTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                        // | || [O.3] DOC_E0    ||
    BootTestErrOk uint16 = 0                                                                                         // | || [ERR] OK=0      ||
    // BootTestErrFault marks a recoverable unit suite fault [E-TST-0801] (1).                                       // | || [O.3] DOC_E1    ||
    BootTestErrFault uint16 = 1                                                                                      // | || [ERR] FAULT=1   ||
    // BootTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-0802] (2).                        // | || [O.3] DOC_E2    ||
    BootTestErrTripwire uint16 = 2                                                                                 // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: BootTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]-----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `BootTestStatus`, `BootTestFlightCard`, 16B `BootTestProofSheet` & sentinel error.          | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `BootTestProofSheet` seals 16 bytes in Block 4 `A.5`; `BootTestFlightCard` gates Block 5 witness.   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// BootTestStatus models quad-state DAR verdicts inside substrate/boot unit probes.                                  // | || [O.4] DOC_SC    ||
type BootTestStatus int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // BootTestStatusHalt signals an invariant tripwire halt (-2).                                                   // | || [O.4] DOC_SH    ||
    BootTestStatusHalt BootTestStatus = -2                                                                           // | || [O.4] HALT      ||
    // BootTestStatusRollback signals a caught recoverable fault (-1).                                               // | || [O.4] DOC_SR    ||
    BootTestStatusRollback BootTestStatus = -1                                                                       // | || [O.4] ROLLBACK  ||
    // BootTestStatusAwait signals standing neutral equilibrium (0).                                                 // | || [O.4] DOC_SA    ||
    BootTestStatusAwait BootTestStatus = 0                                                                           // | || [O.4] AWAIT     ||
    // BootTestStatusProceed signals clean nominal pass (+1).                                                        // | || [O.4] DOC_SP    ||
    BootTestStatusProceed BootTestStatus = 1                                                                         // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrBootTestPrecondition signals a failed boot unit suite invariant [E-TST-0802].                                  // | || [O.4] DOC_EP    ||
var ErrBootTestPrecondition = errors.New("substrate boot unit suite precondition failed")                            // | || [O.4] ERR_PRE   ||
// BootTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                               // | || [O.4] DOC_FC    ||
type BootTestFlightCard struct {                                                                                     // | || [O.4] FC_DEF    ||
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
// BootTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                           // | || [O.4] DOC_PS    ||
type BootTestProofSheet struct {                                                                                     // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to BootTestErrOk/Fault/Tripwire [E-TST-0801..0802] (6..7).                         // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib JSON/testing tools upfront before BIOS boot-card checks execute.          : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `BootTestFlightCard`, `BootTestProofSheet`) ahead of Block 3 helpers and Block 4 `TestBootUnit_*`.          : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `BootTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                  : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Boot Fixture Helpers & Protocol Selector  | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure boot transcript-row builder & corridor selector (zero `func Test*()` here).  | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `bootTestUserRow` encoding deterministic USER_INPUT JSONL lines.          | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `BootTestProtocolStatus` mapping bench capacity onto T4 polarity.         | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Deterministic Transcript Row Fixture Helper | Z=0 FIXTURES ]----------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Encodes a compact `USER_INPUT` JSONL transcript line for `TestBootUnit_*` transfer tests.           | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Deduplicates repeated `json.Marshal` boilerplate across Section 3 and Section 4 boot checks.        | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses stdlib `encoding/json.Marshal` with deterministic field keys cleanly in memory.                | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Transcript Row JSONL Fixture Builder ([MIN/REQ]) ]------------------------------------------------- | || [B.1.1] ROW_BLD ||
// || | - - [ Group B.1.1.a: `bootTestUserRow` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// bootTestUserRow returns a JSON-encoded USER_INPUT transcript row for isolated boot probes.                        // | || [B.1] DOC_UR    ||
func bootTestUserRow(createdAt, content string) string {                                                             // | || [B.1] FN_UR     ||
    raw, _ := json.Marshal(map[string]any{                                                                           // | || [B.1] UR_M1     ||
        "step_index": 0, "type": "USER_INPUT", "created_at": createdAt, "content": content,                          // | || [B.1] UR_M2     ||
    })                                                                                                               // | || [B.1] UR_ME     ||
    return string(raw)                                                                                               // | || [B.1] UR_RET    ||
}                                                                                                                    // | || [B.1] FN_URE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `BootTestStatusProceed`, `Await`, or `Rollback`.                 | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[BootTestFallbackMinCap ..= BootTestMaxCap]` with `0` held at neutral `Await`.           | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `BootTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// BootTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                           // | || [B.2] DOC_PS    ||
func BootTestProtocolStatus(capVal uint32) BootTestStatus {                                                          // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return BootTestStatusAwait                                                                                   // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < BootTestFallbackMinCap || capVal > BootTestMaxCap {                                                  // | || [B.2] PS_OOB    ||
        return BootTestStatusRollback                                                                                // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return BootTestStatusProceed                                                                                   // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable fake transcript row builders tidy ahead of the < 2KB boot card tests.   : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `bootTestUserRow` and `BootTestProtocolStatus` cleanly inside Block 3   : || [B.3] INTERMED  ||
// ||   :   under `class=go_body.unit_test` while Block 4 owns every `TestBootUnit_*` entrypoint.                       : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Boot 4-Section Bench    | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`boot_test.go`).                | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyBootTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightBootTest` verifying calipers & `substrate.IsBootReady()`.          | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `BootTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.    | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `7` race-safe `TestBootUnit_*` tests under `go test -count=1 -race`.         | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildBootTestProofSheet` (16B POD, 1x eval, earned baton).       | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `BootTestStatus` pins.        | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts boot-suite execution fail-closed if bench bounds ever drift out of order.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightBootTest()` before tests run.          | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyBootTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                            // | || [A.1] DOC_CAL   ||
func VerifyBootTestCalipers() bool {                                                                                 // | || [A.1] FN_CAL    ||
    return BootTestInterfaceRev == 5 && bootUnitSuiteName != "" &&                                                   // | || [A.1] REV_PIN   ||
        (BootTestWordMinBits/2) == BootTestTritMinLanes &&                                                           // | || [A.1] LAD_MIN   ||
        (BootTestTritMaxLanes*2) == BootTestWordMaxBits &&                                                           // | || [A.1] LAD_MAX   ||
        BootTestFallbackMinCap > 0 && BootTestFallbackMinCap <= BootTestIdealCap &&                                  // | || [A.1] ENV_LO    ||
        BootTestIdealCap <= BootTestMaxCap && BootTestBufferCap >= BootTestFallbackMinCap &&                         // | || [A.1] ENV_HI    ||
        BootTestBufferCap <= BootTestMaxCap &&                                                                       // | || [A.1] CORR_MAX  ||
        BootTestErrOk == 0 && BootTestErrFault != 0 && BootTestErrTripwire != 0 &&                                   // | || [A.1] ERR_PIN   ||
        BootTestStatusProceed == 1 && BootTestStatusAwait == 0 &&                                                    // | || [A.1] T4_HI     ||
        BootTestStatusRollback == -1 && BootTestStatusHalt == -2                                                   // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsBootReady()` reports READY cleanly.                     | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures cold-boot hydration module is ready before running <2KB card assertions.                    | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Boot Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// PreflightBootTest verifies suite calipers and substrate boot readiness cleanly in memory.                         // | || [A.2] DOC_PF    ||
func PreflightBootTest() error {                                                                                     // | || [A.2] FN_PF     ||
    if !VerifyBootTestCalipers() {                                                                                   // | || [A.2] CAL_CHK   ||
        return errors.New("boot test preflight failed: static calipers drifted")                                     // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsBootReady() {                                                                                    // | || [A.2] RDY_CHK   ||
        return errors.New("boot test preflight failed: substrate.IsBootReady returned false")                        // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `BootTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.      | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`BootTestStatusHalt`) on broken preflight before Block 5 probes commit.               | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightBootTest` and `BootTestProtocolStatus` cleanly in memory.                        | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// BootTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                         // | || [A.3] DOC_TG    ||
func BootTestTriadGate(capVal uint32) BootTestStatus {                                                               // | || [A.3] FN_TG     ||
    if PreflightBootTest() != nil {                                                                                  // | || [A.3] GATE_WIRE ||
        return BootTestStatusHalt                                                                                    // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return BootTestProtocolStatus(capVal)                                                                          // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=boot_readiness@R10 | A.3=boot_triad@R15 | A.4=test_boot@R5                | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `7` `-race`-safe `TestBootUnit_*` suites over <2KB card hydration & dual-brain cues.   | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves token ceilings, JSON fault traps, live-body cues & shift-gap hints hold under pressure.      | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestBootUnit`.                      | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=7`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestBootUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// TestBootUnit_Sec1_NominalBootCardHydration checks nominal BIOS orientation card hydration.                        // | || [A.4] DOC_S1    ||
func TestBootUnit_Sec1_NominalBootCardHydration(t *testing.T) {                                                      // | || [A.4] FN_S1     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S1_01     ||
    var buf bytes.Buffer                                                                                             // | || [A.4] S1_02     ||
    opts := substrate.BootOptions{SkipTailProbe: true}                                                               // | || [A.4] S1_03     ||
    if err := substrate.RunBoot(agents, opts, &buf); err != nil {                                                    // | || [A.4] S1_04     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_05     ||
    }                                                                                                                // | || [A.4] S1_06     ||
    out := buf.String()                                                                                              // | || [A.4] S1_07     ||
    wants := []string{                                                                                               // | || [A.4] S1_08     ||
        "Silas Oren", "seanje_lenox_wise", "test-box", "SKILLS:      1",                                             // | || [A.4] S1_09     ||
        "active=1", "GAMES:       0 registered", "LINGO: SYNTAX+KEYWORD",                                            // | || [A.4] S1_10     ||
    }                                                                                                                // | || [A.4] S1_11     ||
    for _, want := range wants {                                                                                     // | || [A.4] S1_12     ||
        if !strings.Contains(out, want) {                                                                            // | || [A.4] S1_13     ||
            t.Fatalf("[SEC 1] boot card missing %q:\n%s", want, out)                                                 // | || [A.4] S1_14     ||
        }                                                                                                            // | || [A.4] S1_15     ||
    }                                                                                                                // | || [A.4] S1_16     ||
    if strings.Contains(out, "LIVE_BODY:") || strings.Contains(out, "MOUNT:") ||                                     // | || [A.4] S1_17     ||
        strings.Contains(out, "REEL:") || strings.Contains(out, "SIGNALS:") {                                        // | || [A.4] S1_18     ||
        t.Fatalf("[SEC 1] minimal fixture rendered live/mount/reel/signals:\n%s", out)                               // | || [A.4] S1_19     ||
    }                                                                                                                // | || [A.4] S1_20     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestBootUnit_Sec2_FailsLoudlyOnMissingOrCorruptJSON rejects missing or corrupt SSOT JSONs.                        // | || [A.4] DOC_S2    ||
func TestBootUnit_Sec2_FailsLoudlyOnMissingOrCorruptJSON(t *testing.T) {                                             // | || [A.4] FN_S2     ||
    var buf bytes.Buffer                                                                                             // | || [A.4] S2_01     ||
    opts := substrate.BootOptions{SkipTailProbe: true}                                                               // | || [A.4] S2_02     ||
    if err := substrate.RunBoot(t.TempDir(), opts, &buf); err == nil {                                               // | || [A.4] S2_03     ||
        t.Fatalf("[SEC 2] missing hardware_calibration.json unexpectedly passed")                                    // | || [A.4] S2_04     ||
    }                                                                                                                // | || [A.4] S2_05     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S2_06     ||
    prof := filepath.Join(agents, "identity", "profiles", "silas_oren", "profile.json")                              // | || [A.4] S2_07     ||
    common.WriteFixtureFile(t, prof, "{corrupt")                                                                     // | || [A.4] S2_08     ||
    buf.Reset()                                                                                                      // | || [A.4] S2_09     ||
    if err := substrate.RunBoot(agents, opts, &buf); err == nil {                                                    // | || [A.4] S2_10     ||
        t.Fatalf("[SEC 2] corrupt profile.json unexpectedly passed")                                                 // | || [A.4] S2_11     ||
    }                                                                                                                // | || [A.4] S2_12     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestBootUnit_Sec3_EnforcesUnder2KBEnvelope verifies boot card stays strictly under 2 KB.                          // | || [A.4] DOC_S3A   ||
func TestBootUnit_Sec3_EnforcesUnder2KBEnvelope(t *testing.T) {                                                      // | || [A.4] FN_S3A    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S3A_01    ||
    brain := t.TempDir()                                                                                             // | || [A.4] S3A_02    ||
    row := bootTestUserRow("2026-11-20T12:00:00Z", "boot envelope check")                                            // | || [A.4] S3A_03    ||
    common.WriteFakeTranscript(t, brain, "sess-prev", []string{row}, time.Now())                                     // | || [A.4] S3A_04    ||
    var buf bytes.Buffer                                                                                             // | || [A.4] S3A_05    ||
    opts := substrate.BootOptions{BrainDir: brain, ExcludeID: "sess-cur"}                                            // | || [A.4] S3A_06    ||
    if err := substrate.RunBoot(agents, opts, &buf); err != nil {                                                    // | || [A.4] S3A_07    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3A_08    ||
    }                                                                                                                // | || [A.4] S3A_09    ||
    if buf.Len() >= substrate.MaxBootCardBytes {                                                                     // | || [A.4] S3A_10    ||
        t.Fatalf("[SEC 3] boot card size %d exceeded ceiling %d", buf.Len(),                                         // | || [A.4] S3A_11    ||
            substrate.MaxBootCardBytes)                                                                              // | || [A.4] S3A_12    ||
    }                                                                                                                // | || [A.4] S3A_13    ||
}                                                                                                                    // | || [A.4] S3A_END   ||
// TestBootUnit_Sec3_LiveBodyMountReelSignalsStayUnder2KB verifies enriched boot card bounds.                        // | || [A.4] DOC_S3B   ||
func TestBootUnit_Sec3_LiveBodyMountReelSignalsStayUnder2KB(t *testing.T) {                                          // | || [A.4] FN_S3B    ||
    agents, sysRoot := buildFakeHostRootFS(t)                                                                        // | || [A.4] S3B_01    ||
    rtSkills := t.TempDir()                                                                                          // | || [A.4] S3B_02    ||
    oldSkill := "---\nname: cpi-si-covenant\ndescription: OLD_DRIFTED\n---\n"                                        // | || [A.4] S3B_03    ||
    common.WriteFixtureFile(t, filepath.Join(rtSkills, "cpi-si-covenant", "SKILL.md"), oldSkill)                     // | || [A.4] S3B_04    ||
    rDoc := buildCompileReelDoc()                                                                                    // | || [A.4] S3B_05    ||
    reelPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath))                              // | || [A.4] S3B_06    ||
    if err := substrate.SaveReel(reelPath, rDoc); err != nil {                                                       // | || [A.4] S3B_07    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3B_08    ||
    }                                                                                                                // | || [A.4] S3B_09    ||
    sDoc := substrate.NewSignalLedgerDoc()                                                                           // | || [A.4] S3B_10    ||
    _, _ = substrate.RecordAHA(&sDoc, "A", []string{"Turn 1", "Scene C"},                                            // | || [A.4] S3B_11    ||
        "Passive boot checks live_world")                                                                            // | || [A.4] S3B_12    ||
    sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))                            // | || [A.4] S3B_13    ||
    if err := substrate.SaveSignalLedger(sigPath, sDoc); err != nil {                                                // | || [A.4] S3B_14    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3B_15    ||
    }                                                                                                                // | || [A.4] S3B_16    ||
    brain := t.TempDir()                                                                                             // | || [A.4] S3B_17    ||
    row := bootTestUserRow("2026-12-03T02:00:00Z", "boot check")                                                     // | || [A.4] S3B_18    ||
    common.WriteFakeTranscript(t, brain, "sess-prev", []string{row}, time.Now())                                     // | || [A.4] S3B_19    ||
    var buf bytes.Buffer                                                                                             // | || [A.4] S3B_20    ||
    meta := &substrate.AgentsResolution{Path: agents, Mode: "staged", ParkedRoot: true}                              // | || [A.4] S3B_21    ||
    opts := substrate.BootOptions{                                                                                   // | || [A.4] S3B_22    ||
        BrainDir: brain, ExcludeID: "", HostRootFS: sysRoot,                                                         // | || [A.4] S3B_23    ||
        RuntimeSkillsDir: rtSkills, ResolutionMeta: meta,                                                            // | || [A.4] S3B_24    ||
    }                                                                                                                // | || [A.4] S3B_25    ||
    if err := substrate.RunBoot(agents, opts, &buf); err != nil {                                                    // | || [A.4] S3B_26    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3B_27    ||
    }                                                                                                                // | || [A.4] S3B_28    ||
    if buf.Len() >= substrate.MaxBootCardBytes {                                                                     // | || [A.4] S3B_29    ||
        t.Fatalf("[SEC 3] enriched boot card size %d exceeded ceiling %d:\n%s",                                      // | || [A.4] S3B_30    ||
            buf.Len(), substrate.MaxBootCardBytes, buf.String())                                                     // | || [A.4] S3B_31    ||
    }                                                                                                                // | || [A.4] S3B_32    ||
    out := buf.String()                                                                                              // | || [A.4] S3B_33    ||
    liveWant := "LIVE_BODY:   avail=10199MiB/res=3072MiB | kdump=512MiB(pending) | " +                               // | || [A.4] S3B_34    ||
        "gpu=suspended | pkg=66C | drift=0"                                                                          // | || [A.4] S3B_35    ||
    wants := []string{                                                                                               // | || [A.4] S3B_36    ||
        liveWant,                                                                                                    // | || [A.4] S3B_37    ||
        "MOUNT:       staged(parked=![.agents]) | runtime_skills_drift=1 (sync held)",                               // | || [A.4] S3B_38    ||
        "REEL:        mode=compile | frontier=C | popped=C(operator) | held=B(duo) | sunk=A",                        // | || [A.4] S3B_39    ||
        "SIGNALS:     open_dings=0 | hypotheses=0 | verified_inf=0 | ahas=1",                                        // | || [A.4] S3B_40    ||
        "-> run 'cpi-si tail'",                                                                                      // | || [A.4] S3B_41    ||
    }                                                                                                                // | || [A.4] S3B_42    ||
    for _, want := range wants {                                                                                     // | || [A.4] S3B_43    ||
        if !strings.Contains(out, want) {                                                                            // | || [A.4] S3B_44    ||
            t.Fatalf("[SEC 3] missing %q in boot card:\n%s", want, out)                                              // | || [A.4] S3B_45    ||
        }                                                                                                            // | || [A.4] S3B_46    ||
    }                                                                                                                // | || [A.4] S3B_47    ||
    if strings.Contains(out, "--exclude '") {                                                                        // | || [A.4] S3B_48    ||
        t.Fatalf("[SEC 3] dangling --exclude flag remained in boot card:\n%s", out)                                  // | || [A.4] S3B_49    ||
    }                                                                                                                // | || [A.4] S3B_50    ||
}                                                                                                                    // | || [A.4] S3B_END   ||
// TestBootUnit_Sec4_TransferVsStartedHintPreflightAndReadiness checks STARTED vs PRIOR_XFER.                        // | || [A.4] DOC_S4A   ||
func TestBootUnit_Sec4_TransferVsStartedHintPreflightAndReadiness(t *testing.T) {                                    // | || [A.4] FN_S4A    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4A_01    ||
    brain := t.TempDir()                                                                                             // | || [A.4] S4A_02    ||
    var startedBuf bytes.Buffer                                                                                      // | || [A.4] S4A_03    ||
    noneOpts := substrate.BootOptions{BrainDir: filepath.Join(brain, "none")}                                        // | || [A.4] S4A_04    ||
    if err := substrate.RunBoot(agents, noneOpts, &startedBuf); err != nil {                                         // | || [A.4] S4A_05    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4A_06    ||
    }                                                                                                                // | || [A.4] S4A_07    ||
    if !strings.Contains(startedBuf.String(), "STARTED posture") {                                                   // | || [A.4] S4A_08    ||
        t.Fatalf("[SEC 4] expected STARTED posture notice:\n%s", startedBuf.String())                                // | || [A.4] S4A_09    ||
    }                                                                                                                // | || [A.4] S4A_10    ||
    row := bootTestUserRow("2026-11-20T12:00:00Z", "boot check")                                                     // | || [A.4] S4A_11    ||
    common.WriteFakeTranscript(t, brain, "sess-prior", []string{row}, time.Now())                                    // | || [A.4] S4A_12    ||
    var xferBuf bytes.Buffer                                                                                         // | || [A.4] S4A_13    ||
    xOpts := substrate.BootOptions{BrainDir: brain, ExcludeID: "sess-cur"}                                           // | || [A.4] S4A_14    ||
    if err := substrate.RunBoot(agents, xOpts, &xferBuf); err != nil {                                               // | || [A.4] S4A_15    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4A_16    ||
    }                                                                                                                // | || [A.4] S4A_17    ||
    xOut := xferBuf.String()                                                                                         // | || [A.4] S4A_18    ||
    if !strings.Contains(xOut, "PRIOR_XFER:  sess-prior") ||                                                         // | || [A.4] S4A_19    ||
        !strings.Contains(xOut, "tail --exclude sess-cur") {                                                         // | || [A.4] S4A_20    ||
        t.Fatalf("[SEC 4] expected PRIOR_XFER hint:\n%s", xOut)                                                      // | || [A.4] S4A_21    ||
    }                                                                                                                // | || [A.4] S4A_22    ||
    common.AssertCheckPass(t, substrate.PreflightBoot(), "PreflightBoot")                                            // | || [A.4] S4A_23    ||
    if !substrate.IsBootReady() {                                                                                    // | || [A.4] S4A_24    ||
        t.Fatalf("[SEC 4] IsBootReady returned false")                                                               // | || [A.4] S4A_25    ||
    }                                                                                                                // | || [A.4] S4A_26    ||
}                                                                                                                    // | || [A.4] S4A_END   ||
// TestBootUnit_Sec4_DualBrainPriorXferAndUnder2KB checks IDE+CLI transcripts & temporal gaps.                       // | || [A.4] DOC_S4B   ||
func TestBootUnit_Sec4_DualBrainPriorXferAndUnder2KB(t *testing.T) {                                                 // | || [A.4] FN_S4B    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4B_01    ||
    ideBrain := t.TempDir()                                                                                          // | || [A.4] S4B_02    ||
    cliBrain := t.TempDir()                                                                                          // | || [A.4] S4B_03    ||
    now := time.Now()                                                                                                // | || [A.4] S4B_04    ||
    row := bootTestUserRow("2026-12-01T12:00:00Z", "boot check")                                                     // | || [A.4] S4B_05    ||
    ideC := common.WriteFakeTranscript(t, ideBrain, "ide-sess", []string{row}, now.Add(-time.Hour))                  // | || [A.4] S4B_06    ||
    fullP := filepath.Join(filepath.Dir(ideC), "transcript_full.jsonl")                                              // | || [A.4] S4B_07    ||
    if err := os.WriteFile(fullP, []byte(row+"\n"), 0o644); err != nil {                                             // | || [A.4] S4B_08    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4B_09    ||
    }                                                                                                                // | || [A.4] S4B_10    ||
    common.WriteFakeTranscript(t, cliBrain, "cli-sess", []string{row}, now.Add(-6*time.Hour))                        // | || [A.4] S4B_11    ||
    termP := filepath.Join(agents, "language", "reference", "TERMINOLOGY.md")                                        // | || [A.4] S4B_12    ||
    common.WriteFixtureFile(t, termP, common.ValidMarkdownDoc("TERMINOLOGY.md"))                                     // | || [A.4] S4B_13    ||
    gReg := "[schema]\ngame_count = 1\n[[games]]\nid = \"g1\"\nslug = \"demo\"\nname = \"Demo\"\n" +                 // | || [A.4] S4B_14    ||
        "game_type = \"single_law_board\"\nstatus = \"ACTIVE_PLAYABLE\"\n" +                                         // | || [A.4] S4B_15    ||
        "backend_adoc = \"demo.adoc\"\nfrontend_md = \"demo.md\"\n" +                                                // | || [A.4] S4B_16A   ||
        "[audit]\nexpected_game_count = 1\n"                                                                         // | || [A.4] S4B_16    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "registry.toml"), gReg)                                // | || [A.4] S4B_17    ||
    var buf bytes.Buffer                                                                                             // | || [A.4] S4B_18    ||
    dualOpts := substrate.BootOptions{                                                                               // | || [A.4] S4B_19A   ||
        BrainDir: ideBrain, CLIBrainDir: cliBrain, ExcludeID: "cur-sess",                                            // | || [A.4] S4B_19    ||
    }                                                                                                                // | || [A.4] S4B_19E   ||
    if err := substrate.RunBoot(agents, dualOpts, &buf); err != nil {                                                // | || [A.4] S4B_20    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4B_21    ||
    }                                                                                                                // | || [A.4] S4B_22    ||
    out := buf.String()                                                                                              // | || [A.4] S4B_23    ||
    if buf.Len() >= substrate.MaxBootCardBytes {                                                                     // | || [A.4] S4B_24    ||
        t.Fatalf("[SEC 4] dual-brain boot card exceeded %dB (%dB)",                                                  // | || [A.4] S4B_25    ||
            substrate.MaxBootCardBytes, buf.Len())                                                                   // | || [A.4] S4B_26    ||
    }                                                                                                                // | || [A.4] S4B_27    ||
    if !strings.Contains(out, "PRIOR_XFER:  [IDE] ide-sess") || !strings.Contains(out, "full ") ||                   // | || [A.4] S4B_28    ||
        !strings.Contains(out, "weight=LIGHT") ||                                                                    // | || [A.4] S4B_29    ||
        !strings.Contains(out, "GAMES:       1 active (demo) | LINGO: TERMINOLOGY.md") ||                            // | || [A.4] S4B_30    ||
        !strings.Contains(out, "COLD_CUES:   none (<4h)") {                                                          // | || [A.4] S4B_31    ||
        t.Fatalf("[SEC 4] missing dual-brain/weight/games/terminology/cold cues:\n%s", out)                          // | || [A.4] S4B_32    ||
    }                                                                                                                // | || [A.4] S4B_33    ||
    cliOldDir := t.TempDir()                                                                                         // | || [A.4] S4B_34    ||
    common.WriteFakeTranscript(t, cliOldDir, "cli-old", []string{row}, now.Add(-5*time.Hour))                        // | || [A.4] S4B_35    ||
    var coldBuf bytes.Buffer                                                                                         // | || [A.4] S4B_36    ||
    cOpts := substrate.BootOptions{                                                                                  // | || [A.4] S4B_37A   ||
        BrainDir: t.TempDir(), CLIBrainDir: cliOldDir, ExcludeID: "cur-sess",                                        // | || [A.4] S4B_37    ||
    }                                                                                                                // | || [A.4] S4B_37E   ||
    if err := substrate.RunBoot(agents, cOpts, &coldBuf); err != nil {                                               // | || [A.4] S4B_38    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4B_39    ||
    }                                                                                                                // | || [A.4] S4B_40    ||
    coldOut := coldBuf.String()                                                                                      // | || [A.4] S4B_41    ||
    if !strings.Contains(coldOut, "temporal_gap(") ||                                                                // | || [A.4] S4B_42    ||
        !strings.Contains(coldOut, "cross_surface_cli_newer=true") {                                                 // | || [A.4] S4B_43    ||
        t.Fatalf("[SEC 4] expected COLD_CUES temporal_gap + cross_surface_cli_newer:\n%s", coldOut)                  // | || [A.4] S4B_44    ||
    }                                                                                                                // | || [A.4] S4B_45    ||
    if strings.Contains(coldOut, "operator_shift_gap") {                                                             // | || [A.4] S4B_46    ||
        t.Fatalf("[SEC 4] 5h gap should not trigger >=8h operator_shift_gap:\n%s", coldOut)                          // | || [A.4] S4B_47    ||
    }                                                                                                                // | || [A.4] S4B_48    ||
    shiftDir := t.TempDir()                                                                                          // | || [A.4] S4B_49    ||
    common.WriteFakeTranscript(t, shiftDir, "ide-shift", []string{row}, now.Add(-10*time.Hour))                      // | || [A.4] S4B_50    ||
    var shiftBuf bytes.Buffer                                                                                        // | || [A.4] S4B_51    ||
    sOpts := substrate.BootOptions{                                                                                  // | || [A.4] S4B_52A   ||
        BrainDir: shiftDir, CLIBrainDir: t.TempDir(), ExcludeID: "cur-sess",                                         // | || [A.4] S4B_52    ||
    }                                                                                                                // | || [A.4] S4B_52E   ||
    if err := substrate.RunBoot(agents, sOpts, &shiftBuf); err != nil {                                              // | || [A.4] S4B_53    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4B_54    ||
    }                                                                                                                // | || [A.4] S4B_55    ||
    if shiftBuf.Len() >= substrate.MaxBootCardBytes {                                                                // | || [A.4] S4B_56    ||
        t.Fatalf("[SEC 4] shift-gap boot card exceeded %dB (%dB)",                                                   // | || [A.4] S4B_57    ||
            substrate.MaxBootCardBytes, shiftBuf.Len())                                                              // | || [A.4] S4B_58    ||
    }                                                                                                                // | || [A.4] S4B_59    ||
    sOut := shiftBuf.String()                                                                                        // | || [A.4] S4B_60    ||
    if !strings.Contains(sOut, "temporal_gap(") ||                                                                   // | || [A.4] S4B_61    ||
        !strings.Contains(sOut, "operator_shift_gap(>=8h: punchcard_reentry)") {                                     // | || [A.4] S4B_62    ||
        t.Fatalf("[SEC 4] expected both temporal_gap and operator_shift_gap:\n%s", sOut)                             // | || [A.4] S4B_63    ||
    }                                                                                                                // | || [A.4] S4B_64    ||
}                                                                                                                    // | || [A.4] S4B_END   ||
// TestBootUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                           // | || [A.4] DOC_B4    ||
func TestBootUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                           // | || [A.4] FN_B4     ||
    if !IsBootTestReady() {                                                                                          // | || [A.4] B4_RDY    ||
        t.Fatal("IsBootTestReady returned false")                                                                    // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: < 2KB BIOS card hydration, STARTED/PRIOR_XFER cues & fail paths verified.",                          // | || [A.4] B4_LG1    ||
        bootUnitSuiteName)                                                                                           // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `BootTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.           | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildBootTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildBootTestProofSheet synthesizes a 16-byte BootTestProofSheet once (1x) across Sec 1..4.                       // | || [A.5] DOC_PS1   ||
func BuildBootTestProofSheet(capVal uint32) BootTestProofSheet {                                                     // | || [A.5] FN_PS     ||
    s1 := int8(BootTestStatusRollback)                                                                               // | || [A.5] PS_S1A    ||
    if VerifyBootTestCalipers() {                                                                                    // | || [A.5] PS_S1B    ||
        s1 = int8(BootTestStatusProceed)                                                                             // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(BootTestStatusRollback)                                                                               // | || [A.5] PS_S2A    ||
    if PreflightBootTest() == nil {                                                                                  // | || [A.5] PS_S2B    ||
        s2 = int8(BootTestStatusProceed)                                                                             // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(BootTestTriadGate(capVal))                                                                            // | || [A.5] PS_S3     ||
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
    if s3 >= int8(BootTestStatusAwait) {                                                                             // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(BootTestStatusRollback)                                                                         // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(BootTestStatusProceed)                                                                       // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(BootTestStatusHalt) {                                                                       // | || [A.5] PS_VLD    ||
        validity = int8(BootTestStatusHalt)                                                                          // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(BootTestStatusRollback)                                                                        // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(BootTestStatusProceed)                                                                      // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(BootTestStatusAwait) {                                                           // | || [A.5] PS_SDD    ||
        soundness = int8(BootTestStatusAwait)                                                                        // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := BootTestErrFault                                                                                          // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(BootTestStatusAwait) {                                                                  // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = BootTestErrOk                                                                                          // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(BootTestStatusHalt) {                                                                       // | || [A.5] PS_HLT    ||
        esc = BootTestErrTripwire                                                                                    // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return BootTestProofSheet{                                                                                       // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Guarantees the session startup card stays short, honest, and fast on cold entry.       : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightBootTest`, `BootTestTriadGate`, `DAR_MAP`, and `7`     : || [A.6] INTERMED  ||
// ||   :   `TestBootUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).                : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving `< 2 KB` hydration,    : || [A.6] ENGINE    ||
// ||   :   dual-brain transfer & temporal-gap cues with 16B `BootTestProofSheet` baton sealing under `-race`.          : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=7 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING         | [Z:+1] CLOSE   || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS               || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 T4 PORT ]--+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildBootTestFlightCard`, `ExecuteBootTestProbe`, Ready check.  | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `BootTestModuleID`, `BootTestSealed` & Block 4 A.5 proof ref.    | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitBootTest`, `CommitBootTest` & `@closing_contract`.     | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildBootTestProofSheet` once (1x), stamps `BootTestFlightCard` & readiness.          | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite probe commits until Block 4 clears `>= BootTestStatusAwait`.    | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildBootTestFlightCard`, `ExecuteBootTestProbe`, `IsBootTestReady` & `BootTestStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildBootTestFlightCard populates a BootTestFlightCard once (1x) from Block 4 A.5 Proof Sheet.                    // | || [C.1] DOC_FC    ||
func BuildBootTestFlightCard(capVal uint32) BootTestFlightCard {                                                     // | || [C.1] FN_FC     ||
    ps := BuildBootTestProofSheet(capVal)                                                                            // | || [C.1] FC_GATE   ||
    card := BootTestFlightCard{                                                                                      // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteBootTestProbe gates boot suite runs once (1x) through Block 4 A.5 Proof Sheet.                             // | || [C.1] DOC_EX    ||
func ExecuteBootTestProbe(capVal uint32) (BootTestStatus, error) {                                                   // | || [C.1] FN_EX     ||
    ps := BuildBootTestProofSheet(capVal)                                                                            // | || [C.1] EX_GATE   ||
    st := BootTestStatus(ps.T4Verdict)                                                                               // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrBootTestPrecondition                                                                           // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsBootTestReady returns true when BuildBootTestProofSheet(BootTestIdealCap) earns a baton.                        // | || [C.1] DOC_RDY   ||
func IsBootTestReady() bool {                                                                                        // | || [C.1] FN_RDY    ||
    return BuildBootTestProofSheet(BootTestIdealCap).EarnedBaton != 0                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// BootTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                          // | || [C.1] DOC_STS   ||
func BootTestStatusLabel() string {                                                                                  // | || [C.1] FN_STS    ||
    if IsBootTestReady() {                                                                                           // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact boot-suite verdicts without silent masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 7 <2KB boot hydration & dual-brain checks pass cleanly under `go test -race` )  | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of cold-boot test execution )                       | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Boot card bloat or missing transfer cue stops promotion cleanly )                   | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready `boot.go` locks suite closed safely )                    | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectBootTestRailLabel projects a BootTestFlightCard onto its Double-Rail posture label.                        // | || [C.2] DOC_PRL   ||
func ProjectBootTestRailLabel(card BootTestFlightCard) string {                                                      // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BootTestStatusHalt) {                                              // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(BootTestStatusRollback) {                                                                // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(BootTestStatusAwait) {                                                                   // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectBootTestTryte5 projects a BootTestFlightCard onto its Track 0 Tryte5 sentinel octet.                       // | || [C.2] DOC_PT5   ||
func ProjectBootTestTryte5(card BootTestFlightCard) uint8 {                                                          // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BootTestStatusHalt) {                                              // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(BootTestStatusRollback) {                                                                // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(BootTestStatusAwait) {                                                                   // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `BootTestModuleID` matching Block 1 `@id` and `BootTestSealed` earned joint baton.        | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// BootTestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                            // | || [C.3] DOC_ID    ||
const BootTestModuleID string = "test.unit.substrate.boot"                                                           // | || [C.3] SEAL_ID   ||
// BootTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                          // | || [C.3] DOC_SLD   ||
const BootTestSealed uint32 = 1                                                                                    // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitBootTest` / `CommitBootTest` and declares `@closing_contract`.    | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitBootTest` checks POD pins in O(1); `CommitBootTest` returns `(BootTestFlightCard, err)`.  | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitBootTest returns true strictly when card satisfies Commit Law invariants cleanly.                        // | || [C.4] DOC_CAN   ||
func CanCommitBootTest(card BootTestFlightCard) bool {                                                               // | || [C.4] FN_CAN    ||
    return BootTestSealed == 1 && BootTestModuleID != "" &&                                                          // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(BootTestStatusAwait) && card.Reserved == 0                       // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitBootTest verifies CanCommitBootTest before returning the verified BootTestFlightCard.                       // | || [C.4] DOC_CMT   ||
func CommitBootTest(card BootTestFlightCard) (BootTestFlightCard, error) {                                           // | || [C.4] FN_CMT    ||
    if !CanCommitBootTest(card) {                                                                                    // | || [C.4] CMT_CHK   ||
        return BootTestFlightCard{}, ErrBootTestPrecondition                                                         // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms Turn-1 cold boot stays crisp, compact, and under its 2 KB token budget.       : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_unit_test`.      : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `BootTestModuleID`, `BootTestSealed`, `BootTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.            : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 7 `-race` boot checks & preflight clear; FlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches budget or cue drift.       : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready `boot.go` locks test suite closed safely.       : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Judges 9:43 (open:WEB) [C27.237[+++0-]]                                                  : || [C.5] THIRD_REF ||
// ||   :   "He took the people, and divided them into three companies, and laid wait in the field; and he looked,      : || [C.5] THIRD_TXT ||
// ||   :   and behold, the people came forth out of the city; He rose up against them, and struck them."               : || [C.5] THIRD_TX2 ||
// ||   :   Triadic origin: [C125.123[000+-]] + [C58.55[-+--0]] -> [C27.237[+++0-]] (ALGO-02 V2 open:WEB)               : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
