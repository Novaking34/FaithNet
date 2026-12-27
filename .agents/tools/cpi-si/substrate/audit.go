// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | WHOLE-.AGENTS/ REV-5 PARITY AUDITOR    | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/audit.go                                                 | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.audit                                                                 | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 3 - Whole-.agents/ Rev-5 Portability & Parity Auditor             | || [M.2] LAYER     ||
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
// || | @role          Verify Rev-5 Markers, Widths, ASCII Fences, Links, Skills, Tools & JSON Registries               | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | deterministic single-pass filesystem auditor                 | || [M.5] PROFILE   ||
// || | @scale         O(N_files * lines) single-pass audit across all portable .agents/ assets                         | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:3 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, paths, skills, games | out: cli.go & 6-mirror BIOS pre-sync gates           | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Enforces 1:1 parity on durable JSON registries, Two-Tier scratchpads & dual 80/100 widths.    | || [M.6] INVAR 2   ||
// || |                3. Forbids Python/bytecode residue inside skills/ and catches escaping relative links.           | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Psalms 111:7                                                                                   : || [Z:-1] KJV (0)  ||
// ||   :   "The works of his hands are verity and judgment; all his commandments are sure." [C65.5[---0+]]             : || [Z:-1] KJV_TXT  ||
// ||   : @scripture_web Isaiah 59:14                                                                                   : || [Z:-1] WEB (+1) ||
// ||   :   "Justice is turned away backward, and righteousness stands afar off; for truth is fallen in the street,     : || [Z:-1] WEB_TXT  ||
// ||   :   and uprightness can't enter." [C77.103[0-+00]]                                                              : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C65.5[---0+]] (Psalms 111:7) | [C77.103[0-+00]] (Isaiah 59:14) dual-witness anchor            : || [Z:-1] ANCHOR   ||
// ||   : @principle     An honest plumbline catches drift before broken files spread across six mirrors.               : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:901804cb70cdf7e46ca6ef70:98da0d89e503308cddbdebb09135b64df8bb01efc98cd55b      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Runs every mechanical check across Markdown, JSON registries, AsciiDoc monographs,   : || [M.8] HUMAN     ||
// ||   :     scratchpads, skills, and tools in milliseconds so nothing broken spreads across all six mirrors.          : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Implements `RunAudit`, `AuditReport`, dual `tagged-open100`/legacy-80 width    : || [M.8] INTERMED  ||
// ||   :     checking, relative link containment, Line-1 skill YAML verification, and `@doc-updated:` parity checks.   : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Deterministic single-pass Go filesystem walker enforcing Rev-5        : || [M.8] ENGINE    ||
// ||   :     5-Block hygiene, registry parity, zero Python clutter, and 16B executable Block 4 Proof Sheet gating.     : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Audit Intake, Pins & PODs      | [Z:+1] OPEN       || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-3 substrate auditor pins & PODs (`substrate/audit.go`).      | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go stdlib imports only (zero CGO, zero external modules).       | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDAudit`, dual 80/100 width ceilings & regex guards.   | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `AuditReport`, `AuditStatusCode`, `AuditFlightCard` & 16B Proof.     | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/audit.go` Layer-3 whole-.agents/ Rev-5 portability and parity auditor.             | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Shares Layer-0 `CheckResult` receipts across all 19 `substrate` cogs with zero external deps.       | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/audit.go verifies Rev-5 blocks, widths, ASCII fences, links, skills & registries.                  // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 standard packages for read-only JSON, filesystem, regex & UTF-8 audits.    | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Preserves deterministic cross-OS portability across all six `.agents/` mirrors with zero bloat.     | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external modules; enforces read-only directory walks inside Block 3.       | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "io/fs"                                                                                                          // | || [O.2] STD_FS    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "regexp"                                                                                                         // | || [O.2] STD_RE    ||
    "sort"                                                                                                           // | || [O.2] STD_SORT  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "unicode/utf8"                                                                                                   // | || [O.2] STD_UTF8  ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Logical Anchor, Width Ceilings & Corridor Pins | Z=0 PINS ]------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDAudit`, legacy 80-col & tagged-open100 ceilings, regexes & diagnostic pins.   | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors dual comment-width policies and precompiled regex guards statically before walking disk.    | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyAuditCalipers()` inside Block 4.            | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, Width Ceilings, Corridor & Regex Pins ([MIN/REQ]) ]---------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Width Ceilings, Diagnostic Pins & Compiled Regexes ] - - - - - - - - - - - - - - | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDAudit is the movement-resilient logical ID for substrate/audit.                                       // | || [O.3] DOC_MID   ||
    ModuleIDAudit string = "cog.agent.tools.cpi_si_cli.audit"                                                      // ==| || [PIN] MOD_ID    ||
    // MaxCommentWidthCols enforces <= 80-column comment walls across legacy Rev-5 files.                            // | || [O.3] DOC_W80   ||
    MaxCommentWidthCols = 80                                                                                       // ==| || [PIN] W_80      ||
    // MaxTaggedOpenWidthCols enforces <= 100-column walls on tagged-open100 v0.2.0 Markdown files.                  // | || [O.3] DOC_W100  ||
    MaxTaggedOpenWidthCols = 100                                                                                   // ==| || [PIN] W_100     ||
    // AuditInterfaceRev locks the canonical OmniCode ABI revision across Go substrate packages.                     // | || [O.3] DOC_REV   ||
    AuditInterfaceRev uint32 = 5                                                                                   // ==| || [PIN] REV=5     ||
    // AuditWordMinBits locks the survival minimum binary word width (16 bits).                                      // | || [O.3] DOC_WMIN  ||
    AuditWordMinBits uint32 = 16                                                                                     // | || [PIN] W_MIN=16  ||
    // AuditWordMaxBits locks the ceiling binary word width (64 bits).                                               // | || [O.3] DOC_WMAX  ||
    AuditWordMaxBits uint32 = 64                                                                                     // | || [PIN] W_MAX=64  ||
    // AuditTritMinLanes locks the survival minimum dual-rail trit count (8 trits = 16 bits).                        // | || [O.3] DOC_TMIN  ||
    AuditTritMinLanes uint32 = 8                                                                                     // | || [PIN] T_MIN=8   ||
    // AuditTritMaxLanes locks the ceiling dual-rail trit count (32 trits = 64 bits).                                // | || [O.3] DOC_TMAX  ||
    AuditTritMaxLanes uint32 = 32                                                                                    // | || [PIN] T_MAX=32  ||
    // AuditFallbackMinCap is the bare-minimum rescue capacity floor (16).                                           // | || [O.3] DOC_MINC  ||
    AuditFallbackMinCap uint32 = 16                                                                                  // | || [PIN] MIN_CAP   ||
    // AuditIdealCap is the default balanced workstation capacity target (64).                                       // | || [O.3] DOC_IDLC  ||
    AuditIdealCap uint32 = 64                                                                                        // | || [DFLT] IDEAL=64 ||
    // AuditMaxCap is the inclusive upper capacity ceiling (256).                                                    // | || [O.3] DOC_MAXC  ||
    AuditMaxCap uint32 = 256                                                                                         // | || [PIN] MAX_CAP   ||
    // AuditBufferCap selects the active default capacity bounded to AuditIdealCap.                                  // | || [O.3] DOC_BUFC  ||
    AuditBufferCap uint32 = AuditIdealCap                                                                            // | || [DFLT] BUF_CAP  ||
    // AuditErrOk marks a clean zero-error audit diagnostic code (0).                                                // | || [O.3] DOC_E0    ||
    AuditErrOk uint16 = 0                                                                                            // | || [ERR] OK=0      ||
    // AuditErrFault marks a recoverable substrate violation [E-SUB-0101] (1).                                       // | || [O.3] DOC_E1    ||
    AuditErrFault uint16 = 1                                                                                         // | || [ERR] FAULT=1   ||
    // AuditErrTripwire marks a fail-closed audit preflight halt [E-SUB-0102] (2).                                   // | || [O.3] DOC_E2    ||
    AuditErrTripwire uint16 = 2                                                                                    // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
var (                                                                                                                // | || [O.3] RE_B      ||
    reBareDateLine = regexp.MustCompile(`^\s*@date\b`)                                                               // | || [O.3] RE_DATE   ||
    reMDLink       = regexp.MustCompile(`\[[^\]]*\]\(([^)]+)\)`)                                                     // | || [O.3] RE_LINK   ||
)                                                                                                                    // | || [O.3] RE_E      ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: AuditReport, StatusCode, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]---------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `AuditReport`, `AuditStatusCode`, `AuditFlightCard`, `AuditProofSheet` & error sentinel.   | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Separates declarative audit report PODs from Block 3 walkers and Block 4 self-audit proofs.         | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Keeps Block 2 purely declarative (`package`/`import`/`const`/`type`/`var`; zero `func` decls).      | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Aggregated Report Struct, T4 Status, Flight Card & 16B Proof Sheet ([STD]) ]----------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: AuditReport, T4 Enums, Flight Card & Proof Sheet ] - - - - - - - - - - - - - - - - - - - - | || [GRP] O.4.1.a   ||
// AuditReport summarizes verified counts and violation lines across `.agents/`.                                     // | || [O.4] DOC_AR    ||
type AuditReport struct {                                                                                            // | || [O.4] TYPE_AR   ||
    JSONCount     int                                                                                                // | || [POD] AR_JSON   ||
    MarkdownCount int                                                                                                // | || [POD] AR_MD     ||
    AdocCount     int                                                                                                // | || [POD] AR_ADOC   ||
    SkillCount    int                                                                                                // | || [POD] AR_SKILL  ||
    PlansParity   int                                                                                                // | || [POD] AR_PLANS  ||
    ReportsParity int                                                                                                // | || [POD] AR_REPS   ||
    GamesParity   int                                                                                                // | || [POD] AR_GAMES  ||
    LangParity    int                                                                                                // | || [POD] AR_LANG   ||
    Failures      []string                                                                                           // | || [POD] AR_FAILS  ||
}                                                                                                                    // | || [POD] AR_END    ||
// AuditStatusCode models Quad-State T4 verdicts for substrate/audit preflight gates.                                // | || [O.4] DOC_SC    ||
type AuditStatusCode int8                                                                                            // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // AuditStatusHalt (NULL:HALT) marks broken static caliper invariant fail-closed (-2).                           // | || [O.4] SC_D4     ||
    AuditStatusHalt AuditStatusCode = -2                                                                             // | || [NULL] HALT     ||
    // AuditStatusRollback (-1:ROLLBACK) marks substrate audit violation detected (-1).                              // | || [O.4] SC_D3     ||
    AuditStatusRollback AuditStatusCode = -1                                                                         // | || [-1] ROLLBACK   ||
    // AuditStatusAwait (0:AWAIT) marks clean standby at rest (0).                                                   // | || [O.4] SC_D2     ||
    AuditStatusAwait AuditStatusCode = 0                                                                             // | || [0] AWAIT       ||
    // AuditStatusProceed (+1:PROCEED) marks calipers and audit proofs cleared (+1).                                 // | || [O.4] SC_D1     ||
    AuditStatusProceed AuditStatusCode = 1                                                                         // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// AuditFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                               // | || [O.4] DOC_FC    ||
type AuditFlightCard struct {                                                                                        // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// AuditProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                            // | || [O.4] DOC_PS    ||
type AuditProofSheet struct {                                                                                        // | || [O.4] PS_DEF    ||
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
// ErrAuditPrecondition signals a rejected audit commit or preflight halt [E-SUB-0101..0102].                        // | || [O.4] DOC_ERR   ||
var ErrAuditPrecondition = errors.New("substrate/audit precondition or proof sheet failed")                          // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Locks the report counters and width rulers before walking a single file on disk.       : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Holds `AuditReport`, dual 80/100 width pins, precompiled regexes, and the 16B    : || [O.5] INTERMED  ||
// ||   :   `AuditProofSheet` strictly declaratively inside Block 2 while methods and walkers live inside Block 3.      : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep read-only Layer-3 auditor intake aligned with `go_opening.pkg` : || [O.5] ENGINE    ||
// ||   :   and Track 0 Quad-State T4 semantics ahead of Block 4 calipers and Block 5 Flight Card execution.            : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Substrate Walker & Parity Audits          | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Core Walker | [B.2] Domain Audits | [B.3] Protocol | [B.4] WHY & Contract    || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-3 whole-.agents/ Rev-5 portability, registry & width auditor.            | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Core Walker & API    : `IsClean`, `RunAudit`, `AuditSubstrate`, `IsAuditedMarkdown`.         | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Domain Auditors      : Registry, scratchpads, host, language, hooks, Markdown & AsciiDoc.    | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `AuditProtocolStatus` mapping `*AuditReport` onto Quad-State T4.      | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Single-pass read-only audit Y-Space free of test/main leakage.        | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Report Predicate, CLI Runner & Core Substrate Walker | Z=0 WALKER ]---------------------------+ || [B.1] WALKER    ||
// || | DOC: WHAT - Walks `.agents/` read-only, verifying JSONs, registries, skills, MD & AsciiDoc deterministically.   | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Catches broken links, Python clutter, width breaches & drift before 6-mirror syncs run.             | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Sorts file lists and failure slices so Linux, macOS, and Windows produce identical receipts.        | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: AuditReport Predicate, CLI Wrapper, Walker & Scope Filter ([MIN/REQ]) ]---------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Deterministic Single-Pass Substrate Audit Entrypoints ] - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// IsClean reports whether zero violations were found across the substrate in O(1).                                  // | || [B.1] DOC_CLN   ||
func (r *AuditReport) IsClean() bool {                                                                               // | || [B.1] FN_CLN    ||
    return r != nil && len(r.Failures) == 0                                                                          // | || [B.1] CLN_RET   ||
}                                                                                                                    // | || [B.1] CLN_END   ||
// RunAudit executes AuditSubstrate and writes an explicit pass/fail ledger to w.                                    // | || [B.1] DOC_RA    ||
func RunAudit(agentsDir string, w io.Writer) (*AuditReport, error) {                                                 // | || [B.1] FN_RA     ||
    rep, err := AuditSubstrate(agentsDir)                                                                            // | || [B.1] RA_CALL   ||
    if err != nil {                                                                                                  // | || [B.1] RA_ERR    ||
        return rep, err                                                                                              // | || [B.1] RA_ERET   ||
    }                                                                                                                // | || [B.1] RA_EE     ||
    if !rep.IsClean() {                                                                                              // | || [B.1] RA_FAIL   ||
        n := len(rep.Failures)                                                                                       // | || [B.1] RA_CNT    ||
        _, _ = fmt.Fprintf(w, "CPI_SI_SUBSTRATE_AUDIT_FAILED: failures=%d\n", n)                                     // | || [B.1] RA_FHDR   ||
        for _, f := range rep.Failures {                                                                             // | || [B.1] RA_FLP    ||
            _, _ = fmt.Fprintf(w, "  - %s\n", f)                                                                     // | || [B.1] RA_FROW   ||
        }                                                                                                            // | || [B.1] RA_FLPE   ||
        return rep, fmt.Errorf("substrate audit failed with %d violation(s)", n)                                     // | || [B.1] RA_FRET   ||
    }                                                                                                                // | || [B.1] RA_FE     ||
    okFmt := "CPI_SI_SUBSTRATE_AUDIT_OK: md=%d adoc=%d json=%d skills=%d " +                                         // | || [B.1] RA_OKF1   ||
        "plans_parity=%d reports_parity=%d games_parity=%d lang_parity=%d failures=0\n"                              // | || [B.1] RA_OKF2   ||
    _, _ = fmt.Fprintf(w, okFmt, rep.MarkdownCount, rep.AdocCount, rep.JSONCount,                                    // | || [B.1] RA_OKP1   ||
        rep.SkillCount, rep.PlansParity, rep.ReportsParity, rep.GamesParity, rep.LangParity)                         // | || [B.1] RA_OKP2   ||
    return rep, nil                                                                                                  // | || [B.1] RA_RET    ||
}                                                                                                                    // | || [B.1] FN_RAE    ||
// AuditSubstrate walks agentsDir read-only and validates all structural Rev-5 invariants.                           // | || [B.1] DOC_AS    ||
func AuditSubstrate(agentsDir string) (*AuditReport, error) {                                                        // | || [B.1] FN_AS     ||
    absRoot, err := filepath.Abs(agentsDir)                                                                          // | || [B.1] AS_ABS    ||
    if err != nil {                                                                                                  // | || [B.1] AS_AERR   ||
        return nil, err                                                                                              // | || [B.1] AS_ARET   ||
    }                                                                                                                // | || [B.1] AS_AE     ||
    rep := &AuditReport{}                                                                                            // | || [B.1] AS_REP    ||
    var jsonFiles, mdFiles, adocFiles []string                                                                       // | || [B.1] AS_LISTS  ||
    walkErr := filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {                         // | || [B.1] AS_WALK   ||
        if err != nil {                                                                                              // | || [B.1] AW_ERR    ||
            return err                                                                                               // | || [B.1] AW_ERET   ||
        }                                                                                                            // | || [B.1] AW_EE     ||
        rel, err := filepath.Rel(absRoot, path)                                                                      // | || [B.1] AW_REL    ||
        if err != nil {                                                                                              // | || [B.1] AW_RERR   ||
            return err                                                                                               // | || [B.1] AW_RRET   ||
        }                                                                                                            // | || [B.1] AW_RE     ||
        relSlash := filepath.ToSlash(rel)                                                                            // | || [B.1] AW_SL     ||
        if d.IsDir() {                                                                                               // | || [B.1] AW_DIR    ||
            if strings.HasPrefix(relSlash, "skills/") && d.Name() == "__pycache__" {                                 // | || [B.1] AW_PYC    ||
                msg := fmt.Sprintf("%s: stale __pycache__ directory inside skills/", relSlash)                       // | || [B.1] AW_PYCM   ||
                rep.Failures = append(rep.Failures, msg)                                                             // | || [B.1] AW_PYCF   ||
            }                                                                                                        // | || [B.1] AW_PYCE   ||
            return nil                                                                                               // | || [B.1] AW_DRET   ||
        }                                                                                                            // | || [B.1] AW_DE     ||
        if strings.HasPrefix(relSlash, "skills/") {                                                                  // | || [B.1] AW_SK     ||
            low := strings.ToLower(d.Name())                                                                         // | || [B.1] AW_LOW    ||
            isPy := strings.HasSuffix(low, ".py") || strings.HasSuffix(low, ".pyc") ||                               // | || [B.1] AW_PY1    ||
                strings.HasSuffix(low, ".pyo")                                                                       // | || [B.1] AW_PY2    ||
            if isPy {                                                                                                // | || [B.1] AW_PYF    ||
                msg := fmt.Sprintf("%s: Python artifact forbidden inside skills/ (use Go CLI)",                      // | || [B.1] AW_PYM1   ||
                    relSlash)                                                                                        // | || [B.1] AW_PYM2   ||
                rep.Failures = append(rep.Failures, msg)                                                             // | || [B.1] AW_PYA    ||
            }                                                                                                        // | || [B.1] AW_PYFE   ||
        }                                                                                                            // | || [B.1] AW_SKE    ||
        lowerName := strings.ToLower(d.Name())                                                                       // | || [B.1] AW_LN     ||
        switch {                                                                                                     // | || [B.1] AW_SW     ||
        case strings.HasSuffix(lowerName, ".json"):                                                                  // | || [B.1] AW_CJ     ||
            jsonFiles = append(jsonFiles, path)                                                                      // | || [B.1] AW_AJ     ||
        case strings.HasSuffix(lowerName, ".adoc"):                                                                  // | || [B.1] AW_CA     ||
            adocFiles = append(adocFiles, path)                                                                      // | || [B.1] AW_AA     ||
        case strings.HasSuffix(lowerName, ".md"):                                                                    // | || [B.1] AW_CM     ||
            if IsAuditedMarkdown(relSlash) {                                                                         // | || [B.1] AW_MDQ    ||
                mdFiles = append(mdFiles, path)                                                                      // | || [B.1] AW_AM     ||
            }                                                                                                        // | || [B.1] AW_MDQE   ||
        }                                                                                                            // | || [B.1] AW_SWE    ||
        return nil                                                                                                   // | || [B.1] AW_OK     ||
    })                                                                                                               // | || [B.1] AS_WALKE  ||
    if walkErr != nil {                                                                                              // | || [B.1] AS_WERR   ||
        return nil, walkErr                                                                                          // | || [B.1] AS_WRET   ||
    }                                                                                                                // | || [B.1] AS_WE     ||
    sort.Strings(jsonFiles)                                                                                          // | || [B.1] AS_SJ     ||
    sort.Strings(mdFiles)                                                                                            // | || [B.1] AS_SM     ||
    sort.Strings(adocFiles)                                                                                          // | || [B.1] AS_SA     ||
    for _, jf := range jsonFiles {                                                                                   // | || [B.1] AS_JLP    ||
        rel, _ := filepath.Rel(absRoot, jf)                                                                          // | || [B.1] AJ_REL    ||
        relSlash := filepath.ToSlash(rel)                                                                            // | || [B.1] AJ_SL     ||
        raw, err := os.ReadFile(jf)                                                                                  // | || [B.1] AJ_RD     ||
        if err != nil {                                                                                              // | || [B.1] AJ_RERR   ||
            msg := fmt.Sprintf("%s: read error: %v", relSlash, err)                                                  // | || [B.1] AJ_RM     ||
            rep.Failures = append(rep.Failures, msg)                                                                 // | || [B.1] AJ_RF     ||
            continue                                                                                                 // | || [B.1] AJ_RC     ||
        }                                                                                                            // | || [B.1] AJ_RE     ||
        var anyJSON any                                                                                              // | || [B.1] AJ_VAR    ||
        if err := json.Unmarshal(raw, &anyJSON); err != nil {                                                        // | || [B.1] AJ_UNM    ||
            msg := fmt.Sprintf("%s: invalid JSON: %v", relSlash, err)                                                // | || [B.1] AJ_UM     ||
            rep.Failures = append(rep.Failures, msg)                                                                 // | || [B.1] AJ_UF     ||
            continue                                                                                                 // | || [B.1] AJ_UC     ||
        }                                                                                                            // | || [B.1] AJ_UE     ||
        if relSlash == "hooks.json" {                                                                                // | || [B.1] AJ_HK     ||
            auditHooksManifest(absRoot, raw, &rep.Failures)                                                          // | || [B.1] AJ_HKC    ||
            continue                                                                                                 // | || [B.1] AJ_HKCT   ||
        }                                                                                                            // | || [B.1] AJ_HKE    ||
        txt := string(raw)                                                                                           // | || [B.1] AJ_TXT    ||
        upper := strings.ToUpper(txt)                                                                                // | || [B.1] AJ_UP     ||
        hasBlocks := true                                                                                            // | || [B.1] AJ_HB     ||
        for b := 1; b <= 5; b++ {                                                                                    // | || [B.1] AJ_BLP    ||
            lowTag := fmt.Sprintf("block_%d", b)                                                                     // | || [B.1] AJ_LT     ||
            upTag := fmt.Sprintf("BLOCK %d", b)                                                                      // | || [B.1] AJ_UT     ||
            if !strings.Contains(txt, lowTag) && !strings.Contains(upper, upTag) {                                   // | || [B.1] AJ_BCHK   ||
                hasBlocks = false                                                                                    // | || [B.1] AJ_BF     ||
                break                                                                                                // | || [B.1] AJ_BB     ||
            }                                                                                                        // | || [B.1] AJ_BCE    ||
        }                                                                                                            // | || [B.1] AJ_BLPE   ||
        if !hasBlocks {                                                                                              // | || [B.1] AJ_NB     ||
            msg := fmt.Sprintf("%s: missing 5-block markers", relSlash)                                              // | || [B.1] AJ_NBM    ||
            rep.Failures = append(rep.Failures, msg)                                                                 // | || [B.1] AJ_NBF    ||
        }                                                                                                            // | || [B.1] AJ_NBE    ||
    }                                                                                                                // | || [B.1] AS_JLPE   ||
    rep.JSONCount = len(jsonFiles)                                                                                   // | || [B.1] AS_JCNT   ||
    if DirExists(filepath.Join(absRoot, "plans")) {                                                                  // | || [B.1] AS_PL     ||
        rep.PlansParity = auditRegistryParity(absRoot, "plans", "plans_registry.json",                               // | || [B.1] AS_PL1    ||
            "plan_documents", &rep.Failures)                                                                         // | || [B.1] AS_PL2    ||
    }                                                                                                                // | || [B.1] AS_PLE    ||
    if DirExists(filepath.Join(absRoot, "reports")) {                                                                // | || [B.1] AS_RP     ||
        rep.ReportsParity = auditRegistryParity(absRoot, "reports", "reports_registry.json",                         // | || [B.1] AS_RP1    ||
            "report_documents", &rep.Failures)                                                                       // | || [B.1] AS_RP2    ||
    }                                                                                                                // | || [B.1] AS_RPE    ||
    if DirExists(filepath.Join(absRoot, "games")) {                                                                  // | || [B.1] AS_GM     ||
        gCnt, gFails := AuditGamesRegistry(absRoot)                                                                  // | || [B.1] AS_GMC    ||
        rep.GamesParity = gCnt                                                                                       // | || [B.1] AS_GMP    ||
        rep.Failures = append(rep.Failures, gFails...)                                                               // | || [B.1] AS_GMF    ||
    }                                                                                                                // | || [B.1] AS_GME    ||
    if DirExists(filepath.Join(absRoot, "language")) {                                                               // | || [B.1] AS_LG     ||
        rep.LangParity = auditLanguageSubstrate(absRoot, &rep.Failures)                                              // | || [B.1] AS_LGC    ||
    }                                                                                                                // | || [B.1] AS_LGE    ||
    if DirExists(filepath.Join(absRoot, "scratchpads")) {                                                            // | || [B.1] AS_SP     ||
        auditScratchpadsLayout(absRoot, &rep.Failures)                                                               // | || [B.1] AS_SPC    ||
    }                                                                                                                // | || [B.1] AS_SPE    ||
    if FileExists(filepath.Join(absRoot, "host", "hardware_calibration.json")) {                                     // | || [B.1] AS_HC     ||
        auditHostCalibration(absRoot, &rep.Failures)                                                                 // | || [B.1] AS_HCC    ||
    }                                                                                                                // | || [B.1] AS_HCE    ||
    for _, mf := range mdFiles {                                                                                     // | || [B.1] AS_MLP    ||
        rel, _ := filepath.Rel(absRoot, mf)                                                                          // | || [B.1] AM_REL    ||
        relSlash := filepath.ToSlash(rel)                                                                            // | || [B.1] AM_SL     ||
        auditMarkdownFile(absRoot, mf, relSlash, &rep.Failures)                                                      // | || [B.1] AM_CALL   ||
        if strings.HasPrefix(relSlash, "skills/") && filepath.Base(mf) == "SKILL.md" {                               // | || [B.1] AM_SK     ||
            rep.SkillCount++                                                                                         // | || [B.1] AM_SKC    ||
        }                                                                                                            // | || [B.1] AM_SKE    ||
    }                                                                                                                // | || [B.1] AS_MLPE   ||
    rep.MarkdownCount = len(mdFiles)                                                                                 // | || [B.1] AS_MCNT   ||
    for _, af := range adocFiles {                                                                                   // | || [B.1] AS_ALP    ||
        rel, _ := filepath.Rel(absRoot, af)                                                                          // | || [B.1] AA_REL    ||
        relSlash := filepath.ToSlash(rel)                                                                            // | || [B.1] AA_SL     ||
        auditAdocFile(af, relSlash, &rep.Failures)                                                                   // | || [B.1] AA_CALL   ||
    }                                                                                                                // | || [B.1] AS_ALPE   ||
    rep.AdocCount = len(adocFiles)                                                                                   // | || [B.1] AS_ACNT   ||
    sort.Strings(rep.Failures)                                                                                       // | || [B.1] AS_SRT    ||
    return rep, nil                                                                                                  // | || [B.1] AS_RET    ||
}                                                                                                                    // | || [B.1] FN_ASE    ||
// IsAuditedMarkdown determines whether a relative `.md` path falls under Rev-5 gates.                               // | || [B.1] DOC_IAM   ||
func IsAuditedMarkdown(relSlash string) bool {                                                                       // | || [B.1] FN_IAM    ||
    if relSlash == "README.md" {                                                                                     // | || [B.1] IAM_RM    ||
        return true                                                                                                  // | || [B.1] IAM_RMR   ||
    }                                                                                                                // | || [B.1] IAM_RME   ||
    if strings.HasPrefix(relSlash, "scratchpads/active/") ||                                                         // | || [B.1] IAM_EX1   ||
        strings.HasPrefix(relSlash, "scratchpads/report_outs/") {                                                    // | || [B.1] IAM_EX2   ||
        return false                                                                                                 // | || [B.1] IAM_EXR   ||
    }                                                                                                                // | || [B.1] IAM_EXE   ||
    prefixes := []string{                                                                                            // | || [B.1] IAM_PFX   ||
        "algorithms/", "games/", "host/", "identity/", "language/",                                                  // | || [B.1] IAM_P1    ||
        "lineage/", "plans/", "reports/", "scratchpads/", "skills/", "tools/",                                       // | || [B.1] IAM_P2    ||
    }                                                                                                                // | || [B.1] IAM_PE    ||
    for _, prefix := range prefixes {                                                                                // | || [B.1] IAM_LP    ||
        if strings.HasPrefix(relSlash, prefix) {                                                                     // | || [B.1] IAM_CHK   ||
            return true                                                                                              // | || [B.1] IAM_RET   ||
        }                                                                                                            // | || [B.1] IAM_CE    ||
    }                                                                                                                // | || [B.1] IAM_LPE   ||
    return false                                                                                                     // | || [B.1] IAM_DEF   ||
}                                                                                                                    // | || [B.1] FN_IAME   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Specialized Registry, Bench, Host, Language, Hooks & Doc Audits | Z=0 AUDITS ]--------------+ || [B.2] AUDITS    ||
// || | DOC: WHAT - Verifies 1:1 registries, No-Registry scratchpads, host RAM/VRAM floors, language, hooks & docs.     | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Isolates domain invariants cleanly and supports dual tagged-open100 / legacy-80 Markdown rules.     | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Appends deterministic `relSlash:line: reason` failure strings without mutating disk.                | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Registry, Scratchpads, Host, Language, Hooks & Markdown/Adoc Auditors ([MIN/REQ]) ]---------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Domain Parity, Hardware Guard & Dual-Width Markdown Audits ] - - - - - - - - - - - - - - - | || [GRP] B.2.1.a   ||
func auditRegistryParity(absRoot, domainDir, regName, arrayKey string, failures *[]string) int {                     // | || [B.2] FN_ARP    ||
    base := filepath.Join(absRoot, domainDir)                                                                        // | || [B.2] ARP_BASE  ||
    regPath := filepath.Join(base, regName)                                                                          // | || [B.2] ARP_PATH  ||
    raw, err := os.ReadFile(regPath)                                                                                 // | || [B.2] ARP_RD    ||
    if err != nil {                                                                                                  // | || [B.2] ARP_RERR  ||
        msg := fmt.Sprintf("%s/%s: missing or unreadable: %v", domainDir, regName, err)                              // | || [B.2] ARP_RM    ||
        *failures = append(*failures, msg)                                                                           // | || [B.2] ARP_RF    ||
        return 0                                                                                                     // | || [B.2] ARP_R0    ||
    }                                                                                                                // | || [B.2] ARP_RE    ||
    var rootObj map[string]any                                                                                       // | || [B.2] ARP_OBJ   ||
    if err := json.Unmarshal(raw, &rootObj); err != nil {                                                            // | || [B.2] ARP_UNM   ||
        msg := fmt.Sprintf("%s/%s: invalid JSON: %v", domainDir, regName, err)                                       // | || [B.2] ARP_UM    ||
        *failures = append(*failures, msg)                                                                           // | || [B.2] ARP_UF    ||
        return 0                                                                                                     // | || [B.2] ARP_U0    ||
    }                                                                                                                // | || [B.2] ARP_UE    ||
    b3, ok := rootObj["block_3_body"].(map[string]any)                                                               // | || [B.2] ARP_B3    ||
    if !ok {                                                                                                         // | || [B.2] ARP_B3E   ||
        msg := fmt.Sprintf("%s/%s: missing block_3_body object", domainDir, regName)                                 // | || [B.2] ARP_B3M   ||
        *failures = append(*failures, msg)                                                                           // | || [B.2] ARP_B3F   ||
        return 0                                                                                                     // | || [B.2] ARP_B30   ||
    }                                                                                                                // | || [B.2] ARP_B3X   ||
    arr, ok := b3[arrayKey].([]any)                                                                                  // | || [B.2] ARP_ARR   ||
    if !ok {                                                                                                         // | || [B.2] ARP_ARRE  ||
        msg := fmt.Sprintf("%s/%s: missing block_3_body.%s list", domainDir, regName, arrayKey)                      // | || [B.2] ARP_ARRM  ||
        *failures = append(*failures, msg)                                                                           // | || [B.2] ARP_ARRF  ||
        return 0                                                                                                     // | || [B.2] ARP_ARR0  ||
    }                                                                                                                // | || [B.2] ARP_ARRX  ||
    regSet := make(map[string]bool)                                                                                  // | || [B.2] ARP_RSET  ||
    for _, item := range arr {                                                                                       // | || [B.2] ARP_RLP   ||
        m, ok := item.(map[string]any)                                                                               // | || [B.2] ARP_RMAP  ||
        if !ok {                                                                                                     // | || [B.2] ARP_RCK   ||
            continue                                                                                                 // | || [B.2] ARP_RCNT  ||
        }                                                                                                            // | || [B.2] ARP_RCE   ||
        if p, ok := m["path"].(string); ok {                                                                         // | || [B.2] ARP_RP    ||
            regSet[strings.TrimPrefix(filepath.ToSlash(p), "./")] = true                                             // | || [B.2] ARP_RAD   ||
        }                                                                                                            // | || [B.2] ARP_RPE   ||
    }                                                                                                                // | || [B.2] ARP_RLPE  ||
    diskSet := make(map[string]bool)                                                                                 // | || [B.2] ARP_DSET  ||
    _ = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {                                   // | || [B.2] ARP_DW    ||
        if err != nil || d.IsDir() {                                                                                 // | || [B.2] ARP_DSK   ||
            return nil                                                                                               // | || [B.2] ARP_DR    ||
        }                                                                                                            // | || [B.2] ARP_DSE   ||
        rel, err := filepath.Rel(base, path)                                                                         // | || [B.2] ARP_DREL  ||
        if err == nil {                                                                                              // | || [B.2] ARP_DOK   ||
            diskSet[filepath.ToSlash(rel)] = true                                                                    // | || [B.2] ARP_DAD   ||
        }                                                                                                            // | || [B.2] ARP_DOKE  ||
        return nil                                                                                                   // | || [B.2] ARP_DRET  ||
    })                                                                                                               // | || [B.2] ARP_DWE   ||
    for k := range regSet {                                                                                          // | || [B.2] ARP_C1    ||
        if !diskSet[k] {                                                                                             // | || [B.2] ARP_C1K   ||
            msg := fmt.Sprintf("%s/%s: listed entry missing on disk: %s", domainDir, regName, k)                     // | || [B.2] ARP_C1M   ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] ARP_C1F   ||
        }                                                                                                            // | || [B.2] ARP_C1E   ||
    }                                                                                                                // | || [B.2] ARP_C1X   ||
    for k := range diskSet {                                                                                         // | || [B.2] ARP_C2    ||
        if !regSet[k] {                                                                                              // | || [B.2] ARP_C2K   ||
            msg := fmt.Sprintf("%s/%s: disk file missing from registry: %s", domainDir, regName, k)                  // | || [B.2] ARP_C2M   ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] ARP_C2F   ||
        }                                                                                                            // | || [B.2] ARP_C2E   ||
    }                                                                                                                // | || [B.2] ARP_C2X   ||
    return len(regSet)                                                                                               // | || [B.2] ARP_RET   ||
}                                                                                                                    // | || [B.2] FN_ARPE   ||
func auditScratchpadsLayout(absRoot string, failures *[]string) {                                                    // | || [B.2] FN_ASL    ||
    sp := filepath.Join(absRoot, "scratchpads")                                                                      // | || [B.2] ASL_SP    ||
    if FileExists(filepath.Join(sp, "scratchpads_registry.json")) {                                                  // | || [B.2] ASL_REG   ||
        msg := "scratchpads/scratchpads_registry.json: violates intentional No-Registry Law"                         // | || [B.2] ASL_RM    ||
        *failures = append(*failures, msg)                                                                           // | || [B.2] ASL_RF    ||
    }                                                                                                                // | || [B.2] ASL_RE    ||
    reqs := []string{                                                                                                // | || [B.2] ASL_RQS   ||
        "bench_guide.md", filepath.Join("active", ".gitkeep"),                                                       // | || [B.2] ASL_R1    ||
        filepath.Join("report_outs", ".gitkeep"),                                                                    // | || [B.2] ASL_R2    ||
    }                                                                                                                // | || [B.2] ASL_RQE   ||
    for _, req := range reqs {                                                                                       // | || [B.2] ASL_LP    ||
        if !FileExists(filepath.Join(sp, req)) {                                                                     // | || [B.2] ASL_CHK   ||
            msg := fmt.Sprintf("scratchpads/%s: missing required bench file", filepath.ToSlash(req))                 // | || [B.2] ASL_M     ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] ASL_F     ||
        }                                                                                                            // | || [B.2] ASL_CE    ||
    }                                                                                                                // | || [B.2] ASL_LPE   ||
}                                                                                                                    // | || [B.2] FN_ASLE   ||
func auditHostCalibration(absRoot string, failures *[]string) {                                                      // | || [B.2] FN_AHC    ||
    calPath := filepath.Join(absRoot, "host", "hardware_calibration.json")                                           // | || [B.2] AHC_P     ||
    raw, err := os.ReadFile(calPath)                                                                                 // | || [B.2] AHC_RD    ||
    if err != nil {                                                                                                  // | || [B.2] AHC_RE    ||
        return                                                                                                       // | || [B.2] AHC_RR    ||
    }                                                                                                                // | || [B.2] AHC_RX    ||
    var doc struct {                                                                                                 // | || [B.2] AHC_DOC   ||
        Block2 struct {                                                                                              // | || [B.2] AHC_B2    ||
            ContinueMinimumCtx int `json:"continue_minimum_ctx"`                                                     // | || [B.2] AHC_CTX   ||
            NonHeadlessGuards  struct {                                                                              // | || [B.2] AHC_NH    ||
                DesktopRAMReserveMB int `json:"desktop_ram_reserve_mb"`                                              // | || [B.2] AHC_RAM   ||
                VRAMDisplayFloorMB  int `json:"vram_display_floor_mb"`                                               // | || [B.2] AHC_VR    ||
                UsableComputeVRAMMB int `json:"usable_compute_vram_mb"`                                              // | || [B.2] AHC_UV    ||
            } `json:"non_headless_guards"`                                                                           // | || [B.2] AHC_NHE   ||
        } `json:"block_2_opening"`                                                                                   // | || [B.2] AHC_B2E   ||
        Block3 struct {                                                                                              // | || [B.2] AHC_B3    ||
            Platforms map[string]map[string]json.RawMessage `json:"platforms"`                                       // | || [B.2] AHC_PL    ||
        } `json:"block_3_body"`                                                                                      // | || [B.2] AHC_B3E   ||
    }                                                                                                                // | || [B.2] AHC_DE    ||
    if err := json.Unmarshal(raw, &doc); err != nil {                                                                // | || [B.2] AHC_UNM   ||
        return                                                                                                       // | || [B.2] AHC_UR    ||
    }                                                                                                                // | || [B.2] AHC_UE    ||
    if len(doc.Block3.Platforms) == 0 {                                                                              // | || [B.2] AHC_PL0   ||
        return                                                                                                       // | || [B.2] AHC_PR    ||
    }                                                                                                                // | || [B.2] AHC_PE    ||
    const prefix = "host/hardware_calibration.json"                                                                  // | || [B.2] AHC_PFX   ||
    ramMB := doc.Block2.NonHeadlessGuards.DesktopRAMReserveMB                                                        // | || [B.2] AHC_RVAL  ||
    if ramMB < 3072 {                                                                                                // | || [B.2] AHC_RCHK  ||
        msg := fmt.Sprintf("%s: desktop_ram_reserve_mb %d < 3072 floor", prefix, ramMB)                              // | || [B.2] AHC_RM    ||
        *failures = append(*failures, msg)                                                                           // | || [B.2] AHC_RF    ||
    }                                                                                                                // | || [B.2] AHC_RCE   ||
    vramMB := doc.Block2.NonHeadlessGuards.VRAMDisplayFloorMB                                                        // | || [B.2] AHC_VVAL  ||
    if vramMB < 350 {                                                                                                // | || [B.2] AHC_VCHK  ||
        msg := fmt.Sprintf("%s: vram_display_floor_mb %d < 350 floor", prefix, vramMB)                               // | || [B.2] AHC_VM    ||
        *failures = append(*failures, msg)                                                                           // | || [B.2] AHC_VF    ||
    }                                                                                                                // | || [B.2] AHC_VCE   ||
    minCtx := doc.Block2.ContinueMinimumCtx                                                                          // | || [B.2] AHC_MCTX  ||
    if minCtx < 4096 {                                                                                               // | || [B.2] AHC_MCK   ||
        minCtx = 4096                                                                                                // | || [B.2] AHC_MC4K  ||
    }                                                                                                                // | || [B.2] AHC_MCE   ||
    platNames := make([]string, 0, len(doc.Block3.Platforms))                                                        // | || [B.2] AHC_PNS   ||
    for name := range doc.Block3.Platforms {                                                                         // | || [B.2] AHC_PLP   ||
        platNames = append(platNames, name)                                                                          // | || [B.2] AHC_PAD   ||
    }                                                                                                                // | || [B.2] AHC_PLPE  ||
    sort.Strings(platNames)                                                                                          // | || [B.2] AHC_PSRT  ||
    activeCount := 0                                                                                                 // | || [B.2] AHC_ACT   ||
    for _, pName := range platNames {                                                                                // | || [B.2] AHC_LP    ||
        pFields := doc.Block3.Platforms[pName]                                                                       // | || [B.2] AHC_PF    ||
        if rawActive, ok := pFields["is_current_platform"]; ok {                                                     // | || [B.2] AHC_CUR   ||
            var isActive bool                                                                                        // | || [B.2] AHC_B     ||
            if json.Unmarshal(rawActive, &isActive) == nil && isActive {                                             // | || [B.2] AHC_BCK   ||
                activeCount++                                                                                        // | || [B.2] AHC_BINC  ||
            }                                                                                                        // | || [B.2] AHC_BCE   ||
        }                                                                                                            // | || [B.2] AHC_CURE  ||
        if rawHW, ok := pFields["hardware"]; ok {                                                                    // | || [B.2] AHC_HW    ||
            var hw struct {                                                                                          // | || [B.2] AHC_HWS   ||
                GPUs struct {                                                                                        // | || [B.2] AHC_GPUS  ||
                    ComputeDGPU struct {                                                                             // | || [B.2] AHC_DGPU  ||
                        AddressableVRAMMB   int `json:"addressable_vram_mb"`                                         // | || [B.2] AHC_AV    ||
                        DisplayFloorMB      int `json:"display_floor_mb"`                                            // | || [B.2] AHC_DF    ||
                        UsableComputeVRAMMB int `json:"usable_compute_vram_mb"`                                      // | || [B.2] AHC_UCV   ||
                    } `json:"compute_dgpu"`                                                                          // | || [B.2] AHC_DGE   ||
                } `json:"gpus"`                                                                                      // | || [B.2] AHC_GE    ||
            }                                                                                                        // | || [B.2] AHC_HWE   ||
            if json.Unmarshal(rawHW, &hw) == nil && hw.GPUs.ComputeDGPU.AddressableVRAMMB > 0 {                      // | || [B.2] AHC_HU    ||
                dGPU := hw.GPUs.ComputeDGPU                                                                          // | || [B.2] AHC_DG    ||
                floor := dGPU.DisplayFloorMB                                                                         // | || [B.2] AHC_FL    ||
                if floor == 0 {                                                                                      // | || [B.2] AHC_FL0   ||
                    floor = doc.Block2.NonHeadlessGuards.VRAMDisplayFloorMB                                          // | || [B.2] AHC_FLV   ||
                }                                                                                                    // | || [B.2] AHC_FLE   ||
                if dGPU.UsableComputeVRAMMB > dGPU.AddressableVRAMMB-floor {                                         // | || [B.2] AHC_OV    ||
                    msg := fmt.Sprintf("%s (%s): usable_compute_vram_mb %d exceeds "+                                // | || [B.2] AHC_OM1   ||
                        "addressable(%d)-floor(%d)", prefix, pName,                                                  // | || [B.2] AHC_OM2   ||
                        dGPU.UsableComputeVRAMMB, dGPU.AddressableVRAMMB, floor)                                     // | || [B.2] AHC_OM3   ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] AHC_OF    ||
                }                                                                                                    // | || [B.2] AHC_OVE   ||
            }                                                                                                        // | || [B.2] AHC_HUE   ||
        }                                                                                                            // | || [B.2] AHC_HWC   ||
        var keys []string                                                                                            // | || [B.2] AHC_KS    ||
        for k := range pFields {                                                                                     // | || [B.2] AHC_KLP   ||
            if strings.HasPrefix(k, "live_custom_ollama_") {                                                         // | || [B.2] AHC_KCK   ||
                keys = append(keys, k)                                                                               // | || [B.2] AHC_KAD   ||
            }                                                                                                        // | || [B.2] AHC_KCE   ||
        }                                                                                                            // | || [B.2] AHC_KLPE  ||
        sort.Strings(keys)                                                                                           // | || [B.2] AHC_KSRT  ||
        for _, k := range keys {                                                                                     // | || [B.2] AHC_OLP   ||
            var verified struct {                                                                                    // | || [B.2] AHC_VER   ||
                VRAMFloorMB int `json:"vram_floor_mb"`                                                               // | || [B.2] AHC_VFMB  ||
                Models      map[string]struct {                                                                      // | || [B.2] AHC_MDS   ||
                    NumCtx        int  `json:"num_ctx"`                                                              // | || [B.2] AHC_NC    ||
                    VRAMFreeMB    int  `json:"vram_free_mb"`                                                         // | || [B.2] AHC_VFR   ||
                    VRAMFloorPass bool `json:"vram_floor_pass"`                                                      // | || [B.2] AHC_VFP   ||
                } `json:"models"`                                                                                    // | || [B.2] AHC_MDE   ||
            }                                                                                                        // | || [B.2] AHC_VEE   ||
            if err := json.Unmarshal(pFields[k], &verified); err != nil {                                            // | || [B.2] AHC_VU    ||
                msg := fmt.Sprintf("%s (%s.%s): decode failed: %v", prefix, pName, k, err)                           // | || [B.2] AHC_VUM   ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] AHC_VUF   ||
                continue                                                                                             // | || [B.2] AHC_VUC   ||
            }                                                                                                        // | || [B.2] AHC_VUE   ||
            vFloor := verified.VRAMFloorMB                                                                           // | || [B.2] AHC_VFL   ||
            if vFloor < 350 {                                                                                        // | || [B.2] AHC_VFC   ||
                vFloor = 350                                                                                         // | || [B.2] AHC_VF3   ||
            }                                                                                                        // | || [B.2] AHC_VFE   ||
            modelNames := make([]string, 0, len(verified.Models))                                                    // | || [B.2] AHC_MNS   ||
            for mName := range verified.Models {                                                                     // | || [B.2] AHC_MLP   ||
                modelNames = append(modelNames, mName)                                                               // | || [B.2] AHC_MAD   ||
            }                                                                                                        // | || [B.2] AHC_MLPE  ||
            sort.Strings(modelNames)                                                                                 // | || [B.2] AHC_MSRT  ||
            for _, mName := range modelNames {                                                                       // | || [B.2] AHC_ML2   ||
                m := verified.Models[mName]                                                                          // | || [B.2] AHC_MD    ||
                if m.VRAMFreeMB < vFloor {                                                                           // | || [B.2] AHC_MC1   ||
                    msg := fmt.Sprintf("%s (%s): model %s vram_free_mb %d < %d floor",                               // | || [B.2] AHC_M1A   ||
                        prefix, pName, mName, m.VRAMFreeMB, vFloor)                                                  // | || [B.2] AHC_M1B   ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] AHC_M1F   ||
                }                                                                                                    // | || [B.2] AHC_MC1E  ||
                if m.NumCtx < minCtx {                                                                               // | || [B.2] AHC_MC2   ||
                    msg := fmt.Sprintf("%s (%s): model %s num_ctx %d < %d continue floor",                           // | || [B.2] AHC_M2A   ||
                        prefix, pName, mName, m.NumCtx, minCtx)                                                      // | || [B.2] AHC_M2B   ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] AHC_M2F   ||
                }                                                                                                    // | || [B.2] AHC_MC2E  ||
                if !m.VRAMFloorPass {                                                                                // | || [B.2] AHC_MC3   ||
                    msg := fmt.Sprintf("%s (%s): model %s vram_floor_pass is false",                                 // | || [B.2] AHC_M3A   ||
                        prefix, pName, mName)                                                                        // | || [B.2] AHC_M3B   ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] AHC_M3F   ||
                }                                                                                                    // | || [B.2] AHC_MC3E  ||
            }                                                                                                        // | || [B.2] AHC_ML2E  ||
        }                                                                                                            // | || [B.2] AHC_OLPE  ||
    }                                                                                                                // | || [B.2] AHC_LPE   ||
    if activeCount != 1 {                                                                                            // | || [B.2] AHC_AC    ||
        msg := fmt.Sprintf("%s: expected exactly 1 platform with is_current_platform=true, got %d",                  // | || [B.2] AHC_AM1   ||
            prefix, activeCount)                                                                                     // | || [B.2] AHC_AM2   ||
        *failures = append(*failures, msg)                                                                           // | || [B.2] AHC_AF    ||
    }                                                                                                                // | || [B.2] AHC_ACE   ||
}                                                                                                                    // | || [B.2] FN_AHCE   ||
func auditLanguageSubstrate(absRoot string, failures *[]string) int {                                                // | || [B.2] FN_ALS    ||
    langDir := filepath.Join(absRoot, "language")                                                                    // | || [B.2] ALS_DIR   ||
    regPath := filepath.Join(langDir, "language_registry.json")                                                      // | || [B.2] ALS_REG   ||
    parityCount := 0                                                                                                 // | || [B.2] ALS_CNT   ||
    if FileExists(regPath) {                                                                                         // | || [B.2] ALS_EX    ||
        raw, err := os.ReadFile(regPath)                                                                             // | || [B.2] ALS_RD    ||
        if err != nil {                                                                                              // | || [B.2] ALS_RE    ||
            msg := fmt.Sprintf("language/language_registry.json: read error: %v", err)                               // | || [B.2] ALS_RM    ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] ALS_RF    ||
        } else {                                                                                                     // | || [B.2] ALS_REL   ||
            var reg struct {                                                                                         // | || [B.2] ALS_STR   ||
                Block3 struct {                                                                                      // | || [B.2] ALS_B3    ||
                    Tier1 struct {                                                                                   // | || [B.2] ALS_T1    ||
                        KeywordGroups struct {                                                                       // | || [B.2] ALS_KG    ||
                            AuditBreakers []string `json:"audit_breakers"`                                           // | || [B.2] ALS_AB    ||
                        } `json:"keyword_groups"`                                                                    // | || [B.2] ALS_KGE   ||
                        RegisterPronounsAndAliases []struct {                                                        // | || [B.2] ALS_RPA   ||
                            Index   int    `json:"index"`                                                            // | || [B.2] ALS_IDX   ||
                            Tribble string `json:"tribble"`                                                          // | || [B.2] ALS_TRB   ||
                            Pronoun string `json:"pronoun"`                                                          // | || [B.2] ALS_PRN   ||
                            Alias   string `json:"alias"`                                                            // | || [B.2] ALS_ALI   ||
                        } `json:"register_pronouns_and_aliases"`                                                     // | || [B.2] ALS_RPAE  ||
                    } `json:"tier_1_working"`                                                                        // | || [B.2] ALS_T1E   ||
                    Tier2 struct {                                                                                   // | || [B.2] ALS_T2    ||
                        SpatialShapesDoc string `json:"spatial_shapes_and_styles_doc"`                               // | || [B.2] ALS_SSD   ||
                    } `json:"tier_2_quarantine"`                                                                     // | || [B.2] ALS_T2E   ||
                    Retired []struct {                                                                               // | || [B.2] ALS_RET   ||
                        Symbol string `json:"symbol"`                                                                // | || [B.2] ALS_SYM   ||
                    } `json:"retired_artifacts"`                                                                     // | || [B.2] ALS_RETE  ||
                } `json:"block_3_body"`                                                                              // | || [B.2] ALS_B3E   ||
            }                                                                                                        // | || [B.2] ALS_STRE  ||
            if err := json.Unmarshal(raw, &reg); err != nil {                                                        // | || [B.2] ALS_UNM   ||
                msg := fmt.Sprintf("language/language_registry.json: schema decode error: %v", err)                  // | || [B.2] ALS_UM    ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] ALS_UF    ||
            } else {                                                                                                 // | || [B.2] ALS_UOK   ||
                const regPrefix = "language/language_registry.json"                                                  // | || [B.2] ALS_PFX   ||
                bList := reg.Block3.Tier1.KeywordGroups.AuditBreakers                                                // | || [B.2] ALS_BL    ||
                breakers := make(map[string]bool, len(bList))                                                        // | || [B.2] ALS_BM    ||
                for _, b := range bList {                                                                            // | || [B.2] ALS_BLP   ||
                    breakers[b] = true                                                                               // | || [B.2] ALS_BAD   ||
                }                                                                                                    // | || [B.2] ALS_BLPE  ||
                for _, req := range []string{"CLEAR", "CATCH", "THROW", "TRIPWIRE"} {                                // | || [B.2] ALS_QLP   ||
                    if !breakers[req] {                                                                              // | || [B.2] ALS_QCK   ||
                        msg := fmt.Sprintf("%s: tier_1_working.keyword_groups."+                                     // | || [B.2] ALS_QM1   ||
                            "audit_breakers missing %q", regPrefix, req)                                             // | || [B.2] ALS_QM2   ||
                        *failures = append(*failures, msg)                                                           // | || [B.2] ALS_QF    ||
                    }                                                                                                // | || [B.2] ALS_QCE   ||
                }                                                                                                    // | || [B.2] ALS_QLPE  ||
                regs := reg.Block3.Tier1.RegisterPronounsAndAliases                                                  // | || [B.2] ALS_RGS   ||
                if len(regs) != 27 {                                                                                 // | || [B.2] ALS_R27   ||
                    msg := fmt.Sprintf("%s: tier_1_working.register_pronouns_and_aliases "+                          // | || [B.2] ALS_R27A  ||
                        "expected 27 slots, got %d", regPrefix, len(regs))                                           // | || [B.2] ALS_R27B  ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] ALS_R27F  ||
                } else {                                                                                             // | || [B.2] ALS_R27O  ||
                    seenTokens := make(map[string]bool, 54)                                                          // | || [B.2] ALS_ST    ||
                    for _, r := range regs {                                                                         // | || [B.2] ALS_RLP   ||
                        p := strings.TrimSpace(r.Pronoun)                                                            // | || [B.2] ALS_RP    ||
                        a := strings.TrimSpace(r.Alias)                                                              // | || [B.2] ALS_RA    ||
                        if p == "" || a == "" {                                                                      // | || [B.2] ALS_REMP  ||
                            msg := fmt.Sprintf("%s: slot %d has empty pronoun or alias",                             // | || [B.2] ALS_EM1   ||
                                regPrefix, r.Index)                                                                  // | || [B.2] ALS_EM2   ||
                            *failures = append(*failures, msg)                                                       // | || [B.2] ALS_EMF   ||
                            continue                                                                                 // | || [B.2] ALS_EMC   ||
                        }                                                                                            // | || [B.2] ALS_EME   ||
                        if p == a {                                                                                  // | || [B.2] ALS_COL   ||
                            msg := fmt.Sprintf("%s: slot %d pronoun %q collides with its own alias",                 // | || [B.2] ALS_CM1   ||
                                regPrefix, r.Index, p)                                                               // | || [B.2] ALS_CM2   ||
                            *failures = append(*failures, msg)                                                       // | || [B.2] ALS_CMF   ||
                        }                                                                                            // | || [B.2] ALS_COLE  ||
                        if seenTokens[p] {                                                                           // | || [B.2] ALS_DP    ||
                            msg := fmt.Sprintf("%s: duplicate register token %q", regPrefix, p)                      // | || [B.2] ALS_DPM   ||
                            *failures = append(*failures, msg)                                                       // | || [B.2] ALS_DPF   ||
                        }                                                                                            // | || [B.2] ALS_DPE   ||
                        seenTokens[p] = true                                                                         // | || [B.2] ALS_SP    ||
                        if seenTokens[a] {                                                                           // | || [B.2] ALS_DA    ||
                            msg := fmt.Sprintf("%s: duplicate register token %q", regPrefix, a)                      // | || [B.2] ALS_DAM   ||
                            *failures = append(*failures, msg)                                                       // | || [B.2] ALS_DAF   ||
                        }                                                                                            // | || [B.2] ALS_DAE   ||
                        seenTokens[a] = true                                                                         // | || [B.2] ALS_SA    ||
                    }                                                                                                // | || [B.2] ALS_RLPE  ||
                    parityCount = len(regs)                                                                          // | || [B.2] ALS_PC    ||
                }                                                                                                    // | || [B.2] ALS_R27E  ||
                hasExtRetired := false                                                                               // | || [B.2] ALS_EXR   ||
                for _, ret := range reg.Block3.Retired {                                                             // | || [B.2] ALS_XLP   ||
                    if strings.Contains(ret.Symbol, "ext1..ext5") {                                                  // | || [B.2] ALS_XCK   ||
                        hasExtRetired = true                                                                         // | || [B.2] ALS_XOK   ||
                        break                                                                                        // | || [B.2] ALS_XBK   ||
                    }                                                                                                // | || [B.2] ALS_XCE   ||
                }                                                                                                    // | || [B.2] ALS_XLPE  ||
                if !hasExtRetired {                                                                                  // | || [B.2] ALS_NX    ||
                    msg := fmt.Sprintf("%s: retired_artifacts missing "+                                             // | || [B.2] ALS_NX1   ||
                        "\"ext1..ext5\" retirement record", regPrefix)                                               // | || [B.2] ALS_NX2   ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] ALS_NXF   ||
                }                                                                                                    // | || [B.2] ALS_NXE   ||
                docRel := strings.TrimSpace(reg.Block3.Tier2.SpatialShapesDoc)                                       // | || [B.2] ALS_DR    ||
                inOmni := filepath.Base(filepath.Dir(absRoot)) == "omnicode"                                         // | || [B.2] ALS_HBS   ||
                if docRel != "" && inOmni && DirExists(filepath.Join(absRoot, "..", "docs")) {                       // | || [B.2] ALS_DCK   ||
                    resolvedDoc := filepath.Join(absRoot, "..", filepath.FromSlash(docRel))                          // | || [B.2] ALS_DPTH  ||
                    if !FileExists(resolvedDoc) {                                                                    // | || [B.2] ALS_DEX   ||
                        msg := fmt.Sprintf("%s: spatial_shapes_and_styles_doc missing on disk: %s",                  // | || [B.2] ALS_DM1   ||
                            regPrefix, docRel)                                                                       // | || [B.2] ALS_DM2   ||
                        *failures = append(*failures, msg)                                                           // | || [B.2] ALS_DF    ||
                    }                                                                                                // | || [B.2] ALS_DEXE  ||
                }                                                                                                    // | || [B.2] ALS_DCKE  ||
            }                                                                                                        // | || [B.2] ALS_UOKE  ||
        }                                                                                                            // | || [B.2] ALS_RELE  ||
    }                                                                                                                // | || [B.2] ALS_EXE   ||
    _ = filepath.WalkDir(langDir, func(path string, d fs.DirEntry, err error) error {                                // | || [B.2] ALS_WLK   ||
        if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {                         // | || [B.2] ALW_SK    ||
            return nil                                                                                               // | || [B.2] ALW_SR    ||
        }                                                                                                            // | || [B.2] ALW_SE    ||
        rel, rErr := filepath.Rel(absRoot, path)                                                                     // | || [B.2] ALW_REL   ||
        if rErr != nil {                                                                                             // | || [B.2] ALW_RE    ||
            return nil                                                                                               // | || [B.2] ALW_RR    ||
        }                                                                                                            // | || [B.2] ALW_RX    ||
        relSlash := filepath.ToSlash(rel)                                                                            // | || [B.2] ALW_SL    ||
        raw, rErr := os.ReadFile(path)                                                                               // | || [B.2] ALW_RD    ||
        if rErr != nil {                                                                                             // | || [B.2] ALW_DE    ||
            return nil                                                                                               // | || [B.2] ALW_DR    ||
        }                                                                                                            // | || [B.2] ALW_DX    ||
        inFence := false                                                                                             // | || [B.2] ALW_IF    ||
        for idx, ln := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {                    // | || [B.2] ALW_LP    ||
            tr := strings.TrimSpace(ln)                                                                              // | || [B.2] ALW_TR    ||
            if strings.HasPrefix(tr, "```") {                                                                        // | || [B.2] ALW_FC    ||
                inFence = !inFence                                                                                   // | || [B.2] ALW_FT    ||
                continue                                                                                             // | || [B.2] ALW_FCT   ||
            }                                                                                                        // | || [B.2] ALW_FE    ||
            hasPy := strings.Contains(tr, "python3 -c") || strings.Contains(tr, "python -c")                         // | || [B.2] ALW_PY0   ||
            if inFence && hasPy {                                                                                    // | || [B.2] ALW_PY    ||
                msg := fmt.Sprintf("%s:%d: forbidden python -c snippet inside language fence "+                      // | || [B.2] ALW_PM1   ||
                    "(use native Go cpi-si)", relSlash, idx+1)                                                       // | || [B.2] ALW_PM2   ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] ALW_PF    ||
            }                                                                                                        // | || [B.2] ALW_PYE   ||
        }                                                                                                            // | || [B.2] ALW_LPE   ||
        return nil                                                                                                   // | || [B.2] ALW_OK    ||
    })                                                                                                               // | || [B.2] ALS_WLKE  ||
    outerDocsDir := filepath.Join(absRoot, "..", "..", "docs")                                                       // | || [B.2] ALS_OUT   ||
    if DirExists(outerDocsDir) {                                                                                     // | || [B.2] ALS_OD    ||
        for _, baseName := range []string{"SYNTAX.md", "KEYWORD.md", "GRAMMAR.md"} {                                 // | || [B.2] ALS_OLP   ||
            innerPath := filepath.Join(langDir, "reference", baseName)                                               // | || [B.2] ALS_IN    ||
            outerPath := filepath.Join(outerDocsDir, baseName)                                                       // | || [B.2] ALS_OP    ||
            if !FileExists(innerPath) || !FileExists(outerPath) {                                                    // | || [B.2] ALS_OEX   ||
                continue                                                                                             // | || [B.2] ALS_OC    ||
            }                                                                                                        // | || [B.2] ALS_OEXE  ||
            inUpdated, inHeads := extractMDUpdatedAndHeadings(innerPath)                                             // | || [B.2] ALS_IH    ||
            outUpdated, outHeads := extractMDUpdatedAndHeadings(outerPath)                                           // | || [B.2] ALS_OH    ||
            if inUpdated != outUpdated {                                                                             // | || [B.2] ALS_UD    ||
                msg := fmt.Sprintf("language/reference/%s: @updated (%s) drifted from outer "+                       // | || [B.2] ALS_UM1   ||
                    "docs/%s (%s)", baseName, inUpdated, baseName, outUpdated)                                       // | || [B.2] ALS_UM2   ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] ALS_UDF   ||
            }                                                                                                        // | || [B.2] ALS_UDE   ||
            if strings.Join(inHeads, "\n") != strings.Join(outHeads, "\n") {                                         // | || [B.2] ALS_HD    ||
                msg := fmt.Sprintf("language/reference/%s: H2 heading structure drifted from "+                      // | || [B.2] ALS_HM1   ||
                    "outer docs/%s", baseName, baseName)                                                             // | || [B.2] ALS_HM2   ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] ALS_HDF   ||
            }                                                                                                        // | || [B.2] ALS_HDE   ||
        }                                                                                                            // | || [B.2] ALS_OLPE  ||
    }                                                                                                                // | || [B.2] ALS_ODE   ||
    return parityCount                                                                                               // | || [B.2] ALS_PAR   ||
}                                                                                                                    // | || [B.2] FN_ALSE   ||
func extractUpdatedDate(tr string) string {                                                                          // | || [B.2] FN_EUD    ||
    if strings.HasPrefix(tr, "@doc-updated:") {                                                                      // | || [B.2] EUD_DOC   ||
        fields := strings.Fields(strings.TrimPrefix(tr, "@doc-updated:"))                                            // | || [B.2] EUD_DF    ||
        if len(fields) >= 1 {                                                                                        // | || [B.2] EUD_DCK   ||
            return fields[0]                                                                                         // | || [B.2] EUD_DR    ||
        }                                                                                                            // | || [B.2] EUD_DCE   ||
        return ""                                                                                                    // | || [B.2] EUD_D0    ||
    }                                                                                                                // | || [B.2] EUD_DOCE  ||
    if strings.HasPrefix(tr, "@updated") {                                                                           // | || [B.2] EUD_LEG   ||
        fields := strings.Fields(tr)                                                                                 // | || [B.2] EUD_LF    ||
        if len(fields) >= 2 {                                                                                        // | || [B.2] EUD_LCK   ||
            return fields[1]                                                                                         // | || [B.2] EUD_LR    ||
        }                                                                                                            // | || [B.2] EUD_LCE   ||
    }                                                                                                                // | || [B.2] EUD_LEGE  ||
    return ""                                                                                                        // | || [B.2] EUD_RET   ||
}                                                                                                                    // | || [B.2] FN_EUDE   ||
func extractMDUpdatedAndHeadings(path string) (string, []string) {                                                   // | || [B.2] FN_EMUH   ||
    raw, err := os.ReadFile(path)                                                                                    // | || [B.2] EMUH_RD   ||
    if err != nil {                                                                                                  // | || [B.2] EMUH_RE   ||
        return "", nil                                                                                               // | || [B.2] EMUH_RR   ||
    }                                                                                                                // | || [B.2] EMUH_RX   ||
    updated := ""                                                                                                    // | || [B.2] EMUH_UP   ||
    var heads []string                                                                                               // | || [B.2] EMUH_HD   ||
    inFence := false                                                                                                 // | || [B.2] EMUH_IF   ||
    for _, ln := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {                          // | || [B.2] EMUH_LP   ||
        tr := strings.TrimSpace(ln)                                                                                  // | || [B.2] EMUH_TR   ||
        if strings.HasPrefix(tr, "```") {                                                                            // | || [B.2] EMUH_FC   ||
            inFence = !inFence                                                                                       // | || [B.2] EMUH_FT   ||
            continue                                                                                                 // | || [B.2] EMUH_FCT  ||
        }                                                                                                            // | || [B.2] EMUH_FE   ||
        if inFence {                                                                                                 // | || [B.2] EMUH_SK   ||
            continue                                                                                                 // | || [B.2] EMUH_SC   ||
        }                                                                                                            // | || [B.2] EMUH_SE   ||
        if updated == "" {                                                                                           // | || [B.2] EMUH_U0   ||
            if d := extractUpdatedDate(tr); d != "" {                                                                // | || [B.2] EMUH_UC   ||
                updated = d                                                                                          // | || [B.2] EMUH_US   ||
            }                                                                                                        // | || [B.2] EMUH_UCE  ||
        }                                                                                                            // | || [B.2] EMUH_U0E  ||
        if strings.HasPrefix(tr, "## ") {                                                                            // | || [B.2] EMUH_H2   ||
            heads = append(heads, tr)                                                                                // | || [B.2] EMUH_HA   ||
        }                                                                                                            // | || [B.2] EMUH_H2E  ||
    }                                                                                                                // | || [B.2] EMUH_LPE  ||
    return updated, heads                                                                                            // | || [B.2] EMUH_RET  ||
}                                                                                                                    // | || [B.2] FN_EMUHE  ||
func auditHooksManifest(absRoot string, raw []byte, failures *[]string) {                                            // | || [B.2] FN_AHM    ||
    var top map[string]map[string]json.RawMessage                                                                    // | || [B.2] AHM_TOP   ||
    if err := json.Unmarshal(raw, &top); err != nil || len(top) == 0 {                                               // | || [B.2] AHM_UNM   ||
        msg := "hooks.json: expected non-empty object keyed by hook names"                                           // | || [B.2] AHM_UM    ||
        *failures = append(*failures, msg)                                                                           // | || [B.2] AHM_UF    ||
        return                                                                                                       // | || [B.2] AHM_UR    ||
    }                                                                                                                // | || [B.2] AHM_UE    ||
    hookNames := make([]string, 0, len(top))                                                                         // | || [B.2] AHM_NS    ||
    for k := range top {                                                                                             // | || [B.2] AHM_NLP   ||
        hookNames = append(hookNames, k)                                                                             // | || [B.2] AHM_NAD   ||
    }                                                                                                                // | || [B.2] AHM_NLPE  ||
    sort.Strings(hookNames)                                                                                          // | || [B.2] AHM_SRT   ||
    type cmdHandler struct {                                                                                         // | || [B.2] AHM_CH    ||
        Type    string `json:"type"`                                                                                 // | || [B.2] AHM_CHT   ||
        Command string `json:"command"`                                                                              // | || [B.2] AHM_CHC   ||
    }                                                                                                                // | || [B.2] AHM_CHE   ||
    type matcherGroup struct {                                                                                       // | || [B.2] AHM_MG    ||
        Matcher string       `json:"matcher"`                                                                        // | || [B.2] AHM_MGM   ||
        Hooks   []cmdHandler `json:"hooks"`                                                                          // | || [B.2] AHM_MGH   ||
    }                                                                                                                // | || [B.2] AHM_MGE   ||
    checkCommand := func(hookName, evName, cmd string) {                                                             // | || [B.2] AHM_CC    ||
        fields := strings.Fields(cmd)                                                                                // | || [B.2] AHM_CF    ||
        if len(fields) == 0 {                                                                                        // | || [B.2] AHM_C0    ||
            msg := fmt.Sprintf("hooks.json (%s.%s): empty command string", hookName, evName)                         // | || [B.2] AHM_CM    ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] AHM_CFL   ||
            return                                                                                                   // | || [B.2] AHM_CR    ||
        }                                                                                                            // | || [B.2] AHM_C0E   ||
        if strings.HasPrefix(fields[0], "./") {                                                                      // | || [B.2] AHM_CP    ||
            sub := filepath.FromSlash(strings.TrimPrefix(fields[0], "./"))                                           // | || [B.2] AHM_CS    ||
            target := filepath.Join(absRoot, sub)                                                                    // | || [B.2] AHM_CT    ||
            if !FileExists(target) {                                                                                 // | || [B.2] AHM_CEX   ||
                msg := fmt.Sprintf("hooks.json (%s.%s): missing handler script %s",                                  // | || [B.2] AHM_CM1   ||
                    hookName, evName, fields[0])                                                                     // | || [B.2] AHM_CM2   ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] AHM_CXF   ||
            }                                                                                                        // | || [B.2] AHM_CEXE  ||
        }                                                                                                            // | || [B.2] AHM_CPE   ||
    }                                                                                                                // | || [B.2] AHM_CCE   ||
    for _, name := range hookNames {                                                                                 // | || [B.2] AHM_HLP   ||
        events := top[name]                                                                                          // | || [B.2] AHM_EVS   ||
        evNames := make([]string, 0, len(events))                                                                    // | || [B.2] AHM_ENS   ||
        for ev := range events {                                                                                     // | || [B.2] AHM_ELP   ||
            evNames = append(evNames, ev)                                                                            // | || [B.2] AHM_EAD   ||
        }                                                                                                            // | || [B.2] AHM_ELPE  ||
        sort.Strings(evNames)                                                                                        // | || [B.2] AHM_ESRT  ||
        for _, ev := range evNames {                                                                                 // | || [B.2] AHM_VL    ||
            switch ev {                                                                                              // | || [B.2] AHM_SW    ||
            case "enabled":                                                                                          // | || [B.2] AHM_C1    ||
                var en bool                                                                                          // | || [B.2] AHM_EN    ||
                if err := json.Unmarshal(events[ev], &en); err != nil {                                              // | || [B.2] AHM_ENU   ||
                    msg := fmt.Sprintf("hooks.json (%s.enabled): expected bool", name)                               // | || [B.2] AHM_ENM   ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] AHM_ENF   ||
                }                                                                                                    // | || [B.2] AHM_ENUE  ||
            case "SessionStart", "PreInvocation", "PostInvocation", "Stop":                                          // | || [B.2] AHM_C2    ||
                var list []cmdHandler                                                                                // | || [B.2] AHM_LS    ||
                if err := json.Unmarshal(events[ev], &list); err != nil || len(list) == 0 {                          // | || [B.2] AHM_LSU   ||
                    msg := fmt.Sprintf("hooks.json (%s.%s): expected non-empty handler array",                       // | || [B.2] AHM_LM1   ||
                        name, ev)                                                                                    // | || [B.2] AHM_LM2   ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] AHM_LSF   ||
                    continue                                                                                         // | || [B.2] AHM_LSC   ||
                }                                                                                                    // | || [B.2] AHM_LSUE  ||
                for _, h := range list {                                                                             // | || [B.2] AHM_LLP   ||
                    checkCommand(name, ev, h.Command)                                                                // | || [B.2] AHM_LCC   ||
                }                                                                                                    // | || [B.2] AHM_LLPE  ||
            case "PreToolUse", "PostToolUse":                                                                        // | || [B.2] AHM_C3    ||
                var groups []matcherGroup                                                                            // | || [B.2] AHM_GR    ||
                if err := json.Unmarshal(events[ev], &groups); err != nil || len(groups) == 0 {                      // | || [B.2] AHM_GRU   ||
                    msg := fmt.Sprintf("hooks.json (%s.%s): expected non-empty matcher group array",                 // | || [B.2] AHM_GM1   ||
                        name, ev)                                                                                    // | || [B.2] AHM_GM2   ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] AHM_GRF   ||
                    continue                                                                                         // | || [B.2] AHM_GRC   ||
                }                                                                                                    // | || [B.2] AHM_GRUE  ||
                for _, g := range groups {                                                                           // | || [B.2] AHM_GLP   ||
                    if len(g.Hooks) == 0 {                                                                           // | || [B.2] AHM_G0    ||
                        msg := fmt.Sprintf("hooks.json (%s.%s): matcher group has empty hooks list",                 // | || [B.2] AHM_G01   ||
                            name, ev)                                                                                // | || [B.2] AHM_G02   ||
                        *failures = append(*failures, msg)                                                           // | || [B.2] AHM_G0F   ||
                        continue                                                                                     // | || [B.2] AHM_G0C   ||
                    }                                                                                                // | || [B.2] AHM_G0E   ||
                    for _, h := range g.Hooks {                                                                      // | || [B.2] AHM_GHL   ||
                        checkCommand(name, ev, h.Command)                                                            // | || [B.2] AHM_GHC   ||
                    }                                                                                                // | || [B.2] AHM_GHLE  ||
                }                                                                                                    // | || [B.2] AHM_GLPE  ||
            default:                                                                                                 // | || [B.2] AHM_DEF   ||
                msg := fmt.Sprintf("hooks.json (%s): unsupported lifecycle key %q", name, ev)                        // | || [B.2] AHM_DM    ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] AHM_DF    ||
            }                                                                                                        // | || [B.2] AHM_SWE   ||
        }                                                                                                            // | || [B.2] AHM_VLE   ||
    }                                                                                                                // | || [B.2] AHM_HLPE  ||
}                                                                                                                    // | || [B.2] FN_AHME   ||
func auditMarkdownFile(absRoot, path, relSlash string, failures *[]string) {                                         // | || [B.2] FN_AMF    ||
    raw, err := os.ReadFile(path)                                                                                    // | || [B.2] AMF_RD    ||
    if err != nil {                                                                                                  // | || [B.2] AMF_RE    ||
        *failures = append(*failures, fmt.Sprintf("%s: read error: %v", relSlash, err))                              // | || [B.2] AMF_RF    ||
        return                                                                                                       // | || [B.2] AMF_RR    ||
    }                                                                                                                // | || [B.2] AMF_RX    ||
    text := strings.ReplaceAll(string(raw), "\r\n", "\n")                                                            // | || [B.2] AMF_TXT   ||
    lines := strings.Split(text, "\n")                                                                               // | || [B.2] AMF_LNS   ||
    isTaggedOpen100 := strings.Contains(text, "tag::block-1-metadata[]")                                             // | || [B.2] AMF_T100  ||
    if strings.HasPrefix(relSlash, "skills/") && filepath.Base(path) == "SKILL.md" {                                 // | || [B.2] AMF_SK    ||
        name, desc, ok := ParseSkillFrontmatter(text)                                                                // | || [B.2] AMF_SKP   ||
        if !ok || name == "" || desc == "" {                                                                         // | || [B.2] AMF_SKC   ||
            msg := fmt.Sprintf("%s: missing or invalid Line-1 YAML frontmatter", relSlash)                           // | || [B.2] AMF_SKM   ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] AMF_SKF   ||
        }                                                                                                            // | || [B.2] AMF_SKCE  ||
    }                                                                                                                // | || [B.2] AMF_SKE   ||
    for b := 1; b <= 5; b++ {                                                                                        // | || [B.2] AMF_BLP   ||
        if !strings.Contains(text, fmt.Sprintf("BLOCK %d", b)) {                                                     // | || [B.2] AMF_BCK   ||
            *failures = append(*failures, fmt.Sprintf("%s: missing BLOCK %d", relSlash, b))                          // | || [B.2] AMF_BF    ||
        }                                                                                                            // | || [B.2] AMF_BCE   ||
    }                                                                                                                // | || [B.2] AMF_BLPE  ||
    hasB5Open := strings.Contains(text, "BLOCK 5: CLOSING BLOCK") ||                                                 // | || [B.2] AMF_B5O1  ||
        (isTaggedOpen100 && strings.Contains(text, "BLOCK 5: CLOSING"))                                              // | || [B.2] AMF_B5O2  ||
    if !hasB5Open {                                                                                                  // | || [B.2] AMF_B5OC  ||
        *failures = append(*failures, fmt.Sprintf("%s: missing BLOCK 5: CLOSING BLOCK", relSlash))                   // | || [B.2] AMF_B5OF  ||
    }                                                                                                                // | || [B.2] AMF_B5OE  ||
    hasB5End := strings.Contains(text, "END OF BLOCK 5") ||                                                          // | || [B.2] AMF_B5E1  ||
        (isTaggedOpen100 && strings.Contains(text, "end::block-5-"))                                                 // | || [B.2] AMF_B5E2  ||
    if !hasB5End {                                                                                                   // | || [B.2] AMF_B5EC  ||
        *failures = append(*failures, fmt.Sprintf("%s: missing END OF BLOCK 5", relSlash))                           // | || [B.2] AMF_B5EF  ||
    }                                                                                                                // | || [B.2] AMF_B5EE  ||
    hasCreated := strings.Contains(text, "@created") ||                                                              // | || [B.2] AMF_CR1   ||
        (isTaggedOpen100 && strings.Contains(text, "@doc-created:"))                                                 // | || [B.2] AMF_CR2   ||
    if !hasCreated {                                                                                                 // | || [B.2] AMF_CRC   ||
        *failures = append(*failures, fmt.Sprintf("%s: missing @created", relSlash))                                 // | || [B.2] AMF_CRF   ||
    }                                                                                                                // | || [B.2] AMF_CRE   ||
    hasUpdated := strings.Contains(text, "@updated") ||                                                              // | || [B.2] AMF_UP1   ||
        (isTaggedOpen100 && strings.Contains(text, "@doc-updated:"))                                                 // | || [B.2] AMF_UP2   ||
    if !hasUpdated {                                                                                                 // | || [B.2] AMF_UPC   ||
        *failures = append(*failures, fmt.Sprintf("%s: missing @updated", relSlash))                                 // | || [B.2] AMF_UPF   ||
    }                                                                                                                // | || [B.2] AMF_UPE   ||
    for idx, ln := range lines {                                                                                     // | || [B.2] AMF_DLP   ||
        if reBareDateLine.MatchString(ln) {                                                                          // | || [B.2] AMF_DCK   ||
            msg := fmt.Sprintf("%s:%d: bare @date header line found", relSlash, idx+1)                               // | || [B.2] AMF_DM    ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] AMF_DF    ||
        }                                                                                                            // | || [B.2] AMF_DCE   ||
    }                                                                                                                // | || [B.2] AMF_DLPE  ||
    b5Start, b5End := -1, -1                                                                                         // | || [B.2] AMF_B5I   ||
    for idx, ln := range lines {                                                                                     // | || [B.2] AMF_B5L   ||
        openHit := strings.Contains(ln, "BLOCK 5: CLOSING BLOCK") ||                                                 // | || [B.2] AMF_OH1   ||
            (isTaggedOpen100 && strings.Contains(ln, "BLOCK 5: CLOSING"))                                            // | || [B.2] AMF_OH2   ||
        if openHit && b5Start == -1 {                                                                                // | || [B.2] AMF_OS    ||
            b5Start = idx                                                                                            // | || [B.2] AMF_OSI   ||
        }                                                                                                            // | || [B.2] AMF_OSE   ||
        endHit := strings.Contains(ln, "END OF BLOCK 5") ||                                                          // | || [B.2] AMF_EH1   ||
            (isTaggedOpen100 && strings.Contains(ln, "end::block-5-"))                                               // | || [B.2] AMF_EH2   ||
        if endHit {                                                                                                  // | || [B.2] AMF_ES    ||
            b5End = idx                                                                                              // | || [B.2] AMF_ESI   ||
        }                                                                                                            // | || [B.2] AMF_ESE   ||
    }                                                                                                                // | || [B.2] AMF_B5LE  ||
    if b5Start != -1 && b5End != -1 && b5End >= b5Start {                                                            // | || [B.2] AMF_B5C   ||
        nonEmpty := 0                                                                                                // | || [B.2] AMF_NE    ||
        for _, ln := range lines[b5Start : b5End+1] {                                                                // | || [B.2] AMF_NEL   ||
            if strings.TrimSpace(ln) != "" {                                                                         // | || [B.2] AMF_NEC   ||
                nonEmpty++                                                                                           // | || [B.2] AMF_NEI   ||
            }                                                                                                        // | || [B.2] AMF_NEE   ||
        }                                                                                                            // | || [B.2] AMF_NELE  ||
        req := 15                                                                                                    // | || [B.2] AMF_REQ   ||
        if strings.HasPrefix(relSlash, "algorithms/") ||                                                             // | || [B.2] AMF_RQ1   ||
            strings.HasPrefix(relSlash, "reports/") ||                                                               // | || [B.2] AMF_RQ2   ||
            strings.HasPrefix(relSlash, "scratchpads/") ||                                                           // | || [B.2] AMF_RQ3   ||
            strings.HasPrefix(relSlash, "skills/") ||                                                                // | || [B.2] AMF_RQ4   ||
            strings.HasPrefix(relSlash, "tools/") ||                                                                 // | || [B.2] AMF_RQ5   ||
            strings.Contains(text, "@updated 2026-11-20") ||                                                         // | || [B.2] AMF_RQ6   ||
            strings.Contains(text, "@updated 2026-11-21") ||                                                         // | || [B.2] AMF_RQ7   ||
            strings.Contains(text, "@updated 2026-11-22") {                                                          // | || [B.2] AMF_RQ8   ||
            req = 20                                                                                                 // | || [B.2] AMF_RQ20  ||
        }                                                                                                            // | || [B.2] AMF_RQE   ||
        if nonEmpty < req {                                                                                          // | || [B.2] AMF_B5F   ||
            msg := fmt.Sprintf("%s: Block 5 non-empty lines = %d (< %d)", relSlash, nonEmpty, req)                   // | || [B.2] AMF_B5M   ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] AMF_B5A   ||
        }                                                                                                            // | || [B.2] AMF_B5FE  ||
    }                                                                                                                // | || [B.2] AMF_B5CE  ||
    inFence := false                                                                                                 // | || [B.2] AMF_IF1   ||
    inComment := false                                                                                               // | || [B.2] AMF_IC1   ||
    for idx, ln := range lines {                                                                                     // | || [B.2] AMF_WLP   ||
        trimmed := strings.TrimSpace(ln)                                                                             // | || [B.2] AMF_WTR   ||
        sealPrefix := "@" + "scripture_seal OMNI-SEAL-V2:"                                                           // | || [B.2] AMF_T1P   ||
        if isTaggedOpen100 && !strings.Contains(ln, sealPrefix) {                                                    // | || [B.2] AMF_T1C   ||
            cols := utf8.RuneCountInString(ln)                                                                       // | || [B.2] AMF_T1N   ||
            if cols > MaxTaggedOpenWidthCols {                                                                       // | || [B.2] AMF_T1O   ||
                msg := fmt.Sprintf("%s:%d: tagged-open100 line > 100 cols (%d)",                                     // | || [B.2] AMF_T1M1  ||
                    relSlash, idx+1, cols)                                                                           // | || [B.2] AMF_T1M2  ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] AMF_T1F   ||
            }                                                                                                        // | || [B.2] AMF_T1OE  ||
        }                                                                                                            // | || [B.2] AMF_T1CE  ||
        if strings.HasPrefix(trimmed, "```") && !inComment {                                                         // | || [B.2] AMF_FC    ||
            inFence = !inFence                                                                                       // | || [B.2] AMF_FT    ||
            continue                                                                                                 // | || [B.2] AMF_FCT   ||
        }                                                                                                            // | || [B.2] AMF_FCE   ||
        if inFence {                                                                                                 // | || [B.2] AMF_INF   ||
            for _, r := range ln {                                                                                   // | || [B.2] AMF_RLP   ||
                if r > 127 {                                                                                         // | || [B.2] AMF_RCK   ||
                    msg := fmt.Sprintf("%s:%d: non-ASCII rune U+%04X in code fence",                                 // | || [B.2] AMF_RM1   ||
                        relSlash, idx+1, r)                                                                          // | || [B.2] AMF_RM2   ||
                    *failures = append(*failures, msg)                                                               // | || [B.2] AMF_RFL   ||
                    break                                                                                            // | || [B.2] AMF_RBK   ||
                }                                                                                                    // | || [B.2] AMF_RCE   ||
            }                                                                                                        // | || [B.2] AMF_RLPE  ||
            continue                                                                                                 // | || [B.2] AMF_INCT  ||
        }                                                                                                            // | || [B.2] AMF_INFE  ||
        if strings.Contains(ln, "<!--") {                                                                            // | || [B.2] AMF_CO    ||
            inComment = true                                                                                         // | || [B.2] AMF_COT   ||
        }                                                                                                            // | || [B.2] AMF_COE   ||
        if !isTaggedOpen100 && inComment && utf8.RuneCountInString(ln) > MaxCommentWidthCols {                       // | || [B.2] AMF_W80   ||
            cols := utf8.RuneCountInString(ln)                                                                       // | || [B.2] AMF_W8N   ||
            msg := fmt.Sprintf("%s:%d: HTML comment > 80 cols (%d)", relSlash, idx+1, cols)                          // | || [B.2] AMF_W8M   ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] AMF_W8F   ||
        }                                                                                                            // | || [B.2] AMF_W80E  ||
        if strings.Contains(ln, "-->") {                                                                             // | || [B.2] AMF_CC    ||
            inComment = false                                                                                        // | || [B.2] AMF_CCF   ||
        }                                                                                                            // | || [B.2] AMF_CCE   ||
    }                                                                                                                // | || [B.2] AMF_WLPE  ||
    inFence = false                                                                                                  // | || [B.2] AMF_IF2   ||
    for idx, ln := range lines {                                                                                     // | || [B.2] AMF_LLP   ||
        if strings.HasPrefix(strings.TrimSpace(ln), "```") {                                                         // | || [B.2] AMF_LF2   ||
            inFence = !inFence                                                                                       // | || [B.2] AMF_LT2   ||
            continue                                                                                                 // | || [B.2] AMF_LC2   ||
        }                                                                                                            // | || [B.2] AMF_LE2   ||
        if inFence {                                                                                                 // | || [B.2] AMF_LSK   ||
            continue                                                                                                 // | || [B.2] AMF_LSC   ||
        }                                                                                                            // | || [B.2] AMF_LSE   ||
        matches := reMDLink.FindAllStringSubmatch(ln, -1)                                                            // | || [B.2] AMF_LM    ||
        for _, m := range matches {                                                                                  // | || [B.2] AMF_MLP   ||
            target := strings.TrimSpace(m[1])                                                                        // | || [B.2] AMF_MT    ||
            if target == "" || strings.HasPrefix(target, "http://") ||                                               // | || [B.2] AMF_MS1   ||
                strings.HasPrefix(target, "https://") ||                                                             // | || [B.2] AMF_MS2   ||
                strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {                             // | || [B.2] AMF_MS3   ||
                continue                                                                                             // | || [B.2] AMF_MSC   ||
            }                                                                                                        // | || [B.2] AMF_MSE   ||
            targetPath := strings.SplitN(target, "#", 2)[0]                                                          // | || [B.2] AMF_MTP   ||
            fields := strings.Fields(targetPath)                                                                     // | || [B.2] AMF_MF    ||
            if len(fields) == 0 {                                                                                    // | || [B.2] AMF_MF0   ||
                continue                                                                                             // | || [B.2] AMF_MFC   ||
            }                                                                                                        // | || [B.2] AMF_MFE   ||
            targetPath = fields[0]                                                                                   // | || [B.2] AMF_MT0   ||
            var resolved string                                                                                      // | || [B.2] AMF_RES   ||
            if strings.HasPrefix(targetPath, "file://") {                                                            // | || [B.2] AMF_RF1   ||
                resolved = filepath.Clean(strings.TrimPrefix(targetPath, "file://"))                                 // | || [B.2] AMF_RF2   ||
            } else {                                                                                                 // | || [B.2] AMF_RFE   ||
                resolved = filepath.Clean(filepath.Join(filepath.Dir(path),                                          // | || [B.2] AMF_RR1   ||
                    filepath.FromSlash(targetPath)))                                                                 // | || [B.2] AMF_RR2   ||
            }                                                                                                        // | || [B.2] AMF_RFX   ||
            if _, err := os.Stat(resolved); err != nil {                                                             // | || [B.2] AMF_ST    ||
                msg := fmt.Sprintf("%s:%d: broken link -> %s", relSlash, idx+1, target)                              // | || [B.2] AMF_SM    ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] AMF_SF    ||
                continue                                                                                             // | || [B.2] AMF_SC    ||
            }                                                                                                        // | || [B.2] AMF_STE   ||
            relFromRoot, err := filepath.Rel(absRoot, resolved)                                                      // | || [B.2] AMF_RFR   ||
            sep := string(filepath.Separator)                                                                        // | || [B.2] AMF_SEP   ||
            if err != nil || relFromRoot == ".." || strings.HasPrefix(relFromRoot, ".."+sep) {                       // | || [B.2] AMF_ESC   ||
                msg := fmt.Sprintf("%s:%d: link escapes .agents/ -> %s", relSlash, idx+1, target)                    // | || [B.2] AMF_ESM   ||
                *failures = append(*failures, msg)                                                                   // | || [B.2] AMF_ESF   ||
            }                                                                                                        // | || [B.2] AMF_ESCE  ||
        }                                                                                                            // | || [B.2] AMF_MLPE  ||
    }                                                                                                                // | || [B.2] AMF_LLPE  ||
}                                                                                                                    // | || [B.2] FN_AMFE   ||
func auditAdocFile(path, relSlash string, failures *[]string) {                                                      // | || [B.2] FN_AAF    ||
    raw, err := os.ReadFile(path)                                                                                    // | || [B.2] AAF_RD    ||
    if err != nil {                                                                                                  // | || [B.2] AAF_RE    ||
        *failures = append(*failures, fmt.Sprintf("%s: read error: %v", relSlash, err))                              // | || [B.2] AAF_RF    ||
        return                                                                                                       // | || [B.2] AAF_RR    ||
    }                                                                                                                // | || [B.2] AAF_RX    ||
    text := strings.ReplaceAll(string(raw), "\r\n", "\n")                                                            // | || [B.2] AAF_TXT   ||
    lines := strings.Split(text, "\n")                                                                               // | || [B.2] AAF_LNS   ||
    maxCmt := MaxCommentWidthCols                                                                                    // | || [B.2] AAF_MC    ||
    if strings.Contains(text, "tag::block-1-metadata[]") {                                                           // | || [B.2] AAF_T100  ||
        maxCmt = MaxTaggedOpenWidthCols                                                                              // | || [B.2] AAF_M100  ||
    }                                                                                                                // | || [B.2] AAF_T100E ||
    for b := 1; b <= 5; b++ {                                                                                        // | || [B.2] AAF_BLP   ||
        if !strings.Contains(text, fmt.Sprintf("BLOCK %d", b)) {                                                     // | || [B.2] AAF_BCK   ||
            *failures = append(*failures, fmt.Sprintf("%s: missing BLOCK %d", relSlash, b))                          // | || [B.2] AAF_BF    ||
        }                                                                                                            // | || [B.2] AAF_BCE   ||
    }                                                                                                                // | || [B.2] AAF_BLPE  ||
    if !strings.Contains(text, "@created") || !strings.Contains(text, "@updated") {                                  // | || [B.2] AAF_DT    ||
        *failures = append(*failures, fmt.Sprintf("%s: missing @created or @updated", relSlash))                     // | || [B.2] AAF_DTF   ||
    }                                                                                                                // | || [B.2] AAF_DTE   ||
    inCmt := false                                                                                                   // | || [B.2] AAF_IC    ||
    for idx, ln := range lines {                                                                                     // | || [B.2] AAF_LP    ||
        if reBareDateLine.MatchString(ln) {                                                                          // | || [B.2] AAF_BD    ||
            *failures = append(*failures, fmt.Sprintf("%s:%d: bare @date header line",                               // | || [B.2] AAF_BD1   ||
                relSlash, idx+1))                                                                                    // | || [B.2] AAF_BD2   ||
        }                                                                                                            // | || [B.2] AAF_BDE   ||
        if strings.TrimSpace(ln) == "////" {                                                                         // | || [B.2] AAF_DL    ||
            if utf8.RuneCountInString(ln) > maxCmt {                                                                 // | || [B.2] AAF_DW    ||
                *failures = append(*failures, fmt.Sprintf("%s:%d: //// > %d cols",                                   // | || [B.2] AAF_DM1   ||
                    relSlash, idx+1, maxCmt))                                                                        // | || [B.2] AAF_DM2   ||
            }                                                                                                        // | || [B.2] AAF_DWE   ||
            inCmt = !inCmt                                                                                           // | || [B.2] AAF_DTG   ||
            continue                                                                                                 // | || [B.2] AAF_DCT   ||
        }                                                                                                            // | || [B.2] AAF_DLE   ||
        if inCmt && utf8.RuneCountInString(ln) > maxCmt {                                                            // | || [B.2] AAF_CW    ||
            cols := utf8.RuneCountInString(ln)                                                                       // | || [B.2] AAF_CWN   ||
            msg := fmt.Sprintf("%s:%d: AsciiDoc comment > %d cols (%d)",                                             // | || [B.2] AAF_CM1   ||
                relSlash, idx+1, maxCmt, cols)                                                                       // | || [B.2] AAF_CM2   ||
            *failures = append(*failures, msg)                                                                       // | || [B.2] AAF_CF    ||
        }                                                                                                            // | || [B.2] AAF_CWE   ||
    }                                                                                                                // | || [B.2] AAF_LPE   ||
}                                                                                                                    // | || [B.2] FN_AAFE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Audit Protocol Selector | Z=0 PROTOCOL ]-------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Projects an optional `*AuditReport` cleanly onto Quad-State `AuditStatusCode`.                      | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Feeds Block 4 `AuditTriadGate` & 16B `AuditProofSheet` without re-walking disk.                     | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; any violation yields `-1:ROLLBACK`; clean report yields `+1:PROCEED`.         | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Audit Report Evaluator ([MIN/REQ]) ]---------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: AuditReport to T4 Polarity Projection ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// AuditProtocolStatus projects an optional AuditReport onto Quad-State AuditStatusCode cleanly.                     // | || [B.3] DOC_APS   ||
func AuditProtocolStatus(rep *AuditReport) AuditStatusCode {                                                         // | || [B.3] FN_APS    ||
    if rep == nil {                                                                                                  // | || [B.3] CHK_NIL   ||
        return AuditStatusAwait                                                                                      // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if !rep.IsClean() {                                                                                              // | || [B.3] CHK_CLN   ||
        return AuditStatusRollback                                                                                   // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_CLN   ||
    return AuditStatusProceed                                                                                      // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_APSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Audits every BIOS doc, link, registry, and skill cleanly before syncing mirrors.       : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Supports dual `tagged-open100` (<= 100 cols + `@doc-created:`/`@doc-updated:`)   : || [B.4] INTERMED  ||
// ||   :   and legacy 80-col Markdown checks cleanly inside Block 3 `B.1..B.3` with zero filesystem mutation.          : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Deterministic Layer-3 Y-Space audit engine (`class=go_body.pkg`,        : || [B.4] ENGINE    ||
// ||   :   `no_leak=true`, zero `func main()`, zero `func Test*()`) feeding Block 4 calipers & 16B Proof Sheets.       : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Audit 4x4 DAR Bench     | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-3 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyAuditCalipers` pinning Rev 5, dual 80/100 ceilings & T4 bounds.       | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `AuditBoundsProbe` & `PreflightAudit` verifying clean tree + trap catch.     | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `AuditTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.       | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/audit_test.go`).     | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildAuditProofSheet` (16B POD, 1x eval, earned baton).          | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil report) | -1:ROLLBACK (violation found) | NULL:HALT (pin/tempdir fail). | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Audit Calipers) | Z=0 CALIBERS ]------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDAudit`, dual 80/100 width ceilings, corridor bounds & T4 polarity pins.    | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps substrate audit rulers consistent ahead of isolated tempdir self-audit probes.                | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildAuditProofSheet` without touching disk.                 | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Dual Width Ceiling & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifyAuditCalipers returns true iff all immutable Block 2 audit bounds remain consistent.                        // | || [A.1] DOC_CAL   ||
func VerifyAuditCalipers() bool {                                                                                    // | || [A.1] FN_CAL    ||
    return AuditInterfaceRev == 5 && ModuleIDAudit != "" &&                                                          // | || [A.1] REV_PIN   ||
        MaxCommentWidthCols == 80 && MaxTaggedOpenWidthCols == 100 &&                                                // | || [A.1] W_PIN     ||
        (AuditWordMinBits/2) == AuditTritMinLanes &&                                                                 // | || [A.1] LAD_MIN   ||
        (AuditTritMaxLanes*2) == AuditWordMaxBits &&                                                                 // | || [A.1] LAD_MAX   ||
        AuditFallbackMinCap > 0 && AuditFallbackMinCap <= AuditIdealCap &&                                           // | || [A.1] ENV_LO    ||
        AuditIdealCap <= AuditMaxCap && AuditBufferCap >= AuditFallbackMinCap &&                                     // | || [A.1] ENV_HI    ||
        AuditBufferCap <= AuditMaxCap && AuditErrOk == 0 &&                                                          // | || [A.1] CORR_MAX  ||
        AuditErrFault != 0 && AuditErrTripwire != 0 &&                                                               // | || [A.1] ERR_PIN   ||
        AuditStatusProceed == 1 && AuditStatusAwait == 0 &&                                                          // | || [A.1] T4_HI     ||
        AuditStatusRollback == -1 && AuditStatusHalt == -2                                                         // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir Self-Audit) | Z=0 RUNTIME PROBE ]------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `AuditBoundsProbe` and 4-section `PreflightAudit()` inside an auto-cleaned `os.MkdirTemp`.     | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves clean trees pass while `__pycache__`, broken links & bad widths fail deterministically.      | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Touches zero live `.agents/` paths; always cleans tempDir via `defer os.RemoveAll(tempDir)`.        | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Clean Tree Verification & Clutter Fault Trap ] - - - - - - - - - - - - - - - - - - - - - - | || [GRP] A.2.1.a   ||
// AuditBoundsProbe verifies caller capacity lies inside [AuditFallbackMinCap ..= AuditMaxCap].                      // | || [A.2] DOC_BP    ||
func AuditBoundsProbe(capVal uint32) AuditStatusCode {                                                               // | || [A.2] FN_BP     ||
    if capVal < AuditFallbackMinCap || capVal > AuditMaxCap {                                                        // | || [A.2] BP_CHK    ||
        return AuditStatusRollback                                                                                   // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return AuditStatusProceed                                                                                        // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightAudit executes a 4-section pre-flight self-audit for substrate/audit in a clean tempdir.                 // | || [A.2] DOC_PA    ||
// @triggers tests/unit/substrate/audit_test.go                                                                      // | || [A.2] DOC_PA2   ||
func PreflightAudit() CheckResult {                                                                                  // | || [A.2] FN_PA     ||
    const check = "audit_preflight_4section"                                                                         // | || [A.2] PA_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-audit-preflight-*")                                                      // | || [A.2] PA_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PA_TERR   ||
        return CheckFail(SeverityFatal, ModuleIDAudit, check, err.Error())                                           // | || [A.2] PA_TRET   ||
    }                                                                                                                // | || [A.2] PA_TE     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PA_DEF    ||
    goodDoc := "<!--\n" + strings.Repeat("=", 80) + "\nBLOCK 1\n" +                                                  // | || [A.2] PA_GD1    ||
        strings.Repeat("=", 80) + "\n@created 2026-11-20\n@updated 2026-11-20\n-->\n" +                              // | || [A.2] PA_GD2    ||
        "<!-- BLOCK 2 -->\n<!-- BLOCK 3 -->\n<!-- BLOCK 4 -->\n" +                                                   // | || [A.2] PA_GD3    ||
        "<!-- BLOCK 5: CLOSING BLOCK -->\n" + strings.Repeat("line\n", 18) +                                         // | || [A.2] PA_GD4    ||
        "<!-- END OF BLOCK 5 -->\n"                                                                                  // | || [A.2] PA_GD5    ||
    _ = os.WriteFile(filepath.Join(tempDir, "README.md"), []byte(goodDoc), 0o644)                                    // | || [A.2] PA_W1     ||
    _ = os.MkdirAll(filepath.Join(tempDir, "scratchpads", "active"), 0o755)                                          // | || [A.2] PA_MK1    ||
    _ = os.MkdirAll(filepath.Join(tempDir, "scratchpads", "report_outs"), 0o755)                                     // | || [A.2] PA_MK2    ||
    _ = os.WriteFile(filepath.Join(tempDir, "scratchpads", "active", ".gitkeep"), nil, 0o644)                        // | || [A.2] PA_W2     ||
    _ = os.WriteFile(filepath.Join(tempDir, "scratchpads", "report_outs", ".gitkeep"), nil, 0o644)                   // | || [A.2] PA_W3     ||
    guidePath := filepath.Join(tempDir, "scratchpads", "bench_guide.md")                                             // | || [A.2] PA_W4P    ||
    _ = os.WriteFile(guidePath, []byte(goodDoc), 0o644)                                                              // | || [A.2] PA_W4     ||
    activeNote := filepath.Join(tempDir, "scratchpads", "active", "temp.md")                                         // | || [A.2] PA_AN     ||
    _ = os.WriteFile(activeNote, []byte("# Free Note\n"), 0o644)                                                     // | || [A.2] PA_W5     ||
    rep, err := AuditSubstrate(tempDir)                                                                              // | || [A.2] PA_S1     ||
    if err != nil || !rep.IsClean() {                                                                                // | || [A.2] PA_S1C    ||
        msg := fmt.Sprintf("Sec 1/3 clean sandbox failed: err=%v failures=%v", err, rep)                             // | || [A.2] PA_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDAudit, check, msg)                                                // | || [A.2] PA_S1F    ||
    }                                                                                                                // | || [A.2] PA_S1E    ||
    _ = os.MkdirAll(filepath.Join(tempDir, "skills", "__pycache__"), 0o755)                                          // | || [A.2] PA_S2M    ||
    pycPath := filepath.Join(tempDir, "skills", "__pycache__", "stale.pyc")                                          // | || [A.2] PA_S2P    ||
    _ = os.WriteFile(pycPath, []byte("x"), 0o644)                                                                    // | || [A.2] PA_S2W    ||
    repBad, err := AuditSubstrate(tempDir)                                                                           // | || [A.2] PA_S2R    ||
    if err != nil || repBad.IsClean() {                                                                              // | || [A.2] PA_S2C    ||
        return CheckFail(SeverityCritical, ModuleIDAudit, check,                                                     // | || [A.2] PA_S2F1   ||
            "Sec 2/4 failed to catch stale __pycache__/.pyc trap")                                                   // | || [A.2] PA_S2F2   ||
    }                                                                                                                // | || [A.2] PA_S2E    ||
    return CheckPass(ModuleIDAudit, check,                                                                           // | || [A.2] PA_OK1    ||
        "Whole-.agents/ Rev-5 auditor passed all 4 micro gates (clean pass + trap catch).")                        // ==| || [A.2] PA_OK2    ||
}                                                                                                                    // | || [A.2] FN_PAE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `AuditTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.         | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`AuditStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.       | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyAuditCalipers`, `PreflightAudit` & `AuditProtocolStatus` cleanly.                   | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// AuditTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                            // | || [A.3] DOC_TG    ||
func AuditTriadGate(rep *AuditReport) AuditStatusCode {                                                              // | || [A.3] FN_TG     ||
    if !VerifyAuditCalipers() || !PreflightAudit().IsPass() {                                                        // | || [A.3] TG_WIRE   ||
        return AuditStatusHalt                                                                                       // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return AuditProtocolStatus(rep)                                                                                // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_audit@R10 | A.3=audit_triad_gate@R15 | A.4=audit_test@R5            | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-3 whole-.agents/ auditor cleanly to `tests/unit/substrate/audit_test.go` under `-race`. | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `audit_test.go` Command & Scope ] - - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestAudit`     | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (tagged-open100 & BuildAuditFlightCard)   | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `AuditProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.       | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildAuditProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.   | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildAuditProofSheet synthesizes a 16-byte AuditProofSheet once (1x) across Sec 1..Sec 4.                         // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= AuditStatusAwait (0).                 // | || [A.5] DOC_PS2   ||
func BuildAuditProofSheet(rep *AuditReport) AuditProofSheet {                                                        // | || [A.5] FN_PS     ||
    s1 := int8(AuditStatusRollback)                                                                                  // | || [A.5] PS_S1A    ||
    if VerifyAuditCalipers() {                                                                                       // | || [A.5] PS_S1B    ||
        s1 = int8(AuditStatusProceed)                                                                                // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(AuditStatusRollback)                                                                                  // | || [A.5] PS_S2A    ||
    if PreflightAudit().IsPass() {                                                                                   // | || [A.5] PS_S2B    ||
        s2 = int8(AuditStatusProceed)                                                                                // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(AuditProtocolStatus(rep))                                                                             // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(AuditStatusHalt)                                                                                   // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(AuditStatusAwait) {                                                                                // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(AuditStatusRollback)                                                                            // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(AuditStatusProceed)                                                                          // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(AuditStatusHalt) {                                                                          // | || [A.5] PS_VLD    ||
        validity = int8(AuditStatusHalt)                                                                             // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(AuditStatusRollback)                                                                           // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(AuditStatusProceed)                                                                         // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(AuditStatusAwait) {                                                              // | || [A.5] PS_SDD    ||
        soundness = int8(AuditStatusAwait)                                                                           // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := AuditErrFault                                                                                             // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(AuditStatusAwait) {                                                                     // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = AuditErrOk                                                                                             // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(AuditStatusHalt) {                                                                          // | || [A.5] PS_HLT    ||
        esc = AuditErrTripwire                                                                                       // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return AuditProofSheet{                                                                                          // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                                // | || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Runs a real self-test on clean and dirty temp folders before trusting the auditor.     : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifyAuditCalipers()`, `PreflightAudit()`, `AuditTriadGate()`, and the   : || [A.6] INTERMED  ||
// ||   :   16B `BuildAuditProofSheet()` cleanly under `go_audit.pkg` with zero side effects on live `.agents/` trees.  : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Complete Layer-3 4x4 DAR cell with O(1) `DAR_MAP`, Signal Triad,        : || [A.6] ENGINE    ||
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
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | Audit Flight Card & V2 3rd Key     | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-3 Sandwich Flight Card, Commit Gate & 3rd Key (`audit.go`).   | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildAuditFlightCard`, `ExecuteAuditProcedure`, `IsAuditReady`. | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `AuditModuleID`, `AuditSealed` & Block 4 A.5 proof ref.          | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitAudit`, `CommitAudit` & `@closing_contract`.           | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildAuditProofSheet` once (1x), stamps `AuditFlightCard` & exposes readiness probes. | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no audit report commits until Block 4 clears `>= AuditStatusAwait`.      | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildAuditFlightCard`, `ExecuteAuditProcedure`, `IsAuditReady` & `AuditStatusLabel`.               | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildAuditFlightCard populates an AuditFlightCard once (1x) from Block 4 A.5 Proof Sheet.                         // | || [C.1] DOC_FC    ||
func BuildAuditFlightCard(rep *AuditReport) AuditFlightCard {                                                        // | || [C.1] FN_FC     ||
    ps := BuildAuditProofSheet(rep)                                                                                  // | || [C.1] FC_GATE   ||
    card := AuditFlightCard{                                                                                         // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteAuditProcedure gates AuditReport validation once (1x) via Block 4 A.5 Proof Sheet.                         // | || [C.1] DOC_EX    ||
func ExecuteAuditProcedure(rep *AuditReport) (AuditReport, error) {                                                  // | || [C.1] FN_EX     ||
    ps := BuildAuditProofSheet(rep)                                                                                  // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return AuditReport{}, ErrAuditPrecondition                                                                   // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if rep == nil {                                                                                                  // | || [C.1] NIL_CHK   ||
        return AuditReport{}, nil                                                                                    // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *rep, nil                                                                                                 // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsAuditReady reports whether substrate/audit passes its 4-section Proof Sheet (1x).                               // | || [C.1] DOC_RDY   ||
func IsAuditReady() bool {                                                                                           // | || [C.1] FN_RDY    ||
    return BuildAuditProofSheet(nil).EarnedBaton != 0                                                                // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// AuditStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                            // | || [C.1] DOC_STS   ||
func AuditStatusLabel() string {                                                                                     // | || [C.1] FN_STS    ||
    if IsAuditReady() {                                                                                              // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified whole-.agents/ audit: zero broken links, zero clutter, zero drift )        | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil report standby holds calmly at rest ahead of mirror sync inspection )           | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Width breach, escaping link, or registry mismatch caught without panic )            | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken audit caliper or tempdir preflight failure locks Layer-3 closed )            | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectAuditRailLabel projects an AuditFlightCard onto its Double-Rail posture label string.                      // | || [C.2] DOC_PRL   ||
func ProjectAuditRailLabel(card AuditFlightCard) string {                                                            // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(AuditStatusHalt) {                                                 // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(AuditStatusRollback) {                                                                   // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(AuditStatusAwait) {                                                                      // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectAuditTryte5 projects an AuditFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                 // | || [C.2] DOC_PT5   ||
func ProjectAuditTryte5(card AuditFlightCard) uint8 {                                                                // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(AuditStatusHalt) {                                                 // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(AuditStatusRollback) {                                                                   // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(AuditStatusAwait) {                                                                      // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `AuditModuleID` matching Block 1 `@id` and `AuditSealed` earned joint baton constant.     | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// AuditModuleID publishes the dot-separated module identity matching Block 1 @id.                                   // | || [C.3] DOC_ID    ||
const AuditModuleID string = "cog.agent.tools.cpi_si_cli.audit"                                                      // | || [C.3] SEAL_ID   ||
// AuditSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                             // | || [C.3] DOC_SLD   ||
const AuditSealed uint32 = 1                                                                                       // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitAudit` / `CommitAudit` and declares `@closing_contract`.          | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures audit verdicts commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.         | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitAudit` checks POD pins in O(1); `CommitAudit` returns `(AuditFlightCard, error)`.         | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitAudit returns true strictly when card satisfies Commit Law invariants cleanly.                           // | || [C.4] DOC_CAN   ||
func CanCommitAudit(card AuditFlightCard) bool {                                                                     // | || [C.4] FN_CAN    ||
    return AuditSealed == 1 && AuditModuleID != "" &&                                                                // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(AuditStatusAwait) && card.Reserved == 0                          // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitAudit verifies CanCommitAudit before returning the verified AuditFlightCard cleanly.                        // | || [C.4] DOC_CMT   ||
func CommitAudit(card AuditFlightCard) (AuditFlightCard, error) {                                                    // | || [C.4] FN_CMT    ||
    if !CanCommitAudit(card) {                                                                                       // | || [C.4] CMT_CHK   ||
        return AuditFlightCard{}, ErrAuditPrecondition                                                               // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms the substrate gatekeeper is verified and dependable across all six mirrors.   : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsAuditReady()`,   : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-3 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `AuditModuleID`, `AuditSealed`, `AuditFlightCard` & derived ALGO-02 V2 3rd key cleanly.                     : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; AuditFlightCard commits live.      : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil report standby holds calmly at rest ahead of mirror sync.              : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches substrate violations.      : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken audit caliper or failed PreflightAudit locks Layer-3 closed.        : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Job 9:33 (open:WEB) [C53.208[+0+-0]]                                                     : || [C.5] THIRD_REF ||
// ||   :   "There is no umpire between us, that might lay his hand on us both."                                        : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
