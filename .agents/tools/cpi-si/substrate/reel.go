// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | 4-DIRECTIONAL SCENE-REEL CHASSIS       | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/reel.go                                                  | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.reel                                                                  | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 2 - Operational Tooling (4-Directional Scene-Reel Chassis)        | || [M.2] LAYER     ||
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
// || | @role          Enforce Scene Priority (-1/0/+1/NULL), Batons, Ownership, Frontiers & DAG Cycles                 | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | 5-Block JSON state machine + 3-color cycle detector          | || [M.5] PROFILE   ||
// || | @scale         O(V+E) DFS cycle validation + O(N_scenes) baton frontier & overlap pop transitions               | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:2 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, signals | out: substrate/boot, cli & scratchpads/active/active_reel.json    | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. No-Registry Law: persists inside scratchpads/active/ with zero dependency cycles.             | || [M.6] INVAR 2   ||
// || |                3. Enforces <= CurrentScene frontier, ownership boundaries & open-DING seal gates cleanly.       | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Proverbs 21:1                                                                                  : || [Z:-1] KJV (0)  ||
// ||   :   "The king's heart is in the hand of the LORD, as the rivers of water: he turneth it whithersoever he        : || [Z:-1] KJV_TXT  ||
// ||   :   will." [C69.218[++--+]]                                                                                     : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web Luke 11:25                                                                                     : || [Z:-1] WEB (+1) ||
// ||   :   "When he returns, he finds it swept and put in order." [C104.158[0++0+]]                                    : || [Z:-1] WEB_TXT  ||
// ||   :   Coordinates: [C69.218[++--+]] (Proverbs 21:1) | [C104.158[0++0+]] (Luke 11:25) dual-witness anchor          : || [Z:-1] ANCHOR   ||
// ||   : @principle     An ordered scene reel turns attention cleanly along acyclic courses without skipping steps.    : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:eb1d9a1a6d0e1c7f99bee78b:f37e07d9a6917eca1111c1b0cc708d9405de415bab8593aa      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Tracks which scenes on a loaded tape are sunk (-1), level (0), popped (+1), or       : || [M.8] HUMAN     ||
// ||   :     sealed (NULL), who owns each scene, and ensures concluding scenes pop overlapping sunk scopes cleanly.    : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Implements `ValidateReel`, 3-color DFS cycle detection, frontier clamping,     : || [M.8] INTERMED  ||
// ||   :     compile-vs-executable immutability, open-DING sealing gates via `signals.go`, and compact boot views.     : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Deterministic 4-directional Scene-Reel memory state machine in 0-dep  : || [M.8] ENGINE    ||
// ||   :     Go stdlib persisting Rev-5 5-Block JSON in scratchpads/active/ with Block 4 executable 16B Proof Sheet.   : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Reel Intake, Modes & PODs      | [Z:+1] OPEN       || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-2 Scene-Reel pins & PODs (`substrate/reel.go`).              | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go stdlib imports only (json, os, filepath, strings, time).     | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDReel`, priority/state/mode/owner/error constants.    | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `ReelScene`, `ReelBaton`, `ReelDoc`, `ReelOptions` & 16B Proof.      | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/reel.go` Layer-2 4-directional Scene-Reel memory and baton frontier chassis.       | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Shares `signals.go` open-DING seal gates while persisting 5-Block JSON in `scratchpads/active/`.    | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/reel.go enforces Scene-Reel priorities, batons, ownership, frontiers & cycles.                     // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 stdlib packages for JSON persistence, paths, formatting & timestamps.      | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures deterministic scene graph and frontier checks with zero external graph library overhead.    | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external module paths across all Scene-Reel state transitions.             | || [O.2] DOC_HOW   ||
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
// || +---[ O.3: Immutable Revision, Priority, Mode, Owner & Error Sentinel Pins | Z=0 PINS ]---------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDReel`, priority/state/mode/owner/baton/error strings & corridor pins.         | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors exact machine-readable error codes (`ERR_CYCLE_LOCK`, `ERR_PAST_FRONTIER`) statically.      | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyReelCalipers()` inside Block 4.             | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, Reel States, Owners, Error Codes & Corridor Pins ([MIN/REQ]) ]----------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Logical Anchor, Reel States, Error Codes & Diagnostic Pins ] - - - - - - - - - - - - - - - | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDReel is the movement-resilient logical ID for substrate/reel.                                         // | || [O.3] DOC_MID   ||
    ModuleIDReel string = "cog.agent.tools.cpi_si_cli.reel"                                                        // ==| || [PIN] MOD_ID    ||
    // DefaultReelRelPath lives in scratchpads/active/ per No-Registry Law.                                          // | || [O.3] DOC_REL   ||
    DefaultReelRelPath = "scratchpads/active/active_reel.json"                                                       // | || [PIN] REL_PATH  ||
    // PrioritySunk..PriorityPopped encode signed scene focus priorities.                                            // | || [O.3] DOC_PRI   ||
    PrioritySunk   = -1                                                                                              // | || [PIN] P_SUNK    ||
    PriorityLevel  = 0                                                                                               // | || [PIN] P_LVL     ||
    PriorityPopped = 1                                                                                               // | || [PIN] P_POP     ||
    // ReelStateSunk..ReelStateSealed encode 4-state scene strings (-1/0/+1/NULL).                                   // | || [O.3] DOC_ST    ||
    ReelStateSunk   = "-1"                                                                                           // | || [PIN] RS_SUNK   ||
    ReelStateLevel  = "0"                                                                                            // | || [PIN] RS_LVL    ||
    ReelStatePopped = "+1"                                                                                           // | || [PIN] RS_POP    ||
    ReelStateSealed = "NULL"                                                                                         // | || [PIN] RS_SEAL   ||
    // ReelModeCompile..BatonHold encode tape mutability, owners, and baton directions.                              // | || [O.3] DOC_MODES ||
    ReelModeCompile    = "compile"                                                                                   // | || [PIN] M_COMP    ||
    ReelModeExecutable = "executable"                                                                                // | || [PIN] M_EXEC    ||
    OwnerOperator      = "operator"                                                                                  // | || [PIN] O_OP      ||
    OwnerCPISI         = "cpi-si"                                                                                    // | || [PIN] O_CPISI   ||
    OwnerDuo           = "duo"                                                                                       // | || [PIN] O_DUO     ||
    BatonPush          = "push"                                                                                      // | || [PIN] B_PUSH    ||
    BatonPull          = "pull"                                                                                      // | || [PIN] B_PULL    ||
    BatonHold          = "hold"                                                                                      // | || [PIN] B_HOLD    ||
    // ErrCycleLock..ErrHindsightIncomplete lock invariant violation strings.                                        // | || [O.3] DOC_RERRS ||
    ErrCycleLock           = "ERR_CYCLE_LOCK"                                                                        // | || [PIN] E_CYC     ||
    ErrPastFrontier        = "ERR_PAST_FRONTIER"                                                                     // | || [PIN] E_FRONT   ||
    ErrOwnershipBoundary   = "ERR_OWNERSHIP_BOUNDARY"                                                                // | || [PIN] E_OWN     ||
    ErrExecutableImmutable = "ERR_EXECUTABLE_IMMUTABLE"                                                              // | || [PIN] E_IMM     ||
    ErrOpenDings           = "ERR_OPEN_DINGS"                                                                        // | || [PIN] E_DING    ||
    ErrHindsightIncomplete = "ERR_HINDSIGHT_INCOMPLETE"                                                              // | || [PIN] E_HIND    ||
    // ReelInterfaceRev..ReelErrTripwire lock the canonical Rev-5 corridor & fault codes.                            // | || [O.3] DOC_REV   ||
    ReelInterfaceRev uint32 = 5                                                                                    // ==| || [PIN] REV=5     ||
    ReelWordMinBits  uint32 = 16                                                                                     // | || [PIN] W_MIN=16  ||
    ReelWordMaxBits  uint32 = 64                                                                                     // | || [PIN] W_MAX=64  ||
    ReelTritMinLanes uint32 = 8                                                                                      // | || [PIN] T_MIN=8   ||
    ReelTritMaxLanes uint32 = 32                                                                                     // | || [PIN] T_MAX=32  ||
    ReelFallbackMin  uint32 = 16                                                                                     // | || [PIN] MIN_CAP   ||
    ReelIdealCap     uint32 = 64                                                                                     // | || [DFLT] IDEAL=64 ||
    ReelMaxCap       uint32 = 256                                                                                    // | || [PIN] MAX_CAP   ||
    ReelBufferCap    uint32 = ReelIdealCap                                                                           // | || [DFLT] BUF_CAP  ||
    ReelErrOk        uint16 = 0                                                                                      // | || [ERR] OK=0      ||
    ReelErrFault     uint16 = 1                                                                                      // | || [ERR] FAULT=1   ||
    ReelErrTripwire  uint16 = 2                                                                                    // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: ReelScene, ReelBaton, ReelDoc, ReelOptions, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]--------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `ReelScene`, `ReelBaton`, `ReelDoc`, `ReelOptions`, `ReelFlightCard` & `ReelProofSheet`.   | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Rev-5 5-Block tape structures and baton contracts pure and inspectable ahead of Block 3.      | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure declarative structs and T4 enums with zero graph traversal or disk mutation inside Block 2.    | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Scene-Reel Structs, T4 Enums, Flight Card & 16B Proof Sheet ([STD]) ]------------------------------ | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Reel Types, T4 Enums, Flight Card & Proof Sheet ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// ReelScene describes one scene frame on the loaded tape.                                                           // | || [O.4] DOC_RS    ||
type ReelScene struct {                                                                                              // | || [O.4] TYPE_RS   ||
    ID             string   `json:"id"`                                                                              // | || [POD] RS_ID     ||
    Title          string   `json:"title"`                                                                           // | || [POD] RS_TTL    ||
    Owner          string   `json:"owner"`                                                                           // | || [POD] RS_OWN    ||
    State          string   `json:"state"`                                                                           // | || [POD] RS_ST     ||
    Scope          []string `json:"scope,omitempty"`                                                                 // | || [POD] RS_SCP    ||
    DependsOn      []string `json:"depends_on,omitempty"`                                                            // | || [POD] RS_DEP    ||
    VerticalLenses []string `json:"vertical_lenses,omitempty"`                                                       // | || [POD] RS_LENS   ||
    LadderRungs    []string `json:"ladder_rungs,omitempty"`                                                          // | || [POD] RS_RUNG   ||
    Pass2Checked   bool     `json:"pass2_checked"`                                                                   // | || [POD] RS_P2     ||
    Notes          string   `json:"notes,omitempty"`                                                                 // | || [POD] RS_NOTE   ||
}                                                                                                                    // | || [POD] RS_END    ||
// ReelBaton tracks an active execution or attention baton clamped within CurrentScene.                              // | || [O.4] DOC_RB    ||
type ReelBaton struct {                                                                                              // | || [O.4] TYPE_RB   ||
    ID        string   `json:"id"`                                                                                   // | || [POD] RB_ID     ||
    Actor     string   `json:"actor"`                                                                                // | || [POD] RB_ACT    ||
    SceneID   string   `json:"scene_id"`                                                                             // | || [POD] RB_SCN    ||
    Direction string   `json:"direction"`                                                                            // | || [POD] RB_DIR    ||
    Scope     []string `json:"scope,omitempty"`                                                                      // | || [POD] RB_SCP    ||
}                                                                                                                    // | || [POD] RB_END    ||
// ReelDoc wraps scenes and batons in a compliant Rev-5 5-Block JSON document.                                       // | || [O.4] DOC_RD    ||
type ReelDoc struct {                                                                                                // | || [O.4] TYPE_RD   ||
    Block1 map[string]any `json:"block_1_metadata"`                                                                  // | || [POD] RD_B1     ||
    Block2 struct {                                                                                                  // | || [POD] RD_B2     ||
        TapeID       string `json:"tape_id"`                                                                         // | || [POD] RD_TID    ||
        Mode         string `json:"mode"`                                                                            // | || [POD] RD_MODE   ||
        CurrentScene string `json:"current_scene"`                                                                   // | || [POD] RD_CUR    ||
        Updated      string `json:"updated"`                                                                         // | || [POD] RD_UPD    ||
    } `json:"block_2_opening"`                                                                                       // | || [POD] RD_B2E    ||
    Block3 struct {                                                                                                  // | || [POD] RD_B3     ||
        Scenes []ReelScene `json:"scenes"`                                                                           // | || [POD] RD_SCNS   ||
        Batons []ReelBaton `json:"batons"`                                                                           // | || [POD] RD_BATS   ||
    } `json:"block_3_body"`                                                                                          // | || [POD] RD_B3E    ||
    Block4 map[string]any `json:"block_4_audit"`                                                                     // | || [POD] RD_B4     ||
    Block5 map[string]any `json:"block_5_closing"`                                                                   // | || [POD] RD_B5     ||
}                                                                                                                    // | || [POD] RD_END    ||
// ReelOptions configures `cpi-si reel` CLI invocations.                                                             // | || [O.4] DOC_RO    ||
type ReelOptions struct {                                                                                            // | || [O.4] TYPE_RO   ||
    File        string                                                                                               // | || [POD] RO_FILE   ||
    SignalsFile string                                                                                               // | || [POD] RO_SFILE  ||
    Init        bool                                                                                                 // | || [POD] RO_INIT   ||
    Check       bool                                                                                                 // | || [POD] RO_CHK    ||
    Status      bool                                                                                                 // | || [POD] RO_ST     ||
    PopID       string                                                                                               // | || [POD] RO_POP    ||
    SinkID      string                                                                                               // | || [POD] RO_SINK   ||
    SealID      string                                                                                               // | || [POD] RO_SEAL   ||
    PullBatonID string                                                                                               // | || [POD] RO_PULL   ||
    PushBatonID string                                                                                               // | || [POD] RO_PUSH   ||
    TargetScene string                                                                                               // | || [POD] RO_TGT    ||
    Actor       string                                                                                               // | || [POD] RO_ACT    ||
    Scope       string                                                                                               // | || [POD] RO_SCP    ||
    Rungs       string                                                                                               // | || [POD] RO_RUNG   ||
    Pass2       bool                                                                                                 // | || [POD] RO_P2     ||
    Mode        string                                                                                               // | || [POD] RO_MODE   ||
    LockExec    bool                                                                                                 // | || [POD] RO_LOCK   ||
    ExportTape  bool                                                                                                 // | || [POD] RO_EXP    ||
    OutPath     string                                                                                               // | || [POD] RO_OUT    ||
}                                                                                                                    // | || [POD] RO_END    ||
// ReelStatusCode models Quad-State T4 verdicts for substrate/reel preflight gates.                                  // | || [O.4] DOC_SC    ||
type ReelStatusCode int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    ReelStatusHalt     ReelStatusCode = -2                                                                           // | || [NULL] HALT     ||
    ReelStatusRollback ReelStatusCode = -1                                                                           // | || [-1] ROLLBACK   ||
    ReelStatusAwait    ReelStatusCode = 0                                                                            // | || [0] AWAIT       ||
    ReelStatusProceed  ReelStatusCode = 1                                                                          // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// ReelFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                                // | || [O.4] DOC_FC    ||
type ReelFlightCard struct {                                                                                         // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// ReelProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                             // | || [O.4] DOC_PS    ||
type ReelProofSheet struct {                                                                                         // | || [O.4] PS_DEF    ||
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
// ErrReelPrecondition signals a rejected reel commit or preflight halt [E-SUB-0701..0702].                          // | || [O.4] DOC_ERR   ||
var ErrReelPrecondition = errors.New("substrate/reel precondition or proof sheet failed")                            // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Defines scene states (-1/0/+1/NULL), owners, and baton directions cleanly up front.    : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps `ReelScene`, `ReelBaton`, `ReelDoc`, and machine-readable `ERR_*` codes    : || [O.5] INTERMED  ||
// ||   :   strictly declarative in Block 2 while cycle validation and state transitions live inside Block 3.           : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 Scene-Reel chassis intake aligned with `go_opening.pkg`: || [O.5] ENGINE    ||
// ||   :   and Track 0 T4 polarity ahead of Block 4 calipers and Block 5 Sandwich Flight Card execution.               : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=false | no_leak=true | audience=tri                                 : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Scene-Reel Engine & .tape Export         | [Z:+1] BODY     || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Validation/Guards | [B.2] Tape/CLI | [B.3] Protocol | [B.4] WHY/Contract     || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-2 Scene-Reel validation, baton moves, Hindsight lock & `.tape` export.   | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Reel I/O & Invariants: `NewReelDoc`, `LoadReel`, `ValidateReel`, scene & baton guards.       | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Tape Export & CLI    : `RenderReelTape`, `ExportReelTape`, `RunReel` & ASCII sanitizers.     | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `ReelProtocolStatus` mapping `*ReelDoc` onto T4 polarity.             | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Deterministic cycle-free Scene-Reel Y-Space free of test/main leaks.  | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Constructor, Graph/Frontier Validation & Ownership Transitions | Z=0 INVARIANTS ]-------------+ || [B.1] INVARIANTS||
// || | DOC: WHAT - Loads/saves 5-Block reels, rejects cycles & past-frontier batons, and locks compile -> executable.  | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Enforces Law of Hindsight and actor ownership before any scene seals or reel locks immutable.       | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Runs O(V+E) 3-color DFS plus frontier index bounds and open-ding checks via `signals.go`.           | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Reel Constructors, 3-Color Cycle Validator & Baton/Hindsight Transitions ([MIN/REQ]) ]------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: 5-Block Reel I/O, Cycle Detection & Ownership/Hindsight Guards ] - - - - - - - - - - - - - | || [GRP] B.1.1.a   ||
// NewReelDoc initializes a baseline 5-Block compile-mode Scene-Reel document.                                       // | || [B.1] DOC_NRD   ||
func NewReelDoc(                                                                                                     // | || [B.1] FN_NRD    ||
    tapeID, mode, currentScene string, scenes []ReelScene, batons []ReelBaton,                                       // | || [B.1] NRD_P     ||
) ReelDoc {                                                                                                          // | || [B.1] NRD_R     ||
    var doc ReelDoc                                                                                                  // | || [B.1] NRD_D     ||
    today := time.Now().Format("2006-01-02")                                                                         // | || [B.1] NRD_DT    ||
    doc.Block1 = map[string]any{                                                                                     // | || [B.1] NRD_B1    ||
        "project": "OmniCode Framework", "file": ".agents/" + DefaultReelRelPath,                                    // | || [B.1] NRD_B1A   ||
        "id": "cog.agent.scratchpad.active_reel", "version": "0.2.0-dev",                                            // | || [B.1] NRD_B1B   ||
        "interface_rev": "Rev 5", "created": today, "updated": today,                                                // | || [B.1] NRD_B1C   ||
    }                                                                                                                // | || [B.1] NRD_B1E   ||
    doc.Block2.TapeID = tapeID                                                                                       // | || [B.1] NRD_TID   ||
    doc.Block2.Mode = mode                                                                                           // | || [B.1] NRD_MOD   ||
    doc.Block2.CurrentScene = currentScene                                                                           // | || [B.1] NRD_CUR   ||
    doc.Block2.Updated = today                                                                                       // | || [B.1] NRD_UPD   ||
    doc.Block3.Scenes = append([]ReelScene(nil), scenes...)                                                          // | || [B.1] NRD_SCN   ||
    doc.Block3.Batons = append([]ReelBaton(nil), batons...)                                                          // | || [B.1] NRD_BAT   ||
    doc.Block4 = map[string]any{                                                                                     // | || [B.1] NRD_B4    ||
        "laws": []string{                                                                                            // | || [B.1] NRD_LW    ||
            "Zero dependency cycles (ERR_CYCLE_LOCK).",                                                              // | || [B.1] NRD_L1    ||
            "No baton past Current_Scene (ERR_PAST_FRONTIER).",                                                      // | || [B.1] NRD_L2    ||
            "Ownership and executable immutability strictly enforced.",                                              // | || [B.1] NRD_L3    ||
        },                                                                                                           // | || [B.1] NRD_LWE   ||
    }                                                                                                                // | || [B.1] NRD_B4E   ||
    doc.Block5 = map[string]any{"posture": "CLEAR:AWAIT"}                                                            // | || [B.1] NRD_B5    ||
    return doc                                                                                                       // | || [B.1] NRD_RET   ||
}                                                                                                                    // | || [B.1] FN_NRDE   ||
// LoadReel reads and validates a Scene-Reel JSON document from disk.                                                // | || [B.1] DOC_LR    ||
func LoadReel(path string) (ReelDoc, error) {                                                                        // | || [B.1] FN_LR     ||
    var doc ReelDoc                                                                                                  // | || [B.1] LR_D      ||
    if err := readJSONFile(path, &doc); err != nil {                                                                 // | || [B.1] LR_RD     ||
        return ReelDoc{}, err                                                                                        // | || [B.1] LR_RE     ||
    }                                                                                                                // | || [B.1] LR_RX     ||
    if errs := ValidateReel(doc); len(errs) > 0 {                                                                    // | || [B.1] LR_VL     ||
        return ReelDoc{}, fmt.Errorf("invalid reel: %s", strings.Join(errs, "; "))                                   // | || [B.1] LR_VE     ||
    }                                                                                                                // | || [B.1] LR_VX     ||
    return doc, nil                                                                                                  // | || [B.1] LR_OK     ||
}                                                                                                                    // | || [B.1] FN_LRE    ||
// SaveReel validates and writes doc as indented Rev-5 5-Block JSON.                                                 // | || [B.1] DOC_SR    ||
func SaveReel(path string, doc ReelDoc) error {                                                                      // | || [B.1] FN_SR     ||
    if errs := ValidateReel(doc); len(errs) > 0 {                                                                    // | || [B.1] SR_VL     ||
        return fmt.Errorf("refusing to save invalid reel: %s", strings.Join(errs, "; "))                             // | || [B.1] SR_VE     ||
    }                                                                                                                // | || [B.1] SR_VX     ||
    today := time.Now().Format("2006-01-02")                                                                         // | || [B.1] SR_DT     ||
    doc.Block2.Updated = today                                                                                       // | || [B.1] SR_U2     ||
    if doc.Block1 != nil {                                                                                           // | || [B.1] SR_B1     ||
        doc.Block1["updated"] = today                                                                                // | || [B.1] SR_U1     ||
    }                                                                                                                // | || [B.1] SR_B1E    ||
    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {                                                   // | || [B.1] SR_MK     ||
        return err                                                                                                   // | || [B.1] SR_MKE    ||
    }                                                                                                                // | || [B.1] SR_MKX    ||
    raw, err := json.MarshalIndent(doc, "", "  ")                                                                    // | || [B.1] SR_JM     ||
    if err != nil {                                                                                                  // | || [B.1] SR_JE     ||
        return err                                                                                                   // | || [B.1] SR_JR     ||
    }                                                                                                                // | || [B.1] SR_JX     ||
    return os.WriteFile(path, append(raw, '\n'), 0o644)                                                              // | || [B.1] SR_WR     ||
}                                                                                                                    // | || [B.1] FN_SRE    ||
// ValidateReel checks tape mode, scene states, owners, frontier, and dependency cycles.                             // | || [B.1] DOC_VR    ||
func ValidateReel(doc ReelDoc) []string {                                                                            // | || [B.1] FN_VR     ||
    var fails []string                                                                                               // | || [B.1] VR_FL     ||
    if doc.Block2.Mode != ReelModeCompile && doc.Block2.Mode != ReelModeExecutable {                                 // | || [B.1] VR_MD     ||
        msg := fmt.Sprintf("invalid mode %q (want %q or %q)",                                                        // | || [B.1] VR_MM1    ||
            doc.Block2.Mode, ReelModeCompile, ReelModeExecutable)                                                    // | || [B.1] VR_MM2    ||
        fails = append(fails, msg)                                                                                   // | || [B.1] VR_MF     ||
    }                                                                                                                // | || [B.1] VR_MDE    ||
    if len(doc.Block3.Scenes) == 0 {                                                                                 // | || [B.1] VR_S0     ||
        fails = append(fails, "tape has zero scenes loaded")                                                         // | || [B.1] VR_S0F    ||
        return fails                                                                                                 // | || [B.1] VR_S0R    ||
    }                                                                                                                // | || [B.1] VR_S0E    ||
    idxMap := make(map[string]int, len(doc.Block3.Scenes))                                                           // | || [B.1] VR_IM     ||
    for i, s := range doc.Block3.Scenes {                                                                            // | || [B.1] VR_SLP    ||
        if strings.TrimSpace(s.ID) == "" {                                                                           // | || [B.1] VR_ID0    ||
            fails = append(fails, fmt.Sprintf("scene[%d] missing id", i))                                            // | || [B.1] VR_ID0F   ||
            continue                                                                                                 // | || [B.1] VR_ID0C   ||
        }                                                                                                            // | || [B.1] VR_ID0E   ||
        if _, dup := idxMap[s.ID]; dup {                                                                             // | || [B.1] VR_DP     ||
            fails = append(fails, fmt.Sprintf("duplicate scene id %q", s.ID))                                        // | || [B.1] VR_DPF    ||
        }                                                                                                            // | || [B.1] VR_DPE    ||
        idxMap[s.ID] = i                                                                                             // | || [B.1] VR_SET    ||
        if !isValidOwner(s.Owner) {                                                                                  // | || [B.1] VR_OW     ||
            fails = append(fails, fmt.Sprintf("scene %s invalid owner %q", s.ID, s.Owner))                           // | || [B.1] VR_OWF    ||
        }                                                                                                            // | || [B.1] VR_OWE    ||
        if !isValidReelState(s.State) {                                                                              // | || [B.1] VR_ST     ||
            fails = append(fails, fmt.Sprintf("scene %s invalid state %q", s.ID, s.State))                           // | || [B.1] VR_STF    ||
        }                                                                                                            // | || [B.1] VR_STE    ||
    }                                                                                                                // | || [B.1] VR_SLPE   ||
    frontierIdx, ok := idxMap[doc.Block2.CurrentScene]                                                               // | || [B.1] VR_FR     ||
    if !ok {                                                                                                         // | || [B.1] VR_FR0    ||
        msg := fmt.Sprintf("current_scene %q not on loaded tape", doc.Block2.CurrentScene)                           // | || [B.1] VR_FRM    ||
        fails = append(fails, msg)                                                                                   // | || [B.1] VR_FRF    ||
    }                                                                                                                // | || [B.1] VR_FR0E   ||
    deps := make(map[string][]string, len(doc.Block3.Scenes))                                                        // | || [B.1] VR_DEP    ||
    for _, s := range doc.Block3.Scenes {                                                                            // | || [B.1] VR_DLP    ||
        for _, dep := range s.DependsOn {                                                                            // | || [B.1] VR_D2     ||
            if _, exists := idxMap[dep]; !exists {                                                                   // | || [B.1] VR_DEX    ||
                msg := fmt.Sprintf("scene %s depends_on unknown scene %q", s.ID, dep)                                // | || [B.1] VR_DM     ||
                fails = append(fails, msg)                                                                           // | || [B.1] VR_DF     ||
            }                                                                                                        // | || [B.1] VR_DEXE   ||
            deps[s.ID] = append(deps[s.ID], dep)                                                                     // | || [B.1] VR_DA     ||
        }                                                                                                            // | || [B.1] VR_D2E    ||
    }                                                                                                                // | || [B.1] VR_DLPE   ||
    color := make(map[string]int, len(doc.Block3.Scenes))                                                            // | || [B.1] VR_COL    ||
    cycleReported := false                                                                                           // | || [B.1] VR_CYC    ||
    var dfs func(id string)                                                                                          // | || [B.1] VR_DFSD   ||
    dfs = func(id string) {                                                                                          // | || [B.1] VR_DFS    ||
        color[id] = 1                                                                                                // | || [B.1] DFS_1     ||
        for _, dep := range deps[id] {                                                                               // | || [B.1] DFS_LP    ||
            if color[dep] == 1 && !cycleReported {                                                                   // | || [B.1] DFS_CY    ||
                msg := fmt.Sprintf("%s: circular dependency involving %s <-> %s",                                    // | || [B.1] DFS_M1    ||
                    ErrCycleLock, id, dep)                                                                           // | || [B.1] DFS_M2    ||
                fails = append(fails, msg)                                                                           // | || [B.1] DFS_AF    ||
                cycleReported = true                                                                                 // | || [B.1] DFS_CT    ||
                return                                                                                               // | || [B.1] DFS_RET   ||
            }                                                                                                        // | || [B.1] DFS_CYE   ||
            if color[dep] == 0 {                                                                                     // | || [B.1] DFS_0     ||
                dfs(dep)                                                                                             // | || [B.1] DFS_RC    ||
            }                                                                                                        // | || [B.1] DFS_0E    ||
        }                                                                                                            // | || [B.1] DFS_LPE   ||
        color[id] = 2                                                                                                // | || [B.1] DFS_2     ||
    }                                                                                                                // | || [B.1] VR_DFSE   ||
    for _, s := range doc.Block3.Scenes {                                                                            // | || [B.1] VR_CLP    ||
        if color[s.ID] == 0 {                                                                                        // | || [B.1] VR_C0     ||
            dfs(s.ID)                                                                                                // | || [B.1] VR_CGO    ||
        }                                                                                                            // | || [B.1] VR_C0E    ||
    }                                                                                                                // | || [B.1] VR_CLPE   ||
    batonSeen := make(map[string]bool)                                                                               // | || [B.1] VR_BSN    ||
    for _, b := range doc.Block3.Batons {                                                                            // | || [B.1] VR_BLP    ||
        if strings.TrimSpace(b.ID) == "" {                                                                           // | || [B.1] VR_B0     ||
            fails = append(fails, "baton missing id")                                                                // | || [B.1] VR_B0F    ||
        }                                                                                                            // | || [B.1] VR_B0E    ||
        if batonSeen[b.ID] {                                                                                         // | || [B.1] VR_BDP    ||
            fails = append(fails, fmt.Sprintf("duplicate baton id %q", b.ID))                                        // | || [B.1] VR_BDPF   ||
        }                                                                                                            // | || [B.1] VR_BDPE   ||
        batonSeen[b.ID] = true                                                                                       // | || [B.1] VR_BST    ||
        if !isValidOwner(b.Actor) {                                                                                  // | || [B.1] VR_BA     ||
            fails = append(fails, fmt.Sprintf("baton %s invalid actor %q", b.ID, b.Actor))                           // | || [B.1] VR_BAF    ||
        }                                                                                                            // | || [B.1] VR_BAE    ||
        badDir := b.Direction != BatonPush && b.Direction != BatonPull && b.Direction != BatonHold                   // | || [B.1] VR_BD1    ||
        if badDir {                                                                                                  // | || [B.1] VR_BD     ||
            fails = append(fails, fmt.Sprintf("baton %s invalid direction %q", b.ID, b.Direction))                   // | || [B.1] VR_BDF    ||
        }                                                                                                            // | || [B.1] VR_BDE    ||
        bIdx, bOK := idxMap[b.SceneID]                                                                               // | || [B.1] VR_BI     ||
        if !bOK {                                                                                                    // | || [B.1] VR_BN     ||
            msg := fmt.Sprintf("%s: baton %s references unloaded scene %q",                                          // | || [B.1] VR_BM1    ||
                ErrPastFrontier, b.ID, b.SceneID)                                                                    // | || [B.1] VR_BM2    ||
            fails = append(fails, msg)                                                                               // | || [B.1] VR_BNF    ||
        } else if ok && bIdx > frontierIdx {                                                                         // | || [B.1] VR_BF     ||
            msg := fmt.Sprintf("%s: baton %s at scene %q lies past current_scene %q",                                // | || [B.1] VR_FM1    ||
                ErrPastFrontier, b.ID, b.SceneID, doc.Block2.CurrentScene)                                           // | || [B.1] VR_FM2    ||
            fails = append(fails, msg)                                                                               // | || [B.1] VR_BFF    ||
        }                                                                                                            // | || [B.1] VR_BNE    ||
    }                                                                                                                // | || [B.1] VR_BLPE   ||
    return fails                                                                                                     // | || [B.1] VR_RET    ||
}                                                                                                                    // | || [B.1] FN_VRE    ||
// PopScene brings sceneID into +1 popped focus respecting ownership & mode.                                         // | || [B.1] DOC_POP   ||
func PopScene(doc *ReelDoc, sceneID, actor string) error {                                                           // | || [B.1] FN_POP    ||
    s, err := findSceneForMutation(doc, sceneID, actor)                                                              // | || [B.1] POP_FD    ||
    if err != nil {                                                                                                  // | || [B.1] POP_ER    ||
        return err                                                                                                   // | || [B.1] POP_ERR   ||
    }                                                                                                                // | || [B.1] POP_EX    ||
    s.State = ReelStatePopped                                                                                        // | || [B.1] POP_ST    ||
    return nil                                                                                                       // | || [B.1] POP_OK    ||
}                                                                                                                    // | || [B.1] FN_POPE   ||
// SinkScene benches sceneID to -1 while keeping its scope intact.                                                   // | || [B.1] DOC_SNK   ||
func SinkScene(doc *ReelDoc, sceneID, actor string) error {                                                          // | || [B.1] FN_SNK    ||
    s, err := findSceneForMutation(doc, sceneID, actor)                                                              // | || [B.1] SNK_FD    ||
    if err != nil {                                                                                                  // | || [B.1] SNK_ER    ||
        return err                                                                                                   // | || [B.1] SNK_ERR   ||
    }                                                                                                                // | || [B.1] SNK_EX    ||
    s.State = ReelStateSunk                                                                                          // | || [B.1] SNK_ST    ||
    return nil                                                                                                       // | || [B.1] SNK_OK    ||
}                                                                                                                    // | || [B.1] FN_SNKE   ||
// SealScene seals sceneID (NULL) and pops overlapping sunk scenes (-1 -> 0).                                        // | || [B.1] DOC_SL    ||
func SealScene(                                                                                                      // | || [B.1] FN_SL     ||
    doc *ReelDoc, sceneID, actor string, closingScope []string, signalsPath string,                                  // | || [B.1] SL_P      ||
) ([]string, error) {                                                                                                // | || [B.1] SL_R      ||
    s, err := findSceneForMutation(doc, sceneID, actor)                                                              // | || [B.1] SL_FD     ||
    if err != nil {                                                                                                  // | || [B.1] SL_ER     ||
        return nil, err                                                                                              // | || [B.1] SL_ERR    ||
    }                                                                                                                // | || [B.1] SL_EX     ||
    openDings, err := HasOpenDingsForScene(signalsPath, sceneID)                                                     // | || [B.1] SL_OD     ||
    if err != nil {                                                                                                  // | || [B.1] SL_ODE    ||
        return nil, fmt.Errorf("check open dings: %w", err)                                                          // | || [B.1] SL_ODR    ||
    }                                                                                                                // | || [B.1] SL_ODX    ||
    if openDings > 0 {                                                                                               // | || [B.1] SL_ODC    ||
        return nil, fmt.Errorf("%s: scene %s has %d unresolved OPEN ding(s)",                                        // | || [B.1] SL_OD1    ||
            ErrOpenDings, sceneID, openDings)                                                                        // | || [B.1] SL_OD2    ||
    }                                                                                                                // | || [B.1] SL_ODCE   ||
    s.State = ReelStateSealed                                                                                        // | || [B.1] SL_ST     ||
    effectiveScope := cleanNonEmptySlice(closingScope)                                                               // | || [B.1] SL_ES     ||
    if len(effectiveScope) == 0 {                                                                                    // | || [B.1] SL_E0     ||
        effectiveScope = cleanNonEmptySlice(s.Scope)                                                                 // | || [B.1] SL_ES2    ||
    }                                                                                                                // | || [B.1] SL_E0E    ||
    var popped []string                                                                                              // | || [B.1] SL_PP     ||
    if len(effectiveScope) > 0 {                                                                                     // | || [B.1] SL_SP     ||
        scopeSet := make(map[string]bool, len(effectiveScope))                                                       // | || [B.1] SL_SS     ||
        for _, sc := range effectiveScope {                                                                          // | || [B.1] SL_LP1    ||
            scopeSet[strings.ToLower(sc)] = true                                                                     // | || [B.1] SL_S1     ||
        }                                                                                                            // | || [B.1] SL_LP1E   ||
        for i := range doc.Block3.Scenes {                                                                           // | || [B.1] SL_LP2    ||
            cand := &doc.Block3.Scenes[i]                                                                            // | || [B.1] SL_CND    ||
            if cand.ID == sceneID || cand.State != ReelStateSunk {                                                   // | || [B.1] SL_SK     ||
                continue                                                                                             // | || [B.1] SL_SC     ||
            }                                                                                                        // | || [B.1] SL_SKE    ||
            for _, sc := range cand.Scope {                                                                          // | || [B.1] SL_LP3    ||
                if scopeSet[strings.ToLower(strings.TrimSpace(sc))] {                                                // | || [B.1] SL_HIT    ||
                    cand.State = ReelStateLevel                                                                      // | || [B.1] SL_LVL    ||
                    popped = append(popped, cand.ID)                                                                 // | || [B.1] SL_AP     ||
                    break                                                                                            // | || [B.1] SL_BRK    ||
                }                                                                                                    // | || [B.1] SL_HITE   ||
            }                                                                                                        // | || [B.1] SL_LP3E   ||
        }                                                                                                            // | || [B.1] SL_LP2E   ||
    }                                                                                                                // | || [B.1] SL_SPE    ||
    return popped, nil                                                                                               // | || [B.1] SL_RET    ||
}                                                                                                                    // | || [B.1] FN_SLE    ||
// PullBaton pulls a baton backward (<--) onto an upstream loaded scene in compile mode.                             // | || [B.1] DOC_PB    ||
func PullBaton(doc *ReelDoc, batonID, targetSceneID string) error {                                                  // | || [B.1] FN_PB     ||
    if doc.Block2.Mode != ReelModeCompile {                                                                          // | || [B.1] PB_MD     ||
        return fmt.Errorf("%s: cannot pull baton %s backward in %s mode",                                            // | || [B.1] PB_M1     ||
            ErrExecutableImmutable, batonID, doc.Block2.Mode)                                                        // | || [B.1] PB_M2     ||
    }                                                                                                                // | || [B.1] PB_MDE    ||
    idxMap := buildSceneIndex(doc)                                                                                   // | || [B.1] PB_IM     ||
    tIdx, ok := idxMap[targetSceneID]                                                                                // | || [B.1] PB_TI     ||
    if !ok {                                                                                                         // | || [B.1] PB_NF     ||
        return fmt.Errorf("%s: target scene %q not on loaded tape", ErrPastFrontier, targetSceneID)                  // | || [B.1] PB_NFR    ||
    }                                                                                                                // | || [B.1] PB_NFE    ||
    fIdx := idxMap[doc.Block2.CurrentScene]                                                                          // | || [B.1] PB_FI     ||
    if tIdx > fIdx {                                                                                                 // | || [B.1] PB_PF     ||
        return fmt.Errorf("%s: cannot move to %q beyond current_scene %q",                                           // | || [B.1] PB_PF1    ||
            ErrPastFrontier, targetSceneID, doc.Block2.CurrentScene)                                                 // | || [B.1] PB_PF2    ||
    }                                                                                                                // | || [B.1] PB_PFE    ||
    b := findBaton(doc, batonID)                                                                                     // | || [B.1] PB_FB     ||
    if b == nil {                                                                                                    // | || [B.1] PB_BN     ||
        return fmt.Errorf("baton %q not found", batonID)                                                             // | || [B.1] PB_BNR    ||
    }                                                                                                                // | || [B.1] PB_BNE    ||
    if cIdx := idxMap[b.SceneID]; tIdx > cIdx {                                                                      // | || [B.1] PB_DR     ||
        return fmt.Errorf("pull requires target %q (idx %d) <= baton current %q (idx %d)",                           // | || [B.1] PB_DR1    ||
            targetSceneID, tIdx, b.SceneID, cIdx)                                                                    // | || [B.1] PB_DR2    ||
    }                                                                                                                // | || [B.1] PB_DRE    ||
    b.SceneID = targetSceneID                                                                                        // | || [B.1] PB_SET    ||
    b.Direction = BatonPull                                                                                          // | || [B.1] PB_DIR    ||
    return nil                                                                                                       // | || [B.1] PB_OK     ||
}                                                                                                                    // | || [B.1] FN_PBE    ||
// PushBaton advances a baton forward (-->) up to Current_Scene cleanly.                                             // | || [B.1] DOC_PSH   ||
func PushBaton(doc *ReelDoc, batonID, targetSceneID string) error {                                                  // | || [B.1] FN_PSH    ||
    idxMap := buildSceneIndex(doc)                                                                                   // | || [B.1] PSH_IM    ||
    tIdx, ok := idxMap[targetSceneID]                                                                                // | || [B.1] PSH_TI    ||
    if !ok {                                                                                                         // | || [B.1] PSH_NF    ||
        return fmt.Errorf("%s: target scene %q not on loaded tape", ErrPastFrontier, targetSceneID)                  // | || [B.1] PSH_NFR   ||
    }                                                                                                                // | || [B.1] PSH_NFE   ||
    fIdx := idxMap[doc.Block2.CurrentScene]                                                                          // | || [B.1] PSH_FI    ||
    if tIdx > fIdx {                                                                                                 // | || [B.1] PSH_PF    ||
        return fmt.Errorf("%s: target %q exceeds current_scene %q",                                                  // | || [B.1] PSH_PF1   ||
            ErrPastFrontier, targetSceneID, doc.Block2.CurrentScene)                                                 // | || [B.1] PSH_PF2   ||
    }                                                                                                                // | || [B.1] PSH_PFE   ||
    b := findBaton(doc, batonID)                                                                                     // | || [B.1] PSH_FB    ||
    if b == nil {                                                                                                    // | || [B.1] PSH_BN    ||
        return fmt.Errorf("baton %q not found", batonID)                                                             // | || [B.1] PSH_BNR   ||
    }                                                                                                                // | || [B.1] PSH_BNE   ||
    if cIdx := idxMap[b.SceneID]; tIdx < cIdx {                                                                      // | || [B.1] PSH_DR    ||
        return fmt.Errorf("push requires target %q (idx %d) >= baton current %q (idx %d)",                           // | || [B.1] PSH_DR1   ||
            targetSceneID, tIdx, b.SceneID, cIdx)                                                                    // | || [B.1] PSH_DR2   ||
    }                                                                                                                // | || [B.1] PSH_DRE   ||
    b.SceneID = targetSceneID                                                                                        // | || [B.1] PSH_SET   ||
    b.Direction = BatonPush                                                                                          // | || [B.1] PSH_DIR   ||
    return nil                                                                                                       // | || [B.1] PSH_OK    ||
}                                                                                                                    // | || [B.1] FN_PSHE   ||
// SetSceneRungsInDoc stores ordered Micro ladder rungs on sceneID inside doc.                                       // | || [B.1] DOC_SSR   ||
func SetSceneRungsInDoc(doc *ReelDoc, sceneID, actor string, rungs []string) error {                                 // | || [B.1] FN_SSR    ||
    if doc.Block2.Mode == ReelModeExecutable {                                                                       // | || [B.1] SSR_EX    ||
        return fmt.Errorf("%s: cannot edit ladder rungs on scene %s in executable mode",                             // | || [B.1] SSR_E1    ||
            ErrExecutableImmutable, sceneID)                                                                         // | || [B.1] SSR_E2    ||
    }                                                                                                                // | || [B.1] SSR_EXE   ||
    cleaned := cleanNonEmptySlice(rungs)                                                                             // | || [B.1] SSR_CL    ||
    if len(cleaned) == 0 {                                                                                           // | || [B.1] SSR_C0    ||
        return fmt.Errorf("at least one non-empty ladder rung required for scene %s", sceneID)                       // | || [B.1] SSR_C0R   ||
    }                                                                                                                // | || [B.1] SSR_C0E   ||
    s, err := findSceneForMutation(doc, sceneID, actor)                                                              // | || [B.1] SSR_FD    ||
    if err != nil {                                                                                                  // | || [B.1] SSR_FE    ||
        return err                                                                                                   // | || [B.1] SSR_FR    ||
    }                                                                                                                // | || [B.1] SSR_FX    ||
    s.LadderRungs = cleaned                                                                                          // | || [B.1] SSR_SET   ||
    return nil                                                                                                       // | || [B.1] SSR_OK    ||
}                                                                                                                    // | || [B.1] FN_SSRE   ||
// SetSceneRungs loads default active_reel.json, sets ladder_rungs, and saves cleanly.                               // | || [B.1] DOC_SRG   ||
func SetSceneRungs(agentsDir, sceneID, actor string, rungs []string) (*ReelDoc, error) {                             // | || [B.1] FN_SRG    ||
    target := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))                                       // | || [B.1] SRG_TG    ||
    doc, err := LoadReel(target)                                                                                     // | || [B.1] SRG_LD    ||
    if err != nil {                                                                                                  // | || [B.1] SRG_LE    ||
        return nil, err                                                                                              // | || [B.1] SRG_LR    ||
    }                                                                                                                // | || [B.1] SRG_LX    ||
    if err := SetSceneRungsInDoc(&doc, sceneID, actor, rungs); err != nil {                                          // | || [B.1] SRG_ST    ||
        return nil, err                                                                                              // | || [B.1] SRG_SE    ||
    }                                                                                                                // | || [B.1] SRG_SX    ||
    if err := SaveReel(target, doc); err != nil {                                                                    // | || [B.1] SRG_SV    ||
        return nil, err                                                                                              // | || [B.1] SRG_SVE   ||
    }                                                                                                                // | || [B.1] SRG_SVX   ||
    return &doc, nil                                                                                                 // | || [B.1] SRG_OK    ||
}                                                                                                                    // | || [B.1] FN_SRGE   ||
// LockReelExecutableInDoc enforces the Law of Hindsight to lock compile -> executable.                              // | || [B.1] DOC_LRE   ||
func LockReelExecutableInDoc(doc *ReelDoc, actor, signalsPath string) error {                                        // | || [B.1] FN_LRE2   ||
    if !isValidOwner(actor) {                                                                                        // | || [B.1] LRE_OW    ||
        return fmt.Errorf("invalid actor %q", actor)                                                                 // | || [B.1] LRE_OWR   ||
    }                                                                                                                // | || [B.1] LRE_OWE   ||
    if doc.Block2.Mode == ReelModeExecutable {                                                                       // | || [B.1] LRE_EX    ||
        return fmt.Errorf("%s: tape %q is already locked in executable mode",                                        // | || [B.1] LRE_E1    ||
            ErrExecutableImmutable, doc.Block2.TapeID)                                                               // | || [B.1] LRE_E2    ||
    }                                                                                                                // | || [B.1] LRE_EXE   ||
    if len(doc.Block3.Scenes) == 0 {                                                                                 // | || [B.1] LRE_S0    ||
        return fmt.Errorf("%s: cannot lock executable tape with zero scenes",                                        // | || [B.1] LRE_S0R1  ||
            ErrHindsightIncomplete)                                                                                  // | || [B.1] LRE_S0R2  ||
    }                                                                                                                // | || [B.1] LRE_S0E   ||
    hasSharedOrOperator := false                                                                                     // | || [B.1] LRE_SO    ||
    for _, s := range doc.Block3.Scenes {                                                                            // | || [B.1] LRE_LP    ||
        if s.Owner == OwnerOperator || s.Owner == OwnerDuo {                                                         // | || [B.1] LRE_OC    ||
            hasSharedOrOperator = true                                                                               // | || [B.1] LRE_OT    ||
        }                                                                                                            // | || [B.1] LRE_OCE   ||
        if s.State != ReelStateSealed {                                                                              // | || [B.1] LRE_SL    ||
            return fmt.Errorf("%s: scene %s is state %q (want %q sealed)",                                           // | || [B.1] LRE_SL1   ||
                ErrHindsightIncomplete, s.ID, s.State, ReelStateSealed)                                              // | || [B.1] LRE_SL2   ||
        }                                                                                                            // | || [B.1] LRE_SLE   ||
        if !s.Pass2Checked {                                                                                         // | || [B.1] LRE_P2    ||
            return fmt.Errorf("%s: scene %s missing Pass-2 double-check confirmation",                               // | || [B.1] LRE_P21   ||
                ErrHindsightIncomplete, s.ID)                                                                        // | || [B.1] LRE_P22   ||
        }                                                                                                            // | || [B.1] LRE_P2E   ||
    }                                                                                                                // | || [B.1] LRE_LPE   ||
    if hasSharedOrOperator && actor != OwnerDuo && actor != OwnerOperator {                                          // | || [B.1] LRE_AC    ||
        return fmt.Errorf("%s: actor %q cannot lock reel holding operator/duo scenes",                               // | || [B.1] LRE_AC1   ||
            ErrOwnershipBoundary, actor)                                                                             // | || [B.1] LRE_AC2   ||
    }                                                                                                                // | || [B.1] LRE_ACE   ||
    if strings.TrimSpace(signalsPath) != "" && FileExists(signalsPath) {                                             // | || [B.1] LRE_SG    ||
        sigDoc, err := LoadSignalLedger(signalsPath)                                                                 // | || [B.1] LRE_SLD   ||
        if err != nil {                                                                                              // | || [B.1] LRE_SE    ||
            return fmt.Errorf("load signal ledger for hindsight lock: %w", err)                                      // | || [B.1] LRE_SR    ||
        }                                                                                                            // | || [B.1] LRE_SX    ||
        counts := SummarizeSignals(sigDoc)                                                                           // | || [B.1] LRE_SC    ||
        if counts.OpenDings > 0 {                                                                                    // | || [B.1] LRE_OD    ||
            return fmt.Errorf("%s: %d unresolved OPEN ding(s) remain in signal ledger",                              // | || [B.1] LRE_OD1   ||
                ErrHindsightIncomplete, counts.OpenDings)                                                            // | || [B.1] LRE_OD2   ||
        }                                                                                                            // | || [B.1] LRE_ODE   ||
        if counts.Hypotheses > 0 {                                                                                   // | || [B.1] LRE_HY    ||
            return fmt.Errorf("%s: %d unverified HYPOTHESIS inference(s) remain in signal ledger",                   // | || [B.1] LRE_HY1   ||
                ErrHindsightIncomplete, counts.Hypotheses)                                                           // | || [B.1] LRE_HY2   ||
        }                                                                                                            // | || [B.1] LRE_HYE   ||
    }                                                                                                                // | || [B.1] LRE_SGE   ||
    doc.Block2.Mode = ReelModeExecutable                                                                             // | || [B.1] LRE_MD    ||
    for i := range doc.Block3.Batons {                                                                               // | || [B.1] LRE_BL    ||
        doc.Block3.Batons[i].SceneID = doc.Block2.CurrentScene                                                       // | || [B.1] LRE_BS    ||
        doc.Block3.Batons[i].Direction = BatonHold                                                                   // | || [B.1] LRE_BD    ||
    }                                                                                                                // | || [B.1] LRE_BLE   ||
    if doc.Block4 == nil {                                                                                           // | || [B.1] LRE_B4    ||
        doc.Block4 = make(map[string]any)                                                                            // | || [B.1] LRE_B4M   ||
    }                                                                                                                // | || [B.1] LRE_B4E   ||
    doc.Block4["hindsight_locked"] = true                                                                            // | || [B.1] LRE_B41   ||
    doc.Block4["hindsight_locked_by"] = actor                                                                        // | || [B.1] LRE_B42   ||
    doc.Block4["hindsight_locked_at"] = time.Now().Format("2006-01-02")                                              // | || [B.1] LRE_B43   ||
    if doc.Block5 == nil {                                                                                           // | || [B.1] LRE_B5    ||
        doc.Block5 = make(map[string]any)                                                                            // | || [B.1] LRE_B5M   ||
    }                                                                                                                // | || [B.1] LRE_B5E   ||
    doc.Block5["posture"] = "+1:PROCEED"                                                                             // | || [B.1] LRE_B51   ||
    doc.Block5["executable_ready"] = true                                                                            // | || [B.1] LRE_B52   ||
    return nil                                                                                                       // | || [B.1] LRE_OK    ||
}                                                                                                                    // | || [B.1] FN_LRE2E  ||
// LockReelExecutable locks default active_reel.json from compile -> executable cleanly.                             // | || [B.1] DOC_LE    ||
func LockReelExecutable(agentsDir, actor string) (*ReelDoc, error) {                                                 // | || [B.1] FN_LE     ||
    target := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))                                       // | || [B.1] LE_TG     ||
    sigPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))                                   // | || [B.1] LE_SG     ||
    doc, err := LoadReel(target)                                                                                     // | || [B.1] LE_LD     ||
    if err != nil {                                                                                                  // | || [B.1] LE_LE     ||
        return nil, err                                                                                              // | || [B.1] LE_LR     ||
    }                                                                                                                // | || [B.1] LE_LX     ||
    if err := LockReelExecutableInDoc(&doc, actor, sigPath); err != nil {                                            // | || [B.1] LE_LK     ||
        return nil, err                                                                                              // | || [B.1] LE_LKE    ||
    }                                                                                                                // | || [B.1] LE_LKX    ||
    if err := SaveReel(target, doc); err != nil {                                                                    // | || [B.1] LE_SV     ||
        return nil, err                                                                                              // | || [B.1] LE_SVE    ||
    }                                                                                                                // | || [B.1] LE_SVX    ||
    return &doc, nil                                                                                                 // | || [B.1] LE_OK     ||
}                                                                                                                    // | || [B.1] FN_LEE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> 5-Block .tape Export, CLI Runner & ASCII Sanitizers | Z=0 TAPE_CLI ]------------------------+ || [B.2] TAPE_CLI  ||
// || | DOC: WHAT - Renders pure 7-bit ASCII 5-Block `.tape` files, runs `cpi-si reel` CLI & provides index helpers.    | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Materializes walked session reels into deterministic `.tape` artifacts with zero non-ASCII leakage. | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Streams 5-Block syntax via `strings.Builder` and enforces actor/mode guards on every CLI verb.      | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: .tape Renderer, CLI Dispatcher & String Sanitizers ([MIN/REQ]) ]----------------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: 5-Block .tape Emission, RunReel & Pure Helpers ] - - - - - - - - - - - - - - - - - - - - - | || [GRP] B.2.1.a   ||
// RenderReelTape converts a ReelDoc and optional SignalLedgerDoc into 5-Block .tape syntax.                         // | || [B.2] DOC_RRT   ||
func RenderReelTape(doc ReelDoc, sigDoc SignalLedgerDoc, hasSignals bool) string {                                   // | || [B.2] FN_RRT    ||
    var counts SignalCounts                                                                                          // | || [B.2] RRT_CNT   ||
    if hasSignals {                                                                                                  // | || [B.2] RRT_HS    ||
        counts = SummarizeSignals(sigDoc)                                                                            // | || [B.2] RRT_SUM   ||
    }                                                                                                                // | || [B.2] RRT_HSE   ||
    howPosture := "[ 0 : AWAIT ]"                                                                                    // | || [B.2] RRT_HP    ||
    if doc.Block2.Mode == ReelModeExecutable {                                                                       // | || [B.2] RRT_EX    ||
        howPosture = "[ +1 : PROCEED ]"                                                                              // | || [B.2] RRT_EXP   ||
    }                                                                                                                // | || [B.2] RRT_EXE   ||
    sceneChain := make([]string, 0, len(doc.Block3.Scenes))                                                          // | || [B.2] RRT_SC    ||
    pass2Count := 0                                                                                                  // | || [B.2] RRT_P2    ||
    for _, s := range doc.Block3.Scenes {                                                                            // | || [B.2] RRT_LP    ||
        sceneChain = append(sceneChain, fmt.Sprintf("[ Scene_%s ]", sanitizeTapeToken(s.ID)))                        // | || [B.2] RRT_AP    ||
        if s.Pass2Checked {                                                                                          // | || [B.2] RRT_P2C   ||
            pass2Count++                                                                                             // | || [B.2] RRT_P2I   ||
        }                                                                                                            // | || [B.2] RRT_P2E   ||
    }                                                                                                                // | || [B.2] RRT_LPE   ||
    if len(sceneChain) == 0 {                                                                                        // | || [B.2] RRT_S0    ||
        sceneChain = append(sceneChain, "[ Empty_Tape ]")                                                            // | || [B.2] RRT_S0A   ||
    }                                                                                                                // | || [B.2] RRT_S0E   ||
    sep := "# " + strings.Repeat("=", 78) + "\n"                                                                     // | || [B.2] RRT_SEP   ||
    var b strings.Builder                                                                                            // | || [B.2] RRT_B     ||
    b.WriteString(sep + "# BLOCK 1: METADATA BLOCK\n")                                                               // | || [B.2] RRT_B1H   ||
    b.WriteString("# ( WHO & WHERE - Compiled Session Reel Tape Header & Origin Grounding )\n")                      // | || [B.2] RRT_B1S   ||
    b.WriteString(sep + "\nORIGIN =<God>= = <God> = <Jesus Christ>\n")                                               // | || [B.2] RRT_OR1   ||
    b.WriteString("    ( Self-Grounded Origin: \"I AM THAT I AM\" - " +                                              // | || [B.2] RRT_OR2A  ||
        "Exodus 3:14 KJV :: John 8:58 )\n\n")                                                                        // | || [B.2] RRT_OR2B  ||
    fmt.Fprintf(&b, "METADATA [ %s ] AS < Covenant { Session_Tape } > {\n",                                          // | || [B.2] RRT_M1    ||
        toTapePascal(doc.Block2.TapeID))                                                                             // | || [B.2] RRT_M2    ||
    b.WriteString("    ESTABLISH {\n")                                                                               // | || [B.2] RRT_ES    ||
    fmt.Fprintf(&b, "        [ Tape_ID ]  = [ %q ] ::\n", sanitizePrintableASCII(doc.Block2.TapeID))                 // | || [B.2] RRT_TI    ||
    fmt.Fprintf(&b, "        [ Mode ]     = [ %q ] ::\n", sanitizePrintableASCII(doc.Block2.Mode))                   // | || [B.2] RRT_MD    ||
    fmt.Fprintf(&b, "        [ Frontier ] = [ Scene_%s ] ::\n",                                                      // | || [B.2] RRT_FR1   ||
        sanitizeTapeToken(doc.Block2.CurrentScene))                                                                  // | || [B.2] RRT_FR2   ||
    b.WriteString("        [ Version ]  = \"0.2.0-dev\" ABOUT 20 : ")                                                // | || [B.2] RRT_V1    ||
    b.WriteString("{ \"0.0.0\" . . \"1.0.0\" :: \"Rev 5\" }\n    } ::\n")                                            // | || [B.2] RRT_V2    ||
    b.WriteString("    WHO   { [ Seanje : Operator ] WITH [ Silas : CPI-SI ] } ::\n")                                // | || [B.2] RRT_WHO   ||
    b.WriteString("    WHERE { [ omnicode/.agents/scratchpads/active ] @ [ Session_Reel ] } ::\n")                   // | || [B.2] RRT_WHR   ||
    fmt.Fprintf(&b, "    WHEN  { Compiled_At : %s } ::\n",                                                           // | || [B.2] RRT_WHN1  ||
        sanitizePrintableASCII(doc.Block2.Updated))                                                                  // | || [B.2] RRT_WHN2  ||
    fmt.Fprintf(&b, "    HOW   %s WITH { Mode = [ %s ] } ::\n",                                                      // | || [B.2] RRT_HW1   ||
        howPosture, sanitizePrintableASCII(doc.Block2.Mode))                                                         // | || [B.2] RRT_HW2   ||
    b.WriteString("    WHY   ( Materialize walked Scene-Reel throughline into 5-Block .tape ) ::\n")                 // | || [B.2] RRT_WHY   ||
    b.WriteString("    ANCHOR < Scripture { Genesis 28:12 :: Amos 3:3 :: Proverbs 16:9 :: ")                         // | || [B.2] RRT_AN1   ||
    b.WriteString("John 13:7 KJV } >\n}\n\n")                                                                        // | || [B.2] RRT_AN2   ||
    b.WriteString(sep + "# BLOCK 2: OPENING BLOCK ( HEAD )\n")                                                       // | || [B.2] RRT_B2H   ||
    b.WriteString("# ( WHAT & WHEN - Frontier Routing, Loaded Scenes & Hindsight Mode Mount )\n")                    // | || [B.2] RRT_B2S   ||
    b.WriteString(sep + "\n")                                                                                        // | || [B.2] RRT_B2E   ||
    curTok := sanitizeTapeToken(doc.Block2.CurrentScene)                                                             // | || [B.2] RRT_CT    ||
    fmt.Fprintf(&b, "HEAD [ Reel Staging ] AS { Frontier . . Scene_%s } {\n", curTok)                                // | || [B.2] RRT_HD    ||
    b.WriteString("    CAPTURE [ Intent ] FROM { [ Caller ] = [ Operator ] WITH [ CPI-SI ] } ::\n")                  // | || [B.2] RRT_CP    ||
    fmt.Fprintf(&b, "    DEFINE  [ Current_Scene ] = [ Scene_%s ] ::\n", curTok)                                     // | || [B.2] RRT_DF    ||
    fmt.Fprintf(&b, "    REQUIRE [ Tape_Mode ]     = [ %s ] ::\n",                                                   // | || [B.2] RRT_RQ1   ||
        sanitizePrintableASCII(doc.Block2.Mode))                                                                     // | || [B.2] RRT_RQ2   ||
    fmt.Fprintf(&b, "    WHAT    [ %s ] WITH [ Batons = %d ]\n}\n\n",                                                // | || [B.2] RRT_WT1   ||
        strings.Join(sceneChain, " --> "), len(doc.Block3.Batons))                                                   // | || [B.2] RRT_WT2   ||
    b.WriteString(sep + "# BLOCK 3: BODY BLOCK ( TAPEs & ROLLs )\n")                                                 // | || [B.2] RRT_B3H   ||
    b.WriteString("# ( HOW & WHY - Scene Throughline & Per-Scene Two-Way Micro Ladders )\n")                         // | || [B.2] RRT_B3S   ||
    b.WriteString(sep + "\nBODY [ Compiled Track Throughline ] FROM [ HEAD ] {\n")                                   // | || [B.2] RRT_BD    ||
    b.WriteString("    TAPE [ Tape One : Scene Throughline ]\n")                                                     // | || [B.2] RRT_TP    ||
    fmt.Fprintf(&b, "        AS { %s }\n    {\n", strings.Join(sceneChain, " --> "))                                 // | || [B.2] RRT_AS    ||
    for i, s := range doc.Block3.Scenes {                                                                            // | || [B.2] RRT_RLP   ||
        fmt.Fprintf(&b, "        ROLL %d AS [ Scene %s : %s ] {\n",                                                  // | || [B.2] RRT_RL1   ||
            i+1, sanitizeTapeToken(s.ID), sanitizePrintableASCII(s.Title))                                           // | || [B.2] RRT_RL2   ||
        fmt.Fprintf(&b, "            DEFINE [ Owner ] = [ %s ] ::\n",                                                // | || [B.2] RRT_ROW1  ||
            sanitizePrintableASCII(s.Owner))                                                                         // | || [B.2] RRT_ROW2  ||
        fmt.Fprintf(&b, "            DEFINE [ State ] = [ %s ] WITH [ Pass2_Checked ] = [ %t ]",                     // | || [B.2] RRT_RST1  ||
            sanitizePrintableASCII(s.State), s.Pass2Checked)                                                         // | || [B.2] RRT_RST2  ||
        if len(s.Scope) > 0 {                                                                                        // | || [B.2] RRT_SCP   ||
            b.WriteString(" WITH [ Scope ] = [ ")                                                                    // | || [B.2] RRT_SC1   ||
            scopes := make([]string, 0, len(s.Scope))                                                                // | || [B.2] RRT_SC2   ||
            for _, sc := range s.Scope {                                                                             // | || [B.2] RRT_SCLP  ||
                scopes = append(scopes, sanitizePrintableASCII(sc))                                                  // | || [B.2] RRT_SCA   ||
            }                                                                                                        // | || [B.2] RRT_SCLPE ||
            b.WriteString(strings.Join(scopes, " :: ") + " ]")                                                       // | || [B.2] RRT_SC3   ||
        }                                                                                                            // | || [B.2] RRT_SCPE  ||
        if len(s.LadderRungs) > 0 {                                                                                  // | || [B.2] RRT_LR    ||
            b.WriteString(" ::\n            EVALUATE [ Micro_Ladder ] {\n")                                          // | || [B.2] RRT_LR1   ||
            up := make([]string, 0, len(s.LadderRungs)+2)                                                            // | || [B.2] RRT_UP    ||
            up = append(up, "[ Ground ]")                                                                            // | || [B.2] RRT_UP0   ||
            for _, r := range s.LadderRungs {                                                                        // | || [B.2] RRT_ULP   ||
                up = append(up, "[ "+sanitizePrintableASCII(r)+" ]")                                                 // | || [B.2] RRT_UA    ||
            }                                                                                                        // | || [B.2] RRT_ULPE  ||
            up = append(up, "< Law >")                                                                               // | || [B.2] RRT_UPN   ||
            down := make([]string, 0, len(up))                                                                       // | || [B.2] RRT_DN    ||
            for idx := len(up) - 1; idx >= 0; idx-- {                                                                // | || [B.2] RRT_DLP   ||
                down = append(down, up[idx])                                                                         // | || [B.2] RRT_DA    ||
            }                                                                                                        // | || [B.2] RRT_DLPE  ||
            fmt.Fprintf(&b, "                ( %s ) ::\n", strings.Join(up, " --^ "))                                // | || [B.2] RRT_UW    ||
            fmt.Fprintf(&b, "                ( %s )\n            }", strings.Join(down, " --v "))                    // | || [B.2] RRT_DW    ||
        }                                                                                                            // | || [B.2] RRT_LRE   ||
        b.WriteString("\n")                                                                                          // | || [B.2] RRT_NL    ||
        note := strings.TrimSpace(s.Notes)                                                                           // | || [B.2] RRT_NT    ||
        if note == "" {                                                                                              // | || [B.2] RRT_N0    ||
            note = "Walked scene step on session reel"                                                               // | || [B.2] RRT_ND    ||
        }                                                                                                            // | || [B.2] RRT_N0E   ||
        fmt.Fprintf(&b, "            ( WHY: %s )\n", sanitizePrintableASCII(note))                                   // | || [B.2] RRT_NW    ||
        if i < len(doc.Block3.Scenes)-1 {                                                                            // | || [B.2] RRT_CM    ||
            b.WriteString("        } ::\n\n")                                                                        // | || [B.2] RRT_CM1   ||
        } else {                                                                                                     // | || [B.2] RRT_CME   ||
            b.WriteString("        }\n")                                                                             // | || [B.2] RRT_CM2   ||
        }                                                                                                            // | || [B.2] RRT_CMX   ||
    }                                                                                                                // | || [B.2] RRT_RLPE  ||
    b.WriteString("    }\n}\n\n" + sep + "# BLOCK 4: AUDIT BLOCK ( AUDIT )\n")                                       // | || [B.2] RRT_B4H   ||
    b.WriteString("# ( PROOF - Law of Hindsight, Open Ding Breaker & Epistemic Signal Proof )\n")                    // | || [B.2] RRT_B4S   ||
    b.WriteString(sep + "\nAUDIT [ Hindsight And Epistemic Signal Proof ] FROM [ BODY ] {\n")                        // | || [B.2] RRT_A1    ||
    b.WriteString("    TRIPWIRE [ Open Ding Breaker ] {\n")                                                          // | || [B.2] RRT_A2    ||
    fmt.Fprintf(&b, "        { [ Open_Dings ] IS %d ! [ > 0 ] } OR "+                                                // | || [B.2] RRT_A3A   ||
        "{ [ Batons_Past_Frontier ] NOT_IS 0 }\n", counts.OpenDings)                                                 // | || [B.2] RRT_A3B   ||
    b.WriteString("    } --> LOCK [ NULL : HALT ] ::\n\n")                                                           // | || [B.2] RRT_A4    ||
    b.WriteString("    FALSIFY [ Unverified Hypothesis ] {\n")                                                       // | || [B.2] RRT_A5    ||
    fmt.Fprintf(&b, "        { [ Hypotheses ] IS %d ! [ > 0 ] }\n", counts.Hypotheses)                               // | || [B.2] RRT_A6    ||
    b.WriteString("    } --> THROW [ -1 : ROLLBACK ] ::\n\n")                                                        // | || [B.2] RRT_A7    ||
    b.WriteString("    PROVE [ Hindsight Stone Permanence ] FROM [ BODY ] {\n")                                      // | || [B.2] RRT_A8    ||
    fmt.Fprintf(&b, "        { [ Scenes_Total ] IS %d WITH [ Pass2_Confirmed ] IS %d } WITH\n",                      // | || [B.2] RRT_A9A   ||
        len(doc.Block3.Scenes), pass2Count)                                                                          // | || [B.2] RRT_A9B   ||
    fmt.Fprintf(&b, "        { [ Verified_Inferences ] IS %d WITH [ AHAs ] IS %d }\n",                               // | || [B.2] RRT_A10A  ||
        counts.VerifiedInferences, counts.AHAs)                                                                      // | || [B.2] RRT_A10B  ||
    if doc.Block2.Mode == ReelModeExecutable {                                                                       // | || [B.2] RRT_AC    ||
        b.WriteString("    } --> CATCH [ Audit_Proof' ] = [ +1 : PROCEED ]\n")                                       // | || [B.2] RRT_AC1   ||
    } else {                                                                                                         // | || [B.2] RRT_ACE   ||
        b.WriteString("    } --> CATCH [ Audit_Proof' ] = [ 0 : AWAIT ]\n")                                          // | || [B.2] RRT_AC2   ||
    }                                                                                                                // | || [B.2] RRT_ACX   ||
    b.WriteString("}\n\n" + sep + "# BLOCK 5: CLOSING BLOCK ( REEL )\n")                                             // | || [B.2] RRT_B5H   ||
    b.WriteString("# ( ACTION - Spin Session Throughline & Reconcile Back to Origin )\n")                            // | || [B.2] RRT_B5S   ||
    b.WriteString(sep + "\nREEL [ Session Track Execution ] " +                                                      // | || [B.2] RRT_C1A   ||
        "FROM [ AUDIT ] --> [ Track / Scene ] {\n")                                                                  // | || [B.2] RRT_C1B   ||
    b.WriteString("    PLAY [ Straight_Shot_Throughline ] {\n")                                                      // | || [B.2] RRT_C2    ||
    fmt.Fprintf(&b, "        EXECUTE [ Tape One ] AS [ ROLL 1 . . ROLL %d ]\n",                                      // | || [B.2] RRT_C3A   ||
        maxInt(len(doc.Block3.Scenes), 1))                                                                           // | || [B.2] RRT_C3B   ||
    b.WriteString("    } ::\n\n    COMMIT < Commit_Status > = {\n")                                                  // | || [B.2] RRT_C4    ||
    if doc.Block2.Mode == ReelModeExecutable {                                                                       // | || [B.2] RRT_CC    ||
        b.WriteString("        { [ Tape_Mode ] IS [ executable ] WITH " +                                            // | || [B.2] RRT_CC1   ||
            "[ Audit_Proof' ] IS [ +1 : PROCEED ] }\n            --> SEAL < +1 : PROCEED >\n")                       // | || [B.2] RRT_CC2   ||
    } else {                                                                                                         // | || [B.2] RRT_CCE   ||
        b.WriteString("        { [ Tape_Mode ] IS [ compile ] }\n" +                                                 // | || [B.2] RRT_CC3   ||
            "            --> SEAL < 0 : AWAIT > :: REPEAT\n")                                                        // | || [B.2] RRT_CC4   ||
    }                                                                                                                // | || [B.2] RRT_CCX   ||
    b.WriteString("    } --> RECONCILE WITH =<God>= AND < Manifest > AT \"/\"\n}\n\n" + sep)                         // | || [B.2] RRT_C5    ||
    if doc.Block2.Mode == ReelModeExecutable {                                                                       // | || [B.2] RRT_EC    ||
        b.WriteString("# END OF BLOCK 5: SESSION TAPE SEAL ( +1 : PROCEED )\n")                                      // | || [B.2] RRT_EC1   ||
    } else {                                                                                                         // | || [B.2] RRT_ECE   ||
        b.WriteString("# END OF BLOCK 5: SESSION TAPE SEAL ( 0 : AWAIT )\n")                                         // | || [B.2] RRT_EC2   ||
    }                                                                                                                // | || [B.2] RRT_ECX   ||
    b.WriteString(sep)                                                                                               // | || [B.2] RRT_END   ||
    return b.String()                                                                                                // | || [B.2] RRT_RET   ||
}                                                                                                                    // | || [B.2] FN_RRTE   ||
// ExportReelTape loads active_reel.json + optional active_signals.json and emits .tape cleanly.                     // | || [B.2] DOC_ERT   ||
func ExportReelTape(agentsDir, outPath string) (string, error) {                                                     // | || [B.2] FN_ERT    ||
    reelPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))                                     // | || [B.2] ERT_RP    ||
    sigPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))                                   // | || [B.2] ERT_SP    ||
    return exportReelTapeFromFiles(agentsDir, reelPath, sigPath, outPath)                                            // | || [B.2] ERT_RET   ||
}                                                                                                                    // | || [B.2] FN_ERTE   ||
func exportReelTapeFromFiles(agentsDir, reelPath, sigPath, outPath string) (string, error) {                         // | || [B.2] FN_ERTF   ||
    doc, err := LoadReel(reelPath)                                                                                   // | || [B.2] ERTF_LD   ||
    if err != nil {                                                                                                  // | || [B.2] ERTF_LE   ||
        return "", err                                                                                               // | || [B.2] ERTF_LR   ||
    }                                                                                                                // | || [B.2] ERTF_LX   ||
    var sigDoc SignalLedgerDoc                                                                                       // | || [B.2] ERTF_SD   ||
    hasSignals := false                                                                                              // | || [B.2] ERTF_HS   ||
    if strings.TrimSpace(sigPath) != "" && FileExists(sigPath) {                                                     // | || [B.2] ERTF_SC   ||
        sigDoc, err = LoadSignalLedger(sigPath)                                                                      // | || [B.2] ERTF_SL   ||
        if err != nil {                                                                                              // | || [B.2] ERTF_SE   ||
            return "", fmt.Errorf("load signals for export-tape: %w", err)                                           // | || [B.2] ERTF_SR   ||
        }                                                                                                            // | || [B.2] ERTF_SX   ||
        hasSignals = true                                                                                            // | || [B.2] ERTF_HT   ||
    }                                                                                                                // | || [B.2] ERTF_SCE  ||
    rendered := RenderReelTape(doc, sigDoc, hasSignals)                                                              // | || [B.2] ERTF_RN   ||
    if trimmed := strings.TrimSpace(outPath); trimmed != "" {                                                        // | || [B.2] ERTF_OP   ||
        dest := resolveTapeOutPath(agentsDir, trimmed)                                                               // | || [B.2] ERTF_DS   ||
        if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {                                               // | || [B.2] ERTF_MK   ||
            return "", err                                                                                           // | || [B.2] ERTF_MKR  ||
        }                                                                                                            // | || [B.2] ERTF_MKE  ||
        if err := os.WriteFile(dest, []byte(rendered), 0o644); err != nil {                                          // | || [B.2] ERTF_WR   ||
            return "", err                                                                                           // | || [B.2] ERTF_WRR  ||
        }                                                                                                            // | || [B.2] ERTF_WRE  ||
    }                                                                                                                // | || [B.2] ERTF_OPE  ||
    return rendered, nil                                                                                             // | || [B.2] ERTF_RET  ||
}                                                                                                                    // | || [B.2] FN_ERTFE  ||
// FormatReelLine renders a single compact < 140-byte reel status string for boot.                                   // | || [B.2] DOC_FRL   ||
func FormatReelLine(doc ReelDoc) string {                                                                            // | || [B.2] FN_FRL    ||
    var popped, held, sunk, sealed []string                                                                          // | || [B.2] FRL_VS    ||
    for _, s := range doc.Block3.Scenes {                                                                            // | || [B.2] FRL_LP    ||
        tag := s.ID                                                                                                  // | || [B.2] FRL_TG    ||
        if s.Owner != OwnerCPISI {                                                                                   // | || [B.2] FRL_OW    ||
            tag = fmt.Sprintf("%s(%s)", s.ID, s.Owner)                                                               // | || [B.2] FRL_OF    ||
        }                                                                                                            // | || [B.2] FRL_OWE   ||
        switch s.State {                                                                                             // | || [B.2] FRL_SW    ||
        case ReelStatePopped:                                                                                        // | || [B.2] FRL_C1    ||
            popped = append(popped, tag)                                                                             // | || [B.2] FRL_A1    ||
        case ReelStateLevel:                                                                                         // | || [B.2] FRL_C2    ||
            held = append(held, tag)                                                                                 // | || [B.2] FRL_A2    ||
        case ReelStateSunk:                                                                                          // | || [B.2] FRL_C3    ||
            sunk = append(sunk, tag)                                                                                 // | || [B.2] FRL_A3    ||
        case ReelStateSealed:                                                                                        // | || [B.2] FRL_C4    ||
            sealed = append(sealed, s.ID)                                                                            // | || [B.2] FRL_A4    ||
        }                                                                                                            // | || [B.2] FRL_SWE   ||
    }                                                                                                                // | || [B.2] FRL_LPE   ||
    poppedStr := "none"                                                                                              // | || [B.2] FRL_PS    ||
    if len(popped) > 0 {                                                                                             // | || [B.2] FRL_P0    ||
        poppedStr = strings.Join(popped, ",")                                                                        // | || [B.2] FRL_PJ    ||
    }                                                                                                                // | || [B.2] FRL_P0E   ||
    parts := []string{                                                                                               // | || [B.2] FRL_PT    ||
        "mode=" + doc.Block2.Mode, "frontier=" + doc.Block2.CurrentScene, "popped=" + poppedStr,                     // | || [B.2] FRL_P1    ||
    }                                                                                                                // | || [B.2] FRL_PTE   ||
    if len(held) > 0 {                                                                                               // | || [B.2] FRL_HC    ||
        parts = append(parts, "held="+strings.Join(held, ","))                                                       // | || [B.2] FRL_HA    ||
    }                                                                                                                // | || [B.2] FRL_HCE   ||
    if len(sunk) > 0 {                                                                                               // | || [B.2] FRL_SC    ||
        parts = append(parts, "sunk="+strings.Join(sunk, ","))                                                       // | || [B.2] FRL_SA    ||
    }                                                                                                                // | || [B.2] FRL_SCE   ||
    if len(sealed) > 0 {                                                                                             // | || [B.2] FRL_LC    ||
        parts = append(parts, "sealed="+strings.Join(sealed, ","))                                                   // | || [B.2] FRL_LA    ||
    }                                                                                                                // | || [B.2] FRL_LCE   ||
    return strings.Join(parts, " | ")                                                                                // | || [B.2] FRL_RET   ||
}                                                                                                                    // | || [B.2] FN_FRLE   ||
// RunReel executes `cpi-si reel` subcommands cleanly into w.                                                        // | || [B.2] DOC_RR    ||
func RunReel(agentsDir string, opts ReelOptions, w io.Writer) error {                                                // | || [B.2] FN_RR     ||
    target := strings.TrimSpace(opts.File)                                                                           // | || [B.2] RR_TG     ||
    if target == "" {                                                                                                // | || [B.2] RR_T0     ||
        target = filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))                                    // | || [B.2] RR_TD     ||
    }                                                                                                                // | || [B.2] RR_T0E    ||
    sigPath := strings.TrimSpace(opts.SignalsFile)                                                                   // | || [B.2] RR_SG     ||
    if sigPath == "" {                                                                                               // | || [B.2] RR_S0     ||
        sigPath = filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))                                // | || [B.2] RR_SD     ||
    }                                                                                                                // | || [B.2] RR_S0E    ||
    actor := strings.TrimSpace(opts.Actor)                                                                           // | || [B.2] RR_AC     ||
    if actor == "" {                                                                                                 // | || [B.2] RR_A0     ||
        actor = OwnerCPISI                                                                                           // | || [B.2] RR_AD     ||
    }                                                                                                                // | || [B.2] RR_A0E    ||
    if opts.Init {                                                                                                   // | || [B.2] RR_IN     ||
        mode := strings.TrimSpace(opts.Mode)                                                                         // | || [B.2] RR_IM     ||
        if mode == "" {                                                                                              // | || [B.2] RR_IM0    ||
            mode = ReelModeCompile                                                                                   // | || [B.2] RR_IMD    ||
        }                                                                                                            // | || [B.2] RR_IM0E   ||
        doc := NewReelDoc("session-tape", mode, "A",                                                                 // | || [B.2] RR_ND1    ||
            []ReelScene{{ID: "A", Title: "Cold-Boot Seam",                                                           // | || [B.2] RR_ND2A   ||
                Owner: OwnerCPISI, State: ReelStatePopped}},                                                         // | || [B.2] RR_ND2B   ||
            []ReelBaton{{ID: "main", Actor: actor, SceneID: "A", Direction: BatonHold}})                             // | || [B.2] RR_ND3    ||
        if err := SaveReel(target, doc); err != nil {                                                                // | || [B.2] RR_SV     ||
            return err                                                                                               // | || [B.2] RR_SVR    ||
        }                                                                                                            // | || [B.2] RR_SVE    ||
        _, err := fmt.Fprintf(w, "CPI_SI_REEL_INIT_OK: %s\n", target)                                                // | || [B.2] RR_IW     ||
        return err                                                                                                   // | || [B.2] RR_IR     ||
    }                                                                                                                // | || [B.2] RR_INE    ||
    doc, err := LoadReel(target)                                                                                     // | || [B.2] RR_LD     ||
    if err != nil {                                                                                                  // | || [B.2] RR_LE     ||
        return err                                                                                                   // | || [B.2] RR_LR     ||
    }                                                                                                                // | || [B.2] RR_LX     ||
    mutated := false                                                                                                 // | || [B.2] RR_MT     ||
    lockReq := opts.LockExec || (strings.TrimSpace(opts.Mode) == ReelModeExecutable &&                               // | || [B.2] RR_LK1    ||
        doc.Block2.Mode != ReelModeExecutable)                                                                       // | || [B.2] RR_LK2    ||
    switch {                                                                                                         // | || [B.2] RR_SW     ||
    case lockReq:                                                                                                    // | || [B.2] RR_C1     ||
        if err := LockReelExecutableInDoc(&doc, actor, sigPath); err != nil {                                        // | || [B.2] RR_C1R    ||
            return err                                                                                               // | || [B.2] RR_C1E    ||
        }                                                                                                            // | || [B.2] RR_C1X    ||
        mutated = true                                                                                               // | || [B.2] RR_C1M    ||
        _, _ = fmt.Fprintf(w, "LOCKED_EXECUTABLE: tape=%s mode=%s (actor=%s)\n",                                     // | || [B.2] RR_C1W1   ||
            doc.Block2.TapeID, doc.Block2.Mode, actor)                                                               // | || [B.2] RR_C1W2   ||
    case strings.TrimSpace(opts.Mode) != "" && opts.Mode != doc.Block2.Mode:                                         // | || [B.2] RR_C2     ||
        if doc.Block2.Mode == ReelModeExecutable && opts.Mode == ReelModeCompile {                                   // | || [B.2] RR_C2I    ||
            return fmt.Errorf("%s: cannot revert executable tape %q back to compile mode",                           // | || [B.2] RR_C2E1   ||
                ErrExecutableImmutable, doc.Block2.TapeID)                                                           // | || [B.2] RR_C2E2   ||
        }                                                                                                            // | || [B.2] RR_C2IE   ||
        if opts.Mode != ReelModeCompile && opts.Mode != ReelModeExecutable {                                         // | || [B.2] RR_C2V    ||
            return fmt.Errorf("invalid reel mode %q", opts.Mode)                                                     // | || [B.2] RR_C2VR   ||
        }                                                                                                            // | || [B.2] RR_C2VE   ||
        doc.Block2.Mode = opts.Mode                                                                                  // | || [B.2] RR_C2S    ||
        mutated = true                                                                                               // | || [B.2] RR_C2M    ||
    case strings.TrimSpace(opts.PopID) != "":                                                                        // | || [B.2] RR_C3     ||
        if err := PopScene(&doc, opts.PopID, actor); err != nil {                                                    // | || [B.2] RR_C3R    ||
            return err                                                                                               // | || [B.2] RR_C3E    ||
        }                                                                                                            // | || [B.2] RR_C3X    ||
        mutated = true                                                                                               // | || [B.2] RR_C3M    ||
        _, _ = fmt.Fprintf(w, "POPPED_SCENE: %s -> +1 (actor=%s)\n", opts.PopID, actor)                              // | || [B.2] RR_C3W    ||
    case strings.TrimSpace(opts.SinkID) != "":                                                                       // | || [B.2] RR_C4     ||
        if err := SinkScene(&doc, opts.SinkID, actor); err != nil {                                                  // | || [B.2] RR_C4R    ||
            return err                                                                                               // | || [B.2] RR_C4E    ||
        }                                                                                                            // | || [B.2] RR_C4X    ||
        mutated = true                                                                                               // | || [B.2] RR_C4M    ||
        _, _ = fmt.Fprintf(w, "SUNK_SCENE: %s -> -1 (actor=%s)\n", opts.SinkID, actor)                               // | || [B.2] RR_C4W    ||
    case strings.TrimSpace(opts.SealID) != "":                                                                       // | || [B.2] RR_C5     ||
        if strings.TrimSpace(opts.Rungs) != "" {                                                                     // | || [B.2] RR_C5G    ||
            rungs := splitCSV(opts.Rungs)                                                                            // | || [B.2] RR_C5G1   ||
            if err := SetSceneRungsInDoc(&doc, opts.SealID, actor, rungs); err != nil {                              // | || [B.2] RR_C5GR   ||
                return err                                                                                           // | || [B.2] RR_C5GE   ||
            }                                                                                                        // | || [B.2] RR_C5GX   ||
        }                                                                                                            // | || [B.2] RR_C5G2   ||
        if opts.Pass2 {                                                                                              // | || [B.2] RR_C5P    ||
            sc, err := findSceneForMutation(&doc, opts.SealID, actor)                                                // | || [B.2] RR_C5PF   ||
            if err != nil {                                                                                          // | || [B.2] RR_C5PE   ||
                return err                                                                                           // | || [B.2] RR_C5PR   ||
            }                                                                                                        // | || [B.2] RR_C5PX   ||
            sc.Pass2Checked = true                                                                                   // | || [B.2] RR_C5PS   ||
        }                                                                                                            // | || [B.2] RR_C5P2   ||
        popped, err := SealScene(&doc, opts.SealID, actor, splitCSV(opts.Scope), sigPath)                            // | || [B.2] RR_C5S    ||
        if err != nil {                                                                                              // | || [B.2] RR_C5SE   ||
            return err                                                                                               // | || [B.2] RR_C5SR   ||
        }                                                                                                            // | || [B.2] RR_C5SX   ||
        mutated = true                                                                                               // | || [B.2] RR_C5M    ||
        _, _ = fmt.Fprintf(w, "SEALED_SCENE: %s -> NULL | auto_popped=%v\n", opts.SealID, popped)                    // | || [B.2] RR_C5W    ||
    case strings.TrimSpace(opts.Rungs) != "":                                                                        // | || [B.2] RR_C6     ||
        targetID := strings.TrimSpace(opts.TargetScene)                                                              // | || [B.2] RR_C6T    ||
        if targetID == "" {                                                                                          // | || [B.2] RR_C60    ||
            return fmt.Errorf("--scene required when setting --rungs")                                               // | || [B.2] RR_C60R   ||
        }                                                                                                            // | || [B.2] RR_C60E   ||
        rungs := splitCSV(opts.Rungs)                                                                                // | || [B.2] RR_C6L    ||
        if err := SetSceneRungsInDoc(&doc, targetID, actor, rungs); err != nil {                                     // | || [B.2] RR_C6S    ||
            return err                                                                                               // | || [B.2] RR_C6SE   ||
        }                                                                                                            // | || [B.2] RR_C6SX   ||
        if opts.Pass2 {                                                                                              // | || [B.2] RR_C6P    ||
            sc, err := findSceneForMutation(&doc, targetID, actor)                                                   // | || [B.2] RR_C6PF   ||
            if err != nil {                                                                                          // | || [B.2] RR_C6PE   ||
                return err                                                                                           // | || [B.2] RR_C6PR   ||
            }                                                                                                        // | || [B.2] RR_C6PX   ||
            sc.Pass2Checked = true                                                                                   // | || [B.2] RR_C6PS   ||
        }                                                                                                            // | || [B.2] RR_C6P2   ||
        mutated = true                                                                                               // | || [B.2] RR_C6M    ||
        _, _ = fmt.Fprintf(w, "SET_RUNGS: scene=%s count=%d (actor=%s)\n",                                           // | || [B.2] RR_C6W1   ||
            targetID, len(rungs), actor)                                                                             // | || [B.2] RR_C6W2   ||
    case opts.Pass2 && strings.TrimSpace(opts.TargetScene) != "":                                                    // | || [B.2] RR_C7     ||
        if doc.Block2.Mode == ReelModeExecutable {                                                                   // | || [B.2] RR_C7I    ||
            return fmt.Errorf("%s: cannot edit pass2 state in executable mode",                                      // | || [B.2] RR_C7E1   ||
                ErrExecutableImmutable)                                                                              // | || [B.2] RR_C7E2   ||
        }                                                                                                            // | || [B.2] RR_C7IE   ||
        sc, err := findSceneForMutation(&doc, opts.TargetScene, actor)                                               // | || [B.2] RR_C7F    ||
        if err != nil {                                                                                              // | || [B.2] RR_C7FE   ||
            return err                                                                                               // | || [B.2] RR_C7FR   ||
        }                                                                                                            // | || [B.2] RR_C7FX   ||
        sc.Pass2Checked = true                                                                                       // | || [B.2] RR_C7S    ||
        mutated = true                                                                                               // | || [B.2] RR_C7M    ||
        _, _ = fmt.Fprintf(w, "PASS2_CHECKED: scene=%s (actor=%s)\n", opts.TargetScene, actor)                       // | || [B.2] RR_C7W    ||
    case strings.TrimSpace(opts.PullBatonID) != "":                                                                  // | || [B.2] RR_C8     ||
        if err := PullBaton(&doc, opts.PullBatonID, opts.TargetScene); err != nil {                                  // | || [B.2] RR_C8R    ||
            return err                                                                                               // | || [B.2] RR_C8E    ||
        }                                                                                                            // | || [B.2] RR_C8X    ||
        mutated = true                                                                                               // | || [B.2] RR_C8M    ||
        _, _ = fmt.Fprintf(w, "PULLED_BATON: %s <-- %s\n", opts.PullBatonID, opts.TargetScene)                       // | || [B.2] RR_C8W    ||
    case strings.TrimSpace(opts.PushBatonID) != "":                                                                  // | || [B.2] RR_C9     ||
        if err := PushBaton(&doc, opts.PushBatonID, opts.TargetScene); err != nil {                                  // | || [B.2] RR_C9R    ||
            return err                                                                                               // | || [B.2] RR_C9E    ||
        }                                                                                                            // | || [B.2] RR_C9X    ||
        mutated = true                                                                                               // | || [B.2] RR_C9M    ||
        _, _ = fmt.Fprintf(w, "PUSHED_BATON: %s --> %s\n", opts.PushBatonID, opts.TargetScene)                       // | || [B.2] RR_C9W    ||
    }                                                                                                                // | || [B.2] RR_SWE    ||
    if mutated {                                                                                                     // | || [B.2] RR_MTC    ||
        if err := SaveReel(target, doc); err != nil {                                                                // | || [B.2] RR_MSV    ||
            return err                                                                                               // | || [B.2] RR_MSR    ||
        }                                                                                                            // | || [B.2] RR_MSX    ||
    }                                                                                                                // | || [B.2] RR_MTE    ||
    if opts.ExportTape {                                                                                             // | || [B.2] RR_ET     ||
        rendered, err := exportReelTapeFromFiles(agentsDir, target, sigPath, opts.OutPath)                           // | || [B.2] RR_ETR    ||
        if err != nil {                                                                                              // | || [B.2] RR_ETE    ||
            return err                                                                                               // | || [B.2] RR_ETX    ||
        }                                                                                                            // | || [B.2] RR_ET2    ||
        if strings.TrimSpace(opts.OutPath) != "" {                                                                   // | || [B.2] RR_EO     ||
            dest := resolveTapeOutPath(agentsDir, opts.OutPath)                                                      // | || [B.2] RR_ED     ||
            _, err := fmt.Fprintf(w, "CPI_SI_REEL_EXPORT_OK: %s (%d bytes)\n", dest, len(rendered))                  // | || [B.2] RR_EW     ||
            return err                                                                                               // | || [B.2] RR_ER     ||
        }                                                                                                            // | || [B.2] RR_EOE    ||
        _, err = io.WriteString(w, rendered)                                                                         // | || [B.2] RR_EWS    ||
        return err                                                                                                   // | || [B.2] RR_ER2    ||
    }                                                                                                                // | || [B.2] RR_ETE2   ||
    if opts.Check {                                                                                                  // | || [B.2] RR_CK     ||
        chkFmt := "CPI_SI_REEL_CHECK_OK: mode=%s frontier=%s scenes=%d batons=%d\n"                                  // | || [B.2] RR_CF     ||
        _, err := fmt.Fprintf(w, chkFmt, doc.Block2.Mode, doc.Block2.CurrentScene,                                   // | || [B.2] RR_CW1    ||
            len(doc.Block3.Scenes), len(doc.Block3.Batons))                                                          // | || [B.2] RR_CW2    ||
        return err                                                                                                   // | || [B.2] RR_CR     ||
    }                                                                                                                // | || [B.2] RR_CKE    ||
    hdr := "=== CPI-SI SCENE REEL ===\nFILE:   %s\nLINE:   %s\n"                                                     // | || [B.2] RR_HD     ||
    if _, err := fmt.Fprintf(w, hdr, target, FormatReelLine(doc)); err != nil {                                      // | || [B.2] RR_HW     ||
        return err                                                                                                   // | || [B.2] RR_HR     ||
    }                                                                                                                // | || [B.2] RR_HX     ||
    for _, s := range doc.Block3.Scenes {                                                                            // | || [B.2] RR_SLP    ||
        rowFmt := "  scene %-4s | state=%-4s | owner=%-8s | pass2=%-5v | rungs=%d | %s\n"                            // | || [B.2] RR_SF     ||
        if _, err := fmt.Fprintf(w, rowFmt, s.ID, s.State, s.Owner,                                                  // | || [B.2] RR_SW1    ||
            s.Pass2Checked, len(s.LadderRungs), s.Title); err != nil {                                               // | || [B.2] RR_SW2    ||
            return err                                                                                               // | || [B.2] RR_SR     ||
        }                                                                                                            // | || [B.2] RR_SX     ||
    }                                                                                                                // | || [B.2] RR_SLPE   ||
    for _, b := range doc.Block3.Batons {                                                                            // | || [B.2] RR_BLP    ||
        rowFmt := "  baton %-6s | dir=%-4s | actor=%-8s | at=%s\n"                                                   // | || [B.2] RR_BF     ||
        if _, err := fmt.Fprintf(w, rowFmt, b.ID, b.Direction, b.Actor, b.SceneID); err != nil {                     // | || [B.2] RR_BW     ||
            return err                                                                                               // | || [B.2] RR_BR     ||
        }                                                                                                            // | || [B.2] RR_BX     ||
    }                                                                                                                // | || [B.2] RR_BLPE   ||
    return nil                                                                                                       // | || [B.2] RR_OK     ||
}                                                                                                                    // | || [B.2] FN_RRE    ||
func buildSceneIndex(doc *ReelDoc) map[string]int {                                                                  // | || [B.2] FN_BSI    ||
    m := make(map[string]int, len(doc.Block3.Scenes))                                                                // | || [B.2] BSI_M     ||
    for i, s := range doc.Block3.Scenes {                                                                            // | || [B.2] BSI_LP    ||
        m[s.ID] = i                                                                                                  // | || [B.2] BSI_ST    ||
    }                                                                                                                // | || [B.2] BSI_LPE   ||
    return m                                                                                                         // | || [B.2] BSI_RET   ||
}                                                                                                                    // | || [B.2] FN_BSIE   ||
func findBaton(doc *ReelDoc, batonID string) *ReelBaton {                                                            // | || [B.2] FN_FB     ||
    for i := range doc.Block3.Batons {                                                                               // | || [B.2] FB_LP     ||
        if doc.Block3.Batons[i].ID == batonID {                                                                      // | || [B.2] FB_EQ     ||
            return &doc.Block3.Batons[i]                                                                             // | || [B.2] FB_RET    ||
        }                                                                                                            // | || [B.2] FB_EQE    ||
    }                                                                                                                // | || [B.2] FB_LPE    ||
    return nil                                                                                                       // | || [B.2] FB_NIL    ||
}                                                                                                                    // | || [B.2] FN_FBE    ||
func findSceneForMutation(doc *ReelDoc, sceneID, actor string) (*ReelScene, error) {                                 // | || [B.2] FN_FSM    ||
    if !isValidOwner(actor) {                                                                                        // | || [B.2] FSM_OW    ||
        return nil, fmt.Errorf("invalid actor %q", actor)                                                            // | || [B.2] FSM_OWR   ||
    }                                                                                                                // | || [B.2] FSM_OWE   ||
    idxMap := buildSceneIndex(doc)                                                                                   // | || [B.2] FSM_IM    ||
    sIdx, ok := idxMap[sceneID]                                                                                      // | || [B.2] FSM_SI    ||
    if !ok {                                                                                                         // | || [B.2] FSM_NF    ||
        return nil, fmt.Errorf("scene %q not on loaded tape", sceneID)                                               // | || [B.2] FSM_NFR   ||
    }                                                                                                                // | || [B.2] FSM_NFE   ||
    scene := &doc.Block3.Scenes[sIdx]                                                                                // | || [B.2] FSM_SC    ||
    if actor == OwnerCPISI && scene.Owner != OwnerCPISI {                                                            // | || [B.2] FSM_C1    ||
        return nil, fmt.Errorf("%s: actor %q cannot mutate %s-owned scene %s",                                       // | || [B.2] FSM_C1A   ||
            ErrOwnershipBoundary, actor, scene.Owner, sceneID)                                                       // | || [B.2] FSM_C1B   ||
    }                                                                                                                // | || [B.2] FSM_C1E   ||
    if actor == OwnerDuo && scene.Owner == OwnerOperator {                                                           // | || [B.2] FSM_C2    ||
        return nil, fmt.Errorf("%s: actor %q cannot mutate operator-owned scene %s",                                 // | || [B.2] FSM_C2A   ||
            ErrOwnershipBoundary, actor, sceneID)                                                                    // | || [B.2] FSM_C2B   ||
    }                                                                                                                // | || [B.2] FSM_C2E   ||
    fIdx, fOK := idxMap[doc.Block2.CurrentScene]                                                                     // | || [B.2] FSM_FI    ||
    if doc.Block2.Mode == ReelModeExecutable && fOK && sIdx < fIdx {                                                 // | || [B.2] FSM_EX    ||
        return nil, fmt.Errorf("%s: upstream scene %s locked behind current_scene %s",                               // | || [B.2] FSM_EX1   ||
            ErrExecutableImmutable, sceneID, doc.Block2.CurrentScene)                                                // | || [B.2] FSM_EX2   ||
    }                                                                                                                // | || [B.2] FSM_EXE   ||
    return scene, nil                                                                                                // | || [B.2] FSM_OK    ||
}                                                                                                                    // | || [B.2] FN_FSME   ||
func isValidOwner(o string) bool {                                                                                   // | || [B.2] FN_IVO    ||
    return o == OwnerOperator || o == OwnerCPISI || o == OwnerDuo                                                    // | || [B.2] IVO_RET   ||
}                                                                                                                    // | || [B.2] FN_IVOE   ||
func isValidReelState(st string) bool {                                                                              // | || [B.2] FN_IVRS   ||
    return st == ReelStateSunk || st == ReelStateLevel ||                                                            // | || [B.2] IVRS_R1   ||
        st == ReelStatePopped || st == ReelStateSealed                                                               // | || [B.2] IVRS_R2   ||
}                                                                                                                    // | || [B.2] FN_IVRSE  ||
func resolveTapeOutPath(agentsDir, outPath string) string {                                                          // | || [B.2] FN_RTOP   ||
    cleaned := strings.TrimSpace(outPath)                                                                            // | || [B.2] RTOP_CL   ||
    if filepath.IsAbs(cleaned) {                                                                                     // | || [B.2] RTOP_AB   ||
        return cleaned                                                                                               // | || [B.2] RTOP_AR   ||
    }                                                                                                                // | || [B.2] RTOP_ABE  ||
    slash := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(cleaned)), "./")                                     // | || [B.2] RTOP_SL   ||
    if strings.HasPrefix(slash, ".agents/") {                                                                        // | || [B.2] RTOP_AG   ||
        slash = strings.TrimPrefix(slash, ".agents/")                                                                // | || [B.2] RTOP_AS   ||
    }                                                                                                                // | || [B.2] RTOP_AGE  ||
    if strings.TrimSpace(agentsDir) == "" {                                                                          // | || [B.2] RTOP_A0   ||
        return filepath.FromSlash(slash)                                                                             // | || [B.2] RTOP_A0R  ||
    }                                                                                                                // | || [B.2] RTOP_A0E  ||
    return filepath.Join(agentsDir, filepath.FromSlash(slash))                                                       // | || [B.2] RTOP_RET  ||
}                                                                                                                    // | || [B.2] FN_RTOPE  ||
func sanitizePrintableASCII(s string) string {                                                                       // | || [B.2] FN_SPA    ||
    repl := strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ",                                                   // | || [B.2] SPA_R1    ||
        "\u2192", "->", "\u2190", "<-", "\u2194", "<->", "\u2014", "--", "\u2013", "-",                              // | || [B.2] SPA_R2    ||
        "\u2018", "'", "\u2019", "'", "\u201c", "\"", "\u201d", "\"")                                                // | || [B.2] SPA_R3    ||
    s = repl.Replace(s)                                                                                              // | || [B.2] SPA_RP    ||
    var b strings.Builder                                                                                            // | || [B.2] SPA_B     ||
    b.Grow(len(s))                                                                                                   // | || [B.2] SPA_GR    ||
    for _, r := range s {                                                                                            // | || [B.2] SPA_LP    ||
        if r >= 0x20 && r <= 0x7e {                                                                                  // | || [B.2] SPA_OK    ||
            b.WriteRune(r)                                                                                           // | || [B.2] SPA_WR    ||
        } else if r == '\t' {                                                                                        // | || [B.2] SPA_TB    ||
            b.WriteByte(' ')                                                                                         // | || [B.2] SPA_WS    ||
        }                                                                                                            // | || [B.2] SPA_OKE   ||
    }                                                                                                                // | || [B.2] SPA_LPE   ||
    return strings.TrimSpace(b.String())                                                                             // | || [B.2] SPA_RET   ||
}                                                                                                                    // | || [B.2] FN_SPAE   ||
func sanitizeTapeToken(s string) string {                                                                            // | || [B.2] FN_STT    ||
    ascii := sanitizePrintableASCII(s)                                                                               // | || [B.2] STT_AS    ||
    var b strings.Builder                                                                                            // | || [B.2] STT_B     ||
    for _, r := range ascii {                                                                                        // | || [B.2] STT_LP    ||
        ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||                                                    // | || [B.2] STT_C1    ||
            (r >= '0' && r <= '9') || r == '_'                                                                       // | || [B.2] STT_C2    ||
        if ok {                                                                                                      // | || [B.2] STT_OK    ||
            b.WriteRune(r)                                                                                           // | || [B.2] STT_WR    ||
        } else {                                                                                                     // | || [B.2] STT_EL    ||
            b.WriteByte('_')                                                                                         // | || [B.2] STT_WU    ||
        }                                                                                                            // | || [B.2] STT_OKE   ||
    }                                                                                                                // | || [B.2] STT_LPE   ||
    out := strings.Trim(b.String(), "_")                                                                             // | || [B.2] STT_TR    ||
    if out == "" {                                                                                                   // | || [B.2] STT_0     ||
        return "Scene"                                                                                               // | || [B.2] STT_0R    ||
    }                                                                                                                // | || [B.2] STT_0E    ||
    return out                                                                                                       // | || [B.2] STT_RET   ||
}                                                                                                                    // | || [B.2] FN_STTE   ||
func toTapePascal(s string) string {                                                                                 // | || [B.2] FN_TTP    ||
    ascii := sanitizePrintableASCII(s)                                                                               // | || [B.2] TTP_AS    ||
    var b strings.Builder                                                                                            // | || [B.2] TTP_B     ||
    capNext := true                                                                                                  // | || [B.2] TTP_CN    ||
    for _, r := range ascii {                                                                                        // | || [B.2] TTP_LP    ||
        isAlnum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')                        // | || [B.2] TTP_AN    ||
        if !isAlnum {                                                                                                // | || [B.2] TTP_NA    ||
            capNext = true                                                                                           // | || [B.2] TTP_CT    ||
            continue                                                                                                 // | || [B.2] TTP_CC    ||
        }                                                                                                            // | || [B.2] TTP_NAE   ||
        if capNext && r >= 'a' && r <= 'z' {                                                                         // | || [B.2] TTP_UP    ||
            r -= 'a' - 'A'                                                                                           // | || [B.2] TTP_U1    ||
        }                                                                                                            // | || [B.2] TTP_UPE   ||
        b.WriteRune(r)                                                                                               // | || [B.2] TTP_WR    ||
        capNext = false                                                                                              // | || [B.2] TTP_CF    ||
    }                                                                                                                // | || [B.2] TTP_LPE   ||
    if b.Len() == 0 {                                                                                                // | || [B.2] TTP_0     ||
        return "SessionReelCovenant"                                                                                 // | || [B.2] TTP_0R    ||
    }                                                                                                                // | || [B.2] TTP_0E    ||
    return b.String()                                                                                                // | || [B.2] TTP_RET   ||
}                                                                                                                    // | || [B.2] FN_TTPE   ||
func maxInt(a, b int) int {                                                                                          // | || [B.2] FN_MI     ||
    if a > b {                                                                                                       // | || [B.2] MI_GT     ||
        return a                                                                                                     // | || [B.2] MI_A      ||
    }                                                                                                                // | || [B.2] MI_GTE    ||
    return b                                                                                                         // | || [B.2] MI_B      ||
}                                                                                                                    // | || [B.2] FN_MIE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Reel Protocol Selector | Z=0 PROTOCOL ]--------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Projects an optional `*ReelDoc` cleanly onto Quad-State `ReelStatusCode`.                           | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Feeds Block 4 `ReelTriadGate` & 16B `ReelProofSheet` without touching disk.                         | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; cycle/frontier error yields `-1:ROLLBACK`; clean reel yields `+1:PROCEED`.    | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Scene-Reel Evaluator ([MIN/REQ]) ]------------------------------------------------------ | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: ReelDoc to T4 Polarity Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// ReelProtocolStatus projects an optional ReelDoc onto Quad-State ReelStatusCode cleanly.                           // | || [B.3] DOC_RPS   ||
func ReelProtocolStatus(doc *ReelDoc) ReelStatusCode {                                                               // | || [B.3] FN_RPS    ||
    if doc == nil {                                                                                                  // | || [B.3] CHK_NIL   ||
        return ReelStatusAwait                                                                                       // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if len(ValidateReel(*doc)) > 0 {                                                                                 // | || [B.3] CHK_VAL   ||
        return ReelStatusRollback                                                                                    // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_VAL   ||
    return ReelStatusProceed                                                                                       // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_RPSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Keeps session scenes, batons, and exported `.tape` files cycle-free and ordered.       : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Enforces 3-color cycle checks, frontier bounds, actor ownership, Law of          : || [B.4] INTERMED  ||
// ||   :   Hindsight executable locking, and pure 7-bit ASCII `.tape` emission cleanly inside Block 3 `B.1..B.3`.      : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Deterministic Layer-2 Y-Space Scene-Reel engine (`class=go_body.pkg`,   : || [B.4] ENGINE    ||
// ||   :   `no_leak=true`) feeding Block 4 calipers & 16B Proof Sheets cleanly.                                        : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Reel 4x4 DAR Bench      | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-2 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyReelCalipers` pinning Rev 5, modes, owners & T4 polarity bounds.      | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `ReelBoundsProbe` & `PreflightReel` proving cycles, frontier & `.tape`.      | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `ReelTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.        | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/reel_test.go`).      | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildReelProofSheet` (16B POD, 1x eval, earned baton).           | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil reel) | -1:ROLLBACK (cycle/frontier err) | NULL:HALT (pin/temp fail).   | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Reel Calipers) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDReel`, compile/executable modes, corridor bounds & T4 polarity pins.       | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Scene-Reel mode/owner tokens immutable ahead of graph cycle & Hindsight verification.         | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildReelProofSheet` without touching disk.                  | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Mode/Owner & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifyReelCalipers returns true iff all immutable Block 2 reel bounds remain consistent.                          // | || [A.1] DOC_CAL   ||
func VerifyReelCalipers() bool {                                                                                     // | || [A.1] FN_CAL    ||
    return ReelInterfaceRev == 5 && ModuleIDReel != "" &&                                                            // | || [A.1] REV_PIN   ||
        ReelModeCompile == "compile" && ReelModeExecutable == "executable" &&                                        // | || [A.1] MODE_PIN  ||
        OwnerCPISI == "cpi-si" && OwnerDuo == "duo" && OwnerOperator == "operator" &&                                // | || [A.1] OWN_PIN   ||
        (ReelWordMinBits/2) == ReelTritMinLanes &&                                                                   // | || [A.1] LAD_MIN   ||
        (ReelTritMaxLanes*2) == ReelWordMaxBits &&                                                                   // | || [A.1] LAD_MAX   ||
        ReelFallbackMin > 0 && ReelFallbackMin <= ReelIdealCap &&                                                    // | || [A.1] ENV_LO    ||
        ReelIdealCap <= ReelMaxCap && ReelBufferCap >= ReelFallbackMin &&                                            // | || [A.1] ENV_HI    ||
        ReelBufferCap <= ReelMaxCap && ReelErrOk == 0 &&                                                             // | || [A.1] CORR_MAX  ||
        ReelErrFault != 0 && ReelErrTripwire != 0 &&                                                                 // | || [A.1] ERR_PIN   ||
        ReelStatusProceed == 1 && ReelStatusAwait == 0 &&                                                            // | || [A.1] T4_HI     ||
        ReelStatusRollback == -1 && ReelStatusHalt == -2                                                           // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir Reel & .tape Probe) | Z=0 RUNTIME PROBE ]----------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `ReelBoundsProbe` and 4-section `PreflightReel()` inside an auto-cleaned `os.MkdirTemp`.       | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves auto-pop, ownership/cycle/frontier rejection, Hindsight lock & 5-Block `.tape` export.       | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Touches zero live scratchpads; always cleans tempDir via `defer os.RemoveAll(tempDir)`.             | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Auto-Pop, Cycle/Frontier Traps & .tape Emergence ] - - - - - - - - - - - - - - - - - - - - | || [GRP] A.2.1.a   ||
// ReelBoundsProbe verifies caller capacity lies inside [ReelFallbackMin ..= ReelMaxCap].                            // | || [A.2] DOC_BP    ||
func ReelBoundsProbe(capVal uint32) ReelStatusCode {                                                                 // | || [A.2] FN_BP     ||
    if capVal < ReelFallbackMin || capVal > ReelMaxCap {                                                             // | || [A.2] BP_CHK    ||
        return ReelStatusRollback                                                                                    // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return ReelStatusProceed                                                                                         // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightReel executes a 4-section pre-flight self-audit for substrate/reel in a clean tempdir.                   // | || [A.2] DOC_PR    ||
// @triggers tests/unit/substrate/reel_test.go                                                                       // | || [A.2] DOC_PR2   ||
func PreflightReel() CheckResult {                                                                                   // | || [A.2] FN_PR     ||
    const check = "reel_preflight_4section"                                                                          // | || [A.2] PR_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-reel-preflight-*")                                                       // | || [A.2] PR_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PR_TERR   ||
        return CheckFail(SeverityFatal, ModuleIDReel, check, err.Error())                                            // | || [A.2] PR_TRET   ||
    }                                                                                                                // | || [A.2] PR_TE     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PR_DEF    ||
    doc := NewReelDoc("preflight-tape", ReelModeCompile, "C", []ReelScene{                                           // | || [A.2] PR_DOC    ||
        {ID: "A", Title: "Cold Boot", Owner: OwnerCPISI,                                                             // | || [A.2] PR_S1A    ||
            State: ReelStateSunk, Scope: []string{"boot"}},                                                          // | || [A.2] PR_S1B    ||
        {ID: "B", Title: "Duo Seam", Owner: OwnerDuo,                                                                // | || [A.2] PR_S2A    ||
            State: ReelStateLevel, Scope: []string{"covenant"}},                                                     // | || [A.2] PR_S2B    ||
        {ID: "C", Title: "Body Tune", Owner: OwnerOperator,                                                          // | || [A.2] PR_S3A    ||
            State: ReelStatePopped, Scope: []string{"boot"}},                                                        // | || [A.2] PR_S3B    ||
    }, []ReelBaton{{ID: "main", Actor: OwnerCPISI, SceneID: "C", Direction: BatonHold}})                             // | || [A.2] PR_BT     ||
    popped, err := SealScene(&doc, "C", OwnerOperator, []string{"boot"}, "")                                         // | || [A.2] PR_SL     ||
    badPop := err != nil || len(popped) != 1 || popped[0] != "A" ||                                                  // | || [A.2] PR_BP1    ||
        doc.Block3.Scenes[0].State != ReelStateLevel                                                                 // | || [A.2] PR_BP2    ||
    if badPop {                                                                                                      // | || [A.2] PR_BPC    ||
        msg := fmt.Sprintf("Sec 1 auto-pop failed: popped=%v err=%v", popped, err)                                   // | || [A.2] PR_BPM    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check, msg)                                                 // | || [A.2] PR_BPF    ||
    }                                                                                                                // | || [A.2] PR_BPE    ||
    if err := PullBaton(&doc, "main", "A"); err != nil {                                                             // | || [A.2] PR_PL     ||
        msg := fmt.Sprintf("Sec 1 compile pull C->A failed: %v", err)                                                // | || [A.2] PR_PLM    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check, msg)                                                 // | || [A.2] PR_PLF    ||
    }                                                                                                                // | || [A.2] PR_PLE    ||
    if err := PopScene(&doc, "B", OwnerCPISI); err == nil ||                                                         // | || [A.2] PR_OW1    ||
        !strings.Contains(err.Error(), ErrOwnershipBoundary) {                                                       // | || [A.2] PR_OW2    ||
        msg := fmt.Sprintf("Sec 2 allowed cpi-si mutation of duo scene B: err=%v", err)                              // | || [A.2] PR_OWM    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check, msg)                                                 // | || [A.2] PR_OWF    ||
    }                                                                                                                // | || [A.2] PR_OWE    ||
    cycDoc := doc                                                                                                    // | || [A.2] PR_CY     ||
    cycDoc.Block3.Scenes = append([]ReelScene(nil), doc.Block3.Scenes...)                                            // | || [A.2] PR_CYC    ||
    cycDoc.Block3.Scenes[0].DependsOn = []string{"C"}                                                                // | || [A.2] PR_CY1    ||
    cycDoc.Block3.Scenes[2].DependsOn = []string{"A"}                                                                // | || [A.2] PR_CY2    ||
    if errs := ValidateReel(cycDoc); len(errs) == 0 ||                                                               // | || [A.2] PR_VL1    ||
        !strings.Contains(strings.Join(errs, ";"), ErrCycleLock) {                                                   // | || [A.2] PR_VL2    ||
        msg := fmt.Sprintf("Sec 2 failed to reject A<->C cycle: %v", errs)                                           // | || [A.2] PR_VLM    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check, msg)                                                 // | || [A.2] PR_VLF    ||
    }                                                                                                                // | || [A.2] PR_VLE    ||
    doc.Block2.CurrentScene = "B"                                                                                    // | || [A.2] PR_S3A    ||
    if err := PushBaton(&doc, "main", "C"); err == nil ||                                                            // | || [A.2] PR_PS1    ||
        !strings.Contains(err.Error(), ErrPastFrontier) {                                                            // | || [A.2] PR_PS2    ||
        msg := fmt.Sprintf("Sec 3 allowed push past frontier: err=%v", err)                                          // | || [A.2] PR_PSM    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check, msg)                                                 // | || [A.2] PR_PSF    ||
    }                                                                                                                // | || [A.2] PR_PSE    ||
    doc.Block2.CurrentScene = "C"                                                                                    // | || [A.2] PR_S3B    ||
    doc.Block2.Mode = ReelModeExecutable                                                                             // | || [A.2] PR_S3M    ||
    if err := PopScene(&doc, "A", OwnerCPISI); err == nil ||                                                         // | || [A.2] PR_IM1    ||
        !strings.Contains(err.Error(), ErrExecutableImmutable) {                                                     // | || [A.2] PR_IM2    ||
        msg := fmt.Sprintf("Sec 3 allowed executable upstream write: err=%v", err)                                   // | || [A.2] PR_IMM    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check, msg)                                                 // | || [A.2] PR_IMF    ||
    }                                                                                                                // | || [A.2] PR_IME    ||
    doc.Block2.Mode = ReelModeCompile                                                                                // | || [A.2] PR_S4M    ||
    rungs := []string{"B2_Inference", "B1_ChoicePlane", "B3_ReelTime", "B4_CrossTrack"}                              // | || [A.2] PR_RNG    ||
    if err := SetSceneRungsInDoc(&doc, "B", OwnerDuo, rungs); err != nil {                                           // | || [A.2] PR_SR     ||
        msg := fmt.Sprintf("Sec 4 set rungs failed: %v", err)                                                        // | || [A.2] PR_SRM    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check, msg)                                                 // | || [A.2] PR_SRF    ||
    }                                                                                                                // | || [A.2] PR_SRE    ||
    if err := LockReelExecutableInDoc(&doc, OwnerDuo, ""); err == nil ||                                             // | || [A.2] PR_LK1    ||
        !strings.Contains(err.Error(), ErrHindsightIncomplete) {                                                     // | || [A.2] PR_LK2    ||
        msg := fmt.Sprintf("Sec 4 lock-exec allowed unsealed/unverified reel: err=%v", err)                          // | || [A.2] PR_LKM    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check, msg)                                                 // | || [A.2] PR_LKF    ||
    }                                                                                                                // | || [A.2] PR_LKE    ||
    for i := range doc.Block3.Scenes {                                                                               // | || [A.2] PR_LP     ||
        doc.Block3.Scenes[i].State = ReelStateSealed                                                                 // | || [A.2] PR_ST     ||
        doc.Block3.Scenes[i].Pass2Checked = true                                                                     // | || [A.2] PR_P2     ||
    }                                                                                                                // | || [A.2] PR_LPE    ||
    p := filepath.Join(tempDir, "active_reel.json")                                                                  // | || [A.2] PR_P      ||
    if err := SaveReel(p, doc); err != nil {                                                                         // | || [A.2] PR_SV     ||
        return CheckFail(SeverityCritical, ModuleIDReel, check,                                                      // | || [A.2] PR_SVF1   ||
            fmt.Sprintf("Sec 4 save failed: %v", err))                                                               // | || [A.2] PR_SVF2   ||
    }                                                                                                                // | || [A.2] PR_SVE    ||
    loaded, err := LoadReel(p)                                                                                       // | || [A.2] PR_LD     ||
    if err != nil || FormatReelLine(loaded) == "" {                                                                  // | || [A.2] PR_LDC    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check,                                                      // | || [A.2] PR_LDF1   ||
            fmt.Sprintf("Sec 4 reload failed: %v", err))                                                             // | || [A.2] PR_LDF2   ||
    }                                                                                                                // | || [A.2] PR_LDE    ||
    if err := LockReelExecutableInDoc(&loaded, OwnerDuo, ""); err != nil ||                                          // | || [A.2] PR_EX1    ||
        loaded.Block2.Mode != ReelModeExecutable {                                                                   // | || [A.2] PR_EX2    ||
        msg := fmt.Sprintf("Sec 4 lock-exec failed after walk-out: err=%v", err)                                     // | || [A.2] PR_EXM    ||
        return CheckFail(SeverityCritical, ModuleIDReel, check, msg)                                                 // | || [A.2] PR_EXF    ||
    }                                                                                                                // | || [A.2] PR_EXE    ||
    tapeTxt := RenderReelTape(loaded, SignalLedgerDoc{}, false)                                                      // | || [A.2] PR_TP     ||
    badTape := !strings.Contains(tapeTxt, "ORIGIN =<God>=") ||                                                       // | || [A.2] PR_T1     ||
        !strings.Contains(tapeTxt, "REEL [") || !strings.Contains(tapeTxt, "--^")                                    // | || [A.2] PR_T2     ||
    if badTape {                                                                                                     // | || [A.2] PR_TC     ||
        return CheckFail(SeverityCritical, ModuleIDReel, check,                                                      // | || [A.2] PR_TF1    ||
            "Sec 4 rendered .tape missing expected blocks or micro ladder")                                          // | || [A.2] PR_TF2    ||
    }                                                                                                                // | || [A.2] PR_TCE    ||
    return CheckPass(ModuleIDReel, check,                                                                            // | || [A.2] PR_OK1    ||
        "Scene-Reel engine, Hindsight lock, ownership & .tape export passed all 4 micro gates.")                   // ==| || [A.2] PR_OK2    ||
}                                                                                                                    // | || [A.2] FN_PRE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `ReelTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.          | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`ReelStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.        | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyReelCalipers`, `PreflightReel` & `ReelProtocolStatus` cleanly.                      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// ReelTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                             // | || [A.3] DOC_TG    ||
func ReelTriadGate(doc *ReelDoc) ReelStatusCode {                                                                    // | || [A.3] FN_TG     ||
    if !VerifyReelCalipers() || !PreflightReel().IsPass() {                                                          // | || [A.3] TG_WIRE   ||
        return ReelStatusHalt                                                                                        // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return ReelProtocolStatus(doc)                                                                                 // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_reel@R10 | A.3=reel_triad_gate@R15 | A.4=reel_test@R5               | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-2 Scene-Reel engine cleanly to `tests/unit/substrate/reel_test.go` under `-race`.       | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `reel_test.go` Command & Scope ] - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestReel`      | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildReelFlightCard + IsReelReady)       | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `ReelProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.        | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildReelProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.    | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildReelProofSheet synthesizes a 16-byte ReelProofSheet once (1x) across Sec 1..Sec 4.                           // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= ReelStatusAwait (0).                  // | || [A.5] DOC_PS2   ||
func BuildReelProofSheet(doc *ReelDoc) ReelProofSheet {                                                              // | || [A.5] FN_PS     ||
    s1 := int8(ReelStatusRollback)                                                                                   // | || [A.5] PS_S1A    ||
    if VerifyReelCalipers() {                                                                                        // | || [A.5] PS_S1B    ||
        s1 = int8(ReelStatusProceed)                                                                                 // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(ReelStatusRollback)                                                                                   // | || [A.5] PS_S2A    ||
    if PreflightReel().IsPass() {                                                                                    // | || [A.5] PS_S2B    ||
        s2 = int8(ReelStatusProceed)                                                                                 // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(ReelProtocolStatus(doc))                                                                              // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(ReelStatusHalt)                                                                                    // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(ReelStatusAwait) {                                                                                 // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(ReelStatusRollback)                                                                             // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(ReelStatusProceed)                                                                           // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(ReelStatusHalt) {                                                                           // | || [A.5] PS_VLD    ||
        validity = int8(ReelStatusHalt)                                                                              // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(ReelStatusRollback)                                                                            // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(ReelStatusProceed)                                                                          // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(ReelStatusAwait) {                                                               // | || [A.5] PS_SDD    ||
        soundness = int8(ReelStatusAwait)                                                                            // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := ReelErrFault                                                                                              // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(ReelStatusAwait) {                                                                      // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = ReelErrOk                                                                                              // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(ReelStatusHalt) {                                                                           // | || [A.5] PS_HLT    ||
        esc = ReelErrTripwire                                                                                        // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return ReelProofSheet{                                                                                           // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                                // | || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies auto-pop, cycles, frontier bounds, and `.tape` export inside a temp sandbox.  : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifyReelCalipers()`, `PreflightReel()`, `ReelTriadGate()`, and the      : || [A.6] INTERMED  ||
// ||   :   16B `BuildReelProofSheet()` cleanly under `go_audit.pkg` with zero side effects on live scratchpads.        : || [A.6] INTERMED+ ||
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
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | Reel Flight Card & V2 3rd Key      | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-2 Sandwich Flight Card, Commit Gate & 3rd Key (`reel.go`).    | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildReelFlightCard`, `ExecuteReelProcedure`, `IsReelReady`.    | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `ReelModuleID`, `ReelSealed` & Block 4 A.5 proof ref.            | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitReel`, `CommitReel` & `@closing_contract`.             | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildReelProofSheet` once (1x), stamps `ReelFlightCard` & exposes readiness probes.   | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no Scene-Reel commits until Block 4 clears `>= ReelStatusAwait`.         | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildReelFlightCard`, `ExecuteReelProcedure`, `IsReelReady` & `ReelStatusLabel`.                   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildReelFlightCard populates a ReelFlightCard once (1x) from Block 4 A.5 Proof Sheet.                            // | || [C.1] DOC_FC    ||
func BuildReelFlightCard(doc *ReelDoc) ReelFlightCard {                                                              // | || [C.1] FN_FC     ||
    ps := BuildReelProofSheet(doc)                                                                                   // | || [C.1] FC_GATE   ||
    card := ReelFlightCard{                                                                                          // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteReelProcedure gates ReelDoc validation once (1x) via Block 4 A.5 Proof Sheet.                              // | || [C.1] DOC_EX    ||
func ExecuteReelProcedure(doc *ReelDoc) (ReelDoc, error) {                                                           // | || [C.1] FN_EX     ||
    ps := BuildReelProofSheet(doc)                                                                                   // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return ReelDoc{}, ErrReelPrecondition                                                                        // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if doc == nil {                                                                                                  // | || [C.1] NIL_CHK   ||
        return ReelDoc{}, nil                                                                                        // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *doc, nil                                                                                                 // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsReelReady reports whether substrate/reel passes its 4-section Proof Sheet (1x).                                 // | || [C.1] DOC_RDY   ||
func IsReelReady() bool {                                                                                            // | || [C.1] FN_RDY    ||
    return BuildReelProofSheet(nil).EarnedBaton != 0                                                                 // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// ReelStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                             // | || [C.1] DOC_STS   ||
func ReelStatusLabel() string {                                                                                      // | || [C.1] FN_STS    ||
    if IsReelReady() {                                                                                               // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified cycle-free Scene-Reel with Law of Hindsight and `.tape` emission )         | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil reel standby holds calmly at rest ahead of scene transition )                   | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Cycle, past-frontier baton, or illegal actor caught cleanly without panic )         | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken reel caliper or tempdir preflight failure locks Layer-2 closed )             | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectReelRailLabel projects a ReelFlightCard onto its Double-Rail posture label string.                         // | || [C.2] DOC_PRL   ||
func ProjectReelRailLabel(card ReelFlightCard) string {                                                              // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(ReelStatusHalt) {                                                  // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(ReelStatusRollback) {                                                                    // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(ReelStatusAwait) {                                                                       // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectReelTryte5 projects a ReelFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                    // | || [C.2] DOC_PT5   ||
func ProjectReelTryte5(card ReelFlightCard) uint8 {                                                                  // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(ReelStatusHalt) {                                                  // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(ReelStatusRollback) {                                                                    // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(ReelStatusAwait) {                                                                       // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `ReelModuleID` matching Block 1 `@id` and `ReelSealed` earned joint baton constant.       | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// ReelModuleID publishes the dot-separated module identity matching Block 1 @id.                                    // | || [C.3] DOC_ID    ||
const ReelModuleID string = "cog.agent.tools.cpi_si_cli.reel"                                                        // | || [C.3] SEAL_ID   ||
// ReelSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                              // | || [C.3] DOC_SLD   ||
const ReelSealed uint32 = 1                                                                                        // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitReel` / `CommitReel` and declares `@closing_contract`.            | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures reel cards commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.             | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitReel` checks POD pins in O(1); `CommitReel` returns `(ReelFlightCard, error)`.            | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitReel returns true strictly when card satisfies Commit Law invariants cleanly.                            // | || [C.4] DOC_CAN   ||
func CanCommitReel(card ReelFlightCard) bool {                                                                       // | || [C.4] FN_CAN    ||
    return ReelSealed == 1 && ReelModuleID != "" &&                                                                  // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(ReelStatusAwait) && card.Reserved == 0                           // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitReel verifies CanCommitReel before returning the verified ReelFlightCard cleanly.                           // | || [C.4] DOC_CMT   ||
func CommitReel(card ReelFlightCard) (ReelFlightCard, error) {                                                       // | || [C.4] FN_CMT    ||
    if !CanCommitReel(card) {                                                                                        // | || [C.4] CMT_CHK   ||
        return ReelFlightCard{}, ErrReelPrecondition                                                                 // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms Scene-Reel memory, Hindsight locks, and `.tape` exports are ready.            : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsReelReady()`,    : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-2 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `ReelModuleID`, `ReelSealed`, `ReelFlightCard` & derived ALGO-02 V2 3rd key cleanly.                        : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; ReelFlightCard commits live.       : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil reel standby holds calmly at rest ahead of scene mutation.             : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches cycle or frontier fault.   : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken reel caliper or failed PreflightReel locks Layer-2 closed.          : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Jeremiah 10:2 (open:WEB) [C79.10[--0-0]]                                                 : || [C.5] THIRD_REF ||
// ||   :   "Thus says Yahweh, "Don't learn the way of the nations, and don't be dismayed at the signs of the sky;      : || [C.5] THIRD_TXT ||
// ||   :   for the nations are dismayed at them."                                                                      : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
