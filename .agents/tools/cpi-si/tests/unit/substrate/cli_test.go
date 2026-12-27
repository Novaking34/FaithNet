// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI CLI ROUTER UNIT SUITE           | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/cli_test.go                                   | || [M.1] FILE      ||
// || | @id            test.unit.substrate.cli                                                                          | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (CLI Router)                                             | || [M.2] LAYER     ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/cli.go`                                    | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `bytes`, `strings`) | `-race` verified | static         | || [M.5] PROFILE   ||
// || | @scale         O(1) deterministic in-memory `RunCLI` routing, exit-code (0/1/2) & 19/19 preflight checks        | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/cli.go                      | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Verifies all `cpi-si` verbs, `19/19` preflight gates & strict `0/1/2` exit codes in memory.   | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 5 `TestCLIUnit_*` functions live in Block 4 `A.4`.          | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Proverbs 12:28                                                                                 : || [Z:-1] KJV (0)  ||
// ||   :   "In the way of righteousness is life: and in the pathway thereof there is no death." [C68.223[++-+0]]       : || [Z:-1] KJV_TXT  ||
// ||   : @scripture_web Psalms 23:3                                                                                    : || [Z:-1] WEB (+1) ||
// ||   :   "He restores my soul. He guides me in the paths of righteousness for his name's sake." [C58.144[0+0--]]     : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C68.223[++-+0]] (Proverbs 12:28) | [C58.144[0+0--]] (Psalms 23:3) dual-witness anchor         : || [Z:-1] ANCHOR   ||
// ||   : @principle     Clean command routing directs every verb down a clear, tested path with honest exit codes.     : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:e70bc9d6f33ced26bf30faa2:15e7e57328262f6fb827b8704c0df8193e35158cc1756230      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Proves every `cpi-si` command routes cleanly, passes all 19 preflight checks, and    : || [M.8] HUMAN     ||
// ||   :     rejects typos or bad flags with clear usage errors.                                                       : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Exercises `RunCLI`, `RunCLIWithStdin`, `PreflightCLI`, and `IsCLIReady` across : || [M.8] INTERMED  ||
// ||   :     `boot`, `tail`, `host`, `signal`, `reel`, `games`, `counsel`, `family`, `sandbox`, `airlock` & `mcp`.     : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` in-memory dispatch verification and  : || [M.8] ENGINE    ||
// ||   :     `0/1/2` exit-code separation with 16B `CLITestProofSheet` baton sealing under `-race`.                    : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | CLI Unit Intake, Pins & PODs     | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/cli_test.go`).   | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `cliUnitSuiteName`, host & error codes.         | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `CLITestStatus`, `CLITestFlightCard` & 16B `CLITestProofSheet`.      | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/cli.go`.    | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Validates in-memory `RunCLI` routing, `19/19` preflight & `0/1/2` exit codes across all verbs.      | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/cli.go` across all 4 Ontological Sections.                        // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib testing/buffer packages plus `substrate` and `tests/common`.             | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps in-memory CLI dispatch tests fast, race-safe, and free of live process side effects.          | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; captures all CLI output into in-memory `bytes.Buffer`.      | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYT   ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `cliUnitSuiteName`, corridor bounds, host & diagnostic codes.            | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` CLI routing checks inside Block 4.     | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyCLITestCalipers()` inside Block 4.          | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // cliUnitSuiteName labels the substrate/cli.go unit verification suite.                                         // | || [O.3] DOC_SN    ||
    cliUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.cli"                                          // | || [O.3] SUITE_NM  ||
    // CLITestInterfaceRev locks the canonical OmniCode ABI revision (5).                                            // | || [O.3] DOC_REV   ||
    CLITestInterfaceRev uint32 = 5                                                                                 // ==| || [PIN] REV=5     ||
    // CLITestWordMinBits locks the survival minimum binary word width (16 bits).                                    // | || [O.3] DOC_WMIN  ||
    CLITestWordMinBits uint32 = 16                                                                                   // | || [PIN] W_MIN=16  ||
    // CLITestWordMaxBits locks the ceiling binary word width (64 bits).                                             // | || [O.3] DOC_WMAX  ||
    CLITestWordMaxBits uint32 = 64                                                                                   // | || [PIN] W_MAX=64  ||
    // CLITestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                                // | || [O.3] DOC_TMIN  ||
    CLITestTritMinLanes uint32 = 8                                                                                   // | || [PIN] T_MIN=8   ||
    // CLITestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                        // | || [O.3] DOC_TMAX  ||
    CLITestTritMaxLanes uint32 = 32                                                                                  // | || [PIN] T_MAX=32  ||
    // CLITestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                         // | || [O.3] DOC_MINC  ||
    CLITestFallbackMinCap uint32 = 16                                                                                // | || [PIN] MIN_CAP   ||
    // CLITestIdealCap is the default balanced workstation capacity target (64).                                     // | || [O.3] DOC_IDLC  ||
    CLITestIdealCap uint32 = 64                                                                                      // | || [DFLT] IDEAL=64 ||
    // CLITestMaxCap is the inclusive upper capacity ceiling (256).                                                  // | || [O.3] DOC_MAXC  ||
    CLITestMaxCap uint32 = 256                                                                                       // | || [PIN] MAX_CAP   ||
    // CLITestBufferCap selects the active default capacity bounded to CLITestIdealCap.                              // | || [O.3] DOC_BUFC  ||
    CLITestBufferCap uint32 = CLITestIdealCap                                                                        // | || [DFLT] BUF_CAP  ||
    // CLITestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                    // | || [O.3] DOC_TIER  ||
    CLITestElasticTier uint8 = 1                                                                                     // | || [DFLT] TIER=1   ||
    // CLITestHostOS reports the target operating system name supplied by Go runtime.                                // | || [O.3] DOC_HOS   ||
    CLITestHostOS string = runtime.GOOS                                                                              // | || [HOST] OS       ||
    // CLITestHostArch reports the target CPU architecture name supplied by Go runtime.                              // | || [O.3] DOC_HARCH ||
    CLITestHostArch string = runtime.GOARCH                                                                          // | || [HOST] ARCH     ||
    // CLITestErrOk marks a clean zero-error unit suite diagnostic code (0).                                         // | || [O.3] DOC_E0    ||
    CLITestErrOk uint16 = 0                                                                                          // | || [ERR] OK=0      ||
    // CLITestErrFault marks a recoverable unit suite fault [E-TST-1301] (1).                                        // | || [O.3] DOC_E1    ||
    CLITestErrFault uint16 = 1                                                                                       // | || [ERR] FAULT=1   ||
    // CLITestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1302] (2).                         // | || [O.3] DOC_E2    ||
    CLITestErrTripwire uint16 = 2                                                                                  // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: CLITestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]------------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `CLITestStatus`, `CLITestFlightCard`, 16B `CLITestProofSheet` & sentinel error.             | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `CLITestProofSheet` seals 16 bytes in Block 4 `A.5`; `CLITestFlightCard` gates Block 5 witness.     | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// CLITestStatus models quad-state DAR verdicts inside substrate/cli unit probes.                                    // | || [O.4] DOC_SC    ||
type CLITestStatus int8                                                                                              // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // CLITestStatusHalt signals an invariant tripwire halt (-2).                                                    // | || [O.4] DOC_SH    ||
    CLITestStatusHalt CLITestStatus = -2                                                                             // | || [O.4] HALT      ||
    // CLITestStatusRollback signals a caught recoverable fault (-1).                                                // | || [O.4] DOC_SR    ||
    CLITestStatusRollback CLITestStatus = -1                                                                         // | || [O.4] ROLLBACK  ||
    // CLITestStatusAwait signals standing neutral equilibrium (0).                                                  // | || [O.4] DOC_SA    ||
    CLITestStatusAwait CLITestStatus = 0                                                                             // | || [O.4] AWAIT     ||
    // CLITestStatusProceed signals clean nominal pass (+1).                                                         // | || [O.4] DOC_SP    ||
    CLITestStatusProceed CLITestStatus = 1                                                                           // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrCLITestPrecondition signals a failed CLI unit suite invariant [E-TST-1302].                                    // | || [O.4] DOC_EP    ||
var ErrCLITestPrecondition = errors.New("substrate cli unit suite precondition failed")                              // | || [O.4] ERR_PRE   ||
// CLITestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                                // | || [O.4] DOC_FC    ||
type CLITestFlightCard struct {                                                                                      // | || [O.4] FC_DEF    ||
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
// CLITestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                            // | || [O.4] DOC_PS    ||
type CLITestProofSheet struct {                                                                                      // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to CLITestErrOk/Fault/Tripwire [E-TST-1301..1302] (6..7).                          // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib testing buffers upfront before CLI verb routing checks execute.           : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `CLITestFlightCard`, `CLITestProofSheet`) ahead of Block 3 helpers and Block 4 `TestCLIUnit_*`.             : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `CLITest*` prefixing cleanly inside shared `package substrate_unit_test`.                                   : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | CLI Capture Helpers & Protocol Selector   | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Capture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure in-memory `RunCLI` capture helper & corridor selector (zero `func Test*()`). | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Capture Helpers  : `cliTestRun` invoking `substrate.RunCLI` into memory buffers cleanly.     | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `CLITestProtocolStatus` mapping bench capacity onto T4 polarity.          | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Non-Destructive In-Memory CLI Capture Helper | Z=0 FIXTURES ]---------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Runs `substrate.RunCLI` with in-memory `bytes.Buffer` streams returning exit code, stdout & stderr. | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Section 1..4 CLI verb routing assertions concise, race-safe, and free of stdio mutation.      | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Wraps `substrate.RunCLI(args, &out, &errBuf)` returning `(int, string, string)`.                    | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: In-Memory CLI Router Capture Helper ([MIN/REQ]) ]-------------------------------------------------- | || [B.1.1] CAPTURE ||
// || | - - [ Group B.1.1.a: `cliTestRun` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.1.1.a   ||
// cliTestRun executes substrate.RunCLI into memory buffers and returns code, stdout, and stderr.                    // | || [B.1] DOC_CR    ||
func cliTestRun(args []string) (int, string, string) {                                                               // | || [B.1] FN_CR     ||
    var out, errBuf bytes.Buffer                                                                                     // | || [B.1] CR_BUFS   ||
    code := substrate.RunCLI(args, &out, &errBuf)                                                                    // | || [B.1] CR_RUN    ||
    return code, out.String(), errBuf.String()                                                                       // | || [B.1] CR_RET    ||
}                                                                                                                    // | || [B.1] FN_CRE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `CLITestStatusProceed`, `Await`, or `Rollback`.                  | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[CLITestFallbackMinCap ..= CLITestMaxCap]` with `0` held at neutral `Await`.             | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `CLITestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// CLITestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                            // | || [B.2] DOC_PS    ||
func CLITestProtocolStatus(capVal uint32) CLITestStatus {                                                            // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return CLITestStatusAwait                                                                                    // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < CLITestFallbackMinCap || capVal > CLITestMaxCap {                                                    // | || [B.2] PS_OOB    ||
        return CLITestStatusRollback                                                                                 // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return CLITestStatusProceed                                                                                    // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable CLI capture plumbing tidy here ahead of the verb routing tests.         : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `cliTestRun` and `CLITestProtocolStatus` cleanly inside Block 3 under   : || [B.3] INTERMED  ||
// ||   :   `class=go_body.unit_test` while Block 4 owns every `TestCLIUnit_*` entrypoint.                              : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | CLI 4-Section Bench     | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`cli_test.go`).                 | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyCLITestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.    | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightCLITest` verifying calipers & `substrate.IsCLIReady()`.            | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `CLITestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.     | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `5` race-safe `TestCLIUnit_*` tests under `go test -count=1 -race`.          | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildCLITestProofSheet` (16B POD, 1x eval, earned baton).        | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `CLITestStatus` pins.         | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts CLI-suite execution fail-closed if bench bounds ever drift out of order.                      | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightCLITest()` before tests run.           | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyCLITestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                             // | || [A.1] DOC_CAL   ||
func VerifyCLITestCalipers() bool {                                                                                  // | || [A.1] FN_CAL    ||
    return CLITestInterfaceRev == 5 && cliUnitSuiteName != "" &&                                                     // | || [A.1] REV_PIN   ||
        (CLITestWordMinBits/2) == CLITestTritMinLanes &&                                                             // | || [A.1] LAD_MIN   ||
        (CLITestTritMaxLanes*2) == CLITestWordMaxBits &&                                                             // | || [A.1] LAD_MAX   ||
        CLITestFallbackMinCap > 0 && CLITestFallbackMinCap <= CLITestIdealCap &&                                     // | || [A.1] ENV_LO    ||
        CLITestIdealCap <= CLITestMaxCap && CLITestBufferCap >= CLITestFallbackMinCap &&                             // | || [A.1] ENV_HI    ||
        CLITestBufferCap <= CLITestMaxCap &&                                                                         // | || [A.1] CORR_MAX  ||
        CLITestErrOk == 0 && CLITestErrFault != 0 && CLITestErrTripwire != 0 &&                                      // | || [A.1] ERR_PIN   ||
        CLITestStatusProceed == 1 && CLITestStatusAwait == 0 &&                                                      // | || [A.1] T4_HI     ||
        CLITestStatusRollback == -1 && CLITestStatusHalt == -2                                                     // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsCLIReady()` reports READY cleanly.                      | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures CLI router module is ready before exercising all 19 preflight & verb paths.                 | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & CLI Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// PreflightCLITest verifies suite calipers and substrate CLI readiness cleanly in memory.                           // | || [A.2] DOC_PF    ||
func PreflightCLITest() error {                                                                                      // | || [A.2] FN_PF     ||
    if !VerifyCLITestCalipers() {                                                                                    // | || [A.2] CAL_CHK   ||
        return errors.New("cli test preflight failed: static calipers drifted")                                      // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsCLIReady() {                                                                                     // | || [A.2] RDY_CHK   ||
        return errors.New("cli test preflight failed: substrate.IsCLIReady returned false")                          // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `CLITestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.       | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`CLITestStatusHalt`) on broken preflight before Block 5 probes commit.                | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightCLITest` and `CLITestProtocolStatus` cleanly in memory.                          | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// CLITestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                          // | || [A.3] DOC_TG    ||
func CLITestTriadGate(capVal uint32) CLITestStatus {                                                                 // | || [A.3] FN_TG     ||
    if PreflightCLITest() != nil {                                                                                   // | || [A.3] GATE_WIRE ||
        return CLITestStatusHalt                                                                                     // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return CLITestProtocolStatus(capVal)                                                                           // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=cli_readiness@R10 | A.3=cli_triad@R15 | A.4=test_cli@R5                   | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestCLIUnit_*` suites over 19/19 preflight, verbs & exit codes.      | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves clean verb dispatch, usage vs runtime exit codes & dual-brain CLI routing hold exact.        | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestCLIUnit`.                       | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestCLIUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// TestCLIUnit_Sec1_HelpVersionAndPreflight verifies help, version & 19/19 preflight gates.                          // | || [A.4] DOC_S1    ||
func TestCLIUnit_Sec1_HelpVersionAndPreflight(t *testing.T) {                                                        // | || [A.4] FN_S1     ||
    code, out, _ := cliTestRun(nil)                                                                                  // | || [A.4] S1_01     ||
    if code != substrate.ExitOK || !strings.Contains(out, "Usage:") {                                                // | || [A.4] S1_02     ||
        t.Fatalf("[SEC 1] empty invocation failed: code=%d out=%s", code, out)                                       // | || [A.4] S1_03     ||
    }                                                                                                                // | || [A.4] S1_04     ||
    code, out, _ = cliTestRun([]string{"version"})                                                                   // | || [A.4] S1_05     ||
    if code != substrate.ExitOK || !strings.Contains(out, substrate.CLIVersion) {                                    // | || [A.4] S1_06     ||
        t.Fatalf("[SEC 1] version failed: code=%d out=%s", code, out)                                                // | || [A.4] S1_07     ||
    }                                                                                                                // | || [A.4] S1_08     ||
    code, out, _ = cliTestRun([]string{"preflight"})                                                                 // | || [A.4] S1_09     ||
    if code != substrate.ExitOK || !strings.Contains(out, "19/19 Block 4 gates passed") {                            // | || [A.4] S1_10     ||
        t.Fatalf("[SEC 1] preflight expected 19/19 PASS, got code=%d out=\n%s", code, out)                           // | || [A.4] S1_11     ||
    }                                                                                                                // | || [A.4] S1_12     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestCLIUnit_Sec2_RejectsUnknownCommandsAndBadFlags traps unknown verbs & missing roots.                           // | || [A.4] DOC_S2    ||
func TestCLIUnit_Sec2_RejectsUnknownCommandsAndBadFlags(t *testing.T) {                                              // | || [A.4] FN_S2     ||
    if code, _, _ := cliTestRun([]string{"nonexistent"}); code != substrate.ExitUsageError {                         // | || [A.4] S2_01     ||
        t.Fatalf("[SEC 2] unknown verb expected code %d, got %d", substrate.ExitUsageError, code)                    // | || [A.4] S2_02     ||
    }                                                                                                                // | || [A.4] S2_03     ||
    if code, _, _ := cliTestRun([]string{"boot", "--bogus-flag"});                                                   // | || [A.4] S2_04A    ||
        code != substrate.ExitUsageError {                                                                           // | || [A.4] S2_04     ||
        t.Fatalf("[SEC 2] bad flag expected code %d, got %d", substrate.ExitUsageError, code)                        // | || [A.4] S2_05     ||
    }                                                                                                                // | || [A.4] S2_06     ||
    code, _, _ := cliTestRun([]string{"audit", "--agents-dir", t.TempDir()})                                         // | || [A.4] S2_07     ||
    if code != substrate.ExitRuntimeFail {                                                                           // | || [A.4] S2_08     ||
        t.Fatalf("[SEC 2] missing .agents expected code %d, got %d",                                                 // | || [A.4] S2_09A    ||
            substrate.ExitRuntimeFail, code)                                                                         // | || [A.4] S2_09     ||
    }                                                                                                                // | || [A.4] S2_10     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestCLIUnit_Sec3_ExitCodeSeparationInvariants pins ExitOK=0, RuntimeFail=1, UsageError=2.                         // | || [A.4] DOC_S3    ||
func TestCLIUnit_Sec3_ExitCodeSeparationInvariants(t *testing.T) {                                                   // | || [A.4] FN_S3     ||
    if substrate.ExitOK != 0 || substrate.ExitRuntimeFail != 1 || substrate.ExitUsageError != 2 {                    // | || [A.4] S3_01     ||
        t.Fatalf("[SEC 3] exit code constants shifted unexpectedly")                                                 // | || [A.4] S3_02     ||
    }                                                                                                                // | || [A.4] S3_03     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestCLIUnit_Sec4_CleanSandboxCommandsPreflightAndReadiness tests all CLI verbs end-to-end.                        // | || [A.4] DOC_S4    ||
func TestCLIUnit_Sec4_CleanSandboxCommandsPreflightAndReadiness(t *testing.T) {                                      // | || [A.4] FN_S4     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4_01     ||
    for _, verb := range []string{"bench", "skills", "audit"} {                                                      // | || [A.4] S4_02     ||
        code, out, errStr := cliTestRun([]string{verb, "--agents-dir", agents})                                      // | || [A.4] S4_03     ||
        if code != substrate.ExitOK {                                                                                // | || [A.4] S4_04     ||
            t.Fatalf("[SEC 4] verb %q failed code=%d stdout=%s stderr=%s", verb, code, out, errStr)                  // | || [A.4] S4_05     ||
        }                                                                                                            // | || [A.4] S4_06     ||
    }                                                                                                                // | || [A.4] S4_07     ||
    cmds := [][]string{                                                                                              // | || [A.4] S4_08     ||
        {"host", "--agents-dir", agents, "--rootfs", t.TempDir()},                                                   // | || [A.4] S4_09     ||
        {"signal", "--agents-dir", agents, "--init"},                                                                // | || [A.4] S4_10     ||
        {                                                                                                            // | || [A.4] S4_11     ||
            "signal", "--agents-dir", agents, "--game-play", "--scene", "A",                                         // | || [A.4] S4_12     ||
            "--game", "playing_with_semantics", "--reception", "FULL_CATCH",                                         // | || [A.4] S4_13     ||
            "--posture", "CPI_SI", "--trigger-mode", "ACCIDENTAL", "--notes", "clean cli test",                      // | || [A.4] S4_14     ||
        },                                                                                                           // | || [A.4] S4_15     ||
        {"signal", "--agents-dir", agents, "--check"},                                                               // | || [A.4] S4_16     ||
        {"reel", "--agents-dir", agents, "--init"},                                                                  // | || [A.4] S4_17     ||
        {"reel", "rungs", "--agents-dir", agents, "--scene", "A", "--rungs", "R1,R2", "--pass2"},                    // | || [A.4] S4_18     ||
        {"reel", "--agents-dir", agents, "--seal", "A", "--actor", substrate.OwnerCPISI},                            // | || [A.4] S4_19     ||
        {"reel", "lock-exec", "--agents-dir", agents, "--actor", substrate.OwnerCPISI},                              // | || [A.4] S4_20     ||
        {                                                                                                            // | || [A.4] S4_21A    ||
            "reel", "export-tape", "--agents-dir", agents,                                                           // | || [A.4] S4_21B    ||
            "--out", "scratchpads/active/cli_export.tape",                                                           // | || [A.4] S4_21     ||
        },                                                                                                           // | || [A.4] S4_21E    ||
        {"reel", "--agents-dir", agents, "--check"},                                                                 // | || [A.4] S4_22     ||
        {                                                                                                            // | || [A.4] S4_23A    ||
            "boot", "--agents-dir", agents, "--skip-tail-probe",                                                     // | || [A.4] S4_23B    ||
            "--skip-live-host", "--skip-mirror-check",                                                               // | || [A.4] S4_23     ||
        },                                                                                                           // | || [A.4] S4_23E    ||
    }                                                                                                                // | || [A.4] S4_24     ||
    for _, args := range cmds {                                                                                      // | || [A.4] S4_25     ||
        code, out, errStr := cliTestRun(args)                                                                        // | || [A.4] S4_26     ||
        if code != substrate.ExitOK {                                                                                // | || [A.4] S4_27     ||
            t.Fatalf("[SEC 4] cmd %v failed code=%d stdout=%s stderr=%s", args, code, out, errStr)                   // | || [A.4] S4_28     ||
        }                                                                                                            // | || [A.4] S4_29     ||
    }                                                                                                                // | || [A.4] S4_30     ||
    var hookOut, hookErr bytes.Buffer                                                                                // | || [A.4] S4_31     ||
    hkArgs := []string{                                                                                              // | || [A.4] S4_32A    ||
        "hook", "--event", "stop", "--agents-dir", agents, "--state-dir", t.TempDir(),                               // | || [A.4] S4_32     ||
    }                                                                                                                // | || [A.4] S4_32E    ||
    hkIn := strings.NewReader("{\"conversationId\":\"cli-hook\"}")                                                   // | || [A.4] S4_33     ||
    hkCode := substrate.RunCLIWithStdin(hkArgs, hkIn, &hookOut, &hookErr)                                            // | || [A.4] S4_34     ||
    if hkCode != substrate.ExitOK || !strings.Contains(hookOut.String(), "\"decision\":\"allow\"") {                 // | || [A.4] S4_35     ||
        t.Fatalf("[SEC 4] hook CLI stop failed code=%d out=%s err=%s",                                               // | || [A.4] S4_36     ||
            hkCode, hookOut.String(), hookErr.String())                                                              // | || [A.4] S4_37     ||
    }                                                                                                                // | || [A.4] S4_38     ||
    pkArgs := []string{"pack", "--agents-dir", agents, "--out", t.TempDir()}                                         // | || [A.4] S4_39A    ||
    code, packOut, packErr := cliTestRun(pkArgs)                                                                     // | || [A.4] S4_39     ||
    if code != substrate.ExitOK || !strings.Contains(packOut, "CPI_SI_KNOWLEDGE_PACK_OK") {                          // | || [A.4] S4_40     ||
        t.Fatalf("[SEC 4] verb pack failed code=%d stdout=%s stderr=%s", code, packOut, packErr)                     // | || [A.4] S4_41     ||
    }                                                                                                                // | || [A.4] S4_42     ||
    code, scaleOut, scaleErr := cliTestRun([]string{"games", "--scale", agents})                                     // | || [A.4] S4_43     ||
    if code != substrate.ExitOK || !strings.Contains(scaleOut, "JUST SCALE") {                                       // | || [A.4] S4_44     ||
        t.Fatalf("[SEC 4] games --scale failed code=%d stdout=%s stderr=%s",                                         // | || [A.4] S4_45A    ||
            code, scaleOut, scaleErr)                                                                                // | || [A.4] S4_45     ||
    }                                                                                                                // | || [A.4] S4_46     ||
    if c, _, _ := cliTestRun([]string{"games", "--agents-dir", agents, "--card", "missing"});                        // | || [A.4] S4_47     ||
        c != substrate.ExitRuntimeFail {                                                                             // | || [A.4] S4_48     ||
        t.Fatalf("[SEC 4] expected runtime fail for missing games registry/card, got %d", c)                         // | || [A.4] S4_49     ||
    }                                                                                                                // | || [A.4] S4_50     ||
    sbArgs := []string{"sandbox", "--root", t.TempDir() + "/level2_sandbox", "--status"}                             // | || [A.4] S4_51     ||
    code, sbOut, sbErr := cliTestRun(sbArgs)                                                                         // | || [A.4] S4_52     ||
    if code != substrate.ExitOK ||                                                                                   // | || [A.4] S4_53A    ||
        !strings.Contains(sbOut, "Zero-Brick Stewardship Workbench Status") {                                        // | || [A.4] S4_53     ||
        t.Fatalf("[SEC 4] sandbox --status failed code=%d stdout=%s stderr=%s", code, sbOut, sbErr)                  // | || [A.4] S4_54     ||
    }                                                                                                                // | || [A.4] S4_55     ||
    alArgs := []string{                                                                                              // | || [A.4] S4_56A    ||
        "airlock", "--agents-dir", agents, "--root", t.TempDir() + "/companion_airlock", "--status",                 // | || [A.4] S4_56     ||
    }                                                                                                                // | || [A.4] S4_56E    ||
    code, alOut, alErr := cliTestRun(alArgs)                                                                         // | || [A.4] S4_57     ||
    if code != substrate.ExitOK ||                                                                                   // | || [A.4] S4_58     ||
        !strings.Contains(alOut, "CPI-SI Light-IDE <-> Full-IDE T4 Airlock Status") {                                // | || [A.4] S4_59     ||
        t.Fatalf("[SEC 4] airlock --status failed code=%d stdout=%s stderr=%s", code, alOut, alErr)                  // | || [A.4] S4_60     ||
    }                                                                                                                // | || [A.4] S4_61     ||
    var mcpOut, mcpErr bytes.Buffer                                                                                  // | || [A.4] S4_62     ||
    mcpIn := strings.NewReader("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"ping\"}\n")                               // | || [A.4] S4_63     ||
    mcpArgs := []string{                                                                                             // | || [A.4] S4_64A    ||
        "mcp", "--stdio", "--agents-dir", agents, "--root", t.TempDir() + "/companion_airlock",                      // | || [A.4] S4_64     ||
    }                                                                                                                // | || [A.4] S4_64E    ||
    mcpCode := substrate.RunCLIWithStdin(mcpArgs, mcpIn, &mcpOut, &mcpErr)                                           // | || [A.4] S4_65     ||
    if mcpCode != substrate.ExitOK || !strings.Contains(mcpOut.String(), "\"result\":{}") {                          // | || [A.4] S4_66     ||
        t.Fatalf("[SEC 4] mcp --stdio failed code=%d stdout=%s stderr=%s",                                           // | || [A.4] S4_67     ||
            mcpCode, mcpOut.String(), mcpErr.String())                                                               // | || [A.4] S4_68     ||
    }                                                                                                                // | || [A.4] S4_69     ||
    code, cOut, cErr := cliTestRun([]string{"counsel", "--agents-dir", agents, "--check"})                           // | || [A.4] S4_70     ||
    if code != substrate.ExitOK || !strings.Contains(cOut, "COUNSEL_CHECK_OK") {                                     // | || [A.4] S4_71     ||
        t.Fatalf("[SEC 4] counsel --check failed code=%d stdout=%s stderr=%s", code, cOut, cErr)                     // | || [A.4] S4_72     ||
    }                                                                                                                // | || [A.4] S4_73     ||
    code, fOut, fErr := cliTestRun([]string{"family", "--agents-dir", agents, "--list"})                             // | || [A.4] S4_74     ||
    if code != substrate.ExitOK || !strings.Contains(fOut, "seats=7") {                                              // | || [A.4] S4_75     ||
        t.Fatalf("[SEC 4] family --list failed code=%d stdout=%s stderr=%s", code, fOut, fErr)                       // | || [A.4] S4_76     ||
    }                                                                                                                // | || [A.4] S4_77     ||
    common.AssertCheckPass(t, substrate.PreflightCLI(), "PreflightCLI")                                              // | || [A.4] S4_78     ||
    if !substrate.IsCLIReady() {                                                                                     // | || [A.4] S4_79     ||
        t.Fatalf("[SEC 4] IsCLIReady returned false")                                                                // | || [A.4] S4_80     ||
    }                                                                                                                // | || [A.4] S4_81     ||
    ideDir := t.TempDir()                                                                                            // | || [A.4] S4_82     ||
    cliDir := t.TempDir()                                                                                            // | || [A.4] S4_83     ||
    now := time.Now()                                                                                                // | || [A.4] S4_84     ||
    hiRow := "{\"step_index\":0,\"type\":\"USER_INPUT\",\"content\":\"hi\"}"                                         // | || [A.4] S4_85     ||
    yoRow := "{\"step_index\":0,\"type\":\"USER_INPUT\",\"content\":\"yo\"}"                                         // | || [A.4] S4_86     ||
    common.WriteFakeTranscript(t, ideDir, "ide-1", []string{hiRow}, now.Add(-time.Hour))                             // | || [A.4] S4_87     ||
    common.WriteFakeTranscript(t, cliDir, "cli-1", []string{yoRow}, now)                                             // | || [A.4] S4_88     ||
    tArgs := []string{"tail", "--brain-dir", ideDir, "--cli-brain-dir", cliDir, "--list-only"}                       // | || [A.4] S4_89     ||
    code, dualOut, dualErr := cliTestRun(tArgs)                                                                      // | || [A.4] S4_90     ||
    if code != substrate.ExitOK {                                                                                    // | || [A.4] S4_91     ||
        t.Fatalf("[SEC 4] dual-brain tail CLI failed: code=%d err=%s", code, dualErr)                                // | || [A.4] S4_92     ||
    }                                                                                                                // | || [A.4] S4_93     ||
    if !strings.Contains(dualOut, "[CLI]") || !strings.Contains(dualOut, "[IDE]") {                                  // | || [A.4] S4_94     ||
        t.Fatalf("[SEC 4] expected both [CLI] and [IDE] tags:\n%s", dualOut)                                         // | || [A.4] S4_95     ||
    }                                                                                                                // | || [A.4] S4_96     ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestCLIUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                            // | || [A.4] DOC_B4    ||
func TestCLIUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                            // | || [A.4] FN_B4     ||
    if !IsCLITestReady() {                                                                                           // | || [A.4] B4_RDY    ||
        t.Fatal("IsCLITestReady returned false")                                                                     // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: 19/19 preflight runner, exit codes (0/1/2) & substrate verbs verified.",                             // | || [A.4] B4_LG1    ||
        cliUnitSuiteName)                                                                                            // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `CLITestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.            | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildCLITestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`. | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildCLITestProofSheet synthesizes a 16-byte CLITestProofSheet once (1x) across Sec 1..4.                         // | || [A.5] DOC_PS1   ||
func BuildCLITestProofSheet(capVal uint32) CLITestProofSheet {                                                       // | || [A.5] FN_PS     ||
    s1 := int8(CLITestStatusRollback)                                                                                // | || [A.5] PS_S1A    ||
    if VerifyCLITestCalipers() {                                                                                     // | || [A.5] PS_S1B    ||
        s1 = int8(CLITestStatusProceed)                                                                              // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(CLITestStatusRollback)                                                                                // | || [A.5] PS_S2A    ||
    if PreflightCLITest() == nil {                                                                                   // | || [A.5] PS_S2B    ||
        s2 = int8(CLITestStatusProceed)                                                                              // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(CLITestTriadGate(capVal))                                                                             // | || [A.5] PS_S3     ||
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
    if s3 >= int8(CLITestStatusAwait) {                                                                              // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(CLITestStatusRollback)                                                                          // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(CLITestStatusProceed)                                                                        // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(CLITestStatusHalt) {                                                                        // | || [A.5] PS_VLD    ||
        validity = int8(CLITestStatusHalt)                                                                           // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(CLITestStatusRollback)                                                                         // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(CLITestStatusProceed)                                                                       // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(CLITestStatusAwait) {                                                            // | || [A.5] PS_SDD    ||
        soundness = int8(CLITestStatusAwait)                                                                         // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := CLITestErrFault                                                                                           // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(CLITestStatusAwait) {                                                                   // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = CLITestErrOk                                                                                           // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(CLITestStatusHalt) {                                                                        // | || [A.5] PS_HLT    ||
        esc = CLITestErrTripwire                                                                                     // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return CLITestProofSheet{                                                                                        // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms every `cpi-si` command verb routes cleanly and returns clear exit codes.      : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightCLITest`, `CLITestTriadGate`, `DAR_MAP`, and `5`       : || [A.6] INTERMED  ||
// ||   :   `TestCLIUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).                 : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving 19/19 preflight,       : || [A.6] ENGINE    ||
// ||   :   verb dispatch & counsel/family/airlock/mcp verbs with 16B `CLITestProofSheet` baton sealing under `-race`.  : || [A.6] ENGINE+   ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildCLITestFlightCard`, `ExecuteCLITestProbe`, Ready check.    | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `CLITestModuleID`, `CLITestSealed` & Block 4 A.5 proof ref.      | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitCLITest`, `CommitCLITest` & `@closing_contract`.       | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildCLITestProofSheet` once (1x), stamps `CLITestFlightCard` & readiness.            | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite probe commits until Block 4 clears `>= CLITestStatusAwait`.     | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildCLITestFlightCard`, `ExecuteCLITestProbe`, `IsCLITestReady` & `CLITestStatusLabel`.           | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildCLITestFlightCard populates a CLITestFlightCard once (1x) from Block 4 A.5 Proof Sheet.                      // | || [C.1] DOC_FC    ||
func BuildCLITestFlightCard(capVal uint32) CLITestFlightCard {                                                       // | || [C.1] FN_FC     ||
    ps := BuildCLITestProofSheet(capVal)                                                                             // | || [C.1] FC_GATE   ||
    card := CLITestFlightCard{                                                                                       // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteCLITestProbe gates CLI suite runs once (1x) through Block 4 A.5 Proof Sheet.                               // | || [C.1] DOC_EX    ||
func ExecuteCLITestProbe(capVal uint32) (CLITestStatus, error) {                                                     // | || [C.1] FN_EX     ||
    ps := BuildCLITestProofSheet(capVal)                                                                             // | || [C.1] EX_GATE   ||
    st := CLITestStatus(ps.T4Verdict)                                                                                // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrCLITestPrecondition                                                                            // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsCLITestReady returns true when BuildCLITestProofSheet(CLITestIdealCap) earns a baton.                           // | || [C.1] DOC_RDY   ||
func IsCLITestReady() bool {                                                                                         // | || [C.1] FN_RDY    ||
    return BuildCLITestProofSheet(CLITestIdealCap).EarnedBaton != 0                                                  // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// CLITestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                           // | || [C.1] DOC_STS   ||
func CLITestStatusLabel() string {                                                                                   // | || [C.1] FN_STS    ||
    if IsCLITestReady() {                                                                                            // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact CLI-suite verdicts without silent masking.      | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 5 CLI router & 19/19 preflight checks pass cleanly under `go test -race` )      | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of CLI router test execution )                      | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Failing verb dispatch or exit-code shift stops promotion cleanly )                  | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready `cli.go` locks suite closed safely )                     | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectCLITestRailLabel projects a CLITestFlightCard onto its Double-Rail posture label.                          // | || [C.2] DOC_PRL   ||
func ProjectCLITestRailLabel(card CLITestFlightCard) string {                                                        // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(CLITestStatusHalt) {                                               // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(CLITestStatusRollback) {                                                                 // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(CLITestStatusAwait) {                                                                    // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectCLITestTryte5 projects a CLITestFlightCard onto its Track 0 Tryte5 sentinel octet.                         // | || [C.2] DOC_PT5   ||
func ProjectCLITestTryte5(card CLITestFlightCard) uint8 {                                                            // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(CLITestStatusHalt) {                                               // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(CLITestStatusRollback) {                                                                 // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(CLITestStatusAwait) {                                                                    // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `CLITestModuleID` matching Block 1 `@id` and `CLITestSealed` earned joint baton.          | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// CLITestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                             // | || [C.3] DOC_ID    ||
const CLITestModuleID string = "test.unit.substrate.cli"                                                             // | || [C.3] SEAL_ID   ||
// CLITestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                           // | || [C.3] DOC_SLD   ||
const CLITestSealed uint32 = 1                                                                                     // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitCLITest` / `CommitCLITest` and declares `@closing_contract`.      | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitCLITest` checks POD pins in O(1); `CommitCLITest` returns `(CLITestFlightCard, err)`.     | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitCLITest returns true strictly when card satisfies Commit Law invariants cleanly.                         // | || [C.4] DOC_CAN   ||
func CanCommitCLITest(card CLITestFlightCard) bool {                                                                 // | || [C.4] FN_CAN    ||
    return CLITestSealed == 1 && CLITestModuleID != "" &&                                                            // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(CLITestStatusAwait) && card.Reserved == 0                        // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitCLITest verifies CanCommitCLITest before returning the verified CLITestFlightCard.                          // | || [C.4] DOC_CMT   ||
func CommitCLITest(card CLITestFlightCard) (CLITestFlightCard, error) {                                              // | || [C.4] FN_CMT    ||
    if !CanCommitCLITest(card) {                                                                                     // | || [C.4] CMT_CHK   ||
        return CLITestFlightCard{}, ErrCLITestPrecondition                                                           // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms every `cpi-si` command verb runs cleanly with crisp, honest exit codes.       : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_unit_test`.      : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `CLITestModuleID`, `CLITestSealed`, `CLITestFlightCard` & derived ALGO-02 V2 3rd key cleanly.               : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` CLI checks & preflight clear; FlightCard commits live.       : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches router or exit drift.      : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready `cli.go` locks test suite closed safely.        : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Ezekiel 16:40 (open:WEB) [C85.152[0+0++]]                                                : || [C.5] THIRD_REF ||
// ||   :   "They shall also bring up a company against you, and they shall stone you with stones, and thrust you       : || [C.5] THIRD_TXT ||
// ||   :   through with their swords."                                                                                 : || [C.5] THIRD_TX2 ||
// ||   :   Triadic origin: [C68.223[++-+0]] + [C58.147[0+00-]] -> [C85.152[0+0++]] (ALGO-02 V2 open:WEB)               : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
