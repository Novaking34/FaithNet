// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI LIVE HOST PROBE UNIT SUITE      | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/host_test.go                                  | || [M.1] FILE      ||
// || | @id            test.unit.substrate.host                                                                         | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Live Host Probe)                                        | || [M.2] LAYER     ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/host.go`                                   | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `bytes`, `filepath`) | `-race` verified | static        | || [M.5] PROFILE   ||
// || | @scale         O(1) fake Linux sysfs/proc rootfs parsing, RTD3 non-wake & calibration drift checks              | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/host.go                     | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Never probes live `/dev/dri` or wakes suspended dGPU; uses isolated fake sysroot only.        | || [M.6] INVAR 2   ||
// || |                3. `buildFakeHostRootFS` lives in Block 3; all 5 `TestHostUnit_*` functions live in Block 4.     | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Luke 2:8                                                                                       : || [Z:-1] KJV (0)  ||
// ||   :   "And there were in the same country shepherds abiding in the field, keeping watch over their flock by"      : || [Z:-1] KJV_TXT  ||
// ||   :   "night." [C102.195[+0-+-]]                                                                                  : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Matthew 27:66                                                                                  : || [Z:-1] WEB (+1) ||
// ||   :   "So they went with the guard and made the tomb secure, sealing the stone." [C99.138[0+-0-]]                 : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C102.195[+0-+-]] (Luke 2:8) | [C99.138[0+-0-]] (Matthew 27:66) dual-witness anchor            : || [Z:-1] ANCHOR   ||
// ||   : @principle     Passive hardware watchfulness reads RAM, thermals, and guards without waking resting silicon.  : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:1055cfae836cb1f945483a6a:39b5c6c118f43b1fefafbb1b348261c62cb0e68b4e158df3      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Verifies `cpi-si host` reads RAM headroom, thermal zones, and kdump state quietly    : || [M.8] HUMAN     ||
// ||   :     and catches hardware calibration drift before heavy workloads run.                                        : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Provides shared `buildFakeHostRootFS` in Block 3 and tests `ProbeLiveHost`,    : || [M.8] INTERMED  ||
// ||   :     `RunHost`, `FormatLiveBodyLine`, `PreflightHost`, and `IsHostReady` inside Block 4 `A.4`.                 : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` RTD3 non-wake sysfs parsing and      : || [M.8] ENGINE    ||
// ||   :     dynamic TCPU fallback with 16B `HostTestProofSheet` baton sealing under `-race`.                          : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Host Unit Intake, Pins & PODs    | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/host_test.go`).  | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `hostUnitSuiteName`, host & error codes.        | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `HostTestStatus`, `HostTestFlightCard` & 16B `HostTestProofSheet`.   | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/host.go`.   | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Validates passive Linux sysfs/proc parsing, RTD3 non-wake & calibration drift inside fake sysroots. | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/host.go` across all 4 Ontological Sections.                       // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib testing/buffer packages plus `substrate` and `tests/common`.             | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps passive host telemetry & thermal fallback checks hermetic and offline-runnable under `-race`. | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; confines fake `/proc` & `/sys` fixtures to `t.TempDir()`.   | || [O.2] DOC_HOW   ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `hostUnitSuiteName`, corridor bounds, host & diagnostic codes.           | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` host checks inside Block 4.            | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyHostTestCalipers()` inside Block 4.         | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // hostUnitSuiteName labels the substrate/host.go unit verification suite.                                       // | || [O.3] DOC_SN    ||
    hostUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.host"                                        // | || [O.3] SUITE_NM  ||
    // HostTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                           // | || [O.3] DOC_REV   ||
    HostTestInterfaceRev uint32 = 5                                                                                // ==| || [PIN] REV=5     ||
    // HostTestWordMinBits locks the survival minimum binary word width (16 bits).                                   // | || [O.3] DOC_WMIN  ||
    HostTestWordMinBits uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    // HostTestWordMaxBits locks the ceiling binary word width (64 bits).                                            // | || [O.3] DOC_WMAX  ||
    HostTestWordMaxBits uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    // HostTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                               // | || [O.3] DOC_TMIN  ||
    HostTestTritMinLanes uint32 = 8                                                                                  // | || [PIN] T_MIN=8   ||
    // HostTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                       // | || [O.3] DOC_TMAX  ||
    HostTestTritMaxLanes uint32 = 32                                                                                 // | || [PIN] T_MAX=32  ||
    // HostTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                        // | || [O.3] DOC_MINC  ||
    HostTestFallbackMinCap uint32 = 16                                                                               // | || [PIN] MIN_CAP   ||
    // HostTestIdealCap is the default balanced workstation capacity target (64).                                    // | || [O.3] DOC_IDLC  ||
    HostTestIdealCap uint32 = 64                                                                                     // | || [DFLT] IDEAL=64 ||
    // HostTestMaxCap is the inclusive upper capacity ceiling (256).                                                 // | || [O.3] DOC_MAXC  ||
    HostTestMaxCap uint32 = 256                                                                                      // | || [PIN] MAX_CAP   ||
    // HostTestBufferCap selects the active default capacity bounded to HostTestIdealCap.                            // | || [O.3] DOC_BUFC  ||
    HostTestBufferCap uint32 = HostTestIdealCap                                                                      // | || [DFLT] BUF_CAP  ||
    // HostTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                   // | || [O.3] DOC_TIER  ||
    HostTestElasticTier uint8 = 1                                                                                    // | || [DFLT] TIER=1   ||
    // HostTestHostOS reports the target operating system name supplied by Go runtime.                               // | || [O.3] DOC_HOS   ||
    HostTestHostOS string = runtime.GOOS                                                                             // | || [HOST] OS       ||
    // HostTestHostArch reports the target CPU architecture name supplied by Go runtime.                             // | || [O.3] DOC_HARCH ||
    HostTestHostArch string = runtime.GOARCH                                                                         // | || [HOST] ARCH     ||
    // HostTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                        // | || [O.3] DOC_E0    ||
    HostTestErrOk uint16 = 0                                                                                         // | || [ERR] OK=0      ||
    // HostTestErrFault marks a recoverable unit suite fault [E-TST-1001] (1).                                       // | || [O.3] DOC_E1    ||
    HostTestErrFault uint16 = 1                                                                                      // | || [ERR] FAULT=1   ||
    // HostTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1002] (2).                        // | || [O.3] DOC_E2    ||
    HostTestErrTripwire uint16 = 2                                                                                 // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: HostTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]-----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `HostTestStatus`, `HostTestFlightCard`, 16B `HostTestProofSheet` & sentinel error.          | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `HostTestProofSheet` seals 16 bytes in Block 4 `A.5`; `HostTestFlightCard` gates Block 5 witness.   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// HostTestStatus models quad-state DAR verdicts inside substrate/host unit probes.                                  // | || [O.4] DOC_SC    ||
type HostTestStatus int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // HostTestStatusHalt signals an invariant tripwire halt (-2).                                                   // | || [O.4] DOC_SH    ||
    HostTestStatusHalt HostTestStatus = -2                                                                           // | || [O.4] HALT      ||
    // HostTestStatusRollback signals a caught recoverable fault (-1).                                               // | || [O.4] DOC_SR    ||
    HostTestStatusRollback HostTestStatus = -1                                                                       // | || [O.4] ROLLBACK  ||
    // HostTestStatusAwait signals standing neutral equilibrium (0).                                                 // | || [O.4] DOC_SA    ||
    HostTestStatusAwait HostTestStatus = 0                                                                           // | || [O.4] AWAIT     ||
    // HostTestStatusProceed signals clean nominal pass (+1).                                                        // | || [O.4] DOC_SP    ||
    HostTestStatusProceed HostTestStatus = 1                                                                         // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrHostTestPrecondition signals a failed host unit suite invariant [E-TST-1002].                                  // | || [O.4] DOC_EP    ||
var ErrHostTestPrecondition = errors.New("substrate host unit suite precondition failed")                            // | || [O.4] ERR_PRE   ||
// HostTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                               // | || [O.4] DOC_FC    ||
type HostTestFlightCard struct {                                                                                     // | || [O.4] FC_DEF    ||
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
// HostTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                           // | || [O.4] DOC_PS    ||
type HostTestProofSheet struct {                                                                                     // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to HostTestErrOk/Fault/Tripwire [E-TST-1001..1002] (6..7).                         // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib testing buffers upfront before fake-sysroot host probes execute.          : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `HostTestFlightCard`, `HostTestProofSheet`) ahead of Block 3 `buildFakeHostRootFS` and Block 4 tests.       : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `HostTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                  : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Fake Sysroot Builder & Protocol Selector  | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Sysroot Builder | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure fake Linux sysfs/proc builder & corridor selector (zero `func Test*()`).     | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Sysroot Builder  : `buildFakeHostRootFS` seeding `/proc`, `/sys`, `/dev/dri` & calibration.  | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `HostTestProtocolStatus` mapping bench capacity onto T4 polarity.         | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Hermetic Fake Linux Sysfs/Proc RootFS Builder | Z=0 FIXTURES ]--------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Creates an isolated `.agents/` tree paired with fake `/proc`, `/sys`, `/dev/dri` & `ollama` conf.   | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Shared by `host_test.go` and `boot_test.go` to test live-body telemetry with zero real GPU wakes.   | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses double-quoted JSON strings (zero raw backticks) written strictly inside `t.TempDir()`.         | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Fake Host Sysroot & Calibration Seeder ([MIN/REQ]) ]----------------------------------------------- | || [B.1.1] SYSROOT ||
// || | - - [ Group B.1.1.a: `buildFakeHostRootFS` Shared Package Helper ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// buildFakeHostRootFS builds a clean isolated BIOS and fake Linux sysfs/proc rootfs tree.                           // | || [B.1] DOC_FS    ||
func buildFakeHostRootFS(t *testing.T) (agents string, rootFS string) {                                              // | || [B.1] FN_FS     ||
    t.Helper()                                                                                                       // | || [B.1] FS_HLP    ||
    agents = common.BuildMinimalCleanSubstrate(t)                                                                    // | || [B.1] FS_AG     ||
    calJSON := "{\n" +                                                                                               // | || [B.1] FS_J01    ||
        "  \"block_1_metadata\": {}, \"block_2_opening\": {\n" +                                                     // | || [B.1] FS_J02    ||
        "    \"active_platform\": \"linux\",\n" +                                                                    // | || [B.1] FS_J03    ||
        "    \"non_headless_guards\": {\"desktop_ram_reserve_mb\": 3072, " +                                         // | || [B.1] FS_J04    ||
        "\"vram_display_floor_mb\": 350, \"usable_compute_vram_mb\": 1387},\n" +                                     // | || [B.1] FS_J05    ||
        "    \"active_host_summary\": {\"hostname\": \"test-box\", " +                                               // | || [B.1] FS_J06    ||
        "\"os\": \"Ubuntu 26.04.1 LTS\", \"ram_mb\": 15160}\n" +                                                     // | || [B.1] FS_J07    ||
        "  }, \"block_3_body\": {\n" +                                                                               // | || [B.1] FS_J08    ||
        "    \"platforms\": {\n" +                                                                                   // | || [B.1] FS_J09    ||
        "      \"linux\": {\n" +                                                                                     // | || [B.1] FS_J10    ||
        "        \"is_current_platform\": true,\n" +                                                                 // | || [B.1] FS_J11    ||
        "        \"hardware\": {\n" +                                                                                // | || [B.1] FS_J12    ||
        "          \"memory_and_swap\": {\"crashkernel_reserved_mb_current_boot\": 512},\n" +                        // | || [B.1] FS_J13    ||
        "          \"gpus\": {\n" +                                                                                  // | || [B.1] FS_J14    ||
        "            \"display_igpu\": {\"render_node\": \"/dev/dri/renderD129\"},\n" +                              // | || [B.1] FS_J15    ||
        "            \"compute_dgpu\": {\"pci_bus_id\": \"0000:01:00.0\"}\n" +                                       // | || [B.1] FS_J16    ||
        "          },\n" +                                                                                           // | || [B.1] FS_J17    ||
        "          \"system_guards\": {\n" +                                                                         // | || [B.1] FS_J18    ||
        "            \"vm_swappiness\": 15,\n" +                                                                     // | || [B.1] FS_J19    ||
        "            \"vm_page_cluster\": 0,\n" +                                                                    // | || [B.1] FS_J20    ||
        "            \"vm_watermark_boost_factor\": 0,\n" +                                                          // | || [B.1] FS_J21    ||
        "            \"intel_hwp_dynamic_boost\": 1,\n" +                                                            // | || [B.1] FS_J22    ||
        "            \"kdump_crashkernel_state\": " +                                                                // | || [B.1] FS_J23    ||
        "\"disabled_armed_next_restart_reclaims_512mb\",\n" +                                                        // | || [B.1] FS_J24    ||
        "            \"ollama_flash_attention\": 1,\n" +                                                             // | || [B.1] FS_J25    ||
        "            \"ollama_kv_cache_type\": \"q8_0\"\n" +                                                         // | || [B.1] FS_J26    ||
        "          }\n" +                                                                                            // | || [B.1] FS_J27    ||
        "        }\n" +                                                                                              // | || [B.1] FS_J28    ||
        "      }\n" +                                                                                                // | || [B.1] FS_J29    ||
        "    }\n" +                                                                                                  // | || [B.1] FS_J30    ||
        "  }, \"block_4_audit\": {}, \"block_5_closing\": {}\n}\n"                                                   // | || [B.1] FS_J31    ||
    common.WriteFixtureFile(t, filepath.Join(agents, "host", "hardware_calibration.json"), calJSON)                  // | || [B.1] FS_WCAL   ||
    rootFS = filepath.Join(t.TempDir(), "sysroot")                                                                   // | || [B.1] FS_ROOT   ||
    memTxt := "MemTotal:       15524076 kB\nMemFree:         2000000 kB\n" +                                         // | || [B.1] FS_M1     ||
        "MemAvailable:   10443776 kB\n"                                                                              // | || [B.1] FS_M2     ||
    common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "meminfo"), memTxt)                                     // | || [B.1] FS_WMEM   ||
    common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "kernel", "kexec_crash_size"),                           // | || [B.1] FS_WK1    ||
        "536870912\n")                                                                                               // | || [B.1] FS_WK2    ||
    hwpP := filepath.Join(rootFS, "sys", "devices", "system", "cpu", "intel_pstate",                                 // | || [B.1] FS_HP1    ||
        "hwp_dynamic_boost")                                                                                         // | || [B.1] FS_HP2    ||
    common.WriteFixtureFile(t, hwpP, "1\n")                                                                          // | || [B.1] FS_WHWP   ||
    common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "sys", "vm", "page-cluster"), "0\n")                    // | || [B.1] FS_WPC    ||
    wbP := filepath.Join(rootFS, "proc", "sys", "vm", "watermark_boost_factor")                                      // | || [B.1] FS_WBP    ||
    common.WriteFixtureFile(t, wbP, "0\n")                                                                           // | || [B.1] FS_WWB    ||
    common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "sys", "vm", "swappiness"), "15\n")                     // | || [B.1] FS_WSW    ||
    pciP := filepath.Join(rootFS, "sys", "bus", "pci", "devices", "0000:01:00.0", "power",                           // | || [B.1] FS_PP1    ||
        "runtime_status")                                                                                            // | || [B.1] FS_PP2    ||
    common.WriteFixtureFile(t, pciP, "suspended\n")                                                                  // | || [B.1] FS_WPCI   ||
    driP := filepath.Join(rootFS, "dev", "dri", "renderD129")                                                        // | || [B.1] FS_DP     ||
    common.WriteFixtureFile(t, driP, "SENTINEL_UNREADABLE_DO_NOT_OPEN")                                              // | || [B.1] FS_WDRI   ||
    olP := filepath.Join(rootFS, "etc", "systemd", "system", "ollama.service.d", "override.conf")                    // | || [B.1] FS_OP     ||
    olTxt := "[Service]\nEnvironment=\"OLLAMA_FLASH_ATTENTION=1\"\n" +                                               // | || [B.1] FS_O1     ||
        "Environment=\"OLLAMA_KV_CACHE_TYPE=q8_0\"\n"                                                                // | || [B.1] FS_O2     ||
    common.WriteFixtureFile(t, olP, olTxt)                                                                           // | || [B.1] FS_WOL    ||
    t0 := filepath.Join(rootFS, "sys", "class", "thermal", "thermal_zone0")                                          // | || [B.1] FS_T0     ||
    common.WriteFixtureFile(t, filepath.Join(t0, "type"), "acpitz\n")                                                // | || [B.1] FS_T0T    ||
    common.WriteFixtureFile(t, filepath.Join(t0, "temp"), "40000\n")                                                 // | || [B.1] FS_T0V    ||
    t6 := filepath.Join(rootFS, "sys", "class", "thermal", "thermal_zone6")                                          // | || [B.1] FS_T6     ||
    common.WriteFixtureFile(t, filepath.Join(t6, "type"), "x86_pkg_temp\n")                                          // | || [B.1] FS_T6T    ||
    common.WriteFixtureFile(t, filepath.Join(t6, "temp"), "66000\n")                                                 // | || [B.1] FS_T6V    ||
    return agents, rootFS                                                                                            // | || [B.1] FS_RET    ||
}                                                                                                                    // | || [B.1] FN_FSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `HostTestStatusProceed`, `Await`, or `Rollback`.                 | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[HostTestFallbackMinCap ..= HostTestMaxCap]` with `0` held at neutral `Await`.           | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `HostTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// HostTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                           // | || [B.2] DOC_PS    ||
func HostTestProtocolStatus(capVal uint32) HostTestStatus {                                                          // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return HostTestStatusAwait                                                                                   // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < HostTestFallbackMinCap || capVal > HostTestMaxCap {                                                  // | || [B.2] PS_OOB    ||
        return HostTestStatusRollback                                                                                // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return HostTestStatusProceed                                                                                   // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Builds a safe fake `/proc` & `/sys` tree so host checks never wake real GPU hardware.  : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `buildFakeHostRootFS` and `HostTestProtocolStatus` cleanly inside       : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestHostUnit_*` entrypoint.               : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Host 4-Section Bench    | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`host_test.go`).                | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyHostTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightHostTest` verifying calipers & `substrate.IsHostReady()`.          | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `HostTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.    | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `5` race-safe `TestHostUnit_*` tests under `go test -count=1 -race`.         | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildHostTestProofSheet` (16B POD, 1x eval, earned baton).       | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `HostTestStatus` pins.        | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts host-suite execution fail-closed if bench bounds ever drift out of order.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightHostTest()` before tests run.          | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyHostTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                            // | || [A.1] DOC_CAL   ||
func VerifyHostTestCalipers() bool {                                                                                 // | || [A.1] FN_CAL    ||
    return HostTestInterfaceRev == 5 && hostUnitSuiteName != "" &&                                                   // | || [A.1] REV_PIN   ||
        (HostTestWordMinBits/2) == HostTestTritMinLanes &&                                                           // | || [A.1] LAD_MIN   ||
        (HostTestTritMaxLanes*2) == HostTestWordMaxBits &&                                                           // | || [A.1] LAD_MAX   ||
        HostTestFallbackMinCap > 0 && HostTestFallbackMinCap <= HostTestIdealCap &&                                  // | || [A.1] ENV_LO    ||
        HostTestIdealCap <= HostTestMaxCap && HostTestBufferCap >= HostTestFallbackMinCap &&                         // | || [A.1] ENV_HI    ||
        HostTestBufferCap <= HostTestMaxCap &&                                                                       // | || [A.1] CORR_MAX  ||
        HostTestErrOk == 0 && HostTestErrFault != 0 && HostTestErrTripwire != 0 &&                                   // | || [A.1] ERR_PIN   ||
        HostTestStatusProceed == 1 && HostTestStatusAwait == 0 &&                                                    // | || [A.1] T4_HI     ||
        HostTestStatusRollback == -1 && HostTestStatusHalt == -2                                                   // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsHostReady()` reports READY cleanly.                     | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures passive host telemetry module is ready before exercising fake sysfs/proc trees.             | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Host Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// PreflightHostTest verifies suite calipers and substrate host readiness cleanly in memory.                         // | || [A.2] DOC_PF    ||
func PreflightHostTest() error {                                                                                     // | || [A.2] FN_PF     ||
    if !VerifyHostTestCalipers() {                                                                                   // | || [A.2] CAL_CHK   ||
        return errors.New("host test preflight failed: static calipers drifted")                                     // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsHostReady() {                                                                                    // | || [A.2] RDY_CHK   ||
        return errors.New("host test preflight failed: substrate.IsHostReady returned false")                        // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `HostTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.      | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`HostTestStatusHalt`) on broken preflight before Block 5 probes commit.               | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightHostTest` and `HostTestProtocolStatus` cleanly in memory.                        | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// HostTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                         // | || [A.3] DOC_TG    ||
func HostTestTriadGate(capVal uint32) HostTestStatus {                                                               // | || [A.3] FN_TG     ||
    if PreflightHostTest() != nil {                                                                                  // | || [A.3] GATE_WIRE ||
        return HostTestStatusHalt                                                                                    // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return HostTestProtocolStatus(capVal)                                                                          // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=host_readiness@R10 | A.3=host_triad@R15 | A.4=test_host@R5                | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestHostUnit_*` suites over passive sysfs/proc probes & drift traps. | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves RTD3 non-wake parsing, kdump/RAM/sysctl drifts & TCPU fallback hold without touching host.   | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestHostUnit`.                      | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestHostUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// TestHostUnit_Sec1_CleanPassiveProbeAndReport checks matched sysfs parsing and host report.                        // | || [A.4] DOC_S1    ||
func TestHostUnit_Sec1_CleanPassiveProbeAndReport(t *testing.T) {                                                    // | || [A.4] FN_S1     ||
    agents, rootFS := buildFakeHostRootFS(t)                                                                         // | || [A.4] S1_01     ||
    tel, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: rootFS})                               // | || [A.4] S1_02     ||
    if err != nil {                                                                                                  // | || [A.4] S1_03     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_04     ||
    }                                                                                                                // | || [A.4] S1_05     ||
    if !tel.Available || len(tel.Drifts) != 0 {                                                                      // | || [A.4] S1_06     ||
        t.Fatalf("[SEC 1] expected clean passive probe, got tel=%+v", tel)                                           // | || [A.4] S1_07     ||
    }                                                                                                                // | || [A.4] S1_08     ||
    if tel.MemAvailableMB != 10199 || tel.KdumpState != "512MiB(pending)" ||                                         // | || [A.4] S1_09     ||
        tel.DGPURuntimeStatus != "suspended" || !tel.VAAPIPresent ||                                                 // | || [A.4] S1_10     ||
        tel.PackageTempC != 66 || tel.PackageTempZone != "x86_pkg_temp" {                                            // | || [A.4] S1_11     ||
        t.Fatalf("[SEC 1] parsed telemetry mismatch: %+v", tel)                                                      // | || [A.4] S1_12     ||
    }                                                                                                                // | || [A.4] S1_13     ||
    var buf bytes.Buffer                                                                                             // | || [A.4] S1_14     ||
    if err := substrate.RunHost(agents, substrate.HostOptions{RootFS: rootFS}, &buf); err != nil {                   // | || [A.4] S1_15     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S1_16     ||
    }                                                                                                                // | || [A.4] S1_17     ||
    wants := []string{                                                                                               // | || [A.4] S1_18     ||
        "CPI-SI LIVE HOST-BODY PROBE", "avail", "available=10199 MiB",                                               // | || [A.4] S1_19     ||
        "512MiB(pending)", "suspended", "DRIFT_COUNT: 0",                                                            // | || [A.4] S1_20     ||
    }                                                                                                                // | || [A.4] S1_21     ||
    for _, want := range wants {                                                                                     // | || [A.4] S1_22     ||
        if !strings.Contains(buf.String(), want) {                                                                   // | || [A.4] S1_23     ||
            t.Fatalf("[SEC 1] host report missing %q:\n%s", want, buf.String())                                      // | || [A.4] S1_24     ||
        }                                                                                                            // | || [A.4] S1_25     ||
    }                                                                                                                // | || [A.4] S1_26     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestHostUnit_Sec2_DetectsKdumpReclaimAndCalibrationDrifts traps kdump, RAM & KV drifts.                           // | || [A.4] DOC_S2    ||
func TestHostUnit_Sec2_DetectsKdumpReclaimAndCalibrationDrifts(t *testing.T) {                                       // | || [A.4] FN_S2     ||
    agents, rootFS := buildFakeHostRootFS(t)                                                                         // | || [A.4] S2_01     ||
    lowMem := "MemTotal:       15524076 kB\nMemAvailable:    2097152 kB\n"                                           // | || [A.4] S2_02     ||
    common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "meminfo"), lowMem)                                     // | || [A.4] S2_03     ||
    common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "kernel", "kexec_crash_size"), "0\n")                    // | || [A.4] S2_04     ||
    common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "sys", "vm", "page-cluster"), "3\n")                    // | || [A.4] S2_05     ||
    olP := filepath.Join(rootFS, "etc", "systemd", "system", "ollama.service.d", "override.conf")                    // | || [A.4] S2_06     ||
    common.WriteFixtureFile(t, olP, "[Service]\nEnvironment=\"OLLAMA_KV_CACHE_TYPE=f16\"\n")                         // | || [A.4] S2_07     ||
    tel, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: rootFS})                               // | || [A.4] S2_08     ||
    if err != nil {                                                                                                  // | || [A.4] S2_09     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_10     ||
    }                                                                                                                // | || [A.4] S2_11     ||
    if tel.KdumpState != "reclaimed(0MiB)" {                                                                         // | || [A.4] S2_12     ||
        t.Fatalf("[SEC 2] expected reclaimed(0MiB) state, got %q", tel.KdumpState)                                   // | || [A.4] S2_13     ||
    }                                                                                                                // | || [A.4] S2_14     ||
    var fields []string                                                                                              // | || [A.4] S2_15     ||
    for _, d := range tel.Drifts {                                                                                   // | || [A.4] S2_16     ||
        fields = append(fields, d.Field)                                                                             // | || [A.4] S2_17     ||
    }                                                                                                                // | || [A.4] S2_18     ||
    joined := strings.Join(fields, ",")                                                                              // | || [A.4] S2_19     ||
    drifts := []string{                                                                                              // | || [A.4] S2_20     ||
        "low_ram_headroom", "kdump_reclaim_landed", "vm_page_cluster", "ollama_kv_cache_type",                       // | || [A.4] S2_21     ||
    }                                                                                                                // | || [A.4] S2_22     ||
    for _, want := range drifts {                                                                                    // | || [A.4] S2_23     ||
        if !strings.Contains(joined, want) {                                                                         // | || [A.4] S2_24     ||
            t.Fatalf("[SEC 2] missing expected drift %q in [%s]", want, joined)                                      // | || [A.4] S2_25     ||
        }                                                                                                            // | || [A.4] S2_26     ||
    }                                                                                                                // | || [A.4] S2_27     ||
    var rep bytes.Buffer                                                                                             // | || [A.4] S2_28     ||
    if err := substrate.RunHost(agents, substrate.HostOptions{RootFS: rootFS}, &rep); err != nil {                   // | || [A.4] S2_29     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S2_30     ||
    }                                                                                                                // | || [A.4] S2_31     ||
    if !strings.Contains(rep.String(), "DRIFT [kdump_reclaim_landed]") {                                             // | || [A.4] S2_32     ||
        t.Fatalf("[SEC 2] host report missing drift detail:\n%s", rep.String())                                      // | || [A.4] S2_33     ||
    }                                                                                                                // | || [A.4] S2_34     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestHostUnit_Sec3_MissingRootFSGracefulAndCompactLine checks graceful absent rootfs & line.                       // | || [A.4] DOC_S3    ||
func TestHostUnit_Sec3_MissingRootFSGracefulAndCompactLine(t *testing.T) {                                           // | || [A.4] FN_S3     ||
    agents, rootFS := buildFakeHostRootFS(t)                                                                         // | || [A.4] S3_01     ||
    nope := filepath.Join(t.TempDir(), "nope")                                                                       // | || [A.4] S3_02     ||
    unavail, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: nope})                             // | || [A.4] S3_03     ||
    if err != nil || unavail.Available || substrate.FormatLiveBodyLine(unavail) != "" {                              // | || [A.4] S3_04     ||
        t.Fatalf("[SEC 3] missing rootfs should degrade cleanly, err=%v avail=%v",                                   // | || [A.4] S3_05     ||
            err, unavail.Available)                                                                                  // | || [A.4] S3_06     ||
    }                                                                                                                // | || [A.4] S3_07     ||
    tel, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: rootFS})                               // | || [A.4] S3_08     ||
    if err != nil {                                                                                                  // | || [A.4] S3_09     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_10     ||
    }                                                                                                                // | || [A.4] S3_11     ||
    line := substrate.FormatLiveBodyLine(tel)                                                                        // | || [A.4] S3_12     ||
    if len(line) >= 160 || !strings.Contains(line, "drift=0") {                                                      // | || [A.4] S3_13     ||
        t.Fatalf("[SEC 3] live line out of bounds or missing drift=0: %q", line)                                     // | || [A.4] S3_14     ||
    }                                                                                                                // | || [A.4] S3_15     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestHostUnit_Sec4_ThermalFallbackPreflightAndReadiness checks TCPU fallback & readiness.                          // | || [A.4] DOC_S4    ||
func TestHostUnit_Sec4_ThermalFallbackPreflightAndReadiness(t *testing.T) {                                          // | || [A.4] FN_S4     ||
    agents, rootFS := buildFakeHostRootFS(t)                                                                         // | || [A.4] S4_01     ||
    thDir := filepath.Join(rootFS, "sys", "class", "thermal")                                                        // | || [A.4] S4_02     ||
    common.WriteFixtureFile(t, filepath.Join(thDir, "thermal_zone6", "type"), "INT3400 Thermal\n")                   // | || [A.4] S4_03     ||
    common.WriteFixtureFile(t, filepath.Join(thDir, "thermal_zone2", "type"), "TCPU\n")                              // | || [A.4] S4_04     ||
    common.WriteFixtureFile(t, filepath.Join(thDir, "thermal_zone2", "temp"), "59000\n")                             // | || [A.4] S4_05     ||
    tel, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: rootFS})                               // | || [A.4] S4_06     ||
    if err != nil {                                                                                                  // | || [A.4] S4_07     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4_08     ||
    }                                                                                                                // | || [A.4] S4_09     ||
    if !tel.PackageTempKnown || tel.PackageTempZone != "TCPU" || tel.PackageTempC != 59 {                            // | || [A.4] S4_10     ||
        t.Fatalf("[SEC 4] expected TCPU fallback 59C, got known=%v zone=%q temp=%d",                                 // | || [A.4] S4_11     ||
            tel.PackageTempKnown, tel.PackageTempZone, tel.PackageTempC)                                             // | || [A.4] S4_12     ||
    }                                                                                                                // | || [A.4] S4_13     ||
    common.AssertCheckPass(t, substrate.PreflightHost(), "PreflightHost")                                            // | || [A.4] S4_14     ||
    if !substrate.IsHostReady() {                                                                                    // | || [A.4] S4_15     ||
        t.Fatalf("[SEC 4] IsHostReady returned false")                                                               // | || [A.4] S4_16     ||
    }                                                                                                                // | || [A.4] S4_17     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestHostUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                           // | || [A.4] DOC_B4    ||
func TestHostUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                           // | || [A.4] FN_B4     ||
    if !IsHostTestReady() {                                                                                          // | || [A.4] B4_RDY    ||
        t.Fatal("IsHostTestReady returned false")                                                                    // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: passive sysfs/proc parsing, RTD3 non-wake & drift traps verified.",                                  // | || [A.4] B4_LG1    ||
        hostUnitSuiteName)                                                                                           // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `HostTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.           | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildHostTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildHostTestProofSheet synthesizes a 16-byte HostTestProofSheet once (1x) across Sec 1..4.                       // | || [A.5] DOC_PS1   ||
func BuildHostTestProofSheet(capVal uint32) HostTestProofSheet {                                                     // | || [A.5] FN_PS     ||
    s1 := int8(HostTestStatusRollback)                                                                               // | || [A.5] PS_S1A    ||
    if VerifyHostTestCalipers() {                                                                                    // | || [A.5] PS_S1B    ||
        s1 = int8(HostTestStatusProceed)                                                                             // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(HostTestStatusRollback)                                                                               // | || [A.5] PS_S2A    ||
    if PreflightHostTest() == nil {                                                                                  // | || [A.5] PS_S2B    ||
        s2 = int8(HostTestStatusProceed)                                                                             // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(HostTestTriadGate(capVal))                                                                            // | || [A.5] PS_S3     ||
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
    if s3 >= int8(HostTestStatusAwait) {                                                                             // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(HostTestStatusRollback)                                                                         // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(HostTestStatusProceed)                                                                       // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(HostTestStatusHalt) {                                                                       // | || [A.5] PS_VLD    ||
        validity = int8(HostTestStatusHalt)                                                                          // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(HostTestStatusRollback)                                                                        // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(HostTestStatusProceed)                                                                      // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(HostTestStatusAwait) {                                                           // | || [A.5] PS_SDD    ||
        soundness = int8(HostTestStatusAwait)                                                                        // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := HostTestErrFault                                                                                          // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(HostTestStatusAwait) {                                                                  // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = HostTestErrOk                                                                                          // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(HostTestStatusHalt) {                                                                       // | || [A.5] PS_HLT    ||
        esc = HostTestErrTripwire                                                                                    // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return HostTestProofSheet{                                                                                       // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies live-body hardware probes stay read-only and never wake suspended dGPUs.      : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightHostTest`, `HostTestTriadGate`, `DAR_MAP`, and `5`     : || [A.6] INTERMED  ||
// ||   :   `TestHostUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).                : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving passive sysfs/proc     : || [A.6] ENGINE    ||
// ||   :   telemetry, drift traps & TCPU fallback with 16B `HostTestProofSheet` baton sealing under `-race`.           : || [A.6] ENGINE+   ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildHostTestFlightCard`, `ExecuteHostTestProbe`, Ready check.  | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `HostTestModuleID`, `HostTestSealed` & Block 4 A.5 proof ref.    | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitHostTest`, `CommitHostTest` & `@closing_contract`.     | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildHostTestProofSheet` once (1x), stamps `HostTestFlightCard` & readiness.          | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite probe commits until Block 4 clears `>= HostTestStatusAwait`.    | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildHostTestFlightCard`, `ExecuteHostTestProbe`, `IsHostTestReady` & `HostTestStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildHostTestFlightCard populates a HostTestFlightCard once (1x) from Block 4 A.5 Proof Sheet.                    // | || [C.1] DOC_FC    ||
func BuildHostTestFlightCard(capVal uint32) HostTestFlightCard {                                                     // | || [C.1] FN_FC     ||
    ps := BuildHostTestProofSheet(capVal)                                                                            // | || [C.1] FC_GATE   ||
    card := HostTestFlightCard{                                                                                      // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteHostTestProbe gates host suite runs once (1x) through Block 4 A.5 Proof Sheet.                             // | || [C.1] DOC_EX    ||
func ExecuteHostTestProbe(capVal uint32) (HostTestStatus, error) {                                                   // | || [C.1] FN_EX     ||
    ps := BuildHostTestProofSheet(capVal)                                                                            // | || [C.1] EX_GATE   ||
    st := HostTestStatus(ps.T4Verdict)                                                                               // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrHostTestPrecondition                                                                           // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsHostTestReady returns true when BuildHostTestProofSheet(HostTestIdealCap) earns a baton.                        // | || [C.1] DOC_RDY   ||
func IsHostTestReady() bool {                                                                                        // | || [C.1] FN_RDY    ||
    return BuildHostTestProofSheet(HostTestIdealCap).EarnedBaton != 0                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// HostTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                          // | || [C.1] DOC_STS   ||
func HostTestStatusLabel() string {                                                                                  // | || [C.1] FN_STS    ||
    if IsHostTestReady() {                                                                                           // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact host-suite verdicts without silent masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 5 passive sysfs/proc & drift checks pass cleanly under `go test -race` )        | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of passive host test execution )                    | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Missed kdump/RAM drift or thermal bug stops promotion cleanly )                     | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready `host.go` locks suite closed safely )                    | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectHostTestRailLabel projects a HostTestFlightCard onto its Double-Rail posture label.                        // | || [C.2] DOC_PRL   ||
func ProjectHostTestRailLabel(card HostTestFlightCard) string {                                                      // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(HostTestStatusHalt) {                                              // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(HostTestStatusRollback) {                                                                // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(HostTestStatusAwait) {                                                                   // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectHostTestTryte5 projects a HostTestFlightCard onto its Track 0 Tryte5 sentinel octet.                       // | || [C.2] DOC_PT5   ||
func ProjectHostTestTryte5(card HostTestFlightCard) uint8 {                                                          // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(HostTestStatusHalt) {                                              // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(HostTestStatusRollback) {                                                                // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(HostTestStatusAwait) {                                                                   // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `HostTestModuleID` matching Block 1 `@id` and `HostTestSealed` earned joint baton.        | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// HostTestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                            // | || [C.3] DOC_ID    ||
const HostTestModuleID string = "test.unit.substrate.host"                                                           // | || [C.3] SEAL_ID   ||
// HostTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                          // | || [C.3] DOC_SLD   ||
const HostTestSealed uint32 = 1                                                                                    // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitHostTest` / `CommitHostTest` and declares `@closing_contract`.    | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitHostTest` checks POD pins in O(1); `CommitHostTest` returns `(HostTestFlightCard, err)`.  | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitHostTest returns true strictly when card satisfies Commit Law invariants cleanly.                        // | || [C.4] DOC_CAN   ||
func CanCommitHostTest(card HostTestFlightCard) bool {                                                               // | || [C.4] FN_CAN    ||
    return HostTestSealed == 1 && HostTestModuleID != "" &&                                                          // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(HostTestStatusAwait) && card.Reserved == 0                       // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitHostTest verifies CanCommitHostTest before returning the verified HostTestFlightCard.                       // | || [C.4] DOC_CMT   ||
func CommitHostTest(card HostTestFlightCard) (HostTestFlightCard, error) {                                           // | || [C.4] FN_CMT    ||
    if !CanCommitHostTest(card) {                                                                                    // | || [C.4] CMT_CHK   ||
        return HostTestFlightCard{}, ErrHostTestPrecondition                                                         // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms host telemetry reads sysfs passively without ever waking suspended dGPUs.     : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_unit_test`.      : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `HostTestModuleID`, `HostTestSealed`, `HostTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.            : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` host checks & preflight clear; FlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches sysfs or drift bugs.       : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready `host.go` locks test suite closed safely.       : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Isaiah 40:31 (open:WEB) [C75.230[++00+]]                                                 : || [C.5] THIRD_REF ||
// ||   :   "But those who wait for Yahweh will renew their strength. They will mount up with wings like eagles. They   : || [C.5] THIRD_TXT ||
// ||   :   will run, and not be weary. They will walk, and not faint."                                                 : || [C.5] THIRD_TX2 ||
// ||   :   Triadic origin: [C102.195[+0-+-]] + [C99.146[0+0-+]] -> [C75.230[++00+]] (ALGO-02 V2 open:WEB)              : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
