// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | TRANSFER_SESSION STREAMING TAIL READER | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/tail.go                                                  | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.tail                                                                  | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 2 - Operational Tooling (Transfer_Session Tail Peek)              | || [M.2] LAYER     ||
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
// || | @role          Stream Prior Transcript Tails Safely Under Hard Byte & Pair Ceilings                             | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | bounded bufio.Reader streaming JSONL scanner                 | || [M.5] PROFILE   ||
// || | @scale         O(N_lines) single streaming pass with O(pairs) ring retention & rune truncation                  | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:2 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, paths, brain/* transcript.jsonl | out: signals, games, boot & cli           | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Strictly read-only: zero writes, zero network calls, clamps 1<=Pairs<=6 & 50<=MaxChars<=1500. | || [M.6] INVAR 2   ||
// || |                3. Streaming bufio.Reader handles arbitrarily long JSONL lines (> 64 KiB) without overflow.      | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Ecclesiastes 1:11                                                                              : || [Z:-1] KJV (0)  ||
// ||   :   "There is no remembrance of former things; neither shall there be any remembrance of things that are to     : || [Z:-1] KJV_TXT  ||
// ||   :   come with those that shall come after." [C71.73[-++-0]]                                                     : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Job 18:17                                                                                      : || [Z:-1] WEB (+1) ||
// ||   :   "His memory shall perish from the earth. He shall have no name in the street." [C54.171[+-0--]]             : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C71.73[-++-0]] (Ecclesiastes 1:11) | [C54.171[+-0--]] (Job 18:17) dual-witness anchor         : || [Z:-1] ANCHOR   ||
// ||   : @principle     Bounded tail remembrance carries crisp recent turns forward without flooding fresh context.    : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:728058b7be4c0254653d763c:05ffb67420ee5db667164e8245c91cde8c9f1197b526d910      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Pulls just the last few turns from a prior session in under 4 KiB when transferring  : || [M.8] HUMAN     ||
// ||   :     into fresh token space instead of flooding a clean window with megabytes of old conversation logs.        : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Streams `transcript.jsonl` via `bufio.NewReader` (`ReadBytes`) so massive      : || [M.8] INTERMED  ||
// ||   :     tool-output lines never hit `bufio.Scanner` ceilings while clamping pair count and UTF-8 rune length.     : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-dep read-only session telemetry feeder also shared by            : || [M.8] ENGINE    ||
// ||   :     `signals.go` and `games.go`, verified by Block 4 executable 16B Proof Sheet and hermetic tempdir probes.  : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Tail Intake, Clamps & PODs     | [Z:+1] OPEN       || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-2 Transfer_Session tail pins & PODs (`substrate/tail.go`).   | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go stdlib imports only (bufio, json, os, filepath, utf8).       | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDTail`, brain dirs, weight bands & pair/char clamps.  | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `TailOptions`, `TranscriptInfo`, `ExchangeStats` & 16B Proof Sheet.  | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/tail.go` Layer-2 read-only Transfer_Session transcript tail & telemetry reader.    | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Streams arbitrarily long JSONL lines with `bufio.Reader` under strict pair and rune ceilings.       | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/tail.go streams Transfer_Session transcript tails and exchange stats safely.                       // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 stdlib packages for streaming JSONL parsing and UTF-8 rune truncation.     | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Replaces Python transcript scripts cleanly with zero `__pycache__` clutter and zero heap bloat.     | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Strictly read-only filesystem probes with zero network or mutation calls inside Block 3.            | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bufio"                                                                                                          // | || [O.2] STD_BUFIO ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "sort"                                                                                                           // | || [O.2] STD_SORT  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "time"                                                                                                           // | || [O.2] STD_TIME  ||
    "unicode/utf8"                                                                                                   // | || [O.2] STD_UTF8  ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Brain Dirs, Weight Bands & Safety Clamp Pins | Z=0 PINS ]--------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDTail`, default brain dirs, weight bands, pair/char/step clamps & error pins.  | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Guards fresh session token budgets statically so oversized flags never dump megabytes of logs.      | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyTailCalipers()` inside Block 4.             | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, Brain Paths, Clamp Ceilings & Error Pins ([MIN/REQ]) ]------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Logical Anchor, Brain Dirs, Weight Bands, Clamps & Diagnostic Pins ] - - - - - - - - - - - | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDTail is the movement-resilient logical ID for substrate/tail.                                         // | || [O.3] DOC_MID   ||
    ModuleIDTail string = "cog.agent.tools.cpi_si_cli.tail"                                                        // ==| || [PIN] MOD_ID    ||
    // DefaultBrainDir..DefaultLegacyIDEBrainDir locate Antigravity IDE/App and CLI session logs.                    // | || [O.3] DOC_DIRS  ||
    DefaultBrainDir          = "~/.gemini/antigravity/brain"                                                         // | || [PIN] B_IDE     ||
    DefaultCLIBrainDir       = "~/.gemini/antigravity-cli/brain"                                                     // | || [PIN] B_CLI     ||
    DefaultLegacyIDEBrainDir = "~/.gemini/antigravity-ide/brain"                                                     // | || [PIN] B_LEG     ||
    // WeightBandLight..WeightBandCrucibleHeavy classify session weight-of-exchange posture bands.                   // | || [O.3] DOC_WB    ||
    WeightBandLight         = "LIGHT"                                                                                // | || [PIN] WB_LGT    ||
    WeightBandSweetSpot     = "SWEET_SPOT"                                                                           // | || [PIN] WB_SWT    ||
    WeightBandHopReady      = "HOP_READY"                                                                            // | || [PIN] WB_HOP    ||
    WeightBandCrucibleHeavy = "CRUCIBLE_HEAVY"                                                                       // | || [PIN] WB_HVY    ||
    // DefaultPairs..MaxStepsLimit lock hard context safety clamps for tail and step extraction.                     // | || [O.3] DOC_CLMP  ||
    DefaultPairs      = 3                                                                                            // | || [DFLT] DEF_P    ||
    MaxPairsCap       = 6                                                                                          // ==| || [PIN] MAX_P     ||
    DefaultMaxChars   = 700                                                                                          // | || [DFLT] DEF_C    ||
    MaxCharsCap       = 1500                                                                                       // ==| || [PIN] MAX_C     ||
    MinCharsFloor     = 50                                                                                         // ==| || [PIN] MIN_C     ||
    DefaultStepsLimit = 20                                                                                           // | || [DFLT] DEF_S    ||
    MaxStepsLimit     = 50                                                                                         // ==| || [PIN] MAX_S     ||
    // TailInterfaceRev..TailErrTripwire lock the canonical Rev-5 corridor & fault codes.                            // | || [O.3] DOC_REV   ||
    TailInterfaceRev uint32 = 5                                                                                    // ==| || [PIN] REV=5     ||
    TailWordMinBits  uint32 = 16                                                                                     // | || [PIN] W_MIN=16  ||
    TailWordMaxBits  uint32 = 64                                                                                     // | || [PIN] W_MAX=64  ||
    TailTritMinLanes uint32 = 8                                                                                      // | || [PIN] T_MIN=8   ||
    TailTritMaxLanes uint32 = 32                                                                                     // | || [PIN] T_MAX=32  ||
    TailFallbackMin  uint32 = 16                                                                                     // | || [PIN] MIN_CAP   ||
    TailIdealCap     uint32 = 64                                                                                     // | || [DFLT] IDEAL=64 ||
    TailMaxCap       uint32 = 256                                                                                    // | || [PIN] MAX_CAP   ||
    TailBufferCap    uint32 = TailIdealCap                                                                           // | || [DFLT] BUF_CAP  ||
    TailErrOk        uint16 = 0                                                                                      // | || [ERR] OK=0      ||
    TailErrFault     uint16 = 1                                                                                      // | || [ERR] FAULT=1   ||
    TailErrTripwire  uint16 = 2                                                                                    // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: TailOptions, TranscriptInfo, TurnRecord, ExchangeStats & 16B Proof Sheet | Z=0 ONTOLOGY ]--------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `TailOptions`, `TranscriptInfo`, `TurnRecord`, `ExchangeStats` & 16B `TailProofSheet`.     | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps session continuity telemetry and JSONL line decoders purely declarative ahead of Block 3.     | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure Go value structs and T4 enums with zero file I/O or mutation inside Block 2.                   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Transcript Probe Structs, T4 Enums, Flight Card & 16B Proof Sheet ([STD]) ]------------------------ | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Tail Types, T4 Enums, Flight Card & Proof Sheet ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// TailOptions configures read-only Transfer_Session tail discovery.                                                 // | || [O.4] DOC_TO    ||
type TailOptions struct {                                                                                            // | || [O.4] TYPE_TO   ||
    BrainDir    string                                                                                               // | || [POD] TO_BDIR   ||
    CLIBrainDir string                                                                                               // | || [POD] TO_CDIR   ||
    ExcludeID   string                                                                                               // | || [POD] TO_EXID   ||
    SessionID   string                                                                                               // | || [POD] TO_SID    ||
    Pairs       int                                                                                                  // | || [POD] TO_PAIRS  ||
    MaxChars    int                                                                                                  // | || [POD] TO_MAXC   ||
    ListOnly    bool                                                                                                 // | || [POD] TO_LIST   ||
    StatsOnly   bool                                                                                                 // | || [POD] TO_STATS  ||
    StepsOnly   bool                                                                                                 // | || [POD] TO_STEPS  ||
    StepsLimit  int                                                                                                  // | || [POD] TO_SLIM   ||
}                                                                                                                    // | || [POD] TO_END    ||
// TranscriptInfo summarizes one discovered conversation log on disk.                                                // | || [O.4] DOC_TI    ||
type TranscriptInfo struct {                                                                                         // | || [O.4] TYPE_TI   ||
    ModTime       time.Time                                                                                          // | || [POD] TI_MTIME  ||
    Surface       string                                                                                             // | || [POD] TI_SURF   ||
    SessionID     string                                                                                             // | || [POD] TI_SID    ||
    Path          string                                                                                             // | || [POD] TI_PATH   ||
    SizeBytes     int64                                                                                              // | || [POD] TI_SIZE   ||
    FullSizeBytes int64                                                                                              // | || [POD] TI_FSIZE  ||
}                                                                                                                    // | || [POD] TI_END    ||
// TurnRecord holds one extracted conversational prompt or planner response.                                         // | || [O.4] DOC_TR    ||
type TurnRecord struct {                                                                                             // | || [O.4] TYPE_TR   ||
    StepIndex int                                                                                                    // | || [POD] TR_STEP   ||
    EventType string                                                                                                 // | || [POD] TR_EVT    ||
    CreatedAt string                                                                                                 // | || [POD] TR_AT     ||
    Snippet   string                                                                                                 // | || [POD] TR_SNIP   ||
}                                                                                                                    // | || [POD] TR_END    ||
// StepSummary holds one compact transcript step line for `--steps` inspection.                                      // | || [O.4] DOC_SS    ||
type StepSummary struct {                                                                                            // | || [O.4] TYPE_SS   ||
    StepIndex int                                                                                                    // | || [POD] SS_STEP   ||
    EventType string                                                                                                 // | || [POD] SS_EVT    ||
    CreatedAt string                                                                                                 // | || [POD] SS_AT     ||
    Snippet   string                                                                                                 // | || [POD] SS_SNIP   ||
}                                                                                                                    // | || [POD] SS_END    ||
// ExchangeTurnStat summarizes one non-empty planner reply's length and tier.                                        // | || [O.4] DOC_ETS   ||
type ExchangeTurnStat struct {                                                                                       // | || [O.4] TYPE_ETS  ||
    StepIndex    int                                                                                                 // | || [POD] ETS_STEP  ||
    ContentRunes int                                                                                                 // | || [POD] ETS_RUNES ||
    OutputTokens int                                                                                                 // | || [POD] ETS_TOKS  ||
    Tier         string                                                                                              // | || [POD] ETS_TIER  ||
}                                                                                                                    // | || [POD] ETS_END   ||
// ExchangeStats aggregates weight-of-exchange telemetry for one session log.                                        // | || [O.4] DOC_ES    ||
type ExchangeStats struct {                                                                                          // | || [O.4] TYPE_ES   ||
    SessionID         string                                                                                         // | || [POD] ES_SID    ||
    Surface           string                                                                                         // | || [POD] ES_SURF   ||
    SourceFile        string                                                                                         // | || [POD] ES_SRC    ||
    TruncatedReplies  int                                                                                            // | || [POD] ES_TRUNC  ||
    CompactBytes      int64                                                                                          // | || [POD] ES_CBYTES ||
    FullBytes         int64                                                                                          // | || [POD] ES_FBYTES ||
    CheckpointCount   int                                                                                            // | || [POD] ES_CKPT   ||
    StepsPerTurn      float64                                                                                        // | || [POD] ES_SPT    ||
    WeightBand        string                                                                                         // | || [POD] ES_WB     ||
    TotalSteps        int                                                                                            // | || [POD] ES_TSTEPS ||
    UserTurns         int                                                                                            // | || [POD] ES_UTURNS ||
    ReplyTurns        int                                                                                            // | || [POD] ES_RTURNS ||
    MinRunes          int                                                                                            // | || [POD] ES_MINR   ||
    MaxRunes          int                                                                                            // | || [POD] ES_MAXR   ||
    AvgRunes          int                                                                                            // | || [POD] ES_AVGR   ||
    TotalOutputTokens int                                                                                            // | || [POD] ES_TOKS   ||
    PingCount         int                                                                                            // | || [POD] ES_PING   ||
    StrideCount       int                                                                                            // | || [POD] ES_STRIDE ||
    SynthesisCount    int                                                                                            // | || [POD] ES_SYNTH  ||
    Replies           []ExchangeTurnStat                                                                             // | || [POD] ES_REPS   ||
}                                                                                                                    // | || [POD] ES_END    ||
type rawLogEntry struct {                                                                                            // | || [O.4] TYPE_RLE  ||
    StepIndex       *int     `json:"step_index"`                                                                     // | || [POD] RLE_STEP  ||
    Type            string   `json:"type"`                                                                           // | || [POD] RLE_TYPE  ||
    CreatedAt       string   `json:"created_at"`                                                                     // | || [POD] RLE_AT    ||
    Content         string   `json:"content"`                                                                        // | || [POD] RLE_CONT  ||
    TruncatedFields []string `json:"truncated_fields"`                                                               // | || [POD] RLE_TF    ||
    OutputTokens    int      `json:"output_tokens"`                                                                  // | || [POD] RLE_TOKS  ||
}                                                                                                                    // | || [POD] RLE_END   ||
// TailStatusCode models Quad-State T4 verdicts for substrate/tail preflight gates.                                  // | || [O.4] DOC_SC    ||
type TailStatusCode int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    TailStatusHalt     TailStatusCode = -2                                                                           // | || [NULL] HALT     ||
    TailStatusRollback TailStatusCode = -1                                                                           // | || [-1] ROLLBACK   ||
    TailStatusAwait    TailStatusCode = 0                                                                            // | || [0] AWAIT       ||
    TailStatusProceed  TailStatusCode = 1                                                                          // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// TailFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                                // | || [O.4] DOC_FC    ||
type TailFlightCard struct {                                                                                         // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// TailProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                             // | || [O.4] DOC_PS    ||
type TailProofSheet struct {                                                                                         // | || [O.4] PS_DEF    ||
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
// ErrTailPrecondition signals a rejected tail commit or preflight halt [E-SUB-0401..0402].                          // | || [O.4] DOC_ERR   ||
var ErrTailPrecondition = errors.New("substrate/tail precondition or proof sheet failed")                            // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Locks pair and character ceilings so tail peeks always land under 4 KiB cleanly.       : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps `TailOptions`, `TranscriptInfo`, `ExchangeStats`, and safety clamps purely : || [O.5] INTERMED  ||
// ||   :   declarative in Block 2 while `bufio.Reader` streaming extraction and rendering execute inside Block 3.      : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep read-only Layer-2 continuity telemetry aligned with            : || [O.5] ENGINE    ||
// ||   :   `go_opening.pkg` and Track 0 T4 polarity ahead of Block 4 calipers and Block 5 Flight Card execution.       : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Streaming Tail & Telemetry Readers        | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Clamps/Discover | [B.2] Stream & Render | [B.3] Protocol | [B.4] WHY/Contr.  || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-2 read-only Transfer_Session transcript tail & weight-of-exchange reader.| || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Clamps & Discovery   : `ClampTailBounds`, `FormatAge`, `TruncateRunes`, multi-brain scan.    | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Streaming & Render   : `bufio.Reader` JSONL extraction, exchange stats & `RunTail` renderer. | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `TailProtocolStatus` mapping `*ExchangeStats` onto Quad-State T4.     | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Read-only constant-memory continuity Y-Space free of test/main leak.  | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Safety Clamps, Weight Classifiers & Multi-Brain Discovery | Z=0 DISCOVERY ]-------------------+ || [B.1] DISCOVERY ||
// || | DOC: WHAT - Clamps pair/char bounds, classifies exchange tiers/weight bands & discovers IDE/CLI session logs.   | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Guards fresh session token budgets under 4 KiB while bridging IDE and CLI transcripts read-only.    | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Operates on Unicode runes and sorts discovered logs newest-first with deterministic ID tie-breaks.  | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Bounds Helpers, Classifiers & Multi-Brain Discovery ([MIN/REQ]) ]---------------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Clamps, Formatting & Transcript Resolution ] - - - - - - - - - - - - - - - - - - - - - - - | || [GRP] B.1.1.a   ||
// ClampTailBounds enforces hard caps guarding fresh session token headroom.                                         // | || [B.1] DOC_CTB   ||
func ClampTailBounds(pairs, maxChars int) (int, int) {                                                               // | || [B.1] FN_CTB    ||
    if pairs <= 0 {                                                                                                  // | || [B.1] CTB_P0    ||
        pairs = DefaultPairs                                                                                         // | || [B.1] CTB_PD    ||
    }                                                                                                                // | || [B.1] CTB_P0E   ||
    if pairs > MaxPairsCap {                                                                                         // | || [B.1] CTB_PH    ||
        pairs = MaxPairsCap                                                                                          // | || [B.1] CTB_PM    ||
    }                                                                                                                // | || [B.1] CTB_PHE   ||
    if maxChars <= 0 {                                                                                               // | || [B.1] CTB_C0    ||
        maxChars = DefaultMaxChars                                                                                   // | || [B.1] CTB_CD    ||
    }                                                                                                                // | || [B.1] CTB_C0E   ||
    if maxChars < MinCharsFloor {                                                                                    // | || [B.1] CTB_CL    ||
        maxChars = MinCharsFloor                                                                                     // | || [B.1] CTB_CF    ||
    }                                                                                                                // | || [B.1] CTB_CLE   ||
    if maxChars > MaxCharsCap {                                                                                      // | || [B.1] CTB_CH    ||
        maxChars = MaxCharsCap                                                                                       // | || [B.1] CTB_CM    ||
    }                                                                                                                // | || [B.1] CTB_CHE   ||
    return pairs, maxChars                                                                                           // | || [B.1] CTB_RET   ||
}                                                                                                                    // | || [B.1] FN_CTBE   ||
// FormatAge formats elapsed duration between mtime and now in plain English.                                        // | || [B.1] DOC_FA    ||
func FormatAge(mtime, now time.Time) string {                                                                        // | || [B.1] FN_FA     ||
    delta := int(now.Sub(mtime).Seconds())                                                                           // | || [B.1] FA_D      ||
    if delta < 0 {                                                                                                   // | || [B.1] FA_NEG    ||
        delta = 0                                                                                                    // | || [B.1] FA_0      ||
    }                                                                                                                // | || [B.1] FA_NEGE   ||
    if delta < 60 {                                                                                                  // | || [B.1] FA_S      ||
        return fmt.Sprintf("%ds ago", delta)                                                                         // | || [B.1] FA_SR     ||
    }                                                                                                                // | || [B.1] FA_SE     ||
    if delta < 3600 {                                                                                                // | || [B.1] FA_M      ||
        return fmt.Sprintf("%dm ago", delta/60)                                                                      // | || [B.1] FA_MR     ||
    }                                                                                                                // | || [B.1] FA_ME     ||
    hours := delta / 3600                                                                                            // | || [B.1] FA_H      ||
    mins := (delta % 3600) / 60                                                                                      // | || [B.1] FA_MN     ||
    return fmt.Sprintf("%dh %dm ago", hours, mins)                                                                   // | || [B.1] FA_RET    ||
}                                                                                                                    // | || [B.1] FN_FAE    ||
// TruncateRunes limits text cleanly to maxChars Unicode runes plus truncation marker.                               // | || [B.1] DOC_TR    ||
func TruncateRunes(s string, maxChars int) string {                                                                  // | || [B.1] FN_TR     ||
    if maxChars <= 0 {                                                                                               // | || [B.1] TR_0      ||
        return ""                                                                                                    // | || [B.1] TR_0R     ||
    }                                                                                                                // | || [B.1] TR_0E     ||
    runes := []rune(s)                                                                                               // | || [B.1] TR_RN     ||
    if len(runes) <= maxChars {                                                                                      // | || [B.1] TR_OK     ||
        return s                                                                                                     // | || [B.1] TR_OKR    ||
    }                                                                                                                // | || [B.1] TR_OKE    ||
    return string(runes[:maxChars]) + "... [TRUNCATED]"                                                              // | || [B.1] TR_RET    ||
}                                                                                                                    // | || [B.1] FN_TRE    ||
// ClassifyExchangeTier maps a reply rune count onto weight-of-exchange tiers.                                       // | || [B.1] DOC_CET   ||
func ClassifyExchangeTier(runes int) string {                                                                        // | || [B.1] FN_CET    ||
    if runes < 1200 {                                                                                                // | || [B.1] CET_P     ||
        return "."                                                                                                   // | || [B.1] CET_PR    ||
    }                                                                                                                // | || [B.1] CET_PE    ||
    if runes <= 4500 {                                                                                               // | || [B.1] CET_S     ||
        return ". ."                                                                                                 // | || [B.1] CET_SR    ||
    }                                                                                                                // | || [B.1] CET_SE    ||
    return ". . ."                                                                                                   // | || [B.1] CET_RET   ||
}                                                                                                                    // | || [B.1] FN_CETE   ||
// ClassifySessionWeight maps transcript size and compaction count onto session weight bands.                        // | || [B.1] DOC_CSW   ||
func ClassifySessionWeight(compactBytes, fullBytes int64, checkpoints int) string {                                  // | || [B.1] FN_CSW    ||
    const (                                                                                                          // | || [B.1] CSW_C     ||
        lightCompactMax    = 3500 * 1024                                                                             // | || [B.1] CSW_LC    ||
        lightFullMax       = 7 * 1024 * 1024                                                                         // | || [B.1] CSW_LF    ||
        hopCompactMin      = 9500 * 1024                                                                             // | || [B.1] CSW_HC    ||
        hopFullMin         = 21 * 1024 * 1024                                                                        // | || [B.1] CSW_HF    ||
        crucibleCompactMin = 12 * 1024 * 1024                                                                        // | || [B.1] CSW_CC    ||
        crucibleFullMin    = 28 * 1024 * 1024                                                                        // | || [B.1] CSW_CF    ||
    )                                                                                                                // | || [B.1] CSW_CE    ||
    if compactBytes >= crucibleCompactMin || fullBytes >= crucibleFullMin || checkpoints >= 20 {                     // | || [B.1] CSW_HV    ||
        return WeightBandCrucibleHeavy                                                                               // | || [B.1] CSW_HVR   ||
    }                                                                                                                // | || [B.1] CSW_HVE   ||
    if compactBytes >= hopCompactMin || fullBytes >= hopFullMin || checkpoints >= 15 {                               // | || [B.1] CSW_HP    ||
        return WeightBandHopReady                                                                                    // | || [B.1] CSW_HPR   ||
    }                                                                                                                // | || [B.1] CSW_HPE   ||
    if compactBytes >= lightCompactMax || fullBytes >= lightFullMax || checkpoints >= 4 {                            // | || [B.1] CSW_SW    ||
        return WeightBandSweetSpot                                                                                   // | || [B.1] CSW_SWR   ||
    }                                                                                                                // | || [B.1] CSW_SWE   ||
    return WeightBandLight                                                                                           // | || [B.1] CSW_RET   ||
}                                                                                                                    // | || [B.1] FN_CSWE   ||
func inferBrainSurface(dir string) string {                                                                          // | || [B.1] FN_IBS    ||
    trimmed := strings.TrimSpace(dir)                                                                                // | || [B.1] IBS_TR    ||
    switch {                                                                                                         // | || [B.1] IBS_SW    ||
    case trimmed == DefaultBrainDir || ExpandHome(trimmed) == ExpandHome(DefaultBrainDir):                           // | || [B.1] IBS_C1    ||
        return "IDE"                                                                                                 // | || [B.1] IBS_R1    ||
    case trimmed == DefaultCLIBrainDir || ExpandHome(trimmed) == ExpandHome(DefaultCLIBrainDir):                     // | || [B.1] IBS_C2    ||
        return "CLI"                                                                                                 // | || [B.1] IBS_R2    ||
    case trimmed == DefaultLegacyIDEBrainDir ||                                                                      // | || [B.1] IBS_C3A   ||
        ExpandHome(trimmed) == ExpandHome(DefaultLegacyIDEBrainDir):                                                 // | || [B.1] IBS_C3B   ||
        return "OLD_IDE"                                                                                             // | || [B.1] IBS_R3    ||
    default:                                                                                                         // | || [B.1] IBS_D     ||
        return ""                                                                                                    // | || [B.1] IBS_DR    ||
    }                                                                                                                // | || [B.1] IBS_SWE   ||
}                                                                                                                    // | || [B.1] FN_IBSE   ||
func resolveBrainTargets(ideBrainDir, cliBrainDir string) [][2]string {                                              // | || [B.1] FN_RBT    ||
    ideTrim := strings.TrimSpace(ideBrainDir)                                                                        // | || [B.1] RBT_I     ||
    cliTrim := strings.TrimSpace(cliBrainDir)                                                                        // | || [B.1] RBT_C     ||
    switch {                                                                                                         // | || [B.1] RBT_SW    ||
    case ideTrim == "" && cliTrim == "":                                                                             // | || [B.1] RBT_C1    ||
        return [][2]string{                                                                                          // | || [B.1] RBT_R1    ||
            {DefaultBrainDir, "IDE"}, {DefaultCLIBrainDir, "CLI"},                                                   // | || [B.1] RBT_R1A   ||
            {DefaultLegacyIDEBrainDir, "OLD_IDE"},                                                                   // | || [B.1] RBT_R1B   ||
        }                                                                                                            // | || [B.1] RBT_R1E   ||
    case ideTrim != "" && cliTrim != "":                                                                             // | || [B.1] RBT_C2    ||
        return [][2]string{{ideTrim, "IDE"}, {cliTrim, "CLI"}}                                                       // | || [B.1] RBT_R2    ||
    case ideTrim != "":                                                                                              // | || [B.1] RBT_C3    ||
        return [][2]string{{ideTrim, inferBrainSurface(ideTrim)}}                                                    // | || [B.1] RBT_R3    ||
    default:                                                                                                         // | || [B.1] RBT_D     ||
        return [][2]string{{cliTrim, "CLI"}}                                                                         // | || [B.1] RBT_DR    ||
    }                                                                                                                // | || [B.1] RBT_SWE   ||
}                                                                                                                    // | || [B.1] FN_RBTE   ||
func siblingFullTranscriptBytes(transcriptPath string) int64 {                                                       // | || [B.1] FN_SFB    ||
    fullPath := filepath.Join(filepath.Dir(transcriptPath), "transcript_full.jsonl")                                 // | || [B.1] SFB_P     ||
    if st, err := os.Stat(fullPath); err == nil && !st.IsDir() {                                                     // | || [B.1] SFB_ST    ||
        return st.Size()                                                                                             // | || [B.1] SFB_SZ    ||
    }                                                                                                                // | || [B.1] SFB_STE   ||
    return 0                                                                                                         // | || [B.1] SFB_RET   ||
}                                                                                                                    // | || [B.1] FN_SFBE   ||
func scanBrainDir(brainDir, surface, excludeID string) ([]TranscriptInfo, error) {                                   // | || [B.1] FN_SBD    ||
    root := ExpandHome(brainDir)                                                                                     // | || [B.1] SBD_RT    ||
    entries, err := os.ReadDir(root)                                                                                 // | || [B.1] SBD_RD    ||
    if err != nil {                                                                                                  // | || [B.1] SBD_RE    ||
        if os.IsNotExist(err) {                                                                                      // | || [B.1] SBD_NO    ||
            return nil, nil                                                                                          // | || [B.1] SBD_NR    ||
        }                                                                                                            // | || [B.1] SBD_NOE   ||
        return nil, fmt.Errorf("read brain dir %s: %w", root, err)                                                   // | || [B.1] SBD_ERR   ||
    }                                                                                                                // | || [B.1] SBD_RX    ||
    var found []TranscriptInfo                                                                                       // | || [B.1] SBD_FD    ||
    for _, entry := range entries {                                                                                  // | || [B.1] SBD_LP    ||
        name := entry.Name()                                                                                         // | || [B.1] SBD_NM    ||
        if !entry.IsDir() || (excludeID != "" && name == excludeID) {                                                // | || [B.1] SBD_SK    ||
            continue                                                                                                 // | || [B.1] SBD_SC    ||
        }                                                                                                            // | || [B.1] SBD_SKE   ||
        cand := filepath.Join(root, name, ".system_generated", "logs", "transcript.jsonl")                           // | || [B.1] SBD_CD    ||
        st, err := os.Stat(cand)                                                                                     // | || [B.1] SBD_ST    ||
        if err != nil || st.IsDir() {                                                                                // | || [B.1] SBD_SE    ||
            continue                                                                                                 // | || [B.1] SBD_SEC   ||
        }                                                                                                            // | || [B.1] SBD_SX    ||
        found = append(found, TranscriptInfo{                                                                        // | || [B.1] SBD_A1    ||
            ModTime: st.ModTime(), Surface: surface, SessionID: name,                                                // | || [B.1] SBD_A2    ||
            Path: cand, SizeBytes: st.Size(), FullSizeBytes: siblingFullTranscriptBytes(cand),                       // | || [B.1] SBD_A3    ||
        })                                                                                                           // | || [B.1] SBD_A4    ||
    }                                                                                                                // | || [B.1] SBD_LPE   ||
    return found, nil                                                                                                // | || [B.1] SBD_RET   ||
}                                                                                                                    // | || [B.1] FN_SBDE   ||
func sortTranscripts(items []TranscriptInfo) {                                                                       // | || [B.1] FN_ST     ||
    sort.Slice(items, func(i, j int) bool {                                                                          // | || [B.1] ST_CL     ||
        if !items[i].ModTime.Equal(items[j].ModTime) {                                                               // | || [B.1] ST_MT     ||
            return items[i].ModTime.After(items[j].ModTime)                                                          // | || [B.1] ST_AF     ||
        }                                                                                                            // | || [B.1] ST_MTE    ||
        return items[i].SessionID > items[j].SessionID                                                               // | || [B.1] ST_ID     ||
    })                                                                                                               // | || [B.1] ST_CLE    ||
}                                                                                                                    // | || [B.1] FN_STE    ||
func resolveInBrainDir(brainDir, surface, sessionID string) (TranscriptInfo, bool) {                                 // | || [B.1] FN_RIB    ||
    root := ExpandHome(brainDir)                                                                                     // | || [B.1] RIB_RT    ||
    cand := filepath.Join(root, sessionID, ".system_generated", "logs", "transcript.jsonl")                          // | || [B.1] RIB_CD    ||
    st, err := os.Stat(cand)                                                                                         // | || [B.1] RIB_ST    ||
    if err != nil || st.IsDir() {                                                                                    // | || [B.1] RIB_SE    ||
        return TranscriptInfo{}, false                                                                               // | || [B.1] RIB_SF    ||
    }                                                                                                                // | || [B.1] RIB_SX    ||
    return TranscriptInfo{                                                                                           // | || [B.1] RIB_R1    ||
        ModTime: st.ModTime(), Surface: surface, SessionID: sessionID,                                               // | || [B.1] RIB_R2    ||
        Path: cand, SizeBytes: st.Size(), FullSizeBytes: siblingFullTranscriptBytes(cand),                           // | || [B.1] RIB_R3    ||
    }, true                                                                                                          // | || [B.1] RIB_R4    ||
}                                                                                                                    // | || [B.1] FN_RIBE   ||
// DiscoverPriorTranscripts lists `transcript.jsonl` files sorted newest-first.                                      // | || [B.1] DOC_DPT   ||
func DiscoverPriorTranscripts(brainDir, excludeID string) ([]TranscriptInfo, error) {                                // | || [B.1] FN_DPT    ||
    if strings.TrimSpace(brainDir) == "" {                                                                           // | || [B.1] DPT_D     ||
        brainDir = DefaultBrainDir                                                                                   // | || [B.1] DPT_DD    ||
    }                                                                                                                // | || [B.1] DPT_DE    ||
    found, err := scanBrainDir(brainDir, "", excludeID)                                                              // | || [B.1] DPT_SC    ||
    if err != nil {                                                                                                  // | || [B.1] DPT_ER    ||
        return nil, err                                                                                              // | || [B.1] DPT_ERE   ||
    }                                                                                                                // | || [B.1] DPT_EX    ||
    sortTranscripts(found)                                                                                           // | || [B.1] DPT_SRT   ||
    return found, nil                                                                                                // | || [B.1] DPT_RET   ||
}                                                                                                                    // | || [B.1] FN_DPTE   ||
// DiscoverMultiBrainTranscripts merges transcripts across IDE and CLI brains read-only.                             // | || [B.1] DOC_DMB   ||
func DiscoverMultiBrainTranscripts(                                                                                  // | || [B.1] FN_DMB    ||
    ideBrainDir, cliBrainDir, excludeID string,                                                                      // | || [B.1] DMB_P     ||
) ([]TranscriptInfo, error) {                                                                                        // | || [B.1] DMB_R     ||
    targets := resolveBrainTargets(ideBrainDir, cliBrainDir)                                                         // | || [B.1] DMB_TG    ||
    byID := make(map[string]TranscriptInfo)                                                                          // | || [B.1] DMB_MP    ||
    for _, tgt := range targets {                                                                                    // | || [B.1] DMB_LP    ||
        items, err := scanBrainDir(tgt[0], tgt[1], excludeID)                                                        // | || [B.1] DMB_SC    ||
        if err != nil {                                                                                              // | || [B.1] DMB_ER    ||
            return nil, err                                                                                          // | || [B.1] DMB_ERR   ||
        }                                                                                                            // | || [B.1] DMB_EX    ||
        for _, item := range items {                                                                                 // | || [B.1] DMB_ILP   ||
            prev, exists := byID[item.SessionID]                                                                     // | || [B.1] DMB_PR    ||
            if !exists || item.ModTime.After(prev.ModTime) {                                                         // | || [B.1] DMB_CK    ||
                byID[item.SessionID] = item                                                                          // | || [B.1] DMB_ST    ||
            }                                                                                                        // | || [B.1] DMB_CKE   ||
        }                                                                                                            // | || [B.1] DMB_ILPE  ||
    }                                                                                                                // | || [B.1] DMB_LPE   ||
    merged := make([]TranscriptInfo, 0, len(byID))                                                                   // | || [B.1] DMB_MG    ||
    for _, item := range byID {                                                                                      // | || [B.1] DMB_MLP   ||
        merged = append(merged, item)                                                                                // | || [B.1] DMB_MA    ||
    }                                                                                                                // | || [B.1] DMB_MLPE  ||
    sortTranscripts(merged)                                                                                          // | || [B.1] DMB_SRT   ||
    return merged, nil                                                                                               // | || [B.1] DMB_RET   ||
}                                                                                                                    // | || [B.1] FN_DMBE   ||
// ResolveSessionTranscript resolves an explicit session's `transcript.jsonl`.                                       // | || [B.1] DOC_RST   ||
func ResolveSessionTranscript(brainDir, sessionID string) (TranscriptInfo, bool) {                                   // | || [B.1] FN_RST    ||
    if strings.TrimSpace(brainDir) == "" {                                                                           // | || [B.1] RST_D     ||
        brainDir = DefaultBrainDir                                                                                   // | || [B.1] RST_DD    ||
    }                                                                                                                // | || [B.1] RST_DE    ||
    return resolveInBrainDir(brainDir, "", sessionID)                                                                // | || [B.1] RST_RET   ||
}                                                                                                                    // | || [B.1] FN_RSTE   ||
// ResolveMultiBrainTranscript locates `--session` across IDE and CLI brains.                                        // | || [B.1] DOC_RMB   ||
func ResolveMultiBrainTranscript(                                                                                    // | || [B.1] FN_RMB    ||
    ideBrainDir, cliBrainDir, sessionID string,                                                                      // | || [B.1] RMB_P     ||
) (TranscriptInfo, bool) {                                                                                           // | || [B.1] RMB_R     ||
    var best TranscriptInfo                                                                                          // | || [B.1] RMB_BS    ||
    found := false                                                                                                   // | || [B.1] RMB_FD    ||
    for _, tgt := range resolveBrainTargets(ideBrainDir, cliBrainDir) {                                              // | || [B.1] RMB_LP    ||
        info, ok := resolveInBrainDir(tgt[0], tgt[1], sessionID)                                                     // | || [B.1] RMB_CL    ||
        if ok && (!found || info.ModTime.After(best.ModTime)) {                                                      // | || [B.1] RMB_CK    ||
            best = info                                                                                              // | || [B.1] RMB_SET   ||
            found = true                                                                                             // | || [B.1] RMB_T     ||
        }                                                                                                            // | || [B.1] RMB_CKE   ||
    }                                                                                                                // | || [B.1] RMB_LPE   ||
    return best, found                                                                                               // | || [B.1] RMB_RET   ||
}                                                                                                                    // | || [B.1] FN_RMBE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Constant-Memory Streaming Extraction & Tail Renderer | Z=0 STREAMER ]-----------------------+ || [B.2] STREAMER  ||
// || | DOC: WHAT - Streams arbitrarily long JSONL lines via `bufio.Reader` for turns, steps, stats & `RunTail`.        | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Avoids `bufio.Scanner` 64 KiB token-limit failures on large tool outputs while bounding output.     | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Uses 64 KiB `bufio.NewReaderSize` ring extraction and writes formatted summaries to `io.Writer`.    | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: JSONL Streamers, Exchange Weight Aggregator & RunTail ([MIN/REQ]) ]-------------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Streaming Extraction & Output Rendering ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// CountLines counts newline-delimited JSONL records using constant memory.                                          // | || [B.2] DOC_CL    ||
func CountLines(path string) (int, error) {                                                                          // | || [B.2] FN_CL     ||
    f, err := os.Open(path)                                                                                          // | || [B.2] CL_OPN    ||
    if err != nil {                                                                                                  // | || [B.2] CL_ER     ||
        return 0, err                                                                                                // | || [B.2] CL_ERR    ||
    }                                                                                                                // | || [B.2] CL_EX     ||
    defer func() { _ = f.Close() }()                                                                                 // | || [B.2] CL_DEF    ||
    reader := bufio.NewReaderSize(f, 64*1024)                                                                        // | || [B.2] CL_RD     ||
    total := 0                                                                                                       // | || [B.2] CL_TOT    ||
    for {                                                                                                            // | || [B.2] CL_LP     ||
        line, rErr := reader.ReadBytes('\n')                                                                         // | || [B.2] CL_LN     ||
        if len(line) > 0 {                                                                                           // | || [B.2] CL_L0     ||
            total++                                                                                                  // | || [B.2] CL_INC    ||
        }                                                                                                            // | || [B.2] CL_L0E    ||
        if rErr != nil {                                                                                             // | || [B.2] CL_RE     ||
            if errors.Is(rErr, io.EOF) {                                                                             // | || [B.2] CL_EOF    ||
                break                                                                                                // | || [B.2] CL_BRK    ||
            }                                                                                                        // | || [B.2] CL_EOFE   ||
            return total, rErr                                                                                       // | || [B.2] CL_RER    ||
        }                                                                                                            // | || [B.2] CL_REE    ||
    }                                                                                                                // | || [B.2] CL_LPE    ||
    return total, nil                                                                                                // | || [B.2] CL_RET    ||
}                                                                                                                    // | || [B.2] FN_CLE    ||
func streamTranscriptEntries(                                                                                        // | || [B.2] FN_STE    ||
    path string, fn func(stepIdx int, entry rawLogEntry, content string),                                            // | || [B.2] STE_P     ||
) (int, error) {                                                                                                     // | || [B.2] STE_R     ||
    f, err := os.Open(path)                                                                                          // | || [B.2] STE_OPN   ||
    if err != nil {                                                                                                  // | || [B.2] STE_ER    ||
        return 0, err                                                                                                // | || [B.2] STE_ERR   ||
    }                                                                                                                // | || [B.2] STE_EX    ||
    defer func() { _ = f.Close() }()                                                                                 // | || [B.2] STE_DEF   ||
    reader := bufio.NewReaderSize(f, 64*1024)                                                                        // | || [B.2] STE_RD    ||
    totalSteps := 0                                                                                                  // | || [B.2] STE_TOT   ||
    for {                                                                                                            // | || [B.2] STE_LP    ||
        rawBytes, readErr := reader.ReadBytes('\n')                                                                  // | || [B.2] STE_RB    ||
        if len(rawBytes) > 0 {                                                                                       // | || [B.2] STE_L0    ||
            totalSteps++                                                                                             // | || [B.2] STE_INC   ||
            trimmed := strings.TrimSpace(string(rawBytes))                                                           // | || [B.2] STE_TR    ||
            if trimmed != "" {                                                                                       // | || [B.2] STE_TC    ||
                var entry rawLogEntry                                                                                // | || [B.2] STE_EN    ||
                if json.Unmarshal([]byte(trimmed), &entry) == nil {                                                  // | || [B.2] STE_UNM   ||
                    stepIdx := totalSteps - 1                                                                        // | || [B.2] STE_SI    ||
                    if entry.StepIndex != nil {                                                                      // | || [B.2] STE_SP    ||
                        stepIdx = *entry.StepIndex                                                                   // | || [B.2] STE_SV    ||
                    }                                                                                                // | || [B.2] STE_SPE   ||
                    fn(stepIdx, entry, strings.TrimSpace(entry.Content))                                             // | || [B.2] STE_CB    ||
                }                                                                                                    // | || [B.2] STE_UNME  ||
            }                                                                                                        // | || [B.2] STE_TCE   ||
        }                                                                                                            // | || [B.2] STE_L0E   ||
        if readErr != nil {                                                                                          // | || [B.2] STE_RE    ||
            if errors.Is(readErr, io.EOF) {                                                                          // | || [B.2] STE_EOF   ||
                break                                                                                                // | || [B.2] STE_BRK   ||
            }                                                                                                        // | || [B.2] STE_EOFE  ||
            return totalSteps, readErr                                                                               // | || [B.2] STE_RER   ||
        }                                                                                                            // | || [B.2] STE_REE   ||
    }                                                                                                                // | || [B.2] STE_LPE   ||
    return totalSteps, nil                                                                                           // | || [B.2] STE_RET   ||
}                                                                                                                    // | || [B.2] FN_STEE   ||
// ExtractTailTurns streams JSONL once and returns the last 2*pairs conversational turns.                            // | || [B.2] DOC_ETT   ||
func ExtractTailTurns(path string, pairs, maxChars int) (int, []TurnRecord, error) {                                 // | || [B.2] FN_ETT    ||
    pairs, maxChars = ClampTailBounds(pairs, maxChars)                                                               // | || [B.2] ETT_CLM   ||
    limit := pairs * 2                                                                                               // | || [B.2] ETT_LIM   ||
    turns := make([]TurnRecord, 0, limit+1)                                                                          // | || [B.2] ETT_MK    ||
    totalSteps, err := streamTranscriptEntries(path, func(si int, e rawLogEntry, content string) {                   // | || [B.2] ETT_STR   ||
        isPublic := e.Type == "USER_INPUT" || (e.Type == "PLANNER_RESPONSE" && content != "")                        // | || [B.2] ETT_PUB   ||
        if isPublic {                                                                                                // | || [B.2] ETT_CK    ||
            turns = append(turns, TurnRecord{                                                                        // | || [B.2] ETT_AP1   ||
                StepIndex: si, EventType: e.Type, CreatedAt: e.CreatedAt,                                            // | || [B.2] ETT_AP2   ||
                Snippet: TruncateRunes(content, maxChars),                                                           // | || [B.2] ETT_AP3   ||
            })                                                                                                       // | || [B.2] ETT_AP4   ||
            if len(turns) > limit {                                                                                  // | || [B.2] ETT_OV    ||
                turns = turns[1:]                                                                                    // | || [B.2] ETT_SHF   ||
            }                                                                                                        // | || [B.2] ETT_OVE   ||
        }                                                                                                            // | || [B.2] ETT_CKE   ||
    })                                                                                                               // | || [B.2] ETT_STRE  ||
    return totalSteps, turns, err                                                                                    // | || [B.2] ETT_RET   ||
}                                                                                                                    // | || [B.2] FN_ETTE   ||
// ExtractTailSteps streams JSONL once and returns the last limit step summary rows.                                 // | || [B.2] DOC_ETS   ||
func ExtractTailSteps(path string, limit, maxChars int) (int, []StepSummary, error) {                                // | || [B.2] FN_ETS    ||
    if limit <= 0 {                                                                                                  // | || [B.2] ETS_L0    ||
        limit = DefaultStepsLimit                                                                                    // | || [B.2] ETS_LD    ||
    }                                                                                                                // | || [B.2] ETS_L0E   ||
    if limit > MaxStepsLimit {                                                                                       // | || [B.2] ETS_LM    ||
        limit = MaxStepsLimit                                                                                        // | || [B.2] ETS_LC    ||
    }                                                                                                                // | || [B.2] ETS_LME   ||
    if maxChars <= 0 {                                                                                               // | || [B.2] ETS_C0    ||
        maxChars = 140                                                                                               // | || [B.2] ETS_CD    ||
    }                                                                                                                // | || [B.2] ETS_C0E   ||
    if maxChars < MinCharsFloor {                                                                                    // | || [B.2] ETS_CF    ||
        maxChars = MinCharsFloor                                                                                     // | || [B.2] ETS_CFC   ||
    }                                                                                                                // | || [B.2] ETS_CFE   ||
    if maxChars > 240 {                                                                                              // | || [B.2] ETS_CH    ||
        maxChars = 240                                                                                               // | || [B.2] ETS_CHC   ||
    }                                                                                                                // | || [B.2] ETS_CHE   ||
    steps := make([]StepSummary, 0, limit+1)                                                                         // | || [B.2] ETS_MK    ||
    totalSteps, err := streamTranscriptEntries(path, func(si int, e rawLogEntry, content string) {                   // | || [B.2] ETS_STR   ||
        flat := strings.Join(strings.Fields(content), " ")                                                           // | || [B.2] ETS_FLT   ||
        steps = append(steps, StepSummary{                                                                           // | || [B.2] ETS_AP1   ||
            StepIndex: si, EventType: e.Type, CreatedAt: e.CreatedAt,                                                // | || [B.2] ETS_AP2   ||
            Snippet: TruncateRunes(flat, maxChars),                                                                  // | || [B.2] ETS_AP3   ||
        })                                                                                                           // | || [B.2] ETS_AP4   ||
        if len(steps) > limit {                                                                                      // | || [B.2] ETS_OV    ||
            steps = steps[1:]                                                                                        // | || [B.2] ETS_SHF   ||
        }                                                                                                            // | || [B.2] ETS_OVE   ||
    })                                                                                                               // | || [B.2] ETS_STRE  ||
    return totalSteps, steps, err                                                                                    // | || [B.2] ETS_RET   ||
}                                                                                                                    // | || [B.2] FN_ETSE   ||
// ComputeExchangeStats streams JSONL once and computes weight-of-exchange metrics.                                  // | || [B.2] DOC_CES   ||
func ComputeExchangeStats(sessionID, path string) (ExchangeStats, error) {                                           // | || [B.2] FN_CES    ||
    actualPath := path                                                                                               // | || [B.2] CES_AP    ||
    var compactBytes, fullBytes int64                                                                                // | || [B.2] CES_SZ    ||
    if st, statErr := os.Stat(path); statErr == nil && !st.IsDir() {                                                 // | || [B.2] CES_ST    ||
        compactBytes = st.Size()                                                                                     // | || [B.2] CES_CB    ||
    }                                                                                                                // | || [B.2] CES_STE   ||
    if filepath.Base(path) == "transcript.jsonl" {                                                                   // | || [B.2] CES_TR    ||
        fullPath := filepath.Join(filepath.Dir(path), "transcript_full.jsonl")                                       // | || [B.2] CES_FP    ||
        if st, statErr := os.Stat(fullPath); statErr == nil && !st.IsDir() {                                         // | || [B.2] CES_FS    ||
            actualPath = fullPath                                                                                    // | || [B.2] CES_FA    ||
            fullBytes = st.Size()                                                                                    // | || [B.2] CES_FB    ||
        }                                                                                                            // | || [B.2] CES_FSE   ||
    } else if filepath.Base(path) == "transcript_full.jsonl" {                                                       // | || [B.2] CES_FL    ||
        fullBytes = compactBytes                                                                                     // | || [B.2] CES_FLB   ||
        compactPath := filepath.Join(filepath.Dir(path), "transcript.jsonl")                                         // | || [B.2] CES_CP    ||
        if st, statErr := os.Stat(compactPath); statErr == nil && !st.IsDir() {                                      // | || [B.2] CES_CS    ||
            compactBytes = st.Size()                                                                                 // | || [B.2] CES_CB2   ||
        }                                                                                                            // | || [B.2] CES_CSE   ||
    }                                                                                                                // | || [B.2] CES_TRE   ||
    stats := ExchangeStats{                                                                                          // | || [B.2] CES_S1    ||
        SessionID: sessionID, SourceFile: filepath.Base(actualPath),                                                 // | || [B.2] CES_S2    ||
        CompactBytes: compactBytes, FullBytes: fullBytes,                                                            // | || [B.2] CES_S3    ||
    }                                                                                                                // | || [B.2] CES_SE    ||
    sumRunes := 0                                                                                                    // | || [B.2] CES_SR    ||
    totalSteps, err := streamTranscriptEntries(actualPath,                                                           // | || [B.2] CES_STR   ||
        func(stepIdx int, entry rawLogEntry, content string) {                                                       // | || [B.2] CES_FN    ||
            if entry.Type == "CHECKPOINT" {                                                                          // | || [B.2] CES_CP1   ||
                stats.CheckpointCount++                                                                              // | || [B.2] CES_CP2   ||
                return                                                                                               // | || [B.2] CES_CP3   ||
            }                                                                                                        // | || [B.2] CES_CPE   ||
            if entry.Type == "USER_INPUT" {                                                                          // | || [B.2] CES_UI1   ||
                stats.UserTurns++                                                                                    // | || [B.2] CES_UI2   ||
                return                                                                                               // | || [B.2] CES_UI3   ||
            }                                                                                                        // | || [B.2] CES_UIE   ||
            if entry.Type == "PLANNER_RESPONSE" && content != "" {                                                   // | || [B.2] CES_PR    ||
                for _, field := range entry.TruncatedFields {                                                        // | || [B.2] CES_TLP   ||
                    if field == "content" {                                                                          // | || [B.2] CES_TC    ||
                        stats.TruncatedReplies++                                                                     // | || [B.2] CES_TI    ||
                        break                                                                                        // | || [B.2] CES_TB    ||
                    }                                                                                                // | || [B.2] CES_TCE   ||
                }                                                                                                    // | || [B.2] CES_TLPE  ||
                r := utf8.RuneCountInString(content)                                                                 // | || [B.2] CES_RN    ||
                tier := ClassifyExchangeTier(r)                                                                      // | || [B.2] CES_TR2   ||
                if stats.ReplyTurns == 0 || r < stats.MinRunes {                                                     // | || [B.2] CES_MN    ||
                    stats.MinRunes = r                                                                               // | || [B.2] CES_MNS   ||
                }                                                                                                    // | || [B.2] CES_MNE   ||
                if r > stats.MaxRunes {                                                                              // | || [B.2] CES_MX    ||
                    stats.MaxRunes = r                                                                               // | || [B.2] CES_MXS   ||
                }                                                                                                    // | || [B.2] CES_MXE   ||
                sumRunes += r                                                                                        // | || [B.2] CES_SUM   ||
                stats.ReplyTurns++                                                                                   // | || [B.2] CES_RT    ||
                stats.TotalOutputTokens += entry.OutputTokens                                                        // | || [B.2] CES_OT    ||
                switch tier {                                                                                        // | || [B.2] CES_SW    ||
                case ".":                                                                                            // | || [B.2] CES_P     ||
                    stats.PingCount++                                                                                // | || [B.2] CES_PI    ||
                case ". .":                                                                                          // | || [B.2] CES_S     ||
                    stats.StrideCount++                                                                              // | || [B.2] CES_SI    ||
                default:                                                                                             // | || [B.2] CES_D     ||
                    stats.SynthesisCount++                                                                           // | || [B.2] CES_DI    ||
                }                                                                                                    // | || [B.2] CES_SWE   ||
                stats.Replies = append(stats.Replies, ExchangeTurnStat{                                              // | || [B.2] CES_RA1   ||
                    StepIndex: stepIdx, ContentRunes: r,                                                             // | || [B.2] CES_RA2   ||
                    OutputTokens: entry.OutputTokens, Tier: tier,                                                    // | || [B.2] CES_RA3   ||
                })                                                                                                   // | || [B.2] CES_RA4   ||
            }                                                                                                        // | || [B.2] CES_PRE   ||
        })                                                                                                           // | || [B.2] CES_STRE  ||
    stats.TotalSteps = totalSteps                                                                                    // | || [B.2] CES_TS    ||
    if stats.ReplyTurns > 0 {                                                                                        // | || [B.2] CES_AV    ||
        stats.AvgRunes = sumRunes / stats.ReplyTurns                                                                 // | || [B.2] CES_AVS   ||
    }                                                                                                                // | || [B.2] CES_AVE   ||
    if stats.UserTurns > 0 {                                                                                         // | || [B.2] CES_SP    ||
        stats.StepsPerTurn = float64(stats.TotalSteps) / float64(stats.UserTurns)                                    // | || [B.2] CES_SPS   ||
    }                                                                                                                // | || [B.2] CES_SPE   ||
    stats.WeightBand = ClassifySessionWeight(                                                                        // | || [B.2] CES_WB1   ||
        stats.CompactBytes, stats.FullBytes, stats.CheckpointCount)                                                  // | || [B.2] CES_WB2   ||
    return stats, err                                                                                                // | || [B.2] CES_RET   ||
}                                                                                                                    // | || [B.2] FN_CESE   ||
// RunTail executes bounded prior-transcript discovery and writes formatted output to w.                             // | || [B.2] DOC_RT    ||
func RunTail(opts TailOptions, w io.Writer) error {                                                                  // | || [B.2] FN_RT     ||
    pairs, maxChars := ClampTailBounds(opts.Pairs, opts.MaxChars)                                                    // | || [B.2] RT_CLM    ||
    now := time.Now()                                                                                                // | || [B.2] RT_NOW    ||
    var latest TranscriptInfo                                                                                        // | || [B.2] RT_LAT    ||
    if sid := strings.TrimSpace(opts.SessionID); sid != "" {                                                         // | || [B.2] RT_SID    ||
        resolved, ok := ResolveMultiBrainTranscript(opts.BrainDir, opts.CLIBrainDir, sid)                            // | || [B.2] RT_RES    ||
        if !ok {                                                                                                     // | || [B.2] RT_NO     ||
            _, err := fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")                                                   // | || [B.2] RT_NOF    ||
            return err                                                                                               // | || [B.2] RT_NOR    ||
        }                                                                                                            // | || [B.2] RT_NOE    ||
        latest = resolved                                                                                            // | || [B.2] RT_SET    ||
    } else {                                                                                                         // | || [B.2] RT_ELS    ||
        prior, err := DiscoverMultiBrainTranscripts(opts.BrainDir, opts.CLIBrainDir, opts.ExcludeID)                 // | || [B.2] RT_DSC    ||
        if err != nil {                                                                                              // | || [B.2] RT_DE     ||
            return err                                                                                               // | || [B.2] RT_DR     ||
        }                                                                                                            // | || [B.2] RT_DX     ||
        if len(prior) == 0 {                                                                                         // | || [B.2] RT_P0     ||
            _, err = fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")                                                    // | || [B.2] RT_P0F    ||
            return err                                                                                               // | || [B.2] RT_P0R    ||
        }                                                                                                            // | || [B.2] RT_P0E    ||
        if opts.ListOnly {                                                                                           // | || [B.2] RT_LS     ||
            if _, err := fmt.Fprintln(w, "=== RECENT PRIOR TRANSCRIPTS (TOP 5) ==="); err != nil {                   // | || [B.2] RT_LSH    ||
                return err                                                                                           // | || [B.2] RT_LSR    ||
            }                                                                                                        // | || [B.2] RT_LSHE   ||
            limit := len(prior)                                                                                      // | || [B.2] RT_LIM    ||
            if limit > 5 {                                                                                           // | || [B.2] RT_L5     ||
                limit = 5                                                                                            // | || [B.2] RT_L5S    ||
            }                                                                                                        // | || [B.2] RT_L5E    ||
            for _, item := range prior[:limit] {                                                                     // | || [B.2] RT_LP     ||
                steps, err := CountLines(item.Path)                                                                  // | || [B.2] RT_CL     ||
                if err != nil {                                                                                      // | || [B.2] RT_CE     ||
                    return err                                                                                       // | || [B.2] RT_CR     ||
                }                                                                                                    // | || [B.2] RT_CX     ||
                dtStr := item.ModTime.Format("2006-01-02 15:04")                                                     // | || [B.2] RT_DT     ||
                sizeStr := fmt.Sprintf("%9dB", item.SizeBytes)                                                       // | || [B.2] RT_SZ     ||
                if item.FullSizeBytes > 0 {                                                                          // | || [B.2] RT_FS     ||
                    sizeStr = fmt.Sprintf("%9dB (full %9dB)", item.SizeBytes, item.FullSizeBytes)                    // | || [B.2] RT_FSF    ||
                }                                                                                                    // | || [B.2] RT_FSE    ||
                band := ClassifySessionWeight(item.SizeBytes, item.FullSizeBytes, 0)                                 // | || [B.2] RT_BND    ||
                age := FormatAge(item.ModTime, now)                                                                  // | || [B.2] RT_AGE    ||
                if item.Surface != "" {                                                                              // | || [B.2] RT_SF     ||
                    _, err = fmt.Fprintf(w, "%s (%s) | [%-3s] | %s | %5d steps | %s | %s\n",                         // | || [B.2] RT_SF1    ||
                        dtStr, age, item.Surface, sizeStr, steps, band, item.SessionID)                              // | || [B.2] RT_SF2    ||
                } else {                                                                                             // | || [B.2] RT_SFE    ||
                    _, err = fmt.Fprintf(w, "%s (%s) | %s | %5d steps | %s | %s\n",                                  // | || [B.2] RT_NS1    ||
                        dtStr, age, sizeStr, steps, band, item.SessionID)                                            // | || [B.2] RT_NS2    ||
                }                                                                                                    // | || [B.2] RT_SFX    ||
                if err != nil {                                                                                      // | || [B.2] RT_WE     ||
                    return err                                                                                       // | || [B.2] RT_WR     ||
                }                                                                                                    // | || [B.2] RT_WX     ||
            }                                                                                                        // | || [B.2] RT_LPE    ||
            return nil                                                                                               // | || [B.2] RT_LOK    ||
        }                                                                                                            // | || [B.2] RT_LSE    ||
        latest = prior[0]                                                                                            // | || [B.2] RT_P00    ||
    }                                                                                                                // | || [B.2] RT_SIDE   ||
    if opts.StatsOnly {                                                                                              // | || [B.2] RT_ST     ||
        stats, err := ComputeExchangeStats(latest.SessionID, latest.Path)                                            // | || [B.2] RT_ST1    ||
        if err != nil {                                                                                              // | || [B.2] RT_STE    ||
            return err                                                                                               // | || [B.2] RT_STR    ||
        }                                                                                                            // | || [B.2] RT_STX    ||
        stats.Surface = latest.Surface                                                                               // | || [B.2] RT_STS    ||
        hdr := "=== EXCHANGE WEIGHT STATS ===\nSESSION_ID: %s\n"                                                     // | || [B.2] RT_SH     ||
        if _, err := fmt.Fprintf(w, hdr, stats.SessionID); err != nil {                                              // | || [B.2] RT_SHW    ||
            return err                                                                                               // | || [B.2] RT_SHR    ||
        }                                                                                                            // | || [B.2] RT_SHX    ||
        if stats.Surface != "" {                                                                                     // | || [B.2] RT_SS     ||
            if _, err := fmt.Fprintf(w, "SURFACE: %s\n", stats.Surface); err != nil {                                // | || [B.2] RT_SSW    ||
                return err                                                                                           // | || [B.2] RT_SSR    ||
            }                                                                                                        // | || [B.2] RT_SSX    ||
        }                                                                                                            // | || [B.2] RT_SSE    ||
        bodyFmt := "SOURCE_LOG: %s (truncated_replies=%d)\n" +                                                       // | || [B.2] RT_BF1    ||
            "TOTAL_STEPS: %d | USER_TURNS: %d | REPLY_TURNS: %d\n" +                                                 // | || [B.2] RT_BF2    ||
            "REPLY_RUNES: min=%d max=%d avg=%d | TOTAL_OUT_TOKENS: %d\n" +                                           // | || [B.2] RT_BF3    ||
            "TIERS: ping(.)=%d stride(. .)=%d synthesis(. . .)=%d\n" +                                               // | || [B.2] RT_BF4    ||
            "SESSION_WEIGHT: compact=%dB full=%dB | checkpoints=%d | steps_per_turn=%.1f | " +                       // | || [B.2] RT_BF5    ||
            "band=%s\n"                                                                                              // | || [B.2] RT_BF6    ||
        _, err = fmt.Fprintf(w, bodyFmt, stats.SourceFile, stats.TruncatedReplies,                                   // | || [B.2] RT_BW1    ||
            stats.TotalSteps, stats.UserTurns, stats.ReplyTurns, stats.MinRunes, stats.MaxRunes,                     // | || [B.2] RT_BW2    ||
            stats.AvgRunes, stats.TotalOutputTokens, stats.PingCount, stats.StrideCount,                             // | || [B.2] RT_BW3    ||
            stats.SynthesisCount, stats.CompactBytes, stats.FullBytes, stats.CheckpointCount,                        // | || [B.2] RT_BW4    ||
            stats.StepsPerTurn, stats.WeightBand)                                                                    // | || [B.2] RT_BW5    ||
        if err != nil {                                                                                              // | || [B.2] RT_BWE    ||
            return err                                                                                               // | || [B.2] RT_BWR    ||
        }                                                                                                            // | || [B.2] RT_BWX    ||
        start := 0                                                                                                   // | || [B.2] RT_RS     ||
        if len(stats.Replies) > 20 {                                                                                 // | || [B.2] RT_R20    ||
            start = len(stats.Replies) - 20                                                                          // | || [B.2] RT_R2S    ||
        }                                                                                                            // | || [B.2] RT_R2E    ||
        for _, rep := range stats.Replies[start:] {                                                                  // | || [B.2] RT_RLP    ||
            _, err = fmt.Fprintf(w, "  step %4d | %6d runes | %6d out_tok | %s\n",                                   // | || [B.2] RT_RW1    ||
                rep.StepIndex, rep.ContentRunes, rep.OutputTokens, rep.Tier)                                         // | || [B.2] RT_RW2    ||
            if err != nil {                                                                                          // | || [B.2] RT_RWE    ||
                return err                                                                                           // | || [B.2] RT_RWR    ||
            }                                                                                                        // | || [B.2] RT_RWX    ||
        }                                                                                                            // | || [B.2] RT_RLPE   ||
        return nil                                                                                                   // | || [B.2] RT_SOK    ||
    }                                                                                                                // | || [B.2] RT_STEND  ||
    if opts.StepsOnly {                                                                                              // | || [B.2] RT_SO     ||
        totalSteps, steps, err := ExtractTailSteps(latest.Path, opts.StepsLimit, opts.MaxChars)                      // | || [B.2] RT_SO1    ||
        if err != nil {                                                                                              // | || [B.2] RT_SOE    ||
            return err                                                                                               // | || [B.2] RT_SOR    ||
        }                                                                                                            // | || [B.2] RT_SOX    ||
        hdr := "=== TRANSCRIPT STEPS TAIL ===\nSESSION_ID: %s\n"                                                     // | || [B.2] RT_SOH    ||
        if _, err := fmt.Fprintf(w, hdr, latest.SessionID); err != nil {                                             // | || [B.2] RT_SOHW   ||
            return err                                                                                               // | || [B.2] RT_SOHR   ||
        }                                                                                                            // | || [B.2] RT_SOHX   ||
        if latest.Surface != "" {                                                                                    // | || [B.2] RT_SOS    ||
            if _, err := fmt.Fprintf(w, "SURFACE: %s\n", latest.Surface); err != nil {                               // | || [B.2] RT_SOSW   ||
                return err                                                                                           // | || [B.2] RT_SOSR   ||
            }                                                                                                        // | || [B.2] RT_SOSX   ||
        }                                                                                                            // | || [B.2] RT_SOSE   ||
        if _, err := fmt.Fprintf(w, "TOTAL_STEPS: %d | SHOWN: %d\n",                                                 // | || [B.2] RT_SOT1   ||
            totalSteps, len(steps)); err != nil {                                                                    // | || [B.2] RT_SOT2   ||
            return err                                                                                               // | || [B.2] RT_SOTR   ||
        }                                                                                                            // | || [B.2] RT_SOTX   ||
        for _, st := range steps {                                                                                   // | || [B.2] RT_SLP    ||
            ev := st.EventType                                                                                       // | || [B.2] RT_SEV    ||
            if ev == "" {                                                                                            // | || [B.2] RT_SE0    ||
                ev = "UNKNOWN"                                                                                       // | || [B.2] RT_SEU    ||
            }                                                                                                        // | || [B.2] RT_SE0E   ||
            _, err = fmt.Fprintf(w, "  step %4d | %-20s | %s | %s\n",                                                // | || [B.2] RT_SW1    ||
                st.StepIndex, ev, st.CreatedAt, st.Snippet)                                                          // | || [B.2] RT_SW2    ||
            if err != nil {                                                                                          // | || [B.2] RT_SWE    ||
                return err                                                                                           // | || [B.2] RT_SWR    ||
            }                                                                                                        // | || [B.2] RT_SWX    ||
        }                                                                                                            // | || [B.2] RT_SLPE   ||
        return nil                                                                                                   // | || [B.2] RT_SOOK   ||
    }                                                                                                                // | || [B.2] RT_SOEND  ||
    totalSteps, turns, err := ExtractTailTurns(latest.Path, pairs, maxChars)                                         // | || [B.2] RT_TRN    ||
    if err != nil {                                                                                                  // | || [B.2] RT_TE     ||
        return err                                                                                                   // | || [B.2] RT_TR     ||
    }                                                                                                                // | || [B.2] RT_TX     ||
    dtStr := latest.ModTime.Format("2006-01-02 15:04")                                                               // | || [B.2] RT_TDT    ||
    if _, err := fmt.Fprintf(w, "SESSION_ID: %s\n", latest.SessionID); err != nil {                                  // | || [B.2] RT_TSW    ||
        return err                                                                                                   // | || [B.2] RT_TSR    ||
    }                                                                                                                // | || [B.2] RT_TSX    ||
    if latest.Surface != "" {                                                                                        // | || [B.2] RT_TSF    ||
        if _, err := fmt.Fprintf(w, "SURFACE: %s\n", latest.Surface); err != nil {                                   // | || [B.2] RT_TSFW   ||
            return err                                                                                               // | || [B.2] RT_TSFR   ||
        }                                                                                                            // | || [B.2] RT_TSFX   ||
    }                                                                                                                // | || [B.2] RT_TSFE   ||
    metaFmt := "LAST_MODIFIED: %s (%s)\nSIZE_BYTES: %d\nTOTAL_STEPS: %d\n" +                                         // | || [B.2] RT_MF1    ||
        "TAIL_EXTRACTED: %d turns (pairs_cap=%d, max_chars=%d)\n"                                                    // | || [B.2] RT_MF2    ||
    _, err = fmt.Fprintf(w, metaFmt, dtStr, FormatAge(latest.ModTime, now), latest.SizeBytes,                        // | || [B.2] RT_MW1    ||
        totalSteps, len(turns), pairs, maxChars)                                                                     // | || [B.2] RT_MW2    ||
    if err != nil {                                                                                                  // | || [B.2] RT_MWE    ||
        return err                                                                                                   // | || [B.2] RT_MWR    ||
    }                                                                                                                // | || [B.2] RT_MWX    ||
    for _, turn := range turns {                                                                                     // | || [B.2] RT_TLP    ||
        _, err = fmt.Fprintf(w, "\n--- step %d | %s | %s ---\n%s\n",                                                 // | || [B.2] RT_TW1    ||
            turn.StepIndex, turn.EventType, turn.CreatedAt, turn.Snippet)                                            // | || [B.2] RT_TW2    ||
        if err != nil {                                                                                              // | || [B.2] RT_TWE    ||
            return err                                                                                               // | || [B.2] RT_TWR    ||
        }                                                                                                            // | || [B.2] RT_TWX    ||
    }                                                                                                                // | || [B.2] RT_TLPE   ||
    return nil                                                                                                       // | || [B.2] RT_OK     ||
}                                                                                                                    // | || [B.2] FN_RTE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Tail Protocol Selector | Z=0 PROTOCOL ]--------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Projects an optional `*ExchangeStats` cleanly onto Quad-State `TailStatusCode`.                     | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Feeds Block 4 `TailTriadGate` & 16B `TailProofSheet` without re-streaming transcripts.              | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; negative steps/empty ID yields `-1:ROLLBACK`; valid yields `+1:PROCEED`.      | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Exchange Telemetry Evaluator ([MIN/REQ]) ]---------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: ExchangeStats to T4 Polarity Projection ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// TailProtocolStatus projects an optional ExchangeStats onto Quad-State TailStatusCode cleanly.                     // | || [B.3] DOC_TPS   ||
func TailProtocolStatus(st *ExchangeStats) TailStatusCode {                                                          // | || [B.3] FN_TPS    ||
    if st == nil {                                                                                                   // | || [B.3] CHK_NIL   ||
        return TailStatusAwait                                                                                       // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if strings.TrimSpace(st.SessionID) == "" || st.TotalSteps < 0 {                                                  // | || [B.3] CHK_VAL   ||
        return TailStatusRollback                                                                                    // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_VAL   ||
    return TailStatusProceed                                                                                       // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_TPSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Streams recent turns safely across IDE and CLI logs without context-window floods.     : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Enforces `[1..6]` pair and `[50..1500]` char clamps and constant-memory 64 KiB   : || [B.4] INTERMED  ||
// ||   :   `bufio.Reader` scanning so >64 KiB JSONL tool records never trip scanner limits cleanly inside `B.1..B.3`.  : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Deterministic Layer-2 Y-Space continuity reader (`class=go_body.pkg`,   : || [B.4] ENGINE    ||
// ||   :   `no_leak=true`, read-only) feeding Block 4 calipers & 16B Proof Sheets.                                     : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Tail 4x4 DAR Bench      | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-2 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyTailCalipers` pinning Rev 5, pair/char clamps & T4 polarity bounds.   | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `TailBoundsProbe` & `PreflightTail` verifying >64 KiB stream & dual-brain.   | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `TailTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.        | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/tail_test.go`).      | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildTailProofSheet` (16B POD, 1x eval, earned baton).           | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil stats) | -1:ROLLBACK (corrupt stats) | NULL:HALT (pin/tempdir fail).    | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Tail Calipers) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDTail`, pair/char clamps, corridor bounds & Quad-State T4 polarity pins.    | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees context-flood caps never drift silently ahead of streaming transcript extraction.        | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildTailProofSheet` without touching disk.                  | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Context-Clamp & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - - - - - | || [GRP] A.1.1.a   ||
// VerifyTailCalipers returns true iff all immutable Block 2 tail bounds remain consistent.                          // | || [A.1] DOC_CAL   ||
func VerifyTailCalipers() bool {                                                                                     // | || [A.1] FN_CAL    ||
    return TailInterfaceRev == 5 && ModuleIDTail != "" &&                                                            // | || [A.1] REV_PIN   ||
        DefaultPairs > 0 && DefaultPairs <= MaxPairsCap &&                                                           // | || [A.1] PAIR_PIN  ||
        MinCharsFloor > 0 && DefaultMaxChars >= MinCharsFloor &&                                                     // | || [A.1] CHAR_LO   ||
        DefaultMaxChars <= MaxCharsCap && DefaultStepsLimit <= MaxStepsLimit &&                                      // | || [A.1] CHAR_HI   ||
        (TailWordMinBits/2) == TailTritMinLanes &&                                                                   // | || [A.1] LAD_MIN   ||
        (TailTritMaxLanes*2) == TailWordMaxBits &&                                                                   // | || [A.1] LAD_MAX   ||
        TailFallbackMin > 0 && TailFallbackMin <= TailIdealCap &&                                                    // | || [A.1] ENV_LO    ||
        TailIdealCap <= TailMaxCap && TailBufferCap >= TailFallbackMin &&                                            // | || [A.1] ENV_HI    ||
        TailBufferCap <= TailMaxCap && TailErrOk == 0 &&                                                             // | || [A.1] CORR_MAX  ||
        TailErrFault != 0 && TailErrTripwire != 0 &&                                                                 // | || [A.1] ERR_PIN   ||
        TailStatusProceed == 1 && TailStatusAwait == 0 &&                                                            // | || [A.1] T4_HI     ||
        TailStatusRollback == -1 && TailStatusHalt == -2                                                           // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir Streaming Probe) | Z=0 RUNTIME PROBE ]-------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `TailBoundsProbe` and 4-section `PreflightTail()` inside an auto-cleaned `os.MkdirTemp`.       | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves >64 KiB JSONL streaming, ceiling clamps, empty-dir safety & dual-brain merge cleanly.        | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Touches zero real brain logs; always cleans tempDir via `defer os.RemoveAll(tempDir)`.              | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Streaming Clamps, Empty-Dir Safety & Oversized Line Trap ] - - - - - - - - - - - - - - - - | || [GRP] A.2.1.a   ||
// TailBoundsProbe verifies caller capacity lies inside [TailFallbackMin ..= TailMaxCap].                            // | || [A.2] DOC_BP    ||
func TailBoundsProbe(capVal uint32) TailStatusCode {                                                                 // | || [A.2] FN_BP     ||
    if capVal < TailFallbackMin || capVal > TailMaxCap {                                                             // | || [A.2] BP_CHK    ||
        return TailStatusRollback                                                                                    // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return TailStatusProceed                                                                                         // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightTail executes a 4-section pre-flight self-audit for substrate/tail in a clean tempdir.                   // | || [A.2] DOC_PT    ||
// @triggers tests/unit/substrate/tail_test.go                                                                       // | || [A.2] DOC_PT2   ||
func PreflightTail() CheckResult {                                                                                   // | || [A.2] FN_PT     ||
    const check = "tail_preflight_4section"                                                                          // | || [A.2] PT_CHK    ||
    p, c := ClampTailBounds(0, 0)                                                                                    // | || [A.2] PT_CLM    ||
    if p != DefaultPairs || c != DefaultMaxChars {                                                                   // | || [A.2] PT_CLMC   ||
        msg := fmt.Sprintf("Sec 1 default clamp failed: (%d,%d)", p, c)                                              // | || [A.2] PT_CLMM   ||
        return CheckFail(SeverityCritical, ModuleIDTail, check, msg)                                                 // | || [A.2] PT_CLMF   ||
    }                                                                                                                // | || [A.2] PT_CLME   ||
    badTier := ClassifyExchangeTier(200) != "." || ClassifyExchangeTier(4100) != ". ." ||                            // | || [A.2] PT_TR1    ||
        ClassifyExchangeTier(6000) != ". . ."                                                                        // | || [A.2] PT_TR2    ||
    if badTier {                                                                                                     // | || [A.2] PT_TRC    ||
        return CheckFail(SeverityCritical, ModuleIDTail, check,                                                      // | || [A.2] PT_TF1    ||
            "Sec 1 exchange tier classification failed")                                                             // | || [A.2] PT_TF2    ||
    }                                                                                                                // | || [A.2] PT_TRE    ||
    badWeight := ClassifySessionWeight(1024, 0, 1) != WeightBandLight ||                                             // | || [A.2] PT_W1     ||
        ClassifySessionWeight(5*1024*1024, 0, 5) != WeightBandSweetSpot ||                                           // | || [A.2] PT_W2     ||
        ClassifySessionWeight(10*1024*1024, 0, 15) != WeightBandHopReady ||                                          // | || [A.2] PT_W3     ||
        ClassifySessionWeight(13*1024*1024, 0, 20) != WeightBandCrucibleHeavy                                        // | || [A.2] PT_W4     ||
    if badWeight {                                                                                                   // | || [A.2] PT_WC     ||
        return CheckFail(SeverityCritical, ModuleIDTail, check,                                                      // | || [A.2] PT_WF1    ||
            "Sec 1 session weight classification failed")                                                            // | || [A.2] PT_WF2    ||
    }                                                                                                                // | || [A.2] PT_WE     ||
    var emptyBuf strings.Builder                                                                                     // | || [A.2] PT_EB     ||
    tempDir, err := os.MkdirTemp("", "cpisi-tail-preflight-*")                                                       // | || [A.2] PT_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PT_TERR   ||
        return CheckFail(SeverityFatal, ModuleIDTail, check, fmt.Sprintf("tempdir failed: %v", err))                 // | || [A.2] PT_TRET   ||
    }                                                                                                                // | || [A.2] PT_TE     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PT_DEF    ||
    absentOpts := TailOptions{BrainDir: filepath.Join(tempDir, "absent")}                                            // | || [A.2] PT_S2O    ||
    if err := RunTail(absentOpts, &emptyBuf); err != nil {                                                           // | || [A.2] PT_S2     ||
        msg := fmt.Sprintf("Sec 2 missing brain failed: %v", err)                                                    // | || [A.2] PT_S2M    ||
        return CheckFail(SeverityCritical, ModuleIDTail, check, msg)                                                 // | || [A.2] PT_S2F    ||
    }                                                                                                                // | || [A.2] PT_S2E    ||
    if strings.TrimSpace(emptyBuf.String()) != "NO_PRIOR_TRANSCRIPT_FOUND" {                                         // | || [A.2] PT_S2C    ||
        return CheckFail(SeverityCritical, ModuleIDTail, check,                                                      // | || [A.2] PT_S2CF1  ||
            "Sec 2 unexpected empty brain notice")                                                                   // | || [A.2] PT_S2CF2  ||
    }                                                                                                                // | || [A.2] PT_S2CE   ||
    hiP, hiC := ClampTailBounds(999, 999999)                                                                         // | || [A.2] PT_HI     ||
    loP, loC := ClampTailBounds(-5, 5)                                                                               // | || [A.2] PT_LO     ||
    if hiP != MaxPairsCap || hiC != MaxCharsCap || loP != DefaultPairs || loC != MinCharsFloor {                     // | || [A.2] PT_S3C    ||
        return CheckFail(SeverityCritical, ModuleIDTail, check,                                                      // | || [A.2] PT_S3F1   ||
            "Sec 3 hard ceiling clamp violated")                                                                     // | || [A.2] PT_S3F2   ||
    }                                                                                                                // | || [A.2] PT_S3E    ||
    logDir := filepath.Join(tempDir, "prior-sess", ".system_generated", "logs")                                      // | || [A.2] PT_LD     ||
    if err := os.MkdirAll(logDir, 0o755); err != nil {                                                               // | || [A.2] PT_MK     ||
        return CheckFail(SeverityFatal, ModuleIDTail, check, err.Error())                                            // | || [A.2] PT_MKF    ||
    }                                                                                                                // | || [A.2] PT_MKE    ||
    huge := `{"step_index":0,"type":"USER_INPUT","created_at":"2026-11-20T00:00:00Z","content":"` +                  // | || [A.2] PT_HG1    ||
        strings.Repeat("A", 75000) + "\"}\n"                                                                         // | || [A.2] PT_HG2    ||
    trPath := filepath.Join(logDir, "transcript.jsonl")                                                              // | || [A.2] PT_WFP    ||
    if err := os.WriteFile(trPath, []byte(huge), 0o644); err != nil {                                                // | || [A.2] PT_WF     ||
        return CheckFail(SeverityFatal, ModuleIDTail, check, err.Error())                                            // | || [A.2] PT_WFF    ||
    }                                                                                                                // | || [A.2] PT_WFE    ||
    var outBuf strings.Builder                                                                                       // | || [A.2] PT_OB     ||
    if err := RunTail(TailOptions{BrainDir: tempDir, Pairs: 1, MaxChars: 80}, &outBuf); err != nil {                 // | || [A.2] PT_S4     ||
        msg := fmt.Sprintf("Sec 4 huge-line RunTail failed: %v", err)                                                // | || [A.2] PT_S4M    ||
        return CheckFail(SeverityCritical, ModuleIDTail, check, msg)                                                 // | || [A.2] PT_S4F    ||
    }                                                                                                                // | || [A.2] PT_S4E    ||
    if !strings.Contains(outBuf.String(), "... [TRUNCATED]") {                                                       // | || [A.2] PT_TRNC   ||
        return CheckFail(SeverityCritical, ModuleIDTail, check,                                                      // | || [A.2] PT_TR1F   ||
            "Sec 4 RunTail failed to truncate huge record")                                                          // | || [A.2] PT_TR2F   ||
    }                                                                                                                // | || [A.2] PT_TRNE   ||
    cliTemp := filepath.Join(tempDir, "cli-brain")                                                                   // | || [A.2] PT_CT     ||
    cliLogDir := filepath.Join(cliTemp, "cli-sess", ".system_generated", "logs")                                     // | || [A.2] PT_CLD    ||
    if err := os.MkdirAll(cliLogDir, 0o755); err != nil {                                                            // | || [A.2] PT_CMK    ||
        return CheckFail(SeverityFatal, ModuleIDTail, check, err.Error())                                            // | || [A.2] PT_CMKF   ||
    }                                                                                                                // | || [A.2] PT_CMKE   ||
    cliLog := filepath.Join(cliLogDir, "transcript.jsonl")                                                           // | || [A.2] PT_CLF    ||
    if err := os.WriteFile(cliLog, []byte(huge), 0o644); err != nil {                                                // | || [A.2] PT_CWF    ||
        return CheckFail(SeverityFatal, ModuleIDTail, check, err.Error())                                            // | || [A.2] PT_CWFF   ||
    }                                                                                                                // | || [A.2] PT_CWFE   ||
    merged, err := DiscoverMultiBrainTranscripts(tempDir, cliTemp, "")                                               // | || [A.2] PT_MG     ||
    if err != nil || len(merged) != 2 {                                                                              // | || [A.2] PT_MGC    ||
        msg := fmt.Sprintf("Sec 4 dual-brain merge failed: len=%d err=%v", len(merged), err)                         // | || [A.2] PT_MGM    ||
        return CheckFail(SeverityCritical, ModuleIDTail, check, msg)                                                 // | || [A.2] PT_MGF    ||
    }                                                                                                                // | || [A.2] PT_MGE    ||
    return CheckPass(ModuleIDTail, check,                                                                            // | || [A.2] PT_OK1    ||
        "Transfer_Session tail reader passed all 4 micro gates (>64KB streaming & caps).")                         // ==| || [A.2] PT_OK2    ||
}                                                                                                                    // | || [A.2] FN_PTE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `TailTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.          | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`TailStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.        | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyTailCalipers`, `PreflightTail` & `TailProtocolStatus` cleanly.                      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// TailTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                             // | || [A.3] DOC_TG    ||
func TailTriadGate(st *ExchangeStats) TailStatusCode {                                                               // | || [A.3] FN_TG     ||
    if !VerifyTailCalipers() || !PreflightTail().IsPass() {                                                          // | || [A.3] TG_WIRE   ||
        return TailStatusHalt                                                                                        // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return TailProtocolStatus(st)                                                                                  // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_tail@R10 | A.3=tail_triad_gate@R15 | A.4=tail_test@R5               | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-2 tail reader cleanly to `tests/unit/substrate/tail_test.go` under `-race`.             | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `tail_test.go` Command & Scope ] - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestTail`      | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildTailFlightCard + IsTailReady)       | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `TailProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.        | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildTailProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.    | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildTailProofSheet synthesizes a 16-byte TailProofSheet once (1x) across Sec 1..Sec 4.                           // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= TailStatusAwait (0).                  // | || [A.5] DOC_PS2   ||
func BuildTailProofSheet(st *ExchangeStats) TailProofSheet {                                                         // | || [A.5] FN_PS     ||
    s1 := int8(TailStatusRollback)                                                                                   // | || [A.5] PS_S1A    ||
    if VerifyTailCalipers() {                                                                                        // | || [A.5] PS_S1B    ||
        s1 = int8(TailStatusProceed)                                                                                 // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(TailStatusRollback)                                                                                   // | || [A.5] PS_S2A    ||
    if PreflightTail().IsPass() {                                                                                    // | || [A.5] PS_S2B    ||
        s2 = int8(TailStatusProceed)                                                                                 // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(TailProtocolStatus(st))                                                                               // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(TailStatusHalt)                                                                                    // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(TailStatusAwait) {                                                                                 // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(TailStatusRollback)                                                                             // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(TailStatusProceed)                                                                           // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(TailStatusHalt) {                                                                           // | || [A.5] PS_VLD    ||
        validity = int8(TailStatusHalt)                                                                              // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(TailStatusRollback)                                                                            // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(TailStatusProceed)                                                                          // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(TailStatusAwait) {                                                               // | || [A.5] PS_SDD    ||
        soundness = int8(TailStatusAwait)                                                                            // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := TailErrFault                                                                                              // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(TailStatusAwait) {                                                                      // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = TailErrOk                                                                                              // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(TailStatusHalt) {                                                                           // | || [A.5] PS_HLT    ||
        esc = TailErrTripwire                                                                                        // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return TailProofSheet{                                                                                           // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                                // | || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies >64 KiB log streaming, clamps, and empty dirs cleanly inside a temp sandbox.  : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifyTailCalipers()`, `PreflightTail()`, `TailTriadGate()`, and the      : || [A.6] INTERMED  ||
// ||   :   16B `BuildTailProofSheet()` cleanly under `go_audit.pkg` with zero side effects on live brain logs.         : || [A.6] INTERMED+ ||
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
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | Tail Flight Card & V2 3rd Key      | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-2 Sandwich Flight Card, Commit Gate & 3rd Key (`tail.go`).    | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildTailFlightCard`, `ExecuteTailProcedure`, `IsTailReady`.    | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `TailModuleID`, `TailSealed` & Block 4 A.5 proof ref.            | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitTail`, `CommitTail` & `@closing_contract`.             | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildTailProofSheet` once (1x), stamps `TailFlightCard` & exposes readiness probes.   | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no tail telemetry commits until Block 4 clears `>= TailStatusAwait`.     | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildTailFlightCard`, `ExecuteTailProcedure`, `IsTailReady` & `TailStatusLabel`.                   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildTailFlightCard populates a TailFlightCard once (1x) from Block 4 A.5 Proof Sheet.                            // | || [C.1] DOC_FC    ||
func BuildTailFlightCard(st *ExchangeStats) TailFlightCard {                                                         // | || [C.1] FN_FC     ||
    ps := BuildTailProofSheet(st)                                                                                    // | || [C.1] FC_GATE   ||
    card := TailFlightCard{                                                                                          // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteTailProcedure gates ExchangeStats validation once (1x) via Block 4 A.5 Proof Sheet.                        // | || [C.1] DOC_EX    ||
func ExecuteTailProcedure(st *ExchangeStats) (ExchangeStats, error) {                                                // | || [C.1] FN_EX     ||
    ps := BuildTailProofSheet(st)                                                                                    // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return ExchangeStats{}, ErrTailPrecondition                                                                  // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if st == nil {                                                                                                   // | || [C.1] NIL_CHK   ||
        return ExchangeStats{}, nil                                                                                  // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *st, nil                                                                                                  // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsTailReady reports whether substrate/tail passes its 4-section Proof Sheet (1x).                                 // | || [C.1] DOC_RDY   ||
func IsTailReady() bool {                                                                                            // | || [C.1] FN_RDY    ||
    return BuildTailProofSheet(nil).EarnedBaton != 0                                                                 // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// TailStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                             // | || [C.1] DOC_STS   ||
func TailStatusLabel() string {                                                                                      // | || [C.1] FN_STS    ||
    if IsTailReady() {                                                                                               // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified bounded tail reader with >64 KiB JSONL streaming and dual-brain merge )    | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil stats standby holds calmly at rest ahead of prior-session tail peek )           | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Empty session ID or negative step count caught cleanly without panic )              | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken tail caliper or tempdir preflight failure locks Layer-2 closed )             | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectTailRailLabel projects a TailFlightCard onto its Double-Rail posture label string.                         // | || [C.2] DOC_PRL   ||
func ProjectTailRailLabel(card TailFlightCard) string {                                                              // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(TailStatusHalt) {                                                  // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(TailStatusRollback) {                                                                    // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(TailStatusAwait) {                                                                       // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectTailTryte5 projects a TailFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                    // | || [C.2] DOC_PT5   ||
func ProjectTailTryte5(card TailFlightCard) uint8 {                                                                  // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(TailStatusHalt) {                                                  // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(TailStatusRollback) {                                                                    // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(TailStatusAwait) {                                                                       // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `TailModuleID` matching Block 1 `@id` and `TailSealed` earned joint baton constant.       | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// TailModuleID publishes the dot-separated module identity matching Block 1 @id.                                    // | || [C.3] DOC_ID    ||
const TailModuleID string = "cog.agent.tools.cpi_si_cli.tail"                                                        // | || [C.3] SEAL_ID   ||
// TailSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                              // | || [C.3] DOC_SLD   ||
const TailSealed uint32 = 1                                                                                        // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitTail` / `CommitTail` and declares `@closing_contract`.            | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures tail cards commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.             | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitTail` checks POD pins in O(1); `CommitTail` returns `(TailFlightCard, error)`.            | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitTail returns true strictly when card satisfies Commit Law invariants cleanly.                            // | || [C.4] DOC_CAN   ||
func CanCommitTail(card TailFlightCard) bool {                                                                       // | || [C.4] FN_CAN    ||
    return TailSealed == 1 && TailModuleID != "" &&                                                                  // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(TailStatusAwait) && card.Reserved == 0                           // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitTail verifies CanCommitTail before returning the verified TailFlightCard cleanly.                           // | || [C.4] DOC_CMT   ||
func CommitTail(card TailFlightCard) (TailFlightCard, error) {                                                       // | || [C.4] FN_CMT    ||
    if !CanCommitTail(card) {                                                                                        // | || [C.4] CMT_CHK   ||
        return TailFlightCard{}, ErrTailPrecondition                                                                 // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms session-transfer reading is ready and safely clamped under 4 KiB.             : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsTailReady()`,    : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-2 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `TailModuleID`, `TailSealed`, `TailFlightCard` & derived ALGO-02 V2 3rd key cleanly.                        : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; TailFlightCard commits live.       : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil stats standby holds calmly at rest ahead of tail peek.                 : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches malformed stats cleanly.   : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken tail caliper or failed PreflightTail locks Layer-2 closed.          : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Numbers 4:30 (open:WEB) [C15.128[00+-+]]                                                 : || [C.5] THIRD_REF ||
// ||   :   "from thirty years old and upward even to fifty years old shall you number them, everyone who enters on     : || [C.5] THIRD_TXT ||
// ||   :   the service, to do the work of the Tent of Meeting."                                                        : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
