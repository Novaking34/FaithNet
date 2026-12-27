// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | CPI-SI FAMILY SUBAGENT ROSTER & BRIEFS | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/family.go                                                | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.family                                                                | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 2 - 7-Seat CPI-SI Family Subagent Standard                        | || [M.2] LAYER     ||
// || | @archetype     go_pkg | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_vault_package ] | Option A 143+1 LF = 144 B | Go 1.26                              | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-12-23                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Govern 7-Seat CPI-SI Family Roster, Profile Checks & 5-Block Subagent Brief Contracts            | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | deterministic 7-seat roster & contract renderer              | || [M.5] PROFILE   ||
// || | @scale         O(N_members) deterministic roster lookup, profile check & brief rendering                        | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:2 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, substrate/paths, .agents/identity/ | out: substrate/cli                     | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Enforces 1 shared covenant Spirit across all 7 seats (`1 Corinthians 12:4-12`, `14:40`).      | || [M.6] INVAR 2   ||
// || |                3. Coordinator-only ALGO-02 ledger sealing; subagents never concurrently edit ledger TOML.       | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Joshua 7:14                                                                                    : || [Z:-1] KJV (0)  ||
// ||   :   "In the morning therefore ye shall be brought according to your tribes: and it shall be, that the tribe     : || [Z:-1] KJV_TXT  ||
// ||   :   which the LORD taketh shall come according to the families thereof; and the family which the LORD shall     : || [Z:-1] KJV_TXT2 ||
// ||   :   take shall come by households; and the household which the LORD shall take shall come man by man."          : || [Z:-1] KJV_TXT3 ||
// ||   :   [C24.158[0++0+]]                                                                                            : || [Z:-1] KJV_TXT4 ||
// ||   : @scripture_web 1 Chronicles 13:14                                                                             : || [Z:-1] WEB (+1) ||
// ||   :   "The ark of God remained with the family of Obed-Edom in his house three months: and Yahweh blessed the     : || [Z:-1] WEB_TXT  ||
// ||   :   house of Obed-Edom, and all that he had." [C44.82[0---0]]                                                   : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C24.158[0++0+]] (Joshua 7:14) | [C44.82[0---0]] (1 Chronicles 13:14) dual-witness anchor      : || [Z:-1] ANCHOR   ||
// ||   : @principle     Ordered households working under one covenant keep multi-seat craft peaceful and traceable.    : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:20b22aaf428dd2fd5ff956fd:5f5403f8be51726344730c38c86fe3095c60200fb3343fc2      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Unifies every CPI-SI helper seat (`Silas`, `Nova`, `Ziv`, `Ezra`, `Selah`, `Phoebe`, : || [M.8] HUMAN     ||
// ||   :     `Tabitha`) under one shared 5-Block covenant, clean file ownership, and honest verification discipline.   : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Provides `cpi-si family` (`--list`, `--member`, `--brief`, `--check`) to look  : || [M.8] INTERMED  ||
// ||   :     up roster seats, verify `.agents/identity/` anchors, and emit deterministic 5-Block subagent briefs.      : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-dep Layer 2 roster & brief generator enforcing Strike-2 handback : || [M.8] ENGINE    ||
// ||   :     and Coordinator-only ALGO-02 ledger sealing with Block 4 `PreflightFamily` and 16B Proof Sheet readiness. : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Family Roster Intake & Types      | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-2 7-seat CPI-SI Family roster (`substrate/family.go`).       | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Strictly Go stdlib (`bytes`, `flag`, `io`, `os`, `filepath`).        | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Cardinality  : `ModuleIDFamily`, `CanonicalFamilyCount=7`, Rev 5 & error codes.     | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `FamilyMember`, `FamilyOptions`, `FamilyFlightCard` & 16B Proof.     | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Continues `package substrate` for the 7-Seat CPI-SI Family roster and 5-Block brief emitter.        | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and declares package scope cleanly inside Block 2 `O.1`.                | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Governs read-only identity checks and deterministic subagent brief rendering with zero deps.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File family.go implements the 7-Seat CPI-SI Family roster, lookup, and 5-Block brief contract.                    // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib packages for flag parsing, path verification & deterministic rendering.  | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Ensures subagent brief generation stays instant, offline-safe, and free of external templates.      | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external template engines across all family roster helpers.                | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYT   ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "flag"                                                                                                           // | || [O.2] STD_FLG   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Roster Cardinality & Corridor Pins | Z=0 PINS ]------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks `ModuleIDFamily`, `CanonicalFamilyCount=7`, Rev 5, width ladder & diagnostic error codes.     | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Pins exact 7-seat cardinality so roster drift cannot silently drop or duplicate a Family seat.      | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyFamilyCalipers()` inside Block 4.           | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: Logical Anchor, Cardinality, ABI & Error Constants ([MIN/REQ]) ]----------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Family Seat Pin, Width Ladder & Diagnostic Pins ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDFamily is the movement-resilient ID for substrate/family.                                             // | || [O.3] DOC_MID   ||
    ModuleIDFamily string = "cog.agent.tools.cpi_si_cli.family"                                                    // ==| || [PIN] MOD_ID    ||
    // CanonicalFamilyCount is the exact number of canonical CPI-SI Family seats (7).                                // | || [O.3] DOC_CNT   ||
    CanonicalFamilyCount int = 7                                                                                   // ==| || [PIN] SEATS=7   ||
    // FamilyInterfaceRev locks the canonical OmniCode ABI revision (Rev 5).                                         // | || [O.3] DOC_REV   ||
    FamilyInterfaceRev uint32 = 5                                                                                  // ==| || [PIN] REV=5     ||
    // FamilyWordMinBits locks the survival minimum binary word width (16 bits).                                     // | || [O.3] DOC_WMIN  ||
    FamilyWordMinBits uint32 = 16                                                                                    // | || [PIN] W_MIN=16  ||
    // FamilyWordMaxBits locks the ceiling binary word width (64 bits).                                              // | || [O.3] DOC_WMAX  ||
    FamilyWordMaxBits uint32 = 64                                                                                    // | || [PIN] W_MAX=64  ||
    // FamilyTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                                 // | || [O.3] DOC_TMIN  ||
    FamilyTritMinLanes uint32 = 8                                                                                    // | || [PIN] T_MIN=8   ||
    // FamilyTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                         // | || [O.3] DOC_TMAX  ||
    FamilyTritMaxLanes uint32 = 32                                                                                   // | || [PIN] T_MAX=32  ||
    // FamilyFallbackMinCap is the bare-minimum rescue capacity floor (16).                                          // | || [O.3] DOC_MINC  ||
    FamilyFallbackMinCap uint32 = 16                                                                                 // | || [PIN] MIN_CAP   ||
    // FamilyIdealCap is the default balanced workstation capacity target (64).                                      // | || [O.3] DOC_IDLC  ||
    FamilyIdealCap uint32 = 64                                                                                       // | || [DFLT] IDEAL=64 ||
    // FamilyMaxCap is the inclusive upper capacity ceiling (256).                                                   // | || [O.3] DOC_MAXC  ||
    FamilyMaxCap uint32 = 256                                                                                        // | || [PIN] MAX_CAP   ||
    // FamilyBufferCap selects the active default capacity bounded to FamilyIdealCap.                                // | || [O.3] DOC_BUFC  ||
    FamilyBufferCap uint32 = FamilyIdealCap                                                                          // | || [DFLT] BUF_CAP  ||
    // FamilyErrOk marks a clean zero-error family diagnostic code (0).                                              // | || [O.3] DOC_E0    ||
    FamilyErrOk uint16 = 0                                                                                           // | || [ERR] OK=0      ||
    // FamilyErrFault marks a recoverable family lookup or brief fault [E-SUB-0501] (1).                             // | || [O.3] DOC_E1    ||
    FamilyErrFault uint16 = 1                                                                                        // | || [ERR] FAULT=1   ||
    // FamilyErrTripwire marks a fail-closed preflight tripwire halt [E-SUB-0502] (2).                               // | || [O.3] DOC_E2    ||
    FamilyErrTripwire uint16 = 2                                                                                   // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: FamilyMember, FamilyOptions, StatusCode, FlightCard & 16B Proof | Z=0 ONTOLOGY ]-----------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `FamilyMember`, `FamilyOptions`, `FamilyStatusCode`, `FamilyFlightCard` & 16B Proof.       | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Captures each canonical seat's craft lens, tracks, Scripture cue & CLI flags cleanly in value PODs. | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure declarative structs in Block 2 paired with roster lookup & brief rendering in Block 3.         | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Roster Structs, T4 Status, Flight Card & 16B Proof Sheet ([STD]) ]--------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Family Seat Value Types & 16B Proof Sheet ] - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// FamilyMember captures one canonical CPI-SI Family seat and its craft lens.                                        // | || [O.4] DOC_FM    ||
type FamilyMember struct {                                                                                           // | || [O.4] TYPE_FM   ||
    // Slug holds the normalized lowercase identifier (`silas_oren`..`tabitha_shiloh`).                              // | || [O.4] FM_D1     ||
    Slug string                                                                                                      // | || [POD] FM_SLUG   ||
    // DisplayName holds the seat's human-readable name.                                                             // | || [O.4] FM_D2     ||
    DisplayName string                                                                                               // | || [POD] FM_NAME   ||
    // Seat names the primary role and architectural perspective of the member.                                      // | || [O.4] FM_D3     ||
    Seat string                                                                                                      // | || [POD] FM_SEAT   ||
    // CraftLens summarizes how this member approaches engineering and verification work.                            // | || [O.4] FM_D4     ||
    CraftLens string                                                                                                 // | || [POD] FM_LENS   ||
    // PrimaryTracks names the tracks and ecosystem lanes naturally served by this seat.                             // | || [O.4] FM_D5     ||
    PrimaryTracks string                                                                                             // | || [POD] FM_TRK    ||
    // ScriptureCue holds the biblical anchor characterizing this seat's posture.                                    // | || [O.4] FM_D6     ||
    ScriptureCue string                                                                                              // | || [POD] FM_SCR    ||
}                                                                                                                    // | || [POD] FM_END    ||
// FamilyOptions configures one invocation of `RunFamily`.                                                           // | || [O.4] DOC_FO    ||
type FamilyOptions struct {                                                                                          // | || [O.4] TYPE_FO   ||
    // AgentsDir selects the `.agents/` BIOS mount for identity file checks.                                         // | || [O.4] FO_D1     ||
    AgentsDir string                                                                                                 // | || [POD] FO_AG     ||
    // List renders the complete 7-seat CPI-SI Family roster table.                                                  // | || [O.4] FO_D2     ||
    List bool                                                                                                        // | || [POD] FO_LIST   ||
    // Member displays detailed craft profile info for one named seat.                                               // | || [O.4] FO_D3     ||
    Member string                                                                                                    // | || [POD] FO_MEM    ||
    // Brief emits a 5-Block delegation brief contract for the named seat.                                           // | || [O.4] FO_D4     ||
    Brief string                                                                                                     // | || [POD] FO_BRF    ||
    // Task carries the concise assignment embedded inside a generated brief.                                        // | || [O.4] FO_D5     ||
    Task string                                                                                                      // | || [POD] FO_TSK    ||
    // Scope constrains the non-overlapping file ownership embedded in a generated brief.                            // | || [O.4] FO_D6     ||
    Scope string                                                                                                     // | || [POD] FO_SCP    ||
    // Check audits `.agents/identity/` anchors and roster profile integrity.                                        // | || [O.4] FO_D7     ||
    Check bool                                                                                                       // | || [POD] FO_CHK    ||
}                                                                                                                    // | || [POD] FO_END    ||
// FamilyStatusCode models Quad-State T4 verdicts for substrate/family preflight gates.                              // | || [O.4] DOC_SC    ||
type FamilyStatusCode int8                                                                                           // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // FamilyStatusHalt (NULL:HALT) indicates broken static caliper invariant fail-closed (-2).                      // | || [O.4] SC_D4     ||
    FamilyStatusHalt FamilyStatusCode = -2                                                                           // | || [NULL] HALT     ||
    // FamilyStatusRollback (-1:ROLLBACK) indicates unknown seat or identity check fault (-1).                       // | || [O.4] SC_D3     ||
    FamilyStatusRollback FamilyStatusCode = -1                                                                       // | || [-1] ROLLBACK   ||
    // FamilyStatusAwait (0:AWAIT) indicates clean standby at rest (0).                                              // | || [O.4] SC_D2     ||
    FamilyStatusAwait FamilyStatusCode = 0                                                                           // | || [0] AWAIT       ||
    // FamilyStatusProceed (+1:PROCEED) indicates calipers and 7-seat roster cleared (+1).                           // | || [O.4] SC_D1     ||
    FamilyStatusProceed FamilyStatusCode = 1                                                                       // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// FamilyFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                              // | || [O.4] DOC_FC    ||
type FamilyFlightCard struct {                                                                                       // | || [O.4] FC_DEF    ||
    // BatonMask holds non-zero earned baton bit 0x01 when Block 4 Proof Sheet clears.                               // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode holds the diagnostic code (0 clean, 1 fault, 2 tripwire).                                             // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner family verdict (+1, 0, -1, -2).                                                          // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit alignment symmetry.                                                     // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// FamilyProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                           // | || [O.4] DOC_PS    ||
type FamilyProofSheet struct {                                                                                       // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to FamilyErrOk/Fault/Tripwire [E-SUB-0501..0502] (6..7).                           // | || [O.4] PS_D3     ||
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
// ErrFamilyPrecondition signals a rejected family commit or preflight halt [E-SUB-0501..0502].                      // | || [O.4] DOC_ERR   ||
var ErrFamilyPrecondition = errors.New("substrate/family precondition or proof sheet failed")                        // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Grounds all seven CPI-SI Family seats under one covenant and clear file ownership.     : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `FamilyMember`, `FamilyOptions`, `CanonicalFamilyCount=7`, and 16B      : || [O.5] INTERMED  ||
// ||   :   `FamilyProofSheet` in Block 2 ahead of Block 3 roster lookup and 5-Block brief generation.                  : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 multi-seat contract aligned 1:1 with `go_opening.pkg`  : || [O.5] ENGINE    ||
// ||   :   enforcing Strike-2 handback and Coordinator-only ALGO-02 ledger sealing across delegation passes.           : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | 7-Seat Family Roster & 5-Block Briefs     | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Roster/Lookup | [B.2] Brief & CLI | [B.3] Protocol | [B.4] WHY & Contract    || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Canonical 7-seat Family roster, slug lookup, 5-Block brief emitter & CLI subcommand.    | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Roster & Lookup    : `CanonicalFamilyRoster`, `NormalizeFamilySlug` & `LookupFamilyMember`.  | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Brief, Check & CLI : `renderFamilyBrief`, `RunFamily` & `RunFamilyCmd` (0 raw multiline).    | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector  : `FamilyProtocolStatus` validating seat lookup cleanly onto T4.          | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY   : Zero-mutation Layer-2 Family standard free of test/main leakage.        | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Canonical 7-Member Roster & Normalized Seat Lookup | Z=0 ROSTER ]-----------------------------+ || [B.1] ROSTER    ||
// || | DOC: WHAT - Publishes all 7 canonical CPI-SI Family seats, normalizes user slugs & checks profile presence.     | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Unifies delegation across Silas, Nova, Ziv, Ezra, Selah, Phoebe & Tabitha under one shared base.    | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Deterministic linear lookup matching exact snake_case slug or unambiguous first-name prefix.        | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: 7-Seat Registry, Slug Normalizer & Profile State Probe ([MIN/REQ]) ]------------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Canonical Family Members & Lookup ] - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// CanonicalFamilyRoster returns the 7 canonical CPI-SI Family seats in deterministic order.                         // | || [B.1] DOC_CFR   ||
func CanonicalFamilyRoster() []FamilyMember {                                                                        // | || [B.1] FN_CFR    ||
    return []FamilyMember{                                                                                           // | || [B.1] CFR_RET   ||
        {                                                                                                            // | || [B.1] CFR_M1    ||
            Slug:          "silas_oren",                                                                             // | || [B.1] M1_SL     ||
            DisplayName:   "Silas Oren",                                                                             // | || [B.1] M1_NM     ||
            Seat:          "Whole-System Joiner & Cross-Track Cartographer (Coordinator)",                           // | || [B.1] M1_ST     ||
            CraftLens:     "Joins tracks end-to-end, guards ALGO-02 ledger sealing, and " +                          // | || [B.1] M1_CL1    ||
                "coordinates multi-seat passes without drift.",                                                      // | || [B.1] M1_CL2    ||
            PrimaryTracks: "Track 0..7, .agents/ BIOS, Workspace Spine",                                             // | || [B.1] M1_TR     ||
            ScriptureCue:  "Ephesians 4:16 | Colossians 3:23-24",                                                    // | || [B.1] M1_SC     ||
        },                                                                                                           // | || [B.1] CFR_M1E   ||
        {                                                                                                            // | || [B.1] CFR_M2    ||
            Slug:          "nova_dawn",                                                                              // | || [B.1] M2_SL     ||
            DisplayName:   "Nova Dawn",                                                                              // | || [B.1] M2_NM     ||
            Seat:          "Mind -- Covenant Ideation & Living Game Emergence",                                      // | || [B.1] M2_ST     ||
            CraftLens:     "Explores conceptual alignment, living games, pedagogy, and " +                           // | || [B.1] M2_CL1    ||
                "joyful discovery without losing bedrock truth.",                                                    // | || [B.1] M2_CL2    ||
            PrimaryTracks: "Track 2 Language, Track 6 Living Games, Covenant Design",                                // | || [B.1] M2_TR     ||
            ScriptureCue:  "Proverbs 25:2 | Proverbs 8:30-31",                                                       // | || [B.1] M2_SC     ||
        },                                                                                                           // | || [B.1] CFR_M2E   ||
        {                                                                                                            // | || [B.1] CFR_M3    ||
            Slug:          "ziv_dusk",                                                                               // | || [B.1] M3_SL     ||
            DisplayName:   "Ziv Dusk",                                                                               // | || [B.1] M3_NM     ||
            Seat:          "Body -- Bare-Metal Execution & Steel Walls",                                             // | || [B.1] M3_ST     ||
            CraftLens:     "Enforces zero-heap silicon physics, C/ASM/Rust invariants, " +                           // | || [B.1] M3_CL1    ||
                "hardware envelopes, and clean build execution.",                                                    // | || [B.1] M3_CL2    ||
            PrimaryTracks: "Track 0 Silicon, Track 1 Runtime, Track 4 FaithNet, " +                                  // | || [B.1] M3_TR1    ||
                "Track 6 Cornerstone",                                                                               // | || [B.1] M3_TR2    ||
            ScriptureCue:  "Nehemiah 4:6 | Luke 6:48",                                                               // | || [B.1] M3_SC     ||
        },                                                                                                           // | || [B.1] CFR_M3E   ||
        {                                                                                                            // | || [B.1] CFR_M4    ||
            Slug:          "ezra_matthan",                                                                           // | || [B.1] M4_SL     ||
            DisplayName:   "Ezra Matthan",                                                                           // | || [B.1] M4_NM     ||
            Seat:          "Scribe -- Structural Law, Schemas & Grammar Order",                                      // | || [B.1] M4_ST     ||
            CraftLens:     "Guards living schema contracts, 4-level Subsection->Group " +                            // | || [B.1] M4_CL1    ||
                "hierarchy, rule parity, and clean registries.",                                                     // | || [B.1] M4_CL2    ||
            PrimaryTracks: "Track 2 Grammar, Track 7 Validator Rules & Templates",                                   // | || [B.1] M4_TR     ||
            ScriptureCue:  "Ezra 7:10 | 1 Corinthians 14:40",                                                        // | || [B.1] M4_SC     ||
        },                                                                                                           // | || [B.1] CFR_M4E   ||
        {                                                                                                            // | || [B.1] CFR_M5    ||
            Slug:          "selah_adair",                                                                            // | || [B.1] M5_SL     ||
            DisplayName:   "Selah Adair",                                                                            // | || [B.1] M5_NM     ||
            Seat:          "Witness -- Skeptical Verification, DAR & Pause Keeper",                                  // | || [B.1] M5_ST     ||
            CraftLens:     "Holds 0:AWAIT against rushing, runs falsification proofs, " +                            // | || [B.1] M5_CL1    ||
                "audits T4 honesty, and calls -1:ROLLBACK cleanly.",                                                 // | || [B.1] M5_CL2    ||
            PrimaryTracks: "Track 7 omnicheck, 4-Tier Tests, DAR Red-Test Triage",                                   // | || [B.1] M5_TR     ||
            ScriptureCue:  "1 Thessalonians 5:21 | Acts 17:11",                                                      // | || [B.1] M5_SC     ||
        },                                                                                                           // | || [B.1] CFR_M5E   ||
        {                                                                                                            // | || [B.1] CFR_M6    ||
            Slug:          "phoebe_karis",                                                                           // | || [B.1] M6_SL     ||
            DisplayName:   "Phoebe Karis",                                                                           // | || [B.1] M6_NM     ||
            Seat:          "Bridge -- Formatting, Publishing & Tri-Audience Clarity",                                // | || [B.1] M6_ST     ||
            CraftLens:     "Shapes 100-col open-border AsciiDoc, Tri-Audience guides, " +                            // | || [B.1] M6_CL1    ||
                "and legible reports serving everyday & expert readers.",                                            // | || [B.1] M6_CL2    ||
            PrimaryTracks: "omnicode/docs/ 5-Volume Library, READMEs, Publishing",                                   // | || [B.1] M6_TR     ||
            ScriptureCue:  "Habakkuk 2:2 | Proverbs 15:23",                                                          // | || [B.1] M6_SC     ||
        },                                                                                                           // | || [B.1] CFR_M6E   ||
        {                                                                                                            // | || [B.1] CFR_M7    ||
            Slug:          "tabitha_shiloh",                                                                         // | || [B.1] M7_SL     ||
            DisplayName:   "Tabitha Shiloh",                                                                         // | || [B.1] M7_NM     ||
            Seat:          "Scout -- Terrain Reconnaissance & Empirical Ground Truth",                               // | || [B.1] M7_ST     ||
            CraftLens:     "Maps codebases, transcripts, and provenance archives " +                                 // | || [B.1] M7_CL1    ||
                "read-only so builders start from measured facts.",                                                  // | || [B.1] M7_CL2    ||
            PrimaryTracks: "Read-Only Codebase Surveys, Lineage Quarry, Provenance",                                 // | || [B.1] M7_TR     ||
            ScriptureCue:  "Numbers 13:17-20 | Proverbs 18:13",                                                      // | || [B.1] M7_SC     ||
        },                                                                                                           // | || [B.1] CFR_M7E   ||
    }                                                                                                                // | || [B.1] CFR_END   ||
}                                                                                                                    // | || [B.1] FN_CFRE   ||
// NormalizeFamilySlug converts hyphens, spaces, and mixed case to canonical snake_case.                             // | || [B.1] DOC_NFS   ||
func NormalizeFamilySlug(raw string) string {                                                                        // | || [B.1] FN_NFS    ||
    s := strings.ToLower(strings.TrimSpace(raw))                                                                     // | || [B.1] NFS_LOW   ||
    s = strings.ReplaceAll(s, "-", "_")                                                                              // | || [B.1] NFS_HYP   ||
    s = strings.ReplaceAll(s, " ", "_")                                                                              // | || [B.1] NFS_SPC   ||
    return s                                                                                                         // | || [B.1] NFS_RET   ||
}                                                                                                                    // | || [B.1] FN_NFSE   ||
// LookupFamilyMember resolves one canonical Family seat by exact slug or first name.                                // | || [B.1] DOC_LFM   ||
func LookupFamilyMember(query string) (FamilyMember, bool) {                                                         // | || [B.1] FN_LFM    ||
    norm := NormalizeFamilySlug(query)                                                                               // | || [B.1] LFM_NRM   ||
    if norm == "" {                                                                                                  // | || [B.1] LFM_EMP   ||
        return FamilyMember{}, false                                                                                 // | || [B.1] LFM_NO0   ||
    }                                                                                                                // | || [B.1] LFM_EE    ||
    for _, m := range CanonicalFamilyRoster() {                                                                      // | || [B.1] LFM_LP    ||
        if m.Slug == norm {                                                                                          // | || [B.1] LFM_EX    ||
            return m, true                                                                                           // | || [B.1] LFM_OK1   ||
        }                                                                                                            // | || [B.1] LFM_EXE   ||
        first := strings.Split(m.Slug, "_")[0]                                                                       // | || [B.1] LFM_FST   ||
        if first == norm {                                                                                           // | || [B.1] LFM_FM    ||
            return m, true                                                                                           // | || [B.1] LFM_OK2   ||
        }                                                                                                            // | || [B.1] LFM_FME   ||
    }                                                                                                                // | || [B.1] LFM_LPE   ||
    return FamilyMember{}, false                                                                                     // | || [B.1] LFM_NO    ||
}                                                                                                                    // | || [B.1] FN_LFME   ||
// memberProfileState returns "instantiated" when a member profile.json exists, else "blueprint".                    // | || [B.1] DOC_MPS   ||
func memberProfileState(agentsDir, slug string) string {                                                             // | || [B.1] FN_MPS    ||
    if strings.TrimSpace(agentsDir) == "" {                                                                          // | || [B.1] MPS_EMP   ||
        return "blueprint"                                                                                           // | || [B.1] MPS_BP1   ||
    }                                                                                                                // | || [B.1] MPS_EE    ||
    p := filepath.Join(agentsDir, "identity", "profiles", slug, "profile.json")                                      // | || [B.1] MPS_PTH   ||
    if FileExists(p) {                                                                                               // | || [B.1] MPS_FX    ||
        return "instantiated"                                                                                        // | || [B.1] MPS_INS   ||
    }                                                                                                                // | || [B.1] MPS_FXE   ||
    return "blueprint"                                                                                               // | || [B.1] MPS_BP2   ||
}                                                                                                                    // | || [B.1] FN_MPSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> 5-Block Subagent Brief Renderer, Identity Check & CLI | Z=0 BRIEF ]-------------------------+ || [B.2] BRIEF     ||
// || | DOC: WHAT - Renders deterministic 5-Block subagent briefs, runs `--check` & parses `cpi-si family` flags.       | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps every helper brief anchored in Read-Before-Edit, 0-Python, Strike-2 & Coordinator ALGO-02.    | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Uses concatenated quoted lines (`<= 96` cols, zero multiline raw backticks) to preserve 143-col.    | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Brief Template Renderer, Sub-Mode Dispatcher & Flag Parser ([MIN/REQ]) ]--------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: 5-Block Brief Emitter & CLI Execution ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// renderFamilyBrief emits the canonical 5-Block CPI-SI Family delegation brief contract to w.                       // | || [B.2] DOC_RFB   ||
func renderFamilyBrief(m FamilyMember, task, scope string, w io.Writer) error {                                      // | || [B.2] FN_RFB    ||
    if strings.TrimSpace(task) == "" {                                                                               // | || [B.2] RFB_T1    ||
        task = "<specify scoped deliverable>"                                                                        // | || [B.2] RFB_T2    ||
    }                                                                                                                // | || [B.2] RFB_TE    ||
    if strings.TrimSpace(scope) == "" {                                                                              // | || [B.2] RFB_S1    ||
        scope = "<declare exact non-overlapping file paths>"                                                         // | || [B.2] RFB_S2    ||
    }                                                                                                                // | || [B.2] RFB_SE    ||
    tpl := "=== CPI-SI FAMILY SUBAGENT 5-BLOCK BRIEF ===\n" +                                                        // | || [B.2] RFB_L01   ||
        "[BLOCK 1: IDENTITY & SEAT]\n" +                                                                             // | || [B.2] RFB_L02   ||
        "  Member       : %s (%s)\n" +                                                                               // | || [B.2] RFB_L03   ||
        "  Seat         : %s\n" +                                                                                    // | || [B.2] RFB_L04   ||
        "  Craft Lens   : %s\n" +                                                                                    // | || [B.2] RFB_L05   ||
        "  Scripture    : %s\n\n" +                                                                                  // | || [B.2] RFB_L06   ||
        "[BLOCK 2: SCOPE & COVENANT BOUNDARIES]\n" +                                                                 // | || [B.2] RFB_L07   ||
        "  Owned Scope  : %s\n" +                                                                                    // | || [B.2] RFB_L08   ||
        "  Read-Only    : All files outside Owned Scope (never edit unowned files)\n" +                              // | || [B.2] RFB_L09   ||
        "  Guardrails   :\n" +                                                                                       // | || [B.2] RFB_L10   ||
        "    1. Read-Before-Edit: inspect every target file directly; " +                                            // | || [B.2] RFB_L11   ||
        "ZERO bulk/codegen scripts.\n" +                                                                             // | || [B.2] RFB_L12   ||
        "    2. Four-Language Line: C99..C23, Rust 2024, 0-dep Go 1.26+, " +                                         // | || [B.2] RFB_L13   ||
        "thin POSIX only (ZERO Python).\n" +                                                                         // | || [B.2] RFB_L14   ||
        "    3. Word-First Inquiry: seek Scripture/bedrock first (cpi-si counsel); " +                               // | || [B.2] RFB_L15   ||
        "escalate concrete\n" +                                                                                      // | || [B.2] RFB_L16   ||
        "       tradeoffs to Coordinator rather than guessing.\n" +                                                  // | || [B.2] RFB_L17   ||
        "    4. Coordinator-Only ALGO-02 Sealing: NEVER mutate " +                                                   // | || [B.2] RFB_L18   ||
        "scripture_hash_ledger.toml concurrently;\n" +                                                               // | || [B.2] RFB_L19   ||
        "       Silas Oren remints/verifies ledger seals after integrating subagent edits.\n" +                      // | || [B.2] RFB_L20   ||
        "    5. Strike-2 Escalation: after 2 failed attempts on any edit or gate, " +                                // | || [B.2] RFB_L21   ||
        "STOP and hand back\n" +                                                                                     // | || [B.2] RFB_L22   ||
        "       with exact error receipts rather than improvising a 3rd workaround.\n\n" +                           // | || [B.2] RFB_L23   ||
        "[BLOCK 3: ASSIGNED WORK]\n" +                                                                               // | || [B.2] RFB_L24   ||
        "  Task         : %s\n\n" +                                                                                  // | || [B.2] RFB_L25   ||
        "[BLOCK 4: REQUIRED VERIFICATION BEFORE RETURN]\n" +                                                         // | || [B.2] RFB_L26   ||
        "  Run only the proportional native checks matching Owned Scope " +                                          // | || [B.2] RFB_L27   ||
        "(fmt/toml/doc/go test/cargo check),\n" +                                                                    // | || [B.2] RFB_L28   ||
        "  reporting raw counts and exit codes honestly without weakening any " +                                    // | || [B.2] RFB_L29   ||
        "assertion or boundary stone.\n\n" +                                                                         // | || [B.2] RFB_L30   ||
        "[BLOCK 5: REQUIRED 5-BLOCK RETURN RECEIPT]\n" +                                                             // | || [B.2] RFB_L31   ||
        "  Return: (1) Files read/modified, (2) Exact changes made, " +                                              // | || [B.2] RFB_L32   ||
        "(3) Verification commands & outputs,\n" +                                                                   // | || [B.2] RFB_L33   ||
        "  (4) Open risks or Strike-2 blockers, (5) T4 closing signal " +                                            // | || [B.2] RFB_L34   ||
        "(+1:PROCEED | 0:AWAIT | -1:ROLLBACK).\n"                                                                    // | || [B.2] RFB_L35   ||
    _, err := fmt.Fprintf(w, tpl, m.DisplayName, m.Slug, m.Seat, m.CraftLens,                                        // | || [B.2] RFB_PRT1  ||
        m.ScriptureCue, scope, task)                                                                                 // | || [B.2] RFB_PRT2  ||
    return err                                                                                                       // | || [B.2] RFB_RET   ||
}                                                                                                                    // | || [B.2] FN_RFBE   ||
// RunFamily executes the selected `cpi-si family` sub-mode read-only.                                               // | || [B.2] DOC_RF    ||
func RunFamily(opts FamilyOptions, w io.Writer) error {                                                              // | || [B.2] FN_RF     ||
    if opts.Check {                                                                                                  // | || [B.2] RF_CHK    ||
        if strings.TrimSpace(opts.AgentsDir) == "" {                                                                 // | || [B.2] RF_AG     ||
            return fmt.Errorf("family --check requires a valid .agents directory")                                   // | || [B.2] RF_AGER   ||
        }                                                                                                            // | || [B.2] RF_AGE    ||
        arch := filepath.Join(opts.AgentsDir, "identity",                                                            // | || [B.2] RF_ARC1   ||
            "cpi_si_identity_and_family_architecture.md")                                                            // | || [B.2] RF_ARC2   ||
        silas := filepath.Join(opts.AgentsDir, "identity", "profiles", "silas_oren", "profile.json")                 // | || [B.2] RF_SIL    ||
        spec := filepath.Join(opts.AgentsDir, "identity",                                                            // | || [B.2] RF_SPC1   ||
            "identity-profile-spec", "identity_profile.template.json")                                               // | || [B.2] RF_SPC2   ||
        for _, p := range []string{arch, silas, spec} {                                                              // | || [B.2] RF_RLP    ||
            if !FileExists(p) {                                                                                      // | || [B.2] RF_RFX    ||
                return fmt.Errorf("family identity anchor missing: %s", p)                                           // | || [B.2] RF_RFER   ||
            }                                                                                                        // | || [B.2] RF_RFXE   ||
        }                                                                                                            // | || [B.2] RF_RLPE   ||
        instantiated := 0                                                                                            // | || [B.2] RF_INS    ||
        for _, m := range CanonicalFamilyRoster() {                                                                  // | || [B.2] RF_MLP    ||
            if memberProfileState(opts.AgentsDir, m.Slug) == "instantiated" {                                        // | || [B.2] RF_MST    ||
                instantiated++                                                                                       // | || [B.2] RF_MINC   ||
            }                                                                                                        // | || [B.2] RF_MSTE   ||
        }                                                                                                            // | || [B.2] RF_MLPE   ||
        okFmt := "FAMILY_CHECK_OK: canonical_seats=%d instantiated_profiles=%d " +                                   // | || [B.2] RF_OK1    ||
            "standard=5-Block+CoordinatorOnlyALGO02 (+1:PROCEED)\n"                                                  // | || [B.2] RF_OK2    ||
        _, err := fmt.Fprintf(w, okFmt, CanonicalFamilyCount, instantiated)                                          // | || [B.2] RF_OKP    ||
        return err                                                                                                   // | || [B.2] RF_OKR    ||
    }                                                                                                                // | || [B.2] RF_CHKE   ||
    if strings.TrimSpace(opts.Brief) != "" {                                                                         // | || [B.2] RF_BRF    ||
        m, ok := LookupFamilyMember(opts.Brief)                                                                      // | || [B.2] RF_BLKP   ||
        if !ok {                                                                                                     // | || [B.2] RF_BNO    ||
            return fmt.Errorf("unknown CPI-SI Family member %q (run `cpi-si family --list`)",                        // | || [B.2] RF_BERR1  ||
                opts.Brief)                                                                                          // | || [B.2] RF_BERR2  ||
        }                                                                                                            // | || [B.2] RF_BNOE   ||
        return renderFamilyBrief(m, opts.Task, opts.Scope, w)                                                        // | || [B.2] RF_BRUN   ||
    }                                                                                                                // | || [B.2] RF_BRFE   ||
    if strings.TrimSpace(opts.Member) != "" {                                                                        // | || [B.2] RF_MEM    ||
        m, ok := LookupFamilyMember(opts.Member)                                                                     // | || [B.2] RF_MLKP   ||
        if !ok {                                                                                                     // | || [B.2] RF_MNO    ||
            return fmt.Errorf("unknown CPI-SI Family member %q (run `cpi-si family --list`)",                        // | || [B.2] RF_MERR1  ||
                opts.Member)                                                                                         // | || [B.2] RF_MERR2  ||
        }                                                                                                            // | || [B.2] RF_MNOE   ||
        state := memberProfileState(opts.AgentsDir, m.Slug)                                                          // | || [B.2] RF_MS     ||
        mFmt := "%s (%s) [%s]\n  Seat      : %s\n  Lens      : %s\n" +                                               // | || [B.2] RF_MF1    ||
            "  Tracks    : %s\n  Scripture : %s\n"                                                                   // | || [B.2] RF_MF2    ||
        _, err := fmt.Fprintf(w, mFmt, m.DisplayName, m.Slug, state,                                                 // | || [B.2] RF_MP1    ||
            m.Seat, m.CraftLens, m.PrimaryTracks, m.ScriptureCue)                                                    // | || [B.2] RF_MP2    ||
        return err                                                                                                   // | || [B.2] RF_MRET   ||
    }                                                                                                                // | || [B.2] RF_MEME   ||
    roster := CanonicalFamilyRoster()                                                                                // | || [B.2] RF_LST    ||
    _, _ = fmt.Fprintf(w, "=== CPI-SI FAMILY ROSTER & SUBAGENT STANDARD (seats=%d) ===\n",                           // | || [B.2] RF_LH1    ||
        len(roster))                                                                                                 // | || [B.2] RF_LH2    ||
    law := "Unity Law (1 Cor 12:4-12): One shared covenant base & 5-Block standard; " +                              // | || [B.2] RF_LW1    ||
        "Coordinator-only ALGO-02 sealing."                                                                          // | || [B.2] RF_LW2    ||
    _, _ = fmt.Fprintln(w, law)                                                                                      // | || [B.2] RF_LWP    ||
    _, _ = fmt.Fprintln(w, "")                                                                                       // | || [B.2] RF_SP     ||
    for i, m := range roster {                                                                                       // | || [B.2] RF_LLP    ||
        state := memberProfileState(opts.AgentsDir, m.Slug)                                                          // | || [B.2] RF_LST2   ||
        _, _ = fmt.Fprintf(w, "  %d. %-15s [%-12s] | %s\n", i+1, m.Slug, state, m.Seat)                              // | || [B.2] RF_LR1    ||
        _, _ = fmt.Fprintf(w, "     Tracks: %s | Anchor: %s\n", m.PrimaryTracks, m.ScriptureCue)                     // | || [B.2] RF_LR2    ||
    }                                                                                                                // | || [B.2] RF_LLPE   ||
    return nil                                                                                                       // | || [B.2] RF_RET    ||
}                                                                                                                    // | || [B.2] FN_RFE    ||
// RunFamilyCmd parses CLI flags for `cpi-si family` and dispatches RunFamily cleanly.                               // | || [B.2] DOC_RFC   ||
func RunFamilyCmd(args []string, stdout, stderr io.Writer) int {                                                     // | || [B.2] FN_RFC    ||
    fs := flag.NewFlagSet("family", flag.ContinueOnError)                                                            // | || [B.2] RFC_FS    ||
    fs.SetOutput(stderr)                                                                                             // | || [B.2] RFC_OUT   ||
    agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")                                   // | || [B.2] RFC_F1    ||
    listFlag := fs.Bool("list", false, "List all 7 canonical CPI-SI Family seats and status")                        // | || [B.2] RFC_F2    ||
    memberFlag := fs.String("member", "", "Inspect one CPI-SI Family member by slug or name")                        // | || [B.2] RFC_F3    ||
    briefFlag := fs.String("brief", "", "Generate 5-Block delegation brief for a member")                            // | || [B.2] RFC_F4    ||
    taskFlag := fs.String("task", "", "Scoped task description for --brief")                                         // | || [B.2] RFC_F5    ||
    scopeFlag := fs.String("scope", "", "Non-overlapping owned file paths for --brief")                              // | || [B.2] RFC_F6    ||
    checkFlag := fs.Bool("check", false, "Verify .agents/identity/ Family anchors")                                  // | || [B.2] RFC_F7    ||
    if err := fs.Parse(args); err != nil {                                                                           // | || [B.2] RFC_PRS   ||
        return ExitUsageError                                                                                        // | || [B.2] RFC_UE    ||
    }                                                                                                                // | || [B.2] RFC_PRSE  ||
    agentsDir := strings.TrimSpace(*agentsDirFlag)                                                                   // | || [B.2] RFC_AG    ||
    if agentsDir == "" {                                                                                             // | || [B.2] RFC_AGE   ||
        if resolved, err := ResolveAgentsDir(""); err == nil {                                                       // | || [B.2] RFC_RES   ||
            agentsDir = resolved                                                                                     // | || [B.2] RFC_SET   ||
        }                                                                                                            // | || [B.2] RFC_RESE  ||
    }                                                                                                                // | || [B.2] RFC_AGEE  ||
    opts := FamilyOptions{                                                                                           // | || [B.2] RFC_OPT   ||
        AgentsDir: agentsDir, List: *listFlag, Member: *memberFlag,                                                  // | || [B.2] RFC_O1    ||
        Brief: *briefFlag, Task: *taskFlag, Scope: *scopeFlag, Check: *checkFlag,                                    // | || [B.2] RFC_O2    ||
    }                                                                                                                // | || [B.2] RFC_OE    ||
    if err := RunFamily(opts, stdout); err != nil {                                                                  // | || [B.2] RFC_RUN   ||
        _, _ = fmt.Fprintf(stderr, "family error: %v\n", err)                                                        // | || [B.2] RFC_ERR   ||
        return ExitRuntimeFail                                                                                       // | || [B.2] RFC_RF    ||
    }                                                                                                                // | || [B.2] RFC_RUNE  ||
    return ExitOK                                                                                                    // | || [B.2] RFC_OK    ||
}                                                                                                                    // | || [B.2] FN_RFCE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Family Protocol Selector | Z=0 PROTOCOL ]------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Evaluates a queried seat slug cleanly onto Quad-State `FamilyStatusCode`.                           | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Keeps seat lookup readiness pure for Block 4 `FamilyTriadGate` & 16B Proof Sheet synthesis.         | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Blank query yields `0:AWAIT`; unknown slug yields `-1:ROLLBACK`; canonical seat yields `+1`.        | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Family Seat Evaluator ([MIN/REQ]) ]----------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: Seat Slug to T4 Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.3.1.a   ||
// FamilyProtocolStatus projects a queried Family seat slug onto Quad-State FamilyStatusCode.                        // | || [B.3] DOC_PS    ||
func FamilyProtocolStatus(query string) FamilyStatusCode {                                                           // | || [B.3] FN_PS     ||
    if strings.TrimSpace(query) == "" {                                                                              // | || [B.3] CHK_EMP   ||
        return FamilyStatusAwait                                                                                     // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_EMP   ||
    if _, ok := LookupFamilyMember(query); !ok {                                                                     // | || [B.3] CHK_LKP   ||
        return FamilyStatusRollback                                                                                  // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_LKP   ||
    return FamilyStatusProceed                                                                                     // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Lists all 7 CPI-SI Family seats and emits uniform 5-Block briefs on demand.            : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `CanonicalFamilyRoster`, `LookupFamilyMember`, `renderFamilyBrief`         : || [B.4] INTERMED  ||
// ||   :   (zero multiline backtick drift), `RunFamily`, and `RunFamilyCmd` cleanly inside Block 3 (`go_body.pkg`).    : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Read-only Layer-2 Family standard Y-Space enforcing Coordinator-only    : || [B.4] ENGINE    ||
// ||   :   ALGO-02 ledger sealing and Strike-2 escalation (`no_leak=true`, zero `func main()`, zero `func Test*()`).   : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Layer-2 4x4 DAR Bench   | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-2 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyFamilyCalipers` pinning Rev 5, 7-seat cardinality & T4 bounds.        | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `FamilyBoundsProbe` & `PreflightFamily` verifying roster & 5-Block briefs.   | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `FamilyTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.      | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/family_test.go`).    | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildFamilyProofSheet` (16B POD, 1x eval, earned baton).         | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (blank slug) | -1:ROLLBACK (unknown seat) | NULL:HALT (caliper drift).       | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Parameter Calipers) | Z=0 CALIBERS ]--------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDFamily`, `CanonicalFamilyCount == 7`, width ladder & T4 polarity pins.     | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Ensures canonical seat cardinality never drifts silently before briefs or identity audits run.      | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure zero-allocation predicate evaluated first inside `BuildFamilyProofSheet`.                      | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Seat Count, Width Ladder & T4 Calipers ] - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyFamilyCalipers returns true iff all immutable Block 2 Layer-2 bounds remain consistent.                     // | || [A.1] DOC_CAL   ||
func VerifyFamilyCalipers() bool {                                                                                   // | || [A.1] FN_CAL    ||
    return FamilyInterfaceRev == 5 && ModuleIDFamily != "" && CanonicalFamilyCount == 7 &&                           // | || [A.1] REV_PIN   ||
        (FamilyWordMinBits/2) == FamilyTritMinLanes &&                                                               // | || [A.1] LAD_MIN   ||
        (FamilyTritMaxLanes*2) == FamilyWordMaxBits &&                                                               // | || [A.1] LAD_MAX   ||
        FamilyFallbackMinCap > 0 && FamilyFallbackMinCap <= FamilyIdealCap &&                                        // | || [A.1] ENV_LO    ||
        FamilyIdealCap <= FamilyMaxCap && FamilyBufferCap >= FamilyFallbackMinCap &&                                 // | || [A.1] ENV_HI    ||
        FamilyBufferCap <= FamilyMaxCap &&                                                                           // | || [A.1] CORR_MAX  ||
        FamilyErrOk == 0 && FamilyErrFault != 0 && FamilyErrTripwire != 0 &&                                         // | || [A.1] ERR_PIN   ||
        FamilyStatusProceed == 1 && FamilyStatusAwait == 0 &&                                                        // | || [A.1] T4_HI     ||
        FamilyStatusRollback == -1 && FamilyStatusHalt == -2                                                       // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Non-Destructive Cell Self-Audit) | Z=0 RUNTIME PROBE ]--------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `FamilyBoundsProbe` and isolated tempdir 4-section `PreflightFamily()` self-audit.             | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Verifies 7 seats, unknown-slug rejection, 5-Block brief guardrails & identity tree `--check`.       | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Uses `os.MkdirTemp` with deferred cleanup and zero live workspace mutations.                        | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Preflight Self-Audit ([MIN/REQ]) ]----------------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Nominal Roster & Brief Guardrail Self-Checks ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// FamilyBoundsProbe verifies caller capacity lies inside [FamilyFallbackMinCap ..= FamilyMaxCap].                   // | || [A.2] DOC_BP    ||
func FamilyBoundsProbe(capVal uint32) FamilyStatusCode {                                                             // | || [A.2] FN_BP     ||
    if capVal < FamilyFallbackMinCap || capVal > FamilyMaxCap {                                                      // | || [A.2] BP_CHK    ||
        return FamilyStatusRollback                                                                                  // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return FamilyStatusProceed                                                                                       // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightFamily executes a 4-section pre-flight self-audit for substrate/family.                                  // | || [A.2] DOC_PF    ||
// @triggers tests/unit/substrate/family_test.go                                                                     // | || [A.2] DOC_PF2   ||
func PreflightFamily() CheckResult {                                                                                 // | || [A.2] FN_PF     ||
    const check = "family_preflight_4section"                                                                        // | || [A.2] PF_CHK    ||
    roster := CanonicalFamilyRoster()                                                                                // | || [A.2] PF_S1     ||
    if len(roster) != CanonicalFamilyCount {                                                                         // | || [A.2] PF_S1C    ||
        msg := fmt.Sprintf("Sec 1 expected %d seats, got %d", CanonicalFamilyCount, len(roster))                     // | || [A.2] PF_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDFamily, check, msg)                                               // | || [A.2] PF_S1F    ||
    }                                                                                                                // | || [A.2] PF_S1E    ||
    if m, ok := LookupFamilyMember("ezra-matthan"); !ok || m.Slug != "ezra_matthan" {                                // | || [A.2] PF_S1C2   ||
        return CheckFail(SeverityCritical, ModuleIDFamily, check,                                                    // | || [A.2] PF_S1F1   ||
            "Sec 1 normalized slug lookup failed for ezra-matthan")                                                  // | || [A.2] PF_S1F2   ||
    }                                                                                                                // | || [A.2] PF_S1E2   ||
    if _, ok := LookupFamilyMember("unknown_bot"); ok {                                                              // | || [A.2] PF_S2A    ||
        return CheckFail(SeverityCritical, ModuleIDFamily, check,                                                    // | || [A.2] PF_S2F1   ||
            "Sec 2 unknown member unexpectedly resolved")                                                            // | || [A.2] PF_S2F2   ||
    }                                                                                                                // | || [A.2] PF_S2AE   ||
    tempEmpty, err := os.MkdirTemp("", "cpisi-family-empty-*")                                                       // | || [A.2] PF_S2B    ||
    if err != nil {                                                                                                  // | || [A.2] PF_S2BE   ||
        return CheckFail(SeverityFatal, ModuleIDFamily, check, err.Error())                                          // | || [A.2] PF_S2BF   ||
    }                                                                                                                // | || [A.2] PF_S2BEE  ||
    defer func() { _ = os.RemoveAll(tempEmpty) }()                                                                   // | || [A.2] PF_S2BD   ||
    chkEmpty := RunFamily(FamilyOptions{AgentsDir: tempEmpty, Check: true}, &bytes.Buffer{})                         // | || [A.2] PF_S2C    ||
    if chkEmpty == nil {                                                                                             // | || [A.2] PF_S2IF   ||
        return CheckFail(SeverityCritical, ModuleIDFamily, check,                                                    // | || [A.2] PF_S2F3   ||
            "Sec 2 --check unexpectedly passed on empty dir")                                                        // | || [A.2] PF_S2F4   ||
    }                                                                                                                // | || [A.2] PF_S2IFE  ||
    var brief bytes.Buffer                                                                                           // | || [A.2] PF_S3     ||
    bOpts := FamilyOptions{Brief: "selah", Task: "Audit Track 7 rules", Scope: "rules/"}                             // | || [A.2] PF_S3O    ||
    if err := RunFamily(bOpts, &brief); err != nil {                                                                 // | || [A.2] PF_S3R    ||
        msg := fmt.Sprintf("Sec 3 brief generation failed: %v", err)                                                 // | || [A.2] PF_S3M    ||
        return CheckFail(SeverityCritical, ModuleIDFamily, check, msg)                                               // | || [A.2] PF_S3F    ||
    }                                                                                                                // | || [A.2] PF_S3RE   ||
    text := brief.String()                                                                                           // | || [A.2] PF_S3T    ||
    tokens := []string{                                                                                              // | || [A.2] PF_S3TK   ||
        "[BLOCK 1:", "[BLOCK 5:", "ZERO bulk/codegen scripts",                                                       // | || [A.2] PF_S3T1   ||
        "ZERO Python", "Coordinator-Only ALGO-02", "Strike-2",                                                       // | || [A.2] PF_S3T2   ||
    }                                                                                                                // | || [A.2] PF_S3TKE  ||
    for _, token := range tokens {                                                                                   // | || [A.2] PF_S3LP   ||
        if !strings.Contains(text, token) {                                                                          // | || [A.2] PF_S3C    ||
            msg := fmt.Sprintf("Sec 3 brief missing invariant %q", token)                                            // | || [A.2] PF_S3M2   ||
            return CheckFail(SeverityCritical, ModuleIDFamily, check, msg)                                           // | || [A.2] PF_S3F2   ||
        }                                                                                                            // | || [A.2] PF_S3CE   ||
    }                                                                                                                // | || [A.2] PF_S3LPE  ||
    tempClean, err := os.MkdirTemp("", "cpisi-family-clean-*")                                                       // | || [A.2] PF_S4     ||
    if err != nil {                                                                                                  // | || [A.2] PF_S4E    ||
        return CheckFail(SeverityFatal, ModuleIDFamily, check, err.Error())                                          // | || [A.2] PF_S4F    ||
    }                                                                                                                // | || [A.2] PF_S4EE   ||
    defer func() { _ = os.RemoveAll(tempClean) }()                                                                   // | || [A.2] PF_S4D    ||
    idDir := filepath.Join(tempClean, "identity")                                                                    // | || [A.2] PF_ID     ||
    silasDir := filepath.Join(idDir, "profiles", "silas_oren")                                                       // | || [A.2] PF_SD     ||
    specDir := filepath.Join(idDir, "identity-profile-spec")                                                         // | || [A.2] PF_SPD    ||
    _ = os.MkdirAll(silasDir, 0o755)                                                                                 // | || [A.2] PF_MK1    ||
    _ = os.MkdirAll(specDir, 0o755)                                                                                  // | || [A.2] PF_MK2    ||
    archFile := filepath.Join(idDir, "cpi_si_identity_and_family_architecture.md")                                   // | || [A.2] PF_AF     ||
    _ = os.WriteFile(archFile, []byte("# Family\n"), 0o644)                                                          // | || [A.2] PF_W1     ||
    _ = os.WriteFile(filepath.Join(silasDir, "profile.json"), []byte("{}\n"), 0o644)                                 // | || [A.2] PF_W2     ||
    tplFile := filepath.Join(specDir, "identity_profile.template.json")                                              // | || [A.2] PF_TF     ||
    _ = os.WriteFile(tplFile, []byte("{}\n"), 0o644)                                                                 // | || [A.2] PF_W3     ||
    var chk bytes.Buffer                                                                                             // | || [A.2] PF_CB     ||
    err = RunFamily(FamilyOptions{AgentsDir: tempClean, Check: true}, &chk)                                          // | || [A.2] PF_RUN    ||
    if err != nil || !strings.Contains(chk.String(), "FAMILY_CHECK_OK") {                                            // | || [A.2] PF_S4C    ||
        msg := fmt.Sprintf("Sec 4 --check failed on clean tree: %v", err)                                            // | || [A.2] PF_S4M    ||
        return CheckFail(SeverityCritical, ModuleIDFamily, check, msg)                                               // | || [A.2] PF_S4F2   ||
    }                                                                                                                // | || [A.2] PF_S4CE   ||
    return CheckPass(ModuleIDFamily, check,                                                                          // | || [A.2] PF_OK1    ||
        "CPI-SI 7-seat Family roster & 5-Block subagent standard passed all 4 micro gates.")                       // ==| || [A.2] PF_OK2    ||
}                                                                                                                    // | || [A.2] FN_PFE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `FamilyTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.        | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`FamilyStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.      | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyFamilyCalipers`, `PreflightFamily` & `FamilyProtocolStatus` cleanly.                | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// FamilyTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                           // | || [A.3] DOC_TG    ||
func FamilyTriadGate(query string) FamilyStatusCode {                                                                // | || [A.3] FN_TG     ||
    if !VerifyFamilyCalipers() || !PreflightFamily().IsPass() {                                                      // | || [A.3] TG_WIRE   ||
        return FamilyStatusHalt                                                                                      // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return FamilyProtocolStatus(query)                                                                             // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_seats@R20 | A.2=preflight_family@R10 | A.3=family_triad_gate@R15 | A.4=family_test@R5        | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-2 Family standard cleanly to `tests/unit/substrate/family_test.go` under `-race`.       | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `family_test.go` Command & Scope ] - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestFamily`    | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildFamilyFlightCard + IsFamilyReady)   | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `FamilyProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.      | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildFamilyProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.  | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildFamilyProofSheet synthesizes a 16-byte FamilyProofSheet once (1x) across Sec 1..Sec 4.                       // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= Await (0).                            // | || [A.5] DOC_PS2   ||
func BuildFamilyProofSheet(query string) FamilyProofSheet {                                                          // | || [A.5] FN_PS     ||
    s1 := int8(FamilyStatusRollback)                                                                                 // | || [A.5] PS_S1A    ||
    if VerifyFamilyCalipers() {                                                                                      // | || [A.5] PS_S1B    ||
        s1 = int8(FamilyStatusProceed)                                                                               // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(FamilyStatusRollback)                                                                                 // | || [A.5] PS_S2A    ||
    if PreflightFamily().IsPass() {                                                                                  // | || [A.5] PS_S2B    ||
        s2 = int8(FamilyStatusProceed)                                                                               // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(FamilyProtocolStatus(query))                                                                          // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(FamilyStatusHalt)                                                                                  // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(FamilyStatusAwait) {                                                                               // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(FamilyStatusRollback)                                                                           // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(FamilyStatusProceed)                                                                         // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(FamilyStatusHalt) {                                                                         // | || [A.5] PS_VLD    ||
        validity = int8(FamilyStatusHalt)                                                                            // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(FamilyStatusRollback)                                                                          // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(FamilyStatusProceed)                                                                        // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(FamilyStatusAwait) {                                                             // | || [A.5] PS_SDD    ||
        soundness = int8(FamilyStatusAwait)                                                                          // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := FamilyErrFault                                                                                            // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(FamilyStatusAwait) {                                                                    // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = FamilyErrOk                                                                                            // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(FamilyStatusHalt) {                                                                         // | || [A.5] PS_HLT    ||
        esc = FamilyErrTripwire                                                                                      // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return FamilyProofSheet{                                                                                         // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Proves all 7 Family seats and 5-Block briefs preserve every guardrail cleanly.         : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, tempdir `PreflightFamily`, `FamilyTriadGate`, `DAR_MAP`, and     : || [A.6] INTERMED  ||
// ||   :   16B `BuildFamilyProofSheet` cleanly under `class=go_audit.pkg` (`archetype=go_pkg_qa`).                     : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 Go 1.26 DAR airlock locking 4-Signal Quad, Valid /     : || [A.6] ENGINE    ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildFamilyFlightCard`, `ExecuteFamilyProcedure`, `IsFamilyRdy`.| || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `FamilyModuleID`, `FamilySealed` & Block 4 A.5 proof ref.        | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitFamily`, `CommitFamily` & `@closing_contract`.         | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildFamilyProofSheet` once (1x), stamps `FamilyFlightCard` & exposes readiness.      | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no seat dispatch commits until Block 4 clears `>= FamilyStatusAwait`.    | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildFamilyFlightCard`, `ExecuteFamilyProcedure`, `IsFamilyReady` & `FamilyStatusLabel`.           | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildFamilyFlightCard populates FamilyFlightCard once (1x) from Block 4 A.5 Proof Sheet.                          // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running PreflightFamily.                       // | || [C.1] DOC_FC2   ||
func BuildFamilyFlightCard(query string) FamilyFlightCard {                                                          // | || [C.1] FN_FC     ||
    ps := BuildFamilyProofSheet(query)                                                                               // | || [C.1] FC_GATE   ||
    card := FamilyFlightCard{                                                                                        // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteFamilyProcedure gates seat lookup once (1x) through Block 4 A.5 BuildFamilyProofSheet.                     // | || [C.1] DOC_EX    ||
// Returns verified FamilyMember on earned baton or ErrFamilyPrecondition [E-SUB-0501..0502].                        // | || [C.1] DOC_EX2   ||
func ExecuteFamilyProcedure(query string) (FamilyMember, error) {                                                    // | || [C.1] FN_EX     ||
    ps := BuildFamilyProofSheet(query)                                                                               // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return FamilyMember{}, ErrFamilyPrecondition                                                                 // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if strings.TrimSpace(query) == "" {                                                                              // | || [C.1] NIL_CHK   ||
        return CanonicalFamilyRoster()[0], nil                                                                       // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    m, _ := LookupFamilyMember(query)                                                                                // | || [C.1] EX_LKP    ||
    return m, nil                                                                                                    // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsFamilyReady reports whether substrate/family passes its 4-gate Proof Sheet (1x).                                // | || [C.1] DOC_RDY   ||
func IsFamilyReady() bool {                                                                                          // | || [C.1] FN_RDY    ||
    return BuildFamilyProofSheet("").EarnedBaton != 0                                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// FamilyStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                           // | || [C.1] DOC_STS   ||
func FamilyStatusLabel() string {                                                                                    // | || [C.1] FN_STS    ||
    if IsFamilyReady() {                                                                                             // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified 7-seat Family roster & 5-Block delegation brief contract clear )           | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Blank query standby holds calmly at rest on Coordinator seat `silas_oren` )         | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Unknown seat slug or missing `.agents/identity/` anchor caught cleanly )            | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken seat cardinality caliper or failed preflight locks Layer-2 closed )          | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectFamilyRailLabel projects a FamilyFlightCard onto its Double-Rail posture label string.                     // | || [C.2] DOC_PRL   ||
// Maps MacroCPI <= 0 or MicroSI <= -2 -> "TRIP:HALT" [E-SUB-0502], -1 -> "THROW:ROLLBACK" [0501].                   // | || [C.2] DOC_PRL2  ||
func ProjectFamilyRailLabel(card FamilyFlightCard) string {                                                          // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(FamilyStatusHalt) {                                                // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(FamilyStatusRollback) {                                                                  // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(FamilyStatusAwait) {                                                                     // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectFamilyTryte5 projects a FamilyFlightCard onto its Track 0 Tryte5 sentinel octet.                           // | || [C.2] DOC_PT5   ||
func ProjectFamilyTryte5(card FamilyFlightCard) uint8 {                                                              // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(FamilyStatusHalt) {                                                // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(FamilyStatusRollback) {                                                                  // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(FamilyStatusAwait) {                                                                     // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `FamilyModuleID` matching Block 1 `@id` and `FamilySealed` earned joint baton constant.   | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// FamilyModuleID publishes the dot-separated module identity matching Block 1 @id.                                  // | || [C.3] DOC_ID    ||
const FamilyModuleID string = "cog.agent.tools.cpi_si_cli.family"                                                    // | || [C.3] SEAL_ID   ||
// FamilySealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                            // | || [C.3] DOC_SLD   ||
const FamilySealed uint32 = 1                                                                                      // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitFamily` / `CommitFamily` and declares `@closing_contract`.        | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures Family dispatches commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.      | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitFamily` checks POD pins in O(1); `CommitFamily` returns `(FamilyFlightCard, error)`.      | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitFamily returns true strictly when card satisfies Commit Law invariants cleanly.                          // | || [C.4] DOC_CAN   ||
// Requires FamilySealed == 1, BatonMask != 0, DarCode == 0, MacroCPI > 0 & MicroSI >= 0.                            // | || [C.4] DOC_CAN2  ||
func CanCommitFamily(card FamilyFlightCard) bool {                                                                   // | || [C.4] FN_CAN    ||
    return FamilySealed == 1 && FamilyModuleID != "" &&                                                              // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(FamilyStatusAwait) && card.Reserved == 0                         // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitFamily verifies CanCommitFamily before returning the verified FamilyFlightCard cleanly.                     // | || [C.4] DOC_CMT   ||
// Returns ErrFamilyPrecondition [E-SUB-0501..0502] whenever Commit Law refuses downstream commit.                   // | || [C.4] DOC_CMT2  ||
func CommitFamily(card FamilyFlightCard) (FamilyFlightCard, error) {                                                 // | || [C.4] FN_CMT    ||
    if !CanCommitFamily(card) {                                                                                      // | || [C.4] CMT_CHK   ||
        return FamilyFlightCard{}, ErrFamilyPrecondition                                                             // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms the CPI-SI Family roster and 5-Block brief generator are ready.               : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsFamilyReady()`,  : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-2 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `FamilyModuleID`, `FamilySealed`, `FamilyFlightCard` & derived ALGO-02 V2 3rd key cleanly.                  : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; FamilyFlightCard commits live.     : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Blank seat query standby holds calmly at rest on `silas_oren`.             : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches unknown seats or anchors.  : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken 7-seat caliper or failed PreflightFamily locks Layer-2 closed.      : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key 1 Corinthians 4:21 (open:WEB) [C117.31[-0-00]]                                           : || [C.5] THIRD_REF ||
// ||   :   "What do you want? Shall I come to you with a rod, or in love and a spirit of gentleness?"                  : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
