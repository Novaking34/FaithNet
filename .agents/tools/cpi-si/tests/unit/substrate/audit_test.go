// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI SUBSTRATE AUDITOR UNIT SUITE    | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/audit_test.go                                 | || [M.1] FILE      ||
// || | @id            test.unit.substrate.audit                                                                        | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Substrate Auditor)                                      | || [M.2] LAYER     ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/audit.go`                                  | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `encoding/json`) | `-race` verified | static            | || [M.5] PROFILE   ||
// || | @scale         O(N_files) clean-vs-poisoned `.agents/` governance, `tagged-open100` & parity tests              | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/audit.go                    | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Proves both legacy 80-col AND `tagged-open100` 100-col `@doc-created:`/`@doc-updated:` laws.  | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 8 `TestAuditUnit_*` functions live in Block 4 `A.4`.        | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Psalms 85:10                                                                                   : || [Z:-1] KJV (0)  ||
// ||   :   "Mercy and truth are met together; righteousness and peace have kissed each other." [C62.215[+0+++]]        : || [Z:-1] KJV_TXT  ||
// ||   : @scripture_web Isaiah 26:7                                                                                    : || [Z:-1] WEB (+1) ||
// ||   :   "The way of the just is uprightness. You who are upright make the path of the righteous level."             : || [Z:-1] WEB_TXT  ||
// ||   :   [C74.155[0++-+]]                                                                                            : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C62.215[+0+++]] (Psalms 85:10) | [C74.155[0++-+]] (Isaiah 26:7) dual-witness anchor           : || [Z:-1] ANCHOR   ||
// ||   : @principle     An honest substrate auditor weighs clean and poisoned fixtures alike without partiality.       : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:345d9db82590c8ae3155c0a8:67700bfad5935c566557474ce7cec98e22dfc19e6e385804      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms `cpi-si audit` catches broken links, stray Python caches, width breaches,   : || [M.8] HUMAN     ||
// ||   :     and hardware guard drift while accepting valid `80`-col and `tagged-open100` Markdown cleanly.            : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Exercises `AuditSubstrate`, `RunAudit`, `IsAuditedMarkdown`, `PreflightAudit`, : || [M.8] INTERMED  ||
// ||   :     and `IsAuditReady` across clean, poisoned, hardware, games, hooks & language parity trees.                : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` dual-ceiling (`80` vs `100` col)     : || [M.8] ENGINE    ||
// ||   :     Markdown wall traps and 16B `AuditTestProofSheet` baton sealing under `-race`.                            : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Audit Unit Intake, Pins & PODs   | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/audit_test.go`). | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `auditUnitSuiteName`, host & error codes.       | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `AuditTestStatus`, `AuditTestFlightCard` & 16B `AuditTestProofSheet`.| || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/audit.go`.  | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Validates 5-Block Markdown/JSON/AsciiDoc laws, `tagged-open100` walls & hardware guards offline.    | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/audit.go` across all 4 Ontological Sections.                      // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib JSON/testing packages plus `substrate` and `tests/common`.               | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps clean-vs-poisoned `.agents/` audit verification hermetic and offline-runnable under `-race`.  | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines every poisoned fixture to `t.TempDir()`.           | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYT   ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `auditUnitSuiteName`, corridor bounds, host & diagnostic codes.          | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` audit checks inside Block 4.           | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyAuditTestCalipers()` inside Block 4.        | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // auditUnitSuiteName labels the substrate/audit.go unit verification suite.                                     // | || [O.3] DOC_SN    ||
    auditUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.audit"                                      // | || [O.3] SUITE_NM  ||
    // AuditTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                          // | || [O.3] DOC_REV   ||
    AuditTestInterfaceRev uint32 = 5                                                                               // ==| || [PIN] REV=5     ||
    // AuditTestWordMinBits locks the survival minimum binary word width (16 bits).                                  // | || [O.3] DOC_WMIN  ||
    AuditTestWordMinBits uint32 = 16                                                                                 // | || [PIN] W_MIN=16  ||
    // AuditTestWordMaxBits locks the ceiling binary word width (64 bits).                                           // | || [O.3] DOC_WMAX  ||
    AuditTestWordMaxBits uint32 = 64                                                                                 // | || [PIN] W_MAX=64  ||
    // AuditTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                              // | || [O.3] DOC_TMIN  ||
    AuditTestTritMinLanes uint32 = 8                                                                                 // | || [PIN] T_MIN=8   ||
    // AuditTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                      // | || [O.3] DOC_TMAX  ||
    AuditTestTritMaxLanes uint32 = 32                                                                                // | || [PIN] T_MAX=32  ||
    // AuditTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                       // | || [O.3] DOC_MINC  ||
    AuditTestFallbackMinCap uint32 = 16                                                                              // | || [PIN] MIN_CAP   ||
    // AuditTestIdealCap is the default balanced workstation capacity target (64).                                   // | || [O.3] DOC_IDLC  ||
    AuditTestIdealCap uint32 = 64                                                                                    // | || [DFLT] IDEAL=64 ||
    // AuditTestMaxCap is the inclusive upper capacity ceiling (256).                                                // | || [O.3] DOC_MAXC  ||
    AuditTestMaxCap uint32 = 256                                                                                     // | || [PIN] MAX_CAP   ||
    // AuditTestBufferCap selects the active default capacity bounded to AuditTestIdealCap.                          // | || [O.3] DOC_BUFC  ||
    AuditTestBufferCap uint32 = AuditTestIdealCap                                                                    // | || [DFLT] BUF_CAP  ||
    // AuditTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                  // | || [O.3] DOC_TIER  ||
    AuditTestElasticTier uint8 = 1                                                                                   // | || [DFLT] TIER=1   ||
    // AuditTestHostOS reports the target operating system name supplied by Go runtime.                              // | || [O.3] DOC_HOS   ||
    AuditTestHostOS string = runtime.GOOS                                                                            // | || [HOST] OS       ||
    // AuditTestHostArch reports the target CPU architecture name supplied by Go runtime.                            // | || [O.3] DOC_HARCH ||
    AuditTestHostArch string = runtime.GOARCH                                                                        // | || [HOST] ARCH     ||
    // AuditTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                       // | || [O.3] DOC_E0    ||
    AuditTestErrOk uint16 = 0                                                                                        // | || [ERR] OK=0      ||
    // AuditTestErrFault marks a recoverable unit suite fault [E-TST-1101] (1).                                      // | || [O.3] DOC_E1    ||
    AuditTestErrFault uint16 = 1                                                                                     // | || [ERR] FAULT=1   ||
    // AuditTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1102] (2).                       // | || [O.3] DOC_E2    ||
    AuditTestErrTripwire uint16 = 2                                                                                // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: AuditTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `AuditTestStatus`, `AuditTestFlightCard`, 16B `AuditTestProofSheet` & sentinel error.       | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `AuditTestProofSheet` seals 16 bytes in Block 4 `A.5`; `AuditTestFlightCard` gates Block 5 witness. | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// AuditTestStatus models quad-state DAR verdicts inside substrate/audit unit probes.                                // | || [O.4] DOC_SC    ||
type AuditTestStatus int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // AuditTestStatusHalt signals an invariant tripwire halt (-2).                                                  // | || [O.4] DOC_SH    ||
    AuditTestStatusHalt AuditTestStatus = -2                                                                         // | || [O.4] HALT      ||
    // AuditTestStatusRollback signals a caught recoverable fault (-1).                                              // | || [O.4] DOC_SR    ||
    AuditTestStatusRollback AuditTestStatus = -1                                                                     // | || [O.4] ROLLBACK  ||
    // AuditTestStatusAwait signals standing neutral equilibrium (0).                                                // | || [O.4] DOC_SA    ||
    AuditTestStatusAwait AuditTestStatus = 0                                                                         // | || [O.4] AWAIT     ||
    // AuditTestStatusProceed signals clean nominal pass (+1).                                                       // | || [O.4] DOC_SP    ||
    AuditTestStatusProceed AuditTestStatus = 1                                                                       // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrAuditTestPrecondition signals a failed audit unit suite invariant [E-TST-1102].                                // | || [O.4] DOC_EP    ||
var ErrAuditTestPrecondition = errors.New("substrate audit unit suite precondition failed")                          // | || [O.4] ERR_PRE   ||
// AuditTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                              // | || [O.4] DOC_FC    ||
type AuditTestFlightCard struct {                                                                                    // | || [O.4] FC_DEF    ||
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
// AuditTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                          // | || [O.4] DOC_PS    ||
type AuditTestProofSheet struct {                                                                                    // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to AuditTestErrOk/Fault/Tripwire [E-TST-1101..1102] (6..7).                        // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib JSON/testing tools upfront before clean/poisoned audit suites execute.    : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `AuditTestFlightCard`, `AuditTestProofSheet`) ahead of Block 3 helpers and Block 4 `TestAuditUnit_*`.       : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `AuditTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                 : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Audit Fixture Builders & Protocol Selector| [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure `tagged-open100` Markdown builder & corridor selector (zero `func Test*()`). | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `auditTestOpen100Doc` generating valid 100-col tagged-open100 Markdown.   | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `AuditTestProtocolStatus` mapping bench capacity onto T4 polarity.        | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Tagged-Open100 Markdown Fixture Builder | Z=0 FIXTURES ]--------------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Builds a clean `100`-col `tagged-open100` 5-Block Markdown doc with `@doc-created:`/`updated`.      | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Supplies realistic `v0.2.0-dev` open-border fixtures to verify the dual `80` vs `100`-col ceiling.  | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses double-quoted strings and exact `100`-col `<!-- ===` walls paired with `tag::block_1[]`.       | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: `tagged-open100` Markdown Generator ([MIN/REQ]) ]-------------------------------------------------- | || [B.1.1] DOC_BLD ||
// || | - - [ Group B.1.1.a: `auditTestOpen100Doc` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// auditTestOpen100Doc builds a clean 100-col tagged-open100 Markdown fixture with @doc-* dates.                     // | || [B.1] DOC_OD    ||
func auditTestOpen100Doc(name string) string {                                                                       // | || [B.1] FN_OD     ||
    seam := "<!-- " + strings.Repeat("=", 91) + " -->\n"                                                             // | || [B.1] OD_SEAM   ||
    return "<!-- tag::block-1-metadata[] -->\n" + seam +                                                             // | || [B.1] OD_01     ||
        "<!-- BLOCK 1: METADATA BLOCK -->\n" +                                                                       // | || [B.1] OD_02     ||
        "<!-- @doc-file: " + name + " -->\n" +                                                                       // | || [B.1] OD_03     ||
        "<!-- @doc-created: 2026-11-20 -->\n" +                                                                      // | || [B.1] OD_04     ||
        "<!-- @doc-updated: 2026-12-26 -->\n" + seam +                                                               // | || [B.1] OD_05     ||
        "<!-- end::block-1-metadata[] -->\n\n" +                                                                     // | || [B.1] OD_06     ||
        "<!-- BLOCK 2: OPENING BLOCK -->\n\n" +                                                                      // | || [B.1] OD_07     ||
        "<!-- BLOCK 3: BODY BLOCK -->\n\n" +                                                                         // | || [B.1] OD_08     ||
        "<!-- BLOCK 4: AUDIT PROCEDURES BLOCK -->\n\n" +                                                             // | || [B.1] OD_09     ||
        "<!-- BLOCK 5: CLOSING - STATEMENT -->\n" +                                                                  // | || [B.1] OD_10     ||
        "1. a\n2. b\n3. c\n4. d\n5. e\n6. f\n7. g\n8. h\n9. i\n10. j\n" +                                            // | || [B.1] OD_11     ||
        "11. k\n12. l\n13. m\n14. n\n15. o\n16. p\n17. q\n18. r\n19. s\n" +                                          // | || [B.1] OD_12     ||
        "<!-- end::block-5-statement[] -->\n"                                                                        // | || [B.1] OD_13     ||
}                                                                                                                    // | || [B.1] FN_ODE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `AuditTestStatusProceed`, `Await`, or `Rollback`.                | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[AuditTestFallbackMinCap ..= AuditTestMaxCap]` with `0` held at neutral `Await`.         | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `AuditTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// AuditTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                          // | || [B.2] DOC_PS    ||
func AuditTestProtocolStatus(capVal uint32) AuditTestStatus {                                                        // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return AuditTestStatusAwait                                                                                  // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < AuditTestFallbackMinCap || capVal > AuditTestMaxCap {                                                // | || [B.2] PS_OOB    ||
        return AuditTestStatusRollback                                                                               // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return AuditTestStatusProceed                                                                                  // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable open-100 Markdown builders tidy ahead of the substrate audit tests.     : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `auditTestOpen100Doc` and `AuditTestProtocolStatus` cleanly inside      : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestAuditUnit_*` entrypoint.              : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Audit 4-Section Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`audit_test.go`).               | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyAuditTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.  | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightAuditTest` verifying calipers & `substrate.IsAuditReady()`.        | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `AuditTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.   | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `8` race-safe `TestAuditUnit_*` tests under `go test -count=1 -race`.        | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildAuditTestProofSheet` (16B POD, 1x eval, earned baton).      | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `AuditTestStatus` pins.       | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts audit-suite execution fail-closed if bench bounds ever drift out of order.                    | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightAuditTest()` before tests run.         | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyAuditTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                           // | || [A.1] DOC_CAL   ||
func VerifyAuditTestCalipers() bool {                                                                                // | || [A.1] FN_CAL    ||
    return AuditTestInterfaceRev == 5 && auditUnitSuiteName != "" &&                                                 // | || [A.1] REV_PIN   ||
        (AuditTestWordMinBits/2) == AuditTestTritMinLanes &&                                                         // | || [A.1] LAD_MIN   ||
        (AuditTestTritMaxLanes*2) == AuditTestWordMaxBits &&                                                         // | || [A.1] LAD_MAX   ||
        AuditTestFallbackMinCap > 0 && AuditTestFallbackMinCap <= AuditTestIdealCap &&                               // | || [A.1] ENV_LO    ||
        AuditTestIdealCap <= AuditTestMaxCap && AuditTestBufferCap >= AuditTestFallbackMinCap &&                     // | || [A.1] ENV_HI    ||
        AuditTestBufferCap <= AuditTestMaxCap &&                                                                     // | || [A.1] CORR_MAX  ||
        AuditTestErrOk == 0 && AuditTestErrFault != 0 && AuditTestErrTripwire != 0 &&                                // | || [A.1] ERR_PIN   ||
        AuditTestStatusProceed == 1 && AuditTestStatusAwait == 0 &&                                                  // | || [A.1] T4_HI     ||
        AuditTestStatusRollback == -1 && AuditTestStatusHalt == -2                                                 // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsAuditReady()` reports READY cleanly.                    | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures BIOS audit module is ready before exercising poisoned-substrate unit suites.                | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Audit Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// PreflightAuditTest verifies suite calipers and substrate audit readiness cleanly in memory.                       // | || [A.2] DOC_PF    ||
func PreflightAuditTest() error {                                                                                    // | || [A.2] FN_PF     ||
    if !VerifyAuditTestCalipers() {                                                                                  // | || [A.2] CAL_CHK   ||
        return errors.New("audit test preflight failed: static calipers drifted")                                    // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsAuditReady() {                                                                                   // | || [A.2] RDY_CHK   ||
        return errors.New("audit test preflight failed: substrate.IsAuditReady returned false")                      // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `AuditTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.     | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`AuditTestStatusHalt`) on broken preflight before Block 5 probes commit.              | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightAuditTest` and `AuditTestProtocolStatus` cleanly in memory.                      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// AuditTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                        // | || [A.3] DOC_TG    ||
func AuditTestTriadGate(capVal uint32) AuditTestStatus {                                                             // | || [A.3] FN_TG     ||
    if PreflightAuditTest() != nil {                                                                                 // | || [A.3] GATE_WIRE ||
        return AuditTestStatusHalt                                                                                   // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return AuditTestProtocolStatus(capVal)                                                                         // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=audit_readiness@R10 | A.3=audit_triad@R15 | A.4=test_audit@R5             | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `8` `-race`-safe `TestAuditUnit_*` suites over BIOS governance & dual ceilings.        | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves 5-Block Markdown/JSON/AsciiDoc gates, `tagged-open100` dual ceilings & parity hold exact.    | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestAuditUnit`.                     | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=8`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestAuditUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// TestAuditUnit_Sec1_CleanSubstratePassesWithExactCounts checks nominal clean BIOS audit.                           // | || [A.4] DOC_S1    ||
func TestAuditUnit_Sec1_CleanSubstratePassesWithExactCounts(t *testing.T) {                                          // | || [A.4] FN_S1     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S1_01     ||
    var out bytes.Buffer                                                                                             // | || [A.4] S1_02     ||
    rep, err := substrate.RunAudit(agents, &out)                                                                     // | || [A.4] S1_03     ||
    if err != nil || !rep.IsClean() {                                                                                // | || [A.4] S1_04     ||
        t.Fatalf("[SEC 1] expected clean audit, got err=%v failures=%v", err, rep.Failures)                          // | || [A.4] S1_05     ||
    }                                                                                                                // | || [A.4] S1_06     ||
    if !strings.Contains(out.String(), "CPI_SI_SUBSTRATE_AUDIT_OK:") ||                                              // | || [A.4] S1_07     ||
        rep.SkillCount != 1 || rep.PlansParity != 1 {                                                                // | || [A.4] S1_08     ||
        t.Fatalf("[SEC 1] unexpected audit summary:\n%s\nrep=%+v", out.String(), rep)                                // | || [A.4] S1_09     ||
    }                                                                                                                // | || [A.4] S1_10     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestAuditUnit_Sec2_DetectsPythonArtifactEscapingLinksAndRegistryDrift traps poisoned trees.                       // | || [A.4] DOC_S2    ||
func TestAuditUnit_Sec2_DetectsPythonArtifactEscapingLinksAndRegistryDrift(t *testing.T) {                           // | || [A.4] FN_S2     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S2_01     ||
    pycP := filepath.Join(agents, "skills", "cpi-si-covenant", "scripts", "__pycache__", "x.pyc")                    // | || [A.4] S2_02     ||
    common.WriteFixtureFile(t, pycP, "bin")                                                                          // | || [A.4] S2_03     ||
    regP := filepath.Join(agents, "scratchpads", "scratchpads_registry.json")                                        // | || [A.4] S2_04     ||
    regJSON := "{\"block_1\":1,\"block_2\":2,\"block_3\":3,\"block_4\":4,\"block_5\":5}"                             // | || [A.4] S2_05A    ||
    common.WriteFixtureFile(t, regP, regJSON)                                                                        // | || [A.4] S2_05     ||
    unIdx := filepath.Join(agents, "plans", "unindexed.md")                                                          // | || [A.4] S2_06     ||
    common.WriteFixtureFile(t, unIdx, common.ValidMarkdownDoc("unindexed.md"))                                       // | || [A.4] S2_07     ||
    badL := filepath.Join(agents, "host", "bad_link.md")                                                             // | || [A.4] S2_08     ||
    badLinkDoc := common.ValidMarkdownDoc("bad_link.md") + "\n[out](../../secret.txt)\n"                             // | || [A.4] S2_09A    ||
    common.WriteFixtureFile(t, badL, badLinkDoc)                                                                     // | || [A.4] S2_09     ||
    var out bytes.Buffer                                                                                             // | || [A.4] S2_10     ||
    rep, err := substrate.RunAudit(agents, &out)                                                                     // | || [A.4] S2_11     ||
    if err == nil || rep.IsClean() {                                                                                 // | || [A.4] S2_12     ||
        t.Fatalf("[SEC 2] expected RunAudit failure on poisoned tree, got clean")                                    // | || [A.4] S2_13     ||
    }                                                                                                                // | || [A.4] S2_14     ||
    joined := strings.Join(rep.Failures, "\n")                                                                       // | || [A.4] S2_15     ||
    wants := []string{                                                                                               // | || [A.4] S2_16     ||
        "__pycache__", "x.pyc", "scratchpads_registry.json", "unindexed.md", "broken link",                          // | || [A.4] S2_17     ||
    }                                                                                                                // | || [A.4] S2_18     ||
    for _, want := range wants {                                                                                     // | || [A.4] S2_19     ||
        if !strings.Contains(joined, want) {                                                                         // | || [A.4] S2_20     ||
            t.Fatalf("[SEC 2] missing expected violation %q in:\n%s", want, joined)                                  // | || [A.4] S2_21     ||
        }                                                                                                            // | || [A.4] S2_22     ||
    }                                                                                                                // | || [A.4] S2_23     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestAuditUnit_Sec3_WidthCapASCIIFencesAndHeaderDateGuards traps legacy 80-col & date faults.                      // | || [A.4] DOC_S3A   ||
func TestAuditUnit_Sec3_WidthCapASCIIFencesAndHeaderDateGuards(t *testing.T) {                                       // | || [A.4] FN_S3A    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S3A_01    ||
    base := common.ValidMarkdownDoc("bad.md")                                                                        // | || [A.4] S3A_02    ||
    badDoc := strings.Replace(base, "@created 2026-11-20",                                                           // | || [A.4] S3A_03A   ||
        "@date 2026-11-20\n@created 2026-11-20", 1)                                                                  // | || [A.4] S3A_03    ||
    badDoc += "\n<!-- " + strings.Repeat("W", 90) + " -->\n```text\n\xe2\x94\x82 box\n```\n"                         // | || [A.4] S3A_04    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "host", "wall_and_ascii.md"), badDoc)                           // | || [A.4] S3A_05    ||
    rep, err := substrate.AuditSubstrate(agents)                                                                     // | || [A.4] S3A_06    ||
    if err != nil {                                                                                                  // | || [A.4] S3A_07    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3A_08    ||
    }                                                                                                                // | || [A.4] S3A_09    ||
    joined := strings.Join(rep.Failures, "\n")                                                                       // | || [A.4] S3A_10    ||
    wants := []string{"bare @date header line", "HTML comment > 80 cols", "non-ASCII rune"}                          // | || [A.4] S3A_11    ||
    for _, want := range wants {                                                                                     // | || [A.4] S3A_12    ||
        if !strings.Contains(joined, want) {                                                                         // | || [A.4] S3A_13    ||
            t.Fatalf("[SEC 3] missing invariant trap %q in:\n%s", want, joined)                                      // | || [A.4] S3A_14    ||
        }                                                                                                            // | || [A.4] S3A_15    ||
    }                                                                                                                // | || [A.4] S3A_16    ||
}                                                                                                                    // | || [A.4] S3A_END   ||
// TestAuditUnit_Sec3_TaggedOpen100DualCeilingAndDocDates tests 100-col open-border docs & caps.                     // | || [A.4] DOC_S3B   ||
func TestAuditUnit_Sec3_TaggedOpen100DualCeilingAndDocDates(t *testing.T) {                                          // | || [A.4] FN_S3B    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S3B_01    ||
    openP := filepath.Join(agents, "host", "open100_clean.md")                                                       // | || [A.4] S3B_02    ||
    common.WriteFixtureFile(t, openP, auditTestOpen100Doc("open100_clean.md"))                                       // | || [A.4] S3B_03    ||
    repOK, err := substrate.AuditSubstrate(agents)                                                                   // | || [A.4] S3B_04    ||
    if err != nil || !repOK.IsClean() {                                                                              // | || [A.4] S3B_05    ||
        t.Fatalf("[SEC 3] valid tagged-open100 doc rejected: err=%v fails=%v", err, repOK.Failures)                  // | || [A.4] S3B_06    ||
    }                                                                                                                // | || [A.4] S3B_07    ||
    wideDoc := auditTestOpen100Doc("open100_wide.md") +                                                              // | || [A.4] S3B_08A   ||
        "\n<!-- " + strings.Repeat("W", 96) + " -->\n"                                                               // | || [A.4] S3B_08    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "host", "open100_wide.md"), wideDoc)                            // | || [A.4] S3B_09    ||
    repWide, err := substrate.AuditSubstrate(agents)                                                                 // | || [A.4] S3B_10    ||
    if err != nil || repWide.IsClean() {                                                                             // | || [A.4] S3B_11    ||
        t.Fatalf("[SEC 3] >100-col tagged-open100 comment unexpectedly passed")                                      // | || [A.4] S3B_12    ||
    }                                                                                                                // | || [A.4] S3B_13    ||
    wideJoined := strings.Join(repWide.Failures, "\n")                                                               // | || [A.4] S3B_14A   ||
    if !strings.Contains(wideJoined, "tagged-open100 line > 100 cols") {                                             // | || [A.4] S3B_14    ||
        t.Fatalf("[SEC 3] expected 100-col ceiling failure, got %v", repWide.Failures)                               // | || [A.4] S3B_15    ||
    }                                                                                                                // | || [A.4] S3B_16    ||
}                                                                                                                    // | || [A.4] S3B_END   ||
// TestAuditUnit_Sec3_HardwareCalibrationLaws checks VRAM floor and single-active-platform laws.                     // | || [A.4] DOC_S3C   ||
func TestAuditUnit_Sec3_HardwareCalibrationLaws(t *testing.T) {                                                      // | || [A.4] FN_S3C    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S3C_01    ||
    validCal := "{\n" +                                                                                              // | || [A.4] S3C_02    ||
        "  \"block_1_metadata\": {},\n" +                                                                            // | || [A.4] S3C_03    ||
        "  \"block_2_opening\": {\n" +                                                                               // | || [A.4] S3C_04    ||
        "    \"continue_minimum_ctx\": 4096,\n" +                                                                    // | || [A.4] S3C_05    ||
        "    \"non_headless_guards\": {\"desktop_ram_reserve_mb\": 3072,\n" +                                        // | || [A.4] S3C_06    ||
        "      \"vram_display_floor_mb\": 350, \"usable_compute_vram_mb\": 1387}\n" +                                // | || [A.4] S3C_07    ||
        "  },\n" +                                                                                                   // | || [A.4] S3C_08    ||
        "  \"block_3_body\": {\n" +                                                                                  // | || [A.4] S3C_09    ||
        "    \"platforms\": {\n" +                                                                                   // | || [A.4] S3C_10    ||
        "      \"linux\": {\n" +                                                                                     // | || [A.4] S3C_11    ||
        "        \"is_current_platform\": true,\n" +                                                                 // | || [A.4] S3C_12    ||
        "        \"hardware\": {\"gpus\": {\"compute_dgpu\": {\n" +                                                  // | || [A.4] S3C_13    ||
        "          \"addressable_vram_mb\": 1737, \"display_floor_mb\": 350,\n" +                                    // | || [A.4] S3C_14    ||
        "          \"usable_compute_vram_mb\": 1387}}},\n" +                                                         // | || [A.4] S3C_15    ||
        "        \"live_custom_ollama_q8_0_verified_2026_12_03\": {\n" +                                             // | || [A.4] S3C_16    ||
        "          \"vram_floor_mb\": 350,\n" +                                                                      // | || [A.4] S3C_17    ||
        "          \"models\": {\"omnicode-polymath:latest\": {\n" +                                                 // | || [A.4] S3C_18    ||
        "            \"num_ctx\": 16384, \"vram_free_mb\": 367, \"vram_floor_pass\": true}}\n" +                     // | || [A.4] S3C_19    ||
        "        }\n" +                                                                                              // | || [A.4] S3C_20    ||
        "      },\n" +                                                                                               // | || [A.4] S3C_21    ||
        "      \"windows\": {\"is_current_platform\": false}\n" +                                                    // | || [A.4] S3C_22    ||
        "    }\n" +                                                                                                  // | || [A.4] S3C_23    ||
        "  },\n" +                                                                                                   // | || [A.4] S3C_24    ||
        "  \"block_4_audit\": {}, \"block_5_closing\": {}\n" +                                                       // | || [A.4] S3C_25    ||
        "}\n"                                                                                                        // | || [A.4] S3C_26    ||
    calP := filepath.Join(agents, "host", "hardware_calibration.json")                                               // | || [A.4] S3C_27    ||
    common.WriteFixtureFile(t, calP, validCal)                                                                       // | || [A.4] S3C_28    ||
    rep, err := substrate.AuditSubstrate(agents)                                                                     // | || [A.4] S3C_29    ||
    if err != nil || !rep.IsClean() {                                                                                // | || [A.4] S3C_30    ||
        t.Fatalf("[SEC 3] valid hardware calibration rejected: err=%v fails=%v", err, rep.Failures)                  // | || [A.4] S3C_31    ||
    }                                                                                                                // | || [A.4] S3C_32    ||
    poisonCal := strings.Replace(validCal, "\"vram_free_mb\": 367", "\"vram_free_mb\": 31", 1)                       // | || [A.4] S3C_33    ||
    poisonCal = strings.Replace(poisonCal, "\"is_current_platform\": false",                                         // | || [A.4] S3C_34    ||
        "\"is_current_platform\": true", 1)                                                                          // | || [A.4] S3C_35    ||
    common.WriteFixtureFile(t, calP, poisonCal)                                                                      // | || [A.4] S3C_36    ||
    repBad, err := substrate.AuditSubstrate(agents)                                                                  // | || [A.4] S3C_37    ||
    if err != nil || repBad.IsClean() {                                                                              // | || [A.4] S3C_38    ||
        t.Fatalf("[SEC 3] poisoned hardware calibration unexpectedly passed")                                        // | || [A.4] S3C_39    ||
    }                                                                                                                // | || [A.4] S3C_40    ||
    joined := strings.Join(repBad.Failures, "\n")                                                                    // | || [A.4] S3C_41    ||
    if !strings.Contains(joined, "vram_free_mb 31 < 350") ||                                                         // | || [A.4] S3C_42    ||
        !strings.Contains(joined, "is_current_platform=true, got 2") {                                               // | || [A.4] S3C_43    ||
        t.Fatalf("[SEC 3] missing expected calibration violations:\n%s", joined)                                     // | || [A.4] S3C_44    ||
    }                                                                                                                // | || [A.4] S3C_45    ||
}                                                                                                                    // | || [A.4] S3C_END   ||
// TestAuditUnit_Sec4_ToolsAuditedActiveExemptPreflightAndReadiness checks tools, games & hooks.                     // | || [A.4] DOC_S4A   ||
func TestAuditUnit_Sec4_ToolsAuditedActiveExemptPreflightAndReadiness(t *testing.T) {                                // | || [A.4] FN_S4A    ||
    if !substrate.IsAuditedMarkdown("tools/cpi-si/README.md") ||                                                     // | || [A.4] S4A_01    ||
        !substrate.IsAuditedMarkdown("algorithms/README.md") ||                                                      // | || [A.4] S4A_02    ||
        substrate.IsAuditedMarkdown("scratchpads/active/idea.md") {                                                  // | || [A.4] S4A_03    ||
        t.Fatalf("[SEC 4] IsAuditedMarkdown routing rule failed")                                                    // | || [A.4] S4A_04    ||
    }                                                                                                                // | || [A.4] S4A_05    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4A_06    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "tools", "cpi-si", "README.md"),                                // | || [A.4] S4A_07    ||
        common.ValidMarkdownDoc("README.md"))                                                                        // | || [A.4] S4A_08    ||
    gReg := "[schema]\ngame_count = 1\n[[games]]\nid = \"g1\"\nslug = \"g1\"\nname = \"G1\"\n" +                     // | || [A.4] S4A_09    ||
        "game_type = \"single_law_board\"\nstatus = \"ACTIVE_PLAYABLE\"\n" +                                         // | || [A.4] S4A_10    ||
        "backend_adoc = \"g1.adoc\"\nfrontend_md = \"g1.md\"\n[audit]\nexpected_game_count = 1\n"                    // | || [A.4] S4A_11    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "registry.toml"), gReg)                                // | || [A.4] S4A_12    ||
    gAdoc := "////\nBLOCK 1..5\n////\n// BLOCK 1\n// @created 2026-12-01\n" +                                        // | || [A.4] S4A_13    ||
        "// @updated 2026-12-01\n// BLOCK 2\n// BLOCK 3\n// BLOCK 4\n// BLOCK 5\n"                                   // | || [A.4] S4A_14    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "games", "g1.adoc"), gAdoc)                                     // | || [A.4] S4A_15    ||
    g1MD := filepath.Join(agents, "games", "g1.md")                                                                  // | || [A.4] S4A_16A   ||
    common.WriteFixtureFile(t, g1MD, common.ValidMarkdownDoc("g1.md"))                                               // | || [A.4] S4A_16    ||
    hookSh := filepath.Join(agents, "tools", "cpi-si", "runners", "hook.sh")                                         // | || [A.4] S4A_17    ||
    common.WriteFixtureFile(t, hookSh, "#!/usr/bin/env bash\n")                                                      // | || [A.4] S4A_18    ||
    hkJSON := "{\"cpi-si\":{\"enabled\":true,\"SessionStart\":[{\"type\":\"command\"," +                             // | || [A.4] S4A_19    ||
        "\"command\":\"./tools/cpi-si/runners/hook.sh --event session-start\"}]}}"                                   // | || [A.4] S4A_20    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "hooks.json"), hkJSON)                                          // | || [A.4] S4A_21    ||
    rep, err := substrate.AuditSubstrate(agents)                                                                     // | || [A.4] S4A_22    ||
    if err != nil || !rep.IsClean() || rep.GamesParity != 1 {                                                        // | || [A.4] S4A_23    ||
        t.Fatalf("[SEC 4] tools+games+hooks audit failed: err=%v rep=%+v", err, rep)                                 // | || [A.4] S4A_24    ||
    }                                                                                                                // | || [A.4] S4A_25    ||
    badHk := "{\"cpi-si\":{\"SessionStart\":[{\"type\":\"command\"," +                                               // | || [A.4] S4A_26A   ||
        "\"command\":\"./tools/missing.sh\"}]}}"                                                                     // | || [A.4] S4A_26    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "hooks.json"), badHk)                                           // | || [A.4] S4A_27    ||
    repBadHook, err := substrate.AuditSubstrate(agents)                                                              // | || [A.4] S4A_28    ||
    badMsg := strings.Join(repBadHook.Failures, "\n")                                                                // | || [A.4] S4A_29    ||
    if err != nil || repBadHook.IsClean() || !strings.Contains(badMsg, "missing handler script") {                   // | || [A.4] S4A_30    ||
        t.Fatalf("[SEC 4] poisoned hooks.json should fail audit, err=%v fails=%v", err, repBadHook)                  // | || [A.4] S4A_31    ||
    }                                                                                                                // | || [A.4] S4A_32    ||
    common.AssertCheckPass(t, substrate.PreflightAudit(), "PreflightAudit")                                          // | || [A.4] S4A_33    ||
    if !substrate.IsAuditReady() {                                                                                   // | || [A.4] S4A_34    ||
        t.Fatalf("[SEC 4] IsAuditReady returned false")                                                              // | || [A.4] S4A_35    ||
    }                                                                                                                // | || [A.4] S4A_36    ||
}                                                                                                                    // | || [A.4] S4A_END   ||
// TestAuditUnit_Sec4_LanguageSubstrateParityAndPythonFenceGuard checks lang registry & parity.                      // | || [A.4] DOC_S4B   ||
func TestAuditUnit_Sec4_LanguageSubstrateParityAndPythonFenceGuard(t *testing.T) {                                   // | || [A.4] FN_S4B    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4B_01    ||
    regs := make([]map[string]any, 0, 27)                                                                            // | || [A.4] S4B_02    ||
    for i := 0; i < 27; i++ {                                                                                        // | || [A.4] S4B_03    ||
        regs = append(regs, map[string]any{                                                                          // | || [A.4] S4B_04    ||
            "index": i - 13, "tribble": "000",                                                                       // | || [A.4] S4B_05    ||
            "pronoun": fmt.Sprintf("p%02d", i), "alias": fmt.Sprintf("a%02d", i),                                    // | || [A.4] S4B_06    ||
        })                                                                                                           // | || [A.4] S4B_07    ||
    }                                                                                                                // | || [A.4] S4B_08    ||
    kwGrp := map[string]any{"audit_breakers": []string{"CLEAR", "CATCH", "THROW", "TRIPWIRE"}}                       // | || [A.4] S4B_09    ||
    validReg, _ := json.Marshal(map[string]any{                                                                      // | || [A.4] S4B_10    ||
        "block_1_metadata": map[string]any{}, "block_2_opening": map[string]any{},                                   // | || [A.4] S4B_11    ||
        "block_3_body": map[string]any{                                                                              // | || [A.4] S4B_12    ||
            "tier_1_working": map[string]any{                                                                        // | || [A.4] S4B_13    ||
                "keyword_groups": kwGrp, "register_pronouns_and_aliases": regs,                                      // | || [A.4] S4B_14    ||
            },                                                                                                       // | || [A.4] S4B_15    ||
            "tier_2_quarantine": map[string]any{"spatial_shapes_and_styles_doc": ""},                                // | || [A.4] S4B_16    ||
            "retired_artifacts": []map[string]any{{"symbol": "ext1..ext5"}},                                         // | || [A.4] S4B_17    ||
        },                                                                                                           // | || [A.4] S4B_18    ||
        "block_4_audit": map[string]any{}, "block_5_closing": map[string]any{},                                      // | || [A.4] S4B_19    ||
    })                                                                                                               // | || [A.4] S4B_20    ||
    lRegP := filepath.Join(agents, "language", "language_registry.json")                                             // | || [A.4] S4B_21    ||
    common.WriteFixtureFile(t, lRegP, string(validReg))                                                              // | || [A.4] S4B_22    ||
    clnP := filepath.Join(agents, "language", "evolution", "clean.md")                                               // | || [A.4] S4B_23    ||
    common.WriteFixtureFile(t, clnP, common.ValidMarkdownDoc("clean.md"))                                            // | || [A.4] S4B_24    ||
    rep, err := substrate.AuditSubstrate(agents)                                                                     // | || [A.4] S4B_25    ||
    if err != nil || !rep.IsClean() || rep.LangParity != 27 {                                                        // | || [A.4] S4B_26    ||
        t.Fatalf("[SEC 4] expected clean language parity=27, got err=%v rep=%+v", err, rep)                          // | || [A.4] S4B_27    ||
    }                                                                                                                // | || [A.4] S4B_28    ||
    badPy := common.ValidMarkdownDoc("bad.md") + "\n```bash\npython3 -c 'print(1)'\n```\n"                           // | || [A.4] S4B_29    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "language", "evolution", "bad.md"), badPy)                      // | || [A.4] S4B_30    ||
    badReg := strings.Replace(string(validReg), "\"CLEAR\",", "", 1)                                                 // | || [A.4] S4B_31    ||
    badReg = strings.Replace(badReg, "\"a00\"", "\"p00\"", 1)                                                        // | || [A.4] S4B_32    ||
    common.WriteFixtureFile(t, lRegP, badReg)                                                                        // | || [A.4] S4B_33    ||
    repBad, err := substrate.AuditSubstrate(agents)                                                                  // | || [A.4] S4B_34    ||
    if err != nil || repBad.IsClean() {                                                                              // | || [A.4] S4B_35    ||
        t.Fatalf("[SEC 4] poisoned language substrate unexpectedly passed")                                          // | || [A.4] S4B_36    ||
    }                                                                                                                // | || [A.4] S4B_37    ||
    joined := strings.Join(repBad.Failures, "\n")                                                                    // | || [A.4] S4B_38    ||
    wants := []string{                                                                                               // | || [A.4] S4B_39A   ||
        "missing \"CLEAR\"", "collides with its own alias", "forbidden python -c snippet",                           // | || [A.4] S4B_39    ||
    }                                                                                                                // | || [A.4] S4B_39E   ||
    for _, want := range wants {                                                                                     // | || [A.4] S4B_40    ||
        if !strings.Contains(joined, want) {                                                                         // | || [A.4] S4B_41    ||
            t.Fatalf("[SEC 4] missing expected language violation %q in:\n%s", want, joined)                         // | || [A.4] S4B_42    ||
        }                                                                                                            // | || [A.4] S4B_43    ||
    }                                                                                                                // | || [A.4] S4B_44    ||
    workspace := t.TempDir()                                                                                         // | || [A.4] S4B_45    ||
    stagedAgents := filepath.Join(workspace, "omnicode", ".agents")                                                  // | || [A.4] S4B_46    ||
    stRD := filepath.Join(stagedAgents, "README.md")                                                                 // | || [A.4] S4B_47A   ||
    common.WriteFixtureFile(t, stRD, common.ValidMarkdownDoc("README.md"))                                           // | || [A.4] S4B_47    ||
    gIn := filepath.Join(stagedAgents, "language", "reference", "GRAMMAR.md")                                        // | || [A.4] S4B_48    ||
    common.WriteFixtureFile(t, gIn, common.ValidMarkdownDoc("GRAMMAR.md"))                                           // | || [A.4] S4B_49    ||
    gOut := filepath.Join(workspace, "docs", "GRAMMAR.md")                                                           // | || [A.4] S4B_50    ||
    common.WriteFixtureFile(t, gOut, common.ValidMarkdownDoc("GRAMMAR.md"))                                          // | || [A.4] S4B_51    ||
    repOK, err := substrate.AuditSubstrate(stagedAgents)                                                             // | || [A.4] S4B_52    ||
    if err != nil || !repOK.IsClean() {                                                                              // | || [A.4] S4B_53    ||
        t.Fatalf("[SEC 4] expected matched GRAMMAR.md pair to pass, err=%v fails=%v",                                // | || [A.4] S4B_54A   ||
            err, repOK.Failures)                                                                                     // | || [A.4] S4B_54    ||
    }                                                                                                                // | || [A.4] S4B_55    ||
    driftedG := strings.Replace(common.ValidMarkdownDoc("GRAMMAR.md"), "@updated 2026-11-20",                        // | || [A.4] S4B_56    ||
        "@updated 2026-12-13", 1)                                                                                    // | || [A.4] S4B_57    ||
    common.WriteFixtureFile(t, gOut, driftedG)                                                                       // | || [A.4] S4B_58    ||
    repDrift, err := substrate.AuditSubstrate(stagedAgents)                                                          // | || [A.4] S4B_59    ||
    if err != nil || repDrift.IsClean() ||                                                                           // | || [A.4] S4B_60    ||
        !strings.Contains(strings.Join(repDrift.Failures, "\n"), "GRAMMAR.md") {                                     // | || [A.4] S4B_61    ||
        t.Fatalf("[SEC 4] expected outer docs/GRAMMAR.md drift fail, err=%v rep=%+v", err, repDrift)                 // | || [A.4] S4B_62    ||
    }                                                                                                                // | || [A.4] S4B_63    ||
}                                                                                                                    // | || [A.4] S4B_END   ||
// TestAuditUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                          // | || [A.4] DOC_B4    ||
func TestAuditUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                          // | || [A.4] FN_B4     ||
    if !IsAuditTestReady() {                                                                                         // | || [A.4] B4_RDY    ||
        t.Fatal("IsAuditTestReady returned false")                                                                   // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: 5-Block Markdown/JSON/AsciiDoc gates, open-100 dual ceilings & parity verified.",                    // | || [A.4] B4_LG1    ||
        auditUnitSuiteName)                                                                                          // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `AuditTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.          | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildAuditTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildAuditTestProofSheet synthesizes a 16-byte AuditTestProofSheet once (1x) across Sec 1..4.                     // | || [A.5] DOC_PS1   ||
func BuildAuditTestProofSheet(capVal uint32) AuditTestProofSheet {                                                   // | || [A.5] FN_PS     ||
    s1 := int8(AuditTestStatusRollback)                                                                              // | || [A.5] PS_S1A    ||
    if VerifyAuditTestCalipers() {                                                                                   // | || [A.5] PS_S1B    ||
        s1 = int8(AuditTestStatusProceed)                                                                            // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(AuditTestStatusRollback)                                                                              // | || [A.5] PS_S2A    ||
    if PreflightAuditTest() == nil {                                                                                 // | || [A.5] PS_S2B    ||
        s2 = int8(AuditTestStatusProceed)                                                                            // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(AuditTestTriadGate(capVal))                                                                           // | || [A.5] PS_S3     ||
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
    if s3 >= int8(AuditTestStatusAwait) {                                                                            // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(AuditTestStatusRollback)                                                                        // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(AuditTestStatusProceed)                                                                      // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(AuditTestStatusHalt) {                                                                      // | || [A.5] PS_VLD    ||
        validity = int8(AuditTestStatusHalt)                                                                         // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(AuditTestStatusRollback)                                                                       // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(AuditTestStatusProceed)                                                                     // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(AuditTestStatusAwait) {                                                          // | || [A.5] PS_SDD    ||
        soundness = int8(AuditTestStatusAwait)                                                                       // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := AuditTestErrFault                                                                                         // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(AuditTestStatusAwait) {                                                                 // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = AuditTestErrOk                                                                                         // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(AuditTestStatusHalt) {                                                                      // | || [A.5] PS_HLT    ||
        esc = AuditTestErrTripwire                                                                                   // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return AuditTestProofSheet{                                                                                      // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms `.agents/` audit gates catch broken links, clutter & width drift accurately.  : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightAuditTest`, `AuditTestTriadGate`, `DAR_MAP`, and `8`   : || [A.6] INTERMED  ||
// ||   :   `TestAuditUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).               : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving dual `80`/`100`-col    : || [A.6] ENGINE    ||
// ||   :   Markdown ceilings, VRAM/lang parity & hooks with 16B `AuditTestProofSheet` baton sealing under `-race`.     : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=8 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING         | [Z:+1] CLOSE   || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS               || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 T4 PORT ]--+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildAuditTestFlightCard`, `ExecuteAuditTestProbe`, Ready check.| || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `AuditTestModuleID`, `AuditTestSealed` & Block 4 A.5 proof ref.  | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitAuditTest`, `CommitAuditTest` & `@closing_contract`.   | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildAuditTestProofSheet` once (1x), stamps `AuditTestFlightCard` & readiness.        | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite probe commits until Block 4 clears `>= AuditTestStatusAwait`.   | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildAuditTestFlightCard`, `ExecuteAuditTestProbe`, `IsAuditTestReady` & `AuditTestStatusLabel`.   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildAuditTestFlightCard populates a AuditTestFlightCard once (1x) from Block 4 A.5 Proof Sheet.                  // | || [C.1] DOC_FC    ||
func BuildAuditTestFlightCard(capVal uint32) AuditTestFlightCard {                                                   // | || [C.1] FN_FC     ||
    ps := BuildAuditTestProofSheet(capVal)                                                                           // | || [C.1] FC_GATE   ||
    card := AuditTestFlightCard{                                                                                     // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteAuditTestProbe gates audit suite runs once (1x) through Block 4 A.5 Proof Sheet.                           // | || [C.1] DOC_EX    ||
func ExecuteAuditTestProbe(capVal uint32) (AuditTestStatus, error) {                                                 // | || [C.1] FN_EX     ||
    ps := BuildAuditTestProofSheet(capVal)                                                                           // | || [C.1] EX_GATE   ||
    st := AuditTestStatus(ps.T4Verdict)                                                                              // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrAuditTestPrecondition                                                                          // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsAuditTestReady returns true when BuildAuditTestProofSheet(AuditTestIdealCap) earns a baton.                     // | || [C.1] DOC_RDY   ||
func IsAuditTestReady() bool {                                                                                       // | || [C.1] FN_RDY    ||
    return BuildAuditTestProofSheet(AuditTestIdealCap).EarnedBaton != 0                                              // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// AuditTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                         // | || [C.1] DOC_STS   ||
func AuditTestStatusLabel() string {                                                                                 // | || [C.1] FN_STS    ||
    if IsAuditTestReady() {                                                                                          // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact audit-suite verdicts without silent masking.    | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 8 BIOS audit, dual-ceiling & parity checks pass cleanly under `go test -race` ) | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of substrate audit test execution )                 | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Width, clutter, link or registry parity drift stops promotion cleanly )             | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready `audit.go` locks suite closed safely )                   | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectAuditTestRailLabel projects a AuditTestFlightCard onto its Double-Rail posture label.                      // | || [C.2] DOC_PRL   ||
func ProjectAuditTestRailLabel(card AuditTestFlightCard) string {                                                    // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(AuditTestStatusHalt) {                                             // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(AuditTestStatusRollback) {                                                               // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(AuditTestStatusAwait) {                                                                  // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectAuditTestTryte5 projects a AuditTestFlightCard onto its Track 0 Tryte5 sentinel octet.                     // | || [C.2] DOC_PT5   ||
func ProjectAuditTestTryte5(card AuditTestFlightCard) uint8 {                                                        // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(AuditTestStatusHalt) {                                             // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(AuditTestStatusRollback) {                                                               // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(AuditTestStatusAwait) {                                                                  // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `AuditTestModuleID` matching Block 1 `@id` and `AuditTestSealed` earned joint baton.      | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// AuditTestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                           // | || [C.3] DOC_ID    ||
const AuditTestModuleID string = "test.unit.substrate.audit"                                                         // | || [C.3] SEAL_ID   ||
// AuditTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                         // | || [C.3] DOC_SLD   ||
const AuditTestSealed uint32 = 1                                                                                   // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitAuditTest` / `CommitAuditTest` and declares `@closing_contract`.  | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitAuditTest` checks POD pins in O(1); `CommitAuditTest` returns `(FlightCard, error)`.      | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitAuditTest returns true strictly when card satisfies Commit Law invariants cleanly.                       // | || [C.4] DOC_CAN   ||
func CanCommitAuditTest(card AuditTestFlightCard) bool {                                                             // | || [C.4] FN_CAN    ||
    return AuditTestSealed == 1 && AuditTestModuleID != "" &&                                                        // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(AuditTestStatusAwait) && card.Reserved == 0                      // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitAuditTest verifies CanCommitAuditTest before returning the verified AuditTestFlightCard.                    // | || [C.4] DOC_CMT   ||
func CommitAuditTest(card AuditTestFlightCard) (AuditTestFlightCard, error) {                                        // | || [C.4] FN_CMT    ||
    if !CanCommitAuditTest(card) {                                                                                   // | || [C.4] CMT_CHK   ||
        return AuditTestFlightCard{}, ErrAuditTestPrecondition                                                       // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms `.agents/` audit gates catch clutter, broken links & width drift accurately.  : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_unit_test`.      : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `AuditTestModuleID`, `AuditTestSealed`, `AuditTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.         : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 8 `-race` audit checks & preflight clear; FlightCard commits live.     : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches governance or width drift. : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready `audit.go` locks test suite closed safely.      : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Leviticus 22:33 (open:WEB) [C14.0[-----]]                                                : || [C.5] THIRD_REF ||
// ||   :   "who brought you out of the land of Egypt, to be your God. I am Yahweh.""                                   : || [C.5] THIRD_TXT ||
// ||   :   Triadic origin: [C62.215[+0+++]] + [C74.159[0+++-]] -> [C14.0[-----]] (ALGO-02 V2 open:WEB)                 : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
