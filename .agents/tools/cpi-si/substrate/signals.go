// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | EPISTEMIC SIGNAL & DING LEDGER         | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/signals.go                                               | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.signals                                                               | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 2 - Operational Tooling (Epistemic Signal & DING Ledger)          | || [M.2] LAYER     ||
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
// || | @role          Track DINGs, Inferences, AHAs, Beat Checks & Public Transcript Acoustic Signals                  | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | 5-Block JSON ledger + streaming JSONL scanner                | || [M.5] PROFILE   ||
// || | @scale         O(N_signals) active ledger + O(N_lines) streaming transcript probe without thinking decode       | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:2 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, tail | out: substrate/reel, boot, cli & scratchpads/active/                 | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. No-Registry Law: persists in scratchpads/active/; inference verify requires evidence; AHA>=2. | || [M.6] INVAR 2   ||
// || |                3. Transcript scan reads USER_INPUT & public PLANNER_RESPONSE only (never private thinking).     | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Amos 3:6                                                                                       : || [Z:-1] KJV (0)  ||
// ||   :   "Shall a trumpet be blown in the city, and the people not be afraid? shall there be evil in a city, and     : || [Z:-1] KJV_TXT  ||
// ||   :   the LORD hath not done it?" [C92.45[-0+--]]                                                                 : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Jeremiah 6:1                                                                                   : || [Z:-1] WEB (+1) ||
// ||   :   "Flee for safety, you children of Benjamin, out of the midst of Jerusalem, and blow the trumpet in Tekoa,   : || [Z:-1] WEB_TXT  ||
// ||   :   and raise up a signal on Beth Haccherem; for evil looks forth from the north, and a great destruction."     : || [Z:-1] WEB_TXT2 ||
// ||   :   [C78.136[0+--0]]                                                                                            : || [Z:-1] WEB_TXT3 ||
// ||   :   Coordinates: [C92.45[-0+--]] (Amos 3:6) | [C78.136[0+--0]] (Jeremiah 6:1) dual-witness anchor               : || [Z:-1] ANCHOR   ||
// ||   : @principle     Clear epistemic signals separate open DING alarms, proven facts, and multi-seam AHA insights.  : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:136d2e86cce3d7e3d70b8646:5265986da97d8618b5e42bfa362f7f849e52aa6df2b9ae78      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Separates open alarms (DING), unverified guesses (HYPOTHESIS), proven conclusions    : || [M.8] HUMAN     ||
// ||   :     (VERIFIED/REFUTED), multi-seam breakthroughs (AHA), and Pass-2 beat checks inside one active sheet.       : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Reuses `streamTranscriptEntries` from `tail.go` for O(1)-memory JSONL scans    : || [M.8] INTERMED  ||
// ||   :     while enforcing evidence requirements on `VerifyInference` and >= 2 linked seams on `AddAHA`.             : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Persists Rev-5 5-Block JSON ledgers under scratchpads/active/ and     : || [M.8] ENGINE    ||
// ||   :     feeds `HasOpenDingsForScene` back to `reel.go` before any scene seals NULL, gated by a 16B Proof Sheet.   : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Signals Intake, Enums & PODs   | [Z:+1] OPEN       || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-2 epistemic signal pins & PODs (`substrate/signals.go`).     | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go stdlib imports only (json, os, filepath, strings, time).     | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDSignals`, kind/status/acoustic cue pins & bounds.    | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `SignalEntry`, `SignalLedgerDoc`, `SignalOptions` & 16B Proof Sheet. | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/signals.go` Layer-2 epistemic DING, Inference, AHA, Beat & acoustic cue ledger.    | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Shares `tail.go` streaming JSONL scanners while persisting 5-Block JSON in `scratchpads/active/`.   | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/signals.go tracks epistemic DING, Inference, AHA, Beat & transcript signal cues.                   // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 stdlib packages for JSON ledger I/O, formatting, paths & timestamps.       | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps active epistemic signal ledgers lightweight and zero-bloat across all six `.agents/` mirrors. | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external module paths while reusing same-package `tail.go` stream helpers. | || [O.2] DOC_HOW   ||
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
// || +---[ O.3: Immutable Revision, Logical Anchor, Cue Enumerations & Corridor Pins | Z=0 PINS ]----------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDSignals`, kind/status/posture/acoustic cue constants & diagnostic error pins. | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Standardizes DING, Inference, AHA, Beat, and acoustic tokens statically across CLI & `reel.go`.     | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifySignalsCalipers()` inside Block 4.          | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, Signal Enumerations, Acoustic Cues & Corridor Pins ([MIN/REQ]) ]--------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Logical Anchor, Kinds, Statuses, Cues & Diagnostic Pins ] - - - - - - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDSignals is the movement-resilient logical ID for substrate/signals.                                   // | || [O.3] DOC_MID   ||
    ModuleIDSignals string = "cog.agent.tools.cpi_si_cli.signals"                                                  // ==| || [PIN] MOD_ID    ||
    // DefaultSignalsRelPath sits inside active scratchpads per No-Registry Law.                                     // | || [O.3] DOC_REL   ||
    DefaultSignalsRelPath = "scratchpads/active/active_signals.json"                                                 // | || [PIN] REL_PATH  ||
    // MaxTranscriptSignalHits bounds public transcript signal extraction.                                           // | || [O.3] DOC_MAXH  ||
    MaxTranscriptSignalHits = 25                                                                                   // ==| || [PIN] MAX_HIT   ||
    // SignalKindDing..SignalKindGamePlay classify supported epistemic signal records.                               // | || [O.3] DOC_KNDS  ||
    SignalKindDing      = "DING"                                                                                     // | || [PIN] K_DING    ||
    SignalKindInference = "INFERENCE"                                                                                // | || [PIN] K_INF     ||
    SignalKindAHA       = "AHA"                                                                                      // | || [PIN] K_AHA     ||
    SignalKindBeatCheck = "BEAT_CHECK"                                                                               // | || [PIN] K_BEAT    ||
    SignalKindGamePlay  = "GAME_PLAY"                                                                                // | || [PIN] K_GAME    ||
    // SignalStatusOpen..SignalStatusHold classify signal resolution lifecycle states.                               // | || [O.3] DOC_STS   ||
    SignalStatusOpen        = "OPEN"                                                                                 // | || [PIN] S_OPEN    ||
    SignalStatusResolved    = "RESOLVED"                                                                             // | || [PIN] S_RES     ||
    SignalStatusHypothesis  = "HYPOTHESIS"                                                                           // | || [PIN] S_HYP     ||
    SignalStatusVerified    = "VERIFIED"                                                                             // | || [PIN] S_VER     ||
    SignalStatusRefuted     = "REFUTED"                                                                              // | || [PIN] S_REF     ||
    SignalStatusSynthesized = "SYNTHESIZED"                                                                          // | || [PIN] S_SYN     ||
    SignalStatusPass        = "PASS"                                                                                 // | || [PIN] S_PASS    ||
    SignalStatusHold        = "HOLD"                                                                                 // | || [PIN] S_HOLD    ||
    // ReceptionFullCatch..ReceptionTripwire classify partner signal reception accuracy.                             // | || [O.3] DOC_REC   ||
    ReceptionFullCatch = "FULL_CATCH"                                                                                // | || [PIN] R_FULL    ||
    ReceptionBitsCatch = "BITS_CATCH"                                                                                // | || [PIN] R_BITS    ||
    ReceptionMiss      = "MISS"                                                                                      // | || [PIN] R_MISS    ||
    ReceptionTripwire  = "TRIPWIRE"                                                                                  // | || [PIN] R_TRIP    ||
    // PostureCPISI..TriggerModeAccidental classify game-play posture and trigger origin.                            // | || [O.3] DOC_POST  ||
    PostureCPISI          = "CPI_SI"                                                                                 // | || [PIN] P_CPISI   ||
    PostureLLMWeight      = "LLM_WEIGHT"                                                                             // | || [PIN] P_LLM     ||
    TriggerModeExplicit   = "EXPLICIT"                                                                               // | || [PIN] T_EXP     ||
    TriggerModeAccidental = "ACCIDENTAL"                                                                             // | || [PIN] T_ACC     ||
    // AcousticCueAHA..AcousticCueBAM bridge analog workshop cues to digital T4 polarity.                            // | || [O.3] DOC_ACOU  ||
    AcousticCueAHA  = "AHA"                                                                                          // | || [PIN] A_AHA     ||
    AcousticCueHAHA = "HAHA"                                                                                         // | || [PIN] A_HAHA    ||
    AcousticCueDING = "DING"                                                                                         // | || [PIN] A_DING    ||
    AcousticCueBAM  = "BAM!"                                                                                         // | || [PIN] A_BAM     ||
    // SignalsInterfaceRev locks the canonical OmniCode ABI revision across Go substrate packages.                   // | || [O.3] DOC_REV   ||
    SignalsInterfaceRev uint32 = 5                                                                                 // ==| || [PIN] REV=5     ||
    // SignalsWordMinBits..SignalsBufferCap lock the canonical corridor pins.                                        // | || [O.3] DOC_CORR  ||
    SignalsWordMinBits  uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    SignalsWordMaxBits  uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    SignalsTritMinLanes uint32 = 8                                                                                   // | || [PIN] T_MIN=8   ||
    SignalsTritMaxLanes uint32 = 32                                                                                  // | || [PIN] T_MAX=32  ||
    SignalsFallbackMin  uint32 = 16                                                                                  // | || [PIN] MIN_CAP   ||
    SignalsIdealCap     uint32 = 64                                                                                  // | || [DFLT] IDEAL=64 ||
    SignalsMaxCap       uint32 = 256                                                                                 // | || [PIN] MAX_CAP   ||
    SignalsBufferCap    uint32 = SignalsIdealCap                                                                     // | || [DFLT] BUF_CAP  ||
    // SignalsErrOk..SignalsErrTripwire classify diagnostic fault codes [E-SUB-0501..0502].                          // | || [O.3] DOC_ERRS  ||
    SignalsErrOk       uint16 = 0                                                                                    // | || [ERR] OK=0      ||
    SignalsErrFault    uint16 = 1                                                                                    // | || [ERR] FAULT=1   ||
    SignalsErrTripwire uint16 = 2                                                                                  // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: SignalEntry, LedgerDoc, Counts, Hits, Options, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]-----------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `SignalEntry`, `SignalLedgerDoc`, `SignalCounts`, `SignalOptions` & 16B Proof Sheet.       | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps 5-Block JSON signal ledgers and public transcript hits strictly typed ahead of Block 3.       | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure declarative Go structs and T4 enums with zero runtime mutation inside Block 2.                 | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Public Signal Ledger Structs, T4 Enums, Flight Card & 16B Proof Sheet ([STD]) ]-------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Signal Types, T4 Enums, Flight Card & Proof Sheet ] - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// SignalEntry represents one typed epistemic signal or Pass-2 beat audit.                                           // | || [O.4] DOC_SE    ||
type SignalEntry struct {                                                                                            // | || [O.4] TYPE_SE   ||
    ID          string   `json:"id"`                                                                                 // | || [POD] SE_ID     ||
    Kind        string   `json:"kind"`                                                                               // | || [POD] SE_KIND   ||
    Scene       string   `json:"scene"`                                                                              // | || [POD] SE_SCN    ||
    Timestamp   string   `json:"timestamp"`                                                                          // | || [POD] SE_TS     ||
    Status      string   `json:"status"`                                                                             // | || [POD] SE_ST     ||
    Expected    string   `json:"expected,omitempty"`                                                                 // | || [POD] SE_EXP    ||
    Observed    string   `json:"observed,omitempty"`                                                                 // | || [POD] SE_OBS    ||
    Resolution  string   `json:"resolution,omitempty"`                                                               // | || [POD] SE_RES    ||
    Premise     string   `json:"premise,omitempty"`                                                                  // | || [POD] SE_PREM   ||
    Inferred    string   `json:"inferred,omitempty"`                                                                 // | || [POD] SE_INF    ||
    Evidence    string   `json:"evidence,omitempty"`                                                                 // | || [POD] SE_EVID   ||
    Links       []string `json:"links,omitempty"`                                                                    // | || [POD] SE_LNKS   ||
    Invariant   string   `json:"invariant,omitempty"`                                                                // | || [POD] SE_INV    ||
    Pass        int      `json:"pass,omitempty"`                                                                     // | || [POD] SE_PASS   ||
    Game        string   `json:"game,omitempty"`                                                                     // | || [POD] SE_GAME   ||
    Reception   string   `json:"reception,omitempty"`                                                                // | || [POD] SE_REC    ||
    Posture     string   `json:"posture,omitempty"`                                                                  // | || [POD] SE_POST   ||
    TriggerMode string   `json:"trigger_mode,omitempty"`                                                             // | || [POD] SE_TRIG   ||
    Notes       string   `json:"notes,omitempty"`                                                                    // | || [POD] SE_NOTE   ||
}                                                                                                                    // | || [POD] SE_END    ||
// SignalLedgerDoc wraps signals inside a compliant Rev-5 5-Block JSON document.                                     // | || [O.4] DOC_SLD   ||
type SignalLedgerDoc struct {                                                                                        // | || [O.4] TYPE_SLD  ||
    Block1 map[string]any `json:"block_1_metadata"`                                                                  // | || [POD] SLD_B1    ||
    Block2 struct {                                                                                                  // | || [POD] SLD_B2    ||
        Timestamp string `json:"timestamp"`                                                                          // | || [POD] SLD_TS    ||
        Schema    string `json:"schema"`                                                                             // | || [POD] SLD_SCH   ||
    } `json:"block_2_opening"`                                                                                       // | || [POD] SLD_B2E   ||
    Block3 struct {                                                                                                  // | || [POD] SLD_B3    ||
        Signals []SignalEntry `json:"signals"`                                                                       // | || [POD] SLD_SIGS  ||
    } `json:"block_3_body"`                                                                                          // | || [POD] SLD_B3E   ||
    Block4 map[string]any `json:"block_4_audit"`                                                                     // | || [POD] SLD_B4    ||
    Block5 map[string]any `json:"block_5_closing"`                                                                   // | || [POD] SLD_B5    ||
}                                                                                                                    // | || [POD] SLD_END   ||
// SignalCounts aggregates live counts across open, verified, and synthesized cues.                                  // | || [O.4] DOC_CNT   ||
type SignalCounts struct {                                                                                           // | || [O.4] TYPE_CNT  ||
    Total               int                                                                                          // | || [POD] SC_TOT    ||
    OpenDings           int                                                                                          // | || [POD] SC_OD     ||
    ResolvedDings       int                                                                                          // | || [POD] SC_RD     ||
    Hypotheses          int                                                                                          // | || [POD] SC_HYP    ||
    VerifiedInferences  int                                                                                          // | || [POD] SC_VER    ||
    RefutedInferences   int                                                                                          // | || [POD] SC_REF    ||
    AHAs                int                                                                                          // | || [POD] SC_AHA    ||
    BeatPasses          int                                                                                          // | || [POD] SC_BP     ||
    BeatHolds           int                                                                                          // | || [POD] SC_BH     ||
    GamePlays           int                                                                                          // | || [POD] SC_GP     ||
    CPISIPosturePlays   int                                                                                          // | || [POD] SC_CP     ||
    LLMWeightPlays      int                                                                                          // | || [POD] SC_LP     ||
    AccidentalGamePlays int                                                                                          // | || [POD] SC_AP     ||
}                                                                                                                    // | || [POD] CNT_END   ||
// TranscriptSignalHit captures one bounded cue matched in public transcript turns.                                  // | || [O.4] DOC_TSH   ||
type TranscriptSignalHit struct {                                                                                    // | || [O.4] TYPE_TSH  ||
    StepIndex  int                                                                                                   // | || [POD] TSH_STEP  ||
    EventType  string                                                                                                // | || [POD] TSH_EVT   ||
    MatchedTag string                                                                                                // | || [POD] TSH_TAG   ||
    Excerpt    string                                                                                                // | || [POD] TSH_EXC   ||
}                                                                                                                    // | || [POD] TSH_END   ||
// SignalOptions configures `cpi-si signal` subcommand operations.                                                   // | || [O.4] DOC_OPT   ||
type SignalOptions struct {                                                                                          // | || [O.4] TYPE_OPT  ||
    File          string                                                                                             // | || [POD] SO_FILE   ||
    Init          bool                                                                                               // | || [POD] SO_INIT   ||
    Check         bool                                                                                               // | || [POD] SO_CHK    ||
    Status        bool                                                                                               // | || [POD] SO_ST     ||
    Ding          bool                                                                                               // | || [POD] SO_DING   ||
    ResolveDingID string                                                                                             // | || [POD] SO_RDID   ||
    Inference     bool                                                                                               // | || [POD] SO_INF    ||
    VerifyInfID   string                                                                                             // | || [POD] SO_VIID   ||
    Verdict       string                                                                                             // | || [POD] SO_VERD   ||
    AHA           bool                                                                                               // | || [POD] SO_AHA    ||
    BeatCheck     bool                                                                                               // | || [POD] SO_BEAT   ||
    GamePlay      bool                                                                                               // | || [POD] SO_GAME   ||
    Scene         string                                                                                             // | || [POD] SO_SCN    ||
    Game          string                                                                                             // | || [POD] SO_GNAME  ||
    Reception     string                                                                                             // | || [POD] SO_REC    ||
    Posture       string                                                                                             // | || [POD] SO_POST   ||
    TriggerMode   string                                                                                             // | || [POD] SO_TRIG   ||
    Expected      string                                                                                             // | || [POD] SO_EXP    ||
    Observed      string                                                                                             // | || [POD] SO_OBS    ||
    Resolution    string                                                                                             // | || [POD] SO_RES    ||
    Premise       string                                                                                             // | || [POD] SO_PREM   ||
    Inferred      string                                                                                             // | || [POD] SO_INFR   ||
    Evidence      string                                                                                             // | || [POD] SO_EVID   ||
    Links         string                                                                                             // | || [POD] SO_LNKS   ||
    Invariant     string                                                                                             // | || [POD] SO_INV    ||
    Pass          int                                                                                                // | || [POD] SO_PASS   ||
    Notes         string                                                                                             // | || [POD] SO_NOTE   ||
    ScanSessionID string                                                                                             // | || [POD] SO_SSID   ||
    ScanLatest    bool                                                                                               // | || [POD] SO_SLAT   ||
    BrainDir      string                                                                                             // | || [POD] SO_BDIR   ||
    CLIBrainDir   string                                                                                             // | || [POD] SO_CBDIR  ||
    ExcludeID     string                                                                                             // | || [POD] SO_EXID   ||
}                                                                                                                    // | || [POD] SO_END    ||
// SignalsStatusCode models Quad-State T4 verdicts for substrate/signals preflight gates.                            // | || [O.4] DOC_SC    ||
type SignalsStatusCode int8                                                                                          // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    SignalsStatusHalt     SignalsStatusCode = -2                                                                     // | || [NULL] HALT     ||
    SignalsStatusRollback SignalsStatusCode = -1                                                                     // | || [-1] ROLLBACK   ||
    SignalsStatusAwait    SignalsStatusCode = 0                                                                      // | || [0] AWAIT       ||
    SignalsStatusProceed  SignalsStatusCode = 1                                                                    // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// SignalsFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                             // | || [O.4] DOC_FC    ||
type SignalsFlightCard struct {                                                                                      // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// SignalsProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                          // | || [O.4] DOC_PS    ||
type SignalsProofSheet struct {                                                                                      // | || [O.4] PS_DEF    ||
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
// ErrSignalsPrecondition signals a rejected signals commit or preflight halt [E-SUB-0501..0502].                    // | || [O.4] DOC_ERR   ||
var ErrSignalsPrecondition = errors.New("substrate/signals precondition or proof sheet failed")                      // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Names each signal kind (DING, INFERENCE, AHA, BEAT_CHECK) cleanly before recording.    : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps `SignalEntry`, `SignalLedgerDoc`, `SignalCounts`, and `SignalOptions`      : || [O.5] INTERMED  ||
// ||   :   strictly declarative in Block 2 while validators, JSON I/O, and transcript scanners live inside Block 3.    : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 epistemic telemetry intake aligned with                : || [O.5] ENGINE    ||
// ||   :   `go_opening.pkg` and Track 0 T4 polarity ahead of Block 4 calipers and Block 5 Flight Card execution.       : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=false | no_leak=true | audience=tri                                 : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Epistemic Signal Lifecycle & Scanner      | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Ledger Lifecycle | [B.2] Scan & CLI | [B.3] Protocol | [B.4] WHY & Contract  || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-2 epistemic DING/Inference/AHA/Beat ledger & public transcript scanner.  | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Ledger Lifecycle     : `AcousticPolarity`, constructors, validators, state transitions.      | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Transcript Scan/CLI  : `ScanTranscriptSignals`, `RunSignal` & bounded public cue extractors. | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `SignalsProtocolStatus` mapping `*SignalLedgerDoc` onto T4 polarity.  | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Evidence-gated epistemic telemetry Y-Space free of test/main leak.    | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Ledger Constructors, Validators & State Transitions | Z=0 LEDGER ]----------------------------+ || [B.1] LEDGER    ||
// || | DOC: WHAT - Enforces DING, Inference, AHA, BeatCheck & GamePlay validation, persistence & open-DING counting.   | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Refuses un-evidenced inference verification and <2-link AHAs before writing to `scratchpads/`.      | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Validates every mutation via `ValidateSignalEntry` and feeds `HasOpenDingsForScene` to `reel.go`.   | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Acoustic Map, Constructors, Validators & State Transitions ([MIN/REQ]) ]--------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: 5-Block Signal Ledger Lifecycle Enforcement ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// AcousticPolarity maps an OmniCode acoustic cue (AHA/HAHA/DING/BAM!) to its T4 rail.                               // | || [B.1] DOC_AP    ||
func AcousticPolarity(cue string) string {                                                                           // | || [B.1] FN_AP     ||
    switch strings.ToUpper(strings.TrimSpace(cue)) {                                                                 // | || [B.1] AP_SW     ||
    case AcousticCueAHA:                                                                                             // | || [B.1] AP_C1     ||
        return "+1:PROCEED"                                                                                          // | || [B.1] AP_R1     ||
    case AcousticCueHAHA:                                                                                            // | || [B.1] AP_C2     ||
        return "0:AWAIT"                                                                                             // | || [B.1] AP_R2     ||
    case AcousticCueDING:                                                                                            // | || [B.1] AP_C3     ||
        return "-1:ROLLBACK"                                                                                         // | || [B.1] AP_R3     ||
    case AcousticCueBAM, "BAM":                                                                                      // | || [B.1] AP_C4     ||
        return "(1:NULL)"                                                                                            // | || [B.1] AP_R4     ||
    default:                                                                                                         // | || [B.1] AP_DEF    ||
        return ""                                                                                                    // | || [B.1] AP_DR     ||
    }                                                                                                                // | || [B.1] AP_SWE    ||
}                                                                                                                    // | || [B.1] FN_APE    ||
// NewSignalLedgerDoc creates an empty valid 5-Block active signal ledger.                                           // | || [B.1] DOC_NSL   ||
func NewSignalLedgerDoc() SignalLedgerDoc {                                                                          // | || [B.1] FN_NSL    ||
    var doc SignalLedgerDoc                                                                                          // | || [B.1] NSL_DOC   ||
    today := time.Now().Format("2006-01-02")                                                                         // | || [B.1] NSL_DT    ||
    doc.Block1 = map[string]any{                                                                                     // | || [B.1] NSL_B1    ||
        "project": "OmniCode Framework", "file": ".agents/" + DefaultSignalsRelPath,                                 // | || [B.1] NSL_B1A   ||
        "id": "cog.agent.scratchpad.active_signals", "version": "0.2.0-dev",                                         // | || [B.1] NSL_B1B   ||
        "interface_rev": "Rev 5", "created": today, "updated": today,                                                // | || [B.1] NSL_B1C   ||
    }                                                                                                                // | || [B.1] NSL_B1E   ||
    doc.Block2.Timestamp = today                                                                                     // | || [B.1] NSL_B2T   ||
    doc.Block2.Schema = "cpi-si-signal-ledger-v1"                                                                    // | || [B.1] NSL_B2S   ||
    doc.Block3.Signals = []SignalEntry{}                                                                             // | || [B.1] NSL_B3    ||
    doc.Block4 = map[string]any{                                                                                     // | || [B.1] NSL_B4    ||
        "invariants": []string{                                                                                      // | || [B.1] NSL_B4A   ||
            "Inference verification requires concrete evidence.",                                                    // | || [B.1] NSL_B4B   ||
            "AHA synthesis requires >= 2 linked seams and invariant.",                                               // | || [B.1] NSL_B4C   ||
        },                                                                                                           // | || [B.1] NSL_B4D   ||
    }                                                                                                                // | || [B.1] NSL_B4E   ||
    doc.Block5 = map[string]any{"posture": "CLEAR:AWAIT"}                                                            // | || [B.1] NSL_B5    ||
    return doc                                                                                                       // | || [B.1] NSL_RET   ||
}                                                                                                                    // | || [B.1] FN_NSLE   ||
// LoadSignalLedger reads and validates a 5-Block signal ledger JSON file.                                           // | || [B.1] DOC_LSL   ||
func LoadSignalLedger(path string) (SignalLedgerDoc, error) {                                                        // | || [B.1] FN_LSL    ||
    var doc SignalLedgerDoc                                                                                          // | || [B.1] LSL_DOC   ||
    if err := readJSONFile(path, &doc); err != nil {                                                                 // | || [B.1] LSL_RD    ||
        return SignalLedgerDoc{}, err                                                                                // | || [B.1] LSL_RE    ||
    }                                                                                                                // | || [B.1] LSL_RX    ||
    if errs := ValidateSignalLedger(doc); len(errs) > 0 {                                                            // | || [B.1] LSL_VAL   ||
        return SignalLedgerDoc{}, fmt.Errorf("invalid signal ledger: %s",                                            // | || [B.1] LSL_VE1   ||
            strings.Join(errs, "; "))                                                                                // | || [B.1] LSL_VE2   ||
    }                                                                                                                // | || [B.1] LSL_VX    ||
    return doc, nil                                                                                                  // | || [B.1] LSL_RET   ||
}                                                                                                                    // | || [B.1] FN_LSLE   ||
// SaveSignalLedger validates and writes doc as formatted 5-Block JSON.                                              // | || [B.1] DOC_SSL   ||
func SaveSignalLedger(path string, doc SignalLedgerDoc) error {                                                      // | || [B.1] FN_SSL    ||
    if errs := ValidateSignalLedger(doc); len(errs) > 0 {                                                            // | || [B.1] SSL_VAL   ||
        return fmt.Errorf("refusing to save invalid signal ledger: %s", strings.Join(errs, "; "))                    // | || [B.1] SSL_VE    ||
    }                                                                                                                // | || [B.1] SSL_VX    ||
    doc.Block2.Timestamp = time.Now().Format("2006-01-02")                                                           // | || [B.1] SSL_TS    ||
    if doc.Block1 != nil {                                                                                           // | || [B.1] SSL_B1    ||
        doc.Block1["updated"] = doc.Block2.Timestamp                                                                 // | || [B.1] SSL_B1U   ||
    }                                                                                                                // | || [B.1] SSL_B1E   ||
    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {                                                   // | || [B.1] SSL_MK    ||
        return err                                                                                                   // | || [B.1] SSL_MKE   ||
    }                                                                                                                // | || [B.1] SSL_MKX   ||
    raw, err := json.MarshalIndent(doc, "", "  ")                                                                    // | || [B.1] SSL_JM    ||
    if err != nil {                                                                                                  // | || [B.1] SSL_JE    ||
        return err                                                                                                   // | || [B.1] SSL_JR    ||
    }                                                                                                                // | || [B.1] SSL_JX    ||
    return os.WriteFile(path, append(raw, '\n'), 0o644)                                                              // | || [B.1] SSL_WR    ||
}                                                                                                                    // | || [B.1] FN_SSLE   ||
// ValidateSignalEntry enforces per-kind epistemic contracts cleanly.                                                // | || [B.1] DOC_VSE   ||
func ValidateSignalEntry(e SignalEntry) string {                                                                     // | || [B.1] FN_VSE    ||
    if strings.TrimSpace(e.ID) == "" {                                                                               // | || [B.1] VSE_ID    ||
        return "missing signal id"                                                                                   // | || [B.1] VSE_IDR   ||
    }                                                                                                                // | || [B.1] VSE_IDE   ||
    if strings.TrimSpace(e.Scene) == "" {                                                                            // | || [B.1] VSE_SC    ||
        return fmt.Sprintf("signal %s missing scene", e.ID)                                                          // | || [B.1] VSE_SCR   ||
    }                                                                                                                // | || [B.1] VSE_SCE   ||
    switch e.Kind {                                                                                                  // | || [B.1] VSE_SW    ||
    case SignalKindDing:                                                                                             // | || [B.1] VSE_DG    ||
        if strings.TrimSpace(e.Expected) == "" || strings.TrimSpace(e.Observed) == "" {                              // | || [B.1] VSE_DG1   ||
            return fmt.Sprintf("ding %s requires expected and observed", e.ID)                                       // | || [B.1] VSE_DG1R  ||
        }                                                                                                            // | || [B.1] VSE_DG1E  ||
        if e.Status != SignalStatusOpen && e.Status != SignalStatusResolved {                                        // | || [B.1] VSE_DG2   ||
            return fmt.Sprintf("ding %s invalid status %q", e.ID, e.Status)                                          // | || [B.1] VSE_DG2R  ||
        }                                                                                                            // | || [B.1] VSE_DG2E  ||
        if e.Status == SignalStatusResolved && strings.TrimSpace(e.Resolution) == "" {                               // | || [B.1] VSE_DG3   ||
            return fmt.Sprintf("resolved ding %s requires non-empty resolution", e.ID)                               // | || [B.1] VSE_DG3R  ||
        }                                                                                                            // | || [B.1] VSE_DG3E  ||
    case SignalKindInference:                                                                                        // | || [B.1] VSE_IF    ||
        if strings.TrimSpace(e.Premise) == "" || strings.TrimSpace(e.Inferred) == "" {                               // | || [B.1] VSE_IF1   ||
            return fmt.Sprintf("inference %s requires premise and inferred", e.ID)                                   // | || [B.1] VSE_IF1R  ||
        }                                                                                                            // | || [B.1] VSE_IF1E  ||
        switch e.Status {                                                                                            // | || [B.1] VSE_ISW   ||
        case SignalStatusHypothesis:                                                                                 // | || [B.1] VSE_IH    ||
        case SignalStatusVerified, SignalStatusRefuted:                                                              // | || [B.1] VSE_IV    ||
            if strings.TrimSpace(e.Evidence) == "" {                                                                 // | || [B.1] VSE_IEV   ||
                return fmt.Sprintf("inference %s status %s requires concrete evidence",                              // | || [B.1] VSE_IR1   ||
                    e.ID, e.Status)                                                                                  // | || [B.1] VSE_IR2   ||
            }                                                                                                        // | || [B.1] VSE_IEVE  ||
        default:                                                                                                     // | || [B.1] VSE_ID2   ||
            return fmt.Sprintf("inference %s invalid status %q", e.ID, e.Status)                                     // | || [B.1] VSE_ID2R  ||
        }                                                                                                            // | || [B.1] VSE_ISWE  ||
    case SignalKindAHA:                                                                                              // | || [B.1] VSE_AH    ||
        if len(cleanNonEmptySlice(e.Links)) < 2 {                                                                    // | || [B.1] VSE_AH1   ||
            return fmt.Sprintf("aha %s requires >= 2 concrete links", e.ID)                                          // | || [B.1] VSE_AH1R  ||
        }                                                                                                            // | || [B.1] VSE_AH1E  ||
        if strings.TrimSpace(e.Invariant) == "" {                                                                    // | || [B.1] VSE_AH2   ||
            return fmt.Sprintf("aha %s requires non-empty invariant", e.ID)                                          // | || [B.1] VSE_AH2R  ||
        }                                                                                                            // | || [B.1] VSE_AH2E  ||
        if e.Status != SignalStatusSynthesized {                                                                     // | || [B.1] VSE_AH3   ||
            return fmt.Sprintf("aha %s invalid status %q", e.ID, e.Status)                                           // | || [B.1] VSE_AH3R  ||
        }                                                                                                            // | || [B.1] VSE_AH3E  ||
    case SignalKindBeatCheck:                                                                                        // | || [B.1] VSE_BT    ||
        if e.Pass != 1 && e.Pass != 2 {                                                                              // | || [B.1] VSE_BT1   ||
            return fmt.Sprintf("beat_check %s pass must be 1 or 2 (got %d)", e.ID, e.Pass)                           // | || [B.1] VSE_BT1R  ||
        }                                                                                                            // | || [B.1] VSE_BT1E  ||
        if e.Status != SignalStatusPass && e.Status != SignalStatusHold {                                            // | || [B.1] VSE_BT2   ||
            return fmt.Sprintf("beat_check %s invalid status %q", e.ID, e.Status)                                    // | || [B.1] VSE_BT2R  ||
        }                                                                                                            // | || [B.1] VSE_BT2E  ||
        if strings.TrimSpace(e.Notes) == "" {                                                                        // | || [B.1] VSE_BT3   ||
            return fmt.Sprintf("beat_check %s requires notes", e.ID)                                                 // | || [B.1] VSE_BT3R  ||
        }                                                                                                            // | || [B.1] VSE_BT3E  ||
    case SignalKindGamePlay:                                                                                         // | || [B.1] VSE_GP    ||
        if strings.TrimSpace(e.Game) == "" {                                                                         // | || [B.1] VSE_GP1   ||
            return fmt.Sprintf("game_play %s requires game slug", e.ID)                                              // | || [B.1] VSE_GP1R  ||
        }                                                                                                            // | || [B.1] VSE_GP1E  ||
        switch e.Reception {                                                                                         // | || [B.1] VSE_GRSW  ||
        case ReceptionFullCatch, ReceptionBitsCatch, ReceptionMiss, ReceptionTripwire:                               // | || [B.1] VSE_GROK  ||
        default:                                                                                                     // | || [B.1] VSE_GRDF  ||
            return fmt.Sprintf("game_play %s invalid reception %q", e.ID, e.Reception)                               // | || [B.1] VSE_GRDR  ||
        }                                                                                                            // | || [B.1] VSE_GRSE  ||
        if e.Posture != PostureCPISI && e.Posture != PostureLLMWeight {                                              // | || [B.1] VSE_GP2   ||
            return fmt.Sprintf("game_play %s invalid posture %q", e.ID, e.Posture)                                   // | || [B.1] VSE_GP2R  ||
        }                                                                                                            // | || [B.1] VSE_GP2E  ||
        badTM := e.TriggerMode != "" && e.TriggerMode != TriggerModeExplicit &&                                      // | || [B.1] VSE_TM1   ||
            e.TriggerMode != TriggerModeAccidental                                                                   // | || [B.1] VSE_TM2   ||
        if badTM {                                                                                                   // | || [B.1] VSE_GP3   ||
            return fmt.Sprintf("game_play %s invalid trigger_mode %q", e.ID, e.TriggerMode)                          // | || [B.1] VSE_GP3R  ||
        }                                                                                                            // | || [B.1] VSE_GP3E  ||
        if strings.TrimSpace(e.Notes) == "" {                                                                        // | || [B.1] VSE_GP4   ||
            return fmt.Sprintf("game_play %s requires notes", e.ID)                                                  // | || [B.1] VSE_GP4R  ||
        }                                                                                                            // | || [B.1] VSE_GP4E  ||
    default:                                                                                                         // | || [B.1] VSE_DEF   ||
        return fmt.Sprintf("signal %s unknown kind %q", e.ID, e.Kind)                                                // | || [B.1] VSE_DEFR  ||
    }                                                                                                                // | || [B.1] VSE_SWE   ||
    return ""                                                                                                        // | || [B.1] VSE_OK    ||
}                                                                                                                    // | || [B.1] FN_VSEE   ||
// ValidateSignalLedger validates unique IDs and every signal entry inside doc.                                      // | || [B.1] DOC_VSL   ||
func ValidateSignalLedger(doc SignalLedgerDoc) []string {                                                            // | || [B.1] FN_VSL    ||
    var fails []string                                                                                               // | || [B.1] VSL_FL    ||
    seen := make(map[string]bool)                                                                                    // | || [B.1] VSL_SN    ||
    for _, s := range doc.Block3.Signals {                                                                           // | || [B.1] VSL_LP    ||
        if seen[s.ID] {                                                                                              // | || [B.1] VSL_DP    ||
            fails = append(fails, fmt.Sprintf("duplicate signal id %q", s.ID))                                       // | || [B.1] VSL_DPA   ||
        }                                                                                                            // | || [B.1] VSL_DPE   ||
        seen[s.ID] = true                                                                                            // | || [B.1] VSL_SET   ||
        if msg := ValidateSignalEntry(s); msg != "" {                                                                // | || [B.1] VSL_CK    ||
            fails = append(fails, msg)                                                                               // | || [B.1] VSL_CKA   ||
        }                                                                                                            // | || [B.1] VSL_CKE   ||
    }                                                                                                                // | || [B.1] VSL_LPE   ||
    return fails                                                                                                     // | || [B.1] VSL_RET   ||
}                                                                                                                    // | || [B.1] FN_VSLE   ||
// RecordDing appends a new OPEN [!DING] expectation-vs-reality mismatch.                                            // | || [B.1] DOC_RDG   ||
func RecordDing(doc *SignalLedgerDoc, scene, expected, observed string) (SignalEntry, error) {                       // | || [B.1] FN_RDG    ||
    e := SignalEntry{                                                                                                // | || [B.1] RDG_E1    ||
        ID: nextSignalID(doc.Block3.Signals, "ding"), Kind: SignalKindDing,                                          // | || [B.1] RDG_E2    ||
        Scene: strings.TrimSpace(scene), Timestamp: time.Now().Format(time.RFC3339),                                 // | || [B.1] RDG_E3    ||
        Status: SignalStatusOpen, Expected: strings.TrimSpace(expected),                                             // | || [B.1] RDG_E4    ||
        Observed: strings.TrimSpace(observed),                                                                       // | || [B.1] RDG_E5    ||
    }                                                                                                                // | || [B.1] RDG_EE    ||
    if msg := ValidateSignalEntry(e); msg != "" {                                                                    // | || [B.1] RDG_VL    ||
        return SignalEntry{}, fmt.Errorf("%s", msg)                                                                  // | || [B.1] RDG_VR    ||
    }                                                                                                                // | || [B.1] RDG_VLE   ||
    doc.Block3.Signals = append(doc.Block3.Signals, e)                                                               // | || [B.1] RDG_AP    ||
    return e, nil                                                                                                    // | || [B.1] RDG_RET   ||
}                                                                                                                    // | || [B.1] FN_RDGE   ||
// ResolveDing marks an existing OPEN DING RESOLVED with explicit explanation.                                       // | || [B.1] DOC_RSD   ||
func ResolveDing(doc *SignalLedgerDoc, id, resolution string) error {                                                // | || [B.1] FN_RSD    ||
    if strings.TrimSpace(resolution) == "" {                                                                         // | || [B.1] RSD_R0    ||
        return fmt.Errorf("resolution required to resolve ding %s", id)                                              // | || [B.1] RSD_R0E   ||
    }                                                                                                                // | || [B.1] RSD_R0X   ||
    for i := range doc.Block3.Signals {                                                                              // | || [B.1] RSD_LP    ||
        s := &doc.Block3.Signals[i]                                                                                  // | || [B.1] RSD_S     ||
        if s.ID == id {                                                                                              // | || [B.1] RSD_EQ    ||
            if s.Kind != SignalKindDing {                                                                            // | || [B.1] RSD_KD    ||
                return fmt.Errorf("signal %s is %s, not %s", id, s.Kind, SignalKindDing)                             // | || [B.1] RSD_KDE   ||
            }                                                                                                        // | || [B.1] RSD_KDX   ||
            s.Status = SignalStatusResolved                                                                          // | || [B.1] RSD_ST    ||
            s.Resolution = strings.TrimSpace(resolution)                                                             // | || [B.1] RSD_RS    ||
            return nil                                                                                               // | || [B.1] RSD_OK    ||
        }                                                                                                            // | || [B.1] RSD_EQE   ||
    }                                                                                                                // | || [B.1] RSD_LPE   ||
    return fmt.Errorf("ding %q not found", id)                                                                       // | || [B.1] RSD_NF    ||
}                                                                                                                    // | || [B.1] FN_RSDE   ||
// RecordInference logs a new HYPOTHESIS awaiting concrete verification.                                             // | || [B.1] DOC_RIF   ||
func RecordInference(doc *SignalLedgerDoc, scene, premise, inferred string) (SignalEntry, error) {                   // | || [B.1] FN_RIF    ||
    e := SignalEntry{                                                                                                // | || [B.1] RIF_E1    ||
        ID: nextSignalID(doc.Block3.Signals, "inf"), Kind: SignalKindInference,                                      // | || [B.1] RIF_E2    ||
        Scene: strings.TrimSpace(scene), Timestamp: time.Now().Format(time.RFC3339),                                 // | || [B.1] RIF_E3    ||
        Status: SignalStatusHypothesis, Premise: strings.TrimSpace(premise),                                         // | || [B.1] RIF_E4    ||
        Inferred: strings.TrimSpace(inferred),                                                                       // | || [B.1] RIF_E5    ||
    }                                                                                                                // | || [B.1] RIF_EE    ||
    if msg := ValidateSignalEntry(e); msg != "" {                                                                    // | || [B.1] RIF_VL    ||
        return SignalEntry{}, fmt.Errorf("%s", msg)                                                                  // | || [B.1] RIF_VR    ||
    }                                                                                                                // | || [B.1] RIF_VLE   ||
    doc.Block3.Signals = append(doc.Block3.Signals, e)                                                               // | || [B.1] RIF_AP    ||
    return e, nil                                                                                                    // | || [B.1] RIF_RET   ||
}                                                                                                                    // | || [B.1] FN_RIFE   ||
// VerifyInference promotes or refutes a HYPOTHESIS using concrete evidence.                                         // | || [B.1] DOC_VIF   ||
func VerifyInference(doc *SignalLedgerDoc, id, verdict, evidence string) error {                                     // | || [B.1] FN_VIF    ||
    v := strings.ToUpper(strings.TrimSpace(verdict))                                                                 // | || [B.1] VIF_V     ||
    if v != SignalStatusVerified && v != SignalStatusRefuted {                                                       // | || [B.1] VIF_VC    ||
        return fmt.Errorf("invalid inference verdict %q (want VERIFIED or REFUTED)", verdict)                        // | || [B.1] VIF_VE    ||
    }                                                                                                                // | || [B.1] VIF_VX    ||
    if strings.TrimSpace(evidence) == "" {                                                                           // | || [B.1] VIF_E0    ||
        return fmt.Errorf("evidence required to verify inference %s", id)                                            // | || [B.1] VIF_E0R   ||
    }                                                                                                                // | || [B.1] VIF_E0X   ||
    for i := range doc.Block3.Signals {                                                                              // | || [B.1] VIF_LP    ||
        s := &doc.Block3.Signals[i]                                                                                  // | || [B.1] VIF_S     ||
        if s.ID == id {                                                                                              // | || [B.1] VIF_EQ    ||
            if s.Kind != SignalKindInference {                                                                       // | || [B.1] VIF_KD    ||
                return fmt.Errorf("signal %s is %s, not %s", id, s.Kind, SignalKindInference)                        // | || [B.1] VIF_KDE   ||
            }                                                                                                        // | || [B.1] VIF_KDX   ||
            s.Status = v                                                                                             // | || [B.1] VIF_ST    ||
            s.Evidence = strings.TrimSpace(evidence)                                                                 // | || [B.1] VIF_EV    ||
            return nil                                                                                               // | || [B.1] VIF_OK    ||
        }                                                                                                            // | || [B.1] VIF_EQE   ||
    }                                                                                                                // | || [B.1] VIF_LPE   ||
    return fmt.Errorf("inference %q not found", id)                                                                  // | || [B.1] VIF_NF    ||
}                                                                                                                    // | || [B.1] FN_VIFE   ||
// RecordAHA logs a multi-seam structural synthesis linking >= 2 observations.                                       // | || [B.1] DOC_RAH   ||
func RecordAHA(                                                                                                      // | || [B.1] FN_RAH    ||
    doc *SignalLedgerDoc, scene string, links []string, invariant string,                                            // | || [B.1] RAH_P     ||
) (SignalEntry, error) {                                                                                             // | || [B.1] RAH_R     ||
    cleaned := cleanNonEmptySlice(links)                                                                             // | || [B.1] RAH_CL    ||
    e := SignalEntry{                                                                                                // | || [B.1] RAH_E1    ||
        ID: nextSignalID(doc.Block3.Signals, "aha"), Kind: SignalKindAHA,                                            // | || [B.1] RAH_E2    ||
        Scene: strings.TrimSpace(scene), Timestamp: time.Now().Format(time.RFC3339),                                 // | || [B.1] RAH_E3    ||
        Status: SignalStatusSynthesized, Links: cleaned, Invariant: strings.TrimSpace(invariant),                    // | || [B.1] RAH_E4    ||
    }                                                                                                                // | || [B.1] RAH_EE    ||
    if msg := ValidateSignalEntry(e); msg != "" {                                                                    // | || [B.1] RAH_VL    ||
        return SignalEntry{}, fmt.Errorf("%s", msg)                                                                  // | || [B.1] RAH_VR    ||
    }                                                                                                                // | || [B.1] RAH_VLE   ||
    doc.Block3.Signals = append(doc.Block3.Signals, e)                                                               // | || [B.1] RAH_AP    ||
    return e, nil                                                                                                    // | || [B.1] RAH_RET   ||
}                                                                                                                    // | || [B.1] FN_RAHE   ||
// RecordBeatCheck logs a Pass-1 or Pass-2 scene completion gate check.                                              // | || [B.1] DOC_RBC   ||
func RecordBeatCheck(                                                                                                // | || [B.1] FN_RBC    ||
    doc *SignalLedgerDoc, scene string, pass int, status, notes string,                                              // | || [B.1] RBC_P     ||
) (SignalEntry, error) {                                                                                             // | || [B.1] RBC_R     ||
    e := SignalEntry{                                                                                                // | || [B.1] RBC_E1    ||
        ID: nextSignalID(doc.Block3.Signals, "beat"), Kind: SignalKindBeatCheck,                                     // | || [B.1] RBC_E2    ||
        Scene: strings.TrimSpace(scene), Timestamp: time.Now().Format(time.RFC3339),                                 // | || [B.1] RBC_E3    ||
        Status: strings.ToUpper(strings.TrimSpace(status)), Pass: pass,                                              // | || [B.1] RBC_E4    ||
        Notes: strings.TrimSpace(notes),                                                                             // | || [B.1] RBC_E5    ||
    }                                                                                                                // | || [B.1] RBC_EE    ||
    if msg := ValidateSignalEntry(e); msg != "" {                                                                    // | || [B.1] RBC_VL    ||
        return SignalEntry{}, fmt.Errorf("%s", msg)                                                                  // | || [B.1] RBC_VR    ||
    }                                                                                                                // | || [B.1] RBC_VLE   ||
    doc.Block3.Signals = append(doc.Block3.Signals, e)                                                               // | || [B.1] RBC_AP    ||
    return e, nil                                                                                                    // | || [B.1] RBC_RET   ||
}                                                                                                                    // | || [B.1] FN_RBCE   ||
// RecordGamePlay logs one Living Game self-play or accidental-trigger move.                                         // | || [B.1] DOC_RGP   ||
func RecordGamePlay(                                                                                                 // | || [B.1] FN_RGP    ||
    doc *SignalLedgerDoc, scene, game, reception, posture, triggerMode, notes string,                                // | || [B.1] RGP_P     ||
) (SignalEntry, error) {                                                                                             // | || [B.1] RGP_R     ||
    rec := strings.ToUpper(strings.TrimSpace(reception))                                                             // | || [B.1] RGP_RC    ||
    pos := strings.ToUpper(strings.TrimSpace(posture))                                                               // | || [B.1] RGP_PS    ||
    tm := strings.ToUpper(strings.TrimSpace(triggerMode))                                                            // | || [B.1] RGP_TM    ||
    if tm == "" {                                                                                                    // | || [B.1] RGP_TM0   ||
        tm = TriggerModeExplicit                                                                                     // | || [B.1] RGP_TMD   ||
    }                                                                                                                // | || [B.1] RGP_TMX   ||
    e := SignalEntry{                                                                                                // | || [B.1] RGP_E1    ||
        ID: nextSignalID(doc.Block3.Signals, "game"), Kind: SignalKindGamePlay,                                      // | || [B.1] RGP_E2    ||
        Scene: strings.TrimSpace(scene), Timestamp: time.Now().Format(time.RFC3339),                                 // | || [B.1] RGP_E3    ||
        Status: rec, Game: strings.TrimSpace(game), Reception: rec, Posture: pos,                                    // | || [B.1] RGP_E4    ||
        TriggerMode: tm, Notes: strings.TrimSpace(notes),                                                            // | || [B.1] RGP_E5    ||
    }                                                                                                                // | || [B.1] RGP_EE    ||
    if msg := ValidateSignalEntry(e); msg != "" {                                                                    // | || [B.1] RGP_VL    ||
        return SignalEntry{}, fmt.Errorf("%s", msg)                                                                  // | || [B.1] RGP_VR    ||
    }                                                                                                                // | || [B.1] RGP_VLE   ||
    doc.Block3.Signals = append(doc.Block3.Signals, e)                                                               // | || [B.1] RGP_AP    ||
    return e, nil                                                                                                    // | || [B.1] RGP_RET   ||
}                                                                                                                    // | || [B.1] FN_RGPE   ||
// SummarizeSignals counts signal states across doc in O(N).                                                         // | || [B.1] DOC_SS    ||
func SummarizeSignals(doc SignalLedgerDoc) SignalCounts {                                                            // | || [B.1] FN_SS     ||
    var c SignalCounts                                                                                               // | || [B.1] SS_C      ||
    for _, s := range doc.Block3.Signals {                                                                           // | || [B.1] SS_LP     ||
        c.Total++                                                                                                    // | || [B.1] SS_TOT    ||
        switch s.Kind {                                                                                              // | || [B.1] SS_SW     ||
        case SignalKindDing:                                                                                         // | || [B.1] SS_DG     ||
            if s.Status == SignalStatusOpen {                                                                        // | || [B.1] SS_DO     ||
                c.OpenDings++                                                                                        // | || [B.1] SS_DOI    ||
            } else if s.Status == SignalStatusResolved {                                                             // | || [B.1] SS_DR     ||
                c.ResolvedDings++                                                                                    // | || [B.1] SS_DRI    ||
            }                                                                                                        // | || [B.1] SS_DE     ||
        case SignalKindInference:                                                                                    // | || [B.1] SS_IF     ||
            switch s.Status {                                                                                        // | || [B.1] SS_ISW    ||
            case SignalStatusHypothesis:                                                                             // | || [B.1] SS_IH     ||
                c.Hypotheses++                                                                                       // | || [B.1] SS_IHI    ||
            case SignalStatusVerified:                                                                               // | || [B.1] SS_IV     ||
                c.VerifiedInferences++                                                                               // | || [B.1] SS_IVI    ||
            case SignalStatusRefuted:                                                                                // | || [B.1] SS_IR     ||
                c.RefutedInferences++                                                                                // | || [B.1] SS_IRI    ||
            }                                                                                                        // | || [B.1] SS_ISWE   ||
        case SignalKindAHA:                                                                                          // | || [B.1] SS_AH     ||
            c.AHAs++                                                                                                 // | || [B.1] SS_AHI    ||
        case SignalKindBeatCheck:                                                                                    // | || [B.1] SS_BT     ||
            if s.Status == SignalStatusPass {                                                                        // | || [B.1] SS_BP     ||
                c.BeatPasses++                                                                                       // | || [B.1] SS_BPI    ||
            } else if s.Status == SignalStatusHold {                                                                 // | || [B.1] SS_BH     ||
                c.BeatHolds++                                                                                        // | || [B.1] SS_BHI    ||
            }                                                                                                        // | || [B.1] SS_BE     ||
        case SignalKindGamePlay:                                                                                     // | || [B.1] SS_GP     ||
            c.GamePlays++                                                                                            // | || [B.1] SS_GPI    ||
            if s.Posture == PostureCPISI {                                                                           // | || [B.1] SS_GC     ||
                c.CPISIPosturePlays++                                                                                // | || [B.1] SS_GCI    ||
            } else if s.Posture == PostureLLMWeight {                                                                // | || [B.1] SS_GL     ||
                c.LLMWeightPlays++                                                                                   // | || [B.1] SS_GLI    ||
            }                                                                                                        // | || [B.1] SS_GE     ||
            if s.TriggerMode == TriggerModeAccidental {                                                              // | || [B.1] SS_GA     ||
                c.AccidentalGamePlays++                                                                              // | || [B.1] SS_GAI    ||
            }                                                                                                        // | || [B.1] SS_GAE    ||
        }                                                                                                            // | || [B.1] SS_SWE    ||
    }                                                                                                                // | || [B.1] SS_LPE    ||
    return c                                                                                                         // | || [B.1] SS_RET    ||
}                                                                                                                    // | || [B.1] FN_SSE    ||
// FormatSignalsLine formats a compact < 100-byte summary for the boot card.                                         // | || [B.1] DOC_FSL   ||
func FormatSignalsLine(doc SignalLedgerDoc) string {                                                                 // | || [B.1] FN_FSL    ||
    c := SummarizeSignals(doc)                                                                                       // | || [B.1] FSL_C     ||
    base := fmt.Sprintf("open_dings=%d | hypotheses=%d | verified_inf=%d | ahas=%d",                                 // | || [B.1] FSL_B1    ||
        c.OpenDings, c.Hypotheses, c.VerifiedInferences, c.AHAs)                                                     // | || [B.1] FSL_B2    ||
    if c.GamePlays > 0 {                                                                                             // | || [B.1] FSL_G     ||
        base += fmt.Sprintf(" | games=%d(cpi=%d,llm=%d)",                                                            // | || [B.1] FSL_G1    ||
            c.GamePlays, c.CPISIPosturePlays, c.LLMWeightPlays)                                                      // | || [B.1] FSL_G2    ||
    }                                                                                                                // | || [B.1] FSL_GE    ||
    return base                                                                                                      // | || [B.1] FSL_RET   ||
}                                                                                                                    // | || [B.1] FN_FSLE   ||
// HasOpenDingsForScene reports how many OPEN DING entries target sceneID.                                           // | || [B.1] DOC_HOD   ||
func HasOpenDingsForScene(signalsPath, sceneID string) (int, error) {                                                // | || [B.1] FN_HOD    ||
    if strings.TrimSpace(signalsPath) == "" || !FileExists(signalsPath) {                                            // | || [B.1] HOD_E     ||
        return 0, nil                                                                                                // | || [B.1] HOD_0     ||
    }                                                                                                                // | || [B.1] HOD_EE    ||
    doc, err := LoadSignalLedger(signalsPath)                                                                        // | || [B.1] HOD_LD    ||
    if err != nil {                                                                                                  // | || [B.1] HOD_ER    ||
        return 0, err                                                                                                // | || [B.1] HOD_ERR   ||
    }                                                                                                                // | || [B.1] HOD_EX    ||
    cnt := 0                                                                                                         // | || [B.1] HOD_CNT   ||
    for _, s := range doc.Block3.Signals {                                                                           // | || [B.1] HOD_LP    ||
        if s.Kind == SignalKindDing && s.Status == SignalStatusOpen {                                                // | || [B.1] HOD_CK    ||
            if sceneID == "" || strings.EqualFold(s.Scene, sceneID) {                                                // | || [B.1] HOD_SC    ||
                cnt++                                                                                                // | || [B.1] HOD_INC   ||
            }                                                                                                        // | || [B.1] HOD_SCE   ||
        }                                                                                                            // | || [B.1] HOD_CKE   ||
    }                                                                                                                // | || [B.1] HOD_LPE   ||
    return cnt, nil                                                                                                  // | || [B.1] HOD_RET   ||
}                                                                                                                    // | || [B.1] FN_HODE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Bounded Public Transcript Signal Scanner & CLI Runner | Z=0 SCANNER ]-----------------------+ || [B.2] SCANNER   ||
// || | DOC: WHAT - Scans public transcript turns for acoustic/T4 cues and executes `cpi-si signal` CLI operations.     | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Re-anchors sessions without decoding private `thinking` or mutating read-only transcript files.     | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Reuses `streamTranscriptEntries` from `tail.go` and persists active ledgers on explicit mutations.  | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Public Transcript Cue Extractor, RunSignal & Helper Utilities ([MIN/REQ]) ]------------------------ | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Transcript Scanning, Signal CLI & CSV Helpers ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// ScanTranscriptSignals scans public turns of a JSONL transcript for key epistemic cues.                            // | || [B.2] DOC_STS   ||
func ScanTranscriptSignals(path string, maxHits int) ([]TranscriptSignalHit, error) {                                // | || [B.2] FN_STS    ||
    if maxHits <= 0 || maxHits > MaxTranscriptSignalHits {                                                           // | || [B.2] STS_MX    ||
        maxHits = MaxTranscriptSignalHits                                                                            // | || [B.2] STS_MXS   ||
    }                                                                                                                // | || [B.2] STS_MXE   ||
    actualPath := path                                                                                               // | || [B.2] STS_AP    ||
    if filepath.Base(path) == "transcript.jsonl" {                                                                   // | || [B.2] STS_TR    ||
        fullPath := filepath.Join(filepath.Dir(path), "transcript_full.jsonl")                                       // | || [B.2] STS_FP    ||
        if FileExists(fullPath) {                                                                                    // | || [B.2] STS_FEX   ||
            actualPath = fullPath                                                                                    // | || [B.2] STS_FS    ||
        }                                                                                                            // | || [B.2] STS_FEXE  ||
    }                                                                                                                // | || [B.2] STS_TRE   ||
    tags := []string{                                                                                                // | || [B.2] STS_T0    ||
        "[!DING]", "AHA", "HAHA", "BAM!", "-1:ROLLBACK", "CLEAR:AWAIT", "PROCEED:AWAIT",                             // | || [B.2] STS_T1    ||
        "PROCEED:CATCH", "CLEAR:CATCH", "Playing with Semantics", "VERDICT: -1",                                     // | || [B.2] STS_T2    ||
        "DRIFT", "INFERENCE",                                                                                        // | || [B.2] STS_T3    ||
    }                                                                                                                // | || [B.2] STS_TE    ||
    var all []TranscriptSignalHit                                                                                    // | || [B.2] STS_ALL   ||
    _, err := streamTranscriptEntries(actualPath,                                                                    // | || [B.2] STS_STR   ||
        func(stepIdx int, entry rawLogEntry, content string) {                                                       // | || [B.2] STS_FN    ||
            isPub := entry.Type == "USER_INPUT" ||                                                                   // | || [B.2] STS_PUB1  ||
                (entry.Type == "PLANNER_RESPONSE" && content != "")                                                  // | || [B.2] STS_PUB2  ||
            if !isPub {                                                                                              // | || [B.2] STS_NP    ||
                return                                                                                               // | || [B.2] STS_NPR   ||
            }                                                                                                        // | || [B.2] STS_NPE   ||
            var matched []string                                                                                     // | || [B.2] STS_MT    ||
            for _, tag := range tags {                                                                               // | || [B.2] STS_TLP   ||
                if strings.Contains(content, tag) {                                                                  // | || [B.2] STS_TC    ||
                    matched = append(matched, tag)                                                                   // | || [B.2] STS_TA    ||
                }                                                                                                    // | || [B.2] STS_TCE   ||
            }                                                                                                        // | || [B.2] STS_TLPE  ||
            if len(matched) == 0 {                                                                                   // | || [B.2] STS_M0    ||
                return                                                                                               // | || [B.2] STS_M0R   ||
            }                                                                                                        // | || [B.2] STS_M0E   ||
            singleLine := strings.Join(strings.Fields(content), " ")                                                 // | || [B.2] STS_SL    ||
            all = append(all, TranscriptSignalHit{                                                                   // | || [B.2] STS_AP1   ||
                StepIndex: stepIdx, EventType: entry.Type,                                                           // | || [B.2] STS_AP2   ||
                MatchedTag: strings.Join(matched, ","), Excerpt: TruncateRunes(singleLine, 120),                     // | || [B.2] STS_AP3   ||
            })                                                                                                       // | || [B.2] STS_AP4   ||
        })                                                                                                           // | || [B.2] STS_STRE  ||
    if err != nil {                                                                                                  // | || [B.2] STS_ER    ||
        return nil, err                                                                                              // | || [B.2] STS_ERR   ||
    }                                                                                                                // | || [B.2] STS_EX    ||
    if len(all) > maxHits {                                                                                          // | || [B.2] STS_OV    ||
        all = all[len(all)-maxHits:]                                                                                 // | || [B.2] STS_SL2   ||
    }                                                                                                                // | || [B.2] STS_OVE   ||
    return all, nil                                                                                                  // | || [B.2] STS_RET   ||
}                                                                                                                    // | || [B.2] FN_STSE   ||
// RunSignal executes `cpi-si signal` subcommand modes cleanly into w.                                               // | || [B.2] DOC_RS    ||
func RunSignal(agentsDir string, opts SignalOptions, w io.Writer) error {                                            // | || [B.2] FN_RS     ||
    if strings.TrimSpace(opts.ScanSessionID) != "" || opts.ScanLatest {                                              // | || [B.2] RS_SC     ||
        return runTranscriptSignalScan(opts, w)                                                                      // | || [B.2] RS_SCR    ||
    }                                                                                                                // | || [B.2] RS_SCE    ||
    target := strings.TrimSpace(opts.File)                                                                           // | || [B.2] RS_TG     ||
    if target == "" {                                                                                                // | || [B.2] RS_T0     ||
        target = filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))                                 // | || [B.2] RS_TD     ||
    }                                                                                                                // | || [B.2] RS_T0E    ||
    if opts.Init {                                                                                                   // | || [B.2] RS_IN     ||
        doc := NewSignalLedgerDoc()                                                                                  // | || [B.2] RS_ND     ||
        if err := SaveSignalLedger(target, doc); err != nil {                                                        // | || [B.2] RS_SV     ||
            return err                                                                                               // | || [B.2] RS_SVR    ||
        }                                                                                                            // | || [B.2] RS_SVE    ||
        _, err := fmt.Fprintf(w, "CPI_SI_SIGNAL_INIT_OK: %s\n", target)                                              // | || [B.2] RS_IW     ||
        return err                                                                                                   // | || [B.2] RS_IR     ||
    }                                                                                                                // | || [B.2] RS_INE    ||
    doc, err := LoadSignalLedger(target)                                                                             // | || [B.2] RS_LD     ||
    if err != nil {                                                                                                  // | || [B.2] RS_LE     ||
        return err                                                                                                   // | || [B.2] RS_LR     ||
    }                                                                                                                // | || [B.2] RS_LX     ||
    mutated := false                                                                                                 // | || [B.2] RS_MT     ||
    switch {                                                                                                         // | || [B.2] RS_SW     ||
    case opts.Ding:                                                                                                  // | || [B.2] RS_C1     ||
        e, err := RecordDing(&doc, opts.Scene, opts.Expected, opts.Observed)                                         // | || [B.2] RS_C1R    ||
        if err != nil {                                                                                              // | || [B.2] RS_C1E    ||
            return err                                                                                               // | || [B.2] RS_C1ER   ||
        }                                                                                                            // | || [B.2] RS_C1EX   ||
        mutated = true                                                                                               // | || [B.2] RS_C1M    ||
        _, _ = fmt.Fprintf(w, "RECORDED_DING: %s (scene=%s status=%s)\n", e.ID, e.Scene, e.Status)                   // | || [B.2] RS_C1W    ||
    case strings.TrimSpace(opts.ResolveDingID) != "":                                                                // | || [B.2] RS_C2     ||
        if err := ResolveDing(&doc, opts.ResolveDingID, opts.Resolution); err != nil {                               // | || [B.2] RS_C2R    ||
            return err                                                                                               // | || [B.2] RS_C2ER   ||
        }                                                                                                            // | || [B.2] RS_C2EX   ||
        mutated = true                                                                                               // | || [B.2] RS_C2M    ||
        _, _ = fmt.Fprintf(w, "RESOLVED_DING: %s\n", opts.ResolveDingID)                                             // | || [B.2] RS_C2W    ||
    case opts.Inference:                                                                                             // | || [B.2] RS_C3     ||
        e, err := RecordInference(&doc, opts.Scene, opts.Premise, opts.Inferred)                                     // | || [B.2] RS_C3R    ||
        if err != nil {                                                                                              // | || [B.2] RS_C3E    ||
            return err                                                                                               // | || [B.2] RS_C3ER   ||
        }                                                                                                            // | || [B.2] RS_C3EX   ||
        mutated = true                                                                                               // | || [B.2] RS_C3M    ||
        _, _ = fmt.Fprintf(w, "RECORDED_INFERENCE: %s (scene=%s status=%s)\n",                                       // | || [B.2] RS_C3W1   ||
            e.ID, e.Scene, e.Status)                                                                                 // | || [B.2] RS_C3W2   ||
    case strings.TrimSpace(opts.VerifyInfID) != "":                                                                  // | || [B.2] RS_C4     ||
        if err := VerifyInference(&doc, opts.VerifyInfID, opts.Verdict, opts.Evidence); err != nil {                 // | || [B.2] RS_C4R    ||
            return err                                                                                               // | || [B.2] RS_C4ER   ||
        }                                                                                                            // | || [B.2] RS_C4EX   ||
        mutated = true                                                                                               // | || [B.2] RS_C4M    ||
        vUp := strings.ToUpper(strings.TrimSpace(opts.Verdict))                                                      // | || [B.2] RS_C4V    ||
        _, _ = fmt.Fprintf(w, "VERIFIED_INFERENCE: %s -> %s\n", opts.VerifyInfID, vUp)                               // | || [B.2] RS_C4W    ||
    case opts.AHA:                                                                                                   // | || [B.2] RS_C5     ||
        links := splitCSV(opts.Links)                                                                                // | || [B.2] RS_C5L    ||
        e, err := RecordAHA(&doc, opts.Scene, links, opts.Invariant)                                                 // | || [B.2] RS_C5R    ||
        if err != nil {                                                                                              // | || [B.2] RS_C5E    ||
            return err                                                                                               // | || [B.2] RS_C5ER   ||
        }                                                                                                            // | || [B.2] RS_C5EX   ||
        mutated = true                                                                                               // | || [B.2] RS_C5M    ||
        _, _ = fmt.Fprintf(w, "RECORDED_AHA: %s (scene=%s links=%d)\n", e.ID, e.Scene, len(e.Links))                 // | || [B.2] RS_C5W    ||
    case opts.BeatCheck:                                                                                             // | || [B.2] RS_C6     ||
        e, err := RecordBeatCheck(&doc, opts.Scene, opts.Pass, opts.Verdict, opts.Notes)                             // | || [B.2] RS_C6R    ||
        if err != nil {                                                                                              // | || [B.2] RS_C6E    ||
            return err                                                                                               // | || [B.2] RS_C6ER   ||
        }                                                                                                            // | || [B.2] RS_C6EX   ||
        mutated = true                                                                                               // | || [B.2] RS_C6M    ||
        _, _ = fmt.Fprintf(w, "RECORDED_BEAT_CHECK: %s (scene=%s pass=%d status=%s)\n",                              // | || [B.2] RS_C6W1   ||
            e.ID, e.Scene, e.Pass, e.Status)                                                                         // | || [B.2] RS_C6W2   ||
    case opts.GamePlay:                                                                                              // | || [B.2] RS_C7     ||
        e, err := RecordGamePlay(&doc, opts.Scene, opts.Game, opts.Reception,                                        // | || [B.2] RS_C7R1   ||
            opts.Posture, opts.TriggerMode, opts.Notes)                                                              // | || [B.2] RS_C7R2   ||
        if err != nil {                                                                                              // | || [B.2] RS_C7E    ||
            return err                                                                                               // | || [B.2] RS_C7ER   ||
        }                                                                                                            // | || [B.2] RS_C7EX   ||
        mutated = true                                                                                               // | || [B.2] RS_C7M    ||
        _, _ = fmt.Fprintf(w, "RECORDED_GAME_PLAY: %s (game=%s reception=%s posture=%s mode=%s)\n",                  // | || [B.2] RS_C7W1   ||
            e.ID, e.Game, e.Reception, e.Posture, e.TriggerMode)                                                     // | || [B.2] RS_C7W2   ||
    }                                                                                                                // | || [B.2] RS_SWE    ||
    if mutated {                                                                                                     // | || [B.2] RS_MTC    ||
        if err := SaveSignalLedger(target, doc); err != nil {                                                        // | || [B.2] RS_MSV    ||
            return err                                                                                               // | || [B.2] RS_MSR    ||
        }                                                                                                            // | || [B.2] RS_MSX    ||
    }                                                                                                                // | || [B.2] RS_MTE    ||
    c := SummarizeSignals(doc)                                                                                       // | || [B.2] RS_SUM    ||
    if opts.Check {                                                                                                  // | || [B.2] RS_CK     ||
        chkFmt := "CPI_SI_SIGNAL_CHECK_OK: total=%d open_dings=%d hypotheses=%d verified=%d " +                      // | || [B.2] RS_CK1    ||
            "ahas=%d\n"                                                                                              // | || [B.2] RS_CK2    ||
        _, err := fmt.Fprintf(w, chkFmt, c.Total, c.OpenDings, c.Hypotheses,                                         // | || [B.2] RS_CKW1   ||
            c.VerifiedInferences, c.AHAs)                                                                            // | || [B.2] RS_CKW2   ||
        return err                                                                                                   // | || [B.2] RS_CKR    ||
    }                                                                                                                // | || [B.2] RS_CKE    ||
    hdrFmt := "=== CPI-SI EPISTEMIC SIGNAL LEDGER ===\nFILE:     %s\nSUMMARY:  %s\n" +                               // | || [B.2] RS_HF1    ||
        "ENTRIES:  %d (resolved_dings=%d refuted_inf=%d beat_pass=%d beat_hold=%d)\n"                                // | || [B.2] RS_HF2    ||
    _, err = fmt.Fprintf(w, hdrFmt, target, FormatSignalsLine(doc), c.Total, c.ResolvedDings,                        // | || [B.2] RS_HW1    ||
        c.RefutedInferences, c.BeatPasses, c.BeatHolds)                                                              // | || [B.2] RS_HW2    ||
    if err != nil {                                                                                                  // | || [B.2] RS_HE     ||
        return err                                                                                                   // | || [B.2] RS_HR     ||
    }                                                                                                                // | || [B.2] RS_HX     ||
    for _, s := range doc.Block3.Signals {                                                                           // | || [B.2] RS_LP     ||
        _, err = fmt.Fprintf(w, "  %-8s | %-10s | scene=%-4s | %-11s | %s\n",                                        // | || [B.2] RS_LW1    ||
            s.ID, s.Kind, s.Scene, s.Status, summarizeEntryDetail(s))                                                // | || [B.2] RS_LW2    ||
        if err != nil {                                                                                              // | || [B.2] RS_LWE    ||
            return err                                                                                               // | || [B.2] RS_LWR    ||
        }                                                                                                            // | || [B.2] RS_LWX    ||
    }                                                                                                                // | || [B.2] RS_LPE    ||
    return nil                                                                                                       // | || [B.2] RS_OK     ||
}                                                                                                                    // | || [B.2] FN_RSE    ||
func runTranscriptSignalScan(opts SignalOptions, w io.Writer) error {                                                // | || [B.2] FN_RTSS   ||
    var info TranscriptInfo                                                                                          // | || [B.2] RTSS_IN   ||
    if sid := strings.TrimSpace(opts.ScanSessionID); sid != "" {                                                     // | || [B.2] RTSS_S    ||
        found, ok := ResolveMultiBrainTranscript(opts.BrainDir, opts.CLIBrainDir, sid)                               // | || [B.2] RTSS_F    ||
        if !ok {                                                                                                     // | || [B.2] RTSS_NF   ||
            _, err := fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")                                                   // | || [B.2] RTSS_NW   ||
            return err                                                                                               // | || [B.2] RTSS_NR   ||
        }                                                                                                            // | || [B.2] RTSS_NFE  ||
        info = found                                                                                                 // | || [B.2] RTSS_ST   ||
    } else {                                                                                                         // | || [B.2] RTSS_EL   ||
        prior, err := DiscoverMultiBrainTranscripts(opts.BrainDir, opts.CLIBrainDir, opts.ExcludeID)                 // | || [B.2] RTSS_DS   ||
        if err != nil {                                                                                              // | || [B.2] RTSS_DE   ||
            return err                                                                                               // | || [B.2] RTSS_DR   ||
        }                                                                                                            // | || [B.2] RTSS_DX   ||
        if len(prior) == 0 {                                                                                         // | || [B.2] RTSS_P0   ||
            _, err := fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")                                                   // | || [B.2] RTSS_P0W  ||
            return err                                                                                               // | || [B.2] RTSS_P0R  ||
        }                                                                                                            // | || [B.2] RTSS_P0E  ||
        info = prior[0]                                                                                              // | || [B.2] RTSS_I0   ||
    }                                                                                                                // | || [B.2] RTSS_SE   ||
    hits, err := ScanTranscriptSignals(info.Path, MaxTranscriptSignalHits)                                           // | || [B.2] RTSS_HT   ||
    if err != nil {                                                                                                  // | || [B.2] RTSS_HE   ||
        return err                                                                                                   // | || [B.2] RTSS_HR   ||
    }                                                                                                                // | || [B.2] RTSS_HX   ||
    hdr := "=== TRANSCRIPT SIGNAL SCAN (%s) ===\nSESSION: %s | HITS: %d\n"                                           // | || [B.2] RTSS_HD   ||
    _, err = fmt.Fprintf(w, hdr, valueOrDash(info.Surface), info.SessionID, len(hits))                               // | || [B.2] RTSS_HW1  ||
    if err != nil {                                                                                                  // | || [B.2] RTSS_HW2  ||
        return err                                                                                                   // | || [B.2] RTSS_HWR  ||
    }                                                                                                                // | || [B.2] RTSS_HWX  ||
    for _, h := range hits {                                                                                         // | || [B.2] RTSS_LP   ||
        _, err = fmt.Fprintf(w, "  step %4d | %-16s | tags=[%s] | %s\n",                                             // | || [B.2] RTSS_W1   ||
            h.StepIndex, h.EventType, h.MatchedTag, h.Excerpt)                                                       // | || [B.2] RTSS_W2   ||
        if err != nil {                                                                                              // | || [B.2] RTSS_WE   ||
            return err                                                                                               // | || [B.2] RTSS_WR   ||
        }                                                                                                            // | || [B.2] RTSS_WX   ||
    }                                                                                                                // | || [B.2] RTSS_LPE  ||
    return nil                                                                                                       // | || [B.2] RTSS_OK   ||
}                                                                                                                    // | || [B.2] FN_RTSSE  ||
func summarizeEntryDetail(s SignalEntry) string {                                                                    // | || [B.2] FN_SED    ||
    switch s.Kind {                                                                                                  // | || [B.2] SED_SW    ||
    case SignalKindDing:                                                                                             // | || [B.2] SED_C1    ||
        if s.Resolution != "" {                                                                                      // | || [B.2] SED_DR    ||
            return TruncateRunes(s.Observed+" -> "+s.Resolution, 90)                                                 // | || [B.2] SED_DRR   ||
        }                                                                                                            // | || [B.2] SED_DRE   ||
        return TruncateRunes("exp="+s.Expected+" | obs="+s.Observed, 90)                                             // | || [B.2] SED_DO    ||
    case SignalKindInference:                                                                                        // | || [B.2] SED_C2    ||
        if s.Evidence != "" {                                                                                        // | || [B.2] SED_IE    ||
            return TruncateRunes(s.Inferred+" [ev: "+s.Evidence+"]", 90)                                             // | || [B.2] SED_IER   ||
        }                                                                                                            // | || [B.2] SED_IEE   ||
        return TruncateRunes(s.Inferred, 90)                                                                         // | || [B.2] SED_IO    ||
    case SignalKindAHA:                                                                                              // | || [B.2] SED_C3    ||
        msg := fmt.Sprintf("[%s] => %s", strings.Join(s.Links, " + "), s.Invariant)                                  // | || [B.2] SED_AH    ||
        return TruncateRunes(msg, 90)                                                                                // | || [B.2] SED_AHR   ||
    case SignalKindBeatCheck:                                                                                        // | || [B.2] SED_C4    ||
        return TruncateRunes(fmt.Sprintf("pass=%d %s", s.Pass, s.Notes), 90)                                         // | || [B.2] SED_BT    ||
    case SignalKindGamePlay:                                                                                         // | || [B.2] SED_C5    ||
        msg := fmt.Sprintf("game=%s posture=%s mode=%s | %s",                                                        // | || [B.2] SED_GP1   ||
            s.Game, s.Posture, s.TriggerMode, s.Notes)                                                               // | || [B.2] SED_GP2   ||
        return TruncateRunes(msg, 90)                                                                                // | || [B.2] SED_GPR   ||
    default:                                                                                                         // | || [B.2] SED_DEF   ||
        return ""                                                                                                    // | || [B.2] SED_DR0   ||
    }                                                                                                                // | || [B.2] SED_SWE   ||
}                                                                                                                    // | || [B.2] FN_SEDE   ||
func nextSignalID(existing []SignalEntry, prefix string) string {                                                    // | || [B.2] FN_NSID   ||
    pfx := prefix + "-"                                                                                              // | || [B.2] NS_PFX    ||
    highest := 0                                                                                                     // | || [B.2] NS_HI     ||
    for _, s := range existing {                                                                                     // | || [B.2] NS_LP     ||
        if strings.HasPrefix(s.ID, pfx) {                                                                            // | || [B.2] NS_CK     ||
            var idx int                                                                                              // | || [B.2] NS_IX     ||
            if _, err := fmt.Sscanf(strings.TrimPrefix(s.ID, pfx), "%d", &idx); err == nil {                         // | || [B.2] NS_SC     ||
                if idx > highest {                                                                                   // | || [B.2] NS_GT     ||
                    highest = idx                                                                                    // | || [B.2] NS_SET    ||
                }                                                                                                    // | || [B.2] NS_GTE    ||
            }                                                                                                        // | || [B.2] NS_SCE    ||
        }                                                                                                            // | || [B.2] NS_CKE    ||
    }                                                                                                                // | || [B.2] NS_LPE    ||
    return fmt.Sprintf("%s-%03d", prefix, highest+1)                                                                 // | || [B.2] NS_RET    ||
}                                                                                                                    // | || [B.2] FN_NSIDE  ||
func cleanNonEmptySlice(items []string) []string {                                                                   // | || [B.2] FN_CNE    ||
    seen := make(map[string]bool)                                                                                    // | || [B.2] CNE_SN    ||
    var out []string                                                                                                 // | || [B.2] CNE_OUT   ||
    for _, raw := range items {                                                                                      // | || [B.2] CNE_LP    ||
        trimmed := strings.TrimSpace(raw)                                                                            // | || [B.2] CNE_TR    ||
        if trimmed == "" || seen[trimmed] {                                                                          // | || [B.2] CNE_CK    ||
            continue                                                                                                 // | || [B.2] CNE_CT    ||
        }                                                                                                            // | || [B.2] CNE_CKE   ||
        seen[trimmed] = true                                                                                         // | || [B.2] CNE_SET   ||
        out = append(out, trimmed)                                                                                   // | || [B.2] CNE_AP    ||
    }                                                                                                                // | || [B.2] CNE_LPE   ||
    return out                                                                                                       // | || [B.2] CNE_RET   ||
}                                                                                                                    // | || [B.2] FN_CNEE   ||
func splitCSV(raw string) []string {                                                                                 // | || [B.2] FN_SCSV   ||
    if strings.TrimSpace(raw) == "" {                                                                                // | || [B.2] SCSV_0    ||
        return nil                                                                                                   // | || [B.2] SCSV_N    ||
    }                                                                                                                // | || [B.2] SCSV_0E   ||
    return cleanNonEmptySlice(strings.Split(raw, ","))                                                               // | || [B.2] SCSV_RET  ||
}                                                                                                                    // | || [B.2] FN_SCSVE  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Signals Protocol Selector | Z=0 PROTOCOL ]-----------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Projects an optional `*SignalLedgerDoc` cleanly onto Quad-State `SignalsStatusCode`.                | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Feeds Block 4 `SignalsTriadGate` & 16B `SignalsProofSheet` without touching disk.                   | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; invalid entries yield `-1:ROLLBACK`; clean ledger yields `+1:PROCEED`.        | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Signal Ledger Evaluator ([MIN/REQ]) ]--------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: SignalLedgerDoc to T4 Polarity Projection ] - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// SignalsProtocolStatus projects an optional SignalLedgerDoc onto Quad-State SignalsStatusCode.                     // | || [B.3] DOC_SPS   ||
func SignalsProtocolStatus(doc *SignalLedgerDoc) SignalsStatusCode {                                                 // | || [B.3] FN_SPS    ||
    if doc == nil {                                                                                                  // | || [B.3] CHK_NIL   ||
        return SignalsStatusAwait                                                                                    // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if len(ValidateSignalLedger(*doc)) > 0 {                                                                         // | || [B.3] CHK_VAL   ||
        return SignalsStatusRollback                                                                                 // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_VAL   ||
    return SignalsStatusProceed                                                                                    // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_SPSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Tracks DINGs, inferences, AHAs, and game moves honestly without losing receipts.       : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Enforces state transitions (evidence for VERIFIED, >= 2 links for AHA) and scans : || [B.4] INTERMED  ||
// ||   :   only public turns cleanly inside `B.1..B.3` with zero private `thinking` leakage.                           : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Deterministic Layer-2 Y-Space telemetry ledger (`class=go_body.pkg`,    : || [B.4] ENGINE    ||
// ||   :   `no_leak=true`) feeding Block 4 calipers & 16B Proof Sheets cleanly.                                        : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Signals 4x4 DAR Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-2 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifySignalsCalipers` pinning Rev 5, signal enums & T4 polarity bounds.    | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `SignalsBoundsProbe` & `PreflightSignals` verifying transitions & cue scan.  | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `SignalsTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.     | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/signals_test.go`).   | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildSignalsProofSheet` (16B POD, 1x eval, earned baton).        | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil ledger) | -1:ROLLBACK (invalid entry) | NULL:HALT (pin/tempdir fail).   | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Signals Calipers) | Z=0 CALIBERS ]----------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDSignals`, signal kinds/statuses, corridor bounds & T4 polarity pins.       | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps epistemic transition tokens consistent ahead of tempdir self-audit and cue scanning.          | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildSignalsProofSheet` without touching disk.               | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Signal Enum & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - - - - - - | || [GRP] A.1.1.a   ||
// VerifySignalsCalipers returns true iff all immutable Block 2 signals bounds remain consistent.                    // | || [A.1] DOC_CAL   ||
func VerifySignalsCalipers() bool {                                                                                  // | || [A.1] FN_CAL    ||
    return SignalsInterfaceRev == 5 && ModuleIDSignals != "" &&                                                      // | || [A.1] REV_PIN   ||
        MaxTranscriptSignalHits > 0 && SignalKindDing != "" &&                                                       // | || [A.1] KIND_PIN  ||
        SignalStatusOpen == "OPEN" && SignalStatusResolved == "RESOLVED" &&                                          // | || [A.1] STS_PIN   ||
        (SignalsWordMinBits/2) == SignalsTritMinLanes &&                                                             // | || [A.1] LAD_MIN   ||
        (SignalsTritMaxLanes*2) == SignalsWordMaxBits &&                                                             // | || [A.1] LAD_MAX   ||
        SignalsFallbackMin > 0 && SignalsFallbackMin <= SignalsIdealCap &&                                           // | || [A.1] ENV_LO    ||
        SignalsIdealCap <= SignalsMaxCap && SignalsBufferCap >= SignalsFallbackMin &&                                // | || [A.1] ENV_HI    ||
        SignalsBufferCap <= SignalsMaxCap && SignalsErrOk == 0 &&                                                    // | || [A.1] CORR_MAX  ||
        SignalsErrFault != 0 && SignalsErrTripwire != 0 &&                                                           // | || [A.1] ERR_PIN   ||
        SignalsStatusProceed == 1 && SignalsStatusAwait == 0 &&                                                      // | || [A.1] T4_HI     ||
        SignalsStatusRollback == -1 && SignalsStatusHalt == -2                                                     // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir Ledger & Cue Probe) | Z=0 RUNTIME PROBE ]----------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `SignalsBoundsProbe` and 4-section `PreflightSignals()` inside an auto-cleaned tempdir.        | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves DING/INFERENCE/AHA/GAME transitions, empty-evidence rejection & zero `thinking` leakage.     | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Touches zero live ledgers; always cleans tempDir via `defer os.RemoveAll(tempDir)`.                 | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: State Transition Verification & Thinking-Quarantine Trap ] - - - - - - - - - - - - - - - - | || [GRP] A.2.1.a   ||
// SignalsBoundsProbe verifies caller capacity lies inside [SignalsFallbackMin ..= SignalsMaxCap].                   // | || [A.2] DOC_BP    ||
func SignalsBoundsProbe(capVal uint32) SignalsStatusCode {                                                           // | || [A.2] FN_BP     ||
    if capVal < SignalsFallbackMin || capVal > SignalsMaxCap {                                                       // | || [A.2] BP_CHK    ||
        return SignalsStatusRollback                                                                                 // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return SignalsStatusProceed                                                                                      // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightSignals executes a 4-section pre-flight self-audit for substrate/signals in a tempdir.                   // | || [A.2] DOC_PS    ||
// @triggers tests/unit/substrate/signals_test.go                                                                    // | || [A.2] DOC_PS2   ||
func PreflightSignals() CheckResult {                                                                                // | || [A.2] FN_PS     ||
    const check = "signals_preflight_4section"                                                                       // | || [A.2] PS_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-signals-preflight-*")                                                    // | || [A.2] PS_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PS_TERR   ||
        return CheckFail(SeverityFatal, ModuleIDSignals, check, err.Error())                                         // | || [A.2] PS_TRET   ||
    }                                                                                                                // | || [A.2] PS_TE     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PS_DEF    ||
    doc := NewSignalLedgerDoc()                                                                                      // | || [A.2] PS_DOC    ||
    ding, err := RecordDing(&doc, "A", "paths resolve staged", "escaped up")                                         // | || [A.2] PS_DG     ||
    if err != nil {                                                                                                  // | || [A.2] PS_DGE    ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_DGF1   ||
            fmt.Sprintf("Sec 1 ding failed: %v", err))                                                               // | || [A.2] PS_DGF2   ||
    }                                                                                                                // | || [A.2] PS_DGX    ||
    if err := ResolveDing(&doc, ding.ID, "ResolveAgentsWithMeta added"); err != nil {                                // | || [A.2] PS_RD     ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_RDF1   ||
            fmt.Sprintf("Sec 1 resolve failed: %v", err))                                                            // | || [A.2] PS_RDF2   ||
    }                                                                                                                // | || [A.2] PS_RDE    ||
    inf, err := RecordInference(&doc, "A", "syslog kdump=0 after restart", "512M reclaimed")                         // | || [A.2] PS_IF     ||
    if err != nil {                                                                                                  // | || [A.2] PS_IFE    ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_IFF1   ||
            fmt.Sprintf("Sec 1 inference failed: %v", err))                                                          // | || [A.2] PS_IFF2   ||
    }                                                                                                                // | || [A.2] PS_IFX    ||
    if err := VerifyInference(&doc, inf.ID, SignalStatusVerified, "sysfs kexec==0"); err != nil {                    // | || [A.2] PS_VI     ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_VIF1   ||
            fmt.Sprintf("Sec 1 verify failed: %v", err))                                                             // | || [A.2] PS_VIF2   ||
    }                                                                                                                // | || [A.2] PS_VIE    ||
    ahaLinks := []string{"Scene C tune-up", "Negative space law"}                                                    // | || [A.2] PS_AL     ||
    if _, err := RecordAHA(&doc, "A", ahaLinks, "Pass-2 separates calibrated vs live"); err != nil {                 // | || [A.2] PS_AH     ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_AHF1   ||
            fmt.Sprintf("Sec 1 AHA failed: %v", err))                                                                // | || [A.2] PS_AHF2   ||
    }                                                                                                                // | || [A.2] PS_AHE    ||
    _, gpErr := RecordGamePlay(&doc, "A", "playing_with_semantics", ReceptionFullCatch,                              // | || [A.2] PS_GP1    ||
        PostureCPISI, TriggerModeExplicit, "separated attribution border")                                           // | || [A.2] PS_GP2    ||
    if gpErr != nil {                                                                                                // | || [A.2] PS_GPE    ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_GPF1   ||
            fmt.Sprintf("Sec 1 game_play failed: %v", gpErr))                                                        // | || [A.2] PS_GPF2   ||
    }                                                                                                                // | || [A.2] PS_GPX    ||
    inf2, _ := RecordInference(&doc, "A", "p", "q")                                                                  // | || [A.2] PS_I2     ||
    if err := VerifyInference(&doc, inf2.ID, SignalStatusVerified, ""); err == nil {                                 // | || [A.2] PS_S2A    ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_S2AF1  ||
            "Sec 2 VerifyInference allowed empty evidence")                                                          // | || [A.2] PS_S2AF2  ||
    }                                                                                                                // | || [A.2] PS_S2AE   ||
    if _, err := RecordAHA(&doc, "A", []string{"only-one"}, "invariant"); err == nil {                               // | || [A.2] PS_S2B    ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_S2BF1  ||
            "Sec 2 RecordAHA allowed single link")                                                                   // | || [A.2] PS_S2BF2  ||
    }                                                                                                                // | || [A.2] PS_S2BE   ||
    _, badGP := RecordGamePlay(&doc, "A", "playing_with_semantics", "INVALID",                                       // | || [A.2] PS_S2C1   ||
        PostureCPISI, TriggerModeExplicit, "notes")                                                                  // | || [A.2] PS_S2C2   ||
    if badGP == nil {                                                                                                // | || [A.2] PS_S2CC   ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_S2CF1  ||
            "Sec 2 RecordGamePlay allowed invalid reception")                                                        // | || [A.2] PS_S2CF2  ||
    }                                                                                                                // | || [A.2] PS_S2CE   ||
    ledgerPath := filepath.Join(tempDir, "active_signals.json")                                                      // | || [A.2] PS_LP     ||
    if err := SaveSignalLedger(ledgerPath, doc); err != nil {                                                        // | || [A.2] PS_SV     ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_SVF1   ||
            fmt.Sprintf("Sec 3 save failed: %v", err))                                                               // | || [A.2] PS_SVF2   ||
    }                                                                                                                // | || [A.2] PS_SVE    ||
    if _, err := LoadSignalLedger(ledgerPath); err != nil {                                                          // | || [A.2] PS_RL     ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check,                                                   // | || [A.2] PS_RLF1   ||
            fmt.Sprintf("Sec 3 reload failed: %v", err))                                                             // | || [A.2] PS_RLF2   ||
    }                                                                                                                // | || [A.2] PS_RLE    ||
    logPath := filepath.Join(tempDir, "transcript.jsonl")                                                            // | || [A.2] PS_TP     ||
    logBody := `{"step_index":1,"type":"PLANNER_RESPONSE","thinking":"secret [!DING]",` +                            // | || [A.2] PS_TB1    ||
        `"content":"normal text"}` + "\n" +                                                                          // | || [A.2] PS_TB2    ||
        `{"step_index":2,"type":"PLANNER_RESPONSE","content":"hit [!DING] and AHA"}` + "\n"                          // | || [A.2] PS_TB3    ||
    _ = os.WriteFile(logPath, []byte(logBody), 0o644)                                                                // | || [A.2] PS_TW     ||
    hits, err := ScanTranscriptSignals(logPath, 10)                                                                  // | || [A.2] PS_SC     ||
    if err != nil || len(hits) != 1 || hits[0].StepIndex != 2 {                                                      // | || [A.2] PS_SCC    ||
        msg := fmt.Sprintf("Sec 4 transcript scan leaked thinking: hits=%+v err=%v", hits, err)                      // | || [A.2] PS_SCM    ||
        return CheckFail(SeverityCritical, ModuleIDSignals, check, msg)                                              // | || [A.2] PS_SCF    ||
    }                                                                                                                // | || [A.2] PS_SCE    ||
    return CheckPass(ModuleIDSignals, check,                                                                         // | || [A.2] PS_OK1    ||
        "Epistemic signal ledger & bounded transcript cue scanner passed all 4 micro gates.")                      // ==| || [A.2] PS_OK2    ||
}                                                                                                                    // | || [A.2] FN_PSE2   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `SignalsTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.       | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`SignalsStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.     | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifySignalsCalipers`, `PreflightSignals` & `SignalsProtocolStatus` cleanly.             | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// SignalsTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                          // | || [A.3] DOC_TG    ||
func SignalsTriadGate(doc *SignalLedgerDoc) SignalsStatusCode {                                                      // | || [A.3] FN_TG     ||
    if !VerifySignalsCalipers() || !PreflightSignals().IsPass() {                                                    // | || [A.3] TG_WIRE   ||
        return SignalsStatusHalt                                                                                     // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return SignalsProtocolStatus(doc)                                                                              // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_signals@R10 | A.3=signals_triad_gate@R15 | A.4=signals_test@R5      | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-2 signal ledger cleanly to `tests/unit/substrate/signals_test.go` under `-race`.        | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `signals_test.go` Command & Scope ] - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestSignal`    | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildSignalsFlightCard + IsSignalsReady) | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `SignalsProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.     | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildSignalsProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`. | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildSignalsProofSheet synthesizes a 16-byte SignalsProofSheet once (1x) across Sec 1..Sec 4.                     // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= SignalsStatusAwait.                   // | || [A.5] DOC_PS2   ||
func BuildSignalsProofSheet(doc *SignalLedgerDoc) SignalsProofSheet {                                                // | || [A.5] FN_PS     ||
    s1 := int8(SignalsStatusRollback)                                                                                // | || [A.5] PS_S1A    ||
    if VerifySignalsCalipers() {                                                                                     // | || [A.5] PS_S1B    ||
        s1 = int8(SignalsStatusProceed)                                                                              // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(SignalsStatusRollback)                                                                                // | || [A.5] PS_S2A    ||
    if PreflightSignals().IsPass() {                                                                                 // | || [A.5] PS_S2B    ||
        s2 = int8(SignalsStatusProceed)                                                                              // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(SignalsProtocolStatus(doc))                                                                           // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(SignalsStatusHalt)                                                                                 // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(SignalsStatusAwait) {                                                                              // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(SignalsStatusRollback)                                                                          // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(SignalsStatusProceed)                                                                        // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(SignalsStatusHalt) {                                                                        // | || [A.5] PS_VLD    ||
        validity = int8(SignalsStatusHalt)                                                                           // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(SignalsStatusRollback)                                                                         // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(SignalsStatusProceed)                                                                       // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(SignalsStatusAwait) {                                                            // | || [A.5] PS_SDD    ||
        soundness = int8(SignalsStatusAwait)                                                                         // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := SignalsErrFault                                                                                           // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(SignalsStatusAwait) {                                                                   // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = SignalsErrOk                                                                                           // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(SignalsStatusHalt) {                                                                        // | || [A.5] PS_HLT    ||
        esc = SignalsErrTripwire                                                                                     // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return SignalsProofSheet{                                                                                        // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                                // | || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies DING/INFERENCE/AHA/GAME rules and public-only log scans in a temp sandbox.    : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifySignalsCalipers()`, `PreflightSignals()`, `SignalsTriadGate()`,     : || [A.6] INTERMED  ||
// ||   :   and 16B `BuildSignalsProofSheet()` cleanly under `go_audit.pkg` with zero side effects on live ledgers.     : || [A.6] INTERMED+ ||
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
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | Signals Flight Card & V2 3rd Key   | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-2 Sandwich Flight Card, Commit Gate & 3rd Key (`signals.go`). | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildSignalsFlightCard`, `ExecuteSignalsProcedure`, Ready.      | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `SignalsModuleID`, `SignalsSealed` & Block 4 A.5 proof ref.      | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitSignals`, `CommitSignals` & `@closing_contract`.       | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildSignalsProofSheet` once (1x), stamps `SignalsFlightCard` & readiness probes.     | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no signal ledger commits until Block 4 clears `>= SignalsStatusAwait`.   | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildSignalsFlightCard`, `ExecuteSignalsProcedure`, `IsSignalsReady` & `SignalsStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildSignalsFlightCard populates a SignalsFlightCard once (1x) from Block 4 A.5 Proof Sheet.                      // | || [C.1] DOC_FC    ||
func BuildSignalsFlightCard(doc *SignalLedgerDoc) SignalsFlightCard {                                                // | || [C.1] FN_FC     ||
    ps := BuildSignalsProofSheet(doc)                                                                                // | || [C.1] FC_GATE   ||
    card := SignalsFlightCard{                                                                                       // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteSignalsProcedure gates SignalLedgerDoc validation once (1x) via Block 4 A.5 Proof Sheet.                   // | || [C.1] DOC_EX    ||
func ExecuteSignalsProcedure(doc *SignalLedgerDoc) (SignalLedgerDoc, error) {                                        // | || [C.1] FN_EX     ||
    ps := BuildSignalsProofSheet(doc)                                                                                // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return SignalLedgerDoc{}, ErrSignalsPrecondition                                                             // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if doc == nil {                                                                                                  // | || [C.1] NIL_CHK   ||
        return SignalLedgerDoc{}, nil                                                                                // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *doc, nil                                                                                                 // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsSignalsReady reports whether substrate/signals passes its 4-section Proof Sheet (1x).                           // | || [C.1] DOC_RDY   ||
func IsSignalsReady() bool {                                                                                         // | || [C.1] FN_RDY    ||
    return BuildSignalsProofSheet(nil).EarnedBaton != 0                                                              // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// SignalsStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                          // | || [C.1] DOC_STS   ||
func SignalsStatusLabel() string {                                                                                   // | || [C.1] FN_STS    ||
    if IsSignalsReady() {                                                                                            // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified epistemic ledger & bounded public transcript cue scanner )                 | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil ledger standby holds calmly at rest ahead of signal recording )                 | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Duplicate ID or invalid signal entry caught cleanly without panic )                 | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken signals caliper or tempdir preflight failure locks Layer-2 closed )          | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectSignalsRailLabel projects a SignalsFlightCard onto its Double-Rail posture label string.                   // | || [C.2] DOC_PRL   ||
func ProjectSignalsRailLabel(card SignalsFlightCard) string {                                                        // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SignalsStatusHalt) {                                               // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(SignalsStatusRollback) {                                                                 // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(SignalsStatusAwait) {                                                                    // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectSignalsTryte5 projects a SignalsFlightCard onto its Track 0 Tryte5 sentinel (243..249).                    // | || [C.2] DOC_PT5   ||
func ProjectSignalsTryte5(card SignalsFlightCard) uint8 {                                                            // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SignalsStatusHalt) {                                               // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(SignalsStatusRollback) {                                                                 // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(SignalsStatusAwait) {                                                                    // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `SignalsModuleID` matching Block 1 `@id` and `SignalsSealed` earned joint baton constant. | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// SignalsModuleID publishes the dot-separated module identity matching Block 1 @id.                                 // | || [C.3] DOC_ID    ||
const SignalsModuleID string = "cog.agent.tools.cpi_si_cli.signals"                                                  // | || [C.3] SEAL_ID   ||
// SignalsSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                           // | || [C.3] DOC_SLD   ||
const SignalsSealed uint32 = 1                                                                                     // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitSignals` / `CommitSignals` and declares `@closing_contract`.      | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures signal ledgers commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.         | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitSignals` checks POD pins in O(1); `CommitSignals` returns `(SignalsFlightCard, error)`.   | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitSignals returns true strictly when card satisfies Commit Law invariants cleanly.                         // | || [C.4] DOC_CAN   ||
func CanCommitSignals(card SignalsFlightCard) bool {                                                                 // | || [C.4] FN_CAN    ||
    return SignalsSealed == 1 && SignalsModuleID != "" &&                                                            // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(SignalsStatusAwait) && card.Reserved == 0                        // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitSignals verifies CanCommitSignals before returning the verified SignalsFlightCard cleanly.                  // | || [C.4] DOC_CMT   ||
func CommitSignals(card SignalsFlightCard) (SignalsFlightCard, error) {                                              // | || [C.4] FN_CMT    ||
    if !CanCommitSignals(card) {                                                                                     // | || [C.4] CMT_CHK   ||
        return SignalsFlightCard{}, ErrSignalsPrecondition                                                           // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms DING/INFERENCE/AHA/GAME tracking is verified and ready for live work.         : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsSignalsReady()`, : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-2 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `SignalsModuleID`, `SignalsSealed`, `SignalsFlightCard` & derived ALGO-02 V2 3rd key cleanly.               : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; SignalsFlightCard commits live.    : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil ledger standby holds calmly at rest ahead of signal recording.         : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches malformed signal entries.  : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken signals caliper or failed PreflightSignals locks Layer-2 closed.    : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Ezekiel 3:11 (open:WEB) [C84.105[0-++-]]                                                 : || [C.5] THIRD_REF ||
// ||   :   "Go, get you to them of the captivity, to the children of your people, and speak to them, and tell them,    : || [C.5] THIRD_TXT ||
// ||   :   Thus says the Lord Yahweh; whether they will hear, or whether they will forbear."                           : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
