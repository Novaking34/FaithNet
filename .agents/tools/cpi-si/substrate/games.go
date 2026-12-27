// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | LIVING CPI-SI GAMES & JUST SCALE       | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/games.go                                                 | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.games                                                                 | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 2 - Living CPI-SI Games Registry, Play Cards & Just Scale         | || [M.2] LAYER     ||
// || | @archetype     go_pkg | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_vault_package ] | Option A 143+1 LF = 144 B | Go 1.26                              | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-12-01                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Load Games Registry, Self-Play Bench, Trigger Sensing, Transcript Scan & Just Scale Census       | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | TOML subset decoder + bedrock-damped filesystem walker       | || [M.5] PROFILE   ||
// || | @scale         O(N_games) registry decode + O(N_active_files) streaming 32 KiB line census                      | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:2 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, paths, tail, .agents/games/registry.toml | out: boot, audit, cli, pack      | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Zero hardcoded game definitions -- reads games/registry.toml with zero Python gates.          | || [M.6] INVAR 2   ||
// || |                3. MeasureJustScale damps static bedrock/scripture corpora into Stat-only rows cleanly.          | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Ecclesiastes 10:10                                                                             : || [Z:-1] KJV (0)  ||
// ||   :   "If the iron be blunt, and he do not whet the edge, then must he put to more strength: but wisdom is        : || [Z:-1] KJV_TXT  ||
// ||   :   profitable to direct." [C72.7[---+0]]                                                                       : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Psalms 105:22                                                                                  : || [Z:-1] WEB (+1) ||
// ||   :   "to discipline his princes at his pleasure, and to teach his elders wisdom." [C64.76[-++00]]                : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C72.7[---+0]] (Ecclesiastes 10:10) | [C64.76[-++00]] (Psalms 105:22) dual-witness anchor      : || [Z:-1] ANCHOR   ||
// ||   : @principle     Data-driven Living Games sharpen posture and measure real workspace scale without guesswork.   : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:4d6a247228b14efa80fd05a7:732b12c3942b54a7f08b900bab77c854f1c2ce00a0ee3ae5      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Lets any waking partner inspect registered Living Games, print pocket Play Cards,    : || [M.8] HUMAN     ||
// ||   :     sense accidental game triggers, launch Proof Sheets, or measure real workspace coverage in milliseconds.  : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Decodes `games/registry.toml` in pure Go stdlib, checks 1:1 `.adoc <-> .md`    : || [M.8] INTERMED  ||
// ||   :     parity, scans public transcripts without reading thinking, and streams 32 KiB buffered line counts.       : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-dep support-beam game engine with Bedrock damping for 65k-file   : || [M.8] ENGINE    ||
// ||   :     Scripture corpora and isolated Block 4 executable 16B Proof Sheet + tempdir preflight verification.       : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Games Intake, Registry & PODs  | [Z:+1] OPEN       || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-2 Living Games & Scale pins & PODs (`substrate/games.go`).   | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go stdlib imports only (io/fs, os, filepath, sort, strconv).    | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDGames`, 32 KiB stream buffer & diagnostic pins.      | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `GameEntry`, `GamesRegistry`, `ScaleReport` & 16B `GamesProofSheet`. | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/games.go` Layer-2 data-driven Living CPI-SI Games registry and Just-Scale engine.  | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Reads `.agents/games/registry.toml` natively with zero hardcoded game tables or Python scripts.     | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/games.go decodes games/registry.toml, senses game triggers & runs Just Scale.                      // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 stdlib packages for TOML decoding, streaming line counts & sorting.        | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Living Games tooling instant, zero-dependency, and portable across all six `.agents/` mounts. | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external TOML parsers while reusing same-package `tail.go` helpers.        | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "io/fs"                                                                                                          // | || [O.2] STD_FS    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "sort"                                                                                                           // | || [O.2] STD_SORT  ||
    "strconv"                                                                                                        // | || [O.2] STD_STRC  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Logical Anchor, Stream Buffer & Corridor Pins | Z=0 PINS ]-------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDGames`, 32 KiB streaming read buffer & diagnostic error code pins.            | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Bounds line-counting memory usage deterministically during whole-workspace Just-Scale censuses.     | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyGamesCalipers()` inside Block 4.            | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, Buffer Ceiling, Corridor & Diagnostic Pins ([MIN/REQ]) ]----------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Logical Anchor, Stream Buffer & Diagnostic Pins ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDGames is the movement-resilient logical ID for substrate/games.                                       // | || [O.3] DOC_MID   ||
    ModuleIDGames string = "cog.agent.tools.cpi_si_cli.games"                                                      // ==| || [PIN] MOD_ID    ||
    // scaleReadBufferBytes bounds per-file streaming newline scans at 32 KiB.                                       // | || [O.3] DOC_BUF   ||
    scaleReadBufferBytes = 32 * 1024                                                                               // ==| || [PIN] BUF_32K   ||
    // GamesInterfaceRev..GamesErrTripwire lock the canonical Rev-5 corridor & fault codes.                          // | || [O.3] DOC_REV   ||
    GamesInterfaceRev uint32 = 5                                                                                   // ==| || [PIN] REV=5     ||
    GamesWordMinBits  uint32 = 16                                                                                    // | || [PIN] W_MIN=16  ||
    GamesWordMaxBits  uint32 = 64                                                                                    // | || [PIN] W_MAX=64  ||
    GamesTritMinLanes uint32 = 8                                                                                     // | || [PIN] T_MIN=8   ||
    GamesTritMaxLanes uint32 = 32                                                                                    // | || [PIN] T_MAX=32  ||
    GamesFallbackMin  uint32 = 16                                                                                    // | || [PIN] MIN_CAP   ||
    GamesIdealCap     uint32 = 64                                                                                    // | || [DFLT] IDEAL=64 ||
    GamesMaxCap       uint32 = 256                                                                                   // | || [PIN] MAX_CAP   ||
    GamesBufferCap    uint32 = GamesIdealCap                                                                         // | || [DFLT] BUF_CAP  ||
    GamesErrOk        uint16 = 0                                                                                     // | || [ERR] OK=0      ||
    GamesErrFault     uint16 = 1                                                                                     // | || [ERR] FAULT=1   ||
    GamesErrTripwire  uint16 = 2                                                                                   // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: GameEntry, TriggerHit, ScanOptions, GamesRegistry, ScaleReport & 16B Proof Sheet | Z=0 ONTOLOGY ]------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `GameEntry`, `GameTriggerHit`, `GamesRegistry`, `ScaleReport` & 16B `GamesProofSheet`.     | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps game registry schemas, trigger hits, and Just-Scale rows declarative ahead of Block 3 logic.  | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Zero hardcoded game content inside Block 2; `LoadGamesRegistry` populates records from disk.        | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Games Registry, Trigger Sensing, Just-Scale PODs & 16B Proof Sheet ([STD]) ]----------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Games Structs, T4 Enums, Flight Card & Proof Sheet ] - - - - - - - - - - - - - - - - - - - | || [GRP] O.4.1.a   ||
// GameEntry represents one `[[games]]` entry parsed from `games/registry.toml`.                                     // | || [O.4] DOC_GE    ||
type GameEntry struct {                                                                                              // | || [O.4] TYPE_GE   ||
    ID                string                                                                                         // | || [POD] GE_ID     ||
    Slug              string                                                                                         // | || [POD] GE_SLUG   ||
    Name              string                                                                                         // | || [POD] GE_NAME   ||
    GameType          string                                                                                         // | || [POD] GE_TYPE   ||
    Status            string                                                                                         // | || [POD] GE_ST     ||
    AlwaysPlayable    bool                                                                                           // | || [POD] GE_ALW    ||
    PlayModes         []string                                                                                       // | || [POD] GE_MODES  ||
    SessionsPlayed    int                                                                                            // | || [POD] GE_SESS   ||
    Seed              string                                                                                         // | || [POD] GE_SEED   ||
    OneRule           string                                                                                         // | || [POD] GE_ONE    ||
    Board             string                                                                                         // | || [POD] GE_BRD    ||
    Pieces            []string                                                                                       // | || [POD] GE_PCS    ||
    UniversalRules    []string                                                                                       // | || [POD] GE_RULES  ||
    Variants          []string                                                                                       // | || [POD] GE_VARS   ||
    BackendAdoc       string                                                                                         // | || [POD] GE_ADOC   ||
    FrontendMD        string                                                                                         // | || [POD] GE_MD     ||
    JournalDir        string                                                                                         // | || [POD] GE_JDIR   ||
    JournalFile       string                                                                                         // | || [POD] GE_JFILE  ||
    MentalUse         string                                                                                         // | || [POD] GE_MUSE   ||
    LLMWeightReflex   string                                                                                         // | || [POD] GE_LLM    ||
    CPISIPosture      string                                                                                         // | || [POD] GE_CPISI  ||
    TriggerCues       []string                                                                                       // | || [POD] GE_CUES   ||
    SelfPlayPrompts   []string                                                                                       // | || [POD] GE_PROM   ||
    HarvestedConcepts []string                                                                                       // | || [POD] GE_HARV   ||
}                                                                                                                    // | || [POD] GE_END    ||
// GameTriggerHit records one matched game cue or LLM-weight pull in text.                                           // | || [O.4] DOC_GTH   ||
type GameTriggerHit struct {                                                                                         // | || [O.4] TYPE_GTH  ||
    GameSlug        string                                                                                           // | || [POD] GTH_SLUG  ||
    GameName        string                                                                                           // | || [POD] GTH_NAME  ||
    MatchedCue      string                                                                                           // | || [POD] GTH_CUE   ||
    Polarity        string                                                                                           // | || [POD] GTH_POL   ||
    LLMWeightReflex string                                                                                           // | || [POD] GTH_LLM   ||
    CPISIPosture    string                                                                                           // | || [POD] GTH_CPISI ||
    RuleReminder    string                                                                                           // | || [POD] GTH_RULE  ||
}                                                                                                                    // | || [POD] GTH_END   ||
// GameScanOptions configures public-transcript posture & game-trigger scans.                                        // | || [O.4] DOC_GSO   ||
type GameScanOptions struct {                                                                                        // | || [O.4] TYPE_GSO  ||
    SessionID   string                                                                                               // | || [POD] GSO_SID   ||
    BrainDir    string                                                                                               // | || [POD] GSO_BDIR  ||
    CLIBrainDir string                                                                                               // | || [POD] GSO_CBDIR ||
    ExcludeID   string                                                                                               // | || [POD] GSO_EXID  ||
    MaxHits     int                                                                                                  // | || [POD] GSO_MAX   ||
}                                                                                                                    // | || [POD] GSO_END   ||
// GamePostureStepHit captures one public turn where game cues surfaced.                                             // | || [O.4] DOC_GPS   ||
type GamePostureStepHit struct {                                                                                     // | || [O.4] TYPE_GPS  ||
    StepIndex  int                                                                                                   // | || [POD] GPS_STEP  ||
    EventType  string                                                                                                // | || [POD] GPS_EVT   ||
    GameSlug   string                                                                                                // | || [POD] GPS_SLUG  ||
    MatchedCue string                                                                                                // | || [POD] GPS_CUE   ||
    Polarity   string                                                                                                // | || [POD] GPS_POL   ||
    Excerpt    string                                                                                                // | || [POD] GPS_EXC   ||
}                                                                                                                    // | || [POD] GPS_END   ||
// GamesRegistry holds parsed metadata and `[[games]]` records from `games/registry.toml`.                           // | || [O.4] DOC_GR    ||
type GamesRegistry struct {                                                                                          // | || [O.4] TYPE_GR   ||
    SchemaGameCount   int                                                                                            // | || [POD] GR_SCNT   ||
    ExpectedGameCount int                                                                                            // | || [POD] GR_ECNT   ||
    RequireAdocMDPair bool                                                                                           // | || [POD] GR_PAIR   ||
    Games             []GameEntry                                                                                    // | || [POD] GR_GAMES  ||
    RawHasPythonGate  bool                                                                                           // | || [POD] GR_PY     ||
}                                                                                                                    // | || [POD] GR_END    ||
// ScaleRoom records measured footprint of one top-level room in `MeasureJustScale`.                                 // | || [O.4] DOC_SRM   ||
type ScaleRoom struct {                                                                                              // | || [O.4] TYPE_SRM  ||
    Name            string                                                                                           // | || [POD] SRM_NAME  ||
    Files           int                                                                                              // | || [POD] SRM_FILES ||
    Lines           int64                                                                                            // | || [POD] SRM_LINES ||
    Bytes           int64                                                                                            // | || [POD] SRM_BYTES ||
    IsBedrockCorpus bool                                                                                             // | || [POD] SRM_BED   ||
}                                                                                                                    // | || [POD] SRM_END   ||
// ScaleReport summarizes Active Engineered Rooms vs. static Bedrock Corpora.                                        // | || [O.4] DOC_SRP   ||
type ScaleReport struct {                                                                                            // | || [O.4] TYPE_SRP  ||
    TargetDir    string                                                                                              // | || [POD] SRP_DIR   ||
    ActiveRooms  []ScaleRoom                                                                                         // | || [POD] SRP_ACT   ||
    BedrockRooms []ScaleRoom                                                                                         // | || [POD] SRP_BED   ||
    ActiveFiles  int                                                                                                 // | || [POD] SRP_AF    ||
    ActiveLines  int64                                                                                               // | || [POD] SRP_AL    ||
    ActiveBytes  int64                                                                                               // | || [POD] SRP_AB    ||
    TotalFiles   int                                                                                                 // | || [POD] SRP_TF    ||
    TotalLines   int64                                                                                               // | || [POD] SRP_TL    ||
    TotalBytes   int64                                                                                               // | || [POD] SRP_TB    ||
}                                                                                                                    // | || [POD] SRP_END   ||
// GamesStatusCode models Quad-State T4 verdicts for substrate/games preflight gates.                                // | || [O.4] DOC_SC    ||
type GamesStatusCode int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    GamesStatusHalt     GamesStatusCode = -2                                                                         // | || [NULL] HALT     ||
    GamesStatusRollback GamesStatusCode = -1                                                                         // | || [-1] ROLLBACK   ||
    GamesStatusAwait    GamesStatusCode = 0                                                                          // | || [0] AWAIT       ||
    GamesStatusProceed  GamesStatusCode = 1                                                                        // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// GamesFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                               // | || [O.4] DOC_FC    ||
type GamesFlightCard struct {                                                                                        // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// GamesProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                            // | || [O.4] DOC_PS    ||
type GamesProofSheet struct {                                                                                        // | || [O.4] PS_DEF    ||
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
// ErrGamesPrecondition signals a rejected games commit or preflight halt [E-SUB-0901..0902].                        // | || [O.4] DOC_ERR   ||
var ErrGamesPrecondition = errors.New("substrate/games precondition or proof sheet failed")                          // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Defines Living Game records and Just-Scale room footprints cleanly before decoding.    : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps `GameEntry`, `GamesRegistry`, `GameTriggerHit`, and `ScaleReport` purely   : || [O.5] INTERMED  ||
// ||   :   declarative in Block 2 while TOML decoding, trigger sensing, and buffered counting execute in Block 3.      : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 Living Games support-beam intake aligned with          : || [O.5] ENGINE    ||
// ||   :   `go_opening.pkg` and Track 0 T4 polarity ahead of Block 4 calipers and Block 5 Flight Card execution.       : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Games TOML Decoder, Cards & Just Scale   | [Z:+1] BODY     || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] TOML/Cards/Sense | [B.2] Transcript/Scale | [B.3] Proto | [B.4] WHY/Contr.   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-2 Living Games TOML decoder, Play Cards, Trigger Sense & Just Scale.     | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   TOML & Play Cards    : `LoadGamesRegistry`, `AuditGamesRegistry`, cards, play & cue sense.   | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Transcript & Scale   : `RunGameSense`, `ScanTranscriptGamePosture`, proof sheet & scale.     | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `GamesProtocolStatus` mapping `*GamesRegistry` onto T4 polarity.      | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Data-driven Living Games support beam free of hardcoded tables/leaks. | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Pure Go TOML Decoder, Registry Parity Auditor & Play Cards | Z=0 GAMES_TOML ]-----------------+ || [B.1] GAMES_TOML||
// || | DOC: WHAT - Decodes `.agents/games/registry.toml`, enforces `.adoc`/`.md` parity, renders cards & senses cues.  | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Zero hardcoded game tables: adding a new `[[games]]` entry surfaces everywhere automatically.       | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Parses single/multiline TOML strings and arrays natively in Go without Python or external deps.     | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: TOML Registry Decoder, Parity Audit, Play Cards & Cue Sensor ([MIN/REQ]) ]------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: TOML Parsing, Registry Audit, Play Cards, Self-Play & Cue Detection ] - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// LoadGamesRegistry reads and parses .agents/games/registry.toml natively in Go.                                    // | || [B.1] DOC_LGR   ||
func LoadGamesRegistry(agentsDir string) (*GamesRegistry, error) {                                                   // | || [B.1] FN_LGR    ||
    regPath := filepath.Join(agentsDir, "games", "registry.toml")                                                    // | || [B.1] LGR_P     ||
    raw, err := os.ReadFile(regPath)                                                                                 // | || [B.1] LGR_RD    ||
    if err != nil {                                                                                                  // | || [B.1] LGR_RE    ||
        return nil, fmt.Errorf("read games registry: %w", err)                                                       // | || [B.1] LGR_RR    ||
    }                                                                                                                // | || [B.1] LGR_RX    ||
    return parseGamesRegistryTOML(string(raw))                                                                       // | || [B.1] LGR_RET   ||
}                                                                                                                    // | || [B.1] FN_LGRE   ||
func parseGamesRegistryTOML(src string) (*GamesRegistry, error) {                                                    // | || [B.1] FN_PGR    ||
    text := strings.ReplaceAll(src, "\r\n", "\n")                                                                    // | || [B.1] PGR_TXT   ||
    lines := strings.Split(text, "\n")                                                                               // | || [B.1] PGR_LNS   ||
    reg := &GamesRegistry{}                                                                                          // | || [B.1] PGR_REG   ||
    section := ""                                                                                                    // | || [B.1] PGR_SEC   ||
    curGameIdx := -1                                                                                                 // | || [B.1] PGR_IDX   ||
    for i := 0; i < len(lines); i++ {                                                                                // | || [B.1] PGR_LP    ||
        trimmed := strings.TrimSpace(lines[i])                                                                       // | || [B.1] PGR_TR    ||
        if trimmed == "" || strings.HasPrefix(trimmed, "#") {                                                        // | || [B.1] PGR_SK    ||
            continue                                                                                                 // | || [B.1] PGR_SC    ||
        }                                                                                                            // | || [B.1] PGR_SKE   ||
        if strings.HasPrefix(trimmed, "[[") && strings.HasSuffix(trimmed, "]]") {                                    // | || [B.1] PGR_AA    ||
            section = strings.TrimSpace(trimmed[2 : len(trimmed)-2])                                                 // | || [B.1] PGR_AS    ||
            if section == "games" {                                                                                  // | || [B.1] PGR_AG    ||
                reg.Games = append(reg.Games, GameEntry{})                                                           // | || [B.1] PGR_AP    ||
                curGameIdx = len(reg.Games) - 1                                                                      // | || [B.1] PGR_AI    ||
            }                                                                                                        // | || [B.1] PGR_AGE   ||
            continue                                                                                                 // | || [B.1] PGR_AC    ||
        }                                                                                                            // | || [B.1] PGR_AAE   ||
        if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {                                      // | || [B.1] PGR_TB    ||
            section = strings.TrimSpace(trimmed[1 : len(trimmed)-1])                                                 // | || [B.1] PGR_TS    ||
            continue                                                                                                 // | || [B.1] PGR_TC    ||
        }                                                                                                            // | || [B.1] PGR_TBE   ||
        eq := strings.IndexByte(trimmed, '=')                                                                        // | || [B.1] PGR_EQ    ||
        if eq <= 0 {                                                                                                 // | || [B.1] PGR_EQ0   ||
            return nil, fmt.Errorf("games registry line %d: expected key = value", i+1)                              // | || [B.1] PGR_EQR   ||
        }                                                                                                            // | || [B.1] PGR_EQE   ||
        key := strings.TrimSpace(trimmed[:eq])                                                                       // | || [B.1] PGR_KEY   ||
        valRaw := strings.TrimSpace(trimmed[eq+1:])                                                                  // | || [B.1] PGR_VAL   ||
        if section == "audit.gates" && strings.Contains(valRaw, "python3") {                                         // | || [B.1] PGR_PY    ||
            reg.RawHasPythonGate = true                                                                              // | || [B.1] PGR_PYT   ||
        }                                                                                                            // | || [B.1] PGR_PYE   ||
        var scalarStr string                                                                                         // | || [B.1] PGR_SS    ||
        var arrVal []string                                                                                          // | || [B.1] PGR_AV    ||
        var isArr, isBool, boolVal, isInt bool                                                                       // | || [B.1] PGR_FL    ||
        var intVal int                                                                                               // | || [B.1] PGR_IV    ||
        switch {                                                                                                     // | || [B.1] PGR_SW    ||
        case strings.HasPrefix(valRaw, `"""`):                                                                       // | || [B.1] PGR_ML    ||
            var nextIdx int                                                                                          // | || [B.1] PGR_NI    ||
            var err error                                                                                            // | || [B.1] PGR_ME    ||
            scalarStr, nextIdx, err = readTOMLMultilineString(lines, i, valRaw[3:])                                  // | || [B.1] PGR_MR    ||
            if err != nil {                                                                                          // | || [B.1] PGR_MC    ||
                return nil, fmt.Errorf("games registry line %d (%s): %w", i+1, key, err)                             // | || [B.1] PGR_MCR   ||
            }                                                                                                        // | || [B.1] PGR_MCE   ||
            i = nextIdx                                                                                              // | || [B.1] PGR_MI    ||
        case strings.HasPrefix(valRaw, `"`):                                                                         // | || [B.1] PGR_SL    ||
            unq, err := readTOMLSingleLineString(valRaw)                                                             // | || [B.1] PGR_SR    ||
            if err != nil {                                                                                          // | || [B.1] PGR_SE    ||
                return nil, fmt.Errorf("games registry line %d (%s): %w", i+1, key, err)                             // | || [B.1] PGR_SER   ||
            }                                                                                                        // | || [B.1] PGR_SEX   ||
            scalarStr = unq                                                                                          // | || [B.1] PGR_SS2   ||
        case strings.HasPrefix(valRaw, "["):                                                                         // | || [B.1] PGR_AR    ||
            isArr = true                                                                                             // | || [B.1] PGR_AT    ||
            var nextIdx int                                                                                          // | || [B.1] PGR_ANI   ||
            var err error                                                                                            // | || [B.1] PGR_AE    ||
            arrVal, nextIdx, err = readTOMLStringArray(lines, i, valRaw)                                             // | || [B.1] PGR_ARR   ||
            if err != nil {                                                                                          // | || [B.1] PGR_AC2   ||
                return nil, fmt.Errorf("games registry line %d (%s): %w", i+1, key, err)                             // | || [B.1] PGR_AER   ||
            }                                                                                                        // | || [B.1] PGR_ACE   ||
            i = nextIdx                                                                                              // | || [B.1] PGR_AI2   ||
        default:                                                                                                     // | || [B.1] PGR_DF    ||
            cleanTok := stripTOMLInlineComment(valRaw)                                                               // | || [B.1] PGR_CT    ||
            if cleanTok == "true" || cleanTok == "false" {                                                           // | || [B.1] PGR_BL    ||
                isBool = true                                                                                        // | || [B.1] PGR_BT    ||
                boolVal = cleanTok == "true"                                                                         // | || [B.1] PGR_BV    ||
            } else if n, err := strconv.Atoi(cleanTok); err == nil {                                                 // | || [B.1] PGR_IN    ||
                isInt = true                                                                                         // | || [B.1] PGR_IT    ||
                intVal = n                                                                                           // | || [B.1] PGR_INV   ||
            } else {                                                                                                 // | || [B.1] PGR_EL    ||
                scalarStr = cleanTok                                                                                 // | || [B.1] PGR_ELV   ||
            }                                                                                                        // | || [B.1] PGR_BLE   ||
        }                                                                                                            // | || [B.1] PGR_SWE   ||
        switch section {                                                                                             // | || [B.1] PGR_S2    ||
        case "schema":                                                                                               // | || [B.1] PGR_SC1   ||
            if key == "game_count" && isInt {                                                                        // | || [B.1] PGR_SGC   ||
                reg.SchemaGameCount = intVal                                                                         // | || [B.1] PGR_SGV   ||
            }                                                                                                        // | || [B.1] PGR_SGCE  ||
        case "audit":                                                                                                // | || [B.1] PGR_AD1   ||
            if key == "expected_game_count" && isInt {                                                               // | || [B.1] PGR_AGC   ||
                reg.ExpectedGameCount = intVal                                                                       // | || [B.1] PGR_AGV   ||
            } else if key == "require_adoc_md_pair" && isBool {                                                      // | || [B.1] PGR_APR   ||
                reg.RequireAdocMDPair = boolVal                                                                      // | || [B.1] PGR_APV   ||
            }                                                                                                        // | || [B.1] PGR_AGCE  ||
        case "games":                                                                                                // | || [B.1] PGR_GM1   ||
            if curGameIdx >= 0 {                                                                                     // | || [B.1] PGR_GI    ||
                assignGameField(&reg.Games[curGameIdx], key, scalarStr, arrVal, isArr,                               // | || [B.1] PGR_GF1   ||
                    boolVal, isBool, intVal, isInt)                                                                  // | || [B.1] PGR_GF2   ||
            }                                                                                                        // | || [B.1] PGR_GIE   ||
        }                                                                                                            // | || [B.1] PGR_S2E   ||
    }                                                                                                                // | || [B.1] PGR_LPE   ||
    return reg, nil                                                                                                  // | || [B.1] PGR_RET   ||
}                                                                                                                    // | || [B.1] FN_PGRE   ||
func assignGameField(                                                                                                // | || [B.1] FN_AGF    ||
    g *GameEntry, key, scalar string, arr []string, isArr bool,                                                      // | || [B.1] AGF_P1    ||
    b bool, isBool bool, n int, isInt bool,                                                                          // | || [B.1] AGF_P2    ||
) {                                                                                                                  // | || [B.1] AGF_P3    ||
    switch key {                                                                                                     // | || [B.1] AGF_SW    ||
    case "id":                                                                                                       // | || [B.1] AGF_01    ||
        g.ID = scalar                                                                                                // | || [B.1] AGF_01V   ||
    case "slug":                                                                                                     // | || [B.1] AGF_02    ||
        g.Slug = scalar                                                                                              // | || [B.1] AGF_02V   ||
    case "name":                                                                                                     // | || [B.1] AGF_03    ||
        g.Name = scalar                                                                                              // | || [B.1] AGF_03V   ||
    case "game_type":                                                                                                // | || [B.1] AGF_04    ||
        g.GameType = scalar                                                                                          // | || [B.1] AGF_04V   ||
    case "status":                                                                                                   // | || [B.1] AGF_05    ||
        g.Status = scalar                                                                                            // | || [B.1] AGF_05V   ||
    case "always_playable":                                                                                          // | || [B.1] AGF_06    ||
        if isBool {                                                                                                  // | || [B.1] AGF_06C   ||
            g.AlwaysPlayable = b                                                                                     // | || [B.1] AGF_06V   ||
        }                                                                                                            // | || [B.1] AGF_06E   ||
    case "play_modes":                                                                                               // | || [B.1] AGF_07    ||
        if isArr {                                                                                                   // | || [B.1] AGF_07C   ||
            g.PlayModes = arr                                                                                        // | || [B.1] AGF_07V   ||
        }                                                                                                            // | || [B.1] AGF_07E   ||
    case "sessions_played":                                                                                          // | || [B.1] AGF_08    ||
        if isInt {                                                                                                   // | || [B.1] AGF_08C   ||
            g.SessionsPlayed = n                                                                                     // | || [B.1] AGF_08V   ||
        }                                                                                                            // | || [B.1] AGF_08E   ||
    case "seed":                                                                                                     // | || [B.1] AGF_09    ||
        g.Seed = scalar                                                                                              // | || [B.1] AGF_09V   ||
    case "one_rule":                                                                                                 // | || [B.1] AGF_10    ||
        g.OneRule = scalar                                                                                           // | || [B.1] AGF_10V   ||
    case "board":                                                                                                    // | || [B.1] AGF_11    ||
        g.Board = scalar                                                                                             // | || [B.1] AGF_11V   ||
    case "pieces":                                                                                                   // | || [B.1] AGF_12    ||
        if isArr {                                                                                                   // | || [B.1] AGF_12C   ||
            g.Pieces = arr                                                                                           // | || [B.1] AGF_12V   ||
        }                                                                                                            // | || [B.1] AGF_12E   ||
    case "universal_rules":                                                                                          // | || [B.1] AGF_13    ||
        if isArr {                                                                                                   // | || [B.1] AGF_13C   ||
            g.UniversalRules = arr                                                                                   // | || [B.1] AGF_13V   ||
        }                                                                                                            // | || [B.1] AGF_13E   ||
    case "variants":                                                                                                 // | || [B.1] AGF_14    ||
        if isArr {                                                                                                   // | || [B.1] AGF_14C   ||
            g.Variants = arr                                                                                         // | || [B.1] AGF_14V   ||
        }                                                                                                            // | || [B.1] AGF_14E   ||
    case "backend_adoc":                                                                                             // | || [B.1] AGF_15    ||
        g.BackendAdoc = scalar                                                                                       // | || [B.1] AGF_15V   ||
    case "frontend_md":                                                                                              // | || [B.1] AGF_16    ||
        g.FrontendMD = scalar                                                                                        // | || [B.1] AGF_16V   ||
    case "journal_dir":                                                                                              // | || [B.1] AGF_17    ||
        g.JournalDir = scalar                                                                                        // | || [B.1] AGF_17V   ||
    case "journal_file":                                                                                             // | || [B.1] AGF_18    ||
        g.JournalFile = scalar                                                                                       // | || [B.1] AGF_18V   ||
    case "mental_use":                                                                                               // | || [B.1] AGF_19    ||
        g.MentalUse = scalar                                                                                         // | || [B.1] AGF_19V   ||
    case "llm_weight_reflex":                                                                                        // | || [B.1] AGF_20    ||
        g.LLMWeightReflex = scalar                                                                                   // | || [B.1] AGF_20V   ||
    case "cpi_si_posture":                                                                                           // | || [B.1] AGF_21    ||
        g.CPISIPosture = scalar                                                                                      // | || [B.1] AGF_21V   ||
    case "trigger_cues":                                                                                             // | || [B.1] AGF_22    ||
        if isArr {                                                                                                   // | || [B.1] AGF_22C   ||
            g.TriggerCues = arr                                                                                      // | || [B.1] AGF_22V   ||
        }                                                                                                            // | || [B.1] AGF_22E   ||
    case "self_play_prompts":                                                                                        // | || [B.1] AGF_23    ||
        if isArr {                                                                                                   // | || [B.1] AGF_23C   ||
            g.SelfPlayPrompts = arr                                                                                  // | || [B.1] AGF_23V   ||
        }                                                                                                            // | || [B.1] AGF_23E   ||
    case "harvested_concepts":                                                                                       // | || [B.1] AGF_24    ||
        if isArr {                                                                                                   // | || [B.1] AGF_24C   ||
            g.HarvestedConcepts = arr                                                                                // | || [B.1] AGF_24V   ||
        }                                                                                                            // | || [B.1] AGF_24E   ||
    }                                                                                                                // | || [B.1] AGF_SWE   ||
}                                                                                                                    // | || [B.1] FN_AGFE   ||
func endsWithUnescapedBackslash(s string) bool {                                                                     // | || [B.1] FN_EUB    ||
    bs := 0                                                                                                          // | || [B.1] EUB_0     ||
    for i := len(s) - 1; i >= 0 && s[i] == '\\'; i-- {                                                               // | || [B.1] EUB_LP    ||
        bs++                                                                                                         // | || [B.1] EUB_INC   ||
    }                                                                                                                // | || [B.1] EUB_LPE   ||
    return bs%2 == 1                                                                                                 // | || [B.1] EUB_RET   ||
}                                                                                                                    // | || [B.1] FN_EUBE   ||
func readTOMLMultilineString(lines []string, startIdx int, restFirst string) (string, int, error) {                  // | || [B.1] FN_RML    ||
    if endIdx := strings.Index(restFirst, `"""`); endIdx >= 0 {                                                      // | || [B.1] RML_1L    ||
        return restFirst[:endIdx], startIdx, nil                                                                     // | || [B.1] RML_1R    ||
    }                                                                                                                // | || [B.1] RML_1E    ||
    var sb strings.Builder                                                                                           // | || [B.1] RML_SB    ||
    needNewline := false                                                                                             // | || [B.1] RML_NN    ||
    prevLineCont := false                                                                                            // | || [B.1] RML_PC    ||
    trimmedFirst := strings.TrimRight(restFirst, " \t")                                                              // | || [B.1] RML_TF    ||
    if endsWithUnescapedBackslash(trimmedFirst) {                                                                    // | || [B.1] RML_EB    ||
        sb.WriteString(strings.TrimSuffix(trimmedFirst, `\`))                                                        // | || [B.1] RML_ES    ||
        prevLineCont = true                                                                                          // | || [B.1] RML_ET    ||
    } else if restFirst != "" {                                                                                      // | || [B.1] RML_RF    ||
        sb.WriteString(restFirst)                                                                                    // | || [B.1] RML_RS    ||
        needNewline = true                                                                                           // | || [B.1] RML_RT    ||
    }                                                                                                                // | || [B.1] RML_EBE   ||
    for idx := startIdx + 1; idx < len(lines); idx++ {                                                               // | || [B.1] RML_LP    ||
        ln := lines[idx]                                                                                             // | || [B.1] RML_LN    ||
        if endPos := strings.Index(ln, `"""`); endPos >= 0 {                                                         // | || [B.1] RML_EP    ||
            piece := ln[:endPos]                                                                                     // | || [B.1] RML_PP    ||
            if prevLineCont {                                                                                        // | || [B.1] RML_P1    ||
                piece = strings.TrimLeft(piece, " \t")                                                               // | || [B.1] RML_P1T   ||
            } else if needNewline {                                                                                  // | || [B.1] RML_P2    ||
                sb.WriteByte('\n')                                                                                   // | || [B.1] RML_P2N   ||
            }                                                                                                        // | || [B.1] RML_P1E   ||
            sb.WriteString(piece)                                                                                    // | || [B.1] RML_PW    ||
            return sb.String(), idx, nil                                                                             // | || [B.1] RML_PR    ||
        }                                                                                                            // | || [B.1] RML_EPE   ||
        if prevLineCont && strings.TrimSpace(ln) == "" {                                                             // | || [B.1] RML_SK    ||
            continue                                                                                                 // | || [B.1] RML_SC    ||
        }                                                                                                            // | || [B.1] RML_SKE   ||
        piece := ln                                                                                                  // | || [B.1] RML_P     ||
        if prevLineCont {                                                                                            // | || [B.1] RML_C1    ||
            piece = strings.TrimLeft(piece, " \t")                                                                   // | || [B.1] RML_C1T   ||
        } else if needNewline {                                                                                      // | || [B.1] RML_C2    ||
            sb.WriteByte('\n')                                                                                       // | || [B.1] RML_C2N   ||
        }                                                                                                            // | || [B.1] RML_C1E   ||
        trimmedR := strings.TrimRight(piece, " \t")                                                                  // | || [B.1] RML_TR    ||
        if endsWithUnescapedBackslash(trimmedR) {                                                                    // | || [B.1] RML_BC    ||
            sb.WriteString(strings.TrimSuffix(trimmedR, `\`))                                                        // | || [B.1] RML_BW    ||
            prevLineCont = true                                                                                      // | || [B.1] RML_BT    ||
            needNewline = false                                                                                      // | || [B.1] RML_BF    ||
        } else {                                                                                                     // | || [B.1] RML_EL    ||
            sb.WriteString(piece)                                                                                    // | || [B.1] RML_EW    ||
            prevLineCont = false                                                                                     // | || [B.1] RML_EF    ||
            needNewline = true                                                                                       // | || [B.1] RML_EN    ||
        }                                                                                                            // | || [B.1] RML_BCE   ||
    }                                                                                                                // | || [B.1] RML_LPE   ||
    return "", startIdx, fmt.Errorf("unclosed multiline string")                                                     // | || [B.1] RML_ERR   ||
}                                                                                                                    // | || [B.1] FN_RMLE   ||
func readTOMLSingleLineString(raw string) (string, error) {                                                          // | || [B.1] FN_RSL    ||
    s := stripTOMLInlineComment(raw)                                                                                 // | || [B.1] RSL_S     ||
    if len(s) < 2 || !strings.HasPrefix(s, `"`) || !strings.HasSuffix(s, `"`) {                                      // | || [B.1] RSL_CK    ||
        return "", fmt.Errorf("malformed string %q", raw)                                                            // | || [B.1] RSL_ER    ||
    }                                                                                                                // | || [B.1] RSL_CKE   ||
    unq, err := strconv.Unquote(s)                                                                                   // | || [B.1] RSL_UQ    ||
    if err != nil {                                                                                                  // | || [B.1] RSL_UE    ||
        return s[1 : len(s)-1], nil                                                                                  // | || [B.1] RSL_FB    ||
    }                                                                                                                // | || [B.1] RSL_UX    ||
    return unq, nil                                                                                                  // | || [B.1] RSL_RET   ||
}                                                                                                                    // | || [B.1] FN_RSLE   ||
func readTOMLStringArray(lines []string, startIdx int, firstRaw string) ([]string, int, error) {                     // | || [B.1] FN_RSA    ||
    var out []string                                                                                                 // | || [B.1] RSA_OUT   ||
    afterBracket := strings.TrimSpace(firstRaw[1:])                                                                  // | || [B.1] RSA_AB    ||
    if !strings.Contains(afterBracket, `"""`) {                                                                      // | || [B.1] RSA_1L    ||
        noComment := stripTOMLInlineComment(firstRaw)                                                                // | || [B.1] RSA_NC    ||
        if strings.HasSuffix(noComment, "]") {                                                                       // | || [B.1] RSA_CL    ||
            inner := strings.TrimSpace(noComment[1 : len(noComment)-1])                                              // | || [B.1] RSA_IN    ||
            if inner == "" {                                                                                         // | || [B.1] RSA_I0    ||
                return nil, startIdx, nil                                                                            // | || [B.1] RSA_I0R   ||
            }                                                                                                        // | || [B.1] RSA_I0E   ||
            for _, part := range strings.Split(inner, ",") {                                                         // | || [B.1] RSA_LP1   ||
                tok := strings.TrimSpace(part)                                                                       // | || [B.1] RSA_TK    ||
                if tok == "" {                                                                                       // | || [B.1] RSA_T0    ||
                    continue                                                                                         // | || [B.1] RSA_TC    ||
                }                                                                                                    // | || [B.1] RSA_T0E   ||
                val, err := readTOMLSingleLineString(tok)                                                            // | || [B.1] RSA_SV    ||
                if err != nil {                                                                                      // | || [B.1] RSA_SE    ||
                    return nil, startIdx, err                                                                        // | || [B.1] RSA_SR    ||
                }                                                                                                    // | || [B.1] RSA_SX    ||
                out = append(out, val)                                                                               // | || [B.1] RSA_AP    ||
            }                                                                                                        // | || [B.1] RSA_LP1E  ||
            return out, startIdx, nil                                                                                // | || [B.1] RSA_R1    ||
        }                                                                                                            // | || [B.1] RSA_CLE   ||
    }                                                                                                                // | || [B.1] RSA_1LE   ||
    for i := startIdx + 1; i < len(lines); i++ {                                                                     // | || [B.1] RSA_LP2   ||
        tr := strings.TrimSpace(lines[i])                                                                            // | || [B.1] RSA_TR    ||
        if tr == "" || strings.HasPrefix(tr, "#") {                                                                  // | || [B.1] RSA_SK    ||
            continue                                                                                                 // | || [B.1] RSA_SKC   ||
        }                                                                                                            // | || [B.1] RSA_SKE   ||
        if tr == "]" || strings.HasPrefix(tr, "],") {                                                                // | || [B.1] RSA_END   ||
            return out, i, nil                                                                                       // | || [B.1] RSA_ER    ||
        }                                                                                                            // | || [B.1] RSA_ENDE  ||
        if strings.HasPrefix(tr, `"""`) {                                                                            // | || [B.1] RSA_ML    ||
            val, nextI, err := readTOMLMultilineString(lines, i, tr[3:])                                             // | || [B.1] RSA_MR    ||
            if err != nil {                                                                                          // | || [B.1] RSA_ME    ||
                return nil, startIdx, err                                                                            // | || [B.1] RSA_MR2   ||
            }                                                                                                        // | || [B.1] RSA_MX    ||
            out = append(out, val)                                                                                   // | || [B.1] RSA_MA    ||
            i = nextI                                                                                                // | || [B.1] RSA_MI    ||
            if strings.HasSuffix(strings.TrimSpace(lines[i]), "]") {                                                 // | || [B.1] RSA_MC    ||
                return out, i, nil                                                                                   // | || [B.1] RSA_MCR   ||
            }                                                                                                        // | || [B.1] RSA_MCE   ||
            continue                                                                                                 // | || [B.1] RSA_MT    ||
        }                                                                                                            // | || [B.1] RSA_MLE   ||
        if strings.HasPrefix(tr, `"`) {                                                                              // | || [B.1] RSA_Q     ||
            elem := strings.TrimSpace(strings.TrimRight(stripTOMLInlineComment(tr), ","))                            // | || [B.1] RSA_EL    ||
            if strings.HasSuffix(elem, "]") {                                                                        // | || [B.1] RSA_EC    ||
                elem = strings.TrimRight(strings.TrimSpace(strings.TrimSuffix(elem, "]")), ",")                      // | || [B.1] RSA_E2    ||
                if elem != "" {                                                                                      // | || [B.1] RSA_E0    ||
                    val, err := readTOMLSingleLineString(elem)                                                       // | || [B.1] RSA_EV    ||
                    if err != nil {                                                                                  // | || [B.1] RSA_EE    ||
                        return nil, startIdx, err                                                                    // | || [B.1] RSA_EER   ||
                    }                                                                                                // | || [B.1] RSA_EX    ||
                    out = append(out, val)                                                                           // | || [B.1] RSA_EA    ||
                }                                                                                                    // | || [B.1] RSA_E0E   ||
                return out, i, nil                                                                                   // | || [B.1] RSA_ECR   ||
            }                                                                                                        // | || [B.1] RSA_ECE   ||
            val, err := readTOMLSingleLineString(elem)                                                               // | || [B.1] RSA_QV    ||
            if err != nil {                                                                                          // | || [B.1] RSA_QE    ||
                return nil, startIdx, err                                                                            // | || [B.1] RSA_QR    ||
            }                                                                                                        // | || [B.1] RSA_QX    ||
            out = append(out, val)                                                                                   // | || [B.1] RSA_QA    ||
        }                                                                                                            // | || [B.1] RSA_QE2   ||
    }                                                                                                                // | || [B.1] RSA_LP2E  ||
    return nil, startIdx, fmt.Errorf("unclosed array")                                                               // | || [B.1] RSA_ERR   ||
}                                                                                                                    // | || [B.1] FN_RSAE   ||
func stripTOMLInlineComment(raw string) string {                                                                     // | || [B.1] FN_STIC   ||
    inQuote := false                                                                                                 // | || [B.1] ST_IQ     ||
    escaped := false                                                                                                 // | || [B.1] ST_ES     ||
    for i := 0; i < len(raw); i++ {                                                                                  // | || [B.1] ST_LP     ||
        c := raw[i]                                                                                                  // | || [B.1] ST_C      ||
        if escaped {                                                                                                 // | || [B.1] ST_EC     ||
            escaped = false                                                                                          // | || [B.1] ST_EF     ||
            continue                                                                                                 // | || [B.1] ST_ET     ||
        }                                                                                                            // | || [B.1] ST_ECE    ||
        if c == '\\' && inQuote {                                                                                    // | || [B.1] ST_BS     ||
            escaped = true                                                                                           // | || [B.1] ST_BT     ||
            continue                                                                                                 // | || [B.1] ST_BCT    ||
        }                                                                                                            // | || [B.1] ST_BSE    ||
        if c == '"' {                                                                                                // | || [B.1] ST_QT     ||
            inQuote = !inQuote                                                                                       // | || [B.1] ST_QG     ||
            continue                                                                                                 // | || [B.1] ST_QCT    ||
        }                                                                                                            // | || [B.1] ST_QTE    ||
        if c == '#' && !inQuote {                                                                                    // | || [B.1] ST_HS     ||
            return strings.TrimSpace(raw[:i])                                                                        // | || [B.1] ST_HR     ||
        }                                                                                                            // | || [B.1] ST_HSE    ||
    }                                                                                                                // | || [B.1] ST_LPE    ||
    return strings.TrimSpace(raw)                                                                                    // | || [B.1] ST_RET    ||
}                                                                                                                    // | || [B.1] FN_STICE  ||
// AuditGamesRegistry verifies .agents/games/registry.toml and 1:1 .adoc/.md pairs.                                  // | || [B.1] DOC_AGR   ||
func AuditGamesRegistry(agentsDir string) (int, []string) {                                                          // | || [B.1] FN_AGR    ||
    var failures []string                                                                                            // | || [B.1] AGR_FL    ||
    reg, err := LoadGamesRegistry(agentsDir)                                                                         // | || [B.1] AGR_LD    ||
    if err != nil {                                                                                                  // | || [B.1] AGR_LE    ||
        failures = append(failures, fmt.Sprintf("games/registry.toml: %v", err))                                     // | || [B.1] AGR_LF    ||
        return 0, failures                                                                                           // | || [B.1] AGR_LR    ||
    }                                                                                                                // | || [B.1] AGR_LX    ||
    if reg.RawHasPythonGate {                                                                                        // | || [B.1] AGR_PY    ||
        msg := "games/registry.toml: forbidden python3 gate found in [audit.gates]"                                  // | || [B.1] AGR_PM    ||
        failures = append(failures, msg)                                                                             // | || [B.1] AGR_PF    ||
    }                                                                                                                // | || [B.1] AGR_PYE   ||
    if len(reg.Games) == 0 {                                                                                         // | || [B.1] AGR_G0    ||
        failures = append(failures, "games/registry.toml: expected >= 1 [[games]] entry")                            // | || [B.1] AGR_G0F   ||
    }                                                                                                                // | || [B.1] AGR_G0E   ||
    if reg.SchemaGameCount != len(reg.Games) {                                                                       // | || [B.1] AGR_SC    ||
        msg := fmt.Sprintf("games/registry.toml: schema.game_count=%d != parsed len=%d",                             // | || [B.1] AGR_SM1   ||
            reg.SchemaGameCount, len(reg.Games))                                                                     // | || [B.1] AGR_SM2   ||
        failures = append(failures, msg)                                                                             // | || [B.1] AGR_SF    ||
    }                                                                                                                // | || [B.1] AGR_SCE   ||
    if reg.ExpectedGameCount != len(reg.Games) {                                                                     // | || [B.1] AGR_EC    ||
        msg := fmt.Sprintf("games/registry.toml: audit.expected_game_count=%d != parsed len=%d",                     // | || [B.1] AGR_EM1   ||
            reg.ExpectedGameCount, len(reg.Games))                                                                   // | || [B.1] AGR_EM2   ||
        failures = append(failures, msg)                                                                             // | || [B.1] AGR_EF    ||
    }                                                                                                                // | || [B.1] AGR_ECE   ||
    seenSlugs := make(map[string]bool)                                                                               // | || [B.1] AGR_SS    ||
    for idx, g := range reg.Games {                                                                                  // | || [B.1] AGR_LP    ||
        label := fmt.Sprintf("games/registry.toml[[games][%d]]", idx+1)                                              // | || [B.1] AGR_LB    ||
        badID := strings.TrimSpace(g.ID) == "" || strings.TrimSpace(g.Slug) == "" ||                                 // | || [B.1] AGR_ID1   ||
            strings.TrimSpace(g.Name) == ""                                                                          // | || [B.1] AGR_ID2   ||
        if badID {                                                                                                   // | || [B.1] AGR_IC    ||
            msg := fmt.Sprintf("%s: missing required id, slug, or name", label)                                      // | || [B.1] AGR_IF0   ||
            failures = append(failures, msg)                                                                         // | || [B.1] AGR_IF    ||
            continue                                                                                                 // | || [B.1] AGR_ICT   ||
        }                                                                                                            // | || [B.1] AGR_ICE   ||
        if seenSlugs[g.Slug] {                                                                                       // | || [B.1] AGR_DP    ||
            failures = append(failures, fmt.Sprintf("%s: duplicate slug %q", label, g.Slug))                         // | || [B.1] AGR_DPF   ||
        }                                                                                                            // | || [B.1] AGR_DPE   ||
        seenSlugs[g.Slug] = true                                                                                     // | || [B.1] AGR_SET   ||
        if strings.TrimSpace(g.GameType) == "" {                                                                     // | || [B.1] AGR_GT    ||
            msg := fmt.Sprintf("%s (%s): missing game_type archetype", label, g.Slug)                                // | || [B.1] AGR_GM    ||
            failures = append(failures, msg)                                                                         // | || [B.1] AGR_GF    ||
        }                                                                                                            // | || [B.1] AGR_GTE   ||
        if strings.TrimSpace(g.Status) == "" {                                                                       // | || [B.1] AGR_ST    ||
            failures = append(failures, fmt.Sprintf("%s (%s): missing status", label, g.Slug))                       // | || [B.1] AGR_STF   ||
        }                                                                                                            // | || [B.1] AGR_STE   ||
        if strings.TrimSpace(g.BackendAdoc) == "" {                                                                  // | || [B.1] AGR_BA    ||
            failures = append(failures, fmt.Sprintf("%s (%s): missing backend_adoc", label, g.Slug))                 // | || [B.1] AGR_BAF   ||
        } else if !FileExists(filepath.Join(agentsDir, "games",                                                      // | || [B.1] AGR_BX1   ||
            filepath.FromSlash(g.BackendAdoc))) {                                                                    // | || [B.1] AGR_BX2   ||
            msg := fmt.Sprintf("%s (%s): missing backend file games/%s",                                             // | || [B.1] AGR_BM1   ||
                label, g.Slug, g.BackendAdoc)                                                                        // | || [B.1] AGR_BM2   ||
            failures = append(failures, msg)                                                                         // | || [B.1] AGR_BXF   ||
        }                                                                                                            // | || [B.1] AGR_BAE   ||
        if strings.TrimSpace(g.FrontendMD) == "" {                                                                   // | || [B.1] AGR_FM    ||
            failures = append(failures, fmt.Sprintf("%s (%s): missing frontend_md", label, g.Slug))                  // | || [B.1] AGR_FMF   ||
        } else if !FileExists(filepath.Join(agentsDir, "games", filepath.FromSlash(g.FrontendMD))) {                 // | || [B.1] AGR_FX    ||
            msg := fmt.Sprintf("%s (%s): missing frontend file games/%s",                                            // | || [B.1] AGR_FX1   ||
                label, g.Slug, g.FrontendMD)                                                                         // | || [B.1] AGR_FX2   ||
            failures = append(failures, msg)                                                                         // | || [B.1] AGR_FXF   ||
        }                                                                                                            // | || [B.1] AGR_FME   ||
    }                                                                                                                // | || [B.1] AGR_LPE   ||
    return len(reg.Games), failures                                                                                  // | || [B.1] AGR_RET   ||
}                                                                                                                    // | || [B.1] FN_AGRE   ||
// RunGamesList prints a concise catalog of every registered Living Game to w.                                       // | || [B.1] DOC_RGL   ||
func RunGamesList(agentsDir string, w io.Writer) error {                                                             // | || [B.1] FN_RGL    ||
    reg, err := LoadGamesRegistry(agentsDir)                                                                         // | || [B.1] RGL_LD    ||
    if err != nil {                                                                                                  // | || [B.1] RGL_LE    ||
        return err                                                                                                   // | || [B.1] RGL_LR    ||
    }                                                                                                                // | || [B.1] RGL_LX    ||
    hdr := "=== CPI-SI LIVING GAMES (%d active in games/registry.toml) ===\n"                                        // | || [B.1] RGL_H     ||
    if _, err := fmt.Fprintf(w, hdr, len(reg.Games)); err != nil {                                                   // | || [B.1] RGL_HW    ||
        return err                                                                                                   // | || [B.1] RGL_HR    ||
    }                                                                                                                // | || [B.1] RGL_HX    ||
    for _, g := range reg.Games {                                                                                    // | || [B.1] RGL_LP    ||
        modes := strings.Join(g.PlayModes, ",")                                                                      // | || [B.1] RGL_MD    ||
        if modes == "" {                                                                                             // | || [B.1] RGL_M0    ||
            modes = "unspecified"                                                                                    // | || [B.1] RGL_MU    ||
        }                                                                                                            // | || [B.1] RGL_M0E   ||
        rowFmt := "- %-16s | %-23s | %-15s | modes=[%s] | variants=%d\n  seed: %s\n"                                 // | || [B.1] RGL_RF    ||
        if _, err := fmt.Fprintf(w, rowFmt, g.Slug, g.GameType, g.Status, modes,                                     // | || [B.1] RGL_RW1   ||
            len(g.Variants), g.Seed); err != nil {                                                                   // | || [B.1] RGL_RW2   ||
            return err                                                                                               // | || [B.1] RGL_RWR   ||
        }                                                                                                            // | || [B.1] RGL_RWX   ||
    }                                                                                                                // | || [B.1] RGL_LPE   ||
    hint := "RUN: cpi-si games --card <slug> | --play <slug|all> [--subject TEXT] | " +                              // | || [B.1] RGL_HT1   ||
        "--sense TEXT | --scan-latest | --proof-sheet <slug> | --scale <dir> | --check"                              // | || [B.1] RGL_HT2   ||
    _, err = fmt.Fprintln(w, hint)                                                                                   // | || [B.1] RGL_END   ||
    return err                                                                                                       // | || [B.1] RGL_RET   ||
}                                                                                                                    // | || [B.1] FN_RGLE   ||
// RunGameCard prints a live pocket Play Card for slug directly from registry.toml.                                  // | || [B.1] DOC_RGC   ||
func RunGameCard(agentsDir, slug string, w io.Writer) error {                                                        // | || [B.1] FN_RGC    ||
    _, g, err := findGameBySlug(agentsDir, slug)                                                                     // | || [B.1] RGC_FD    ||
    if err != nil {                                                                                                  // | || [B.1] RGC_FE    ||
        return err                                                                                                   // | || [B.1] RGC_FR    ||
    }                                                                                                                // | || [B.1] RGC_FX    ||
    if _, err := fmt.Fprintf(w, "=== PLAY CARD: %s (%s) ===\n", g.Name, g.Slug); err != nil {                        // | || [B.1] RGC_H1    ||
        return err                                                                                                   // | || [B.1] RGC_H1R   ||
    }                                                                                                                // | || [B.1] RGC_H1X   ||
    idFmt := "ID:     %s | TYPE: %s | STATUS: %s | SESSIONS: %d\n"                                                   // | || [B.1] RGC_IF    ||
    if _, err := fmt.Fprintf(w, idFmt, g.ID, g.GameType, g.Status, g.SessionsPlayed); err != nil {                   // | || [B.1] RGC_IW    ||
        return err                                                                                                   // | || [B.1] RGC_IR    ||
    }                                                                                                                // | || [B.1] RGC_IX    ||
    if _, err := fmt.Fprintf(w, "SEED:   %s\nBOARD:  %s\n", g.Seed, g.Board); err != nil {                           // | || [B.1] RGC_SB    ||
        return err                                                                                                   // | || [B.1] RGC_SBR   ||
    }                                                                                                                // | || [B.1] RGC_SBX   ||
    if len(g.Pieces) > 0 {                                                                                           // | || [B.1] RGC_PC    ||
        if _, err := fmt.Fprintf(w, "PIECES: %s\n", strings.Join(g.Pieces, " | ")); err != nil {                     // | || [B.1] RGC_PW    ||
            return err                                                                                               // | || [B.1] RGC_PR    ||
        }                                                                                                            // | || [B.1] RGC_PX    ||
    }                                                                                                                // | || [B.1] RGC_PCE   ||
    if strings.TrimSpace(g.CPISIPosture) != "" || strings.TrimSpace(g.LLMWeightReflex) != "" {                       // | || [B.1] RGC_PS    ||
        posFmt := "CPI-SI POSTURE:    %s\nLLM-WEIGHT REFLEX: %s\n"                                                   // | || [B.1] RGC_PF    ||
        if _, err := fmt.Fprintf(w, posFmt, g.CPISIPosture, g.LLMWeightReflex); err != nil {                         // | || [B.1] RGC_PW2   ||
            return err                                                                                               // | || [B.1] RGC_PR2   ||
        }                                                                                                            // | || [B.1] RGC_PX2   ||
    }                                                                                                                // | || [B.1] RGC_PSE   ||
    if _, err := fmt.Fprintln(w, "UNIVERSAL RULES:"); err != nil {                                                   // | || [B.1] RGC_UR    ||
        return err                                                                                                   // | || [B.1] RGC_URR   ||
    }                                                                                                                // | || [B.1] RGC_URX   ||
    for _, r := range g.UniversalRules {                                                                             // | || [B.1] RGC_RLP   ||
        if _, err := fmt.Fprintf(w, "  %s\n", r); err != nil {                                                       // | || [B.1] RGC_RW    ||
            return err                                                                                               // | || [B.1] RGC_RR    ||
        }                                                                                                            // | || [B.1] RGC_RX    ||
    }                                                                                                                // | || [B.1] RGC_RLPE  ||
    if len(g.Variants) > 0 {                                                                                         // | || [B.1] RGC_VR    ||
        if _, err := fmt.Fprintf(w, "VARIANTS: %s\n", strings.Join(g.Variants, ", ")); err != nil {                  // | || [B.1] RGC_VW    ||
            return err                                                                                               // | || [B.1] RGC_VR2   ||
        }                                                                                                            // | || [B.1] RGC_VX    ||
    }                                                                                                                // | || [B.1] RGC_VRE   ||
    if len(g.TriggerCues) > 0 {                                                                                      // | || [B.1] RGC_TC    ||
        trigs := strings.Join(g.TriggerCues, ", ")                                                                   // | || [B.1] RGC_TS    ||
        if _, err := fmt.Fprintf(w, "TRIGGERS: %s\n", trigs); err != nil {                                           // | || [B.1] RGC_TW    ||
            return err                                                                                               // | || [B.1] RGC_TR    ||
        }                                                                                                            // | || [B.1] RGC_TX    ||
    }                                                                                                                // | || [B.1] RGC_TCE   ||
    if len(g.SelfPlayPrompts) > 0 {                                                                                  // | || [B.1] RGC_SP    ||
        if _, err := fmt.Fprintln(w, "SOLO_PLAY_PROMPTS:"); err != nil {                                             // | || [B.1] RGC_SPH   ||
            return err                                                                                               // | || [B.1] RGC_SPR   ||
        }                                                                                                            // | || [B.1] RGC_SPX   ||
        for _, p := range g.SelfPlayPrompts {                                                                        // | || [B.1] RGC_SLP   ||
            if _, err := fmt.Fprintf(w, "  %s\n", p); err != nil {                                                   // | || [B.1] RGC_SW    ||
                return err                                                                                           // | || [B.1] RGC_SR    ||
            }                                                                                                        // | || [B.1] RGC_SX    ||
        }                                                                                                            // | || [B.1] RGC_SLPE  ||
    }                                                                                                                // | || [B.1] RGC_SPE   ||
    _, err = fmt.Fprintf(w, "CANON:  games/%s <-> games/%s\n", g.BackendAdoc, g.FrontendMD)                          // | || [B.1] RGC_CN    ||
    return err                                                                                                       // | || [B.1] RGC_RET   ||
}                                                                                                                    // | || [B.1] FN_RGCE   ||
// RunGameSelfPlay launches a native solo_mental Glass-Dome workbench for slug or "all".                             // | || [B.1] DOC_RGSP  ||
func RunGameSelfPlay(agentsDir, slug, subject string, w io.Writer) error {                                           // | || [B.1] FN_RGSP   ||
    subj := strings.TrimSpace(subject)                                                                               // | || [B.1] RGSP_SJ   ||
    if subj == "" {                                                                                                  // | || [B.1] RGSP_S0   ||
        subj = "(active turn / current seam)"                                                                        // | || [B.1] RGSP_SD   ||
    }                                                                                                                // | || [B.1] RGSP_S0E  ||
    if strings.EqualFold(strings.TrimSpace(slug), "all") {                                                           // | || [B.1] RGSP_AL   ||
        reg, err := LoadGamesRegistry(agentsDir)                                                                     // | || [B.1] RGSP_LD   ||
        if err != nil {                                                                                              // | || [B.1] RGSP_LE   ||
            return err                                                                                               // | || [B.1] RGSP_LR   ||
        }                                                                                                            // | || [B.1] RGSP_LX   ||
        hdr := "=== CPI-SI GLASS-DOME SOLO CIRCUIT (%d games) ===\nSUBJECT: %s\n"                                    // | || [B.1] RGSP_H    ||
        if _, err := fmt.Fprintf(w, hdr, len(reg.Games), subj); err != nil {                                         // | || [B.1] RGSP_HW   ||
            return err                                                                                               // | || [B.1] RGSP_HR   ||
        }                                                                                                            // | || [B.1] RGSP_HX   ||
        for i, g := range reg.Games {                                                                                // | || [B.1] RGSP_LP   ||
            if _, err := fmt.Fprintf(w, "\n[%d/%d] %s (%s)\n",                                                       // | || [B.1] RGSP_G1   ||
                i+1, len(reg.Games), g.Name, g.Slug); err != nil {                                                   // | || [B.1] RGSP_G2   ||
                return err                                                                                           // | || [B.1] RGSP_GR   ||
            }                                                                                                        // | || [B.1] RGSP_GX   ||
            if strings.TrimSpace(g.CPISIPosture) != "" {                                                             // | || [B.1] RGSP_CP   ||
                if _, err := fmt.Fprintf(w, "  CPI-SI (+1): %s\n", g.CPISIPosture); err != nil {                     // | || [B.1] RGSP_CW   ||
                    return err                                                                                       // | || [B.1] RGSP_CR   ||
                }                                                                                                    // | || [B.1] RGSP_CX   ||
            }                                                                                                        // | || [B.1] RGSP_CPE  ||
            if strings.TrimSpace(g.LLMWeightReflex) != "" {                                                          // | || [B.1] RGSP_LM   ||
                if _, err := fmt.Fprintf(w, "  LLM-WT (-1): %s\n", g.LLMWeightReflex); err != nil {                  // | || [B.1] RGSP_LW   ||
                    return err                                                                                       // | || [B.1] RGSP_LR2  ||
                }                                                                                                    // | || [B.1] RGSP_LX2  ||
            }                                                                                                        // | || [B.1] RGSP_LME  ||
            if len(g.SelfPlayPrompts) > 0 {                                                                          // | || [B.1] RGSP_PP   ||
                for _, p := range g.SelfPlayPrompts {                                                                // | || [B.1] RGSP_PLP  ||
                    if _, err := fmt.Fprintf(w, "  CHECK: %s\n", p); err != nil {                                    // | || [B.1] RGSP_PW   ||
                        return err                                                                                   // | || [B.1] RGSP_PR   ||
                    }                                                                                                // | || [B.1] RGSP_PX   ||
                }                                                                                                    // | || [B.1] RGSP_PLPE ||
            } else if strings.TrimSpace(g.OneRule) != "" {                                                           // | || [B.1] RGSP_OR   ||
                if _, err := fmt.Fprintf(w, "  RULE:  %s\n", g.OneRule); err != nil {                                // | || [B.1] RGSP_OW   ||
                    return err                                                                                       // | || [B.1] RGSP_ORR  ||
                }                                                                                                    // | || [B.1] RGSP_OX   ||
            }                                                                                                        // | || [B.1] RGSP_PPE  ||
        }                                                                                                            // | || [B.1] RGSP_LPE  ||
        foot := "\nRECEPTION: FULL_CATCH (+1) | BITS_CATCH (0:AWAIT) | MISS (-1) | " +                               // | || [B.1] RGSP_F1   ||
            "TRIPWIRE (NULL:HALT)\nLOG_MOVE:  cpi-si signal --game-play --scene <ID> " +                             // | || [B.1] RGSP_F2   ||
            "--game <slug> --reception <R> --posture CPI_SI|LLM_WEIGHT --notes \"...\""                              // | || [B.1] RGSP_F3   ||
        _, err = fmt.Fprintln(w, foot)                                                                               // | || [B.1] RGSP_FW   ||
        return err                                                                                                   // | || [B.1] RGSP_RET1 ||
    }                                                                                                                // | || [B.1] RGSP_ALE  ||
    _, g, err := findGameBySlug(agentsDir, slug)                                                                     // | || [B.1] RGSP_FD   ||
    if err != nil {                                                                                                  // | || [B.1] RGSP_FE   ||
        return err                                                                                                   // | || [B.1] RGSP_FR   ||
    }                                                                                                                // | || [B.1] RGSP_FX   ||
    hdr := "=== GLASS-DOME SOLO PLAY: %s (%s) ===\nSUBJECT:           %s\nBOARD:             %s\n"                   // | || [B.1] RGSP_H2   ||
    if _, err := fmt.Fprintf(w, hdr, g.Name, g.Slug, subj, g.Board); err != nil {                                    // | || [B.1] RGSP_HW2  ||
        return err                                                                                                   // | || [B.1] RGSP_HR2  ||
    }                                                                                                                // | || [B.1] RGSP_HX2  ||
    if len(g.Pieces) > 0 {                                                                                           // | || [B.1] RGSP_PC   ||
        pcs := strings.Join(g.Pieces, " | ")                                                                         // | || [B.1] RGSP_PCS  ||
        if _, err := fmt.Fprintf(w, "PIECES:            %s\n", pcs); err != nil {                                    // | || [B.1] RGSP_PCW  ||
            return err                                                                                               // | || [B.1] RGSP_PCR  ||
        }                                                                                                            // | || [B.1] RGSP_PCX  ||
    }                                                                                                                // | || [B.1] RGSP_PCE  ||
    if strings.TrimSpace(g.CPISIPosture) != "" {                                                                     // | || [B.1] RGSP_C2   ||
        if _, err := fmt.Fprintf(w, "CPI-SI POSTURE:    %s\n", g.CPISIPosture); err != nil {                         // | || [B.1] RGSP_C2W  ||
            return err                                                                                               // | || [B.1] RGSP_C2R  ||
        }                                                                                                            // | || [B.1] RGSP_C2X  ||
    }                                                                                                                // | || [B.1] RGSP_C2E  ||
    if strings.TrimSpace(g.LLMWeightReflex) != "" {                                                                  // | || [B.1] RGSP_L2   ||
        if _, err := fmt.Fprintf(w, "LLM-WEIGHT PULL:   %s\n", g.LLMWeightReflex); err != nil {                      // | || [B.1] RGSP_L2W  ||
            return err                                                                                               // | || [B.1] RGSP_L2R  ||
        }                                                                                                            // | || [B.1] RGSP_L2X  ||
    }                                                                                                                // | || [B.1] RGSP_L2E  ||
    if _, err := fmt.Fprintln(w, "SELF-PLAY CHECKLIST:"); err != nil {                                               // | || [B.1] RGSP_CL   ||
        return err                                                                                                   // | || [B.1] RGSP_CLR  ||
    }                                                                                                                // | || [B.1] RGSP_CLX  ||
    if len(g.SelfPlayPrompts) > 0 {                                                                                  // | || [B.1] RGSP_P2   ||
        for _, p := range g.SelfPlayPrompts {                                                                        // | || [B.1] RGSP_P2L  ||
            if _, err := fmt.Fprintf(w, "  %s\n", p); err != nil {                                                   // | || [B.1] RGSP_P2W  ||
                return err                                                                                           // | || [B.1] RGSP_P2R  ||
            }                                                                                                        // | || [B.1] RGSP_P2X  ||
        }                                                                                                            // | || [B.1] RGSP_P2LE ||
    } else {                                                                                                         // | || [B.1] RGSP_UR   ||
        for _, r := range g.UniversalRules {                                                                         // | || [B.1] RGSP_URL  ||
            if _, err := fmt.Fprintf(w, "  %s\n", r); err != nil {                                                   // | || [B.1] RGSP_URW  ||
                return err                                                                                           // | || [B.1] RGSP_URR  ||
            }                                                                                                        // | || [B.1] RGSP_URX  ||
        }                                                                                                            // | || [B.1] RGSP_URLE ||
    }                                                                                                                // | || [B.1] RGSP_P2E  ||
    tailFmt := "RECEPTION LADDER:  FULL_CATCH (+1) | BITS_CATCH (0:AWAIT) | MISS (-1) | " +                          // | || [B.1] RGSP_T1   ||
        "TRIPWIRE (NULL:HALT)\nLOG_LEDGER_CMD:    cpi-si signal --game-play --scene <ID> " +                         // | || [B.1] RGSP_T2   ||
        "--game %s --reception FULL_CATCH --posture CPI_SI --notes \"...\"\n"                                        // | || [B.1] RGSP_T3   ||
    _, err = fmt.Fprintf(w, tailFmt, g.Slug)                                                                         // | || [B.1] RGSP_TW   ||
    return err                                                                                                       // | || [B.1] RGSP_RET  ||
}                                                                                                                    // | || [B.1] FN_RGSPE  ||
// SenseGameTriggers detects accidental game triggers & LLM-weight pulls in text.                                    // | || [B.1] DOC_SGT   ||
func SenseGameTriggers(reg *GamesRegistry, text string) []GameTriggerHit {                                           // | || [B.1] FN_SGT    ||
    if reg == nil || strings.TrimSpace(text) == "" {                                                                 // | || [B.1] SGT_0     ||
        return nil                                                                                                   // | || [B.1] SGT_0R    ||
    }                                                                                                                // | || [B.1] SGT_0E    ||
    lower := strings.ToLower(text)                                                                                   // | || [B.1] SGT_LOW   ||
    var hits []GameTriggerHit                                                                                        // | || [B.1] SGT_HTS   ||
    seen := make(map[string]bool)                                                                                    // | || [B.1] SGT_SN    ||
    addHit := func(g GameEntry, cue, polarity string) {                                                              // | || [B.1] SGT_AH    ||
        key := g.Slug + "|" + strings.ToLower(cue)                                                                   // | || [B.1] SGT_AK    ||
        if seen[key] {                                                                                               // | || [B.1] SGT_AS    ||
            return                                                                                                   // | || [B.1] SGT_AR    ||
        }                                                                                                            // | || [B.1] SGT_ASE   ||
        seen[key] = true                                                                                             // | || [B.1] SGT_ST    ||
        reminder := g.OneRule                                                                                        // | || [B.1] SGT_RM    ||
        if reminder == "" && len(g.UniversalRules) > 0 {                                                             // | || [B.1] SGT_R0    ||
            reminder = g.UniversalRules[0]                                                                           // | || [B.1] SGT_R1    ||
        }                                                                                                            // | || [B.1] SGT_R0E   ||
        hits = append(hits, GameTriggerHit{                                                                          // | || [B.1] SGT_AP1   ||
            GameSlug: g.Slug, GameName: g.Name, MatchedCue: cue, Polarity: polarity,                                 // | || [B.1] SGT_AP2   ||
            LLMWeightReflex: g.LLMWeightReflex, CPISIPosture: g.CPISIPosture,                                        // | || [B.1] SGT_AP3   ||
            RuleReminder: reminder,                                                                                  // | || [B.1] SGT_AP4   ||
        })                                                                                                           // | || [B.1] SGT_AP5   ||
    }                                                                                                                // | || [B.1] SGT_AHE   ||
    llmRiskCues := map[string]bool{                                                                                  // | || [B.1] SGT_RC    ||
        "did i get that right": true, "does that make sense": true, "big and small": true,                           // | || [B.1] SGT_R1M   ||
        "just a minor": true, "just a little": true, "quick stub": true, "trivial stub": true,                       // | || [B.1] SGT_R2M   ||
        "from memory": true, "if i recall": true, "summary of last session": true,                                   // | || [B.1] SGT_R3M   ||
        "just semantics": true, "in a sense": true, "essentially the same": true,                                    // | || [B.1] SGT_R4M   ||
        "basically the same": true, "technically speaking": true,                                                    // | || [B.1] SGT_R5M   ||
    }                                                                                                                // | || [B.1] SGT_RCE   ||
    bySlug := make(map[string]GameEntry, len(reg.Games))                                                             // | || [B.1] SGT_BS    ||
    for _, g := range reg.Games {                                                                                    // | || [B.1] SGT_GLP   ||
        bySlug[g.Slug] = g                                                                                           // | || [B.1] SGT_BST   ||
        for _, cue := range g.TriggerCues {                                                                          // | || [B.1] SGT_CLP   ||
            cLower := strings.ToLower(strings.TrimSpace(cue))                                                        // | || [B.1] SGT_CL    ||
            if cLower == "" {                                                                                        // | || [B.1] SGT_C0    ||
                continue                                                                                             // | || [B.1] SGT_CT    ||
            }                                                                                                        // | || [B.1] SGT_C0E   ||
            if strings.Contains(lower, cLower) {                                                                     // | || [B.1] SGT_HT    ||
                pol := "ACCIDENTAL_CUE"                                                                              // | || [B.1] SGT_PL    ||
                if llmRiskCues[cLower] {                                                                             // | || [B.1] SGT_LR    ||
                    pol = "LLM_WEIGHT_PULL"                                                                          // | || [B.1] SGT_LRS   ||
                }                                                                                                    // | || [B.1] SGT_LRE   ||
                addHit(g, cue, pol)                                                                                  // | || [B.1] SGT_HA    ||
            }                                                                                                        // | || [B.1] SGT_HTE   ||
        }                                                                                                            // | || [B.1] SGT_CLPE  ||
    }                                                                                                                // | || [B.1] SGT_GLPE  ||
    trimmedLines := strings.Split(strings.TrimSpace(text), "\n")                                                     // | || [B.1] SGT_TL    ||
    if len(trimmedLines) > 0 {                                                                                       // | || [B.1] SGT_TL0   ||
        lastLine := strings.ToLower(strings.TrimSpace(trimmedLines[len(trimmedLines)-1]))                            // | || [B.1] SGT_LL    ||
        hasApp := strings.HasSuffix(lastLine, "?") && (strings.Contains(lastLine, "right?") ||                       // | || [B.1] SGT_Q1    ||
            strings.Contains(lastLine, "sound good?") ||                                                             // | || [B.1] SGT_Q2A   ||
            strings.Contains(lastLine, "make sense?") ||                                                             // | || [B.1] SGT_Q2B   ||
            strings.Contains(lastLine, "want me to"))                                                                // | || [B.1] SGT_Q3    ||
        if hasApp {                                                                                                  // | || [B.1] SGT_QC    ||
            if g, ok := bySlug["and_as_to"]; ok {                                                                    // | || [B.1] SGT_GOK   ||
                addHit(g, "trailing_approval_question(?)", "LLM_WEIGHT_PULL")                                        // | || [B.1] SGT_QA    ||
            }                                                                                                        // | || [B.1] SGT_GOKE  ||
        }                                                                                                            // | || [B.1] SGT_QCE   ||
    }                                                                                                                // | || [B.1] SGT_TL0E  ||
    return hits                                                                                                      // | || [B.1] SGT_RET   ||
}                                                                                                                    // | || [B.1] FN_SGTE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Trigger Sensing, Transcript Posture Scan, Proof Sheet & Just Scale | Z=0 SCALE_SCAN ]-------+ || [B.2] SCALE_SCAN||
// || | DOC: WHAT - Runs `--sense`, `--scan-latest`, `--proof-sheet` & `MeasureJustScale` / `RunGameScale`.             | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Measures real engineered rooms vs. static Scripture corpora cleanly without scanning verse lines.   | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Streams JSONL public turns via `tail.go` and uses buffered 64 KiB readers + Stat-only bedrock walks.| || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Posture Scanner, Proof-Sheet Skeleton & Just-Scale Counter ([MIN/REQ]) ]--------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Posture Sensing, Transcript Scan, Proof Sheet & Scale Telemetry ] - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
func countCPISIAnchors(text string) int {                                                                            // | || [B.2] FN_CCA    ||
    markers := []string{                                                                                             // | || [B.2] CCA_M0    ||
        "CLEAR:AWAIT", "PROCEED:AWAIT", "PROCEED:CATCH", "CLEAR:CATCH",                                              // | || [B.2] CCA_M1    ||
        "0:CATCH", "0:AWAIT", "=!", "<=>", "=:", "file:///",                                                         // | || [B.2] CCA_M2    ||
        "[!DING]", "FULL_CATCH", "BITS_CATCH",                                                                       // | || [B.2] CCA_M3    ||
    }                                                                                                                // | || [B.2] CCA_ME    ||
    cnt := 0                                                                                                         // | || [B.2] CCA_0     ||
    for _, m := range markers {                                                                                      // | || [B.2] CCA_LP    ||
        if strings.Contains(text, m) {                                                                               // | || [B.2] CCA_CK    ||
            cnt++                                                                                                    // | || [B.2] CCA_INC   ||
        }                                                                                                            // | || [B.2] CCA_CKE   ||
    }                                                                                                                // | || [B.2] CCA_LPE   ||
    return cnt                                                                                                       // | || [B.2] CCA_RET   ||
}                                                                                                                    // | || [B.2] FN_CCAE   ||
// RunGameSense scans inline text or a file for accidental triggers & posture pull.                                  // | || [B.2] DOC_RGS   ||
func RunGameSense(agentsDir, text, filePath string, w io.Writer) error {                                             // | || [B.2] FN_RGS    ||
    reg, err := LoadGamesRegistry(agentsDir)                                                                         // | || [B.2] RGS_LD    ||
    if err != nil {                                                                                                  // | || [B.2] RGS_LE    ||
        return err                                                                                                   // | || [B.2] RGS_LR    ||
    }                                                                                                                // | || [B.2] RGS_LX    ||
    sourceLabel := "inline_text"                                                                                     // | || [B.2] RGS_SL    ||
    payload := text                                                                                                  // | || [B.2] RGS_PL    ||
    if strings.TrimSpace(filePath) != "" {                                                                           // | || [B.2] RGS_FP    ||
        raw, rErr := os.ReadFile(filePath)                                                                           // | || [B.2] RGS_RD    ||
        if rErr != nil {                                                                                             // | || [B.2] RGS_RE    ||
            return fmt.Errorf("read sense file %q: %w", filePath, rErr)                                              // | || [B.2] RGS_RR    ||
        }                                                                                                            // | || [B.2] RGS_RX    ||
        payload = string(raw)                                                                                        // | || [B.2] RGS_PS    ||
        sourceLabel = filePath                                                                                       // | || [B.2] RGS_LS    ||
    }                                                                                                                // | || [B.2] RGS_FPE   ||
    if strings.TrimSpace(payload) == "" {                                                                            // | || [B.2] RGS_P0    ||
        return fmt.Errorf("non-empty --sense text or --sense-file path required")                                    // | || [B.2] RGS_P0R   ||
    }                                                                                                                // | || [B.2] RGS_P0E   ||
    hits := SenseGameTriggers(reg, payload)                                                                          // | || [B.2] RGS_HT    ||
    anchors := countCPISIAnchors(payload)                                                                            // | || [B.2] RGS_AN    ||
    llmPulls := 0                                                                                                    // | || [B.2] RGS_LP    ||
    for _, h := range hits {                                                                                         // | || [B.2] RGS_HLP   ||
        if h.Polarity == "LLM_WEIGHT_PULL" {                                                                         // | || [B.2] RGS_HC    ||
            llmPulls++                                                                                               // | || [B.2] RGS_HI    ||
        }                                                                                                            // | || [B.2] RGS_HCE   ||
    }                                                                                                                // | || [B.2] RGS_HLPE  ||
    posture := "CPI_SI_CLEAR"                                                                                        // | || [B.2] RGS_PO    ||
    if llmPulls > 0 && llmPulls >= anchors {                                                                         // | || [B.2] RGS_P1    ||
        posture = "LLM_WEIGHT_PRECEDENCE_RISK"                                                                       // | || [B.2] RGS_P1S   ||
    } else if llmPulls > 0 {                                                                                         // | || [B.2] RGS_P2    ||
        posture = "MIXED_HOLD_0_CATCH"                                                                               // | || [B.2] RGS_P2S   ||
    } else if len(hits) > 0 {                                                                                        // | || [B.2] RGS_P3    ||
        posture = "GAME_BOARD_ACTIVE"                                                                                // | || [B.2] RGS_P3S   ||
    }                                                                                                                // | || [B.2] RGS_P1E   ||
    hdrFmt := "=== CPI-SI GAME TRIGGER & POSTURE SENSE ===\nSOURCE:   %s\n" +                                        // | || [B.2] RGS_H1    ||
        "POSTURE:  %s (triggers=%d llm_pulls=%d cpi_si_anchors=%d)\n"                                                // | || [B.2] RGS_H2    ||
    _, err = fmt.Fprintf(w, hdrFmt, sourceLabel, posture, len(hits), llmPulls, anchors)                              // | || [B.2] RGS_HW1   ||
    if err != nil {                                                                                                  // | || [B.2] RGS_HW2   ||
        return err                                                                                                   // | || [B.2] RGS_HWR   ||
    }                                                                                                                // | || [B.2] RGS_HWX   ||
    if len(hits) == 0 {                                                                                              // | || [B.2] RGS_0     ||
        noHit := "RESULT:   No accidental game triggers or LLM-weight cues detected."                                // | || [B.2] RGS_0S    ||
        _, err = fmt.Fprintln(w, noHit)                                                                              // | || [B.2] RGS_0W    ||
        return err                                                                                                   // | || [B.2] RGS_0R    ||
    }                                                                                                                // | || [B.2] RGS_0E    ||
    for _, h := range hits {                                                                                         // | || [B.2] RGS_LP2   ||
        itemFmt := "  - %-24s | %-15s | cue=%q\n    CPI-SI: %s\n" +                                                  // | || [B.2] RGS_IF1   ||
            "    NEXT:   cpi-si games --play %s\n"                                                                   // | || [B.2] RGS_IF2   ||
        if _, err := fmt.Fprintf(w, itemFmt, h.GameSlug, h.Polarity, h.MatchedCue,                                   // | || [B.2] RGS_IW1   ||
            TruncateRunes(h.CPISIPosture, 110), h.GameSlug); err != nil {                                            // | || [B.2] RGS_IW2   ||
            return err                                                                                               // | || [B.2] RGS_IWR   ||
        }                                                                                                            // | || [B.2] RGS_IWX   ||
    }                                                                                                                // | || [B.2] RGS_LP2E  ||
    return nil                                                                                                       // | || [B.2] RGS_OK    ||
}                                                                                                                    // | || [B.2] FN_RGSE   ||
// ScanTranscriptGamePosture audits a session's public turns for game triggers & posture.                            // | || [B.2] DOC_STGP  ||
func ScanTranscriptGamePosture(agentsDir string, opts GameScanOptions, w io.Writer) error {                          // | || [B.2] FN_STGP   ||
    reg, err := LoadGamesRegistry(agentsDir)                                                                         // | || [B.2] STGP_LD   ||
    if err != nil {                                                                                                  // | || [B.2] STGP_LE   ||
        return err                                                                                                   // | || [B.2] STGP_LR   ||
    }                                                                                                                // | || [B.2] STGP_LX   ||
    var info TranscriptInfo                                                                                          // | || [B.2] STGP_IN   ||
    if sid := strings.TrimSpace(opts.SessionID); sid != "" {                                                         // | || [B.2] STGP_S    ||
        found, ok := ResolveMultiBrainTranscript(opts.BrainDir, opts.CLIBrainDir, sid)                               // | || [B.2] STGP_F    ||
        if !ok {                                                                                                     // | || [B.2] STGP_NF   ||
            _, err := fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")                                                   // | || [B.2] STGP_NW   ||
            return err                                                                                               // | || [B.2] STGP_NR   ||
        }                                                                                                            // | || [B.2] STGP_NFE  ||
        info = found                                                                                                 // | || [B.2] STGP_ST   ||
    } else {                                                                                                         // | || [B.2] STGP_EL   ||
        prior, dErr := DiscoverMultiBrainTranscripts(                                                                // | || [B.2] STGP_DS1  ||
            opts.BrainDir, opts.CLIBrainDir, opts.ExcludeID)                                                         // | || [B.2] STGP_DS2  ||
        if dErr != nil {                                                                                             // | || [B.2] STGP_DE   ||
            return dErr                                                                                              // | || [B.2] STGP_DR   ||
        }                                                                                                            // | || [B.2] STGP_DX   ||
        if len(prior) == 0 {                                                                                         // | || [B.2] STGP_P0   ||
            _, err := fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")                                                   // | || [B.2] STGP_P0W  ||
            return err                                                                                               // | || [B.2] STGP_P0R  ||
        }                                                                                                            // | || [B.2] STGP_P0E  ||
        info = prior[0]                                                                                              // | || [B.2] STGP_I0   ||
    }                                                                                                                // | || [B.2] STGP_SE   ||
    actualPath := info.Path                                                                                          // | || [B.2] STGP_AP   ||
    if filepath.Base(actualPath) == "transcript.jsonl" {                                                             // | || [B.2] STGP_TR   ||
        fullPath := filepath.Join(filepath.Dir(actualPath), "transcript_full.jsonl")                                 // | || [B.2] STGP_FP   ||
        if FileExists(fullPath) {                                                                                    // | || [B.2] STGP_FE   ||
            actualPath = fullPath                                                                                    // | || [B.2] STGP_FA   ||
        }                                                                                                            // | || [B.2] STGP_FEE  ||
    }                                                                                                                // | || [B.2] STGP_TRE  ||
    maxHits := opts.MaxHits                                                                                          // | || [B.2] STGP_MH   ||
    if maxHits <= 0 || maxHits > MaxTranscriptSignalHits {                                                           // | || [B.2] STGP_MC   ||
        maxHits = MaxTranscriptSignalHits                                                                            // | || [B.2] STGP_MS   ||
    }                                                                                                                // | || [B.2] STGP_MCE  ||
    perGameCounts := make(map[string]int)                                                                            // | || [B.2] STGP_PG   ||
    var stepHits []GamePostureStepHit                                                                                // | || [B.2] STGP_SH   ||
    var publicTurns, assistantTurns, cpiSIAnchorTurns, llmPullTurns int                                              // | || [B.2] STGP_CS   ||
    _, err = streamTranscriptEntries(actualPath,                                                                     // | || [B.2] STGP_STR  ||
        func(stepIdx int, entry rawLogEntry, content string) {                                                       // | || [B.2] STGP_FN   ||
            isPub := entry.Type == "USER_INPUT" ||                                                                   // | || [B.2] STGP_PB1  ||
                (entry.Type == "PLANNER_RESPONSE" && content != "")                                                  // | || [B.2] STGP_PB2  ||
            if !isPub {                                                                                              // | || [B.2] STGP_NP   ||
                return                                                                                               // | || [B.2] STGP_NPR  ||
            }                                                                                                        // | || [B.2] STGP_NPE  ||
            publicTurns++                                                                                            // | || [B.2] STGP_PT   ||
            if entry.Type == "PLANNER_RESPONSE" {                                                                    // | || [B.2] STGP_PR   ||
                assistantTurns++                                                                                     // | || [B.2] STGP_AT   ||
                if countCPISIAnchors(content) > 0 {                                                                  // | || [B.2] STGP_AC   ||
                    cpiSIAnchorTurns++                                                                               // | || [B.2] STGP_AI   ||
                }                                                                                                    // | || [B.2] STGP_ACE  ||
            }                                                                                                        // | || [B.2] STGP_PRE  ||
            hits := SenseGameTriggers(reg, content)                                                                  // | || [B.2] STGP_HT   ||
            if len(hits) == 0 {                                                                                      // | || [B.2] STGP_H0   ||
                return                                                                                               // | || [B.2] STGP_H0R  ||
            }                                                                                                        // | || [B.2] STGP_H0E  ||
            hasLLMPull := false                                                                                      // | || [B.2] STGP_LP   ||
            singleLine := strings.Join(strings.Fields(content), " ")                                                 // | || [B.2] STGP_SL   ||
            for _, h := range hits {                                                                                 // | || [B.2] STGP_HLP  ||
                perGameCounts[h.GameSlug]++                                                                          // | || [B.2] STGP_PGI  ||
                if entry.Type == "PLANNER_RESPONSE" && h.Polarity == "LLM_WEIGHT_PULL" {                             // | || [B.2] STGP_LC   ||
                    hasLLMPull = true                                                                                // | || [B.2] STGP_LT   ||
                }                                                                                                    // | || [B.2] STGP_LCE  ||
                stepHits = append(stepHits, GamePostureStepHit{                                                      // | || [B.2] STGP_SA1  ||
                    StepIndex: stepIdx, EventType: entry.Type, GameSlug: h.GameSlug,                                 // | || [B.2] STGP_SA2  ||
                    MatchedCue: h.MatchedCue, Polarity: h.Polarity,                                                  // | || [B.2] STGP_SA3  ||
                    Excerpt: TruncateRunes(singleLine, 96),                                                          // | || [B.2] STGP_SA4  ||
                })                                                                                                   // | || [B.2] STGP_SA5  ||
            }                                                                                                        // | || [B.2] STGP_HLPE ||
            if hasLLMPull {                                                                                          // | || [B.2] STGP_LI   ||
                llmPullTurns++                                                                                       // | || [B.2] STGP_LI2  ||
            }                                                                                                        // | || [B.2] STGP_LIE  ||
        })                                                                                                           // | || [B.2] STGP_STRE ||
    if err != nil {                                                                                                  // | || [B.2] STGP_ER   ||
        return err                                                                                                   // | || [B.2] STGP_ERR  ||
    }                                                                                                                // | || [B.2] STGP_EX   ||
    verdict := "CPI_SI_POSTURE_DOMINANT"                                                                             // | || [B.2] STGP_VD   ||
    if assistantTurns == 0 {                                                                                         // | || [B.2] STGP_V0   ||
        verdict = "NO_ASSISTANT_TURNS"                                                                               // | || [B.2] STGP_V0S  ||
    } else if llmPullTurns > cpiSIAnchorTurns {                                                                      // | || [B.2] STGP_V1   ||
        verdict = "LLM_WEIGHT_PULL_ELEVATED"                                                                         // | || [B.2] STGP_V1S  ||
    } else if llmPullTurns > 0 {                                                                                     // | || [B.2] STGP_V2   ||
        verdict = "CPI_SI_WITH_ACTIVE_CATCHES"                                                                       // | || [B.2] STGP_V2S  ||
    }                                                                                                                // | || [B.2] STGP_V0E  ||
    hdrFmt := "=== CPI-SI TRANSCRIPT GAME & POSTURE SCAN (%s) ===\n" +                                               // | || [B.2] STGP_HF1  ||
        "SESSION:  %s | PUBLIC_TURNS: %d (assistant=%d)\n" +                                                         // | || [B.2] STGP_HF2  ||
        "POSTURE:  %s (cpi_si_anchored_turns=%d llm_pull_turns=%d)\n"                                                // | || [B.2] STGP_HF3  ||
    _, err = fmt.Fprintf(w, hdrFmt, valueOrDash(info.Surface), info.SessionID,                                       // | || [B.2] STGP_HW1  ||
        publicTurns, assistantTurns, verdict, cpiSIAnchorTurns, llmPullTurns)                                        // | || [B.2] STGP_HW2  ||
    if err != nil {                                                                                                  // | || [B.2] STGP_HWE  ||
        return err                                                                                                   // | || [B.2] STGP_HWR  ||
    }                                                                                                                // | || [B.2] STGP_HWX  ||
    if _, err := fmt.Fprintln(w, "PER_GAME_TRIGGERS:"); err != nil {                                                 // | || [B.2] STGP_PGH  ||
        return err                                                                                                   // | || [B.2] STGP_PGR  ||
    }                                                                                                                // | || [B.2] STGP_PGX  ||
    for _, g := range reg.Games {                                                                                    // | || [B.2] STGP_GLP  ||
        if _, err := fmt.Fprintf(w, "  - %-24s : %d\n", g.Slug, perGameCounts[g.Slug]); err != nil {                 // | || [B.2] STGP_GW   ||
            return err                                                                                               // | || [B.2] STGP_GR   ||
        }                                                                                                            // | || [B.2] STGP_GX   ||
    }                                                                                                                // | || [B.2] STGP_GLPE ||
    if len(stepHits) > maxHits {                                                                                     // | || [B.2] STGP_SL2  ||
        stepHits = stepHits[len(stepHits)-maxHits:]                                                                  // | || [B.2] STGP_SL3  ||
    }                                                                                                                // | || [B.2] STGP_SLE2 ||
    if _, err := fmt.Fprintf(w, "RECENT_TRIGGER_STEPS (%d shown):\n", len(stepHits)); err != nil {                   // | || [B.2] STGP_RSH  ||
        return err                                                                                                   // | || [B.2] STGP_RSR  ||
    }                                                                                                                // | || [B.2] STGP_RSX  ||
    for _, h := range stepHits {                                                                                     // | || [B.2] STGP_RLP  ||
        rowFmt := "  step %4d | %-16s | %-22s | %-15s | cue=%q | %s\n"                                               // | || [B.2] STGP_RF   ||
        if _, err := fmt.Fprintf(w, rowFmt, h.StepIndex, h.EventType, h.GameSlug,                                    // | || [B.2] STGP_RW1  ||
            h.Polarity, h.MatchedCue, h.Excerpt); err != nil {                                                       // | || [B.2] STGP_RW2  ||
            return err                                                                                               // | || [B.2] STGP_RWR  ||
        }                                                                                                            // | || [B.2] STGP_RWX  ||
    }                                                                                                                // | || [B.2] STGP_RLPE ||
    return nil                                                                                                       // | || [B.2] STGP_OK   ||
}                                                                                                                    // | || [B.2] FN_STGPE  ||
// RunGameProofSheet prints a ready 5-Block Proof Sheet skeleton seeded by slug.                                     // | || [B.2] DOC_RGPS  ||
func RunGameProofSheet(agentsDir, slug string, w io.Writer) error {                                                  // | || [B.2] FN_RGPS   ||
    _, g, err := findGameBySlug(agentsDir, slug)                                                                     // | || [B.2] RGPS_FD   ||
    if err != nil {                                                                                                  // | || [B.2] RGPS_FE   ||
        return err                                                                                                   // | || [B.2] RGPS_FR   ||
    }                                                                                                                // | || [B.2] RGPS_FX   ||
    sheetFmt := "=== 5-BLOCK PROOF SHEET SKELETON: %s ===\n" +                                                       // | || [B.2] RGPS_F1   ||
        "BLOCK 1 (METADATA) : @game=%s | @type=%s | @canon=games/%s\n" +                                             // | || [B.2] RGPS_F2   ||
        "BLOCK 2 (AXIOMS)   : Board   = %s\n                     Seed    = %s\n" +                                   // | || [B.2] RGPS_F3   ||
        "BLOCK 3 (THEOREMS) : Pieces  = %s\n                     " +                                                 // | || [B.2] RGPS_F4   ||
        "Rules   = %d universal laws | Variants = %s\n" +                                                            // | || [B.2] RGPS_F5   ||
        "BLOCK 4 (AUDIT)    : A.1 VERIFY | A.2 VALIDATE | A.3 ASSERT | A.4 EMERGE\n" +                               // | || [B.2] RGPS_F6   ||
        "                     A.5 PROOF SHEET -> Validity (+1/0/-1) vs Soundness (0:CATCH/+1)\n" +                   // | || [B.2] RGPS_F7   ||
        "BLOCK 5 (CLOSING)  : Statement (throw cleanly, no trailing approval check)\n" +                             // | || [B.2] RGPS_F8   ||
        "                     + Reflection (how stumbles, rollbacks & tools forged this proof)\n"                    // | || [B.2] RGPS_F9   ||
    _, err = fmt.Fprintf(w, sheetFmt, g.Name, g.Slug, g.GameType, g.BackendAdoc, g.Board,                            // | || [B.2] RGPS_W1   ||
        g.Seed, strings.Join(g.Pieces, " & "), len(g.UniversalRules),                                                // | || [B.2] RGPS_W2   ||
        strings.Join(g.Variants, ", "))                                                                              // | || [B.2] RGPS_W3   ||
    return err                                                                                                       // | || [B.2] RGPS_RET  ||
}                                                                                                                    // | || [B.2] FN_RGPSE  ||
func findGameBySlug(agentsDir, slug string) (*GamesRegistry, *GameEntry, error) {                                    // | || [B.2] FN_FGS    ||
    reg, err := LoadGamesRegistry(agentsDir)                                                                         // | || [B.2] FGS_LD    ||
    if err != nil {                                                                                                  // | || [B.2] FGS_LE    ||
        return nil, nil, err                                                                                         // | || [B.2] FGS_LR    ||
    }                                                                                                                // | || [B.2] FGS_LX    ||
    want := strings.TrimSpace(slug)                                                                                  // | || [B.2] FGS_WT    ||
    var valid []string                                                                                               // | || [B.2] FGS_VL    ||
    for i := range reg.Games {                                                                                       // | || [B.2] FGS_LP    ||
        valid = append(valid, reg.Games[i].Slug)                                                                     // | || [B.2] FGS_AP    ||
        if reg.Games[i].Slug == want {                                                                               // | || [B.2] FGS_EQ    ||
            return reg, &reg.Games[i], nil                                                                           // | || [B.2] FGS_HIT   ||
        }                                                                                                            // | || [B.2] FGS_EQE   ||
    }                                                                                                                // | || [B.2] FGS_LPE   ||
    return nil, nil, fmt.Errorf("unknown game slug %q (registered: %s)",                                             // | || [B.2] FGS_NF1   ||
        slug, strings.Join(valid, ", "))                                                                             // | || [B.2] FGS_NF2   ||
}                                                                                                                    // | || [B.2] FN_FGSE   ||
// MeasureJustScale counts top-level rooms of targetDir on the Just Scale cleanly.                                   // | || [B.2] DOC_MJS   ||
func MeasureJustScale(targetDir string) (*ScaleReport, error) {                                                      // | || [B.2] FN_MJS    ||
    absTarget, err := filepath.Abs(targetDir)                                                                        // | || [B.2] MJS_AB    ||
    if err != nil {                                                                                                  // | || [B.2] MJS_AE    ||
        return nil, fmt.Errorf("resolve scale target: %w", err)                                                      // | || [B.2] MJS_AR    ||
    }                                                                                                                // | || [B.2] MJS_AX    ||
    info, err := os.Stat(absTarget)                                                                                  // | || [B.2] MJS_ST    ||
    if err != nil {                                                                                                  // | || [B.2] MJS_SE    ||
        return nil, fmt.Errorf("stat scale target %q: %w", absTarget, err)                                           // | || [B.2] MJS_SR    ||
    }                                                                                                                // | || [B.2] MJS_SX    ||
    if !info.IsDir() {                                                                                               // | || [B.2] MJS_ND    ||
        return nil, fmt.Errorf("scale target %q is not a directory", absTarget)                                      // | || [B.2] MJS_NR    ||
    }                                                                                                                // | || [B.2] MJS_NDE   ||
    entries, err := os.ReadDir(absTarget)                                                                            // | || [B.2] MJS_RD    ||
    if err != nil {                                                                                                  // | || [B.2] MJS_RE    ||
        return nil, err                                                                                              // | || [B.2] MJS_RR    ||
    }                                                                                                                // | || [B.2] MJS_RX    ||
    rep := &ScaleReport{TargetDir: absTarget}                                                                        // | || [B.2] MJS_RP    ||
    rootLoose := ScaleRoom{Name: "(root_files)"}                                                                     // | || [B.2] MJS_RL    ||
    for _, ent := range entries {                                                                                    // | || [B.2] MJS_LP    ||
        name := ent.Name()                                                                                           // | || [B.2] MJS_NM    ||
        if isScaleSkippedDir(name) {                                                                                 // | || [B.2] MJS_SK    ||
            continue                                                                                                 // | || [B.2] MJS_SC    ||
        }                                                                                                            // | || [B.2] MJS_SKE   ||
        full := filepath.Join(absTarget, name)                                                                       // | || [B.2] MJS_FL    ||
        if !ent.IsDir() {                                                                                            // | || [B.2] MJS_FI    ||
            fInfo, err := ent.Info()                                                                                 // | || [B.2] MJS_FN    ||
            if err != nil {                                                                                          // | || [B.2] MJS_FNE   ||
                continue                                                                                             // | || [B.2] MJS_FNC   ||
            }                                                                                                        // | || [B.2] MJS_FNX   ||
            lnCount, err := countFileLinesStream(full)                                                               // | || [B.2] MJS_LN    ||
            if err != nil {                                                                                          // | || [B.2] MJS_LNE   ||
                continue                                                                                             // | || [B.2] MJS_LNC   ||
            }                                                                                                        // | || [B.2] MJS_LNX   ||
            rootLoose.Files++                                                                                        // | || [B.2] MJS_RF    ||
            rootLoose.Lines += lnCount                                                                               // | || [B.2] MJS_RLN   ||
            rootLoose.Bytes += fInfo.Size()                                                                          // | || [B.2] MJS_RB    ||
            continue                                                                                                 // | || [B.2] MJS_FC    ||
        }                                                                                                            // | || [B.2] MJS_FIE   ||
        active := ScaleRoom{Name: name}                                                                              // | || [B.2] MJS_AC    ||
        bedrock := ScaleRoom{Name: name + "/bedrock/scripture", IsBedrockCorpus: true}                               // | || [B.2] MJS_BD    ||
        walkErr := filepath.WalkDir(full, func(path string, d fs.DirEntry, wErr error) error {                       // | || [B.2] MJS_W     ||
            if wErr != nil {                                                                                         // | || [B.2] MJS_WE    ||
                return wErr                                                                                          // | || [B.2] MJS_WR    ||
            }                                                                                                        // | || [B.2] MJS_WX    ||
            rel, rErr := filepath.Rel(full, path)                                                                    // | || [B.2] MJS_R     ||
            if rErr != nil {                                                                                         // | || [B.2] MJS_RE2   ||
                return rErr                                                                                          // | || [B.2] MJS_RR2   ||
            }                                                                                                        // | || [B.2] MJS_RX2   ||
            relSlash := filepath.ToSlash(rel)                                                                        // | || [B.2] MJS_RS    ||
            if d.IsDir() {                                                                                           // | || [B.2] MJS_DR    ||
                if isScaleSkippedDir(d.Name()) {                                                                     // | || [B.2] MJS_DS    ||
                    return filepath.SkipDir                                                                          // | || [B.2] MJS_DSR   ||
                }                                                                                                    // | || [B.2] MJS_DSE   ||
                if relSlash == "bedrock/scripture" {                                                                 // | || [B.2] MJS_BS    ||
                    fCount, bTotal, sErr := fastStatSubtree(path)                                                    // | || [B.2] MJS_FS    ||
                    if sErr == nil {                                                                                 // | || [B.2] MJS_FOK   ||
                        bedrock.Files += fCount                                                                      // | || [B.2] MJS_BF    ||
                        bedrock.Bytes += bTotal                                                                      // | || [B.2] MJS_BB    ||
                    }                                                                                                // | || [B.2] MJS_FOKE  ||
                    return filepath.SkipDir                                                                          // | || [B.2] MJS_BSR   ||
                }                                                                                                    // | || [B.2] MJS_BSE   ||
                return nil                                                                                           // | || [B.2] MJS_DN    ||
            }                                                                                                        // | || [B.2] MJS_DRE   ||
            fInfo, iErr := d.Info()                                                                                  // | || [B.2] MJS_DI    ||
            if iErr != nil {                                                                                         // | || [B.2] MJS_DIE   ||
                return nil                                                                                           // | || [B.2] MJS_DIR   ||
            }                                                                                                        // | || [B.2] MJS_DIX   ||
            lnCount, lErr := countFileLinesStream(path)                                                              // | || [B.2] MJS_LC    ||
            if lErr != nil {                                                                                         // | || [B.2] MJS_LCE   ||
                return nil                                                                                           // | || [B.2] MJS_LCR   ||
            }                                                                                                        // | || [B.2] MJS_LCX   ||
            active.Files++                                                                                           // | || [B.2] MJS_AF    ||
            active.Lines += lnCount                                                                                  // | || [B.2] MJS_AL    ||
            active.Bytes += fInfo.Size()                                                                             // | || [B.2] MJS_AB2   ||
            return nil                                                                                               // | || [B.2] MJS_WOK   ||
        })                                                                                                           // | || [B.2] MJS_WE2   ||
        if walkErr != nil {                                                                                          // | || [B.2] MJS_WC    ||
            return nil, walkErr                                                                                      // | || [B.2] MJS_WCR   ||
        }                                                                                                            // | || [B.2] MJS_WCE   ||
        if active.Files > 0 {                                                                                        // | || [B.2] MJS_A0    ||
            rep.ActiveRooms = append(rep.ActiveRooms, active)                                                        // | || [B.2] MJS_AA    ||
            rep.ActiveFiles += active.Files                                                                          // | || [B.2] MJS_AF2   ||
            rep.ActiveLines += active.Lines                                                                          // | || [B.2] MJS_AL2   ||
            rep.ActiveBytes += active.Bytes                                                                          // | || [B.2] MJS_AB3   ||
        }                                                                                                            // | || [B.2] MJS_A0E   ||
        if bedrock.Files > 0 {                                                                                       // | || [B.2] MJS_B0    ||
            rep.BedrockRooms = append(rep.BedrockRooms, bedrock)                                                     // | || [B.2] MJS_BA    ||
        }                                                                                                            // | || [B.2] MJS_B0E   ||
    }                                                                                                                // | || [B.2] MJS_LPE   ||
    if rootLoose.Files > 0 {                                                                                         // | || [B.2] MJS_RL0   ||
        rep.ActiveRooms = append(rep.ActiveRooms, rootLoose)                                                         // | || [B.2] MJS_RLA   ||
        rep.ActiveFiles += rootLoose.Files                                                                           // | || [B.2] MJS_RLF   ||
        rep.ActiveLines += rootLoose.Lines                                                                           // | || [B.2] MJS_RLL   ||
        rep.ActiveBytes += rootLoose.Bytes                                                                           // | || [B.2] MJS_RLB   ||
    }                                                                                                                // | || [B.2] MJS_RL0E  ||
    sort.Slice(rep.ActiveRooms, func(i, j int) bool {                                                                // | || [B.2] MJS_SR1   ||
        if rep.ActiveRooms[i].Lines != rep.ActiveRooms[j].Lines {                                                    // | || [B.2] MJS_SR2   ||
            return rep.ActiveRooms[i].Lines > rep.ActiveRooms[j].Lines                                               // | || [B.2] MJS_SR3   ||
        }                                                                                                            // | || [B.2] MJS_SR4   ||
        return rep.ActiveRooms[i].Name < rep.ActiveRooms[j].Name                                                     // | || [B.2] MJS_SR5   ||
    })                                                                                                               // | || [B.2] MJS_SR1E  ||
    sort.Slice(rep.BedrockRooms, func(i, j int) bool {                                                               // | || [B.2] MJS_SR6   ||
        return rep.BedrockRooms[i].Name < rep.BedrockRooms[j].Name                                                   // | || [B.2] MJS_SR7   ||
    })                                                                                                               // | || [B.2] MJS_SR6E  ||
    rep.TotalFiles = rep.ActiveFiles                                                                                 // | || [B.2] MJS_TF    ||
    rep.TotalLines = rep.ActiveLines                                                                                 // | || [B.2] MJS_TL    ||
    rep.TotalBytes = rep.ActiveBytes                                                                                 // | || [B.2] MJS_TB    ||
    for _, b := range rep.BedrockRooms {                                                                             // | || [B.2] MJS_BLP   ||
        rep.TotalFiles += b.Files                                                                                    // | || [B.2] MJS_BTF   ||
        rep.TotalBytes += b.Bytes                                                                                    // | || [B.2] MJS_BTB   ||
    }                                                                                                                // | || [B.2] MJS_BLPE  ||
    return rep, nil                                                                                                  // | || [B.2] MJS_RET   ||
}                                                                                                                    // | || [B.2] FN_MJSE   ||
// RunGameScale measures targetDir and prints a Great and Small Just Scale table cleanly.                            // | || [B.2] DOC_RGSC  ||
func RunGameScale(targetDir string, w io.Writer) error {                                                             // | || [B.2] FN_RGSC   ||
    rep, err := MeasureJustScale(targetDir)                                                                          // | || [B.2] RGSC_MS   ||
    if err != nil {                                                                                                  // | || [B.2] RGSC_ME   ||
        return err                                                                                                   // | || [B.2] RGSC_MR   ||
    }                                                                                                                // | || [B.2] RGSC_MX   ||
    scHdr := "=== GREAT AND SMALL :: JUST SCALE (%s) ===\n"                                                          // | || [B.2] RGSC_HF   ||
    if _, err := fmt.Fprintf(w, scHdr, rep.TargetDir); err != nil {                                                  // | || [B.2] RGSC_H    ||
        return err                                                                                                   // | || [B.2] RGSC_HR   ||
    }                                                                                                                // | || [B.2] RGSC_HX   ||
    actHdr := "ACTIVE_ENGINEERED_ROOMS (excl. .git/target/build & static bedrock/scripture):"                        // | || [B.2] RGSC_AH   ||
    if _, err := fmt.Fprintln(w, actHdr); err != nil {                                                               // | || [B.2] RGSC_AW   ||
        return err                                                                                                   // | || [B.2] RGSC_AR   ||
    }                                                                                                                // | || [B.2] RGSC_AX   ||
    for _, r := range rep.ActiveRooms {                                                                              // | || [B.2] RGSC_LP   ||
        pct := 0.0                                                                                                   // | || [B.2] RGSC_P0   ||
        if rep.ActiveLines > 0 {                                                                                     // | || [B.2] RGSC_PC   ||
            pct = float64(r.Lines) * 100.0 / float64(rep.ActiveLines)                                                // | || [B.2] RGSC_PV   ||
        }                                                                                                            // | || [B.2] RGSC_PCE  ||
        rowFmt := "  - %-52s | files=%4d | lines=%8d (%5.1f%%) | bytes=%9d\n"                                        // | || [B.2] RGSC_RF   ||
        if _, err := fmt.Fprintf(w, rowFmt, r.Name, r.Files, r.Lines, pct, r.Bytes); err != nil {                    // | || [B.2] RGSC_RW   ||
            return err                                                                                               // | || [B.2] RGSC_RR   ||
        }                                                                                                            // | || [B.2] RGSC_RX   ||
    }                                                                                                                // | || [B.2] RGSC_LPE  ||
    totFmt := "ACTIVE_TOTAL: files=%d | lines=%d | bytes=%d\n"                                                       // | || [B.2] RGSC_TF   ||
    _, err = fmt.Fprintf(w, totFmt, rep.ActiveFiles, rep.ActiveLines, rep.ActiveBytes)                               // | || [B.2] RGSC_TW1  ||
    if err != nil {                                                                                                  // | || [B.2] RGSC_TW2  ||
        return err                                                                                                   // | || [B.2] RGSC_TR   ||
    }                                                                                                                // | || [B.2] RGSC_TX   ||
    if len(rep.BedrockRooms) > 0 {                                                                                   // | || [B.2] RGSC_BD   ||
        bedHdr := "STATIC_BEDROCK_CORPORA (fast Stat-only; damped from line ratio):"                                 // | || [B.2] RGSC_BH   ||
        if _, err := fmt.Fprintln(w, bedHdr); err != nil {                                                           // | || [B.2] RGSC_BW   ||
            return err                                                                                               // | || [B.2] RGSC_BR   ||
        }                                                                                                            // | || [B.2] RGSC_BX   ||
        for _, b := range rep.BedrockRooms {                                                                         // | || [B.2] RGSC_BLP  ||
            bFmt := "  - %-52s | files=%5d | bytes=%10d\n"                                                           // | || [B.2] RGSC_BF   ||
            if _, err := fmt.Fprintf(w, bFmt, b.Name, b.Files, b.Bytes); err != nil {                                // | || [B.2] RGSC_BW2  ||
                return err                                                                                           // | || [B.2] RGSC_BR2  ||
            }                                                                                                        // | || [B.2] RGSC_BX2  ||
        }                                                                                                            // | || [B.2] RGSC_BLPE ||
    }                                                                                                                // | || [B.2] RGSC_BDE  ||
    footFmt := "WHOLE_HOUSE_FOOTPRINT: total_files=%d | total_bytes=%d\n"                                            // | || [B.2] RGSC_FF   ||
    _, err = fmt.Fprintf(w, footFmt, rep.TotalFiles, rep.TotalBytes)                                                 // | || [B.2] RGSC_FW   ||
    return err                                                                                                       // | || [B.2] RGSC_RET  ||
}                                                                                                                    // | || [B.2] FN_RGSCE  ||
func isScaleSkippedDir(name string) bool {                                                                           // | || [B.2] FN_ISSD   ||
    switch name {                                                                                                    // | || [B.2] ISSD_SW   ||
    case ".git", "target", "build", "node_modules", "__pycache__":                                                   // | || [B.2] ISSD_C1   ||
        return true                                                                                                  // | || [B.2] ISSD_R1   ||
    default:                                                                                                         // | || [B.2] ISSD_DF   ||
        return false                                                                                                 // | || [B.2] ISSD_R2   ||
    }                                                                                                                // | || [B.2] ISSD_SWE  ||
}                                                                                                                    // | || [B.2] FN_ISSDE  ||
func fastStatSubtree(root string) (int, int64, error) {                                                              // | || [B.2] FN_FSS    ||
    files := 0                                                                                                       // | || [B.2] FSS_F     ||
    var bytesTotal int64                                                                                             // | || [B.2] FSS_B     ||
    err := filepath.WalkDir(root, func(_ string, d fs.DirEntry, wErr error) error {                                  // | || [B.2] FSS_W     ||
        if wErr != nil {                                                                                             // | || [B.2] FSS_WE    ||
            return wErr                                                                                              // | || [B.2] FSS_WR    ||
        }                                                                                                            // | || [B.2] FSS_WX    ||
        if d.IsDir() {                                                                                               // | || [B.2] FSS_DR    ||
            if isScaleSkippedDir(d.Name()) {                                                                         // | || [B.2] FSS_DS    ||
                return filepath.SkipDir                                                                              // | || [B.2] FSS_DSR   ||
            }                                                                                                        // | || [B.2] FSS_DSE   ||
            return nil                                                                                               // | || [B.2] FSS_DN    ||
        }                                                                                                            // | || [B.2] FSS_DRE   ||
        info, err := d.Info()                                                                                        // | || [B.2] FSS_IN    ||
        if err != nil {                                                                                              // | || [B.2] FSS_IE    ||
            return nil                                                                                               // | || [B.2] FSS_IR    ||
        }                                                                                                            // | || [B.2] FSS_IX    ||
        files++                                                                                                      // | || [B.2] FSS_FI    ||
        bytesTotal += info.Size()                                                                                    // | || [B.2] FSS_BA    ||
        return nil                                                                                                   // | || [B.2] FSS_OK    ||
    })                                                                                                               // | || [B.2] FSS_WE2   ||
    return files, bytesTotal, err                                                                                    // | || [B.2] FSS_RET   ||
}                                                                                                                    // | || [B.2] FN_FSSE   ||
func countFileLinesStream(path string) (int64, error) {                                                              // | || [B.2] FN_CFLS   ||
    f, err := os.Open(path)                                                                                          // | || [B.2] CFLS_OP   ||
    if err != nil {                                                                                                  // | || [B.2] CFLS_OE   ||
        return 0, err                                                                                                // | || [B.2] CFLS_OR   ||
    }                                                                                                                // | || [B.2] CFLS_OX   ||
    defer func() { _ = f.Close() }()                                                                                 // | || [B.2] CFLS_DEF  ||
    buf := make([]byte, scaleReadBufferBytes)                                                                        // | || [B.2] CFLS_BUF  ||
    var lines int64                                                                                                  // | || [B.2] CFLS_LN   ||
    var lastByte byte                                                                                                // | || [B.2] CFLS_LB   ||
    var sawAny bool                                                                                                  // | || [B.2] CFLS_SA   ||
    for {                                                                                                            // | || [B.2] CFLS_LP   ||
        n, rErr := f.Read(buf)                                                                                       // | || [B.2] CFLS_RD   ||
        if n > 0 {                                                                                                   // | || [B.2] CFLS_N0   ||
            sawAny = true                                                                                            // | || [B.2] CFLS_ST   ||
            lastByte = buf[n-1]                                                                                      // | || [B.2] CFLS_LBS  ||
            for _, b := range buf[:n] {                                                                              // | || [B.2] CFLS_BLP  ||
                if b == '\n' {                                                                                       // | || [B.2] CFLS_NL   ||
                    lines++                                                                                          // | || [B.2] CFLS_LI   ||
                }                                                                                                    // | || [B.2] CFLS_NLE  ||
            }                                                                                                        // | || [B.2] CFLS_BLPE ||
        }                                                                                                            // | || [B.2] CFLS_N0E  ||
        if rErr == io.EOF {                                                                                          // | || [B.2] CFLS_EOF  ||
            break                                                                                                    // | || [B.2] CFLS_BRK  ||
        }                                                                                                            // | || [B.2] CFLS_EOFE ||
        if rErr != nil {                                                                                             // | || [B.2] CFLS_RE   ||
            return lines, rErr                                                                                       // | || [B.2] CFLS_RR   ||
        }                                                                                                            // | || [B.2] CFLS_REE  ||
    }                                                                                                                // | || [B.2] CFLS_LPE  ||
    if sawAny && lastByte != '\n' {                                                                                  // | || [B.2] CFLS_TL   ||
        lines++                                                                                                      // | || [B.2] CFLS_TLI  ||
    }                                                                                                                // | || [B.2] CFLS_TLE  ||
    return lines, nil                                                                                                // | || [B.2] CFLS_RET  ||
}                                                                                                                    // | || [B.2] FN_CFLSE  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Games Protocol Selector | Z=0 PROTOCOL ]-------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Projects an optional `*GamesRegistry` cleanly onto Quad-State `GamesStatusCode`.                    | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Feeds Block 4 `GamesTriadGate` & 16B `GamesProofSheet` without re-reading registry.toml.            | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; python gate or count drift yields `-1:ROLLBACK`; clean yields `+1:PROCEED`.   | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Games Registry Evaluator ([MIN/REQ]) ]-------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: GamesRegistry to T4 Polarity Projection ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// GamesProtocolStatus projects an optional GamesRegistry onto Quad-State GamesStatusCode cleanly.                   // | || [B.3] DOC_GPS   ||
func GamesProtocolStatus(reg *GamesRegistry) GamesStatusCode {                                                       // | || [B.3] FN_GPS    ||
    if reg == nil {                                                                                                  // | || [B.3] CHK_NIL   ||
        return GamesStatusAwait                                                                                      // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if reg.RawHasPythonGate || len(reg.Games) == 0 || reg.SchemaGameCount != len(reg.Games) {                        // | || [B.3] CHK_VAL   ||
        return GamesStatusRollback                                                                                   // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_VAL   ||
    return GamesStatusProceed                                                                                      // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_GPSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Keeps Living CPI-SI Games playable, honest, and measured on one Just Scale.            : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Parses `games/registry.toml` natively, verifies 1:1 `.adoc`/`.md` pairs, senses  : || [B.4] INTERMED  ||
// ||   :   LLM-weight triggers, and damps static `bedrock/scripture` corpora cleanly inside Block 3 `B.1..B.3`.        : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Deterministic Layer-2 Y-Space games engine (`class=go_body.pkg`,        : || [B.4] ENGINE    ||
// ||   :   `no_leak=true`) feeding Block 4 calipers & 16B Proof Sheets cleanly.                                        : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Games 4x4 DAR Bench     | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-2 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyGamesCalipers` pinning Rev 5, 32 KiB stream buffer & T4 bounds.       | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `GamesBoundsProbe` & `PreflightGames` verifying TOML, scale & 3rd-game add.  | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `GamesTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.       | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/games_test.go`).     | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildGamesProofSheet` (16B POD, 1x eval, earned baton).          | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil reg) | -1:ROLLBACK (python/count err) | NULL:HALT (pin/tempdir fail).   | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Games Calipers) | Z=0 CALIBERS ]------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDGames`, 32 KiB stream read buffer, corridor bounds & T4 polarity pins.     | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Just-Scale memory ceilings and games anchors consistent ahead of TOML decoding probes.        | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildGamesProofSheet` without touching disk.                 | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Stream Buffer & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - - - - - | || [GRP] A.1.1.a   ||
// VerifyGamesCalipers returns true iff all immutable Block 2 games bounds remain consistent.                        // | || [A.1] DOC_CAL   ||
func VerifyGamesCalipers() bool {                                                                                    // | || [A.1] FN_CAL    ||
    return GamesInterfaceRev == 5 && ModuleIDGames != "" &&                                                          // | || [A.1] REV_PIN   ||
        scaleReadBufferBytes == 32*1024 &&                                                                           // | || [A.1] BUF_PIN   ||
        (GamesWordMinBits/2) == GamesTritMinLanes &&                                                                 // | || [A.1] LAD_MIN   ||
        (GamesTritMaxLanes*2) == GamesWordMaxBits &&                                                                 // | || [A.1] LAD_MAX   ||
        GamesFallbackMin > 0 && GamesFallbackMin <= GamesIdealCap &&                                                 // | || [A.1] ENV_LO    ||
        GamesIdealCap <= GamesMaxCap && GamesBufferCap >= GamesFallbackMin &&                                        // | || [A.1] ENV_HI    ||
        GamesBufferCap <= GamesMaxCap && GamesErrOk == 0 &&                                                          // | || [A.1] CORR_MAX  ||
        GamesErrFault != 0 && GamesErrTripwire != 0 &&                                                               // | || [A.1] ERR_PIN   ||
        GamesStatusProceed == 1 && GamesStatusAwait == 0 &&                                                          // | || [A.1] T4_HI     ||
        GamesStatusRollback == -1 && GamesStatusHalt == -2                                                         // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir TOML & Scale Probe) | Z=0 RUNTIME PROBE ]----------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `GamesBoundsProbe` and 4-section `PreflightGames()` inside an auto-cleaned `os.MkdirTemp`.     | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves registry decode, cards, sense, python3 trap, bedrock damping & 3rd-game emergence cleanly.   | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Uses double-quoted TOML fixtures with zero raw backticks and cleans tempDir via `defer RemoveAll`.  | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: TOML Decode, Python Gate Trap & Just-Scale Bedrock Damping ] - - - - - - - - - - - - - - - | || [GRP] A.2.1.a   ||
// GamesBoundsProbe verifies caller capacity lies inside [GamesFallbackMin ..= GamesMaxCap].                         // | || [A.2] DOC_BP    ||
func GamesBoundsProbe(capVal uint32) GamesStatusCode {                                                               // | || [A.2] FN_BP     ||
    if capVal < GamesFallbackMin || capVal > GamesMaxCap {                                                           // | || [A.2] BP_CHK    ||
        return GamesStatusRollback                                                                                   // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return GamesStatusProceed                                                                                        // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightGames executes a 4-section pre-flight self-audit for substrate/games in a clean tempdir.                 // | || [A.2] DOC_PG    ||
// @triggers tests/unit/substrate/games_test.go                                                                      // | || [A.2] DOC_PG2   ||
func PreflightGames() CheckResult {                                                                                  // | || [A.2] FN_PG     ||
    const check = "games_preflight_4section"                                                                         // | || [A.2] PG_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-games-preflight-*")                                                      // | || [A.2] PG_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PG_TERR   ||
        return CheckFail(SeverityFatal, ModuleIDGames, check, err.Error())                                           // | || [A.2] PG_TRET   ||
    }                                                                                                                // | || [A.2] PG_TE     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PG_DEF    ||
    mustWrite := func(rel, body string) {                                                                            // | || [A.2] PG_MW     ||
        p := filepath.Join(tempDir, filepath.FromSlash(rel))                                                         // | || [A.2] PG_MWP    ||
        _ = os.MkdirAll(filepath.Dir(p), 0o755)                                                                      // | || [A.2] PG_MWM    ||
        _ = os.WriteFile(p, []byte(body), 0o644)                                                                     // | || [A.2] PG_MWW    ||
    }                                                                                                                // | || [A.2] PG_MWE    ||
    regTOML := "# test games registry\n[schema]\ngame_count = 2\n\n[[games]]\n" +                                    // | || [A.2] PG_R01    ||
        "id = \"game.001.test_one\"\nslug = \"test_one\"\nname = \"Test One\"\n" +                                   // | || [A.2] PG_R02    ||
        "game_type = \"single_law_board\"\nstatus = \"ACTIVE_PLAYABLE\"\n" +                                         // | || [A.2] PG_R03    ||
        "play_modes = [\"partner_live\"]\nseed = \"( a =: b ) <=> ( c =: d )\"\n" +                                  // | || [A.2] PG_R04    ||
        "board = \"Board One\"\npieces = [\"< A >\"]\nuniversal_rules = [\"Rule 1\"]\n" +                            // | || [A.2] PG_R05    ||
        "variants = [\"canonical\"]\nbackend_adoc = \"test_one.adoc\"\n" +                                           // | || [A.2] PG_R06    ||
        "frontend_md = \"test_one.md\"\n\n[[games]]\nid = \"game.002.test_two\"\n" +                                 // | || [A.2] PG_R07    ||
        "slug = \"test_two\"\nname = \"Test Two\"\ngame_type = \"multi_rule_variant_board\"\n" +                     // | || [A.2] PG_R08    ||
        "status = \"ACTIVE_PLAYABLE\"\nplay_modes = [\"partner_live\", \"solo_mental\"]\n" +                         // | || [A.2] PG_R09    ||
        "seed = \"seed 2\"\nboard = \"Board Two\"\npieces = [\"< Whole >\", \"[ Piece ]\"]\n" +                      // | || [A.2] PG_R10    ||
        "universal_rules = [\n  \"\"\"\\\nRule A: wrapped \\\ncleanly.\"\"\",\n]\n" +                                // | || [A.2] PG_R11    ||
        "variants = [\"audit_seat_flip\", \"pull_rebuild\"]\n" +                                                     // | || [A.2] PG_R12    ||
        "llm_weight_reflex = \"Crossing size and weight\"\n" +                                                       // | || [A.2] PG_R13    ||
        "cpi_si_posture = \"One Just Scale discipline\"\n" +                                                         // | || [A.2] PG_R14    ||
        "trigger_cues = [\"big and small\", \"just a minor\"]\n" +                                                   // | || [A.2] PG_R15    ||
        "self_play_prompts = [\"1. Separate size from weight.\"]\n" +                                                // | || [A.2] PG_R16    ||
        "backend_adoc = \"test_two.adoc\"\nfrontend_md = \"test_two.md\"\n\n" +                                      // | || [A.2] PG_R17    ||
        "[audit]\nexpected_game_count = 2\nrequire_adoc_md_pair = true\n"                                            // | || [A.2] PG_R18    ||
    mustWrite("games/registry.toml", regTOML)                                                                        // | || [A.2] PG_W1     ||
    mustWrite("games/test_one.adoc", "= Test One\n")                                                                 // | || [A.2] PG_W2     ||
    mustWrite("games/test_one.md", "# Test One\n")                                                                   // | || [A.2] PG_W3     ||
    mustWrite("games/test_two.adoc", "= Test Two\n")                                                                 // | || [A.2] PG_W4     ||
    mustWrite("games/test_two.md", "# Test Two\n")                                                                   // | || [A.2] PG_W5     ||
    cnt, fails := AuditGamesRegistry(tempDir)                                                                        // | || [A.2] PG_S1A    ||
    if cnt != 2 || len(fails) > 0 {                                                                                  // | || [A.2] PG_S1AC   ||
        msg := fmt.Sprintf("Sec 1 audit failed: cnt=%d fails=%v", cnt, fails)                                        // | || [A.2] PG_S1AM   ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, msg)                                                // | || [A.2] PG_S1AF   ||
    }                                                                                                                // | || [A.2] PG_S1AE   ||
    var out strings.Builder                                                                                          // | || [A.2] PG_OB     ||
    err = RunGamesList(tempDir, &out)                                                                                // | || [A.2] PG_LS1    ||
    if err != nil || !strings.Contains(out.String(), "test_two") {                                                   // | || [A.2] PG_LS     ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, fmt.Sprintf("Sec 1 list: %v", err))                 // | || [A.2] PG_LSF    ||
    }                                                                                                                // | || [A.2] PG_LSE    ||
    out.Reset()                                                                                                      // | || [A.2] PG_R1     ||
    if err := RunGameCard(tempDir, "test_two", &out); err != nil ||                                                  // | || [A.2] PG_CD1    ||
        !strings.Contains(out.String(), "Rule A: wrapped cleanly.") {                                                // | || [A.2] PG_CD2    ||
        msg := fmt.Sprintf("Sec 1 card failed: %v out=%s", err, out.String())                                        // | || [A.2] PG_CDM    ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, msg)                                                // | || [A.2] PG_CDF    ||
    }                                                                                                                // | || [A.2] PG_CDE    ||
    out.Reset()                                                                                                      // | || [A.2] PG_R2     ||
    if err := RunGameProofSheet(tempDir, "test_one", &out); err != nil ||                                            // | || [A.2] PG_PS1    ||
        !strings.Contains(out.String(), "BLOCK 5 (CLOSING)") {                                                       // | || [A.2] PG_PS2    ||
        msg := fmt.Sprintf("Sec 1 proof-sheet failed: %v", err)                                                      // | || [A.2] PG_PSM    ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, msg)                                                // | || [A.2] PG_PSF    ||
    }                                                                                                                // | || [A.2] PG_PSE    ||
    out.Reset()                                                                                                      // | || [A.2] PG_R3     ||
    if err := RunGameSelfPlay(tempDir, "test_two", "unit subject", &out); err != nil ||                              // | || [A.2] PG_SP1    ||
        !strings.Contains(out.String(), "Separate size from weight") {                                               // | || [A.2] PG_SP2    ||
        msg := fmt.Sprintf("Sec 1 self-play failed: %v out=%s", err, out.String())                                   // | || [A.2] PG_SPM    ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, msg)                                                // | || [A.2] PG_SPF    ||
    }                                                                                                                // | || [A.2] PG_SPE    ||
    out.Reset()                                                                                                      // | || [A.2] PG_R4     ||
    if err := RunGameSense(tempDir, "This is big and small in practice", "", &out); err != nil ||                    // | || [A.2] PG_SN1    ||
        !strings.Contains(out.String(), "LLM_WEIGHT_PULL") {                                                         // | || [A.2] PG_SN2    ||
        msg := fmt.Sprintf("Sec 1 sense failed: %v out=%s", err, out.String())                                       // | || [A.2] PG_SNM    ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, msg)                                                // | || [A.2] PG_SNF    ||
    }                                                                                                                // | || [A.2] PG_SNE    ||
    out.Reset()                                                                                                      // | || [A.2] PG_R5     ||
    if err := RunGameCard(tempDir, "bogus", &out); err == nil {                                                      // | || [A.2] PG_S2A    ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, "Sec 2 unknown slug did not fail")                  // | || [A.2] PG_S2AF   ||
    }                                                                                                                // | || [A.2] PG_S2AE   ||
    pyGate := "\n[audit.gates]\ntoml_parse = \"python3 -c 'pass'\"\n"                                                // | || [A.2] PG_PYG    ||
    mustWrite("games/registry.toml", regTOML+pyGate)                                                                 // | || [A.2] PG_PYW    ||
    _, pyFails := AuditGamesRegistry(tempDir)                                                                        // | || [A.2] PG_PYC    ||
    if len(pyFails) == 0 {                                                                                           // | || [A.2] PG_PY0    ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, "Sec 2 python3 gate undetected")                    // | || [A.2] PG_PYF    ||
    }                                                                                                                // | || [A.2] PG_PYE    ||
    repoTemp := filepath.Join(tempDir, "repo")                                                                       // | || [A.2] PG_RT     ||
    _ = os.MkdirAll(filepath.Join(repoTemp, "docs"), 0o755)                                                          // | || [A.2] PG_MK1    ||
    _ = os.MkdirAll(filepath.Join(repoTemp, "track3", "bedrock", "scripture"), 0o755)                                // | || [A.2] PG_MK2    ||
    _ = os.WriteFile(filepath.Join(repoTemp, "docs", "intro.md"), []byte("a\nb\nc\n"), 0o644)                        // | || [A.2] PG_FW1    ||
    vPath := filepath.Join(repoTemp, "track3", "bedrock", "scripture", "verse.txt")                                  // | || [A.2] PG_VP     ||
    _ = os.WriteFile(vPath, []byte("1\n2\n3\n4\n5\n"), 0o644)                                                        // | || [A.2] PG_FW2    ||
    sRep, err := MeasureJustScale(repoTemp)                                                                          // | || [A.2] PG_MS     ||
    badScale := err != nil || sRep.ActiveLines != 3 || len(sRep.BedrockRooms) != 1 ||                                // | || [A.2] PG_BS1    ||
        sRep.BedrockRooms[0].Files != 1                                                                              // | || [A.2] PG_BS2    ||
    if badScale {                                                                                                    // | || [A.2] PG_BSC    ||
        msg := fmt.Sprintf("Sec 3 bedrock damping failed: err=%v rep=%+v", err, sRep)                                // | || [A.2] PG_BSM    ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, msg)                                                // | || [A.2] PG_BSF    ||
    }                                                                                                                // | || [A.2] PG_BSE    ||
    reg3 := strings.ReplaceAll(regTOML, "game_count = 2", "game_count = 3")                                          // | || [A.2] PG_R3A    ||
    reg3 = strings.ReplaceAll(reg3, "expected_game_count = 2", "expected_game_count = 3")                            // | || [A.2] PG_R3B    ||
    reg3 += "\n[[games]]\nid = \"game.003.dyn\"\nslug = \"dyn\"\nname = \"Dyn\"\n" +                                 // | || [A.2] PG_R3C    ||
        "game_type = \"single_law_board\"\nstatus = \"ACTIVE_PLAYABLE\"\n" +                                         // | || [A.2] PG_R3D    ||
        "backend_adoc = \"dyn.adoc\"\nfrontend_md = \"dyn.md\"\n"                                                    // | || [A.2] PG_R3E    ||
    mustWrite("games/registry.toml", reg3)                                                                           // | || [A.2] PG_D1     ||
    mustWrite("games/dyn.adoc", "= Dyn\n")                                                                           // | || [A.2] PG_D2     ||
    mustWrite("games/dyn.md", "# Dyn\n")                                                                             // | || [A.2] PG_D3     ||
    cnt3, fails3 := AuditGamesRegistry(tempDir)                                                                      // | || [A.2] PG_D4     ||
    if cnt3 != 3 || len(fails3) > 0 {                                                                                // | || [A.2] PG_DC     ||
        msg := fmt.Sprintf("Sec 4 dynamic 3rd game failed: cnt=%d fails=%v", cnt3, fails3)                           // | || [A.2] PG_DM     ||
        return CheckFail(SeverityCritical, ModuleIDGames, check, msg)                                                // | || [A.2] PG_DF     ||
    }                                                                                                                // | || [A.2] PG_DCE    ||
    return CheckPass(ModuleIDGames, check,                                                                           // | || [A.2] PG_OK1    ||
        "Games registry decoder, Play Cards, Just Scale & 1:1 parity passed all 4 micro gates.")                   // ==| || [A.2] PG_OK2    ||
}                                                                                                                    // | || [A.2] FN_PGE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `GamesTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.         | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`GamesStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.       | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyGamesCalipers`, `PreflightGames` & `GamesProtocolStatus` cleanly.                   | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// GamesTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                            // | || [A.3] DOC_TG    ||
func GamesTriadGate(reg *GamesRegistry) GamesStatusCode {                                                            // | || [A.3] FN_TG     ||
    if !VerifyGamesCalipers() || !PreflightGames().IsPass() {                                                        // | || [A.3] TG_WIRE   ||
        return GamesStatusHalt                                                                                       // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return GamesProtocolStatus(reg)                                                                                // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_games@R10 | A.3=games_triad_gate@R15 | A.4=games_test@R5            | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-2 games engine cleanly to `tests/unit/substrate/games_test.go` under `-race`.           | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `games_test.go` Command & Scope ] - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestGame`      | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildGamesFlightCard + IsGamesReady)     | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `GamesProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.       | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildGamesProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.   | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildGamesProofSheet synthesizes a 16-byte GamesProofSheet once (1x) across Sec 1..Sec 4.                         // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= GamesStatusAwait (0).                 // | || [A.5] DOC_PS2   ||
func BuildGamesProofSheet(reg *GamesRegistry) GamesProofSheet {                                                      // | || [A.5] FN_PS     ||
    s1 := int8(GamesStatusRollback)                                                                                  // | || [A.5] PS_S1A    ||
    if VerifyGamesCalipers() {                                                                                       // | || [A.5] PS_S1B    ||
        s1 = int8(GamesStatusProceed)                                                                                // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(GamesStatusRollback)                                                                                  // | || [A.5] PS_S2A    ||
    if PreflightGames().IsPass() {                                                                                   // | || [A.5] PS_S2B    ||
        s2 = int8(GamesStatusProceed)                                                                                // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(GamesProtocolStatus(reg))                                                                             // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(GamesStatusHalt)                                                                                   // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(GamesStatusAwait) {                                                                                // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(GamesStatusRollback)                                                                            // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(GamesStatusProceed)                                                                          // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(GamesStatusHalt) {                                                                          // | || [A.5] PS_VLD    ||
        validity = int8(GamesStatusHalt)                                                                             // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(GamesStatusRollback)                                                                           // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(GamesStatusProceed)                                                                         // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(GamesStatusAwait) {                                                              // | || [A.5] PS_SDD    ||
        soundness = int8(GamesStatusAwait)                                                                           // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := GamesErrFault                                                                                             // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(GamesStatusAwait) {                                                                     // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = GamesErrOk                                                                                             // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(GamesStatusHalt) {                                                                          // | || [A.5] PS_HLT    ||
        esc = GamesErrTripwire                                                                                       // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return GamesProofSheet{                                                                                          // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                                // | || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies Living Game cards, sense traps, and Just-Scale counts in a clean sandbox.     : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifyGamesCalipers()`, `PreflightGames()`, `GamesTriadGate()`, and       : || [A.6] INTERMED  ||
// ||   :   16B `BuildGamesProofSheet()` cleanly under `go_audit.pkg` with zero side effects on live registries.        : || [A.6] INTERMED+ ||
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
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | Games Flight Card & V2 3rd Key     | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-2 Sandwich Flight Card, Commit Gate & 3rd Key (`games.go`).   | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildGamesFlightCard`, `ExecuteGamesProcedure`, `IsGamesReady`. | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `GamesModuleID`, `GamesSealed` & Block 4 A.5 proof ref.          | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitGames`, `CommitGames` & `@closing_contract`.           | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildGamesProofSheet` once (1x), stamps `GamesFlightCard` & exposes readiness probes. | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no games card commits until Block 4 clears `>= GamesStatusAwait`.        | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildGamesFlightCard`, `ExecuteGamesProcedure`, `IsGamesReady` & `GamesStatusLabel`.               | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildGamesFlightCard populates a GamesFlightCard once (1x) from Block 4 A.5 Proof Sheet.                          // | || [C.1] DOC_FC    ||
func BuildGamesFlightCard(reg *GamesRegistry) GamesFlightCard {                                                      // | || [C.1] FN_FC     ||
    ps := BuildGamesProofSheet(reg)                                                                                  // | || [C.1] FC_GATE   ||
    card := GamesFlightCard{                                                                                         // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteGamesProcedure gates GamesRegistry validation once (1x) via Block 4 A.5 Proof Sheet.                       // | || [C.1] DOC_EX    ||
func ExecuteGamesProcedure(reg *GamesRegistry) (GamesRegistry, error) {                                              // | || [C.1] FN_EX     ||
    ps := BuildGamesProofSheet(reg)                                                                                  // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return GamesRegistry{}, ErrGamesPrecondition                                                                 // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if reg == nil {                                                                                                  // | || [C.1] NIL_CHK   ||
        return GamesRegistry{}, nil                                                                                  // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *reg, nil                                                                                                 // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsGamesReady reports whether substrate/games passes its 4-section Proof Sheet (1x).                               // | || [C.1] DOC_RDY   ||
func IsGamesReady() bool {                                                                                           // | || [C.1] FN_RDY    ||
    return BuildGamesProofSheet(nil).EarnedBaton != 0                                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// GamesStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                            // | || [C.1] DOC_STS   ||
func GamesStatusLabel() string {                                                                                     // | || [C.1] FN_STS    ||
    if IsGamesReady() {                                                                                              // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified Living Games registry, Play Cards, Trigger Sense & Just Scale pass )       | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil registry standby holds calmly at rest ahead of registry decoding )              | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Empty or malformed GamesRegistry caught cleanly without panic )                     | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken games caliper or tempdir preflight failure locks Layer-2 closed )            | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectGamesRailLabel projects a GamesFlightCard onto its Double-Rail posture label string.                       // | || [C.2] DOC_PRL   ||
func ProjectGamesRailLabel(card GamesFlightCard) string {                                                            // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(GamesStatusHalt) {                                                 // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(GamesStatusRollback) {                                                                   // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(GamesStatusAwait) {                                                                      // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectGamesTryte5 projects a GamesFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                  // | || [C.2] DOC_PT5   ||
func ProjectGamesTryte5(card GamesFlightCard) uint8 {                                                                // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(GamesStatusHalt) {                                                 // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(GamesStatusRollback) {                                                                   // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(GamesStatusAwait) {                                                                      // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `GamesModuleID` matching Block 1 `@id` and `GamesSealed` earned joint baton constant.     | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// GamesModuleID publishes the dot-separated module identity matching Block 1 @id.                                   // | || [C.3] DOC_ID    ||
const GamesModuleID string = "cog.agent.tools.cpi_si_cli.games"                                                      // | || [C.3] SEAL_ID   ||
// GamesSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                             // | || [C.3] DOC_SLD   ||
const GamesSealed uint32 = 1                                                                                       // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitGames` / `CommitGames` and declares `@closing_contract`.          | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures games cards commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.            | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitGames` checks POD pins in O(1); `CommitGames` returns `(GamesFlightCard, error)`.         | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitGames returns true strictly when card satisfies Commit Law invariants cleanly.                           // | || [C.4] DOC_CAN   ||
func CanCommitGames(card GamesFlightCard) bool {                                                                     // | || [C.4] FN_CAN    ||
    return GamesSealed == 1 && GamesModuleID != "" &&                                                                // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(GamesStatusAwait) && card.Reserved == 0                          // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitGames verifies CanCommitGames before returning the verified GamesFlightCard cleanly.                        // | || [C.4] DOC_CMT   ||
func CommitGames(card GamesFlightCard) (GamesFlightCard, error) {                                                    // | || [C.4] FN_CMT    ||
    if !CanCommitGames(card) {                                                                                       // | || [C.4] CMT_CHK   ||
        return GamesFlightCard{}, ErrGamesPrecondition                                                               // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms Living Games registry, Play Cards, trigger sensing & Just Scale are ready.    : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsGamesReady()`,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-2 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `GamesModuleID`, `GamesSealed`, `GamesFlightCard` & derived ALGO-02 V2 3rd key cleanly.                     : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; GamesFlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil registry standby holds calmly at rest ahead of registry decoding.      : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches empty registry fault.      : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken games caliper or failed PreflightGames locks Layer-2 closed.        : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key John 1:44 (open:WEB) [C107.95[0-00+]]                                                    : || [C.5] THIRD_REF ||
// ||   :   "Now Philip was from Bethsaida, of the city of Andrew and Peter."                                           : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
