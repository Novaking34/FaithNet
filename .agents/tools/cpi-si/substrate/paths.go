// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | PORTABLE .AGENTS/ ROOT RESOLVER        | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/paths.go                                                 | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.paths                                                                 | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 1 - Multi-Mirror .agents/ Root Resolution & Drift Checks          | || [M.2] LAYER     ||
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
// || | @role          Resolve Active .agents/ Substrate Across Any 6-Mirror Mount & Detect Runtime Skill Drift         | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | read-only os/filepath/sha256 discovery                       | || [M.5] PROFILE   ||
// || | @scale         O(depth) parent directory walk + O(N_skills) SHA-256 drift verification                          | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:1 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types | out: all Layer 2..3 substrate cogs (boot, audit, skills, host, airlock)    | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Distinguishes genuine `.agents/` BIOS mounts from ordinary repo root `README.md` directories. | || [M.6] INVAR 2   ||
// || |                3. Strictly read-only inspection; never mutates directories or runtime skill mirrors.            | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Proverbs 3:6                                                                                   : || [Z:-1] KJV (0)  ||
// ||   :   "In all thy ways acknowledge him, and he shall direct thy paths." [C67.180[+-+--]]                          : || [Z:-1] KJV_TXT  ||
// ||   : @scripture_web Hebrews 12:13                                                                                  : || [Z:-1] WEB (+1) ||
// ||   :   "and make straight paths for your feet, so that which is lame may not be dislocated, but rather be healed." : || [Z:-1] WEB_TXT  ||
// ||   :   [C124.93[0-00-]]                                                                                            : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C67.180[+-+--]] (Proverbs 3:6) | [C124.93[0-00-]] (Hebrews 12:13) dual-witness anchor         : || [Z:-1] ANCHOR   ||
// ||   : @principle     Straight path resolution finds the true BIOS mount from any working folder without false hits. : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:d18c3ba0a8fa0435c3af9f60:c1ce8decb27cecedeeb5bf1c3ded46b53c56a04d45df55da      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Lets you run `cpi-si` from any folder inside OmniCode, FaithNet, Tenebris-and-Lux,   : || [M.8] HUMAN     ||
// ||   :     or `~/.gemini/` without typing the full `.agents` path manually every time.                               : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Implements deterministic precedence (`--agents` -> `CPI_SI_AGENTS_DIR` ->      : || [M.8] INTERMED  ||
// ||   :     staged `omnicode/.agents/` -> parent walk -> `~/.gemini/.agents`) plus runtime skill SHA-256 drift checks.: || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Read-only Layer 1 path resolver verifying BIOS signatures (`README.md`: || [M.8] ENGINE    ||
// ||   :     + `host/`|`skills/`|`identity/`) with parked `![.agents]` handling and 16B Proof Sheet readiness.         : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Layer-1 Path Resolver Intake      | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-1 `.agents/` root resolver (`substrate/paths.go`).           | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Strictly Go stdlib (`crypto/sha256`, `os`, `filepath`, `sort`).      | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Sentinels    : `EnvAgentsDir`, `StagedAgentsChild`, `ParkedAgentsMarker`, `ModuleID`| || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `AgentsResolution`, `RuntimeSkillDrift`, `PathsFlightCard` & 16B POD.| || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Continues `package substrate` for Layer-1 portable `.agents/` discovery and skill drift checks.     | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and declares package scope cleanly inside Block 2 `O.1`.                | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Shares Layer-0 `CheckResult` receipts with zero external module dependencies.                       | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File paths.go resolves active `.agents/` BIOS mounts and checks read-only runtime skill drift.                    // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib packages for path walks, stat checks & SHA-256 skill drift hashing.      | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures cross-OS `.agents/` discovery works identically on Linux, macOS, and Windows offline.       | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external path libraries across all discovery helpers.                      | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "crypto/sha256"                                                                                                  // | || [O.2] STD_SHA   ||
    "encoding/hex"                                                                                                   // | || [O.2] STD_HEX   ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "sort"                                                                                                           // | || [O.2] STD_SORT  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Sentinels, Logical Anchor & Corridor Pins | Z=0 PINS ]-----------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks env keys, parked-root sentinels, runtime skills default, Rev 5, width ladder & error pins.    | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Keeps root-resolution precedence consistent across all six `.agents/` mounts and tests.             | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified statically by `VerifyPathsCalipers()` inside Block 4.                   | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: Environment Keys, Sentinels, ABI & Diagnostic Constants ([MIN/REQ]) ]------------------------------ | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Discovery Sentinels, Revision & Error Pins ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // EnvAgentsDir overrides automatic parent-walk .agents/ discovery.                                              // | || [O.3] DOC_ENV   ||
    EnvAgentsDir string = "CPI_SI_AGENTS_DIR"                                                                      // ==| || [PIN] ENV_DIR   ||
    // StagedAgentsChild names the clean-room child directory inspected beside parked ![.agents].                    // | || [O.3] DOC_STG   ||
    StagedAgentsChild string = "omnicode"                                                                            // | || [PIN] STG_DIR   ||
    // ParkedAgentsMarker names the parked legacy directory sentinel at repo root.                                   // | || [O.3] DOC_PRK   ||
    ParkedAgentsMarker string = "![.agents]"                                                                         // | || [PIN] PRK_MRK   ||
    // DefaultRuntimeSkillsDir locates the active user skill mirror on disk.                                         // | || [O.3] DOC_RTS   ||
    DefaultRuntimeSkillsDir string = "~/.gemini/config/skills"                                                       // | || [DFLT] RT_SKL   ||
    // ModuleIDPaths is the logical identifier for substrate/paths.                                                  // | || [O.3] DOC_MID   ||
    ModuleIDPaths string = "cog.agent.tools.cpi_si_cli.paths"                                                      // ==| || [PIN] MOD_ID    ||
    // PathsInterfaceRev locks the canonical OmniCode ABI revision (Rev 5).                                          // | || [O.3] DOC_REV   ||
    PathsInterfaceRev uint32 = 5                                                                                   // ==| || [PIN] REV=5     ||
    // PathsWordMinBits locks the survival minimum binary word width (16 bits).                                      // | || [O.3] DOC_WMIN  ||
    PathsWordMinBits uint32 = 16                                                                                     // | || [PIN] W_MIN=16  ||
    // PathsWordMaxBits locks the ceiling binary word width (64 bits).                                               // | || [O.3] DOC_WMAX  ||
    PathsWordMaxBits uint32 = 64                                                                                     // | || [PIN] W_MAX=64  ||
    // PathsTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                                  // | || [O.3] DOC_TMIN  ||
    PathsTritMinLanes uint32 = 8                                                                                     // | || [PIN] T_MIN=8   ||
    // PathsTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                          // | || [O.3] DOC_TMAX  ||
    PathsTritMaxLanes uint32 = 32                                                                                    // | || [PIN] T_MAX=32  ||
    // PathsFallbackMinCap is the bare-minimum rescue capacity floor (16).                                           // | || [O.3] DOC_MINC  ||
    PathsFallbackMinCap uint32 = 16                                                                                  // | || [PIN] MIN_CAP   ||
    // PathsIdealCap is the default balanced workstation capacity target (64).                                       // | || [O.3] DOC_IDLC  ||
    PathsIdealCap uint32 = 64                                                                                        // | || [DFLT] IDEAL=64 ||
    // PathsMaxCap is the inclusive upper capacity ceiling (256).                                                    // | || [O.3] DOC_MAXC  ||
    PathsMaxCap uint32 = 256                                                                                         // | || [PIN] MAX_CAP   ||
    // PathsBufferCap selects the active default capacity bounded to PathsIdealCap.                                  // | || [O.3] DOC_BUFC  ||
    PathsBufferCap uint32 = PathsIdealCap                                                                            // | || [DFLT] BUF_CAP  ||
    // PathsErrOk marks a clean zero-error path diagnostic code (0).                                                 // | || [O.3] DOC_E0    ||
    PathsErrOk uint16 = 0                                                                                            // | || [ERR] OK=0      ||
    // PathsErrFault marks a recoverable path discovery fault [E-SUB-0101] (1).                                      // | || [O.3] DOC_E1    ||
    PathsErrFault uint16 = 1                                                                                         // | || [ERR] FAULT=1   ||
    // PathsErrTripwire marks a fail-closed preflight tripwire halt [E-SUB-0102] (2).                                // | || [O.3] DOC_E2    ||
    PathsErrTripwire uint16 = 2                                                                                    // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: AgentsResolution, RuntimeSkillDrift, StatusCode, FlightCard & 16B Proof | Z=0 ONTOLOGY ]---------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `AgentsResolution`, `RuntimeSkillDrift`, `PathsStatusCode`, `PathsFlightCard` & 16B Proof. | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps boot telemetry honest about live vs staged mounts and runtime skill drift without mutations.  | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure declarative structs in Block 2; filesystem predicates & walks live cleanly inside Block 3.     | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Resolution Records, T4 Status, Flight Card & 16B Proof Sheet ([STD]) ]----------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Discovery Value Types & 16B Proof Sheet ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// AgentsResolution records both the resolved `.agents/` path and its discovery mode cleanly.                        // | || [O.4] DOC_AR    ||
type AgentsResolution struct {                                                                                       // | || [O.4] TYPE_AR   ||
    // Path holds the resolved absolute `.agents/` root directory path.                                              // | || [O.4] AR_D1     ||
    Path string                                                                                                      // | || [POD] AR_PATH   ||
    // Mode records how the mount was discovered (explicit, env, staged, parent-walk, home).                         // | || [O.4] AR_D2     ||
    Mode string                                                                                                      // | || [POD] AR_MODE   ||
    // ParkedRoot is true when the repo root holds a parked legacy `![.agents]` directory.                           // | || [O.4] AR_D3     ||
    ParkedRoot bool                                                                                                  // | || [POD] AR_PARK   ||
}                                                                                                                    // | || [POD] AR_END    ||
// RuntimeSkillDrift captures read-only SHA-256 parity between workspace and runtime skill mirrors.                  // | || [O.4] DOC_RSD   ||
type RuntimeSkillDrift struct {                                                                                      // | || [O.4] TYPE_RSD  ||
    // RuntimeDir holds the expanded user runtime skills directory path.                                             // | || [O.4] RSD_D1    ||
    RuntimeDir string                                                                                                // | || [POD] RSD_DIR   ||
    // RuntimeExists is true when the runtime skills directory is present on disk.                                   // | || [O.4] RSD_D2    ||
    RuntimeExists bool                                                                                               // | || [POD] RSD_EX    ||
    // Checked counts how many workspace SKILL.md files were compared.                                               // | || [O.4] RSD_D3    ||
    Checked int                                                                                                      // | || [POD] RSD_CHK   ||
    // DriftedSkills lists sorted skill names whose SHA-256 differs in the runtime mirror.                           // | || [O.4] RSD_D4    ||
    DriftedSkills []string                                                                                           // | || [POD] RSD_DRF   ||
    // MissingSkills lists sorted skill names absent from the runtime mirror.                                        // | || [O.4] RSD_D5    ||
    MissingSkills []string                                                                                           // | || [POD] RSD_MIS   ||
}                                                                                                                    // | || [POD] RSD_END   ||
// PathsStatusCode models Quad-State T4 verdicts for substrate/paths preflight gates.                                // | || [O.4] DOC_SC    ||
type PathsStatusCode int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // PathsStatusHalt (NULL:HALT) indicates broken static caliper invariant fail-closed (-2).                       // | || [O.4] SC_D4     ||
    PathsStatusHalt PathsStatusCode = -2                                                                             // | || [NULL] HALT     ||
    // PathsStatusRollback (-1:ROLLBACK) indicates invalid root or discovery fault caught (-1).                      // | || [O.4] SC_D3     ||
    PathsStatusRollback PathsStatusCode = -1                                                                         // | || [-1] ROLLBACK   ||
    // PathsStatusAwait (0:AWAIT) indicates clean standby at rest (0).                                               // | || [O.4] SC_D2     ||
    PathsStatusAwait PathsStatusCode = 0                                                                             // | || [0] AWAIT       ||
    // PathsStatusProceed (+1:PROCEED) indicates calipers and path resolution cleared (+1).                          // | || [O.4] SC_D1     ||
    PathsStatusProceed PathsStatusCode = 1                                                                         // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// PathsFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                               // | || [O.4] DOC_FC    ||
type PathsFlightCard struct {                                                                                        // | || [O.4] FC_DEF    ||
    // BatonMask holds non-zero earned baton bit 0x01 when Block 4 Proof Sheet clears.                               // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode holds the diagnostic code (0 clean, 1 fault, 2 tripwire).                                             // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner paths verdict (+1, 0, -1, -2).                                                           // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit alignment symmetry.                                                     // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// PathsProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                            // | || [O.4] DOC_PS    ||
type PathsProofSheet struct {                                                                                        // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to PathsErrOk/Fault/Tripwire [E-SUB-0101..0102] (6..7).                            // | || [O.4] PS_D3     ||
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
// ErrPathsPrecondition signals a rejected paths commit or preflight halt [E-SUB-0101..0102].                        // | || [O.4] DOC_ERR   ||
var ErrPathsPrecondition = errors.New("substrate/paths precondition or proof sheet failed")                          // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Locks the search rules that find your `.agents/` Cognitive BIOS from any folder.       : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `EnvAgentsDir`, `AgentsResolution`, `RuntimeSkillDrift`, and 16B        : || [O.5] INTERMED  ||
// ||   :   `PathsProofSheet` declaratively in Block 2 while moving filesystem predicates and walks into Block 3.       : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-1 intake contract aligned 1:1 with `go_opening.pkg`      : || [O.5] ENGINE    ||
// ||   :   for strictly read-only multi-mirror resolution and SHA-256 skill drift telemetry.                           : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | .AGENTS/ Root Discovery & Skill Drift     | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Predicates/Walk | [B.2] Drift/Home | [B.3] Protocol | [B.4] WHY & Contract   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Strictly read-only `.agents/` discovery, parked-root walk & SHA-256 skill drift check.  | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   FS Predicates & Walk : `FileExists`, `DirExists`, `IsAgentsRoot`, `ResolveAgents*`.          | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Skill Drift & Home   : `CheckRuntimeSkillsDrift`, `sha256FileHex` & `ExpandHome`.            | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `PathsProtocolStatus` evaluating `*AgentsResolution` cleanly to T4.   | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Zero-mutation Layer-1 path resolver free of test/main leakage.        | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Filesystem Predicates & .agents/ Root Resolution Precedence | Z=0 DISCOVERY ]-----------------+ || [B.1] DISCOVER  ||
// || | DOC: WHAT - Checks regular files/dirs, validates BIOS root signatures & walks explicit/env/staged/parent roots. | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Prevents ordinary repository root `README.md` directories from impersonating a `.agents/` mount.    | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Evaluates explicit -> `CPI_SI_AGENTS_DIR` -> upward walk (direct, staged `omnicode`, parked child). | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Stat Predicates & Deterministic Root Precedence Chain ([MIN/REQ]) ]-------------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Read-Only Stat Checks & Multi-Mirror Walk ] - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// FileExists reports whether path exists on disk and is a regular file (read-only os.Stat).                         // | || [B.1] DOC_FE    ||
func FileExists(path string) bool {                                                                                  // | || [B.1] FN_FE     ||
    st, err := os.Stat(path)                                                                                         // | || [B.1] FE_STAT   ||
    return err == nil && !st.IsDir()                                                                                 // | || [B.1] FE_RET    ||
}                                                                                                                    // | || [B.1] FE_END    ||
// DirExists reports whether path exists on disk and is a directory (read-only os.Stat).                             // | || [B.1] DOC_DE    ||
func DirExists(path string) bool {                                                                                   // | || [B.1] FN_DE     ||
    st, err := os.Stat(path)                                                                                         // | || [B.1] DE_STAT   ||
    return err == nil && st.IsDir()                                                                                  // | || [B.1] DE_RET    ||
}                                                                                                                    // | || [B.1] DE_END    ||
// IsAgentsRoot reports whether dir satisfies the structural `.agents/` BIOS marker signature.                       // | || [B.1] DOC_IAR   ||
func IsAgentsRoot(dir string) bool {                                                                                 // | || [B.1] FN_IAR    ||
    if !FileExists(filepath.Join(dir, "README.md")) {                                                                // | || [B.1] IAR_RM    ||
        return false                                                                                                 // | || [B.1] IAR_NO    ||
    }                                                                                                                // | || [B.1] IAR_RME   ||
    return DirExists(filepath.Join(dir, "host")) ||                                                                  // | || [B.1] IAR_H     ||
        DirExists(filepath.Join(dir, "skills")) ||                                                                   // | || [B.1] IAR_S     ||
        DirExists(filepath.Join(dir, "identity"))                                                                    // | || [B.1] IAR_I     ||
}                                                                                                                    // | || [B.1] IAR_END   ||
// ResolveAgentsDir finds the portable `.agents/` root directory cleanly across 6 mirror mounts.                     // | || [B.1] DOC_RAD   ||
func ResolveAgentsDir(explicit string) (string, error) {                                                             // | || [B.1] FN_RAD    ||
    res, err := ResolveAgentsWithMeta(explicit)                                                                      // | || [B.1] RAD_CALL  ||
    if err != nil {                                                                                                  // | || [B.1] RAD_CHK   ||
        return "", err                                                                                               // | || [B.1] RAD_ERR   ||
    }                                                                                                                // | || [B.1] RAD_END   ||
    return res.Path, nil                                                                                             // | || [B.1] RAD_OK    ||
}                                                                                                                    // | || [B.1] FN_RADE   ||
// ResolveAgentsWithMeta discovers `.agents/` alongside discovery provenance and parked-root flag.                   // | || [B.1] DOC_RAM   ||
func ResolveAgentsWithMeta(explicit string) (AgentsResolution, error) {                                              // | || [B.1] FN_RAM    ||
    if trimmed := strings.TrimSpace(explicit); trimmed != "" {                                                       // | || [B.1] RAM_EX    ||
        abs, err := filepath.Abs(trimmed)                                                                            // | || [B.1] RAM_ABS   ||
        if err != nil {                                                                                              // | || [B.1] RAM_AERR  ||
            return AgentsResolution{}, fmt.Errorf("resolve explicit agents dir: %w", err)                            // | || [B.1] RAM_ARET  ||
        }                                                                                                            // | || [B.1] RAM_AE    ||
        if IsAgentsRoot(abs) {                                                                                       // | || [B.1] RAM_IR    ||
            return AgentsResolution{Path: abs, Mode: "explicit"}, nil                                                // | || [B.1] RAM_IROK  ||
        }                                                                                                            // | || [B.1] RAM_IRE   ||
        if res, ok := resolveAgentsInDirWithMeta(abs, 0); ok {                                                       // | || [B.1] RAM_IN    ||
            if res.Mode != "staged" {                                                                                // | || [B.1] RAM_MD    ||
                res.Mode = "explicit"                                                                                // | || [B.1] RAM_MSET  ||
            }                                                                                                        // | || [B.1] RAM_MDE   ||
            return res, nil                                                                                          // | || [B.1] RAM_INOK  ||
        }                                                                                                            // | || [B.1] RAM_INE   ||
        return AgentsResolution{}, fmt.Errorf("%q does not look like a .agents substrate root", abs)                 // | || [B.1] RAM_NOEX  ||
    }                                                                                                                // | || [B.1] RAM_EXE   ||
    if envDir := strings.TrimSpace(os.Getenv(EnvAgentsDir)); envDir != "" {                                          // | || [B.1] RAM_ENV   ||
        abs, err := filepath.Abs(envDir)                                                                             // | || [B.1] RAM_EABS  ||
        if err == nil && IsAgentsRoot(abs) {                                                                         // | || [B.1] RAM_EOK   ||
            return AgentsResolution{Path: abs, Mode: "env"}, nil                                                     // | || [B.1] RAM_ERET  ||
        }                                                                                                            // | || [B.1] RAM_EOKE  ||
    }                                                                                                                // | || [B.1] RAM_ENVE  ||
    cwd, err := os.Getwd()                                                                                           // | || [B.1] RAM_CWD   ||
    if err != nil {                                                                                                  // | || [B.1] RAM_CERR  ||
        return AgentsResolution{}, fmt.Errorf("determine working directory: %w", err)                                // | || [B.1] RAM_CRET  ||
    }                                                                                                                // | || [B.1] RAM_CE    ||
    cur := cwd                                                                                                       // | || [B.1] RAM_CUR   ||
    depth := 0                                                                                                       // | || [B.1] RAM_DEP   ||
    for {                                                                                                            // | || [B.1] RAM_LP    ||
        if filepath.Base(cur) == ".agents" && IsAgentsRoot(cur) {                                                    // | || [B.1] RAM_BASE  ||
            mode := "direct"                                                                                         // | || [B.1] RAM_DM    ||
            if depth > 0 {                                                                                           // | || [B.1] RAM_DCHK  ||
                mode = "parent"                                                                                      // | || [B.1] RAM_PM    ||
            }                                                                                                        // | || [B.1] RAM_DE2   ||
            return AgentsResolution{Path: cur, Mode: mode}, nil                                                      // | || [B.1] RAM_BOK   ||
        }                                                                                                            // | || [B.1] RAM_BE    ||
        if res, ok := resolveAgentsInDirWithMeta(cur, depth); ok {                                                   // | || [B.1] RAM_STEP  ||
            return res, nil                                                                                          // | || [B.1] RAM_SOK   ||
        }                                                                                                            // | || [B.1] RAM_SE    ||
        parent := filepath.Dir(cur)                                                                                  // | || [B.1] RAM_PAR   ||
        if parent == cur {                                                                                           // | || [B.1] RAM_TOP   ||
            break                                                                                                    // | || [B.1] RAM_BRK   ||
        }                                                                                                            // | || [B.1] RAM_TOPE  ||
        cur = parent                                                                                                 // | || [B.1] RAM_ADV   ||
        depth++                                                                                                      // | || [B.1] RAM_INC   ||
    }                                                                                                                // | || [B.1] RAM_LPE   ||
    return AgentsResolution{}, fmt.Errorf("could not locate .agents from %s", cwd)                                   // | || [B.1] RAM_MISS  ||
}                                                                                                                    // | || [B.1] FN_RAME   ||
// resolveAgentsInDirWithMeta checks direct, staged omnicode, and parked-root children inside dir.                   // | || [B.1] DOC_RID   ||
func resolveAgentsInDirWithMeta(dir string, depth int) (AgentsResolution, bool) {                                    // | || [B.1] FN_RID    ||
    direct := filepath.Join(dir, ".agents")                                                                          // | || [B.1] RID_DIR   ||
    if IsAgentsRoot(direct) {                                                                                        // | || [B.1] RID_CHK   ||
        mode := "direct"                                                                                             // | || [B.1] RID_MD    ||
        if depth > 0 {                                                                                               // | || [B.1] RID_DP    ||
            mode = "parent"                                                                                          // | || [B.1] RID_PM    ||
        }                                                                                                            // | || [B.1] RID_DPE   ||
        return AgentsResolution{Path: direct, Mode: mode}, true                                                      // | || [B.1] RID_OK    ||
    }                                                                                                                // | || [B.1] RID_CHKE  ||
    parked := DirExists(filepath.Join(dir, ParkedAgentsMarker))                                                      // | || [B.1] RID_PRK   ||
    staged := filepath.Join(dir, StagedAgentsChild, ".agents")                                                       // | || [B.1] RID_STG   ||
    if IsAgentsRoot(staged) {                                                                                        // | || [B.1] RID_SCHK  ||
        return AgentsResolution{Path: staged, Mode: "staged", ParkedRoot: parked}, true                              // | || [B.1] RID_SOK   ||
    }                                                                                                                // | || [B.1] RID_SE    ||
    if parked {                                                                                                      // | || [B.1] RID_PIF   ||
        entries, err := os.ReadDir(dir)                                                                              // | || [B.1] RID_RD    ||
        if err == nil {                                                                                              // | || [B.1] RID_RDOK  ||
            sort.Slice(entries, func(i, j int) bool {                                                                // | || [B.1] RID_SRT   ||
                return entries[i].Name() < entries[j].Name()                                                         // | || [B.1] RID_SRT2  ||
            })                                                                                                       // | || [B.1] RID_SRT3  ||
            for _, entry := range entries {                                                                          // | || [B.1] RID_LP    ||
                name := entry.Name()                                                                                 // | || [B.1] RID_NM    ||
                skip := !entry.IsDir() || name == StagedAgentsChild ||                                               // | || [B.1] RID_SK1   ||
                    name == ParkedAgentsMarker || strings.HasPrefix(name, ".")                                       // | || [B.1] RID_SK2   ||
                if skip {                                                                                            // | || [B.1] RID_SKC   ||
                    continue                                                                                         // | || [B.1] RID_CNT   ||
                }                                                                                                    // | || [B.1] RID_SKE   ||
                candidate := filepath.Join(dir, name, ".agents")                                                     // | || [B.1] RID_CND   ||
                if IsAgentsRoot(candidate) {                                                                         // | || [B.1] RID_COK   ||
                    return AgentsResolution{Path: candidate, Mode: "staged", ParkedRoot: true}, true                 // | || [B.1] RID_CRET  ||
                }                                                                                                    // | || [B.1] RID_CE    ||
            }                                                                                                        // | || [B.1] RID_LPE   ||
        }                                                                                                            // | || [B.1] RID_RDE   ||
    }                                                                                                                // | || [B.1] RID_PIFE  ||
    return AgentsResolution{}, false                                                                                 // | || [B.1] RID_NO    ||
}                                                                                                                    // | || [B.1] FN_RIDE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Runtime Skill Drift & Home Prefix Expansion | Z=0 DRIFT_HOME ]------------------------------+ || [B.2] DRIFT     ||
// || | DOC: WHAT - Compares workspace vs runtime skill SHA-256 hashes read-only and expands leading `~` cross-OS.      | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Surfaces skill sync drift without mutating user mounts and normalizes `~/` on Linux/macOS/Windows.  | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - `CheckRuntimeSkillsDrift`, `sha256FileHex`, and `ExpandHome` run strictly read-only.                | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: SHA-256 Skill Drift & Cross-OS Home Expansion ([MIN/REQ]) ]---------------------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Read-Only Parity Check & Tilde Expander ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// CheckRuntimeSkillsDrift compares skills/*/SKILL.md vs runtimeSkillsDir read-only via SHA-256.                     // | || [B.2] DOC_CSD   ||
func CheckRuntimeSkillsDrift(agentsDir, runtimeSkillsDir string) RuntimeSkillDrift {                                 // | || [B.2] FN_CSD    ||
    trimmed := strings.TrimSpace(runtimeSkillsDir)                                                                   // | || [B.2] CSD_TRM   ||
    if trimmed == "" {                                                                                               // | || [B.2] CSD_EMP   ||
        return RuntimeSkillDrift{}                                                                                   // | || [B.2] CSD_ERET  ||
    }                                                                                                                // | || [B.2] CSD_EE    ||
    rtDir := ExpandHome(trimmed)                                                                                     // | || [B.2] CSD_EXP   ||
    drift := RuntimeSkillDrift{RuntimeDir: rtDir}                                                                    // | || [B.2] CSD_INIT  ||
    if !DirExists(rtDir) {                                                                                           // | || [B.2] CSD_DEX   ||
        return drift                                                                                                 // | || [B.2] CSD_DRET  ||
    }                                                                                                                // | || [B.2] CSD_DE    ||
    drift.RuntimeExists = true                                                                                       // | || [B.2] CSD_EX1   ||
    skillsRoot := filepath.Join(agentsDir, "skills")                                                                 // | || [B.2] CSD_SR    ||
    entries, err := os.ReadDir(skillsRoot)                                                                           // | || [B.2] CSD_RD    ||
    if err != nil {                                                                                                  // | || [B.2] CSD_RERR  ||
        return drift                                                                                                 // | || [B.2] CSD_RRET  ||
    }                                                                                                                // | || [B.2] CSD_RE    ||
    for _, entry := range entries {                                                                                  // | || [B.2] CSD_LP    ||
        if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {                                                  // | || [B.2] CSD_SK    ||
            continue                                                                                                 // | || [B.2] CSD_CNT   ||
        }                                                                                                            // | || [B.2] CSD_SKE   ||
        stagedPath := filepath.Join(skillsRoot, entry.Name(), "SKILL.md")                                            // | || [B.2] CSD_SP    ||
        if !FileExists(stagedPath) {                                                                                 // | || [B.2] CSD_SFX   ||
            continue                                                                                                 // | || [B.2] CSD_SCNT  ||
        }                                                                                                            // | || [B.2] CSD_SFXE  ||
        drift.Checked++                                                                                              // | || [B.2] CSD_INC   ||
        stagedHash, err := sha256FileHex(stagedPath)                                                                 // | || [B.2] CSD_SH    ||
        if err != nil {                                                                                              // | || [B.2] CSD_SHER  ||
            continue                                                                                                 // | || [B.2] CSD_SC2   ||
        }                                                                                                            // | || [B.2] CSD_SHE   ||
        rtPath := filepath.Join(rtDir, entry.Name(), "SKILL.md")                                                     // | || [B.2] CSD_RP    ||
        if !FileExists(rtPath) {                                                                                     // | || [B.2] CSD_RFX   ||
            drift.MissingSkills = append(drift.MissingSkills, entry.Name())                                          // | || [B.2] CSD_MIS   ||
            continue                                                                                                 // | || [B.2] CSD_MC    ||
        }                                                                                                            // | || [B.2] CSD_RFXE  ||
        rtHash, err := sha256FileHex(rtPath)                                                                         // | || [B.2] CSD_RH    ||
        if err != nil || rtHash != stagedHash {                                                                      // | || [B.2] CSD_DIFF  ||
            drift.DriftedSkills = append(drift.DriftedSkills, entry.Name())                                          // | || [B.2] CSD_DRF   ||
        }                                                                                                            // | || [B.2] CSD_DE2   ||
    }                                                                                                                // | || [B.2] CSD_LPE   ||
    sort.Strings(drift.DriftedSkills)                                                                                // | || [B.2] CSD_SD    ||
    sort.Strings(drift.MissingSkills)                                                                                // | || [B.2] CSD_SM    ||
    return drift                                                                                                     // | || [B.2] CSD_RET   ||
}                                                                                                                    // | || [B.2] FN_CSDE   ||
// sha256FileHex hashes path read-only and returns lowercase hexadecimal SHA-256 digest.                             // | || [B.2] DOC_SHA   ||
func sha256FileHex(path string) (string, error) {                                                                    // | || [B.2] FN_SHA    ||
    raw, err := os.ReadFile(path)                                                                                    // | || [B.2] SHA_RD    ||
    if err != nil {                                                                                                  // | || [B.2] SHA_ERR   ||
        return "", err                                                                                               // | || [B.2] SHA_ERET  ||
    }                                                                                                                // | || [B.2] SHA_EE    ||
    sum := sha256.Sum256(raw)                                                                                        // | || [B.2] SHA_SUM   ||
    return hex.EncodeToString(sum[:]), nil                                                                           // | || [B.2] SHA_RET   ||
}                                                                                                                    // | || [B.2] FN_SHAE   ||
// ExpandHome resolves a leading `~`, `~/`, or `~\` segment to os.UserHomeDir cleanly.                               // | || [B.2] DOC_EH    ||
func ExpandHome(path string) string {                                                                                // | || [B.2] FN_EH     ||
    if path == "" || path[0] != '~' {                                                                                // | || [B.2] EH_NOP    ||
        return path                                                                                                  // | || [B.2] EH_NRET   ||
    }                                                                                                                // | || [B.2] EH_NE     ||
    home, err := os.UserHomeDir()                                                                                    // | || [B.2] EH_HOME   ||
    if err != nil || home == "" {                                                                                    // | || [B.2] EH_HERR   ||
        return path                                                                                                  // | || [B.2] EH_HRET   ||
    }                                                                                                                // | || [B.2] EH_HE     ||
    if path == "~" {                                                                                                 // | || [B.2] EH_EXACT  ||
        return home                                                                                                  // | || [B.2] EH_ERET   ||
    }                                                                                                                // | || [B.2] EH_EE     ||
    if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {                                              // | || [B.2] EH_PRE    ||
        return filepath.Join(home, path[2:])                                                                         // | || [B.2] EH_PRET   ||
    }                                                                                                                // | || [B.2] EH_PE     ||
    return path                                                                                                      // | || [B.2] EH_DEF    ||
}                                                                                                                    // | || [B.2] FN_EHE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Paths Protocol Selector | Z=0 PROTOCOL ]-------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Evaluates an optional `*AgentsResolution` cleanly into Quad-State `PathsStatusCode`.                | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Layer-1 discovery status pure for Block 4 `PathsTriadGate` & 16B Proof Sheet synthesis.       | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `PathsStatusAwait`; empty path yields `PathsStatusRollback`; valid root yields `+1`.     | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Discovery Status Evaluator ([MIN/REQ]) ]------------------------------------------------ | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: Resolution Record to T4 Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.3.1.a   ||
// PathsProtocolStatus projects an optional AgentsResolution onto Quad-State PathsStatusCode.                        // | || [B.3] DOC_PS    ||
func PathsProtocolStatus(res *AgentsResolution) PathsStatusCode {                                                    // | || [B.3] FN_PS     ||
    if res == nil {                                                                                                  // | || [B.3] CHK_NIL   ||
        return PathsStatusAwait                                                                                      // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if strings.TrimSpace(res.Path) == "" || strings.TrimSpace(res.Mode) == "" {                                      // | || [B.3] CHK_EMP   ||
        return PathsStatusRollback                                                                                   // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_EMP   ||
    return PathsStatusProceed                                                                                      // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Finds `.agents/` automatically from any repo folder and flags unsynced runtime skills. : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `FileExists`, `DirExists`, `IsAgentsRoot`, `ResolveAgentsWithMeta`,        : || [B.4] INTERMED  ||
// ||   :   `CheckRuntimeSkillsDrift`, and `ExpandHome` cleanly inside Block 3 under `class=go_body.pkg`.               : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Strictly read-only Layer-1 Y-Space discovery protocols free of          : || [B.4] ENGINE    ||
// ||   :   filesystem mutation, external deps, CGO, `func main()`, and `func Test*()` leakage.                         : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Layer-1 4x4 DAR Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-1 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyPathsCalipers` pinning Rev 5, sentinels, width ladder & T4 bounds.    | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PathsBoundsProbe` & `PreflightPaths` isolated tempdir BIOS/drift checks.    | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `PathsTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.       | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/paths_test.go`).     | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildPathsProofSheet` (16B POD, 1x eval, earned baton).          | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil res) | -1:ROLLBACK (empty/non-BIOS) | NULL:HALT (pin/tempdir fail).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Discovery Calipers) | Z=0 CALIBERS ]--------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `EnvAgentsDir`, `StagedAgentsChild`, `ParkedAgentsMarker`, corridor & T4 pins.      | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Ensures root discovery sentinels and error tags never drift silently before probing disk.           | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildPathsProofSheet` without touching the filesystem.       | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Sentinel, Width Ladder & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifyPathsCalipers returns true iff all immutable Block 2 Layer-1 path bounds remain consistent.                 // | || [A.1] DOC_CAL   ||
func VerifyPathsCalipers() bool {                                                                                    // | || [A.1] FN_CAL    ||
    return PathsInterfaceRev == 5 && ModuleIDPaths != "" &&                                                          // | || [A.1] REV_PIN   ||
        EnvAgentsDir != "" && StagedAgentsChild != "" && ParkedAgentsMarker != "" &&                                 // | || [A.1] SEN_PIN   ||
        (PathsWordMinBits/2) == PathsTritMinLanes &&                                                                 // | || [A.1] LAD_MIN   ||
        (PathsTritMaxLanes*2) == PathsWordMaxBits &&                                                                 // | || [A.1] LAD_MAX   ||
        PathsFallbackMinCap > 0 && PathsFallbackMinCap <= PathsIdealCap &&                                           // | || [A.1] ENV_LO    ||
        PathsIdealCap <= PathsMaxCap && PathsBufferCap >= PathsFallbackMinCap &&                                     // | || [A.1] ENV_HI    ||
        PathsBufferCap <= PathsMaxCap &&                                                                             // | || [A.1] CORR_MAX  ||
        PathsErrOk == 0 && PathsErrFault != 0 && PathsErrTripwire != 0 &&                                            // | || [A.1] ERR_PIN   ||
        PathsStatusProceed == 1 && PathsStatusAwait == 0 &&                                                          // | || [A.1] T4_HI     ||
        PathsStatusRollback == -1 && PathsStatusHalt == -2                                                         // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir Self-Audit) | Z=0 RUNTIME PROBE ]------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `PathsBoundsProbe` and 4-section `PreflightPaths()` inside an auto-cleaned `os.MkdirTemp`.     | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves nested `.agents/`, staged `omnicode/.agents/`, parked roots, drift & `~` expansion hold.     | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Touches zero repository paths; always cleans its temp directory via `defer os.RemoveAll`.           | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: BIOS vs Plain-Repo Discrimination & Drift Verification ] - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// PathsBoundsProbe verifies caller capacity lies inside [PathsFallbackMinCap ..= PathsMaxCap].                      // | || [A.2] DOC_BP    ||
func PathsBoundsProbe(capVal uint32) PathsStatusCode {                                                               // | || [A.2] FN_BP     ||
    if capVal < PathsFallbackMinCap || capVal > PathsMaxCap {                                                        // | || [A.2] BP_CHK    ||
        return PathsStatusRollback                                                                                   // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return PathsStatusProceed                                                                                        // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightPaths executes a 4-section pre-flight self-audit for substrate/paths in a clean tempdir.                 // | || [A.2] DOC_PP    ||
// @triggers tests/unit/substrate/paths_test.go                                                                      // | || [A.2] DOC_PP2   ||
func PreflightPaths() CheckResult {                                                                                  // | || [A.2] FN_PP     ||
    const check = "paths_preflight_4section"                                                                         // | || [A.2] PP_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-paths-preflight-*")                                                      // | || [A.2] PP_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PP_TERR   ||
        msg := fmt.Sprintf("create temp sandbox: %v", err)                                                           // | || [A.2] PP_TMSG   ||
        return CheckFail(SeverityFatal, ModuleIDPaths, check, msg)                                                   // | || [A.2] PP_TRET   ||
    }                                                                                                                // | || [A.2] PP_TE     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PP_DEF    ||
    agents := filepath.Join(tempDir, ".agents")                                                                      // | || [A.2] PP_AG     ||
    if err := os.MkdirAll(filepath.Join(agents, "skills"), 0o755); err != nil {                                      // | || [A.2] PP_MK1    ||
        msg := fmt.Sprintf("mkdir skills: %v", err)                                                                  // | || [A.2] PP_MK1M   ||
        return CheckFail(SeverityFatal, ModuleIDPaths, check, msg)                                                   // | || [A.2] PP_MK1F   ||
    }                                                                                                                // | || [A.2] PP_MK1E   ||
    rmPath := filepath.Join(agents, "README.md")                                                                     // | || [A.2] PP_RMP    ||
    if err := os.WriteFile(rmPath, []byte("# BIOS\n"), 0o644); err != nil {                                          // | || [A.2] PP_WR1    ||
        msg := fmt.Sprintf("write README: %v", err)                                                                  // | || [A.2] PP_WR1M   ||
        return CheckFail(SeverityFatal, ModuleIDPaths, check, msg)                                                   // | || [A.2] PP_WR1F   ||
    }                                                                                                                // | || [A.2] PP_WR1E   ||
    repoRM := filepath.Join(tempDir, "README.md")                                                                    // | || [A.2] PP_RRM    ||
    if err := os.WriteFile(repoRM, []byte("# Repo\n"), 0o644); err != nil {                                          // | || [A.2] PP_WR2    ||
        msg := fmt.Sprintf("write repo README: %v", err)                                                             // | || [A.2] PP_WR2M   ||
        return CheckFail(SeverityFatal, ModuleIDPaths, check, msg)                                                   // | || [A.2] PP_WR2F   ||
    }                                                                                                                // | || [A.2] PP_WR2E   ||
    got, err := ResolveAgentsDir(tempDir)                                                                            // | || [A.2] PP_S1     ||
    if err != nil || got != agents {                                                                                 // | || [A.2] PP_S1C    ||
        msg := fmt.Sprintf("Sec 1 resolve failed: got=%q err=%v", got, err)                                          // | || [A.2] PP_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDPaths, check, msg)                                                // | || [A.2] PP_S1F    ||
    }                                                                                                                // | || [A.2] PP_S1E    ||
    monorepo := filepath.Join(tempDir, "monorepo")                                                                   // | || [A.2] PP_MR     ||
    stagedAgents := filepath.Join(monorepo, StagedAgentsChild, ".agents")                                            // | || [A.2] PP_SA     ||
    _ = os.MkdirAll(filepath.Join(monorepo, "![.agents]"), 0o755)                                                    // | || [A.2] PP_MKP    ||
    _ = os.MkdirAll(filepath.Join(stagedAgents, "skills"), 0o755)                                                    // | || [A.2] PP_MKS    ||
    _ = os.WriteFile(filepath.Join(stagedAgents, "README.md"), []byte("# Staged BIOS\n"), 0o644)                     // | || [A.2] PP_WRS    ||
    res, err := ResolveAgentsWithMeta(monorepo)                                                                      // | || [A.2] PP_SR     ||
    if err != nil || res.Path != stagedAgents || res.Mode != "staged" || !res.ParkedRoot {                           // | || [A.2] PP_SRC    ||
        msg := fmt.Sprintf("Sec 1 staged resolve failed: res=%+v err=%v", res, err)                                  // | || [A.2] PP_SRM    ||
        return CheckFail(SeverityCritical, ModuleIDPaths, check, msg)                                                // | || [A.2] PP_SRF    ||
    }                                                                                                                // | || [A.2] PP_SRE    ||
    altWorkspace := filepath.Join(tempDir, "alt-monorepo")                                                           // | || [A.2] PP_AW     ||
    altStaged := filepath.Join(altWorkspace, "staged_core", ".agents")                                               // | || [A.2] PP_AS     ||
    _ = os.MkdirAll(filepath.Join(altWorkspace, ParkedAgentsMarker), 0o755)                                          // | || [A.2] PP_AWP    ||
    _ = os.MkdirAll(filepath.Join(altStaged, "skills"), 0o755)                                                       // | || [A.2] PP_AWS    ||
    _ = os.WriteFile(filepath.Join(altStaged, "README.md"), []byte("# Alt Staged\n"), 0o644)                         // | || [A.2] PP_AWR    ||
    resAlt, err := ResolveAgentsWithMeta(altWorkspace)                                                               // | || [A.2] PP_AR     ||
    if err != nil || resAlt.Path != altStaged || resAlt.Mode != "staged" || !resAlt.ParkedRoot {                     // | || [A.2] PP_ARC    ||
        msg := fmt.Sprintf("Sec 1 alt staged resolve failed: res=%+v err=%v", resAlt, err)                           // | || [A.2] PP_ARM    ||
        return CheckFail(SeverityCritical, ModuleIDPaths, check, msg)                                                // | || [A.2] PP_ARF    ||
    }                                                                                                                // | || [A.2] PP_ARE    ||
    emptyRepo := filepath.Join(tempDir, "plain-repo")                                                                // | || [A.2] PP_S2     ||
    if err := os.MkdirAll(filepath.Join(emptyRepo, StagedAgentsChild), 0o755); err == nil {                          // | || [A.2] PP_S2MK   ||
        _ = os.WriteFile(filepath.Join(emptyRepo, "README.md"), []byte("# Plain\n"), 0o644)                          // | || [A.2] PP_S2W1   ||
        childRM := filepath.Join(emptyRepo, StagedAgentsChild, "README.md")                                          // | || [A.2] PP_S2W2A  ||
        _ = os.WriteFile(childRM, []byte("# Child\n"), 0o644)                                                        // | || [A.2] PP_S2W2   ||
        if _, err := ResolveAgentsDir(emptyRepo); err == nil {                                                       // | || [A.2] PP_S2C    ||
            return CheckFail(SeverityCritical, ModuleIDPaths, check,                                                 // | || [A.2] PP_S2F1   ||
                "Sec 2 non-BIOS README bypassed IsAgentsRoot")                                                       // | || [A.2] PP_S2F2   ||
        }                                                                                                            // | || [A.2] PP_S2CE   ||
    }                                                                                                                // | || [A.2] PP_S2E    ||
    if FileExists(agents) || !DirExists(agents) || !FileExists(filepath.Join(agents, "README.md")) {                 // | || [A.2] PP_S3A    ||
        return CheckFail(SeverityCritical, ModuleIDPaths, check,                                                     // | || [A.2] PP_S3AF1  ||
            "Sec 3 FileExists/DirExists predicate mismatch")                                                         // | || [A.2] PP_S3AF2  ||
    }                                                                                                                // | || [A.2] PP_S3AE   ||
    rtSkills := filepath.Join(tempDir, "rt-skills")                                                                  // | || [A.2] PP_RT     ||
    _ = os.MkdirAll(filepath.Join(agents, "skills", "boot"), 0o755)                                                  // | || [A.2] PP_RT1    ||
    _ = os.MkdirAll(filepath.Join(rtSkills, "boot"), 0o755)                                                          // | || [A.2] PP_RT2    ||
    _ = os.WriteFile(filepath.Join(agents, "skills", "boot", "SKILL.md"), []byte("v2"), 0o644)                       // | || [A.2] PP_RT3    ||
    _ = os.WriteFile(filepath.Join(rtSkills, "boot", "SKILL.md"), []byte("v1"), 0o644)                               // | || [A.2] PP_RT4    ||
    drift := CheckRuntimeSkillsDrift(agents, rtSkills)                                                               // | || [A.2] PP_DRF    ||
    badDrift := !drift.RuntimeExists || drift.Checked != 1 ||                                                        // | || [A.2] PP_DC1    ||
        len(drift.DriftedSkills) != 1 || drift.DriftedSkills[0] != "boot"                                            // | || [A.2] PP_DC2    ||
    if badDrift {                                                                                                    // | || [A.2] PP_DCIF   ||
        msg := fmt.Sprintf("Sec 3 skill drift mismatch: %+v", drift)                                                 // | || [A.2] PP_DM     ||
        return CheckFail(SeverityCritical, ModuleIDPaths, check, msg)                                                // | || [A.2] PP_DF     ||
    }                                                                                                                // | || [A.2] PP_DE     ||
    expanded := ExpandHome("~/probe")                                                                                // | || [A.2] PP_S4A    ||
    if expanded == "~/probe" && os.Getenv("HOME") != "" {                                                            // | || [A.2] PP_S4C1   ||
        return CheckFail(SeverityCritical, ModuleIDPaths, check,                                                     // | || [A.2] PP_S4F1   ||
            "Sec 4 ExpandHome failed to resolve ~ prefix")                                                           // | || [A.2] PP_S4F2   ||
    }                                                                                                                // | || [A.2] PP_S4E1   ||
    if ExpandHome("/abs/only") != "/abs/only" {                                                                      // | || [A.2] PP_S4C2   ||
        return CheckFail(SeverityCritical, ModuleIDPaths, check,                                                     // | || [A.2] PP_S4F3   ||
            "Sec 4 ExpandHome altered absolute path")                                                                // | || [A.2] PP_S4F4   ||
    }                                                                                                                // | || [A.2] PP_S4E2   ||
    return CheckPass(ModuleIDPaths, check,                                                                           // | || [A.2] PP_OK1    ||
        "Layer 1 .agents/ discovery and path guards passed all 4 micro gates.")                                    // ==| || [A.2] PP_OK2    ||
}                                                                                                                    // | || [A.2] FN_PPE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `PathsTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.         | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`PathsStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.       | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyPathsCalipers`, `PreflightPaths` & `PathsProtocolStatus` cleanly.                   | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// PathsTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                            // | || [A.3] DOC_TG    ||
func PathsTriadGate(res *AgentsResolution) PathsStatusCode {                                                         // | || [A.3] FN_TG     ||
    if !VerifyPathsCalipers() || !PreflightPaths().IsPass() {                                                        // | || [A.3] TG_WIRE   ||
        return PathsStatusHalt                                                                                       // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return PathsProtocolStatus(res)                                                                                // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_sentinels@R20 | A.2=preflight_paths@R10 | A.3=paths_triad_gate@R15 | A.4=paths_test@R5       | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-1 path resolver cleanly to `tests/unit/substrate/paths_test.go` under `-race`.          | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `paths_test.go` Command & Scope ] - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestPaths`     | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildPathsFlightCard + IsPathsReady)     | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `PathsProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.       | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildPathsProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.   | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildPathsProofSheet synthesizes a 16-byte PathsProofSheet once (1x) across Sec 1..Sec 4.                         // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= PathsStatusAwait (0).                 // | || [A.5] DOC_PS2   ||
func BuildPathsProofSheet(res *AgentsResolution) PathsProofSheet {                                                   // | || [A.5] FN_PS     ||
    s1 := int8(PathsStatusRollback)                                                                                  // | || [A.5] PS_S1A    ||
    if VerifyPathsCalipers() {                                                                                       // | || [A.5] PS_S1B    ||
        s1 = int8(PathsStatusProceed)                                                                                // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(PathsStatusRollback)                                                                                  // | || [A.5] PS_S2A    ||
    if PreflightPaths().IsPass() {                                                                                   // | || [A.5] PS_S2B    ||
        s2 = int8(PathsStatusProceed)                                                                                // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(PathsProtocolStatus(res))                                                                             // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(PathsStatusHalt)                                                                                   // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(PathsStatusAwait) {                                                                                // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(PathsStatusRollback)                                                                            // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(PathsStatusProceed)                                                                          // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(PathsStatusHalt) {                                                                          // | || [A.5] PS_VLD    ||
        validity = int8(PathsStatusHalt)                                                                             // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(PathsStatusRollback)                                                                           // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(PathsStatusProceed)                                                                         // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(PathsStatusAwait) {                                                              // | || [A.5] PS_SDD    ||
        soundness = int8(PathsStatusAwait)                                                                           // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := PathsErrFault                                                                                             // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(PathsStatusAwait) {                                                                     // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = PathsErrOk                                                                                             // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(PathsStatusHalt) {                                                                          // | || [A.5] PS_HLT    ||
        esc = PathsErrTripwire                                                                                       // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return PathsProofSheet{                                                                                          // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms `.agents/` lookup works cleanly in a safe sandbox before touching real trees. : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, tempdir `PreflightPaths`, `PathsTriadGate`, `DAR_MAP`, and 16B   : || [A.6] INTERMED  ||
// ||   :   `BuildPathsProofSheet` cleanly under `class=go_audit.pkg` (`archetype=go_pkg_qa`).                          : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Read-only Layer-1 Go 1.26 DAR airlock locking 4-Signal Quad, Valid /    : || [A.6] ENGINE    ||
// ||   :   Sound Proof Sheet & fail-closed preflight ahead of Block 5 Sandwich Flight Card execution.                  : || [A.6] ENGINE+   ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildPathsFlightCard`, `ExecutePathsProcedure`, `IsPathsReady`. | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `PathsModuleID`, `PathsSealed` & Block 4 A.5 proof ref.          | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitPaths`, `CommitPaths` & `@closing_contract`.           | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildPathsProofSheet` once (1x), stamps `PathsFlightCard` & exposes readiness probes. | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no `.agents/` mount commits until Block 4 clears `>= PathsStatusAwait`.  | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildPathsFlightCard`, `ExecutePathsProcedure`, `IsPathsReady` & `PathsStatusLabel`.               | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildPathsFlightCard populates a PathsFlightCard once (1x) from Block 4 A.5 BuildPathsProofSheet.                 // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running PreflightPaths.                        // | || [C.1] DOC_FC2   ||
func BuildPathsFlightCard(res *AgentsResolution) PathsFlightCard {                                                   // | || [C.1] FN_FC     ||
    ps := BuildPathsProofSheet(res)                                                                                  // | || [C.1] FC_GATE   ||
    card := PathsFlightCard{                                                                                         // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecutePathsProcedure gates AgentsResolution once (1x) via Block 4 A.5 Proof Sheet.                               // | || [C.1] DOC_EX    ||
// Returns verified AgentsResolution on earned baton or ErrPathsPrecondition [E-SUB-0101..0102].                     // | || [C.1] DOC_EX2   ||
func ExecutePathsProcedure(res *AgentsResolution) (AgentsResolution, error) {                                        // | || [C.1] FN_EX     ||
    ps := BuildPathsProofSheet(res)                                                                                  // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return AgentsResolution{}, ErrPathsPrecondition                                                              // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if res == nil {                                                                                                  // | || [C.1] NIL_CHK   ||
        return AgentsResolution{Mode: "standby"}, nil                                                                // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *res, nil                                                                                                 // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsPathsReady reports whether substrate/paths passes its 4-gate Proof Sheet (1x).                                  // | || [C.1] DOC_RDY   ||
func IsPathsReady() bool {                                                                                           // | || [C.1] FN_RDY    ||
    return BuildPathsProofSheet(nil).EarnedBaton != 0                                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// PathsStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                            // | || [C.1] DOC_STS   ||
func PathsStatusLabel() string {                                                                                     // | || [C.1] FN_STS    ||
    if IsPathsReady() {                                                                                              // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified `.agents/` mount & SHA-256 skill drift detector pass preflight )           | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil resolution standby holds calmly at rest prior to workspace walk )               | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Unresolved or blank `.agents/` path caught cleanly without panic )                  | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken path caliper or tempdir preflight failure locks Layer-1 closed )             | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectPathsRailLabel projects a PathsFlightCard onto its Double-Rail posture label string.                       // | || [C.2] DOC_PRL   ||
// Maps MacroCPI <= 0 or MicroSI <= -2 -> "TRIP:HALT" [E-SUB-0102], -1 -> "THROW:ROLLBACK" [0101].                   // | || [C.2] DOC_PRL2  ||
func ProjectPathsRailLabel(card PathsFlightCard) string {                                                            // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(PathsStatusHalt) {                                                 // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(PathsStatusRollback) {                                                                   // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(PathsStatusAwait) {                                                                      // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectPathsTryte5 projects a PathsFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                  // | || [C.2] DOC_PT5   ||
func ProjectPathsTryte5(card PathsFlightCard) uint8 {                                                                // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(PathsStatusHalt) {                                                 // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(PathsStatusRollback) {                                                                   // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(PathsStatusAwait) {                                                                      // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `PathsModuleID` matching Block 1 `@id` and `PathsSealed` earned joint baton constant.     | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// PathsModuleID publishes the dot-separated module identity matching Block 1 @id.                                   // | || [C.3] DOC_ID    ||
const PathsModuleID string = "cog.agent.tools.cpi_si_cli.paths"                                                      // | || [C.3] SEAL_ID   ||
// PathsSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                             // | || [C.3] DOC_SLD   ||
const PathsSealed uint32 = 1                                                                                       // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitPaths` / `CommitPaths` and declares `@closing_contract`.          | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures Layer-1 mounts commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.         | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitPaths` checks POD pins in O(1); `CommitPaths` returns `(PathsFlightCard, error)`.         | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitPaths returns true strictly when card satisfies Commit Law invariants cleanly.                           // | || [C.4] DOC_CAN   ||
// Requires PathsSealed == 1, BatonMask != 0, DarCode == 0, MacroCPI > 0 & MicroSI >= 0.                             // | || [C.4] DOC_CAN2  ||
func CanCommitPaths(card PathsFlightCard) bool {                                                                     // | || [C.4] FN_CAN    ||
    return PathsSealed == 1 && PathsModuleID != "" &&                                                                // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(PathsStatusAwait) && card.Reserved == 0                          // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitPaths verifies CanCommitPaths before returning the verified PathsFlightCard cleanly.                        // | || [C.4] DOC_CMT   ||
// Returns ErrPathsPrecondition [E-SUB-0101..0102] whenever Commit Law refuses downstream commit.                    // | || [C.4] DOC_CMT2  ||
func CommitPaths(card PathsFlightCard) (PathsFlightCard, error) {                                                    // | || [C.4] FN_CMT    ||
    if !CanCommitPaths(card) {                                                                                       // | || [C.4] CMT_CHK   ||
        return PathsFlightCard{}, ErrPathsPrecondition                                                               // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms `.agents/` lookup is ready before running any higher CLI command.             : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsPathsReady()`,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-1 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `PathsModuleID`, `PathsSealed`, `PathsFlightCard` & derived ALGO-02 V2 3rd key cleanly.                     : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; PathsFlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil resolution standby holds calmly at rest prior to lookup.               : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches blank or missing mounts.   : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken path caliper or failed PreflightPaths locks Layer-1 closed.         : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Joel 2:17 (open:WEB) [C91.220[++-00]]                                                    : || [C.5] THIRD_REF ||
// ||   :   "Let the priests, the ministers of Yahweh, weep between the porch and the altar, and let them say,          : || [C.5] THIRD_TXT ||
// ||   :   "Spare your people, Yahweh, and don't give your heritage to reproach, that the nations should rule          : || [C.5] THIRD_TX2 ||
// ||   :   over them. Why should they say among the peoples, 'Where is their God?'""                                   : || [C.5] THIRD_TX3 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
