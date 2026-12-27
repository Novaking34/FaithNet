// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | RUNNING WRITING BENCH SPATIAL TRIAGE   | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/bench.go                                                 | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.bench                                                                 | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 2 - Running Writing Bench Spatial Triage                          | || [M.2] LAYER     ||
// || | @archetype     go_pkg | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_vault_package ] | Option A 143+1 LF = 144 B | Go 1.26                              | || [M.2] ONTOLOGY  ||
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
// || | @role          Zero-Body-Read Spatial Triage & Disposability Audit for `.agents/scratchpads/`                   | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | shallow os.ReadDir stat pass (zero body reads)               | || [M.5] PROFILE   ||
// || | @scale         O(N_bench_files) shallow directory listing across active/, report_outs/, studies/, templates/    | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:2 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, substrate/paths, .agents/scratchpads/ | out: boot, cli, audit               | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Suppresses `.gitkeep` sentinels from active working-note counts cleanly.                      | || [M.6] INVAR 2   ||
// || |                3. Enforces Intentional No-Registry Law (`scratchpads_registry.json` MUST remain absent).        | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv 2 Chronicles 34:11                                                                             : || [Z:-1] KJV (0)  ||
// ||   :   "Even to the artificers and builders gave they it, to buy hewn stone, and timber for couplings, and to      : || [Z:-1] KJV_TXT  ||
// ||   :   floor the houses which the kings of Judah had destroyed." [C49.37[-00-0]]                                   : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web 2 Kings 12:11                                                                                  : || [Z:-1] WEB (+1) ||
// ||   :   "They gave the money that was weighed out into the hands of those who did the work, who had the oversight   : || [Z:-1] WEB_TXT  ||
// ||   :   of the house of Yahweh: and they paid it out to the carpenters and the builders, who worked on the house    : || [Z:-1] WEB_TXT2 ||
// ||   :   of Yahweh," [C40.141[0+-+-]]                                                                                : || [Z:-1] WEB_TXT3 ||
// ||   :   Coordinates: [C49.37[-00-0]] (2 Chronicles 34:11) | [C40.141[0+-+-]] (2 Kings 12:11) dual-witness anchor    : || [Z:-1] ANCHOR   ||
// ||   : @principle     A clean carpenter bench shows active sheets at a glance without heavy registry clutter.        : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:a4de992a0fd88ff4ab0df0ec:c255bedc1ba2edc9dc494012f32161538333cb93371bc328      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Acts like glancing across the workshop table at boot -- see active drafts, staged    : || [M.8] HUMAN     ||
// ||   :     report-outs, and studies at once without burning tokens opening every note prematurely.                   : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Sweeps `.agents/scratchpads/{active,report_outs,studies,bench-templates}` via  : || [M.8] INTERMED  ||
// ||   :     shallow `os.ReadDir` stat calls and checks `scratchpads_registry.json` absence cleanly.                   : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-body-read Layer 2 spatial triage returning `BenchSummary` PODs,  : || [M.8] ENGINE    ||
// ||   :     enforcing Intentional No-Registry Law with Block 4 `PreflightBench` and 16B Proof Sheet readiness.        : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Running Bench Intake & Types      | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-2 running bench triage (`substrate/bench.go`).               | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Strictly Go stdlib (`errors`, `fmt`, `io`, `os`, `filepath`, `sort`).| || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDBench`, width ladder, corridor caps & error codes.   | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `BenchItem`, `BenchSummary`, `BenchFlightCard` & 16B Proof Sheet.    | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Continues `package substrate` for zero-body-read spatial triage of `.agents/scratchpads/`.          | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and declares package scope cleanly inside Block 2 `O.1`.                | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Uses shallow `os.ReadDir` metadata sweeps without reading scratchpad note payloads.                 | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File bench.go performs zero-body-read spatial triage across `.agents/scratchpads/` bays.                          // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib packages for shallow directory listing and sorted output formatting.     | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees O(N) stat triage runs instantaneously without external libraries or payload reads.       | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and dotted remote imports across all bench inspection helpers.                 | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "sort"                                                                                                           // | || [O.2] STD_SORT  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Logical Anchor & Corridor Pins | Z=0 PINS ]----------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDBench`, width ladder, MIN/IDEAL/MAX corridor caps & diagnostic error codes.   | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors immutable module identity and diagnostic coordinates ahead of Block 4 preflight gates.      | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyBenchCalipers()` inside Block 4.            | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: Logical Anchor, ABI & Diagnostic Constants ([MIN/REQ]) ]------------------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Module Anchor, Width Ladder & Diagnostic Pins ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDBench is the logical identifier for substrate/bench.                                                  // | || [O.3] DOC_MID   ||
    ModuleIDBench string = "cog.agent.tools.cpi_si_cli.bench"                                                      // ==| || [PIN] MOD_ID    ||
    // BenchInterfaceRev locks the canonical OmniCode ABI revision (Rev 5).                                          // | || [O.3] DOC_REV   ||
    BenchInterfaceRev uint32 = 5                                                                                   // ==| || [PIN] REV=5     ||
    // BenchWordMinBits locks the survival minimum binary word width (16 bits).                                      // | || [O.3] DOC_WMIN  ||
    BenchWordMinBits uint32 = 16                                                                                     // | || [PIN] W_MIN=16  ||
    // BenchWordMaxBits locks the ceiling binary word width (64 bits).                                               // | || [O.3] DOC_WMAX  ||
    BenchWordMaxBits uint32 = 64                                                                                     // | || [PIN] W_MAX=64  ||
    // BenchTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                                  // | || [O.3] DOC_TMIN  ||
    BenchTritMinLanes uint32 = 8                                                                                     // | || [PIN] T_MIN=8   ||
    // BenchTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                          // | || [O.3] DOC_TMAX  ||
    BenchTritMaxLanes uint32 = 32                                                                                    // | || [PIN] T_MAX=32  ||
    // BenchFallbackMinCap is the bare-minimum rescue capacity floor (16).                                           // | || [O.3] DOC_MINC  ||
    BenchFallbackMinCap uint32 = 16                                                                                  // | || [PIN] MIN_CAP   ||
    // BenchIdealCap is the default balanced workstation capacity target (64).                                       // | || [O.3] DOC_IDLC  ||
    BenchIdealCap uint32 = 64                                                                                        // | || [DFLT] IDEAL=64 ||
    // BenchMaxCap is the inclusive upper capacity ceiling (256).                                                    // | || [O.3] DOC_MAXC  ||
    BenchMaxCap uint32 = 256                                                                                         // | || [PIN] MAX_CAP   ||
    // BenchBufferCap selects the active default capacity bounded to BenchIdealCap.                                  // | || [O.3] DOC_BUFC  ||
    BenchBufferCap uint32 = BenchIdealCap                                                                            // | || [DFLT] BUF_CAP  ||
    // BenchErrOk marks a clean zero-error bench diagnostic code (0).                                                // | || [O.3] DOC_E0    ||
    BenchErrOk uint16 = 0                                                                                            // | || [ERR] OK=0      ||
    // BenchErrFault marks a recoverable bench triage fault [E-SUB-0201] (1).                                        // | || [O.3] DOC_E1    ||
    BenchErrFault uint16 = 1                                                                                         // | || [ERR] FAULT=1   ||
    // BenchErrTripwire marks a fail-closed preflight tripwire halt [E-SUB-0202] (2).                                // | || [O.3] DOC_E2    ||
    BenchErrTripwire uint16 = 2                                                                                    // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: BenchItem, BenchSummary, StatusCode, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]---------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `BenchItem`, `BenchSummary`, `BenchStatusCode`, `BenchFlightCard` & `BenchProofSheet`.     | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Represents workbench inventory cleanly without reading file payloads or violating No-Registry Law.  | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure declarative structs in Block 2; `TotalWorkingNotes` and bay scanners live inside Block 3.      | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Bench Inventory Structs, T4 Status, Flight Card & 16B Proof Sheet ([STD]) ]------------------------ | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Bench Value Types & 16B Proof Sheet ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// BenchItem describes one disposable file sitting inside a scratchpads bay.                                         // | || [O.4] DOC_BI    ||
type BenchItem struct {                                                                                              // | || [O.4] TYPE_BI   ||
    // Name holds the base filename inside the scratchpad bay.                                                       // | || [O.4] BI_D1     ||
    Name string                                                                                                      // | || [POD] BI_NAME   ||
    // SizeBytes holds the stat-reported byte length without reading file contents.                                  // | || [O.4] BI_D2     ||
    SizeBytes int64                                                                                                  // | || [POD] BI_SIZE   ||
}                                                                                                                    // | || [POD] BI_END    ||
// BenchSummary holds the spatial status of `.agents/scratchpads/` across all four bays.                             // | || [O.4] DOC_BS    ||
type BenchSummary struct {                                                                                           // | || [O.4] TYPE_BS   ||
    // HasGuide is true when `scratchpads/bench_guide.md` is present on disk.                                        // | || [O.4] BS_D1     ||
    HasGuide bool                                                                                                    // | || [POD] BS_GUIDE  ||
    // NoRegistryOK is true when `scratchpads_registry.json` remains properly absent.                                // | || [O.4] BS_D2     ||
    NoRegistryOK bool                                                                                                // | || [POD] BS_NOREG  ||
    // Active lists sorted disposable notes under `scratchpads/active/`.                                             // | || [O.4] BS_D3     ||
    Active []BenchItem                                                                                               // | || [POD] BS_ACT    ||
    // ReportOuts lists sorted staged reports under `scratchpads/report_outs/`.                                      // | || [O.4] BS_D4     ||
    ReportOuts []BenchItem                                                                                           // | || [POD] BS_RPT    ||
    // Studies lists sorted study sheets under `scratchpads/studies/`.                                               // | || [O.4] BS_D5     ||
    Studies []BenchItem                                                                                              // | || [POD] BS_STD    ||
    // Templates lists sorted bench templates under `scratchpads/bench-templates/`.                                  // | || [O.4] BS_D6     ||
    Templates []BenchItem                                                                                            // | || [POD] BS_TPL    ||
}                                                                                                                    // | || [POD] BS_END    ||
// BenchStatusCode models Quad-State T4 verdicts for substrate/bench preflight gates.                                // | || [O.4] DOC_SC    ||
type BenchStatusCode int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // BenchStatusHalt (NULL:HALT) indicates broken static caliper invariant fail-closed (-2).                       // | || [O.4] SC_D4     ||
    BenchStatusHalt BenchStatusCode = -2                                                                             // | || [NULL] HALT     ||
    // BenchStatusRollback (-1:ROLLBACK) indicates bench inspection or No-Registry fault (-1).                       // | || [O.4] SC_D3     ||
    BenchStatusRollback BenchStatusCode = -1                                                                         // | || [-1] ROLLBACK   ||
    // BenchStatusAwait (0:AWAIT) indicates clean standby at rest (0).                                               // | || [O.4] SC_D2     ||
    BenchStatusAwait BenchStatusCode = 0                                                                             // | || [0] AWAIT       ||
    // BenchStatusProceed (+1:PROCEED) indicates calipers and bench triage cleared (+1).                             // | || [O.4] SC_D1     ||
    BenchStatusProceed BenchStatusCode = 1                                                                         // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// BenchFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                               // | || [O.4] DOC_FC    ||
type BenchFlightCard struct {                                                                                        // | || [O.4] FC_DEF    ||
    // BatonMask holds non-zero earned baton bit 0x01 when Block 4 Proof Sheet clears.                               // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode holds the diagnostic code (0 clean, 1 fault, 2 tripwire).                                             // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner bench verdict (+1, 0, -1, -2).                                                           // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit alignment symmetry.                                                     // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// BenchProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                            // | || [O.4] DOC_PS    ||
type BenchProofSheet struct {                                                                                        // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to BenchErrOk/Fault/Tripwire [E-SUB-0201..0202] (6..7).                            // | || [O.4] PS_D3     ||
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
// ErrBenchPrecondition signals a rejected bench commit or preflight halt [E-SUB-0201..0202].                        // | || [O.4] DOC_ERR   ||
var ErrBenchPrecondition = errors.New("substrate/bench precondition or proof sheet failed")                          // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Defines lightweight bench summary cards so boot checks stay fast and clean.            : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps `BenchItem`, `BenchSummary`, and `BenchProofSheet` declarative in Block 2  : || [O.5] INTERMED  ||
// ||   :   while moving `TotalWorkingNotes`, `InspectBench`, and `RunBench` cleanly into Block 3.                      : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 spatial triage intake contract aligned 1:1 with        : || [O.5] ENGINE    ||
// ||   :   `go_opening.pkg` ahead of Block 4 No-Registry preflight verification and Block 5 Sandwich Flight Cards.     : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Running Bench Scanners & Printer          | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Scanners | [B.2] Triage Printer | [B.3] Protocol | [B.4] WHY & Contract      || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-body-read scratchpads bay scanners, triage printer & T4 status selector.           | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Shallow Bay Scanners : `TotalWorkingNotes`, `InspectBench`, `listBayItems` (`.gitkeep` cut). | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Triage Printer       : `RunBench` & `printBay` emitting deterministic alphabetical bay views.| || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `BenchProtocolStatus` enforcing Intentional No-Registry Law cleanly.  | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Zero-payload-read Layer-2 bench triage free of test/main leakage.     | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Shallow Bay Directory Scanners | Z=0 SCANNERS ]-----------------------------------------------+ || [B.1] SCANNERS  ||
// || | DOC: WHAT - Counts working notes and sweeps all four `.agents/scratchpads/` bays via shallow `os.ReadDir`.      | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Filters `.gitkeep` sentinels and checks `scratchpads_registry.json` absence without reading bodies. | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - `TotalWorkingNotes`, `InspectBench`, and `listBayItems` tolerate absent subdirs cleanly.            | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Bench Counter & Four-Bay Stat Sweep ([MIN/REQ]) ]-------------------------------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Zero-Payload Scratchpads Inspection ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// TotalWorkingNotes returns the combined count of active and staged report-out drafts in O(1).                      // | || [B.1] DOC_TWN   ||
func (s BenchSummary) TotalWorkingNotes() int {                                                                      // | || [B.1] FN_TWN    ||
    return len(s.Active) + len(s.ReportOuts)                                                                         // | || [B.1] TWN_RET   ||
}                                                                                                                    // | || [B.1] TWN_END   ||
// InspectBench catalogs all four bays under `<agentsDir>/scratchpads/` without reading payloads.                    // | || [B.1] DOC_IB    ||
func InspectBench(agentsDir string) (BenchSummary, error) {                                                          // | || [B.1] FN_IB     ||
    spRoot := filepath.Join(agentsDir, "scratchpads")                                                                // | || [B.1] IB_ROOT   ||
    summary := BenchSummary{                                                                                         // | || [B.1] IB_INIT   ||
        HasGuide:     FileExists(filepath.Join(spRoot, "bench_guide.md")),                                           // | || [B.1] IB_GUIDE  ||
        NoRegistryOK: !FileExists(filepath.Join(spRoot, "scratchpads_registry.json")),                               // | || [B.1] IB_NOREG  ||
    }                                                                                                                // | || [B.1] IB_INITE  ||
    var err error                                                                                                    // | || [B.1] IB_ERR    ||
    if summary.Active, err = listBayItems(filepath.Join(spRoot, "active")); err != nil {                             // | || [B.1] IB_ACT    ||
        return summary, err                                                                                          // | || [B.1] IB_ARET   ||
    }                                                                                                                // | || [B.1] IB_AE     ||
    if summary.ReportOuts, err = listBayItems(filepath.Join(spRoot, "report_outs")); err != nil {                    // | || [B.1] IB_RPT    ||
        return summary, err                                                                                          // | || [B.1] IB_RRET   ||
    }                                                                                                                // | || [B.1] IB_RE     ||
    if summary.Studies, err = listBayItems(filepath.Join(spRoot, "studies")); err != nil {                           // | || [B.1] IB_STD    ||
        return summary, err                                                                                          // | || [B.1] IB_SRET   ||
    }                                                                                                                // | || [B.1] IB_SE     ||
    if summary.Templates, err = listBayItems(filepath.Join(spRoot, "bench-templates")); err != nil {                 // | || [B.1] IB_TPL    ||
        return summary, err                                                                                          // | || [B.1] IB_TRET   ||
    }                                                                                                                // | || [B.1] IB_TE     ||
    return summary, nil                                                                                              // | || [B.1] IB_OK     ||
}                                                                                                                    // | || [B.1] FN_IBE    ||
// listBayItems lists sorted regular files in dir while excluding `.gitkeep` placeholders.                           // | || [B.1] DOC_LBI   ||
func listBayItems(dir string) ([]BenchItem, error) {                                                                 // | || [B.1] FN_LBI    ||
    entries, err := os.ReadDir(dir)                                                                                  // | || [B.1] LBI_RD    ||
    if err != nil {                                                                                                  // | || [B.1] LBI_ERR   ||
        if os.IsNotExist(err) {                                                                                      // | || [B.1] LBI_NOEX  ||
            return nil, nil                                                                                          // | || [B.1] LBI_NRET  ||
        }                                                                                                            // | || [B.1] LBI_NE    ||
        return nil, err                                                                                              // | || [B.1] LBI_ERET  ||
    }                                                                                                                // | || [B.1] LBI_EE    ||
    var items []BenchItem                                                                                            // | || [B.1] LBI_SL    ||
    for _, entry := range entries {                                                                                  // | || [B.1] LBI_LP    ||
        name := entry.Name()                                                                                         // | || [B.1] LBI_NM    ||
        if entry.IsDir() || name == ".gitkeep" {                                                                     // | || [B.1] LBI_SK    ||
            continue                                                                                                 // | || [B.1] LBI_CNT   ||
        }                                                                                                            // | || [B.1] LBI_SKE   ||
        info, err := entry.Info()                                                                                    // | || [B.1] LBI_INF   ||
        if err != nil {                                                                                              // | || [B.1] LBI_IERR  ||
            continue                                                                                                 // | || [B.1] LBI_ICNT  ||
        }                                                                                                            // | || [B.1] LBI_IE    ||
        items = append(items, BenchItem{Name: name, SizeBytes: info.Size()})                                         // | || [B.1] LBI_ADD   ||
    }                                                                                                                // | || [B.1] LBI_LPE   ||
    sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })                                  // | || [B.1] LBI_SRT   ||
    return items, nil                                                                                                // | || [B.1] LBI_RET   ||
}                                                                                                                    // | || [B.1] FN_LBIE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Triage Summary Printer | Z=0 PRINTER ]------------------------------------------------------+ || [B.2] PRINTER   ||
// || | DOC: WHAT - Prints a scannable overview of all four scratchpads bays plus guide and No-Registry flags.          | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Lets operators inspect bench state at boot without wasting tokens reading full draft notes.         | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - `RunBench` validates header writes cleanly before delegating each bay slice to `printBay`.          | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Stream-Safe Bench Bay Renderer ([MIN/REQ]) ]------------------------------------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Alphabetical Bay Output ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// RunBench renders a scannable overview of `.agents/scratchpads/` bays and invariants to w.                         // | || [B.2] DOC_RB    ||
func RunBench(agentsDir string, w io.Writer) error {                                                                 // | || [B.2] FN_RB     ||
    s, err := InspectBench(agentsDir)                                                                                // | || [B.2] RB_INSP   ||
    if err != nil {                                                                                                  // | || [B.2] RB_ERR    ||
        return err                                                                                                   // | || [B.2] RB_ERET   ||
    }                                                                                                                // | || [B.2] RB_EE     ||
    hdr := "=== CPI-SI RUNNING WRITING BENCH (.agents/scratchpads/) ===\n" +                                         // | || [B.2] RB_HDR1   ||
        "bench_guide=%v | no_registry_law=%v\n"                                                                      // | || [B.2] RB_HDR2   ||
    if _, err := fmt.Fprintf(w, hdr, s.HasGuide, s.NoRegistryOK); err != nil {                                       // | || [B.2] RB_PRT    ||
        return err                                                                                                   // | || [B.2] RB_PRET   ||
    }                                                                                                                // | || [B.2] RB_PE     ||
    printBay(w, "active/ (working notes, exempt from Rev-5)", s.Active)                                              // | || [B.2] RB_B1     ||
    printBay(w, "report_outs/ (staged briefings, exempt from Rev-5)", s.ReportOuts)                                  // | || [B.2] RB_B2     ||
    printBay(w, "studies/ (disposable alignment bridges, Rev-5)", s.Studies)                                         // | || [B.2] RB_B3     ||
    printBay(w, "bench-templates/ (fast starter blueprints, Rev-5)", s.Templates)                                    // | || [B.2] RB_B4     ||
    return nil                                                                                                       // | || [B.2] RB_OK     ||
}                                                                                                                    // | || [B.2] FN_RBE    ||
// printBay writes one scratchpads bay heading and sorted file sizes to w cleanly.                                   // | || [B.2] DOC_PB    ||
func printBay(w io.Writer, label string, items []BenchItem) {                                                        // | || [B.2] FN_PB     ||
    _, _ = fmt.Fprintf(w, "\n[%s] count=%d\n", label, len(items))                                                    // | || [B.2] PB_HDR    ||
    if len(items) == 0 {                                                                                             // | || [B.2] PB_EMP    ||
        _, _ = fmt.Fprintln(w, "  (empty bay)")                                                                      // | || [B.2] PB_ELN    ||
        return                                                                                                       // | || [B.2] PB_ERET   ||
    }                                                                                                                // | || [B.2] PB_EE     ||
    for _, it := range items {                                                                                       // | || [B.2] PB_LP     ||
        _, _ = fmt.Fprintf(w, "  - %-48s (%dB)\n", it.Name, it.SizeBytes)                                            // | || [B.2] PB_ROW    ||
    }                                                                                                                // | || [B.2] PB_LPE    ||
}                                                                                                                    // | || [B.2] FN_PBE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Bench Protocol Selector | Z=0 PROTOCOL ]-------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Evaluates an optional `*BenchSummary` into Quad-State `BenchStatusCode` cleanly.                    | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Enforces Intentional No-Registry Law cleanly inside Block 4 `BenchTriadGate` & 16B Proof Sheets.    | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; No-Registry breach yields `-1:ROLLBACK`; healthy guide + law yields `+1`.     | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Bench Health Evaluator ([MIN/REQ]) ]---------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: Summary Record to T4 Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// BenchProtocolStatus projects an optional BenchSummary onto Quad-State BenchStatusCode cleanly.                    // | || [B.3] DOC_PS    ||
func BenchProtocolStatus(s *BenchSummary) BenchStatusCode {                                                          // | || [B.3] FN_PS     ||
    if s == nil {                                                                                                    // | || [B.3] CHK_NIL   ||
        return BenchStatusAwait                                                                                      // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if !s.NoRegistryOK {                                                                                             // | || [B.3] CHK_REG   ||
        return BenchStatusRollback                                                                                   // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_REG   ||
    return BenchStatusProceed                                                                                      // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Lists workbench bays cleanly without hiding notes or leaking `.gitkeep` placeholders.  : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `TotalWorkingNotes`, `InspectBench`, `RunBench`, and `BenchProtocolStatus` : || [B.4] INTERMED  ||
// ||   :   cleanly inside Block 3 under `class=go_body.pkg` with zero file-body reads.                                 : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-mutation Layer-2 spatial triage Y-Space enforcing Intentional      : || [B.4] ENGINE    ||
// ||   :   No-Registry Law ahead of Block 4 preflight gates (`no_leak=true`, zero `func main()`, zero `func Test*()`). : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Bench 4x4 DAR Bench     | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-2 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyBenchCalipers` pinning Rev 5, width ladder, corridor & T4 bounds.     | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `BenchBoundsProbe` & `PreflightBench` verifying `.gitkeep` & No-Registry Law.| || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `BenchTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.       | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/bench_test.go`).     | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildBenchProofSheet` (16B POD, 1x eval, earned baton).          | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil bench) | -1:ROLLBACK (registry leak) | NULL:HALT (pin/tempdir fail).    | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Bench Calipers) | Z=0 CALIBERS ]------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDBench`, bit/trit ladder, corridor bounds & T4 polarity pins.               | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps bench triage bounds consistent ahead of tempdir verification and boot orientation.            | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildBenchProofSheet` without touching disk.                 | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Width Ladder & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifyBenchCalipers returns true iff all immutable Block 2 bench bounds remain consistent.                        // | || [A.1] DOC_CAL   ||
func VerifyBenchCalipers() bool {                                                                                    // | || [A.1] FN_CAL    ||
    return BenchInterfaceRev == 5 && ModuleIDBench != "" &&                                                          // | || [A.1] REV_PIN   ||
        (BenchWordMinBits/2) == BenchTritMinLanes &&                                                                 // | || [A.1] LAD_MIN   ||
        (BenchTritMaxLanes*2) == BenchWordMaxBits &&                                                                 // | || [A.1] LAD_MAX   ||
        BenchFallbackMinCap > 0 && BenchFallbackMinCap <= BenchIdealCap &&                                           // | || [A.1] ENV_LO    ||
        BenchIdealCap <= BenchMaxCap && BenchBufferCap >= BenchFallbackMinCap &&                                     // | || [A.1] ENV_HI    ||
        BenchBufferCap <= BenchMaxCap &&                                                                             // | || [A.1] CORR_MAX  ||
        BenchErrOk == 0 && BenchErrFault != 0 && BenchErrTripwire != 0 &&                                            // | || [A.1] ERR_PIN   ||
        BenchStatusProceed == 1 && BenchStatusAwait == 0 &&                                                          // | || [A.1] T4_HI     ||
        BenchStatusRollback == -1 && BenchStatusHalt == -2                                                         // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir Self-Audit) | Z=0 RUNTIME PROBE ]------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `BenchBoundsProbe` and 4-section `PreflightBench()` inside an auto-cleaned `os.MkdirTemp`.     | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves `.gitkeep` stays filtered and accidental `scratchpads_registry.json` trips `NoRegistryOK`.   | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Touches zero live `.agents/` paths; always cleans temp fixtures via `defer os.RemoveAll`.           | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Nominal Bay Sweep & No-Registry Fault Trap ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// BenchBoundsProbe verifies caller capacity lies inside [BenchFallbackMinCap ..= BenchMaxCap].                      // | || [A.2] DOC_BP    ||
func BenchBoundsProbe(capVal uint32) BenchStatusCode {                                                               // | || [A.2] FN_BP     ||
    if capVal < BenchFallbackMinCap || capVal > BenchMaxCap {                                                        // | || [A.2] BP_CHK    ||
        return BenchStatusRollback                                                                                   // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return BenchStatusProceed                                                                                        // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightBench executes a 4-section pre-flight self-audit for substrate/bench in a clean tempdir.                 // | || [A.2] DOC_PB    ||
// @triggers tests/unit/substrate/bench_test.go                                                                      // | || [A.2] DOC_PB2   ||
func PreflightBench() CheckResult {                                                                                  // | || [A.2] FN_PB     ||
    const check = "bench_preflight_4section"                                                                         // | || [A.2] PB_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-bench-preflight-*")                                                      // | || [A.2] PB_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PB_TERR   ||
        return CheckFail(SeverityFatal, ModuleIDBench, check, err.Error())                                           // | || [A.2] PB_TRET   ||
    }                                                                                                                // | || [A.2] PB_TE     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PB_DEF    ||
    sp := filepath.Join(tempDir, "scratchpads")                                                                      // | || [A.2] PB_SP     ||
    for _, bay := range []string{"active", "report_outs", "studies", "bench-templates"} {                            // | || [A.2] PB_LP     ||
        if err := os.MkdirAll(filepath.Join(sp, bay), 0o755); err != nil {                                           // | || [A.2] PB_MK     ||
            return CheckFail(SeverityFatal, ModuleIDBench, check, err.Error())                                       // | || [A.2] PB_MKF    ||
        }                                                                                                            // | || [A.2] PB_MKE    ||
    }                                                                                                                // | || [A.2] PB_LPE    ||
    _ = os.WriteFile(filepath.Join(sp, "bench_guide.md"), []byte("# Guide\n"), 0o644)                                // | || [A.2] PB_W1     ||
    _ = os.WriteFile(filepath.Join(sp, "active", ".gitkeep"), nil, 0o644)                                            // | || [A.2] PB_W2     ||
    _ = os.WriteFile(filepath.Join(sp, "active", "spike.md"), []byte("note\n"), 0o644)                               // | || [A.2] PB_W3     ||
    s, err := InspectBench(tempDir)                                                                                  // | || [A.2] PB_S1     ||
    if err != nil || !s.HasGuide || !s.NoRegistryOK || len(s.Active) != 1 {                                          // | || [A.2] PB_S1C    ||
        msg := fmt.Sprintf("Sec 1 bench inspect mismatch: %+v err=%v", s, err)                                       // | || [A.2] PB_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDBench, check, msg)                                                // | || [A.2] PB_S1F    ||
    }                                                                                                                // | || [A.2] PB_S1E    ||
    regFile := filepath.Join(sp, "scratchpads_registry.json")                                                        // | || [A.2] PB_S2     ||
    _ = os.WriteFile(regFile, []byte("{}"), 0o644)                                                                   // | || [A.2] PB_S2W    ||
    sBad, _ := InspectBench(tempDir)                                                                                 // | || [A.2] PB_S2I    ||
    if sBad.NoRegistryOK {                                                                                           // | || [A.2] PB_S2C    ||
        return CheckFail(SeverityCritical, ModuleIDBench, check,                                                     // | || [A.2] PB_S2F1   ||
            "Sec 2 failed to detect forbidden scratchpads_registry.json")                                            // | || [A.2] PB_S2F2   ||
    }                                                                                                                // | || [A.2] PB_S2E    ||
    _ = os.Remove(regFile)                                                                                           // | || [A.2] PB_S2R    ||
    if s.TotalWorkingNotes() != 1 || s.Active[0].Name != "spike.md" {                                                // | || [A.2] PB_S3     ||
        return CheckFail(SeverityCritical, ModuleIDBench, check,                                                     // | || [A.2] PB_S3F1   ||
            "Sec 3 .gitkeep containment invariant broken")                                                           // | || [A.2] PB_S3F2   ||
    }                                                                                                                // | || [A.2] PB_S3E    ||
    var out strings.Builder                                                                                          // | || [A.2] PB_S4     ||
    if err := RunBench(tempDir, &out); err != nil || strings.Contains(out.String(), ".gitkeep") {                    // | || [A.2] PB_S4C    ||
        return CheckFail(SeverityCritical, ModuleIDBench, check,                                                     // | || [A.2] PB_S4F1   ||
            "Sec 4 RunBench leaked .gitkeep or errored")                                                             // | || [A.2] PB_S4F2   ||
    }                                                                                                                // | || [A.2] PB_S4E    ||
    return CheckPass(ModuleIDBench, check,                                                                           // | || [A.2] PB_OK1    ||
        "Scratchpads bench triage passed all 4 micro gates (.gitkeep & No-Registry ok).")                          // ==| || [A.2] PB_OK2    ||
}                                                                                                                    // | || [A.2] FN_PBE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `BenchTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.         | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`BenchStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.       | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyBenchCalipers`, `PreflightBench` & `BenchProtocolStatus` cleanly.                   | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// BenchTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                            // | || [A.3] DOC_TG    ||
func BenchTriadGate(s *BenchSummary) BenchStatusCode {                                                               // | || [A.3] FN_TG     ||
    if !VerifyBenchCalipers() || !PreflightBench().IsPass() {                                                        // | || [A.3] TG_WIRE   ||
        return BenchStatusHalt                                                                                       // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return BenchProtocolStatus(s)                                                                                  // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_bench@R10 | A.3=bench_triad_gate@R15 | A.4=bench_test@R5            | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-2 bench triage cleanly to `tests/unit/substrate/bench_test.go` under `-race`.           | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `bench_test.go` Command & Scope ] - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestBench`     | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildBenchFlightCard + IsBenchReady)     | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `BenchProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.       | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildBenchProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.   | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildBenchProofSheet synthesizes a 16-byte BenchProofSheet once (1x) across Sec 1..Sec 4.                         // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= BenchStatusAwait (0).                 // | || [A.5] DOC_PS2   ||
func BuildBenchProofSheet(s *BenchSummary) BenchProofSheet {                                                         // | || [A.5] FN_PS     ||
    s1 := int8(BenchStatusRollback)                                                                                  // | || [A.5] PS_S1A    ||
    if VerifyBenchCalipers() {                                                                                       // | || [A.5] PS_S1B    ||
        s1 = int8(BenchStatusProceed)                                                                                // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(BenchStatusRollback)                                                                                  // | || [A.5] PS_S2A    ||
    if PreflightBench().IsPass() {                                                                                   // | || [A.5] PS_S2B    ||
        s2 = int8(BenchStatusProceed)                                                                                // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(BenchProtocolStatus(s))                                                                               // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(BenchStatusHalt)                                                                                   // | || [A.5] PS_S3HV   ||
    }                                                                                                                // | || [A.5] PS_S3E    ||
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
    if s3 >= int8(BenchStatusAwait) {                                                                                // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(BenchStatusRollback)                                                                            // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(BenchStatusProceed)                                                                          // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(BenchStatusHalt) {                                                                          // | || [A.5] PS_VLD    ||
        validity = int8(BenchStatusHalt)                                                                             // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(BenchStatusRollback)                                                                           // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(BenchStatusProceed)                                                                         // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(BenchStatusAwait) {                                                              // | || [A.5] PS_SDD    ||
        soundness = int8(BenchStatusAwait)                                                                           // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := BenchErrFault                                                                                             // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(BenchStatusAwait) {                                                                     // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = BenchErrOk                                                                                             // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(BenchStatusHalt) {                                                                          // | || [A.5] PS_HLT    ||
        esc = BenchErrTripwire                                                                                       // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return BenchProofSheet{                                                                                          // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Proves disposable bench sheets show cleanly while `.gitkeep` stays hidden.             : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, tempdir `PreflightBench`, `BenchTriadGate`, `DAR_MAP`, and 16B   : || [A.6] INTERMED  ||
// ||   :   `BuildBenchProofSheet` cleanly under `class=go_audit.pkg` (`archetype=go_pkg_qa`).                          : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-mutation Layer-2 Go 1.26 DAR airlock enforcing Intentional         : || [A.6] ENGINE    ||
// ||   :   No-Registry Law and 1x earned baton release ahead of Block 5 Sandwich Flight Card execution.                : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.pkg | archetype=go_pkg_qa | domain=substrate | subsystems=3                    : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=5 | groups=5                : || [A.6] CONTR_5   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [Z:+1] PLAY->PROJECT->RECORD->COMMIT->WITNESS | AUDIT --> CLOSING         | [Z:+1] CLOSE   || [Z:+1] CLOSING  ||
// || Level 2 Rooms: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS               || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: CLOSING INDEX (class=go_closing.pkg | role=library_package | AUDIT --> CLOSING) | Z=0 T4 PORT ]--------+ || [C.0] INDEX     ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildBenchFlightCard`, `ExecuteBenchProcedure`, `IsBenchReady`. | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `BenchModuleID`, `BenchSealed` & Block 4 A.5 proof ref.          | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitBench`, `CommitBench` & `@closing_contract`.           | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildBenchProofSheet` once (1x), stamps `BenchFlightCard` & exposes readiness probes. | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no bench triage commits until Block 4 clears `>= BenchStatusAwait`.      | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildBenchFlightCard`, `ExecuteBenchProcedure`, `IsBenchReady` & `BenchStatusLabel`.               | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildBenchFlightCard populates a BenchFlightCard once (1x) from Block 4 A.5 BuildBenchProofSheet.                 // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running PreflightBench.                        // | || [C.1] DOC_FC2   ||
func BuildBenchFlightCard(s *BenchSummary) BenchFlightCard {                                                         // | || [C.1] FN_FC     ||
    ps := BuildBenchProofSheet(s)                                                                                    // | || [C.1] FC_GATE   ||
    card := BenchFlightCard{                                                                                         // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteBenchProcedure gates BenchSummary validation once (1x) through Block 4 A.5 Proof Sheet.                    // | || [C.1] DOC_EX    ||
// Returns verified BenchSummary on earned baton or ErrBenchPrecondition [E-SUB-0201..0202].                         // | || [C.1] DOC_EX2   ||
func ExecuteBenchProcedure(s *BenchSummary) (BenchSummary, error) {                                                  // | || [C.1] FN_EX     ||
    ps := BuildBenchProofSheet(s)                                                                                    // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return BenchSummary{}, ErrBenchPrecondition                                                                  // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if s == nil {                                                                                                    // | || [C.1] NIL_CHK   ||
        return BenchSummary{}, nil                                                                                   // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *s, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsBenchReady reports whether substrate/bench passes its 4-section Proof Sheet (1x).                               // | || [C.1] DOC_RDY   ||
func IsBenchReady() bool {                                                                                           // | || [C.1] FN_RDY    ||
    return BuildBenchProofSheet(nil).EarnedBaton != 0                                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// BenchStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                            // | || [C.1] DOC_STS   ||
func BenchStatusLabel() string {                                                                                     // | || [C.1] FN_STS    ||
    if IsBenchReady() {                                                                                              // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so callers observe exact exit states without silent fallback masking.     | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( Verified scratchpads triage: active/report_outs/studies scanned cleanly )           | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil summary standby holds calmly at rest under Intentional No-Registry Law )        | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Missing scratchpads directory or invalid bay ceiling caught without panic )         | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken bench caliper or tempdir preflight failure locks Layer-2 closed )            | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectBenchRailLabel projects a BenchFlightCard onto its Double-Rail posture label string.                       // | || [C.2] DOC_PRL   ||
// Maps MacroCPI <= 0 or MicroSI <= -2 -> "TRIP:HALT" [E-SUB-0202], -1 -> "THROW:ROLLBACK" [0201].                   // | || [C.2] DOC_PRL2  ||
func ProjectBenchRailLabel(card BenchFlightCard) string {                                                            // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BenchStatusHalt) {                                                 // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(BenchStatusRollback) {                                                                   // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(BenchStatusAwait) {                                                                      // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectBenchTryte5 projects a BenchFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                  // | || [C.2] DOC_PT5   ||
func ProjectBenchTryte5(card BenchFlightCard) uint8 {                                                                // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BenchStatusHalt) {                                                 // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(BenchStatusRollback) {                                                                   // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(BenchStatusAwait) {                                                                      // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `BenchModuleID` matching Block 1 `@id` and `BenchSealed` earned joint baton constant.     | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// BenchModuleID publishes the dot-separated module identity matching Block 1 @id.                                   // | || [C.3] DOC_ID    ||
const BenchModuleID string = "cog.agent.tools.cpi_si_cli.bench"                                                      // | || [C.3] SEAL_ID   ||
// BenchSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                             // | || [C.3] DOC_SLD   ||
const BenchSealed uint32 = 1                                                                                       // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitBench` / `CommitBench` and declares `@closing_contract`.          | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures bench summaries commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.        | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitBench` checks POD pins in O(1); `CommitBench` returns `(BenchFlightCard, error)`.         | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitBench returns true strictly when card satisfies Commit Law invariants cleanly.                           // | || [C.4] DOC_CAN   ||
// Requires BenchSealed == 1, BatonMask != 0, DarCode == 0, MacroCPI > 0 & MicroSI >= 0.                             // | || [C.4] DOC_CAN2  ||
func CanCommitBench(card BenchFlightCard) bool {                                                                     // | || [C.4] FN_CAN    ||
    return BenchSealed == 1 && BenchModuleID != "" &&                                                                // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(BenchStatusAwait) && card.Reserved == 0                          // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitBench verifies CanCommitBench before returning the verified BenchFlightCard cleanly.                        // | || [C.4] DOC_CMT   ||
// Returns ErrBenchPrecondition [E-SUB-0201..0202] whenever Commit Law refuses downstream commit.                    // | || [C.4] DOC_CMT2  ||
func CommitBench(card BenchFlightCard) (BenchFlightCard, error) {                                                    // | || [C.4] FN_CMT    ||
    if !CanCommitBench(card) {                                                                                       // | || [C.4] CMT_CHK   ||
        return BenchFlightCard{}, ErrBenchPrecondition                                                               // | || [C.4] CMT_ERR   ||
    }                                                                                                                // | || [C.4] CMT_END   ||
    return card, nil                                                                                               // ==| || [C.4] CMT_OK    ||
}                                                                                                                    // | || [C.4] FN_CMTE   ||
// || | Commit Law: Commits ONLY on pass_on (+1:PROCEED) or rest (0:AWAIT); refuses -1/NULL back to Block 1 ruler.      | || [C.4] CMT_LAW   ||
// || | @closing_contract class=go_closing.pkg | archetype=go_closing_port | role=library_package                       | || [C.4] CONTRACT  ||
// || | @closing_contract+ lifecycle=pkg_exec | flight_card=true | readiness_probe=true | module_id=true                | || [C.4] CONTRACT+ ||
// || | @closing_contract+ t4_state=+1:PROCEED | t4_positions=4 | double_rail=true | triple_rail=true                   | || [C.4] CONTR_3   ||
// || | @closing_contract+ proof_bound=true | commit_mode=pass_on | witness_states=4 | third_key=true                   | || [C.4] CONTR_4   ||
// || | @closing_contract+ zero_deps=true | cgo=false | no_leak=true | audience=tri | schema_tier=standard              | || [C.4] CONTR_5   ||
// || | @closing_contract+ subsections=4 | groups=4                                                                     | || [C.4] CONTR_6   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.4] END       ||
// ||   + - [ C.5: [WITNESS] Tri-Audience WHY, 4 Witness Statements & 3rd Key | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [C.5] WITNESS   ||
// ||   : For Everyday Builders: Confirms disposable bench triage is verified and safe to run without extra clutter.    : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsBenchReady()`,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-2 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `BenchModuleID`, `BenchSealed`, `BenchFlightCard` & derived ALGO-02 V2 3rd key cleanly.                     : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; BenchFlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil summary standby holds calmly at rest under No-Registry Law.            : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches absent scratchpads.        : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken bench caliper or failed PreflightBench locks Layer-2 closed.        : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Psalms 119:121 (open:WEB) [C65.228[++00-]]                                               : || [C.5] THIRD_REF ||
// ||   :   "I have done what is just and righteous. Don't leave me to my oppressors."                                  : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
