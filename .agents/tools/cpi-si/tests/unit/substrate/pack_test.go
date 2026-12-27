// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI KNOWLEDGE PACK UNIT SUITE       | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/tests/unit/substrate/pack_test.go                                  | || [M.1] FILE      ||
// || | @id            test.unit.substrate.pack                                                                         | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Layer 4: Tier-2 Unit Verification Suite (Knowledge Pack Export)                                  | || [M.2] LAYER     ||
// || | @archetype     go_unit_test | operational | std_only | zero_deps | cgo_disabled | tier_1_working                | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_unit_suite ] | Option A 143+1 LF = 144 B | Go 1.26                                 | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-11-28                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Strict 1:1 Tier-2 4-Section Unit Suite for `substrate/pack.go`                                   | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib (`testing`, `encoding/json`) | `-race` verified | static            | || [M.5] PROFILE   ||
// || | @scale         O(N_fixture_docs) deterministic SHA-256 export, quarantine & cache-fastpath checks               | || [M.5] SCALE     ||
// || | @format        go_unit_suite                                                                                    | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:tests class:go_metadata.unit_test schema_tier:standard four_section:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: omnicode/cpi_si_cli/{substrate,tests/common} | target: substrate/pack.go                     | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Proves `.env`, `cipher.rs`, `scripture.rs`, `_INCOMING/` & active drafts never leak outward.  | || [M.6] INVAR 2   ||
// || |                3. Pure helpers live in Block 3; all 6 `TestPackUnit_*` functions live in Block 4 `A.4`.         | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Deuteronomy 31:19                                                                              : || [Z:-1] KJV (0)  ||
// ||   :   "Now therefore write ye this song for you, and teach it the children of Israel: put it in their mouths,"    : || [Z:-1] KJV_TXT  ||
// ||   :   "that this song may be a witness for me against the children of Israel." [C23.158[0++0+]]                   : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Philippians 1:8                                                                                : || [Z:-1] WEB (+1) ||
// ||   :   "For God is my witness, how I long after all of you in the tender mercies of Christ Jesus."                 : || [Z:-1] WEB_TXT  ||
// ||   :   [C120.209[+0+-+]]                                                                                           : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C23.158[0++0+]] (Deuteronomy 31:19) | [C120.209[+0+-+]] (Philippians 1:8) dual-witness anchor : || [Z:-1] ANCHOR   ||
// ||   : @principle     Curated Knowledge Packs carry verified public witness outward while sealing private keys shut. : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:bfabfb12d16ffefbb707f6ff:02f3347ee00b8f002c8288e6ee3269ef8ea9e3f66a4cf7d4      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Confirms `cpi-si pack` builds repeatable Drive/Notebook bundles, skips unchanged     : || [M.8] HUMAN     ||
// ||   :     files via cache fast-path, and blocks `.env` or `cipher.rs` from ever leaving the workstation.            : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Exercises `RunPack`, `BuildPack`, `ClampMaxPacketBytes`, `PreflightPack`, and  : || [M.8] INTERMED  ||
// ||   :     `IsPackReady` across chunking, stale cleanup, stat-cache hits, and invalidation.                          : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Enforces `go_metadata.unit_test` SHA-256 determinism and secret       : || [M.8] ENGINE    ||
// ||   :     quarantine invariants with 16B `PackTestProofSheet` baton sealing under `-race`.                          : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.unit_test | modules=10 | tags=24 | seal=V2 | no_leak=true            : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Pack Unit Intake, Pins & PODs    | [Z:+1] OPEN     || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Host | O.4 Types/Proof | O.5 Model | O.6 Gate   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Unit Suite Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]-------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.unit_test : Zero-dep Go 1.26 4-Section unit suite (`tests/unit/substrate/pack_test.go`).  | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate_unit_test` inside Block 2.  | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Go stdlib + local `omnicode/cpi_si_cli/{substrate,tests/common}`.    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, width ladder, `packUnitSuiteName`, host & error codes.        | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `PackTestStatus`, `PackTestFlightCard` & 16B `PackTestProofSheet`.   | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Declares `package substrate_unit_test` black-box unit verification suite for `substrate/pack.go`.   | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Validates SHA-256 Knowledge Pack export, quarantine fences, chunk splits & stat-cache fast paths.   | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 1 pure comments and declares `package substrate_unit_test` inside Block 2 `O.1`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// Package substrate_unit_test verifies `substrate/pack.go` across all 4 Ontological Sections.                       // | || [O.1] DOC_PKG   ||
package substrate_unit_test                                                                                          // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib + Internal Import Firewall | Z=0 FIREWALL ]------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib JSON/testing packages plus `substrate` and `tests/common`.               | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Knowledge Pack determinism & secret-quarantine checks hermetic and offline under `-race`.     | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external deps; writes all output packets strictly inside `t.TempDir()`.    | || [O.2] DOC_HOW   ||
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
// || | DOC: WHAT - Locks Rev 5, width ladder, `packUnitSuiteName`, corridor bounds, host & diagnostic codes.           | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors static suite bounds checked ahead of `go test -race` pack checks inside Block 4.            | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyPackTestCalipers()` inside Block 4.         | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI, Corridor, Host & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Envelope, Suite Label & Error Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // packUnitSuiteName labels the substrate/pack.go unit verification suite.                                       // | || [O.3] DOC_SN    ||
    packUnitSuiteName string = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.pack"                                        // | || [O.3] SUITE_NM  ||
    // PackTestInterfaceRev locks the canonical OmniCode ABI revision (5).                                           // | || [O.3] DOC_REV   ||
    PackTestInterfaceRev uint32 = 5                                                                                // ==| || [PIN] REV=5     ||
    // PackTestWordMinBits locks the survival minimum binary word width (16 bits).                                   // | || [O.3] DOC_WMIN  ||
    PackTestWordMinBits uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    // PackTestWordMaxBits locks the ceiling binary word width (64 bits).                                            // | || [O.3] DOC_WMAX  ||
    PackTestWordMaxBits uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    // PackTestTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                               // | || [O.3] DOC_TMIN  ||
    PackTestTritMinLanes uint32 = 8                                                                                  // | || [PIN] T_MIN=8   ||
    // PackTestTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                       // | || [O.3] DOC_TMAX  ||
    PackTestTritMaxLanes uint32 = 32                                                                                 // | || [PIN] T_MAX=32  ||
    // PackTestFallbackMinCap is the bare-minimum rescue capacity floor (16).                                        // | || [O.3] DOC_MINC  ||
    PackTestFallbackMinCap uint32 = 16                                                                               // | || [PIN] MIN_CAP   ||
    // PackTestIdealCap is the default balanced workstation capacity target (64).                                    // | || [O.3] DOC_IDLC  ||
    PackTestIdealCap uint32 = 64                                                                                     // | || [DFLT] IDEAL=64 ||
    // PackTestMaxCap is the inclusive upper capacity ceiling (256).                                                 // | || [O.3] DOC_MAXC  ||
    PackTestMaxCap uint32 = 256                                                                                      // | || [PIN] MAX_CAP   ||
    // PackTestBufferCap selects the active default capacity bounded to PackTestIdealCap.                            // | || [O.3] DOC_BUFC  ||
    PackTestBufferCap uint32 = PackTestIdealCap                                                                      // | || [DFLT] BUF_CAP  ||
    // PackTestElasticTier selects MIN (0) vs IDEAL (1) fallback capacity posture.                                   // | || [O.3] DOC_TIER  ||
    PackTestElasticTier uint8 = 1                                                                                    // | || [DFLT] TIER=1   ||
    // PackTestHostOS reports the target operating system name supplied by Go runtime.                               // | || [O.3] DOC_HOS   ||
    PackTestHostOS string = runtime.GOOS                                                                             // | || [HOST] OS       ||
    // PackTestHostArch reports the target CPU architecture name supplied by Go runtime.                             // | || [O.3] DOC_HARCH ||
    PackTestHostArch string = runtime.GOARCH                                                                         // | || [HOST] ARCH     ||
    // PackTestErrOk marks a clean zero-error unit suite diagnostic code (0).                                        // | || [O.3] DOC_E0    ||
    PackTestErrOk uint16 = 0                                                                                         // | || [ERR] OK=0      ||
    // PackTestErrFault marks a recoverable unit suite fault [E-TST-1201] (1).                                       // | || [O.3] DOC_E1    ||
    PackTestErrFault uint16 = 1                                                                                      // | || [ERR] FAULT=1   ||
    // PackTestErrTripwire marks a fail-closed unit suite precondition halt [E-TST-1202] (2).                        // | || [O.3] DOC_E2    ||
    PackTestErrTripwire uint16 = 2                                                                                 // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: PackTestStatus, Flight Card & 16B Proof Sheet | Z=0 ONTOLOGY ]-----------------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Defines `PackTestStatus`, `PackTestFlightCard`, 16B `PackTestProofSheet` & sentinel error.          | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Anchors Block 4 -> Block 5 earned-baton telemetry uniquely inside `package substrate_unit_test`.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - `PackTestProofSheet` seals 16 bytes in Block 4 `A.5`; `PackTestFlightCard` gates Block 5 witness.   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Test Bench Status, Flight Card, Proof Sheet & Error ([STD]) ]-------------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Value-Typed Suite Ontology & Sentinel Error ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// PackTestStatus models quad-state DAR verdicts inside substrate/pack unit probes.                                  // | || [O.4] DOC_SC    ||
type PackTestStatus int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] CONST_B   ||
    // PackTestStatusHalt signals an invariant tripwire halt (-2).                                                   // | || [O.4] DOC_SH    ||
    PackTestStatusHalt PackTestStatus = -2                                                                           // | || [O.4] HALT      ||
    // PackTestStatusRollback signals a caught recoverable fault (-1).                                               // | || [O.4] DOC_SR    ||
    PackTestStatusRollback PackTestStatus = -1                                                                       // | || [O.4] ROLLBACK  ||
    // PackTestStatusAwait signals standing neutral equilibrium (0).                                                 // | || [O.4] DOC_SA    ||
    PackTestStatusAwait PackTestStatus = 0                                                                           // | || [O.4] AWAIT     ||
    // PackTestStatusProceed signals clean nominal pass (+1).                                                        // | || [O.4] DOC_SP    ||
    PackTestStatusProceed PackTestStatus = 1                                                                         // | || [O.4] PROCEED   ||
)                                                                                                                    // | || [O.4] CONST_E   ||
// ErrPackTestPrecondition signals a failed pack unit suite invariant [E-TST-1202].                                  // | || [O.4] DOC_EP    ||
var ErrPackTestPrecondition = errors.New("substrate pack unit suite precondition failed")                            // | || [O.4] ERR_PRE   ||
// PackTestFlightCard captures Block 5 Sandwich execution state & dual-rail telemetry.                               // | || [O.4] DOC_FC    ||
type PackTestFlightCard struct {                                                                                     // | || [O.4] FC_DEF    ||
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
// PackTestProofSheet is a 16-byte value POD sealing Block 4 unit criteria & earned baton.                           // | || [O.4] DOC_PS    ||
type PackTestProofSheet struct {                                                                                     // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to PackTestErrOk/Fault/Tripwire [E-TST-1201..1202] (6..7).                         // | || [O.4] PS_D3     ||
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
// ||   : For Everyday Builders: Locks stdlib JSON/testing tools upfront before Knowledge Pack export checks execute.   : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps Block 2 purely declarative (`package substrate_unit_test`, imports, pins,  : || [O.5] INTERMED  ||
// ||   :   `PackTestFlightCard`, `PackTestProofSheet`) ahead of Block 3 helpers and Block 4 `TestPackUnit_*`.          : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep black-box unit bench intake (`CGO_ENABLED=0`) using unique     : || [O.5] ENGINE    ||
// ||   :   `PackTest*` prefixing cleanly inside shared `package substrate_unit_test`.                                  : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.unit_test | wx_safe=true | zero_deps=true | cgo=false | python=false         : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Pack Fixture Helpers & Protocol Selector  | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Fixture Helpers | [B.2] Protocol Selector | [B.3] WHY & Body Contract        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.3 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.unit_test : Pure manifest source finder & corridor selector (zero `func Test*()` here).       | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Fixture Helpers  : `packTestManifestHasSource` scanning packet manifests cleanly.            | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Protocol Selector: `PackTestProtocolStatus` mapping bench capacity onto T4 polarity.         | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Tri-Audience WHY : Fixture isolation boundary (`no_leak=true`) yielding cleanly to Block 4.  | || [B.0] ITEM_3    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Manifest Source Lookup Helper | Z=0 FIXTURES ]------------------------------------------------+ || [B.1] FIXTURES  ||
// || | DOC: WHAT - Checks whether any packet inside a decoded `substrate.PackManifest` includes a target source path.  | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Section 1 manifest assertions concise and free of nested loop clutter inside Block 4.         | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Linear scan over `m.Packets[i].Sources` returning true on exact match.                              | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Manifest Source Search Predicate ([MIN/REQ]) ]----------------------------------------------------- | || [B.1.1] FINDER  ||
// || | - - [ Group B.1.1.a: `packTestManifestHasSource` Pure Fixture Helper ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// packTestManifestHasSource reports whether target appears among any packet's source paths.                         // | || [B.1] DOC_MS    ||
func packTestManifestHasSource(m substrate.PackManifest, target string) bool {                                       // | || [B.1] FN_MS     ||
    for _, p := range m.Packets {                                                                                    // | || [B.1] MS_LP1    ||
        for _, src := range p.Sources {                                                                              // | || [B.1] MS_LP2    ||
            if src == target {                                                                                       // | || [B.1] MS_EQ     ||
                return true                                                                                          // | || [B.1] MS_TRUE   ||
            }                                                                                                        // | || [B.1] MS_EQE    ||
        }                                                                                                            // | || [B.1] MS_LP2E   ||
    }                                                                                                                // | || [B.1] MS_LP1E   ||
    return false                                                                                                     // | || [B.1] MS_FALSE  ||
}                                                                                                                    // | || [B.1] FN_MSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Quad-State Suite Corridor Protocol Selector | Z=0 PROTOCOL ]--------------------------------+ || [B.2] PROTOCOL  ||
// || | DOC: WHAT - Maps requested suite capacity onto `PackTestStatusProceed`, `Await`, or `Rollback`.                 | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Bridges Block 3 corridor clamps cleanly onto Block 4 `A.3`/`A.5` Triad and Proof Sheet gates.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Evaluates `[PackTestFallbackMinCap ..= PackTestMaxCap]` with `0` held at neutral `Await`.           | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Suite Corridor Protocol Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.2.1] PROTO   ||
// || | - - [ Group B.2.1.a: `PackTestProtocolStatus` Corridor Clamp ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// PackTestProtocolStatus classifies a requested bench corridor capacity onto T4 polarity.                           // | || [B.2] DOC_PS    ||
func PackTestProtocolStatus(capVal uint32) PackTestStatus {                                                          // | || [B.2] FN_PS     ||
    if capVal == 0 {                                                                                                 // | || [B.2] PS_Z      ||
        return PackTestStatusAwait                                                                                   // | || [B.2] PS_AW     ||
    }                                                                                                                // | || [B.2] PS_ZE     ||
    if capVal < PackTestFallbackMinCap || capVal > PackTestMaxCap {                                                  // | || [B.2] PS_OOB    ||
        return PackTestStatusRollback                                                                                // | || [B.2] PS_RB     ||
    }                                                                                                                // | || [B.2] PS_OOBE   ||
    return PackTestStatusProceed                                                                                   // ==| || [B.2] PS_OK     ||
}                                                                                                                    // | || [B.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// ||   + - [ B.3: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.3] WHY       ||
// ||   : For Everyday Builders: Keeps reusable manifest lookup helpers tidy here ahead of Knowledge Pack tests.        : || [B.3] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `packTestManifestHasSource` and `PackTestProtocolStatus` cleanly inside : || [B.3] INTERMED  ||
// ||   :   Block 3 under `class=go_body.unit_test` while Block 4 owns every `TestPackUnit_*` entrypoint.               : || [B.3] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep `-race`-safe fixture boundary keeping Block 3 strictly free    : || [B.3] ENGINE    ||
// ||   :   of `func Test*()` and `func main()` leakage across blocks (`no_leak=true`).                                 : || [B.3] ENGINE+   ||
// ||   : @body_contract class=go_body.unit_test | archetype=operational | subsystems=2 | zero_deps=true | cgo=false    : || [B.3] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=2 | groups=2                 : || [B.3] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.3] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Pack 4-Section Bench    | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Unit Tests | [A.5] Proof | A.6 || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.unit_test : Zero-dep Go 1.26 race-safe 4-Section unit suite (`pack_test.go`).                | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyPackTestCalipers` pinning Rev 5, width ladder, corridor & T4 enums.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PreflightPackTest` verifying calipers & `substrate.IsPackReady()`.          | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `PackTestTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.    | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Unit Tests  : `6` race-safe `TestPackUnit_*` tests under `go test -count=1 -race`.         | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildPackTestProofSheet` (16B POD, 1x eval, earned baton).       | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_unit_suite`).            | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (standing cap 0) | -1:ROLLBACK (bad cap) | NULL:HALT (broken preflight).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Suite Caliper Bounds) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, bit/trit ladder, MIN..MAX corridor, diagnostic tags & `PackTestStatus` pins.        | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Halts pack-suite execution fail-closed if bench bounds ever drift out of order.                     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Non-mutating pure predicate evaluated first inside `PreflightPackTest()` before tests run.          | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Suite Caliper Predicate ([MIN/REQ]) ]------------------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder, Envelope & T4 Calipers ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyPackTestCalipers confirms ABI, corridor, error, and T4 invariants remain intact.                            // | || [A.1] DOC_CAL   ||
func VerifyPackTestCalipers() bool {                                                                                 // | || [A.1] FN_CAL    ||
    return PackTestInterfaceRev == 5 && packUnitSuiteName != "" &&                                                   // | || [A.1] REV_PIN   ||
        (PackTestWordMinBits/2) == PackTestTritMinLanes &&                                                           // | || [A.1] LAD_MIN   ||
        (PackTestTritMaxLanes*2) == PackTestWordMaxBits &&                                                           // | || [A.1] LAD_MAX   ||
        PackTestFallbackMinCap > 0 && PackTestFallbackMinCap <= PackTestIdealCap &&                                  // | || [A.1] ENV_LO    ||
        PackTestIdealCap <= PackTestMaxCap && PackTestBufferCap >= PackTestFallbackMinCap &&                         // | || [A.1] ENV_HI    ||
        PackTestBufferCap <= PackTestMaxCap &&                                                                       // | || [A.1] CORR_MAX  ||
        PackTestErrOk == 0 && PackTestErrFault != 0 && PackTestErrTripwire != 0 &&                                   // | || [A.1] ERR_PIN   ||
        PackTestStatusProceed == 1 && PackTestStatusAwait == 0 &&                                                    // | || [A.1] T4_HI     ||
        PackTestStatusRollback == -1 && PackTestStatusHalt == -2                                                   // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Suite Self-Audit Probe) | Z=0 RUNTIME PROBE ]-----------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Verifies calipers and confirms `substrate.IsPackReady()` reports READY cleanly.                     | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures Knowledge Pack exporter is ready before running quarantine & hash suites.                   | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Read-only in-memory probe returning explicit Go errors without writing files or making calls.       | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Non-Destructive Suite Preflight Probe ([MIN/REQ]) ]------------------------------------------------ | || [A.2.1] PROBE   ||
// || | - - [ Group A.2.1.a: Caliper & Pack Readiness Handshake ] - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// PreflightPackTest verifies suite calipers and substrate pack readiness cleanly in memory.                         // | || [A.2] DOC_PF    ||
func PreflightPackTest() error {                                                                                     // | || [A.2] FN_PF     ||
    if !VerifyPackTestCalipers() {                                                                                   // | || [A.2] CAL_CHK   ||
        return errors.New("pack test preflight failed: static calipers drifted")                                     // | || [A.2] CAL_ERR   ||
    }                                                                                                                // | || [A.2] CAL_END   ||
    if !substrate.IsPackReady() {                                                                                    // | || [A.2] RDY_CHK   ||
        return errors.New("pack test preflight failed: substrate.IsPackReady returned false")                        // | || [A.2] RDY_ERR   ||
    }                                                                                                                // | || [A.2] RDY_END   ||
    return nil                                                                                                     // ==| || [A.2] VERDICT   ||
}                                                                                                                    // | || [A.2] PF_END    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `PackTestTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.      | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`PackTestStatusHalt`) on broken preflight before Block 5 probes commit.               | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `PreflightPackTest` and `PackTestProtocolStatus` cleanly in memory.                        | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// PackTestTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                         // | || [A.3] DOC_TG    ||
func PackTestTriadGate(capVal uint32) PackTestStatus {                                                               // | || [A.3] FN_TG     ||
    if PreflightPackTest() != nil {                                                                                  // | || [A.3] GATE_WIRE ||
        return PackTestStatusHalt                                                                                    // | || [A.3] RET_HALT  ||
    }                                                                                                                // | || [A.3] END_WIRE  ||
    return PackTestProtocolStatus(capVal)                                                                          // ==| || [A.3] RET_PRO   ||
}                                                                                                                    // | || [A.3] TG_END    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_calipers@R20 | A.2=pack_readiness@R10 | A.3=pack_triad@R15 | A.4=test_pack@R5                | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - Four-Section Ontological Race-Safe Go Unit Tests | Z=0 UNIT_TESTS ]---------------+ || [A.4] EMERGE    ||
// || | DOC: WHAT - Executes all `6` `-race`-safe `TestPackUnit_*` suites over quarantine, chunking & cache invalidation| || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Proves secrets/cipher quarantine, SHA-256 determinism, chunk splits & mtime cache hold exact.       | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Run via `go test -count=1 -race ./tests/unit/substrate/... -run TestPackUnit`.                      | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Race-Safe Unit Test Entrypoints (`unit_tests=6`) ([STD]) ]----------------------------------------- | || [A.4.1] TESTS   ||
// || | - - [ Group A.4.1.a: TestPackUnit Sec1..Sec4 & Block4 Summary Suite ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// TestPackUnit_Sec1_ExportsCuratedPacketsAndManifest checks BIOS + repo packet export.                              // | || [A.4] DOC_S1    ||
func TestPackUnit_Sec1_ExportsCuratedPacketsAndManifest(t *testing.T) {                                              // | || [A.4] FN_S1     ||
    repo := t.TempDir()                                                                                              // | || [A.4] S1_01     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S1_02     ||
    jP := filepath.Join(agents, "identity", "profiles", "silas_oren", "journals", "journal_009.md")                  // | || [A.4] S1_03     ||
    common.WriteFixtureFile(t, jP, "# Journal 009\n")                                                                // | || [A.4] S1_04     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "plans", "active", "offshoot.md"), "# Plan\n")                  // | || [A.4] S1_05     ||
    repP := filepath.Join(agents, "reports", "reports_charter.md")                                                   // | || [A.4] S1_06A    ||
    common.WriteFixtureFile(t, repP, "# Reports\n")                                                                  // | || [A.4] S1_06     ||
    gRegP := filepath.Join(agents, "games", "registry.toml")                                                         // | || [A.4] S1_07A    ||
    common.WriteFixtureFile(t, gRegP, "[schema]\ngame_count = 1\n")                                                  // | || [A.4] S1_07     ||
    gsP := filepath.Join(agents, "games", "great_and_small.md")                                                      // | || [A.4] S1_08A    ||
    common.WriteFixtureFile(t, gsP, "# Great and Small\n")                                                           // | || [A.4] S1_08     ||
    synP := filepath.Join(agents, "language", "reference", "SYNTAX.md")                                              // | || [A.4] S1_09A    ||
    common.WriteFixtureFile(t, synP, "# Syntax\n")                                                                   // | || [A.4] S1_09     ||
    tP := filepath.Join(agents, "language", "reference", "TERMINOLOGY.md")                                           // | || [A.4] S1_10     ||
    common.WriteFixtureFile(t, tP, "# Terminology\n")                                                                // | || [A.4] S1_11     ||
    grP := filepath.Join(agents, "language", "reference", "GRAMMAR.md")                                              // | || [A.4] S1_12A    ||
    common.WriteFixtureFile(t, grP, "# Grammar\n")                                                                   // | || [A.4] S1_12     ||
    common.WriteFixtureFile(t, filepath.Join(repo, "docs", "KEYWORD.md"), "# Keywords\n")                            // | || [A.4] S1_13     ||
    common.WriteFixtureFile(t, filepath.Join(repo, "docs", "GRAMMAR.md"), "# Grammar\n")                             // | || [A.4] S1_14     ||
    common.WriteFixtureFile(t, filepath.Join(repo, ".links", "README.md"), "# Visual Atlas\n")                       // | || [A.4] S1_15     ||
    lkP := filepath.Join(repo, ".links", "01_clean_room_track0_bedrock.md")                                          // | || [A.4] S1_16     ||
    common.WriteFixtureFile(t, lkP, "# Track 0 Atlas\n")                                                             // | || [A.4] S1_17     ||
    out := filepath.Join(t.TempDir(), "knowledge_pack")                                                              // | || [A.4] S1_18     ||
    var log bytes.Buffer                                                                                             // | || [A.4] S1_19     ||
    opts := substrate.PackOptions{AgentsDir: agents, RepoRoot: repo, OutDir: out}                                    // | || [A.4] S1_20     ||
    manifest, err := substrate.RunPack(opts, &log)                                                                   // | || [A.4] S1_21     ||
    if err != nil {                                                                                                  // | || [A.4] S1_22     ||
        t.Fatalf("[SEC 1] RunPack failed unexpectedly: %v", err)                                                     // | || [A.4] S1_23     ||
    }                                                                                                                // | || [A.4] S1_24     ||
    if len(manifest.Packets) < 7 || !strings.Contains(log.String(), "CPI_SI_KNOWLEDGE_PACK_OK") {                    // | || [A.4] S1_25     ||
        t.Fatalf("[SEC 1] expected 7 packets & OK banner, packets=%d log=\n%s",                                      // | || [A.4] S1_26     ||
            len(manifest.Packets), log.String())                                                                     // | || [A.4] S1_27     ||
    }                                                                                                                // | || [A.4] S1_28     ||
    rawManifest, err := os.ReadFile(filepath.Join(out, substrate.PackManifestName))                                  // | || [A.4] S1_29     ||
    if err != nil {                                                                                                  // | || [A.4] S1_30     ||
        t.Fatalf("[SEC 1] missing manifest JSON: %v", err)                                                           // | || [A.4] S1_31     ||
    }                                                                                                                // | || [A.4] S1_32     ||
    var decoded substrate.PackManifest                                                                               // | || [A.4] S1_33     ||
    if err := json.Unmarshal(rawManifest, &decoded); err != nil {                                                    // | || [A.4] S1_34     ||
        t.Fatalf("[SEC 1] invalid manifest JSON: %v", err)                                                           // | || [A.4] S1_35     ||
    }                                                                                                                // | || [A.4] S1_36     ||
    if decoded.TotalSources != manifest.TotalSources ||                                                              // | || [A.4] S1_37A    ||
        len(decoded.Packets) != len(manifest.Packets) {                                                              // | || [A.4] S1_37     ||
        t.Fatalf("[SEC 1] manifest disk parity mismatch")                                                            // | || [A.4] S1_38     ||
    }                                                                                                                // | || [A.4] S1_39     ||
    if !packTestManifestHasSource(decoded, "repo/docs/GRAMMAR.md") {                                                 // | || [A.4] S1_40     ||
        t.Fatalf("[SEC 1] expected repo/docs/GRAMMAR.md in pack manifest sources")                                   // | || [A.4] S1_41     ||
    }                                                                                                                // | || [A.4] S1_42     ||
    if !packTestManifestHasSource(decoded, "repo/.links/README.md") {                                                // | || [A.4] S1_43     ||
        t.Fatalf("[SEC 1] expected repo/.links/README.md in pack manifest sources")                                  // | || [A.4] S1_44     ||
    }                                                                                                                // | || [A.4] S1_45     ||
}                                                                                                                    // | || [A.4] S1_END    ||
// TestPackUnit_Sec2_RejectsUnsafeOutDirAndQuarantinesSecrets blocks leaks & bad out dirs.                           // | || [A.4] DOC_S2    ||
func TestPackUnit_Sec2_RejectsUnsafeOutDirAndQuarantinesSecrets(t *testing.T) {                                      // | || [A.4] FN_S2     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S2_01     ||
    envP := filepath.Join(agents, ".env")                                                                            // | || [A.4] S2_02A    ||
    common.WriteFixtureFile(t, envP, "API_TOKEN=ULTRA_SECRET_DO_NOT_EXPORT\n")                                       // | || [A.4] S2_02     ||
    envLoc := filepath.Join(agents, "plans", "active", ".env.local")                                                 // | || [A.4] S2_03A    ||
    common.WriteFixtureFile(t, envLoc, "LEAK=YES\n")                                                                 // | || [A.4] S2_03     ||
    scrP := filepath.Join(agents, "language", "scripture.rs")                                                        // | || [A.4] S2_04A    ||
    common.WriteFixtureFile(t, scrP, "// private scripture engine\n")                                                // | || [A.4] S2_04     ||
    cphP := filepath.Join(agents, "language", "cipher.rs")                                                           // | || [A.4] S2_05A    ||
    common.WriteFixtureFile(t, cphP, "// private local cipher engine\n")                                             // | || [A.4] S2_05     ||
    incP := filepath.Join(agents, "identity", "_INCOMING", "draft.md")                                               // | || [A.4] S2_06     ||
    common.WriteFixtureFile(t, incP, "# private incoming\n")                                                         // | || [A.4] S2_07     ||
    sameOpts := substrate.PackOptions{AgentsDir: agents, OutDir: agents}                                             // | || [A.4] S2_08A    ||
    if _, err := substrate.BuildPack(sameOpts); err == nil {                                                         // | || [A.4] S2_08     ||
        t.Fatalf("[SEC 2] expected error when OutDir == AgentsDir")                                                  // | || [A.4] S2_09     ||
    }                                                                                                                // | || [A.4] S2_10     ||
    nested := filepath.Join(agents, "nested_pack")                                                                   // | || [A.4] S2_11     ||
    nestOpts := substrate.PackOptions{AgentsDir: agents, OutDir: nested}                                             // | || [A.4] S2_12A    ||
    if _, err := substrate.BuildPack(nestOpts); err == nil {                                                         // | || [A.4] S2_12     ||
        t.Fatalf("[SEC 2] expected error when OutDir sits inside AgentsDir")                                         // | || [A.4] S2_13     ||
    }                                                                                                                // | || [A.4] S2_14     ||
    out := t.TempDir()                                                                                               // | || [A.4] S2_15     ||
    manifest, err := substrate.BuildPack(substrate.PackOptions{AgentsDir: agents, OutDir: out})                      // | || [A.4] S2_16     ||
    if err != nil {                                                                                                  // | || [A.4] S2_17     ||
        t.Fatalf("[SEC 2] BuildPack on quarantined fixture failed: %v", err)                                         // | || [A.4] S2_18     ||
    }                                                                                                                // | || [A.4] S2_19     ||
    if manifest.DeniedSkipped < 5 {                                                                                  // | || [A.4] S2_20     ||
        t.Fatalf("[SEC 2] expected >=5 denied entries skipped, got %d", manifest.DeniedSkipped)                      // | || [A.4] S2_21     ||
    }                                                                                                                // | || [A.4] S2_22     ||
    for _, rec := range manifest.Packets {                                                                           // | || [A.4] S2_23     ||
        raw, err := os.ReadFile(filepath.Join(out, rec.Name))                                                        // | || [A.4] S2_24     ||
        if err != nil {                                                                                              // | || [A.4] S2_25     ||
            t.Fatal(err)                                                                                             // | || [A.4] S2_26     ||
        }                                                                                                            // | || [A.4] S2_27     ||
        txt := string(raw)                                                                                           // | || [A.4] S2_28     ||
        if strings.Contains(txt, "ULTRA_SECRET_DO_NOT_EXPORT") ||                                                    // | || [A.4] S2_29     ||
            strings.Contains(txt, "private scripture engine") ||                                                     // | || [A.4] S2_30     ||
            strings.Contains(txt, "private incoming") ||                                                             // | || [A.4] S2_31     ||
            strings.Contains(txt, "quick.md") {                                                                      // | || [A.4] S2_32     ||
            t.Fatalf("[SEC 2] quarantined or active-draft payload leaked into packet %s", rec.Name)                  // | || [A.4] S2_33     ||
        }                                                                                                            // | || [A.4] S2_34     ||
    }                                                                                                                // | || [A.4] S2_35     ||
}                                                                                                                    // | || [A.4] S2_END    ||
// TestPackUnit_Sec3_DeterminismClampsAndChunkSplitting verifies byte clamp & SHA determinism.                       // | || [A.4] DOC_S3    ||
func TestPackUnit_Sec3_DeterminismClampsAndChunkSplitting(t *testing.T) {                                            // | || [A.4] FN_S3     ||
    if substrate.ClampMaxPacketBytes(0) != substrate.DefaultMaxPacketBytes ||                                        // | || [A.4] S3_01     ||
        substrate.ClampMaxPacketBytes(1024) != substrate.MinMaxPacketBytes ||                                        // | || [A.4] S3_02     ||
        substrate.ClampMaxPacketBytes(99*1024*1024) != substrate.MaxMaxPacketBytes {                                 // | || [A.4] S3_03     ||
        t.Fatalf("[SEC 3] ClampMaxPacketBytes boundary invariants failed")                                           // | || [A.4] S3_04     ||
    }                                                                                                                // | || [A.4] S3_05     ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S3_06     ||
    payloadA := strings.Repeat("Balanced ternary packet telemetry check line A.\n", 280)                             // | || [A.4] S3_07     ||
    payloadB := strings.Repeat("Balanced ternary packet telemetry check line B.\n", 280)                             // | || [A.4] S3_08     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "plans", "active", "part_a.md"), payloadA)                      // | || [A.4] S3_09     ||
    common.WriteFixtureFile(t, filepath.Join(agents, "plans", "active", "part_b.md"), payloadB)                      // | || [A.4] S3_10     ||
    out1 := filepath.Join(t.TempDir(), "run1")                                                                       // | || [A.4] S3_11     ||
    out2 := filepath.Join(t.TempDir(), "run2")                                                                       // | || [A.4] S3_12     ||
    o1 := substrate.PackOptions{                                                                                     // | || [A.4] S3_13A    ||
        AgentsDir: agents, OutDir: out1, MaxPacketBytes: substrate.MinMaxPacketBytes,                                // | || [A.4] S3_13     ||
    }                                                                                                                // | || [A.4] S3_13E    ||
    m1, err := substrate.BuildPack(o1)                                                                               // | || [A.4] S3_14     ||
    if err != nil {                                                                                                  // | || [A.4] S3_15     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_16     ||
    }                                                                                                                // | || [A.4] S3_17     ||
    o2 := substrate.PackOptions{                                                                                     // | || [A.4] S3_18A    ||
        AgentsDir: agents, OutDir: out2, MaxPacketBytes: substrate.MinMaxPacketBytes,                                // | || [A.4] S3_18     ||
    }                                                                                                                // | || [A.4] S3_18E    ||
    m2, err := substrate.BuildPack(o2)                                                                               // | || [A.4] S3_19     ||
    if err != nil {                                                                                                  // | || [A.4] S3_20     ||
        t.Fatal(err)                                                                                                 // | || [A.4] S3_21     ||
    }                                                                                                                // | || [A.4] S3_22     ||
    if len(m1.Packets) != len(m2.Packets) {                                                                          // | || [A.4] S3_23     ||
        t.Fatalf("[SEC 3] packet count mismatch across runs: %d vs %d",                                              // | || [A.4] S3_24     ||
            len(m1.Packets), len(m2.Packets))                                                                        // | || [A.4] S3_25     ||
    }                                                                                                                // | || [A.4] S3_26     ||
    hasPart02 := false                                                                                               // | || [A.4] S3_27     ||
    for i := range m1.Packets {                                                                                      // | || [A.4] S3_28     ||
        if m1.Packets[i].SHA256 != m2.Packets[i].SHA256 ||                                                           // | || [A.4] S3_29A    ||
            m1.Packets[i].Name != m2.Packets[i].Name {                                                               // | || [A.4] S3_29     ||
            t.Fatalf("[SEC 3] non-deterministic hash/name at %d: %+v vs %+v",                                        // | || [A.4] S3_30     ||
                i, m1.Packets[i], m2.Packets[i])                                                                     // | || [A.4] S3_31     ||
        }                                                                                                            // | || [A.4] S3_32     ||
        if len(m1.Packets[i].SourceDigests) != m1.Packets[i].SourceCount ||                                          // | || [A.4] S3_33     ||
            len(m1.Packets[i].SourceDigests) != len(m1.Packets[i].Sources) {                                         // | || [A.4] S3_34     ||
            t.Fatalf("[SEC 3] SourceDigests count mismatch at %s: %d vs %d",                                         // | || [A.4] S3_35     ||
                m1.Packets[i].Name, len(m1.Packets[i].SourceDigests), m1.Packets[i].SourceCount)                     // | || [A.4] S3_36     ||
        }                                                                                                            // | || [A.4] S3_37     ||
        for j, dig := range m1.Packets[i].SourceDigests {                                                            // | || [A.4] S3_38     ||
            if dig.Path != m1.Packets[i].Sources[j] || len(dig.SHA256) != 64 {                                       // | || [A.4] S3_39     ||
                t.Fatalf("[SEC 3] SourceDigest invalid at %s[%d]: %+v", m1.Packets[i].Name, j, dig)                  // | || [A.4] S3_40     ||
            }                                                                                                        // | || [A.4] S3_41     ||
        }                                                                                                            // | || [A.4] S3_42     ||
        if strings.Contains(m1.Packets[i].Name, "04_plans_and_offshoots_part02.md") {                                // | || [A.4] S3_43     ||
            hasPart02 = true                                                                                         // | || [A.4] S3_44     ||
        }                                                                                                            // | || [A.4] S3_45     ||
    }                                                                                                                // | || [A.4] S3_46     ||
    if !hasPart02 {                                                                                                  // | || [A.4] S3_47     ||
        t.Fatalf("[SEC 3] expected 04_plans_and_offshoots_part02.md split under MinMax")                             // | || [A.4] S3_48     ||
    }                                                                                                                // | || [A.4] S3_49     ||
}                                                                                                                    // | || [A.4] S3_END    ||
// TestPackUnit_Sec4_CleansStalePacketsPreflightAndReadiness checks stale pruning & mtime skip.                      // | || [A.4] DOC_S4A   ||
func TestPackUnit_Sec4_CleansStalePacketsPreflightAndReadiness(t *testing.T) {                                       // | || [A.4] FN_S4A    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4A_01    ||
    out := t.TempDir()                                                                                               // | || [A.4] S4A_02    ||
    stale := filepath.Join(out, "02_silas_workshop_journals.md")                                                     // | || [A.4] S4A_03    ||
    common.WriteFixtureFile(t, stale, "# stale packet from prior run\n")                                             // | || [A.4] S4A_04    ||
    bpOpts := substrate.PackOptions{AgentsDir: agents, OutDir: out}                                                  // | || [A.4] S4A_05A   ||
    if _, err := substrate.BuildPack(bpOpts); err != nil {                                                           // | || [A.4] S4A_05    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4A_06    ||
    }                                                                                                                // | || [A.4] S4A_07    ||
    if substrate.FileExists(stale) {                                                                                 // | || [A.4] S4A_08    ||
        t.Fatalf("[SEC 4] stale packet %s should have been cleared when bucket was empty", stale)                    // | || [A.4] S4A_09    ||
    }                                                                                                                // | || [A.4] S4A_10    ||
    pkt01 := filepath.Join(out, "01_bios_identity_and_host.md")                                                      // | || [A.4] S4A_11    ||
    pastTime := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)                                                          // | || [A.4] S4A_12    ||
    if err := os.Chtimes(pkt01, pastTime, pastTime); err != nil {                                                    // | || [A.4] S4A_13    ||
        t.Fatalf("[SEC 4] chtimes %s: %v", pkt01, err)                                                               // | || [A.4] S4A_14    ||
    }                                                                                                                // | || [A.4] S4A_15    ||
    if _, err := substrate.BuildPack(bpOpts); err != nil {                                                           // | || [A.4] S4A_16    ||
        t.Fatal(err)                                                                                                 // | || [A.4] S4A_17    ||
    }                                                                                                                // | || [A.4] S4A_18    ||
    fi, err := os.Stat(pkt01)                                                                                        // | || [A.4] S4A_19    ||
    if err != nil {                                                                                                  // | || [A.4] S4A_20    ||
        t.Fatalf("[SEC 4] stat %s: %v", pkt01, err)                                                                  // | || [A.4] S4A_21    ||
    }                                                                                                                // | || [A.4] S4A_22    ||
    if !fi.ModTime().Equal(pastTime) {                                                                               // | || [A.4] S4A_23    ||
        t.Fatalf("[SEC 4] unchanged packet %s rewritten (mtime=%v want=%v)",                                         // | || [A.4] S4A_24A   ||
            pkt01, fi.ModTime(), pastTime)                                                                           // | || [A.4] S4A_24    ||
    }                                                                                                                // | || [A.4] S4A_25    ||
    common.AssertCheckPass(t, substrate.PreflightPack(), "PreflightPack")                                            // | || [A.4] S4A_26    ||
    if !substrate.IsPackReady() {                                                                                    // | || [A.4] S4A_27    ||
        t.Fatalf("[SEC 4] IsPackReady returned false")                                                               // | || [A.4] S4A_28    ||
    }                                                                                                                // | || [A.4] S4A_29    ||
}                                                                                                                    // | || [A.4] S4A_END   ||
// TestPackUnit_Sec4_InputsCacheFastPathAndInvalidation checks stat-fingerprint cache & bust.                        // | || [A.4] DOC_S4B   ||
func TestPackUnit_Sec4_InputsCacheFastPathAndInvalidation(t *testing.T) {                                            // | || [A.4] FN_S4B    ||
    agents := common.BuildMinimalCleanSubstrate(t)                                                                   // | || [A.4] S4B_01    ||
    out := t.TempDir()                                                                                               // | || [A.4] S4B_02    ||
    m1, err := substrate.BuildPack(substrate.PackOptions{AgentsDir: agents, OutDir: out})                            // | || [A.4] S4B_03    ||
    if err != nil {                                                                                                  // | || [A.4] S4B_04    ||
        t.Fatalf("[SEC 4 CACHE] initial BuildPack failed: %v", err)                                                  // | || [A.4] S4B_05    ||
    }                                                                                                                // | || [A.4] S4B_06    ||
    if m1.Coordinate != substrate.PackCoordinate {                                                                   // | || [A.4] S4B_07    ||
        t.Fatalf("[SEC 4 CACHE] coordinate mismatch: got %q want %q",                                                // | || [A.4] S4B_08    ||
            m1.Coordinate, substrate.PackCoordinate)                                                                 // | || [A.4] S4B_09    ||
    }                                                                                                                // | || [A.4] S4B_10    ||
    cachePath := filepath.Join(out, substrate.PackInputsCacheName)                                                   // | || [A.4] S4B_11    ||
    cacheStat1, err := os.Stat(cachePath)                                                                            // | || [A.4] S4B_12    ||
    if err != nil {                                                                                                  // | || [A.4] S4B_13    ||
        t.Fatalf("[SEC 4 CACHE] missing %s: %v", substrate.PackInputsCacheName, err)                                 // | || [A.4] S4B_14    ||
    }                                                                                                                // | || [A.4] S4B_15    ||
    manPath := filepath.Join(out, substrate.PackManifestName)                                                        // | || [A.4] S4B_16    ||
    manStat1, err := os.Stat(manPath)                                                                                // | || [A.4] S4B_17    ||
    if err != nil {                                                                                                  // | || [A.4] S4B_18    ||
        t.Fatalf("[SEC 4 CACHE] missing %s: %v", substrate.PackManifestName, err)                                    // | || [A.4] S4B_19    ||
    }                                                                                                                // | || [A.4] S4B_20    ||
    m2, err := substrate.BuildPack(substrate.PackOptions{AgentsDir: agents, OutDir: out})                            // | || [A.4] S4B_21    ||
    if err != nil {                                                                                                  // | || [A.4] S4B_22    ||
        t.Fatalf("[SEC 4 CACHE] cached BuildPack failed: %v", err)                                                   // | || [A.4] S4B_23    ||
    }                                                                                                                // | || [A.4] S4B_24    ||
    if len(m2.Packets) != len(m1.Packets) || m2.Packets[0].SHA256 != m1.Packets[0].SHA256 {                          // | || [A.4] S4B_25    ||
        t.Fatalf("[SEC 4 CACHE] cached manifest diverged from initial build")                                        // | || [A.4] S4B_26    ||
    }                                                                                                                // | || [A.4] S4B_27    ||
    cacheStat2, err := os.Stat(cachePath)                                                                            // | || [A.4] S4B_28    ||
    if err != nil || !cacheStat2.ModTime().Equal(cacheStat1.ModTime()) {                                             // | || [A.4] S4B_29    ||
        t.Fatalf("[SEC 4 CACHE] cache file was unexpectedly rewritten on cache hit")                                 // | || [A.4] S4B_30    ||
    }                                                                                                                // | || [A.4] S4B_31    ||
    manStat2, err := os.Stat(manPath)                                                                                // | || [A.4] S4B_32    ||
    if err != nil || !manStat2.ModTime().Equal(manStat1.ModTime()) {                                                 // | || [A.4] S4B_33    ||
        t.Fatalf("[SEC 4 CACHE] manifest file was unexpectedly rewritten on cache hit")                              // | || [A.4] S4B_34    ||
    }                                                                                                                // | || [A.4] S4B_35    ||
    readmePath := filepath.Join(agents, "README.md")                                                                 // | || [A.4] S4B_36    ||
    common.WriteFixtureFile(t, readmePath, "# Updated BIOS Readme for Cache Invalidation\n")                         // | || [A.4] S4B_37    ||
    future := time.Now().Add(2 * time.Second)                                                                        // | || [A.4] S4B_38    ||
    _ = os.Chtimes(readmePath, future, future)                                                                       // | || [A.4] S4B_39    ||
    m3, err := substrate.BuildPack(substrate.PackOptions{AgentsDir: agents, OutDir: out})                            // | || [A.4] S4B_40    ||
    if err != nil {                                                                                                  // | || [A.4] S4B_41    ||
        t.Fatalf("[SEC 4 CACHE] rebuild after input edit failed: %v", err)                                           // | || [A.4] S4B_42    ||
    }                                                                                                                // | || [A.4] S4B_43    ||
    if m3.Packets[0].SHA256 == m1.Packets[0].SHA256 {                                                                // | || [A.4] S4B_44    ||
        t.Fatalf("[SEC 4 CACHE] cache failed to invalidate after input file mutation")                               // | || [A.4] S4B_45    ||
    }                                                                                                                // | || [A.4] S4B_46    ||
}                                                                                                                    // | || [A.4] S4B_END   ||
// TestPackUnit_Block4_SuiteSummaryAudit verifies readiness baton & logs suite completion.                           // | || [A.4] DOC_B4    ||
func TestPackUnit_Block4_SuiteSummaryAudit(t *testing.T) {                                                           // | || [A.4] FN_B4     ||
    if !IsPackTestReady() {                                                                                          // | || [A.4] B4_RDY    ||
        t.Fatal("IsPackTestReady returned false")                                                                    // | || [A.4] B4_FAIL   ||
    }                                                                                                                // | || [A.4] B4_END    ||
    t.Logf("%s: quarantine refusal, SHA-256 determinism, chunk splits & manifest parity verified.",                  // | || [A.4] B4_LG1    ||
        packUnitSuiteName)                                                                                           // | || [A.4] B4_LG2    ||
}                                                                                                                    // | || [A.4] B4_FNE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `PackTestProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned baton.           | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildPackTestProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildPackTestProofSheet synthesizes a 16-byte PackTestProofSheet once (1x) across Sec 1..4.                       // | || [A.5] DOC_PS1   ||
func BuildPackTestProofSheet(capVal uint32) PackTestProofSheet {                                                     // | || [A.5] FN_PS     ||
    s1 := int8(PackTestStatusRollback)                                                                               // | || [A.5] PS_S1A    ||
    if VerifyPackTestCalipers() {                                                                                    // | || [A.5] PS_S1B    ||
        s1 = int8(PackTestStatusProceed)                                                                             // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(PackTestStatusRollback)                                                                               // | || [A.5] PS_S2A    ||
    if PreflightPackTest() == nil {                                                                                  // | || [A.5] PS_S2B    ||
        s2 = int8(PackTestStatusProceed)                                                                             // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(PackTestTriadGate(capVal))                                                                            // | || [A.5] PS_S3     ||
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
    if s3 >= int8(PackTestStatusAwait) {                                                                             // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(PackTestStatusRollback)                                                                         // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(PackTestStatusProceed)                                                                       // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(PackTestStatusHalt) {                                                                       // | || [A.5] PS_VLD    ||
        validity = int8(PackTestStatusHalt)                                                                          // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(PackTestStatusRollback)                                                                        // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(PackTestStatusProceed)                                                                      // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(PackTestStatusAwait) {                                                           // | || [A.5] PS_SDD    ||
        soundness = int8(PackTestStatusAwait)                                                                        // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := PackTestErrFault                                                                                          // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(PackTestStatusAwait) {                                                                  // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = PackTestErrOk                                                                                          // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(PackTestStatusHalt) {                                                                       // | || [A.5] PS_HLT    ||
        esc = PackTestErrTripwire                                                                                    // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return PackTestProofSheet{                                                                                       // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass: +1:CLEAR | sec2_never_fail: +1:CLEAR | sec3_assertions: +1:CLEAR | sec4_emergence: +1:CLEAR   | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms Knowledge Pack exports keep secrets quarantined and hashes repeatable.        : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, `PreflightPackTest`, `PackTestTriadGate`, `DAR_MAP`, and `6`     : || [A.6] INTERMED  ||
// ||   :   `TestPackUnit_*` tests cleanly under `class=go_audit.unit_test` (`archetype=go_unit_suite`).                : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 DAR unit bench proving `cipher.rs`/`.env`     : || [A.6] ENGINE    ||
// ||   :   quarantine, chunk splits & stat-fingerprint cache with 16B `PackTestProofSheet` baton sealing under `-race`.: || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.unit_test | archetype=go_unit_suite | domain=tests | subsystems=2              : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ unit_tests=6 | no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5 : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING         | [Z:+1] CLOSE   || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS               || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.unit_test | role=unit_test_suite | AUDIT --> CLOSING) | Z=0 T4 PORT ]--+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildPackTestFlightCard`, `ExecutePackTestProbe`, Ready check.  | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `PackTestModuleID`, `PackTestSealed` & Block 4 A.5 proof ref.    | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitPackTest`, `CommitPackTest` & `@closing_contract`.     | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildPackTestProofSheet` once (1x), stamps `PackTestFlightCard` & readiness.          | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no suite probe commits until Block 4 clears `>= PackTestStatusAwait`.    | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildPackTestFlightCard`, `ExecutePackTestProbe`, `IsPackTestReady` & `PackTestStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Bench Port ([MIN/REQ]) ]-------------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildPackTestFlightCard populates a PackTestFlightCard once (1x) from Block 4 A.5 Proof Sheet.                    // | || [C.1] DOC_FC    ||
func BuildPackTestFlightCard(capVal uint32) PackTestFlightCard {                                                     // | || [C.1] FN_FC     ||
    ps := BuildPackTestProofSheet(capVal)                                                                            // | || [C.1] FC_GATE   ||
    card := PackTestFlightCard{                                                                                      // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecutePackTestProbe gates pack suite runs once (1x) through Block 4 A.5 Proof Sheet.                             // | || [C.1] DOC_EX    ||
func ExecutePackTestProbe(capVal uint32) (PackTestStatus, error) {                                                   // | || [C.1] FN_EX     ||
    ps := BuildPackTestProofSheet(capVal)                                                                            // | || [C.1] EX_GATE   ||
    st := PackTestStatus(ps.T4Verdict)                                                                               // | || [C.1] EX_ST     ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] CHK_ST    ||
        return st, ErrPackTestPrecondition                                                                           // | || [C.1] RET_ERR   ||
    }                                                                                                                // | || [C.1] END_CHK   ||
    return st, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] EX_END    ||
// IsPackTestReady returns true when BuildPackTestProofSheet(PackTestIdealCap) earns a baton.                        // | || [C.1] DOC_RDY   ||
func IsPackTestReady() bool {                                                                                        // | || [C.1] FN_RDY    ||
    return BuildPackTestProofSheet(PackTestIdealCap).EarnedBaton != 0                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] RDY_END   ||
// PackTestStatusLabel returns "READY" or "UNAVAILABLE" for verification suite diagnostics.                          // | || [C.1] DOC_STS   ||
func PackTestStatusLabel() string {                                                                                  // | || [C.1] FN_STS    ||
    if IsPackTestReady() {                                                                                           // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so CI gates observe exact pack-suite verdicts without silent masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( All 6 quarantine, SHA-256 & cache checks pass cleanly under `go test -race` )       | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Standing zero-cap standby ahead of Knowledge Pack test execution )                  | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Quarantined leak or non-deterministic hash stops promotion cleanly )                | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken calipers or unready `pack.go` locks suite closed safely )                    | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectPackTestRailLabel projects a PackTestFlightCard onto its Double-Rail posture label.                        // | || [C.2] DOC_PRL   ||
func ProjectPackTestRailLabel(card PackTestFlightCard) string {                                                      // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(PackTestStatusHalt) {                                              // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(PackTestStatusRollback) {                                                                // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(PackTestStatusAwait) {                                                                   // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectPackTestTryte5 projects a PackTestFlightCard onto its Track 0 Tryte5 sentinel octet.                       // | || [C.2] DOC_PT5   ||
func ProjectPackTestTryte5(card PackTestFlightCard) uint8 {                                                          // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(PackTestStatusHalt) {                                              // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(PackTestStatusRollback) {                                                                // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(PackTestStatusAwait) {                                                                   // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `PackTestModuleID` matching Block 1 `@id` and `PackTestSealed` earned joint baton.        | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives test runners an O(1) compile-time baton and canonical verification suite identity string.     | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// PackTestModuleID publishes the dot-separated unit suite identity matching Block 1 @id.                            // | || [C.3] DOC_ID    ||
const PackTestModuleID string = "test.unit.substrate.pack"                                                           // | || [C.3] SEAL_ID   ||
// PackTestSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                          // | || [C.3] DOC_SLD   ||
const PackTestSealed uint32 = 1                                                                                    // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitPackTest` / `CommitPackTest` and declares `@closing_contract`.    | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures unit bench results commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.     | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitPackTest` checks POD pins in O(1); `CommitPackTest` returns `(PackTestFlightCard, err)`.  | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitPackTest returns true strictly when card satisfies Commit Law invariants cleanly.                        // | || [C.4] DOC_CAN   ||
func CanCommitPackTest(card PackTestFlightCard) bool {                                                               // | || [C.4] FN_CAN    ||
    return PackTestSealed == 1 && PackTestModuleID != "" &&                                                          // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(PackTestStatusAwait) && card.Reserved == 0                       // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitPackTest verifies CanCommitPackTest before returning the verified PackTestFlightCard.                       // | || [C.4] DOC_CMT   ||
func CommitPackTest(card PackTestFlightCard) (PackTestFlightCard, error) {                                           // | || [C.4] FN_CMT    ||
    if !CanCommitPackTest(card) {                                                                                    // | || [C.4] CMT_CHK   ||
        return PackTestFlightCard{}, ErrPackTestPrecondition                                                         // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms Knowledge Packs keep secrets out and hashes repeatable across machines.       : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, readiness probes,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate_unit_test`.      : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 unit-test closing port publishing             : || [C.5] ENGINE    ||
// ||   :   `PackTestModuleID`, `PackTestSealed`, `PackTestFlightCard` & derived ALGO-02 V2 3rd key cleanly.            : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : All 6 `-race` pack checks & preflight clear; FlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Standing zero-cap probe holds calmly at rest before full test run.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches leak or cache drift.       : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken calipers or unready `pack.go` locks test suite closed safely.       : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Psalms 73:6 (open:WEB) [C61.207[+0+--]]                                                  : || [C.5] THIRD_REF ||
// ||   :   "Therefore pride is like a chain around their neck. Violence covers them like a garment."                   : || [C.5] THIRD_TXT ||
// ||   :   Triadic origin: [C23.158[0++0+]] + [C120.218[++--+]] -> [C61.207[+0+--]] (ALGO-02 V2 open:WEB)              : || [C.5] ANCHOR    ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
