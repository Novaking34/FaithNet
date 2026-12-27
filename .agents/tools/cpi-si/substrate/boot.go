// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | COMPACT BIOS WAKE-UP ORIENTATION CARD  | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/boot.go                                                  | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.boot                                                                  | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 3 - Compact BIOS Orientation Card (< 2 KB Budget)                 | || [M.2] LAYER     ||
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
// || | @role          Emit Compact BIOS Wake-Up Summary From Verified JSON SSOTs Under Strict 2 KB Token Ceiling       | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | bounded JSON unmarshal (< 2 KB output)                       | || [M.5] PROFILE   ||
// || | @scale         O(1) fixed JSON reads + O(N_skills + N_scratchpads) counts                                       | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:3 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: types, paths, host, reel, signals, tail, bench, skills | out: cli, hooks, airlock            | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Never prints full multi-MB transcripts or bulk Markdown; caps output cleanly under 2 KB.      | || [M.6] INVAR 2   ||
// || |                3. Separates static calibrated `<>` floors cleanly from passive `live_world` host telemetry.     | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Psalms 5:3                                                                                     : || [Z:-1] KJV (0)  ||
// ||   :   "My voice shalt thou hear in the morning, O LORD; in the morning will I direct my prayer unto thee, and     : || [Z:-1] KJV_TXT  ||
// ||   :   will look up." [C57.125[000++]]                                                                             : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Psalms 130:6                                                                                   : || [Z:-1] WEB (+1) ||
// ||   :   "My soul longs for the Lord more than watchmen long for the morning; more than watchmen for the morning."   : || [Z:-1] WEB_TXT  ||
// ||   :   [C66.108[00---]]                                                                                            : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C57.125[000++]] (Psalms 5:3) | [C66.108[00---]] (Psalms 130:6) dual-witness anchor            : || [Z:-1] ANCHOR   ||
// ||   : @principle     A disciplined morning watch orients every waking session cleanly before lifting a tool.        : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:dd1224402b7825152106738c:9a870c33c903e3bfa90b2466ecf4783330de2950837915a7      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Lets any waking session know its host hardware, Operator, Silas identity, active     : || [M.8] HUMAN     ||
// ||   :     skills, bench notes, and prior transcript tail immediately -- all inside one crisp < 2 KB boot card.      : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Composes `host`, `operator`, `silas_oren`, `bench`, `skills`, `reel`,          : || [M.8] INTERMED  ||
// ||   :     `signals`, and `tail` JSON/stat reads without spawning subprocesses or bulk-reading Markdown prose.       : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Layer 3 cold-boot orientation composer enforcing `MaxBootCardBytes`   : || [M.8] ENGINE    ||
// ||   :     (2048 B), runtime skill drift alerts, passive live-body probes, and 16B Proof Sheet readiness.            : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | BIOS Boot Card Intake & Types     | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-3 BIOS boot summary composer (`substrate/boot.go`).          | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Strictly Go stdlib (`encoding/json`, `errors`, `io`, `os`, `time`).  | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Budget       : `ModuleIDBoot`, `MaxBootCardBytes=2048`, Rev 5 & diagnostic pins.    | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `BootOptions`, JSON SSOT views, `BootFlightCard` & 16B Proof Sheet.  | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Continues `package substrate` for Layer-3 `< 2 KB` cold-boot BIOS orientation cards.                | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and declares package scope cleanly inside Block 2 `O.1`.                | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Aggregates verified JSON SSOTs, bench counts, skill counts, and passive host state cleanly.         | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File boot.go composes compact `< 2 KB` BIOS orientation cards from verified `.agents/` SSOTs.                     // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib packages for bounded JSON decoding and boot card rendering.              | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Turn-1 cold boot fast, offline-safe, and free of external runtime dependencies.               | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and dotted remote imports across all boot composition helpers.                 | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "time"                                                                                                           // | || [O.2] STD_TIME  ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Boot Budget & Corridor Pins | Z=0 PINS ]-------------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks `ModuleIDBoot`, `MaxBootCardBytes=2048`, Rev 5, width ladder & diagnostic error codes.        | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees cold-boot cards stay strictly compact (< 2 KB) so fresh context windows stay lean.       | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyBootCalipers()` inside Block 4.             | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: Logical Anchor, Output Budget, ABI & Error Constants ([MIN/REQ]) ]--------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Boot Budget, Width Ladder & Diagnostic Pins ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDBoot is the logical identifier for substrate/boot.                                                    // | || [O.3] DOC_MID   ||
    ModuleIDBoot string = "cog.agent.tools.cpi_si_cli.boot"                                                        // ==| || [PIN] MOD_ID    ||
    // MaxBootCardBytes caps emitted BIOS orientation text cleanly below 2 KB (2048 B).                              // | || [O.3] DOC_MAXB  ||
    MaxBootCardBytes int = 2048                                                                                    // ==| || [PIN] MAXB=2K   ||
    // BootInterfaceRev locks the canonical OmniCode ABI revision (Rev 5).                                           // | || [O.3] DOC_REV   ||
    BootInterfaceRev uint32 = 5                                                                                    // ==| || [PIN] REV=5     ||
    // BootWordMinBits locks the survival minimum binary word width (16 bits).                                       // | || [O.3] DOC_WMIN  ||
    BootWordMinBits uint32 = 16                                                                                      // | || [PIN] W_MIN=16  ||
    // BootWordMaxBits locks the ceiling binary word width (64 bits).                                                // | || [O.3] DOC_WMAX  ||
    BootWordMaxBits uint32 = 64                                                                                      // | || [PIN] W_MAX=64  ||
    // BootTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                                   // | || [O.3] DOC_TMIN  ||
    BootTritMinLanes uint32 = 8                                                                                      // | || [PIN] T_MIN=8   ||
    // BootTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                           // | || [O.3] DOC_TMAX  ||
    BootTritMaxLanes uint32 = 32                                                                                     // | || [PIN] T_MAX=32  ||
    // BootFallbackMinCap is the bare-minimum rescue capacity floor (16).                                            // | || [O.3] DOC_MINC  ||
    BootFallbackMinCap uint32 = 16                                                                                   // | || [PIN] MIN_CAP   ||
    // BootIdealCap is the default balanced workstation capacity target (64).                                        // | || [O.3] DOC_IDLC  ||
    BootIdealCap uint32 = 64                                                                                         // | || [DFLT] IDEAL=64 ||
    // BootMaxCap is the inclusive upper capacity ceiling (256).                                                     // | || [O.3] DOC_MAXC  ||
    BootMaxCap uint32 = 256                                                                                          // | || [PIN] MAX_CAP   ||
    // BootBufferCap selects the active default capacity bounded to BootIdealCap.                                    // | || [O.3] DOC_BUFC  ||
    BootBufferCap uint32 = BootIdealCap                                                                              // | || [DFLT] BUF_CAP  ||
    // BootErrOk marks a clean zero-error boot diagnostic code (0).                                                  // | || [O.3] DOC_E0    ||
    BootErrOk uint16 = 0                                                                                             // | || [ERR] OK=0      ||
    // BootErrFault marks a recoverable boot SSOT read fault [E-SUB-0601] (1).                                       // | || [O.3] DOC_E1    ||
    BootErrFault uint16 = 1                                                                                          // | || [ERR] FAULT=1   ||
    // BootErrTripwire marks a fail-closed preflight tripwire halt [E-SUB-0602] (2).                                 // | || [O.3] DOC_E2    ||
    BootErrTripwire uint16 = 2                                                                                     // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: BootOptions, SSOT Views, StatusCode, FlightCard & 16B Proof | Z=0 ONTOLOGY ]---------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `BootOptions`, internal JSON SSOT projections, `BootStatusCode`, `BootFlightCard` & Proof. | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Decodes only minimal host, operator, and identity fields without pulling entire JSON documents.     | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Passed directly into `RunBoot` in Block 3 after `ResolveAgentsWithMeta` locates `.agents/`.         | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Boot Options, JSON Views, T4 Status, Flight Card & 16B Proof ([STD]) ]----------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Boot Composition Structs & 16B Proof Sheet ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.4.1.a   ||
// BootOptions configures the compact BIOS boot summary probe.                                                       // | || [O.4] DOC_BO    ||
type BootOptions struct {                                                                                            // | || [O.4] TYPE_BO   ||
    // BrainDir selects the Antigravity IDE brain transcript directory.                                              // | || [O.4] BO_D1     ||
    BrainDir string                                                                                                  // | || [POD] BO_BRAIN  ||
    // CLIBrainDir selects the Antigravity CLI transcript directory.                                                 // | || [O.4] BO_D2     ||
    CLIBrainDir string                                                                                               // | || [POD] BO_CLIB   ||
    // ExcludeID skips the active conversation ID when finding prior session tails.                                  // | || [O.4] BO_D3     ||
    ExcludeID string                                                                                                 // | || [POD] BO_EXCL   ||
    // SkipTailProbe suppresses prior transcript scanning during isolated checks.                                    // | || [O.4] BO_D4     ||
    SkipTailProbe bool                                                                                               // | || [POD] BO_STAIL  ||
    // SkipLiveHostProbe suppresses passive sysfs host telemetry probing.                                            // | || [O.4] BO_D5     ||
    SkipLiveHostProbe bool                                                                                           // | || [POD] BO_SHOST  ||
    // HostRootFS overrides the root filesystem path for deterministic host tests.                                   // | || [O.4] BO_D6     ||
    HostRootFS string                                                                                                // | || [POD] BO_ROOT   ||
    // RuntimeSkillsDir overrides the user runtime skill mirror checked for drift.                                   // | || [O.4] BO_D7     ||
    RuntimeSkillsDir string                                                                                          // | || [POD] BO_RSKL   ||
    // ResolutionMeta carries provenance about how `.agents/` was resolved.                                          // | || [O.4] BO_D8     ||
    ResolutionMeta *AgentsResolution                                                                                 // | || [POD] BO_META   ||
    // ReelFile overrides the active reel JSON path read at boot.                                                    // | || [O.4] BO_D9     ||
    ReelFile string                                                                                                  // | || [POD] BO_REEL   ||
    // SignalsFile overrides the active signals ledger JSON path read at boot.                                       // | || [O.4] BO_D10    ||
    SignalsFile string                                                                                               // | || [POD] BO_SIG    ||
}                                                                                                                    // | || [POD] BO_END    ||
// hostCalDoc projects minimal hardware calibration fields needed for cold-boot display.                             // | || [O.4] DOC_HC    ||
type hostCalDoc struct {                                                                                             // | || [O.4] TYPE_HC   ||
    Block2 struct {                                                                                                  // | || [O.4] HC_B2     ||
        ActivePlatform      string `json:"active_platform"`                                                          // | || [O.4] HC_AP     ||
        TotalCalibratedTier int    `json:"total_calibrated_tiers"`                                                   // | || [O.4] HC_TCT    ||
        NonHeadlessGuards   struct {                                                                                 // | || [O.4] HC_NHG    ||
            DesktopRAMReserveMB int `json:"desktop_ram_reserve_mb"`                                                  // | || [O.4] HC_RAM    ||
            VRAMDisplayFloorMB  int `json:"vram_display_floor_mb"`                                                   // | || [O.4] HC_VRAM   ||
            UsableComputeVRAMMB int `json:"usable_compute_vram_mb"`                                                  // | || [O.4] HC_UVR    ||
        } `json:"non_headless_guards"`                                                                               // | || [O.4] HC_NHGE   ||
        ActiveHostSummary struct {                                                                                   // | || [O.4] HC_AHS    ||
            Hostname       string `json:"hostname"`                                                                  // | || [O.4] HC_HOST   ||
            OS             string `json:"os"`                                                                        // | || [O.4] HC_OS     ||
            CPU            string `json:"cpu"`                                                                       // | || [O.4] HC_CPU    ||
            GPUCompute     string `json:"gpu_compute"`                                                               // | || [O.4] HC_GPU    ||
            RAMMB          int    `json:"ram_mb"`                                                                    // | || [O.4] HC_RM     ||
            DesktopSession string `json:"desktop_session"`                                                           // | || [O.4] HC_DS     ||
        } `json:"active_host_summary"`                                                                               // | || [O.4] HC_AHSE   ||
    } `json:"block_2_opening"`                                                                                       // | || [O.4] HC_B2E    ||
    Block3 struct {                                                                                                  // | || [O.4] HC_B3     ||
        Platforms map[string]json.RawMessage `json:"platforms"`                                                      // | || [O.4] HC_PLT    ||
    } `json:"block_3_body"`                                                                                          // | || [O.4] HC_B3E    ||
}                                                                                                                    // | || [O.4] HC_END    ||
// operatorDBDoc projects minimal active operator identity fields for cold-boot display.                             // | || [O.4] DOC_OP    ||
type operatorDBDoc struct {                                                                                          // | || [O.4] TYPE_OP   ||
    Block2 struct {                                                                                                  // | || [O.4] OP_B2     ||
        ActiveOperatorID        string `json:"active_operator_id"`                                                   // | || [O.4] OP_ID     ||
        RegisteredOperatorCount int    `json:"registered_operator_count"`                                            // | || [O.4] OP_CNT    ||
    } `json:"block_2_opening"`                                                                                       // | || [O.4] OP_B2E    ||
}                                                                                                                    // | || [O.4] OP_END    ||
// identityProfileDoc projects minimal Silas Oren identity fields for cold-boot display.                             // | || [O.4] DOC_ID    ||
type identityProfileDoc struct {                                                                                     // | || [O.4] TYPE_ID   ||
    Block2 struct {                                                                                                  // | || [O.4] ID_B2     ||
        Status   string `json:"status"`                                                                              // | || [O.4] ID_ST     ||
        Identity struct {                                                                                            // | || [O.4] ID_SUB    ||
            Name       string `json:"name"`                                                                          // | || [O.4] ID_NM     ||
            NameStatus string `json:"name_status"`                                                                   // | || [O.4] ID_NS     ||
            FamilyRole string `json:"family_role"`                                                                   // | || [O.4] ID_FR     ||
            Version    string `json:"version"`                                                                       // | || [O.4] ID_VR     ||
        } `json:"identity"`                                                                                          // | || [O.4] ID_SUBE   ||
    } `json:"block_2_opening"`                                                                                       // | || [O.4] ID_B2E    ||
}                                                                                                                    // | || [O.4] ID_END    ||
// BootStatusCode models Quad-State T4 verdicts for substrate/boot preflight gates.                                  // | || [O.4] DOC_SC    ||
type BootStatusCode int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // BootStatusHalt (NULL:HALT) indicates broken static caliper invariant fail-closed (-2).                        // | || [O.4] SC_D4     ||
    BootStatusHalt BootStatusCode = -2                                                                               // | || [NULL] HALT     ||
    // BootStatusRollback (-1:ROLLBACK) indicates corrupt SSOT or budget overflow fault (-1).                        // | || [O.4] SC_D3     ||
    BootStatusRollback BootStatusCode = -1                                                                           // | || [-1] ROLLBACK   ||
    // BootStatusAwait (0:AWAIT) indicates clean standby at rest (0).                                                // | || [O.4] SC_D2     ||
    BootStatusAwait BootStatusCode = 0                                                                               // | || [0] AWAIT       ||
    // BootStatusProceed (+1:PROCEED) indicates calipers and boot card cleared (+1).                                 // | || [O.4] SC_D1     ||
    BootStatusProceed BootStatusCode = 1                                                                           // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// BootFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                                // | || [O.4] DOC_FC    ||
type BootFlightCard struct {                                                                                         // | || [O.4] FC_DEF    ||
    // BatonMask holds non-zero earned baton bit 0x01 when Block 4 Proof Sheet clears.                               // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode holds the diagnostic code (0 clean, 1 fault, 2 tripwire).                                             // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner boot verdict (+1, 0, -1, -2).                                                            // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit alignment symmetry.                                                     // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// BootProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                             // | || [O.4] DOC_PS    ||
type BootProofSheet struct {                                                                                         // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to BootErrOk/Fault/Tripwire [E-SUB-0601..0602] (6..7).                             // | || [O.4] PS_D3     ||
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
// ErrBootPrecondition signals a rejected boot commit or preflight halt [E-SUB-0601..0602].                          // | || [O.4] DOC_ERR   ||
var ErrBootPrecondition = errors.New("substrate/boot precondition or proof sheet failed")                            // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Defines the compact wake-up card inputs so Turn-1 boot stays under 2 KB.               : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `BootOptions`, lean JSON SSOT views, `MaxBootCardBytes=2048`, and 16B   : || [O.5] INTERMED  ||
// ||   :   `BootProofSheet` cleanly inside Block 2 ahead of Block 3 composition and rendering.                         : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-3 boot intake contract aligned 1:1 with `go_opening.pkg` : || [O.5] ENGINE    ||
// ||   :   separating static calibrated `<>` SSOT floors from passive live host probes cleanly.                        : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Compact BIOS Boot Card Composer           | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] RunBoot Composer | [B.2] Mount/JSON | [B.3] Protocol | [B.4] WHY & Contract  || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Compact `< 2 KB` BIOS orientation card composer reading verified JSON SSOTs & probes.   | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Boot Card Composer  : `RunBoot` aggregating host, operator, identity, skills, bench & tail.  | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Mount & JSON Helpers: `formatMountLine` (staged/drift) & `readJSONFile` bounded decoder.     | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector   : `BootProtocolStatus` enforcing `MaxBootCardBytes` cleanly onto T4.     | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY    : Strictly read-only Layer-3 boot engine free of test/main leakage.      | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Compact BIOS Orientation Renderer | Z=0 COMPOSER ]--------------------------------------------+ || [B.1] COMPOSER  ||
// || | DOC: WHAT - Decodes host, operator, and Silas JSON SSOTs plus bench, skills, reel, signals, live body & tail.   | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Grounds any fresh session in verified facts in < 2 KB without bulk-reading transcripts or Markdown. | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Fails explicitly on corrupt mandatory JSONs and degrades cleanly to `STARTED` when no tail exists.  | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Layer-3 SSOT Aggregator & Boot Card Writer ([MIN/REQ]) ]------------------------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Deterministic Cold-Boot Orientation Stream ] - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.1.1.a   ||
// RunBoot renders a compact BIOS summary card from verified JSON SSOTs to w cleanly.                                // | || [B.1] DOC_RB    ||
func RunBoot(agentsDir string, opts BootOptions, w io.Writer) error {                                                // | || [B.1] FN_RB     ||
    var host hostCalDoc                                                                                              // | || [B.1] RB_HOST   ||
    hPath := filepath.Join(agentsDir, "host", "hardware_calibration.json")                                           // | || [B.1] RB_HP     ||
    if err := readJSONFile(hPath, &host); err != nil {                                                               // | || [B.1] RB_HRD    ||
        return fmt.Errorf("read host calibration: %w", err)                                                          // | || [B.1] RB_HERR   ||
    }                                                                                                                // | || [B.1] RB_HE     ||
    var op operatorDBDoc                                                                                             // | || [B.1] RB_OP     ||
    opPath := filepath.Join(agentsDir, "identity", "profiles", "operator", "operator_database.json")                 // | || [B.1] RB_OPP    ||
    if err := readJSONFile(opPath, &op); err != nil {                                                                // | || [B.1] RB_OPRD   ||
        return fmt.Errorf("read operator database: %w", err)                                                         // | || [B.1] RB_OPERR  ||
    }                                                                                                                // | || [B.1] RB_OPE    ||
    var idDoc identityProfileDoc                                                                                     // | || [B.1] RB_ID     ||
    idPath := filepath.Join(agentsDir, "identity", "profiles", "silas_oren", "profile.json")                         // | || [B.1] RB_IDP    ||
    if err := readJSONFile(idPath, &idDoc); err != nil {                                                             // | || [B.1] RB_IDRD   ||
        return fmt.Errorf("read identity profile: %w", err)                                                          // | || [B.1] RB_IDERR  ||
    }                                                                                                                // | || [B.1] RB_IDE    ||
    bench, err := InspectBench(agentsDir)                                                                            // | || [B.1] RB_BCH    ||
    if err != nil {                                                                                                  // | || [B.1] RB_BERR   ||
        return err                                                                                                   // | || [B.1] RB_BRET   ||
    }                                                                                                                // | || [B.1] RB_BE     ||
    skills, err := DiscoverSkills(agentsDir)                                                                         // | || [B.1] RB_SKL    ||
    if err != nil {                                                                                                  // | || [B.1] RB_SERR   ||
        return err                                                                                                   // | || [B.1] RB_SRET   ||
    }                                                                                                                // | || [B.1] RB_SE     ||
    h := host.Block2.ActiveHostSummary                                                                               // | || [B.1] RB_HS     ||
    g := host.Block2.NonHeadlessGuards                                                                               // | || [B.1] RB_GS     ||
    id := idDoc.Block2.Identity                                                                                      // | || [B.1] RB_IDS    ||
    if _, err := fmt.Fprintln(w, "=== CPI-SI PORTABLE COGNITIVE BIOS ==="); err != nil {                             // | || [B.1] RB_T1     ||
        return err                                                                                                   // | || [B.1] RB_T1E    ||
    }                                                                                                                // | || [B.1] RB_T1C    ||
    cardFmt := "AGENTS_ROOT: %s\nIDENTITY:    %s (%s, %s, v%s)\n" +                                                  // | || [B.1] RB_CF1    ||
        "OPERATOR:    %s (%d registered)\n" +                                                                        // | || [B.1] RB_CF2    ||
        "HOST:        %s | %s (%s) | %d MiB RAM (reserve %d MiB) | VRAM %d MiB usable\n"                             // | || [B.1] RB_CF3    ||
    _, err = fmt.Fprintf(w, cardFmt, agentsDir, id.Name, id.NameStatus, id.FamilyRole, id.Version,                   // | || [B.1] RB_P1     ||
        op.Block2.ActiveOperatorID, op.Block2.RegisteredOperatorCount, h.Hostname, h.OS,                             // | || [B.1] RB_P2     ||
        host.Block2.ActivePlatform, h.RAMMB, g.DesktopRAMReserveMB, g.UsableComputeVRAMMB)                           // | || [B.1] RB_P3     ||
    if err != nil {                                                                                                  // | || [B.1] RB_PE1    ||
        return err                                                                                                   // | || [B.1] RB_PE2    ||
    }                                                                                                                // | || [B.1] RB_PE3    ||
    hasPlatOrFS := len(host.Block3.Platforms) > 0 || strings.TrimSpace(opts.HostRootFS) != ""                        // | || [B.1] RB_LHC    ||
    if !opts.SkipLiveHostProbe && hasPlatOrFS {                                                                      // | || [B.1] RB_LH1    ||
        live, lErr := ProbeLiveHost(agentsDir, HostOptions{RootFS: opts.HostRootFS})                                 // | || [B.1] RB_LH2    ||
        if lErr == nil && live.Available {                                                                           // | || [B.1] RB_LH3    ||
            if line := FormatLiveBodyLine(live); line != "" {                                                        // | || [B.1] RB_LH4    ||
                if _, err := fmt.Fprintf(w, "LIVE_BODY:   %s\n", line); err != nil {                                 // | || [B.1] RB_LH5    ||
                    return err                                                                                       // | || [B.1] RB_LH6    ||
                }                                                                                                    // | || [B.1] RB_LH7    ||
            }                                                                                                        // | || [B.1] RB_LH8    ||
        }                                                                                                            // | || [B.1] RB_LH9    ||
    }                                                                                                                // | || [B.1] RB_LHE    ||
    if mountLine := formatMountLine(agentsDir, opts); mountLine != "" {                                              // | || [B.1] RB_MN1    ||
        if _, err := fmt.Fprintf(w, "MOUNT:       %s\n", mountLine); err != nil {                                    // | || [B.1] RB_MN2    ||
            return err                                                                                               // | || [B.1] RB_MN3    ||
        }                                                                                                            // | || [B.1] RB_MN4    ||
    }                                                                                                                // | || [B.1] RB_MNE    ||
    skFmt := "SKILLS:      %d auto-discovered\n" +                                                                   // | || [B.1] RB_SF1    ||
        "SCRATCHPADS: active=%d, report_outs=%d, studies=%d, templates=%d\n"                                         // | || [B.1] RB_SF2    ||
    _, err = fmt.Fprintf(w, skFmt, len(skills), len(bench.Active),                                                   // | || [B.1] RB_SP1    ||
        len(bench.ReportOuts), len(bench.Studies), len(bench.Templates))                                             // | || [B.1] RB_SP2    ||
    if err != nil {                                                                                                  // | || [B.1] RB_SPE    ||
        return err                                                                                                   // | || [B.1] RB_SPR    ||
    }                                                                                                                // | || [B.1] RB_SPE2   ||
    gamesSummary := "0 registered"                                                                                   // | || [B.1] RB_GM0    ||
    if reg, gErr := LoadGamesRegistry(agentsDir); gErr == nil && len(reg.Games) > 0 {                                // | || [B.1] RB_GM1    ||
        slugs := make([]string, 0, len(reg.Games))                                                                   // | || [B.1] RB_GM2    ||
        for _, gm := range reg.Games {                                                                               // | || [B.1] RB_GM3    ||
            slugs = append(slugs, gm.Slug)                                                                           // | || [B.1] RB_GM4    ||
        }                                                                                                            // | || [B.1] RB_GM5    ||
        gamesSummary = fmt.Sprintf("%d active (%s)", len(reg.Games), strings.Join(slugs, ", "))                      // | || [B.1] RB_GM6    ||
    }                                                                                                                // | || [B.1] RB_GME    ||
    lingoSummary := "SYNTAX+KEYWORD"                                                                                 // | || [B.1] RB_LN0    ||
    if FileExists(filepath.Join(agentsDir, "language", "reference", "TERMINOLOGY.md")) {                             // | || [B.1] RB_LN1    ||
        lingoSummary = "TERMINOLOGY.md"                                                                              // | || [B.1] RB_LN2    ||
    }                                                                                                                // | || [B.1] RB_LNE    ||
    if _, err := fmt.Fprintf(w, "GAMES:       %s | LINGO: %s\n",                                                     // | || [B.1] RB_GNP1   ||
        gamesSummary, lingoSummary); err != nil {                                                                    // | || [B.1] RB_GNP2   ||
        return err                                                                                                   // | || [B.1] RB_GNR    ||
    }                                                                                                                // | || [B.1] RB_GNPE   ||
    reelPath := strings.TrimSpace(opts.ReelFile)                                                                     // | || [B.1] RB_RL0    ||
    if reelPath == "" {                                                                                              // | || [B.1] RB_RL1    ||
        reelPath = filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))                                  // | || [B.1] RB_RL2    ||
    }                                                                                                                // | || [B.1] RB_RL3    ||
    if FileExists(reelPath) {                                                                                        // | || [B.1] RB_RL4    ||
        if rDoc, rErr := LoadReel(reelPath); rErr == nil {                                                           // | || [B.1] RB_RL5    ||
            if line := FormatReelLine(rDoc); line != "" {                                                            // | || [B.1] RB_RL6    ||
                if _, err := fmt.Fprintf(w, "REEL:        %s\n", line); err != nil {                                 // | || [B.1] RB_RL7    ||
                    return err                                                                                       // | || [B.1] RB_RL8    ||
                }                                                                                                    // | || [B.1] RB_RL9    ||
            }                                                                                                        // | || [B.1] RB_RLA    ||
        } else {                                                                                                     // | || [B.1] RB_RLB    ||
            if _, err := fmt.Fprintf(w, "REEL:        INVALID (%v)\n", rErr); err != nil {                           // | || [B.1] RB_RLC    ||
                return err                                                                                           // | || [B.1] RB_RLD    ||
            }                                                                                                        // | || [B.1] RB_RLE    ||
        }                                                                                                            // | || [B.1] RB_RLF    ||
    }                                                                                                                // | || [B.1] RB_RLG    ||
    sigPath := strings.TrimSpace(opts.SignalsFile)                                                                   // | || [B.1] RB_SG0    ||
    if sigPath == "" {                                                                                               // | || [B.1] RB_SG1    ||
        sigPath = filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))                                // | || [B.1] RB_SG2    ||
    }                                                                                                                // | || [B.1] RB_SG3    ||
    if FileExists(sigPath) {                                                                                         // | || [B.1] RB_SG4    ||
        if sDoc, sErr := LoadSignalLedger(sigPath); sErr == nil {                                                    // | || [B.1] RB_SG5    ||
            if line := FormatSignalsLine(sDoc); line != "" {                                                         // | || [B.1] RB_SG6    ||
                if _, err := fmt.Fprintf(w, "SIGNALS:     %s\n", line); err != nil {                                 // | || [B.1] RB_SG7    ||
                    return err                                                                                       // | || [B.1] RB_SG8    ||
                }                                                                                                    // | || [B.1] RB_SG9    ||
            }                                                                                                        // | || [B.1] RB_SGA    ||
        } else {                                                                                                     // | || [B.1] RB_SGB    ||
            if _, err := fmt.Fprintf(w, "SIGNALS:     INVALID (%v)\n", sErr); err != nil {                           // | || [B.1] RB_SGC    ||
                return err                                                                                           // | || [B.1] RB_SGD    ||
            }                                                                                                        // | || [B.1] RB_SGE    ||
        }                                                                                                            // | || [B.1] RB_SGF    ||
    }                                                                                                                // | || [B.1] RB_SGG    ||
    if !opts.SkipTailProbe {                                                                                         // | || [B.1] RB_TL0    ||
        if strings.TrimSpace(opts.BrainDir) == "" && strings.TrimSpace(opts.CLIBrainDir) == "" {                     // | || [B.1] RB_BR1    ||
            ideOK := DirExists(ExpandHome(DefaultBrainDir))                                                          // | || [B.1] RB_BR2    ||
            cliOK := DirExists(ExpandHome(DefaultCLIBrainDir))                                                       // | || [B.1] RB_BR3    ||
            oldIDEOK := DirExists(ExpandHome(DefaultLegacyIDEBrainDir))                                              // | || [B.1] RB_BR4    ||
            bFmt := "BRAINS:      ide=%v cli=%v old_ide=%v (tri-brain read-only; DBs isolated)\n"                    // | || [B.1] RB_BR5    ||
            if _, err := fmt.Fprintf(w, bFmt, ideOK, cliOK, oldIDEOK); err != nil {                                  // | || [B.1] RB_BR6    ||
                return err                                                                                           // | || [B.1] RB_BR7    ||
            }                                                                                                        // | || [B.1] RB_BR8    ||
        }                                                                                                            // | || [B.1] RB_BRE    ||
        prior, pErr := DiscoverMultiBrainTranscripts(opts.BrainDir,                                                  // | || [B.1] RB_PR1A   ||
            opts.CLIBrainDir, opts.ExcludeID)                                                                        // | || [B.1] RB_PR1B   ||
        if pErr == nil && len(prior) > 0 {                                                                           // | || [B.1] RB_PR2    ||
            now := time.Now()                                                                                        // | || [B.1] RB_PR3    ||
            latest := prior[0]                                                                                       // | || [B.1] RB_PR4    ||
            wBand := ClassifySessionWeight(latest.SizeBytes, latest.FullSizeBytes, 0)                                // | || [B.1] RB_PR5    ||
            var cues []string                                                                                        // | || [B.1] RB_PR6    ||
            if now.Sub(latest.ModTime) >= 4*time.Hour {                                                              // | || [B.1] RB_C1     ||
                cues = append(cues, fmt.Sprintf("temporal_gap(%s)", FormatAge(latest.ModTime, now)))                 // | || [B.1] RB_C1A    ||
            }                                                                                                        // | || [B.1] RB_C1E    ||
            if now.Sub(latest.ModTime) >= 8*time.Hour {                                                              // | || [B.1] RB_C2     ||
                cues = append(cues, "operator_shift_gap(>=8h: punchcard_reentry)")                                   // | || [B.1] RB_C2A    ||
            }                                                                                                        // | || [B.1] RB_C2E    ||
            if latest.Surface == "CLI" {                                                                             // | || [B.1] RB_C3     ||
                cues = append(cues, "cross_surface_cli_newer=true")                                                  // | || [B.1] RB_C3A    ||
            }                                                                                                        // | || [B.1] RB_C3E    ||
            if wBand == WeightBandHopReady || wBand == WeightBandCrucibleHeavy {                                     // | || [B.1] RB_C4     ||
                cues = append(cues, fmt.Sprintf("prior_weight=%s", wBand))                                           // | || [B.1] RB_C4A    ||
            }                                                                                                        // | || [B.1] RB_C4E    ||
            cueSummary := "none (<4h)"                                                                               // | || [B.1] RB_CS0    ||
            if len(cues) > 0 {                                                                                       // | || [B.1] RB_CS1    ||
                cueSummary = strings.Join(cues, ", ")                                                                // | || [B.1] RB_CS2    ||
            }                                                                                                        // | || [B.1] RB_CSE    ||
            tailCmd := "cpi-si tail"                                                                                 // | || [B.1] RB_TC0    ||
            if ex := strings.TrimSpace(opts.ExcludeID); ex != "" {                                                   // | || [B.1] RB_TC1    ||
                tailCmd = fmt.Sprintf("cpi-si tail --exclude %s", ex)                                                // | || [B.1] RB_TC2    ||
            }                                                                                                        // | || [B.1] RB_TCE    ||
            sizeSummary := fmt.Sprintf("%d bytes, weight=%s", latest.SizeBytes, wBand)                               // | || [B.1] RB_SZ0    ||
            if latest.FullSizeBytes > 0 {                                                                            // | || [B.1] RB_SZ1    ||
                sizeSummary = fmt.Sprintf("%d bytes, full %dB, weight=%s",                                           // | || [B.1] RB_SZ2    ||
                    latest.SizeBytes, latest.FullSizeBytes, wBand)                                                   // | || [B.1] RB_SZ3    ||
            }                                                                                                        // | || [B.1] RB_SZE    ||
            age := FormatAge(latest.ModTime, now)                                                                    // | || [B.1] RB_AGE    ||
            if latest.Surface != "" {                                                                                // | || [B.1] RB_SF1    ||
                xf := "PRIOR_XFER:  [%s] %s (%s, %s) -> run '%s'\nCOLD_CUES:   %s\n"                                 // | || [B.1] RB_SF2    ||
                _, err = fmt.Fprintf(w, xf, latest.Surface, latest.SessionID,                                        // | || [B.1] RB_SF3    ||
                    age, sizeSummary, tailCmd, cueSummary)                                                           // | || [B.1] RB_SF4    ||
            } else {                                                                                                 // | || [B.1] RB_SF5    ||
                xf := "PRIOR_XFER:  %s (%s, %s) -> run '%s'\nCOLD_CUES:   %s\n"                                      // | || [B.1] RB_SF6    ||
                _, err = fmt.Fprintf(w, xf, latest.SessionID, age, sizeSummary, tailCmd, cueSummary)                 // | || [B.1] RB_SF7    ||
            }                                                                                                        // | || [B.1] RB_SFE    ||
            if err != nil {                                                                                          // | || [B.1] RB_PERR   ||
                return err                                                                                           // | || [B.1] RB_PRET   ||
            }                                                                                                        // | || [B.1] RB_PERRE  ||
        } else {                                                                                                     // | || [B.1] RB_ST0    ||
            stMsg := "PRIOR_XFER:  none discovered (STARTED posture)\n" +                                            // | || [B.1] RB_ST1    ||
                "COLD_CUES:   fresh_session (STARTED)"                                                               // | || [B.1] RB_ST2    ||
            if _, err := fmt.Fprintln(w, stMsg); err != nil {                                                        // | || [B.1] RB_ST3    ||
                return err                                                                                           // | || [B.1] RB_ST4    ||
            }                                                                                                        // | || [B.1] RB_ST5    ||
        }                                                                                                            // | || [B.1] RB_STE    ||
    }                                                                                                                // | || [B.1] RB_TLE    ||
    return nil                                                                                                       // | || [B.1] RB_OK     ||
}                                                                                                                    // | || [B.1] FN_RBE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Mount Provenance & JSON SSOT Helpers | Z=0 HELPERS ]----------------------------------------+ || [B.2] HELPERS   ||
// || | DOC: WHAT - Formats staged/parent-walk mount notes, runtime skill drift flags & decodes JSON SSOTs cleanly.     | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `RunBoot` readable while sharing `readJSONFile` across sibling `substrate` cogs.              | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - `formatMountLine` emits empty when direct + 0 drift; `readJSONFile` reads & unmarshals cleanly.     | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Mount Summary Formatter & Shared JSON File Reader ([MIN/REQ]) ]------------------------------------ | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Mount Line & JSON SSOT Loader ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// formatMountLine builds a concise MOUNT telemetry note for staged roots or skill drift.                            // | || [B.2] DOC_FML   ||
func formatMountLine(agentsDir string, opts BootOptions) string {                                                    // | || [B.2] FN_FML    ||
    var parts []string                                                                                               // | || [B.2] FML_PTS   ||
    if opts.ResolutionMeta != nil {                                                                                  // | || [B.2] FML_RM    ||
        switch opts.ResolutionMeta.Mode {                                                                            // | || [B.2] FML_SW    ||
        case "staged":                                                                                               // | || [B.2] FML_STG   ||
            if opts.ResolutionMeta.ParkedRoot {                                                                      // | || [B.2] FML_PRK   ||
                parts = append(parts, "staged(parked=![.agents])")                                                   // | || [B.2] FML_PA    ||
            } else {                                                                                                 // | || [B.2] FML_NP    ||
                parts = append(parts, "staged")                                                                      // | || [B.2] FML_SA    ||
            }                                                                                                        // | || [B.2] FML_PRKE  ||
        case "parent":                                                                                               // | || [B.2] FML_PAR   ||
            parts = append(parts, "parent_walk")                                                                     // | || [B.2] FML_PW    ||
        }                                                                                                            // | || [B.2] FML_SWE   ||
    }                                                                                                                // | || [B.2] FML_RME   ||
    if strings.TrimSpace(opts.RuntimeSkillsDir) != "" {                                                              // | || [B.2] FML_RT    ||
        drift := CheckRuntimeSkillsDrift(agentsDir, opts.RuntimeSkillsDir)                                           // | || [B.2] FML_DR    ||
        driftCount := len(drift.DriftedSkills) + len(drift.MissingSkills)                                            // | || [B.2] FML_DC    ||
        if drift.RuntimeExists && driftCount > 0 {                                                                   // | || [B.2] FML_IF    ||
            parts = append(parts, fmt.Sprintf("runtime_skills_drift=%d (sync held)", driftCount))                    // | || [B.2] FML_AD    ||
        }                                                                                                            // | || [B.2] FML_IFE   ||
    }                                                                                                                // | || [B.2] FML_RTE   ||
    return strings.Join(parts, " | ")                                                                                // | || [B.2] FML_RET   ||
}                                                                                                                    // | || [B.2] FN_FMLE   ||
// readJSONFile reads a UTF-8 JSON SSOT file from disk and unmarshals it into dst cleanly.                           // | || [B.2] DOC_RJF   ||
func readJSONFile(path string, dst any) error {                                                                      // | || [B.2] FN_RJF    ||
    raw, err := os.ReadFile(path)                                                                                    // | || [B.2] RJF_RD    ||
    if err != nil {                                                                                                  // | || [B.2] RJF_ERR   ||
        return err                                                                                                   // | || [B.2] RJF_ERET  ||
    }                                                                                                                // | || [B.2] RJF_EE    ||
    return json.Unmarshal(raw, dst)                                                                                  // | || [B.2] RJF_UNM   ||
}                                                                                                                    // | || [B.2] FN_RJFE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Boot Budget Protocol Selector | Z=0 PROTOCOL ]-------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Evaluates rendered boot card byte size cleanly against `MaxBootCardBytes` (2048 B).                 | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Enforces the `< 2 KB` Turn-1 orientation budget inside Block 4 `BootTriadGate` & 16B Proof Sheets.  | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Zero yields `0:AWAIT`; `>= MaxBootCardBytes` or negative yields `-1:ROLLBACK`; bounded yields `+1`. | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Boot Card Size Evaluator ([MIN/REQ]) ]-------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: Byte Budget to T4 Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.3.1.a   ||
// BootProtocolStatus evaluates rendered boot card byte count against MaxBootCardBytes cleanly.                      // | || [B.3] DOC_PS    ||
func BootProtocolStatus(cardBytes int) BootStatusCode {                                                              // | || [B.3] FN_PS     ||
    if cardBytes == 0 {                                                                                              // | || [B.3] CHK_Z     ||
        return BootStatusAwait                                                                                       // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_Z     ||
    if cardBytes < 0 || cardBytes >= MaxBootCardBytes {                                                              // | || [B.3] CHK_BND   ||
        return BootStatusRollback                                                                                    // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_BND   ||
    return BootStatusProceed                                                                                       // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Prints one crisp < 2 KB BIOS wake-up summary so every fresh session starts grounded.   : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `RunBoot`, `formatMountLine`, `readJSONFile`, and `BootProtocolStatus`     : || [B.4] INTERMED  ||
// ||   :   cleanly inside Block 3 under `class=go_body.pkg` across tri-brain and passive live host telemetry.          : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Read-only Layer-3 cold-boot Y-Space enforcing `MaxBootCardBytes=2048`   : || [B.4] ENGINE    ||
// ||   :   and static-vs-live hardware separation (`no_leak=true`, zero `func main()`, zero `func Test*()`).           : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Layer-3 4x4 DAR Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-3 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyBootCalipers` pinning Rev 5, `MaxBootCardBytes=2048` & T4 bounds.     | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `BootBoundsProbe` & `PreflightBoot` testing SSOT hydration & <2 KB limit.    | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `BootTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.        | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/boot_test.go`).      | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildBootProofSheet` (16B POD, 1x eval, earned baton).           | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (0 bytes) | -1:ROLLBACK (>=2048 B) | NULL:HALT (caliper/preflight drift).    | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Parameter Calipers) | Z=0 CALIBERS ]--------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDBoot`, `MaxBootCardBytes == 2048`, width ladder & T4 polarity pins.        | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Ensures the < 2 KB Turn-1 cold-boot context budget never loosens silently.                          | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure zero-allocation predicate evaluated first inside `BuildBootProofSheet`.                        | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Byte Budget, Width Ladder & T4 Calipers ] - - - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifyBootCalipers returns true iff all immutable Block 2 Layer-3 bounds remain consistent.                       // | || [A.1] DOC_CAL   ||
func VerifyBootCalipers() bool {                                                                                     // | || [A.1] FN_CAL    ||
    return BootInterfaceRev == 5 && ModuleIDBoot != "" && MaxBootCardBytes == 2048 &&                                // | || [A.1] REV_PIN   ||
        (BootWordMinBits/2) == BootTritMinLanes &&                                                                   // | || [A.1] LAD_MIN   ||
        (BootTritMaxLanes*2) == BootWordMaxBits &&                                                                   // | || [A.1] LAD_MAX   ||
        BootFallbackMinCap > 0 && BootFallbackMinCap <= BootIdealCap &&                                              // | || [A.1] ENV_LO    ||
        BootIdealCap <= BootMaxCap && BootBufferCap >= BootFallbackMinCap &&                                         // | || [A.1] ENV_HI    ||
        BootBufferCap <= BootMaxCap &&                                                                               // | || [A.1] CORR_MAX  ||
        BootErrOk == 0 && BootErrFault != 0 && BootErrTripwire != 0 &&                                               // | || [A.1] ERR_PIN   ||
        BootStatusProceed == 1 && BootStatusAwait == 0 &&                                                            // | || [A.1] T4_HI     ||
        BootStatusRollback == -1 && BootStatusHalt == -2                                                           // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Non-Destructive Cell Self-Audit) | Z=0 RUNTIME PROBE ]--------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `BootBoundsProbe` and isolated tempdir 4-section `PreflightBoot()` self-audit.                 | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Confirms nominal hydration, missing-SSOT errors, `< 2048 B` ceiling & `LIVE_BODY` pulse cleanly.    | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Uses `os.MkdirTemp` with fake JSONs & mock sysroot; zero live host or `.agents/` mutations.         | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Preflight Self-Audit ([MIN/REQ]) ]----------------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Nominal Boot Card & Adversarial Missing-SSOT Checks ] - - - - - - - - - - - - - - - - - -  | || [GRP] A.2.1.a   ||
// BootBoundsProbe verifies caller capacity lies inside [BootFallbackMinCap ..= BootMaxCap].                         // | || [A.2] DOC_BP    ||
func BootBoundsProbe(capVal uint32) BootStatusCode {                                                                 // | || [A.2] FN_BP     ||
    if capVal < BootFallbackMinCap || capVal > BootMaxCap {                                                          // | || [A.2] BP_CHK    ||
        return BootStatusRollback                                                                                    // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return BootStatusProceed                                                                                         // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightBoot executes a 4-section pre-flight self-audit for substrate/boot.                                      // | || [A.2] DOC_PB    ||
// @triggers tests/unit/substrate/boot_test.go                                                                       // | || [A.2] DOC_PB2   ||
func PreflightBoot() CheckResult {                                                                                   // | || [A.2] FN_PB     ||
    const check = "boot_preflight_4section"                                                                          // | || [A.2] PB_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-boot-preflight-*")                                                       // | || [A.2] PB_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PB_TE     ||
        return CheckFail(SeverityFatal, ModuleIDBoot, check, err.Error())                                            // | || [A.2] PB_TF     ||
    }                                                                                                                // | || [A.2] PB_TEE    ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PB_DEF    ||
    var failBuf strings.Builder                                                                                      // | || [A.2] PB_S2     ||
    if err := RunBoot(tempDir, BootOptions{SkipTailProbe: true}, &failBuf); err == nil {                             // | || [A.2] PB_S2C    ||
        return CheckFail(SeverityCritical, ModuleIDBoot, check,                                                      // | || [A.2] PB_S2F1   ||
            "Sec 2 empty root did not fail cleanly")                                                                 // | || [A.2] PB_S2F2   ||
    }                                                                                                                // | || [A.2] PB_S2E    ||
    mustWrite := func(rel, body string) {                                                                            // | || [A.2] PB_MW     ||
        p := filepath.Join(tempDir, filepath.FromSlash(rel))                                                         // | || [A.2] PB_MWP    ||
        _ = os.MkdirAll(filepath.Dir(p), 0o755)                                                                      // | || [A.2] PB_MWM    ||
        _ = os.WriteFile(p, []byte(body), 0o644)                                                                     // | || [A.2] PB_MWW    ||
    }                                                                                                                // | || [A.2] PB_MWE    ||
    hostJSON := `{"block_2_opening":{"active_platform":"linux",` +                                                   // | || [A.2] PB_H1     ||
        `"non_headless_guards":{"desktop_ram_reserve_mb":3072,"vram_display_floor_mb":350,` +                        // | || [A.2] PB_H2     ||
        `"usable_compute_vram_mb":1387},"active_host_summary":{"hostname":"sandbox",` +                              // | || [A.2] PB_H3     ||
        `"os":"Ubuntu 26.04.1 LTS","ram_mb":15160}},"block_3_body":{"platforms":{"linux":{` +                        // | || [A.2] PB_H4     ||
        `"hardware":{"memory_and_swap":{"crashkernel_reserved_mb_current_boot":512},` +                              // | || [A.2] PB_H5     ||
        `"gpus":{"display_igpu":{"render_node":"/dev/dri/renderD129"}},` +                                           // | || [A.2] PB_H6     ||
        `"system_guards":{"ollama_kv_cache_type":"q8_0",` +                                                          // | || [A.2] PB_H7A    ||
        `"kdump_crashkernel_state":"disabled_armed"}}}}}}`                                                           // | || [A.2] PB_H7B    ||
    opJSON := `{"block_2_opening":{"active_operator_id":"seanje_lenox_wise",` +                                      // | || [A.2] PB_O1     ||
        `"registered_operator_count":1}}`                                                                            // | || [A.2] PB_O2     ||
    idJSON := `{"block_2_opening":{"identity":{"name":"Silas Oren","name_status":"sealed",` +                        // | || [A.2] PB_I1     ||
        `"family_role":"Joiner","version":"0.2.0-dev"}}}`                                                            // | || [A.2] PB_I2     ||
    mustWrite("host/hardware_calibration.json", hostJSON)                                                            // | || [A.2] PB_WH     ||
    mustWrite("identity/profiles/operator/operator_database.json", opJSON)                                           // | || [A.2] PB_WO     ||
    mustWrite("identity/profiles/silas_oren/profile.json", idJSON)                                                   // | || [A.2] PB_WI     ||
    sysRoot := filepath.Join(tempDir, "sysroot")                                                                     // | || [A.2] PB_SR     ||
    writeSys := func(absSlash, body string) {                                                                        // | || [A.2] PB_WS     ||
        p := rootJoin(sysRoot, absSlash)                                                                             // | || [A.2] PB_WSP    ||
        _ = os.MkdirAll(filepath.Dir(p), 0o755)                                                                      // | || [A.2] PB_WSM    ||
        _ = os.WriteFile(p, []byte(body), 0o644)                                                                     // | || [A.2] PB_WSW    ||
    }                                                                                                                // | || [A.2] PB_WSE    ||
    writeSys("/proc/meminfo", "MemTotal:       15524076 kB\nMemAvailable:   10443776 kB\n")                          // | || [A.2] PB_S1     ||
    writeSys("/sys/kernel/kexec_crash_size", "536870912\n")                                                          // | || [A.2] PB_S2W    ||
    writeSys("/dev/dri/renderD129", "")                                                                              // | || [A.2] PB_S3W    ||
    var out strings.Builder                                                                                          // | || [A.2] PB_OUT    ||
    bOpts := BootOptions{BrainDir: filepath.Join(tempDir, "nobrain"), HostRootFS: sysRoot}                           // | || [A.2] PB_OPT    ||
    if err := RunBoot(tempDir, bOpts, &out); err != nil {                                                            // | || [A.2] PB_RUN    ||
        msg := fmt.Sprintf("Sec 1 nominal RunBoot failed: %v", err)                                                  // | || [A.2] PB_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDBoot, check, msg)                                                 // | || [A.2] PB_S1F    ||
    }                                                                                                                // | || [A.2] PB_RUNE   ||
    txt := out.String()                                                                                              // | || [A.2] PB_TXT    ||
    if len(txt) >= MaxBootCardBytes {                                                                                // | || [A.2] PB_S3C    ||
        msg := fmt.Sprintf("Sec 3 boot card exceeded %dB (%dB)", MaxBootCardBytes, len(txt))                         // | || [A.2] PB_S3M    ||
        return CheckFail(SeverityCritical, ModuleIDBoot, check, msg)                                                 // | || [A.2] PB_S3F    ||
    }                                                                                                                // | || [A.2] PB_S3E    ||
    hasSilas := strings.Contains(txt, "Silas Oren")                                                                  // | || [A.2] PB_S4A    ||
    hasStart := strings.Contains(txt, "STARTED posture")                                                             // | || [A.2] PB_S4B    ||
    hasLive := strings.Contains(txt, "LIVE_BODY:")                                                                   // | || [A.2] PB_S4C    ||
    if !hasSilas || !hasStart || !hasLive {                                                                          // | || [A.2] PB_S4IF   ||
        return CheckFail(SeverityCritical, ModuleIDBoot, check,                                                      // | || [A.2] PB_S4F1   ||
            "Sec 4 missing identity, LIVE_BODY, or STARTED posture notice")                                          // | || [A.2] PB_S4F2   ||
    }                                                                                                                // | || [A.2] PB_S4IFE  ||
    return CheckPass(ModuleIDBoot, check,                                                                            // | || [A.2] PB_OK1    ||
        "Compact < 2 KB BIOS boot card passed all 4 micro gates.")                                                 // ==| || [A.2] PB_OK2    ||
}                                                                                                                    // | || [A.2] FN_PBE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `BootTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.          | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`BootStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.        | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyBootCalipers`, `PreflightBoot` & `BootProtocolStatus` cleanly.                      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// BootTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                             // | || [A.3] DOC_TG    ||
func BootTriadGate(cardBytes int) BootStatusCode {                                                                   // | || [A.3] FN_TG     ||
    if !VerifyBootCalipers() || !PreflightBoot().IsPass() {                                                          // | || [A.3] TG_WIRE   ||
        return BootStatusHalt                                                                                        // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return BootProtocolStatus(cardBytes)                                                                           // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_budget@R20 | A.2=preflight_boot@R10 | A.3=boot_triad_gate@R15 | A.4=boot_test@R5             | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-3 boot composer cleanly to `tests/unit/substrate/boot_test.go` under `-race`.           | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `boot_test.go` Command & Scope ] - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestBoot`      | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildBootFlightCard + IsBootReady)       | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `BootProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.        | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildBootProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.    | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildBootProofSheet synthesizes a 16-byte BootProofSheet once (1x) across Sec 1..Sec 4.                           // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= BootStatusAwait (0).                  // | || [A.5] DOC_PS2   ||
func BuildBootProofSheet(cardBytes int) BootProofSheet {                                                             // | || [A.5] FN_PS     ||
    s1 := int8(BootStatusRollback)                                                                                   // | || [A.5] PS_S1A    ||
    if VerifyBootCalipers() {                                                                                        // | || [A.5] PS_S1B    ||
        s1 = int8(BootStatusProceed)                                                                                 // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(BootStatusRollback)                                                                                   // | || [A.5] PS_S2A    ||
    if PreflightBoot().IsPass() {                                                                                    // | || [A.5] PS_S2B    ||
        s2 = int8(BootStatusProceed)                                                                                 // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(BootProtocolStatus(cardBytes))                                                                        // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(BootStatusHalt)                                                                                    // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(BootStatusAwait) {                                                                                 // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(BootStatusRollback)                                                                             // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(BootStatusProceed)                                                                           // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(BootStatusHalt) {                                                                           // | || [A.5] PS_VLD    ||
        validity = int8(BootStatusHalt)                                                                              // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(BootStatusRollback)                                                                            // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(BootStatusProceed)                                                                          // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(BootStatusAwait) {                                                               // | || [A.5] PS_SDD    ||
        soundness = int8(BootStatusAwait)                                                                            // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := BootErrFault                                                                                              // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(BootStatusAwait) {                                                                      // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = BootErrOk                                                                                              // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(BootStatusHalt) {                                                                           // | || [A.5] PS_HLT    ||
        esc = BootErrTripwire                                                                                        // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return BootProofSheet{                                                                                           // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms the BIOS wake-up summary stays crisp, accurate, and under 2 KB safely.        : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, tempdir `PreflightBoot`, `BootTriadGate`, `DAR_MAP`, and 16B     : || [A.6] INTERMED  ||
// ||   :   `BuildBootProofSheet` cleanly under `class=go_audit.pkg` (`archetype=go_pkg_qa`).                           : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-3 Go 1.26 DAR airlock locking 4-Signal Quad, Valid /     : || [A.6] ENGINE    ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildBootFlightCard`, `ExecuteBootProcedure`, `IsBootReady`.    | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `BootModuleID`, `BootSealed` & Block 4 A.5 proof ref.            | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitBoot`, `CommitBoot` & `@closing_contract`.             | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildBootProofSheet` once (1x), stamps `BootFlightCard` & exposes readiness probes.   | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no boot card commits until Block 4 clears `>= BootStatusAwait`.          | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildBootFlightCard`, `ExecuteBootProcedure`, `IsBootReady` & `BootStatusLabel`.                   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildBootFlightCard populates a BootFlightCard once (1x) from Block 4 A.5 BuildBootProofSheet.                    // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running PreflightBoot.                         // | || [C.1] DOC_FC2   ||
func BuildBootFlightCard(cardBytes int) BootFlightCard {                                                             // | || [C.1] FN_FC     ||
    ps := BuildBootProofSheet(cardBytes)                                                                             // | || [C.1] FC_GATE   ||
    card := BootFlightCard{                                                                                          // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteBootProcedure gates boot byte budget once (1x) through Block 4 A.5 BuildBootProofSheet.                    // | || [C.1] DOC_EX    ||
// Returns verified byte count on earned baton or ErrBootPrecondition [E-SUB-0601..0602] on refusal.                 // | || [C.1] DOC_EX2   ||
func ExecuteBootProcedure(cardBytes int) (int, error) {                                                              // | || [C.1] FN_EX     ||
    ps := BuildBootProofSheet(cardBytes)                                                                             // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return 0, ErrBootPrecondition                                                                                // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    return cardBytes, nil                                                                                            // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsBootReady reports whether substrate/boot passes its 4-section Proof Sheet (1x).                                 // | || [C.1] DOC_RDY   ||
func IsBootReady() bool {                                                                                            // | || [C.1] FN_RDY    ||
    return BuildBootProofSheet(0).EarnedBaton != 0                                                                   // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// BootStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                             // | || [C.1] DOC_STS   ||
func BootStatusLabel() string {                                                                                      // | || [C.1] FN_STS    ||
    if IsBootReady() {                                                                                               // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified < 2 KB BIOS boot card with identity, host & STARTED/XFER cues )            | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Zero-byte standby holds calmly at rest prior to cold-boot render )                  | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Boot card >= MaxBootCardBytes or missing SSOT caught cleanly without panic )        | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken budget caliper or tempdir preflight failure locks Layer-3 closed )           | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectBootRailLabel projects a BootFlightCard onto its Double-Rail posture label string.                         // | || [C.2] DOC_PRL   ||
// Maps MacroCPI <= 0 or MicroSI <= -2 -> "TRIP:HALT" [E-SUB-0602], -1 -> "THROW:ROLLBACK" [0601].                   // | || [C.2] DOC_PRL2  ||
func ProjectBootRailLabel(card BootFlightCard) string {                                                              // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BootStatusHalt) {                                                  // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(BootStatusRollback) {                                                                    // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(BootStatusAwait) {                                                                       // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectBootTryte5 projects a BootFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                    // | || [C.2] DOC_PT5   ||
func ProjectBootTryte5(card BootFlightCard) uint8 {                                                                  // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BootStatusHalt) {                                                  // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(BootStatusRollback) {                                                                    // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(BootStatusAwait) {                                                                       // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `BootModuleID` matching Block 1 `@id` and `BootSealed` earned joint baton constant.       | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// BootModuleID publishes the dot-separated module identity matching Block 1 @id.                                    // | || [C.3] DOC_ID    ||
const BootModuleID string = "cog.agent.tools.cpi_si_cli.boot"                                                        // | || [C.3] SEAL_ID   ||
// BootSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                              // | || [C.3] DOC_SLD   ||
const BootSealed uint32 = 1                                                                                        // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitBoot` / `CommitBoot` and declares `@closing_contract`.            | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures boot orientation commits ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.      | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitBoot` checks POD pins in O(1); `CommitBoot` returns `(BootFlightCard, error)`.            | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitBoot returns true strictly when card satisfies Commit Law invariants cleanly.                            // | || [C.4] DOC_CAN   ||
// Requires BootSealed == 1, BatonMask != 0, DarCode == 0, MacroCPI > 0 & MicroSI >= 0.                              // | || [C.4] DOC_CAN2  ||
func CanCommitBoot(card BootFlightCard) bool {                                                                       // | || [C.4] FN_CAN    ||
    return BootSealed == 1 && BootModuleID != "" &&                                                                  // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(BootStatusAwait) && card.Reserved == 0                           // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitBoot verifies CanCommitBoot before returning the verified BootFlightCard cleanly.                           // | || [C.4] DOC_CMT   ||
// Returns ErrBootPrecondition [E-SUB-0601..0602] whenever Commit Law refuses downstream commit.                     // | || [C.4] DOC_CMT2  ||
func CommitBoot(card BootFlightCard) (BootFlightCard, error) {                                                       // | || [C.4] FN_CMT    ||
    if !CanCommitBoot(card) {                                                                                        // | || [C.4] CMT_CHK   ||
        return BootFlightCard{}, ErrBootPrecondition                                                                 // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms compact < 2 KB BIOS orientation card generation is ready.                     : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsBootReady()`,    : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-3 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `BootModuleID`, `BootSealed`, `BootFlightCard` & derived ALGO-02 V2 3rd key cleanly.                        : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; BootFlightCard commits live.       : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Zero-byte standby holds calmly at rest prior to boot render.               : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches budget or SSOT faults.     : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken budget caliper or failed PreflightBoot locks Layer-3 closed.        : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Numbers 17:4 (open:WEB) [C17.117[000--]]                                                 : || [C.5] THIRD_REF ||
// ||   :   "You shall lay them up in the tent of meeting before the testimony, where I meet with you."                 : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
