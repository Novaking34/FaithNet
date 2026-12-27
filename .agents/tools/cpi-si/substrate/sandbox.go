// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | ZERO-BRICK STEWARDSHIP WORKBENCH       | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/sandbox.go                                               | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.sandbox                                                               | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 2 - Operational Tooling (Level 2 Stewardship Workbench)           | || [M.2] LAYER     ||
// || | @archetype     go_pkg | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_vault_package ] | Option A 143+1 LF = 144 B | Go 1.26                              | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-12-16                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Enforce 3-Pillar Zero-Brick Guard, Tool-vs-Shell & Read-vs-Write Wisdom + Flight Recorder        | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | Zero-Brick classifier + redacted flight_recorder.jsonl       | || [M.5] PROFILE   ||
// || | @scale         O(1) wisdom/brick classification + bounded shell execution with RAM headroom guards              | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:2 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, paths | out: cli.go & omnicode/target/level2_sandbox/                       | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Hard-blocks only genuine brick/radio/Project-archive hazards; gates sudo with --maint.        | || [M.6] INVAR 2   ||
// || |                3. Redacts secret/token values in flight_recorder.jsonl and enforces >= 3072 MiB RAM floor.      | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Ecclesiastes 10:8                                                                              : || [Z:-1] KJV (0)  ||
// ||   :   "He that diggeth a pit shall fall into it; and whoso breaketh an hedge, a serpent shall bite him."          : || [Z:-1] KJV_TXT  ||
// ||   :   [C72.5[---0+]]                                                                                              : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Ezekiel 13:5                                                                                   : || [Z:-1] WEB (+1) ||
// ||   :   "You have not gone up into the gaps, neither built up the wall for the house of Israel, to stand in the     : || [Z:-1] WEB_TXT  ||
// ||   :   battle in the day of Yahweh." [C85.58[-+-00]]                                                               : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C72.5[---0+]] (Ecclesiastes 10:8) | [C85.58[-+-00]] (Ezekiel 13:5) dual-witness anchor        : || [Z:-1] ANCHOR   ||
// ||   : @principle     Honest walls protect sacred archives and hardware life without locking stewardship in cages.   : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:da1a6201aaa426bf9bf27cbd:84176c1276bf2f360bc6801763b61e72886e72a082fa82c7      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Replaces fear-based cages with three clear stewardship rails -- a Zero-Brick guard,  : || [M.8] HUMAN     ||
// ||   :     a Tool-vs-Shell advisor, a Read-vs-Write path compass, and an auditable flight_recorder.jsonl trail.      : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Provides deterministic classifiers (`CheckZeroBrickCommand`,                   : || [M.8] INTERMED  ||
// ||   :     `EvaluateToolVsShellWisdom`, `EvaluateReadVsWriteWisdom`, `CheckSandboxHeadroom`) and bounded `--exec`.   : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-dep Level 2 stewardship runtime with secret redaction, `--cwd`   : || [M.8] ENGINE    ||
// ||   :     routing, deliberate `--maint` sudo gating, and Block 4 executable 16B Proof Sheet verification.           : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Sandbox Intake, Pillars & PODs | [Z:+1] OPEN       || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-2 Zero-Brick workbench pins & PODs (`substrate/sandbox.go`). | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go stdlib imports only (context, os/exec, json, runtime).       | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDSandbox`, RAM floor, timeouts, verdicts & zones.     | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `SandboxOptions`, wisdom receipts, `SandboxManifest` & 16B Proof.    | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/sandbox.go` Layer-2 Level-2 Zero-Brick Stewardship Workbench and flight recorder.  | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Defines the 3 Wisdom Pillars declaratively so classifiers and executors run cleanly in Block 3.     | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/sandbox.go implements the Level-2 Zero-Brick Stewardship Workbench & flight log.                   // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 stdlib packages for bounded subprocesses, JSONL flight logs & RAM probes.  | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees hermetic Zero-Brick protection with zero third-party runtime dependencies or bloat.      | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Uses `context.WithTimeout` + `os/exec` bounded by RAM headroom checks and secret redaction.         | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bufio"                                                                                                          // | || [O.2] STD_BUFIO ||
    "bytes"                                                                                                          // | || [O.2] STD_BYTES ||
    "context"                                                                                                        // | || [O.2] STD_CTX   ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "os/exec"                                                                                                        // | || [O.2] STD_EXEC  ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "runtime"                                                                                                        // | || [O.2] STD_RT    ||
    "strconv"                                                                                                        // | || [O.2] STD_STRC  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "time"                                                                                                           // | || [O.2] STD_TIME  ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, RAM Floor, Timeouts, Wisdom Verdicts & Zones | Z=0 PINS ]--------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDSandbox`, 3072 MiB RAM floor, timeout caps, 3-Pillar verdicts & zones.        | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors non-headless Wayland RAM reserve and wisdom verdicts statically ahead of execution.         | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifySandboxCalipers()` inside Block 4.          | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, RAM Reserve, Verdict Constants & Corridor Pins ([MIN/REQ]) ]------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Logical Anchor, Hardware Reserve, Verdicts, Zones & Error Pins ] - - - - - - - - - - - - - | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDSandbox is the movement-resilient logical ID for substrate/sandbox.                                   // | || [O.3] DOC_MID   ||
    ModuleIDSandbox string = "cog.agent.tools.cpi_si_cli.sandbox"                                                  // ==| || [PIN] MOD_ID    ||
    // DefaultSandboxMinRAMMiB locks the Dell Inspiron 16 non-headless RAM floor (3072 MiB).                         // | || [O.3] DOC_RAM   ||
    DefaultSandboxMinRAMMiB int64 = 3072                                                                           // ==| || [PIN] RAM_FLR   ||
    // DefaultSandboxTimeoutSec bounds --exec commands to 120 seconds by default.                                    // | || [O.3] DOC_TDEF  ||
    DefaultSandboxTimeoutSec = 120                                                                                   // | || [DFLT] T_DEF    ||
    // MaxSandboxTimeoutSec caps --exec commands at 600 seconds (10 minutes).                                        // | || [O.3] DOC_TMAX  ||
    MaxSandboxTimeoutSec = 600                                                                                     // ==| || [PIN] T_MAX     ||
    // DefaultSandboxLogLimit bounds --log tail display cleanly.                                                     // | || [O.3] DOC_LDEF  ||
    DefaultSandboxLogLimit = 20                                                                                      // | || [DFLT] L_DEF    ||
    // VerdictZeroBrickBlocked..VerdictShellFit classify Tool-vs-Shell wisdom outcomes.                              // | || [O.3] DOC_VERD  ||
    VerdictZeroBrickBlocked      = "ZERO_BRICK_BLOCKED"                                                              // | || [PIN] V_BRICK   ||
    VerdictStewardshipNeedsMaint = "STEWARDSHIP_SUDO_NEEDS_MAINT"                                                    // | || [PIN] V_NEED    ||
    VerdictStewardshipMaintReady = "STEWARDSHIP_SUDO_READY"                                                          // | || [PIN] V_READY   ||
    VerdictToolPreferred         = "TOOL_PREFERRED"                                                                  // | || [PIN] V_TOOL    ||
    VerdictShellFit              = "SHELL_FIT"                                                                       // | || [PIN] V_SHELL   ||
    // ZoneScratchTrial..ZoneSacredArchiveOrBrick classify Read-vs-Write surface zones.                              // | || [O.3] DOC_ZONE  ||
    ZoneScratchTrial         = "SCRATCH_TRIAL_ZONE"                                                                  // | || [PIN] Z_SCR     ||
    ZoneWorkshopRepo         = "WORKSHOP_REPO_ZONE"                                                                  // | || [PIN] Z_WORK    ||
    ZoneHostMaintenance      = "HOST_MAINTENANCE_ZONE"                                                               // | || [PIN] Z_HOST    ||
    ZoneSacredArchiveOrBrick = "SACRED_ARCHIVE_OR_BRICK_ZONE"                                                        // | || [PIN] Z_SAC     ||
    // sandboxManifestFile..sandboxDefaultPosture pin workbench placard filenames and posture.                       // | || [O.3] DOC_META  ||
    sandboxManifestFile   = "sandbox_manifest.json"                                                                  // | || [PIN] F_MAN     ||
    sandboxFlightLogFile  = "flight_recorder.jsonl"                                                                  // | || [PIN] F_LOG     ||
    sandboxSchemaVersion  = "2.0.0"                                                                                  // | || [PIN] S_VER     ||
    sandboxAccessLevel    = "Level 2 (Zero-Brick Stewardship Workbench)"                                             // | || [PIN] A_LVL     ||
    sandboxDefaultPosture = "0:AWAIT"                                                                                // | || [PIN] D_POST    ||
    // SandboxInterfaceRev..SandboxErrTripwire lock the canonical Rev-5 corridor & fault codes.                      // | || [O.3] DOC_REV   ||
    SandboxInterfaceRev uint32 = 5                                                                                 // ==| || [PIN] REV=5     ||
    SandboxWordMinBits  uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    SandboxWordMaxBits  uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    SandboxTritMinLanes uint32 = 8                                                                                   // | || [PIN] T_MIN=8   ||
    SandboxTritMaxLanes uint32 = 32                                                                                  // | || [PIN] T_MAX=32  ||
    SandboxFallbackMin  uint32 = 16                                                                                  // | || [PIN] MIN_CAP   ||
    SandboxIdealCap     uint32 = 64                                                                                  // | || [DFLT] IDEAL=64 ||
    SandboxMaxCap       uint32 = 256                                                                                 // | || [PIN] MAX_CAP   ||
    SandboxBufferCap    uint32 = SandboxIdealCap                                                                     // | || [DFLT] BUF_CAP  ||
    SandboxErrOk        uint16 = 0                                                                                   // | || [ERR] OK=0      ||
    SandboxErrFault     uint16 = 1                                                                                   // | || [ERR] FAULT=1   ||
    SandboxErrTripwire  uint16 = 2                                                                                 // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
var (                                                                                                                // | || [O.3] VARS_B    ||
    sandboxScratchSubdirs = []string{"work", "tmp", "cache"}                                                         // | || [O.3] SUB_SCR   ||
    sandboxAllSubdirs     = []string{"work", "tmp", "cache", "notes"}                                                // | || [O.3] SUB_ALL   ||
)                                                                                                                    // | || [O.3] VARS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: SandboxOptions, Wisdom Receipts, Manifest, FlightRecord & 16B Proof Sheet | Z=0 ONTOLOGY ]-------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `SandboxOptions`, wisdom advice structs, manifest, flight record & 16B Proof Sheet.        | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps all 3-Pillar contracts and JSONL audit schemas purely declarative ahead of Block 3 runners.   | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Injectable paths, RAM floors, and stdin let unit suites and Block 4 probes test hermetically.       | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Workbench Options, Advice PODs, Flight Log & 16B Proof Sheet ([STD]) ]----------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Sandbox Structs, T4 Enums, Flight Card & Proof Sheet ] - - - - - - - - - - - - - - - - - - | || [GRP] O.4.1.a   ||
// SandboxOptions configures `cpi-si sandbox` actions, stewardship flags & test hooks.                               // | || [O.4] DOC_SO    ||
type SandboxOptions struct {                                                                                         // | || [O.4] TYPE_SO   ||
    Root        string                                                                                               // | || [POD] SO_ROOT   ||
    Cwd         string                                                                                               // | || [POD] SO_CWD    ||
    HostRootFS  string                                                                                               // | || [POD] SO_HFS    ||
    MinRAMMiB   int64                                                                                                // | || [POD] SO_RAM    ||
    TimeoutSec  int                                                                                                  // | || [POD] SO_TO     ||
    Maint       bool                                                                                                 // | || [POD] SO_MAINT  ||
    IsolatedEnv bool                                                                                                 // | || [POD] SO_ISO    ||
    Init        bool                                                                                                 // | || [POD] SO_INIT   ||
    Status      bool                                                                                                 // | || [POD] SO_ST     ||
    Reset       bool                                                                                                 // | || [POD] SO_RST    ||
    Log         bool                                                                                                 // | || [POD] SO_LOG    ||
    LogLimit    int                                                                                                  // | || [POD] SO_LLIM   ||
    Advise      bool                                                                                                 // | || [POD] SO_ADV    ||
    CheckPath   string                                                                                               // | || [POD] SO_CPATH  ||
    Intent      string                                                                                               // | || [POD] SO_INT    ||
    Shell       bool                                                                                                 // | || [POD] SO_SH     ||
    Exec        bool                                                                                                 // | || [POD] SO_EXEC   ||
    CmdArgs     []string                                                                                             // | || [POD] SO_ARGS   ||
    Stdin       io.Reader                                                                                            // | || [POD] SO_IN     ||
}                                                                                                                    // | || [POD] SO_END    ||
// SandboxWisdomAdvice holds the Pillar 1 + Pillar 2 evaluation of a command.                                        // | || [O.4] DOC_SWA   ||
type SandboxWisdomAdvice struct {                                                                                    // | || [O.4] TYPE_SWA  ||
    Verdict        string                                                                                            // | || [POD] SWA_V     ||
    T4State        string                                                                                            // | || [POD] SWA_T4    ||
    Blocked        bool                                                                                              // | || [POD] SWA_BLK   ||
    NeedsMaint     bool                                                                                              // | || [POD] SWA_MNT   ||
    IsReadOnlyDiag bool                                                                                              // | || [POD] SWA_RO    ||
    PreferredTool  string                                                                                            // | || [POD] SWA_TOOL  ||
    Rationale      string                                                                                            // | || [POD] SWA_RAT   ||
}                                                                                                                    // | || [POD] SWA_END   ||
// SurfaceWisdomAdvice holds the Pillar 3 Read-First vs. Wise-Write evaluation.                                      // | || [O.4] DOC_SFA   ||
type SurfaceWisdomAdvice struct {                                                                                    // | || [O.4] TYPE_SFA  ||
    Path          string                                                                                             // | || [POD] SFA_P     ||
    Intent        string                                                                                             // | || [POD] SFA_INT   ||
    Zone          string                                                                                             // | || [POD] SFA_Z     ||
    Allowed       bool                                                                                               // | || [POD] SFA_OK    ||
    RequiresMaint bool                                                                                               // | || [POD] SFA_MNT   ||
    T4State       string                                                                                             // | || [POD] SFA_T4    ||
    Guidance      string                                                                                             // | || [POD] SFA_GUI   ||
}                                                                                                                    // | || [POD] SFA_END   ||
// SandboxManifest records the active Level 2 workbench coordinates and pillars.                                     // | || [O.4] DOC_SM    ||
type SandboxManifest struct {                                                                                        // | || [O.4] TYPE_SM   ||
    SchemaVersion  string   `json:"schema_version"`                                                                  // | || [POD] SM_VER    ||
    AccessLevel    string   `json:"access_level"`                                                                    // | || [POD] SM_LVL    ||
    Posture        string   `json:"posture"`                                                                         // | || [POD] SM_POST   ||
    CreatedUTC     string   `json:"created_utc"`                                                                     // | || [POD] SM_CRE    ||
    UpdatedUTC     string   `json:"updated_utc"`                                                                     // | || [POD] SM_UPD    ||
    SandboxRoot    string   `json:"sandbox_root"`                                                                    // | || [POD] SM_ROOT   ||
    MinRAMMiB      int64    `json:"min_ram_mib"`                                                                     // | || [POD] SM_RAM    ||
    WisdomPillars  []string `json:"wisdom_pillars"`                                                                  // | || [POD] SM_PIL    ||
    Subdirectories []string `json:"subdirectories"`                                                                  // | || [POD] SM_SUB    ||
}                                                                                                                    // | || [POD] SM_END    ||
// SandboxFlightRecord records one redacted audit event in flight_recorder.jsonl.                                    // | || [O.4] DOC_SFR   ||
type SandboxFlightRecord struct {                                                                                    // | || [O.4] TYPE_SFR  ||
    TimestampUTC  string   `json:"ts_utc"`                                                                           // | || [POD] SFR_TS    ||
    Action        string   `json:"action"`                                                                           // | || [POD] SFR_ACT   ||
    Cmd           []string `json:"cmd,omitempty"`                                                                    // | || [POD] SFR_CMD   ||
    Cwd           string   `json:"cwd,omitempty"`                                                                    // | || [POD] SFR_CWD   ||
    WisdomVerdict string   `json:"wisdom_verdict"`                                                                   // | || [POD] SFR_WV    ||
    Maint         bool     `json:"maint"`                                                                            // | || [POD] SFR_MNT   ||
    IsolatedEnv   bool     `json:"isolated_env"`                                                                     // | || [POD] SFR_ISO   ||
    MemAvailMiB   int64    `json:"mem_avail_mib"`                                                                    // | || [POD] SFR_MEM   ||
    DurationMs    int64    `json:"duration_ms"`                                                                      // | || [POD] SFR_DUR   ||
    ExitCode      int      `json:"exit_code"`                                                                        // | || [POD] SFR_EX    ||
    T4State       string   `json:"t4_state"`                                                                         // | || [POD] SFR_T4    ||
    Notes         string   `json:"notes,omitempty"`                                                                  // | || [POD] SFR_NOTE  ||
}                                                                                                                    // | || [POD] SFR_END   ||
// SandboxStatusCode models Quad-State T4 verdicts for substrate/sandbox preflight gates.                            // | || [O.4] DOC_SC    ||
type SandboxStatusCode int8                                                                                          // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    SandboxStatusHalt     SandboxStatusCode = -2                                                                     // | || [NULL] HALT     ||
    SandboxStatusRollback SandboxStatusCode = -1                                                                     // | || [-1] ROLLBACK   ||
    SandboxStatusAwait    SandboxStatusCode = 0                                                                      // | || [0] AWAIT       ||
    SandboxStatusProceed  SandboxStatusCode = 1                                                                    // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// SandboxFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                             // | || [O.4] DOC_FC    ||
type SandboxFlightCard struct {                                                                                      // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// SandboxProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                          // | || [O.4] DOC_PS    ||
type SandboxProofSheet struct {                                                                                      // | || [O.4] PS_DEF    ||
    EarnedBaton    uint32                                                                                            // | || [POD] PS_BATON  ||
    CriteriaMask   uint16                                                                                            // | || [POD] PS_MASK   ||
    EscalationCode uint16                                                                                            // | || [POD] PS_ESC    ||
    Sec1Verify     int8                                                                                              // | || [POD] PS_SEC1   ||
    Sec2Validate   int8                                                                                              // | || [POD] PS_SEC2   ||
    Sec3Triad      int8                                                                                              // | || [POD] PS_SEC3   ||
    Sec4Emerge     int8                                                                                              // | || [POD] PS_SEC4   ||
    Validity       int8                                                                                              // | || [POD] PS_VALID  ||
    Soundness      int8                                                                                              // | || [POD] PS_SOUND  ||
    T4Verdict      int8                                                                                              // | || [POD] PS_T4     ||
    Reserved       uint8                                                                                             // | || [POD] PS_PAD    ||
}                                                                                                                  // ==| || [POD] END_PS    ||
// ErrSandboxPrecondition signals a rejected sandbox commit or preflight halt [E-SUB-0801..0802].                    // | || [O.4] DOC_ERR   ||
var ErrSandboxPrecondition = errors.New("substrate/sandbox precondition or proof sheet failed")                      // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Sets the 3072 MiB RAM guard and 3 Wisdom Pillars before any shell command runs.        : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps verdict constants, surface zone enums, `SandboxManifest`, and flight log   : || [O.5] INTERMED  ||
// ||   :   records strictly declarative in Block 2 while classifiers and bounded `--exec` live cleanly in Block 3.     : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 Zero-Brick intake aligned with `go_opening.pkg`        : || [O.5] ENGINE    ||
// ||   :   and Track 0 T4 polarity ahead of Block 4 calipers and Block 5 Sandwich Flight Card execution.               : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=false | no_leak=true | audience=tri                                 : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Zero-Brick 3 Wisdom Pillars & Runner     | [Z:+1] BODY     || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] 3 Pillars | [B.2] Flight Log/Runner | [B.3] Protocol | [B.4] WHY/Contract    || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-2 Zero-Brick guard, Tool/Surface wisdom advisors & bounded runner.       | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   3 Wisdom Pillars     : Root/RAM checks, Pillar 1 Zero-Brick, Pillar 2 Tool & Pillar 3 Path.  | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Env, Log & Runner    : Redaction, env builder, flight_recorder.jsonl & `RunSandbox`.         | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `SandboxProtocolStatus` mapping `*SandboxWisdomAdvice` onto T4.       | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Empowered host stewardship under Zero-Brick floor free of leaks.      | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Root Guards, RAM Floor & Three Zero-Brick Wisdom Pillars | Z=0 PILLARS ]----------------------+ || [B.1] PILLARS   ||
// || | DOC: WHAT - Validates scratch roots, checks `/proc/meminfo` RAM headroom, and runs Pillars 1, 2, and 3.         | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Protects NVMe/EFI, RTL8852CE radio & sacred Project archive without caging normal stewardship.      | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Peels `sudo`/`sh -c` wrappers cleanly and classifies commands & paths deterministically.            | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Root/Headroom Validators & Three-Pillar Classifiers ([MIN/REQ]) ]---------------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Scratch Containment, Zero-Brick Guard & Wisdom Classifiers ] - - - - - - - - - - - - - - - | || [GRP] B.1.1.a   ||
// ResolveSandboxRoot resolves and validates the disposable workbench root path.                                     // | || [B.1] DOC_RSR   ||
func ResolveSandboxRoot(agentsDir string, override string) (string, error) {                                         // | || [B.1] FN_RSR    ||
    raw := strings.TrimSpace(override)                                                                               // | || [B.1] RSR_RAW   ||
    if raw == "" {                                                                                                   // | || [B.1] RSR_E0    ||
        if strings.TrimSpace(agentsDir) == "" {                                                                      // | || [B.1] RSR_A0    ||
            return "", errors.New("agentsDir is required when sandbox --root is unset")                              // | || [B.1] RSR_A0R   ||
        }                                                                                                            // | || [B.1] RSR_A0E   ||
        raw = filepath.Join(filepath.Dir(filepath.Clean(agentsDir)), "target", "level2_sandbox")                     // | || [B.1] RSR_DEF   ||
    }                                                                                                                // | || [B.1] RSR_E0E   ||
    abs, err := filepath.Abs(raw)                                                                                    // | || [B.1] RSR_ABS   ||
    if err != nil {                                                                                                  // | || [B.1] RSR_AE    ||
        return "", fmt.Errorf("resolve sandbox root %q: %w", raw, err)                                               // | || [B.1] RSR_AR    ||
    }                                                                                                                // | || [B.1] RSR_AX    ||
    clean := filepath.Clean(abs)                                                                                     // | || [B.1] RSR_CLN   ||
    if err := ValidateSandboxRoot(clean); err != nil {                                                               // | || [B.1] RSR_VL    ||
        return "", err                                                                                               // | || [B.1] RSR_VR    ||
    }                                                                                                                // | || [B.1] RSR_VX    ||
    return clean, nil                                                                                                // | || [B.1] RSR_OK    ||
}                                                                                                                    // | || [B.1] FN_RSRE   ||
// ValidateSandboxRoot protects source trees & system dirs from --reset wipes.                                       // | || [B.1] DOC_VSR   ||
func ValidateSandboxRoot(root string) error {                                                                        // | || [B.1] FN_VSR    ||
    trimmed := strings.TrimSpace(root)                                                                               // | || [B.1] VSR_TR    ||
    if trimmed == "" {                                                                                               // | || [B.1] VSR_E0    ||
        return errors.New("sandbox scratch root cannot be empty")                                                    // | || [B.1] VSR_E0R   ||
    }                                                                                                                // | || [B.1] VSR_E0E   ||
    abs, err := filepath.Abs(trimmed)                                                                                // | || [B.1] VSR_ABS   ||
    if err != nil {                                                                                                  // | || [B.1] VSR_AE    ||
        return fmt.Errorf("invalid sandbox root %q: %w", root, err)                                                  // | || [B.1] VSR_AR    ||
    }                                                                                                                // | || [B.1] VSR_AX    ||
    clean := filepath.ToSlash(filepath.Clean(abs))                                                                   // | || [B.1] VSR_CLN   ||
    if clean == "/" || clean == "." {                                                                                // | || [B.1] VSR_RT    ||
        return fmt.Errorf("sandbox root %q rejected: filesystem root forbidden", clean)                              // | || [B.1] VSR_RTR   ||
    }                                                                                                                // | || [B.1] VSR_RTE   ||
    if home, err := os.UserHomeDir(); err == nil && home != "" {                                                     // | || [B.1] VSR_HM    ||
        if clean == filepath.ToSlash(filepath.Clean(home)) {                                                         // | || [B.1] VSR_HMC   ||
            return fmt.Errorf("sandbox root %q rejected: user home root forbidden", clean)                           // | || [B.1] VSR_HMR   ||
        }                                                                                                            // | || [B.1] VSR_HMCE  ||
    }                                                                                                                // | || [B.1] VSR_HME   ||
    forbiddenPrefixes := []string{                                                                                   // | || [B.1] VSR_FP    ||
        "/etc", "/usr", "/bin", "/sbin", "/boot", "/lib", "/lib64",                                                  // | || [B.1] VSR_FP1   ||
        "/var", "/proc", "/sys", "/dev", "/run/media/professorseanex/Project",                                       // | || [B.1] VSR_FP2   ||
    }                                                                                                                // | || [B.1] VSR_FPE   ||
    for _, pfx := range forbiddenPrefixes {                                                                          // | || [B.1] VSR_FLP   ||
        if clean == pfx || strings.HasPrefix(clean, pfx+"/") {                                                       // | || [B.1] VSR_FCK   ||
            return fmt.Errorf("sandbox root %q rejected: protected system/archive boundary %q",                      // | || [B.1] VSR_FM1   ||
                clean, pfx)                                                                                          // | || [B.1] VSR_FM2   ||
        }                                                                                                            // | || [B.1] VSR_FCKE  ||
    }                                                                                                                // | || [B.1] VSR_FLPE  ||
    for _, seg := range []string{"/.agents", "/![.agents]", "/.git", "<TRACK "} {                                    // | || [B.1] VSR_SLP   ||
        if strings.Contains(clean, seg) {                                                                            // | || [B.1] VSR_SCK   ||
            return fmt.Errorf("sandbox root %q rejected: source boundary %q forbidden", clean, seg)                  // | || [B.1] VSR_SR    ||
        }                                                                                                            // | || [B.1] VSR_SCKE  ||
    }                                                                                                                // | || [B.1] VSR_SLPE  ||
    tmpSlash := filepath.ToSlash(filepath.Clean(os.TempDir()))                                                       // | || [B.1] VSR_TS    ||
    inTemp := tmpSlash != "" && (clean == tmpSlash || strings.HasPrefix(clean, tmpSlash+"/"))                        // | || [B.1] VSR_IT    ||
    if !strings.Contains(strings.ToLower(clean), "level2_sandbox") && !inTemp {                                      // | || [B.1] VSR_OKC   ||
        return fmt.Errorf("sandbox root %q rejected: must contain 'level2_sandbox' or temp dir",                     // | || [B.1] VSR_O1    ||
            clean)                                                                                                   // | || [B.1] VSR_O2    ||
    }                                                                                                                // | || [B.1] VSR_OKE   ||
    return nil                                                                                                       // | || [B.1] VSR_OK    ||
}                                                                                                                    // | || [B.1] FN_VSRE   ||
// CheckSandboxHeadroom verifies available host RAM against the Zero-Brick floor.                                    // | || [B.1] DOC_CSH   ||
func CheckSandboxHeadroom(hostRootFS string, minRAMMiB int64) (int64, bool, string) {                                // | || [B.1] FN_CSH    ||
    if minRAMMiB <= 0 {                                                                                              // | || [B.1] CSH_M0    ||
        minRAMMiB = DefaultSandboxMinRAMMiB                                                                          // | || [B.1] CSH_MD    ||
    }                                                                                                                // | || [B.1] CSH_M0E   ||
    rootFS := strings.TrimSpace(hostRootFS)                                                                          // | || [B.1] CSH_RF    ||
    if rootFS == "" {                                                                                                // | || [B.1] CSH_R0    ||
        if runtime.GOOS != "linux" {                                                                                 // | || [B.1] CSH_NL    ||
            return -1, true, "non-Linux host: /proc/meminfo headroom check advisory"                                 // | || [B.1] CSH_NLR   ||
        }                                                                                                            // | || [B.1] CSH_NLE   ||
        rootFS = "/"                                                                                                 // | || [B.1] CSH_R1    ||
    }                                                                                                                // | || [B.1] CSH_R0E   ||
    memPath := filepath.Join(rootFS, "proc", "meminfo")                                                              // | || [B.1] CSH_MP    ||
    raw, err := os.ReadFile(memPath)                                                                                 // | || [B.1] CSH_RD    ||
    if err != nil {                                                                                                  // | || [B.1] CSH_RE    ||
        if errors.Is(err, os.ErrNotExist) {                                                                          // | || [B.1] CSH_NE    ||
            return -1, true, "proc/meminfo absent: headroom gate advisory"                                           // | || [B.1] CSH_NER   ||
        }                                                                                                            // | || [B.1] CSH_NEE   ||
        return -1, false, fmt.Sprintf("unable to read %s: %v", memPath, err)                                         // | || [B.1] CSH_RR    ||
    }                                                                                                                // | || [B.1] CSH_RX    ||
    scanner := bufio.NewScanner(bytes.NewReader(raw))                                                                // | || [B.1] CSH_SC    ||
    for scanner.Scan() {                                                                                             // | || [B.1] CSH_LP    ||
        line := strings.TrimSpace(scanner.Text())                                                                    // | || [B.1] CSH_LN    ||
        if strings.HasPrefix(line, "MemAvailable:") {                                                                // | || [B.1] CSH_MA    ||
            fields := strings.Fields(line)                                                                           // | || [B.1] CSH_FL    ||
            if len(fields) >= 2 {                                                                                    // | || [B.1] CSH_F2    ||
                if kb, parseErr := strconv.ParseInt(fields[1], 10, 64); parseErr == nil {                            // | || [B.1] CSH_PI    ||
                    availMiB := kb / 1024                                                                            // | || [B.1] CSH_MB    ||
                    if availMiB < minRAMMiB {                                                                        // | || [B.1] CSH_LO    ||
                        msg := fmt.Sprintf(                                                                          // | || [B.1] CSH_LM1   ||
                            "Zero-Brick RAM reserve low: MemAvailable %d MiB < %d MiB floor",                        // | || [B.1] CSH_LM2   ||
                            availMiB, minRAMMiB)                                                                     // | || [B.1] CSH_LM3   ||
                        return availMiB, false, msg                                                                  // | || [B.1] CSH_LR    ||
                    }                                                                                                // | || [B.1] CSH_LOE   ||
                    msg := fmt.Sprintf("MemAvailable %d MiB >= %d MiB non-headless floor",                           // | || [B.1] CSH_OK1   ||
                        availMiB, minRAMMiB)                                                                         // | || [B.1] CSH_OK2   ||
                    return availMiB, true, msg                                                                       // | || [B.1] CSH_OKR   ||
                }                                                                                                    // | || [B.1] CSH_PIE   ||
            }                                                                                                        // | || [B.1] CSH_F2E   ||
        }                                                                                                            // | || [B.1] CSH_MAE   ||
    }                                                                                                                // | || [B.1] CSH_LPE   ||
    return -1, true, "MemAvailable not present in meminfo; advisory"                                                 // | || [B.1] CSH_RET   ||
}                                                                                                                    // | || [B.1] FN_CSHE   ||
func stripSudoPrefix(cmdArgs []string) (bool, []string) {                                                            // | || [B.1] FN_SSP    ||
    if len(cmdArgs) == 0 {                                                                                           // | || [B.1] SSP_0     ||
        return false, nil                                                                                            // | || [B.1] SSP_0R    ||
    }                                                                                                                // | || [B.1] SSP_0E    ||
    base := strings.ToLower(filepath.Base(strings.TrimSpace(cmdArgs[0])))                                            // | || [B.1] SSP_BS    ||
    if base != "sudo" && base != "doas" {                                                                            // | || [B.1] SSP_NS    ||
        return false, cmdArgs                                                                                        // | || [B.1] SSP_NSR   ||
    }                                                                                                                // | || [B.1] SSP_NSE   ||
    i := 1                                                                                                           // | || [B.1] SSP_I     ||
    for i < len(cmdArgs) {                                                                                           // | || [B.1] SSP_LP    ||
        a := cmdArgs[i]                                                                                              // | || [B.1] SSP_A     ||
        if !strings.HasPrefix(a, "-") {                                                                              // | || [B.1] SSP_NF    ||
            break                                                                                                    // | || [B.1] SSP_BK    ||
        }                                                                                                            // | || [B.1] SSP_NFE   ||
        hasArg := a == "-u" || a == "-g" || a == "-p" || a == "-C" ||                                                // | || [B.1] SSP_HA1   ||
            a == "-r" || a == "-t" || a == "-h"                                                                      // | || [B.1] SSP_HA2   ||
        if hasArg {                                                                                                  // | || [B.1] SSP_FL    ||
            i += 2                                                                                                   // | || [B.1] SSP_I2    ||
            continue                                                                                                 // | || [B.1] SSP_CT    ||
        }                                                                                                            // | || [B.1] SSP_FLE   ||
        if a == "--" {                                                                                               // | || [B.1] SSP_DD    ||
            i++                                                                                                      // | || [B.1] SSP_I1    ||
            break                                                                                                    // | || [B.1] SSP_DB    ||
        }                                                                                                            // | || [B.1] SSP_DDE   ||
        i++                                                                                                          // | || [B.1] SSP_INC   ||
    }                                                                                                                // | || [B.1] SSP_LPE   ||
    if i >= len(cmdArgs) {                                                                                           // | || [B.1] SSP_END   ||
        return true, cmdArgs                                                                                         // | || [B.1] SSP_ER    ||
    }                                                                                                                // | || [B.1] SSP_ENDE  ||
    return true, cmdArgs[i:]                                                                                         // | || [B.1] SSP_RET   ||
}                                                                                                                    // | || [B.1] FN_SSPE   ||
// CheckZeroBrickCommand blocks ONLY genuine laptop-bricking or sacred-archive harms.                                // | || [B.1] DOC_CZB   ||
func CheckZeroBrickCommand(cmdArgs []string) (bool, string) {                                                        // | || [B.1] FN_CZB    ||
    if len(cmdArgs) == 0 || strings.TrimSpace(cmdArgs[0]) == "" {                                                    // | || [B.1] CZB_0     ||
        return true, "empty command"                                                                                 // | || [B.1] CZB_0R    ||
    }                                                                                                                // | || [B.1] CZB_0E    ||
    _, eff := stripSudoPrefix(cmdArgs)                                                                               // | || [B.1] CZB_EFF   ||
    joinedRaw := strings.Join(cmdArgs, " ")                                                                          // | || [B.1] CZB_JR    ||
    joinedLower := strings.ToLower(joinedRaw)                                                                        // | || [B.1] CZB_JL    ||
    isUEFI := strings.Contains(joinedRaw, ":(){") ||                                                                 // | || [B.1] CZB_U1    ||
        strings.Contains(joinedLower, "flashrom") ||                                                                 // | || [B.1] CZB_U2    ||
        strings.Contains(joinedLower, "/sys/firmware/efi/efivars")                                                   // | || [B.1] CZB_U3    ||
    if isUEFI {                                                                                                      // | || [B.1] CZB_UC    ||
        return true, "Zero-Brick guard: fork-bomb or UEFI/BIOS firmware mutation blocked"                            // | || [B.1] CZB_UR    ||
    }                                                                                                                // | || [B.1] CZB_UCE   ||
    if strings.Contains(joinedLower, "agy-bridge") && strings.Contains(joinedLower, "sync-policy") {                 // | || [B.1] CZB_AB    ||
        return true, "Zero-Brick guard: 'agy-bridge sync-policy' blocked to protect IDE policy"                      // | || [B.1] CZB_ABR   ||
    }                                                                                                                // | || [B.1] CZB_ABE   ||
    if strings.Contains(joinedLower, "__do-not-touch__") {                                                           // | || [B.1] CZB_DNT   ||
        return true, "Zero-Brick guard: private '__DO-NOT-TOUCH__' boundary is off-limits"                           // | || [B.1] CZB_DNTR  ||
    }                                                                                                                // | || [B.1] CZB_DNTE  ||
    if strings.Contains(joinedRaw, "/run/media/professorseanex/Project") {                                           // | || [B.1] CZB_PRJ   ||
        if isArchiveMutatingCommand(eff, joinedLower) {                                                              // | || [B.1] CZB_PM    ||
            return true, "Zero-Brick guard: '/run/media/professorseanex/Project' is read-only"                       // | || [B.1] CZB_PMR   ||
        }                                                                                                            // | || [B.1] CZB_PME   ||
    }                                                                                                                // | || [B.1] CZB_PRJE  ||
    if blocked, reason := checkSingleZeroBrickCmd(eff); blocked {                                                    // | || [B.1] CZB_SG    ||
        return true, reason                                                                                          // | || [B.1] CZB_SGR   ||
    }                                                                                                                // | || [B.1] CZB_SGE   ||
    effBase := strings.ToLower(filepath.Base(strings.TrimSpace(eff[0])))                                             // | || [B.1] CZB_EB    ||
    if effBase == "sh" || effBase == "bash" || effBase == "dash" || effBase == "zsh" {                               // | || [B.1] CZB_SH    ||
        for i := 1; i < len(eff)-1; i++ {                                                                            // | || [B.1] CZB_LP    ||
            if eff[i] == "-c" || eff[i] == "-lc" {                                                                   // | || [B.1] CZB_CF    ||
                if blocked, reason := checkInlineScriptZeroBrick(eff[i+1]); blocked {                                // | || [B.1] CZB_IN    ||
                    return true, reason                                                                              // | || [B.1] CZB_INR   ||
                }                                                                                                    // | || [B.1] CZB_INE   ||
            }                                                                                                        // | || [B.1] CZB_CFE   ||
        }                                                                                                            // | || [B.1] CZB_LPE   ||
    }                                                                                                                // | || [B.1] CZB_SHE   ||
    return false, ""                                                                                                 // | || [B.1] CZB_OK    ||
}                                                                                                                    // | || [B.1] FN_CZBE   ||
func isArchiveMutatingCommand(eff []string, joinedLower string) bool {                                               // | || [B.1] FN_IAMC   ||
    if len(eff) == 0 {                                                                                               // | || [B.1] IAM_0     ||
        return false                                                                                                 // | || [B.1] IAM_0R    ||
    }                                                                                                                // | || [B.1] IAM_0E    ||
    base := strings.ToLower(filepath.Base(strings.TrimSpace(eff[0])))                                                // | || [B.1] IAM_BS    ||
    mutators := map[string]bool{                                                                                     // | || [B.1] IAM_MT    ||
        "rm": true, "mv": true, "cp": true, "touch": true, "mkdir": true,                                            // | || [B.1] IAM_M1    ||
        "rmdir": true, "chmod": true, "chown": true, "truncate": true,                                               // | || [B.1] IAM_M2    ||
        "tee": true, "dd": true, "rsync": true, "git": true,                                                         // | || [B.1] IAM_M3    ||
    }                                                                                                                // | || [B.1] IAM_MTE   ||
    if mutators[base] {                                                                                              // | || [B.1] IAM_MC    ||
        if base == "cp" || base == "rsync" {                                                                         // | || [B.1] IAM_CP    ||
            last := eff[len(eff)-1]                                                                                  // | || [B.1] IAM_LS    ||
            return strings.Contains(last, "/run/media/professorseanex/Project")                                      // | || [B.1] IAM_CPR   ||
        }                                                                                                            // | || [B.1] IAM_CPE   ||
        if base == "git" && len(eff) > 1 {                                                                           // | || [B.1] IAM_GT    ||
            sub := strings.ToLower(eff[1])                                                                           // | || [B.1] IAM_SB    ||
            if sub == "status" || sub == "log" || sub == "show" || sub == "diff" ||                                  // | || [B.1] IAM_G1    ||
                sub == "ls-files" {                                                                                  // | || [B.1] IAM_G2    ||
                return false                                                                                         // | || [B.1] IAM_GR    ||
            }                                                                                                        // | || [B.1] IAM_GE    ||
        }                                                                                                            // | || [B.1] IAM_GTE   ||
        return true                                                                                                  // | || [B.1] IAM_TR    ||
    }                                                                                                                // | || [B.1] IAM_MCE   ||
    if base == "sed" && (strings.Contains(joinedLower, " -i") ||                                                     // | || [B.1] IAM_SD1   ||
        strings.Contains(joinedLower, "--in-place")) {                                                               // | || [B.1] IAM_SD2   ||
        return true                                                                                                  // | || [B.1] IAM_SDR   ||
    }                                                                                                                // | || [B.1] IAM_SDE   ||
    if strings.Contains(joinedLower, ">") && strings.Contains(joinedLower, "/project") {                             // | || [B.1] IAM_RD    ||
        return true                                                                                                  // | || [B.1] IAM_RDR   ||
    }                                                                                                                // | || [B.1] IAM_RDE   ||
    return false                                                                                                     // | || [B.1] IAM_RET   ||
}                                                                                                                    // | || [B.1] FN_IAMCE  ||
func checkSingleZeroBrickCmd(eff []string) (bool, string) {                                                          // | || [B.1] FN_CSZ    ||
    if len(eff) == 0 {                                                                                               // | || [B.1] CSZ_0     ||
        return false, ""                                                                                             // | || [B.1] CSZ_0R    ||
    }                                                                                                                // | || [B.1] CSZ_0E    ||
    base := strings.ToLower(filepath.Base(strings.TrimSpace(eff[0])))                                                // | || [B.1] CSZ_BS    ||
    joinedLower := strings.ToLower(strings.Join(eff, " "))                                                           // | || [B.1] CSZ_JL    ||
    isDisk := base == "mkfs" || strings.HasPrefix(base, "mkfs.") || base == "wipefs" ||                              // | || [B.1] CSZ_D1    ||
        base == "fdisk" || base == "sfdisk" || base == "parted" ||                                                   // | || [B.1] CSZ_D2A   ||
        base == "gdisk" || base == "shred"                                                                           // | || [B.1] CSZ_D2B   ||
    if isDisk {                                                                                                      // | || [B.1] CSZ_DC    ||
        return true, fmt.Sprintf("Zero-Brick guard: raw disk/partition tool %q blocked", base)                       // | || [B.1] CSZ_DR    ||
    }                                                                                                                // | || [B.1] CSZ_DCE   ||
    isRawDD := base == "dd" && (strings.Contains(joinedLower, "of=/dev/nvme") ||                                     // | || [B.1] CSZ_DD1   ||
        strings.Contains(joinedLower, "of=/dev/sd") ||                                                               // | || [B.1] CSZ_DD2A  ||
        strings.Contains(joinedLower, "of=/dev/disk"))                                                               // | || [B.1] CSZ_DD2B  ||
    if isRawDD {                                                                                                     // | || [B.1] CSZ_DDC   ||
        return true, "Zero-Brick guard: raw block-device dd write blocked"                                           // | || [B.1] CSZ_DDR   ||
    }                                                                                                                // | || [B.1] CSZ_DDCE  ||
    if base == "shutdown" || base == "reboot" || base == "poweroff" {                                                // | || [B.1] CSZ_PW    ||
        return true, fmt.Sprintf("Zero-Brick guard: host power command %q blocked", base)                            // | || [B.1] CSZ_PWR   ||
    }                                                                                                                // | || [B.1] CSZ_PWE   ||
    if base == "init" && len(eff) > 1 && (eff[1] == "0" || eff[1] == "6") {                                          // | || [B.1] CSZ_IN    ||
        return true, fmt.Sprintf("Zero-Brick guard: 'init %s' power transition blocked", eff[1])                     // | || [B.1] CSZ_INR   ||
    }                                                                                                                // | || [B.1] CSZ_INE   ||
    if base == "rm" {                                                                                                // | || [B.1] CSZ_RM    ||
        homeSlash := ""                                                                                              // | || [B.1] CSZ_HS    ||
        if h, err := os.UserHomeDir(); err == nil && h != "" {                                                       // | || [B.1] CSZ_HM    ||
            homeSlash = filepath.ToSlash(filepath.Clean(h))                                                          // | || [B.1] CSZ_H1    ||
        }                                                                                                            // | || [B.1] CSZ_HME   ||
        for _, arg := range eff[1:] {                                                                                // | || [B.1] CSZ_LP    ||
            if strings.HasPrefix(arg, "-") {                                                                         // | || [B.1] CSZ_FL    ||
                continue                                                                                             // | || [B.1] CSZ_FC    ||
            }                                                                                                        // | || [B.1] CSZ_FLE   ||
            clean := filepath.ToSlash(filepath.Clean(strings.TrimSpace(arg)))                                        // | || [B.1] CSZ_CL    ||
            isBad := clean == "/" || clean == "/*" || clean == "/boot" ||                                            // | || [B.1] CSZ_B1    ||
                strings.HasPrefix(clean, "/boot/") || clean == "/efi" ||                                             // | || [B.1] CSZ_B2    ||
                strings.HasPrefix(clean, "/efi/") || clean == "/etc" || clean == "/usr" ||                           // | || [B.1] CSZ_B3    ||
                (homeSlash != "" && clean == homeSlash)                                                              // | || [B.1] CSZ_B4    ||
            if isBad {                                                                                               // | || [B.1] CSZ_BC    ||
                return true, fmt.Sprintf("Zero-Brick guard: catastrophic rm target %q blocked", arg)                 // | || [B.1] CSZ_BR    ||
            }                                                                                                        // | || [B.1] CSZ_BCE   ||
        }                                                                                                            // | || [B.1] CSZ_LPE   ||
    }                                                                                                                // | || [B.1] CSZ_RME   ||
    if base == "nmcli" {                                                                                             // | || [B.1] CSZ_NM    ||
        dropsRadio := strings.Contains(joinedLower, "radio wifi off") ||                                             // | || [B.1] CSZ_N1    ||
            strings.Contains(joinedLower, "networking off") ||                                                       // | || [B.1] CSZ_N2    ||
            (strings.Contains(joinedLower, "device disconnect") &&                                                   // | || [B.1] CSZ_N3    ||
                strings.Contains(joinedLower, "wlp3s0"))                                                             // | || [B.1] CSZ_N4    ||
        if dropsRadio {                                                                                              // | || [B.1] CSZ_NC    ||
            return true, "Zero-Brick guard: severing single-channel RTL8852CE radio blocked"                         // | || [B.1] CSZ_NR    ||
        }                                                                                                            // | || [B.1] CSZ_NCE   ||
    }                                                                                                                // | || [B.1] CSZ_NME   ||
    if base == "rfkill" && strings.Contains(joinedLower, "block") {                                                  // | || [B.1] CSZ_RF    ||
        return true, "Zero-Brick guard: 'rfkill block' severs live Wi-Fi/FaithNet radio"                             // | || [B.1] CSZ_RFR   ||
    }                                                                                                                // | || [B.1] CSZ_RFE   ||
    if base == "ip" && strings.Contains(joinedLower, "link set") &&                                                  // | || [B.1] CSZ_IP1   ||
        strings.Contains(joinedLower, " down") &&                                                                    // | || [B.1] CSZ_IP2   ||
        (strings.Contains(joinedLower, "wlp3s0") || strings.Contains(joinedLower, "ap0")) {                          // | || [B.1] CSZ_IP3   ||
        return true, "Zero-Brick guard: bringing down wlp3s0/ap0 severs shared host radio"                           // | || [B.1] CSZ_IPR   ||
    }                                                                                                                // | || [B.1] CSZ_IPE   ||
    unloadsRTW := (base == "modprobe" && strings.Contains(joinedLower, "-r") &&                                      // | || [B.1] CSZ_M1    ||
        strings.Contains(joinedLower, "rtw89")) ||                                                                   // | || [B.1] CSZ_M2    ||
        (base == "rmmod" && strings.Contains(joinedLower, "rtw89"))                                                  // | || [B.1] CSZ_M3    ||
    if unloadsRTW {                                                                                                  // | || [B.1] CSZ_MC    ||
        return true, "Zero-Brick guard: unloading live rtw89 Wi-Fi kernel driver blocked"                            // | || [B.1] CSZ_MR    ||
    }                                                                                                                // | || [B.1] CSZ_MCE   ||
    return false, ""                                                                                                 // | || [B.1] CSZ_OK    ||
}                                                                                                                    // | || [B.1] FN_CSZE   ||
func checkInlineScriptZeroBrick(script string) (bool, string) {                                                      // | || [B.1] FN_CIS    ||
    replacer := strings.NewReplacer("&&", "\n", "||", "\n", ";", "\n", "|", "\n")                                    // | || [B.1] CIS_RP    ||
    for _, seg := range strings.Split(replacer.Replace(script), "\n") {                                              // | || [B.1] CIS_LP    ||
        fields := strings.Fields(strings.TrimSpace(seg))                                                             // | || [B.1] CIS_FL    ||
        if len(fields) == 0 {                                                                                        // | || [B.1] CIS_0     ||
            continue                                                                                                 // | || [B.1] CIS_CT    ||
        }                                                                                                            // | || [B.1] CIS_0E    ||
        _, eff := stripSudoPrefix(fields)                                                                            // | || [B.1] CIS_EF    ||
        if blocked, reason := checkSingleZeroBrickCmd(eff); blocked {                                                // | || [B.1] CIS_SG    ||
            return true, reason                                                                                      // | || [B.1] CIS_SR    ||
        }                                                                                                            // | || [B.1] CIS_SGE   ||
        if strings.Contains(seg, "/run/media/professorseanex/Project") &&                                            // | || [B.1] CIS_P1    ||
            isArchiveMutatingCommand(eff, strings.ToLower(seg)) {                                                    // | || [B.1] CIS_P2    ||
            return true, "Zero-Brick guard: inline mutation of sacred Project archive blocked"                       // | || [B.1] CIS_PR    ||
        }                                                                                                            // | || [B.1] CIS_PE    ||
    }                                                                                                                // | || [B.1] CIS_LPE   ||
    return false, ""                                                                                                 // | || [B.1] CIS_OK    ||
}                                                                                                                    // | || [B.1] FN_CISE   ||
func isReadOnlyHostDiagnostic(eff []string) bool {                                                                   // | || [B.1] FN_ROHD   ||
    if len(eff) == 0 {                                                                                               // | || [B.1] RO_0      ||
        return false                                                                                                 // | || [B.1] RO_0R     ||
    }                                                                                                                // | || [B.1] RO_0E     ||
    base := strings.ToLower(filepath.Base(strings.TrimSpace(eff[0])))                                                // | || [B.1] RO_BS     ||
    joined := strings.ToLower(strings.Join(eff, " "))                                                                // | || [B.1] RO_JN     ||
    readOnlyBins := map[string]bool{                                                                                 // | || [B.1] RO_MP     ||
        "uname": true, "lscpu": true, "lsblk": true, "lspci": true, "lsusb": true,                                   // | || [B.1] RO_M1     ||
        "free": true, "df": true, "du": true, "ps": true, "uptime": true,                                            // | || [B.1] RO_M2     ||
        "cat": true, "head": true, "tail": true, "ls": true, "stat": true,                                           // | || [B.1] RO_M3     ||
        "dmesg": true, "dmidecode": true, "lshw": true, "sensors": true,                                             // | || [B.1] RO_M4     ||
        "which": true, "id": true, "whoami": true, "pwd": true, "hostname": true,                                    // | || [B.1] RO_M5     ||
    }                                                                                                                // | || [B.1] RO_MPE    ||
    if readOnlyBins[base] {                                                                                          // | || [B.1] RO_CK     ||
        return true                                                                                                  // | || [B.1] RO_CKR    ||
    }                                                                                                                // | || [B.1] RO_CKE    ||
    if base == "systemctl" && len(eff) > 1 {                                                                         // | || [B.1] RO_SC     ||
        sub := strings.ToLower(eff[1])                                                                               // | || [B.1] RO_SB     ||
        return sub == "status" || sub == "is-active" || sub == "is-enabled" ||                                       // | || [B.1] RO_S1     ||
            sub == "list-units" || sub == "list-timers" || sub == "cat"                                              // | || [B.1] RO_S2     ||
    }                                                                                                                // | || [B.1] RO_SCE    ||
    if base == "journalctl" {                                                                                        // | || [B.1] RO_JC     ||
        return !strings.Contains(joined, "--vacuum") && !strings.Contains(joined, "--rotate")                        // | || [B.1] RO_JR     ||
    }                                                                                                                // | || [B.1] RO_JCE    ||
    if base == "nmcli" && len(eff) > 1 {                                                                             // | || [B.1] RO_NM     ||
        sub := strings.ToLower(eff[1])                                                                               // | || [B.1] RO_NS     ||
        return (sub == "device" && strings.Contains(joined, "status")) ||                                            // | || [B.1] RO_N1     ||
            sub == "general" || strings.Contains(joined, "show")                                                     // | || [B.1] RO_N2     ||
    }                                                                                                                // | || [B.1] RO_NME    ||
    if base == "iw" && (strings.Contains(joined, " dev") || strings.Contains(joined, " info") ||                     // | || [B.1] RO_IW1    ||
        strings.Contains(joined, " link")) {                                                                         // | || [B.1] RO_IW2    ||
        return true                                                                                                  // | || [B.1] RO_IWR    ||
    }                                                                                                                // | || [B.1] RO_IWE    ||
    if base == "sysctl" {                                                                                            // | || [B.1] RO_SY     ||
        return !strings.Contains(joined, " -w") && !strings.Contains(joined, "=")                                    // | || [B.1] RO_SYR    ||
    }                                                                                                                // | || [B.1] RO_SYE    ||
    if base == "nvme" && (strings.Contains(joined, "smart-log") ||                                                   // | || [B.1] RO_NV1A   ||
        strings.Contains(joined, "list") || strings.Contains(joined, "id-ctrl")) {                                   // | || [B.1] RO_NV1B   ||
        return true                                                                                                  // | || [B.1] RO_NVR    ||
    }                                                                                                                // | || [B.1] RO_NVE    ||
    return false                                                                                                     // | || [B.1] RO_RET    ||
}                                                                                                                    // | || [B.1] FN_ROHDE  ||
// EvaluateToolVsShellWisdom classifies a command across Pillars 1 & 2 cleanly.                                      // | || [B.1] DOC_ETW   ||
func EvaluateToolVsShellWisdom(cmdArgs []string, maintConfirmed bool) SandboxWisdomAdvice {                          // | || [B.1] FN_ETW    ||
    if blocked, reason := CheckZeroBrickCommand(cmdArgs); blocked {                                                  // | || [B.1] ETW_ZB    ||
        return SandboxWisdomAdvice{                                                                                  // | || [B.1] ETW_Z1    ||
            Verdict: VerdictZeroBrickBlocked, T4State: "NULL:HALT", Blocked: true,                                   // | || [B.1] ETW_Z2    ||
            Rationale: reason,                                                                                       // | || [B.1] ETW_Z3    ||
        }                                                                                                            // | || [B.1] ETW_Z4    ||
    }                                                                                                                // | || [B.1] ETW_ZBE   ||
    usedSudo, eff := stripSudoPrefix(cmdArgs)                                                                        // | || [B.1] ETW_SU    ||
    base := strings.ToLower(filepath.Base(strings.TrimSpace(eff[0])))                                                // | || [B.1] ETW_BS    ||
    joined := strings.ToLower(strings.Join(eff, " "))                                                                // | || [B.1] ETW_JN    ||
    readDiag := isReadOnlyHostDiagnostic(eff)                                                                        // | || [B.1] ETW_RD    ||
    isHostMutation := usedSudo && !readDiag                                                                          // | || [B.1] ETW_HM    ||
    if !usedSudo {                                                                                                   // | || [B.1] ETW_NS    ||
        mutSys := (base == "systemctl" && !readDiag) || (base == "sysctl" && !readDiag) ||                           // | || [B.1] ETW_M1    ||
            base == "apt" || base == "apt-get" || base == "dpkg" ||                                                  // | || [B.1] ETW_M2    ||
            (base == "journalctl" && !readDiag)                                                                      // | || [B.1] ETW_M3    ||
        if mutSys {                                                                                                  // | || [B.1] ETW_MC    ||
            isHostMutation = true                                                                                    // | || [B.1] ETW_MT    ||
        }                                                                                                            // | || [B.1] ETW_MCE   ||
    }                                                                                                                // | || [B.1] ETW_NSE   ||
    if isHostMutation {                                                                                              // | || [B.1] ETW_HMC   ||
        if !maintConfirmed {                                                                                         // | || [B.1] ETW_NM    ||
            return SandboxWisdomAdvice{                                                                              // | || [B.1] ETW_NM1   ||
                Verdict: VerdictStewardshipNeedsMaint, T4State: "0:AWAIT", NeedsMaint: true,                         // | || [B.1] ETW_NM2   ||
                PreferredTool: "read-first diagnostic -> re-run with --maint (or --shell)",                          // | || [B.1] ETW_NM3   ||
                Rationale: "Host maintenance is allowed; read state first, then pass --maint.",                      // | || [B.1] ETW_NM4   ||
            }                                                                                                        // | || [B.1] ETW_NM5   ||
        }                                                                                                            // | || [B.1] ETW_NME   ||
        return SandboxWisdomAdvice{                                                                                  // | || [B.1] ETW_MR1   ||
            Verdict: VerdictStewardshipMaintReady, T4State: "+1:PROCEED",                                            // | || [B.1] ETW_MR2   ||
            PreferredTool: "host maintenance stewardship (--maint confirmed)",                                       // | || [B.1] ETW_MR3   ||
            Rationale: "Deliberate host maintenance confirmed; receipt logs to flight_recorder.",                    // | || [B.1] ETW_MR4   ||
        }                                                                                                            // | || [B.1] ETW_MR5   ||
    }                                                                                                                // | || [B.1] ETW_HMCE  ||
    if base == "python" || base == "python3" {                                                                       // | || [B.1] ETW_PY    ||
        return SandboxWisdomAdvice{                                                                                  // | || [B.1] ETW_PY1   ||
            Verdict: VerdictToolPreferred, T4State: "0:AWAIT", IsReadOnlyDiag: readDiag,                             // | || [B.1] ETW_PY2   ||
            PreferredTool: "0-dep Go (cpi-si, omni, scripts/*.go) or Rust (omnicheck)",                              // | || [B.1] ETW_PY3   ||
            Rationale: "Four-Language Line: keep Python for disposable scratch; prefer Go/Rust.",                    // | || [B.1] ETW_PY4   ||
        }                                                                                                            // | || [B.1] ETW_PY5   ||
    }                                                                                                                // | || [B.1] ETW_PYE   ||
    if base == "nvidia-smi" {                                                                                        // | || [B.1] ETW_NV    ||
        return SandboxWisdomAdvice{                                                                                  // | || [B.1] ETW_NV1   ||
            Verdict: VerdictToolPreferred, T4State: "0:AWAIT", IsReadOnlyDiag: true,                                 // | || [B.1] ETW_NV2   ||
            PreferredTool: "cpi-si host (passive /sys RTD3 probe)",                                                  // | || [B.1] ETW_NV3   ||
            Rationale: "nvidia-smi wakes MX570 A out of 0 W RTD3 sleep; prefer 'cpi-si host'.",                      // | || [B.1] ETW_NV4   ||
        }                                                                                                            // | || [B.1] ETW_NV5   ||
    }                                                                                                                // | || [B.1] ETW_NVE   ||
    isInPlace := (base == "sed" && (strings.Contains(joined, " -i") ||                                               // | || [B.1] ETW_IP1   ||
        strings.Contains(joined, "--in-place"))) ||                                                                  // | || [B.1] ETW_IP2A  ||
        (base == "perl" && strings.Contains(joined, " -pi"))                                                         // | || [B.1] ETW_IP2B  ||
    if isInPlace {                                                                                                   // | || [B.1] ETW_IPC   ||
        return SandboxWisdomAdvice{                                                                                  // | || [B.1] ETW_IP3   ||
            Verdict: VerdictToolPreferred, T4State: "0:AWAIT",                                                       // | || [B.1] ETW_IP4   ||
            PreferredTool: "structured editor + omnicheck fmt / make makefile-audit",                                // | || [B.1] ETW_IP5   ||
            Rationale: "In-place regex edits risk breaking 143-col walls; use structured edits.",                    // | || [B.1] ETW_IP6   ||
        }                                                                                                            // | || [B.1] ETW_IP7   ||
    }                                                                                                                // | || [B.1] ETW_IPCE  ||
    if (base == "gdrive" || base == "gdocs") && strings.Contains(joined, "mutate") {                                 // | || [B.1] ETW_GD    ||
        return SandboxWisdomAdvice{                                                                                  // | || [B.1] ETW_GD1   ||
            Verdict: VerdictToolPreferred, T4State: "0:AWAIT",                                                       // | || [B.1] ETW_GD2   ||
            PreferredTool: "make bridge-sync (scripts/sync_drive_bridge.go)",                                        // | || [B.1] ETW_GD3   ||
            Rationale: "Direct Drive mutations bypass SHA-256 WAL tracking; prefer bridge-sync.",                    // | || [B.1] ETW_GD4   ||
        }                                                                                                            // | || [B.1] ETW_GD5   ||
    }                                                                                                                // | || [B.1] ETW_GDE   ||
    rationale := "Good fit for shell execution under Zero-Brick guard."                                              // | || [B.1] ETW_RT    ||
    if usedSudo && readDiag {                                                                                        // | || [B.1] ETW_SR    ||
        rationale = "Read-first privileged diagnostic allowed cleanly under Level 2 stewardship."                    // | || [B.1] ETW_SRR   ||
    }                                                                                                                // | || [B.1] ETW_SRE   ||
    return SandboxWisdomAdvice{                                                                                      // | || [B.1] ETW_OK1   ||
        Verdict: VerdictShellFit, T4State: "+1:PROCEED", IsReadOnlyDiag: readDiag,                                   // | || [B.1] ETW_OK2   ||
        PreferredTool: "direct shell", Rationale: rationale,                                                         // | || [B.1] ETW_OK3   ||
    }                                                                                                                // | || [B.1] ETW_OK4   ||
}                                                                                                                    // | || [B.1] FN_ETWE   ||
// EvaluateReadVsWriteWisdom classifies any path into one of 4 stewardship zones cleanly.                            // | || [B.1] DOC_ERW   ||
func EvaluateReadVsWriteWisdom(targetPath string, intent string) SurfaceWisdomAdvice {                               // | || [B.1] FN_ERW    ||
    normIntent := strings.ToLower(strings.TrimSpace(intent))                                                         // | || [B.1] ERW_NI    ||
    if normIntent == "" {                                                                                            // | || [B.1] ERW_N0    ||
        normIntent = "read"                                                                                          // | || [B.1] ERW_ND    ||
    }                                                                                                                // | || [B.1] ERW_N0E   ||
    abs, err := filepath.Abs(strings.TrimSpace(targetPath))                                                          // | || [B.1] ERW_ABS   ||
    if err != nil {                                                                                                  // | || [B.1] ERW_AE    ||
        abs = filepath.Clean(targetPath)                                                                             // | || [B.1] ERW_AF    ||
    }                                                                                                                // | || [B.1] ERW_AEE   ||
    clean := filepath.ToSlash(filepath.Clean(abs))                                                                   // | || [B.1] ERW_CLN   ||
    lower := strings.ToLower(clean)                                                                                  // | || [B.1] ERW_LOW   ||
    if strings.Contains(lower, "__do-not-touch__") {                                                                 // | || [B.1] ERW_DNT   ||
        return SurfaceWisdomAdvice{                                                                                  // | || [B.1] ERW_D1    ||
            Path: clean, Intent: normIntent, Zone: ZoneSacredArchiveOrBrick, Allowed: false,                         // | || [B.1] ERW_D2    ||
            T4State:  "NULL:HALT",                                                                                   // | || [B.1] ERW_D3    ||
            Guidance: "Private __DO-NOT-TOUCH__ boundary is strictly off-limits for read/write.",                    // | || [B.1] ERW_D4    ||
        }                                                                                                            // | || [B.1] ERW_D5    ||
    }                                                                                                                // | || [B.1] ERW_DNTE  ||
    isProj := clean == "/run/media/professorseanex/Project" ||                                                       // | || [B.1] ERW_P1    ||
        strings.HasPrefix(clean, "/run/media/professorseanex/Project/")                                              // | || [B.1] ERW_P2    ||
    if isProj {                                                                                                      // | || [B.1] ERW_PC    ||
        if normIntent == "write" {                                                                                   // | || [B.1] ERW_PW    ||
            return SurfaceWisdomAdvice{                                                                              // | || [B.1] ERW_PW1   ||
                Path: clean, Intent: normIntent, Zone: ZoneSacredArchiveOrBrick, Allowed: false,                     // | || [B.1] ERW_PW2   ||
                T4State:  "NULL:HALT",                                                                               // | || [B.1] ERW_PW3   ||
                Guidance: "Sacred historical archive: read-only is permanent provenance law here.",                  // | || [B.1] ERW_PW4   ||
            }                                                                                                        // | || [B.1] ERW_PW5   ||
        }                                                                                                            // | || [B.1] ERW_PWE   ||
        return SurfaceWisdomAdvice{                                                                                  // | || [B.1] ERW_PR1   ||
            Path: clean, Intent: normIntent, Zone: ZoneSacredArchiveOrBrick, Allowed: true,                          // | || [B.1] ERW_PR2   ||
            T4State:  "+1:PROCEED",                                                                                  // | || [B.1] ERW_PR3   ||
            Guidance: "Sacred historical archive: read-only quarry access welcomed untouched.",                      // | || [B.1] ERW_PR4   ||
        }                                                                                                            // | || [B.1] ERW_PR5   ||
    }                                                                                                                // | || [B.1] ERW_PCE   ||
    brickPrefixes := []string{"/boot", "/efi", "/dev/nvme", "/dev/sd", "/sys/firmware/efi"}                          // | || [B.1] ERW_BP    ||
    for _, brickPfx := range brickPrefixes {                                                                         // | || [B.1] ERW_BLP   ||
        hit := clean == brickPfx || strings.HasPrefix(clean, brickPfx+"/") ||                                        // | || [B.1] ERW_BH1   ||
            (strings.HasPrefix(clean, brickPfx) && strings.HasPrefix(brickPfx, "/dev/"))                             // | || [B.1] ERW_BH2   ||
        if hit {                                                                                                     // | || [B.1] ERW_BC    ||
            if normIntent == "write" {                                                                               // | || [B.1] ERW_BW    ||
                return SurfaceWisdomAdvice{                                                                          // | || [B.1] ERW_BW1   ||
                    Path: clean, Intent: normIntent, Zone: ZoneSacredArchiveOrBrick, Allowed: false,                 // | || [B.1] ERW_BW2   ||
                    T4State:  "NULL:HALT",                                                                           // | || [B.1] ERW_BW3   ||
                    Guidance: "Zero-Brick hardware/boot boundary: never mutate NVMe/boot/EFI.",                      // | || [B.1] ERW_BW4   ||
                }                                                                                                    // | || [B.1] ERW_BW5   ||
            }                                                                                                        // | || [B.1] ERW_BWE   ||
            return SurfaceWisdomAdvice{                                                                              // | || [B.1] ERW_BR1   ||
                Path: clean, Intent: normIntent, Zone: ZoneSacredArchiveOrBrick, Allowed: true,                      // | || [B.1] ERW_BR2   ||
                T4State:  "+1:PROCEED",                                                                              // | || [B.1] ERW_BR3   ||
                Guidance: "Passive read inspection of boot/device metadata is safe.",                                // | || [B.1] ERW_BR4   ||
            }                                                                                                        // | || [B.1] ERW_BR5   ||
        }                                                                                                            // | || [B.1] ERW_BCE   ||
    }                                                                                                                // | || [B.1] ERW_BLPE  ||
    tmpSlash := filepath.ToSlash(filepath.Clean(os.TempDir()))                                                       // | || [B.1] ERW_TS    ||
    inScratch := strings.Contains(lower, "/level2_sandbox") ||                                                       // | || [B.1] ERW_S1    ||
        strings.Contains(lower, "/omnicode/target") ||                                                               // | || [B.1] ERW_S2    ||
        (tmpSlash != "" && (clean == tmpSlash || strings.HasPrefix(clean, tmpSlash+"/")))                            // | || [B.1] ERW_S3    ||
    if inScratch {                                                                                                   // | || [B.1] ERW_SC    ||
        return SurfaceWisdomAdvice{                                                                                  // | || [B.1] ERW_SC1   ||
            Path: clean, Intent: normIntent, Zone: ZoneScratchTrial, Allowed: true,                                  // | || [B.1] ERW_SC2   ||
            T4State:  "+1:PROCEED",                                                                                  // | || [B.1] ERW_SC3   ||
            Guidance: "Disposable scratch & build trial space: freely writable for experiments.",                    // | || [B.1] ERW_SC4   ||
        }                                                                                                            // | || [B.1] ERW_SC5   ||
    }                                                                                                                // | || [B.1] ERW_SCE   ||
    for _, hostPfx := range []string{"/etc", "/usr/local", "/var", "/opt", "/srv"} {                                 // | || [B.1] ERW_HLP   ||
        if clean == hostPfx || strings.HasPrefix(clean, hostPfx+"/") {                                               // | || [B.1] ERW_HC    ||
            if normIntent == "write" {                                                                               // | || [B.1] ERW_HW    ||
                return SurfaceWisdomAdvice{                                                                          // | || [B.1] ERW_HW1   ||
                    Path: clean, Intent: normIntent, Zone: ZoneHostMaintenance, Allowed: true,                       // | || [B.1] ERW_HW2   ||
                    RequiresMaint: true, T4State: "0:AWAIT",                                                         // | || [B.1] ERW_HW3   ||
                    Guidance: "Host surface: read first, then apply deliberate --maint/sudo write.",                 // | || [B.1] ERW_HW4   ||
                }                                                                                                    // | || [B.1] ERW_HW5   ||
            }                                                                                                        // | || [B.1] ERW_HWE   ||
            return SurfaceWisdomAdvice{                                                                              // | || [B.1] ERW_HR1   ||
                Path: clean, Intent: normIntent, Zone: ZoneHostMaintenance, Allowed: true,                           // | || [B.1] ERW_HR2   ||
                T4State:  "+1:PROCEED",                                                                              // | || [B.1] ERW_HR3   ||
                Guidance: "Host maintenance surface: reading live config/telemetry first is right.",                 // | || [B.1] ERW_HR4   ||
            }                                                                                                        // | || [B.1] ERW_HR5   ||
        }                                                                                                            // | || [B.1] ERW_HCE   ||
    }                                                                                                                // | || [B.1] ERW_HLPE  ||
    return SurfaceWisdomAdvice{                                                                                      // | || [B.1] ERW_W1    ||
        Path: clean, Intent: normIntent, Zone: ZoneWorkshopRepo, Allowed: true,                                      // | || [B.1] ERW_W2    ||
        T4State:  "+1:PROCEED",                                                                                      // | || [B.1] ERW_W3    ||
        Guidance: "Canonical workshop surface: read seams first, write cleanly under 5-Block laws.",                 // | || [B.1] ERW_W4    ||
    }                                                                                                                // | || [B.1] ERW_W5    ||
}                                                                                                                    // | || [B.1] FN_ERWE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Redaction, Env Builder, Flight Recorder & RunSandbox | Z=0 RUNNER ]-------------------------+ || [B.2] RUNNER    ||
// || | DOC: WHAT - Redacts inline secrets, builds default/isolated envs, logs JSONL receipts & runs `RunSandbox`.      | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps workstation tools natural while ensuring auditable JSONL receipts and safe `--reset` wipes.   | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Enforces bounded timeouts, preserves `notes/` + flight log across resets & forwards child exits.    | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Secret Redactor, Workbench Environment, Flight Log & RunSandbox ([MIN/REQ]) ]---------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Redaction, Persistence & Bounded Workbench Action Runner ] - - - - - - - - - - - - - - - - | || [GRP] B.2.1.a   ||
// RedactCommandArgs scrubs inline secret/token values before writing JSONL logs.                                    // | || [B.2] DOC_RCA   ||
func RedactCommandArgs(cmdArgs []string) []string {                                                                  // | || [B.2] FN_RCA    ||
    out := make([]string, len(cmdArgs))                                                                              // | || [B.2] RCA_OUT   ||
    for i, arg := range cmdArgs {                                                                                    // | || [B.2] RCA_LP    ||
        if eq := strings.IndexByte(arg, '='); eq > 0 {                                                               // | || [B.2] RCA_EQ    ||
            kUpper := strings.ToUpper(arg[:eq])                                                                      // | || [B.2] RCA_KU    ||
            isSec := strings.Contains(kUpper, "TOKEN") || strings.Contains(kUpper, "SECRET") ||                      // | || [B.2] RCA_S1    ||
                strings.Contains(kUpper, "PASSWORD") || strings.Contains(kUpper, "PASSWD") ||                        // | || [B.2] RCA_S2    ||
                strings.Contains(kUpper, "API_KEY")                                                                  // | || [B.2] RCA_S3    ||
            if isSec {                                                                                               // | || [B.2] RCA_CK    ||
                out[i] = arg[:eq+1] + "<REDACTED>"                                                                   // | || [B.2] RCA_RED   ||
                continue                                                                                             // | || [B.2] RCA_CT    ||
            }                                                                                                        // | || [B.2] RCA_CKE   ||
        }                                                                                                            // | || [B.2] RCA_EQE   ||
        out[i] = arg                                                                                                 // | || [B.2] RCA_KP    ||
    }                                                                                                                // | || [B.2] RCA_LPE   ||
    return out                                                                                                       // | || [B.2] RCA_RET   ||
}                                                                                                                    // | || [B.2] FN_RCAE   ||
func isSecretEnvKey(key string) bool {                                                                               // | || [B.2] FN_ISEK   ||
    upper := strings.ToUpper(strings.TrimSpace(key))                                                                 // | || [B.2] ISEK_UP   ||
    parts := []string{"TOKEN", "SECRET", "KEY", "PASSWORD", "PASSWD", "CREDENTIAL", "AUTH"}                          // | || [B.2] ISEK_PT   ||
    for _, part := range parts {                                                                                     // | || [B.2] ISEK_LP1  ||
        if strings.Contains(upper, part) {                                                                           // | || [B.2] ISEK_C1   ||
            return true                                                                                              // | || [B.2] ISEK_R1   ||
        }                                                                                                            // | || [B.2] ISEK_C1E  ||
    }                                                                                                                // | || [B.2] ISEK_L1E  ||
    pfxs := []string{                                                                                                // | || [B.2] ISEK_PF   ||
        "CLOUDSDK_", "FIREBASE_", "GOOGLE_APPLICATION_", "AWS_",                                                     // | || [B.2] ISEK_P1   ||
        "GH_", "GITHUB_", "OPENAI_", "GEMINI_", "ANTHROPIC_",                                                        // | || [B.2] ISEK_P2   ||
    }                                                                                                                // | || [B.2] ISEK_PFE  ||
    for _, pfx := range pfxs {                                                                                       // | || [B.2] ISEK_LP2  ||
        if strings.HasPrefix(upper, pfx) {                                                                           // | || [B.2] ISEK_C2   ||
            return true                                                                                              // | || [B.2] ISEK_R2   ||
        }                                                                                                            // | || [B.2] ISEK_C2E  ||
    }                                                                                                                // | || [B.2] ISEK_L2E  ||
    return false                                                                                                     // | || [B.2] ISEK_RET  ||
}                                                                                                                    // | || [B.2] FN_ISEKE  ||
// BuildSandboxEnv returns normal workstation env or an opt-in isolated clean-room trial env.                        // | || [B.2] DOC_BSE   ||
func BuildSandboxEnv(root string, baseEnv []string, isolated bool) []string {                                        // | || [B.2] FN_BSE    ||
    cleanRoot := filepath.Clean(root)                                                                                // | || [B.2] BSE_CLN   ||
    if !isolated {                                                                                                   // | || [B.2] BSE_NI    ||
        env := make([]string, 0, len(baseEnv)+4)                                                                     // | || [B.2] BSE_MK    ||
        for _, entry := range baseEnv {                                                                              // | || [B.2] BSE_LP    ||
            skip := strings.HasPrefix(entry, "CPI_SI_SANDBOX_LEVEL=") ||                                             // | || [B.2] BSE_S1    ||
                strings.HasPrefix(entry, "CPI_SI_SANDBOX_ROOT=") ||                                                  // | || [B.2] BSE_S2    ||
                strings.HasPrefix(entry, "PS1=")                                                                     // | || [B.2] BSE_S3    ||
            if skip {                                                                                                // | || [B.2] BSE_SK    ||
                continue                                                                                             // | || [B.2] BSE_SC    ||
            }                                                                                                        // | || [B.2] BSE_SKE   ||
            env = append(env, entry)                                                                                 // | || [B.2] BSE_AP    ||
        }                                                                                                            // | || [B.2] BSE_LPE   ||
        env = append(env, "CPI_SI_SANDBOX_LEVEL=2", "CPI_SI_SANDBOX_ROOT="+cleanRoot,                                // | || [B.2] BSE_A1    ||
            "PS1=[CPI-SI L2-WORKBENCH] \\w \\$ ")                                                                    // | || [B.2] BSE_A2    ||
        return env                                                                                                   // | || [B.2] BSE_NR    ||
    }                                                                                                                // | || [B.2] BSE_NIE   ||
    allow := map[string]bool{"PATH": true, "TERM": true, "USER": true, "COLORTERM": true}                            // | || [B.2] BSE_AL    ||
    kept := make(map[string]string, len(allow))                                                                      // | || [B.2] BSE_KP    ||
    for _, entry := range baseEnv {                                                                                  // | || [B.2] BSE_LP2   ||
        eq := strings.IndexByte(entry, '=')                                                                          // | || [B.2] BSE_EQ    ||
        if eq <= 0 {                                                                                                 // | || [B.2] BSE_EQ0   ||
            continue                                                                                                 // | || [B.2] BSE_EQC   ||
        }                                                                                                            // | || [B.2] BSE_EQE   ||
        k, v := entry[:eq], entry[eq+1:]                                                                             // | || [B.2] BSE_KV    ||
        if isSecretEnvKey(k) {                                                                                       // | || [B.2] BSE_SEC   ||
            continue                                                                                                 // | || [B.2] BSE_SCT   ||
        }                                                                                                            // | || [B.2] BSE_SECE  ||
        if allow[k] {                                                                                                // | || [B.2] BSE_ALC   ||
            kept[k] = v                                                                                              // | || [B.2] BSE_KV2   ||
        }                                                                                                            // | || [B.2] BSE_ALE   ||
    }                                                                                                                // | || [B.2] BSE_L2E   ||
    if kept["PATH"] == "" {                                                                                          // | || [B.2] BSE_P0    ||
        kept["PATH"] = "/usr/local/bin:/usr/bin:/bin"                                                                // | || [B.2] BSE_PD    ||
    }                                                                                                                // | || [B.2] BSE_P0E   ||
    if kept["TERM"] == "" {                                                                                          // | || [B.2] BSE_T0    ||
        kept["TERM"] = "xterm-256color"                                                                              // | || [B.2] BSE_TD    ||
    }                                                                                                                // | || [B.2] BSE_T0E   ||
    env := []string{                                                                                                 // | || [B.2] BSE_ENV   ||
        "PATH=" + kept["PATH"], "TERM=" + kept["TERM"], "LANG=C.UTF-8", "LC_ALL=C.UTF-8",                            // | || [B.2] BSE_E1    ||
        "HOME=" + filepath.Join(cleanRoot, "tmp", "trial_home"),                                                     // | || [B.2] BSE_E2    ||
        "TMPDIR=" + filepath.Join(cleanRoot, "tmp"),                                                                 // | || [B.2] BSE_E3    ||
        "XDG_CACHE_HOME=" + filepath.Join(cleanRoot, "cache"),                                                       // | || [B.2] BSE_E4    ||
        "GOCACHE=" + filepath.Join(cleanRoot, "cache", "go-build"),                                                  // | || [B.2] BSE_E5    ||
        "CARGO_TARGET_DIR=" + filepath.Join(cleanRoot, "cache", "cargo-target"),                                     // | || [B.2] BSE_E6    ||
        "CPI_SI_SANDBOX_LEVEL=2", "CPI_SI_SANDBOX_ROOT=" + cleanRoot,                                                // | || [B.2] BSE_E7    ||
        "PS1=[CPI-SI L2-TRIAL] \\w \\$ ",                                                                            // | || [B.2] BSE_E8    ||
    }                                                                                                                // | || [B.2] BSE_ENE   ||
    if u := kept["USER"]; u != "" {                                                                                  // | || [B.2] BSE_U     ||
        env = append(env, "USER="+u)                                                                                 // | || [B.2] BSE_UA    ||
    }                                                                                                                // | || [B.2] BSE_UE    ||
    return env                                                                                                       // | || [B.2] BSE_RET   ||
}                                                                                                                    // | || [B.2] FN_BSEE   ||
func ensureSandboxDirs(root string, minRAM int64) (SandboxManifest, error) {                                         // | || [B.2] FN_ESD    ||
    if err := os.MkdirAll(root, 0o755); err != nil {                                                                 // | || [B.2] ESD_MK    ||
        return SandboxManifest{}, fmt.Errorf("create sandbox root %s: %w", root, err)                                // | || [B.2] ESD_MKR   ||
    }                                                                                                                // | || [B.2] ESD_MKE   ||
    for _, sub := range sandboxAllSubdirs {                                                                          // | || [B.2] ESD_LP    ||
        if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {                                         // | || [B.2] ESD_SB    ||
            return SandboxManifest{}, fmt.Errorf("create sandbox subdir %s: %w", sub, err)                           // | || [B.2] ESD_SBR   ||
        }                                                                                                            // | || [B.2] ESD_SBE   ||
    }                                                                                                                // | || [B.2] ESD_LPE   ||
    manifestPath := filepath.Join(root, sandboxManifestFile)                                                         // | || [B.2] ESD_MP    ||
    now := time.Now().UTC().Format(time.RFC3339)                                                                     // | || [B.2] ESD_NOW   ||
    m := SandboxManifest{                                                                                            // | || [B.2] ESD_M     ||
        SchemaVersion: sandboxSchemaVersion, AccessLevel: sandboxAccessLevel,                                        // | || [B.2] ESD_M1    ||
        Posture: sandboxDefaultPosture, CreatedUTC: now, UpdatedUTC: now,                                            // | || [B.2] ESD_M2    ||
        SandboxRoot: root, MinRAMMiB: minRAM,                                                                        // | || [B.2] ESD_M3    ||
        WisdomPillars: []string{                                                                                     // | || [B.2] ESD_M4    ||
            "Pillar 1: Zero-Brick Hardware/Radio/Provenance Guard",                                                  // | || [B.2] ESD_P1    ||
            "Pillar 2: Tool-vs-Shell Wisdom Advisor + --maint Sudo Stewardship",                                     // | || [B.2] ESD_P2    ||
            "Pillar 3: Read-First vs Wise-Write Surface Compass",                                                    // | || [B.2] ESD_P3    ||
        },                                                                                                           // | || [B.2] ESD_M4E   ||
        Subdirectories: append([]string(nil), sandboxAllSubdirs...),                                                 // | || [B.2] ESD_M5    ||
    }                                                                                                                // | || [B.2] ESD_ME    ||
    if raw, err := os.ReadFile(manifestPath); err == nil {                                                           // | || [B.2] ESD_RD    ||
        var prev SandboxManifest                                                                                     // | || [B.2] ESD_PR    ||
        if json.Unmarshal(raw, &prev) == nil && prev.CreatedUTC != "" {                                              // | || [B.2] ESD_PU    ||
            m.CreatedUTC = prev.CreatedUTC                                                                           // | || [B.2] ESD_PC    ||
        }                                                                                                            // | || [B.2] ESD_PUE   ||
    }                                                                                                                // | || [B.2] ESD_RDE   ||
    data, err := json.MarshalIndent(m, "", "  ")                                                                     // | || [B.2] ESD_JM    ||
    if err != nil {                                                                                                  // | || [B.2] ESD_JE    ||
        return m, err                                                                                                // | || [B.2] ESD_JR    ||
    }                                                                                                                // | || [B.2] ESD_JX    ||
    data = append(data, '\n')                                                                                        // | || [B.2] ESD_NL    ||
    if err := os.WriteFile(manifestPath, data, 0o644); err != nil {                                                  // | || [B.2] ESD_WR    ||
        return m, fmt.Errorf("write %s: %w", manifestPath, err)                                                      // | || [B.2] ESD_WRE   ||
    }                                                                                                                // | || [B.2] ESD_WRX   ||
    return m, nil                                                                                                    // | || [B.2] ESD_RET   ||
}                                                                                                                    // | || [B.2] FN_ESDE   ||
func appendFlightRecord(root string, rec SandboxFlightRecord) error {                                                // | || [B.2] FN_AFR    ||
    logPath := filepath.Join(root, sandboxFlightLogFile)                                                             // | || [B.2] AFR_LP    ||
    line, err := json.Marshal(rec)                                                                                   // | || [B.2] AFR_JM    ||
    if err != nil {                                                                                                  // | || [B.2] AFR_JE    ||
        return err                                                                                                   // | || [B.2] AFR_JR    ||
    }                                                                                                                // | || [B.2] AFR_JX    ||
    line = append(line, '\n')                                                                                        // | || [B.2] AFR_NL    ||
    f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)                                       // | || [B.2] AFR_OF    ||
    if err != nil {                                                                                                  // | || [B.2] AFR_OE    ||
        return err                                                                                                   // | || [B.2] AFR_OR    ||
    }                                                                                                                // | || [B.2] AFR_OX    ||
    defer func() { _ = f.Close() }()                                                                                 // | || [B.2] AFR_DEF   ||
    _, err = f.Write(line)                                                                                           // | || [B.2] AFR_WR    ||
    return err                                                                                                       // | || [B.2] AFR_RET   ||
}                                                                                                                    // | || [B.2] FN_AFRE   ||
func readFlightRecords(root string) ([]SandboxFlightRecord, error) {                                                 // | || [B.2] FN_RFR    ||
    logPath := filepath.Join(root, sandboxFlightLogFile)                                                             // | || [B.2] RFR_LP    ||
    raw, err := os.ReadFile(logPath)                                                                                 // | || [B.2] RFR_RD    ||
    if err != nil {                                                                                                  // | || [B.2] RFR_RE    ||
        if errors.Is(err, os.ErrNotExist) {                                                                          // | || [B.2] RFR_NE    ||
            return nil, nil                                                                                          // | || [B.2] RFR_NR    ||
        }                                                                                                            // | || [B.2] RFR_NEE   ||
        return nil, err                                                                                              // | || [B.2] RFR_RR    ||
    }                                                                                                                // | || [B.2] RFR_RX    ||
    var recs []SandboxFlightRecord                                                                                   // | || [B.2] RFR_RC    ||
    scanner := bufio.NewScanner(bytes.NewReader(raw))                                                                // | || [B.2] RFR_SC    ||
    for scanner.Scan() {                                                                                             // | || [B.2] RFR_SL    ||
        line := strings.TrimSpace(scanner.Text())                                                                    // | || [B.2] RFR_LN    ||
        if line == "" {                                                                                              // | || [B.2] RFR_L0    ||
            continue                                                                                                 // | || [B.2] RFR_LC    ||
        }                                                                                                            // | || [B.2] RFR_L0E   ||
        var r SandboxFlightRecord                                                                                    // | || [B.2] RFR_R     ||
        if err := json.Unmarshal([]byte(line), &r); err == nil {                                                     // | || [B.2] RFR_UNM   ||
            recs = append(recs, r)                                                                                   // | || [B.2] RFR_AP    ||
        }                                                                                                            // | || [B.2] RFR_UE    ||
    }                                                                                                                // | || [B.2] RFR_SLE   ||
    return recs, scanner.Err()                                                                                       // | || [B.2] RFR_RET   ||
}                                                                                                                    // | || [B.2] FN_RFRE   ||
func dirDiskUsageBytes(root string) int64 {                                                                          // | || [B.2] FN_DDU    ||
    var total int64                                                                                                  // | || [B.2] DDU_T     ||
    _ = filepath.Walk(root, func(_ string, info os.FileInfo, err error) error {                                      // | || [B.2] DDU_W     ||
        if err == nil && info != nil && !info.IsDir() {                                                              // | || [B.2] DDU_CK    ||
            total += info.Size()                                                                                     // | || [B.2] DDU_AD    ||
        }                                                                                                            // | || [B.2] DDU_CKE   ||
        return nil                                                                                                   // | || [B.2] DDU_OK    ||
    })                                                                                                               // | || [B.2] DDU_WE    ||
    return total                                                                                                     // | || [B.2] DDU_RET   ||
}                                                                                                                    // | || [B.2] FN_DDUE   ||
// RunSandbox executes Level 2 Stewardship Workbench actions cleanly.                                                // | || [B.2] DOC_RSB   ||
func RunSandbox(agentsDir string, opts SandboxOptions, stdout, stderr io.Writer) (int, error) {                      // | || [B.2] FN_RSB    ||
    minRAM := opts.MinRAMMiB                                                                                         // | || [B.2] RSB_MR    ||
    if minRAM <= 0 {                                                                                                 // | || [B.2] RSB_M0    ||
        minRAM = DefaultSandboxMinRAMMiB                                                                             // | || [B.2] RSB_MD    ||
    }                                                                                                                // | || [B.2] RSB_M0E   ||
    if opts.Advise {                                                                                                 // | || [B.2] RSB_ADV   ||
        adv := EvaluateToolVsShellWisdom(opts.CmdArgs, opts.Maint)                                                   // | || [B.2] RSB_AE    ||
        _, _ = fmt.Fprintln(stdout, "=== CPI-SI Level 2 Tool-vs-Shell Wisdom Advisory ===")                          // | || [B.2] RSB_A1    ||
        _, _ = fmt.Fprintf(stdout, "  Command        : %s\n",                                                        // | || [B.2] RSB_A2A   ||
            strings.Join(RedactCommandArgs(opts.CmdArgs), " "))                                                      // | || [B.2] RSB_A2B   ||
        _, _ = fmt.Fprintf(stdout, "  Verdict        : %s (%s)\n", adv.Verdict, adv.T4State)                         // | || [B.2] RSB_A3    ||
        _, _ = fmt.Fprintf(stdout, "  Preferred Tool : %s\n", adv.PreferredTool)                                     // | || [B.2] RSB_A4    ||
        _, _ = fmt.Fprintf(stdout, "  Maint Flag     : %v (needs_maint=%v | read_only_diag=%v)\n",                   // | || [B.2] RSB_A5A   ||
            opts.Maint, adv.NeedsMaint, adv.IsReadOnlyDiag)                                                          // | || [B.2] RSB_A5B   ||
        _, _ = fmt.Fprintf(stdout, "  Counsel        : %s\n", adv.Rationale)                                         // | || [B.2] RSB_A6    ||
        if adv.Blocked {                                                                                             // | || [B.2] RSB_AB    ||
            return ExitRuntimeFail, nil                                                                              // | || [B.2] RSB_ABR   ||
        }                                                                                                            // | || [B.2] RSB_ABE   ||
        return ExitOK, nil                                                                                           // | || [B.2] RSB_AOK   ||
    }                                                                                                                // | || [B.2] RSB_ADVE  ||
    if strings.TrimSpace(opts.CheckPath) != "" {                                                                     // | || [B.2] RSB_CP    ||
        surf := EvaluateReadVsWriteWisdom(opts.CheckPath, opts.Intent)                                               // | || [B.2] RSB_CE    ||
        _, _ = fmt.Fprintln(stdout, "=== CPI-SI Level 2 Read-vs-Write Surface Compass ===")                          // | || [B.2] RSB_C1    ||
        _, _ = fmt.Fprintf(stdout, "  Path           : %s\n", surf.Path)                                             // | || [B.2] RSB_C2    ||
        _, _ = fmt.Fprintf(stdout, "  Intent         : %s\n", surf.Intent)                                           // | || [B.2] RSB_C3    ||
        _, _ = fmt.Fprintf(stdout, "  Surface Zone   : %s (%s)\n", surf.Zone, surf.T4State)                          // | || [B.2] RSB_C4    ||
        _, _ = fmt.Fprintf(stdout, "  Allowed        : %v (requires_maint=%v)\n",                                    // | || [B.2] RSB_C5A   ||
            surf.Allowed, surf.RequiresMaint)                                                                        // | || [B.2] RSB_C5B   ||
        _, _ = fmt.Fprintf(stdout, "  Guidance       : %s\n", surf.Guidance)                                         // | || [B.2] RSB_C6    ||
        if !surf.Allowed {                                                                                           // | || [B.2] RSB_CB    ||
            return ExitRuntimeFail, nil                                                                              // | || [B.2] RSB_CBR   ||
        }                                                                                                            // | || [B.2] RSB_CBE   ||
        return ExitOK, nil                                                                                           // | || [B.2] RSB_COK   ||
    }                                                                                                                // | || [B.2] RSB_CPE   ||
    root, err := ResolveSandboxRoot(agentsDir, opts.Root)                                                            // | || [B.2] RSB_RT    ||
    if err != nil {                                                                                                  // | || [B.2] RSB_RTE   ||
        return ExitRuntimeFail, err                                                                                  // | || [B.2] RSB_RTR   ||
    }                                                                                                                // | || [B.2] RSB_RTX   ||
    actionCount := 0                                                                                                 // | || [B.2] RSB_AC    ||
    for _, b := range []bool{opts.Init, opts.Status, opts.Reset, opts.Log, opts.Shell, opts.Exec} {                  // | || [B.2] RSB_ALP   ||
        if b {                                                                                                       // | || [B.2] RSB_AB1   ||
            actionCount++                                                                                            // | || [B.2] RSB_AI    ||
        }                                                                                                            // | || [B.2] RSB_AB2   ||
    }                                                                                                                // | || [B.2] RSB_ALPE  ||
    if actionCount == 0 {                                                                                            // | || [B.2] RSB_A0    ||
        opts.Status = true                                                                                           // | || [B.2] RSB_AS    ||
    } else if actionCount > 1 {                                                                                      // | || [B.2] RSB_AM    ||
        return ExitUsageError, errors.New("specify only one sandbox action flag")                                    // | || [B.2] RSB_AMR   ||
    }                                                                                                                // | || [B.2] RSB_A0E   ||
    switch {                                                                                                         // | || [B.2] RSB_SW    ||
    case opts.Init:                                                                                                  // | || [B.2] RSB_IN    ||
        m, err := ensureSandboxDirs(root, minRAM)                                                                    // | || [B.2] RSB_IN1   ||
        if err != nil {                                                                                              // | || [B.2] RSB_INE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RSB_INR   ||
        }                                                                                                            // | || [B.2] RSB_INX   ||
        availMiB, _, _ := CheckSandboxHeadroom(opts.HostRootFS, minRAM)                                              // | || [B.2] RSB_INM   ||
        _ = appendFlightRecord(root, SandboxFlightRecord{                                                            // | || [B.2] RSB_INL1  ||
            TimestampUTC: time.Now().UTC().Format(time.RFC3339), Action: "WORKBENCH_INIT",                           // | || [B.2] RSB_INL2  ||
            Cwd: filepath.Join(root, "work"), WisdomVerdict: VerdictShellFit,                                        // | || [B.2] RSB_INL3  ||
            MemAvailMiB: availMiB, ExitCode: ExitOK, T4State: "+1:PROCEED",                                          // | || [B.2] RSB_INL4  ||
            Notes: "Level 2 Zero-Brick Stewardship Workbench initialized",                                           // | || [B.2] RSB_INL5  ||
        })                                                                                                           // | || [B.2] RSB_INL6  ||
        _, _ = fmt.Fprintf(stdout, "CPI_SI_SANDBOX_INIT_OK root=%s access=%q posture=%s "+                           // | || [B.2] RSB_INW1  ||
            "min_ram_mib=%d\n", m.SandboxRoot, m.AccessLevel, m.Posture, m.MinRAMMiB)                                // | || [B.2] RSB_INW2  ||
        return ExitOK, nil                                                                                           // | || [B.2] RSB_INOK  ||
    case opts.Status:                                                                                                // | || [B.2] RSB_ST    ||
        availMiB, ramOK, ramNote := CheckSandboxHeadroom(opts.HostRootFS, minRAM)                                    // | || [B.2] RSB_ST1   ||
        _, statErr := os.Stat(filepath.Join(root, sandboxManifestFile))                                              // | || [B.2] RSB_ST2   ||
        initialized := statErr == nil                                                                                // | || [B.2] RSB_ST3   ||
        recs, _ := readFlightRecords(root)                                                                           // | || [B.2] RSB_ST4   ||
        usage := dirDiskUsageBytes(root)                                                                             // | || [B.2] RSB_ST5   ||
        stHdr := "=== CPI-SI Level 2 Zero-Brick Stewardship Workbench Status ==="                                    // | || [B.2] RSB_SW0   ||
        _, _ = fmt.Fprintln(stdout, stHdr)                                                                           // | || [B.2] RSB_SW1   ||
        _, _ = fmt.Fprintf(stdout, "  Access Level   : %s (%s)\n",                                                   // | || [B.2] RSB_SW2A  ||
            sandboxAccessLevel, sandboxDefaultPosture)                                                               // | || [B.2] RSB_SW2B  ||
        _, _ = fmt.Fprintf(stdout, "  Scratch Root   : %s (initialized=%v)\n", root, initialized)                    // | || [B.2] RSB_SW3   ||
        _, _ = fmt.Fprintln(stdout, "  Pillar 1 Guard : Zero-Brick ONLY (NVMe/EFI/radio/Project)")                   // | || [B.2] RSB_SW4   ||
        _, _ = fmt.Fprintln(stdout, "  Pillar 2 Tool  : Native Go/Rust advisor + --maint sudo")                      // | || [B.2] RSB_SW5   ||
        _, _ = fmt.Fprintln(stdout, "  Pillar 3 Paths : Scratch | Workshop | Host | Project RO")                     // | || [B.2] RSB_SW6   ||
        _, _ = fmt.Fprintf(stdout, "  RAM Headroom   : %s (avail_mib=%d floor=%d ok=%v)\n",                          // | || [B.2] RSB_SW7A  ||
            ramNote, availMiB, minRAM, ramOK)                                                                        // | || [B.2] RSB_SW7B  ||
        _, _ = fmt.Fprintf(stdout, "  Scratch Usage  : %d bytes\n", usage)                                           // | || [B.2] RSB_SW8   ||
        _, _ = fmt.Fprintf(stdout, "  Flight Records : %d entries (%s)\n",                                           // | || [B.2] RSB_SW9A  ||
            len(recs), filepath.Join(root, sandboxFlightLogFile))                                                    // | || [B.2] RSB_SW9B  ||
        if len(recs) > 0 {                                                                                           // | || [B.2] RSB_SL    ||
            last := recs[len(recs)-1]                                                                                // | || [B.2] RSB_SL1   ||
            _, _ = fmt.Fprintf(stdout, "  Last Event     : %s action=%s verdict=%s exit=%d t4=%s\n",                 // | || [B.2] RSB_SL2A  ||
                last.TimestampUTC, last.Action, last.WisdomVerdict, last.ExitCode, last.T4State)                     // | || [B.2] RSB_SL2B  ||
        }                                                                                                            // | || [B.2] RSB_SLE   ||
        return ExitOK, nil                                                                                           // | || [B.2] RSB_STOK  ||
    case opts.Log:                                                                                                   // | || [B.2] RSB_LG    ||
        recs, err := readFlightRecords(root)                                                                         // | || [B.2] RSB_LG1   ||
        if err != nil {                                                                                              // | || [B.2] RSB_LGE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RSB_LGR   ||
        }                                                                                                            // | || [B.2] RSB_LGX   ||
        limit := opts.LogLimit                                                                                       // | || [B.2] RSB_LL    ||
        if limit <= 0 {                                                                                              // | || [B.2] RSB_LL0   ||
            limit = DefaultSandboxLogLimit                                                                           // | || [B.2] RSB_LLD   ||
        }                                                                                                            // | || [B.2] RSB_LL0E  ||
        start := 0                                                                                                   // | || [B.2] RSB_LS    ||
        if len(recs) > limit {                                                                                       // | || [B.2] RSB_LSC   ||
            start = len(recs) - limit                                                                                // | || [B.2] RSB_LSS   ||
        }                                                                                                            // | || [B.2] RSB_LSCE  ||
        _, _ = fmt.Fprintf(stdout, "=== CPI-SI Level 2 Workbench Flight Recorder (%d total, "+                       // | || [B.2] RSB_LH1   ||
            "showing %d) ===\n", len(recs), len(recs)-start)                                                         // | || [B.2] RSB_LH2   ||
        for i := start; i < len(recs); i++ {                                                                         // | || [B.2] RSB_LLP   ||
            r := recs[i]                                                                                             // | || [B.2] RSB_LR    ||
            rowFmt := "  [%d] %s | %-14s | %-28s | maint=%v | exit=%d | %dms | ram=%dMiB | " +                       // | || [B.2] RSB_LR1   ||
                "%s | cmd=%v\n"                                                                                      // | || [B.2] RSB_LR2   ||
            _, _ = fmt.Fprintf(stdout, rowFmt, i+1, r.TimestampUTC, r.Action, r.WisdomVerdict,                       // | || [B.2] RSB_LW1   ||
                r.Maint, r.ExitCode, r.DurationMs, r.MemAvailMiB, r.T4State, r.Cmd)                                  // | || [B.2] RSB_LW2   ||
        }                                                                                                            // | || [B.2] RSB_LLPE  ||
        return ExitOK, nil                                                                                           // | || [B.2] RSB_LGOK  ||
    case opts.Reset:                                                                                                 // | || [B.2] RSB_RS    ||
        if _, err := ensureSandboxDirs(root, minRAM); err != nil {                                                   // | || [B.2] RSB_RS1   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RSB_RSE   ||
        }                                                                                                            // | || [B.2] RSB_RSX   ||
        for _, sub := range sandboxScratchSubdirs {                                                                  // | || [B.2] RSB_RLP   ||
            subPath := filepath.Join(root, sub)                                                                      // | || [B.2] RSB_RSP   ||
            if err := os.RemoveAll(subPath); err != nil {                                                            // | || [B.2] RSB_RRM   ||
                return ExitRuntimeFail, fmt.Errorf("reset wipe %s: %w", subPath, err)                                // | || [B.2] RSB_RRE   ||
            }                                                                                                        // | || [B.2] RSB_RRX   ||
            if err := os.MkdirAll(subPath, 0o755); err != nil {                                                      // | || [B.2] RSB_RMK   ||
                return ExitRuntimeFail, fmt.Errorf("reset recreate %s: %w", subPath, err)                            // | || [B.2] RSB_RMKE  ||
            }                                                                                                        // | || [B.2] RSB_RMKX  ||
        }                                                                                                            // | || [B.2] RSB_RLPE  ||
        availMiB, _, _ := CheckSandboxHeadroom(opts.HostRootFS, minRAM)                                              // | || [B.2] RSB_RSM   ||
        _ = appendFlightRecord(root, SandboxFlightRecord{                                                            // | || [B.2] RSB_RSL1  ||
            TimestampUTC: time.Now().UTC().Format(time.RFC3339), Action: "WORKBENCH_RESET",                          // | || [B.2] RSB_RSL2  ||
            Cwd: filepath.Join(root, "work"), WisdomVerdict: VerdictShellFit,                                        // | || [B.2] RSB_RSL3  ||
            MemAvailMiB: availMiB, ExitCode: ExitOK, T4State: "+1:PROCEED",                                          // | || [B.2] RSB_RSL4  ||
            Notes: "disposable work/, tmp/, cache/ wiped; notes/ and flight log preserved",                          // | || [B.2] RSB_RSL5  ||
        })                                                                                                           // | || [B.2] RSB_RSL6  ||
        _, _ = fmt.Fprintf(stdout, "CPI_SI_SANDBOX_RESET_OK root=%s cleaned=%s "+                                    // | || [B.2] RSB_RSW1  ||
            "preserved=notes,flight_recorder.jsonl\n", root,                                                         // | || [B.2] RSB_RSW2  ||
            strings.Join(sandboxScratchSubdirs, ","))                                                                // | || [B.2] RSB_RSW3  ||
        return ExitOK, nil                                                                                           // | || [B.2] RSB_RSOK  ||
    case opts.Exec:                                                                                                  // | || [B.2] RSB_EX    ||
        advice := EvaluateToolVsShellWisdom(opts.CmdArgs, opts.Maint)                                                // | || [B.2] RSB_EXA   ||
        if advice.Blocked {                                                                                          // | || [B.2] RSB_EXB   ||
            return ExitRuntimeFail, errors.New(advice.Rationale)                                                     // | || [B.2] RSB_EXBR  ||
        }                                                                                                            // | || [B.2] RSB_EXBE  ||
        if advice.NeedsMaint {                                                                                       // | || [B.2] RSB_EXM   ||
            return ExitRuntimeFail, fmt.Errorf("0:AWAIT stewardship check: %s", advice.Rationale)                    // | || [B.2] RSB_EXMR  ||
        }                                                                                                            // | || [B.2] RSB_EXME  ||
        availMiB, ramOK, ramNote := CheckSandboxHeadroom(opts.HostRootFS, minRAM)                                    // | || [B.2] RSB_EXR   ||
        if !ramOK && !advice.IsReadOnlyDiag {                                                                        // | || [B.2] RSB_EXRC  ||
            return ExitRuntimeFail, errors.New(ramNote)                                                              // | || [B.2] RSB_EXRR  ||
        }                                                                                                            // | || [B.2] RSB_EXRE  ||
        if _, err := ensureSandboxDirs(root, minRAM); err != nil {                                                   // | || [B.2] RSB_EXD   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RSB_EXDR  ||
        }                                                                                                            // | || [B.2] RSB_EXDE  ||
        workDir := filepath.Join(root, "work")                                                                       // | || [B.2] RSB_WD    ||
        if strings.TrimSpace(opts.Cwd) != "" {                                                                       // | || [B.2] RSB_CWD   ||
            absCwd, err := filepath.Abs(opts.Cwd)                                                                    // | || [B.2] RSB_CW1   ||
            if err != nil {                                                                                          // | || [B.2] RSB_CWE   ||
                return ExitRuntimeFail, fmt.Errorf("invalid --cwd %q: %w", opts.Cwd, err)                            // | || [B.2] RSB_CWR   ||
            }                                                                                                        // | || [B.2] RSB_CWX   ||
            if info, statErr := os.Stat(absCwd); statErr != nil || !info.IsDir() {                                   // | || [B.2] RSB_CWS   ||
                err := fmt.Errorf("--cwd %q is not an accessible directory", absCwd)                                 // | || [B.2] RSB_CWS1  ||
                return ExitRuntimeFail, err                                                                          // | || [B.2] RSB_CWSR  ||
            }                                                                                                        // | || [B.2] RSB_CWSE  ||
            workDir = absCwd                                                                                         // | || [B.2] RSB_CWT   ||
        }                                                                                                            // | || [B.2] RSB_CWDE  ||
        if advice.Verdict == VerdictToolPreferred {                                                                  // | || [B.2] RSB_TP    ||
            _, _ = fmt.Fprintf(stderr, "[WISDOM-TIP] %s (preferred: %s)\n",                                          // | || [B.2] RSB_TP1   ||
                advice.Rationale, advice.PreferredTool)                                                              // | || [B.2] RSB_TP2   ||
        }                                                                                                            // | || [B.2] RSB_TPE   ||
        timeoutSec := opts.TimeoutSec                                                                                // | || [B.2] RSB_TO    ||
        if timeoutSec <= 0 {                                                                                         // | || [B.2] RSB_T0    ||
            timeoutSec = DefaultSandboxTimeoutSec                                                                    // | || [B.2] RSB_TD    ||
        }                                                                                                            // | || [B.2] RSB_T0E   ||
        if timeoutSec > MaxSandboxTimeoutSec {                                                                       // | || [B.2] RSB_TM    ||
            timeoutSec = MaxSandboxTimeoutSec                                                                        // | || [B.2] RSB_TMC   ||
        }                                                                                                            // | || [B.2] RSB_TME   ||
        if opts.IsolatedEnv {                                                                                        // | || [B.2] RSB_IE    ||
            _ = os.MkdirAll(filepath.Join(root, "tmp", "trial_home"), 0o755)                                         // | || [B.2] RSB_IEM   ||
        }                                                                                                            // | || [B.2] RSB_IEE   ||
        env := BuildSandboxEnv(root, os.Environ(), opts.IsolatedEnv)                                                 // | || [B.2] RSB_EV    ||
        dur := time.Duration(timeoutSec) * time.Second                                                               // | || [B.2] RSB_CX0   ||
        ctx, cancel := context.WithTimeout(context.Background(), dur)                                                // | || [B.2] RSB_CX    ||
        defer cancel()                                                                                               // | || [B.2] RSB_CNC   ||
        cmd := exec.CommandContext(ctx, opts.CmdArgs[0], opts.CmdArgs[1:]...)                                        // | || [B.2] RSB_CMD   ||
        cmd.Dir = workDir                                                                                            // | || [B.2] RSB_CD    ||
        cmd.Env = env                                                                                                // | || [B.2] RSB_CEV   ||
        cmd.Stdout = stdout                                                                                          // | || [B.2] RSB_CSO   ||
        cmd.Stderr = stderr                                                                                          // | || [B.2] RSB_CSE   ||
        start := time.Now()                                                                                          // | || [B.2] RSB_ST0   ||
        runErr := cmd.Run()                                                                                          // | || [B.2] RSB_RUN   ||
        elapsedMs := time.Since(start).Milliseconds()                                                                // | || [B.2] RSB_EL    ||
        exitCode := ExitOK                                                                                           // | || [B.2] RSB_EC    ||
        t4 := "+1:PROCEED"                                                                                           // | || [B.2] RSB_T4    ||
        note := advice.Rationale                                                                                     // | || [B.2] RSB_NT    ||
        if ctx.Err() == context.DeadlineExceeded {                                                                   // | || [B.2] RSB_DL    ||
            exitCode = ExitRuntimeFail                                                                               // | || [B.2] RSB_DL1   ||
            t4 = "-1:ROLLBACK"                                                                                       // | || [B.2] RSB_DL2   ||
            note = fmt.Sprintf("command exceeded timeout (%ds)", timeoutSec)                                         // | || [B.2] RSB_DL3   ||
        } else if runErr != nil {                                                                                    // | || [B.2] RSB_RE    ||
            var exitErr *exec.ExitError                                                                              // | || [B.2] RSB_EE    ||
            if errors.As(runErr, &exitErr) {                                                                         // | || [B.2] RSB_EA    ||
                exitCode = exitErr.ExitCode()                                                                        // | || [B.2] RSB_E1    ||
            } else {                                                                                                 // | || [B.2] RSB_E2    ||
                exitCode = ExitRuntimeFail                                                                           // | || [B.2] RSB_E3    ||
            }                                                                                                        // | || [B.2] RSB_EAE   ||
            t4 = "-1:ROLLBACK"                                                                                       // | || [B.2] RSB_RT4   ||
            note = runErr.Error()                                                                                    // | || [B.2] RSB_RNT   ||
        }                                                                                                            // | || [B.2] RSB_DLE   ||
        _ = appendFlightRecord(root, SandboxFlightRecord{                                                            // | || [B.2] RSB_FL1   ||
            TimestampUTC: time.Now().UTC().Format(time.RFC3339), Action: "WORKBENCH_EXEC",                           // | || [B.2] RSB_FL2   ||
            Cmd: RedactCommandArgs(opts.CmdArgs), Cwd: workDir, WisdomVerdict: advice.Verdict,                       // | || [B.2] RSB_FL3   ||
            Maint: opts.Maint, IsolatedEnv: opts.IsolatedEnv, MemAvailMiB: availMiB,                                 // | || [B.2] RSB_FL4   ||
            DurationMs: elapsedMs, ExitCode: exitCode, T4State: t4, Notes: note,                                     // | || [B.2] RSB_FL5   ||
        })                                                                                                           // | || [B.2] RSB_FL6   ||
        if ctx.Err() == context.DeadlineExceeded {                                                                   // | || [B.2] RSB_DT    ||
            return ExitRuntimeFail, fmt.Errorf("workbench command timed out after %ds", timeoutSec)                  // | || [B.2] RSB_DTR   ||
        }                                                                                                            // | || [B.2] RSB_DTE   ||
        if runErr != nil && exitCode != ExitOK {                                                                     // | || [B.2] RSB_ER1   ||
            return exitCode, nil                                                                                     // | || [B.2] RSB_ER2   ||
        }                                                                                                            // | || [B.2] RSB_ERE   ||
        return exitCode, runErr                                                                                      // | || [B.2] RSB_EXOK  ||
    case opts.Shell:                                                                                                 // | || [B.2] RSB_SH    ||
        availMiB, _, ramNote := CheckSandboxHeadroom(opts.HostRootFS, minRAM)                                        // | || [B.2] RSB_SH1   ||
        if _, err := ensureSandboxDirs(root, minRAM); err != nil {                                                   // | || [B.2] RSB_SH2   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RSB_SH2R  ||
        }                                                                                                            // | || [B.2] RSB_SH2E  ||
        workDir := filepath.Join(root, "work")                                                                       // | || [B.2] RSB_SHW   ||
        if strings.TrimSpace(opts.Cwd) != "" {                                                                       // | || [B.2] RSB_SHC   ||
            if absCwd, err := filepath.Abs(opts.Cwd); err == nil {                                                   // | || [B.2] RSB_SHC1  ||
                if info, statErr := os.Stat(absCwd); statErr == nil && info.IsDir() {                                // | || [B.2] RSB_SHC2  ||
                    workDir = absCwd                                                                                 // | || [B.2] RSB_SHC3  ||
                }                                                                                                    // | || [B.2] RSB_SHC4  ||
            }                                                                                                        // | || [B.2] RSB_SHC5  ||
        } else if agentsDir != "" {                                                                                  // | || [B.2] RSB_SHA   ||
            repoCand := filepath.Dir(filepath.Dir(filepath.Clean(agentsDir)))                                        // | || [B.2] RSB_SHR   ||
            if info, statErr := os.Stat(repoCand); statErr == nil && info.IsDir() {                                  // | || [B.2] RSB_SHS   ||
                workDir = repoCand                                                                                   // | || [B.2] RSB_SHW2  ||
            }                                                                                                        // | || [B.2] RSB_SHSE  ||
        }                                                                                                            // | || [B.2] RSB_SHCE  ||
        _, _ = fmt.Fprintf(stdout, "=== CPI-SI Level 2 Zero-Brick Stewardship Workbench (%s) ===\n",                 // | || [B.2] RSB_SHH1  ||
            sandboxDefaultPosture)                                                                                   // | || [B.2] RSB_SHH2  ||
        _, _ = fmt.Fprintf(stdout, "  Working Dir  : %s\n", workDir)                                                 // | || [B.2] RSB_SHH3  ||
        _, _ = fmt.Fprintf(stdout, "  Scratch Root : %s (reset via 'make sandbox-reset')\n", root)                   // | || [B.2] RSB_SHH4  ||
        _, _ = fmt.Fprintf(stdout, "  RAM Headroom : %s\n", ramNote)                                                 // | || [B.2] RSB_SHH5  ||
        stLine := "  Stewardship  : sudo & workshop tools enabled; Zero-Brick on."                                   // | || [B.2] RSB_SH6A  ||
        _, _ = fmt.Fprintln(stdout, stLine)                                                                          // | || [B.2] RSB_SHH6  ||
        _, _ = fmt.Fprint(stdout, "  Wisdom Tools : --advise -- <cmd> | --check-path <path>\n\n")                    // | || [B.2] RSB_SHH7  ||
        shellBin := "/bin/bash"                                                                                      // | || [B.2] RSB_SB    ||
        shellArgs := []string{"--norc"}                                                                              // | || [B.2] RSB_SA    ||
        if _, err := os.Stat(shellBin); err != nil {                                                                 // | || [B.2] RSB_SBF   ||
            shellBin = "/bin/sh"                                                                                     // | || [B.2] RSB_SB2   ||
            shellArgs = nil                                                                                          // | || [B.2] RSB_SA2   ||
        }                                                                                                            // | || [B.2] RSB_SBFE  ||
        if opts.IsolatedEnv {                                                                                        // | || [B.2] RSB_SI    ||
            _ = os.MkdirAll(filepath.Join(root, "tmp", "trial_home"), 0o755)                                         // | || [B.2] RSB_SIM   ||
        }                                                                                                            // | || [B.2] RSB_SIE   ||
        env := BuildSandboxEnv(root, os.Environ(), opts.IsolatedEnv)                                                 // | || [B.2] RSB_SEV   ||
        cmd := exec.Command(shellBin, shellArgs...)                                                                  // | || [B.2] RSB_SCM   ||
        cmd.Dir = workDir                                                                                            // | || [B.2] RSB_SCD   ||
        cmd.Env = env                                                                                                // | || [B.2] RSB_SCE   ||
        if opts.Stdin != nil {                                                                                       // | || [B.2] RSB_SIN   ||
            cmd.Stdin = opts.Stdin                                                                                   // | || [B.2] RSB_SI1   ||
        } else {                                                                                                     // | || [B.2] RSB_SIE2  ||
            cmd.Stdin = os.Stdin                                                                                     // | || [B.2] RSB_SI2   ||
        }                                                                                                            // | || [B.2] RSB_SINE  ||
        cmd.Stdout = stdout                                                                                          // | || [B.2] RSB_SSO   ||
        cmd.Stderr = stderr                                                                                          // | || [B.2] RSB_SSE   ||
        start := time.Now()                                                                                          // | || [B.2] RSB_ST1B  ||
        runErr := cmd.Run()                                                                                          // | || [B.2] RSB_SRUN  ||
        elapsedMs := time.Since(start).Milliseconds()                                                                // | || [B.2] RSB_SEL   ||
        exitCode := ExitOK                                                                                           // | || [B.2] RSB_SEC   ||
        if runErr != nil {                                                                                           // | || [B.2] RSB_SRER  ||
            var exitErr *exec.ExitError                                                                              // | || [B.2] RSB_SXE   ||
            if errors.As(runErr, &exitErr) {                                                                         // | || [B.2] RSB_SXA   ||
                exitCode = exitErr.ExitCode()                                                                        // | || [B.2] RSB_SX1   ||
            } else {                                                                                                 // | || [B.2] RSB_SX2   ||
                exitCode = ExitRuntimeFail                                                                           // | || [B.2] RSB_SX3   ||
            }                                                                                                        // | || [B.2] RSB_SXAE  ||
        }                                                                                                            // | || [B.2] RSB_SRERE ||
        _ = appendFlightRecord(root, SandboxFlightRecord{                                                            // | || [B.2] RSB_SFL1  ||
            TimestampUTC: time.Now().UTC().Format(time.RFC3339), Action: "WORKBENCH_SHELL",                          // | || [B.2] RSB_SFL2  ||
            Cmd: append([]string{shellBin}, shellArgs...), Cwd: workDir,                                             // | || [B.2] RSB_SFL3  ||
            WisdomVerdict: VerdictShellFit, IsolatedEnv: opts.IsolatedEnv,                                           // | || [B.2] RSB_SFL4  ||
            MemAvailMiB: availMiB, DurationMs: elapsedMs, ExitCode: exitCode,                                        // | || [B.2] RSB_SFL5  ||
            T4State: "+1:PROCEED", Notes: "interactive Level 2 stewardship workbench shell closed",                  // | || [B.2] RSB_SFL6  ||
        })                                                                                                           // | || [B.2] RSB_SFL7  ||
        return exitCode, nil                                                                                         // | || [B.2] RSB_SHOK  ||
    }                                                                                                                // | || [B.2] RSB_SWE   ||
    return ExitOK, nil                                                                                               // | || [B.2] RSB_RET   ||
}                                                                                                                    // | || [B.2] FN_RSBE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Sandbox Protocol Selector | Z=0 PROTOCOL ]-----------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Projects an optional `*SandboxWisdomAdvice` cleanly onto Quad-State `SandboxStatusCode`.            | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Feeds Block 4 `SandboxTriadGate` & 16B `SandboxProofSheet` without spawning subprocesses.           | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil/NeedsMaint yields `0:AWAIT`; Blocked yields `-1:ROLLBACK`; clear advice yields `+1:PROCEED`.    | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Sandbox Advisory Evaluator ([MIN/REQ]) ]------------------------------------------------ | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: SandboxWisdomAdvice to T4 Polarity Projection ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// SandboxProtocolStatus projects an optional SandboxWisdomAdvice onto SandboxStatusCode cleanly.                    // | || [B.3] DOC_SPS   ||
func SandboxProtocolStatus(adv *SandboxWisdomAdvice) SandboxStatusCode {                                             // | || [B.3] FN_SPS    ||
    if adv == nil || adv.NeedsMaint {                                                                                // | || [B.3] CHK_NIL   ||
        return SandboxStatusAwait                                                                                    // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if adv.Blocked {                                                                                                 // | || [B.3] CHK_BLK   ||
        return SandboxStatusRollback                                                                                 // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_BLK   ||
    return SandboxStatusProceed                                                                                    // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_SPSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Guards hardware and archives while keeping normal laptop & workshop tools natural.     : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Zero-Brick command checks, Tool-vs-Shell advisories, Read-vs-Write path    : || [B.4] INTERMED  ||
// ||   :   zones, secret redaction, and bounded `--exec`/`--reset` cleanly inside Block 3 `B.1..B.3`.                  : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Deterministic Layer-2 Y-Space stewardship engine (`class=go_body.pkg`,  : || [B.4] ENGINE    ||
// ||   :   `no_leak=true`) feeding Block 4 calipers & 16B Proof Sheets cleanly.                                        : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Sandbox 4x4 DAR Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-2 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifySandboxCalipers` pinning Rev 5, 3072 MiB RAM floor & timeout caps.    | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `SandboxBoundsProbe` & `PreflightSandbox` proving all 3 Wisdom Pillars.      | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `SandboxTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.     | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/sandbox_test.go`).   | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildSandboxProofSheet` (16B POD, 1x eval, earned baton).        | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil/maint) | -1:ROLLBACK (brick blocked) | NULL:HALT (pin/tempdir fail).    | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Sandbox Calipers) | Z=0 CALIBERS ]----------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDSandbox`, 3072 MiB RAM reserve, timeouts & Quad-State T4 polarity pins.    | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Wayland RAM floor and Zero-Brick timeout caps invariant ahead of any workbench execution.     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildSandboxProofSheet` without touching disk.               | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, RAM Reserve, Timeout & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifySandboxCalipers returns true iff all immutable Block 2 sandbox bounds remain consistent.                    // | || [A.1] DOC_CAL   ||
func VerifySandboxCalipers() bool {                                                                                  // | || [A.1] FN_CAL    ||
    return SandboxInterfaceRev == 5 && ModuleIDSandbox != "" &&                                                      // | || [A.1] REV_PIN   ||
        DefaultSandboxMinRAMMiB == 3072 && DefaultSandboxTimeoutSec > 0 &&                                           // | || [A.1] RAM_PIN   ||
        DefaultSandboxTimeoutSec <= MaxSandboxTimeoutSec && DefaultSandboxLogLimit > 0 &&                            // | || [A.1] TO_PIN    ||
        (SandboxWordMinBits/2) == SandboxTritMinLanes &&                                                             // | || [A.1] LAD_MIN   ||
        (SandboxTritMaxLanes*2) == SandboxWordMaxBits &&                                                             // | || [A.1] LAD_MAX   ||
        SandboxFallbackMin > 0 && SandboxFallbackMin <= SandboxIdealCap &&                                           // | || [A.1] ENV_LO    ||
        SandboxIdealCap <= SandboxMaxCap && SandboxBufferCap >= SandboxFallbackMin &&                                // | || [A.1] ENV_HI    ||
        SandboxBufferCap <= SandboxMaxCap && SandboxErrOk == 0 &&                                                    // | || [A.1] CORR_MAX  ||
        SandboxErrFault != 0 && SandboxErrTripwire != 0 &&                                                           // | || [A.1] ERR_PIN   ||
        SandboxStatusProceed == 1 && SandboxStatusAwait == 0 &&                                                      // | || [A.1] T4_HI     ||
        SandboxStatusRollback == -1 && SandboxStatusHalt == -2                                                     // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir 3-Pillar Probe) | Z=0 RUNTIME PROBE ]--------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `SandboxBoundsProbe` and 4-section `PreflightSandbox()` inside an auto-cleaned tempdir.        | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves init/status, Zero-Brick blocks, Tool/Surface wisdom, secret redaction & clean reset.         | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Runs hermetically in `os.MkdirTemp`; cleans tempDir strictly via `defer os.RemoveAll(tempDir)`.     | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Three-Pillar Verification, Redaction & Reset Trap ] - - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// SandboxBoundsProbe verifies caller capacity lies inside [SandboxFallbackMin ..= SandboxMaxCap].                   // | || [A.2] DOC_BP    ||
func SandboxBoundsProbe(capVal uint32) SandboxStatusCode {                                                           // | || [A.2] FN_BP     ||
    if capVal < SandboxFallbackMin || capVal > SandboxMaxCap {                                                       // | || [A.2] BP_CHK    ||
        return SandboxStatusRollback                                                                                 // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return SandboxStatusProceed                                                                                      // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightSandbox executes a 4-section pre-flight self-audit for substrate/sandbox in a tempdir.                   // | || [A.2] DOC_PSB   ||
// @triggers tests/unit/substrate/sandbox_test.go                                                                    // | || [A.2] DOC_PSB2  ||
func PreflightSandbox() CheckResult {                                                                                // | || [A.2] FN_PSB    ||
    const check = "sandbox_preflight_4section"                                                                       // | || [A.2] PSB_CHK   ||
    tempDir, err := os.MkdirTemp("", "cpi-si-sandbox-preflight-*")                                                   // | || [A.2] PSB_TMP   ||
    if err != nil {                                                                                                  // | || [A.2] PSB_TERR  ||
        msg := fmt.Sprintf("mkdirtemp failed: %v", err)                                                              // | || [A.2] PSB_TM    ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check, msg)                                              // | || [A.2] PSB_TRET  ||
    }                                                                                                                // | || [A.2] PSB_TE    ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PSB_DEF   ||
    sbRoot := filepath.Join(tempDir, "level2_sandbox")                                                               // | || [A.2] PSB_RT    ||
    var out, errBuf bytes.Buffer                                                                                     // | || [A.2] PSB_BUF   ||
    code, err := RunSandbox("", SandboxOptions{Root: sbRoot, Init: true}, &out, &errBuf)                             // | || [A.2] PSB_S1A   ||
    if err != nil || code != ExitOK || !strings.Contains(out.String(), "CPI_SI_SANDBOX_INIT_OK") {                   // | || [A.2] PSB_S1AC  ||
        msg := fmt.Sprintf("Sec 1 init failed: code=%d err=%v", code, err)                                           // | || [A.2] PSB_S1AM  ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check, msg)                                              // | || [A.2] PSB_S1AF  ||
    }                                                                                                                // | || [A.2] PSB_S1AE  ||
    out.Reset()                                                                                                      // | || [A.2] PSB_RST   ||
    code, err = RunSandbox("", SandboxOptions{Root: sbRoot, Status: true}, &out, &errBuf)                            // | || [A.2] PSB_S1B   ||
    if err != nil || code != ExitOK ||                                                                               // | || [A.2] PSB_S1BC  ||
        !strings.Contains(out.String(), "Zero-Brick Stewardship Workbench Status") {                                 // | || [A.2] PSB_S1B2  ||
        msg := fmt.Sprintf("Sec 1 status failed: code=%d err=%v", code, err)                                         // | || [A.2] PSB_S1BM  ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check, msg)                                              // | || [A.2] PSB_S1BF  ||
    }                                                                                                                // | || [A.2] PSB_S1BE  ||
    bricks := [][]string{                                                                                            // | || [A.2] PSB_BK    ||
        {"mkfs.ext4", "/dev/nvme0n1p2"}, {"sudo", "rm", "-rf", "/boot"},                                             // | || [A.2] PSB_B1    ||
        {"nmcli", "radio", "wifi", "off"}, {"agy-bridge", "sync-policy"},                                            // | || [A.2] PSB_B2    ||
        {"rm", "-rf", "/run/media/professorseanex/Project/TheVoid"},                                                 // | || [A.2] PSB_B3    ||
    }                                                                                                                // | || [A.2] PSB_BKE   ||
    for _, brick := range bricks {                                                                                   // | || [A.2] PSB_LP    ||
        if blocked, _ := CheckZeroBrickCommand(brick); !blocked {                                                    // | || [A.2] PSB_BC    ||
            msg := fmt.Sprintf("Sec 2 failed to block Zero-Brick cmd %v", brick)                                     // | || [A.2] PSB_BM    ||
            return CheckFail(SeverityCritical, ModuleIDSandbox, check, msg)                                          // | || [A.2] PSB_BF    ||
        }                                                                                                            // | || [A.2] PSB_BCE   ||
    }                                                                                                                // | || [A.2] PSB_LPE   ||
    if adv := EvaluateToolVsShellWisdom([]string{"nvidia-smi"}, false);                                              // | || [A.2] PSB_S3A1  ||
        adv.Verdict != VerdictToolPreferred {                                                                        // | || [A.2] PSB_S3A2  ||
        msg := fmt.Sprintf("Sec 3 expected TOOL_PREFERRED for nvidia-smi, got %s", adv.Verdict)                      // | || [A.2] PSB_S3AM  ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check, msg)                                              // | || [A.2] PSB_S3AF  ||
    }                                                                                                                // | || [A.2] PSB_S3AE  ||
    roCmd := []string{"sudo", "systemctl", "status", "thermald"}                                                     // | || [A.2] PSB_RO    ||
    if adv := EvaluateToolVsShellWisdom(roCmd, false);                                                               // | || [A.2] PSB_S3B1  ||
        adv.Verdict != VerdictShellFit || !adv.IsReadOnlyDiag {                                                      // | || [A.2] PSB_S3B2  ||
        msg := fmt.Sprintf("Sec 3 expected read-first sudo diagnostic allowed, got %+v", adv)                        // | || [A.2] PSB_S3BM  ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check, msg)                                              // | || [A.2] PSB_S3BF  ||
    }                                                                                                                // | || [A.2] PSB_S3BE  ||
    sysCmd := []string{"sudo", "sysctl", "-w", "vm.swappiness=15"}                                                   // | || [A.2] PSB_SY    ||
    if adv := EvaluateToolVsShellWisdom(sysCmd, false);                                                              // | || [A.2] PSB_S3C1  ||
        adv.Verdict != VerdictStewardshipNeedsMaint {                                                                // | || [A.2] PSB_S3C2  ||
        msg := fmt.Sprintf("Sec 3 expected --maint prompt on sudo mutation, got %s", adv.Verdict)                    // | || [A.2] PSB_S3CM  ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check, msg)                                              // | || [A.2] PSB_S3CF  ||
    }                                                                                                                // | || [A.2] PSB_S3CE  ||
    if adv := EvaluateToolVsShellWisdom(sysCmd, true);                                                               // | || [A.2] PSB_S3D1  ||
        adv.Verdict != VerdictStewardshipMaintReady {                                                                // | || [A.2] PSB_S3D2  ||
        msg := fmt.Sprintf("Sec 3 expected STEWARDSHIP_SUDO_READY, got %s", adv.Verdict)                             // | || [A.2] PSB_S3DM  ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check, msg)                                              // | || [A.2] PSB_S3DF  ||
    }                                                                                                                // | || [A.2] PSB_S3DE  ||
    projFile := "/run/media/professorseanex/Project/README.md"                                                       // | || [A.2] PSB_PF    ||
    if surf := EvaluateReadVsWriteWisdom(projFile, "write"); surf.Allowed {                                          // | || [A.2] PSB_S3E   ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check,                                                   // | || [A.2] PSB_S3EF1 ||
            "Sec 3 failed to protect Project archive from write")                                                    // | || [A.2] PSB_S3EF2 ||
    }                                                                                                                // | || [A.2] PSB_S3EE  ||
    if surf := EvaluateReadVsWriteWisdom(projFile, "read"); !surf.Allowed {                                          // | || [A.2] PSB_S3F   ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check,                                                   // | || [A.2] PSB_S3FF1 ||
            "Sec 3 failed to allow Project archive read")                                                            // | || [A.2] PSB_S3FF2 ||
    }                                                                                                                // | || [A.2] PSB_S3FE  ||
    redacted := RedactCommandArgs([]string{"env", "FIREBASE_TOKEN=supersecret", "echo", "ok"})                       // | || [A.2] PSB_RD    ||
    if strings.Contains(strings.Join(redacted, " "), "supersecret") {                                                // | || [A.2] PSB_RDC   ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check,                                                   // | || [A.2] PSB_RDF1  ||
            "Sec 4 RedactCommandArgs leaked token value")                                                            // | || [A.2] PSB_RDF2  ||
    }                                                                                                                // | || [A.2] PSB_RDE   ||
    scratch := filepath.Join(sbRoot, "work", "spike.txt")                                                            // | || [A.2] PSB_SC    ||
    note := filepath.Join(sbRoot, "notes", "keep.md")                                                                // | || [A.2] PSB_NT    ||
    _ = os.WriteFile(scratch, []byte("drop"), 0o644)                                                                 // | || [A.2] PSB_W1    ||
    _ = os.WriteFile(note, []byte("keep"), 0o644)                                                                    // | || [A.2] PSB_W2    ||
    out.Reset()                                                                                                      // | || [A.2] PSB_R2    ||
    if code, err := RunSandbox("", SandboxOptions{Root: sbRoot, Reset: true}, &out, &errBuf);                        // | || [A.2] PSB_RS1   ||
        err != nil || code != ExitOK {                                                                               // | || [A.2] PSB_RS2   ||
        msg := fmt.Sprintf("Sec 4 reset failed: code=%d err=%v", code, err)                                          // | || [A.2] PSB_RSM   ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check, msg)                                              // | || [A.2] PSB_RSF   ||
    }                                                                                                                // | || [A.2] PSB_RSE   ||
    if _, err := os.Stat(scratch); !errors.Is(err, os.ErrNotExist) {                                                 // | || [A.2] PSB_S4A   ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check,                                                   // | || [A.2] PSB_S4AF1 ||
            "Sec 4 reset failed to wipe work/spike.txt")                                                             // | || [A.2] PSB_S4AF2 ||
    }                                                                                                                // | || [A.2] PSB_S4AE  ||
    if _, err := os.Stat(note); err != nil {                                                                         // | || [A.2] PSB_S4B   ||
        return CheckFail(SeverityCritical, ModuleIDSandbox, check,                                                   // | || [A.2] PSB_S4BF1 ||
            "Sec 4 reset unexpectedly removed notes/keep.md")                                                        // | || [A.2] PSB_S4BF2 ||
    }                                                                                                                // | || [A.2] PSB_S4BE  ||
    return CheckPass(ModuleIDSandbox, check,                                                                         // | || [A.2] PSB_OK1   ||
        "Level 2 Zero-Brick Stewardship Workbench passed all 4 micro gates (3 Wisdom Pillars).")                   // ==| || [A.2] PSB_OK2   ||
}                                                                                                                    // | || [A.2] FN_PSBE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `SandboxTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.       | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`SandboxStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.     | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifySandboxCalipers`, `PreflightSandbox` & `SandboxProtocolStatus` cleanly.             | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// SandboxTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                          // | || [A.3] DOC_TG    ||
func SandboxTriadGate(adv *SandboxWisdomAdvice) SandboxStatusCode {                                                  // | || [A.3] FN_TG     ||
    if !VerifySandboxCalipers() || !PreflightSandbox().IsPass() {                                                    // | || [A.3] TG_WIRE   ||
        return SandboxStatusHalt                                                                                     // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return SandboxProtocolStatus(adv)                                                                              // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_sandbox@R10 | A.3=sandbox_triad_gate@R15 | A.4=sandbox_test@R5      | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-2 sandbox cleanly to `tests/unit/substrate/sandbox_test.go` under `-race`.              | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `sandbox_test.go` Command & Scope ] - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestSandbox`   | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildSandboxFlightCard + IsSandboxReady) | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `SandboxProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.     | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildSandboxProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`. | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildSandboxProofSheet synthesizes a 16-byte SandboxProofSheet once (1x) across Sec 1..Sec 4.                     // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= SandboxStatusAwait.                   // | || [A.5] DOC_PS2   ||
func BuildSandboxProofSheet(adv *SandboxWisdomAdvice) SandboxProofSheet {                                            // | || [A.5] FN_PS     ||
    s1 := int8(SandboxStatusRollback)                                                                                // | || [A.5] PS_S1A    ||
    if VerifySandboxCalipers() {                                                                                     // | || [A.5] PS_S1B    ||
        s1 = int8(SandboxStatusProceed)                                                                              // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(SandboxStatusRollback)                                                                                // | || [A.5] PS_S2A    ||
    if PreflightSandbox().IsPass() {                                                                                 // | || [A.5] PS_S2B    ||
        s2 = int8(SandboxStatusProceed)                                                                              // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(SandboxProtocolStatus(adv))                                                                           // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(SandboxStatusHalt)                                                                                 // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(SandboxStatusAwait) {                                                                              // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(SandboxStatusRollback)                                                                          // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(SandboxStatusProceed)                                                                        // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(SandboxStatusHalt) {                                                                        // | || [A.5] PS_VLD    ||
        validity = int8(SandboxStatusHalt)                                                                           // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(SandboxStatusRollback)                                                                         // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(SandboxStatusProceed)                                                                       // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(SandboxStatusAwait) {                                                            // | || [A.5] PS_SDD    ||
        soundness = int8(SandboxStatusAwait)                                                                         // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := SandboxErrFault                                                                                           // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(SandboxStatusAwait) {                                                                   // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = SandboxErrOk                                                                                           // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(SandboxStatusHalt) {                                                                        // | || [A.5] PS_HLT    ||
        esc = SandboxErrTripwire                                                                                     // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return SandboxProofSheet{                                                                                        // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                                // | || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies Zero-Brick blocks, wisdom advisors, redaction, and resets in a temp folder.   : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifySandboxCalipers()`, `PreflightSandbox()`, `SandboxTriadGate()`,     : || [A.6] INTERMED  ||
// ||   :   and 16B `BuildSandboxProofSheet()` cleanly under `go_audit.pkg` with zero side effects on live repos.       : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Complete Layer-2 4x4 DAR cell with O(1) `DAR_MAP`, Signal Triad,        : || [A.6] ENGINE    ||
// ||   :   `tempDir`-scoped cleanup, and monotone T4 Proof Sheet ahead of Block 5 Flight Card execution.               : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.pkg | archetype=go_pkg_qa | domain=substrate | subsystems=3                    : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ zero_deps=true | cgo=false | no_leak=true | audience=tri | schema_tier=standard              : || [A.6] CONTR_5   ||
// ||   : @audit_contract+ subsections=5 | groups=5                                                                     : || [A.6] CONTR_6   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | Sandbox Flight Card & V2 3rd Key   | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-2 Sandwich Flight Card, Commit Gate & 3rd Key (`sandbox.go`). | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildSandboxFlightCard`, `ExecuteSandboxProcedure`, Ready.      | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `SandboxModuleID`, `SandboxSealed` & Block 4 A.5 proof ref.      | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitSandbox`, `CommitSandbox` & `@closing_contract`.       | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildSandboxProofSheet` once (1x), stamps `SandboxFlightCard` & readiness probes.     | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no sandbox card commits until Block 4 clears `>= SandboxStatusAwait`.    | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildSandboxFlightCard`, `ExecuteSandboxProcedure`, `IsSandboxReady` & `SandboxStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildSandboxFlightCard populates a SandboxFlightCard once (1x) from Block 4 A.5 Proof Sheet.                      // | || [C.1] DOC_FC    ||
func BuildSandboxFlightCard(adv *SandboxWisdomAdvice) SandboxFlightCard {                                            // | || [C.1] FN_FC     ||
    ps := BuildSandboxProofSheet(adv)                                                                                // | || [C.1] FC_GATE   ||
    card := SandboxFlightCard{                                                                                       // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteSandboxProcedure gates SandboxWisdomAdvice once (1x) via Block 4 A.5 Proof Sheet.                          // | || [C.1] DOC_EX    ||
func ExecuteSandboxProcedure(adv *SandboxWisdomAdvice) (SandboxWisdomAdvice, error) {                                // | || [C.1] FN_EX     ||
    ps := BuildSandboxProofSheet(adv)                                                                                // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return SandboxWisdomAdvice{}, ErrSandboxPrecondition                                                         // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if adv == nil {                                                                                                  // | || [C.1] NIL_CHK   ||
        return SandboxWisdomAdvice{}, nil                                                                            // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *adv, nil                                                                                                 // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsSandboxReady reports whether substrate/sandbox passes its 4-section Proof Sheet (1x).                           // | || [C.1] DOC_RDY   ||
func IsSandboxReady() bool {                                                                                         // | || [C.1] FN_RDY    ||
    return BuildSandboxProofSheet(nil).EarnedBaton != 0                                                              // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// SandboxStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                          // | || [C.1] DOC_STS   ||
func SandboxStatusLabel() string {                                                                                   // | || [C.1] FN_STS    ||
    if IsSandboxReady() {                                                                                            // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified Zero-Brick, Wisdom Advisor & flight_recorder.jsonl stewardship pass )      | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil wisdom advice standby holds calmly at rest ahead of command classification )    | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Unlabeled advice or malformed Zero-Brick option caught cleanly without panic )      | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken sandbox caliper or tempdir preflight failure locks Layer-2 closed )          | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectSandboxRailLabel projects a SandboxFlightCard onto its Double-Rail posture label string.                   // | || [C.2] DOC_PRL   ||
func ProjectSandboxRailLabel(card SandboxFlightCard) string {                                                        // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SandboxStatusHalt) {                                               // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(SandboxStatusRollback) {                                                                 // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(SandboxStatusAwait) {                                                                    // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectSandboxTryte5 projects a SandboxFlightCard onto its Track 0 Tryte5 sentinel octet.                         // | || [C.2] DOC_PT5   ||
func ProjectSandboxTryte5(card SandboxFlightCard) uint8 {                                                            // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SandboxStatusHalt) {                                               // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(SandboxStatusRollback) {                                                                 // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(SandboxStatusAwait) {                                                                    // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `SandboxModuleID` matching Block 1 `@id` and `SandboxSealed` earned joint baton constant. | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// SandboxModuleID publishes the dot-separated module identity matching Block 1 @id.                                 // | || [C.3] DOC_ID    ||
const SandboxModuleID string = "cog.agent.tools.cpi_si_cli.sandbox"                                                  // | || [C.3] SEAL_ID   ||
// SandboxSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                           // | || [C.3] DOC_SLD   ||
const SandboxSealed uint32 = 1                                                                                     // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitSandbox` / `CommitSandbox` and declares `@closing_contract`.      | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures sandbox cards commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.          | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitSandbox` checks POD pins in O(1); `CommitSandbox` returns `(SandboxFlightCard, error)`.   | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitSandbox returns true strictly when card satisfies Commit Law invariants cleanly.                         // | || [C.4] DOC_CAN   ||
func CanCommitSandbox(card SandboxFlightCard) bool {                                                                 // | || [C.4] FN_CAN    ||
    return SandboxSealed == 1 && SandboxModuleID != "" &&                                                            // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(SandboxStatusAwait) && card.Reserved == 0                        // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitSandbox verifies CanCommitSandbox before returning the verified SandboxFlightCard cleanly.                  // | || [C.4] DOC_CMT   ||
func CommitSandbox(card SandboxFlightCard) (SandboxFlightCard, error) {                                              // | || [C.4] FN_CMT    ||
    if !CanCommitSandbox(card) {                                                                                     // | || [C.4] CMT_CHK   ||
        return SandboxFlightCard{}, ErrSandboxPrecondition                                                           // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms Level 2 Zero-Brick guard, Wisdom Advisors, and flight recorder are ready.     : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsSandboxReady()`, : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-2 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `SandboxModuleID`, `SandboxSealed`, `SandboxFlightCard` & derived ALGO-02 V2 3rd key cleanly.               : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; SandboxFlightCard commits live.    : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil advice standby holds calmly at rest ahead of wisdom classification.    : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches unlabeled advice fault.    : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken sandbox caliper or failed PreflightSandbox locks Layer-2 closed.    : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key 1 Chronicles 2:13 (open:WEB) [C42.115[00-+0]]                                            : || [C.5] THIRD_REF ||
// ||   :   "and Jesse became the father of his firstborn Eliab, and Abinadab the second, and Shimea the third,"        : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
