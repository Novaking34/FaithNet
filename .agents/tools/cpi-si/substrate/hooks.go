// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | FAIL-OPEN ANTIGRAVITY LIFECYCLE HOOKS  | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/hooks.go                                                 | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.hooks                                                                 | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 3 - Synchronous Fail-Open Antigravity Lifecycle Hooks             | || [M.2] LAYER     ||
// || | @archetype     go_pkg | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_vault_package ] | Option A 143+1 LF = 144 B | Go 1.26                              | || [M.2] ONTOLOGY  ||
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
// || | @role          Drive Fail-Open SessionStart, PreInvocation, PostToolUse & Stop JSON Lifecycle Hooks             | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | O(1) XDG-cached SHA-256 digest deduplication (< 25 ms)       | || [M.5] PROFILE   ||
// || | @scale         O(1) bounded hash checks on active bench JSONs with 512 KB stdin cap                             | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:3 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: paths, boot, host, reel, signals | out: substrate/cli & runners/hook.sh                      | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Fail-open Iron Law: always emits valid JSON and exit 0; `stop` always outputs `allow`.        | || [M.6] INVAR 2   ||
// || |                3. `pre-invocation` emits `{}` when digest is unchanged; caches live strictly under XDG cache.   | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv 1 Chronicles 26:16                                                                             : || [Z:-1] KJV (0)  ||
// ||   :   "To Shuppim and Hosah the lot came forth westward, with the gate Shallecheth, by the causeway of the going  : || [Z:-1] KJV_TXT  ||
// ||   :   up, ward against ward." [C45.158[0++0+]]                                                                    : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Mark 13:35                                                                                     : || [Z:-1] WEB (+1) ||
// ||   :   "Watch therefore, for you don't know when the lord of the house is coming, whether at evening, or at        : || [Z:-1] WEB_TXT  ||
// ||   :   midnight, or when the rooster crows, or in the morning;" [C101.209[+0+-+]]                                  : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C45.158[0++0+]] (1 Chronicles 26:16) | [C101.209[+0+-+]] (Mark 13:35) dual-witness anchor     : || [Z:-1] ANCHOR   ||
// ||   : @principle     Steady watch posts along the causeway whisper shifts cleanly without blocking rest at 0:AWAIT. : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:a7c274fea11ebde1b64b319a:4b010eec39024faa99d8712034df50e8ba6733f094c077d0      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Grounds new sessions automatically, whispers only when your active reel or signal    : || [M.8] HUMAN     ||
// ||   :     ledger actually shifts mid-flight, logs severe failures outside Git, and never traps `0:AWAIT` turns.     : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Implements Antigravity camelCase stdin/stdout JSON hook handlers across        : || [M.8] INTERMED  ||
// ||   :     `session-start`, `pre-invocation`, `post-tool`, and `stop` with external XDG SHA-256 deduplication.       : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-dep Layer 3 fail-open lifecycle hook engine honoring 512 KB      : || [M.8] ENGINE    ||
// ||   :     stdin caps, `allow`-guaranteed stop semantics, and 16B Proof Sheet readiness.                             : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Lifecycle Hook Intake & Types     | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-3 fail-open lifecycle hooks (`substrate/hooks.go`).          | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Strictly Go stdlib (`sha256`, `json`, `os`, `runtime`, `time`).      | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Events       : `ModuleIDHooks`, `HookEvent*`, 512 KB stdin cap, Rev 5 & errors.     | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `HookStdinPayload`, `HookOptions`, JSON contracts & 16B Proof Sheet. | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Continues `package substrate` for synchronous fail-open Antigravity lifecycle hooks.                | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and declares package scope cleanly inside Block 2 `O.1`.                | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Enforces valid JSON + exit `0` across every hook event so `0:AWAIT` turns are never trapped.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File hooks.go bridges persistent BIOS state into synchronous fail-open Antigravity hooks.                         // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib packages for SHA-256 digest dedup, camelCase JSON & XDG cache I/O.       | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps synchronous hook execution under 25 ms with zero third-party runtime overhead.                | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and dotted remote imports across all hook dispatch helpers.                    | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYT   ||
    "crypto/sha256"                                                                                                  // | || [O.2] STD_SHA   ||
    "encoding/hex"                                                                                                   // | || [O.2] STD_HEX   ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "runtime"                                                                                                        // | || [O.2] STD_RT    ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "time"                                                                                                           // | || [O.2] STD_TIME  ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Event Keys, Stdin Cap & Corridor Pins | Z=0 PINS ]---------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks `ModuleIDHooks`, normalized `HookEvent*` keys, 512 KB stdin limit, Rev 5 & error codes.       | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Keeps stdin reads strictly bounded and hook event routing deterministic across Antigravity runs.    | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyHooksCalipers()` inside Block 4.            | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: Event Constants, Stdin Ceiling, ABI & Error Codes ([MIN/REQ]) ]------------------------------------ | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Hook Event Keys, Width Ladder & Diagnostic Pins ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDHooks is the logical identifier for substrate/hooks.                                                  // | || [O.3] DOC_MID   ||
    ModuleIDHooks string = "cog.agent.tools.cpi_si_cli.hooks"                                                      // ==| || [PIN] MOD_ID    ||
    // HookEventSessionStart names the session cold-start lifecycle hook.                                            // | || [O.3] DOC_EV1   ||
    HookEventSessionStart string = "session-start"                                                                 // ==| || [PIN] EV_START  ||
    // HookEventPreInvocation names the per-turn pre-invocation delta whisper hook.                                  // | || [O.3] DOC_EV2   ||
    HookEventPreInvocation string = "pre-invocation"                                                               // ==| || [PIN] EV_PRE    ||
    // HookEventPostTool names the post-tool tripwire observer hook.                                                 // | || [O.3] DOC_EV3   ||
    HookEventPostTool string = "post-tool"                                                                         // ==| || [PIN] EV_POST   ||
    // HookEventStop names the turn-end stop hook (always emits allow).                                              // | || [O.3] DOC_EV4   ||
    HookEventStop string = "stop"                                                                                  // ==| || [PIN] EV_STOP   ||
    // maxHookStdinBytes bounds stdin reads cleanly at 512 KiB.                                                      // | || [O.3] DOC_CAP   ||
    maxHookStdinBytes int64 = 512 * 1024                                                                             // | || [PIN] STDIN512K ||
    // HooksInterfaceRev locks the canonical OmniCode ABI revision (Rev 5).                                          // | || [O.3] DOC_REV   ||
    HooksInterfaceRev uint32 = 5                                                                                   // ==| || [PIN] REV=5     ||
    // HooksWordMinBits locks the survival minimum binary word width (16 bits).                                      // | || [O.3] DOC_WMIN  ||
    HooksWordMinBits uint32 = 16                                                                                     // | || [PIN] W_MIN=16  ||
    // HooksWordMaxBits locks the ceiling binary word width (64 bits).                                               // | || [O.3] DOC_WMAX  ||
    HooksWordMaxBits uint32 = 64                                                                                     // | || [PIN] W_MAX=64  ||
    // HooksTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                                  // | || [O.3] DOC_TMIN  ||
    HooksTritMinLanes uint32 = 8                                                                                     // | || [PIN] T_MIN=8   ||
    // HooksTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                          // | || [O.3] DOC_TMAX  ||
    HooksTritMaxLanes uint32 = 32                                                                                    // | || [PIN] T_MAX=32  ||
    // HooksFallbackMinCap is the bare-minimum rescue capacity floor (16).                                           // | || [O.3] DOC_MINC  ||
    HooksFallbackMinCap uint32 = 16                                                                                  // | || [PIN] MIN_CAP   ||
    // HooksIdealCap is the default balanced workstation capacity target (64).                                       // | || [O.3] DOC_IDLC  ||
    HooksIdealCap uint32 = 64                                                                                        // | || [DFLT] IDEAL=64 ||
    // HooksMaxCap is the inclusive upper capacity ceiling (256).                                                    // | || [O.3] DOC_MAXC  ||
    HooksMaxCap uint32 = 256                                                                                         // | || [PIN] MAX_CAP   ||
    // HooksBufferCap selects the active default capacity bounded to HooksIdealCap.                                  // | || [O.3] DOC_BUFC  ||
    HooksBufferCap uint32 = HooksIdealCap                                                                            // | || [DFLT] BUF_CAP  ||
    // HooksErrOk marks a clean zero-error hooks diagnostic code (0).                                                // | || [O.3] DOC_E0    ||
    HooksErrOk uint16 = 0                                                                                            // | || [ERR] OK=0      ||
    // HooksErrFault marks a recoverable hook state or decode fault [E-SUB-0701] (1).                                // | || [O.3] DOC_E1    ||
    HooksErrFault uint16 = 1                                                                                         // | || [ERR] FAULT=1   ||
    // HooksErrTripwire marks a fail-closed preflight tripwire halt [E-SUB-0702] (2).                                // | || [O.3] DOC_E2    ||
    HooksErrTripwire uint16 = 2                                                                                    // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: Hook Stdin/Stdout JSON Contracts, StatusCode, FlightCard & 16B Proof | Z=0 ONTOLOGY ]------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `HookStdinPayload`, `HookOptions`, JSON wire structs, `HooksFlightCard` & 16B Proof Sheet. | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Matches Antigravity camelCase protojson wire schemas while degrading malformed stdin safely.        | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Injectable `StateDir` keeps preflight and unit tests isolated cleanly from host XDG caches.         | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Hook Wire Contracts, T4 Status, Flight Card & 16B Proof Sheet ([STD]) ]---------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Lifecycle Hook JSON Schemas & 16B Proof Sheet ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// HookStdinPayload models camelCase protojson payloads received from Antigravity hooks.                             // | || [O.4] DOC_HSP   ||
type HookStdinPayload struct {                                                                                       // | || [O.4] TYPE_HSP  ||
    ConversationID     string   `json:"conversationId"`                                                              // | || [POD] HSP_CID   ||
    WorkspacePaths     []string `json:"workspacePaths"`                                                              // | || [POD] HSP_WSP   ||
    TranscriptPath     string   `json:"transcriptPath"`                                                              // | || [POD] HSP_TRP   ||
    ModelName          string   `json:"modelName"`                                                                   // | || [POD] HSP_MOD   ||
    LastUserInput      string   `json:"lastUserInput"`                                                               // | || [POD] HSP_INP   ||
    HookEventName      string   `json:"hookEventName"`                                                               // | || [POD] HSP_EVT   ||
    Cwd                string   `json:"cwd"`                                                                         // | || [POD] HSP_CWD   ||
    InvocationNum      int      `json:"invocationNum"`                                                               // | || [POD] HSP_INV   ||
    StepIdx            int      `json:"stepIdx"`                                                                     // | || [POD] HSP_STP   ||
    Error              string   `json:"error"`                                                                       // | || [POD] HSP_ERR   ||
    TerminationReason  string   `json:"terminationReason"`                                                           // | || [POD] HSP_TRM   ||
    ContinuationActive bool     `json:"continuationActive"`                                                          // | || [POD] HSP_CNT   ||
    ToolCall           struct {                                                                                      // | || [POD] HSP_TC    ||
        ID   string         `json:"id"`                                                                              // | || [POD] HSP_TID   ||
        Name string         `json:"name"`                                                                            // | || [POD] HSP_TNM   ||
        Args map[string]any `json:"args"`                                                                            // | || [POD] HSP_TAR   ||
    } `json:"toolCall"`                                                                                              // | || [POD] HSP_TCE   ||
}                                                                                                                    // | || [POD] HSP_END   ||
// HookOptions configures `RunHook` event routing and isolated test overrides.                                       // | || [O.4] DOC_HO    ||
type HookOptions struct {                                                                                            // | || [O.4] TYPE_HO   ||
    Event            string                                                                                          // | || [POD] HO_EVT    ||
    AgentsDir        string                                                                                          // | || [POD] HO_AG     ||
    StateDir         string                                                                                          // | || [POD] HO_ST     ||
    SkipLiveHost     bool                                                                                            // | || [POD] HO_SLH    ||
    SkipTail         bool                                                                                            // | || [POD] HO_STL    ||
    RuntimeSkillsDir string                                                                                          // | || [POD] HO_RSK    ||
}                                                                                                                    // | || [POD] HO_END    ||
type hookInjectDoc struct {                                                                                          // | || [O.4] TYPE_HID  ||
    InjectSteps []hookInjectStep `json:"injectSteps,omitempty"`                                                      // | || [POD] HID_STP   ||
}                                                                                                                    // | || [POD] HID_END   ||
type hookInjectStep struct {                                                                                         // | || [O.4] TYPE_HIS  ||
    SystemMessage *hookSystemMessageBody `json:"systemMessage,omitempty"`                                            // | || [POD] HIS_MSG   ||
}                                                                                                                    // | || [POD] HIS_END   ||
type hookSystemMessageBody struct {                                                                                  // | || [O.4] TYPE_HSM  ||
    SystemMessage string `json:"systemMessage"`                                                                      // | || [POD] HSM_TXT   ||
}                                                                                                                    // | || [POD] HSM_END   ||
type hookStopOutput struct {                                                                                         // | || [O.4] TYPE_HSO  ||
    Decision string `json:"decision"`                                                                                // | || [POD] HSO_DEC   ||
}                                                                                                                    // | || [POD] HSO_END   ||
type hookStateDoc struct {                                                                                           // | || [O.4] TYPE_HSD  ||
    Conversations map[string]string `json:"conversations"`                                                           // | || [POD] HSD_CNV   ||
}                                                                                                                    // | || [POD] HSD_END   ||
type hookEventLogRow struct {                                                                                        // | || [O.4] TYPE_HEL  ||
    Timestamp      string `json:"timestamp"`                                                                         // | || [POD] HEL_TS    ||
    ConversationID string `json:"conversationId"`                                                                    // | || [POD] HEL_CID   ||
    StepIdx        int    `json:"stepIdx"`                                                                           // | || [POD] HEL_STP   ||
    Tool           string `json:"tool"`                                                                              // | || [POD] HEL_TL    ||
    Error          string `json:"error"`                                                                             // | || [POD] HEL_ERR   ||
}                                                                                                                    // | || [POD] HEL_END   ||
type hookStopSnapshot struct {                                                                                       // | || [O.4] TYPE_HSS  ||
    ConversationID     string `json:"conversationId"`                                                                // | || [POD] HSS_CID   ||
    StoppedAt          string `json:"stoppedAt"`                                                                     // | || [POD] HSS_AT    ||
    TerminationReason  string `json:"terminationReason"`                                                             // | || [POD] HSS_TRM   ||
    ContinuationActive bool   `json:"continuationActive"`                                                            // | || [POD] HSS_CNT   ||
}                                                                                                                    // | || [POD] HSS_END   ||
// HooksStatusCode models Quad-State T4 verdicts for substrate/hooks preflight gates.                                // | || [O.4] DOC_SC    ||
type HooksStatusCode int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // HooksStatusHalt (NULL:HALT) indicates broken static caliper invariant fail-closed (-2).                       // | || [O.4] SC_D4     ||
    HooksStatusHalt HooksStatusCode = -2                                                                             // | || [NULL] HALT     ||
    // HooksStatusRollback (-1:ROLLBACK) indicates hook emit or fail-open contract fault (-1).                       // | || [O.4] SC_D3     ||
    HooksStatusRollback HooksStatusCode = -1                                                                         // | || [-1] ROLLBACK   ||
    // HooksStatusAwait (0:AWAIT) indicates clean standby at rest (0).                                               // | || [O.4] SC_D2     ||
    HooksStatusAwait HooksStatusCode = 0                                                                             // | || [0] AWAIT       ||
    // HooksStatusProceed (+1:PROCEED) indicates calipers and fail-open hooks cleared (+1).                          // | || [O.4] SC_D1     ||
    HooksStatusProceed HooksStatusCode = 1                                                                         // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// HooksFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                               // | || [O.4] DOC_FC    ||
type HooksFlightCard struct {                                                                                        // | || [O.4] FC_DEF    ||
    // BatonMask holds non-zero earned baton bit 0x01 when Block 4 Proof Sheet clears.                               // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode holds the diagnostic code (0 clean, 1 fault, 2 tripwire).                                             // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner hooks verdict (+1, 0, -1, -2).                                                           // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit alignment symmetry.                                                     // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// HooksProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                            // | || [O.4] DOC_PS    ||
type HooksProofSheet struct {                                                                                        // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to HooksErrOk/Fault/Tripwire [E-SUB-0701..0702] (6..7).                            // | || [O.4] PS_D3     ||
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
// ErrHooksPrecondition signals a rejected hooks commit or preflight halt [E-SUB-0701..0702].                        // | || [O.4] DOC_ERR   ||
var ErrHooksPrecondition = errors.New("substrate/hooks precondition or proof sheet failed")                          // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Keeps Antigravity lifecycle hooks fast, fail-open, and completely respectful of rest.  : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Isolates camelCase stdin/stdout JSON contracts, 512 KiB stdin cap, and 16B       : || [O.5] INTERMED  ||
// ||   :   `HooksProofSheet` in Block 2 ahead of Block 3 SHA-256 digest deduplication and event dispatch.              : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-3 hook intake contract aligned 1:1 with `go_opening.pkg` : || [O.5] ENGINE    ||
// ||   :   guaranteeing `{"decision":"allow"}` on stop and external XDG cache isolation outside `.agents/`.            : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Fail-Open Lifecycle Hook Handlers         | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Router/Cache | [B.2] Event Handlers | [B.3] Protocol | [B.4] WHY & Contract  || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Synchronous fail-open lifecycle hook dispatch, SHA-256 dedup & external cache logging.  | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Router & Helpers    : `RunHook`, `resolveHookStateDir`, `normalizeHookEvent` & JSON emit.    | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Event Handlers      : SessionStart, PreInvocation, PostToolUse & Stop (`allow` guaranteed).  | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector   : `HooksProtocolStatus` validating normalized hook event keys cleanly.   | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY    : Zero-bottleneck Layer-3 hook bridge free of test/main leakage.         | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Fail-Open Hook Router & External Cache Helpers | Z=0 ROUTER ]---------------------------------+ || [B.1] ROUTER    ||
// || | DOC: WHAT - Reads bounded stdin JSON, resolves external XDG cache dir, normalizes events & emits fail-open JSON.| || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees synchronous hooks never block turns, never leave cache files in Git & always exit 0.     | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Caps stdin at 512 KiB, degrades corrupt JSON cleanly & resolves `.agents/` via explicit/cwd/paths.  | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Event Router, Cache Path Resolver & Safe JSON Writer ([MIN/REQ]) ]--------------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Fail-Open Stdin Decode & Workspace Resolution ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// RunHook handles a synchronous Antigravity hook invocation cleanly and always returns ExitOK.                      // | || [B.1] DOC_RH    ||
func RunHook(opts HookOptions, stdin io.Reader, stdout io.Writer) int {                                              // | || [B.1] FN_RH     ||
    var payload HookStdinPayload                                                                                     // | || [B.1] RH_PAY    ||
    if stdin != nil {                                                                                                // | || [B.1] RH_IN     ||
        raw, err := io.ReadAll(io.LimitReader(stdin, maxHookStdinBytes))                                             // | || [B.1] RH_RD     ||
        if err == nil && len(bytes.TrimSpace(raw)) > 0 {                                                             // | || [B.1] RH_UNM    ||
            _ = json.Unmarshal(raw, &payload)                                                                        // | || [B.1] RH_DEC    ||
        }                                                                                                            // | || [B.1] RH_UNME   ||
    }                                                                                                                // | || [B.1] RH_INE    ||
    stateDir := resolveHookStateDir(opts.StateDir)                                                                   // | || [B.1] RH_SD     ||
    event := normalizeHookEvent(opts.Event, payload.HookEventName)                                                   // | || [B.1] RH_EV     ||
    switch event {                                                                                                   // | || [B.1] RH_SW     ||
    case HookEventSessionStart:                                                                                      // | || [B.1] RH_C1     ||
        return handleSessionStartHook(opts, payload, stateDir, stdout)                                               // | || [B.1] RH_R1     ||
    case HookEventPreInvocation:                                                                                     // | || [B.1] RH_C2     ||
        return handlePreInvocationHook(opts, payload, stateDir, stdout)                                              // | || [B.1] RH_R2     ||
    case HookEventPostTool:                                                                                          // | || [B.1] RH_C3     ||
        return handlePostToolHook(opts, payload, stateDir, stdout)                                                   // | || [B.1] RH_R3     ||
    case HookEventStop:                                                                                              // | || [B.1] RH_C4     ||
        return handleStopHook(payload, stateDir, stdout)                                                             // | || [B.1] RH_R4     ||
    default:                                                                                                         // | || [B.1] RH_DEF    ||
        return writeHookJSON(stdout, struct{}{})                                                                     // | || [B.1] RH_DR     ||
    }                                                                                                                // | || [B.1] RH_SWE    ||
}                                                                                                                    // | || [B.1] FN_RHE    ||
// resolveHookStateDir locates external OS cache storage strictly outside `.agents/`.                                // | || [B.1] DOC_HSD   ||
func resolveHookStateDir(explicit string) string {                                                                   // | || [B.1] FN_HSD    ||
    if trimmed := strings.TrimSpace(explicit); trimmed != "" {                                                       // | || [B.1] HSD_EX    ||
        return trimmed                                                                                               // | || [B.1] HSD_EXR   ||
    }                                                                                                                // | || [B.1] HSD_EXE   ||
    if envCache := strings.TrimSpace(os.Getenv("CPI_SI_CACHE_DIR")); envCache != "" {                                // | || [B.1] HSD_EC    ||
        return envCache                                                                                              // | || [B.1] HSD_ECR   ||
    }                                                                                                                // | || [B.1] HSD_ECE   ||
    if xdg := strings.TrimSpace(os.Getenv("XDG_CACHE_HOME")); xdg != "" {                                            // | || [B.1] HSD_XDG   ||
        return filepath.Join(xdg, "cpi-si-cli")                                                                      // | || [B.1] HSD_XR    ||
    }                                                                                                                // | || [B.1] HSD_XE    ||
    if runtime.GOOS == "darwin" {                                                                                    // | || [B.1] HSD_MAC   ||
        return ExpandHome("~/Library/Caches/cpi-si-cli")                                                             // | || [B.1] HSD_MR    ||
    }                                                                                                                // | || [B.1] HSD_ME    ||
    return ExpandHome("~/.cache/cpi-si-cli")                                                                         // | || [B.1] HSD_DEF   ||
}                                                                                                                    // | || [B.1] FN_HSDE   ||
// normalizeHookEvent canonicalizes camelCase, snake_case, and kebab-case hook event names.                          // | || [B.1] DOC_NHE   ||
func normalizeHookEvent(flagEvent, payloadEvent string) string {                                                     // | || [B.1] FN_NHE    ||
    raw := strings.TrimSpace(flagEvent)                                                                              // | || [B.1] NHE_R1    ||
    if raw == "" {                                                                                                   // | || [B.1] NHE_FB    ||
        raw = strings.TrimSpace(payloadEvent)                                                                        // | || [B.1] NHE_R2    ||
    }                                                                                                                // | || [B.1] NHE_FBE   ||
    lower := strings.ToLower(strings.ReplaceAll(raw, "_", "-"))                                                      // | || [B.1] NHE_LOW   ||
    switch lower {                                                                                                   // | || [B.1] NHE_SW    ||
    case "session-start", "sessionstart":                                                                            // | || [B.1] NHE_C1    ||
        return HookEventSessionStart                                                                                 // | || [B.1] NHE_R1B   ||
    case "pre-invocation", "preinvocation":                                                                          // | || [B.1] NHE_C2    ||
        return HookEventPreInvocation                                                                                // | || [B.1] NHE_R2B   ||
    case "post-tool", "posttooluse", "post-tool-use":                                                                // | || [B.1] NHE_C3    ||
        return HookEventPostTool                                                                                     // | || [B.1] NHE_R3B   ||
    case "stop":                                                                                                     // | || [B.1] NHE_C4    ||
        return HookEventStop                                                                                         // | || [B.1] NHE_R4B   ||
    default:                                                                                                         // | || [B.1] NHE_DEF   ||
        return lower                                                                                                 // | || [B.1] NHE_DR    ||
    }                                                                                                                // | || [B.1] NHE_SWE   ||
}                                                                                                                    // | || [B.1] FN_NHEE   ||
// writeHookJSON marshals v to stdout or falls back to `{}` while always returning ExitOK.                           // | || [B.1] DOC_WHJ   ||
func writeHookJSON(w io.Writer, v any) int {                                                                         // | || [B.1] FN_WHJ    ||
    if w == nil {                                                                                                    // | || [B.1] WHJ_NIL   ||
        return ExitOK                                                                                                // | || [B.1] WHJ_NRET  ||
    }                                                                                                                // | || [B.1] WHJ_NE    ||
    raw, err := json.Marshal(v)                                                                                      // | || [B.1] WHJ_MAR   ||
    if err != nil {                                                                                                  // | || [B.1] WHJ_ERR   ||
        _, _ = fmt.Fprintln(w, "{}")                                                                                 // | || [B.1] WHJ_FB    ||
        return ExitOK                                                                                                // | || [B.1] WHJ_ERET  ||
    }                                                                                                                // | || [B.1] WHJ_EE    ||
    _, _ = fmt.Fprintf(w, "%s\n", raw)                                                                               // | || [B.1] WHJ_OUT   ||
    return ExitOK                                                                                                    // | || [B.1] WHJ_OK    ||
}                                                                                                                    // | || [B.1] FN_WHJE   ||
// resolveHookAgents resolves `.agents/` across explicit flag, payload cwd/workspaces, or default.                   // | || [B.1] DOC_RHA   ||
func resolveHookAgents(explicitAgents string, payload HookStdinPayload) (AgentsResolution, bool) {                   // | || [B.1] FN_RHA    ||
    if strings.TrimSpace(explicitAgents) != "" {                                                                     // | || [B.1] RHA_EX    ||
        if res, err := ResolveAgentsWithMeta(explicitAgents); err == nil {                                           // | || [B.1] RHA_EXR   ||
            return res, true                                                                                         // | || [B.1] RHA_EXOK  ||
        }                                                                                                            // | || [B.1] RHA_EXRE  ||
    }                                                                                                                // | || [B.1] RHA_EXE   ||
    var candidates []string                                                                                          // | || [B.1] RHA_CND   ||
    if strings.TrimSpace(payload.Cwd) != "" {                                                                        // | || [B.1] RHA_CWD   ||
        candidates = append(candidates, payload.Cwd)                                                                 // | || [B.1] RHA_CWDA  ||
    }                                                                                                                // | || [B.1] RHA_CWDE  ||
    candidates = append(candidates, payload.WorkspacePaths...)                                                       // | || [B.1] RHA_WSP   ||
    for _, cand := range candidates {                                                                                // | || [B.1] RHA_LP    ||
        if strings.TrimSpace(cand) == "" {                                                                           // | || [B.1] RHA_SK    ||
            continue                                                                                                 // | || [B.1] RHA_CNT   ||
        }                                                                                                            // | || [B.1] RHA_SKE   ||
        if res, err := ResolveAgentsWithMeta(cand); err == nil {                                                     // | || [B.1] RHA_TRY   ||
            return res, true                                                                                         // | || [B.1] RHA_OK    ||
        }                                                                                                            // | || [B.1] RHA_TRYE  ||
    }                                                                                                                // | || [B.1] RHA_LPE   ||
    if res, err := ResolveAgentsWithMeta(""); err == nil {                                                           // | || [B.1] RHA_DEF   ||
        return res, true                                                                                             // | || [B.1] RHA_DOK   ||
    }                                                                                                                // | || [B.1] RHA_DEFE  ||
    return AgentsResolution{}, false                                                                                 // | || [B.1] RHA_NO    ||
}                                                                                                                    // | || [B.1] FN_RHAE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Per-Event Lifecycle Handlers & SHA-256 Digest Deduplication | Z=0 HANDLERS ]----------------+ || [B.2] HANDLERS  ||
// || | DOC: WHAT - Runs SessionStart auto-boot, PreInvocation delta whispers, PostTool DING capture & Stop allow.      | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Eliminates noisy per-turn injections via SHA-256 dedup while protecting `0:AWAIT` turn stops.       | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Persists digest & event logs strictly in external `stateDir`; ignores routine exit-1 errors.        | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: SessionStart, PreInvocation, PostTool, Stop & State Store ([MIN/REQ]) ]---------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Event Handlers & Digest Persistence ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// handleSessionStartHook injects compact BIOS boot context and seeds the initial bench digest.                      // | || [B.2] DOC_HSS   ||
func handleSessionStartHook(opts HookOptions, payload HookStdinPayload,                                              // | || [B.2] FN_HSS1   ||
    stateDir string, w io.Writer) int {                                                                              // | || [B.2] FN_HSS2   ||
    res, ok := resolveHookAgents(opts.AgentsDir, payload)                                                            // | || [B.2] HSS_RES   ||
    if !ok {                                                                                                         // | || [B.2] HSS_NO    ||
        return writeHookJSON(w, struct{}{})                                                                          // | || [B.2] HSS_NR    ||
    }                                                                                                                // | || [B.2] HSS_NOE   ||
    var bootBuf bytes.Buffer                                                                                         // | || [B.2] HSS_BUF   ||
    bOpts := BootOptions{                                                                                            // | || [B.2] HSS_OPT   ||
        ExcludeID: payload.ConversationID, SkipTailProbe: opts.SkipTail,                                             // | || [B.2] HSS_O1    ||
        SkipLiveHostProbe: opts.SkipLiveHost, RuntimeSkillsDir: opts.RuntimeSkillsDir,                               // | || [B.2] HSS_O2    ||
        ResolutionMeta: &res,                                                                                        // | || [B.2] HSS_O3    ||
    }                                                                                                                // | || [B.2] HSS_OE    ||
    if err := RunBoot(res.Path, bOpts, &bootBuf); err != nil {                                                       // | || [B.2] HSS_BOOT  ||
        return writeHookJSON(w, struct{}{})                                                                          // | || [B.2] HSS_BER   ||
    }                                                                                                                // | || [B.2] HSS_BE    ||
    digest, _, _ := computeBenchState(res.Path)                                                                      // | || [B.2] HSS_DIG   ||
    saveHookConversationDigest(stateDir, payload.ConversationID, digest)                                             // | || [B.2] HSS_SAV   ||
    msg := "[CPI-SI SessionStart Auto-Boot]\n" + strings.TrimSpace(bootBuf.String())                                 // | || [B.2] HSS_MSG   ||
    doc := hookInjectDoc{                                                                                            // | || [B.2] HSS_DOC   ||
        InjectSteps: []hookInjectStep{{SystemMessage: &hookSystemMessageBody{SystemMessage: msg}}},                  // | || [B.2] HSS_STP   ||
    }                                                                                                                // | || [B.2] HSS_DE    ||
    return writeHookJSON(w, doc)                                                                                     // | || [B.2] HSS_RET   ||
}                                                                                                                    // | || [B.2] FN_HSSE   ||
// handlePreInvocationHook emits `{}` when bench digest is unchanged, else one compact delta note.                   // | || [B.2] DOC_HPI   ||
func handlePreInvocationHook(opts HookOptions, payload HookStdinPayload,                                             // | || [B.2] FN_HPI1   ||
    stateDir string, w io.Writer) int {                                                                              // | || [B.2] FN_HPI2   ||
    res, ok := resolveHookAgents(opts.AgentsDir, payload)                                                            // | || [B.2] HPI_RES   ||
    if !ok {                                                                                                         // | || [B.2] HPI_NO    ||
        return writeHookJSON(w, struct{}{})                                                                          // | || [B.2] HPI_NR    ||
    }                                                                                                                // | || [B.2] HPI_NOE   ||
    digest, reelExists, sigExists := computeBenchState(res.Path)                                                     // | || [B.2] HPI_DIG   ||
    if !reelExists && !sigExists {                                                                                   // | || [B.2] HPI_EMP   ||
        return writeHookJSON(w, struct{}{})                                                                          // | || [B.2] HPI_ER    ||
    }                                                                                                                // | || [B.2] HPI_EE    ||
    convKey := conversationKey(payload.ConversationID)                                                               // | || [B.2] HPI_KEY   ||
    state := loadHookState(stateDir)                                                                                 // | || [B.2] HPI_LD    ||
    if prev, seen := state.Conversations[convKey]; seen && prev == digest {                                          // | || [B.2] HPI_DED   ||
        return writeHookJSON(w, struct{}{})                                                                          // | || [B.2] HPI_DR    ||
    }                                                                                                                // | || [B.2] HPI_DEDE  ||
    saveHookConversationDigest(stateDir, payload.ConversationID, digest)                                             // | || [B.2] HPI_SAV   ||
    var parts []string                                                                                               // | || [B.2] HPI_PTS   ||
    if reelExists {                                                                                                  // | || [B.2] HPI_R1    ||
        rp := filepath.Join(res.Path, filepath.FromSlash(DefaultReelRelPath))                                        // | || [B.2] HPI_R2    ||
        if rDoc, err := LoadReel(rp); err == nil {                                                                   // | || [B.2] HPI_R3    ||
            if line := FormatReelLine(rDoc); line != "" {                                                            // | || [B.2] HPI_R4    ||
                parts = append(parts, "REEL: "+line)                                                                 // | || [B.2] HPI_R5    ||
            }                                                                                                        // | || [B.2] HPI_R6    ||
        }                                                                                                            // | || [B.2] HPI_R7    ||
    }                                                                                                                // | || [B.2] HPI_RE    ||
    if sigExists {                                                                                                   // | || [B.2] HPI_S1    ||
        sp := filepath.Join(res.Path, filepath.FromSlash(DefaultSignalsRelPath))                                     // | || [B.2] HPI_S2    ||
        if sDoc, err := LoadSignalLedger(sp); err == nil {                                                           // | || [B.2] HPI_S3    ||
            if line := FormatSignalsLine(sDoc); line != "" {                                                         // | || [B.2] HPI_S4    ||
                parts = append(parts, "SIGNALS: "+line)                                                              // | || [B.2] HPI_S5    ||
            }                                                                                                        // | || [B.2] HPI_S6    ||
        }                                                                                                            // | || [B.2] HPI_S7    ||
    }                                                                                                                // | || [B.2] HPI_SE    ||
    if len(parts) == 0 {                                                                                             // | || [B.2] HPI_Z     ||
        return writeHookJSON(w, struct{}{})                                                                          // | || [B.2] HPI_ZR    ||
    }                                                                                                                // | || [B.2] HPI_ZE    ||
    delta := TruncateRunes("[CPI-SI Substrate Delta] "+strings.Join(parts, " | "), 220)                              // | || [B.2] HPI_DLT   ||
    step := hookInjectStep{SystemMessage: &hookSystemMessageBody{SystemMessage: delta}}                              // | || [B.2] HPI_S0    ||
    doc := hookInjectDoc{InjectSteps: []hookInjectStep{step}}                                                        // | || [B.2] HPI_DOC   ||
    return writeHookJSON(w, doc)                                                                                     // | || [B.2] HPI_RET   ||
}                                                                                                                    // | || [B.2] FN_HPIE   ||
// handlePostToolHook logs tool errors externally and records [!DING] / Permission alarms only.                      // | || [B.2] DOC_HPT   ||
func handlePostToolHook(opts HookOptions, payload HookStdinPayload,                                                  // | || [B.2] FN_HPT1   ||
    stateDir string, w io.Writer) int {                                                                              // | || [B.2] FN_HPT2   ||
    errMsg := strings.TrimSpace(payload.Error)                                                                       // | || [B.2] HPT_MSG   ||
    if errMsg == "" {                                                                                                // | || [B.2] HPT_EMP   ||
        return writeHookJSON(w, struct{}{})                                                                          // | || [B.2] HPT_ER    ||
    }                                                                                                                // | || [B.2] HPT_EE    ||
    if stateDir != "" && os.MkdirAll(stateDir, 0o755) == nil {                                                       // | || [B.2] HPT_LOG   ||
        row, mErr := json.Marshal(hookEventLogRow{                                                                   // | || [B.2] HPT_MAR   ||
            Timestamp: time.Now().Format(time.RFC3339), ConversationID: payload.ConversationID,                      // | || [B.2] HPT_R1    ||
            StepIdx: payload.StepIdx, Tool: payload.ToolCall.Name,                                                   // | || [B.2] HPT_R2A   ||
            Error: TruncateRunes(errMsg, 200),                                                                       // | || [B.2] HPT_R2B   ||
        })                                                                                                           // | || [B.2] HPT_RE    ||
        if mErr == nil {                                                                                             // | || [B.2] HPT_MOK   ||
            logPath := filepath.Join(stateDir, "session_events.jsonl")                                               // | || [B.2] HPT_LP    ||
            flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND                                                         // | || [B.2] HPT_FLG   ||
            if f, oErr := os.OpenFile(logPath, flags, 0o644); oErr == nil {                                          // | || [B.2] HPT_OP    ||
                _, _ = f.Write(append(row, '\n'))                                                                    // | || [B.2] HPT_WR    ||
                _ = f.Close()                                                                                        // | || [B.2] HPT_CL    ||
            }                                                                                                        // | || [B.2] HPT_OPE   ||
        }                                                                                                            // | || [B.2] HPT_MOKE  ||
    }                                                                                                                // | || [B.2] HPT_LOGE  ||
    isAlarm := strings.Contains(errMsg, "[!DING]") || strings.Contains(errMsg, "Permission denied")                  // | || [B.2] HPT_ALM   ||
    if isAlarm {                                                                                                     // | || [B.2] HPT_D1    ||
        if res, ok := resolveHookAgents(opts.AgentsDir, payload); ok {                                               // | || [B.2] HPT_D2    ||
            sigPath := filepath.Join(res.Path, filepath.FromSlash(DefaultSignalsRelPath))                            // | || [B.2] HPT_D3    ||
            if FileExists(sigPath) {                                                                                 // | || [B.2] HPT_D4    ||
                if sDoc, err := LoadSignalLedger(sigPath); err == nil {                                              // | || [B.2] HPT_D5    ||
                    sceneID := activeHookSceneID(res.Path)                                                           // | || [B.2] HPT_D6    ||
                    toolName := payload.ToolCall.Name                                                                // | || [B.2] HPT_D7    ||
                    if toolName == "" {                                                                              // | || [B.2] HPT_D8    ||
                        toolName = "tool"                                                                            // | || [B.2] HPT_D9    ||
                    }                                                                                                // | || [B.2] HPT_D10   ||
                    exp := "tool " + toolName + " clean execution"                                                   // | || [B.2] HPT_D11   ||
                    shortErr := TruncateRunes(errMsg, 160)                                                           // | || [B.2] HPT_D11B  ||
                    if _, rErr := RecordDing(&sDoc, sceneID, exp, shortErr); rErr == nil {                           // | || [B.2] HPT_D12   ||
                        _ = SaveSignalLedger(sigPath, sDoc)                                                          // | || [B.2] HPT_D13   ||
                    }                                                                                                // | || [B.2] HPT_D14   ||
                }                                                                                                    // | || [B.2] HPT_D15   ||
            }                                                                                                        // | || [B.2] HPT_D16   ||
        }                                                                                                            // | || [B.2] HPT_D17   ||
    }                                                                                                                // | || [B.2] HPT_DE    ||
    return writeHookJSON(w, struct{}{})                                                                              // | || [B.2] HPT_RET   ||
}                                                                                                                    // | || [B.2] FN_HPTE   ||
// handleStopHook records a lightweight external stop snapshot and always emits decision=allow.                      // | || [B.2] DOC_HST   ||
func handleStopHook(payload HookStdinPayload, stateDir string, w io.Writer) int {                                    // | || [B.2] FN_HST    ||
    if stateDir != "" && os.MkdirAll(stateDir, 0o755) == nil {                                                       // | || [B.2] HST_DIR   ||
        snap, err := json.MarshalIndent(hookStopSnapshot{                                                            // | || [B.2] HST_MAR   ||
            ConversationID: payload.ConversationID, StoppedAt: time.Now().Format(time.RFC3339),                      // | || [B.2] HST_S1    ||
            TerminationReason:  payload.TerminationReason,                                                           // | || [B.2] HST_S2A   ||
            ContinuationActive: payload.ContinuationActive,                                                          // | || [B.2] HST_S2B   ||
        }, "", "  ")                                                                                                 // | || [B.2] HST_SE    ||
        if err == nil {                                                                                              // | || [B.2] HST_OK    ||
            _ = os.WriteFile(filepath.Join(stateDir, "last_stop.json"), append(snap, '\n'), 0o644)                   // | || [B.2] HST_WR    ||
        }                                                                                                            // | || [B.2] HST_OKE   ||
    }                                                                                                                // | || [B.2] HST_DIRE  ||
    return writeHookJSON(w, hookStopOutput{Decision: "allow"})                                                       // | || [B.2] HST_RET   ||
}                                                                                                                    // | || [B.2] FN_HSTE   ||
// computeBenchState hashes active_reel.json and active_signals.json into one SHA-256 digest.                        // | || [B.2] DOC_CBS   ||
func computeBenchState(agentsDir string) (digest string, reelExists bool, sigExists bool) {                          // | || [B.2] FN_CBS    ||
    reelPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))                                     // | || [B.2] CBS_RP    ||
    sigPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))                                   // | || [B.2] CBS_SP    ||
    reelExists = FileExists(reelPath)                                                                                // | || [B.2] CBS_RX    ||
    sigExists = FileExists(sigPath)                                                                                  // | || [B.2] CBS_SX    ||
    if !reelExists && !sigExists {                                                                                   // | || [B.2] CBS_EMP   ||
        return "empty", false, false                                                                                 // | || [B.2] CBS_ER    ||
    }                                                                                                                // | || [B.2] CBS_EE    ||
    h := sha256.New()                                                                                                // | || [B.2] CBS_H     ||
    if reelExists {                                                                                                  // | || [B.2] CBS_R1    ||
        if raw, err := os.ReadFile(reelPath); err == nil {                                                           // | || [B.2] CBS_R2    ||
            _, _ = h.Write([]byte("REEL:"))                                                                          // | || [B.2] CBS_R3    ||
            _, _ = h.Write(raw)                                                                                      // | || [B.2] CBS_R4    ||
        }                                                                                                            // | || [B.2] CBS_R5    ||
    }                                                                                                                // | || [B.2] CBS_RE    ||
    if sigExists {                                                                                                   // | || [B.2] CBS_S1    ||
        if raw, err := os.ReadFile(sigPath); err == nil {                                                            // | || [B.2] CBS_S2    ||
            _, _ = h.Write([]byte("SIG:"))                                                                           // | || [B.2] CBS_S3    ||
            _, _ = h.Write(raw)                                                                                      // | || [B.2] CBS_S4    ||
        }                                                                                                            // | || [B.2] CBS_S5    ||
    }                                                                                                                // | || [B.2] CBS_SE    ||
    return hex.EncodeToString(h.Sum(nil)), reelExists, sigExists                                                     // | || [B.2] CBS_RET   ||
}                                                                                                                    // | || [B.2] FN_CBSE   ||
// activeHookSceneID returns the currently popped or active scene ID from active_reel.json.                          // | || [B.2] DOC_AHS   ||
func activeHookSceneID(agentsDir string) string {                                                                    // | || [B.2] FN_AHS    ||
    reelPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))                                     // | || [B.2] AHS_RP    ||
    if FileExists(reelPath) {                                                                                        // | || [B.2] AHS_FX    ||
        if doc, err := LoadReel(reelPath); err == nil {                                                              // | || [B.2] AHS_LD    ||
            for _, s := range doc.Block3.Scenes {                                                                    // | || [B.2] AHS_LP    ||
                if s.State == ReelStatePopped {                                                                      // | || [B.2] AHS_POP   ||
                    return s.ID                                                                                      // | || [B.2] AHS_PR    ||
                }                                                                                                    // | || [B.2] AHS_PE    ||
            }                                                                                                        // | || [B.2] AHS_LPE   ||
            if doc.Block2.CurrentScene != "" {                                                                       // | || [B.2] AHS_CS    ||
                return doc.Block2.CurrentScene                                                                       // | || [B.2] AHS_CSR   ||
            }                                                                                                        // | || [B.2] AHS_CSE   ||
        }                                                                                                            // | || [B.2] AHS_LDE   ||
    }                                                                                                                // | || [B.2] AHS_FXE   ||
    return "A"                                                                                                       // | || [B.2] AHS_DEF   ||
}                                                                                                                    // | || [B.2] FN_AHSE   ||
// conversationKey normalizes an empty conversation ID safely to "default".                                          // | || [B.2] DOC_CK    ||
func conversationKey(id string) string {                                                                             // | || [B.2] FN_CK     ||
    trimmed := strings.TrimSpace(id)                                                                                 // | || [B.2] CK_TRM    ||
    if trimmed == "" {                                                                                               // | || [B.2] CK_EMP    ||
        return "default"                                                                                             // | || [B.2] CK_DEF    ||
    }                                                                                                                // | || [B.2] CK_EE     ||
    return trimmed                                                                                                   // | || [B.2] CK_RET    ||
}                                                                                                                    // | || [B.2] FN_CKE    ||
// loadHookState reads per-conversation digest cache from external stateDir cleanly.                                 // | || [B.2] DOC_LHS   ||
func loadHookState(stateDir string) hookStateDoc {                                                                   // | || [B.2] FN_LHS    ||
    doc := hookStateDoc{Conversations: make(map[string]string)}                                                      // | || [B.2] LHS_INIT  ||
    if stateDir == "" {                                                                                              // | || [B.2] LHS_EMP   ||
        return doc                                                                                                   // | || [B.2] LHS_ER    ||
    }                                                                                                                // | || [B.2] LHS_EE    ||
    raw, err := os.ReadFile(filepath.Join(stateDir, "hook_state.json"))                                              // | || [B.2] LHS_RD    ||
    if err != nil {                                                                                                  // | || [B.2] LHS_ERR   ||
        return doc                                                                                                   // | || [B.2] LHS_ERRR  ||
    }                                                                                                                // | || [B.2] LHS_ERRE  ||
    if json.Unmarshal(raw, &doc) != nil || doc.Conversations == nil {                                                // | || [B.2] LHS_UNM   ||
        doc.Conversations = make(map[string]string)                                                                  // | || [B.2] LHS_RST   ||
    }                                                                                                                // | || [B.2] LHS_UNME  ||
    return doc                                                                                                       // | || [B.2] LHS_RET   ||
}                                                                                                                    // | || [B.2] FN_LHSE   ||
// saveHookConversationDigest persists one conversation's latest bench SHA-256 digest externally.                    // | || [B.2] DOC_SHD   ||
func saveHookConversationDigest(stateDir, conversationID, digest string) {                                           // | || [B.2] FN_SHD    ||
    if stateDir == "" {                                                                                              // | || [B.2] SHD_EMP   ||
        return                                                                                                       // | || [B.2] SHD_ER    ||
    }                                                                                                                // | || [B.2] SHD_EE    ||
    if os.MkdirAll(stateDir, 0o755) != nil {                                                                         // | || [B.2] SHD_MK    ||
        return                                                                                                       // | || [B.2] SHD_MKR   ||
    }                                                                                                                // | || [B.2] SHD_MKE   ||
    doc := loadHookState(stateDir)                                                                                   // | || [B.2] SHD_LD    ||
    doc.Conversations[conversationKey(conversationID)] = digest                                                      // | || [B.2] SHD_SET   ||
    raw, err := json.Marshal(doc)                                                                                    // | || [B.2] SHD_MAR   ||
    if err != nil {                                                                                                  // | || [B.2] SHD_ERR   ||
        return                                                                                                       // | || [B.2] SHD_ERRR  ||
    }                                                                                                                // | || [B.2] SHD_ERRE  ||
    _ = os.WriteFile(filepath.Join(stateDir, "hook_state.json"), append(raw, '\n'), 0o644)                           // | || [B.2] SHD_WR    ||
}                                                                                                                    // | || [B.2] FN_SHDE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Hooks Protocol Selector | Z=0 PROTOCOL ]-------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Evaluates a hook event identifier cleanly onto Quad-State `HooksStatusCode`.                        | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Keeps lifecycle hook routing verified inside Block 4 `HooksTriadGate` & 16B Proof Sheets.           | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Blank yields `0:AWAIT`; unknown event yields `-1:ROLLBACK`; any 4 canonical events yield `+1`.      | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Hook Event Evaluator ([MIN/REQ]) ]------------------------------------------------------ | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: Event Name to T4 Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// HooksProtocolStatus maps a raw hook event name onto Quad-State HooksStatusCode cleanly.                           // | || [B.3] DOC_PS    ||
func HooksProtocolStatus(ev string) HooksStatusCode {                                                                // | || [B.3] FN_PS     ||
    norm := normalizeHookEvent(ev, "")                                                                               // | || [B.3] PS_NRM    ||
    if norm == "" {                                                                                                  // | || [B.3] PS_EMP    ||
        return HooksStatusAwait                                                                                      // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] PS_EE     ||
    switch norm {                                                                                                    // | || [B.3] PS_SW     ||
    case HookEventSessionStart, HookEventPreInvocation, HookEventPostTool, HookEventStop:                            // | || [B.3] PS_OKC    ||
        return HooksStatusProceed                                                                                  // ==| || [B.3] RET_OK    ||
    default:                                                                                                         // | || [B.3] PS_DEF    ||
        return HooksStatusRollback                                                                                   // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] PS_SWE    ||
}                                                                                                                    // | || [B.3] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Grounds sessions automatically, whispers only on true bench shifts & allows `0:AWAIT`. : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `RunHook`, SHA-256 `computeBenchState`, external cache persistence, and    : || [B.4] INTERMED  ||
// ||   :   `HooksProtocolStatus` cleanly inside Block 3 under `class=go_body.pkg` with strict fail-open exit 0.        : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-3 synchronous hook Y-Space isolating runtime state to    : || [B.4] ENGINE    ||
// ||   :   external XDG caches (`no_leak=true`, zero `func main()`, zero `func Test*()`).                              : || [B.4] ENGINE+   ||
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
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyHooksCalipers` pinning Rev 5, 4 event keys, 512 KB cap & T4 bounds.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `HooksBoundsProbe` & `PreflightHooks` testing fail-open & delta dedup.       | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `HooksTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.       | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/hooks_test.go`).     | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildHooksProofSheet` (16B POD, 1x eval, earned baton).          | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (blank event) | -1:ROLLBACK (unknown event) | NULL:HALT (caliper drift).     | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Parameter Calipers) | Z=0 CALIBERS ]--------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDHooks`, all 4 event keys, 512 KB cap, width ladder & T4 polarity pins.     | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Ensures hook stdin bounds and canonical event routes never drift silently across releases.          | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure zero-allocation predicate evaluated first inside `BuildHooksProofSheet`.                       | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Event Keys, Stdin Cap, Width Ladder & T4 Calipers ] - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifyHooksCalipers returns true iff all immutable Block 2 Layer-3 bounds remain consistent.                      // | || [A.1] DOC_CAL   ||
func VerifyHooksCalipers() bool {                                                                                    // | || [A.1] FN_CAL    ||
    return HooksInterfaceRev == 5 && ModuleIDHooks != "" &&                                                          // | || [A.1] REV_PIN   ||
        HookEventSessionStart != "" && HookEventPreInvocation != "" &&                                               // | || [A.1] EV1_PIN   ||
        HookEventPostTool != "" && HookEventStop != "" && maxHookStdinBytes > 0 &&                                   // | || [A.1] EV2_PIN   ||
        (HooksWordMinBits/2) == HooksTritMinLanes &&                                                                 // | || [A.1] LAD_MIN   ||
        (HooksTritMaxLanes*2) == HooksWordMaxBits &&                                                                 // | || [A.1] LAD_MAX   ||
        HooksFallbackMinCap > 0 && HooksFallbackMinCap <= HooksIdealCap &&                                           // | || [A.1] ENV_LO    ||
        HooksIdealCap <= HooksMaxCap && HooksBufferCap >= HooksFallbackMinCap &&                                     // | || [A.1] ENV_HI    ||
        HooksBufferCap <= HooksMaxCap &&                                                                             // | || [A.1] CORR_MAX  ||
        HooksErrOk == 0 && HooksErrFault != 0 && HooksErrTripwire != 0 &&                                            // | || [A.1] ERR_PIN   ||
        HooksStatusProceed == 1 && HooksStatusAwait == 0 &&                                                          // | || [A.1] T4_HI     ||
        HooksStatusRollback == -1 && HooksStatusHalt == -2                                                         // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Non-Destructive Cell Self-Audit) | Z=0 RUNTIME PROBE ]--------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `HooksBoundsProbe` and isolated tempdir 4-section `PreflightHooks()` self-audit.               | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Confirms SessionStart injection, PreInvocation dedup, [!DING]-only alarms & fail-open Stop allow.   | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Uses `os.MkdirTemp` with isolated `StateDir`; zero writes to live `.agents/` or user home.          | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Preflight Self-Audit ([MIN/REQ]) ]----------------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Nominal Inject, Corrupt Stdin Fail-Open & Delta Pulse Checks ] - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// HooksBoundsProbe verifies caller capacity lies inside [HooksFallbackMinCap ..= HooksMaxCap].                      // | || [A.2] DOC_BP    ||
func HooksBoundsProbe(capVal uint32) HooksStatusCode {                                                               // | || [A.2] FN_BP     ||
    if capVal < HooksFallbackMinCap || capVal > HooksMaxCap {                                                        // | || [A.2] BP_CHK    ||
        return HooksStatusRollback                                                                                   // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return HooksStatusProceed                                                                                        // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightHooks executes a 4-section pre-flight self-audit for substrate/hooks.                                    // | || [A.2] DOC_PH    ||
// @triggers tests/unit/substrate/hooks_test.go                                                                      // | || [A.2] DOC_PH2   ||
func PreflightHooks() CheckResult {                                                                                  // | || [A.2] FN_PH     ||
    const check = "hooks_preflight_4section"                                                                         // | || [A.2] PH_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-hooks-preflight-*")                                                      // | || [A.2] PH_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PH_TE     ||
        return CheckFail(SeverityFatal, ModuleIDHooks, check, err.Error())                                           // | || [A.2] PH_TF     ||
    }                                                                                                                // | || [A.2] PH_TEE    ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PH_DEF    ||
    agents := filepath.Join(tempDir, ".agents")                                                                      // | || [A.2] PH_AG     ||
    cacheDir := filepath.Join(tempDir, "cache")                                                                      // | || [A.2] PH_CD     ||
    writeF := func(p, body string) {                                                                                 // | || [A.2] PH_WF     ||
        _ = os.MkdirAll(filepath.Dir(p), 0o755)                                                                      // | || [A.2] PH_WFM    ||
        _ = os.WriteFile(p, []byte(body), 0o644)                                                                     // | || [A.2] PH_WFW    ||
    }                                                                                                                // | || [A.2] PH_WFE    ||
    writeF(filepath.Join(agents, "README.md"), "# BIOS\n")                                                           // | || [A.2] PH_W0     ||
    hJSON := `{"block_2_opening":{"active_platform":"linux","non_headless_guards":{` +                               // | || [A.2] PH_H1     ||
        `"desktop_ram_reserve_mb":3072,"usable_compute_vram_mb":1387},` +                                            // | || [A.2] PH_H2     ||
        `"active_host_summary":{"hostname":"sandbox","os":"Ubuntu 26.04.1 LTS","ram_mb":15160}}}`                    // | || [A.2] PH_H3     ||
    oJSON := `{"block_2_opening":{"active_operator_id":"seanje_lenox_wise",` +                                       // | || [A.2] PH_O1     ||
        `"registered_operator_count":1}}`                                                                            // | || [A.2] PH_O2     ||
    iJSON := `{"block_2_opening":{"identity":{"name":"Silas Oren","name_status":"sealed",` +                         // | || [A.2] PH_I1     ||
        `"family_role":"Joiner","version":"0.2.0-dev"}}}`                                                            // | || [A.2] PH_I2     ||
    writeF(filepath.Join(agents, "host", "hardware_calibration.json"), hJSON)                                        // | || [A.2] PH_W1     ||
    opPath := filepath.Join(agents, "identity", "profiles", "operator", "operator_database.json")                    // | || [A.2] PH_OP     ||
    writeF(opPath, oJSON)                                                                                            // | || [A.2] PH_W2     ||
    writeF(filepath.Join(agents, "identity", "profiles", "silas_oren", "profile.json"), iJSON)                       // | || [A.2] PH_W3     ||
    rDoc := NewReelDoc("preflight", ReelModeCompile, "B", []ReelScene{                                               // | || [A.2] PH_RD     ||
        {ID: "B", Title: "Scene B", Owner: OwnerDuo, State: ReelStatePopped},                                        // | || [A.2] PH_RS     ||
    }, []ReelBaton{{ID: "main", Actor: OwnerDuo, SceneID: "B", Direction: BatonHold}})                               // | || [A.2] PH_RB     ||
    _ = SaveReel(filepath.Join(agents, filepath.FromSlash(DefaultReelRelPath)), rDoc)                                // | || [A.2] PH_SR     ||
    sDoc := NewSignalLedgerDoc()                                                                                     // | || [A.2] PH_SD     ||
    sigPath := filepath.Join(agents, filepath.FromSlash(DefaultSignalsRelPath))                                      // | || [A.2] PH_SP     ||
    _ = SaveSignalLedger(sigPath, sDoc)                                                                              // | || [A.2] PH_SS     ||
    var ssOut bytes.Buffer                                                                                           // | || [A.2] PH_S1     ||
    ssOpts := HookOptions{                                                                                           // | || [A.2] PH_SSO    ||
        Event: HookEventSessionStart, AgentsDir: agents, StateDir: cacheDir,                                         // | || [A.2] PH_SS1    ||
        SkipLiveHost: true, SkipTail: true,                                                                          // | || [A.2] PH_SS2    ||
    }                                                                                                                // | || [A.2] PH_SSOE   ||
    code := RunHook(ssOpts, strings.NewReader(`{"conversationId":"conv-1"}`), &ssOut)                                // | || [A.2] PH_SSR    ||
    ssOK := code == ExitOK && strings.Contains(ssOut.String(), "injectSteps") &&                                     // | || [A.2] PH_SSC1   ||
        strings.Contains(ssOut.String(), "Silas Oren")                                                               // | || [A.2] PH_SSC2   ||
    if !ssOK {                                                                                                       // | || [A.2] PH_SSIF   ||
        msg := fmt.Sprintf("Sec 1 session-start failed: code=%d out=%s", code, ssOut.String())                       // | || [A.2] PH_SSM    ||
        return CheckFail(SeverityCritical, ModuleIDHooks, check, msg)                                                // | || [A.2] PH_SSF    ||
    }                                                                                                                // | || [A.2] PH_SSIFE  ||
    var pre1 bytes.Buffer                                                                                            // | || [A.2] PH_P1     ||
    preOpts := HookOptions{Event: HookEventPreInvocation, AgentsDir: agents, StateDir: cacheDir}                     // | || [A.2] PH_P1O    ||
    _ = RunHook(preOpts, strings.NewReader(`{"conversationId":"conv-1"}`), &pre1)                                    // | || [A.2] PH_P1R    ||
    if strings.TrimSpace(pre1.String()) != "{}" {                                                                    // | || [A.2] PH_P1C    ||
        msg := fmt.Sprintf("Sec 1 expected {} on unchanged bench, got %s", pre1.String())                            // | || [A.2] PH_P1M    ||
        return CheckFail(SeverityCritical, ModuleIDHooks, check, msg)                                                // | || [A.2] PH_P1F    ||
    }                                                                                                                // | || [A.2] PH_P1CE   ||
    var badOut bytes.Buffer                                                                                          // | || [A.2] PH_S2     ||
    stopOpts := HookOptions{Event: HookEventStop, StateDir: cacheDir}                                                // | || [A.2] PH_STO    ||
    c := RunHook(stopOpts, strings.NewReader("{bad-json"), &badOut)                                                  // | || [A.2] PH_STR    ||
    if c != ExitOK || !strings.Contains(badOut.String(), `"decision":"allow"`) {                                     // | || [A.2] PH_STC    ||
        msg := fmt.Sprintf("Sec 2 fail-open stop mismatch: code=%d out=%s", c, badOut.String())                      // | || [A.2] PH_STM    ||
        return CheckFail(SeverityCritical, ModuleIDHooks, check, msg)                                                // | || [A.2] PH_STF    ||
    }                                                                                                                // | || [A.2] PH_STCE   ||
    var post1 bytes.Buffer                                                                                           // | || [A.2] PH_S3     ||
    ptOpts := HookOptions{Event: HookEventPostTool, AgentsDir: agents, StateDir: cacheDir}                           // | || [A.2] PH_PTO    ||
    e1 := `{"conversationId":"conv-1","error":"exit status 1"}`                                                      // | || [A.2] PH_E1     ||
    _ = RunHook(ptOpts, strings.NewReader(e1), &post1)                                                               // | || [A.2] PH_PTR1   ||
    if cnt, _ := HasOpenDingsForScene(sigPath, "B"); cnt != 0 {                                                      // | || [A.2] PH_PTC1   ||
        msg := fmt.Sprintf("Sec 3 routine exit-1 created false DING count=%d", cnt)                                  // | || [A.2] PH_PTM1   ||
        return CheckFail(SeverityCritical, ModuleIDHooks, check, msg)                                                // | || [A.2] PH_PTF1   ||
    }                                                                                                                // | || [A.2] PH_PTC1E  ||
    var post2 bytes.Buffer                                                                                           // | || [A.2] PH_PT2    ||
    e2 := `{"conversationId":"conv-1","error":"[!DING] Hard tripwire block"}`                                        // | || [A.2] PH_E2     ||
    _ = RunHook(ptOpts, strings.NewReader(e2), &post2)                                                               // | || [A.2] PH_PTR2   ||
    if cnt, _ := HasOpenDingsForScene(sigPath, "B"); cnt != 1 {                                                      // | || [A.2] PH_PTC2   ||
        msg := fmt.Sprintf("Sec 3 expected 1 auto-logged [!DING], got %d", cnt)                                      // | || [A.2] PH_PTM2   ||
        return CheckFail(SeverityCritical, ModuleIDHooks, check, msg)                                                // | || [A.2] PH_PTF2   ||
    }                                                                                                                // | || [A.2] PH_PTC2E  ||
    var pre2 bytes.Buffer                                                                                            // | || [A.2] PH_S4     ||
    _ = RunHook(preOpts, strings.NewReader(`{"conversationId":"conv-1"}`), &pre2)                                    // | || [A.2] PH_P2R    ||
    p2OK := strings.Contains(pre2.String(), "CPI-SI Substrate Delta") &&                                             // | || [A.2] PH_P2C1   ||
        strings.Contains(pre2.String(), "open_dings=1")                                                              // | || [A.2] PH_P2C2   ||
    if !p2OK {                                                                                                       // | || [A.2] PH_P2IF   ||
        msg := fmt.Sprintf("Sec 4 expected delta pulse after DING, got %s", pre2.String())                           // | || [A.2] PH_P2M    ||
        return CheckFail(SeverityCritical, ModuleIDHooks, check, msg)                                                // | || [A.2] PH_P2F    ||
    }                                                                                                                // | || [A.2] PH_P2IFE  ||
    return CheckPass(ModuleIDHooks, check,                                                                           // | || [A.2] PH_OK1    ||
        "Fail-open SessionStart, PreInvocation, PostToolUse & Stop hooks passed all 4 micro gates.")               // ==| || [A.2] PH_OK2    ||
}                                                                                                                    // | || [A.2] FN_PHE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `HooksTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.         | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`HooksStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.       | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyHooksCalipers`, `PreflightHooks` & `HooksProtocolStatus` cleanly.                   | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// HooksTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                            // | || [A.3] DOC_TG    ||
func HooksTriadGate(ev string) HooksStatusCode {                                                                     // | || [A.3] FN_TG     ||
    if !VerifyHooksCalipers() || !PreflightHooks().IsPass() {                                                        // | || [A.3] TG_WIRE   ||
        return HooksStatusHalt                                                                                       // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return HooksProtocolStatus(ev)                                                                                 // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_events@R20 | A.2=preflight_hooks@R10 | A.3=hooks_triad_gate@R15 | A.4=hooks_test@R5          | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-3 lifecycle hooks cleanly to `tests/unit/substrate/hooks_test.go` under `-race`.        | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `hooks_test.go` Command & Scope ] - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestHooks`     | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildHooksFlightCard + IsHooksReady)     | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `HooksProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.       | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildHooksProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.   | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildHooksProofSheet synthesizes a 16-byte HooksProofSheet once (1x) across Sec 1..Sec 4.                         // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= HooksStatusAwait (0).                 // | || [A.5] DOC_PS2   ||
func BuildHooksProofSheet(ev string) HooksProofSheet {                                                               // | || [A.5] FN_PS     ||
    s1 := int8(HooksStatusRollback)                                                                                  // | || [A.5] PS_S1A    ||
    if VerifyHooksCalipers() {                                                                                       // | || [A.5] PS_S1B    ||
        s1 = int8(HooksStatusProceed)                                                                                // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(HooksStatusRollback)                                                                                  // | || [A.5] PS_S2A    ||
    if PreflightHooks().IsPass() {                                                                                   // | || [A.5] PS_S2B    ||
        s2 = int8(HooksStatusProceed)                                                                                // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(HooksProtocolStatus(ev))                                                                              // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(HooksStatusHalt)                                                                                   // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(HooksStatusAwait) {                                                                                // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(HooksStatusRollback)                                                                            // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(HooksStatusProceed)                                                                          // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(HooksStatusHalt) {                                                                          // | || [A.5] PS_VLD    ||
        validity = int8(HooksStatusHalt)                                                                             // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(HooksStatusRollback)                                                                           // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(HooksStatusProceed)                                                                         // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(HooksStatusAwait) {                                                              // | || [A.5] PS_SDD    ||
        soundness = int8(HooksStatusAwait)                                                                           // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := HooksErrFault                                                                                             // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(HooksStatusAwait) {                                                                     // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = HooksErrOk                                                                                             // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(HooksStatusHalt) {                                                                          // | || [A.5] PS_HLT    ||
        esc = HooksErrTripwire                                                                                       // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return HooksProofSheet{                                                                                          // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms automatic lifecycle hooks stay silent on noise and never block a session.     : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, tempdir `PreflightHooks`, `HooksTriadGate`, `DAR_MAP`, and 16B   : || [A.6] INTERMED  ||
// ||   :   `BuildHooksProofSheet` cleanly under `class=go_audit.pkg` (`archetype=go_pkg_qa`).                          : || [A.6] INTERMED+ ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildHooksFlightCard`, `ExecuteHooksProcedure`, `IsHooksReady`. | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `HooksModuleID`, `HooksSealed` & Block 4 A.5 proof ref.          | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitHooks`, `CommitHooks` & `@closing_contract`.           | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildHooksProofSheet` once (1x), stamps `HooksFlightCard` & exposes readiness probes. | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no hook event commits until Block 4 clears `>= HooksStatusAwait`.        | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildHooksFlightCard`, `ExecuteHooksProcedure`, `IsHooksReady` & `HooksStatusLabel`.               | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildHooksFlightCard populates a HooksFlightCard once (1x) from Block 4 A.5 BuildHooksProofSheet.                 // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running PreflightHooks.                        // | || [C.1] DOC_FC2   ||
func BuildHooksFlightCard(ev string) HooksFlightCard {                                                               // | || [C.1] FN_FC     ||
    ps := BuildHooksProofSheet(ev)                                                                                   // | || [C.1] FC_GATE   ||
    card := HooksFlightCard{                                                                                         // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteHooksProcedure gates hook event routing once (1x) via Block 4 A.5 Proof Sheet.                             // | || [C.1] DOC_EX    ||
// Returns normalized event string on earned baton or ErrHooksPrecondition [E-SUB-0701..0702].                       // | || [C.1] DOC_EX2   ||
func ExecuteHooksProcedure(ev string) (string, error) {                                                              // | || [C.1] FN_EX     ||
    ps := BuildHooksProofSheet(ev)                                                                                   // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return "", ErrHooksPrecondition                                                                              // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    return normalizeHookEvent(ev, ""), nil                                                                           // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsHooksReady reports whether substrate/hooks passes its 4-gate Proof Sheet (1x).                                  // | || [C.1] DOC_RDY   ||
func IsHooksReady() bool {                                                                                           // | || [C.1] FN_RDY    ||
    return BuildHooksProofSheet("").EarnedBaton != 0                                                                 // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// HooksStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                            // | || [C.1] DOC_STS   ||
func HooksStatusLabel() string {                                                                                     // | || [C.1] FN_STS    ||
    if IsHooksReady() {                                                                                              // | || [C.1] STS_CHK   ||
        return "READY"                                                                                               // | || [C.1] STS_OK    ||
    }                                                                                                                // | || [C.1] STS_END   ||
    return "UNAVAILABLE"                                                                                             // | || [C.1] STS_BAD   ||
}                                                                                                                    // | || [C.1] FN_STSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.1] END       ||
// || +---[ C.2: [PROJECT] Safe-Stop 4 Exits & Double/Triple-Rail Diagnostics | Z=0 PROJECT ]---------------------------+ || [C.2] PROJECT   ||
// || | DOC: WHAT - Projects Block 4 proof onto 4 safe-stop T4 positions and Macro CPI- <-> Micro -SI diagnostics.      | || [C.2] DOC_WHAT  ||
// || | DOC: WHY  - Safe stopping comes first so callers observe exact exit states without blocking Antigravity turns.  | || [C.2] DOC_WHY   ||
// || | DOC: HOW  - Non-`+1:PROCEED` outcomes reverse-walk `Closing <-- Audit <-- Body` back to Block 2/1 ruler.        | || [C.2] DOC_HOW   ||
// || | ---[ C.2.1: Safe-Stop-First 4 Exit Positions & Double-Rail Walk ([MIN/REQ]) ]---------------------------------- | || [C.2.1] POS_HDR ||
// || | - - [ Group C.2.1.a: Quad-State Exits & Reverse-Walk Rails ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.2.1.a   ||
// || | - proceed  : +1:PROCEED   ( Verified fail-open hooks: SessionStart, PreInvocation, PostToolUse & Stop clear )   | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Blank event standby holds calmly at rest emitting `{}` / `allow` )                  | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Unrecognized hook event caught cleanly without failing Antigravity host )           | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken hook caliper or tempdir preflight failure locks Layer-3 closed )             | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectHooksRailLabel projects a HooksFlightCard onto its Double-Rail posture label string.                       // | || [C.2] DOC_PRL   ||
// Maps MacroCPI <= 0 or MicroSI <= -2 -> "TRIP:HALT" [E-SUB-0702], -1 -> "THROW:ROLLBACK" [0701].                   // | || [C.2] DOC_PRL2  ||
func ProjectHooksRailLabel(card HooksFlightCard) string {                                                            // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(HooksStatusHalt) {                                                 // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(HooksStatusRollback) {                                                                   // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(HooksStatusAwait) {                                                                      // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectHooksTryte5 projects a HooksFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                  // | || [C.2] DOC_PT5   ||
func ProjectHooksTryte5(card HooksFlightCard) uint8 {                                                                // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(HooksStatusHalt) {                                                 // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(HooksStatusRollback) {                                                                   // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(HooksStatusAwait) {                                                                      // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `HooksModuleID` matching Block 1 `@id` and `HooksSealed` earned joint baton constant.     | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// HooksModuleID publishes the dot-separated module identity matching Block 1 @id.                                   // | || [C.3] DOC_ID    ||
const HooksModuleID string = "cog.agent.tools.cpi_si_cli.hooks"                                                      // | || [C.3] SEAL_ID   ||
// HooksSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                             // | || [C.3] DOC_SLD   ||
const HooksSealed uint32 = 1                                                                                       // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitHooks` / `CommitHooks` and declares `@closing_contract`.          | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures hook actions commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.           | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitHooks` checks POD pins in O(1); `CommitHooks` returns `(HooksFlightCard, error)`.         | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitHooks returns true strictly when card satisfies Commit Law invariants cleanly.                           // | || [C.4] DOC_CAN   ||
// Requires HooksSealed == 1, BatonMask != 0, DarCode == 0, MacroCPI > 0 & MicroSI >= 0.                             // | || [C.4] DOC_CAN2  ||
func CanCommitHooks(card HooksFlightCard) bool {                                                                     // | || [C.4] FN_CAN    ||
    return HooksSealed == 1 && HooksModuleID != "" &&                                                                // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(HooksStatusAwait) && card.Reserved == 0                          // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitHooks verifies CanCommitHooks before returning the verified HooksFlightCard cleanly.                        // | || [C.4] DOC_CMT   ||
// Returns ErrHooksPrecondition [E-SUB-0701..0702] whenever Commit Law refuses downstream commit.                    // | || [C.4] DOC_CMT2  ||
func CommitHooks(card HooksFlightCard) (HooksFlightCard, error) {                                                    // | || [C.4] FN_CMT    ||
    if !CanCommitHooks(card) {                                                                                       // | || [C.4] CMT_CHK   ||
        return HooksFlightCard{}, ErrHooksPrecondition                                                               // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms automatic lifecycle hooks stay fast, deduplicated, and fail-open.             : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsHooksReady()`,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-3 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `HooksModuleID`, `HooksSealed`, `HooksFlightCard` & derived ALGO-02 V2 3rd key cleanly.                     : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; HooksFlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Blank event standby holds calmly at rest under fail-open semantics.        : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches unknown hook events.       : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken hook caliper or failed PreflightHooks locks Layer-3 closed.         : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Psalms 139:20 (open:WEB) [C66.225[++0--]]                                                : || [C.5] THIRD_REF ||
// ||   :   "For they speak against you wickedly. Your enemies take your name in vain."                                 : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
