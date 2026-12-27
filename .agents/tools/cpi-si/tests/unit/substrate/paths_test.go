// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI SUBSTRATE PATHS UNIT SUITE      | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/paths_test.go                                 | || [M.1] FILE      ||
// || | @id            test.unit.substrate.paths                                                                        | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Path Resolution)                                        | || [M.2] LAYER     ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/paths.go`                                  | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `os`, `filepath`) | `-race` verified | static           | || [M.5] PROFILE   ||
// || | @scale         O(depth) hermetic `t.TempDir()` BIOS discovery & skill-mirror drift probes                       | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/paths.go                    | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Restores working dir cleanly via `defer os.Chdir` inside isolated `t.TempDir()` trees.        | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 7 `TestPathsUnit_*` functions live in Block 4 `A.4`.        | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Proverbs 23:19                                                                                 : || [Z:-1] KJV (0)  ||
// ||   :   "Hear thou, my son, and be wise, and guide thine heart in the way." [C70.53[-0+++]]                         : || [Z:-1] KJV_TXT  ||
// ||   : @scripture_web Psalms 25:9                                                                                    : || [Z:-1] WEB (+1) ||
// ||   :   "He will guide the humble in justice. He will teach the humble his way." [C58.166[+--00]]                   : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C70.53[-0+++]] (Proverbs 23:19) | [C58.166[+--00]] (Psalms 25:9) dual-witness anchor          : || [Z:-1] ANCHOR   ||
// ||   : @principle     A reliable path resolver guides every tool into the true staged BIOS without drifting away.    : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:b5ef2abec899c0a3074ca5b7:bb9282983ea1a9a6e759c8656b286d2524f5e7641d80a017      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms `cpi-si` always locates the right `.agents/` folder across monorepos and    : || [M.8] HUMAN     ||
// ||   :     never wanders into an unrelated parent folder or confuses files with directories.                         : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Exercises `ResolveAgentsDir`, `ResolveAgentsWithMeta`, `ExpandHome`,           : || [M.8] INTERMED  ||
// ||   :     `CheckRuntimeSkillsDrift`, `PreflightPaths`, and `IsPathsReady` across all 4 Ontological Sections.        : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` parent-escape fencing behind         : || [M.8] ENGINE    ||
// ||   :     `![.agents]` parked markers with 16B `PathsTestProofSheet` baton sealing under `-race`.                   : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Paths Unit Intake, Pins & PODs   | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/paths_test.go`). | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `pathsUnitSuiteName`, host & error codes.       | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `PathsTestStatus`, `PathsTestFlightCard` & 16B `PathsTestProofSheet`.| || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/paths.go`.  | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Validates public BIOS discovery, monorepo fencing & skill-drift APIs inside `t.TempDir()`.          | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/paths.go` across all 4 Ontological Sections.                      // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib filesystem/testing packages plus `substrate` and `tests/common`.         | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps path-walk and monorepo containment probes hermetic and offline-runnable under `-race`.        | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines every directory creation to `t.TempDir()`.         | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "runtime"                                                                                                        // | || [O.2] STD_RT    ||
    "testing"                                                                                                        // | || [O.2] STD_TST   ||
                                                                                                                     // | || [O.2] SP_IMP    ||
    "omnicode/cpi_si_cli/substrate"                                                                                  // | || [O.2] INT_SUB   ||
    "omnicode/cpi_si_cli/tests/common"                                                                               // | || [O.2] INT_COM   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Corridor, Host & Diagnostic Pins | Z=0 PINS ]--------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, width ladder, `pathsUnitSuiteName`, corridor bounds, host & diagnostic codes.          | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` path probes inside Block 4.            | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyPathsTestCalipers()` inside Block 4.        | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // pathsUnitSuiteName labels the substrate/paths.go unit verification suite.                                     // | || [O.3] DOC_SN    ||
    pathsUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.paths"                                      // | || [O.3] SUITE_NM  ||
    // PathsTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                          // | || [O.3] DOC_REV   ||
    PathsTestInterfaceRev uint32 = 5                                                                               // ==| || [PIN] REV=5     ||
    // PathsTestWordMinBits locks the survival minimum binary word width (16 bits).                                  // | || [O.3] DOC_WMIN  ||
    PathsTestWordMinBits uint32 = 16                                                                                 // | || [PIN] W_MIN=16  ||
    // PathsTestWordMaxBits locks the ceiling binary word width (64 bits).                                           // | || [O.3] DOC_WMAX  ||
    PathsTestWordMaxBits uint32 = 64                                                                                 // | || [PIN] W_MAX=64  ||
    // PathsTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                              // | || [O.3] DOC_TMIN  ||
    PathsTestTritMinLanes uint32 = 8                                                                                 // | || [PIN] T_MIN=8   ||
    // PathsTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                      // | || [O.3] DOC_TMAX  ||
    PathsTestTritMaxLanes uint32 = 32                                                                                // | || [PIN] T_MAX=32  ||
    // PathsTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                       // | || [O.3] DOC_MINC  ||
    PathsTestFallbackMinCap uint32 = 16                                                                              // | || [PIN] MIN_CAP   ||
    // PathsTestIdealCap is the default balanced workstation capacity target (64).                                   // | || [O.3] DOC_IDLC  ||
    PathsTestIdealCap uint32 = 64                                                                                    // | || [DFLT] IDEAL=64 ||
    // PathsTestMaxCap is the inclusive upper capacity ceiling (256).                                                // | || [O.3] DOC_MAXC  ||
    PathsTestMaxCap uint32 = 256                                                                                     // | || [PIN] MAX_CAP   ||
    // PathsTestBufferCap selects the active default capacity bounded to PathsTestIdealCap.                          // | || [O.3] DOC_BUFC  ||
    PathsTestBufferCap uint32 = PathsTestIdealCap                                                                    // | || [DFLT] BUF_CAP  ||
    // PathsTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                  // | || [O.3] DOC_TIER  ||
    PathsTestElasticTier uint8 = 1                                                                                   // | || [DFLT] TIER=1   ||
    // PathsTestHostOS reports the target operating system name supplied by Go runtime.                              // | || [O.3] DOC_HOS   ||
    PathsTestHostOS string = runtime.GOOS                                                                            // | || [HOST] OS       ||
    // PathsTestHostArch reports the target CPU architecture name supplied by Go runtime.                            // | || [O.3] DOC_HARCH ||
    PathsTestHostArch string = runtime.GOARCH                                                                        // | || [HOST] ARCH     ||
    // PathsTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                       // | || [O.3] DOC_E0    ||
    PathsTestErrOk uint16 = 0                                                                                        // | || [ERR] OK=0      ||
    // PathsTestErrFault marks a recoverable unit suite fault [E-TST-0301] (1).                                      // | || [O.3] DOC_E1    ||
    PathsTestErrFault uint16 = 1                                                                                     // | || [ERR] FAULT=1   ||
    // PathsTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-0302] (2).                       // | || [O.3] DOC_E2    ||
    PathsTestErrTripwire uint16 = 2                                                                                // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: PathsTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `PathsTestStatus`, `PathsTestFlightCard`, 16B `PathsTestProofSheet` & sentinel error.       | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `PathsTestProofSheet` seals 16 bytes in Block 4 `A.5`; `PathsTestFlightCard` gates Block 5 witness. | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// PathsTestStatus models quad-state DAR verdicts inside substrate/paths unit probes.                                // | || [O.4] DOC_SC    ||
type PathsTestStatus int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // PathsTestStatusHalt signals an invariant tripwire halt (-2).                                                  // | || [O.4] DOC_SH    ||
    PathsTestStatusHalt PathsTestStatus = -2                                                                         // | || [O.4] HALT      ||
    // PathsTestStatusRollback signals a caught recoverable fault (-1).                                              // | || [O.4] DOC_SR    ||
    PathsTestStatusRollback PathsTestStatus = -1                                                                     // | || [O.4] ROLLBACK  ||
    // PathsTestStatusAwait signals standing neutral equilibrium (0).                                                // | || [O.4] DOC_SA    ||
    PathsTestStatusAwait PathsTestStatus = 0                                                                         // | || [O.4] AWAIT     ||
    // PathsTestStatusProceed signals clean nominal pass (+1).                                                       // | || [O.4] DOC_SP    ||
    PathsTestStatusProceed PathsTestStatus = 1                                                                       // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrPathsTestPrecondition signals a failed paths unit suite invariant [E-TST-0302].                                // | || [O.4] DOC_EP    ||
var ErrPathsTestPrecondition = errors.New("substrate paths unit suite precondition failed")                          // | || [O.4] ERR_PRE   ||
// PathsTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                              // | || [O.4] DOC_FC    ||
type PathsTestFlightCard struct {                                                                                    // | || [O.4] FC_DEF    ||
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
// PathsTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                          // | || [O.4] DOC_PS    ||
type PathsTestProofSheet struct {                                                                                    // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to PathsTestErrOk/Fault/Tripwire [E-TST-0301..0302] (6..7).                        // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib filesystem tools upfront before BIOS path-discovery checks run.           : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `PathsTestFlightCard`, `PathsTestProofSheet`) ahead of Block 3 helpers and Block 4 `TestPathsUnit_*`.       : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `PathsTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                 : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Paths Fixture Helpers & Protocol Selector | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure BIOS-tree fixture builder & corridor selector (zero `func Test*()` here).    | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `pathsTestSeedBIOS` populating minimal valid `.agents/` dirs in tempdir.  | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `PathsTestProtocolStatus` mapping bench capacity onto T4 polarity.        | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Minimal Tempdir BIOS Marker Fixture Helper | Z=0 FIXTURES ]-----------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Populates a minimal valid `.agents/` root with `README.md` and required anchor subdirectory.        | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Deduplicates staged/parent/direct monorepo fixture setup across `TestPathsUnit_*` tests cleanly.    | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses `common.WriteFixtureFile` and `os.MkdirAll` inside caller-owned `t.TempDir()`.                 | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Minimal Valid BIOS Root Seeder ([MIN/REQ]) ]------------------------------------------------------- | || [B.1.1] SEEDER  ||
// || | - - [ Group B.1.1.a: `pathsTestSeedBIOS` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// pathsTestSeedBIOS writes a minimal valid BIOS README.md and anchor subdir inside targetDir.                       // | || [B.1] DOC_SB    ||
func pathsTestSeedBIOS(t *testing.T, targetDir, anchorSub string) {                                                  // | || [B.1] FN_SB     ||
    t.Helper()                                                                                                       // | || [B.1] SB_HLP    ||
    common.WriteFixtureFile(t, filepath.Join(targetDir, "README.md"), "# BIOS\n")                                    // | || [B.1] SB_RM     ||
    _ = os.MkdirAll(filepath.Join(targetDir, anchorSub), 0o755)                                                      // | || [B.1] SB_MK     ||
}                                                                                                                    // | || [B.1] FN_SBE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `PathsTestStatusProceed`, `Await`, or `Rollback`.                | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[PathsTestFallbackMinCap ..= PathsTestMaxCap]` with `0` held at neutral `Await`.         | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `PathsTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// PathsTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                          // | || [B.2] DOC_PS    ||
func PathsTestProtocolStatus(capVal uint32) PathsTestStatus {                                                        // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return PathsTestStatusAwait                                                                                  // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < PathsTestFallbackMinCap || capVal > PathsTestMaxCap {                                                // | || [B.2] PS_OOB    ||
        return PathsTestStatusRollback                                                                               // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return PathsTestStatusProceed                                                                                  // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable fake `.agents/` layout builders tidy ahead of the path-walk tests.      : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `pathsTestSeedBIOS` and `PathsTestProtocolStatus` cleanly inside        : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestPathsUnit_*` entrypoint.              : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Paths 4-Section Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`paths_test.go`).               | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyPathsTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.  | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightPathsTest` verifying calipers & `substrate.IsPathsReady()`.        | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `PathsTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.   | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `7` race-safe `TestPathsUnit_*` tests under `go test -count=1 -race`.        | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildPathsTestProofSheet` (16B POD, 1x eval, earned baton).      | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `PathsTestStatus` pins.       | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts path-suite execution fail-closed if bench bounds ever drift out of order.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightPathsTest()` before tests run.         | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyPathsTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                           // | || [A.1] DOC_CAL   ||
func VerifyPathsTestCalipers() bool {                                                                                // | || [A.1] FN_CAL    ||
    return PathsTestInterfaceRev == 5 && pathsUnitSuiteName != "" &&                                                 // | || [A.1] REV_PIN   ||
        (PathsTestWordMinBits/2) == PathsTestTritMinLanes &&                                                         // | || [A.1] LAD_MIN   ||
        (PathsTestTritMaxLanes*2) == PathsTestWordMaxBits &&                                                         // | || [A.1] LAD_MAX   ||
        PathsTestFallbackMinCap > 0 && PathsTestFallbackMinCap <= PathsTestIdealCap &&                               // | || [A.1] ENV_LO    ||
        PathsTestIdealCap <= PathsTestMaxCap && PathsTestBufferCap >= PathsTestFallbackMinCap &&                     // | || [A.1] ENV_HI    ||
        PathsTestBufferCap <= PathsTestMaxCap &&                                                                     // | || [A.1] CORR_MAX  ||
        PathsTestErrOk == 0 && PathsTestErrFault != 0 && PathsTestErrTripwire != 0 &&                                // | || [A.1] ERR_PIN   ||
        PathsTestStatusProceed == 1 && PathsTestStatusAwait == 0 &&                                                  // | || [A.1] T4_HI     ||
        PathsTestStatusRollback == -1 && PathsTestStatusHalt == -2                                                 // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsPathsReady()` reports READY cleanly.                    | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures path discovery module is ready before running temp-dir resolution suites.                   | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Path Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// PreflightPathsTest verifies suite calipers and substrate path readiness cleanly in memory.                        // | || [A.2] DOC_PF    ||
func PreflightPathsTest() error {                                                                                    // | || [A.2] FN_PF     ||
    if !VerifyPathsTestCalipers() {                                                                                  // | || [A.2] CAL_CHK   ||
        return errors.New("paths test preflight failed: static calipers drifted")                                    // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsPathsReady() {                                                                                   // | || [A.2] RDY_CHK   ||
        return errors.New("paths test preflight failed: substrate.IsPathsReady returned false")                      // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `PathsTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.     | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`PathsTestStatusHalt`) on broken preflight before Block 5 probes commit.              | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightPathsTest` and `PathsTestProtocolStatus` cleanly in memory.                      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// PathsTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                        // | || [A.3] DOC_TG    ||
func PathsTestTriadGate(capVal uint32) PathsTestStatus {                                                             // | || [A.3] FN_TG     ||
    if PreflightPathsTest() != nil {                                                                                 // | || [A.3] GATE_WIRE ||
        return PathsTestStatusHalt                                                                                   // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return PathsTestProtocolStatus(capVal)                                                                         // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=paths_readiness@R10 | A.3=paths_triad@R15 | A.4=test_paths@R5             | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `7` `-race`-safe `TestPathsUnit_*` suites over BIOS path resolution & drift checks.    | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves explicit, staged monorepo, parked-root, env-override & skills-drift probes stay exact.       | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestPathsUnit`.                     | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=7`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestPathsUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// TestPathsUnit_Sec1_ResolveExplicitAndWalkUp verifies explicit, direct, and walk-up resolution.                    // | || [A.4] DOC_S1A   ||
func TestPathsUnit_Sec1_ResolveExplicitAndWalkUp(t *testing.T) {                                                     // | || [A.4] FN_S1A    ||
    tmp := t.TempDir()                                                                                               // | || [A.4] S1A_01    ||
    agents := filepath.Join(tmp, ".agents")                                                                          // | || [A.4] S1A_02    ||
    pathsTestSeedBIOS(t, agents, "skills")                                                                           // | || [A.4] S1A_03    ||
    common.WriteFixtureFile(t, filepath.Join(tmp, "README.md"), "# Repo\n")                                          // | || [A.4] S1A_04    ||
    if got, err := substrate.ResolveAgentsDir(tmp); err != nil || got != agents {                                    // | || [A.4] S1A_05    ||
        t.Fatalf("[SEC 1] repo-root resolve expected %s, got %q (err=%v)", agents, got, err)                         // | || [A.4] S1A_06    ||
    }                                                                                                                // | || [A.4] S1A_07    ||
    if got, err := substrate.ResolveAgentsDir(agents); err != nil || got != agents {                                 // | || [A.4] S1A_08    ||
        t.Fatalf("[SEC 1] direct resolve expected %s, got %q (err=%v)", agents, got, err)                            // | || [A.4] S1A_09    ||
    }                                                                                                                // | || [A.4] S1A_10    ||
    sub := filepath.Join(tmp, "deep", "nested")                                                                      // | || [A.4] S1A_11    ||
    _ = os.MkdirAll(sub, 0o755)                                                                                      // | || [A.4] S1A_12    ||
    t.Setenv(substrate.EnvAgentsDir, "")                                                                             // | || [A.4] S1A_13    ||
    origWD, err := os.Getwd()                                                                                        // | || [A.4] S1A_14    ||
    if err != nil {                                                                                                  // | || [A.4] S1A_15    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1A_16    ||
    }                                                                                                                // | || [A.4] S1A_17    ||
    defer func() { _ = os.Chdir(origWD) }()                                                                          // | || [A.4] S1A_18    ||
    if err := os.Chdir(sub); err != nil {                                                                            // | || [A.4] S1A_19    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1A_20    ||
    }                                                                                                                // | || [A.4] S1A_21    ||
    if got, err := substrate.ResolveAgentsDir(""); err != nil || got != agents {                                     // | || [A.4] S1A_22    ||
        t.Fatalf("[SEC 1] walk-up expected %s, got %q (err=%v)", agents, got, err)                                   // | || [A.4] S1A_23    ||
    }                                                                                                                // | || [A.4] S1A_24    ||
}                                                                                                                    // | || [A.4] S1A_END   ||
// TestPathsUnit_Sec1_ResolveStagedMonorepoAndPreventParentEscape checks staged & parked roots.                      // | || [A.4] DOC_S1B   ||
func TestPathsUnit_Sec1_ResolveStagedMonorepoAndPreventParentEscape(t *testing.T) {                                  // | || [A.4] FN_S1B    ||
    parent := t.TempDir()                                                                                            // | || [A.4] S1B_01    ||
    staleParentAgents := filepath.Join(parent, ".agents")                                                            // | || [A.4] S1B_02    ||
    pathsTestSeedBIOS(t, staleParentAgents, "skills")                                                                // | || [A.4] S1B_03    ||
    workspace := filepath.Join(parent, "workspace")                                                                  // | || [A.4] S1B_04    ||
    _ = os.MkdirAll(filepath.Join(workspace, "![.agents]"), 0o755)                                                   // | || [A.4] S1B_05    ||
    stagedAgents := filepath.Join(workspace, substrate.StagedAgentsChild, ".agents")                                 // | || [A.4] S1B_06    ||
    pathsTestSeedBIOS(t, stagedAgents, "skills")                                                                     // | || [A.4] S1B_07    ||
    if got, err := substrate.ResolveAgentsDir(workspace); err != nil || got != stagedAgents {                        // | || [A.4] S1B_08    ||
        t.Fatalf("[SEC 1] monorepo resolve expected %s, got %q (err=%v)", stagedAgents, got, err)                    // | || [A.4] S1B_09    ||
    }                                                                                                                // | || [A.4] S1B_10    ||
    t.Setenv(substrate.EnvAgentsDir, "")                                                                             // | || [A.4] S1B_11    ||
    origWD, err := os.Getwd()                                                                                        // | || [A.4] S1B_12    ||
    if err != nil {                                                                                                  // | || [A.4] S1B_13    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1B_14    ||
    }                                                                                                                // | || [A.4] S1B_15    ||
    defer func() { _ = os.Chdir(origWD) }()                                                                          // | || [A.4] S1B_16    ||
    if err := os.Chdir(workspace); err != nil {                                                                      // | || [A.4] S1B_17    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1B_18    ||
    }                                                                                                                // | || [A.4] S1B_19    ||
    if got, err := substrate.ResolveAgentsDir(""); err != nil || got != stagedAgents {                               // | || [A.4] S1B_20    ||
        t.Fatalf("[SEC 1] walk-up escaped to %q instead of %s (err=%v)", got, stagedAgents, err)                     // | || [A.4] S1B_21    ||
    }                                                                                                                // | || [A.4] S1B_22    ||
    nestedDocs := filepath.Join(workspace, "docs", "nested")                                                         // | || [A.4] S1B_23    ||
    _ = os.MkdirAll(nestedDocs, 0o755)                                                                               // | || [A.4] S1B_24    ||
    if err := os.Chdir(nestedDocs); err != nil {                                                                     // | || [A.4] S1B_25    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1B_26    ||
    }                                                                                                                // | || [A.4] S1B_27    ||
    if got, err := substrate.ResolveAgentsDir(""); err != nil || got != stagedAgents {                               // | || [A.4] S1B_28    ||
        t.Fatalf("[SEC 1] nested walk-up expected %s, got %q (err=%v)", stagedAgents, got, err)                      // | || [A.4] S1B_29    ||
    }                                                                                                                // | || [A.4] S1B_30    ||
    directAgents := filepath.Join(workspace, ".agents")                                                              // | || [A.4] S1B_31    ||
    pathsTestSeedBIOS(t, directAgents, "skills")                                                                     // | || [A.4] S1B_32    ||
    if got, err := substrate.ResolveAgentsDir(workspace); err != nil || got != directAgents {                        // | || [A.4] S1B_33    ||
        t.Fatalf("[SEC 1] direct precedence expected %s, got %q (err=%v)", directAgents, got, err)                   // | || [A.4] S1B_34    ||
    }                                                                                                                // | || [A.4] S1B_35    ||
    altRoot := filepath.Join(parent, "alt-workspace")                                                                // | || [A.4] S1B_36    ||
    _ = os.MkdirAll(filepath.Join(altRoot, substrate.ParkedAgentsMarker), 0o755)                                     // | || [A.4] S1B_37    ||
    altStaged := filepath.Join(altRoot, "bios-stage", ".agents")                                                     // | || [A.4] S1B_38    ||
    pathsTestSeedBIOS(t, altStaged, "host")                                                                          // | || [A.4] S1B_39    ||
    res, err := substrate.ResolveAgentsWithMeta(altRoot)                                                             // | || [A.4] S1B_40    ||
    if err != nil || res.Path != altStaged || res.Mode != "staged" || !res.ParkedRoot {                              // | || [A.4] S1B_41    ||
        t.Fatalf("[SEC 1] parked-root staged resolve mismatch: res=%+v err=%v", res, err)                            // | || [A.4] S1B_42    ||
    }                                                                                                                // | || [A.4] S1B_43    ||
}                                                                                                                    // | || [A.4] S1B_END   ||
// TestPathsUnit_Sec2_RejectsPlainRepoAndInvalidExplicit rejects plain repos and missing paths.                      // | || [A.4] DOC_S2    ||
func TestPathsUnit_Sec2_RejectsPlainRepoAndInvalidExplicit(t *testing.T) {                                           // | || [A.4] FN_S2     ||
    tmp := t.TempDir()                                                                                               // | || [A.4] S2_01     ||
    common.WriteFixtureFile(t, filepath.Join(tmp, "README.md"), "# Plain Repo\n")                                    // | || [A.4] S2_02     ||
    stReadme := filepath.Join(tmp, substrate.StagedAgentsChild, "README.md")                                         // | || [A.4] S2_03     ||
    common.WriteFixtureFile(t, stReadme, "# Staged Without Agents\n")                                                // | || [A.4] S2_04     ||
    if _, err := substrate.ResolveAgentsDir(tmp); err == nil {                                                       // | || [A.4] S2_05     ||
        t.Fatalf("[SEC 2] plain README repo should not pass IsAgentsRoot")                                           // | || [A.4] S2_06     ||
    }                                                                                                                // | || [A.4] S2_07     ||
    if _, err := substrate.ResolveAgentsDir(filepath.Join(tmp, "nonexistent")); err == nil {                         // | || [A.4] S2_08     ||
        t.Fatalf("[SEC 2] missing explicit path unexpectedly succeeded")                                             // | || [A.4] S2_09     ||
    }                                                                                                                // | || [A.4] S2_10     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestPathsUnit_Sec3_PredicatesAndHomeExpansion verifies file/dir predicates and ExpandHome.                        // | || [A.4] DOC_S3A   ||
func TestPathsUnit_Sec3_PredicatesAndHomeExpansion(t *testing.T) {                                                   // | || [A.4] FN_S3A    ||
    tmp := t.TempDir()                                                                                               // | || [A.4] S3A_01    ||
    f := filepath.Join(tmp, "doc.md")                                                                                // | || [A.4] S3A_02    ||
    common.WriteFixtureFile(t, f, "hi\n")                                                                            // | || [A.4] S3A_03    ||
    if !substrate.FileExists(f) || substrate.DirExists(f) {                                                          // | || [A.4] S3A_04    ||
        t.Fatalf("[SEC 3] file predicate confused regular file with dir")                                            // | || [A.4] S3A_05    ||
    }                                                                                                                // | || [A.4] S3A_06    ||
    if !substrate.DirExists(tmp) || substrate.FileExists(tmp) {                                                      // | || [A.4] S3A_07    ||
        t.Fatalf("[SEC 3] dir predicate confused dir with regular file")                                             // | || [A.4] S3A_08    ||
    }                                                                                                                // | || [A.4] S3A_09    ||
    if substrate.ExpandHome("/abs/unchanged") != "/abs/unchanged" ||                                                 // | || [A.4] S3A_10    ||
        substrate.ExpandHome("") != "" {                                                                             // | || [A.4] S3A_11    ||
        t.Fatalf("[SEC 3] ExpandHome altered non-home path")                                                         // | || [A.4] S3A_12    ||
    }                                                                                                                // | || [A.4] S3A_13    ||
}                                                                                                                    // | || [A.4] S3A_END   ||
// TestPathsUnit_Sec3_RuntimeSkillsDriftReadOnly verifies read-only skills mirror drift checks.                      // | || [A.4] DOC_S3B   ||
func TestPathsUnit_Sec3_RuntimeSkillsDriftReadOnly(t *testing.T) {                                                   // | || [A.4] FN_S3B    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S3B_01    ||
    aMD := "---\nname: alpha\ndescription: A\n---\n"                                                                 // | || [A.4] S3B_02    ||
    bMD := "---\nname: beta\ndescription: B\n---\n"                                                                  // | || [A.4] S3B_03    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "skills", "alpha", "SKILL.md"), aMD)                            // | || [A.4] S3B_04    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "skills", "beta", "SKILL.md"), bMD)                             // | || [A.4] S3B_05    ||
    absentDir := filepath.Join(t.TempDir(), "absent")                                                                // | || [A.4] S3B_06    ||
    missingRT := substrate.CheckRuntimeSkillsDrift(agents, absentDir)                                                // | || [A.4] S3B_07    ||
    if missingRT.RuntimeExists {                                                                                     // | || [A.4] S3B_08    ||
        t.Fatalf("[SEC 3] missing runtime dir unexpectedly marked RuntimeExists=true")                               // | || [A.4] S3B_09    ||
    }                                                                                                                // | || [A.4] S3B_10    ||
    rtDir := t.TempDir()                                                                                             // | || [A.4] S3B_11    ||
    covPath := filepath.Join(agents, "skills", "cpi-si-covenant", "SKILL.md")                                        // | || [A.4] S3B_12    ||
    covenantBytes, err := os.ReadFile(covPath)                                                                       // | || [A.4] S3B_13    ||
    if err != nil {                                                                                                  // | || [A.4] S3B_14    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3B_15    ||
    }                                                                                                                // | || [A.4] S3B_16    ||
    rtCov := filepath.Join(rtDir, "cpi-si-covenant", "SKILL.md")                                                     // | || [A.4] S3B_17    ||
    common.WriteFixtureFile(t, rtCov, string(covenantBytes))                                                         // | || [A.4] S3B_18    ||
    oldAlpha := "---\nname: alpha\ndescription: OLD\n---\n"                                                          // | || [A.4] S3B_19    ||
    common.WriteFixtureFile(t, filepath.Join(rtDir, "alpha", "SKILL.md"), oldAlpha)                                  // | || [A.4] S3B_20    ||
    unrelP := filepath.Join(rtDir, "unrelated-plugin-skill", "SKILL.md")                                             // | || [A.4] S3B_21A   ||
    common.WriteFixtureFile(t, unrelP, "ignored")                                                                    // | || [A.4] S3B_21    ||
    drift := substrate.CheckRuntimeSkillsDrift(agents, rtDir)                                                        // | || [A.4] S3B_22    ||
    if !drift.RuntimeExists || drift.Checked != 3 {                                                                  // | || [A.4] S3B_23    ||
        t.Fatalf("[SEC 3] expected 3 checked skills on existing runtime, got %+v", drift)                            // | || [A.4] S3B_24    ||
    }                                                                                                                // | || [A.4] S3B_25    ||
    if len(drift.DriftedSkills) != 1 || drift.DriftedSkills[0] != "alpha" {                                          // | || [A.4] S3B_26    ||
        t.Fatalf("[SEC 3] expected drifted=[alpha], got %+v", drift.DriftedSkills)                                   // | || [A.4] S3B_27    ||
    }                                                                                                                // | || [A.4] S3B_28    ||
    if len(drift.MissingSkills) != 1 || drift.MissingSkills[0] != "beta" {                                           // | || [A.4] S3B_29    ||
        t.Fatalf("[SEC 3] expected missing=[beta], got %+v", drift.MissingSkills)                                    // | || [A.4] S3B_30    ||
    }                                                                                                                // | || [A.4] S3B_31    ||
}                                                                                                                    // | || [A.4] S3B_END   ||
// TestPathsUnit_Sec4_EnvOverridePreflightAndReadiness checks env override & path readiness.                         // | || [A.4] DOC_S4    ||
func TestPathsUnit_Sec4_EnvOverridePreflightAndReadiness(t *testing.T) {                                             // | || [A.4] FN_S4     ||
    tmp := t.TempDir()                                                                                               // | || [A.4] S4_01     ||
    agents := filepath.Join(tmp, "custom-agents")                                                                    // | || [A.4] S4_02     ||
    pathsTestSeedBIOS(t, agents, "host")                                                                             // | || [A.4] S4_03     ||
    t.Setenv(substrate.EnvAgentsDir, agents)                                                                         // | || [A.4] S4_04     ||
    if got, err := substrate.ResolveAgentsDir(""); err != nil || got != agents {                                     // | || [A.4] S4_05     ||
        t.Fatalf("[SEC 4] env override expected %s, got %q (err=%v)", agents, got, err)                              // | || [A.4] S4_06     ||
    }                                                                                                                // | || [A.4] S4_07     ||
    common.AssertCheckPass(t, substrate.PreflightPaths(), "PreflightPaths")                                          // | || [A.4] S4_08     ||
    if !substrate.IsPathsReady() {                                                                                   // | || [A.4] S4_09     ||
        t.Fatalf("[SEC 4] IsPathsReady returned false")                                                              // | || [A.4] S4_10     ||
    }                                                                                                                // | || [A.4] S4_11     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestPathsUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                          // | || [A.4] DOC_B4    ||
func TestPathsUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                          // | || [A.4] FN_B4     ||
    if !IsPathsTestReady() {                                                                                         // | || [A.4] B4_RDY    ||
        t.Fatal("IsPathsTestReady returned false")                                                                   // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: BIOS vs repo-root discrimination & env overrides verified.",                                         // | || [A.4] B4_LG1    ||
        pathsUnitSuiteName)                                                                                          // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `PathsTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.          | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildPathsTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildPathsTestProofSheet synthesizes a 16-byte PathsTestProofSheet once (1x) across Sec 1..4.                     // | || [A.5] DOC_PS1   ||
func BuildPathsTestProofSheet(capVal uint32) PathsTestProofSheet {                                                   // | || [A.5] FN_PS     ||
    s1 := int8(PathsTestStatusRollback)                                                                              // | || [A.5] PS_S1A    ||
    if VerifyPathsTestCalipers() {                                                                                   // | || [A.5] PS_S1B    ||
        s1 = int8(PathsTestStatusProceed)                                                                            // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(PathsTestStatusRollback)                                                                              // | || [A.5] PS_S2A    ||
    if PreflightPathsTest() == nil {                                                                                 // | || [A.5] PS_S2B    ||
        s2 = int8(PathsTestStatusProceed)                                                                            // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(PathsTestTriadGate(capVal))                                                                           // | || [A.5] PS_S3     ||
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
    if s3 >= int8(PathsTestStatusAwait) {                                                                            // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(PathsTestStatusRollback)                                                                        // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(PathsTestStatusProceed)                                                                      // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(PathsTestStatusHalt) {                                                                      // | || [A.5] PS_VLD    ||
        validity = int8(PathsTestStatusHalt)                                                                         // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(PathsTestStatusRollback)                                                                       // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(PathsTestStatusProceed)                                                                     // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(PathsTestStatusAwait) {                                                          // | || [A.5] PS_SDD    ||
        soundness = int8(PathsTestStatusAwait)                                                                       // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := PathsTestErrFault                                                                                         // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(PathsTestStatusAwait) {                                                                 // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = PathsTestErrOk                                                                                         // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(PathsTestStatusHalt) {                                                                      // | || [A.5] PS_HLT    ||
        esc = PathsTestErrTripwire                                                                                   // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return PathsTestProofSheet{                                                                                      // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms `.agents/` discovery never escapes monorepo roots or misreads mirrors.        : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightPathsTest`, `PathsTestTriadGate`, `DAR_MAP`, and `7`   : || [A.6] INTERMED  ||
// ||   :   `TestPathsUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).               : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving walk-up containment,   : || [A.6] ENGINE    ||
// ||   :   parked-root staging, and read-only skills drift with 16B `PathsTestProofSheet` baton sealing under `-race`. : || [A.6] ENGINE+   ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildPathsTestFlightCard`, `ExecutePathsTestProbe`, Ready check.| || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `PathsTestModuleID`, `PathsTestSealed` & Block 4 A.5 proof ref.  | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitPathsTest`, `CommitPathsTest` & `@closing_contract`.   | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildPathsTestProofSheet` once (1x), stamps `PathsTestFlightCard` & readiness.        | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite probe commits until Block 4 clears `>= PathsTestStatusAwait`.   | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildPathsTestFlightCard`, `ExecutePathsTestProbe`, `IsPathsTestReady` & `PathsTestStatusLabel`.   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildPathsTestFlightCard populates a PathsTestFlightCard once (1x) from Block 4 A.5 Proof Sheet.                  // | || [C.1] DOC_FC    ||
func BuildPathsTestFlightCard(capVal uint32) PathsTestFlightCard {                                                   // | || [C.1] FN_FC     ||
    ps := BuildPathsTestProofSheet(capVal)                                                                           // | || [C.1] FC_GATE   ||
    card := PathsTestFlightCard{                                                                                     // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecutePathsTestProbe gates paths suite runs once (1x) through Block 4 A.5 Proof Sheet.                           // | || [C.1] DOC_EX    ||
func ExecutePathsTestProbe(capVal uint32) (PathsTestStatus, error) {                                                 // | || [C.1] FN_EX     ||
    ps := BuildPathsTestProofSheet(capVal)                                                                           // | || [C.1] EX_GATE   ||
    st := PathsTestStatus(ps.T4Verdict)                                                                              // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrPathsTestPrecondition                                                                          // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsPathsTestReady returns true when BuildPathsTestProofSheet(PathsTestIdealCap) earns a baton.                     // | || [C.1] DOC_RDY   ||
func IsPathsTestReady() bool {                                                                                       // | || [C.1] FN_RDY    ||
    return BuildPathsTestProofSheet(PathsTestIdealCap).EarnedBaton != 0                                              // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// PathsTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                         // | || [C.1] DOC_STS   ||
func PathsTestStatusLabel() string {                                                                                 // | || [C.1] FN_STS    ||
    if IsPathsTestReady() {                                                                                          // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact path-suite verdicts without silent masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 7 BIOS path resolution & drift checks pass cleanly under `go test -race` )      | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of path discovery test execution )                  | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Escaped walk-up or broken skills-drift trap stops promotion cleanly )               | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready `paths.go` locks suite closed safely )                   | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectPathsTestRailLabel projects a PathsTestFlightCard onto its Double-Rail posture label.                      // | || [C.2] DOC_PRL   ||
func ProjectPathsTestRailLabel(card PathsTestFlightCard) string {                                                    // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(PathsTestStatusHalt) {                                             // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(PathsTestStatusRollback) {                                                               // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(PathsTestStatusAwait) {                                                                  // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectPathsTestTryte5 projects a PathsTestFlightCard onto its Track 0 Tryte5 sentinel octet.                     // | || [C.2] DOC_PT5   ||
func ProjectPathsTestTryte5(card PathsTestFlightCard) uint8 {                                                        // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(PathsTestStatusHalt) {                                             // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(PathsTestStatusRollback) {                                                               // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(PathsTestStatusAwait) {                                                                  // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `PathsTestModuleID` matching Block 1 `@id` and `PathsTestSealed` earned joint baton.      | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// PathsTestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                           // | || [C.3] DOC_ID    ||
const PathsTestModuleID string = "test.unit.substrate.paths"                                                         // | || [C.3] SEAL_ID   ||
// PathsTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                         // | || [C.3] DOC_SLD   ||
const PathsTestSealed uint32 = 1                                                                                   // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitPathsTest` / `CommitPathsTest` and declares `@closing_contract`.  | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitPathsTest` checks POD pins in O(1); `CommitPathsTest` returns `(FlightCard, error)`.      | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitPathsTest returns true strictly when card satisfies Commit Law invariants cleanly.                       // | || [C.4] DOC_CAN   ||
func CanCommitPathsTest(card PathsTestFlightCard) bool {                                                             // | || [C.4] FN_CAN    ||
    return PathsTestSealed == 1 && PathsTestModuleID != "" &&                                                        // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(PathsTestStatusAwait) && card.Reserved == 0                      // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitPathsTest verifies CanCommitPathsTest before returning the verified PathsTestFlightCard.                    // | || [C.4] DOC_CMT   ||
func CommitPathsTest(card PathsTestFlightCard) (PathsTestFlightCard, error) {                                        // | || [C.4] FN_CMT    ||
    if !CanCommitPathsTest(card) {                                                                                   // | || [C.4] CMT_CHK   ||
        return PathsTestFlightCard{}, ErrPathsTestPrecondition                                                       // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms `.agents/` discovery stays inside the right repo and catches mirror drift.    : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_unit_test`.      : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `PathsTestModuleID`, `PathsTestSealed`, `PathsTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.         : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 7 `-race` paths checks & preflight clear; FlightCard commits live.     : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches path escape or drift.      : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready `paths.go` locks test suite closed safely.      : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key 1 Kings 2:34 (open:WEB) [C36.57[-+-0-]]                                                  : || [C.5] THIRD_REF ||
// ||   :   "Then Benaiah the son of Jehoiada went up, and fell on him, and killed him; and he was buried in his own    : || [C.5] THIRD_TXT ||
// ||   :   house in the wilderness."                                                                                   : || [C.5] THIRD_TX2 ||
// ||   :   Triadic origin: [C70.53[-0+++]] + [C58.169[+--+0]] -> [C36.57[-+-0-]] (ALGO-02 V2 open:WEB)                 : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
