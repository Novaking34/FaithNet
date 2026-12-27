// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI BINARY ENTRYPOINT UNIT SUITE    | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/cmd/main_cli_test.go                                    | || [M.1] FILE      ||
// || | @id            test.unit.cmd.main_cli                                                                           | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Compiled CLI Binary)                                    | || [M.2] LAYER     ||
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
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `cmd/cpi-si/main.go`                                  | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `os/exec`) | compiles strictly inside `t.TempDir()`     | || [M.5] PROFILE   ||
// || | @scale         O(1) temp binary build + CLI process exit-code (0/1/2) and sandbox probes                        | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: cmd/cpi-si/main.go                    | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Compiles `cmd/cpi-si` strictly inside `t.TempDir()`; zero binary residue in module root.      | || [M.6] INVAR 2   ||
// || |                3. Pure build helpers live in Block 3; all 5 `TestCmdCLIUnit_*` functions live in Block 4 `A.4`. | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Job 7:18                                                                                       : || [Z:-1] KJV (0)  ||
// ||   :   "And that thou shouldest visit him every morning, and try him every moment?" [C53.147[0+00-]]               : || [Z:-1] KJV_TXT  ||
// ||   : @scripture_web Psalms 95:9                                                                                    : || [Z:-1] WEB (+1) ||
// ||   :   "when your fathers tempted me, tested me, and saw my work." [C63.154[0++-0]]                                : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C53.147[0+00-]] (Job 7:18) | [C63.154[0++-0]] (Psalms 95:9) dual-witness anchor               : || [Z:-1] ANCHOR   ||
// ||   : @principle     Every compiled entrypoint must prove its exit codes and clean workspace hygiene on trial.      : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:c12f2ddf3ca34f453a3566c9:29cb448c79c9798ce50a8ef93ee1a58f0f43942ff413275f      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Compiles the real `cpi-si` tool into a temp folder and verifies that every top-level : || [M.8] HUMAN     ||
// ||   :     command returns clear exit codes without leaving stray binaries behind in the repository.                 : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Pairs pure module-root & temp-binary helpers in Block 3 with 4-Section         : || [M.8] INTERMED  ||
// ||   :     `TestCmdCLIUnit_*` probes in Block 4 `A.4` verifying `version`, `preflight`, exit codes `0/1/2` & verbs.  : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` black-box process verification over  : || [M.8] ENGINE    ||
// ||   :     `cmd/cpi-si/main.go` with 16B `MainTestProofSheet` baton sealing and zero-residue module checks.          : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Main CLI Unit Intake & PODs      | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/cmd/main_cli_test.go`).    | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package cmd_unit_test` inside Block 2.        | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `cmdCLIUnitSuiteName`, host & error codes.      | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `MainTestStatus`, `MainTestFlightCard` & 16B `MainTestProofSheet`.   | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package cmd_unit_test` black-box binary verification suite for `cmd/cpi-si/main.go`.      | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Compiles and executes the real `cpi-si` binary in `t.TempDir()` to lock exit codes `0/1/2`.         | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package cmd_unit_test` cleanly inside Block 2 `O.1`.      | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package cmd_unit_test verifies the compiled `cmd/cpi-si` CLI entrypoint across 4 Sections.                        // | || [O.1] DOC_PKG   ||
package cmd_unit_test                                                                                                // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib process/testing packages plus `substrate` and `tests/common`.            | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps compiled binary probes hermetic, offline-runnable, and free of external dependencies.         | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; keeps all process runs strictly inside `t.TempDir()`.       | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library & Local Module Import Block ([MIN/REQ]) ]----------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib & `omnicode/cpi_si_cli` Imports ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "os/exec"                                                                                                        // | || [O.2] STD_EXEC  ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `cmdCLIUnitSuiteName`, corridor bounds, host & diagnostic codes.         | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` binary probes inside Block 4.          | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyMainTestCalipers()` inside Block 4.         | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // cmdCLIUnitSuiteName labels the compiled CLI entrypoint unit verification suite.                               // | || [O.3] DOC_SN    ||
    cmdCLIUnitSuiteName string = "Tier 2 Unit: cmd.cpi_si.cli (Compiled Binary Entrypoint)"                          // | || [O.3] SUITE_NM  ||
    // MainTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                           // | || [O.3] DOC_REV   ||
    MainTestInterfaceRev uint32 = 5                                                                                // ==| || [PIN] REV=5     ||
    // MainTestWordMinBits locks the survival minimum binary word width (16 bits).                                   // | || [O.3] DOC_WMIN  ||
    MainTestWordMinBits uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    // MainTestWordMaxBits locks the ceiling binary word width (64 bits).                                            // | || [O.3] DOC_WMAX  ||
    MainTestWordMaxBits uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    // MainTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                               // | || [O.3] DOC_TMIN  ||
    MainTestTritMinLanes uint32 = 8                                                                                  // | || [PIN] T_MIN=8   ||
    // MainTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                       // | || [O.3] DOC_TMAX  ||
    MainTestTritMaxLanes uint32 = 32                                                                                 // | || [PIN] T_MAX=32  ||
    // MainTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                        // | || [O.3] DOC_MINC  ||
    MainTestFallbackMinCap uint32 = 16                                                                               // | || [PIN] MIN_CAP   ||
    // MainTestIdealCap is the default balanced workstation capacity target (64).                                    // | || [O.3] DOC_IDLC  ||
    MainTestIdealCap uint32 = 64                                                                                     // | || [DFLT] IDEAL=64 ||
    // MainTestMaxCap is the inclusive upper capacity ceiling (256).                                                 // | || [O.3] DOC_MAXC  ||
    MainTestMaxCap uint32 = 256                                                                                      // | || [PIN] MAX_CAP   ||
    // MainTestBufferCap selects the active default capacity bounded to MainTestIdealCap.                            // | || [O.3] DOC_BUFC  ||
    MainTestBufferCap uint32 = MainTestIdealCap                                                                      // | || [DFLT] BUF_CAP  ||
    // MainTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                   // | || [O.3] DOC_TIER  ||
    MainTestElasticTier uint8 = 1                                                                                    // | || [DFLT] TIER=1   ||
    // MainTestHostOS reports the target operating system name supplied by Go runtime.                               // | || [O.3] DOC_HOS   ||
    MainTestHostOS string = runtime.GOOS                                                                             // | || [HOST] OS       ||
    // MainTestHostArch reports the target CPU architecture name supplied by Go runtime.                             // | || [O.3] DOC_HARCH ||
    MainTestHostArch string = runtime.GOARCH                                                                         // | || [HOST] ARCH     ||
    // MainTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                        // | || [O.3] DOC_E0    ||
    MainTestErrOk uint16 = 0                                                                                         // | || [ERR] OK=0      ||
    // MainTestErrFault marks a recoverable unit suite fault [E-TST-0101] (1).                                       // | || [O.3] DOC_E1    ||
    MainTestErrFault uint16 = 1                                                                                      // | || [ERR] FAULT=1   ||
    // MainTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-0102] (2).                        // | || [O.3] DOC_E2    ||
    MainTestErrTripwire uint16 = 2                                                                                 // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: MainTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]-----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `MainTestStatus`, `MainTestFlightCard`, 16B `MainTestProofSheet` & sentinel error.          | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry for compiled binary verification cleanly.         | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `MainTestProofSheet` seals 16 bytes in Block 4 `A.5`; `MainTestFlightCard` gates Block 5 witness.   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// MainTestStatus models quad-state DAR verdicts inside compiled CLI unit probes.                                    // | || [O.4] DOC_SC    ||
type MainTestStatus int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // MainTestStatusHalt signals an invariant tripwire halt (-2).                                                   // | || [O.4] DOC_SH    ||
    MainTestStatusHalt MainTestStatus = -2                                                                           // | || [O.4] HALT      ||
    // MainTestStatusRollback signals a caught recoverable fault (-1).                                               // | || [O.4] DOC_SR    ||
    MainTestStatusRollback MainTestStatus = -1                                                                       // | || [O.4] ROLLBACK  ||
    // MainTestStatusAwait signals standing neutral equilibrium (0).                                                 // | || [O.4] DOC_SA    ||
    MainTestStatusAwait MainTestStatus = 0                                                                           // | || [O.4] AWAIT     ||
    // MainTestStatusProceed signals clean nominal pass (+1).                                                        // | || [O.4] DOC_SP    ||
    MainTestStatusProceed MainTestStatus = 1                                                                         // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrMainTestPrecondition signals a failed compiled CLI suite invariant [E-TST-0102].                               // | || [O.4] DOC_EP    ||
var ErrMainTestPrecondition = errors.New("cmd main_cli unit suite precondition failed")                              // | || [O.4] ERR_PRE   ||
// MainTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                               // | || [O.4] DOC_FC    ||
type MainTestFlightCard struct {                                                                                     // | || [O.4] FC_DEF    ||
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
// MainTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                           // | || [O.4] DOC_PS    ||
type MainTestProofSheet struct {                                                                                     // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to MainTestErrOk/Fault/Tripwire [E-TST-0101..0102] (6..7).                         // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib process tools upfront before building and checking the `cpi-si` binary.   : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package cmd_unit_test`, imports, pins & PODs) : || [O.5] INTERMED  ||
// ||   :   ahead of Block 3 binary build helpers and Block 4 `TestCmdCLIUnit_*` process checks.                        : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) isolating        : || [O.5] ENGINE    ||
// ||   :   Static Hemisphere X contracts cleanly ahead of Block 3 temp-binary builders and Block 4 suites.             : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Temp Binary Builders & Protocol Selector  | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Binary Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract         || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure compiled-binary fixture helpers & corridor selector (zero `func Test*()`).   | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Binary Builders  : `locateModuleRoot` & `buildTempBinary` compiling inside `t.TempDir()`.    | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `MainTestProtocolStatus` mapping bench capacity onto T4 polarity.         | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Hermetic Module-Root Discovery & Temp Binary Compiler | Z=0 BUILD ]---------------------------+ || [B.1] BUILD     ||
// || | DOC: WHAT - Walks upward to `go.mod` and compiles `./cmd/cpi-si` strictly inside an isolated `t.TempDir()`.     | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps compiled test executables out of the portable `.agents/tools/cpi-si/` tree at all times.      | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses `os.Getwd`, `os.Stat`, `runtime.GOOS`, and `exec.Command("go", "build", ...)` with `t.Helper`. | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Module-Root Walk & Isolated Tempdir Binary Build ([MIN/REQ]) ]------------------------------------- | || [B.1.1] BUILD   ||
// || | - - [ Group B.1.1.a: `locateModuleRoot` & `buildTempBinary` ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.1.1.a   ||
// locateModuleRoot walks parent directories until go.mod is located cleanly.                                        // | || [B.1] DOC_MR    ||
func locateModuleRoot(t *testing.T) string {                                                                         // | || [B.1] FN_MR     ||
    t.Helper()                                                                                                       // | || [B.1] MR_HLP    ||
    dir, err := os.Getwd()                                                                                           // | || [B.1] MR_WD     ||
    if err != nil {                                                                                                  // | || [B.1] MR_WDC    ||
        t.Fatal(err)                                                                                                 // | || [B.1] MR_WDF    ||
    }                                                                                                                // | || [B.1] MR_WDE    ||
    for {                                                                                                            // | || [B.1] MR_LP     ||
        if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {                                             // | || [B.1] MR_ST     ||
            return dir                                                                                               // | || [B.1] MR_RET    ||
        }                                                                                                            // | || [B.1] MR_STE    ||
        parent := filepath.Dir(dir)                                                                                  // | || [B.1] MR_PAR    ||
        if parent == dir {                                                                                           // | || [B.1] MR_TOP    ||
            t.Fatalf("could not locate go.mod starting from %s", dir)                                                // | || [B.1] MR_FAIL   ||
        }                                                                                                            // | || [B.1] MR_TOPE   ||
        dir = parent                                                                                                 // | || [B.1] MR_UP     ||
    }                                                                                                                // | || [B.1] MR_LPE    ||
}                                                                                                                    // | || [B.1] FN_MRE    ||
// buildTempBinary compiles ./cmd/cpi-si strictly inside t.TempDir() so zero binaries remain.                        // | || [B.1] DOC_BB    ||
func buildTempBinary(t *testing.T) string {                                                                          // | || [B.1] FN_BB     ||
    t.Helper()                                                                                                       // | || [B.1] BB_HLP    ||
    modRoot := locateModuleRoot(t)                                                                                   // | || [B.1] BB_ROOT   ||
    binName := "cpi-si-test"                                                                                         // | || [B.1] BB_NAME   ||
    if runtime.GOOS == "windows" {                                                                                   // | || [B.1] BB_WIN    ||
        binName += ".exe"                                                                                            // | || [B.1] BB_EXE    ||
    }                                                                                                                // | || [B.1] BB_WINE   ||
    binPath := filepath.Join(t.TempDir(), binName)                                                                   // | || [B.1] BB_PATH   ||
    cmd := exec.Command("go", "build", "-o", binPath, "./cmd/cpi-si")                                                // | || [B.1] BB_CMD    ||
    cmd.Dir = modRoot                                                                                                // | || [B.1] BB_DIR    ||
    if out, err := cmd.CombinedOutput(); err != nil {                                                                // | || [B.1] BB_RUN    ||
        t.Fatalf("go build ./cmd/cpi-si failed: %v\n%s", err, string(out))                                           // | || [B.1] BB_FAIL   ||
    }                                                                                                                // | || [B.1] BB_RUNE   ||
    return binPath                                                                                                   // | || [B.1] BB_RET    ||
}                                                                                                                    // | || [B.1] FN_BBE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `MainTestStatusProceed`, `Await`, or `Rollback`.                 | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[MainTestFallbackMinCap ..= MainTestMaxCap]` with `0` held at neutral `Await`.           | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `MainTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// MainTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                           // | || [B.2] DOC_PS    ||
func MainTestProtocolStatus(capVal uint32) MainTestStatus {                                                          // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return MainTestStatusAwait                                                                                   // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < MainTestFallbackMinCap || capVal > MainTestMaxCap {                                                  // | || [B.2] PS_OOB    ||
        return MainTestStatusRollback                                                                                // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return MainTestStatusProceed                                                                                   // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Compiles temporary test executables inside throwaway folders so the repo stays spotless: || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `locateModuleRoot`, `buildTempBinary`, and `MainTestProtocolStatus`     : || [B.3] INTERMED  ||
// ||   :   cleanly inside Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestCmdCLIUnit_*`.         : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Main CLI 4-Section Bench| [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`tests/unit/cmd/main_cli_test`).| || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyMainTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightMainTest` verifying calipers & `substrate.IsCLIReady()`.           | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `MainTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.    | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `5` race-safe `TestCmdCLIUnit_*` compiled-binary tests under `-race`.        | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildMainTestProofSheet` (16B POD, 1x eval, earned baton).       | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `MainTestStatus` pins.        | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts test suite execution fail-closed if bench bounds ever drift out of order.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightMainTest()` before binary tests run.   | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyMainTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                            // | || [A.1] DOC_CAL   ||
func VerifyMainTestCalipers() bool {                                                                                 // | || [A.1] FN_CAL    ||
    return MainTestInterfaceRev == 5 && cmdCLIUnitSuiteName != "" &&                                                 // | || [A.1] REV_PIN   ||
        (MainTestWordMinBits/2) == MainTestTritMinLanes &&                                                           // | || [A.1] LAD_MIN   ||
        (MainTestTritMaxLanes*2) == MainTestWordMaxBits &&                                                           // | || [A.1] LAD_MAX   ||
        MainTestFallbackMinCap > 0 && MainTestFallbackMinCap <= MainTestIdealCap &&                                  // | || [A.1] ENV_LO    ||
        MainTestIdealCap <= MainTestMaxCap && MainTestBufferCap >= MainTestFallbackMinCap &&                         // | || [A.1] ENV_HI    ||
        MainTestBufferCap <= MainTestMaxCap &&                                                                       // | || [A.1] CORR_MAX  ||
        MainTestErrOk == 0 && MainTestErrFault != 0 && MainTestErrTripwire != 0 &&                                   // | || [A.1] ERR_PIN   ||
        MainTestStatusProceed == 1 && MainTestStatusAwait == 0 &&                                                    // | || [A.1] T4_HI     ||
        MainTestStatusRollback == -1 && MainTestStatusHalt == -2                                                   // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsCLIReady()` and `common.IsFixturesReady()` report OK.   | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures compiled CLI router and shared fixture harnesses are ready before building temp binaries.   | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or running processes.  | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & CLI Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// PreflightMainTest verifies suite calipers and CLI/fixture readiness cleanly in memory.                            // | || [A.2] DOC_PF    ||
func PreflightMainTest() error {                                                                                     // | || [A.2] FN_PF     ||
    if !VerifyMainTestCalipers() {                                                                                   // | || [A.2] CAL_CHK   ||
        return errors.New("main_cli test preflight failed: static calipers drifted")                                 // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsCLIReady() || !common.IsFixturesReady() {                                                        // | || [A.2] RDY_CHK   ||
        return errors.New("main_cli test preflight failed: CLI or fixtures not READY")                               // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `MainTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.      | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`MainTestStatusHalt`) on broken preflight before Block 5 probes commit.               | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightMainTest` and `MainTestProtocolStatus` cleanly in memory.                        | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// MainTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                         // | || [A.3] DOC_TG    ||
func MainTestTriadGate(capVal uint32) MainTestStatus {                                                               // | || [A.3] FN_TG     ||
    if PreflightMainTest() != nil {                                                                                  // | || [A.3] GATE_WIRE ||
        return MainTestStatusHalt                                                                                    // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return MainTestProtocolStatus(capVal)                                                                          // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=cli_readiness@R10 | A.3=main_triad@R15 | A.4=test_cmd_cli@R5              | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `5` `-race`-safe `TestCmdCLIUnit_*` suites over temp binaries & clean sandboxes.       | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves real compiled `cpi-si` exit codes (0/1/2), 19/19 preflight & zero binary residue live.       | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/cmd/...` inside isolated `t.TempDir()`.                | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=5`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestCmdCLIUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// TestCmdCLIUnit_Sec1_CompiledBinaryNominalVerbs verifies real binary version & 19/19 preflight.                    // | || [A.4] DOC_S1    ||
func TestCmdCLIUnit_Sec1_CompiledBinaryNominalVerbs(t *testing.T) {                                                  // | || [A.4] FN_S1     ||
    bin := buildTempBinary(t)                                                                                        // | || [A.4] S1_BIN    ||
    out, err := exec.Command(bin, "version").CombinedOutput()                                                        // | || [A.4] S1_VER    ||
    if err != nil || !strings.Contains(string(out), substrate.CLIVersion) {                                          // | || [A.4] S1_VERC   ||
        t.Fatalf("[SEC 1] binary version failed: err=%v out=%s", err, string(out))                                   // | || [A.4] S1_VERF   ||
    }                                                                                                                // | || [A.4] S1_VERE   ||
    preOut, err := exec.Command(bin, "preflight").CombinedOutput()                                                   // | || [A.4] S1_PRE    ||
    if err != nil || !strings.Contains(string(preOut), "19/19 Block 4 gates passed") {                               // | || [A.4] S1_PREC   ||
        t.Fatalf("[SEC 1] binary preflight failed: err=%v out=%s", err, string(preOut))                              // | || [A.4] S1_PREF   ||
    }                                                                                                                // | || [A.4] S1_PREE   ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestCmdCLIUnit_Sec2_BinaryExitCodesForUsageAndRuntimeFailures checks real process exit 2 & 1.                     // | || [A.4] DOC_S2    ||
func TestCmdCLIUnit_Sec2_BinaryExitCodesForUsageAndRuntimeFailures(t *testing.T) {                                   // | || [A.4] FN_S2     ||
    bin := buildTempBinary(t)                                                                                        // | || [A.4] S2_BIN    ||
    cmdBadVerb := exec.Command(bin, "no-such-cmd")                                                                   // | || [A.4] S2_BAD    ||
    err := cmdBadVerb.Run()                                                                                          // | || [A.4] S2_RUN1   ||
    exitErr, ok := err.(*exec.ExitError)                                                                             // | || [A.4] S2_EX1    ||
    if !ok || exitErr.ExitCode() != substrate.ExitUsageError {                                                       // | || [A.4] S2_CK1    ||
        t.Fatalf("[SEC 2] unknown verb expected exit 2, got err=%v", err)                                            // | || [A.4] S2_F1     ||
    }                                                                                                                // | || [A.4] S2_E1     ||
    cmdMissingAgents := exec.Command(bin, "audit", "--agents-dir", t.TempDir())                                      // | || [A.4] S2_MIS    ||
    err = cmdMissingAgents.Run()                                                                                     // | || [A.4] S2_RUN2   ||
    exitErr, ok = err.(*exec.ExitError)                                                                              // | || [A.4] S2_EX2    ||
    if !ok || exitErr.ExitCode() != substrate.ExitRuntimeFail {                                                      // | || [A.4] S2_CK2    ||
        t.Fatalf("[SEC 2] missing agents dir expected exit 1, got err=%v", err)                                      // | || [A.4] S2_F2     ||
    }                                                                                                                // | || [A.4] S2_E2     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestCmdCLIUnit_Sec3_ZeroBinaryResidueInModuleRoot confirms no binaries sit in module root.                        // | || [A.4] DOC_S3    ||
func TestCmdCLIUnit_Sec3_ZeroBinaryResidueInModuleRoot(t *testing.T) {                                               // | || [A.4] FN_S3     ||
    modRoot := locateModuleRoot(t)                                                                                   // | || [A.4] S3_ROOT   ||
    for _, forbidden := range []string{"cpi-si", "cpi-si.exe", "main"} {                                             // | || [A.4] S3_LP     ||
        if _, err := os.Stat(filepath.Join(modRoot, forbidden)); err == nil {                                        // | || [A.4] S3_ST     ||
            t.Fatalf("[SEC 3] forbidden binary artifact %q found in %s", forbidden, modRoot)                         // | || [A.4] S3_FAIL   ||
        }                                                                                                            // | || [A.4] S3_STE    ||
    }                                                                                                                // | || [A.4] S3_LPE    ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestCmdCLIUnit_Sec4_CleanSandboxEndToEndFromBinary runs core verbs over a clean sandbox.                          // | || [A.4] DOC_S4    ||
func TestCmdCLIUnit_Sec4_CleanSandboxEndToEndFromBinary(t *testing.T) {                                              // | || [A.4] FN_S4     ||
    bin := buildTempBinary(t)                                                                                        // | || [A.4] S4_BIN    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4_AG     ||
    cmds := [][]string{                                                                                              // | || [A.4] S4_CMDS   ||
        {"boot", "--agents-dir", agents, "--skip-tail-probe", "--skip-live-host",                                    // | || [A.4] S4_C1A    ||
            "--skip-mirror-check"},                                                                                  // | || [A.4] S4_C1B    ||
        {"host", "--agents-dir", agents, "--rootfs", t.TempDir()},                                                   // | || [A.4] S4_C2     ||
        {"signal", "--agents-dir", agents, "--init"},                                                                // | || [A.4] S4_C3     ||
        {"reel", "--agents-dir", agents, "--init"},                                                                  // | || [A.4] S4_C4     ||
        {"bench", "--agents-dir", agents},                                                                           // | || [A.4] S4_C5     ||
        {"skills", "--agents-dir", agents},                                                                          // | || [A.4] S4_C6     ||
        {"audit", "--agents-dir", agents},                                                                           // | || [A.4] S4_C7     ||
        {"pack", "--agents-dir", agents, "--out", t.TempDir()},                                                      // | || [A.4] S4_C8     ||
    }                                                                                                                // | || [A.4] S4_CE     ||
    for _, args := range cmds {                                                                                      // | || [A.4] S4_LP     ||
        out, err := exec.Command(bin, args...).CombinedOutput()                                                      // | || [A.4] S4_RUN    ||
        if err != nil {                                                                                              // | || [A.4] S4_CK     ||
            t.Fatalf("[SEC 4] binary %v failed: err=%v out=%s", args, err, string(out))                              // | || [A.4] S4_FAIL   ||
        }                                                                                                            // | || [A.4] S4_CKE    ||
    }                                                                                                                // | || [A.4] S4_LPE    ||
}                                                                                                                    // | || [A.4] S4_END    ||
// TestCmdCLIUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                         // | || [A.4] DOC_B4    ||
func TestCmdCLIUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                         // | || [A.4] FN_B4     ||
    if !IsMainTestReady() {                                                                                          // | || [A.4] B4_RDY    ||
        t.Fatal("IsMainTestReady returned false")                                                                    // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: binary exit codes (0/1/2), clean tree & 19/19 preflight verified.",                                  // | || [A.4] B4_LG1    ||
        cmdCLIUnitSuiteName)                                                                                         // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `MainTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.           | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildMainTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildMainTestProofSheet synthesizes a 16-byte MainTestProofSheet once (1x) across Sec 1..4.                       // | || [A.5] DOC_PS1   ||
func BuildMainTestProofSheet(capVal uint32) MainTestProofSheet {                                                     // | || [A.5] FN_PS     ||
    s1 := int8(MainTestStatusRollback)                                                                               // | || [A.5] PS_S1A    ||
    if VerifyMainTestCalipers() {                                                                                    // | || [A.5] PS_S1B    ||
        s1 = int8(MainTestStatusProceed)                                                                             // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(MainTestStatusRollback)                                                                               // | || [A.5] PS_S2A    ||
    if PreflightMainTest() == nil {                                                                                  // | || [A.5] PS_S2B    ||
        s2 = int8(MainTestStatusProceed)                                                                             // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(MainTestTriadGate(capVal))                                                                            // | || [A.5] PS_S3     ||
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
    if s3 >= int8(MainTestStatusAwait) {                                                                             // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(MainTestStatusRollback)                                                                         // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(MainTestStatusProceed)                                                                       // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(MainTestStatusHalt) {                                                                       // | || [A.5] PS_VLD    ||
        validity = int8(MainTestStatusHalt)                                                                          // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(MainTestStatusRollback)                                                                        // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(MainTestStatusProceed)                                                                      // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(MainTestStatusAwait) {                                                           // | || [A.5] PS_SDD    ||
        soundness = int8(MainTestStatusAwait)                                                                        // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := MainTestErrFault                                                                                          // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(MainTestStatusAwait) {                                                                  // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = MainTestErrOk                                                                                          // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(MainTestStatusHalt) {                                                                       // | || [A.5] PS_HLT    ||
        esc = MainTestErrTripwire                                                                                    // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return MainTestProofSheet{                                                                                       // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Runs all 5 compiled-binary verification tests safely inside temp directories.          : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightMainTest`, `MainTestTriadGate`, `DAR_MAP`, and `5`     : || [A.6] INTERMED  ||
// ||   :   `TestCmdCLIUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).              : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving real binary exit       : || [A.6] ENGINE    ||
// ||   :   codes `0/1/2`, zero repo residue & 19/19 preflight with 16B `MainTestProofSheet` baton sealing.             : || [A.6] ENGINE+   ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Ready   : `BuildMainTestFlightCard`, `ExecuteMainTestProbe`, Ready probe.    | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `MainTestModuleID`, `MainTestSealed` & Block 4 A.5 proof ref.    | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitMainTest`, `CommitMainTest` & `@closing_contract`.     | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildMainTestProofSheet` once (1x), stamps `MainTestFlightCard` & exposes readiness.  | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no binary probe commits until Block 4 clears `>= MainTestStatusAwait`.   | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildMainTestFlightCard`, `ExecuteMainTestProbe`, `IsMainTestReady` & `MainTestStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildMainTestFlightCard populates a MainTestFlightCard once (1x) from Block 4 A.5 Proof Sheet.                    // | || [C.1] DOC_FC    ||
func BuildMainTestFlightCard(capVal uint32) MainTestFlightCard {                                                     // | || [C.1] FN_FC     ||
    ps := BuildMainTestProofSheet(capVal)                                                                            // | || [C.1] FC_GATE   ||
    card := MainTestFlightCard{                                                                                      // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteMainTestProbe gates binary suite runs once (1x) through Block 4 A.5 Proof Sheet.                           // | || [C.1] DOC_EX    ||
func ExecuteMainTestProbe(capVal uint32) (MainTestStatus, error) {                                                   // | || [C.1] FN_EX     ||
    ps := BuildMainTestProofSheet(capVal)                                                                            // | || [C.1] EX_GATE   ||
    st := MainTestStatus(ps.T4Verdict)                                                                               // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrMainTestPrecondition                                                                           // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsMainTestReady returns true when BuildMainTestProofSheet(MainTestIdealCap) earns a baton (1x).                   // | || [C.1] DOC_RDY   ||
func IsMainTestReady() bool {                                                                                        // | || [C.1] FN_RDY    ||
    return BuildMainTestProofSheet(MainTestIdealCap).EarnedBaton != 0                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// MainTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                          // | || [C.1] DOC_STS   ||
func MainTestStatusLabel() string {                                                                                  // | || [C.1] FN_STS    ||
    if IsMainTestReady() {                                                                                           // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact binary-suite verdicts without silent masking.   | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 5 compiled-binary tests pass under `-race` with zero module-root residue )      | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of compiled binary invocation )                     | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Failing exit code or stray binary stops release promotion cleanly )                 | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready CLI locks binary test suite closed safely )              | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectMainTestRailLabel projects a MainTestFlightCard onto its Double-Rail posture label.                        // | || [C.2] DOC_PRL   ||
func ProjectMainTestRailLabel(card MainTestFlightCard) string {                                                      // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(MainTestStatusHalt) {                                              // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(MainTestStatusRollback) {                                                                // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(MainTestStatusAwait) {                                                                   // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectMainTestTryte5 projects a MainTestFlightCard onto its Track 0 Tryte5 sentinel octet.                       // | || [C.2] DOC_PT5   ||
func ProjectMainTestTryte5(card MainTestFlightCard) uint8 {                                                          // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(MainTestStatusHalt) {                                              // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(MainTestStatusRollback) {                                                                // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(MainTestStatusAwait) {                                                                   // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `MainTestModuleID` matching Block 1 `@id` and `MainTestSealed` earned joint baton.        | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// MainTestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                            // | || [C.3] DOC_ID    ||
const MainTestModuleID string = "test.unit.cmd.main_cli"                                                             // | || [C.3] SEAL_ID   ||
// MainTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                          // | || [C.3] DOC_SLD   ||
const MainTestSealed uint32 = 1                                                                                    // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitMainTest` / `CommitMainTest` and declares `@closing_contract`.    | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitMainTest` checks POD pins in O(1); `CommitMainTest` returns `(MainTestFlightCard, error)`.| || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitMainTest returns true strictly when card satisfies Commit Law invariants cleanly.                        // | || [C.4] DOC_CAN   ||
func CanCommitMainTest(card MainTestFlightCard) bool {                                                               // | || [C.4] FN_CAN    ||
    return MainTestSealed == 1 && MainTestModuleID != "" &&                                                          // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(MainTestStatusAwait) && card.Reserved == 0                       // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitMainTest verifies CanCommitMainTest before returning the verified MainTestFlightCard.                       // | || [C.4] DOC_CMT   ||
func CommitMainTest(card MainTestFlightCard) (MainTestFlightCard, error) {                                           // | || [C.4] FN_CMT    ||
    if !CanCommitMainTest(card) {                                                                                    // | || [C.4] CMT_CHK   ||
        return MainTestFlightCard{}, ErrMainTestPrecondition                                                         // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms the compiled `cpi-si` binary runs cleanly and leaves zero stray files behind. : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package cmd_unit_test`.            : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `MainTestModuleID`, `MainTestSealed`, `MainTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.            : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 5 `-race` binary checks & preflight clear; FlightCard commits live.    : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches exit-code or residue drift.: || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready CLI locks binary test suite closed safely.      : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key 1 Chronicles 6:57 (open:WEB) [C43.64[-+0-0]]                                             : || [C.5] THIRD_REF ||
// ||   :   "To the sons of Aaron they gave the cities of refuge, Hebron; Libnah also with its suburbs, and Jattir,     : || [C.5] THIRD_TXT ||
// ||   :   and Eshtemoa with its suburbs,"                                                                             : || [C.5] THIRD_TX2 ||
// ||   :   Triadic origin: [C53.147[0+00-]] + [C63.158[0++0+]] -> [C43.64[-+0-0]] (ALGO-02 V2 open:WEB)                : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
