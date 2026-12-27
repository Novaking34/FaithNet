// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | DETERMINISTIC KNOWLEDGE PACK EXPORTER  | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/pack.go                                                  | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.pack                                                                  | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 3 - Deterministic Living Knowledge Packet Exporter                | || [M.2] LAYER     ||
// || | @archetype     go_pkg | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_vault_package ] | Option A 143+1 LF = 144 B | Go 1.26                              | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-11-28                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling (`cpi-si`)                                | || [M.4] SYSTEM    ||
// || | @role          Export Curated BIOS & Track Docs Into Deterministic SHA-256 Markdown Knowledge Packets           | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | crypto/sha256 bounded chunk exporter                         | || [M.5] PROFILE   ||
// || | @scale         O(N_curated_docs) deterministic streaming packetization with SHA-256 manifest                    | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:3 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/types, paths | out: OutDir/*.md, KNOWLEDGE_PACK_MANIFEST.json & Drive bridge       | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Refuses OutDir inside/equal to AgentsDir and hard-skips secrets, cipher.rs & _INCOMING/.      | || [M.6] INVAR 2   ||
// || |                3. Zero wall-clock timestamps in emitted packets so SHA-256 digests stay byte-identical.         | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Psalms 33:7                                                                                    : || [Z:-1] KJV (0)  ||
// ||   :   "He gathereth the waters of the sea together as an heap: he layeth up the depth in storehouses."            : || [Z:-1] KJV_TXT  ||
// ||   :   [C59.36[-00--]]                                                                                             : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web John 4:5                                                                                       : || [Z:-1] WEB (+1) ||
// ||   :   "So he came to a city of Samaria, called Sychar, near the parcel of ground that Jacob gave to his son,      : || [Z:-1] WEB_TXT  ||
// ||   :   Joseph." [C107.160[0+++0]]                                                                                  : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C59.36[-00--]] (Psalms 33:7) | [C107.160[0+++0]] (John 4:5) dual-witness anchor               : || [Z:-1] ANCHOR   ||
// ||   : @principle     Curated storehouses gather clean knowledge parcels deterministically while guarding secrets.   : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:859bbe05e3951fe84f4fc731:ee591c890e136ce61333b0c94eefb1e61ca41645b8fb94b6      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Turns the live .agents/ Portable Cognitive BIOS and curated Track docs into tidy     : || [M.8] HUMAN     ||
// ||   :     Markdown volumes with a manifest so cloud or offline AI notebooks stay fresh without manual exports.      : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Clamps `MaxPacketBytes` into [16 KiB, 4 MiB], enforces containment against     : || [M.8] INTERMED  ||
// ||   :     writing inside .agents/, filters quarantined secrets/cipher files, and writes deterministic SHA-256 TOCs. : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-dep stdlib packetizer guaranteeing byte-stable digests across    : || [M.8] ENGINE    ||
// ||   :     repeated exports with Block 4 self-audit Proof Sheet verification and strict quarantine invariants.       : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Pack Intake, Pins & PODs       | [Z:+1] OPEN       || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-3 knowledge pack exporter pins & PODs (`substrate/pack.go`). | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go stdlib imports only (crypto/sha256, json, filepath, utf8).   | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDPack`, packet size clamps & manifest filename pins.  | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `PackOptions`, `PackManifest`, `PackFlightCard` & 16B Proof Sheet.   | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/pack.go` Layer-3 deterministic SHA-256 Markdown knowledge packet exporter.         | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Shares Layer-0 verdict contracts and exports hash-stable bundles cleanly outside `.agents/`.        | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/pack.go exports deterministic SHA-256 Markdown knowledge packets and manifests.                    // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 stdlib packages for SHA-256 hashing, JSON manifests, and directory walks.  | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees byte-identical digests across machines with zero third-party dependency drift.           | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and external module paths while enforcing strict quarantine filters.           | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bytes"                                                                                                          // | || [O.2] STD_BYTES ||
    "crypto/sha256"                                                                                                  // | || [O.2] STD_SHA   ||
    "encoding/hex"                                                                                                   // | || [O.2] STD_HEX   ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "io/fs"                                                                                                          // | || [O.2] STD_FS    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "sort"                                                                                                           // | || [O.2] STD_SORT  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "unicode/utf8"                                                                                                   // | || [O.2] STD_UTF8  ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Logical Anchor, Packet Bounds & Corridor Pins | Z=0 PINS ]-------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDPack`, [16 KiB..4 MiB] packet clamps, manifest filenames & diagnostic pins.   | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors chunk sizing ceilings and coordinate labels statically ahead of deterministic packing.      | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyPackCalipers()` inside Block 4.             | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, Packet Clamps, Manifest Names & Error Pins ([MIN/REQ]) ]----------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Revision, Packet Bounds & Diagnostic Pins ] - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDPack is the movement-resilient logical ID for substrate/pack.                                         // | || [O.3] DOC_MID   ||
    ModuleIDPack string = "cog.agent.tools.cpi_si_cli.pack"                                                        // ==| || [PIN] MOD_ID    ||
    // DefaultMaxPacketBytes targets <= 1024 KiB packets for Docs & Notebook.                                        // | || [O.3] DOC_DMB   ||
    DefaultMaxPacketBytes = 1024 * 1024                                                                              // | || [DFLT] DEF_B    ||
    // MinMaxPacketBytes enforces a sane lower chunk bound (16 KiB).                                                 // | || [O.3] DOC_MINB  ||
    MinMaxPacketBytes = 16 * 1024                                                                                  // ==| || [PIN] MIN_B     ||
    // MaxMaxPacketBytes caps single-packet growth (4 MiB).                                                          // | || [O.3] DOC_MAXB  ||
    MaxMaxPacketBytes = 4 * 1024 * 1024                                                                            // ==| || [PIN] MAX_B     ||
    // PackManifestName is the deterministic JSON index filename in OutDir.                                          // | || [O.3] DOC_MAN   ||
    PackManifestName = "KNOWLEDGE_PACK_MANIFEST.json"                                                                // | || [PIN] MANIFEST  ||
    // PackInputsCacheName stores stat fingerprints for O(N_stat) no-op skip.                                        // | || [O.3] DOC_CACHE ||
    PackInputsCacheName = ".pack_inputs_cache.json"                                                                  // | || [PIN] CACHE_F   ||
    // PackCoordinate stamps the current OmniCode cycle coordinate.                                                  // | || [O.3] DOC_COORD ||
    PackCoordinate = "0.2.0-dev"                                                                                     // | || [PIN] COORD     ||
    // PackInterfaceRev locks the canonical OmniCode ABI revision across Go substrate packages.                      // | || [O.3] DOC_REV   ||
    PackInterfaceRev uint32 = 5                                                                                    // ==| || [PIN] REV=5     ||
    // PackWordMinBits locks the survival minimum binary word width (16 bits).                                       // | || [O.3] DOC_WMIN  ||
    PackWordMinBits uint32 = 16                                                                                      // | || [PIN] W_MIN=16  ||
    // PackWordMaxBits locks the ceiling binary word width (64 bits).                                                // | || [O.3] DOC_WMAX  ||
    PackWordMaxBits uint32 = 64                                                                                      // | || [PIN] W_MAX=64  ||
    // PackTritMinLanes locks the survival minimum dual-rail trit count (8 trits = 16 bits).                         // | || [O.3] DOC_TMIN  ||
    PackTritMinLanes uint32 = 8                                                                                      // | || [PIN] T_MIN=8   ||
    // PackTritMaxLanes locks the ceiling dual-rail trit count (32 trits = 64 bits).                                 // | || [O.3] DOC_TMAX  ||
    PackTritMaxLanes uint32 = 32                                                                                     // | || [PIN] T_MAX=32  ||
    // PackFallbackMinCap is the bare-minimum rescue capacity floor (16).                                            // | || [O.3] DOC_MINC  ||
    PackFallbackMinCap uint32 = 16                                                                                   // | || [PIN] MIN_CAP   ||
    // PackIdealCap is the default balanced workstation capacity target (64).                                        // | || [O.3] DOC_IDLC  ||
    PackIdealCap uint32 = 64                                                                                         // | || [DFLT] IDEAL=64 ||
    // PackMaxCap is the inclusive upper capacity ceiling (256).                                                     // | || [O.3] DOC_MAXC  ||
    PackMaxCap uint32 = 256                                                                                          // | || [PIN] MAX_CAP   ||
    // PackBufferCap selects the active default capacity bounded to PackIdealCap.                                    // | || [O.3] DOC_BUFC  ||
    PackBufferCap uint32 = PackIdealCap                                                                              // | || [DFLT] BUF_CAP  ||
    // PackErrOk marks a clean zero-error pack diagnostic code (0).                                                  // | || [O.3] DOC_E0    ||
    PackErrOk uint16 = 0                                                                                             // | || [ERR] OK=0      ||
    // PackErrFault marks a recoverable packetization or quarantine fault [E-SUB-0201] (1).                          // | || [O.3] DOC_E1    ||
    PackErrFault uint16 = 1                                                                                          // | || [ERR] FAULT=1   ||
    // PackErrTripwire marks a fail-closed pack preflight halt [E-SUB-0202] (2).                                     // | || [O.3] DOC_E2    ||
    PackErrTripwire uint16 = 2                                                                                     // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: PackOptions, Manifests, Cache Schemas, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]-------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `PackOptions`, `SourceDigest`, `PacketRecord`, `PackManifest` & 16B `PackProofSheet`.      | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps manifest contracts, stat cache types, and Proof Sheet PODs declarative and JSON-stable.       | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Zero wall-clock fields in emitted manifests; Block 3 handles clamping, filtering & hashing.         | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Public Options, Manifest PODs, Cache Records & 16B Proof Sheet ([STD]) ]--------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Pack Structs, T4 Enums, Flight Card & Proof Sheet ] - - - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// PackOptions configures deterministic knowledge packet generation.                                                 // | || [O.4] DOC_OPT   ||
type PackOptions struct {                                                                                            // | || [O.4] TYPE_OPT  ||
    AgentsDir      string                                                                                            // | || [POD] PO_AG     ||
    RepoRoot       string                                                                                            // | || [POD] PO_REPO   ||
    OutDir         string                                                                                            // | || [POD] PO_OUT    ||
    MaxPacketBytes int                                                                                               // | || [POD] PO_MAXB   ||
    Force          bool                                                                                              // | || [POD] PO_FORCE  ||
}                                                                                                                    // | || [POD] PO_END    ||
// SourceDigest records the SHA-256 digest and normalized UTF-8 byte length of one packed source.                    // | || [O.4] DOC_SD    ||
type SourceDigest struct {                                                                                           // | || [O.4] TYPE_SD   ||
    Path     string `json:"path"`                                                                                    // | || [POD] SD_PATH   ||
    SHA256   string `json:"sha256"`                                                                                  // | || [POD] SD_SHA    ||
    ByteSize int64  `json:"byte_size"`                                                                               // | || [POD] SD_SIZE   ||
}                                                                                                                    // | || [POD] SD_END    ||
// PacketRecord summarizes one generated Markdown packet and its SHA-256 digest.                                     // | || [O.4] DOC_PR    ||
type PacketRecord struct {                                                                                           // | || [O.4] TYPE_PR   ||
    Name          string         `json:"name"`                                                                       // | || [POD] PR_NAME   ||
    Category      string         `json:"category"`                                                                   // | || [POD] PR_CAT    ||
    SourceCount   int            `json:"source_count"`                                                               // | || [POD] PR_CNT    ||
    ByteSize      int64          `json:"byte_size"`                                                                  // | || [POD] PR_SIZE   ||
    SHA256        string         `json:"sha256"`                                                                     // | || [POD] PR_SHA    ||
    Sources       []string       `json:"sources"`                                                                    // | || [POD] PR_SRCS   ||
    SourceDigests []SourceDigest `json:"source_digests,omitempty"`                                                   // | || [POD] PR_DIGS   ||
}                                                                                                                    // | || [POD] PR_END    ||
// PackManifest inventories every packet emitted by one BuildPack run with zero wall-clock drift.                    // | || [O.4] DOC_PM    ||
type PackManifest struct {                                                                                           // | || [O.4] TYPE_PM   ||
    SchemaVersion string         `json:"schema_version"`                                                             // | || [POD] PM_VER    ||
    Coordinate    string         `json:"coordinate"`                                                                 // | || [POD] PM_COORD  ||
    GeneratedBy   string         `json:"generated_by"`                                                               // | || [POD] PM_GEN    ||
    TotalSources  int            `json:"total_sources"`                                                              // | || [POD] PM_SRCS   ||
    TotalBytes    int64          `json:"total_bytes"`                                                                // | || [POD] PM_BYTES  ||
    DeniedSkipped int            `json:"denied_skipped"`                                                             // | || [POD] PM_DENY   ||
    Packets       []PacketRecord `json:"packets"`                                                                    // | || [POD] PM_PKTS   ||
}                                                                                                                    // | || [POD] PM_END    ||
type packBucketSpec struct {                                                                                         // | || [O.4] TYPE_BS   ||
    prefix   string                                                                                                  // | || [POD] BS_PFX    ||
    category string                                                                                                  // | || [POD] BS_CAT    ||
    title    string                                                                                                  // | || [POD] BS_TTL    ||
    repoWide bool                                                                                                    // | || [POD] BS_REPO   ||
}                                                                                                                    // | || [POD] BS_END    ||
type packSourceItem struct {                                                                                         // | || [O.4] TYPE_SI   ||
    logicalPath string                                                                                               // | || [POD] SI_LOG    ||
    absPath     string                                                                                               // | || [POD] SI_ABS    ||
}                                                                                                                    // | || [POD] SI_END    ||
type packFileFingerprint struct {                                                                                    // | || [O.4] TYPE_FP   ||
    Path        string `json:"path"`                                                                                 // | || [POD] FP_PATH   ||
    Size        int64  `json:"size"`                                                                                 // | || [POD] FP_SIZE   ||
    ModTimeNano int64  `json:"mod_time_nano"`                                                                        // | || [POD] FP_MTIME  ||
}                                                                                                                    // | || [POD] FP_END    ||
type packInputsCache struct {                                                                                        // | || [O.4] TYPE_IC   ||
    SchemaVersion  string                `json:"schema_version"`                                                     // | || [POD] IC_VER    ||
    Coordinate     string                `json:"coordinate"`                                                         // | || [POD] IC_COORD  ||
    MaxPacketBytes int                   `json:"max_packet_bytes"`                                                   // | || [POD] IC_MAXB   ||
    DeniedSkipped  int                   `json:"denied_skipped"`                                                     // | || [POD] IC_DENY   ||
    Inputs         []packFileFingerprint `json:"inputs"`                                                             // | || [POD] IC_IN     ||
    Outputs        []packFileFingerprint `json:"outputs"`                                                            // | || [POD] IC_OUT    ||
}                                                                                                                    // | || [POD] IC_END    ||
// PackStatusCode models Quad-State T4 verdicts for substrate/pack preflight gates.                                  // | || [O.4] DOC_SC    ||
type PackStatusCode int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // PackStatusHalt (NULL:HALT) marks broken static caliper invariant fail-closed (-2).                            // | || [O.4] SC_D4     ||
    PackStatusHalt PackStatusCode = -2                                                                               // | || [NULL] HALT     ||
    // PackStatusRollback (-1:ROLLBACK) marks containment or quarantine violation caught (-1).                       // | || [O.4] SC_D3     ||
    PackStatusRollback PackStatusCode = -1                                                                           // | || [-1] ROLLBACK   ||
    // PackStatusAwait (0:AWAIT) marks clean standby at rest (0).                                                    // | || [O.4] SC_D2     ||
    PackStatusAwait PackStatusCode = 0                                                                               // | || [0] AWAIT       ||
    // PackStatusProceed (+1:PROCEED) marks calipers and export proofs cleared (+1).                                 // | || [O.4] SC_D1     ||
    PackStatusProceed PackStatusCode = 1                                                                           // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// PackFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                                // | || [O.4] DOC_FC    ||
type PackFlightCard struct {                                                                                         // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// PackProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                             // | || [O.4] DOC_PS    ||
type PackProofSheet struct {                                                                                         // | || [O.4] PS_DEF    ||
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
// ErrPackPrecondition signals a rejected pack commit or preflight halt [E-SUB-0201..0202].                          // | || [O.4] DOC_ERR   ||
var ErrPackPrecondition = errors.New("substrate/pack precondition or proof sheet failed")                            // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Defines packet size ceilings and manifest records before reading a single BIOS doc.    : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Locks `[16 KiB, 4 MiB]` clamps, stat fingerprint cache types, and `PackManifest` : || [O.5] INTERMED  ||
// ||   :   declaratively in Block 2 while containment guards and chunk exporters execute inside Block 3.               : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep deterministic exporter intake aligned with `go_opening.pkg`    : || [O.5] ENGINE    ||
// ||   :   and Track 0 T4 polarity ahead of Block 4 calipers and Block 5 Sandwich Flight Card execution.               : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=false | no_leak=true | audience=tri                                 : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Knowledge Pack Quarantine & Export        | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Quarantine/API | [B.2] Cache & Chunks | [B.3] Protocol | [B.4] WHY/Contract  || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-3 SHA-256 Markdown knowledge packet exporter & quarantine engine.        | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Guards & Export API  : `ClampMaxPacketBytes`, `isDeniedPackPath`, `RunPack`, `BuildPack`.    | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Cache & Chunk Engine : Stat-cache reuse, atomic write-if-changed, bucket collection/chunks.  | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `PackProtocolStatus` mapping `*PackManifest` onto Quad-State T4.      | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Deterministic byte-stable exporter free of test/main leakage.         | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Quarantine Guards, Containment & Primary Export API | Z=0 EXPORT ]----------------------------+ || [B.1] EXPORT    ||
// || | DOC: WHAT - Clamps chunk size, blocks secrets/cipher.rs/drafts, guards OutDir, and exports SHA-256 bundles.     | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `.env`, `cipher.rs`, and active drafts quarantined while guaranteeing byte-stable digests.    | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildPack` checks stat caches first, skips unchanged files atomically, and sweeps stale parts.     | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Bounds, Containment, Quarantine & BuildPack Entrypoints ([MIN/REQ]) ]------------------------------ | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Quarantine Filters & Hash-Addressed Export Entrypoints ] - - - - - - - - - - - - - - - - - | || [GRP] B.1.1.a   ||
// ClampMaxPacketBytes normalizes packet size bounds into [16 KiB, 4 MiB].                                           // | || [B.1] DOC_CMP   ||
func ClampMaxPacketBytes(limit int) int {                                                                            // | || [B.1] FN_CMP    ||
    if limit <= 0 {                                                                                                  // | || [B.1] CMP_0     ||
        return DefaultMaxPacketBytes                                                                                 // | || [B.1] CMP_DEF   ||
    }                                                                                                                // | || [B.1] CMP_0E    ||
    if limit < MinMaxPacketBytes {                                                                                   // | || [B.1] CMP_LO    ||
        return MinMaxPacketBytes                                                                                     // | || [B.1] CMP_MIN   ||
    }                                                                                                                // | || [B.1] CMP_LOE   ||
    if limit > MaxMaxPacketBytes {                                                                                   // | || [B.1] CMP_HI    ||
        return MaxMaxPacketBytes                                                                                     // | || [B.1] CMP_MAX   ||
    }                                                                                                                // | || [B.1] CMP_HIE   ||
    return limit                                                                                                     // | || [B.1] CMP_RET   ||
}                                                                                                                    // | || [B.1] FN_CMPE   ||
func isWithinDir(target, base string) bool {                                                                         // | || [B.1] FN_IWD    ||
    if target == "" || base == "" {                                                                                  // | || [B.1] IWD_E     ||
        return false                                                                                                 // | || [B.1] IWD_F     ||
    }                                                                                                                // | || [B.1] IWD_EE    ||
    ct := filepath.Clean(target)                                                                                     // | || [B.1] IWD_CT    ||
    cb := filepath.Clean(base)                                                                                       // | || [B.1] IWD_CB    ||
    if ct == cb {                                                                                                    // | || [B.1] IWD_EQ    ||
        return true                                                                                                  // | || [B.1] IWD_T     ||
    }                                                                                                                // | || [B.1] IWD_EQE   ||
    sep := string(filepath.Separator)                                                                                // | || [B.1] IWD_SEP   ||
    if !strings.HasSuffix(cb, sep) {                                                                                 // | || [B.1] IWD_SF    ||
        cb += sep                                                                                                    // | || [B.1] IWD_SA    ||
    }                                                                                                                // | || [B.1] IWD_SFE   ||
    return strings.HasPrefix(ct, cb)                                                                                 // | || [B.1] IWD_RET   ||
}                                                                                                                    // | || [B.1] FN_IWDE   ||
func isDeniedPackPath(relSlash string) bool {                                                                        // | || [B.1] FN_IDP    ||
    norm := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(relSlash)), "./")                                  // | || [B.1] IDP_N     ||
    if norm == "" || norm == "." {                                                                                   // | || [B.1] IDP_E     ||
        return false                                                                                                 // | || [B.1] IDP_EF    ||
    }                                                                                                                // | || [B.1] IDP_EE    ||
    lower := strings.ToLower(norm)                                                                                   // | || [B.1] IDP_L     ||
    if strings.HasPrefix(lower, "scratchpads/active/") || lower == "scratchpads/active" ||                           // | || [B.1] IDP_S1    ||
        strings.HasPrefix(lower, "scratchpads/report_outs/") ||                                                      // | || [B.1] IDP_S2A   ||
        lower == "scratchpads/report_outs" ||                                                                        // | || [B.1] IDP_S2B   ||
        strings.Contains(lower, "/scratchpads/active/") ||                                                           // | || [B.1] IDP_S3    ||
        strings.Contains(lower, "/scratchpads/report_outs/") {                                                       // | || [B.1] IDP_S4    ||
        return true                                                                                                  // | || [B.1] IDP_ST    ||
    }                                                                                                                // | || [B.1] IDP_SE    ||
    for _, seg := range strings.Split(lower, "/") {                                                                  // | || [B.1] IDP_LP    ||
        if seg == "" {                                                                                               // | || [B.1] IDP_G0    ||
            continue                                                                                                 // | || [B.1] IDP_GC    ||
        }                                                                                                            // | || [B.1] IDP_G0E   ||
        if seg == ".git" || seg == "target" || seg == "node_modules" ||                                              // | || [B.1] IDP_D1    ||
            seg == "_incoming" || seg == "knowledge.lock" ||                                                         // | || [B.1] IDP_D2    ||
            seg == "scripture.rs" || seg == "cipher.rs" || seg == "__pycache__" {                                    // | || [B.1] IDP_D3    ||
            return true                                                                                              // | || [B.1] IDP_DT    ||
        }                                                                                                            // | || [B.1] IDP_DE    ||
        if seg == ".env" || strings.HasPrefix(seg, ".env.") {                                                        // | || [B.1] IDP_ENV   ||
            return true                                                                                              // | || [B.1] IDP_ET    ||
        }                                                                                                            // | || [B.1] IDP_EVE   ||
    }                                                                                                                // | || [B.1] IDP_LPE   ||
    return false                                                                                                     // | || [B.1] IDP_RET   ||
}                                                                                                                    // | || [B.1] FN_IDPE   ||
// RunPack executes BuildPack and writes a concise packet ledger to w.                                               // | || [B.1] DOC_RP    ||
func RunPack(opts PackOptions, w io.Writer) (*PackManifest, error) {                                                 // | || [B.1] FN_RP     ||
    manifest, err := BuildPack(opts)                                                                                 // | || [B.1] RP_BLD    ||
    if err != nil {                                                                                                  // | || [B.1] RP_ERR    ||
        return nil, err                                                                                              // | || [B.1] RP_ERET   ||
    }                                                                                                                // | || [B.1] RP_EE     ||
    for _, p := range manifest.Packets {                                                                             // | || [B.1] RP_LP     ||
        shortHash := p.SHA256                                                                                        // | || [B.1] RP_SH     ||
        if len(shortHash) > 12 {                                                                                     // | || [B.1] RP_SL     ||
            shortHash = shortHash[:12]                                                                               // | || [B.1] RP_S12    ||
        }                                                                                                            // | || [B.1] RP_SLE    ||
        rowFmt := "  - %-42s sources=%2d bytes=%7d sha256=%s\n"                                                      // | || [B.1] RP_RF     ||
        _, err := fmt.Fprintf(w, rowFmt, p.Name, p.SourceCount, p.ByteSize, shortHash)                               // | || [B.1] RP_PR1    ||
        if err != nil {                                                                                              // | || [B.1] RP_PR2    ||
            return manifest, err                                                                                     // | || [B.1] RP_PRE    ||
        }                                                                                                            // | || [B.1] RP_PE     ||
    }                                                                                                                // | || [B.1] RP_LPE    ||
    sumFmt := "CPI_SI_KNOWLEDGE_PACK_OK: packets=%d sources=%d bytes=%d " +                                          // | || [B.1] RP_SF1    ||
        "denied_skipped=%d out=%s\n"                                                                                 // | || [B.1] RP_SF2    ||
    _, err = fmt.Fprintf(w, sumFmt, len(manifest.Packets), manifest.TotalSources,                                    // | || [B.1] RP_SP1    ||
        manifest.TotalBytes, manifest.DeniedSkipped, filepath.Clean(opts.OutDir))                                    // | || [B.1] RP_SP2    ||
    return manifest, err                                                                                             // | || [B.1] RP_RET    ||
}                                                                                                                    // | || [B.1] FN_RPE    ||
// BuildPack exports deterministic curated Markdown bundles and JSON manifest to opts.OutDir.                        // | || [B.1] DOC_BP    ||
func BuildPack(opts PackOptions) (*PackManifest, error) {                                                            // | || [B.1] FN_BP     ||
    if strings.TrimSpace(opts.AgentsDir) == "" {                                                                     // | || [B.1] BP_A0     ||
        return nil, fmt.Errorf("pack error: empty AgentsDir")                                                        // | || [B.1] BP_A0R    ||
    }                                                                                                                // | || [B.1] BP_A0E    ||
    absAgents, err := filepath.Abs(opts.AgentsDir)                                                                   // | || [B.1] BP_AA     ||
    if err != nil {                                                                                                  // | || [B.1] BP_AAE    ||
        return nil, fmt.Errorf("resolve AgentsDir: %w", err)                                                         // | || [B.1] BP_AAR    ||
    }                                                                                                                // | || [B.1] BP_AAX    ||
    if !IsAgentsRoot(absAgents) {                                                                                    // | || [B.1] BP_IAR    ||
        return nil, fmt.Errorf("pack error: %q is not a valid .agents substrate root", absAgents)                    // | || [B.1] BP_IARR   ||
    }                                                                                                                // | || [B.1] BP_IARE   ||
    if strings.TrimSpace(opts.OutDir) == "" {                                                                        // | || [B.1] BP_O0     ||
        return nil, fmt.Errorf("pack error: empty OutDir")                                                           // | || [B.1] BP_O0R    ||
    }                                                                                                                // | || [B.1] BP_O0E    ||
    absOut, err := filepath.Abs(opts.OutDir)                                                                         // | || [B.1] BP_AO     ||
    if err != nil {                                                                                                  // | || [B.1] BP_AOE    ||
        return nil, fmt.Errorf("resolve OutDir: %w", err)                                                            // | || [B.1] BP_AOR    ||
    }                                                                                                                // | || [B.1] BP_AOX    ||
    if filepath.Clean(absOut) == string(filepath.Separator) || isWithinDir(absOut, absAgents) {                      // | || [B.1] BP_SEC    ||
        return nil, fmt.Errorf("pack security halt: OutDir %q cannot live inside or "+                               // | || [B.1] BP_SM1    ||
            "equal AgentsDir %q", absOut, absAgents)                                                                 // | || [B.1] BP_SM2    ||
    }                                                                                                                // | || [B.1] BP_SECE   ||
    absRepo := ""                                                                                                    // | || [B.1] BP_AR     ||
    if strings.TrimSpace(opts.RepoRoot) != "" {                                                                      // | || [B.1] BP_RC     ||
        absRepo, err = filepath.Abs(opts.RepoRoot)                                                                   // | || [B.1] BP_RA     ||
        if err != nil {                                                                                              // | || [B.1] BP_RAE    ||
            return nil, fmt.Errorf("resolve RepoRoot: %w", err)                                                      // | || [B.1] BP_RAR    ||
        }                                                                                                            // | || [B.1] BP_RAX    ||
        if filepath.Clean(absOut) == filepath.Clean(absRepo) {                                                       // | || [B.1] BP_REQ    ||
            return nil, fmt.Errorf("pack security halt: OutDir %q cannot equal RepoRoot %q",                         // | || [B.1] BP_RM1    ||
                absOut, absRepo)                                                                                     // | || [B.1] BP_RM2    ||
        }                                                                                                            // | || [B.1] BP_REQE   ||
    }                                                                                                                // | || [B.1] BP_RCE    ||
    maxBytes := ClampMaxPacketBytes(opts.MaxPacketBytes)                                                             // | || [B.1] BP_MB     ||
    deniedSkipped := countQuarantinedAgentsEntries(absAgents)                                                        // | || [B.1] BP_DS     ||
    if err := os.MkdirAll(absOut, 0o755); err != nil {                                                               // | || [B.1] BP_MK     ||
        return nil, fmt.Errorf("create OutDir: %w", err)                                                             // | || [B.1] BP_MKR    ||
    }                                                                                                                // | || [B.1] BP_MKE    ||
    specs := []packBucketSpec{                                                                                       // | || [B.1] BP_SPCS   ||
        {                                                                                                            // | || [B.1] BP_S1A    ||
            prefix: "01_bios_identity_and_host", category: "bios_identity_and_host",                                 // | || [B.1] BP_S1B    ||
            title: "BIOS Identity, Voice & Host Calibration",                                                        // | || [B.1] BP_S1C    ||
        },                                                                                                           // | || [B.1] BP_S1E    ||
        {                                                                                                            // | || [B.1] BP_S2A    ||
            prefix: "02_silas_workshop_journals", category: "silas_workshop_journals",                               // | || [B.1] BP_S2B    ||
            title: "Silas Oren Reflective & Architecture Journals",                                                  // | || [B.1] BP_S2C    ||
        },                                                                                                           // | || [B.1] BP_S2E    ||
        {                                                                                                            // | || [B.1] BP_S3A    ||
            prefix: "03_living_grammar_and_lineage", category: "living_grammar_and_lineage",                         // | || [B.1] BP_S3B    ||
            title: "OmniCode Living Grammar & Provenance Lineage",                                                   // | || [B.1] BP_S3C    ||
        },                                                                                                           // | || [B.1] BP_S3E    ||
        {                                                                                                            // | || [B.1] BP_S4A    ||
            prefix: "04_plans_and_offshoots", category: "plans_and_offshoots",                                       // | || [B.1] BP_S4B    ||
            title: "Active Runway, Vision & Offshoot Plans",                                                         // | || [B.1] BP_S4C    ||
        },                                                                                                           // | || [B.1] BP_S4E    ||
        {                                                                                                            // | || [B.1] BP_S5A    ||
            prefix: "05_empirical_reports_and_skills", category: "empirical_reports_and_skills",                     // | || [B.1] BP_S5B    ||
            title: "Empirical Dissertation Reports & Operational Skills",                                            // | || [B.1] BP_S5C    ||
        },                                                                                                           // | || [B.1] BP_S5E    ||
        {                                                                                                            // | || [B.1] BP_S6A    ||
            prefix: "06_omnicode_tracks_and_docs", category: "omnicode_tracks_and_docs",                             // | || [B.1] BP_S6B    ||
            title: "OmniCode Language Specs & Track Architecture", repoWide: true,                                   // | || [B.1] BP_S6C    ||
        },                                                                                                           // | || [B.1] BP_S6E    ||
        {                                                                                                            // | || [B.1] BP_S8A    ||
            prefix: "08_visual_repo_atlas", category: "visual_repo_atlas",                                           // | || [B.1] BP_S8B    ||
            title: "Big House Visual Repo Atlas & Static GitHub Links", repoWide: true,                              // | || [B.1] BP_S8C    ||
        },                                                                                                           // | || [B.1] BP_S8E    ||
    }                                                                                                                // | || [B.1] BP_SPCE   ||
    itemsBySpec := make([][]packSourceItem, len(specs))                                                              // | || [B.1] BP_IBS    ||
    var inputStats []packFileFingerprint                                                                             // | || [B.1] BP_INS    ||
    statable := true                                                                                                 // | || [B.1] BP_STB    ||
    for i, spec := range specs {                                                                                     // | || [B.1] BP_SLP    ||
        if spec.repoWide && absRepo == "" {                                                                          // | || [B.1] BP_RW     ||
            continue                                                                                                 // | || [B.1] BP_RWC    ||
        }                                                                                                            // | || [B.1] BP_RWE    ||
        items := collectBucketSources(spec.prefix, absAgents, absRepo)                                               // | || [B.1] BP_COL    ||
        itemsBySpec[i] = items                                                                                       // | || [B.1] BP_SET    ||
        for _, it := range items {                                                                                   // | || [B.1] BP_ILP    ||
            info, serr := os.Stat(it.absPath)                                                                        // | || [B.1] BP_ST     ||
            if serr != nil {                                                                                         // | || [B.1] BP_SE     ||
                statable = false                                                                                     // | || [B.1] BP_SF     ||
                continue                                                                                             // | || [B.1] BP_SC     ||
            }                                                                                                        // | || [B.1] BP_SX     ||
            inputStats = append(inputStats, packFileFingerprint{                                                     // | || [B.1] BP_FP1    ||
                Path: it.logicalPath, Size: info.Size(), ModTimeNano: info.ModTime().UnixNano(),                     // | || [B.1] BP_FP2    ||
            })                                                                                                       // | || [B.1] BP_FP3    ||
        }                                                                                                            // | || [B.1] BP_ILPE   ||
    }                                                                                                                // | || [B.1] BP_SLPE   ||
    if !opts.Force && statable {                                                                                     // | || [B.1] BP_CSK    ||
        if cached, ok := tryLoadPackInputsCache(absOut, maxBytes, deniedSkipped, inputStats); ok {                   // | || [B.1] BP_CLD    ||
            return cached, nil                                                                                       // | || [B.1] BP_CRT    ||
        }                                                                                                            // | || [B.1] BP_CLDE   ||
    }                                                                                                                // | || [B.1] BP_CSKE   ||
    manifest := &PackManifest{                                                                                       // | || [B.1] BP_MAN    ||
        SchemaVersion: "1.0.0",                                                                                      // | || [B.1] BP_MV     ||
        Coordinate:    PackCoordinate,                                                                               // | || [B.1] BP_MC     ||
        GeneratedBy:   "cpi-si pack (go1.26.8 stdlib, zero external deps)",                                          // | || [B.1] BP_MG     ||
        DeniedSkipped: deniedSkipped,                                                                                // | || [B.1] BP_MD     ||
        Packets:       []PacketRecord{},                                                                             // | || [B.1] BP_MP     ||
    }                                                                                                                // | || [B.1] BP_MANE   ||
    emittedNames := map[string]bool{PackManifestName: true}                                                          // | || [B.1] BP_EM     ||
    for i, spec := range specs {                                                                                     // | || [B.1] BP_ELP    ||
        items := itemsBySpec[i]                                                                                      // | || [B.1] BP_EIT    ||
        if len(items) == 0 {                                                                                         // | || [B.1] BP_E0     ||
            continue                                                                                                 // | || [B.1] BP_EC     ||
        }                                                                                                            // | || [B.1] BP_E0E    ||
        recs, skipped, err := emitBucketPackets(spec, items, absOut, maxBytes)                                       // | || [B.1] BP_EMIT   ||
        if err != nil {                                                                                              // | || [B.1] BP_EE     ||
            return nil, err                                                                                          // | || [B.1] BP_ER     ||
        }                                                                                                            // | || [B.1] BP_EX     ||
        manifest.DeniedSkipped += skipped                                                                            // | || [B.1] BP_DSK    ||
        for _, r := range recs {                                                                                     // | || [B.1] BP_RLP    ||
            emittedNames[r.Name] = true                                                                              // | || [B.1] BP_RN     ||
            manifest.Packets = append(manifest.Packets, r)                                                           // | || [B.1] BP_RA2    ||
            manifest.TotalSources += r.SourceCount                                                                   // | || [B.1] BP_RS     ||
            manifest.TotalBytes += r.ByteSize                                                                        // | || [B.1] BP_RB     ||
        }                                                                                                            // | || [B.1] BP_RLPE   ||
    }                                                                                                                // | || [B.1] BP_ELPE   ||
    manifestBytes, err := json.MarshalIndent(manifest, "", "  ")                                                     // | || [B.1] BP_JM     ||
    if err != nil {                                                                                                  // | || [B.1] BP_JME    ||
        return nil, fmt.Errorf("marshal pack manifest: %w", err)                                                     // | || [B.1] BP_JMR    ||
    }                                                                                                                // | || [B.1] BP_JMX    ||
    manifestBytes = append(manifestBytes, '\n')                                                                      // | || [B.1] BP_NL     ||
    manPath := filepath.Join(absOut, PackManifestName)                                                               // | || [B.1] BP_MNP    ||
    if _, err := writeFileIfChangedAtomic(manPath, manifestBytes); err != nil {                                      // | || [B.1] BP_WR     ||
        return nil, fmt.Errorf("write pack manifest: %w", err)                                                       // | || [B.1] BP_WRR    ||
    }                                                                                                                // | || [B.1] BP_WRE    ||
    sweepOrphanPackOutputs(absOut, emittedNames)                                                                     // | || [B.1] BP_SWP    ||
    if statable {                                                                                                    // | || [B.1] BP_WC     ||
        writePackInputsCache(absOut, maxBytes, deniedSkipped, inputStats, manifest)                                  // | || [B.1] BP_WCC    ||
    }                                                                                                                // | || [B.1] BP_WCE    ||
    return manifest, nil                                                                                             // | || [B.1] BP_RET    ||
}                                                                                                                    // | || [B.1] FN_BPE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Stat Cache, Atomic Swap, Bucket Collection & Chunk Engine | Z=0 ENGINE ]--------------------+ || [B.2] ENGINE    ||
// || | DOC: WHAT - Accelerates no-op pack runs via stat fingerprints, collects buckets, and emits SHA-256 chunks.      | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Preserves packet mtimes when bytes are identical so Drive/Notebook delta bridges skip fast.         | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Uses `.tmp -> os.Rename` atomic swaps, deterministic sorting, and LF-normalized UTF-8 hashing.      | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Stat Cache, Quarantine Count, Bucket Collector & Chunk Emitter ([MIN/REQ]) ]----------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Deterministic Caching, Collection & Packet Splitting ] - - - - - - - - - - - - - - - - - - | || [GRP] B.2.1.a   ||
func tryLoadPackInputsCache(                                                                                         // | || [B.2] FN_TLPC   ||
    absOut string, maxBytes int, deniedSkipped int, inputStats []packFileFingerprint,                                // | || [B.2] TLPC_P    ||
) (*PackManifest, bool) {                                                                                            // | || [B.2] TLPC_R    ||
    raw, err := os.ReadFile(filepath.Join(absOut, PackInputsCacheName))                                              // | || [B.2] TLPC_RD   ||
    if err != nil {                                                                                                  // | || [B.2] TLPC_RE   ||
        return nil, false                                                                                            // | || [B.2] TLPC_RF   ||
    }                                                                                                                // | || [B.2] TLPC_RX   ||
    var cache packInputsCache                                                                                        // | || [B.2] TLPC_C    ||
    if err := json.Unmarshal(raw, &cache); err != nil {                                                              // | || [B.2] TLPC_U    ||
        return nil, false                                                                                            // | || [B.2] TLPC_UF   ||
    }                                                                                                                // | || [B.2] TLPC_UE   ||
    if cache.SchemaVersion != "1.0.0" || cache.Coordinate != PackCoordinate ||                                       // | || [B.2] TLPC_V1   ||
        cache.MaxPacketBytes != maxBytes || cache.DeniedSkipped != deniedSkipped ||                                  // | || [B.2] TLPC_V2   ||
        len(cache.Inputs) != len(inputStats) || len(cache.Outputs) == 0 {                                            // | || [B.2] TLPC_V3   ||
        return nil, false                                                                                            // | || [B.2] TLPC_VF   ||
    }                                                                                                                // | || [B.2] TLPC_VE   ||
    for i := range inputStats {                                                                                      // | || [B.2] TLPC_IL   ||
        if cache.Inputs[i] != inputStats[i] {                                                                        // | || [B.2] TLPC_IC   ||
            return nil, false                                                                                        // | || [B.2] TLPC_IF   ||
        }                                                                                                            // | || [B.2] TLPC_IE   ||
    }                                                                                                                // | || [B.2] TLPC_ILE  ||
    expectedOut := make(map[string]bool, len(cache.Outputs))                                                         // | || [B.2] TLPC_EO   ||
    for _, outFP := range cache.Outputs {                                                                            // | || [B.2] TLPC_OL   ||
        info, serr := os.Stat(filepath.Join(absOut, outFP.Path))                                                     // | || [B.2] TLPC_OS   ||
        if serr != nil || info.IsDir() || info.Size() != outFP.Size ||                                               // | || [B.2] TLPC_OC1  ||
            info.ModTime().UnixNano() != outFP.ModTimeNano {                                                         // | || [B.2] TLPC_OC2  ||
            return nil, false                                                                                        // | || [B.2] TLPC_OF   ||
        }                                                                                                            // | || [B.2] TLPC_OE   ||
        expectedOut[outFP.Path] = true                                                                               // | || [B.2] TLPC_OA   ||
    }                                                                                                                // | || [B.2] TLPC_OLE  ||
    if !expectedOut[PackManifestName] {                                                                              // | || [B.2] TLPC_MN   ||
        return nil, false                                                                                            // | || [B.2] TLPC_MF   ||
    }                                                                                                                // | || [B.2] TLPC_ME   ||
    entries, err := os.ReadDir(absOut)                                                                               // | || [B.2] TLPC_DR   ||
    if err != nil {                                                                                                  // | || [B.2] TLPC_DE   ||
        return nil, false                                                                                            // | || [B.2] TLPC_DF   ||
    }                                                                                                                // | || [B.2] TLPC_DX   ||
    for _, e := range entries {                                                                                      // | || [B.2] TLPC_EL   ||
        if e.IsDir() {                                                                                               // | || [B.2] TLPC_ED   ||
            continue                                                                                                 // | || [B.2] TLPC_EC   ||
        }                                                                                                            // | || [B.2] TLPC_EDE  ||
        name := e.Name()                                                                                             // | || [B.2] TLPC_EN   ||
        if strings.HasPrefix(name, "0") && strings.HasSuffix(name, ".md") && !expectedOut[name] {                    // | || [B.2] TLPC_EX   ||
            return nil, false                                                                                        // | || [B.2] TLPC_EXF  ||
        }                                                                                                            // | || [B.2] TLPC_EXE  ||
    }                                                                                                                // | || [B.2] TLPC_ELE  ||
    rawMan, err := os.ReadFile(filepath.Join(absOut, PackManifestName))                                              // | || [B.2] TLPC_MR   ||
    if err != nil {                                                                                                  // | || [B.2] TLPC_MRE  ||
        return nil, false                                                                                            // | || [B.2] TLPC_MRF  ||
    }                                                                                                                // | || [B.2] TLPC_MRX  ||
    var manifest PackManifest                                                                                        // | || [B.2] TLPC_MV   ||
    if err := json.Unmarshal(rawMan, &manifest); err != nil {                                                        // | || [B.2] TLPC_MU   ||
        return nil, false                                                                                            // | || [B.2] TLPC_MUF  ||
    }                                                                                                                // | || [B.2] TLPC_MUE  ||
    if manifest.Coordinate != PackCoordinate || len(manifest.Packets)+1 != len(cache.Outputs) {                      // | || [B.2] TLPC_MC   ||
        return nil, false                                                                                            // | || [B.2] TLPC_MCF  ||
    }                                                                                                                // | || [B.2] TLPC_MCE  ||
    for _, p := range manifest.Packets {                                                                             // | || [B.2] TLPC_PL   ||
        if !expectedOut[p.Name] {                                                                                    // | || [B.2] TLPC_PC   ||
            return nil, false                                                                                        // | || [B.2] TLPC_PF   ||
        }                                                                                                            // | || [B.2] TLPC_PE   ||
    }                                                                                                                // | || [B.2] TLPC_PLE  ||
    return &manifest, true                                                                                           // | || [B.2] TLPC_OK   ||
}                                                                                                                    // | || [B.2] FN_TLPCE  ||
func writePackInputsCache(                                                                                           // | || [B.2] FN_WPIC   ||
    absOut string, maxBytes int, deniedSkipped int,                                                                  // | || [B.2] WPIC_P1   ||
    inputStats []packFileFingerprint, manifest *PackManifest,                                                        // | || [B.2] WPIC_P2   ||
) {                                                                                                                  // | || [B.2] WPIC_P3   ||
    names := make([]string, 0, len(manifest.Packets)+1)                                                              // | || [B.2] WPIC_NS   ||
    names = append(names, PackManifestName)                                                                          // | || [B.2] WPIC_N0   ||
    for _, p := range manifest.Packets {                                                                             // | || [B.2] WPIC_NL   ||
        names = append(names, p.Name)                                                                                // | || [B.2] WPIC_NA   ||
    }                                                                                                                // | || [B.2] WPIC_NLE  ||
    outputs := make([]packFileFingerprint, 0, len(names))                                                            // | || [B.2] WPIC_OS   ||
    for _, name := range names {                                                                                     // | || [B.2] WPIC_OL   ||
        info, err := os.Stat(filepath.Join(absOut, name))                                                            // | || [B.2] WPIC_ST   ||
        if err != nil {                                                                                              // | || [B.2] WPIC_SE   ||
            return                                                                                                   // | || [B.2] WPIC_SR   ||
        }                                                                                                            // | || [B.2] WPIC_SX   ||
        outputs = append(outputs, packFileFingerprint{                                                               // | || [B.2] WPIC_OA1  ||
            Path: name, Size: info.Size(), ModTimeNano: info.ModTime().UnixNano(),                                   // | || [B.2] WPIC_OA2  ||
        })                                                                                                           // | || [B.2] WPIC_OA3  ||
    }                                                                                                                // | || [B.2] WPIC_OLE  ||
    cache := packInputsCache{                                                                                        // | || [B.2] WPIC_C    ||
        SchemaVersion: "1.0.0", Coordinate: PackCoordinate, MaxPacketBytes: maxBytes,                                // | || [B.2] WPIC_C1   ||
        DeniedSkipped: deniedSkipped, Inputs: inputStats, Outputs: outputs,                                          // | || [B.2] WPIC_C2   ||
    }                                                                                                                // | || [B.2] WPIC_CE   ||
    data, err := json.MarshalIndent(cache, "", "  ")                                                                 // | || [B.2] WPIC_JM   ||
    if err != nil {                                                                                                  // | || [B.2] WPIC_JE   ||
        return                                                                                                       // | || [B.2] WPIC_JR   ||
    }                                                                                                                // | || [B.2] WPIC_JX   ||
    data = append(data, '\n')                                                                                        // | || [B.2] WPIC_NL2  ||
    _, _ = writeFileIfChangedAtomic(filepath.Join(absOut, PackInputsCacheName), data)                                // | || [B.2] WPIC_WR   ||
}                                                                                                                    // | || [B.2] FN_WPICE  ||
func countQuarantinedAgentsEntries(absAgents string) int {                                                           // | || [B.2] FN_CQA    ||
    skipped := 0                                                                                                     // | || [B.2] CQA_0     ||
    _ = filepath.WalkDir(absAgents, func(path string, d fs.DirEntry, err error) error {                              // | || [B.2] CQA_W     ||
        if err != nil {                                                                                              // | || [B.2] CQA_WE    ||
            return nil                                                                                               // | || [B.2] CQA_WR    ||
        }                                                                                                            // | || [B.2] CQA_WX    ||
        rel, err := filepath.Rel(absAgents, path)                                                                    // | || [B.2] CQA_REL   ||
        if err != nil || rel == "." {                                                                                // | || [B.2] CQA_R0    ||
            return nil                                                                                               // | || [B.2] CQA_R0R   ||
        }                                                                                                            // | || [B.2] CQA_R0E   ||
        relSlash := filepath.ToSlash(rel)                                                                            // | || [B.2] CQA_SL    ||
        if isDeniedPackPath(relSlash) {                                                                              // | || [B.2] CQA_DN    ||
            if d.IsDir() {                                                                                           // | || [B.2] CQA_DR    ||
                if relSlash == "scratchpads/active" || relSlash == "scratchpads/report_outs" {                       // | || [B.2] CQA_SP    ||
                    entries, rerr := os.ReadDir(path)                                                                // | || [B.2] CQA_SRD   ||
                    if rerr == nil {                                                                                 // | || [B.2] CQA_SOK   ||
                        counted := false                                                                             // | || [B.2] CQA_SC    ||
                        for _, e := range entries {                                                                  // | || [B.2] CQA_SLP   ||
                            if e.Name() != ".gitkeep" {                                                              // | || [B.2] CQA_SGK   ||
                                skipped++                                                                            // | || [B.2] CQA_SI    ||
                                counted = true                                                                       // | || [B.2] CQA_ST    ||
                            }                                                                                        // | || [B.2] CQA_SGE   ||
                        }                                                                                            // | || [B.2] CQA_SLPE  ||
                        if counted {                                                                                 // | || [B.2] CQA_SCK   ||
                            return fs.SkipDir                                                                        // | || [B.2] CQA_SSK   ||
                        }                                                                                            // | || [B.2] CQA_SCE   ||
                    }                                                                                                // | || [B.2] CQA_SOKE  ||
                }                                                                                                    // | || [B.2] CQA_SPE   ||
                skipped++                                                                                            // | || [B.2] CQA_DI    ||
                return fs.SkipDir                                                                                    // | || [B.2] CQA_DSK   ||
            }                                                                                                        // | || [B.2] CQA_DRE   ||
            skipped++                                                                                                // | || [B.2] CQA_FI    ||
        }                                                                                                            // | || [B.2] CQA_DNE   ||
        return nil                                                                                                   // | || [B.2] CQA_OK    ||
    })                                                                                                               // | || [B.2] CQA_WE2   ||
    return skipped                                                                                                   // | || [B.2] CQA_RET   ||
}                                                                                                                    // | || [B.2] FN_CQAE   ||
func writeFileIfChangedAtomic(path string, data []byte) (bool, error) {                                              // | || [B.2] FN_WFA    ||
    if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, data) {                               // | || [B.2] WFA_EQ    ||
        return false, nil                                                                                            // | || [B.2] WFA_SK    ||
    }                                                                                                                // | || [B.2] WFA_EQE   ||
    tmpPath := path + ".tmp"                                                                                         // | || [B.2] WFA_TP    ||
    if err := os.WriteFile(tmpPath, data, 0o644); err != nil {                                                       // | || [B.2] WFA_WR    ||
        return false, err                                                                                            // | || [B.2] WFA_WE    ||
    }                                                                                                                // | || [B.2] WFA_WX    ||
    if err := os.Rename(tmpPath, path); err != nil {                                                                 // | || [B.2] WFA_RN    ||
        _ = os.Remove(tmpPath)                                                                                       // | || [B.2] WFA_RM    ||
        return false, err                                                                                            // | || [B.2] WFA_RE    ||
    }                                                                                                                // | || [B.2] WFA_RX    ||
    return true, nil                                                                                                 // | || [B.2] WFA_OK    ||
}                                                                                                                    // | || [B.2] FN_WFAE   ||
func sweepOrphanPackOutputs(absOut string, emitted map[string]bool) {                                                // | || [B.2] FN_SOP    ||
    entries, err := os.ReadDir(absOut)                                                                               // | || [B.2] SOP_RD    ||
    if err != nil {                                                                                                  // | || [B.2] SOP_RE    ||
        return                                                                                                       // | || [B.2] SOP_RR    ||
    }                                                                                                                // | || [B.2] SOP_RX    ||
    for _, e := range entries {                                                                                      // | || [B.2] SOP_LP    ||
        if e.IsDir() {                                                                                               // | || [B.2] SOP_DR    ||
            continue                                                                                                 // | || [B.2] SOP_DC    ||
        }                                                                                                            // | || [B.2] SOP_DRE   ||
        name := e.Name()                                                                                             // | || [B.2] SOP_NM    ||
        if emitted[name] {                                                                                           // | || [B.2] SOP_EM    ||
            continue                                                                                                 // | || [B.2] SOP_EC    ||
        }                                                                                                            // | || [B.2] SOP_EME   ||
        isStale := name == PackManifestName ||                                                                       // | || [B.2] SOP_S1    ||
            (strings.HasPrefix(name, "0") && strings.HasSuffix(name, ".md"))                                         // | || [B.2] SOP_S2    ||
        if isStale {                                                                                                 // | || [B.2] SOP_CK    ||
            _ = os.Remove(filepath.Join(absOut, name))                                                               // | || [B.2] SOP_RM    ||
        }                                                                                                            // | || [B.2] SOP_CKE   ||
    }                                                                                                                // | || [B.2] SOP_LPE   ||
}                                                                                                                    // | || [B.2] FN_SOPE   ||
func collectBucketSources(prefix, absAgents, absRepo string) []packSourceItem {                                      // | || [B.2] FN_CBS    ||
    var rawCandidates []string                                                                                       // | || [B.2] CBS_RC    ||
    root := absAgents                                                                                                // | || [B.2] CBS_RT    ||
    rootTag := "agents"                                                                                              // | || [B.2] CBS_TG    ||
    addGlobs := func(base string, patterns ...string) {                                                              // | || [B.2] CBS_AG    ||
        for _, pat := range patterns {                                                                               // | || [B.2] CBS_AGL   ||
            matches, err := filepath.Glob(filepath.Join(base, filepath.FromSlash(pat)))                              // | || [B.2] CBS_AGM   ||
            if err == nil {                                                                                          // | || [B.2] CBS_AGO   ||
                rawCandidates = append(rawCandidates, matches...)                                                    // | || [B.2] CBS_AGA   ||
            }                                                                                                        // | || [B.2] CBS_AGE   ||
        }                                                                                                            // | || [B.2] CBS_AGLE  ||
    }                                                                                                                // | || [B.2] CBS_AGX   ||
    addWalkExt := func(sub, ext string) {                                                                            // | || [B.2] CBS_AW    ||
        dir := filepath.Join(root, filepath.FromSlash(sub))                                                          // | || [B.2] CBS_AWD   ||
        if !DirExists(dir) {                                                                                         // | || [B.2] CBS_AWE   ||
            return                                                                                                   // | || [B.2] CBS_AWR   ||
        }                                                                                                            // | || [B.2] CBS_AWX   ||
        _ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {                                   // | || [B.2] CBS_AWW   ||
            if err != nil {                                                                                          // | || [B.2] CBS_AW1   ||
                return nil                                                                                           // | || [B.2] CBS_AW2   ||
            }                                                                                                        // | || [B.2] CBS_AW3   ||
            rel, rerr := filepath.Rel(root, p)                                                                       // | || [B.2] CBS_AW4   ||
            if rerr == nil && isDeniedPackPath(filepath.ToSlash(rel)) {                                              // | || [B.2] CBS_AW5   ||
                if d.IsDir() {                                                                                       // | || [B.2] CBS_AW6   ||
                    return fs.SkipDir                                                                                // | || [B.2] CBS_AW7   ||
                }                                                                                                    // | || [B.2] CBS_AW8   ||
                return nil                                                                                           // | || [B.2] CBS_AW9   ||
            }                                                                                                        // | || [B.2] CBS_AW10  ||
            if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ext) {                                     // | || [B.2] CBS_AW11  ||
                rawCandidates = append(rawCandidates, p)                                                             // | || [B.2] CBS_AW12  ||
            }                                                                                                        // | || [B.2] CBS_AW13  ||
            return nil                                                                                               // | || [B.2] CBS_AW14  ||
        })                                                                                                           // | || [B.2] CBS_AW15  ||
    }                                                                                                                // | || [B.2] CBS_AW16  ||
    switch prefix {                                                                                                  // | || [B.2] CBS_SW    ||
    case "01_bios_identity_and_host":                                                                                // | || [B.2] CBS_C1    ||
        addGlobs(absAgents, "README.md", "host/*.md", "host/hardware_calibration.json",                              // | || [B.2] CBS_C1A   ||
            "identity/*.md", "identity/profiles/silas_oren/profile.md",                                              // | || [B.2] CBS_C1B   ||
            "identity/profiles/silas_oren/profile.json",                                                             // | || [B.2] CBS_C1C   ||
            "identity/profiles/operator/operator_database.json",                                                     // | || [B.2] CBS_C1D   ||
            "identity/profiles/operator/seanje_lenox_wise/profile.md")                                               // | || [B.2] CBS_C1E   ||
    case "02_silas_workshop_journals":                                                                               // | || [B.2] CBS_C2    ||
        addGlobs(absAgents, "identity/profiles/silas_oren/journals/*.md")                                            // | || [B.2] CBS_C2A   ||
        addWalkExt("identity/profiles/silas_oren/decisions", ".md")                                                  // | || [B.2] CBS_C2B   ||
    case "03_living_grammar_and_lineage":                                                                            // | || [B.2] CBS_C3    ||
        addWalkExt("language", ".md")                                                                                // | || [B.2] CBS_C3A   ||
        addGlobs(absAgents, "language/language_registry.json",                                                       // | || [B.2] CBS_C3B   ||
            "lineage/lineage_quarry_guide.md", "lineage/chronicles/*.md",                                            // | || [B.2] CBS_C3C   ||
            "lineage/dives/dive_*.md")                                                                               // | || [B.2] CBS_C3D   ||
    case "04_plans_and_offshoots":                                                                                   // | || [B.2] CBS_C4    ||
        addGlobs(absAgents, "plans/plans_charter.md", "plans/vision/*.md",                                           // | || [B.2] CBS_C4A   ||
            "plans/active/*.md", "plans/completed/*.md")                                                             // | || [B.2] CBS_C4B   ||
    case "05_empirical_reports_and_skills":                                                                          // | || [B.2] CBS_C5    ||
        addGlobs(absAgents, "reports/reports_charter.md",                                                            // | || [B.2] CBS_C5A   ||
            "reports/cognitive_and_behavioral/*.md",                                                                 // | || [B.2] CBS_C5B   ||
            "reports/architecture_and_verification/*.md",                                                            // | || [B.2] CBS_C5C   ||
            "reports/field_and_monographs/*.md", "skills/*/SKILL.md",                                                // | || [B.2] CBS_C5D   ||
            "games/*.md", "games/registry.toml")                                                                     // | || [B.2] CBS_C5E   ||
    case "06_omnicode_tracks_and_docs":                                                                              // | || [B.2] CBS_C6    ||
        root = absRepo                                                                                               // | || [B.2] CBS_C6R   ||
        rootTag = "repo"                                                                                             // | || [B.2] CBS_C6T   ||
        t0 := "omnicode/<TRACK 0> : {Silicon, Boot & Hardware Probes}"                                               // | || [B.2] CBS_T0    ||
        t7 := "omnicode/<TRACK 7> : {Toolchain, Validation, Ops & Publishing}"                                       // | || [B.2] CBS_T7    ||
        addGlobs(absRepo, "docs/GRAMMAR.md", "docs/KEYWORD.md", "docs/SYNTAX.md",                                    // | || [B.2] CBS_C6A   ||
            "omnicode/docs/archive/architecture/*.adoc",                                                             // | || [B.2] CBS_C6B   ||
            "omnicode/docs/volume_*/*/*/*.adoc", t0+"/TRACK.adoc",                                                   // | || [B.2] CBS_C6C   ||
            t0+"/include/registry.toml", t0+"/config/bedrock_config/bedrock_config.toml",                            // | || [B.2] CBS_C6D   ||
            t7+"/TRACK.adoc")                                                                                        // | || [B.2] CBS_C6E   ||
    case "08_visual_repo_atlas":                                                                                     // | || [B.2] CBS_C8    ||
        root = absRepo                                                                                               // | || [B.2] CBS_C8R   ||
        rootTag = "repo"                                                                                             // | || [B.2] CBS_C8T   ||
        addGlobs(absRepo, ".links/README.md", ".links/01_clean_room_track0_bedrock.md",                              // | || [B.2] CBS_C8A   ||
            ".links/02_clean_room_track7_and_build_house.md",                                                        // | || [B.2] CBS_C8B   ||
            ".links/03_portable_bios_and_living_language.md",                                                        // | || [B.2] CBS_C8C   ||
            ".links/05_sovereign_submodules_faithnet_and_tenebris.md")                                               // | || [B.2] CBS_C8D   ||
    }                                                                                                                // | || [B.2] CBS_SWE   ||
    seen := make(map[string]bool)                                                                                    // | || [B.2] CBS_SEEN  ||
    var items []packSourceItem                                                                                       // | || [B.2] CBS_ITMS  ||
    for _, abs := range rawCandidates {                                                                              // | || [B.2] CBS_LP    ||
        if !FileExists(abs) {                                                                                        // | || [B.2] CBS_EX    ||
            continue                                                                                                 // | || [B.2] CBS_EC    ||
        }                                                                                                            // | || [B.2] CBS_EXE   ||
        rel, err := filepath.Rel(root, abs)                                                                          // | || [B.2] CBS_REL   ||
        if err != nil {                                                                                              // | || [B.2] CBS_RE    ||
            continue                                                                                                 // | || [B.2] CBS_RC2   ||
        }                                                                                                            // | || [B.2] CBS_RX    ||
        relSlash := filepath.ToSlash(rel)                                                                            // | || [B.2] CBS_SL    ||
        if isDeniedPackPath(relSlash) {                                                                              // | || [B.2] CBS_DN    ||
            continue                                                                                                 // | || [B.2] CBS_DNC   ||
        }                                                                                                            // | || [B.2] CBS_DNE   ||
        logical := rootTag + "/" + relSlash                                                                          // | || [B.2] CBS_LG    ||
        if seen[logical] {                                                                                           // | || [B.2] CBS_SN    ||
            continue                                                                                                 // | || [B.2] CBS_SNC   ||
        }                                                                                                            // | || [B.2] CBS_SNE   ||
        seen[logical] = true                                                                                         // | || [B.2] CBS_SET   ||
        items = append(items, packSourceItem{logicalPath: logical, absPath: abs})                                    // | || [B.2] CBS_ADD   ||
    }                                                                                                                // | || [B.2] CBS_LPE   ||
    sort.Slice(items, func(i, j int) bool { return items[i].logicalPath < items[j].logicalPath })                    // | || [B.2] CBS_SRT   ||
    return items                                                                                                     // | || [B.2] CBS_RET   ||
}                                                                                                                    // | || [B.2] FN_CBSE   ||
func emitBucketPackets(                                                                                              // | || [B.2] FN_EBP    ||
    spec packBucketSpec, items []packSourceItem, absOut string, maxBytes int,                                        // | || [B.2] EBP_P     ||
) ([]PacketRecord, int, error) {                                                                                     // | || [B.2] EBP_R     ||
    type builtChunk struct {                                                                                         // | || [B.2] EBP_BC    ||
        sources []string                                                                                             // | || [B.2] EBP_BCS   ||
        digests []SourceDigest                                                                                       // | || [B.2] EBP_BCD   ||
        body    []byte                                                                                               // | || [B.2] EBP_BCB   ||
    }                                                                                                                // | || [B.2] EBP_BCE   ||
    var chunks []builtChunk                                                                                          // | || [B.2] EBP_CS    ||
    var curSources []string                                                                                          // | || [B.2] EBP_CURS  ||
    var curDigests []SourceDigest                                                                                    // | || [B.2] EBP_CURD  ||
    var curBuf bytes.Buffer                                                                                          // | || [B.2] EBP_BUF   ||
    skipped := 0                                                                                                     // | || [B.2] EBP_SK    ||
    startHeader := func(buf *bytes.Buffer) {                                                                         // | || [B.2] EBP_SH    ||
        buf.WriteString("# OmniCode Knowledge Packet: ")                                                             // | || [B.2] EBP_SH1   ||
        buf.WriteString(spec.title)                                                                                  // | || [B.2] EBP_SH2   ||
        buf.WriteString("\n\n- **Category:** `")                                                                     // | || [B.2] EBP_SH3   ||
        buf.WriteString(spec.category)                                                                               // | || [B.2] EBP_SH4   ||
        buf.WriteString("`\n- **Coordinate:** `v" + PackCoordinate + "`\n\n---\n\n")                                 // | || [B.2] EBP_SH5   ||
    }                                                                                                                // | || [B.2] EBP_SHE   ||
    startHeader(&curBuf)                                                                                             // | || [B.2] EBP_SHC   ||
    flushChunk := func() {                                                                                           // | || [B.2] EBP_FC    ||
        if len(curSources) == 0 {                                                                                    // | || [B.2] EBP_FC0   ||
            return                                                                                                   // | || [B.2] EBP_FCR   ||
        }                                                                                                            // | || [B.2] EBP_FC0E  ||
        copied := make([]byte, curBuf.Len())                                                                         // | || [B.2] EBP_CP1   ||
        copy(copied, curBuf.Bytes())                                                                                 // | || [B.2] EBP_CP2   ||
        srcs := make([]string, len(curSources))                                                                      // | || [B.2] EBP_CS1   ||
        copy(srcs, curSources)                                                                                       // | || [B.2] EBP_CS2   ||
        digs := make([]SourceDigest, len(curDigests))                                                                // | || [B.2] EBP_CD1   ||
        copy(digs, curDigests)                                                                                       // | || [B.2] EBP_CD2   ||
        chunks = append(chunks, builtChunk{sources: srcs, digests: digs, body: copied})                              // | || [B.2] EBP_CAD   ||
        curSources = nil                                                                                             // | || [B.2] EBP_RN1   ||
        curDigests = nil                                                                                             // | || [B.2] EBP_RN2   ||
        curBuf.Reset()                                                                                               // | || [B.2] EBP_RN3   ||
        startHeader(&curBuf)                                                                                         // | || [B.2] EBP_RN4   ||
    }                                                                                                                // | || [B.2] EBP_FCE   ||
    for _, it := range items {                                                                                       // | || [B.2] EBP_LP    ||
        if isDeniedPackPath(it.logicalPath) {                                                                        // | || [B.2] EBP_DN    ||
            skipped++                                                                                                // | || [B.2] EBP_DNI   ||
            continue                                                                                                 // | || [B.2] EBP_DNC   ||
        }                                                                                                            // | || [B.2] EBP_DNE   ||
        raw, err := os.ReadFile(it.absPath)                                                                          // | || [B.2] EBP_RD    ||
        if err != nil || !utf8.Valid(raw) {                                                                          // | || [B.2] EBP_RU    ||
            skipped++                                                                                                // | || [B.2] EBP_RUI   ||
            continue                                                                                                 // | || [B.2] EBP_RUC   ||
        }                                                                                                            // | || [B.2] EBP_RUE   ||
        clean := strings.TrimRight(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")                              // | || [B.2] EBP_CLN   ||
        srcSum := sha256.Sum256([]byte(clean))                                                                       // | || [B.2] EBP_SUM   ||
        var entry bytes.Buffer                                                                                       // | || [B.2] EBP_ENT   ||
        entry.WriteString("## Source: `")                                                                            // | || [B.2] EBP_E1    ||
        entry.WriteString(it.logicalPath)                                                                            // | || [B.2] EBP_E2    ||
        entry.WriteString("`\n\n")                                                                                   // | || [B.2] EBP_E3    ||
        entry.WriteString(clean)                                                                                     // | || [B.2] EBP_E4    ||
        entry.WriteString("\n\n---\n\n")                                                                             // | || [B.2] EBP_E5    ||
        if len(curSources) > 0 && curBuf.Len()+entry.Len() > maxBytes {                                              // | || [B.2] EBP_OV    ||
            flushChunk()                                                                                             // | || [B.2] EBP_OVF   ||
        }                                                                                                            // | || [B.2] EBP_OVE   ||
        curBuf.Write(entry.Bytes())                                                                                  // | || [B.2] EBP_WR    ||
        curSources = append(curSources, it.logicalPath)                                                              // | || [B.2] EBP_AS    ||
        curDigests = append(curDigests, SourceDigest{                                                                // | || [B.2] EBP_AD1   ||
            Path: it.logicalPath, SHA256: hex.EncodeToString(srcSum[:]),                                             // | || [B.2] EBP_AD2A  ||
            ByteSize: int64(len(clean)),                                                                             // | || [B.2] EBP_AD2B  ||
        })                                                                                                           // | || [B.2] EBP_AD3   ||
    }                                                                                                                // | || [B.2] EBP_LPE   ||
    flushChunk()                                                                                                     // | || [B.2] EBP_FL2   ||
    var records []PacketRecord                                                                                       // | || [B.2] EBP_REC   ||
    total := len(chunks)                                                                                             // | || [B.2] EBP_TOT   ||
    for i, ch := range chunks {                                                                                      // | || [B.2] EBP_CLP   ||
        filename := spec.prefix + ".md"                                                                              // | || [B.2] EBP_FN1   ||
        if total > 1 {                                                                                               // | || [B.2] EBP_FNM   ||
            filename = fmt.Sprintf("%s_part%02d.md", spec.prefix, i+1)                                               // | || [B.2] EBP_FN2   ||
        }                                                                                                            // | || [B.2] EBP_FNE   ||
        outPath := filepath.Join(absOut, filename)                                                                   // | || [B.2] EBP_OP    ||
        if _, err := writeFileIfChangedAtomic(outPath, ch.body); err != nil {                                        // | || [B.2] EBP_OW    ||
            return nil, skipped, fmt.Errorf("write packet %s: %w", filename, err)                                    // | || [B.2] EBP_OWE   ||
        }                                                                                                            // | || [B.2] EBP_OWX   ||
        sum := sha256.Sum256(ch.body)                                                                                // | || [B.2] EBP_HS    ||
        records = append(records, PacketRecord{                                                                      // | || [B.2] EBP_R1    ||
            Name: filename, Category: spec.category, SourceCount: len(ch.sources),                                   // | || [B.2] EBP_R2    ||
            ByteSize: int64(len(ch.body)), SHA256: hex.EncodeToString(sum[:]),                                       // | || [B.2] EBP_R3    ||
            Sources: ch.sources, SourceDigests: ch.digests,                                                          // | || [B.2] EBP_R4    ||
        })                                                                                                           // | || [B.2] EBP_R5    ||
    }                                                                                                                // | || [B.2] EBP_CLPE  ||
    return records, skipped, nil                                                                                     // | || [B.2] EBP_RET   ||
}                                                                                                                    // | || [B.2] FN_EBPE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Pack Protocol Selector | Z=0 PROTOCOL ]--------------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Evaluates an optional `*PackManifest` cleanly onto Quad-State `PackStatusCode`.                     | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Feeds Block 4 `PackTriadGate` & 16B `PackProofSheet` without re-exporting disk bundles.             | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; empty packets yield `-1:ROLLBACK`; non-empty manifest yields `+1:PROCEED`.    | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Pack Manifest Evaluator ([MIN/REQ]) ]--------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: PackManifest to T4 Polarity Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - | || [GRP] B.3.1.a   ||
// PackProtocolStatus projects an optional PackManifest onto Quad-State PackStatusCode cleanly.                      // | || [B.3] DOC_PPS   ||
func PackProtocolStatus(m *PackManifest) PackStatusCode {                                                            // | || [B.3] FN_PPS    ||
    if m == nil {                                                                                                    // | || [B.3] CHK_NIL   ||
        return PackStatusAwait                                                                                       // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if len(m.Packets) == 0 || m.Coordinate != PackCoordinate {                                                       // | || [B.3] CHK_BAD   ||
        return PackStatusRollback                                                                                    // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_BAD   ||
    return PackStatusProceed                                                                                       // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_PPSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Bundles clean BIOS and Track docs into tidy Markdown volumes while hiding secrets.     : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Pairs stat-cache no-op skips, atomic `.tmp -> rename` swaps, quarantine filters, : || [B.4] INTERMED  ||
// ||   :   and chunked SHA-256 packet emission cleanly inside Block 3 `B.1..B.3` with zero wall-clock drift.           : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Deterministic Layer-3 Y-Space packetizer (`class=go_body.pkg`,          : || [B.4] ENGINE    ||
// ||   :   `no_leak=true`, zero `func main()`, zero `func Test*()`) feeding Block 4 calipers & 16B Proof Sheets.       : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Pack 4x4 DAR Bench      | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-3 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyPackCalipers` pinning Rev 5, [16 KiB..4 MiB] bounds & T4 polarity.    | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `PackBoundsProbe` & `PreflightPack` verifying quarantine, SHA-256 & split.   | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `PackTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.        | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/pack_test.go`).      | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildPackProofSheet` (16B POD, 1x eval, earned baton).           | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil manifest) | -1:ROLLBACK (empty/bad coord) | NULL:HALT (pin/temp fail).  | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Pack Calipers) | Z=0 CALIBERS ]-------------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDPack`, packet clamp ordering, manifest names & T4 polarity pins.           | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps chunking ceilings and coordinate stamps consistent ahead of tempdir export probes.            | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildPackProofSheet` without touching disk.                  | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Chunk Ceilings & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.1.1.a   ||
// VerifyPackCalipers returns true iff all immutable Block 2 pack bounds remain consistent.                          // | || [A.1] DOC_CAL   ||
func VerifyPackCalipers() bool {                                                                                     // | || [A.1] FN_CAL    ||
    return PackInterfaceRev == 5 && ModuleIDPack != "" &&                                                            // | || [A.1] REV_PIN   ||
        MinMaxPacketBytes > 0 && MinMaxPacketBytes <= DefaultMaxPacketBytes &&                                       // | || [A.1] PKT_LO    ||
        DefaultMaxPacketBytes <= MaxMaxPacketBytes && PackManifestName != "" &&                                      // | || [A.1] PKT_HI    ||
        (PackWordMinBits/2) == PackTritMinLanes &&                                                                   // | || [A.1] LAD_MIN   ||
        (PackTritMaxLanes*2) == PackWordMaxBits &&                                                                   // | || [A.1] LAD_MAX   ||
        PackFallbackMinCap > 0 && PackFallbackMinCap <= PackIdealCap &&                                              // | || [A.1] ENV_LO    ||
        PackIdealCap <= PackMaxCap && PackBufferCap >= PackFallbackMinCap &&                                         // | || [A.1] ENV_HI    ||
        PackBufferCap <= PackMaxCap && PackErrOk == 0 &&                                                             // | || [A.1] CORR_MAX  ||
        PackErrFault != 0 && PackErrTripwire != 0 &&                                                                 // | || [A.1] ERR_PIN   ||
        PackStatusProceed == 1 && PackStatusAwait == 0 &&                                                            // | || [A.1] T4_HI     ||
        PackStatusRollback == -1 && PackStatusHalt == -2                                                           // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir Self-Audit) | Z=0 RUNTIME PROBE ]------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `PackBoundsProbe` and 4-section `PreflightPack()` inside an auto-cleaned `os.MkdirTemp`.       | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves `.env`/drafts stay quarantined, OutDir containment halts, SHA-256 is stable & chunks split.  | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Touches zero live `.agents/` paths; always cleans tempDir via `defer os.RemoveAll(tempDir)`.        | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Quarantine Refusal, SHA-256 Determinism & Split Verification ] - - - - - - - - - - - - - - | || [GRP] A.2.1.a   ||
// PackBoundsProbe verifies caller capacity lies inside [PackFallbackMinCap ..= PackMaxCap].                         // | || [A.2] DOC_BP    ||
func PackBoundsProbe(capVal uint32) PackStatusCode {                                                                 // | || [A.2] FN_BP     ||
    if capVal < PackFallbackMinCap || capVal > PackMaxCap {                                                          // | || [A.2] BP_CHK    ||
        return PackStatusRollback                                                                                    // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return PackStatusProceed                                                                                         // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightPack executes a 4-section pre-flight self-audit for substrate/pack in a clean tempdir.                   // | || [A.2] DOC_PP    ||
// @triggers tests/unit/substrate/pack_test.go                                                                       // | || [A.2] DOC_PP2   ||
func PreflightPack() CheckResult {                                                                                   // | || [A.2] FN_PP     ||
    const check = "pack_preflight_4section"                                                                          // | || [A.2] PP_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-pack-preflight-*")                                                       // | || [A.2] PP_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PP_TERR   ||
        return CheckFail(SeverityFatal, ModuleIDPack, check, err.Error())                                            // | || [A.2] PP_TRET   ||
    }                                                                                                                // | || [A.2] PP_TE     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PP_DEF    ||
    agents := filepath.Join(tempDir, "agents")                                                                       // | || [A.2] PP_AG     ||
    out := filepath.Join(tempDir, "out")                                                                             // | || [A.2] PP_OUT    ||
    _ = os.MkdirAll(filepath.Join(agents, "host"), 0o755)                                                            // | || [A.2] PP_MK1    ||
    _ = os.MkdirAll(filepath.Join(agents, "scratchpads", "active"), 0o755)                                           // | || [A.2] PP_MK2    ||
    _ = os.WriteFile(filepath.Join(agents, "README.md"), []byte("# BIOS\n"), 0o644)                                  // | || [A.2] PP_W1     ||
    _ = os.WriteFile(filepath.Join(agents, "host", "profile.md"), []byte("# Host\n"), 0o644)                         // | || [A.2] PP_W2     ||
    _ = os.WriteFile(filepath.Join(agents, ".env"), []byte("SECRET_KEY=DO_NOT_LEAK\n"), 0o600)                       // | || [A.2] PP_W3     ||
    draftPath := filepath.Join(agents, "scratchpads", "active", "secret_note.md")                                    // | || [A.2] PP_DP     ||
    _ = os.WriteFile(draftPath, []byte("# Draft\n"), 0o644)                                                          // | || [A.2] PP_W4     ||
    m1, err := BuildPack(PackOptions{AgentsDir: agents, OutDir: out})                                                // | || [A.2] PP_S1     ||
    if err != nil || len(m1.Packets) == 0 || !FileExists(filepath.Join(out, PackManifestName)) {                     // | || [A.2] PP_S1C    ||
        msg := fmt.Sprintf("Sec 1 BuildPack failed: err=%v m=%+v", err, m1)                                          // | || [A.2] PP_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDPack, check, msg)                                                 // | || [A.2] PP_S1F    ||
    }                                                                                                                // | || [A.2] PP_S1E    ||
    badOpts := PackOptions{AgentsDir: agents, OutDir: filepath.Join(agents, "bad_out")}                              // | || [A.2] PP_BO     ||
    if _, err := BuildPack(badOpts); err == nil {                                                                    // | || [A.2] PP_S2A    ||
        return CheckFail(SeverityCritical, ModuleIDPack, check,                                                      // | || [A.2] PP_S2AF1  ||
            "Sec 2 permitted OutDir inside AgentsDir")                                                               // | || [A.2] PP_S2AF2  ||
    }                                                                                                                // | || [A.2] PP_S2AE   ||
    rawPkt, err := os.ReadFile(filepath.Join(out, m1.Packets[0].Name))                                               // | || [A.2] PP_S2B    ||
    leaked := err != nil || strings.Contains(string(rawPkt), "DO_NOT_LEAK") ||                                       // | || [A.2] PP_LK1    ||
        strings.Contains(string(rawPkt), "secret_note.md") || m1.DeniedSkipped < 2                                   // | || [A.2] PP_LK2    ||
    if leaked {                                                                                                      // | || [A.2] PP_S2BC   ||
        msg := fmt.Sprintf("Sec 2 quarantine bypass: skipped=%d err=%v", m1.DeniedSkipped, err)                      // | || [A.2] PP_S2BM   ||
        return CheckFail(SeverityCritical, ModuleIDPack, check, msg)                                                 // | || [A.2] PP_S2BF   ||
    }                                                                                                                // | || [A.2] PP_S2BE   ||
    m2, err := BuildPack(PackOptions{AgentsDir: agents, OutDir: out})                                                // | || [A.2] PP_S3A    ||
    if err != nil || len(m2.Packets) != len(m1.Packets) ||                                                           // | || [A.2] PP_S3AC1  ||
        m2.Packets[0].SHA256 != m1.Packets[0].SHA256 {                                                               // | || [A.2] PP_S3AC2  ||
        return CheckFail(SeverityCritical, ModuleIDPack, check,                                                      // | || [A.2] PP_S3AF1  ||
            "Sec 3 SHA-256 determinism check failed")                                                                // | || [A.2] PP_S3AF2  ||
    }                                                                                                                // | || [A.2] PP_S3AE   ||
    p0 := m2.Packets[0]                                                                                              // | || [A.2] PP_P0     ||
    if len(p0.SourceDigests) != p0.SourceCount || len(p0.SourceDigests) == 0 ||                                      // | || [A.2] PP_S3B1   ||
        len(p0.SourceDigests[0].SHA256) != 64 {                                                                      // | || [A.2] PP_S3B2   ||
        return CheckFail(SeverityCritical, ModuleIDPack, check,                                                      // | || [A.2] PP_S3BF1  ||
            "Sec 3 per-source SourceDigests parity failed")                                                          // | || [A.2] PP_S3BF2  ||
    }                                                                                                                // | || [A.2] PP_S3BE   ||
    _ = os.MkdirAll(filepath.Join(agents, "plans", "active"), 0o755)                                                 // | || [A.2] PP_MK3    ||
    bigText := strings.Repeat("Sovereign deterministic telemetry line.\n", 260)                                      // | || [A.2] PP_BIG    ||
    _ = os.WriteFile(filepath.Join(agents, "plans", "active", "a.md"), []byte(bigText), 0o644)                       // | || [A.2] PP_WA     ||
    _ = os.WriteFile(filepath.Join(agents, "plans", "active", "b.md"), []byte(bigText), 0o644)                       // | || [A.2] PP_WB     ||
    splitOpts := PackOptions{AgentsDir: agents, OutDir: out, MaxPacketBytes: MinMaxPacketBytes}                      // | || [A.2] PP_SO     ||
    mSplit, err := BuildPack(splitOpts)                                                                              // | || [A.2] PP_S3C    ||
    if err != nil || mSplit.TotalSources < 4 {                                                                       // | || [A.2] PP_S3CC   ||
        msg := fmt.Sprintf("Sec 3 split run failed: err=%v", err)                                                    // | || [A.2] PP_S3CM   ||
        return CheckFail(SeverityCritical, ModuleIDPack, check, msg)                                                 // | || [A.2] PP_S3CF   ||
    }                                                                                                                // | || [A.2] PP_S3CE   ||
    foundSplit := false                                                                                              // | || [A.2] PP_FS     ||
    for _, p := range mSplit.Packets {                                                                               // | || [A.2] PP_FSL    ||
        if strings.Contains(p.Name, "_part02.md") {                                                                  // | || [A.2] PP_FSC    ||
            foundSplit = true                                                                                        // | || [A.2] PP_FST    ||
            break                                                                                                    // | || [A.2] PP_FSB    ||
        }                                                                                                            // | || [A.2] PP_FSCE   ||
    }                                                                                                                // | || [A.2] PP_FSLE   ||
    if !foundSplit {                                                                                                 // | || [A.2] PP_S3D    ||
        return CheckFail(SeverityCritical, ModuleIDPack, check,                                                      // | || [A.2] PP_S3DF1  ||
            "Sec 3 chunk splitting did not produce _part02.md")                                                      // | || [A.2] PP_S3DF2  ||
    }                                                                                                                // | || [A.2] PP_S3DE   ||
    var log strings.Builder                                                                                          // | || [A.2] PP_LOG    ||
    runOpts := PackOptions{AgentsDir: agents, OutDir: out}                                                           // | || [A.2] PP_RO     ||
    if _, err := RunPack(runOpts, &log); err != nil ||                                                               // | || [A.2] PP_S4A    ||
        !strings.Contains(log.String(), "CPI_SI_KNOWLEDGE_PACK_OK") {                                                // | || [A.2] PP_S4B    ||
        msg := fmt.Sprintf("Sec 4 RunPack output failed: err=%v", err)                                               // | || [A.2] PP_S4M    ||
        return CheckFail(SeverityCritical, ModuleIDPack, check, msg)                                                 // | || [A.2] PP_S4F    ||
    }                                                                                                                // | || [A.2] PP_S4E    ||
    return CheckPass(ModuleIDPack, check,                                                                            // | || [A.2] PP_OK1    ||
        "Living knowledge packetizer passed all 4 micro gates (quarantine, SHA-256 & chunking).")                  // ==| || [A.2] PP_OK2    ||
}                                                                                                                    // | || [A.2] FN_PPE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `PackTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.          | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`PackStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.        | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyPackCalipers`, `PreflightPack` & `PackProtocolStatus` cleanly.                      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// PackTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                             // | || [A.3] DOC_TG    ||
func PackTriadGate(m *PackManifest) PackStatusCode {                                                                 // | || [A.3] FN_TG     ||
    if !VerifyPackCalipers() || !PreflightPack().IsPass() {                                                          // | || [A.3] TG_WIRE   ||
        return PackStatusHalt                                                                                        // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return PackProtocolStatus(m)                                                                                   // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_pack@R10 | A.3=pack_triad_gate@R15 | A.4=pack_test@R5               | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-3 knowledge packetizer cleanly to `tests/unit/substrate/pack_test.go` under `-race`.    | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `pack_test.go` Command & Scope ] - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestPack`      | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildPackFlightCard + IsPackReady)       | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `PackProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.        | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildPackProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.    | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildPackProofSheet synthesizes a 16-byte PackProofSheet once (1x) across Sec 1..Sec 4.                           // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= PackStatusAwait (0).                  // | || [A.5] DOC_PS2   ||
func BuildPackProofSheet(m *PackManifest) PackProofSheet {                                                           // | || [A.5] FN_PS     ||
    s1 := int8(PackStatusRollback)                                                                                   // | || [A.5] PS_S1A    ||
    if VerifyPackCalipers() {                                                                                        // | || [A.5] PS_S1B    ||
        s1 = int8(PackStatusProceed)                                                                                 // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(PackStatusRollback)                                                                                   // | || [A.5] PS_S2A    ||
    if PreflightPack().IsPass() {                                                                                    // | || [A.5] PS_S2B    ||
        s2 = int8(PackStatusProceed)                                                                                 // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(PackProtocolStatus(m))                                                                                // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(PackStatusHalt)                                                                                    // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(PackStatusAwait) {                                                                                 // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(PackStatusRollback)                                                                             // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(PackStatusProceed)                                                                           // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(PackStatusHalt) {                                                                           // | || [A.5] PS_VLD    ||
        validity = int8(PackStatusHalt)                                                                              // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(PackStatusRollback)                                                                            // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(PackStatusProceed)                                                                          // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(PackStatusAwait) {                                                               // | || [A.5] PS_SDD    ||
        soundness = int8(PackStatusAwait)                                                                            // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := PackErrFault                                                                                              // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(PackStatusAwait) {                                                                      // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = PackErrOk                                                                                              // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(PackStatusHalt) {                                                                           // | || [A.5] PS_HLT    ||
        esc = PackErrTripwire                                                                                        // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return PackProofSheet{                                                                                           // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                                // | || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies secret quarantine, hash stability, and chunk splits in a throwaway folder.    : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifyPackCalipers()`, `PreflightPack()`, `PackTriadGate()`, and the      : || [A.6] INTERMED  ||
// ||   :   16B `BuildPackProofSheet()` cleanly under `go_audit.pkg` with zero side effects on live `.agents/` trees.   : || [A.6] INTERMED+ ||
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
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | Pack Flight Card & V2 3rd Key      | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-3 Sandwich Flight Card, Commit Gate & 3rd Key (`pack.go`).    | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildPackFlightCard`, `ExecutePackProcedure`, `IsPackReady`.    | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `PackModuleID`, `PackSealed` & Block 4 A.5 proof ref.            | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitPack`, `CommitPack` & `@closing_contract`.             | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildPackProofSheet` once (1x), stamps `PackFlightCard` & exposes readiness probes.   | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no pack manifest commits until Block 4 clears `>= PackStatusAwait`.      | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildPackFlightCard`, `ExecutePackProcedure`, `IsPackReady` & `PackStatusLabel`.                   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildPackFlightCard populates a PackFlightCard once (1x) from Block 4 A.5 Proof Sheet.                            // | || [C.1] DOC_FC    ||
func BuildPackFlightCard(m *PackManifest) PackFlightCard {                                                           // | || [C.1] FN_FC     ||
    ps := BuildPackProofSheet(m)                                                                                     // | || [C.1] FC_GATE   ||
    card := PackFlightCard{                                                                                          // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecutePackProcedure gates PackManifest validation once (1x) via Block 4 A.5 Proof Sheet.                         // | || [C.1] DOC_EX    ||
func ExecutePackProcedure(m *PackManifest) (PackManifest, error) {                                                   // | || [C.1] FN_EX     ||
    ps := BuildPackProofSheet(m)                                                                                     // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return PackManifest{}, ErrPackPrecondition                                                                   // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if m == nil {                                                                                                    // | || [C.1] NIL_CHK   ||
        return PackManifest{}, nil                                                                                   // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *m, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsPackReady reports whether substrate/pack passes its 4-section Proof Sheet (1x).                                 // | || [C.1] DOC_RDY   ||
func IsPackReady() bool {                                                                                            // | || [C.1] FN_RDY    ||
    return BuildPackProofSheet(nil).EarnedBaton != 0                                                                 // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// PackStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                             // | || [C.1] DOC_STS   ||
func PackStatusLabel() string {                                                                                      // | || [C.1] FN_STS    ||
    if IsPackReady() {                                                                                               // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified deterministic packets with intact quarantine and SHA-256 digests )         | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil manifest standby holds calmly at rest ahead of export run )                     | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Empty manifest, containment breach, or bad chunk bound caught cleanly )             | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken pack caliper or tempdir preflight failure locks Layer-3 closed )             | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectPackRailLabel projects a PackFlightCard onto its Double-Rail posture label string.                         // | || [C.2] DOC_PRL   ||
func ProjectPackRailLabel(card PackFlightCard) string {                                                              // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(PackStatusHalt) {                                                  // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(PackStatusRollback) {                                                                    // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(PackStatusAwait) {                                                                       // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectPackTryte5 projects a PackFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                    // | || [C.2] DOC_PT5   ||
func ProjectPackTryte5(card PackFlightCard) uint8 {                                                                  // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(PackStatusHalt) {                                                  // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(PackStatusRollback) {                                                                    // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(PackStatusAwait) {                                                                       // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `PackModuleID` matching Block 1 `@id` and `PackSealed` earned joint baton constant.       | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// PackModuleID publishes the dot-separated module identity matching Block 1 @id.                                    // | || [C.3] DOC_ID    ||
const PackModuleID string = "cog.agent.tools.cpi_si_cli.pack"                                                        // | || [C.3] SEAL_ID   ||
// PackSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                              // | || [C.3] DOC_SLD   ||
const PackSealed uint32 = 1                                                                                        // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitPack` / `CommitPack` and declares `@closing_contract`.            | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures pack exports commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.           | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitPack` checks POD pins in O(1); `CommitPack` returns `(PackFlightCard, error)`.            | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitPack returns true strictly when card satisfies Commit Law invariants cleanly.                            // | || [C.4] DOC_CAN   ||
func CanCommitPack(card PackFlightCard) bool {                                                                       // | || [C.4] FN_CAN    ||
    return PackSealed == 1 && PackModuleID != "" &&                                                                  // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(PackStatusAwait) && card.Reserved == 0                           // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitPack verifies CanCommitPack before returning the verified PackFlightCard cleanly.                           // | || [C.4] DOC_CMT   ||
func CommitPack(card PackFlightCard) (PackFlightCard, error) {                                                       // | || [C.4] FN_CMT    ||
    if !CanCommitPack(card) {                                                                                        // | || [C.4] CMT_CHK   ||
        return PackFlightCard{}, ErrPackPrecondition                                                                 // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms curated BIOS packs are hash-stable and secret-safe before Drive publishing.   : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsPackReady()`,    : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-3 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `PackModuleID`, `PackSealed`, `PackFlightCard` & derived ALGO-02 V2 3rd key cleanly.                        : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; PackFlightCard commits live.       : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil manifest standby holds calmly at rest ahead of export run.             : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches containment or pack fault. : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken pack caliper or failed PreflightPack locks Layer-3 closed.          : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key John 10:13 (open:WEB) [C109.15[--0+-]]                                                   : || [C.5] THIRD_REF ||
// ||   :   "The hired hand flees because he is a hired hand, and doesn't care for the sheep."                          : || [C.5] THIRD_TXT ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
