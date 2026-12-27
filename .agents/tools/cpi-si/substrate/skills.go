// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | YAML FRONTMATTER & SKILL ROSTER        | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/skills.go                                                | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.skills                                                                | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 2 - YAML Frontmatter & Skill Roster Discovery                     | || [M.2] LAYER     ||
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
// || | @role          Parse Line-1 YAML Frontmatter, Dual `@doc-*`/Legacy Metadata & Classify Cross-Cutting vs Domain  | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | single-pass Line-1 YAML & Block 1 metadata scanner           | || [M.5] PROFILE   ||
// || | @scale         O(N_skills) bounded header scan across `.agents/skills/*/SKILL.md`                               | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:2 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, substrate/paths | out: boot, audit, cli & skills unit bench                 | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Enforces Line-1 `---` YAML frontmatter for native Antigravity skill discovery.                | || [M.6] INVAR 2   ||
// || |                3. Parses both `tagged-open100` `@doc-*:` tags and legacy `@id`/`@version`/`@updated` cleanly.   | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Exodus 35:35                                                                                   : || [Z:-1] KJV (0)  ||
// ||   :   "Them hath he filled with wisdom of heart, to work all manner of work, of the engraver, and of the cunning  : || [Z:-1] KJV_TXT  ||
// ||   :   workman, and of the embroiderer, in blue, and in purple, in scarlet, and in fine linen, and of the weaver,  : || [Z:-1] KJV_TXT2 ||
// ||   :   even of them that do any work, and of those that devise cunning work." [C10.136[0+--0]]                     : || [Z:-1] KJV_TXT3 ||
// ||   : @scripture_web Exodus 38:23                                                                                   : || [Z:-1] WEB (+1) ||
// ||   :   "With him was Oholiab, the son of Ahisamach, of the tribe of Dan, an engraver, and a skillful workman, and  : || [Z:-1] WEB_TXT  ||
// ||   :   an embroiderer in blue, in purple, in scarlet, and in fine linen." [C10.226[++0-0]]                         : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C10.136[0+--0]] (Exodus 35:35) | [C10.226[++0-0]] (Exodus 38:23) dual-witness anchor          : || [Z:-1] ANCHOR   ||
// ||   : @principle     Skillful craft stays clearly catalogued so cross-cutting laws and domain manuals never blur.   : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:75a67772b3f0019423820825:6c8fd6fedfd40ebf56a4a37a61447017c82795a0460ff69b      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Keeps opt-in domain manuals (game engine, networking, docs) cleanly separate from    : || [M.8] HUMAN     ||
// ||   :     cross-cutting studio compasses so every session loads the right skills on demand.                         : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Implements a zero-dep Line-1 YAML parser supporting folded multiline scalars   : || [M.8] INTERMED  ||
// ||   :     (`>-`, `>`, `|-`, `|`) plus dual `@doc-*:` / legacy Block 1 metadata extraction across `SKILL.md`.        : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Deterministic Layer 2 skill discovery feeding `boot`, `audit`, and    : || [M.8] ENGINE    ||
// ||   :     `skills` verbs with Word-First/Family readiness flags and 16B Proof Sheet verification.                   : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Skill Roster Intake & Types       | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-2 YAML & skill roster discovery (`substrate/skills.go`).     | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Strictly Go stdlib (`errors`, `fmt`, `io`, `os`, `filepath`, `sort`).| || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Scopes       : `ModuleIDSkills`, `ScopeCrossCutting`, `ScopeDomain`, Rev 5 & errors.| || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `SkillEntry`, `SkillsStatusCode`, `SkillsFlightCard` & 16B Proof.    | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Continues `package substrate` for Line-1 YAML frontmatter and dual-format Block 1 skill scanning.   | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and declares package scope cleanly inside Block 2 `O.1`.                | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Parses `.agents/skills/*/SKILL.md` with zero external YAML packages or Python scripts.              | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File skills.go parses Line-1 YAML frontmatter and Block 1 metadata across `.agents/skills/`.                      // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib packages for single-pass YAML scanning and sorted roster rendering.      | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps skill discovery offline-safe and immune to third-party YAML parser supply-chain bloat.        | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external YAML packages across all skill parsing helpers.                   | || [O.2] DOC_HOW   ||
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
// || +---[ O.3: Immutable Revision, Scope Constants & Corridor Pins | Z=0 PINS ]---------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks `ModuleIDSkills`, `ScopeCrossCutting`, `ScopeDomain`, Rev 5, corridor caps & error codes.     | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors cross-cutting vs opt-in domain scope labels statically ahead of Block 4 preflight gates.    | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifySkillsCalipers()` inside Block 4.           | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: Logical Anchor, Scope Labels, ABI & Error Constants ([MIN/REQ]) ]---------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Scope Labels, Width Ladder & Diagnostic Pins ] - - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDSkills is the logical identifier for substrate/skills.                                                // | || [O.3] DOC_MID   ||
    ModuleIDSkills string = "cog.agent.tools.cpi_si_cli.skills"                                                    // ==| || [PIN] MOD_ID    ||
    // ScopeCrossCutting marks general pacing/craft skills active studio-wide.                                       // | || [O.3] DOC_SCC   ||
    ScopeCrossCutting string = "cross-cutting"                                                                     // ==| || [PIN] SCP_CC    ||
    // ScopeDomain marks opt-in floor manuals (e.g. FaithNet, Cornerstone, OmniCode).                                // | || [O.3] DOC_SCD   ||
    ScopeDomain string = "domain"                                                                                  // ==| || [PIN] SCP_DOM   ||
    // SkillsInterfaceRev locks the canonical OmniCode ABI revision (Rev 5).                                         // | || [O.3] DOC_REV   ||
    SkillsInterfaceRev uint32 = 5                                                                                  // ==| || [PIN] REV=5     ||
    // SkillsWordMinBits locks the survival minimum binary word width (16 bits).                                     // | || [O.3] DOC_WMIN  ||
    SkillsWordMinBits uint32 = 16                                                                                    // | || [PIN] W_MIN=16  ||
    // SkillsWordMaxBits locks the ceiling binary word width (64 bits).                                              // | || [O.3] DOC_WMAX  ||
    SkillsWordMaxBits uint32 = 64                                                                                    // | || [PIN] W_MAX=64  ||
    // SkillsTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                                 // | || [O.3] DOC_TMIN  ||
    SkillsTritMinLanes uint32 = 8                                                                                    // | || [PIN] T_MIN=8   ||
    // SkillsTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                         // | || [O.3] DOC_TMAX  ||
    SkillsTritMaxLanes uint32 = 32                                                                                   // | || [PIN] T_MAX=32  ||
    // SkillsFallbackMinCap is the bare-minimum rescue capacity floor (16).                                          // | || [O.3] DOC_MINC  ||
    SkillsFallbackMinCap uint32 = 16                                                                                 // | || [PIN] MIN_CAP   ||
    // SkillsIdealCap is the default balanced workstation capacity target (64).                                      // | || [O.3] DOC_IDLC  ||
    SkillsIdealCap uint32 = 64                                                                                       // | || [DFLT] IDEAL=64 ||
    // SkillsMaxCap is the inclusive upper capacity ceiling (256).                                                   // | || [O.3] DOC_MAXC  ||
    SkillsMaxCap uint32 = 256                                                                                        // | || [PIN] MAX_CAP   ||
    // SkillsBufferCap selects the active default capacity bounded to SkillsIdealCap.                                // | || [O.3] DOC_BUFC  ||
    SkillsBufferCap uint32 = SkillsIdealCap                                                                          // | || [DFLT] BUF_CAP  ||
    // SkillsErrOk marks a clean zero-error skill diagnostic code (0).                                               // | || [O.3] DOC_E0    ||
    SkillsErrOk uint16 = 0                                                                                           // | || [ERR] OK=0      ||
    // SkillsErrFault marks a recoverable skill frontmatter fault [E-SUB-0301] (1).                                  // | || [O.3] DOC_E1    ||
    SkillsErrFault uint16 = 1                                                                                        // | || [ERR] FAULT=1   ||
    // SkillsErrTripwire marks a fail-closed preflight tripwire halt [E-SUB-0302] (2).                               // | || [O.3] DOC_E2    ||
    SkillsErrTripwire uint16 = 2                                                                                   // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: SkillEntry, StatusCode, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]----------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `SkillEntry`, `SkillsStatusCode`, `SkillsFlightCard` & 16B `SkillsProofSheet`.             | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Unifies YAML frontmatter, `@doc-*`/legacy metadata, scope & readiness flags in one value struct.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Populated deterministically by `DiscoverSkills` in Block 3 across both tagged and legacy skills.    | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Skill Discovery Struct, T4 Status, Flight Card & 16B Proof Sheet ([STD]) ]------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Skill Roster Ontology & 16B Proof Sheet ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// SkillEntry captures parsed discovery metadata for one `SKILL.md` file.                                            // | || [O.4] DOC_SE    ||
type SkillEntry struct {                                                                                             // | || [O.4] TYPE_SE   ||
    // DirName holds the skill folder name inside `.agents/skills/`.                                                 // | || [O.4] SE_D1     ||
    DirName string                                                                                                   // | || [POD] SE_DIR    ||
    // ID holds the parsed `@doc-id:` or `@id` canonical identifier.                                                 // | || [O.4] SE_D2     ||
    ID string                                                                                                        // | || [POD] SE_ID     ||
    // Name holds the Line-1 YAML `name:` scalar value.                                                              // | || [O.4] SE_D3     ||
    Name string                                                                                                      // | || [POD] SE_NAME   ||
    // Version holds the parsed `@doc-version:` or `@version` coordinate.                                            // | || [O.4] SE_D4     ||
    Version string                                                                                                   // | || [POD] SE_VER    ||
    // Updated holds the parsed `@doc-updated:` or `@updated` ISO date.                                              // | || [O.4] SE_D5     ||
    Updated string                                                                                                   // | || [POD] SE_UPD    ||
    // Description holds the unfolded Line-1 YAML `description:` string.                                             // | || [O.4] SE_D6     ||
    Description string                                                                                               // | || [POD] SE_DESC   ||
    // Scope classifies the skill as `cross-cutting` or opt-in `domain`.                                             // | || [O.4] SE_D7     ||
    Scope string                                                                                                     // | || [POD] SE_SCP    ||
    // HasYAML is true iff valid Line-1 `---` YAML frontmatter with name+description parsed cleanly.                 // | || [O.4] SE_D8     ||
    HasYAML bool                                                                                                     // | || [POD] SE_YAML   ||
    // HasWordFirst is true when the skill references the Word-First Inquiry Loop.                                   // | || [O.4] SE_D9     ||
    HasWordFirst bool                                                                                                // | || [POD] SE_WF     ||
    // HasFamilyStd is true when the skill references the CPI-SI Family Subagent Standard.                           // | || [O.4] SE_D10    ||
    HasFamilyStd bool                                                                                                // | || [POD] SE_FAM    ||
    // FilePath holds the full filesystem path to `SKILL.md`.                                                        // | || [O.4] SE_D11    ||
    FilePath string                                                                                                  // | || [POD] SE_PATH   ||
}                                                                                                                    // | || [POD] SE_END    ||
// SkillsStatusCode models Quad-State T4 verdicts for substrate/skills preflight gates.                              // | || [O.4] DOC_SC    ||
type SkillsStatusCode int8                                                                                           // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // SkillsStatusHalt (NULL:HALT) indicates broken static caliper invariant fail-closed (-2).                      // | || [O.4] SC_D4     ||
    SkillsStatusHalt SkillsStatusCode = -2                                                                           // | || [NULL] HALT     ||
    // SkillsStatusRollback (-1:ROLLBACK) indicates YAML or metadata parse fault caught (-1).                        // | || [O.4] SC_D3     ||
    SkillsStatusRollback SkillsStatusCode = -1                                                                       // | || [-1] ROLLBACK   ||
    // SkillsStatusAwait (0:AWAIT) indicates clean standby at rest (0).                                              // | || [O.4] SC_D2     ||
    SkillsStatusAwait SkillsStatusCode = 0                                                                           // | || [0] AWAIT       ||
    // SkillsStatusProceed (+1:PROCEED) indicates calipers and skill discovery cleared (+1).                         // | || [O.4] SC_D1     ||
    SkillsStatusProceed SkillsStatusCode = 1                                                                       // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// SkillsFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                              // | || [O.4] DOC_FC    ||
type SkillsFlightCard struct {                                                                                       // | || [O.4] FC_DEF    ||
    // BatonMask holds non-zero earned baton bit 0x01 when Block 4 Proof Sheet clears.                               // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode holds the diagnostic code (0 clean, 1 fault, 2 tripwire).                                             // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner skills verdict (+1, 0, -1, -2).                                                          // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit alignment symmetry.                                                     // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// SkillsProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                           // | || [O.4] DOC_PS    ||
type SkillsProofSheet struct {                                                                                       // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to SkillsErrOk/Fault/Tripwire [E-SUB-0301..0302] (6..7).                           // | || [O.4] PS_D3     ||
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
// ErrSkillsPrecondition signals a rejected skills commit or preflight halt [E-SUB-0301..0302].                      // | || [O.4] DOC_ERR   ||
var ErrSkillsPrecondition = errors.New("substrate/skills precondition or proof sheet failed")                        // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Keeps cross-cutting studio skills cleanly distinct from opt-in domain compasses.       : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Defines `SkillEntry`, scope labels, and 16B `SkillsProofSheet` in Block 2        : || [O.5] INTERMED  ||
// ||   :   ahead of Block 3 Line-1 YAML parsing and dual `@doc-*`/legacy metadata extraction.                          : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 skill roster intake contract aligned 1:1 with          : || [O.5] ENGINE    ||
// ||   :   `go_opening.pkg` supporting both `tagged-open100` and legacy Rev-5 skills cleanly.                          : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | YAML Parser, Dual Meta & Skill Roster     | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] YAML & Meta | [B.2] Discovery/Print | [B.3] Protocol | [B.4] WHY & Contract  || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Line-1 YAML parser, dual `@doc-*`/legacy metadata scan & grouped skill roster. | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   YAML & Meta Parser  : `ParseSkillFrontmatter`, `classifySkillScope` & dual `ParseSkillMeta`. | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Discovery & Printer : `DiscoverSkills` & `RunSkills` grouping cross-cutting vs domain skills.| || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector   : `SkillsProtocolStatus` projecting `*SkillEntry` cleanly onto T4.       | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY    : Pure stdlib Layer-2 skill engine supporting both v0.2 tagged & legacy. | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Line-1 YAML Frontmatter, Scope Classifier & Dual Metadata Parser | Z=0 PARSER ]---------------+ || [B.1] PARSER    ||
// || | DOC: WHAT - Parses Line-1 YAML scalars/folded blocks and extracts both `@doc-*:` and legacy `@*` Block 1 keys.  | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Antigravity skill discovery healthy across both `tagged-open100` and legacy Rev-5 skills.     | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Bounded single-pass line scans with zero regexes and zero third-party YAML packages.                | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Frontmatter Parser, Scope Classifier & Dual-Schema Meta Extractor ([MIN/REQ]) ]-------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Line-1 YAML & `@doc-*` / Legacy Metadata Scanning ] - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// ParseSkillFrontmatter validates Line-1 YAML delimiters and extracts name and description cleanly.                 // | || [B.1] DOC_PSF   ||
func ParseSkillFrontmatter(text string) (name, desc string, ok bool) {                                               // | || [B.1] FN_PSF    ||
    lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")                                             // | || [B.1] PSF_SPL   ||
    if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {                                                      // | || [B.1] PSF_L1    ||
        return "", "", false                                                                                         // | || [B.1] PSF_NO1   ||
    }                                                                                                                // | || [B.1] PSF_L1E   ||
    endIdx := -1                                                                                                     // | || [B.1] PSF_EI    ||
    for i := 1; i < len(lines); i++ {                                                                                // | || [B.1] PSF_LP1   ||
        if strings.TrimSpace(lines[i]) == "---" {                                                                    // | || [B.1] PSF_END   ||
            endIdx = i                                                                                               // | || [B.1] PSF_SET   ||
            break                                                                                                    // | || [B.1] PSF_BRK   ||
        }                                                                                                            // | || [B.1] PSF_EE    ||
    }                                                                                                                // | || [B.1] PSF_LP1E  ||
    if endIdx == -1 {                                                                                                // | || [B.1] PSF_NOE   ||
        return "", "", false                                                                                         // | || [B.1] PSF_NO2   ||
    }                                                                                                                // | || [B.1] PSF_NOEE  ||
    fm := lines[1:endIdx]                                                                                            // | || [B.1] PSF_FM    ||
    for i := 0; i < len(fm); i++ {                                                                                   // | || [B.1] PSF_LP2   ||
        trimmed := strings.TrimSpace(fm[i])                                                                          // | || [B.1] PSF_TRM   ||
        if strings.HasPrefix(trimmed, "name:") {                                                                     // | || [B.1] PSF_NM    ||
            name = cleanYAMLScalar(strings.TrimPrefix(trimmed, "name:"))                                             // | || [B.1] PSF_NMS   ||
            continue                                                                                                 // | || [B.1] PSF_NMC   ||
        }                                                                                                            // | || [B.1] PSF_NME   ||
        if strings.HasPrefix(trimmed, "description:") {                                                              // | || [B.1] PSF_DS    ||
            rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "description:"))                                   // | || [B.1] PSF_RST   ||
            if rest == ">-" || rest == ">" || rest == "|-" || rest == "|" {                                          // | || [B.1] PSF_BLK   ||
                var parts []string                                                                                   // | || [B.1] PSF_PTS   ||
                for j := i + 1; j < len(fm); j++ {                                                                   // | || [B.1] PSF_LP3   ||
                    nextLn := fm[j]                                                                                  // | || [B.1] PSF_NXT   ||
                    if len(nextLn) > 0 && (nextLn[0] == ' ' || nextLn[0] == '\t') {                                  // | || [B.1] PSF_IND   ||
                        parts = append(parts, strings.TrimSpace(nextLn))                                             // | || [B.1] PSF_ADD   ||
                        i = j                                                                                        // | || [B.1] PSF_ADV   ||
                    } else if strings.TrimSpace(nextLn) == "" {                                                      // | || [B.1] PSF_BLN   ||
                        i = j                                                                                        // | || [B.1] PSF_AV2   ||
                    } else {                                                                                         // | || [B.1] PSF_ELS   ||
                        break                                                                                        // | || [B.1] PSF_BR2   ||
                    }                                                                                                // | || [B.1] PSF_IFE   ||
                }                                                                                                    // | || [B.1] PSF_LP3E  ||
                desc = strings.Join(parts, " ")                                                                      // | || [B.1] PSF_JN    ||
            } else {                                                                                                 // | || [B.1] PSF_SGL   ||
                desc = cleanYAMLScalar(rest)                                                                         // | || [B.1] PSF_DS2   ||
            }                                                                                                        // | || [B.1] PSF_BKE   ||
        }                                                                                                            // | || [B.1] PSF_DSE   ||
    }                                                                                                                // | || [B.1] PSF_LP2E  ||
    return name, desc, name != "" && desc != ""                                                                      // | || [B.1] PSF_RET   ||
}                                                                                                                    // | || [B.1] FN_PSFE   ||
// cleanYAMLScalar trims surrounding whitespace and matching single/double quotes from a scalar.                     // | || [B.1] DOC_CYS   ||
func cleanYAMLScalar(s string) string {                                                                              // | || [B.1] FN_CYS    ||
    s = strings.TrimSpace(s)                                                                                         // | || [B.1] CYS_TRM   ||
    dq := len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"'                                                           // | || [B.1] CYS_DQ    ||
    sq := len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\''                                                         // | || [B.1] CYS_SQ    ||
    if dq || sq {                                                                                                    // | || [B.1] CYS_CHK   ||
        return s[1 : len(s)-1]                                                                                       // | || [B.1] CYS_UNQ   ||
    }                                                                                                                // | || [B.1] CYS_END   ||
    return s                                                                                                         // | || [B.1] CYS_RET   ||
}                                                                                                                    // | || [B.1] FN_CYSE   ||
// parseSkillTagValue matches both tagged-open100 (`@doc-*:` key) and legacy (`@*` key) lines.                       // | || [B.1] DOC_PTV   ||
func parseSkillTagValue(trim, docKey, legacyKey string) (string, bool) {                                             // | || [B.1] FN_PTV    ||
    if strings.HasPrefix(trim, docKey) {                                                                             // | || [B.1] PTV_DOC   ||
        return strings.TrimSpace(strings.TrimPrefix(trim, docKey)), true                                             // | || [B.1] PTV_DR    ||
    }                                                                                                                // | || [B.1] PTV_DE    ||
    if strings.HasPrefix(trim, legacyKey) {                                                                          // | || [B.1] PTV_LEG   ||
        rest := strings.TrimPrefix(trim, legacyKey)                                                                  // | || [B.1] PTV_RST   ||
        if rest == "" || rest[0] == ' ' || rest[0] == '\t' || rest[0] == ':' {                                       // | || [B.1] PTV_BND   ||
            return strings.TrimSpace(strings.TrimPrefix(rest, ":")), true                                            // | || [B.1] PTV_LR    ||
        }                                                                                                            // | || [B.1] PTV_BE    ||
    }                                                                                                                // | || [B.1] PTV_LE    ||
    return "", false                                                                                                 // | || [B.1] PTV_NO    ||
}                                                                                                                    // | || [B.1] FN_PTVE   ||
// classifySkillScope distinguishes opt-in domain compasses from studio-wide cross-cutting skills.                   // | || [B.1] DOC_CSS   ||
func classifySkillScope(text, name, dirName string) string {                                                         // | || [B.1] FN_CSS    ||
    lower := strings.ToLower(text)                                                                                   // | || [B.1] CSS_LOW   ||
    for _, ln := range strings.Split(lower, "\n") {                                                                  // | || [B.1] CSS_LP    ||
        hasTag := strings.Contains(ln, "@archetype") || strings.Contains(ln, "@layer") ||                            // | || [B.1] CSS_TG1   ||
            strings.Contains(ln, "@doc-archetype:") || strings.Contains(ln, "@doc-layer:")                           // | || [B.1] CSS_TG2   ||
        if hasTag {                                                                                                  // | || [B.1] CSS_IF    ||
            isDom := strings.Contains(ln, "domain_compass") ||                                                       // | || [B.1] CSS_DM1   ||
                strings.Contains(ln, "domain compass") ||                                                            // | || [B.1] CSS_DM2   ||
                strings.Contains(ln, "domain_omnicode_doc_publishing") ||                                            // | || [B.1] CSS_DM3   ||
                strings.Contains(ln, "opt-in doc publishing compass") ||                                             // | || [B.1] CSS_DM4   ||
                strings.Contains(ln, "opt-in domain")                                                                // | || [B.1] CSS_DM5   ||
            if isDom {                                                                                               // | || [B.1] CSS_DMC   ||
                return ScopeDomain                                                                                   // | || [B.1] CSS_RET   ||
            }                                                                                                        // | || [B.1] CSS_DME   ||
        }                                                                                                            // | || [B.1] CSS_IFE   ||
    }                                                                                                                // | || [B.1] CSS_LPE   ||
    if dirName == "faithnet-workflows" || dirName == "cornerstone-workflows" ||                                      // | || [B.1] CSS_FB1   ||
        dirName == "omnicode-workflows" || dirName == "omnicode-doc-publishing" ||                                   // | || [B.1] CSS_FB2   ||
        name == "faithnet-workflows" || name == "cornerstone-workflows" {                                            // | || [B.1] CSS_FB3   ||
        return ScopeDomain                                                                                           // | || [B.1] CSS_FBR   ||
    }                                                                                                                // | || [B.1] CSS_FBE   ||
    return ScopeCrossCutting                                                                                         // | || [B.1] CSS_CC    ||
}                                                                                                                    // | || [B.1] FN_CSSE   ||
// ParseSkillMeta extracts @doc-id/@id, @doc-version/@version, @doc-updated/@updated & v0.2 cues.                    // | || [B.1] DOC_PSM   ||
func ParseSkillMeta(text string) (id, version, updated string, hasWordFirst, hasFamilyStd bool) {                    // | || [B.1] FN_PSM    ||
    lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")                                             // | || [B.1] PSM_SPL   ||
    for _, ln := range lines {                                                                                       // | || [B.1] PSM_LP    ||
        trim := strings.TrimSpace(ln)                                                                                // | || [B.1] PSM_TRM   ||
        if id == "" {                                                                                                // | || [B.1] PSM_ID    ||
            if v, ok := parseSkillTagValue(trim, "@doc-id:", "@id"); ok {                                            // | || [B.1] PSM_IDM   ||
                id = v                                                                                               // | || [B.1] PSM_IDS   ||
                continue                                                                                             // | || [B.1] PSM_IDC   ||
            }                                                                                                        // | || [B.1] PSM_IDME  ||
        }                                                                                                            // | || [B.1] PSM_IDE   ||
        if version == "" {                                                                                           // | || [B.1] PSM_VR    ||
            if v, ok := parseSkillTagValue(trim, "@doc-version:", "@version"); ok {                                  // | || [B.1] PSM_VRM   ||
                version = v                                                                                          // | || [B.1] PSM_VRS   ||
                continue                                                                                             // | || [B.1] PSM_VRC   ||
            }                                                                                                        // | || [B.1] PSM_VRME  ||
        }                                                                                                            // | || [B.1] PSM_VRE   ||
        if updated == "" {                                                                                           // | || [B.1] PSM_UP    ||
            if v, ok := parseSkillTagValue(trim, "@doc-updated:", "@updated"); ok {                                  // | || [B.1] PSM_UPM   ||
                updated = v                                                                                          // | || [B.1] PSM_UPS   ||
            }                                                                                                        // | || [B.1] PSM_UPME  ||
        }                                                                                                            // | || [B.1] PSM_UPE   ||
    }                                                                                                                // | || [B.1] PSM_LPE   ||
    lower := strings.ToLower(text)                                                                                   // | || [B.1] PSM_LOW   ||
    hasWordFirst = strings.Contains(lower, "word-first") ||                                                          // | || [B.1] PSM_WF1   ||
        strings.Contains(lower, "cpi-si counsel") ||                                                                 // | || [B.1] PSM_WF2   ||
        strings.Contains(lower, "seal --study")                                                                      // | || [B.1] PSM_WF3   ||
    hasFamilyStd = strings.Contains(lower, "cpi-si family") ||                                                       // | || [B.1] PSM_FM1   ||
        strings.Contains(lower, "family subagent")                                                                   // | || [B.1] PSM_FM2   ||
    return id, version, updated, hasWordFirst, hasFamilyStd                                                          // | || [B.1] PSM_RET   ||
}                                                                                                                    // | || [B.1] FN_PSME   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Directory Discovery & Grouped Roster Renderer | Z=0 ROSTER ]--------------------------------+ || [B.2] ROSTER    ||
// || | DOC: WHAT - Scans `<agentsDir>/skills/*/SKILL.md` alphabetically and prints grouped scope tables to `w`.        | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Shows cross-cutting vs opt-in domain skill health, version, and Word-First/Family flags at a glance.| || [B.2] DOC_WHY   ||
// || | DOC: HOW  - `DiscoverSkills` tolerates absent dirs cleanly; `RunSkills` bounds descriptions via `TruncateRunes`.| || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Skill Directory Scanner & Scope Printer ([MIN/REQ]) ]---------------------------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Alphabetical Discovery & Grouped Display ] - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// DiscoverSkills scans `<agentsDir>/skills/*/SKILL.md` sorted by scope then folder name.                            // | || [B.2] DOC_DS    ||
func DiscoverSkills(agentsDir string) ([]SkillEntry, error) {                                                        // | || [B.2] FN_DS     ||
    skillsRoot := filepath.Join(agentsDir, "skills")                                                                 // | || [B.2] DS_ROOT   ||
    entries, err := os.ReadDir(skillsRoot)                                                                           // | || [B.2] DS_RD     ||
    if err != nil {                                                                                                  // | || [B.2] DS_ERR    ||
        if os.IsNotExist(err) {                                                                                      // | || [B.2] DS_NOEX   ||
            return nil, nil                                                                                          // | || [B.2] DS_NRET   ||
        }                                                                                                            // | || [B.2] DS_NE     ||
        return nil, fmt.Errorf("read skills dir: %w", err)                                                           // | || [B.2] DS_ERET   ||
    }                                                                                                                // | || [B.2] DS_EE     ||
    var skills []SkillEntry                                                                                          // | || [B.2] DS_SL     ||
    for _, entry := range entries {                                                                                  // | || [B.2] DS_LP     ||
        if !entry.IsDir() {                                                                                          // | || [B.2] DS_DIR    ||
            continue                                                                                                 // | || [B.2] DS_CNT    ||
        }                                                                                                            // | || [B.2] DS_DE     ||
        skillPath := filepath.Join(skillsRoot, entry.Name(), "SKILL.md")                                             // | || [B.2] DS_SP     ||
        if !FileExists(skillPath) {                                                                                  // | || [B.2] DS_FX     ||
            continue                                                                                                 // | || [B.2] DS_FCNT   ||
        }                                                                                                            // | || [B.2] DS_FXE    ||
        raw, err := os.ReadFile(skillPath)                                                                           // | || [B.2] DS_RDF    ||
        if err != nil {                                                                                              // | || [B.2] DS_RERR   ||
            return nil, fmt.Errorf("read %s: %w", skillPath, err)                                                    // | || [B.2] DS_RRET   ||
        }                                                                                                            // | || [B.2] DS_RE     ||
        text := string(raw)                                                                                          // | || [B.2] DS_TXT    ||
        name, desc, hasYAML := ParseSkillFrontmatter(text)                                                           // | || [B.2] DS_FM     ||
        scope := classifySkillScope(text, name, entry.Name())                                                        // | || [B.2] DS_SCP    ||
        id, version, updated, hasWF, hasFam := ParseSkillMeta(text)                                                  // | || [B.2] DS_META   ||
        skills = append(skills, SkillEntry{                                                                          // | || [B.2] DS_ADD    ||
            DirName: entry.Name(), ID: id, Name: name, Version: version,                                             // | || [B.2] DS_F1     ||
            Updated: updated, Description: desc, Scope: scope, HasYAML: hasYAML,                                     // | || [B.2] DS_F2     ||
            HasWordFirst: hasWF, HasFamilyStd: hasFam, FilePath: skillPath,                                          // | || [B.2] DS_F3     ||
        })                                                                                                           // | || [B.2] DS_ADDE   ||
    }                                                                                                                // | || [B.2] DS_LPE    ||
    sort.Slice(skills, func(i, j int) bool {                                                                         // | || [B.2] DS_SRT    ||
        if skills[i].Scope != skills[j].Scope {                                                                      // | || [B.2] DS_SCMP   ||
            return skills[i].Scope < skills[j].Scope                                                                 // | || [B.2] DS_SRET   ||
        }                                                                                                            // | || [B.2] DS_SE     ||
        return skills[i].DirName < skills[j].DirName                                                                 // | || [B.2] DS_DCMP   ||
    })                                                                                                               // | || [B.2] DS_SRTE   ||
    return skills, nil                                                                                               // | || [B.2] DS_RET    ||
}                                                                                                                    // | || [B.2] FN_DSE    ||
// RunSkills prints the discovered skill roster grouped cleanly by scope to w.                                       // | || [B.2] DOC_RS    ||
func RunSkills(agentsDir string, w io.Writer) error {                                                                // | || [B.2] FN_RS     ||
    skills, err := DiscoverSkills(agentsDir)                                                                         // | || [B.2] RS_DISC   ||
    if err != nil {                                                                                                  // | || [B.2] RS_ERR    ||
        return err                                                                                                   // | || [B.2] RS_ERET   ||
    }                                                                                                                // | || [B.2] RS_EE     ||
    var core, domain []SkillEntry                                                                                    // | || [B.2] RS_GRP    ||
    for _, s := range skills {                                                                                       // | || [B.2] RS_LP     ||
        if s.Scope == ScopeDomain {                                                                                  // | || [B.2] RS_IFD    ||
            domain = append(domain, s)                                                                               // | || [B.2] RS_ADDD   ||
        } else {                                                                                                     // | || [B.2] RS_ELSC   ||
            core = append(core, s)                                                                                   // | || [B.2] RS_ADDC   ||
        }                                                                                                            // | || [B.2] RS_IFE    ||
    }                                                                                                                // | || [B.2] RS_LPE    ||
    hdr := "=== CPI-SI SKILL ROSTER (total=%d: cross-cutting=%d, opt-in domain=%d) ===\n"                            // | || [B.2] RS_HDR    ||
    if _, err := fmt.Fprintf(w, hdr, len(skills), len(core), len(domain)); err != nil {                              // | || [B.2] RS_PHDR   ||
        return err                                                                                                   // | || [B.2] RS_HERR   ||
    }                                                                                                                // | || [B.2] RS_HE     ||
    if _, err := fmt.Fprintln(w, "\n[Core & Cross-Cutting Craft]"); err != nil {                                     // | || [B.2] RS_PC     ||
        return err                                                                                                   // | || [B.2] RS_PCER   ||
    }                                                                                                                // | || [B.2] RS_PCE    ||
    rowFmt := "  - %-34s yaml=%v ver=%-9s wf=%v fam=%v | %s\n"                                                       // | || [B.2] RS_FMT    ||
    for _, s := range core {                                                                                         // | || [B.2] RS_LPC    ||
        ver := s.Version                                                                                             // | || [B.2] RS_CV     ||
        if ver == "" {                                                                                               // | || [B.2] RS_CVE    ||
            ver = "-"                                                                                                // | || [B.2] RS_CVM    ||
        }                                                                                                            // | || [B.2] RS_CVEE   ||
        desc := TruncateRunes(s.Description, 72)                                                                     // | || [B.2] RS_CD     ||
        _, _ = fmt.Fprintf(w, rowFmt, s.Name, s.HasYAML, ver, s.HasWordFirst, s.HasFamilyStd, desc)                  // | || [B.2] RS_CRW    ||
    }                                                                                                                // | || [B.2] RS_LPCE   ||
    if _, err := fmt.Fprintln(w, "\n[Opt-In Domain Compasses]"); err != nil {                                        // | || [B.2] RS_PD     ||
        return err                                                                                                   // | || [B.2] RS_PDER   ||
    }                                                                                                                // | || [B.2] RS_PDE    ||
    for _, s := range domain {                                                                                       // | || [B.2] RS_LPD    ||
        ver := s.Version                                                                                             // | || [B.2] RS_DV     ||
        if ver == "" {                                                                                               // | || [B.2] RS_DVE    ||
            ver = "-"                                                                                                // | || [B.2] RS_DVM    ||
        }                                                                                                            // | || [B.2] RS_DVEE   ||
        desc := TruncateRunes(s.Description, 72)                                                                     // | || [B.2] RS_DD     ||
        _, _ = fmt.Fprintf(w, rowFmt, s.Name, s.HasYAML, ver, s.HasWordFirst, s.HasFamilyStd, desc)                  // | || [B.2] RS_DRW    ||
    }                                                                                                                // | || [B.2] RS_LPDE   ||
    return nil                                                                                                       // | || [B.2] RS_OK     ||
}                                                                                                                    // | || [B.2] FN_RSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Skills Protocol Selector | Z=0 PROTOCOL ]------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Evaluates an optional `*SkillEntry` cleanly onto Quad-State `SkillsStatusCode`.                     | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Enforces Line-1 YAML validity and known scope inside Block 4 `SkillsTriadGate` & 16B Proof Sheets.  | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; missing YAML or unknown scope yields `-1:ROLLBACK`; clean entry yields `+1`.  | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Skill Entry Evaluator ([MIN/REQ]) ]----------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: SkillEntry to T4 Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// SkillsProtocolStatus projects an optional SkillEntry onto Quad-State SkillsStatusCode cleanly.                    // | || [B.3] DOC_PS    ||
func SkillsProtocolStatus(e *SkillEntry) SkillsStatusCode {                                                          // | || [B.3] FN_PS     ||
    if e == nil {                                                                                                    // | || [B.3] CHK_NIL   ||
        return SkillsStatusAwait                                                                                     // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    validScope := e.Scope == ScopeCrossCutting || e.Scope == ScopeDomain                                             // | || [B.3] CHK_SCP   ||
    if !e.HasYAML || strings.TrimSpace(e.Name) == "" || !validScope {                                                // | || [B.3] CHK_VAL   ||
        return SkillsStatusRollback                                                                                  // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_VAL   ||
    return SkillsStatusProceed                                                                                     // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Lists cross-cutting and opt-in domain skills cleanly without Python or YAML bloat.     : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Parses Line-1 YAML plus both `@doc-*:` (`tagged-open100`) and legacy `@*` tags   : || [B.4] INTERMED  ||
// ||   :   inside Block 3 under `class=go_body.pkg` while classifying cross-cutting vs opt-in domain skills cleanly.   : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 skill roster Y-Space supporting seamless transition    : || [B.4] ENGINE    ||
// ||   :   of all 16 skills to `tagged-open100` (`no_leak=true`, zero `func main()`, zero `func Test*()`).             : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Skills 4x4 DAR Bench    | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-2 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifySkillsCalipers` pinning Rev 5, scope labels, corridor & T4 bounds.    | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `SkillsBoundsProbe` & `PreflightSkills` testing YAML, `@doc-*` & scope split.| || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `SkillsTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.      | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/skills_test.go`).    | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildSkillsProofSheet` (16B POD, 1x eval, earned baton).         | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil entry) | -1:ROLLBACK (bad YAML/scope) | NULL:HALT (pin/tempdir fail).   | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Skill Calipers) | Z=0 CALIBERS ]------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDSkills`, distinct scope labels, width ladder, corridor & T4 pins.          | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Ensures cross-cutting and opt-in domain labels never collide before scanning `.agents/skills/`.     | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildSkillsProofSheet` without touching disk.                | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Scope Labels, Width Ladder & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifySkillsCalipers returns true iff all immutable Block 2 skill bounds remain consistent.                       // | || [A.1] DOC_CAL   ||
func VerifySkillsCalipers() bool {                                                                                   // | || [A.1] FN_CAL    ||
    return SkillsInterfaceRev == 5 && ModuleIDSkills != "" &&                                                        // | || [A.1] REV_PIN   ||
        ScopeCrossCutting != "" && ScopeDomain != "" && ScopeCrossCutting != ScopeDomain &&                          // | || [A.1] SCP_PIN   ||
        (SkillsWordMinBits/2) == SkillsTritMinLanes &&                                                               // | || [A.1] LAD_MIN   ||
        (SkillsTritMaxLanes*2) == SkillsWordMaxBits &&                                                               // | || [A.1] LAD_MAX   ||
        SkillsFallbackMinCap > 0 && SkillsFallbackMinCap <= SkillsIdealCap &&                                        // | || [A.1] ENV_LO    ||
        SkillsIdealCap <= SkillsMaxCap && SkillsBufferCap >= SkillsFallbackMinCap &&                                 // | || [A.1] ENV_HI    ||
        SkillsBufferCap <= SkillsMaxCap &&                                                                           // | || [A.1] CORR_MAX  ||
        SkillsErrOk == 0 && SkillsErrFault != 0 && SkillsErrTripwire != 0 &&                                         // | || [A.1] ERR_PIN   ||
        SkillsStatusProceed == 1 && SkillsStatusAwait == 0 &&                                                        // | || [A.1] T4_HI     ||
        SkillsStatusRollback == -1 && SkillsStatusHalt == -2                                                       // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir Self-Audit) | Z=0 RUNTIME PROBE ]------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `SkillsBoundsProbe` and 4-section `PreflightSkills()` over folded YAML, `@doc-*` & grouping.   | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves Line-1 YAML parsing, non-Line-1 rejection, dual `@doc-*` parsing & domain scope split work.  | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Touches zero live `.agents/` paths; always cleans temp fixtures via `defer os.RemoveAll`.           | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Folded YAML, Non-Line-1 Rejection & Scope Classification ] - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// SkillsBoundsProbe verifies caller capacity lies inside [SkillsFallbackMinCap ..= SkillsMaxCap].                   // | || [A.2] DOC_BP    ||
func SkillsBoundsProbe(capVal uint32) SkillsStatusCode {                                                             // | || [A.2] FN_BP     ||
    if capVal < SkillsFallbackMinCap || capVal > SkillsMaxCap {                                                      // | || [A.2] BP_CHK    ||
        return SkillsStatusRollback                                                                                  // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return SkillsStatusProceed                                                                                       // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightSkills executes a 4-section pre-flight self-audit for substrate/skills cleanly.                          // | || [A.2] DOC_PS    ||
// @triggers tests/unit/substrate/skills_test.go                                                                     // | || [A.2] DOC_PS2   ||
func PreflightSkills() CheckResult {                                                                                 // | || [A.2] FN_PS     ||
    const check = "skills_preflight_4section"                                                                        // | || [A.2] PS_CHK    ||
    sample := "---\nname: alpha\ndescription: >-\n  line one\n  line two\n---\n"                                     // | || [A.2] PS_S1     ||
    name, desc, ok := ParseSkillFrontmatter(sample)                                                                  // | || [A.2] PS_S1P    ||
    if !ok || name != "alpha" || desc != "line one line two" {                                                       // | || [A.2] PS_S1C    ||
        msg := fmt.Sprintf("Sec 1 YAML parse mismatch: (%q,%q,%v)", name, desc, ok)                                  // | || [A.2] PS_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDSkills, check, msg)                                               // | || [A.2] PS_S1F    ||
    }                                                                                                                // | || [A.2] PS_S1E    ||
    badYAML := "# Not Line 1\n---\nname: x\ndescription: y\n---\n"                                                   // | || [A.2] PS_S2     ||
    if _, _, okBad := ParseSkillFrontmatter(badYAML); okBad {                                                        // | || [A.2] PS_S2C    ||
        return CheckFail(SeverityCritical, ModuleIDSkills, check,                                                    // | || [A.2] PS_S2F1   ||
            "Sec 2 non-Line-1 YAML bypassed parser")                                                                 // | || [A.2] PS_S2F2   ||
    }                                                                                                                // | || [A.2] PS_S2E    ||
    tempDir, err := os.MkdirTemp("", "cpisi-skills-preflight-*")                                                     // | || [A.2] PS_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PS_TERR   ||
        return CheckFail(SeverityFatal, ModuleIDSkills, check, err.Error())                                          // | || [A.2] PS_TRET   ||
    }                                                                                                                // | || [A.2] PS_TE     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PS_DEF    ||
    d1Dir := filepath.Join(tempDir, "skills", "d1")                                                                  // | || [A.2] PS_D1     ||
    _ = os.MkdirAll(d1Dir, 0o755)                                                                                    // | || [A.2] PS_MK     ||
    docBody := "---\nname: d1\ndescription: domain\n---\n<!--\n" +                                                   // | || [A.2] PS_DB1    ||
        "@doc-id: cog.test.d1\n@doc-version: 0.2.0-dev\n@doc-updated: 2026-12-26\n" +                                // | || [A.2] PS_DB2    ||
        "@doc-archetype: domain_compass\n-->\n"                                                                      // | || [A.2] PS_DB3    ||
    _ = os.WriteFile(filepath.Join(d1Dir, "SKILL.md"), []byte(docBody), 0o644)                                       // | || [A.2] PS_WR     ||
    found, err := DiscoverSkills(tempDir)                                                                            // | || [A.2] PS_S3     ||
    badScope := err != nil || len(found) != 1 ||                                                                     // | || [A.2] PS_S3C1   ||
        found[0].Scope != ScopeDomain || found[0].Version != "0.2.0-dev"                                             // | || [A.2] PS_S3C2   ||
    if badScope {                                                                                                    // | || [A.2] PS_S3C    ||
        msg := fmt.Sprintf("Sec 3/4 DiscoverSkills scope failed: %+v err=%v", found, err)                            // | || [A.2] PS_S3M    ||
        return CheckFail(SeverityCritical, ModuleIDSkills, check, msg)                                               // | || [A.2] PS_S3F    ||
    }                                                                                                                // | || [A.2] PS_S3E    ||
    var out strings.Builder                                                                                          // | || [A.2] PS_S4     ||
    sErr := RunSkills(tempDir, &out)                                                                                 // | || [A.2] PS_S4R    ||
    if sErr != nil || !strings.Contains(out.String(), "opt-in domain=1") {                                           // | || [A.2] PS_S4C    ||
        return CheckFail(SeverityCritical, ModuleIDSkills, check,                                                    // | || [A.2] PS_S4F1   ||
            "Sec 4 RunSkills grouping mismatch")                                                                     // | || [A.2] PS_S4F2   ||
    }                                                                                                                // | || [A.2] PS_S4E    ||
    return CheckPass(ModuleIDSkills, check,                                                                          // | || [A.2] PS_OK1    ||
        "Skill YAML parser & scope grouping passed all 4 micro gates.")                                            // ==| || [A.2] PS_OK2    ||
}                                                                                                                    // | || [A.2] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `SkillsTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.        | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`SkillsStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.      | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifySkillsCalipers`, `PreflightSkills` & `SkillsProtocolStatus` cleanly.                | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// SkillsTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                           // | || [A.3] DOC_TG    ||
func SkillsTriadGate(e *SkillEntry) SkillsStatusCode {                                                               // | || [A.3] FN_TG     ||
    if !VerifySkillsCalipers() || !PreflightSkills().IsPass() {                                                      // | || [A.3] TG_WIRE   ||
        return SkillsStatusHalt                                                                                      // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return SkillsProtocolStatus(e)                                                                                 // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_scopes@R20 | A.2=preflight_skills@R10 | A.3=skills_triad_gate@R15 | A.4=skills_test@R5       | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-2 skill roster cleanly to `tests/unit/substrate/skills_test.go` under `-race`.          | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `skills_test.go` Command & Scope ] - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestSkills`    | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildSkillsFlightCard + IsSkillsReady)   | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `SkillsProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.      | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildSkillsProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.  | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildSkillsProofSheet synthesizes a 16-byte SkillsProofSheet once (1x) across Sec 1..Sec 4.                       // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= Await (0).                            // | || [A.5] DOC_PS2   ||
func BuildSkillsProofSheet(e *SkillEntry) SkillsProofSheet {                                                         // | || [A.5] FN_PS     ||
    s1 := int8(SkillsStatusRollback)                                                                                 // | || [A.5] PS_S1A    ||
    if VerifySkillsCalipers() {                                                                                      // | || [A.5] PS_S1B    ||
        s1 = int8(SkillsStatusProceed)                                                                               // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(SkillsStatusRollback)                                                                                 // | || [A.5] PS_S2A    ||
    if PreflightSkills().IsPass() {                                                                                  // | || [A.5] PS_S2B    ||
        s2 = int8(SkillsStatusProceed)                                                                               // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(SkillsProtocolStatus(e))                                                                              // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(SkillsStatusHalt)                                                                                  // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(SkillsStatusAwait) {                                                                               // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(SkillsStatusRollback)                                                                           // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(SkillsStatusProceed)                                                                         // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(SkillsStatusHalt) {                                                                         // | || [A.5] PS_VLD    ||
        validity = int8(SkillsStatusHalt)                                                                            // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(SkillsStatusRollback)                                                                          // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(SkillsStatusProceed)                                                                        // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(SkillsStatusAwait) {                                                             // | || [A.5] PS_SDD    ||
        soundness = int8(SkillsStatusAwait)                                                                          // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := SkillsErrFault                                                                                            // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(SkillsStatusAwait) {                                                                    // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = SkillsErrOk                                                                                            // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(SkillsStatusHalt) {                                                                         // | || [A.5] PS_HLT    ||
        esc = SkillsErrTripwire                                                                                      // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return SkillsProofSheet{                                                                                         // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Proves skill YAML headers and domain scopes parse cleanly before sessions boot.        : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, tempdir `PreflightSkills` (testing `@doc-*:` + legacy tags),     : || [A.6] INTERMED  ||
// ||   :   `SkillsTriadGate`, `DAR_MAP`, and 16B `BuildSkillsProofSheet` under `class=go_audit.pkg`.                   : || [A.6] INTERMED+ ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildSkillsFlightCard`, `ExecuteSkillsProcedure`, `IsSkillsRdy`.| || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `SkillsModuleID`, `SkillsSealed` & Block 4 A.5 proof ref.        | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitSkills`, `CommitSkills` & `@closing_contract`.         | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildSkillsProofSheet` once (1x), stamps `SkillsFlightCard` & exposes readiness.      | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no skill entry commits until Block 4 clears `>= SkillsStatusAwait`.      | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildSkillsFlightCard`, `ExecuteSkillsProcedure`, `IsSkillsReady` & `SkillsStatusLabel`.           | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildSkillsFlightCard populates SkillsFlightCard once (1x) from Block 4 A.5 Proof Sheet.                          // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running PreflightSkills.                       // | || [C.1] DOC_FC2   ||
func BuildSkillsFlightCard(e *SkillEntry) SkillsFlightCard {                                                         // | || [C.1] FN_FC     ||
    ps := BuildSkillsProofSheet(e)                                                                                   // | || [C.1] FC_GATE   ||
    card := SkillsFlightCard{                                                                                        // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteSkillsProcedure gates SkillEntry validation once (1x) through Block 4 A.5 Proof Sheet.                     // | || [C.1] DOC_EX    ||
// Returns verified SkillEntry on earned baton or ErrSkillsPrecondition [E-SUB-0301..0302].                          // | || [C.1] DOC_EX2   ||
func ExecuteSkillsProcedure(e *SkillEntry) (SkillEntry, error) {                                                     // | || [C.1] FN_EX     ||
    ps := BuildSkillsProofSheet(e)                                                                                   // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return SkillEntry{}, ErrSkillsPrecondition                                                                   // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if e == nil {                                                                                                    // | || [C.1] NIL_CHK   ||
        return SkillEntry{}, nil                                                                                     // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *e, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsSkillsReady reports whether substrate/skills passes its 4-gate Proof Sheet (1x).                                // | || [C.1] DOC_RDY   ||
func IsSkillsReady() bool {                                                                                          // | || [C.1] FN_RDY    ||
    return BuildSkillsProofSheet(nil).EarnedBaton != 0                                                               // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// SkillsStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                           // | || [C.1] DOC_STS   ||
func SkillsStatusLabel() string {                                                                                    // | || [C.1] FN_STS    ||
    if IsSkillsReady() {                                                                                             // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified skill roster: YAML frontmatter + `@doc-*:` / legacy tags clear )           | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil SkillEntry standby holds calmly at rest prior to catalog scan )                 | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Missing Line-1 YAML or malformed skill metadata caught cleanly without panic )      | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken skill caliper or tempdir preflight failure locks Layer-2 closed )            | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectSkillsRailLabel projects a SkillsFlightCard onto its Double-Rail posture label string.                     // | || [C.2] DOC_PRL   ||
// Maps MacroCPI <= 0 or MicroSI <= -2 -> "TRIP:HALT" [E-SUB-0302], -1 -> "THROW:ROLLBACK" [0301].                   // | || [C.2] DOC_PRL2  ||
func ProjectSkillsRailLabel(card SkillsFlightCard) string {                                                          // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SkillsStatusHalt) {                                                // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(SkillsStatusRollback) {                                                                  // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(SkillsStatusAwait) {                                                                     // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectSkillsTryte5 projects a SkillsFlightCard onto its Track 0 Tryte5 octet (243..249).                         // | || [C.2] DOC_PT5   ||
func ProjectSkillsTryte5(card SkillsFlightCard) uint8 {                                                              // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(SkillsStatusHalt) {                                                // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(SkillsStatusRollback) {                                                                  // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(SkillsStatusAwait) {                                                                     // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `SkillsModuleID` matching Block 1 `@id` and `SkillsSealed` earned joint baton constant.   | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// SkillsModuleID publishes the dot-separated module identity matching Block 1 @id.                                  // | || [C.3] DOC_ID    ||
const SkillsModuleID string = "cog.agent.tools.cpi_si_cli.skills"                                                    // | || [C.3] SEAL_ID   ||
// SkillsSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                            // | || [C.3] DOC_SLD   ||
const SkillsSealed uint32 = 1                                                                                      // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitSkills` / `CommitSkills` and declares `@closing_contract`.        | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures skill catalogs commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.         | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitSkills` checks POD pins in O(1); `CommitSkills` returns `(SkillsFlightCard, error)`.      | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitSkills returns true strictly when card satisfies Commit Law invariants cleanly.                          // | || [C.4] DOC_CAN   ||
// Requires SkillsSealed == 1, BatonMask != 0, DarCode == 0, MacroCPI > 0 & MicroSI >= 0.                            // | || [C.4] DOC_CAN2  ||
func CanCommitSkills(card SkillsFlightCard) bool {                                                                   // | || [C.4] FN_CAN    ||
    return SkillsSealed == 1 && SkillsModuleID != "" &&                                                              // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(SkillsStatusAwait) && card.Reserved == 0                         // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitSkills verifies CanCommitSkills before returning the verified SkillsFlightCard cleanly.                     // | || [C.4] DOC_CMT   ||
// Returns ErrSkillsPrecondition [E-SUB-0301..0302] whenever Commit Law refuses downstream commit.                   // | || [C.4] DOC_CMT2  ||
func CommitSkills(card SkillsFlightCard) (SkillsFlightCard, error) {                                                 // | || [C.4] FN_CMT    ||
    if !CanCommitSkills(card) {                                                                                      // | || [C.4] CMT_CHK   ||
        return SkillsFlightCard{}, ErrSkillsPrecondition                                                             // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms skill discovery is ready across any `.agents/` mirror mount.                  : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsSkillsReady()`,  : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-2 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `SkillsModuleID`, `SkillsSealed`, `SkillsFlightCard` & derived ALGO-02 V2 3rd key cleanly.                  : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; SkillsFlightCard commits live.     : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil SkillEntry standby holds calmly at rest prior to scan.                 : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches malformed YAML skills.     : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken skill caliper or failed PreflightSkills locks Layer-2 closed.       : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Psalms 27:3 (open:WEB) [C58.197[+0-++]]                                                  : || [C.5] THIRD_REF ||
// ||   :   "Though an army should encamp against me, my heart shall not fear. Though war should rise against me,       : || [C.5] THIRD_TXT ||
// ||   :   even then I will be confident."                                                                             : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
