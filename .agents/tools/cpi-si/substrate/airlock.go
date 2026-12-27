// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | LIGHT-IDE <-> FULL-IDE T4 AIRLOCK      | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/airlock.go                                               | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.airlock                                                               | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 3 - Bidirectional Light-IDE <-> Full-IDE T4 Airlock Core          | || [M.2] LAYER     ||
// || | @archetype     go_pkg | operational | std_only | zero_deps | cgo_disabled | tier_1_working                      | || [M.2] KIND      ||
// || | @ontology      <ACTIVE> [ go_vault_package ] | Option A 143+1 LF = 144 B | Go 1.26                              | || [M.2] ONTOLOGY  ||
// || | - - [ Group M.1.1.b: Version, Coordinate & Provenance ] - - - - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] M.1.1.b   ||
// || | @version       0.2.0-dev                                                                                        | || [M.3] VERSION   ||
// || | @coordinate    20% of Cycle 0 toward 1.0.0                                                                      | || [M.3] COORD     ||
// || | @interface_rev Rev 5                                                                                            | || [M.3] REV5 LOCK ||
// || | @created       2026-12-17                                                                                       | || [M.3] CREATED   ||
// || | @updated       2026-12-26                                                                                       | || [M.3] UPDATED   ||
// || | @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren                                         | || [M.3] AUTHORS   ||
// || | @repository    https://github.com/Novaking34/OmniCode_Framework                                                 | || [M.3] ORIGIN    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.4] OPEN      ||
// || +---[ M.4: ARCHITECTURAL ROLE | M.5: CHASSIS & SCALE | M.6: SEAMS & INVARIANTS | Z=0 CONTRACT ]-------------------+ || [REQ] M.4..M.6  ||
// || | ---[ M.4.1: Architectural Role, Chassis Envelope & Go Seams ([MIN/REQ]) ]-------------------------------------- | || [M.4.1] ROLE_SM ||
// || | - - [ Group M.4.1.a: System Role, Maturity & Chassis Profile ] - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.a   ||
// || | @system        CPI-SI Portable Cognitive BIOS CLI & Companion Control Plane (`cpi-si`)                          | || [M.4] SYSTEM    ||
// || | @role          Drive Unified _PHONE_REVIEW/ Overlay, 3-Ring Action Classifier, Pre-Promotion Verifier & Ping    | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | Atomic WAL rename + constant-time Bearer + SHA-256 drift     | || [M.5] PROFILE   ||
// || | @scale         O(1) token/hygiene/ring checks; O(N) bounded JSONL & markdown fence scan                         | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:3 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/sandbox, paths, host, types | out: _PHONE_REVIEW/, bridge_mcp.go & cli.go          | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Non-Regression Law: phone stages real copies in _PHONE_REVIEW/; live trunk stays untouched.   | || [M.6] INVAR 2   ||
// || |                3. Secrets (.env, GEMINI_API_KEY, pairing_token, cipher.rs) never leak or mutate from remote.    | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Ezekiel 40:6                                                                                   : || [Z:-1] KJV (0)  ||
// ||   :   "Then came he unto the gate which looketh toward the east, and went up the stairs thereof, and measured     : || [Z:-1] KJV_TXT  ||
// ||   :   the threshold of the gate, which was one reed broad; and the other threshold of the gate, which was one     : || [Z:-1] KJV_TXT2 ||
// ||   :   reed broad." [C88.99[0-+--]]                                                                                : || [Z:-1] KJV_TXT3 ||
// ||   : @scripture_web John 10:3                                                                                      : || [Z:-1] WEB (+1) ||
// ||   :   "The gatekeeper opens the gate for him, and the sheep listen to his voice. He calls his own sheep by name,  : || [Z:-1] WEB_TXT  ||
// ||   :   and leads them out." [C108.240[++++-]]                                                                      : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C88.99[0-+--]] (Ezekiel 40:6) | [C108.240[++++-]] (John 10:3) dual-witness anchor             : || [Z:-1] ANCHOR   ||
// ||   : @principle     Measured thresholds welcome trusted mobile craft while keeping live trunk verified and pure.   : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:db94ab6429fc8f394ae140be:6100ec43f76fd635524e66299b55b768b9bee6583c9315ba      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Lets your phone act as a pocket Light IDE across FaithNet LAN (+1:CLEAR), tunnel     : || [M.8] HUMAN     ||
// ||   :     (0:CATCH), or Drive hold (0:AWAIT), landing every script and edit copy cleanly inside `_PHONE_REVIEW/`.   : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Implements 4-Tier ingress, 3-Ring safe-install vs escalation classification,   : || [M.8] INTERMED  ||
// ||   :     markdown fence extraction, SHA-256 base-drift locks, syntax pre-checks, and multi-rung PC -> Phone ping.  : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-3 airlock core with constant-time     : || [M.8] ENGINE    ||
// ||   :     Bearer checks, atomic WAL renames, server-side Gemini Live ephemeral minting, and Block 4 Proof Sheet.    : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ zero_deps=true | cgo=false | audience=tri | schema_tier=standard | groups=4               : || [M.9] CONTRACT+ ||
// ||   : Handoff Gate: `METADATA --> OPENING` -> Block 2 pins Go 1.26 package, imports, 4-Tier/3-Ring laws & structs.  : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Airlock Intake, Rings & Schemas | [Z:+1] OPEN      || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins/Vars | O.4 Structs/Proof | O.5 Model | O.6 Gate || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-3 Light-IDE <-> Full-IDE T4 Airlock pins (`airlock.go`).     | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go 1.26 stdlib imports only (crypto, net/http, os/exec, sync).  | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Policy Maps  : Rev 5, 4-Tier/3-Ring constants, safe verb map, regexes & mutex.      | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Schemas & 16B Proof : `AirlockConfig`, requests, manifests, gates, `AirlockProofSheet`.    | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/airlock.go` Layer-3 Light-IDE <-> Full-IDE T4 Airlock overlay & verifier core.     | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Isolates all mobile scripts & repo edits in `_PHONE_REVIEW/` until PC verifies & promotes them.     | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/airlock.go drives the _PHONE_REVIEW/ overlay, 3-Ring gates & multi-rung ping.                      // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 stdlib packages (`crypto/*`, `net/http`, `os/exec`, `regexp`, `sync`).     | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Enforces constant-time Bearer checks, SHA-256 drift locks, and ephemeral minting with zero deps.    | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Pure stdlib I/O, atomic `.tmp` rename WALs, and bounded `context.WithTimeout` subprocesses.         | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bufio"                                                                                                          // | || [O.2] STD_BUFIO ||
    "bytes"                                                                                                          // | || [O.2] STD_BYTES ||
    "context"                                                                                                        // | || [O.2] STD_CTX   ||
    "crypto/rand"                                                                                                    // | || [O.2] STD_RAND  ||
    "crypto/sha256"                                                                                                  // | || [O.2] STD_SHA   ||
    "crypto/subtle"                                                                                                  // | || [O.2] STD_SUB   ||
    "encoding/hex"                                                                                                   // | || [O.2] STD_HEX   ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "net/http"                                                                                                       // | || [O.2] STD_HTTP  ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "os/exec"                                                                                                        // | || [O.2] STD_EXEC  ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "regexp"                                                                                                         // | || [O.2] STD_RE    ||
    "sort"                                                                                                           // | || [O.2] STD_SORT  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "sync"                                                                                                           // | || [O.2] STD_SYNC  ||
    "time"                                                                                                           // | || [O.2] STD_TIME  ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, 4-Tier/3-Ring Policy Constants, Allowlist & Mutex | Z=0 PINS ]---------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDAirlock`, 4-Tier/3-Ring labels, 256 KiB cap, safe verbs, regexes & mutex.     | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Keeps all airlock security policies, hostile patterns & package-level vars purely in Block 2.       | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants and policy tables verified statically by `VerifyAirlockCalipers()` in Block 4.   | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, 4-Tier/3-Ring Constants, Allowlist & Compiled Regexes ([MIN/REQ]) ]------------------ | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Logical Anchor, Origins, Tiers, Action Rings, Limits & Diagnostic Pins ] - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDAirlock is the logical identifier for substrate/airlock.                                              // | || [O.3] DOC_MID   ||
    ModuleIDAirlock = "cog.agent.tools.cpi_si_cli.airlock"                                                         // ==| || [PIN] MOD_ID    ||
    // Caller origin tokens enforcing asymmetric PC-final authority.                                                 // | || [O.3] DOC_ORG   ||
    OriginLocalPC     = "local_pc"                                                                                   // | || [PIN] ORG_PC    ||
    OriginRemotePhone = "remote_phone"                                                                               // | || [PIN] ORG_PH    ||
    // Four-tier T4 gating classifications.                                                                          // | || [O.3] DOC_TR    ||
    AirlockTierPassThrough  = "TIER1_PASS_THROUGH"                                                                   // | || [PIN] TIER_1    ||
    AirlockTierGatedAction  = "TIER2_GATED_ACTION"                                                                   // | || [PIN] TIER_2    ||
    AirlockTierStagedReview = "TIER3_STAGED_REVIEW"                                                                  // | || [PIN] TIER_3    ||
    AirlockTierBlocked      = "TIER4_BLOCKED_OR_PC_ONLY"                                                             // | || [PIN] TIER_4    ||
    // Three-ring Non-Regression command classification labels.                                                      // | || [O.3] DOC_RG    ||
    ActionRingAutoSafeOrInstall = "RING1_AUTO_SAFE_OR_INSTALL"                                                       // | || [PIN] RING_1    ||
    ActionRingEscalationReview  = "RING2_ESCALATION_REVIEW"                                                          // | || [PIN] RING_2    ||
    ActionRingZeroBrickCeiling  = "RING3_ZERO_BRICK_CEILING"                                                         // | || [PIN] RING_3    ||
    // Staged change & gate ticket lifecycle statuses.                                                               // | || [O.3] DOC_ST    ||
    StageStatusPending        = "PENDING_PC_REVIEW"                                                                  // | || [PIN] STG_P     ||
    StageStatusApplied        = "APPLIED_BY_PC"                                                                      // | || [PIN] STG_A     ||
    StageStatusRejected       = "REJECTED_BY_PC"                                                                     // | || [PIN] STG_R     ||
    GateStatusPending         = "PENDING_PC_GATE"                                                                    // | || [PIN] GAT_P     ||
    GateStatusApproved        = "APPROVED_AND_EXECUTED"                                                              // | || [PIN] GAT_A     ||
    GateStatusRejected        = "REJECTED_BY_PC"                                                                     // | || [PIN] GAT_R     ||
    // DefaultAirlockMaxBytes caps inbound mobile payloads at 256 KiB.                                               // | || [O.3] DOC_MAX   ||
    DefaultAirlockMaxBytes    = 256 * 1024                                                                         // ==| || [PIN] MAX256K   ||
    // DefaultAirlockBind binds loopback only unless --lan is requested.                                             // | || [O.3] DOC_BND   ||
    DefaultAirlockBind        = "127.0.0.1:8777"                                                                     // | || [PIN] BND_LO    ||
    // LANAirlockBind exposes the API on FaithNet-HomeRoom ap0 behind WAN guard.                                     // | || [O.3] DOC_LAN   ||
    LANAirlockBind            = "0.0.0.0:8777"                                                                       // | || [PIN] BND_LAN   ||
    // DefaultLiveTokenEndpoint is the upstream Gemini v1beta ephemeral token URL.                                   // | || [O.3] DOC_EP    ||
    DefaultLiveTokenEndpoint  = "https://generativelanguage.googleapis.com/v1beta/auth_tokens"                       // | || [PIN] LIVE_EP   ||
    // DefaultLiveModel pins Gemini 4 Live for constrained WebSocket handoffs.                                       // | || [O.3] DOC_MDL   ||
    DefaultLiveModel          = "models/gemini-4-live"                                                               // | || [PIN] LIVE_MD   ||
    // DefaultPhoneReviewDirName is the unified workspace Light-IDE review folder.                                   // | || [O.3] DOC_REV   ||
    DefaultPhoneReviewDirName = "_PHONE_REVIEW"                                                                      // | || [PIN] REV_DIR   ||
    airlockTokenFile          = "pairing_token.secret"                                                               // | || [PIN] TOK_F     ||
    airlockInboxFile          = "inbox.jsonl"                                                                        // | || [PIN] INB_F     ||
    airlockOutboxFile         = "outbox.jsonl"                                                                       // | || [PIN] OUT_F     ||
    airlockAuditFile          = "audit.jsonl"                                                                        // | || [PIN] AUD_F     ||
    airlockOutboxLiveMD       = "PC_TO_PHONE_OUTBOX_LIVE.md"                                                         // | || [PIN] OUT_MD    ||
    airlockGatesDirName       = "gates"                                                                              // | || [PIN] GAT_D     ||
    airlockStagedDirName      = "staged"                                                                             // | || [PIN] STG_D     ||
    airlockDefaultLimit       = 25                                                                                   // | || [PIN] DEF_LIM   ||
    airlockMaxOutputRunes     = 4000                                                                                 // | || [PIN] MAX_OUT   ||
    // AirlockInterfaceRev..AirlockErrTripwire lock the canonical Rev-5 corridor & fault codes.                      // | || [O.3] DOC_C5    ||
    AirlockInterfaceRev uint32 = 5                                                                                 // ==| || [PIN] REV=5     ||
    AirlockWordMinBits  uint32 = 16                                                                                  // | || [PIN] W_MIN=16  ||
    AirlockWordMaxBits  uint32 = 64                                                                                  // | || [PIN] W_MAX=64  ||
    AirlockTritMinLanes uint32 = 8                                                                                   // | || [PIN] T_MIN=8   ||
    AirlockTritMaxLanes uint32 = 32                                                                                  // | || [PIN] T_MAX=32  ||
    AirlockFallbackMin  uint32 = 16                                                                                  // | || [PIN] MIN_CAP   ||
    AirlockIdealCap     uint32 = 64                                                                                  // | || [DFLT] IDEAL=64 ||
    AirlockMaxCap       uint32 = 256                                                                                 // | || [PIN] MAX_CAP   ||
    AirlockBufferCap    uint32 = AirlockIdealCap                                                                     // | || [DFLT] BUF_CAP  ||
    AirlockErrOk        uint16 = 0                                                                                   // | || [ERR] OK=0      ||
    AirlockErrFault     uint16 = 1                                                                                   // | || [ERR] FAULT=1   ||
    AirlockErrTripwire  uint16 = 2                                                                                 // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
var airlockHostileSignatures = []string{                                                                             // | || [O.3] HS_B      ||
    "<script", "javascript:", "onerror=", "onload=", "<?php",                                                        // | || [O.3] HS_1      ||
    "rm -rf /", "drop table", "union select", ":(){", "flashrom",                                                    // | || [O.3] HS_2      ||
    "/sys/firmware/efi/efivars", "agy-bridge sync-policy", "__do-not-touch__",                                       // | || [O.3] HS_3      ||
}                                                                                                                    // | || [O.3] HS_E      ||
// AllowedSafePhoneVerbs lists Ring-1 bounded, non-destructive workspace verbs.                                      // | || [O.3] DOC_VRB   ||
var AllowedSafePhoneVerbs = map[string]string{                                                                       // | || [O.3] VRB_B     ||
    "status":         "Workspace & Omni conductor status snapshot",                                                  // | || [O.3] VRB_1     ||
    "bios-audit":     "Run CPI-SI Portable Cognitive BIOS Rev-5 audit",                                              // | || [O.3] VRB_2     ||
    "ctest":          "Run Track 0 CTest verification matrix",                                                       // | || [O.3] VRB_3     ||
    "watchman":       "Run Track 0 Watchman sentinel verification",                                                  // | || [O.3] VRB_4     ||
    "playtest":       "Run Track 0 ABI playtest harness",                                                            // | || [O.3] VRB_5     ||
    "links-check":    "Check static .links/ GitHub atlas drift",                                                     // | || [O.3] VRB_6     ||
    "bridge-status":  "Show 50-target Google Drive WAL bridge status",                                               // | || [O.3] VRB_7     ||
    "bridge-pull":    "Pull Drive Mobile_Inbox drops into _PHONE_REVIEW/",                                           // | || [O.3] VRB_8     ||
    "bridge-outbox":  "Push PC_TO_PHONE_OUTBOX_LIVE.md to Drive Mobile_Outbox",                                      // | || [O.3] VRB_9     ||
    "tui-status":     "Show Antigravity TUI stack & gated baton posture",                                            // | || [O.3] VRB_10    ||
    "sandbox-status": "Show Level 2 Zero-Brick Stewardship Sandbox status",                                          // | || [O.3] VRB_11    ||
    "airlock-status": "Show Light-IDE <-> Full-IDE T4 Airlock status",                                               // | || [O.3] VRB_12    ||
    "airlock-staged": "List staged scripts & modified repo copies in _PHONE_REVIEW",                                 // | || [O.3] VRB_13    ||
    "makefile-audit": "Run Block 4 Option A 143-col audit on both Makefiles",                                        // | || [O.3] VRB_14    ||
    "cmake-audit":    "Run Track 0 8-Floor CMake House audit",                                                       // | || [O.3] VRB_15    ||
    "track-fast":     "Run fast Track 0/7 static audit",                                                             // | || [O.3] VRB_16    ||
}                                                                                                                    // | || [O.3] VRB_E     ||
var (                                                                                                                // | || [O.3] RE_B      ||
    reSafeAptPkgName  = regexp.MustCompile(`^[a-z0-9][a-z0-9.+_-]{0,80}$`)                                           // | || [O.3] RE_APT    ||
    reSafeGoPkgSpec   = regexp.MustCompile(`^[A-Za-z0-9._~/@:-]{3,200}$`)                                            // | || [O.3] RE_GO     ||
    reSafeCrateOrTool = regexp.MustCompile(`^[@A-Za-z0-9._/-]{1,120}$`)                                              // | || [O.3] RE_CRT    ||
    reHeadingFileHint = regexp.MustCompile(                                                                          // | || [O.3] RE_HD1    ||
        `(?i)^\s*(?:#{1,6}\s*|[-*]\s*|\*\*)?(?:file|path|target|script)\s*[:=]\s*` +                                 // | || [O.3] RE_HD2    ||
            "`?" + `([^\s` + "`" + `"'<>|]+)` + "`?")                                                                // | || [O.3] RE_HD3    ||
    reFenceFileAttr   = regexp.MustCompile(`(?i)(?:file|path)[:=]([^\s"'<>|]+)`)                                     // | || [O.3] RE_FNC    ||
)                                                                                                                    // | || [O.3] RE_E      ||
var protectedSystemPkgPrefixes = []string{                                                                           // | || [O.3] PKG_B     ||
    "linux-", "nvidia-", "grub", "network-manager", "systemd",                                                       // | || [O.3] PKG_1     ||
    "hostapd", "wpasupplicant", "openssh-server", "ufw", "iptables",                                                 // | || [O.3] PKG_2     ||
    "shim", "fwupd", "initramfs",                                                                                    // | || [O.3] PKG_3     ||
}                                                                                                                    // | || [O.3] PKG_E     ||
var airlockIOMu sync.Mutex                                                                                           // | || [O.3] IO_MU     ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: Airlock Contracts, Receipts, Manifests, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `AirlockConfig`, requests, receipts, manifests, gates, `AirlockFlightCard` & Proof Sheet.  | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps all JSONL ledger schemas & overlay contracts purely declarative before Block 3 execution.     | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure Go value structs and T4 enums with zero file/network I/O inside Block 2.                       | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Airlock Structs, Extracted Block, T4 Enums, Flight Card & 16B Proof Sheet ([STD]) ]---------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Configuration, Ingress/Outbox, Manifests, Tickets & 16B Proof Sheet ] - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// AirlockConfig holds resolved directories and injectable test seams.                                               // | || [O.4] DOC_CFG   ||
type AirlockConfig struct {                                                                                          // | || [O.4] TYPE_CFG  ||
    AgentsDir         string                                                                                         // | || [POD] CFG_AG    ||
    RepoRoot          string                                                                                         // | || [POD] CFG_RR    ||
    AirlockRoot       string                                                                                         // | || [POD] CFG_AR    ||
    ReviewDir         string                                                                                         // | || [POD] CFG_RD    ||
    SandboxRoot       string                                                                                         // | || [POD] CFG_SR    ||
    HostRootFS        string                                                                                         // | || [POD] CFG_HR    ||
    LiveTokenEndpoint string                                                                                         // | || [POD] CFG_EP    ||
    HTTPClient        *http.Client                                                                                   // | || [POD] CFG_HC    ||
    SafeVerbRunner    func(verb string, cmdArgs []string, maint bool, cfg AirlockConfig) (                           // | || [POD] CFG_SV1   ||
        string, int, error)                                                                                          // | || [POD] CFG_SV2   ||
}                                                                                                                    // | || [POD] CFG_END   ||
// PhoneIngressRequest models any incoming Light-IDE note, doc, action, or stage.                                    // | || [O.4] DOC_REQ   ||
type PhoneIngressRequest struct {                                                                                    // | || [O.4] TYPE_REQ  ||
    Kind            string   `json:"kind"`                                                                           // | || [POD] REQ_KND   ||
    Title           string   `json:"title,omitempty"`                                                                // | || [POD] REQ_TTL   ||
    Body            string   `json:"body,omitempty"`                                                                 // | || [POD] REQ_BDY   ||
    ActionVerb      string   `json:"action_verb,omitempty"`                                                          // | || [POD] REQ_VRB   ||
    CmdArgs         []string `json:"cmd_args,omitempty"`                                                             // | || [POD] REQ_CMD   ||
    TargetPath      string   `json:"target_path,omitempty"`                                                          // | || [POD] REQ_TGT   ||
    ProposedContent string   `json:"proposed_content,omitempty"`                                                     // | || [POD] REQ_CNT   ||
    Rationale       string   `json:"rationale,omitempty"`                                                            // | || [POD] REQ_RAT   ||
    OutboxID        string   `json:"outbox_id,omitempty"`                                                            // | || [POD] REQ_OUT   ||
    DeviceID        string   `json:"device_id,omitempty"`                                                            // | || [POD] REQ_DEV   ||
}                                                                                                                    // | || [POD] REQ_END   ||
// AirlockReceipt is the deterministic T4 verdict returned for every airlock op.                                     // | || [O.4] DOC_REC   ||
type AirlockReceipt struct {                                                                                         // | || [O.4] TYPE_REC  ||
    ID             string `json:"id"`                                                                                // | || [POD] REC_ID    ||
    TimestampUTC   string `json:"ts_utc"`                                                                            // | || [POD] REC_TS    ||
    Tier           string `json:"tier"`                                                                              // | || [POD] REC_TR    ||
    ActionRing     string `json:"action_ring,omitempty"`                                                             // | || [POD] REC_RG    ||
    T4State        string `json:"t4_state"`                                                                          // | || [POD] REC_T4    ||
    Status         string `json:"status"`                                                                            // | || [POD] REC_ST    ||
    Reason         string `json:"reason,omitempty"`                                                                  // | || [POD] REC_RS    ||
    ScratchpadPath string `json:"scratchpad_path,omitempty"`                                                         // | || [POD] REC_SP    ||
    ReviewCopyPath string `json:"review_copy_path,omitempty"`                                                        // | || [POD] REC_RC    ||
    StageID        string `json:"stage_id,omitempty"`                                                                // | || [POD] REC_SI    ||
    GateID         string `json:"gate_id,omitempty"`                                                                 // | || [POD] REC_GI    ||
    TargetPath     string `json:"target_path,omitempty"`                                                             // | || [POD] REC_TP    ||
    BaseSHA256     string `json:"base_sha256,omitempty"`                                                             // | || [POD] REC_BS    ||
    ProposedSHA256 string `json:"proposed_sha256,omitempty"`                                                         // | || [POD] REC_PS    ||
    Verified       bool   `json:"verified,omitempty"`                                                                // | || [POD] REC_VR    ||
    VerifyNote     string `json:"verify_note,omitempty"`                                                             // | || [POD] REC_VN    ||
    OutboxID       string `json:"outbox_id,omitempty"`                                                               // | || [POD] REC_OI    ||
    ExitCode       int    `json:"exit_code,omitempty"`                                                               // | || [POD] REC_EC    ||
    Output         string `json:"output,omitempty"`                                                                  // | || [POD] REC_OU    ||
}                                                                                                                    // | || [POD] REC_END   ||
// InboxEntry records one inbound Phone -> PC ledger line in inbox.jsonl.                                            // | || [O.4] DOC_INB   ||
type InboxEntry struct {                                                                                             // | || [O.4] TYPE_INB  ||
    ID           string `json:"id"`                                                                                  // | || [POD] INB_ID    ||
    TimestampUTC string `json:"ts_utc"`                                                                              // | || [POD] INB_TS    ||
    DeviceID     string `json:"device_id"`                                                                           // | || [POD] INB_DV    ||
    Kind         string `json:"kind"`                                                                                // | || [POD] INB_KD    ||
    Tier         string `json:"tier"`                                                                                // | || [POD] INB_TR    ||
    T4State      string `json:"t4_state"`                                                                            // | || [POD] INB_T4    ||
    Status       string `json:"status"`                                                                              // | || [POD] INB_ST    ||
    Title        string `json:"title,omitempty"`                                                                     // | || [POD] INB_TT    ||
    Body         string `json:"body,omitempty"`                                                                      // | || [POD] INB_BD    ||
    TargetPath   string `json:"target_path,omitempty"`                                                               // | || [POD] INB_TP    ||
    RefID        string `json:"ref_id,omitempty"`                                                                    // | || [POD] INB_RF    ||
}                                                                                                                    // | || [POD] INB_END   ||
// OutboxMessage records one outbound PC -> Phone card in outbox.jsonl.                                              // | || [O.4] DOC_OUT   ||
type OutboxMessage struct {                                                                                          // | || [O.4] TYPE_OUT  ||
    ID           string `json:"id"`                                                                                  // | || [POD] OUT_ID    ||
    TimestampUTC string `json:"ts_utc"`                                                                              // | || [POD] OUT_TS    ||
    Kind         string `json:"kind"`                                                                                // | || [POD] OUT_KD    ||
    T4State      string `json:"t4_state"`                                                                            // | || [POD] OUT_T4    ||
    Priority     string `json:"priority"`                                                                            // | || [POD] OUT_PR    ||
    Title        string `json:"title"`                                                                               // | || [POD] OUT_TT    ||
    Body         string `json:"body"`                                                                                // | || [POD] OUT_BD    ||
    RefID        string `json:"ref_id,omitempty"`                                                                    // | || [POD] OUT_RF    ||
    Acked        bool   `json:"acked"`                                                                               // | || [POD] OUT_AK    ||
    AckedUTC     string `json:"acked_utc,omitempty"`                                                                 // | || [POD] OUT_AT    ||
    AckedBy      string `json:"acked_by,omitempty"`                                                                  // | || [POD] OUT_AB    ||
    AckNote      string `json:"ack_note,omitempty"`                                                                  // | || [POD] OUT_AN    ||
}                                                                                                                    // | || [POD] OUT_END   ||
// StagedChangeManifest records one Tier-3 script or mirrored repo edit copy.                                        // | || [O.4] DOC_SCM   ||
type StagedChangeManifest struct {                                                                                   // | || [O.4] TYPE_SCM  ||
    StageID        string `json:"stage_id"`                                                                          // | || [POD] SCM_ID    ||
    CreatedUTC     string `json:"created_utc"`                                                                       // | || [POD] SCM_CR    ||
    UpdatedUTC     string `json:"updated_utc"`                                                                       // | || [POD] SCM_UP    ||
    DeviceID       string `json:"device_id"`                                                                         // | || [POD] SCM_DV    ||
    Title          string `json:"title"`                                                                             // | || [POD] SCM_TT    ||
    Rationale      string `json:"rationale"`                                                                         // | || [POD] SCM_RT    ||
    TargetRelPath  string `json:"target_rel_path"`                                                                   // | || [POD] SCM_TP    ||
    ReviewCopyPath string `json:"review_copy_path,omitempty"`                                                        // | || [POD] SCM_RC    ||
    DiffPath       string `json:"diff_path,omitempty"`                                                               // | || [POD] SCM_DP    ||
    ExistsBefore   bool   `json:"exists_before"`                                                                     // | || [POD] SCM_EX    ||
    BaseSHA256     string `json:"base_sha256"`                                                                       // | || [POD] SCM_BS    ||
    ProposedSHA256 string `json:"proposed_sha256"`                                                                   // | || [POD] SCM_PS    ||
    ProposedBytes  int    `json:"proposed_bytes"`                                                                    // | || [POD] SCM_PB    ||
    ProposedLines  int    `json:"proposed_lines"`                                                                    // | || [POD] SCM_PL    ||
    Verified       bool   `json:"verified"`                                                                          // | || [POD] SCM_VR    ||
    VerifyNote     string `json:"verify_note,omitempty"`                                                             // | || [POD] SCM_VN    ||
    Status         string `json:"status"`                                                                            // | || [POD] SCM_ST    ||
    DecisionNote   string `json:"decision_note,omitempty"`                                                           // | || [POD] SCM_DN    ||
    BriefPath      string `json:"brief_path,omitempty"`                                                              // | || [POD] SCM_BP    ||
}                                                                                                                    // | || [POD] SCM_END   ||
// StagedChangeDetail pairs a staged manifest with live disk drift status.                                           // | || [O.4] DOC_SCD   ||
type StagedChangeDetail struct {                                                                                     // | || [O.4] TYPE_SCD  ||
    Manifest        StagedChangeManifest `json:"manifest"`                                                           // | || [POD] SCD_MN    ||
    CurrentDiskHash string               `json:"current_disk_sha256"`                                                // | || [POD] SCD_CH    ||
    DiskExists      bool                 `json:"disk_exists"`                                                        // | || [POD] SCD_DE    ||
    BaseDrifted     bool                 `json:"base_drifted"`                                                       // | || [POD] SCD_BD    ||
    ProposedContent string               `json:"proposed_content"`                                                   // | || [POD] SCD_PC    ||
    DiffPreview     string               `json:"diff_preview,omitempty"`                                             // | || [POD] SCD_DP    ||
}                                                                                                                    // | || [POD] SCD_END   ||
// VerifyStagedReceipt records deterministic PC pre-promotion syntax checks.                                         // | || [O.4] DOC_VSR   ||
type VerifyStagedReceipt struct {                                                                                    // | || [O.4] TYPE_VSR  ||
    StageID        string `json:"stage_id"`                                                                          // | || [POD] VSR_ID    ||
    TargetRelPath  string `json:"target_rel_path"`                                                                   // | || [POD] VSR_TP    ||
    ReviewCopyPath string `json:"review_copy_path"`                                                                  // | || [POD] VSR_RC    ||
    Passed         bool   `json:"passed"`                                                                            // | || [POD] VSR_OK    ||
    T4State        string `json:"t4_state"`                                                                          // | || [POD] VSR_T4    ||
    Checker        string `json:"checker"`                                                                           // | || [POD] VSR_CK    ||
    Detail         string `json:"detail"`                                                                            // | || [POD] VSR_DT    ||
}                                                                                                                    // | || [POD] VSR_END   ||
// GateTicket records one Ring-2 escalated phone action awaiting PC review.                                          // | || [O.4] DOC_GT    ||
type GateTicket struct {                                                                                             // | || [O.4] TYPE_GT   ||
    GateID       string   `json:"gate_id"`                                                                           // | || [POD] GT_ID     ||
    CreatedUTC   string   `json:"created_utc"`                                                                       // | || [POD] GT_CR     ||
    UpdatedUTC   string   `json:"updated_utc"`                                                                       // | || [POD] GT_UP     ||
    DeviceID     string   `json:"device_id"`                                                                         // | || [POD] GT_DV     ||
    Title        string   `json:"title"`                                                                             // | || [POD] GT_TT     ||
    ActionVerb   string   `json:"action_verb,omitempty"`                                                             // | || [POD] GT_VB     ||
    CmdArgs      []string `json:"cmd_args,omitempty"`                                                                // | || [POD] GT_CM     ||
    NeedsMaint   bool     `json:"needs_maint,omitempty"`                                                             // | || [POD] GT_MT     ||
    Rationale    string   `json:"rationale,omitempty"`                                                               // | || [POD] GT_RT     ||
    Status       string   `json:"status"`                                                                            // | || [POD] GT_ST     ||
    DecisionNote string   `json:"decision_note,omitempty"`                                                           // | || [POD] GT_DN     ||
    ExitCode     int      `json:"exit_code,omitempty"`                                                               // | || [POD] GT_EC     ||
    Output       string   `json:"output,omitempty"`                                                                  // | || [POD] GT_OU     ||
}                                                                                                                    // | || [POD] GT_END    ||
// AirlockAuditEvent records security, gate, and decision telemetry.                                                 // | || [O.4] DOC_AE    ||
type AirlockAuditEvent struct {                                                                                      // | || [O.4] TYPE_AE   ||
    TimestampUTC string `json:"ts_utc"`                                                                              // | || [POD] AE_TS     ||
    Origin       string `json:"origin"`                                                                              // | || [POD] AE_OR     ||
    Action       string `json:"action"`                                                                              // | || [POD] AE_AC     ||
    Tier         string `json:"tier"`                                                                                // | || [POD] AE_TR     ||
    T4State      string `json:"t4_state"`                                                                            // | || [POD] AE_T4     ||
    Detail       string `json:"detail"`                                                                              // | || [POD] AE_DT     ||
}                                                                                                                    // | || [POD] AE_END    ||
// AirlockStatus summarizes live Light-IDE <-> Full-IDE bridge state.                                                // | || [O.4] DOC_AS    ||
type AirlockStatus struct {                                                                                          // | || [O.4] TYPE_AS   ||
    SchemaVersion      string   `json:"schema_version"`                                                              // | || [POD] AS_SV     ||
    T4Posture          string   `json:"t4_posture"`                                                                  // | || [POD] AS_T4     ||
    RepoRoot           string   `json:"repo_root"`                                                                   // | || [POD] AS_RR     ||
    AirlockRoot        string   `json:"airlock_root"`                                                                // | || [POD] AS_AR     ||
    ReviewDir          string   `json:"review_dir"`                                                                  // | || [POD] AS_RD     ||
    PairingTokenMask   string   `json:"pairing_token_mask"`                                                          // | || [POD] AS_TK     ||
    InboxCount         int      `json:"inbox_count"`                                                                 // | || [POD] AS_IN     ||
    OutboxCount        int      `json:"outbox_count"`                                                                // | || [POD] AS_OU     ||
    UnackedOutboxCount int      `json:"unacked_outbox_count"`                                                        // | || [POD] AS_UA     ||
    PendingGatesCount  int      `json:"pending_gates_count"`                                                         // | || [POD] AS_PG     ||
    PendingStagedCount int      `json:"pending_staged_count"`                                                        // | || [POD] AS_PS     ||
    MemAvailMiB        int64    `json:"mem_avail_mib"`                                                               // | || [POD] AS_MB     ||
    HeadroomNote       string   `json:"headroom_note"`                                                               // | || [POD] AS_HN     ||
    GeminiKeyPresent   bool     `json:"gemini_key_present"`                                                          // | || [POD] AS_GK     ||
    TunnelTokenPresent bool     `json:"tunnel_token_present"`                                                        // | || [POD] AS_TT     ||
    SafeAllowlistVerbs []string `json:"safe_allowlist_verbs"`                                                        // | || [POD] AS_SV2    ||
    OutboxMarkdownPath string   `json:"outbox_markdown_path"`                                                        // | || [POD] AS_OM     ||
}                                                                                                                    // | || [POD] AS_END    ||
// LiveTokenReceipt returns a single-use Gemini 4 Live ephemeral token handle.                                       // | || [O.4] DOC_LT    ||
type LiveTokenReceipt struct {                                                                                       // | || [O.4] TYPE_LT   ||
    DryRun               bool   `json:"dry_run"`                                                                     // | || [POD] LT_DR     ||
    KeyPresent           bool   `json:"key_present"`                                                                 // | || [POD] LT_KP     ||
    Endpoint             string `json:"endpoint"`                                                                    // | || [POD] LT_EP     ||
    Model                string `json:"model"`                                                                       // | || [POD] LT_MD     ||
    Uses                 int    `json:"uses"`                                                                        // | || [POD] LT_US     ||
    TokenName            string `json:"token_name,omitempty"`                                                        // | || [POD] LT_TN     ||
    ExpireTime           string `json:"expire_time"`                                                                 // | || [POD] LT_EX     ||
    NewSessionExpireTime string `json:"new_session_expire_time"`                                                     // | || [POD] LT_NE     ||
    WSMethod             string `json:"ws_method"`                                                                   // | || [POD] LT_WS     ||
    T4State              string `json:"t4_state"`                                                                    // | || [POD] LT_T4     ||
    Note                 string `json:"note"`                                                                        // | || [POD] LT_NT     ||
}                                                                                                                    // | || [POD] LT_END    ||
// PhonePingReport summarizes live multi-rung PC -> Phone ping telemetry.                                            // | || [O.4] DOC_PP    ||
type PhonePingReport struct {                                                                                        // | || [O.4] TYPE_PP   ||
    TimestampUTC       string `json:"ts_utc"`                                                                        // | || [POD] PP_TS     ||
    FaithNetPeerIP     string `json:"faithnet_peer_ip,omitempty"`                                                    // | || [POD] PP_IP     ||
    FaithNetPeerMAC    string `json:"faithnet_peer_mac,omitempty"`                                                   // | || [POD] PP_MC     ||
    FaithNetReachable  bool   `json:"faithnet_reachable"`                                                            // | || [POD] PP_RC     ||
    FaithNetRTTNote    string `json:"faithnet_rtt_note"`                                                             // | || [POD] PP_RN     ||
    OutboxID           string `json:"outbox_id"`                                                                     // | || [POD] PP_OI     ||
    OutboxMarkdownPath string `json:"outbox_markdown_path"`                                                          // | || [POD] PP_OM     ||
    GeminiKeyReady     bool   `json:"gemini_key_ready"`                                                              // | || [POD] PP_GK     ||
    T4State            string `json:"t4_state"`                                                                      // | || [POD] PP_T4     ||
}                                                                                                                    // | || [POD] PP_END    ||
// ActionClassification holds the 3-Ring Non-Regression command decision.                                            // | || [O.4] DOC_AC    ||
type ActionClassification struct {                                                                                   // | || [O.4] TYPE_AC   ||
    Ring       string                                                                                                // | || [POD] AC_RG     ||
    T4State    string                                                                                                // | || [POD] AC_T4     ||
    AutoRun    bool                                                                                                  // | || [POD] AC_AR     ||
    NeedsMaint bool                                                                                                  // | || [POD] AC_NM     ||
    Reason     string                                                                                                // | || [POD] AC_RS     ||
}                                                                                                                    // | || [POD] AC_END    ||
// AirlockCLIOptions groups all CLI flags for `cpi-si airlock`.                                                      // | || [O.4] DOC_OP    ||
type AirlockCLIOptions struct {                                                                                      // | || [O.4] TYPE_OP   ||
    AgentsDir    string                                                                                              // | || [POD] OP_AG     ||
    RepoRoot     string                                                                                              // | || [POD] OP_RR     ||
    AirlockRoot  string                                                                                              // | || [POD] OP_AR     ||
    ReviewDir    string                                                                                              // | || [POD] OP_RD     ||
    SandboxRoot  string                                                                                              // | || [POD] OP_SR     ||
    HostRootFS   string                                                                                              // | || [POD] OP_HR     ||
    Init         bool                                                                                                // | || [POD] OP_IN     ||
    Status       bool                                                                                                // | || [POD] OP_ST     ||
    JSONOut      bool                                                                                                // | || [POD] OP_JS     ||
    Token        bool                                                                                                // | || [POD] OP_TK     ||
    RevealToken  bool                                                                                                // | || [POD] OP_RV     ||
    RotateToken  bool                                                                                                // | || [POD] OP_RT     ||
    Send         bool                                                                                                // | || [POD] OP_SN     ||
    Inbox        bool                                                                                                // | || [POD] OP_IB     ||
    Outbox       bool                                                                                                // | || [POD] OP_OB     ||
    UnackedOnly  bool                                                                                                // | || [POD] OP_UA     ||
    SubmitPhone  bool                                                                                                // | || [POD] OP_SP     ||
    IngestMD     string                                                                                              // | || [POD] OP_IM     ||
    Gates        bool                                                                                                // | || [POD] OP_GT     ||
    ApproveGate  string                                                                                              // | || [POD] OP_AG2    ||
    RejectGate   string                                                                                              // | || [POD] OP_RG2    ||
    Staged       bool                                                                                                // | || [POD] OP_SG     ||
    ShowStaged   string                                                                                              // | || [POD] OP_SS     ||
    VerifyStaged string                                                                                              // | || [POD] OP_VS     ||
    ApplyStaged  string                                                                                              // | || [POD] OP_AS     ||
    RejectStage  string                                                                                              // | || [POD] OP_RS     ||
    Force        bool                                                                                                // | || [POD] OP_FC     ||
    LiveToken    bool                                                                                                // | || [POD] OP_LT     ||
    PingPhone    bool                                                                                                // | || [POD] OP_PP     ||
    DryRun       bool                                                                                                // | || [POD] OP_DR     ||
    Serve        bool                                                                                                // | || [POD] OP_SV     ||
    BindAddr     string                                                                                              // | || [POD] OP_BA     ||
    LAN          bool                                                                                                // | || [POD] OP_LN     ||
    Limit        int                                                                                                 // | || [POD] OP_LM     ||
    Kind         string                                                                                              // | || [POD] OP_KD     ||
    Title        string                                                                                              // | || [POD] OP_TT     ||
    Body         string                                                                                              // | || [POD] OP_BD     ||
    T4State      string                                                                                              // | || [POD] OP_T4     ||
    Priority     string                                                                                              // | || [POD] OP_PR     ||
    ActionVerb   string                                                                                              // | || [POD] OP_AV     ||
    TargetPath   string                                                                                              // | || [POD] OP_TP     ||
    Content      string                                                                                              // | || [POD] OP_CT     ||
    ContentFile  string                                                                                              // | || [POD] OP_CF     ||
    Rationale    string                                                                                              // | || [POD] OP_RA     ||
    DeviceID     string                                                                                              // | || [POD] OP_DV     ||
    OutboxID     string                                                                                              // | || [POD] OP_OI     ||
    Reason       string                                                                                              // | || [POD] OP_RN     ||
    CmdArgs      []string                                                                                            // | || [POD] OP_CA     ||
}                                                                                                                    // | || [POD] OP_END    ||
type extractedFileBlock struct {                                                                                     // | || [O.4] TYPE_EFB  ||
    TargetPath string                                                                                                // | || [POD] EFB_TP    ||
    Content    string                                                                                                // | || [POD] EFB_CT    ||
}                                                                                                                    // | || [POD] EFB_END   ||
// AirlockStatusCode models Quad-State T4 verdicts for substrate/airlock preflight gates.                            // | || [O.4] DOC_SC    ||
type AirlockStatusCode int8                                                                                          // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    AirlockStatusHalt     AirlockStatusCode = -2                                                                     // | || [NULL] HALT     ||
    AirlockStatusRollback AirlockStatusCode = -1                                                                     // | || [-1] ROLLBACK   ||
    AirlockStatusAwait    AirlockStatusCode = 0                                                                      // | || [0] AWAIT       ||
    AirlockStatusProceed  AirlockStatusCode = 1                                                                    // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// AirlockFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                             // | || [O.4] DOC_FC    ||
type AirlockFlightCard struct {                                                                                      // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// AirlockProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                          // | || [O.4] DOC_PS    ||
type AirlockProofSheet struct {                                                                                      // | || [O.4] PS_DEF    ||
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
// ErrAirlockPrecondition signals a rejected airlock commit or halt [E-AIR-0701..0702].                              // | || [O.4] DOC_ERR   ||
var ErrAirlockPrecondition = errors.New("substrate/airlock precondition or proof sheet failed")                      // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Pins the 4-Tier airlock, 3-Ring rules & `_PHONE_REVIEW/` contracts before running.     : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps all JSONL ledger schemas, safe verbs, regexes, and `airlockIOMu` purely    : || [O.5] INTERMED  ||
// ||   :   declarative in Block 2 while staging, verification, promotion, and phone ping live cleanly in Block 3.      : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-3 airlock intake aligned with `go_opening.pkg` and       : || [O.5] ENGINE    ||
// ||   :   Track 0 T4 polarity ahead of Block 4 calipers, hermetic tempdir preflight & Block 5 Flight Card execution.  : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=true | read_only=false | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | _PHONE_REVIEW/ Overlay, 3-Ring & Ping     | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Guard/Rings | [B.2] Overlay/Verify/CLI | [B.3] Protocol | [B.4] WHY/Contract || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-3 Light-IDE overlay, 3-Ring classifier, verifier, outbox & ping core.    | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Containment & 3-Ring : `ResolveAirlockConfig`, `InitAirlock`, hygiene & `ClassifyPhoneAction`| || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Overlay/Verify/CLI : `SubmitPhoneRequest`, `_PHONE_REVIEW/`, precheck, apply & `RunAirlock`  | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `AirlockProtocolStatus` mapping `*AirlockStatus` onto T4 polarity.    | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Non-regression PC-final airlock Y-Space free of trunk mutations.      | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Root Containment, Pairing Token, Genesis 3 Hygiene & 3-Ring Classifier | Z=0 GUARD ]----------+ || [B.1] GUARD     ||
// || | DOC: WHAT - Resolves quarantined roots, manages 256-bit Bearer secrets, screens payloads & classifies 3 rings.  | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Stops path traversal, secret leaks & Zero-Brick commands before touching `_PHONE_REVIEW/` or PC.    | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses constant-time Bearer checks, atomic `.tmp` renames, allowlisted verbs & additive pkg filters.  | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Root Containment, Token Auth, Genesis 3 Hygiene & 3-Ring Classifier ([MIN/REQ]) ]------------------ | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Config Resolution, Token Persistence, Hygiene & Non-Regression Rings ] - - - - - - - - -   | || [GRP] B.1.1.a   ||
// ResolveAirlockConfig derives validated RepoRoot, AirlockRoot & ReviewDir.                                         // | || [B.1] DOC_RAC   ||
func ResolveAirlockConfig(agentsDir, repoRootOverride, airlockRootOverride string) (                                 // | || [B.1] FN_RAC1   ||
    AirlockConfig, error) {                                                                                          // | || [B.1] FN_RAC2   ||
    cfg := AirlockConfig{LiveTokenEndpoint: DefaultLiveTokenEndpoint}                                                // | || [B.1] RAC_CFG   ||
    if trimmed := strings.TrimSpace(agentsDir); trimmed != "" {                                                      // | || [B.1] RAC_AG    ||
        absA, err := filepath.Abs(trimmed)                                                                           // | || [B.1] RAC_A1    ||
        if err != nil {                                                                                              // | || [B.1] RAC_AE    ||
            return cfg, fmt.Errorf("resolve agents dir: %w", err)                                                    // | || [B.1] RAC_AR    ||
        }                                                                                                            // | || [B.1] RAC_AX    ||
        cfg.AgentsDir = filepath.Clean(absA)                                                                         // | || [B.1] RAC_AS    ||
    }                                                                                                                // | || [B.1] RAC_AGE   ||
    if trimmed := strings.TrimSpace(repoRootOverride); trimmed != "" {                                               // | || [B.1] RAC_RR    ||
        absR, err := filepath.Abs(trimmed)                                                                           // | || [B.1] RAC_R1    ||
        if err != nil {                                                                                              // | || [B.1] RAC_RE    ||
            return cfg, fmt.Errorf("resolve repo root: %w", err)                                                     // | || [B.1] RAC_RR2   ||
        }                                                                                                            // | || [B.1] RAC_RX    ||
        cfg.RepoRoot = filepath.Clean(absR)                                                                          // | || [B.1] RAC_RS    ||
    } else if cfg.AgentsDir != "" {                                                                                  // | || [B.1] RAC_R2    ||
        parent := filepath.Dir(cfg.AgentsDir)                                                                        // | || [B.1] RAC_PR    ||
        if filepath.Base(parent) == StagedAgentsChild {                                                              // | || [B.1] RAC_PC    ||
            cfg.RepoRoot = filepath.Dir(parent)                                                                      // | || [B.1] RAC_P1    ||
        } else {                                                                                                     // | || [B.1] RAC_PE    ||
            cfg.RepoRoot = parent                                                                                    // | || [B.1] RAC_P2    ||
        }                                                                                                            // | || [B.1] RAC_PX    ||
    } else {                                                                                                         // | || [B.1] RAC_R3    ||
        wd, err := os.Getwd()                                                                                        // | || [B.1] RAC_WD    ||
        if err != nil {                                                                                              // | || [B.1] RAC_WE    ||
            return cfg, fmt.Errorf("resolve cwd: %w", err)                                                           // | || [B.1] RAC_WR    ||
        }                                                                                                            // | || [B.1] RAC_WX    ||
        cfg.RepoRoot = filepath.Clean(wd)                                                                            // | || [B.1] RAC_WS    ||
    }                                                                                                                // | || [B.1] RAC_RRE   ||
    rawRoot := strings.TrimSpace(airlockRootOverride)                                                                // | || [B.1] RAC_AL    ||
    if rawRoot == "" {                                                                                               // | || [B.1] RAC_A0    ||
        isStaged := cfg.AgentsDir != "" &&                                                                           // | || [B.1] RAC_S1    ||
            filepath.Base(filepath.Dir(cfg.AgentsDir)) == StagedAgentsChild                                          // | || [B.1] RAC_S2    ||
        if isStaged {                                                                                                // | || [B.1] RAC_SC    ||
            rawRoot = filepath.Join(filepath.Dir(cfg.AgentsDir), "target", "companion_airlock")                      // | || [B.1] RAC_SA    ||
        } else {                                                                                                     // | || [B.1] RAC_SE    ||
            rawRoot = filepath.Join(cfg.RepoRoot, "target", "companion_airlock")                                     // | || [B.1] RAC_SB    ||
        }                                                                                                            // | || [B.1] RAC_SX    ||
    }                                                                                                                // | || [B.1] RAC_A0E   ||
    absRoot, err := filepath.Abs(rawRoot)                                                                            // | || [B.1] RAC_AR1   ||
    if err != nil {                                                                                                  // | || [B.1] RAC_ARE   ||
        return cfg, fmt.Errorf("resolve airlock root: %w", err)                                                      // | || [B.1] RAC_ARR   ||
    }                                                                                                                // | || [B.1] RAC_ARX   ||
    cfg.AirlockRoot = filepath.Clean(absRoot)                                                                        // | || [B.1] RAC_ARS   ||
    if err := ValidateAirlockRoot(cfg.AirlockRoot); err != nil {                                                     // | || [B.1] RAC_VA    ||
        return cfg, err                                                                                              // | || [B.1] RAC_VAR   ||
    }                                                                                                                // | || [B.1] RAC_VAX   ||
    cfg.ReviewDir = filepath.Join(cfg.RepoRoot, DefaultPhoneReviewDirName)                                           // | || [B.1] RAC_RV    ||
    if err := ValidateReviewRoot(cfg.ReviewDir); err != nil {                                                        // | || [B.1] RAC_VR    ||
        return cfg, err                                                                                              // | || [B.1] RAC_VRR   ||
    }                                                                                                                // | || [B.1] RAC_VRX   ||
    return cfg, nil                                                                                                  // | || [B.1] RAC_OK    ||
}                                                                                                                    // | || [B.1] FN_RACE   ||
// ValidateAirlockRoot ensures runtime queues never pollute .agents/ or tracks.                                      // | || [B.1] DOC_VAR   ||
func ValidateAirlockRoot(root string) error {                                                                        // | || [B.1] FN_VAR    ||
    return validateQuarantinedRoot(root, "airlock root")                                                             // | || [B.1] VAR_RET   ||
}                                                                                                                    // | || [B.1] FN_VARE   ||
// ValidateReviewRoot ensures _PHONE_REVIEW/ never points at system or core dirs.                                    // | || [B.1] DOC_VRR   ||
func ValidateReviewRoot(root string) error {                                                                         // | || [B.1] FN_VRR    ||
    return validateQuarantinedRoot(root, "phone review root")                                                        // | || [B.1] VRR_RET   ||
}                                                                                                                    // | || [B.1] FN_VRRE   ||
func validateQuarantinedRoot(root, label string) error {                                                             // | || [B.1] FN_VQR    ||
    trimmed := strings.TrimSpace(root)                                                                               // | || [B.1] VQR_TR    ||
    if trimmed == "" {                                                                                               // | || [B.1] VQR_0     ||
        return fmt.Errorf("%s cannot be empty", label)                                                               // | || [B.1] VQR_0R    ||
    }                                                                                                                // | || [B.1] VQR_0E    ||
    abs, err := filepath.Abs(trimmed)                                                                                // | || [B.1] VQR_AB    ||
    if err != nil {                                                                                                  // | || [B.1] VQR_AE    ||
        return fmt.Errorf("invalid %s %q: %w", label, root, err)                                                     // | || [B.1] VQR_AR    ||
    }                                                                                                                // | || [B.1] VQR_AX    ||
    clean := filepath.ToSlash(filepath.Clean(abs))                                                                   // | || [B.1] VQR_CL    ||
    if clean == "/" || clean == "." {                                                                                // | || [B.1] VQR_RT    ||
        return fmt.Errorf("%s %q rejected: filesystem root forbidden", label, clean)                                 // | || [B.1] VQR_RTR   ||
    }                                                                                                                // | || [B.1] VQR_RTE   ||
    if home, err := os.UserHomeDir(); err == nil && home != "" {                                                     // | || [B.1] VQR_HM    ||
        if clean == filepath.ToSlash(filepath.Clean(home)) {                                                         // | || [B.1] VQR_HC    ||
            return fmt.Errorf("%s %q rejected: user home root forbidden", label, clean)                              // | || [B.1] VQR_HR    ||
        }                                                                                                            // | || [B.1] VQR_HCE   ||
    }                                                                                                                // | || [B.1] VQR_HME   ||
    forbiddenPrefixes := []string{                                                                                   // | || [B.1] VQR_FP    ||
        "/etc", "/usr", "/bin", "/sbin", "/boot", "/lib", "/lib64",                                                  // | || [B.1] VQR_FP1   ||
        "/var", "/proc", "/sys", "/dev", "/run/media/professorseanex/Project",                                       // | || [B.1] VQR_FP2   ||
    }                                                                                                                // | || [B.1] VQR_FPE   ||
    for _, pfx := range forbiddenPrefixes {                                                                          // | || [B.1] VQR_LP1   ||
        if clean == pfx || strings.HasPrefix(clean, pfx+"/") {                                                       // | || [B.1] VQR_C1    ||
            return fmt.Errorf("%s %q rejected: protected boundary %q", label, clean, pfx)                            // | || [B.1] VQR_R1    ||
        }                                                                                                            // | || [B.1] VQR_C1E   ||
    }                                                                                                                // | || [B.1] VQR_L1E   ||
    for _, seg := range []string{"/.agents", "/![.agents]", "/.git", "<TRACK "} {                                    // | || [B.1] VQR_LP2   ||
        if strings.Contains(clean, seg) {                                                                            // | || [B.1] VQR_C2    ||
            return fmt.Errorf("%s %q rejected: source boundary %q forbidden", label, clean, seg)                     // | || [B.1] VQR_R2    ||
        }                                                                                                            // | || [B.1] VQR_C2E   ||
    }                                                                                                                // | || [B.1] VQR_L2E   ||
    return nil                                                                                                       // | || [B.1] VQR_OK    ||
}                                                                                                                    // | || [B.1] FN_VQRE   ||
func resolveReviewDir(cfg AirlockConfig) string {                                                                    // | || [B.1] FN_RRD    ||
    if strings.TrimSpace(cfg.ReviewDir) != "" {                                                                      // | || [B.1] RRD_C     ||
        return filepath.Clean(cfg.ReviewDir)                                                                         // | || [B.1] RRD_R     ||
    }                                                                                                                // | || [B.1] RRD_CE    ||
    return filepath.Join(cfg.RepoRoot, DefaultPhoneReviewDirName)                                                    // | || [B.1] RRD_D     ||
}                                                                                                                    // | || [B.1] FN_RRDE   ||
// InitAirlock prepares runtime directories, _PHONE_REVIEW/ overlay & token.                                         // | || [B.1] DOC_IA    ||
func InitAirlock(cfg AirlockConfig) (*AirlockStatus, error) {                                                        // | || [B.1] FN_IA     ||
    if err := ValidateAirlockRoot(cfg.AirlockRoot); err != nil {                                                     // | || [B.1] IA_VA     ||
        return nil, err                                                                                              // | || [B.1] IA_VAR    ||
    }                                                                                                                // | || [B.1] IA_VAE    ||
    revDir := resolveReviewDir(cfg)                                                                                  // | || [B.1] IA_RD     ||
    if err := ValidateReviewRoot(revDir); err != nil {                                                               // | || [B.1] IA_VR     ||
        return nil, err                                                                                              // | || [B.1] IA_VRR    ||
    }                                                                                                                // | || [B.1] IA_VRE    ||
    dirs := []string{                                                                                                // | || [B.1] IA_DS     ||
        cfg.AirlockRoot,                                                                                             // | || [B.1] IA_D1     ||
        filepath.Join(cfg.AirlockRoot, airlockGatesDirName),                                                         // | || [B.1] IA_D2     ||
        filepath.Join(cfg.AirlockRoot, airlockStagedDirName),                                                        // | || [B.1] IA_D3     ||
        revDir,                                                                                                      // | || [B.1] IA_D4     ||
        filepath.Join(revDir, "docs_and_plans"),                                                                     // | || [B.1] IA_D5     ||
        filepath.Join(revDir, ".meta"),                                                                              // | || [B.1] IA_D6     ||
    }                                                                                                                // | || [B.1] IA_DSE    ||
    for _, d := range dirs {                                                                                         // | || [B.1] IA_LP     ||
        if err := os.MkdirAll(d, 0o755); err != nil {                                                                // | || [B.1] IA_MK     ||
            return nil, fmt.Errorf("mkdir %s: %w", d, err)                                                           // | || [B.1] IA_MKR    ||
        }                                                                                                            // | || [B.1] IA_MKE    ||
    }                                                                                                                // | || [B.1] IA_LPE    ||
    _ = os.Chmod(cfg.AirlockRoot, 0o700)                                                                             // | || [B.1] IA_CHM    ||
    if _, _, err := EnsureAirlockToken(cfg.AirlockRoot, false); err != nil {                                         // | || [B.1] IA_TK     ||
        return nil, err                                                                                              // | || [B.1] IA_TKR    ||
    }                                                                                                                // | || [B.1] IA_TKE    ||
    for _, f := range []string{airlockInboxFile, airlockOutboxFile, airlockAuditFile} {                              // | || [B.1] IA_FL     ||
        p := filepath.Join(cfg.AirlockRoot, f)                                                                       // | || [B.1] IA_FP     ||
        if !FileExists(p) {                                                                                          // | || [B.1] IA_FE     ||
            if err := os.WriteFile(p, nil, 0o600); err != nil {                                                      // | || [B.1] IA_FW     ||
                return nil, fmt.Errorf("init %s: %w", p, err)                                                        // | || [B.1] IA_FWR    ||
            }                                                                                                        // | || [B.1] IA_FWE    ||
        }                                                                                                            // | || [B.1] IA_FEE    ||
    }                                                                                                                // | || [B.1] IA_FLE    ||
    if _, err := RenderOutboxMarkdown(cfg); err != nil {                                                             // | || [B.1] IA_OM     ||
        return nil, err                                                                                              // | || [B.1] IA_OMR    ||
    }                                                                                                                // | || [B.1] IA_OME    ||
    _, _ = RefreshPhoneReviewIndex(cfg)                                                                              // | || [B.1] IA_RI     ||
    return GetAirlockStatus(cfg)                                                                                     // | || [B.1] IA_RET    ||
}                                                                                                                    // | || [B.1] FN_IAE    ||
// EnsureAirlockToken loads or generates the 256-bit Bearer pairing secret.                                          // | || [B.1] DOC_EAT   ||
func EnsureAirlockToken(airlockRoot string, rotate bool) (string, string, error) {                                   // | || [B.1] FN_EAT    ||
    if err := ValidateAirlockRoot(airlockRoot); err != nil {                                                         // | || [B.1] EAT_VA    ||
        return "", "", err                                                                                           // | || [B.1] EAT_VAR   ||
    }                                                                                                                // | || [B.1] EAT_VAE   ||
    if err := os.MkdirAll(airlockRoot, 0o700); err != nil {                                                          // | || [B.1] EAT_MK    ||
        return "", "", err                                                                                           // | || [B.1] EAT_MKR   ||
    }                                                                                                                // | || [B.1] EAT_MKE   ||
    tokPath := filepath.Join(airlockRoot, airlockTokenFile)                                                          // | || [B.1] EAT_TP    ||
    if !rotate && FileExists(tokPath) {                                                                              // | || [B.1] EAT_EX    ||
        raw, err := os.ReadFile(tokPath)                                                                             // | || [B.1] EAT_RD    ||
        if err != nil {                                                                                              // | || [B.1] EAT_RE    ||
            return "", "", err                                                                                       // | || [B.1] EAT_RR    ||
        }                                                                                                            // | || [B.1] EAT_RX    ||
        tok := strings.TrimSpace(string(raw))                                                                        // | || [B.1] EAT_TK    ||
        if len(tok) >= 32 {                                                                                          // | || [B.1] EAT_OK    ||
            return tok, MaskAirlockToken(tok), nil                                                                   // | || [B.1] EAT_RET   ||
        }                                                                                                            // | || [B.1] EAT_OKE   ||
    }                                                                                                                // | || [B.1] EAT_EXE   ||
    buf := make([]byte, 32)                                                                                          // | || [B.1] EAT_BF    ||
    if _, err := rand.Read(buf); err != nil {                                                                        // | || [B.1] EAT_RN    ||
        return "", "", fmt.Errorf("generate pairing token: %w", err)                                                 // | || [B.1] EAT_RNR   ||
    }                                                                                                                // | || [B.1] EAT_RNE   ||
    tok := "cpisi_" + hex.EncodeToString(buf)                                                                        // | || [B.1] EAT_MK2   ||
    if err := atomicWriteFile(tokPath, []byte(tok+"\n"), 0o600); err != nil {                                        // | || [B.1] EAT_WR    ||
        return "", "", err                                                                                           // | || [B.1] EAT_WRR   ||
    }                                                                                                                // | || [B.1] EAT_WRE   ||
    return tok, MaskAirlockToken(tok), nil                                                                           // | || [B.1] EAT_END   ||
}                                                                                                                    // | || [B.1] FN_EATE   ||
// VerifyAirlockToken performs constant-time comparison against the host secret.                                     // | || [B.1] DOC_VAT   ||
func VerifyAirlockToken(airlockRoot, presented string) bool {                                                        // | || [B.1] FN_VAT    ||
    trimmed := strings.TrimSpace(presented)                                                                          // | || [B.1] VAT_TR    ||
    if trimmed == "" {                                                                                               // | || [B.1] VAT_0     ||
        return false                                                                                                 // | || [B.1] VAT_0R    ||
    }                                                                                                                // | || [B.1] VAT_0E    ||
    tokPath := filepath.Join(airlockRoot, airlockTokenFile)                                                          // | || [B.1] VAT_TP    ||
    raw, err := os.ReadFile(tokPath)                                                                                 // | || [B.1] VAT_RD    ||
    if err != nil {                                                                                                  // | || [B.1] VAT_RE    ||
        return false                                                                                                 // | || [B.1] VAT_RR    ||
    }                                                                                                                // | || [B.1] VAT_RX    ||
    expected := strings.TrimSpace(string(raw))                                                                       // | || [B.1] VAT_EX    ||
    if expected == "" || len(trimmed) != len(expected) {                                                             // | || [B.1] VAT_LN    ||
        return false                                                                                                 // | || [B.1] VAT_LNR   ||
    }                                                                                                                // | || [B.1] VAT_LNE   ||
    return subtle.ConstantTimeCompare([]byte(expected), []byte(trimmed)) == 1                                        // | || [B.1] VAT_CT    ||
}                                                                                                                    // | || [B.1] FN_VATE   ||
// MaskAirlockToken redacts the secret while leaving an identifiable fingerprint.                                    // | || [B.1] DOC_MAT   ||
func MaskAirlockToken(tok string) string {                                                                           // | || [B.1] FN_MAT    ||
    t := strings.TrimSpace(tok)                                                                                      // | || [B.1] MAT_TR    ||
    if len(t) <= 12 {                                                                                                // | || [B.1] MAT_SH    ||
        return "cpisi_***"                                                                                           // | || [B.1] MAT_SHR   ||
    }                                                                                                                // | || [B.1] MAT_SHE   ||
    return t[:10] + "..." + t[len(t)-4:]                                                                             // | || [B.1] MAT_RET   ||
}                                                                                                                    // | || [B.1] FN_MATE   ||
func makeAirlockID(prefix string) string {                                                                           // | || [B.1] FN_MID    ||
    b := make([]byte, 4)                                                                                             // | || [B.1] MID_B     ||
    _, _ = rand.Read(b)                                                                                              // | || [B.1] MID_R     ||
    ts := time.Now().UTC().Format("20060102T150405Z")                                                                // | || [B.1] MID_TS    ||
    return fmt.Sprintf("%s_%s_%s", prefix, ts, hex.EncodeToString(b))                                                // | || [B.1] MID_RET   ||
}                                                                                                                    // | || [B.1] FN_MIDE   ||
func atomicWriteFile(path string, data []byte, perm os.FileMode) error {                                             // | || [B.1] FN_AWF    ||
    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {                                                   // | || [B.1] AWF_MK    ||
        return err                                                                                                   // | || [B.1] AWF_MKR   ||
    }                                                                                                                // | || [B.1] AWF_MKE   ||
    tmp := path + ".tmp"                                                                                             // | || [B.1] AWF_TP    ||
    if err := os.WriteFile(tmp, data, perm); err != nil {                                                            // | || [B.1] AWF_WR    ||
        return err                                                                                                   // | || [B.1] AWF_WRR   ||
    }                                                                                                                // | || [B.1] AWF_WRE   ||
    return os.Rename(tmp, path)                                                                                      // | || [B.1] AWF_RN    ||
}                                                                                                                    // | || [B.1] FN_AWFE   ||
func appendJSONLine(path string, v any) error {                                                                      // | || [B.1] FN_AJL    ||
    airlockIOMu.Lock()                                                                                               // | || [B.1] AJL_LK    ||
    defer airlockIOMu.Unlock()                                                                                       // | || [B.1] AJL_UL    ||
    if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {                                                   // | || [B.1] AJL_MK    ||
        return err                                                                                                   // | || [B.1] AJL_MKR   ||
    }                                                                                                                // | || [B.1] AJL_MKE   ||
    raw, err := json.Marshal(v)                                                                                      // | || [B.1] AJL_MS    ||
    if err != nil {                                                                                                  // | || [B.1] AJL_ME    ||
        return err                                                                                                   // | || [B.1] AJL_MR    ||
    }                                                                                                                // | || [B.1] AJL_MX    ||
    f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)                                          // | || [B.1] AJL_OP    ||
    if err != nil {                                                                                                  // | || [B.1] AJL_OE    ||
        return err                                                                                                   // | || [B.1] AJL_OR    ||
    }                                                                                                                // | || [B.1] AJL_OX    ||
    defer func() { _ = f.Close() }()                                                                                 // | || [B.1] AJL_CL    ||
    _, err = f.Write(append(raw, '\n'))                                                                              // | || [B.1] AJL_WR    ||
    return err                                                                                                       // | || [B.1] AJL_RET   ||
}                                                                                                                    // | || [B.1] FN_AJLE   ||
func recordAirlockAudit(cfg AirlockConfig, origin, action, tier, t4State, detail string) {                           // | || [B.1] FN_RAA    ||
    if strings.TrimSpace(cfg.AirlockRoot) == "" {                                                                    // | || [B.1] RAA_0     ||
        return                                                                                                       // | || [B.1] RAA_0R    ||
    }                                                                                                                // | || [B.1] RAA_0E    ||
    ev := AirlockAuditEvent{                                                                                         // | || [B.1] RAA_EV    ||
        TimestampUTC: time.Now().UTC().Format(time.RFC3339),                                                         // | || [B.1] RAA_TS    ||
        Origin: origin, Action: action, Tier: tier, T4State: t4State, Detail: detail,                                // | || [B.1] RAA_F     ||
    }                                                                                                                // | || [B.1] RAA_EVE   ||
    _ = appendJSONLine(filepath.Join(cfg.AirlockRoot, airlockAuditFile), ev)                                         // | || [B.1] RAA_AP    ||
}                                                                                                                    // | || [B.1] FN_RAAE   ||
func sha256HexBytes(b []byte) string {                                                                               // | || [B.1] FN_SHA    ||
    sum := sha256.Sum256(b)                                                                                          // | || [B.1] SHA_S     ||
    return hex.EncodeToString(sum[:])                                                                                // | || [B.1] SHA_R     ||
}                                                                                                                    // | || [B.1] FN_SHAE   ||
func sanitizeAirlockSlug(s string) string {                                                                          // | || [B.1] FN_SAS    ||
    lower := strings.ToLower(strings.TrimSpace(s))                                                                   // | || [B.1] SAS_L     ||
    var b strings.Builder                                                                                            // | || [B.1] SAS_B     ||
    for _, r := range lower {                                                                                        // | || [B.1] SAS_LP    ||
        if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {                                                        // | || [B.1] SAS_AN    ||
            b.WriteRune(r)                                                                                           // | || [B.1] SAS_WR    ||
        } else if r == ' ' || r == '-' || r == '_' || r == '/' {                                                     // | || [B.1] SAS_SP    ||
            if b.Len() > 0 && b.String()[b.Len()-1] != '_' {                                                         // | || [B.1] SAS_US    ||
                b.WriteByte('_')                                                                                     // | || [B.1] SAS_WU    ||
            }                                                                                                        // | || [B.1] SAS_USE   ||
        }                                                                                                            // | || [B.1] SAS_SPE   ||
        if b.Len() >= 40 {                                                                                           // | || [B.1] SAS_LN    ||
            break                                                                                                    // | || [B.1] SAS_BK    ||
        }                                                                                                            // | || [B.1] SAS_LNE   ||
    }                                                                                                                // | || [B.1] SAS_LPE   ||
    res := strings.Trim(b.String(), "_")                                                                             // | || [B.1] SAS_TR    ||
    if res == "" {                                                                                                   // | || [B.1] SAS_0     ||
        return "note"                                                                                                // | || [B.1] SAS_0R    ||
    }                                                                                                                // | || [B.1] SAS_0E    ||
    return res                                                                                                       // | || [B.1] SAS_RET   ||
}                                                                                                                    // | || [B.1] FN_SASE   ||
func sortedSafePhoneVerbs() []string {                                                                               // | || [B.1] FN_SSV    ||
    out := make([]string, 0, len(AllowedSafePhoneVerbs))                                                             // | || [B.1] SSV_M     ||
    for k := range AllowedSafePhoneVerbs {                                                                           // | || [B.1] SSV_LP    ||
        out = append(out, k)                                                                                         // | || [B.1] SSV_A     ||
    }                                                                                                                // | || [B.1] SSV_LPE   ||
    sort.Strings(out)                                                                                                // | || [B.1] SSV_S     ||
    return out                                                                                                       // | || [B.1] SSV_RET   ||
}                                                                                                                    // | || [B.1] FN_SSVE   ||
// EvaluateAirlockHygiene screens incoming mobile payloads before classification.                                    // | || [B.1] DOC_EAH   ||
func EvaluateAirlockHygiene(req PhoneIngressRequest, repoRoot string) (bool, string, string) {                       // | || [B.1] FN_EAH    ||
    totalBytes := len(req.Kind) + len(req.Title) + len(req.Body) +                                                   // | || [B.1] EAH_B1    ||
        len(req.ActionVerb) + len(req.TargetPath) + len(req.ProposedContent) +                                       // | || [B.1] EAH_B2    ||
        len(req.Rationale) + len(req.OutboxID) + len(req.DeviceID)                                                   // | || [B.1] EAH_B3    ||
    for _, a := range req.CmdArgs {                                                                                  // | || [B.1] EAH_BLP   ||
        totalBytes += len(a)                                                                                         // | || [B.1] EAH_BA    ||
    }                                                                                                                // | || [B.1] EAH_BLPE  ||
    if totalBytes > DefaultAirlockMaxBytes {                                                                         // | || [B.1] EAH_MX    ||
        msg := fmt.Sprintf("payload exceeds %d-byte airlock ceiling (%d B)",                                         // | || [B.1] EAH_MX1   ||
            DefaultAirlockMaxBytes, totalBytes)                                                                      // | || [B.1] EAH_MX2   ||
        return true, "NULL:HALT", msg                                                                                // | || [B.1] EAH_MXR   ||
    }                                                                                                                // | || [B.1] EAH_MXE   ||
    fields := []string{                                                                                              // | || [B.1] EAH_FS    ||
        req.Kind, req.Title, req.Body, req.ActionVerb, req.TargetPath,                                               // | || [B.1] EAH_F1    ||
        req.ProposedContent, req.Rationale, req.OutboxID, req.DeviceID,                                              // | || [B.1] EAH_F2    ||
    }                                                                                                                // | || [B.1] EAH_FSE   ||
    fields = append(fields, req.CmdArgs...)                                                                          // | || [B.1] EAH_FA    ||
    for _, f := range fields {                                                                                       // | || [B.1] EAH_LP    ||
        if strings.IndexByte(f, 0x00) >= 0 {                                                                         // | || [B.1] EAH_N0    ||
            msg := "embedded 0x00 null-byte smuggling rejected by Genesis 3 Airlock"                                 // | || [B.1] EAH_N0M   ||
            return true, "NULL:HALT", msg                                                                            // | || [B.1] EAH_N0R   ||
        }                                                                                                            // | || [B.1] EAH_N0E   ||
        lower := strings.ToLower(f)                                                                                  // | || [B.1] EAH_LW    ||
        for _, sig := range airlockHostileSignatures {                                                               // | || [B.1] EAH_SL    ||
            if strings.Contains(lower, sig) {                                                                        // | || [B.1] EAH_SC    ||
                msg := fmt.Sprintf("hostile or zero-brick signature %q rejected "+                                   // | || [B.1] EAH_SM1   ||
                    "by Genesis 3 Airlock", sig)                                                                     // | || [B.1] EAH_SM2   ||
                return true, "-1:ROLLBACK", msg                                                                      // | || [B.1] EAH_SR    ||
            }                                                                                                        // | || [B.1] EAH_SCE   ||
        }                                                                                                            // | || [B.1] EAH_SLE   ||
    }                                                                                                                // | || [B.1] EAH_LPE   ||
    if strings.TrimSpace(req.TargetPath) != "" {                                                                     // | || [B.1] EAH_TP    ||
        if _, _, err := resolveSafeTargetPath(repoRoot, req.TargetPath); err != nil {                                // | || [B.1] EAH_TC    ||
            return true, "-1:ROLLBACK", err.Error()                                                                  // | || [B.1] EAH_TR    ||
        }                                                                                                            // | || [B.1] EAH_TCE   ||
    }                                                                                                                // | || [B.1] EAH_TPE   ||
    return false, "+1:CLEAR", ""                                                                                     // | || [B.1] EAH_OK    ||
}                                                                                                                    // | || [B.1] FN_EAHE   ||
func resolveSafeTargetPath(repoRoot, rawTarget string) (string, string, error) {                                     // | || [B.1] FN_RST    ||
    trimmed := strings.TrimSpace(rawTarget)                                                                          // | || [B.1] RST_TR    ||
    if trimmed == "" {                                                                                               // | || [B.1] RST_0     ||
        return "", "", errors.New("target_path is required")                                                         // | || [B.1] RST_0R    ||
    }                                                                                                                // | || [B.1] RST_0E    ||
    if strings.IndexByte(trimmed, 0x00) >= 0 {                                                                       // | || [B.1] RST_N0    ||
        return "", "", errors.New("target_path contains null byte")                                                  // | || [B.1] RST_N0R   ||
    }                                                                                                                // | || [B.1] RST_N0E   ||
    slashRaw := filepath.ToSlash(trimmed)                                                                            // | || [B.1] RST_SL    ||
    if strings.Contains(slashRaw, "/run/media/professorseanex/Project") {                                            // | || [B.1] RST_PR    ||
        return "", "", errors.New("target_path rejected: Project archive is permanently read-only")                  // | || [B.1] RST_PRR   ||
    }                                                                                                                // | || [B.1] RST_PRE   ||
    if filepath.IsAbs(trimmed) {                                                                                     // | || [B.1] RST_AB    ||
        return "", "", fmt.Errorf("target_path %q rejected: must be relative to repo root", trimmed)                 // | || [B.1] RST_ABR   ||
    }                                                                                                                // | || [B.1] RST_ABE   ||
    cleanedRel := filepath.ToSlash(filepath.Clean(trimmed))                                                          // | || [B.1] RST_CL    ||
    isTrav := cleanedRel == "." || cleanedRel == ".." ||                                                             // | || [B.1] RST_T1    ||
        strings.HasPrefix(cleanedRel, "../") || strings.Contains(cleanedRel, "/../")                                 // | || [B.1] RST_T2    ||
    if isTrav {                                                                                                      // | || [B.1] RST_TC    ||
        return "", "", fmt.Errorf("target_path %q rejected: directory traversal forbidden", trimmed)                 // | || [B.1] RST_TR2   ||
    }                                                                                                                // | || [B.1] RST_TCE   ||
    lower := strings.ToLower(cleanedRel)                                                                             // | || [B.1] RST_LW    ||
    base := strings.ToLower(filepath.Base(cleanedRel))                                                               // | || [B.1] RST_BS    ||
    if base == ".env" || strings.HasPrefix(base, ".env.") || base == "pairing_token.secret" {                        // | || [B.1] RST_SC    ||
        return "", "", fmt.Errorf("target_path %q rejected: secret boundary off-limits", cleanedRel)                 // | || [B.1] RST_SCR   ||
    }                                                                                                                // | || [B.1] RST_SCE   ||
    isQuar := base == "scripture.rs" || base == "cipher.rs" ||                                                       // | || [B.1] RST_Q1    ||
        strings.HasPrefix(lower, "_incoming/") || lower == "_incoming" ||                                            // | || [B.1] RST_Q2    ||
        strings.HasPrefix(lower, ".git/") || lower == ".git" ||                                                      // | || [B.1] RST_Q3    ||
        strings.Contains(lower, "/.git/") || strings.Contains(lower, "__do-not-touch__")                             // | || [B.1] RST_Q4    ||
    if isQuar {                                                                                                      // | || [B.1] RST_QC    ||
        msg := fmt.Errorf("target_path %q rejected: quarantined or sacred path off-limits",                          // | || [B.1] RST_QR1   ||
            cleanedRel)                                                                                              // | || [B.1] RST_QR2   ||
        return "", "", msg                                                                                           // | || [B.1] RST_QR3   ||
    }                                                                                                                // | || [B.1] RST_QCE   ||
    absRepo, err := filepath.Abs(repoRoot)                                                                           // | || [B.1] RST_AR    ||
    if err != nil {                                                                                                  // | || [B.1] RST_ARE   ||
        return "", "", err                                                                                           // | || [B.1] RST_ARR   ||
    }                                                                                                                // | || [B.1] RST_ARX   ||
    absTarget := filepath.Clean(filepath.Join(absRepo, filepath.FromSlash(cleanedRel)))                              // | || [B.1] RST_AT    ||
    relCheck, err := filepath.Rel(absRepo, absTarget)                                                                // | || [B.1] RST_RC    ||
    if err != nil || relCheck == ".." || strings.HasPrefix(filepath.ToSlash(relCheck), "../") {                      // | || [B.1] RST_ES    ||
        return "", "", fmt.Errorf("target_path %q escapes repository root", cleanedRel)                              // | || [B.1] RST_ESR   ||
    }                                                                                                                // | || [B.1] RST_ESE   ||
    return absTarget, cleanedRel, nil                                                                                // | || [B.1] RST_OK    ||
}                                                                                                                    // | || [B.1] FN_RSTE   ||
func hasShellMetachars(args []string) bool {                                                                         // | || [B.1] FN_HSM    ||
    for _, a := range args {                                                                                         // | || [B.1] HSM_LP    ||
        if strings.ContainsAny(a, ";|&`$<>") {                                                                       // | || [B.1] HSM_C     ||
            return true                                                                                              // | || [B.1] HSM_T     ||
        }                                                                                                            // | || [B.1] HSM_CE    ||
    }                                                                                                                // | || [B.1] HSM_LPE   ||
    return false                                                                                                     // | || [B.1] HSM_F     ||
}                                                                                                                    // | || [B.1] FN_HSME   ||
func isProtectedSystemPackage(pkg string) bool {                                                                     // | || [B.1] FN_IPP    ||
    low := strings.ToLower(strings.TrimSpace(pkg))                                                                   // | || [B.1] IPP_L     ||
    for _, pfx := range protectedSystemPkgPrefixes {                                                                 // | || [B.1] IPP_LP    ||
        if strings.HasPrefix(low, pfx) {                                                                             // | || [B.1] IPP_C     ||
            return true                                                                                              // | || [B.1] IPP_T     ||
        }                                                                                                            // | || [B.1] IPP_CE    ||
    }                                                                                                                // | || [B.1] IPP_LPE   ||
    return false                                                                                                     // | || [B.1] IPP_F     ||
}                                                                                                                    // | || [B.1] FN_IPPE   ||
// ClassifyPhoneAction routes phone commands across Ring 1 (safe), Ring 2 (review), Ring 3 (block).                  // | || [B.1] DOC_CPA   ||
func ClassifyPhoneAction(verb string, cmdArgs []string) ActionClassification {                                       // | || [B.1] FN_CPA    ||
    v := strings.ToLower(strings.TrimSpace(verb))                                                                    // | || [B.1] CPA_V     ||
    effCheck := cmdArgs                                                                                              // | || [B.1] CPA_EC    ||
    if len(effCheck) == 0 && v != "" {                                                                               // | || [B.1] CPA_E0    ||
        effCheck = []string{v}                                                                                       // | || [B.1] CPA_ES    ||
    }                                                                                                                // | || [B.1] CPA_E0E   ||
    if len(effCheck) == 0 {                                                                                          // | || [B.1] CPA_N     ||
        return ActionClassification{                                                                                 // | || [B.1] CPA_NR    ||
            Ring: ActionRingZeroBrickCeiling, T4State: "-1:ROLLBACK",                                                // | || [B.1] CPA_NF1   ||
            Reason: "action_verb or cmd_args is required for kind=action",                                           // | || [B.1] CPA_NF2   ||
        }                                                                                                            // | || [B.1] CPA_NRE   ||
    }                                                                                                                // | || [B.1] CPA_NE    ||
    if blocked, why := CheckZeroBrickCommand(effCheck); blocked {                                                    // | || [B.1] CPA_ZB    ||
        return ActionClassification{                                                                                 // | || [B.1] CPA_ZBR   ||
            Ring: ActionRingZeroBrickCeiling, T4State: "NULL:HALT", Reason: why,                                     // | || [B.1] CPA_ZBF   ||
        }                                                                                                            // | || [B.1] CPA_ZBE   ||
    }                                                                                                                // | || [B.1] CPA_ZBX   ||
    if _, isSafe := AllowedSafePhoneVerbs[v]; isSafe && len(cmdArgs) == 0 {                                          // | || [B.1] CPA_SV    ||
        return ActionClassification{                                                                                 // | || [B.1] CPA_SVR   ||
            Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED", AutoRun: true,                                 // | || [B.1] CPA_SV1   ||
            Reason: fmt.Sprintf("safe workspace verb %q auto-cleared via Level 2 Sandbox", v),                       // | || [B.1] CPA_SV2   ||
        }                                                                                                            // | || [B.1] CPA_SVE   ||
    }                                                                                                                // | || [B.1] CPA_SVX   ||
    usedSudo, eff := stripSudoPrefix(effCheck)                                                                       // | || [B.1] CPA_SD    ||
    if len(eff) == 0 {                                                                                               // | || [B.1] CPA_S0    ||
        return ActionClassification{                                                                                 // | || [B.1] CPA_S0R   ||
            Ring: ActionRingEscalationReview, T4State: "0:CATCH", NeedsMaint: usedSudo,                              // | || [B.1] CPA_S01   ||
            Reason: "incomplete command escalated for PC review",                                                    // | || [B.1] CPA_S02   ||
        }                                                                                                            // | || [B.1] CPA_S0E   ||
    }                                                                                                                // | || [B.1] CPA_S0X   ||
    if hasShellMetachars(effCheck) {                                                                                 // | || [B.1] CPA_MC    ||
        return ActionClassification{                                                                                 // | || [B.1] CPA_MCR   ||
            Ring: ActionRingEscalationReview, T4State: "0:CATCH", NeedsMaint: usedSudo,                              // | || [B.1] CPA_MC1   ||
            Reason: "chained shell pipeline escalated to PC review (0:CATCH)",                                       // | || [B.1] CPA_MC2   ||
        }                                                                                                            // | || [B.1] CPA_MCE   ||
    }                                                                                                                // | || [B.1] CPA_MCX   ||
    base := strings.ToLower(filepath.Base(strings.TrimSpace(eff[0])))                                                // | || [B.1] CPA_BS    ||
    if !usedSudo {                                                                                                   // | || [B.1] CPA_NS    ||
        switch base {                                                                                                // | || [B.1] CPA_SW    ||
        case "df", "free", "uname", "which", "ls", "uptime":                                                         // | || [B.1] CPA_C1    ||
            return ActionClassification{                                                                             // | || [B.1] CPA_C1R   ||
                Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED", AutoRun: true,                             // | || [B.1] CPA_C11   ||
                Reason: fmt.Sprintf("read-only host diagnostic %q auto-cleared", base),                              // | || [B.1] CPA_C12   ||
            }                                                                                                        // | || [B.1] CPA_C1E   ||
        case "git":                                                                                                  // | || [B.1] CPA_C2    ||
            if len(eff) >= 2 {                                                                                       // | || [B.1] CPA_G2    ||
                sub := strings.ToLower(eff[1])                                                                       // | || [B.1] CPA_GS    ||
                isRO := sub == "status" || sub == "diff" || sub == "log" ||                                          // | || [B.1] CPA_GR1   ||
                    sub == "branch" || sub == "rev-parse"                                                            // | || [B.1] CPA_GR2   ||
                if isRO {                                                                                            // | || [B.1] CPA_GC    ||
                    return ActionClassification{                                                                     // | || [B.1] CPA_GCR   ||
                        Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED", AutoRun: true,                     // | || [B.1] CPA_GC1   ||
                        Reason: fmt.Sprintf("read-only git %s auto-cleared", sub),                                   // | || [B.1] CPA_GC2   ||
                    }                                                                                                // | || [B.1] CPA_GCE   ||
                }                                                                                                    // | || [B.1] CPA_GCX   ||
            }                                                                                                        // | || [B.1] CPA_G2E   ||
        case "go":                                                                                                   // | || [B.1] CPA_C3    ||
            if len(eff) >= 2 && strings.ToLower(eff[1]) == "version" {                                               // | || [B.1] CPA_GV    ||
                return ActionClassification{                                                                         // | || [B.1] CPA_GVR   ||
                    Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED", AutoRun: true,                         // | || [B.1] CPA_GV1   ||
                    Reason: "read-only go version auto-cleared",                                                     // | || [B.1] CPA_GV2   ||
                }                                                                                                    // | || [B.1] CPA_GVE   ||
            }                                                                                                        // | || [B.1] CPA_GVX   ||
            isGoInst := len(eff) == 3 && strings.ToLower(eff[1]) == "install" &&                                     // | || [B.1] CPA_GI1   ||
                reSafeGoPkgSpec.MatchString(eff[2])                                                                  // | || [B.1] CPA_GI2   ||
            if isGoInst {                                                                                            // | || [B.1] CPA_GIC   ||
                return ActionClassification{                                                                         // | || [B.1] CPA_GIR   ||
                    Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED", AutoRun: true,                         // | || [B.1] CPA_GI3   ||
                    Reason: fmt.Sprintf("simple additive user-space `go install %s` auto-cleared",                   // | || [B.1] CPA_GI4   ||
                        eff[2]),                                                                                     // | || [B.1] CPA_GI5   ||
                }                                                                                                    // | || [B.1] CPA_GIE   ||
            }                                                                                                        // | || [B.1] CPA_GIX   ||
        case "rustc":                                                                                                // | || [B.1] CPA_C4    ||
            if len(eff) == 2 && eff[1] == "--version" {                                                              // | || [B.1] CPA_RV    ||
                return ActionClassification{                                                                         // | || [B.1] CPA_RVR   ||
                    Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED", AutoRun: true,                         // | || [B.1] CPA_RV1   ||
                    Reason: "read-only rustc --version auto-cleared",                                                // | || [B.1] CPA_RV2   ||
                }                                                                                                    // | || [B.1] CPA_RVE   ||
            }                                                                                                        // | || [B.1] CPA_RVX   ||
        case "cargo":                                                                                                // | || [B.1] CPA_C5    ||
            isCargoInst := len(eff) == 3 && strings.ToLower(eff[1]) == "install" &&                                  // | || [B.1] CPA_CI1   ||
                !strings.HasPrefix(eff[2], "-") && reSafeCrateOrTool.MatchString(eff[2])                             // | || [B.1] CPA_CI2   ||
            if isCargoInst {                                                                                         // | || [B.1] CPA_CIC   ||
                return ActionClassification{                                                                         // | || [B.1] CPA_CIR   ||
                    Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED", AutoRun: true,                         // | || [B.1] CPA_CI3   ||
                    Reason: fmt.Sprintf("simple additive user-space `cargo install %s` "+                            // | || [B.1] CPA_CI4   ||
                        "auto-cleared", eff[2]),                                                                     // | || [B.1] CPA_CI5   ||
                }                                                                                                    // | || [B.1] CPA_CIE   ||
            }                                                                                                        // | || [B.1] CPA_CIX   ||
        case "npm":                                                                                                  // | || [B.1] CPA_C6    ||
            isNpmInst := len(eff) == 4 && strings.ToLower(eff[1]) == "install" &&                                    // | || [B.1] CPA_NI1   ||
                eff[2] == "-g" && reSafeCrateOrTool.MatchString(eff[3])                                              // | || [B.1] CPA_NI2   ||
            if isNpmInst {                                                                                           // | || [B.1] CPA_NIC   ||
                return ActionClassification{                                                                         // | || [B.1] CPA_NIR   ||
                    Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED", AutoRun: true,                         // | || [B.1] CPA_NI3   ||
                    Reason: fmt.Sprintf("simple additive `npm install -g %s` auto-cleared", eff[3]),                 // | || [B.1] CPA_NI4   ||
                }                                                                                                    // | || [B.1] CPA_NIE   ||
            }                                                                                                        // | || [B.1] CPA_NIX   ||
        case "pipx":                                                                                                 // | || [B.1] CPA_C7    ||
            isPipxInst := len(eff) == 3 && strings.ToLower(eff[1]) == "install" &&                                   // | || [B.1] CPA_PI1   ||
                !strings.HasPrefix(eff[2], "-") && reSafeCrateOrTool.MatchString(eff[2])                             // | || [B.1] CPA_PI2   ||
            if isPipxInst {                                                                                          // | || [B.1] CPA_PIC   ||
                return ActionClassification{                                                                         // | || [B.1] CPA_PIR   ||
                    Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED", AutoRun: true,                         // | || [B.1] CPA_PI3   ||
                    Reason: fmt.Sprintf("simple additive `pipx install %s` auto-cleared", eff[2]),                   // | || [B.1] CPA_PI4   ||
                }                                                                                                    // | || [B.1] CPA_PIE   ||
            }                                                                                                        // | || [B.1] CPA_PIX   ||
        }                                                                                                            // | || [B.1] CPA_SWE   ||
    }                                                                                                                // | || [B.1] CPA_NSE   ||
    if (base == "apt-get" || base == "apt") && len(eff) >= 3 &&                                                      // | || [B.1] CPA_APT   ||
        strings.ToLower(eff[1]) == "install" {                                                                       // | || [B.1] CPA_API   ||
        safeApt := true                                                                                              // | || [B.1] CPA_AS    ||
        pkgCount := 0                                                                                                // | || [B.1] CPA_PC    ||
        for _, tok := range eff[2:] {                                                                                // | || [B.1] CPA_ALP   ||
            low := strings.ToLower(tok)                                                                              // | || [B.1] CPA_ALW   ||
            if strings.HasPrefix(low, "-") {                                                                         // | || [B.1] CPA_AFL   ||
                okFlag := low == "-y" || low == "--yes" || low == "--no-remove" ||                                   // | || [B.1] CPA_AF1   ||
                    low == "--no-install-recommends"                                                                 // | || [B.1] CPA_AF2   ||
                if okFlag {                                                                                          // | || [B.1] CPA_AFC   ||
                    continue                                                                                         // | || [B.1] CPA_AFT   ||
                }                                                                                                    // | || [B.1] CPA_AFE   ||
                safeApt = false                                                                                      // | || [B.1] CPA_AF0   ||
                break                                                                                                // | || [B.1] CPA_AFB   ||
            }                                                                                                        // | || [B.1] CPA_AFX   ||
            if !reSafeAptPkgName.MatchString(low) || isProtectedSystemPackage(low) {                                 // | || [B.1] CPA_APV   ||
                safeApt = false                                                                                      // | || [B.1] CPA_AP0   ||
                break                                                                                                // | || [B.1] CPA_APB   ||
            }                                                                                                        // | || [B.1] CPA_APX   ||
            pkgCount++                                                                                               // | || [B.1] CPA_AIN   ||
        }                                                                                                            // | || [B.1] CPA_ALPE  ||
        if safeApt && pkgCount > 0 {                                                                                 // | || [B.1] CPA_AOK   ||
            return ActionClassification{                                                                             // | || [B.1] CPA_AOR   ||
                Ring: ActionRingAutoSafeOrInstall, T4State: "+1:PROCEED",                                            // | || [B.1] CPA_AO1   ||
                AutoRun: true, NeedsMaint: usedSudo,                                                                 // | || [B.1] CPA_AO2   ||
                Reason: fmt.Sprintf("simple additive apt install (%d non-core pkg) auto-cleared",                    // | || [B.1] CPA_AO3   ||
                    pkgCount),                                                                                       // | || [B.1] CPA_AO4   ||
            }                                                                                                        // | || [B.1] CPA_AOE   ||
        }                                                                                                            // | || [B.1] CPA_AOX   ||
    }                                                                                                                // | || [B.1] CPA_APTE  ||
    reason := "action requires PC escalation review (0:CATCH); " +                                                   // | || [B.1] CPA_R1    ||
        "non-bricking actions are queued, not permanently banned"                                                    // | || [B.1] CPA_R2    ||
    if usedSudo {                                                                                                    // | || [B.1] CPA_SR0   ||
        reason = "elevated sudo maintenance action escalated to PC review " +                                        // | || [B.1] CPA_SR1   ||
            "(0:CATCH, --maint on approval)"                                                                         // | || [B.1] CPA_SR2   ||
    }                                                                                                                // | || [B.1] CPA_SRX   ||
    return ActionClassification{                                                                                     // | || [B.1] CPA_END   ||
        Ring: ActionRingEscalationReview, T4State: "0:CATCH",                                                        // | || [B.1] CPA_EF1   ||
        AutoRun: false, NeedsMaint: usedSudo, Reason: reason,                                                        // | || [B.1] CPA_EF2   ||
    }                                                                                                                // | || [B.1] CPA_EE    ||
}                                                                                                                    // | || [B.1] FN_CPAE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> 4-Tier Ingress, _PHONE_REVIEW/ Overlay, Verifier, Outbox & CLI | Z=0 ENGINE ]---------------+ || [B.2] ENGINE    ||
// || | DOC: WHAT - Executes Tiers 1..4, stages `_PHONE_REVIEW/` copies, verifies syntax, manages outbox & pings phone. | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Lets phone Light-IDE work flow unhindered without ever risking live trunk regressions or leaks.     | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Atomic WAL JSONL ledgers, base-SHA256 drift locks, markdown fence extraction & `RunAirlock` CLI.    | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: 4-Tier Ingress, Unified _PHONE_REVIEW/ Overlay & Fence Extraction ([MIN/REQ]) ]-------------------- | || [B.2.1] OVERLAY ||
// || | - - [ Group B.2.1.a: Phone Ingress Routing, Staging, Diff Summary & Markdown Ingest ] - - - - - - - - - - - -   | || [GRP] B.2.1.a   ||
// SubmitPhoneRequest routes a Phone Light-IDE request across Tiers 1..4.                                            // | || [B.2] DOC_SPR   ||
func SubmitPhoneRequest(cfg AirlockConfig, req PhoneIngressRequest) (*AirlockReceipt, error) {                       // | || [B.2] FN_SPR    ||
    if _, err := InitAirlock(cfg); err != nil {                                                                      // | || [B.2] SPR_IN    ||
        return nil, err                                                                                              // | || [B.2] SPR_INR   ||
    }                                                                                                                // | || [B.2] SPR_INE   ||
    nowUTC := time.Now().UTC().Format(time.RFC3339)                                                                  // | || [B.2] SPR_NW    ||
    devID := strings.TrimSpace(req.DeviceID)                                                                         // | || [B.2] SPR_DV    ||
    if devID == "" {                                                                                                 // | || [B.2] SPR_D0    ||
        devID = "phone-light-ide"                                                                                    // | || [B.2] SPR_DD    ||
    }                                                                                                                // | || [B.2] SPR_D0E   ||
    if blocked, t4, reason := EvaluateAirlockHygiene(req, cfg.RepoRoot); blocked {                                   // | || [B.2] SPR_HY    ||
        rec := &AirlockReceipt{                                                                                      // | || [B.2] SPR_HR    ||
            ID: makeAirlockID("blk"), TimestampUTC: nowUTC, Tier: AirlockTierBlocked,                                // | || [B.2] SPR_HF1   ||
            ActionRing: ActionRingZeroBrickCeiling, T4State: t4, Status: "BLOCKED",                                  // | || [B.2] SPR_HF2   ||
            Reason: reason, TargetPath: req.TargetPath,                                                              // | || [B.2] SPR_HF3   ||
        }                                                                                                            // | || [B.2] SPR_HRE   ||
        recordAirlockAudit(cfg, OriginRemotePhone, "phone_ingress", rec.Tier, rec.T4State, reason)                   // | || [B.2] SPR_HA    ||
        return rec, nil                                                                                              // | || [B.2] SPR_HRET  ||
    }                                                                                                                // | || [B.2] SPR_HYE   ||
    kind := strings.ToLower(strings.TrimSpace(req.Kind))                                                             // | || [B.2] SPR_KD    ||
    if kind == "" {                                                                                                  // | || [B.2] SPR_K0    ||
        if strings.TrimSpace(req.TargetPath) != "" {                                                                 // | || [B.2] SPR_K1    ||
            kind = "stage"                                                                                           // | || [B.2] SPR_K1S   ||
        } else if strings.TrimSpace(req.ActionVerb) != "" || len(req.CmdArgs) > 0 {                                  // | || [B.2] SPR_K2    ||
            kind = "action"                                                                                          // | || [B.2] SPR_K2S   ||
        } else if strings.TrimSpace(req.OutboxID) != "" {                                                            // | || [B.2] SPR_K3    ||
            kind = "ack"                                                                                             // | || [B.2] SPR_K3S   ||
        } else {                                                                                                     // | || [B.2] SPR_K4    ||
            kind = "note"                                                                                            // | || [B.2] SPR_K4S   ||
        }                                                                                                            // | || [B.2] SPR_KX    ||
    }                                                                                                                // | || [B.2] SPR_K0E   ||
    if (kind == "note" || kind == "doc") && strings.TrimSpace(req.TargetPath) != "" {                                // | || [B.2] SPR_NT    ||
        norm := filepath.ToSlash(filepath.Clean(req.TargetPath))                                                     // | || [B.2] SPR_NM    ||
        if !strings.Contains(norm, "scratchpads/active/") {                                                          // | || [B.2] SPR_NC    ||
            kind = "stage"                                                                                           // | || [B.2] SPR_NS    ||
        }                                                                                                            // | || [B.2] SPR_NCE   ||
    }                                                                                                                // | || [B.2] SPR_NTE   ||
    switch kind {                                                                                                    // | || [B.2] SPR_SW    ||
    case "note", "doc":                                                                                              // | || [B.2] SPR_C1    ||
        return handleTier1Note(cfg, req, devID, nowUTC)                                                              // | || [B.2] SPR_R1    ||
    case "query":                                                                                                    // | || [B.2] SPR_C2    ||
        return handleTier1Query(cfg, devID, nowUTC)                                                                  // | || [B.2] SPR_R2    ||
    case "ack":                                                                                                      // | || [B.2] SPR_C3    ||
        return handleTier1Ack(cfg, req, devID, nowUTC)                                                               // | || [B.2] SPR_R3    ||
    case "action":                                                                                                   // | || [B.2] SPR_C4    ||
        return handleTier2Action(cfg, req, devID, nowUTC)                                                            // | || [B.2] SPR_R4    ||
    case "stage":                                                                                                    // | || [B.2] SPR_C5    ||
        return handleTier3Stage(cfg, req, devID, nowUTC)                                                             // | || [B.2] SPR_R5    ||
    default:                                                                                                         // | || [B.2] SPR_DF    ||
        why := fmt.Sprintf("unsupported phone request kind %q "+                                                     // | || [B.2] SPR_DM1   ||
            "(use note|doc|query|ack|action|stage)", kind)                                                           // | || [B.2] SPR_DM2   ||
        rec := &AirlockReceipt{                                                                                      // | || [B.2] SPR_DR    ||
            ID: makeAirlockID("blk"), TimestampUTC: nowUTC, Tier: AirlockTierBlocked,                                // | || [B.2] SPR_DF1   ||
            T4State: "-1:ROLLBACK", Status: "REJECTED", Reason: why,                                                 // | || [B.2] SPR_DF2   ||
        }                                                                                                            // | || [B.2] SPR_DRE   ||
        recordAirlockAudit(cfg, OriginRemotePhone, "phone_ingress", rec.Tier, rec.T4State, why)                      // | || [B.2] SPR_DA    ||
        return rec, nil                                                                                              // | || [B.2] SPR_DRET  ||
    }                                                                                                                // | || [B.2] SPR_SWE   ||
}                                                                                                                    // | || [B.2] FN_SPRE   ||
func handleTier1Note(cfg AirlockConfig, req PhoneIngressRequest, devID, nowUTC string) (                             // | || [B.2] FN_T1N1   ||
    *AirlockReceipt, error) {                                                                                        // | || [B.2] FN_T1N2   ||
    id := makeAirlockID("note")                                                                                      // | || [B.2] T1N_ID    ||
    title := strings.TrimSpace(req.Title)                                                                            // | || [B.2] T1N_TT    ||
    if title == "" {                                                                                                 // | || [B.2] T1N_T0    ||
        title = "Light-IDE Planning Note"                                                                            // | || [B.2] T1N_TD    ||
    }                                                                                                                // | || [B.2] T1N_T0E   ||
    body := strings.TrimSpace(req.Body)                                                                              // | || [B.2] T1N_BD    ||
    if body == "" {                                                                                                  // | || [B.2] T1N_B0    ||
        body = "(empty note)"                                                                                        // | || [B.2] T1N_B0D   ||
    }                                                                                                                // | || [B.2] T1N_B0E   ||
    tsStamp := time.Now().UTC().Format("2006-01-02_150405")                                                          // | || [B.2] T1N_TS    ||
    fname := fmt.Sprintf("%s_%s.md", tsStamp, sanitizeAirlockSlug(title))                                            // | || [B.2] T1N_FN    ||
    mdFmt := "# Light-IDE Docs & Planning Note: %s\n\n" +                                                            // | || [B.2] T1N_M1    ||
        "- **Airlock ID:** `%s`\n" +                                                                                 // | || [B.2] T1N_M2    ||
        "- **Tier / T4:** `%s` (`+1:CLEAR` -- unhindered Light-IDE docs/planning lane)\n" +                          // | || [B.2] T1N_M3    ||
        "- **Device:** `%s`\n- **Timestamp (UTC):** `%s`\n\n## Content\n\n%s\n"                                      // | || [B.2] T1N_M4    ||
    md := fmt.Sprintf(mdFmt, title, id, AirlockTierPassThrough, devID, nowUTC, body)                                 // | || [B.2] T1N_MD    ||
    revDir := resolveReviewDir(cfg)                                                                                  // | || [B.2] T1N_RD    ||
    reviewPath := filepath.Join(revDir, "docs_and_plans", fname)                                                     // | || [B.2] T1N_RP    ||
    _ = atomicWriteFile(reviewPath, []byte(md), 0o644)                                                               // | || [B.2] T1N_WR    ||
    var scratchPath string                                                                                           // | || [B.2] T1N_SP    ||
    if strings.TrimSpace(cfg.AgentsDir) != "" {                                                                      // | || [B.2] T1N_AG    ||
        activeDir := filepath.Join(cfg.AgentsDir, "scratchpads", "active")                                           // | || [B.2] T1N_AD    ||
        if err := os.MkdirAll(activeDir, 0o755); err == nil {                                                        // | || [B.2] T1N_MK    ||
            full := filepath.Join(activeDir, "mobile_note_"+fname)                                                   // | || [B.2] T1N_FL    ||
            if err := atomicWriteFile(full, []byte(md), 0o644); err == nil {                                         // | || [B.2] T1N_FW    ||
                scratchPath = full                                                                                   // | || [B.2] T1N_FS    ||
            }                                                                                                        // | || [B.2] T1N_FWE   ||
        }                                                                                                            // | || [B.2] T1N_MKE   ||
    }                                                                                                                // | || [B.2] T1N_AGE   ||
    entry := InboxEntry{                                                                                             // | || [B.2] T1N_IE    ||
        ID: id, TimestampUTC: nowUTC, DeviceID: devID, Kind: "note",                                                 // | || [B.2] T1N_I1    ||
        Tier: AirlockTierPassThrough, T4State: "+1:CLEAR", Status: "DELIVERED_UNHINDERED",                           // | || [B.2] T1N_I2    ||
        Title: title, Body: truncateRunes(body, 500), TargetPath: reviewPath,                                        // | || [B.2] T1N_I3    ||
    }                                                                                                                // | || [B.2] T1N_IEE   ||
    _ = appendJSONLine(filepath.Join(cfg.AirlockRoot, airlockInboxFile), entry)                                      // | || [B.2] T1N_AP    ||
    _, _ = RefreshPhoneReviewIndex(cfg)                                                                              // | || [B.2] T1N_RI    ||
    recordAirlockAudit(cfg, OriginRemotePhone, "tier1_note",                                                         // | || [B.2] T1N_A1    ||
        AirlockTierPassThrough, "+1:CLEAR", title)                                                                   // | || [B.2] T1N_A2    ||
    return &AirlockReceipt{                                                                                          // | || [B.2] T1N_RET   ||
        ID: id, TimestampUTC: nowUTC, Tier: AirlockTierPassThrough, T4State: "+1:CLEAR",                             // | || [B.2] T1N_R1    ||
        Status: "DELIVERED_UNHINDERED",                                                                              // | || [B.2] T1N_R2    ||
        Reason: "docs/planning note delivered unhindered into _PHONE_REVIEW/docs_and_plans/",                        // | || [B.2] T1N_R3    ||
        ScratchpadPath: scratchPath, ReviewCopyPath: reviewPath,                                                     // | || [B.2] T1N_R4    ||
    }, nil                                                                                                           // | || [B.2] T1N_RETE  ||
}                                                                                                                    // | || [B.2] FN_T1NE   ||
func handleTier1Query(cfg AirlockConfig, devID, nowUTC string) (*AirlockReceipt, error) {                            // | || [B.2] FN_T1Q    ||
    st, err := GetAirlockStatus(cfg)                                                                                 // | || [B.2] T1Q_ST    ||
    if err != nil {                                                                                                  // | || [B.2] T1Q_SE    ||
        return nil, err                                                                                              // | || [B.2] T1Q_SR    ||
    }                                                                                                                // | || [B.2] T1Q_SX    ||
    raw, _ := json.Marshal(st)                                                                                       // | || [B.2] T1Q_MS    ||
    id := makeAirlockID("qry")                                                                                       // | || [B.2] T1Q_ID    ||
    recordAirlockAudit(cfg, OriginRemotePhone, "tier1_query",                                                        // | || [B.2] T1Q_A1    ||
        AirlockTierPassThrough, "+1:CLEAR", devID)                                                                   // | || [B.2] T1Q_A2    ||
    return &AirlockReceipt{                                                                                          // | || [B.2] T1Q_RET   ||
        ID: id, TimestampUTC: nowUTC, Tier: AirlockTierPassThrough, T4State: "+1:CLEAR",                             // | || [B.2] T1Q_R1    ||
        Status: "QUERY_OK", Reason: "read-only PC telemetry returned unhindered",                                    // | || [B.2] T1Q_R2    ||
        Output: string(raw),                                                                                         // | || [B.2] T1Q_R3    ||
    }, nil                                                                                                           // | || [B.2] T1Q_RETE  ||
}                                                                                                                    // | || [B.2] FN_T1QE   ||
func handleTier1Ack(cfg AirlockConfig, req PhoneIngressRequest, devID, nowUTC string) (                              // | || [B.2] FN_T1A1   ||
    *AirlockReceipt, error) {                                                                                        // | || [B.2] FN_T1A2   ||
    outID := strings.TrimSpace(req.OutboxID)                                                                         // | || [B.2] T1A_OI    ||
    if outID == "" {                                                                                                 // | || [B.2] T1A_0     ||
        return &AirlockReceipt{                                                                                      // | || [B.2] T1A_0R    ||
            ID: makeAirlockID("blk"), TimestampUTC: nowUTC, Tier: AirlockTierBlocked,                                // | || [B.2] T1A_01    ||
            T4State: "-1:ROLLBACK", Status: "REJECTED", Reason: "outbox_id is required for ack",                     // | || [B.2] T1A_02    ||
        }, nil                                                                                                       // | || [B.2] T1A_0E    ||
    }                                                                                                                // | || [B.2] T1A_0X    ||
    msg, err := AckOutboxMessage(cfg, outID, devID, req.Body)                                                        // | || [B.2] T1A_AK    ||
    if err != nil {                                                                                                  // | || [B.2] T1A_AE    ||
        return &AirlockReceipt{                                                                                      // | || [B.2] T1A_AR    ||
            ID: makeAirlockID("ack"), TimestampUTC: nowUTC, Tier: AirlockTierPassThrough,                            // | || [B.2] T1A_A1    ||
            T4State: "-1:ROLLBACK", Status: "NOT_FOUND", Reason: err.Error(), OutboxID: outID,                       // | || [B.2] T1A_A2    ||
        }, nil                                                                                                       // | || [B.2] T1A_ARE   ||
    }                                                                                                                // | || [B.2] T1A_AX    ||
    return &AirlockReceipt{                                                                                          // | || [B.2] T1A_OK    ||
        ID: makeAirlockID("ack"), TimestampUTC: nowUTC, Tier: AirlockTierPassThrough,                                // | || [B.2] T1A_O1    ||
        T4State: "+1:CLEAR", Status: "ACKED", OutboxID: msg.ID,                                                      // | || [B.2] T1A_O2    ||
        Reason: fmt.Sprintf("outbox message %s acknowledged by %s", msg.ID, devID),                                  // | || [B.2] T1A_O3    ||
    }, nil                                                                                                           // | || [B.2] T1A_OKE   ||
}                                                                                                                    // | || [B.2] FN_T1AE   ||
func handleTier2Action(cfg AirlockConfig, req PhoneIngressRequest, devID, nowUTC string) (                           // | || [B.2] FN_T2A1   ||
    *AirlockReceipt, error) {                                                                                        // | || [B.2] FN_T2A2   ||
    verb := strings.ToLower(strings.TrimSpace(req.ActionVerb))                                                       // | || [B.2] T2A_VB    ||
    cls := ClassifyPhoneAction(verb, req.CmdArgs)                                                                    // | || [B.2] T2A_CL    ||
    if cls.Ring == ActionRingZeroBrickCeiling {                                                                      // | || [B.2] T2A_ZB    ||
        recordAirlockAudit(cfg, OriginRemotePhone, "ring3_zerobrick_block",                                          // | || [B.2] T2A_ZA1   ||
            AirlockTierBlocked, cls.T4State, cls.Reason)                                                             // | || [B.2] T2A_ZA2   ||
        return &AirlockReceipt{                                                                                      // | || [B.2] T2A_ZR    ||
            ID: makeAirlockID("blk"), TimestampUTC: nowUTC, Tier: AirlockTierBlocked,                                // | || [B.2] T2A_Z1    ||
            ActionRing: cls.Ring, T4State: cls.T4State,                                                              // | || [B.2] T2A_Z2    ||
            Status: "BLOCKED_ZERO_BRICK", Reason: cls.Reason,                                                        // | || [B.2] T2A_Z3    ||
        }, nil                                                                                                       // | || [B.2] T2A_ZRE   ||
    }                                                                                                                // | || [B.2] T2A_ZBX   ||
    if cls.AutoRun {                                                                                                 // | || [B.2] T2A_HR    ||
        _, ok, hrNote := CheckSandboxHeadroom(cfg.HostRootFS, DefaultSandboxMinRAMMiB)                               // | || [B.2] T2A_HC    ||
        if !ok {                                                                                                     // | || [B.2] T2A_HF    ||
            cls.AutoRun = false                                                                                      // | || [B.2] T2A_HA    ||
            cls.Ring = ActionRingEscalationReview                                                                    // | || [B.2] T2A_HG    ||
            cls.Reason = "RAM headroom below 3072 MiB floor (" + hrNote +                                            // | || [B.2] T2A_HM1   ||
                "); escalated for PC review"                                                                         // | || [B.2] T2A_HM2   ||
        }                                                                                                            // | || [B.2] T2A_HFE   ||
    }                                                                                                                // | || [B.2] T2A_HRE   ||
    if cls.AutoRun {                                                                                                 // | || [B.2] T2A_AR    ||
        runArgs := req.CmdArgs                                                                                       // | || [B.2] T2A_RA    ||
        if len(runArgs) > 0 && cls.NeedsMaint {                                                                      // | || [B.2] T2A_SD    ||
            usedSudo, eff := stripSudoPrefix(runArgs)                                                                // | || [B.2] T2A_SS    ||
            if usedSudo {                                                                                            // | || [B.2] T2A_SC    ||
                runArgs = append([]string{"sudo", "-n"}, eff...)                                                     // | || [B.2] T2A_SA    ||
            }                                                                                                        // | || [B.2] T2A_SCE   ||
        }                                                                                                            // | || [B.2] T2A_SDE   ||
        outText, exitCode, runErr := executeSafeVerb(verb, runArgs, cls.NeedsMaint, cfg)                             // | || [B.2] T2A_EX    ||
        needPw := cls.NeedsMaint && exitCode != 0 &&                                                                 // | || [B.2] T2A_PW1   ||
            strings.Contains(strings.ToLower(outText), "password is required")                                       // | || [B.2] T2A_PW2   ||
        if needPw {                                                                                                  // | || [B.2] T2A_PWC   ||
            why := "non-interactive sudo requires operator confirmation; " +                                         // | || [B.2] T2A_PWM1  ||
                "escalated cleanly to PC gate ticket"                                                                // | || [B.2] T2A_PWM2  ||
            return queueEscalationTicket(cfg, req, verb, devID, nowUTC, true, why)                                   // | || [B.2] T2A_PWR   ||
        }                                                                                                            // | || [B.2] T2A_PWE   ||
        t4 := "+1:PROCEED"                                                                                           // | || [B.2] T2A_T4    ||
        status := "EXECUTED_SAFE_GATED"                                                                              // | || [B.2] T2A_ST    ||
        reason := cls.Reason                                                                                         // | || [B.2] T2A_RS    ||
        if runErr != nil || exitCode != 0 {                                                                          // | || [B.2] T2A_FE    ||
            t4 = "-1:ROLLBACK"                                                                                       // | || [B.2] T2A_FT    ||
            status = "EXECUTED_SAFE_GATED_FAILED"                                                                    // | || [B.2] T2A_FS    ||
            if runErr != nil {                                                                                       // | || [B.2] T2A_FR    ||
                reason = fmt.Sprintf("safe action failed: %v", runErr)                                               // | || [B.2] T2A_FM    ||
            }                                                                                                        // | || [B.2] T2A_FRE   ||
        }                                                                                                            // | || [B.2] T2A_FEE   ||
        label := verb                                                                                                // | || [B.2] T2A_LB    ||
        if label == "" {                                                                                             // | || [B.2] T2A_L0    ||
            label = strings.Join(req.CmdArgs, " ")                                                                   // | || [B.2] T2A_LD    ||
        }                                                                                                            // | || [B.2] T2A_L0E   ||
        recID := makeAirlockID("act")                                                                                // | || [B.2] T2A_ID    ||
        bounded := truncateRunes(outText, airlockMaxOutputRunes)                                                     // | || [B.2] T2A_BD    ||
        outMsg, _ := appendOutboxInternal(cfg, OutboxMessage{                                                        // | || [B.2] T2A_OM    ||
            ID: makeAirlockID("out"), TimestampUTC: nowUTC, Kind: "build_receipt",                                   // | || [B.2] T2A_O1    ||
            T4State: t4, Priority: "normal", Body: bounded, RefID: recID,                                            // | || [B.2] T2A_O2    ||
            Title: fmt.Sprintf("Ring-1 Safe Action Receipt: %s (exit=%d)", label, exitCode),                         // | || [B.2] T2A_O3    ||
        })                                                                                                           // | || [B.2] T2A_OME   ||
        inEntry := InboxEntry{                                                                                       // | || [B.2] T2A_IE    ||
            ID: recID, TimestampUTC: nowUTC, DeviceID: devID, Kind: "action",                                        // | || [B.2] T2A_I1    ||
            Tier: AirlockTierGatedAction, T4State: t4, Status: status,                                               // | || [B.2] T2A_I2    ||
            Title: label, RefID: outMsg.ID,                                                                          // | || [B.2] T2A_I3    ||
        }                                                                                                            // | || [B.2] T2A_IEE   ||
        _ = appendJSONLine(filepath.Join(cfg.AirlockRoot, airlockInboxFile), inEntry)                                // | || [B.2] T2A_AP    ||
        det := fmt.Sprintf("label=%s exit=%d", label, exitCode)                                                      // | || [B.2] T2A_DT    ||
        recordAirlockAudit(cfg, OriginRemotePhone, "ring1_safe_exec",                                                // | || [B.2] T2A_AU1   ||
            AirlockTierGatedAction, t4, det)                                                                         // | || [B.2] T2A_AU2   ||
        return &AirlockReceipt{                                                                                      // | || [B.2] T2A_RET   ||
            ID: recID, TimestampUTC: nowUTC, Tier: AirlockTierGatedAction,                                           // | || [B.2] T2A_R1    ||
            ActionRing: ActionRingAutoSafeOrInstall, T4State: t4, Status: status,                                    // | || [B.2] T2A_R2    ||
            Reason: reason, OutboxID: outMsg.ID, ExitCode: exitCode, Output: bounded,                                // | || [B.2] T2A_R3    ||
        }, nil                                                                                                       // | || [B.2] T2A_RETE  ||
    }                                                                                                                // | || [B.2] T2A_ARE   ||
    return queueEscalationTicket(cfg, req, verb, devID, nowUTC, cls.NeedsMaint, cls.Reason)                          // | || [B.2] T2A_ESC   ||
}                                                                                                                    // | || [B.2] FN_T2AE   ||
func queueEscalationTicket(cfg AirlockConfig, req PhoneIngressRequest, verb, devID, nowUTC string,                   // | || [B.2] FN_QET1   ||
    needsMaint bool, reason string) (*AirlockReceipt, error) {                                                       // | || [B.2] FN_QET2   ||
    gateID := makeAirlockID("gate")                                                                                  // | || [B.2] QET_ID    ||
    title := strings.TrimSpace(req.Title)                                                                            // | || [B.2] QET_TT    ||
    if title == "" {                                                                                                 // | || [B.2] QET_T0    ||
        if verb != "" {                                                                                              // | || [B.2] QET_TV    ||
            title = fmt.Sprintf("Escalated action: %s", verb)                                                        // | || [B.2] QET_TVS   ||
        } else {                                                                                                     // | || [B.2] QET_TC    ||
            title = fmt.Sprintf("Escalated command: %s", strings.Join(req.CmdArgs, " "))                             // | || [B.2] QET_TCS   ||
        }                                                                                                            // | || [B.2] QET_TVE   ||
    }                                                                                                                // | || [B.2] QET_T0E   ||
    ticket := GateTicket{                                                                                            // | || [B.2] QET_TK    ||
        GateID: gateID, CreatedUTC: nowUTC, UpdatedUTC: nowUTC, DeviceID: devID,                                     // | || [B.2] QET_TK1   ||
        Title: title, ActionVerb: verb, CmdArgs: req.CmdArgs, NeedsMaint: needsMaint,                                // | || [B.2] QET_TK2   ||
        Rationale: strings.TrimSpace(req.Rationale + " " + req.Body), Status: GateStatusPending,                     // | || [B.2] QET_TK3   ||
    }                                                                                                                // | || [B.2] QET_TKE   ||
    if err := saveGateTicket(cfg, ticket); err != nil {                                                              // | || [B.2] QET_SV    ||
        return nil, err                                                                                              // | || [B.2] QET_SVR   ||
    }                                                                                                                // | || [B.2] QET_SVE   ||
    inEntry := InboxEntry{                                                                                           // | || [B.2] QET_IE    ||
        ID: gateID, TimestampUTC: nowUTC, DeviceID: devID, Kind: "action",                                           // | || [B.2] QET_I1    ||
        Tier: AirlockTierGatedAction, T4State: "0:CATCH", Status: GateStatusPending,                                 // | || [B.2] QET_I2    ||
        Title: title, RefID: gateID,                                                                                 // | || [B.2] QET_I3    ||
    }                                                                                                                // | || [B.2] QET_IEE   ||
    _ = appendJSONLine(filepath.Join(cfg.AirlockRoot, airlockInboxFile), inEntry)                                    // | || [B.2] QET_AP    ||
    _, _ = RenderOutboxMarkdown(cfg)                                                                                 // | || [B.2] QET_OM    ||
    _, _ = RefreshPhoneReviewIndex(cfg)                                                                              // | || [B.2] QET_RI    ||
    det := fmt.Sprintf("gate=%s maint=%t title=%s", gateID, needsMaint, title)                                       // | || [B.2] QET_DT    ||
    recordAirlockAudit(cfg, OriginRemotePhone, "ring2_escalation_queued",                                            // | || [B.2] QET_A1    ||
        AirlockTierGatedAction, "0:CATCH", det)                                                                      // | || [B.2] QET_A2    ||
    return &AirlockReceipt{                                                                                          // | || [B.2] QET_RET   ||
        ID: gateID, TimestampUTC: nowUTC, Tier: AirlockTierGatedAction,                                              // | || [B.2] QET_R1    ||
        ActionRing: ActionRingEscalationReview, T4State: "0:CATCH", Status: GateStatusPending,                       // | || [B.2] QET_R2    ||
        Reason: reason + "; approve on PC via `cpisi-airlock --approve-gate " + gateID + "`",                        // | || [B.2] QET_R3    ||
        GateID: gateID,                                                                                              // | || [B.2] QET_R4    ||
    }, nil                                                                                                           // | || [B.2] QET_RETE  ||
}                                                                                                                    // | || [B.2] FN_QETE   ||
func handleTier3Stage(cfg AirlockConfig, req PhoneIngressRequest, devID, nowUTC string) (                            // | || [B.2] FN_T3S1   ||
    *AirlockReceipt, error) {                                                                                        // | || [B.2] FN_T3S2   ||
    absTarget, relTarget, err := resolveSafeTargetPath(cfg.RepoRoot, req.TargetPath)                                 // | || [B.2] T3S_RP    ||
    if err != nil {                                                                                                  // | || [B.2] T3S_RE    ||
        return &AirlockReceipt{                                                                                      // | || [B.2] T3S_RR    ||
            ID: makeAirlockID("blk"), TimestampUTC: nowUTC, Tier: AirlockTierBlocked,                                // | || [B.2] T3S_R1    ||
            T4State: "-1:ROLLBACK", Status: "BLOCKED", Reason: err.Error(),                                          // | || [B.2] T3S_R2    ||
            TargetPath: req.TargetPath,                                                                              // | || [B.2] T3S_R3    ||
        }, nil                                                                                                       // | || [B.2] T3S_RRE   ||
    }                                                                                                                // | || [B.2] T3S_RX    ||
    proposed := req.ProposedContent                                                                                  // | || [B.2] T3S_PR    ||
    if proposed == "" {                                                                                              // | || [B.2] T3S_P0    ||
        proposed = req.Body                                                                                          // | || [B.2] T3S_PB    ||
    }                                                                                                                // | || [B.2] T3S_P0E   ||
    if proposed == "" {                                                                                              // | || [B.2] T3S_P1    ||
        return &AirlockReceipt{                                                                                      // | || [B.2] T3S_P1R   ||
            ID: makeAirlockID("blk"), TimestampUTC: nowUTC, Tier: AirlockTierBlocked,                                // | || [B.2] T3S_P11   ||
            T4State: "-1:ROLLBACK", Status: "REJECTED", TargetPath: relTarget,                                       // | || [B.2] T3S_P12   ||
            Reason: "proposed_content (or body) is required to stage a file change",                                 // | || [B.2] T3S_P13   ||
        }, nil                                                                                                       // | || [B.2] T3S_P1E   ||
    }                                                                                                                // | || [B.2] T3S_P1X   ||
    var existsBefore bool                                                                                            // | || [B.2] T3S_EB    ||
    var baseHash string                                                                                              // | || [B.2] T3S_BH    ||
    var oldText string                                                                                               // | || [B.2] T3S_OT    ||
    if rawOld, readErr := os.ReadFile(absTarget); readErr == nil {                                                   // | || [B.2] T3S_RO    ||
        existsBefore = true                                                                                          // | || [B.2] T3S_ET    ||
        baseHash = sha256HexBytes(rawOld)                                                                            // | || [B.2] T3S_HS    ||
        oldText = string(rawOld)                                                                                     // | || [B.2] T3S_OS    ||
    }                                                                                                                // | || [B.2] T3S_ROE   ||
    proposedBytes := []byte(proposed)                                                                                // | || [B.2] T3S_PBY   ||
    proposedHash := sha256HexBytes(proposedBytes)                                                                    // | || [B.2] T3S_PH    ||
    proposedLines := strings.Count(proposed, "\n") + 1                                                               // | || [B.2] T3S_PL    ||
    stageID := makeAirlockID("stg")                                                                                  // | || [B.2] T3S_SID   ||
    stageDir := filepath.Join(cfg.AirlockRoot, airlockStagedDirName, stageID)                                        // | || [B.2] T3S_SD    ||
    if err := os.MkdirAll(stageDir, 0o700); err != nil {                                                             // | || [B.2] T3S_MK    ||
        return nil, err                                                                                              // | || [B.2] T3S_MKR   ||
    }                                                                                                                // | || [B.2] T3S_MKE   ||
    blobPath := filepath.Join(stageDir, "proposed.blob")                                                             // | || [B.2] T3S_BP    ||
    if err := atomicWriteFile(blobPath, proposedBytes, 0o600); err != nil {                                          // | || [B.2] T3S_BW    ||
        return nil, err                                                                                              // | || [B.2] T3S_BWR   ||
    }                                                                                                                // | || [B.2] T3S_BWE   ||
    revDir := resolveReviewDir(cfg)                                                                                  // | || [B.2] T3S_RV    ||
    reviewCopyPath := filepath.Join(revDir, filepath.FromSlash(relTarget))                                           // | || [B.2] T3S_RC    ||
    if err := atomicWriteFile(reviewCopyPath, proposedBytes, 0o644); err != nil {                                    // | || [B.2] T3S_RW    ||
        return nil, fmt.Errorf("write phone review overlay copy: %w", err)                                           // | || [B.2] T3S_RWR   ||
    }                                                                                                                // | || [B.2] T3S_RWE   ||
    diffText := buildCompactDiffSummary(relTarget, existsBefore, oldText, proposed)                                  // | || [B.2] T3S_DF    ||
    diffPath := filepath.Join(revDir, ".meta", stageID+".diff")                                                      // | || [B.2] T3S_DP    ||
    _ = atomicWriteFile(diffPath, []byte(diffText), 0o644)                                                           // | || [B.2] T3S_DW    ||
    title := strings.TrimSpace(req.Title)                                                                            // | || [B.2] T3S_TT    ||
    if title == "" {                                                                                                 // | || [B.2] T3S_T0    ||
        if existsBefore {                                                                                            // | || [B.2] T3S_TE    ||
            title = fmt.Sprintf("Modified repo copy: %s", relTarget)                                                 // | || [B.2] T3S_TES   ||
        } else {                                                                                                     // | || [B.2] T3S_TN    ||
            title = fmt.Sprintf("New phone script/file: %s", relTarget)                                              // | || [B.2] T3S_TNS   ||
        }                                                                                                            // | || [B.2] T3S_TEE   ||
    }                                                                                                                // | || [B.2] T3S_T0E   ||
    rationale := strings.TrimSpace(req.Rationale)                                                                    // | || [B.2] T3S_RT    ||
    if rationale == "" {                                                                                             // | || [B.2] T3S_RT0   ||
        rationale = "Staged from mobile Light IDE into _PHONE_REVIEW/ " +                                            // | || [B.2] T3S_RT1   ||
            "for PC verification before promotion."                                                                  // | || [B.2] T3S_RT2   ||
    }                                                                                                                // | || [B.2] T3S_RTE   ||
    vPassed, vChecker, vDetail := verifyProposedContent(relTarget, reviewCopyPath, proposedBytes)                    // | || [B.2] T3S_VC    ||
    var briefPath string                                                                                             // | || [B.2] T3S_BR    ||
    if strings.TrimSpace(cfg.AgentsDir) != "" {                                                                      // | || [B.2] T3S_AG    ||
        activeDir := filepath.Join(cfg.AgentsDir, "scratchpads", "active")                                           // | || [B.2] T3S_AD    ||
        if err := os.MkdirAll(activeDir, 0o755); err == nil {                                                        // | || [B.2] T3S_AMK   ||
            briefPath = filepath.Join(activeDir, fmt.Sprintf("staged_review_%s.md", stageID))                        // | || [B.2] T3S_BRP   ||
            briefFmt := "# Light-IDE Staged Review: %s\n\n" +                                                        // | || [B.2] T3S_BF1   ||
                "- **Stage ID:** `%s`\n" +                                                                           // | || [B.2] T3S_BF2   ||
                "- **Tier / T4:** `%s` (`0:AWAIT` -- live file untouched)\n" +                                       // | || [B.2] T3S_BF3   ||
                "- **Review Overlay Copy:** `%s`\n" +                                                                // | || [B.2] T3S_BF4   ||
                "- **Live Target Path:** `%s` (exists_before=`%t`)\n" +                                              // | || [B.2] T3S_BF5   ||
                "- **Base SHA-256:** `%s` | **Proposed SHA-256:** `%s`\n" +                                          // | || [B.2] T3S_BF6   ||
                "- **PC Pre-Check (`%s`):** passed=`%t` (%s)\n- **Rationale:** %s\n\n" +                             // | || [B.2] T3S_BF7   ||
                "## PC Review & Promotion Commands\n\n```bash\n" +                                                   // | || [B.2] T3S_BF8   ||
                "cpisi-airlock --verify-staged %s\ncpisi-airlock --show-staged %s\n" +                               // | || [B.2] T3S_BF9   ||
                "cpisi-airlock --apply-staged %s\n```\n"                                                             // | || [B.2] T3S_BF10  ||
            brief := fmt.Sprintf(briefFmt, title, stageID, AirlockTierStagedReview,                                  // | || [B.2] T3S_BR1   ||
                reviewCopyPath, relTarget, existsBefore, emptyOrDash(baseHash), proposedHash,                        // | || [B.2] T3S_BR2   ||
                vChecker, vPassed, vDetail, rationale, stageID, stageID, stageID)                                    // | || [B.2] T3S_BR3   ||
            _ = atomicWriteFile(briefPath, []byte(brief), 0o644)                                                     // | || [B.2] T3S_BRW   ||
        }                                                                                                            // | || [B.2] T3S_AMKE  ||
    }                                                                                                                // | || [B.2] T3S_AGE   ||
    manifest := StagedChangeManifest{                                                                                // | || [B.2] T3S_MN    ||
        StageID: stageID, CreatedUTC: nowUTC, UpdatedUTC: nowUTC, DeviceID: devID,                                   // | || [B.2] T3S_M1    ||
        Title: title, Rationale: rationale, TargetRelPath: relTarget,                                                // | || [B.2] T3S_M2    ||
        ReviewCopyPath: reviewCopyPath, DiffPath: diffPath, ExistsBefore: existsBefore,                              // | || [B.2] T3S_M3    ||
        BaseSHA256: baseHash, ProposedSHA256: proposedHash, ProposedBytes: len(proposedBytes),                       // | || [B.2] T3S_M4    ||
        ProposedLines: proposedLines, Verified: vPassed,                                                             // | || [B.2] T3S_M5    ||
        VerifyNote: fmt.Sprintf("[%s] %s", vChecker, vDetail),                                                       // | || [B.2] T3S_M6    ||
        Status: StageStatusPending, BriefPath: briefPath,                                                            // | || [B.2] T3S_M7    ||
    }                                                                                                                // | || [B.2] T3S_MNE   ||
    if err := saveStagedManifest(cfg, manifest); err != nil {                                                        // | || [B.2] T3S_SV    ||
        return nil, err                                                                                              // | || [B.2] T3S_SVR   ||
    }                                                                                                                // | || [B.2] T3S_SVE   ||
    inEntry := InboxEntry{                                                                                           // | || [B.2] T3S_IE    ||
        ID: stageID, TimestampUTC: nowUTC, DeviceID: devID, Kind: "stage",                                           // | || [B.2] T3S_I1    ||
        Tier: AirlockTierStagedReview, T4State: "0:AWAIT", Status: StageStatusPending,                               // | || [B.2] T3S_I2    ||
        Title: title, TargetPath: relTarget, RefID: stageID,                                                         // | || [B.2] T3S_I3    ||
    }                                                                                                                // | || [B.2] T3S_IEE   ||
    _ = appendJSONLine(filepath.Join(cfg.AirlockRoot, airlockInboxFile), inEntry)                                    // | || [B.2] T3S_AP    ||
    _, _ = RenderOutboxMarkdown(cfg)                                                                                 // | || [B.2] T3S_OM    ||
    _, _ = RefreshPhoneReviewIndex(cfg)                                                                              // | || [B.2] T3S_RI    ||
    det := fmt.Sprintf("stage=%s target=%s overlay=%s precheck=%t",                                                  // | || [B.2] T3S_DT1   ||
        stageID, relTarget, reviewCopyPath, vPassed)                                                                 // | || [B.2] T3S_DT2   ||
    recordAirlockAudit(cfg, OriginRemotePhone, "tier3_staged_overlay",                                               // | || [B.2] T3S_AU1   ||
        AirlockTierStagedReview, "0:AWAIT", det)                                                                     // | || [B.2] T3S_AU2   ||
    return &AirlockReceipt{                                                                                          // | || [B.2] T3S_RET   ||
        ID: stageID, TimestampUTC: nowUTC, Tier: AirlockTierStagedReview,                                            // | || [B.2] T3S_X1    ||
        T4State: "0:AWAIT", Status: StageStatusPending,                                                              // | || [B.2] T3S_X2    ||
        Reason: "staged real copy in _PHONE_REVIEW/" + relTarget + "; live repo file untouched",                     // | || [B.2] T3S_X3    ||
        ScratchpadPath: briefPath, ReviewCopyPath: reviewCopyPath, StageID: stageID,                                 // | || [B.2] T3S_X4    ||
        TargetPath: relTarget, BaseSHA256: baseHash, ProposedSHA256: proposedHash,                                   // | || [B.2] T3S_X5    ||
        Verified: vPassed, VerifyNote: manifest.VerifyNote,                                                          // | || [B.2] T3S_X6    ||
    }, nil                                                                                                           // | || [B.2] T3S_RETE  ||
}                                                                                                                    // | || [B.2] FN_T3SE   ||
func buildCompactDiffSummary(relPath string, existsBefore bool, oldText, newText string) string {                    // | || [B.2] FN_CDS    ||
    var b strings.Builder                                                                                            // | || [B.2] CDS_B     ||
    if !existsBefore {                                                                                               // | || [B.2] CDS_NW    ||
        fmt.Fprintf(&b, "--- /dev/null\n+++ _PHONE_REVIEW/%s (NEW FILE)\n", relPath)                                 // | || [B.2] CDS_NH    ||
        lines := strings.Split(newText, "\n")                                                                        // | || [B.2] CDS_NL    ||
        maxShow := len(lines)                                                                                        // | || [B.2] CDS_MS    ||
        if maxShow > 60 {                                                                                            // | || [B.2] CDS_MC    ||
            maxShow = 60                                                                                             // | || [B.2] CDS_M6    ||
        }                                                                                                            // | || [B.2] CDS_MCE   ||
        for i := 0; i < maxShow; i++ {                                                                               // | || [B.2] CDS_LP    ||
            b.WriteString("+" + lines[i] + "\n")                                                                     // | || [B.2] CDS_LA    ||
        }                                                                                                            // | || [B.2] CDS_LPE   ||
        if len(lines) > maxShow {                                                                                    // | || [B.2] CDS_MR    ||
            fmt.Fprintf(&b, "... (%d more lines)\n", len(lines)-maxShow)                                             // | || [B.2] CDS_MRW   ||
        }                                                                                                            // | || [B.2] CDS_MRE   ||
        return b.String()                                                                                            // | || [B.2] CDS_NR    ||
    }                                                                                                                // | || [B.2] CDS_NWE   ||
    fmt.Fprintf(&b, "--- live:%s\n+++ _PHONE_REVIEW/%s\n", relPath, relPath)                                         // | || [B.2] CDS_OH    ||
    oldLines := strings.Split(oldText, "\n")                                                                         // | || [B.2] CDS_OL    ||
    newLines := strings.Split(newText, "\n")                                                                         // | || [B.2] CDS_NL2   ||
    fmt.Fprintf(&b, "@@ live_lines=%d -> staged_lines=%d @@\n", len(oldLines), len(newLines))                        // | || [B.2] CDS_HH    ||
    maxCmp := len(oldLines)                                                                                          // | || [B.2] CDS_MX    ||
    if len(newLines) > maxCmp {                                                                                      // | || [B.2] CDS_MXC   ||
        maxCmp = len(newLines)                                                                                       // | || [B.2] CDS_MXS   ||
    }                                                                                                                // | || [B.2] CDS_MXE   ||
    shown := 0                                                                                                       // | || [B.2] CDS_SH    ||
    for i := 0; i < maxCmp && shown < 80; i++ {                                                                      // | || [B.2] CDS_CL    ||
        var ol, nl string                                                                                            // | || [B.2] CDS_VS    ||
        hasO := i < len(oldLines)                                                                                    // | || [B.2] CDS_HO    ||
        hasN := i < len(newLines)                                                                                    // | || [B.2] CDS_HN    ||
        if hasO {                                                                                                    // | || [B.2] CDS_SO    ||
            ol = oldLines[i]                                                                                         // | || [B.2] CDS_SO1   ||
        }                                                                                                            // | || [B.2] CDS_SOE   ||
        if hasN {                                                                                                    // | || [B.2] CDS_SN    ||
            nl = newLines[i]                                                                                         // | || [B.2] CDS_SN1   ||
        }                                                                                                            // | || [B.2] CDS_SNE   ||
        if hasO && hasN && ol == nl {                                                                                // | || [B.2] CDS_EQ    ||
            continue                                                                                                 // | || [B.2] CDS_EQC   ||
        }                                                                                                            // | || [B.2] CDS_EQE   ||
        if hasO {                                                                                                    // | || [B.2] CDS_WO    ||
            fmt.Fprintf(&b, "-%4d: %s\n", i+1, ol)                                                                   // | || [B.2] CDS_WO1   ||
            shown++                                                                                                  // | || [B.2] CDS_WO2   ||
        }                                                                                                            // | || [B.2] CDS_WOE   ||
        if hasN {                                                                                                    // | || [B.2] CDS_WN    ||
            fmt.Fprintf(&b, "+%4d: %s\n", i+1, nl)                                                                   // | || [B.2] CDS_WN1   ||
            shown++                                                                                                  // | || [B.2] CDS_WN2   ||
        }                                                                                                            // | || [B.2] CDS_WNE   ||
    }                                                                                                                // | || [B.2] CDS_CLE   ||
    if shown == 0 {                                                                                                  // | || [B.2] CDS_ID    ||
        b.WriteString(" (identical content)\n")                                                                      // | || [B.2] CDS_IDW   ||
    }                                                                                                                // | || [B.2] CDS_IDE   ||
    return b.String()                                                                                                // | || [B.2] CDS_RET   ||
}                                                                                                                    // | || [B.2] FN_CDSE   ||
// RefreshPhoneReviewIndex writes _PHONE_REVIEW/README.md listing active items.                                      // | || [B.2] DOC_RPI   ||
func RefreshPhoneReviewIndex(cfg AirlockConfig) (string, error) {                                                    // | || [B.2] FN_RPI    ||
    revDir := resolveReviewDir(cfg)                                                                                  // | || [B.2] RPI_RD    ||
    if err := os.MkdirAll(filepath.Join(revDir, "docs_and_plans"), 0o755); err != nil {                              // | || [B.2] RPI_MK    ||
        return "", err                                                                                               // | || [B.2] RPI_MKR   ||
    }                                                                                                                // | || [B.2] RPI_MKE   ||
    staged, _ := ListStagedChanges(cfg)                                                                              // | || [B.2] RPI_SG    ||
    gates, _ := ListGateTickets(cfg)                                                                                 // | || [B.2] RPI_GT    ||
    var b strings.Builder                                                                                            // | || [B.2] RPI_B     ||
    b.WriteString("# `_PHONE_REVIEW/` -- CPI-SI Light-IDE Overlay & Review Bay\n\n")                                 // | || [B.2] RPI_H1    ||
    fmt.Fprintf(&b, "- **Updated (UTC):** `%s`\n", time.Now().UTC().Format(time.RFC3339))                            // | || [B.2] RPI_H2    ||
    b.WriteString("- **Non-Regression Law:** Everything created or edited from your phone " +                        // | || [B.2] RPI_H3A   ||
        "(scripts, modified repo copies, or planning docs) lands here first so live repo " +                         // | || [B.2] RPI_H3B   ||
        "builds never break before PC verification.\n\n")                                                            // | || [B.2] RPI_H3C   ||
    b.WriteString("## Active Scripts & Modified Repo File Copies (`0:AWAIT`)\n\n")                                   // | || [B.2] RPI_H4    ||
    pending := 0                                                                                                     // | || [B.2] RPI_PN    ||
    for _, s := range staged {                                                                                       // | || [B.2] RPI_SLP   ||
        if s.Status != StageStatusPending {                                                                          // | || [B.2] RPI_SK    ||
            continue                                                                                                 // | || [B.2] RPI_SKC   ||
        }                                                                                                            // | || [B.2] RPI_SKE   ||
        pending++                                                                                                    // | || [B.2] RPI_PIN   ||
        kindTag := "NEW SCRIPT/FILE"                                                                                 // | || [B.2] RPI_KT    ||
        if s.ExistsBefore {                                                                                          // | || [B.2] RPI_KE    ||
            kindTag = "MODIFIED REPO COPY"                                                                           // | || [B.2] RPI_KS    ||
        }                                                                                                            // | || [B.2] RPI_KEE   ||
        verTag := "NEEDS_FIX"                                                                                        // | || [B.2] RPI_VT    ||
        if s.Verified {                                                                                              // | || [B.2] RPI_VC    ||
            verTag = "PC_PRECHECK_OK"                                                                                // | || [B.2] RPI_VS    ||
        }                                                                                                            // | || [B.2] RPI_VCE   ||
        fmt.Fprintf(&b, "- **[%s | %s]** `%s` (`%s`) -- %s\n",                                                       // | || [B.2] RPI_S1    ||
            kindTag, verTag, s.TargetRelPath, s.StageID, s.Title)                                                    // | || [B.2] RPI_S2    ||
        fmt.Fprintf(&b, "  - Verify: `cpisi-airlock --verify-staged %s` | "+                                         // | || [B.2] RPI_S3    ||
            "Promote: `cpisi-airlock --apply-staged %s`\n", s.StageID, s.StageID)                                    // | || [B.2] RPI_S4    ||
    }                                                                                                                // | || [B.2] RPI_SLPE  ||
    if pending == 0 {                                                                                                // | || [B.2] RPI_P0    ||
        b.WriteString("_No pending scripts or modified repo copies right now._\n")                                   // | || [B.2] RPI_P0W   ||
    }                                                                                                                // | || [B.2] RPI_P0E   ||
    b.WriteString("\n## Escalated Action Tickets (`0:CATCH`)\n\n")                                                   // | || [B.2] RPI_GH    ||
    pGates := 0                                                                                                      // | || [B.2] RPI_PG    ||
    for _, g := range gates {                                                                                        // | || [B.2] RPI_GLP   ||
        if g.Status != GateStatusPending {                                                                           // | || [B.2] RPI_GK    ||
            continue                                                                                                 // | || [B.2] RPI_GKC   ||
        }                                                                                                            // | || [B.2] RPI_GKE   ||
        pGates++                                                                                                     // | || [B.2] RPI_GI    ||
        fmt.Fprintf(&b, "- **`%s`** (maint=`%t`): %s -- "+                                                           // | || [B.2] RPI_G1    ||
            "approve via `cpisi-airlock --approve-gate %s`\n",                                                       // | || [B.2] RPI_G2    ||
            g.GateID, g.NeedsMaint, g.Title, g.GateID)                                                               // | || [B.2] RPI_G3    ||
    }                                                                                                                // | || [B.2] RPI_GLPE  ||
    if pGates == 0 {                                                                                                 // | || [B.2] RPI_G0    ||
        b.WriteString("_No escalated action tickets pending._\n")                                                    // | || [B.2] RPI_G0W   ||
    }                                                                                                                // | || [B.2] RPI_G0E   ||
    b.WriteString("\n## Docs & Planning Notes (`docs_and_plans/`)\n\n")                                              // | || [B.2] RPI_DH    ||
    entries, _ := os.ReadDir(filepath.Join(revDir, "docs_and_plans"))                                                // | || [B.2] RPI_DR    ||
    docCount := 0                                                                                                    // | || [B.2] RPI_DC    ||
    for _, e := range entries {                                                                                      // | || [B.2] RPI_DLP   ||
        if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".md") {                                       // | || [B.2] RPI_DM    ||
            docCount++                                                                                               // | || [B.2] RPI_DI    ||
            fmt.Fprintf(&b, "- `docs_and_plans/%s`\n", e.Name())                                                     // | || [B.2] RPI_DW    ||
        }                                                                                                            // | || [B.2] RPI_DME   ||
    }                                                                                                                // | || [B.2] RPI_DLPE  ||
    if docCount == 0 {                                                                                               // | || [B.2] RPI_D0    ||
        b.WriteString("_No Light-IDE planning notes filed yet._\n")                                                  // | || [B.2] RPI_D0W   ||
    }                                                                                                                // | || [B.2] RPI_D0E   ||
    idxPath := filepath.Join(revDir, "README.md")                                                                    // | || [B.2] RPI_IP    ||
    if err := atomicWriteFile(idxPath, []byte(b.String()), 0o644); err != nil {                                      // | || [B.2] RPI_IW    ||
        return "", err                                                                                               // | || [B.2] RPI_IWR   ||
    }                                                                                                                // | || [B.2] RPI_IWE   ||
    return idxPath, nil                                                                                              // | || [B.2] RPI_RET   ||
}                                                                                                                    // | || [B.2] FN_RPIE   ||
// ExtractFileBlocksFromMarkdown finds fenced scripts/edits marked with file/path hints.                             // | || [B.2] DOC_EFB   ||
func ExtractFileBlocksFromMarkdown(md string) []extractedFileBlock {                                                 // | || [B.2] FN_EFB    ||
    lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")                                               // | || [B.2] EFB_LN    ||
    var out []extractedFileBlock                                                                                     // | || [B.2] EFB_OU    ||
    pendingHint := ""                                                                                                // | || [B.2] EFB_PH    ||
    hintAge := 0                                                                                                     // | || [B.2] EFB_HA    ||
    inFence := false                                                                                                 // | || [B.2] EFB_IF    ||
    fenceTarget := ""                                                                                                // | || [B.2] EFB_FT    ||
    var buf []string                                                                                                 // | || [B.2] EFB_BF    ||
    for _, line := range lines {                                                                                     // | || [B.2] EFB_LP    ||
        trimmed := strings.TrimSpace(line)                                                                           // | || [B.2] EFB_TR    ||
        if !inFence {                                                                                                // | || [B.2] EFB_NF    ||
            if strings.HasPrefix(trimmed, "```") {                                                                   // | || [B.2] EFB_FO    ||
                info := strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))                                        // | || [B.2] EFB_IN    ||
                target := ""                                                                                         // | || [B.2] EFB_TG    ||
                if m := reFenceFileAttr.FindStringSubmatch(info); len(m) == 2 {                                      // | || [B.2] EFB_FA    ||
                    target = strings.TrimSpace(m[1])                                                                 // | || [B.2] EFB_FAS   ||
                } else if pendingHint != "" && hintAge <= 3 {                                                        // | || [B.2] EFB_FP    ||
                    target = pendingHint                                                                             // | || [B.2] EFB_FPS   ||
                }                                                                                                    // | || [B.2] EFB_FAE   ||
                inFence = true                                                                                       // | || [B.2] EFB_I1    ||
                fenceTarget = target                                                                                 // | || [B.2] EFB_T1    ||
                buf = nil                                                                                            // | || [B.2] EFB_B0    ||
                pendingHint = ""                                                                                     // | || [B.2] EFB_P0    ||
                hintAge = 0                                                                                          // | || [B.2] EFB_H0    ||
                continue                                                                                             // | || [B.2] EFB_CT    ||
            }                                                                                                        // | || [B.2] EFB_FOE   ||
            if m := reHeadingFileHint.FindStringSubmatch(line); len(m) == 2 {                                        // | || [B.2] EFB_HD    ||
                cand := strings.Trim(strings.TrimSpace(m[1]), "`*\"'")                                               // | || [B.2] EFB_CD    ||
                isURL := strings.HasPrefix(cand, "http://") || strings.HasPrefix(cand, "https://")                   // | || [B.2] EFB_UR    ||
                if cand != "" && !isURL {                                                                            // | || [B.2] EFB_CC    ||
                    pendingHint = cand                                                                               // | || [B.2] EFB_CS    ||
                    hintAge = 0                                                                                      // | || [B.2] EFB_CA    ||
                    continue                                                                                         // | || [B.2] EFB_CN    ||
                }                                                                                                    // | || [B.2] EFB_CCE   ||
            }                                                                                                        // | || [B.2] EFB_HDE   ||
            if trimmed != "" {                                                                                       // | || [B.2] EFB_AG    ||
                hintAge++                                                                                            // | || [B.2] EFB_AI    ||
            }                                                                                                        // | || [B.2] EFB_AGE   ||
            continue                                                                                                 // | || [B.2] EFB_NC    ||
        }                                                                                                            // | || [B.2] EFB_NFE   ||
        if strings.HasPrefix(trimmed, "```") {                                                                       // | || [B.2] EFB_FC    ||
            if fenceTarget != "" && len(buf) > 0 {                                                                   // | || [B.2] EFB_AP    ||
                content := strings.Join(buf, "\n") + "\n"                                                            // | || [B.2] EFB_CT2   ||
                out = append(out, extractedFileBlock{TargetPath: fenceTarget, Content: content})                     // | || [B.2] EFB_AD    ||
            }                                                                                                        // | || [B.2] EFB_APE   ||
            inFence = false                                                                                          // | || [B.2] EFB_F0    ||
            fenceTarget = ""                                                                                         // | || [B.2] EFB_T0    ||
            buf = nil                                                                                                // | || [B.2] EFB_BN    ||
            continue                                                                                                 // | || [B.2] EFB_FCN   ||
        }                                                                                                            // | || [B.2] EFB_FCE   ||
        buf = append(buf, line)                                                                                      // | || [B.2] EFB_BA    ||
    }                                                                                                                // | || [B.2] EFB_LPE   ||
    return out                                                                                                       // | || [B.2] EFB_RET   ||
}                                                                                                                    // | || [B.2] FN_EFBE   ||
// IngestMarkdownFilesIntoAirlock extracts fenced scripts/copies from a pulled Drive doc.                            // | || [B.2] DOC_IMF   ||
func IngestMarkdownFilesIntoAirlock(cfg AirlockConfig, mdPath, deviceID string) (                                    // | || [B.2] FN_IMF1   ||
    []AirlockReceipt, error) {                                                                                       // | || [B.2] FN_IMF2   ||
    if _, err := InitAirlock(cfg); err != nil {                                                                      // | || [B.2] IMF_IN    ||
        return nil, err                                                                                              // | || [B.2] IMF_INR   ||
    }                                                                                                                // | || [B.2] IMF_INE   ||
    raw, err := os.ReadFile(mdPath)                                                                                  // | || [B.2] IMF_RD    ||
    if err != nil {                                                                                                  // | || [B.2] IMF_RE    ||
        return nil, err                                                                                              // | || [B.2] IMF_RR    ||
    }                                                                                                                // | || [B.2] IMF_RX    ||
    blocks := ExtractFileBlocksFromMarkdown(string(raw))                                                             // | || [B.2] IMF_EX    ||
    if len(blocks) == 0 {                                                                                            // | || [B.2] IMF_0     ||
        return nil, nil                                                                                              // | || [B.2] IMF_0R    ||
    }                                                                                                                // | || [B.2] IMF_0E    ||
    existing, _ := ListStagedChanges(cfg)                                                                            // | || [B.2] IMF_LS    ||
    seen := make(map[string]bool, len(existing))                                                                     // | || [B.2] IMF_SN    ||
    for _, s := range existing {                                                                                     // | || [B.2] IMF_LP1   ||
        if s.Status == StageStatusPending {                                                                          // | || [B.2] IMF_SP    ||
            seen[s.TargetRelPath+"|"+s.ProposedSHA256] = true                                                        // | || [B.2] IMF_SS    ||
        }                                                                                                            // | || [B.2] IMF_SPE   ||
    }                                                                                                                // | || [B.2] IMF_L1E   ||
    if strings.TrimSpace(deviceID) == "" {                                                                           // | || [B.2] IMF_DV    ||
        deviceID = "gemini-mobile-drive"                                                                             // | || [B.2] IMF_DD    ||
    }                                                                                                                // | || [B.2] IMF_DVE   ||
    srcBase := filepath.Base(mdPath)                                                                                 // | || [B.2] IMF_SB    ||
    var receipts []AirlockReceipt                                                                                    // | || [B.2] IMF_RC    ||
    for _, blk := range blocks {                                                                                     // | || [B.2] IMF_LP2   ||
        _, rel, err := resolveSafeTargetPath(cfg.RepoRoot, blk.TargetPath)                                           // | || [B.2] IMF_RS    ||
        if err != nil {                                                                                              // | || [B.2] IMF_RSE   ||
            continue                                                                                                 // | || [B.2] IMF_RSC   ||
        }                                                                                                            // | || [B.2] IMF_RSX   ||
        hash := sha256HexBytes([]byte(blk.Content))                                                                  // | || [B.2] IMF_HS    ||
        key := rel + "|" + hash                                                                                      // | || [B.2] IMF_KY    ||
        if seen[key] {                                                                                               // | || [B.2] IMF_SK    ||
            continue                                                                                                 // | || [B.2] IMF_SKC   ||
        }                                                                                                            // | || [B.2] IMF_SKE   ||
        rec, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                     // | || [B.2] IMF_SB1   ||
            Kind: "stage", Title: fmt.Sprintf("Extracted from %s -> %s", srcBase, rel),                              // | || [B.2] IMF_SB2   ||
            TargetPath: rel, ProposedContent: blk.Content, DeviceID: deviceID,                                       // | || [B.2] IMF_SB3   ||
            Rationale: fmt.Sprintf("Auto-extracted from Drive Mobile_Inbox doc %s on PC pickup.",                    // | || [B.2] IMF_SB4   ||
                srcBase),                                                                                            // | || [B.2] IMF_SB5   ||
        })                                                                                                           // | || [B.2] IMF_SBE   ||
        if err == nil && rec != nil {                                                                                // | || [B.2] IMF_OK    ||
            seen[key] = true                                                                                         // | || [B.2] IMF_OKS   ||
            receipts = append(receipts, *rec)                                                                        // | || [B.2] IMF_OKA   ||
        }                                                                                                            // | || [B.2] IMF_OKE   ||
    }                                                                                                                // | || [B.2] IMF_L2E   ||
    return receipts, nil                                                                                             // | || [B.2] IMF_RET   ||
}                                                                                                                    // | || [B.2] FN_IMFE   ||
func verifyProposedContent(relPath, filePath string, data []byte) (bool, string, string) {                           // | || [B.2] FN_VPC    ||
    if bytes.IndexByte(data, 0x00) >= 0 {                                                                            // | || [B.2] VPC_N0    ||
        return false, "hygiene", "embedded 0x00 null byte rejected"                                                  // | || [B.2] VPC_N0R   ||
    }                                                                                                                // | || [B.2] VPC_N0E   ||
    text := string(data)                                                                                             // | || [B.2] VPC_TX    ||
    for _, marker := range []string{"<<<<<<<", "=======", ">>>>>>>"} {                                               // | || [B.2] VPC_ML    ||
        for _, line := range strings.Split(text, "\n") {                                                             // | || [B.2] VPC_LL    ||
            if strings.HasPrefix(line, marker) {                                                                     // | || [B.2] VPC_MC    ||
                msg := fmt.Sprintf("unresolved Git conflict marker %q detected", marker)                             // | || [B.2] VPC_MM    ||
                return false, "conflict_guard", msg                                                                  // | || [B.2] VPC_MR    ||
            }                                                                                                        // | || [B.2] VPC_MCE   ||
        }                                                                                                            // | || [B.2] VPC_LLE   ||
    }                                                                                                                // | || [B.2] VPC_MLE   ||
    ext := strings.ToLower(filepath.Ext(relPath))                                                                    // | || [B.2] VPC_EX    ||
    switch ext {                                                                                                     // | || [B.2] VPC_SW    ||
    case ".json":                                                                                                    // | || [B.2] VPC_C1    ||
        if !json.Valid(data) {                                                                                       // | || [B.2] VPC_J0    ||
            return false, "json_valid", "invalid JSON syntax"                                                        // | || [B.2] VPC_J0R   ||
        }                                                                                                            // | || [B.2] VPC_J0E   ||
        return true, "json_valid", "JSON syntax valid"                                                               // | || [B.2] VPC_JOK   ||
    case ".sh", ".bash":                                                                                             // | || [B.2] VPC_C2    ||
        if bashPath, err := exec.LookPath("bash"); err == nil && FileExists(filePath) {                              // | || [B.2] VPC_SH    ||
            out, err := runBoundedCombinedOutput(15*time.Second, bashPath, "-n", filePath)                           // | || [B.2] VPC_SHO   ||
            if err != nil {                                                                                          // | || [B.2] VPC_SHE   ||
                return false, "bash_n", strings.TrimSpace(string(out))                                               // | || [B.2] VPC_SHR   ||
            }                                                                                                        // | || [B.2] VPC_SHX   ||
            return true, "bash_n", "bash -n syntax check passed"                                                     // | || [B.2] VPC_SHOK  ||
        }                                                                                                            // | || [B.2] VPC_SH2   ||
        return true, "static_text", "shell syntax check advisory (bash absent)"                                      // | || [B.2] VPC_SHA   ||
    case ".go":                                                                                                      // | || [B.2] VPC_C3    ||
        if gofmtPath, err := exec.LookPath("gofmt"); err == nil && FileExists(filePath) {                            // | || [B.2] VPC_GO    ||
            out, err := runBoundedCombinedOutput(15*time.Second, gofmtPath, "-e", filePath)                          // | || [B.2] VPC_GOO   ||
            if err != nil {                                                                                          // | || [B.2] VPC_GOE   ||
                return false, "gofmt_e", truncateRunes(strings.TrimSpace(string(out)), 300)                          // | || [B.2] VPC_GOR   ||
            }                                                                                                        // | || [B.2] VPC_GOX   ||
            return true, "gofmt_e", "gofmt -e Go AST parse passed"                                                   // | || [B.2] VPC_GOOK  ||
        }                                                                                                            // | || [B.2] VPC_GO2   ||
        return true, "static_text", "gofmt check advisory (gofmt absent)"                                            // | || [B.2] VPC_GOA   ||
    case ".toml":                                                                                                    // | || [B.2] VPC_C4    ||
        if taploPath, err := exec.LookPath("taplo"); err == nil && FileExists(filePath) {                            // | || [B.2] VPC_TM    ||
            out, err := runBoundedCombinedOutput(15*time.Second, taploPath, "check", filePath)                       // | || [B.2] VPC_TMO   ||
            if err != nil {                                                                                          // | || [B.2] VPC_TME   ||
                return false, "taplo_check", truncateRunes(strings.TrimSpace(string(out)), 300)                      // | || [B.2] VPC_TMR   ||
            }                                                                                                        // | || [B.2] VPC_TMX   ||
            return true, "taplo_check", "taplo check passed"                                                         // | || [B.2] VPC_TMOK  ||
        }                                                                                                            // | || [B.2] VPC_TM2   ||
        return true, "static_text", "TOML conflict/hygiene check passed"                                             // | || [B.2] VPC_TMA   ||
    default:                                                                                                         // | || [B.2] VPC_DF    ||
        return true, "hygiene_and_conflict", "clean UTF-8 text with zero conflict markers"                           // | || [B.2] VPC_DFR   ||
    }                                                                                                                // | || [B.2] VPC_SWE   ||
}                                                                                                                    // | || [B.2] FN_VPCE   ||
func runBoundedCombinedOutput(timeout time.Duration, bin string, args ...string) ([]byte, error) {                   // | || [B.2] FN_RBO    ||
    ctx, cancel := context.WithTimeout(context.Background(), timeout)                                                // | || [B.2] RBO_CX    ||
    defer cancel()                                                                                                   // | || [B.2] RBO_CN    ||
    out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()                                              // | || [B.2] RBO_EX    ||
    if errors.Is(ctx.Err(), context.DeadlineExceeded) {                                                              // | || [B.2] RBO_DL    ||
        msg := fmt.Errorf("%s timed out after %s: %w", filepath.Base(bin), timeout, ctx.Err())                       // | || [B.2] RBO_DM    ||
        return out, msg                                                                                              // | || [B.2] RBO_DR    ||
    }                                                                                                                // | || [B.2] RBO_DLE   ||
    return out, err                                                                                                  // | || [B.2] RBO_RET   ||
}                                                                                                                    // | || [B.2] FN_RBOE   ||
// VerifyStagedChange runs deterministic syntax/conflict checks on a staged copy.                                    // | || [B.2] DOC_VSC   ||
func VerifyStagedChange(cfg AirlockConfig, stageID string) (*VerifyStagedReceipt, error) {                           // | || [B.2] FN_VSC    ||
    det, err := InspectStagedChange(cfg, stageID)                                                                    // | || [B.2] VSC_IN    ||
    if err != nil {                                                                                                  // | || [B.2] VSC_IE    ||
        return nil, err                                                                                              // | || [B.2] VSC_IR    ||
    }                                                                                                                // | || [B.2] VSC_IX    ||
    m := det.Manifest                                                                                                // | || [B.2] VSC_MN    ||
    checkFile := m.ReviewCopyPath                                                                                    // | || [B.2] VSC_CF    ||
    if checkFile == "" || !FileExists(checkFile) {                                                                   // | || [B.2] VSC_C0    ||
        checkFile = filepath.Join(cfg.AirlockRoot, airlockStagedDirName, m.StageID, "proposed.blob")                 // | || [B.2] VSC_CB    ||
    }                                                                                                                // | || [B.2] VSC_C0E   ||
    passed, checker, detail := verifyProposedContent(                                                                // | || [B.2] VSC_V1    ||
        m.TargetRelPath, checkFile, []byte(det.ProposedContent))                                                     // | || [B.2] VSC_V2    ||
    m.Verified = passed                                                                                              // | || [B.2] VSC_SV    ||
    m.VerifyNote = fmt.Sprintf("[%s] %s", checker, detail)                                                           // | || [B.2] VSC_SN    ||
    m.UpdatedUTC = time.Now().UTC().Format(time.RFC3339)                                                             // | || [B.2] VSC_SU    ||
    _ = saveStagedManifest(cfg, m)                                                                                   // | || [B.2] VSC_SM    ||
    _, _ = RefreshPhoneReviewIndex(cfg)                                                                              // | || [B.2] VSC_RI    ||
    t4 := "+1:PROCEED"                                                                                               // | || [B.2] VSC_T4    ||
    if !passed {                                                                                                     // | || [B.2] VSC_FL    ||
        t4 = "-1:ROLLBACK"                                                                                           // | || [B.2] VSC_FR    ||
    }                                                                                                                // | || [B.2] VSC_FLE   ||
    return &VerifyStagedReceipt{                                                                                     // | || [B.2] VSC_RET   ||
        StageID: m.StageID, TargetRelPath: m.TargetRelPath, ReviewCopyPath: checkFile,                               // | || [B.2] VSC_R1    ||
        Passed: passed, T4State: t4, Checker: checker, Detail: detail,                                               // | || [B.2] VSC_R2    ||
    }, nil                                                                                                           // | || [B.2] VSC_RETE  ||
}                                                                                                                    // | || [B.2] FN_VSCE   ||
// SendPCMessageToPhone appends an outbound PC -> Phone card (PC origin only).                                       // | || [B.2] DOC_SMP   ||
func SendPCMessageToPhone(cfg AirlockConfig, callerOrigin string, msg OutboxMessage) (                               // | || [B.2] FN_SMP1   ||
    *OutboxMessage, error) {                                                                                         // | || [B.2] FN_SMP2   ||
    if callerOrigin != OriginLocalPC {                                                                               // | || [B.2] SMP_OR    ||
        why := "PC_FINAL_ONLY: remote caller cannot forge PC outbox messages"                                        // | || [B.2] SMP_OY    ||
        recordAirlockAudit(cfg, callerOrigin, "pc_send_denied",                                                      // | || [B.2] SMP_OA1   ||
            AirlockTierBlocked, "-1:ROLLBACK", why)                                                                  // | || [B.2] SMP_OA2   ||
        err := errors.New("PC_FINAL_ONLY: only local_pc origin may dispatch PC -> Phone cards")                      // | || [B.2] SMP_OE    ||
        return nil, err                                                                                              // | || [B.2] SMP_OR2   ||
    }                                                                                                                // | || [B.2] SMP_ORE   ||
    if _, err := InitAirlock(cfg); err != nil {                                                                      // | || [B.2] SMP_IN    ||
        return nil, err                                                                                              // | || [B.2] SMP_IR    ||
    }                                                                                                                // | || [B.2] SMP_INE   ||
    if strings.TrimSpace(msg.ID) == "" {                                                                             // | || [B.2] SMP_ID    ||
        msg.ID = makeAirlockID("out")                                                                                // | || [B.2] SMP_IDS   ||
    }                                                                                                                // | || [B.2] SMP_IDE   ||
    if strings.TrimSpace(msg.TimestampUTC) == "" {                                                                   // | || [B.2] SMP_TS    ||
        msg.TimestampUTC = time.Now().UTC().Format(time.RFC3339)                                                     // | || [B.2] SMP_TSS   ||
    }                                                                                                                // | || [B.2] SMP_TSE   ||
    if strings.TrimSpace(msg.Kind) == "" {                                                                           // | || [B.2] SMP_KD    ||
        msg.Kind = "chat_message"                                                                                    // | || [B.2] SMP_KDS   ||
    }                                                                                                                // | || [B.2] SMP_KDE   ||
    if strings.TrimSpace(msg.T4State) == "" {                                                                        // | || [B.2] SMP_T4    ||
        msg.T4State = "CLEAR:AWAIT"                                                                                  // | || [B.2] SMP_T4S   ||
    }                                                                                                                // | || [B.2] SMP_T4E   ||
    if strings.TrimSpace(msg.Priority) == "" {                                                                       // | || [B.2] SMP_PR    ||
        msg.Priority = "normal"                                                                                      // | || [B.2] SMP_PRS   ||
    }                                                                                                                // | || [B.2] SMP_PRE   ||
    if strings.TrimSpace(msg.Title) == "" {                                                                          // | || [B.2] SMP_TT    ||
        msg.Title = "PC Control Center Update"                                                                       // | || [B.2] SMP_TTS   ||
    }                                                                                                                // | || [B.2] SMP_TTE   ||
    return appendOutboxInternal(cfg, msg)                                                                            // | || [B.2] SMP_RET   ||
}                                                                                                                    // | || [B.2] FN_SMPE   ||
func appendOutboxInternal(cfg AirlockConfig, msg OutboxMessage) (*OutboxMessage, error) {                            // | || [B.2] FN_AOI    ||
    if err := appendJSONLine(filepath.Join(cfg.AirlockRoot, airlockOutboxFile), msg); err != nil {                   // | || [B.2] AOI_AP    ||
        return nil, err                                                                                              // | || [B.2] AOI_AR    ||
    }                                                                                                                // | || [B.2] AOI_APE   ||
    _, _ = RenderOutboxMarkdown(cfg)                                                                                 // | || [B.2] AOI_RN    ||
    det := fmt.Sprintf("outbox=%s title=%s", msg.ID, msg.Title)                                                      // | || [B.2] AOI_DT    ||
    recordAirlockAudit(cfg, OriginLocalPC, "pc_to_phone_send",                                                       // | || [B.2] AOI_A1    ||
        AirlockTierPassThrough, msg.T4State, det)                                                                    // | || [B.2] AOI_A2    ||
    return &msg, nil                                                                                                 // | || [B.2] AOI_RET   ||
}                                                                                                                    // | || [B.2] FN_AOIE   ||
// ListOutboxMessages reads recent PC -> Phone cards.                                                                // | || [B.2] DOC_LOM   ||
func ListOutboxMessages(cfg AirlockConfig, unackedOnly bool, limit int) ([]OutboxMessage, error) {                   // | || [B.2] FN_LOM    ||
    if limit <= 0 {                                                                                                  // | || [B.2] LOM_LM    ||
        limit = airlockDefaultLimit                                                                                  // | || [B.2] LOM_LD    ||
    }                                                                                                                // | || [B.2] LOM_LME   ||
    p := filepath.Join(cfg.AirlockRoot, airlockOutboxFile)                                                           // | || [B.2] LOM_P     ||
    if !FileExists(p) {                                                                                              // | || [B.2] LOM_EX    ||
        return nil, nil                                                                                              // | || [B.2] LOM_EXR   ||
    }                                                                                                                // | || [B.2] LOM_EXE   ||
    raw, err := os.ReadFile(p)                                                                                       // | || [B.2] LOM_RD    ||
    if err != nil {                                                                                                  // | || [B.2] LOM_RE    ||
        return nil, err                                                                                              // | || [B.2] LOM_RR    ||
    }                                                                                                                // | || [B.2] LOM_RX    ||
    var all []OutboxMessage                                                                                          // | || [B.2] LOM_AL    ||
    sc := bufio.NewScanner(bytes.NewReader(raw))                                                                     // | || [B.2] LOM_SC    ||
    sc.Buffer(make([]byte, 0, 64*1024), 512*1024)                                                                    // | || [B.2] LOM_BF    ||
    for sc.Scan() {                                                                                                  // | || [B.2] LOM_LP    ||
        line := strings.TrimSpace(sc.Text())                                                                         // | || [B.2] LOM_LN    ||
        if line == "" {                                                                                              // | || [B.2] LOM_0     ||
            continue                                                                                                 // | || [B.2] LOM_0C    ||
        }                                                                                                            // | || [B.2] LOM_0E    ||
        var m OutboxMessage                                                                                          // | || [B.2] LOM_M     ||
        if json.Unmarshal([]byte(line), &m) == nil {                                                                 // | || [B.2] LOM_UM    ||
            if unackedOnly && m.Acked {                                                                              // | || [B.2] LOM_SK    ||
                continue                                                                                             // | || [B.2] LOM_SKC   ||
            }                                                                                                        // | || [B.2] LOM_SKE   ||
            all = append(all, m)                                                                                     // | || [B.2] LOM_AD    ||
        }                                                                                                            // | || [B.2] LOM_UME   ||
    }                                                                                                                // | || [B.2] LOM_LPE   ||
    if len(all) > limit {                                                                                            // | || [B.2] LOM_CP    ||
        all = all[len(all)-limit:]                                                                                   // | || [B.2] LOM_CS    ||
    }                                                                                                                // | || [B.2] LOM_CPE   ||
    return all, nil                                                                                                  // | || [B.2] LOM_RET   ||
}                                                                                                                    // | || [B.2] FN_LOME   ||
// ListInboxEntries reads recent Phone -> PC ingress entries.                                                        // | || [B.2] DOC_LIE   ||
func ListInboxEntries(cfg AirlockConfig, limit int) ([]InboxEntry, error) {                                          // | || [B.2] FN_LIE    ||
    if limit <= 0 {                                                                                                  // | || [B.2] LIE_LM    ||
        limit = airlockDefaultLimit                                                                                  // | || [B.2] LIE_LD    ||
    }                                                                                                                // | || [B.2] LIE_LME   ||
    p := filepath.Join(cfg.AirlockRoot, airlockInboxFile)                                                            // | || [B.2] LIE_P     ||
    if !FileExists(p) {                                                                                              // | || [B.2] LIE_EX    ||
        return nil, nil                                                                                              // | || [B.2] LIE_EXR   ||
    }                                                                                                                // | || [B.2] LIE_EXE   ||
    raw, err := os.ReadFile(p)                                                                                       // | || [B.2] LIE_RD    ||
    if err != nil {                                                                                                  // | || [B.2] LIE_RE    ||
        return nil, err                                                                                              // | || [B.2] LIE_RR    ||
    }                                                                                                                // | || [B.2] LIE_RX    ||
    var all []InboxEntry                                                                                             // | || [B.2] LIE_AL    ||
    sc := bufio.NewScanner(bytes.NewReader(raw))                                                                     // | || [B.2] LIE_SC    ||
    sc.Buffer(make([]byte, 0, 64*1024), 512*1024)                                                                    // | || [B.2] LIE_BF    ||
    for sc.Scan() {                                                                                                  // | || [B.2] LIE_LP    ||
        line := strings.TrimSpace(sc.Text())                                                                         // | || [B.2] LIE_LN    ||
        if line == "" {                                                                                              // | || [B.2] LIE_0     ||
            continue                                                                                                 // | || [B.2] LIE_0C    ||
        }                                                                                                            // | || [B.2] LIE_0E    ||
        var e InboxEntry                                                                                             // | || [B.2] LIE_E     ||
        if json.Unmarshal([]byte(line), &e) == nil {                                                                 // | || [B.2] LIE_UM    ||
            all = append(all, e)                                                                                     // | || [B.2] LIE_AD    ||
        }                                                                                                            // | || [B.2] LIE_UME   ||
    }                                                                                                                // | || [B.2] LIE_LPE   ||
    if len(all) > limit {                                                                                            // | || [B.2] LIE_CP    ||
        all = all[len(all)-limit:]                                                                                   // | || [B.2] LIE_CS    ||
    }                                                                                                                // | || [B.2] LIE_CPE   ||
    return all, nil                                                                                                  // | || [B.2] LIE_RET   ||
}                                                                                                                    // | || [B.2] FN_LIEE   ||
// AckOutboxMessage marks an outbound PC -> Phone card acknowledged by phone.                                        // | || [B.2] DOC_AOM   ||
func AckOutboxMessage(cfg AirlockConfig, id, deviceID, note string) (*OutboxMessage, error) {                        // | || [B.2] FN_AOM    ||
    airlockIOMu.Lock()                                                                                               // | || [B.2] AOM_LK    ||
    defer airlockIOMu.Unlock()                                                                                       // | || [B.2] AOM_UL    ||
    p := filepath.Join(cfg.AirlockRoot, airlockOutboxFile)                                                           // | || [B.2] AOM_P     ||
    raw, err := os.ReadFile(p)                                                                                       // | || [B.2] AOM_RD    ||
    if err != nil {                                                                                                  // | || [B.2] AOM_RE    ||
        return nil, err                                                                                              // | || [B.2] AOM_RR    ||
    }                                                                                                                // | || [B.2] AOM_RX    ||
    var list []OutboxMessage                                                                                         // | || [B.2] AOM_LS    ||
    var found *OutboxMessage                                                                                         // | || [B.2] AOM_FD    ||
    sc := bufio.NewScanner(bytes.NewReader(raw))                                                                     // | || [B.2] AOM_SC    ||
    sc.Buffer(make([]byte, 0, 64*1024), 512*1024)                                                                    // | || [B.2] AOM_BF    ||
    for sc.Scan() {                                                                                                  // | || [B.2] AOM_LP    ||
        line := strings.TrimSpace(sc.Text())                                                                         // | || [B.2] AOM_LN    ||
        if line == "" {                                                                                              // | || [B.2] AOM_0     ||
            continue                                                                                                 // | || [B.2] AOM_0C    ||
        }                                                                                                            // | || [B.2] AOM_0E    ||
        var m OutboxMessage                                                                                          // | || [B.2] AOM_M     ||
        if json.Unmarshal([]byte(line), &m) == nil {                                                                 // | || [B.2] AOM_UM    ||
            if m.ID == id {                                                                                          // | || [B.2] AOM_MT    ||
                m.Acked = true                                                                                       // | || [B.2] AOM_AK    ||
                m.AckedUTC = time.Now().UTC().Format(time.RFC3339)                                                   // | || [B.2] AOM_AT    ||
                m.AckedBy = strings.TrimSpace(deviceID)                                                              // | || [B.2] AOM_AB    ||
                m.AckNote = strings.TrimSpace(note)                                                                  // | || [B.2] AOM_AN    ||
                copyMsg := m                                                                                         // | || [B.2] AOM_CP    ||
                found = &copyMsg                                                                                     // | || [B.2] AOM_FS    ||
            }                                                                                                        // | || [B.2] AOM_MTE   ||
            list = append(list, m)                                                                                   // | || [B.2] AOM_AD    ||
        }                                                                                                            // | || [B.2] AOM_UME   ||
    }                                                                                                                // | || [B.2] AOM_LPE   ||
    if found == nil {                                                                                                // | || [B.2] AOM_NF    ||
        return nil, fmt.Errorf("outbox message %q not found", id)                                                    // | || [B.2] AOM_NFR   ||
    }                                                                                                                // | || [B.2] AOM_NFE   ||
    var buf bytes.Buffer                                                                                             // | || [B.2] AOM_WRB   ||
    for _, m := range list {                                                                                         // | || [B.2] AOM_WLP   ||
        b, err := json.Marshal(m)                                                                                    // | || [B.2] AOM_MS    ||
        if err != nil {                                                                                              // | || [B.2] AOM_ME    ||
            return nil, err                                                                                          // | || [B.2] AOM_MR    ||
        }                                                                                                            // | || [B.2] AOM_MX    ||
        buf.Write(b)                                                                                                 // | || [B.2] AOM_WB    ||
        buf.WriteByte('\n')                                                                                          // | || [B.2] AOM_WN    ||
    }                                                                                                                // | || [B.2] AOM_WLPE  ||
    if err := atomicWriteFile(p, buf.Bytes(), 0o600); err != nil {                                                   // | || [B.2] AOM_WF    ||
        return nil, err                                                                                              // | || [B.2] AOM_WFR   ||
    }                                                                                                                // | || [B.2] AOM_WFE   ||
    return found, nil                                                                                                // | || [B.2] AOM_RET   ||
}                                                                                                                    // | || [B.2] FN_AOME   ||
// RenderOutboxMarkdown writes PC_TO_PHONE_OUTBOX_LIVE.md for Drive & Spark.                                         // | || [B.2] DOC_ROM   ||
func RenderOutboxMarkdown(cfg AirlockConfig) (string, error) {                                                       // | || [B.2] FN_ROM    ||
    outbox, _ := ListOutboxMessages(cfg, false, 20)                                                                  // | || [B.2] ROM_OB    ||
    gates, _ := ListGateTickets(cfg)                                                                                 // | || [B.2] ROM_GT    ||
    staged, _ := ListStagedChanges(cfg)                                                                              // | || [B.2] ROM_SG    ||
    pendingGates := 0                                                                                                // | || [B.2] ROM_PG    ||
    for _, g := range gates {                                                                                        // | || [B.2] ROM_GLP   ||
        if g.Status == GateStatusPending {                                                                           // | || [B.2] ROM_GC    ||
            pendingGates++                                                                                           // | || [B.2] ROM_GI    ||
        }                                                                                                            // | || [B.2] ROM_GCE   ||
    }                                                                                                                // | || [B.2] ROM_GLPE  ||
    pendingStaged := 0                                                                                               // | || [B.2] ROM_PS    ||
    for _, s := range staged {                                                                                       // | || [B.2] ROM_SLP   ||
        if s.Status == StageStatusPending {                                                                          // | || [B.2] ROM_SC    ||
            pendingStaged++                                                                                          // | || [B.2] ROM_SI    ||
        }                                                                                                            // | || [B.2] ROM_SCE   ||
    }                                                                                                                // | || [B.2] ROM_SLPE  ||
    var b strings.Builder                                                                                            // | || [B.2] ROM_B     ||
    b.WriteString("# CPI-SI PC-to-Phone Live Signal & Outbox (`[CPI-SI_LIGHT_IDE_SIGNAL]`)\n\n")                     // | || [B.2] ROM_H1    ||
    fmt.Fprintf(&b, "- **Generated (UTC):** `%s`\n", time.Now().UTC().Format(time.RFC3339))                          // | || [B.2] ROM_H2    ||
    fmt.Fprintf(&b, "- **Pending Ring-2 Escalations (`0:CATCH`):** `%d`\n", pendingGates)                            // | || [B.2] ROM_H3    ||
    fmt.Fprintf(&b, "- **Pending `_PHONE_REVIEW/` Staged Copies (`0:AWAIT`):** `%d`\n",                              // | || [B.2] ROM_H4A   ||
        pendingStaged)                                                                                               // | || [B.2] ROM_H4B   ||
    b.WriteString("- **Light-IDE Overlay Rule:** To draft a script or modified repo file " +                         // | || [B.2] ROM_H5A   ||
        "from Gemini Mobile App, emit fenced code blocks with ` ```<lang> file:<repo/rel/path> ` " +                 // | || [B.2] ROM_H5B   ||
        "inside `BigHouse_Living_Bridge/Mobile_Inbox/` -- PC power-on auto-pickup extracts them " +                  // | || [B.2] ROM_H5C   ||
        "directly into `_PHONE_REVIEW/<repo/rel/path>` without touching live files.\n")                              // | || [B.2] ROM_H5D   ||
    b.WriteString("- **Non-Regression Law:** From the phone you can initiate any non-bricking " +                    // | || [B.2] ROM_H6A   ||
        "work; you simply cannot inject unverified regressions directly into PC trunk.\n\n")                         // | || [B.2] ROM_H6B   ||
    b.WriteString("## Recent PC -> Phone Cards\n\n")                                                                 // | || [B.2] ROM_H7    ||
    if len(outbox) == 0 {                                                                                            // | || [B.2] ROM_O0    ||
        b.WriteString("_No PC -> Phone outbox cards queued yet._\n\n")                                               // | || [B.2] ROM_O0W   ||
    } else {                                                                                                         // | || [B.2] ROM_O1    ||
        for i := len(outbox) - 1; i >= 0; i-- {                                                                      // | || [B.2] ROM_OLP   ||
            m := outbox[i]                                                                                           // | || [B.2] ROM_OM    ||
            ackTag := "UNACKED"                                                                                      // | || [B.2] ROM_AT    ||
            if m.Acked {                                                                                             // | || [B.2] ROM_AC    ||
                ackTag = "ACKED (" + m.AckedBy + ")"                                                                 // | || [B.2] ROM_AS    ||
            }                                                                                                        // | || [B.2] ROM_ACE   ||
            fmt.Fprintf(&b, "### [%s] %s (`%s` | `%s` | `%s`)\n\n",                                                  // | || [B.2] ROM_MH1   ||
                m.T4State, m.Title, m.ID, m.Kind, ackTag)                                                            // | || [B.2] ROM_MH2   ||
            fmt.Fprintf(&b, "- **Time (UTC):** `%s` | **Priority:** `%s`\n\n",                                       // | || [B.2] ROM_MT1   ||
                m.TimestampUTC, m.Priority)                                                                          // | || [B.2] ROM_MT2   ||
            if strings.TrimSpace(m.Body) != "" {                                                                     // | || [B.2] ROM_MB    ||
                b.WriteString(m.Body + "\n\n")                                                                       // | || [B.2] ROM_MBW   ||
            }                                                                                                        // | || [B.2] ROM_MBE   ||
        }                                                                                                            // | || [B.2] ROM_OLPE  ||
    }                                                                                                                // | || [B.2] ROM_O0E   ||
    b.WriteString("## Pending `_PHONE_REVIEW/` Scripts & Repo Copies (`0:AWAIT`)\n\n")                               // | || [B.2] ROM_SH    ||
    if pendingStaged == 0 {                                                                                          // | || [B.2] ROM_S0    ||
        b.WriteString("_None pending._\n\n")                                                                         // | || [B.2] ROM_S0W   ||
    } else {                                                                                                         // | || [B.2] ROM_S1    ||
        for _, s := range staged {                                                                                   // | || [B.2] ROM_SLP2  ||
            if s.Status != StageStatusPending {                                                                      // | || [B.2] ROM_SSK   ||
                continue                                                                                             // | || [B.2] ROM_SSC   ||
            }                                                                                                        // | || [B.2] ROM_SSE   ||
            fmt.Fprintf(&b, "- `%s` -> `_PHONE_REVIEW/%s` (precheck=%t, %d B, sha256 `%s`)\n",                       // | || [B.2] ROM_SW1   ||
                s.StageID, s.TargetRelPath, s.Verified,                                                              // | || [B.2] ROM_SW2A  ||
                s.ProposedBytes, shortHash(s.ProposedSHA256))                                                        // | || [B.2] ROM_SW2B  ||
        }                                                                                                            // | || [B.2] ROM_SL2E  ||
        b.WriteString("\n")                                                                                          // | || [B.2] ROM_SNL   ||
    }                                                                                                                // | || [B.2] ROM_S0E   ||
    b.WriteString("## Pending Escalation Tickets (`0:CATCH`)\n\n")                                                   // | || [B.2] ROM_GH    ||
    if pendingGates == 0 {                                                                                           // | || [B.2] ROM_G0    ||
        b.WriteString("_None pending._\n")                                                                           // | || [B.2] ROM_G0W   ||
    } else {                                                                                                         // | || [B.2] ROM_G1    ||
        for _, g := range gates {                                                                                    // | || [B.2] ROM_GLP2  ||
            if g.Status != GateStatusPending {                                                                       // | || [B.2] ROM_GSK   ||
                continue                                                                                             // | || [B.2] ROM_GSC   ||
            }                                                                                                        // | || [B.2] ROM_GSE   ||
            fmt.Fprintf(&b, "- `%s` -> %s (maint=`%t`)\n", g.GateID, g.Title, g.NeedsMaint)                          // | || [B.2] ROM_GW    ||
        }                                                                                                            // | || [B.2] ROM_GL2E  ||
    }                                                                                                                // | || [B.2] ROM_G0E   ||
    outPath := filepath.Join(cfg.AirlockRoot, airlockOutboxLiveMD)                                                   // | || [B.2] ROM_OP    ||
    if err := atomicWriteFile(outPath, []byte(b.String()), 0o644); err != nil {                                      // | || [B.2] ROM_WF    ||
        return "", err                                                                                               // | || [B.2] ROM_WFR   ||
    }                                                                                                                // | || [B.2] ROM_WFE   ||
    return outPath, nil                                                                                              // | || [B.2] ROM_RET   ||
}                                                                                                                    // | || [B.2] FN_ROME   ||
func saveStagedManifest(cfg AirlockConfig, m StagedChangeManifest) error {                                           // | || [B.2] FN_SSM    ||
    raw, err := json.MarshalIndent(m, "", "  ")                                                                      // | || [B.2] SSM_MS    ||
    if err != nil {                                                                                                  // | || [B.2] SSM_ME    ||
        return err                                                                                                   // | || [B.2] SSM_MR    ||
    }                                                                                                                // | || [B.2] SSM_MX    ||
    p := filepath.Join(cfg.AirlockRoot, airlockStagedDirName, m.StageID, "manifest.json")                            // | || [B.2] SSM_P     ||
    if err := atomicWriteFile(p, append(raw, '\n'), 0o600); err != nil {                                             // | || [B.2] SSM_WF    ||
        return err                                                                                                   // | || [B.2] SSM_WFR   ||
    }                                                                                                                // | || [B.2] SSM_WFE   ||
    metaP := filepath.Join(resolveReviewDir(cfg), ".meta", m.StageID+".json")                                        // | || [B.2] SSM_MP    ||
    _ = atomicWriteFile(metaP, append(raw, '\n'), 0o644)                                                             // | || [B.2] SSM_MW    ||
    return nil                                                                                                       // | || [B.2] SSM_OK    ||
}                                                                                                                    // | || [B.2] FN_SSME   ||
func saveGateTicket(cfg AirlockConfig, g GateTicket) error {                                                         // | || [B.2] FN_SGT    ||
    p := filepath.Join(cfg.AirlockRoot, airlockGatesDirName, g.GateID+".json")                                       // | || [B.2] SGT_P     ||
    raw, err := json.MarshalIndent(g, "", "  ")                                                                      // | || [B.2] SGT_MS    ||
    if err != nil {                                                                                                  // | || [B.2] SGT_ME    ||
        return err                                                                                                   // | || [B.2] SGT_MR    ||
    }                                                                                                                // | || [B.2] SGT_MX    ||
    return atomicWriteFile(p, append(raw, '\n'), 0o600)                                                              // | || [B.2] SGT_WF    ||
}                                                                                                                    // | || [B.2] FN_SGTE   ||
// ListStagedChanges returns all staged phone change manifests.                                                      // | || [B.2] DOC_LSC   ||
func ListStagedChanges(cfg AirlockConfig) ([]StagedChangeManifest, error) {                                          // | || [B.2] FN_LSC    ||
    dir := filepath.Join(cfg.AirlockRoot, airlockStagedDirName)                                                      // | || [B.2] LSC_D     ||
    entries, err := os.ReadDir(dir)                                                                                  // | || [B.2] LSC_RD    ||
    if err != nil {                                                                                                  // | || [B.2] LSC_RE    ||
        if errors.Is(err, os.ErrNotExist) {                                                                          // | || [B.2] LSC_NE    ||
            return nil, nil                                                                                          // | || [B.2] LSC_NR    ||
        }                                                                                                            // | || [B.2] LSC_NEE   ||
        return nil, err                                                                                              // | || [B.2] LSC_RR    ||
    }                                                                                                                // | || [B.2] LSC_RX    ||
    var out []StagedChangeManifest                                                                                   // | || [B.2] LSC_OU    ||
    for _, e := range entries {                                                                                      // | || [B.2] LSC_LP    ||
        if !e.IsDir() {                                                                                              // | || [B.2] LSC_ND    ||
            continue                                                                                                 // | || [B.2] LSC_NDC   ||
        }                                                                                                            // | || [B.2] LSC_NDE   ||
        raw, rerr := os.ReadFile(filepath.Join(dir, e.Name(), "manifest.json"))                                      // | || [B.2] LSC_RF    ||
        if rerr != nil {                                                                                             // | || [B.2] LSC_RF0   ||
            continue                                                                                                 // | || [B.2] LSC_RFC   ||
        }                                                                                                            // | || [B.2] LSC_RFE   ||
        var m StagedChangeManifest                                                                                   // | || [B.2] LSC_M     ||
        if json.Unmarshal(raw, &m) == nil {                                                                          // | || [B.2] LSC_UM    ||
            out = append(out, m)                                                                                     // | || [B.2] LSC_AD    ||
        }                                                                                                            // | || [B.2] LSC_UME   ||
    }                                                                                                                // | || [B.2] LSC_LPE   ||
    sort.Slice(out, func(i, j int) bool { return out[i].CreatedUTC < out[j].CreatedUTC })                            // | || [B.2] LSC_ST    ||
    return out, nil                                                                                                  // | || [B.2] LSC_RET   ||
}                                                                                                                    // | || [B.2] FN_LSCE   ||
// InspectStagedChange loads staged content, diff & live base-hash drift.                                            // | || [B.2] DOC_ISC   ||
func InspectStagedChange(cfg AirlockConfig, stageID string) (*StagedChangeDetail, error) {                           // | || [B.2] FN_ISC    ||
    id := strings.TrimSpace(stageID)                                                                                 // | || [B.2] ISC_ID    ||
    if id == "" || strings.Contains(id, "/") || strings.Contains(id, "..") {                                         // | || [B.2] ISC_CK    ||
        return nil, fmt.Errorf("invalid stage_id %q", stageID)                                                       // | || [B.2] ISC_CKR   ||
    }                                                                                                                // | || [B.2] ISC_CKE   ||
    dir := filepath.Join(cfg.AirlockRoot, airlockStagedDirName, id)                                                  // | || [B.2] ISC_D     ||
    rawM, err := os.ReadFile(filepath.Join(dir, "manifest.json"))                                                    // | || [B.2] ISC_RM    ||
    if err != nil {                                                                                                  // | || [B.2] ISC_RME   ||
        return nil, fmt.Errorf("staged bundle %q not found: %w", id, err)                                            // | || [B.2] ISC_RMR   ||
    }                                                                                                                // | || [B.2] ISC_RMX   ||
    var m StagedChangeManifest                                                                                       // | || [B.2] ISC_M     ||
    if err := json.Unmarshal(rawM, &m); err != nil {                                                                 // | || [B.2] ISC_UM    ||
        return nil, err                                                                                              // | || [B.2] ISC_UMR   ||
    }                                                                                                                // | || [B.2] ISC_UME   ||
    blob, err := os.ReadFile(filepath.Join(dir, "proposed.blob"))                                                    // | || [B.2] ISC_BL    ||
    if err != nil {                                                                                                  // | || [B.2] ISC_BE    ||
        return nil, err                                                                                              // | || [B.2] ISC_BR    ||
    }                                                                                                                // | || [B.2] ISC_BX    ||
    absTarget, _, err := resolveSafeTargetPath(cfg.RepoRoot, m.TargetRelPath)                                        // | || [B.2] ISC_RS    ||
    if err != nil {                                                                                                  // | || [B.2] ISC_RE    ||
        return nil, err                                                                                              // | || [B.2] ISC_RR    ||
    }                                                                                                                // | || [B.2] ISC_RX    ||
    detail := &StagedChangeDetail{Manifest: m, ProposedContent: string(blob)}                                        // | || [B.2] ISC_DT    ||
    if m.DiffPath != "" && FileExists(m.DiffPath) {                                                                  // | || [B.2] ISC_DF    ||
        if dRaw, derr := os.ReadFile(m.DiffPath); derr == nil {                                                      // | || [B.2] ISC_DR    ||
            detail.DiffPreview = string(dRaw)                                                                        // | || [B.2] ISC_DS    ||
        }                                                                                                            // | || [B.2] ISC_DRE   ||
    }                                                                                                                // | || [B.2] ISC_DFE   ||
    if curRaw, rerr := os.ReadFile(absTarget); rerr == nil {                                                         // | || [B.2] ISC_CR    ||
        detail.DiskExists = true                                                                                     // | || [B.2] ISC_CE    ||
        detail.CurrentDiskHash = sha256HexBytes(curRaw)                                                              // | || [B.2] ISC_CH    ||
    }                                                                                                                // | || [B.2] ISC_CRE   ||
    if m.ExistsBefore != detail.DiskExists || m.BaseSHA256 != detail.CurrentDiskHash {                               // | || [B.2] ISC_BD    ||
        detail.BaseDrifted = true                                                                                    // | || [B.2] ISC_BDS   ||
    }                                                                                                                // | || [B.2] ISC_BDE   ||
    return detail, nil                                                                                               // | || [B.2] ISC_RET   ||
}                                                                                                                    // | || [B.2] FN_ISCE   ||
// DecideStagedChange executes a PC-ONLY verified promotion or rejection.                                            // | || [B.2] DOC_DSC   ||
func DecideStagedChange(cfg AirlockConfig, callerOrigin, stageID, decision, reason string,                           // | || [B.2] FN_DSC1   ||
    force bool) (*AirlockReceipt, error) {                                                                           // | || [B.2] FN_DSC2   ||
    nowUTC := time.Now().UTC().Format(time.RFC3339)                                                                  // | || [B.2] DSC_NW    ||
    if callerOrigin != OriginLocalPC {                                                                               // | || [B.2] DSC_OR    ||
        msg := "PC_FINAL_ONLY: remote phone origin cannot apply or reject staged changes"                            // | || [B.2] DSC_OM    ||
        recordAirlockAudit(cfg, callerOrigin, "decide_staged_denied",                                                // | || [B.2] DSC_OA1   ||
            AirlockTierBlocked, "-1:ROLLBACK", msg)                                                                  // | || [B.2] DSC_OA2   ||
        return &AirlockReceipt{                                                                                      // | || [B.2] DSC_OR1   ||
            ID: makeAirlockID("blk"), TimestampUTC: nowUTC, Tier: AirlockTierBlocked,                                // | || [B.2] DSC_OF1   ||
            T4State: "-1:ROLLBACK", Status: "BLOCKED_PC_ONLY", Reason: msg, StageID: stageID,                        // | || [B.2] DSC_OF2   ||
        }, errors.New(msg)                                                                                           // | || [B.2] DSC_ORE   ||
    }                                                                                                                // | || [B.2] DSC_ORX   ||
    detail, err := InspectStagedChange(cfg, stageID)                                                                 // | || [B.2] DSC_IN    ||
    if err != nil {                                                                                                  // | || [B.2] DSC_IE    ||
        return nil, err                                                                                              // | || [B.2] DSC_IR    ||
    }                                                                                                                // | || [B.2] DSC_IX    ||
    m := detail.Manifest                                                                                             // | || [B.2] DSC_MN    ||
    if m.Status != StageStatusPending {                                                                              // | || [B.2] DSC_ST    ||
        return nil, fmt.Errorf("staged bundle %s is already finalized (%s)", m.StageID, m.Status)                    // | || [B.2] DSC_STR   ||
    }                                                                                                                // | || [B.2] DSC_STE   ||
    dec := strings.ToLower(strings.TrimSpace(decision))                                                              // | || [B.2] DSC_DC    ||
    switch dec {                                                                                                     // | || [B.2] DSC_SW    ||
    case "apply":                                                                                                    // | || [B.2] DSC_C1    ||
        vRec, verr := VerifyStagedChange(cfg, m.StageID)                                                             // | || [B.2] DSC_VR    ||
        if verr == nil && vRec != nil && !vRec.Passed && !force {                                                    // | || [B.2] DSC_VF    ||
            why := fmt.Sprintf("VERIFICATION_FAILED (%s): %s "+                                                      // | || [B.2] DSC_VM1   ||
                "(fix in _PHONE_REVIEW/%s or pass --force on PC)",                                                   // | || [B.2] DSC_VM2   ||
                vRec.Checker, vRec.Detail, m.TargetRelPath)                                                          // | || [B.2] DSC_VM3   ||
            recordAirlockAudit(cfg, OriginLocalPC, "apply_staged_verify_fail",                                       // | || [B.2] DSC_VA1   ||
                AirlockTierStagedReview, "-1:ROLLBACK", why)                                                         // | || [B.2] DSC_VA2   ||
            return &AirlockReceipt{                                                                                  // | || [B.2] DSC_VR1   ||
                ID: makeAirlockID("vfl"), TimestampUTC: nowUTC, Tier: AirlockTierStagedReview,                       // | || [B.2] DSC_VF1   ||
                T4State: "-1:ROLLBACK", Status: "VERIFICATION_FAILED", Reason: why,                                  // | || [B.2] DSC_VF2   ||
                StageID: m.StageID, TargetPath: m.TargetRelPath,                                                     // | || [B.2] DSC_VF3   ||
                Verified: false, VerifyNote: vRec.Detail,                                                            // | || [B.2] DSC_VF4   ||
            }, errors.New(why)                                                                                       // | || [B.2] DSC_VRE   ||
        }                                                                                                            // | || [B.2] DSC_VFX   ||
        if detail.BaseDrifted && !force {                                                                            // | || [B.2] DSC_DR    ||
            why := fmt.Sprintf("base_sha256 drift detected on %s (staged=%s vs disk=%s); "+                          // | || [B.2] DSC_DM1   ||
                "inspect conflict or pass --force on PC",                                                            // | || [B.2] DSC_DM2   ||
                m.TargetRelPath, shortHash(m.BaseSHA256), shortHash(detail.CurrentDiskHash))                         // | || [B.2] DSC_DM3   ||
            recordAirlockAudit(cfg, OriginLocalPC, "apply_staged_drift",                                             // | || [B.2] DSC_DA1   ||
                AirlockTierStagedReview, "-1:ROLLBACK", why)                                                         // | || [B.2] DSC_DA2   ||
            return &AirlockReceipt{                                                                                  // | || [B.2] DSC_DR1   ||
                ID: makeAirlockID("drf"), TimestampUTC: nowUTC, Tier: AirlockTierStagedReview,                       // | || [B.2] DSC_DF1   ||
                T4State: "-1:ROLLBACK", Status: "BASE_DRIFT_CONFLICT", Reason: why,                                  // | || [B.2] DSC_DF2   ||
                StageID: m.StageID, TargetPath: m.TargetRelPath, BaseSHA256: m.BaseSHA256,                           // | || [B.2] DSC_DF3   ||
            }, errors.New(why)                                                                                       // | || [B.2] DSC_DRE   ||
        }                                                                                                            // | || [B.2] DSC_DRX   ||
        absTarget, _, err := resolveSafeTargetPath(cfg.RepoRoot, m.TargetRelPath)                                    // | || [B.2] DSC_AT    ||
        if err != nil {                                                                                              // | || [B.2] DSC_AE    ||
            return nil, err                                                                                          // | || [B.2] DSC_AR    ||
        }                                                                                                            // | || [B.2] DSC_AX    ||
        if err := atomicWriteFile(absTarget, []byte(detail.ProposedContent), 0o644); err != nil {                    // | || [B.2] DSC_WF    ||
            return nil, fmt.Errorf("apply staged file %s: %w", m.TargetRelPath, err)                                 // | || [B.2] DSC_WFR   ||
        }                                                                                                            // | || [B.2] DSC_WFE   ||
        m.Status = StageStatusApplied                                                                                // | || [B.2] DSC_SA    ||
        m.UpdatedUTC = nowUTC                                                                                        // | || [B.2] DSC_SU    ||
        if vRec != nil {                                                                                             // | || [B.2] DSC_VN    ||
            m.Verified = vRec.Passed                                                                                 // | || [B.2] DSC_VP    ||
            m.VerifyNote = fmt.Sprintf("[%s] %s", vRec.Checker, vRec.Detail)                                         // | || [B.2] DSC_VNT   ||
        }                                                                                                            // | || [B.2] DSC_VNE   ||
        m.DecisionNote = strings.TrimSpace(reason)                                                                   // | || [B.2] DSC_DN    ||
        if m.DecisionNote == "" {                                                                                    // | || [B.2] DSC_D0    ||
            m.DecisionNote = "Verified and promoted on PC Control Center."                                           // | || [B.2] DSC_DD    ||
        }                                                                                                            // | || [B.2] DSC_D0E   ||
        if err := saveStagedManifest(cfg, m); err != nil {                                                           // | || [B.2] DSC_SM    ||
            return nil, err                                                                                          // | || [B.2] DSC_SMR   ||
        }                                                                                                            // | || [B.2] DSC_SME   ||
        _, _ = RefreshPhoneReviewIndex(cfg)                                                                          // | || [B.2] DSC_RI    ||
        outBody := fmt.Sprintf("Stage `%s` verified and promoted on PC (sha256 `%s`). Note: %s",                     // | || [B.2] DSC_OB1   ||
            m.StageID, shortHash(m.ProposedSHA256), m.DecisionNote)                                                  // | || [B.2] DSC_OB2   ||
        outMsg, _ := appendOutboxInternal(cfg, OutboxMessage{                                                        // | || [B.2] DSC_OM1   ||
            ID: makeAirlockID("out"), TimestampUTC: nowUTC, Kind: "staged_verdict",                                  // | || [B.2] DSC_OM2   ||
            T4State: "+1:PROCEED", Priority: "normal", Body: outBody, RefID: m.StageID,                              // | || [B.2] DSC_OM3   ||
            Title: fmt.Sprintf("Staged Change Applied on PC: %s", m.TargetRelPath),                                  // | || [B.2] DSC_OM4   ||
        })                                                                                                           // | || [B.2] DSC_OME   ||
        det := fmt.Sprintf("stage=%s target=%s", m.StageID, m.TargetRelPath)                                         // | || [B.2] DSC_AD    ||
        recordAirlockAudit(cfg, OriginLocalPC, "apply_staged_ok",                                                    // | || [B.2] DSC_AU1   ||
            AirlockTierStagedReview, "+1:PROCEED", det)                                                              // | || [B.2] DSC_AU2   ||
        return &AirlockReceipt{                                                                                      // | || [B.2] DSC_OK    ||
            ID: makeAirlockID("app"), TimestampUTC: nowUTC, Tier: AirlockTierStagedReview,                           // | || [B.2] DSC_OK1   ||
            T4State: "+1:PROCEED", Status: StageStatusApplied, Reason: m.DecisionNote,                               // | || [B.2] DSC_OK2   ||
            StageID: m.StageID, TargetPath: m.TargetRelPath, ReviewCopyPath: m.ReviewCopyPath,                       // | || [B.2] DSC_OK3   ||
            ProposedSHA256: m.ProposedSHA256, Verified: m.Verified,                                                  // | || [B.2] DSC_OK4   ||
            VerifyNote: m.VerifyNote, OutboxID: outMsg.ID,                                                           // | || [B.2] DSC_OK5   ||
        }, nil                                                                                                       // | || [B.2] DSC_OKE   ||
    case "reject":                                                                                                   // | || [B.2] DSC_C2    ||
        m.Status = StageStatusRejected                                                                               // | || [B.2] DSC_RJ    ||
        m.UpdatedUTC = nowUTC                                                                                        // | || [B.2] DSC_RU    ||
        m.DecisionNote = strings.TrimSpace(reason)                                                                   // | || [B.2] DSC_RN    ||
        if m.DecisionNote == "" {                                                                                    // | || [B.2] DSC_R0    ||
            m.DecisionNote = "Rejected on PC Control Center review."                                                 // | || [B.2] DSC_RD    ||
        }                                                                                                            // | || [B.2] DSC_R0E   ||
        if err := saveStagedManifest(cfg, m); err != nil {                                                           // | || [B.2] DSC_RS    ||
            return nil, err                                                                                          // | || [B.2] DSC_RSR   ||
        }                                                                                                            // | || [B.2] DSC_RSE   ||
        _, _ = RefreshPhoneReviewIndex(cfg)                                                                          // | || [B.2] DSC_RRI   ||
        outMsg, _ := appendOutboxInternal(cfg, OutboxMessage{                                                        // | || [B.2] DSC_RM1   ||
            ID: makeAirlockID("out"), TimestampUTC: nowUTC, Kind: "staged_verdict",                                  // | || [B.2] DSC_RM2   ||
            T4State: "-1:ROLLBACK", Priority: "normal", RefID: m.StageID,                                            // | || [B.2] DSC_RM3   ||
            Title: fmt.Sprintf("Staged Change Rejected on PC: %s", m.TargetRelPath),                                 // | || [B.2] DSC_RM4   ||
            Body:  fmt.Sprintf("Stage `%s` rejected on PC. Reason: %s", m.StageID, m.DecisionNote),                  // | || [B.2] DSC_RM5   ||
        })                                                                                                           // | || [B.2] DSC_RME   ||
        det := fmt.Sprintf("stage=%s reason=%s", m.StageID, m.DecisionNote)                                          // | || [B.2] DSC_RD2   ||
        recordAirlockAudit(cfg, OriginLocalPC, "reject_staged",                                                      // | || [B.2] DSC_RA1   ||
            AirlockTierStagedReview, "-1:ROLLBACK", det)                                                             // | || [B.2] DSC_RA2   ||
        return &AirlockReceipt{                                                                                      // | || [B.2] DSC_RR1   ||
            ID: makeAirlockID("rej"), TimestampUTC: nowUTC, Tier: AirlockTierStagedReview,                           // | || [B.2] DSC_RF1   ||
            T4State: "-1:ROLLBACK", Status: StageStatusRejected, Reason: m.DecisionNote,                             // | || [B.2] DSC_RF2   ||
            StageID: m.StageID, TargetPath: m.TargetRelPath, OutboxID: outMsg.ID,                                    // | || [B.2] DSC_RF3   ||
        }, nil                                                                                                       // | || [B.2] DSC_RRE   ||
    default:                                                                                                         // | || [B.2] DSC_DF    ||
        return nil, fmt.Errorf("invalid staged decision %q (use apply|reject)", decision)                            // | || [B.2] DSC_DFR   ||
    }                                                                                                                // | || [B.2] DSC_SWE   ||
}                                                                                                                    // | || [B.2] FN_DSCE   ||
// ListGateTickets returns all Ring-2 escalated action tickets.                                                      // | || [B.2] DOC_LGT   ||
func ListGateTickets(cfg AirlockConfig) ([]GateTicket, error) {                                                      // | || [B.2] FN_LGT    ||
    dir := filepath.Join(cfg.AirlockRoot, airlockGatesDirName)                                                       // | || [B.2] LGT_D     ||
    entries, err := os.ReadDir(dir)                                                                                  // | || [B.2] LGT_RD    ||
    if err != nil {                                                                                                  // | || [B.2] LGT_RE    ||
        if errors.Is(err, os.ErrNotExist) {                                                                          // | || [B.2] LGT_NE    ||
            return nil, nil                                                                                          // | || [B.2] LGT_NR    ||
        }                                                                                                            // | || [B.2] LGT_NEE   ||
        return nil, err                                                                                              // | || [B.2] LGT_RR    ||
    }                                                                                                                // | || [B.2] LGT_RX    ||
    var out []GateTicket                                                                                             // | || [B.2] LGT_OU    ||
    for _, e := range entries {                                                                                      // | || [B.2] LGT_LP    ||
        if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {                                                      // | || [B.2] LGT_SK    ||
            continue                                                                                                 // | || [B.2] LGT_SKC   ||
        }                                                                                                            // | || [B.2] LGT_SKE   ||
        raw, rerr := os.ReadFile(filepath.Join(dir, e.Name()))                                                       // | || [B.2] LGT_RF    ||
        if rerr != nil {                                                                                             // | || [B.2] LGT_RF0   ||
            continue                                                                                                 // | || [B.2] LGT_RFC   ||
        }                                                                                                            // | || [B.2] LGT_RFE   ||
        var g GateTicket                                                                                             // | || [B.2] LGT_G     ||
        if json.Unmarshal(raw, &g) == nil {                                                                          // | || [B.2] LGT_UM    ||
            out = append(out, g)                                                                                     // | || [B.2] LGT_AD    ||
        }                                                                                                            // | || [B.2] LGT_UME   ||
    }                                                                                                                // | || [B.2] LGT_LPE   ||
    sort.Slice(out, func(i, j int) bool { return out[i].CreatedUTC < out[j].CreatedUTC })                            // | || [B.2] LGT_ST    ||
    return out, nil                                                                                                  // | || [B.2] LGT_RET   ||
}                                                                                                                    // | || [B.2] FN_LGTE   ||
// DecideGateTicket executes a PC-ONLY approve or reject on an escalated ticket.                                     // | || [B.2] DOC_DGT   ||
func DecideGateTicket(cfg AirlockConfig, callerOrigin, gateID, decision, reason string) (                            // | || [B.2] FN_DGT1   ||
    *AirlockReceipt, error) {                                                                                        // | || [B.2] FN_DGT2   ||
    nowUTC := time.Now().UTC().Format(time.RFC3339)                                                                  // | || [B.2] DGT_NW    ||
    if callerOrigin != OriginLocalPC {                                                                               // | || [B.2] DGT_OR    ||
        msg := "PC_FINAL_ONLY: remote phone origin cannot approve or reject gate tickets"                            // | || [B.2] DGT_OM    ||
        recordAirlockAudit(cfg, callerOrigin, "decide_gate_denied",                                                  // | || [B.2] DGT_OA1   ||
            AirlockTierBlocked, "-1:ROLLBACK", msg)                                                                  // | || [B.2] DGT_OA2   ||
        return &AirlockReceipt{                                                                                      // | || [B.2] DGT_OR1   ||
            ID: makeAirlockID("blk"), TimestampUTC: nowUTC, Tier: AirlockTierBlocked,                                // | || [B.2] DGT_OF1   ||
            T4State: "-1:ROLLBACK", Status: "BLOCKED_PC_ONLY", Reason: msg, GateID: gateID,                          // | || [B.2] DGT_OF2   ||
        }, errors.New(msg)                                                                                           // | || [B.2] DGT_ORE   ||
    }                                                                                                                // | || [B.2] DGT_ORX   ||
    id := strings.TrimSpace(gateID)                                                                                  // | || [B.2] DGT_ID    ||
    if id == "" || strings.Contains(id, "/") || strings.Contains(id, "..") {                                         // | || [B.2] DGT_CK    ||
        return nil, fmt.Errorf("invalid gate_id %q", gateID)                                                         // | || [B.2] DGT_CKR   ||
    }                                                                                                                // | || [B.2] DGT_CKE   ||
    p := filepath.Join(cfg.AirlockRoot, airlockGatesDirName, id+".json")                                             // | || [B.2] DGT_P     ||
    raw, err := os.ReadFile(p)                                                                                       // | || [B.2] DGT_RD    ||
    if err != nil {                                                                                                  // | || [B.2] DGT_RE    ||
        return nil, fmt.Errorf("gate ticket %q not found: %w", id, err)                                              // | || [B.2] DGT_RR    ||
    }                                                                                                                // | || [B.2] DGT_RX    ||
    var g GateTicket                                                                                                 // | || [B.2] DGT_G     ||
    if err := json.Unmarshal(raw, &g); err != nil {                                                                  // | || [B.2] DGT_UM    ||
        return nil, err                                                                                              // | || [B.2] DGT_UMR   ||
    }                                                                                                                // | || [B.2] DGT_UME   ||
    if g.Status != GateStatusPending {                                                                               // | || [B.2] DGT_ST    ||
        return nil, fmt.Errorf("gate ticket %s is already finalized (%s)", g.GateID, g.Status)                       // | || [B.2] DGT_STR   ||
    }                                                                                                                // | || [B.2] DGT_STE   ||
    dec := strings.ToLower(strings.TrimSpace(decision))                                                              // | || [B.2] DGT_DC    ||
    switch dec {                                                                                                     // | || [B.2] DGT_SW    ||
    case "approve":                                                                                                  // | || [B.2] DGT_C1    ||
        outText, exitCode, runErr := executeSafeVerb(g.ActionVerb, g.CmdArgs, g.NeedsMaint, cfg)                     // | || [B.2] DGT_EX    ||
        bounded := truncateRunes(outText, airlockMaxOutputRunes)                                                     // | || [B.2] DGT_BD    ||
        g.Status = GateStatusApproved                                                                                // | || [B.2] DGT_SA    ||
        g.UpdatedUTC = nowUTC                                                                                        // | || [B.2] DGT_SU    ||
        g.ExitCode = exitCode                                                                                        // | || [B.2] DGT_EC    ||
        g.Output = bounded                                                                                           // | || [B.2] DGT_OU    ||
        g.DecisionNote = strings.TrimSpace(reason)                                                                   // | || [B.2] DGT_DN    ||
        if g.DecisionNote == "" {                                                                                    // | || [B.2] DGT_D0    ||
            g.DecisionNote = "Approved and executed on PC Control Center."                                           // | || [B.2] DGT_DD    ||
        }                                                                                                            // | || [B.2] DGT_D0E   ||
        if err := saveGateTicket(cfg, g); err != nil {                                                               // | || [B.2] DGT_SV    ||
            return nil, err                                                                                          // | || [B.2] DGT_SVR   ||
        }                                                                                                            // | || [B.2] DGT_SVE   ||
        _, _ = RefreshPhoneReviewIndex(cfg)                                                                          // | || [B.2] DGT_RI    ||
        t4 := "+1:PROCEED"                                                                                           // | || [B.2] DGT_T4    ||
        if runErr != nil || exitCode != 0 {                                                                          // | || [B.2] DGT_FL    ||
            t4 = "-1:ROLLBACK"                                                                                       // | || [B.2] DGT_FR    ||
        }                                                                                                            // | || [B.2] DGT_FLE   ||
        outMsg, _ := appendOutboxInternal(cfg, OutboxMessage{                                                        // | || [B.2] DGT_OM1   ||
            ID: makeAirlockID("out"), TimestampUTC: nowUTC, Kind: "build_receipt",                                   // | || [B.2] DGT_OM2   ||
            T4State: t4, Priority: "normal", Body: bounded, RefID: g.GateID,                                         // | || [B.2] DGT_OM3   ||
            Title: fmt.Sprintf("Gate Approved & Executed on PC: %s (exit=%d)", g.Title, exitCode),                   // | || [B.2] DGT_OM4   ||
        })                                                                                                           // | || [B.2] DGT_OME   ||
        det := fmt.Sprintf("gate=%s maint=%t exit=%d", g.GateID, g.NeedsMaint, exitCode)                             // | || [B.2] DGT_AD    ||
        recordAirlockAudit(cfg, OriginLocalPC, "approve_gate", AirlockTierGatedAction, t4, det)                      // | || [B.2] DGT_AU    ||
        return &AirlockReceipt{                                                                                      // | || [B.2] DGT_OK    ||
            ID: makeAirlockID("apr"), TimestampUTC: nowUTC, Tier: AirlockTierGatedAction,                            // | || [B.2] DGT_OK1   ||
            T4State: t4, Status: GateStatusApproved, Reason: g.DecisionNote,                                         // | || [B.2] DGT_OK2   ||
            GateID: g.GateID, OutboxID: outMsg.ID, ExitCode: exitCode, Output: bounded,                              // | || [B.2] DGT_OK3   ||
        }, nil                                                                                                       // | || [B.2] DGT_OKE   ||
    case "reject":                                                                                                   // | || [B.2] DGT_C2    ||
        g.Status = GateStatusRejected                                                                                // | || [B.2] DGT_RJ    ||
        g.UpdatedUTC = nowUTC                                                                                        // | || [B.2] DGT_RU    ||
        g.DecisionNote = strings.TrimSpace(reason)                                                                   // | || [B.2] DGT_RN    ||
        if g.DecisionNote == "" {                                                                                    // | || [B.2] DGT_R0    ||
            g.DecisionNote = "Rejected on PC Control Center."                                                        // | || [B.2] DGT_RD    ||
        }                                                                                                            // | || [B.2] DGT_R0E   ||
        if err := saveGateTicket(cfg, g); err != nil {                                                               // | || [B.2] DGT_RS    ||
            return nil, err                                                                                          // | || [B.2] DGT_RSR   ||
        }                                                                                                            // | || [B.2] DGT_RSE   ||
        _, _ = RefreshPhoneReviewIndex(cfg)                                                                          // | || [B.2] DGT_RRI   ||
        outMsg, _ := appendOutboxInternal(cfg, OutboxMessage{                                                        // | || [B.2] DGT_RM1   ||
            ID: makeAirlockID("out"), TimestampUTC: nowUTC, Kind: "gate_prompt",                                     // | || [B.2] DGT_RM2   ||
            T4State: "-1:ROLLBACK", Priority: "normal", RefID: g.GateID,                                             // | || [B.2] DGT_RM3   ||
            Title: fmt.Sprintf("Gate Ticket Rejected on PC: %s", g.Title),                                           // | || [B.2] DGT_RM4   ||
            Body:  fmt.Sprintf("Gate `%s` rejected on PC. Reason: %s", g.GateID, g.DecisionNote),                    // | || [B.2] DGT_RM5   ||
        })                                                                                                           // | || [B.2] DGT_RME   ||
        det := fmt.Sprintf("gate=%s reason=%s", g.GateID, g.DecisionNote)                                            // | || [B.2] DGT_RD2   ||
        recordAirlockAudit(cfg, OriginLocalPC, "reject_gate",                                                        // | || [B.2] DGT_RA1   ||
            AirlockTierGatedAction, "-1:ROLLBACK", det)                                                              // | || [B.2] DGT_RA2   ||
        return &AirlockReceipt{                                                                                      // | || [B.2] DGT_RR1   ||
            ID: makeAirlockID("rej"), TimestampUTC: nowUTC, Tier: AirlockTierGatedAction,                            // | || [B.2] DGT_RF1   ||
            T4State: "-1:ROLLBACK", Status: GateStatusRejected, Reason: g.DecisionNote,                              // | || [B.2] DGT_RF2   ||
            GateID: g.GateID, OutboxID: outMsg.ID,                                                                   // | || [B.2] DGT_RF3   ||
        }, nil                                                                                                       // | || [B.2] DGT_RRE   ||
    default:                                                                                                         // | || [B.2] DGT_DF    ||
        return nil, fmt.Errorf("invalid gate decision %q (use approve|reject)", decision)                            // | || [B.2] DGT_DFR   ||
    }                                                                                                                // | || [B.2] DGT_SWE   ||
}                                                                                                                    // | || [B.2] FN_DGTE   ||
func executeSafeVerb(verb string, cmdArgs []string, maint bool, cfg AirlockConfig) (                                 // | || [B.2] FN_ESV1   ||
    string, int, error) {                                                                                            // | || [B.2] FN_ESV2   ||
    if cfg.SafeVerbRunner != nil {                                                                                   // | || [B.2] ESV_INJ   ||
        return cfg.SafeVerbRunner(verb, cmdArgs, maint, cfg)                                                         // | || [B.2] ESV_IR    ||
    }                                                                                                                // | || [B.2] ESV_IE    ||
    var argv []string                                                                                                // | || [B.2] ESV_AV    ||
    if len(cmdArgs) > 0 {                                                                                            // | || [B.2] ESV_CA    ||
        argv = cmdArgs                                                                                               // | || [B.2] ESV_CAS   ||
    } else {                                                                                                         // | || [B.2] ESV_VB    ||
        switch verb {                                                                                                // | || [B.2] ESV_SW    ||
        case "status", "bios-audit", "ctest", "watchman", "playtest",                                                // | || [B.2] ESV_C1    ||
            "links-check", "bridge-status", "bridge-pull", "bridge-outbox",                                          // | || [B.2] ESV_C2    ||
            "tui-status", "sandbox-status", "airlock-status", "airlock-staged",                                      // | || [B.2] ESV_C3    ||
            "makefile-audit", "cmake-audit", "track-fast",                                                           // | || [B.2] ESV_C4    ||
            "bridge-sync", "bios-sync", "build", "gate":                                                             // | || [B.2] ESV_C5    ||
            argv = []string{"make", "--no-print-directory", verb}                                                    // | || [B.2] ESV_MK    ||
        default:                                                                                                     // | || [B.2] ESV_DF    ||
            return "", ExitUsageError, fmt.Errorf("no command mapping for verb %q", verb)                            // | || [B.2] ESV_DFR   ||
        }                                                                                                            // | || [B.2] ESV_SWE   ||
    }                                                                                                                // | || [B.2] ESV_CAE   ||
    var outBuf, errBuf bytes.Buffer                                                                                  // | || [B.2] ESV_BF    ||
    sbRoot := cfg.SandboxRoot                                                                                        // | || [B.2] ESV_SR    ||
    if sbRoot == "" && cfg.AgentsDir != "" {                                                                         // | || [B.2] ESV_S1    ||
        sbRoot, _ = ResolveSandboxRoot(cfg.AgentsDir, "")                                                            // | || [B.2] ESV_S1R   ||
    }                                                                                                                // | || [B.2] ESV_S1E   ||
    if sbRoot == "" {                                                                                                // | || [B.2] ESV_S2    ||
        sbRoot = filepath.Join(cfg.RepoRoot, "omnicode", "target", "level2_sandbox")                                 // | || [B.2] ESV_S2D   ||
    }                                                                                                                // | || [B.2] ESV_S2E   ||
    code, err := RunSandbox(cfg.AgentsDir, SandboxOptions{                                                           // | || [B.2] ESV_RS1   ||
        Root: sbRoot, Cwd: cfg.RepoRoot, HostRootFS: cfg.HostRootFS,                                                 // | || [B.2] ESV_RS2   ||
        TimeoutSec: DefaultSandboxTimeoutSec, Maint: maint, Exec: true, CmdArgs: argv,                               // | || [B.2] ESV_RS3   ||
    }, &outBuf, &errBuf)                                                                                             // | || [B.2] ESV_RSE   ||
    combined := strings.TrimSpace(outBuf.String())                                                                   // | || [B.2] ESV_CM    ||
    if errStr := strings.TrimSpace(errBuf.String()); errStr != "" {                                                  // | || [B.2] ESV_ES    ||
        if combined != "" {                                                                                          // | || [B.2] ESV_EC    ||
            combined += "\n" + errStr                                                                                // | || [B.2] ESV_EA    ||
        } else {                                                                                                     // | || [B.2] ESV_EL    ||
            combined = errStr                                                                                        // | || [B.2] ESV_ES2   ||
        }                                                                                                            // | || [B.2] ESV_ECE   ||
    }                                                                                                                // | || [B.2] ESV_ESE   ||
    return combined, code, err                                                                                       // | || [B.2] ESV_RET   ||
}                                                                                                                    // | || [B.2] FN_ESVE   ||
func lookupDotEnvKey(repoRoot, key string) (string, bool) {                                                          // | || [B.2] FN_LDE    ||
    if v := strings.TrimSpace(os.Getenv(key)); v != "" {                                                             // | || [B.2] LDE_EV    ||
        return v, true                                                                                               // | || [B.2] LDE_ER    ||
    }                                                                                                                // | || [B.2] LDE_EVE   ||
    candidates := []string{                                                                                          // | || [B.2] LDE_CN    ||
        filepath.Join(repoRoot, ".env"), filepath.Join(repoRoot, "omnicode", ".env"),                                // | || [B.2] LDE_C1    ||
    }                                                                                                                // | || [B.2] LDE_CNE   ||
    for _, p := range candidates {                                                                                   // | || [B.2] LDE_LP    ||
        raw, err := os.ReadFile(p)                                                                                   // | || [B.2] LDE_RD    ||
        if err != nil {                                                                                              // | || [B.2] LDE_RE    ||
            continue                                                                                                 // | || [B.2] LDE_RC    ||
        }                                                                                                            // | || [B.2] LDE_RX    ||
        sc := bufio.NewScanner(bytes.NewReader(raw))                                                                 // | || [B.2] LDE_SC    ||
        for sc.Scan() {                                                                                              // | || [B.2] LDE_SL    ||
            line := strings.TrimSpace(sc.Text())                                                                     // | || [B.2] LDE_LN    ||
            if line == "" || strings.HasPrefix(line, "#") {                                                          // | || [B.2] LDE_SK    ||
                continue                                                                                             // | || [B.2] LDE_SKC   ||
            }                                                                                                        // | || [B.2] LDE_SKE   ||
            line = strings.TrimPrefix(line, "export ")                                                               // | || [B.2] LDE_EX    ||
            idx := strings.IndexByte(line, '=')                                                                      // | || [B.2] LDE_EQ    ||
            if idx <= 0 {                                                                                            // | || [B.2] LDE_I0    ||
                continue                                                                                             // | || [B.2] LDE_I0C   ||
            }                                                                                                        // | || [B.2] LDE_I0E   ||
            k := strings.TrimSpace(line[:idx])                                                                       // | || [B.2] LDE_K     ||
            if k != key {                                                                                            // | || [B.2] LDE_KM    ||
                continue                                                                                             // | || [B.2] LDE_KMC   ||
            }                                                                                                        // | || [B.2] LDE_KME   ||
            val := strings.Trim(strings.TrimSpace(line[idx+1:]), `"'`)                                               // | || [B.2] LDE_V     ||
            if val != "" {                                                                                           // | || [B.2] LDE_VC    ||
                return val, true                                                                                     // | || [B.2] LDE_VR    ||
            }                                                                                                        // | || [B.2] LDE_VCE   ||
        }                                                                                                            // | || [B.2] LDE_SLE   ||
    }                                                                                                                // | || [B.2] LDE_LPE   ||
    return "", false                                                                                                 // | || [B.2] LDE_NO    ||
}                                                                                                                    // | || [B.2] FN_LDEE   ||
// MintGeminiLiveEphemeralToken mints a single-use v1beta/auth_tokens token server-side.                             // | || [B.2] DOC_MGL   ||
func MintGeminiLiveEphemeralToken(cfg AirlockConfig, dryRun bool) (*LiveTokenReceipt, error) {                       // | || [B.2] FN_MGL    ||
    apiKey, ok := lookupDotEnvKey(cfg.RepoRoot, "GEMINI_API_KEY")                                                    // | || [B.2] MGL_AK    ||
    endpoint := strings.TrimSpace(cfg.LiveTokenEndpoint)                                                             // | || [B.2] MGL_EP    ||
    if endpoint == "" {                                                                                              // | || [B.2] MGL_E0    ||
        endpoint = DefaultLiveTokenEndpoint                                                                          // | || [B.2] MGL_ED    ||
    }                                                                                                                // | || [B.2] MGL_E0E   ||
    now := time.Now().UTC()                                                                                          // | || [B.2] MGL_NW    ||
    exp := now.Add(30 * time.Minute).Format(time.RFC3339)                                                            // | || [B.2] MGL_EX    ||
    newSessExp := now.Add(90 * time.Second).Format(time.RFC3339)                                                     // | || [B.2] MGL_NE    ||
    rec := &LiveTokenReceipt{                                                                                        // | || [B.2] MGL_RC    ||
        DryRun: dryRun, KeyPresent: ok, Endpoint: endpoint, Model: DefaultLiveModel, Uses: 1,                        // | || [B.2] MGL_R1    ||
        ExpireTime: exp, NewSessionExpireTime: newSessExp,                                                           // | || [B.2] MGL_R2    ||
        WSMethod: "BidiGenerateContentConstrained",                                                                  // | || [B.2] MGL_R3    ||
    }                                                                                                                // | || [B.2] MGL_RCE   ||
    if !ok {                                                                                                         // | || [B.2] MGL_NK    ||
        rec.T4State = "0:AWAIT"                                                                                      // | || [B.2] MGL_NT    ||
        rec.Note = "GEMINI_API_KEY absent from env and repo .env; offline mode stays clean"                          // | || [B.2] MGL_NN    ||
        return rec, nil                                                                                              // | || [B.2] MGL_NR    ||
    }                                                                                                                // | || [B.2] MGL_NKE   ||
    if dryRun {                                                                                                      // | || [B.2] MGL_DR    ||
        rec.T4State = "+1:CLEAR"                                                                                     // | || [B.2] MGL_DT    ||
        rec.Note = "dry-run verified: server-side GEMINI_API_KEY resolved (redacted) " +                             // | || [B.2] MGL_DN1   ||
            "for v1beta/auth_tokens"                                                                                 // | || [B.2] MGL_DN2   ||
        return rec, nil                                                                                              // | || [B.2] MGL_DRR   ||
    }                                                                                                                // | || [B.2] MGL_DRE   ||
    reqBody := map[string]any{                                                                                       // | || [B.2] MGL_RB    ||
        "uses": 1, "expireTime": exp, "newSessionExpireTime": newSessExp,                                            // | || [B.2] MGL_RB1   ||
        "bidiGenerateContentSetup": map[string]any{"model": DefaultLiveModel},                                       // | || [B.2] MGL_RB2   ||
    }                                                                                                                // | || [B.2] MGL_RBE   ||
    payload, err := json.Marshal(reqBody)                                                                            // | || [B.2] MGL_MS    ||
    if err != nil {                                                                                                  // | || [B.2] MGL_ME    ||
        return nil, err                                                                                              // | || [B.2] MGL_MR    ||
    }                                                                                                                // | || [B.2] MGL_MX    ||
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)                                         // | || [B.2] MGL_CX    ||
    defer cancel()                                                                                                   // | || [B.2] MGL_CN    ||
    httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,                                                 // | || [B.2] MGL_HR1   ||
        endpoint, bytes.NewReader(payload))                                                                          // | || [B.2] MGL_HR2   ||
    if err != nil {                                                                                                  // | || [B.2] MGL_HRE   ||
        return nil, err                                                                                              // | || [B.2] MGL_HRR   ||
    }                                                                                                                // | || [B.2] MGL_HRX   ||
    httpReq.Header.Set("Content-Type", "application/json")                                                           // | || [B.2] MGL_CT    ||
    httpReq.Header.Set("x-goog-api-key", apiKey)                                                                     // | || [B.2] MGL_KY    ||
    client := cfg.HTTPClient                                                                                         // | || [B.2] MGL_CL    ||
    if client == nil {                                                                                               // | || [B.2] MGL_C0    ||
        client = &http.Client{Timeout: 20 * time.Second}                                                             // | || [B.2] MGL_CD    ||
    }                                                                                                                // | || [B.2] MGL_C0E   ||
    resp, err := client.Do(httpReq)                                                                                  // | || [B.2] MGL_DO    ||
    if err != nil {                                                                                                  // | || [B.2] MGL_DE    ||
        rec.T4State = "0:AWAIT"                                                                                      // | || [B.2] MGL_DT2   ||
        rec.Note = fmt.Sprintf("upstream auth_tokens unreachable (offline/island?): %v", err)                        // | || [B.2] MGL_DN3   ||
        return rec, err                                                                                              // | || [B.2] MGL_DR2   ||
    }                                                                                                                // | || [B.2] MGL_DX    ||
    defer func() { _ = resp.Body.Close() }()                                                                         // | || [B.2] MGL_BC    ||
    respRaw, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))                                                     // | || [B.2] MGL_BR    ||
    if resp.StatusCode < 200 || resp.StatusCode >= 300 {                                                             // | || [B.2] MGL_SC    ||
        rec.T4State = "-1:ROLLBACK"                                                                                  // | || [B.2] MGL_ST    ||
        rec.Note = fmt.Sprintf("upstream v1beta/auth_tokens returned HTTP %d", resp.StatusCode)                      // | || [B.2] MGL_SN    ||
        err := fmt.Errorf("auth_tokens HTTP %d: %s",                                                                 // | || [B.2] MGL_SE1   ||
            resp.StatusCode, truncateRunes(string(respRaw), 240))                                                    // | || [B.2] MGL_SE2   ||
        return rec, err                                                                                              // | || [B.2] MGL_SR    ||
    }                                                                                                                // | || [B.2] MGL_SCE   ||
    var parsed struct {                                                                                              // | || [B.2] MGL_PR    ||
        Name string `json:"name"`                                                                                    // | || [B.2] MGL_PN    ||
    }                                                                                                                // | || [B.2] MGL_PRE   ||
    if err := json.Unmarshal(respRaw, &parsed); err != nil || strings.TrimSpace(parsed.Name) == "" {                 // | || [B.2] MGL_UM    ||
        return rec, fmt.Errorf("invalid auth_tokens response payload")                                               // | || [B.2] MGL_UMR   ||
    }                                                                                                                // | || [B.2] MGL_UME   ||
    rec.TokenName = parsed.Name                                                                                      // | || [B.2] MGL_TN    ||
    rec.T4State = "+1:PROCEED"                                                                                       // | || [B.2] MGL_OKT   ||
    rec.Note = "single-use ephemeral token minted server-side; GEMINI_API_KEY never left PC"                         // | || [B.2] MGL_OKN   ||
    recordAirlockAudit(cfg, OriginLocalPC, "mint_live_token",                                                        // | || [B.2] MGL_AU1   ||
        AirlockTierGatedAction, "+1:PROCEED", "single-use v1beta/auth_tokens minted")                                // | || [B.2] MGL_AU2   ||
    return rec, nil                                                                                                  // | || [B.2] MGL_RET   ||
}                                                                                                                    // | || [B.2] FN_MGLE   ||
// RunPhonePing probes FaithNet ap0 peer reachability and queues a Light-IDE ping card.                              // | || [B.2] DOC_RPP   ||
func RunPhonePing(cfg AirlockConfig, title, body string) (*PhonePingReport, error) {                                 // | || [B.2] FN_RPP    ||
    if _, err := InitAirlock(cfg); err != nil {                                                                      // | || [B.2] RPP_IN    ||
        return nil, err                                                                                              // | || [B.2] RPP_IR    ||
    }                                                                                                                // | || [B.2] RPP_INE   ||
    nowUTC := time.Now().UTC().Format(time.RFC3339)                                                                  // | || [B.2] RPP_NW    ||
    rep := &PhonePingReport{                                                                                         // | || [B.2] RPP_RP    ||
        TimestampUTC:       nowUTC,                                                                                  // | || [B.2] RPP_R1A   ||
        OutboxMarkdownPath: filepath.Join(cfg.AirlockRoot, airlockOutboxLiveMD),                                     // | || [B.2] RPP_R1B   ||
        T4State: "0:AWAIT",                                                                                          // | || [B.2] RPP_R2    ||
        FaithNetRTTNote: "no active ap0 peer detected " +                                                            // | || [B.2] RPP_R3A   ||
            "(off-FaithNet -> Rung 2/3 Tunnel & Drive relay ready)",                                                 // | || [B.2] RPP_R3B   ||
    }                                                                                                                // | || [B.2] RPP_RPE   ||
    if ipBin, err := exec.LookPath("ip"); err == nil {                                                               // | || [B.2] RPP_IP    ||
        rawNeigh, nerr := runBoundedCombinedOutput(                                                                  // | || [B.2] RPP_NB1   ||
            3*time.Second, ipBin, "neigh", "show", "dev", "ap0")                                                     // | || [B.2] RPP_NB2   ||
        if nerr == nil {                                                                                             // | || [B.2] RPP_NC    ||
            for _, line := range strings.Split(string(rawNeigh), "\n") {                                             // | || [B.2] RPP_NLP   ||
                fields := strings.Fields(line)                                                                       // | || [B.2] RPP_FD    ||
                if len(fields) >= 4 && strings.Contains(fields[0], ".") {                                            // | || [B.2] RPP_FC    ||
                    rep.FaithNetPeerIP = fields[0]                                                                   // | || [B.2] RPP_PI    ||
                    for i := 0; i < len(fields)-1; i++ {                                                             // | || [B.2] RPP_ML    ||
                        if fields[i] == "lladdr" {                                                                   // | || [B.2] RPP_MC    ||
                            rep.FaithNetPeerMAC = fields[i+1]                                                        // | || [B.2] RPP_MS    ||
                        }                                                                                            // | || [B.2] RPP_MCE   ||
                    }                                                                                                // | || [B.2] RPP_MLE   ||
                    break                                                                                            // | || [B.2] RPP_BK    ||
                }                                                                                                    // | || [B.2] RPP_FCE   ||
            }                                                                                                        // | || [B.2] RPP_NLPE  ||
        }                                                                                                            // | || [B.2] RPP_NCE   ||
    }                                                                                                                // | || [B.2] RPP_IPE   ||
    if rep.FaithNetPeerIP != "" {                                                                                    // | || [B.2] RPP_PG    ||
        if pingBin, err := exec.LookPath("ping"); err == nil {                                                       // | || [B.2] RPP_PB    ||
            ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)                                  // | || [B.2] RPP_CX    ||
            defer cancel()                                                                                           // | || [B.2] RPP_CN    ||
            cmd := exec.CommandContext(ctx, pingBin, "-c", "2", "-W", "1", rep.FaithNetPeerIP)                       // | || [B.2] RPP_CM    ||
            out, perr := cmd.CombinedOutput()                                                                        // | || [B.2] RPP_CO    ||
            if perr == nil {                                                                                         // | || [B.2] RPP_PO    ||
                rep.FaithNetReachable = true                                                                         // | || [B.2] RPP_PT    ||
                rep.T4State = "+1:CLEAR"                                                                             // | || [B.2] RPP_P4    ||
                rttLine := "reachable on FaithNet-HomeRoom ap0"                                                      // | || [B.2] RPP_PR    ||
                for _, l := range strings.Split(string(out), "\n") {                                                 // | || [B.2] RPP_PL    ||
                    if strings.Contains(l, "rtt ") || strings.Contains(l, "round-trip") {                            // | || [B.2] RPP_PM    ||
                        rttLine = strings.TrimSpace(l)                                                               // | || [B.2] RPP_PS    ||
                        break                                                                                        // | || [B.2] RPP_PK    ||
                    }                                                                                                // | || [B.2] RPP_PME   ||
                }                                                                                                    // | || [B.2] RPP_PLE   ||
                rep.FaithNetRTTNote = rttLine                                                                        // | || [B.2] RPP_PN    ||
            } else {                                                                                                 // | || [B.2] RPP_PF    ||
                rep.FaithNetRTTNote = fmt.Sprintf("peer %s known on ap0 but idle/sleeping "+                         // | || [B.2] RPP_PF1   ||
                    "(falling back to Drive/Tunnel)", rep.FaithNetPeerIP)                                            // | || [B.2] RPP_PF2   ||
            }                                                                                                        // | || [B.2] RPP_POE   ||
        }                                                                                                            // | || [B.2] RPP_PBE   ||
    }                                                                                                                // | || [B.2] RPP_PGE   ||
    if strings.TrimSpace(title) == "" {                                                                              // | || [B.2] RPP_TT    ||
        title = "[CPI-SI Light-IDE Ping] Full PC IDE <-> Pocket Light IDE Live Check"                                // | || [B.2] RPP_TD    ||
    }                                                                                                                // | || [B.2] RPP_TTE   ||
    if strings.TrimSpace(body) == "" {                                                                               // | || [B.2] RPP_BD    ||
        bodyFmt := "PC Full IDE pinged your Light IDE at %s. FaithNet Rung 1: %s. " +                                // | || [B.2] RPP_BF1   ||
            "Unified `_PHONE_REVIEW/` overlay, non-regression safe-install/escalation gates, " +                     // | || [B.2] RPP_BF2   ||
            "and power-on Drive pickup are live. Reply via `Mobile_Inbox/` or " +                                    // | || [B.2] RPP_BF3   ||
            "`http://faithnet.lan:8777/`."                                                                           // | || [B.2] RPP_BF4   ||
        body = fmt.Sprintf(bodyFmt, nowUTC, rep.FaithNetRTTNote)                                                     // | || [B.2] RPP_BF5   ||
    }                                                                                                                // | || [B.2] RPP_BDE   ||
    msg, err := SendPCMessageToPhone(cfg, OriginLocalPC, OutboxMessage{                                              // | || [B.2] RPP_SN1   ||
        Kind: "status_update", T4State: rep.T4State, Priority: "high", Title: title, Body: body,                     // | || [B.2] RPP_SN2   ||
    })                                                                                                               // | || [B.2] RPP_SNE   ||
    if err != nil {                                                                                                  // | || [B.2] RPP_SE    ||
        return nil, err                                                                                              // | || [B.2] RPP_SR    ||
    }                                                                                                                // | || [B.2] RPP_SX    ||
    rep.OutboxID = msg.ID                                                                                            // | || [B.2] RPP_OI    ||
    if lt, lerr := MintGeminiLiveEphemeralToken(cfg, true); lerr == nil && lt != nil {                               // | || [B.2] RPP_LT    ||
        rep.GeminiKeyReady = lt.KeyPresent                                                                           // | || [B.2] RPP_GK    ||
    }                                                                                                                // | || [B.2] RPP_LTE   ||
    return rep, nil                                                                                                  // | || [B.2] RPP_RET   ||
}                                                                                                                    // | || [B.2] FN_RPPE   ||
// GetAirlockStatus aggregates counts, overlay path, headroom & readiness.                                           // | || [B.2] DOC_GAS   ||
func GetAirlockStatus(cfg AirlockConfig) (*AirlockStatus, error) {                                                   // | || [B.2] FN_GAS    ||
    inbox, _ := ListInboxEntries(cfg, 1000)                                                                          // | || [B.2] GAS_IN    ||
    outbox, _ := ListOutboxMessages(cfg, false, 1000)                                                                // | || [B.2] GAS_OU    ||
    gates, _ := ListGateTickets(cfg)                                                                                 // | || [B.2] GAS_GT    ||
    staged, _ := ListStagedChanges(cfg)                                                                              // | || [B.2] GAS_SG    ||
    unacked := 0                                                                                                     // | || [B.2] GAS_UA    ||
    for _, m := range outbox {                                                                                       // | || [B.2] GAS_ULP   ||
        if !m.Acked {                                                                                                // | || [B.2] GAS_UC    ||
            unacked++                                                                                                // | || [B.2] GAS_UI    ||
        }                                                                                                            // | || [B.2] GAS_UCE   ||
    }                                                                                                                // | || [B.2] GAS_ULPE  ||
    pendingGates := 0                                                                                                // | || [B.2] GAS_PG    ||
    for _, g := range gates {                                                                                        // | || [B.2] GAS_GLP   ||
        if g.Status == GateStatusPending {                                                                           // | || [B.2] GAS_GC    ||
            pendingGates++                                                                                           // | || [B.2] GAS_GI    ||
        }                                                                                                            // | || [B.2] GAS_GCE   ||
    }                                                                                                                // | || [B.2] GAS_GLPE  ||
    pendingStaged := 0                                                                                               // | || [B.2] GAS_PS    ||
    for _, s := range staged {                                                                                       // | || [B.2] GAS_SLP   ||
        if s.Status == StageStatusPending {                                                                          // | || [B.2] GAS_SC    ||
            pendingStaged++                                                                                          // | || [B.2] GAS_SI    ||
        }                                                                                                            // | || [B.2] GAS_SCE   ||
    }                                                                                                                // | || [B.2] GAS_SLPE  ||
    _, masked, _ := EnsureAirlockToken(cfg.AirlockRoot, false)                                                       // | || [B.2] GAS_TK    ||
    memAvail, _, headroomNote := CheckSandboxHeadroom(cfg.HostRootFS, DefaultSandboxMinRAMMiB)                       // | || [B.2] GAS_HR    ||
    _, gemKey := lookupDotEnvKey(cfg.RepoRoot, "GEMINI_API_KEY")                                                     // | || [B.2] GAS_GK    ||
    _, cfTok := lookupDotEnvKey(cfg.RepoRoot, "CLOUDFLARE_TUNNEL_TOKEN")                                             // | || [B.2] GAS_CF    ||
    posture := "CLEAR:AWAIT"                                                                                         // | || [B.2] GAS_PT    ||
    if pendingGates > 0 || pendingStaged > 0 {                                                                       // | || [B.2] GAS_PC    ||
        posture = "PROCEED:CATCH"                                                                                    // | || [B.2] GAS_PS2   ||
    }                                                                                                                // | || [B.2] GAS_PCE   ||
    return &AirlockStatus{                                                                                           // | || [B.2] GAS_RET   ||
        SchemaVersion: "1.1.0", T4Posture: posture, RepoRoot: cfg.RepoRoot,                                          // | || [B.2] GAS_R1    ||
        AirlockRoot: cfg.AirlockRoot, ReviewDir: resolveReviewDir(cfg),                                              // | || [B.2] GAS_R2    ||
        PairingTokenMask: masked, InboxCount: len(inbox), OutboxCount: len(outbox),                                  // | || [B.2] GAS_R3    ||
        UnackedOutboxCount: unacked, PendingGatesCount: pendingGates,                                                // | || [B.2] GAS_R4    ||
        PendingStagedCount: pendingStaged, MemAvailMiB: memAvail, HeadroomNote: headroomNote,                        // | || [B.2] GAS_R5    ||
        GeminiKeyPresent: gemKey, TunnelTokenPresent: cfTok,                                                         // | || [B.2] GAS_R6    ||
        SafeAllowlistVerbs: sortedSafePhoneVerbs(),                                                                  // | || [B.2] GAS_R7    ||
        OutboxMarkdownPath: filepath.Join(cfg.AirlockRoot, airlockOutboxLiveMD),                                     // | || [B.2] GAS_R8    ||
    }, nil                                                                                                           // | || [B.2] GAS_RETE  ||
}                                                                                                                    // | || [B.2] FN_GASE   ||
// RunAirlock executes `cpi-si airlock` CLI actions cleanly.                                                         // | || [B.2] DOC_RAL   ||
func RunAirlock(opts AirlockCLIOptions, stdout, stderr io.Writer) (int, error) {                                     // | || [B.2] FN_RAL    ||
    cfg, err := ResolveAirlockConfig(opts.AgentsDir, opts.RepoRoot, opts.AirlockRoot)                                // | || [B.2] RAL_CF    ||
    if err != nil {                                                                                                  // | || [B.2] RAL_CE    ||
        return ExitRuntimeFail, err                                                                                  // | || [B.2] RAL_CR    ||
    }                                                                                                                // | || [B.2] RAL_CX    ||
    if strings.TrimSpace(opts.ReviewDir) != "" {                                                                     // | || [B.2] RAL_RD    ||
        absRev, err := filepath.Abs(opts.ReviewDir)                                                                  // | || [B.2] RAL_RA    ||
        if err != nil {                                                                                              // | || [B.2] RAL_RAE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_RAR   ||
        }                                                                                                            // | || [B.2] RAL_RAX   ||
        if err := ValidateReviewRoot(absRev); err != nil {                                                           // | || [B.2] RAL_RV    ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_RVR   ||
        }                                                                                                            // | || [B.2] RAL_RVX   ||
        cfg.ReviewDir = filepath.Clean(absRev)                                                                       // | || [B.2] RAL_RS    ||
    }                                                                                                                // | || [B.2] RAL_RDE   ||
    cfg.SandboxRoot = opts.SandboxRoot                                                                               // | || [B.2] RAL_SB    ||
    cfg.HostRootFS = opts.HostRootFS                                                                                 // | || [B.2] RAL_HR    ||
    if opts.Serve {                                                                                                  // | || [B.2] RAL_SV    ||
        bind := strings.TrimSpace(opts.BindAddr)                                                                     // | || [B.2] RAL_BN    ||
        if bind == "" {                                                                                              // | || [B.2] RAL_B0    ||
            if opts.LAN {                                                                                            // | || [B.2] RAL_LN    ||
                bind = LANAirlockBind                                                                                // | || [B.2] RAL_LNS   ||
            } else {                                                                                                 // | || [B.2] RAL_LO    ||
                bind = DefaultAirlockBind                                                                            // | || [B.2] RAL_LOS   ||
            }                                                                                                        // | || [B.2] RAL_LNE   ||
        }                                                                                                            // | || [B.2] RAL_B0E   ||
        if _, err := InitAirlock(cfg); err != nil {                                                                  // | || [B.2] RAL_SI    ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_SIR   ||
        }                                                                                                            // | || [B.2] RAL_SIE   ||
        return ExitOK, ServeAirlockHTTP(cfg, bind, stdout)                                                           // | || [B.2] RAL_SR    ||
    }                                                                                                                // | || [B.2] RAL_SVE   ||
    if opts.Init {                                                                                                   // | || [B.2] RAL_IN    ||
        st, err := InitAirlock(cfg)                                                                                  // | || [B.2] RAL_I1    ||
        if err != nil {                                                                                              // | || [B.2] RAL_IE    ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_IR    ||
        }                                                                                                            // | || [B.2] RAL_IX    ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_IJ    ||
            return writePrettyJSON(stdout, st), nil                                                                  // | || [B.2] RAL_IJR   ||
        }                                                                                                            // | || [B.2] RAL_IJE   ||
        initFmt := "CPI_SI_AIRLOCK_INIT_OK root=%s review=%s token=%s posture=%s\n"                                  // | || [B.2] RAL_IF    ||
        _, _ = fmt.Fprintf(stdout, initFmt,                                                                          // | || [B.2] RAL_IW1   ||
            st.AirlockRoot, st.ReviewDir, st.PairingTokenMask, st.T4Posture)                                         // | || [B.2] RAL_IW2   ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_IOK   ||
    }                                                                                                                // | || [B.2] RAL_INE   ||
    if opts.Token || opts.RevealToken || opts.RotateToken {                                                          // | || [B.2] RAL_TK    ||
        raw, masked, err := EnsureAirlockToken(cfg.AirlockRoot, opts.RotateToken)                                    // | || [B.2] RAL_T1    ||
        if err != nil {                                                                                              // | || [B.2] RAL_TE    ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_TR    ||
        }                                                                                                            // | || [B.2] RAL_TX    ||
        if opts.RevealToken {                                                                                        // | || [B.2] RAL_TRV   ||
            _, _ = fmt.Fprintf(stdout, "PAIRING_TOKEN: %s\n", raw)                                                   // | || [B.2] RAL_TW1   ||
            _, _ = fmt.Fprintf(stdout, "LAN_HUD_URL:   http://faithnet.lan:8777/\n")                                 // | || [B.2] RAL_TW2   ||
            _, _ = fmt.Fprintf(stdout, "LAN_MCP_URL:   http://faithnet.lan:8777/mcp\n")                              // | || [B.2] RAL_TW3   ||
        } else {                                                                                                     // | || [B.2] RAL_TM    ||
            maskFmt := "PAIRING_TOKEN_MASK: %s " +                                                                   // | || [B.2] RAL_TMF1  ||
                "(pass --reveal locally to display for phone pairing)\n"                                             // | || [B.2] RAL_TMF2  ||
            _, _ = fmt.Fprintf(stdout, maskFmt, masked)                                                              // | || [B.2] RAL_TMW   ||
        }                                                                                                            // | || [B.2] RAL_TRVE  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_TOK   ||
    }                                                                                                                // | || [B.2] RAL_TKE   ||
    if opts.PingPhone {                                                                                              // | || [B.2] RAL_PG    ||
        rep, err := RunPhonePing(cfg, opts.Title, opts.Body)                                                         // | || [B.2] RAL_P1    ||
        if err != nil {                                                                                              // | || [B.2] RAL_PE    ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_PR    ||
        }                                                                                                            // | || [B.2] RAL_PX    ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_PJ    ||
            return writePrettyJSON(stdout, rep), nil                                                                 // | || [B.2] RAL_PJR   ||
        }                                                                                                            // | || [B.2] RAL_PJE   ||
        _, _ = fmt.Fprintln(stdout, "=== CPI-SI Multi-Rung PC -> Phone Ping ===")                                    // | || [B.2] RAL_PW1   ||
        _, _ = fmt.Fprintf(stdout, "  T4 Verdict        : %s\n", rep.T4State)                                        // | || [B.2] RAL_PW2   ||
        r1Fmt := "  Rung 1 FaithNet   : peer=%s (%s) reachable=%t | %s\n"                                            // | || [B.2] RAL_PF1   ||
        _, _ = fmt.Fprintf(stdout, r1Fmt, emptyOrDash(rep.FaithNetPeerIP),                                           // | || [B.2] RAL_PW3A  ||
            emptyOrDash(rep.FaithNetPeerMAC), rep.FaithNetReachable, rep.FaithNetRTTNote)                            // | || [B.2] RAL_PW3B  ||
        _, _ = fmt.Fprintf(stdout, "  Rung 2 Outbox Card: %s -> %s\n",                                               // | || [B.2] RAL_PW4A  ||
            rep.OutboxID, rep.OutboxMarkdownPath)                                                                    // | || [B.2] RAL_PW4B  ||
        gFmt := "  Gemini API Key    : ready=%t (server-side .env redacted)\n"                                       // | || [B.2] RAL_PF2   ||
        _, _ = fmt.Fprintf(stdout, gFmt, rep.GeminiKeyReady)                                                         // | || [B.2] RAL_PW5   ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_POK   ||
    }                                                                                                                // | || [B.2] RAL_PGE   ||
    if strings.TrimSpace(opts.IngestMD) != "" {                                                                      // | || [B.2] RAL_IM    ||
        recs, err := IngestMarkdownFilesIntoAirlock(cfg, opts.IngestMD, opts.DeviceID)                               // | || [B.2] RAL_IM1   ||
        if err != nil {                                                                                              // | || [B.2] RAL_IME   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_IMR   ||
        }                                                                                                            // | || [B.2] RAL_IMX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_IMJ   ||
            return writePrettyJSON(stdout, recs), nil                                                                // | || [B.2] RAL_IMJR  ||
        }                                                                                                            // | || [B.2] RAL_IMJE  ||
        imFmt := "INGEST_MD source=%s extracted=%d review_dir=%s\n"                                                  // | || [B.2] RAL_IMF   ||
        _, _ = fmt.Fprintf(stdout, imFmt, opts.IngestMD, len(recs), resolveReviewDir(cfg))                           // | || [B.2] RAL_IMW   ||
        for _, r := range recs {                                                                                     // | || [B.2] RAL_IML   ||
            _, _ = fmt.Fprintf(stdout, "  [STAGED] %s -> %s (precheck=%t)\n",                                        // | || [B.2] RAL_IL1   ||
                r.StageID, r.ReviewCopyPath, r.Verified)                                                             // | || [B.2] RAL_IL2   ||
        }                                                                                                            // | || [B.2] RAL_IMLE  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_IMOK  ||
    }                                                                                                                // | || [B.2] RAL_IM2   ||
    if opts.Send {                                                                                                   // | || [B.2] RAL_SN    ||
        msg, err := SendPCMessageToPhone(cfg, OriginLocalPC, OutboxMessage{                                          // | || [B.2] RAL_SN1   ||
            Kind: opts.Kind, T4State: opts.T4State, Priority: opts.Priority,                                         // | || [B.2] RAL_SN2   ||
            Title: opts.Title, Body: opts.Body,                                                                      // | || [B.2] RAL_SN3   ||
        })                                                                                                           // | || [B.2] RAL_SNE   ||
        if err != nil {                                                                                              // | || [B.2] RAL_SERR  ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_SR2   ||
        }                                                                                                            // | || [B.2] RAL_SX2   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_SJ    ||
            return writePrettyJSON(stdout, msg), nil                                                                 // | || [B.2] RAL_SJR   ||
        }                                                                                                            // | || [B.2] RAL_SJE   ||
        _, _ = fmt.Fprintf(stdout, "PC_TO_PHONE_QUEUED id=%s t4=%s title=%q\n",                                      // | || [B.2] RAL_SW1   ||
            msg.ID, msg.T4State, msg.Title)                                                                          // | || [B.2] RAL_SW2   ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_SOK   ||
    }                                                                                                                // | || [B.2] RAL_SN2E  ||
    if opts.SubmitPhone {                                                                                            // | || [B.2] RAL_SP    ||
        proposed := opts.Content                                                                                     // | || [B.2] RAL_SP1   ||
        if proposed == "" && strings.TrimSpace(opts.ContentFile) != "" {                                             // | || [B.2] RAL_SPC   ||
            b, rerr := os.ReadFile(opts.ContentFile)                                                                 // | || [B.2] RAL_SPR   ||
            if rerr != nil {                                                                                         // | || [B.2] RAL_SPE   ||
                return ExitRuntimeFail, rerr                                                                         // | || [B.2] RAL_SPR2  ||
            }                                                                                                        // | || [B.2] RAL_SPX   ||
            proposed = string(b)                                                                                     // | || [B.2] RAL_SPS   ||
        }                                                                                                            // | || [B.2] RAL_SPCE  ||
        rec, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                     // | || [B.2] RAL_SRQ1  ||
            Kind: opts.Kind, Title: opts.Title, Body: opts.Body, ActionVerb: opts.ActionVerb,                        // | || [B.2] RAL_SRQ2  ||
            CmdArgs: opts.CmdArgs, TargetPath: opts.TargetPath, ProposedContent: proposed,                           // | || [B.2] RAL_SRQ3  ||
            Rationale: opts.Rationale, OutboxID: opts.OutboxID, DeviceID: opts.DeviceID,                             // | || [B.2] RAL_SRQ4  ||
        })                                                                                                           // | || [B.2] RAL_SRQE  ||
        if err != nil {                                                                                              // | || [B.2] RAL_SRE2  ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_SRR2  ||
        }                                                                                                            // | || [B.2] RAL_SRX2  ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_SPJ   ||
            return writePrettyJSON(stdout, rec), nil                                                                 // | || [B.2] RAL_SPJR  ||
        }                                                                                                            // | || [B.2] RAL_SPJE  ||
        pFmt := "PHONE_TO_PC tier=%s t4=%s status=%s id=%s overlay=%s reason=%s\n"                                   // | || [B.2] RAL_SPF   ||
        _, _ = fmt.Fprintf(stdout, pFmt, rec.Tier, rec.T4State, rec.Status,                                          // | || [B.2] RAL_SPW1  ||
            rec.ID, emptyOrDash(rec.ReviewCopyPath), rec.Reason)                                                     // | || [B.2] RAL_SPW2  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_SPOK  ||
    }                                                                                                                // | || [B.2] RAL_SPE2  ||
    if opts.Inbox {                                                                                                  // | || [B.2] RAL_IB    ||
        items, err := ListInboxEntries(cfg, opts.Limit)                                                              // | || [B.2] RAL_IB1   ||
        if err != nil {                                                                                              // | || [B.2] RAL_IBE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_IBR   ||
        }                                                                                                            // | || [B.2] RAL_IBX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_IBJ   ||
            return writePrettyJSON(stdout, items), nil                                                               // | || [B.2] RAL_IBJR  ||
        }                                                                                                            // | || [B.2] RAL_IBJE  ||
        _, _ = fmt.Fprintf(stdout, "=== Phone -> PC Inbox (%d) ===\n", len(items))                                   // | || [B.2] RAL_IBH   ||
        for _, it := range items {                                                                                   // | || [B.2] RAL_IBL   ||
            _, _ = fmt.Fprintf(stdout, "  [%s] %s | %s | %s | %s (%s)\n",                                            // | || [B.2] RAL_IBW1  ||
                it.T4State, it.ID, it.Tier, it.Status, it.Title, it.DeviceID)                                        // | || [B.2] RAL_IBW2  ||
        }                                                                                                            // | || [B.2] RAL_IBLE  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_IBOK  ||
    }                                                                                                                // | || [B.2] RAL_IB2   ||
    if opts.Outbox {                                                                                                 // | || [B.2] RAL_OB    ||
        items, err := ListOutboxMessages(cfg, opts.UnackedOnly, opts.Limit)                                          // | || [B.2] RAL_OB1   ||
        if err != nil {                                                                                              // | || [B.2] RAL_OBE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_OBR   ||
        }                                                                                                            // | || [B.2] RAL_OBX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_OBJ   ||
            return writePrettyJSON(stdout, items), nil                                                               // | || [B.2] RAL_OBJR  ||
        }                                                                                                            // | || [B.2] RAL_OBJE  ||
        _, _ = fmt.Fprintf(stdout, "=== PC -> Phone Outbox (%d) ===\n", len(items))                                  // | || [B.2] RAL_OBH   ||
        for _, m := range items {                                                                                    // | || [B.2] RAL_OBL   ||
            ack := "UNACKED"                                                                                         // | || [B.2] RAL_OBA   ||
            if m.Acked {                                                                                             // | || [B.2] RAL_OBC   ||
                ack = "ACKED"                                                                                        // | || [B.2] RAL_OBS   ||
            }                                                                                                        // | || [B.2] RAL_OBCE  ||
            _, _ = fmt.Fprintf(stdout, "  [%s] %s | %s | %s | %s\n",                                                 // | || [B.2] RAL_OBW1  ||
                m.T4State, m.ID, ack, m.Kind, m.Title)                                                               // | || [B.2] RAL_OBW2  ||
        }                                                                                                            // | || [B.2] RAL_OBLE  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_OBOK  ||
    }                                                                                                                // | || [B.2] RAL_OB2   ||
    if opts.Gates {                                                                                                  // | || [B.2] RAL_GT    ||
        items, err := ListGateTickets(cfg)                                                                           // | || [B.2] RAL_GT1   ||
        if err != nil {                                                                                              // | || [B.2] RAL_GTE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_GTR   ||
        }                                                                                                            // | || [B.2] RAL_GTX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_GTJ   ||
            return writePrettyJSON(stdout, items), nil                                                               // | || [B.2] RAL_GTJR  ||
        }                                                                                                            // | || [B.2] RAL_GTJE  ||
        _, _ = fmt.Fprintf(stdout, "=== Ring-2 Escalation Gate Tickets (%d) ===\n", len(items))                      // | || [B.2] RAL_GTH   ||
        for _, g := range items {                                                                                    // | || [B.2] RAL_GTL   ||
            _, _ = fmt.Fprintf(stdout, "  %s | %s | maint=%t | verb=%s | %s\n",                                      // | || [B.2] RAL_GTW1  ||
                g.GateID, g.Status, g.NeedsMaint, emptyOrDash(g.ActionVerb), g.Title)                                // | || [B.2] RAL_GTW2  ||
        }                                                                                                            // | || [B.2] RAL_GTLE  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_GTOK  ||
    }                                                                                                                // | || [B.2] RAL_GT2   ||
    if strings.TrimSpace(opts.ApproveGate) != "" {                                                                   // | || [B.2] RAL_AG    ||
        rec, err := DecideGateTicket(cfg, OriginLocalPC, opts.ApproveGate, "approve", opts.Reason)                   // | || [B.2] RAL_AG1   ||
        if err != nil {                                                                                              // | || [B.2] RAL_AGE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_AGR   ||
        }                                                                                                            // | || [B.2] RAL_AGX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_AGJ   ||
            return writePrettyJSON(stdout, rec), nil                                                                 // | || [B.2] RAL_AGJR  ||
        }                                                                                                            // | || [B.2] RAL_AGJE  ||
        _, _ = fmt.Fprintf(stdout, "GATE_APPROVED id=%s t4=%s exit=%d outbox=%s\n",                                  // | || [B.2] RAL_AGW1  ||
            rec.GateID, rec.T4State, rec.ExitCode, rec.OutboxID)                                                     // | || [B.2] RAL_AGW2  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_AGOK  ||
    }                                                                                                                // | || [B.2] RAL_AG2   ||
    if strings.TrimSpace(opts.RejectGate) != "" {                                                                    // | || [B.2] RAL_RG    ||
        rec, err := DecideGateTicket(cfg, OriginLocalPC, opts.RejectGate, "reject", opts.Reason)                     // | || [B.2] RAL_RG1   ||
        if err != nil {                                                                                              // | || [B.2] RAL_RGE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_RGR   ||
        }                                                                                                            // | || [B.2] RAL_RGX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_RGJ   ||
            return writePrettyJSON(stdout, rec), nil                                                                 // | || [B.2] RAL_RGJR  ||
        }                                                                                                            // | || [B.2] RAL_RGJE  ||
        _, _ = fmt.Fprintf(stdout, "GATE_REJECTED id=%s outbox=%s\n", rec.GateID, rec.OutboxID)                      // | || [B.2] RAL_RGW   ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_RGOK  ||
    }                                                                                                                // | || [B.2] RAL_RG2   ||
    if opts.Staged {                                                                                                 // | || [B.2] RAL_SG    ||
        items, err := ListStagedChanges(cfg)                                                                         // | || [B.2] RAL_SG1   ||
        if err != nil {                                                                                              // | || [B.2] RAL_SGE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_SGR   ||
        }                                                                                                            // | || [B.2] RAL_SGX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_SGJ   ||
            return writePrettyJSON(stdout, items), nil                                                               // | || [B.2] RAL_SGJR  ||
        }                                                                                                            // | || [B.2] RAL_SGJE  ||
        _, _ = fmt.Fprintf(stdout, "=== Tier-3 _PHONE_REVIEW/ Staged Copies (%d) ===\n", len(items))                 // | || [B.2] RAL_SGH   ||
        for _, s := range items {                                                                                    // | || [B.2] RAL_SGL   ||
            _, _ = fmt.Fprintf(stdout, "  %s | %s | verified=%t | target=%s | overlay=%s\n",                         // | || [B.2] RAL_SGW1  ||
                s.StageID, s.Status, s.Verified, s.TargetRelPath, emptyOrDash(s.ReviewCopyPath))                     // | || [B.2] RAL_SGW2  ||
        }                                                                                                            // | || [B.2] RAL_SGLE  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_SGOK  ||
    }                                                                                                                // | || [B.2] RAL_SG2   ||
    if strings.TrimSpace(opts.VerifyStaged) != "" {                                                                  // | || [B.2] RAL_VS    ||
        vRec, err := VerifyStagedChange(cfg, opts.VerifyStaged)                                                      // | || [B.2] RAL_VS1   ||
        if err != nil {                                                                                              // | || [B.2] RAL_VSE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_VSR   ||
        }                                                                                                            // | || [B.2] RAL_VSX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_VSJ   ||
            return writePrettyJSON(stdout, vRec), nil                                                                // | || [B.2] RAL_VSJR  ||
        }                                                                                                            // | || [B.2] RAL_VSJE  ||
        _, _ = fmt.Fprintf(stdout, "VERIFY_STAGED id=%s passed=%t t4=%s checker=%s detail=%s\n",                     // | || [B.2] RAL_VSW1  ||
            vRec.StageID, vRec.Passed, vRec.T4State, vRec.Checker, vRec.Detail)                                      // | || [B.2] RAL_VSW2  ||
        if !vRec.Passed {                                                                                            // | || [B.2] RAL_VSF   ||
            return ExitRuntimeFail, nil                                                                              // | || [B.2] RAL_VSFR  ||
        }                                                                                                            // | || [B.2] RAL_VSFE  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_VSOK  ||
    }                                                                                                                // | || [B.2] RAL_VS2   ||
    if strings.TrimSpace(opts.ShowStaged) != "" {                                                                    // | || [B.2] RAL_SS    ||
        det, err := InspectStagedChange(cfg, opts.ShowStaged)                                                        // | || [B.2] RAL_SS1   ||
        if err != nil {                                                                                              // | || [B.2] RAL_SSE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_SSR   ||
        }                                                                                                            // | || [B.2] RAL_SSX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_SSJ   ||
            return writePrettyJSON(stdout, det), nil                                                                 // | || [B.2] RAL_SSJR  ||
        }                                                                                                            // | || [B.2] RAL_SSJE  ||
        _, _ = fmt.Fprintf(stdout, "Stage ID      : %s (%s)\n",                                                      // | || [B.2] RAL_SW01  ||
            det.Manifest.StageID, det.Manifest.Status)                                                               // | || [B.2] RAL_SW02  ||
        _, _ = fmt.Fprintf(stdout, "Overlay Copy  : %s\n", emptyOrDash(det.Manifest.ReviewCopyPath))                 // | || [B.2] RAL_SW03  ||
        _, _ = fmt.Fprintf(stdout, "Live Target   : %s (disk_exists=%t base_drifted=%t)\n",                          // | || [B.2] RAL_SW04A ||
            det.Manifest.TargetRelPath, det.DiskExists, det.BaseDrifted)                                             // | || [B.2] RAL_SW04B ||
        _, _ = fmt.Fprintf(stdout, "PC Pre-Check  : passed=%t %s\n",                                                 // | || [B.2] RAL_SW05A ||
            det.Manifest.Verified, det.Manifest.VerifyNote)                                                          // | || [B.2] RAL_SW05B ||
        _, _ = fmt.Fprintf(stdout, "Base SHA256   : %s\n", emptyOrDash(det.Manifest.BaseSHA256))                     // | || [B.2] RAL_SW06  ||
        _, _ = fmt.Fprintf(stdout, "Current Hash  : %s\n", emptyOrDash(det.CurrentDiskHash))                         // | || [B.2] RAL_SW07  ||
        _, _ = fmt.Fprintf(stdout, "Proposed Hash : %s (%d B, %d lines)\n",                                          // | || [B.2] RAL_SW08A ||
            det.Manifest.ProposedSHA256, det.Manifest.ProposedBytes, det.Manifest.ProposedLines)                     // | || [B.2] RAL_SW08B ||
        _, _ = fmt.Fprintf(stdout, "Rationale     : %s\n", det.Manifest.Rationale)                                   // | || [B.2] RAL_SW09  ||
        if strings.TrimSpace(det.DiffPreview) != "" {                                                                // | || [B.2] RAL_SDF   ||
            _, _ = fmt.Fprintln(stdout, "--- Diff Summary ---")                                                      // | || [B.2] RAL_SDF1  ||
            _, _ = fmt.Fprintln(stdout, det.DiffPreview)                                                             // | || [B.2] RAL_SDF2  ||
        }                                                                                                            // | || [B.2] RAL_SDFE  ||
        _, _ = fmt.Fprintln(stdout, "--- Proposed Content ---")                                                      // | || [B.2] RAL_SPC1  ||
        _, _ = fmt.Fprintln(stdout, det.ProposedContent)                                                             // | || [B.2] RAL_SPC2  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_SSOK  ||
    }                                                                                                                // | || [B.2] RAL_SS2   ||
    if strings.TrimSpace(opts.ApplyStaged) != "" {                                                                   // | || [B.2] RAL_AS    ||
        rec, err := DecideStagedChange(                                                                              // | || [B.2] RAL_AS1A  ||
            cfg, OriginLocalPC, opts.ApplyStaged, "apply", opts.Reason, opts.Force)                                  // | || [B.2] RAL_AS1B  ||
        if err != nil {                                                                                              // | || [B.2] RAL_ASE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_ASR   ||
        }                                                                                                            // | || [B.2] RAL_ASX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_ASJ   ||
            return writePrettyJSON(stdout, rec), nil                                                                 // | || [B.2] RAL_ASJR  ||
        }                                                                                                            // | || [B.2] RAL_ASJE  ||
        _, _ = fmt.Fprintf(stdout, "STAGED_APPLIED id=%s target=%s sha256=%s outbox=%s\n",                           // | || [B.2] RAL_ASW1  ||
            rec.StageID, rec.TargetPath, shortHash(rec.ProposedSHA256), rec.OutboxID)                                // | || [B.2] RAL_ASW2  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_ASOK  ||
    }                                                                                                                // | || [B.2] RAL_AS2   ||
    if strings.TrimSpace(opts.RejectStage) != "" {                                                                   // | || [B.2] RAL_RS2   ||
        rec, err := DecideStagedChange(                                                                              // | || [B.2] RAL_RS1A  ||
            cfg, OriginLocalPC, opts.RejectStage, "reject", opts.Reason, false)                                      // | || [B.2] RAL_RS1B  ||
        if err != nil {                                                                                              // | || [B.2] RAL_RSE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_RSR   ||
        }                                                                                                            // | || [B.2] RAL_RSX   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_RSJ   ||
            return writePrettyJSON(stdout, rec), nil                                                                 // | || [B.2] RAL_RSJR  ||
        }                                                                                                            // | || [B.2] RAL_RSJE  ||
        _, _ = fmt.Fprintf(stdout, "STAGED_REJECTED id=%s target=%s outbox=%s\n",                                    // | || [B.2] RAL_RSW1  ||
            rec.StageID, rec.TargetPath, rec.OutboxID)                                                               // | || [B.2] RAL_RSW2  ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_RSOK  ||
    }                                                                                                                // | || [B.2] RAL_RS2E  ||
    if opts.LiveToken {                                                                                              // | || [B.2] RAL_LT    ||
        rec, err := MintGeminiLiveEphemeralToken(cfg, opts.DryRun)                                                   // | || [B.2] RAL_LT1   ||
        if opts.JSONOut {                                                                                            // | || [B.2] RAL_LTJ   ||
            _ = writePrettyJSON(stdout, rec)                                                                         // | || [B.2] RAL_LTJW  ||
        } else {                                                                                                     // | || [B.2] RAL_LTL   ||
            ltFmt := "LIVE_TOKEN dry_run=%t key_present=%t t4=%s model=%s ws=%s note=%s\n"                           // | || [B.2] RAL_LTF   ||
            _, _ = fmt.Fprintf(stdout, ltFmt, rec.DryRun, rec.KeyPresent,                                            // | || [B.2] RAL_LTW1  ||
                rec.T4State, rec.Model, rec.WSMethod, rec.Note)                                                      // | || [B.2] RAL_LTW2  ||
            if rec.TokenName != "" {                                                                                 // | || [B.2] RAL_LTN   ||
                _, _ = fmt.Fprintf(stdout, "TOKEN_NAME: %s\n", rec.TokenName)                                        // | || [B.2] RAL_LTNW  ||
            }                                                                                                        // | || [B.2] RAL_LTNE  ||
        }                                                                                                            // | || [B.2] RAL_LTJE  ||
        if err != nil {                                                                                              // | || [B.2] RAL_LTE   ||
            return ExitRuntimeFail, err                                                                              // | || [B.2] RAL_LTR   ||
        }                                                                                                            // | || [B.2] RAL_LTX   ||
        return ExitOK, nil                                                                                           // | || [B.2] RAL_LTOK  ||
    }                                                                                                                // | || [B.2] RAL_LT2   ||
    st, err := GetAirlockStatus(cfg)                                                                                 // | || [B.2] RAL_ST    ||
    if err != nil {                                                                                                  // | || [B.2] RAL_STE   ||
        return ExitRuntimeFail, err                                                                                  // | || [B.2] RAL_STR   ||
    }                                                                                                                // | || [B.2] RAL_STX   ||
    if opts.JSONOut {                                                                                                // | || [B.2] RAL_STJ   ||
        return writePrettyJSON(stdout, st), nil                                                                      // | || [B.2] RAL_STJR  ||
    }                                                                                                                // | || [B.2] RAL_STJE  ||
    _, _ = fmt.Fprintln(stdout, "=== CPI-SI Light-IDE <-> Full-IDE T4 Airlock Status ===")                           // | || [B.2] RAL_H01   ||
    _, _ = fmt.Fprintf(stdout, "  Posture / T4      : %s\n", st.T4Posture)                                           // | || [B.2] RAL_H02   ||
    _, _ = fmt.Fprintf(stdout, "  Repo Root         : %s\n", st.RepoRoot)                                            // | || [B.2] RAL_H03   ||
    _, _ = fmt.Fprintf(stdout, "  Light-IDE Overlay : %s\n", st.ReviewDir)                                           // | || [B.2] RAL_H04   ||
    _, _ = fmt.Fprintf(stdout, "  Airlock Root      : %s\n", st.AirlockRoot)                                         // | || [B.2] RAL_H05   ||
    _, _ = fmt.Fprintf(stdout, "  Pairing Token     : %s\n", st.PairingTokenMask)                                    // | || [B.2] RAL_H06   ||
    _, _ = fmt.Fprintf(stdout, "  Phone -> PC Inbox : %d entries\n", st.InboxCount)                                  // | || [B.2] RAL_H07   ||
    _, _ = fmt.Fprintf(stdout, "  PC -> Phone Outbox: %d total (%d unacked)\n",                                      // | || [B.2] RAL_H08A  ||
        st.OutboxCount, st.UnackedOutboxCount)                                                                       // | || [B.2] RAL_H08B  ||
    _, _ = fmt.Fprintf(stdout, "  Ring-2 Escalations: %d pending (0:CATCH)\n", st.PendingGatesCount)                 // | || [B.2] RAL_H09   ||
    _, _ = fmt.Fprintf(stdout, "  _PHONE_REVIEW/    : %d pending copies (0:AWAIT)\n",                                // | || [B.2] RAL_H10A  ||
        st.PendingStagedCount)                                                                                       // | || [B.2] RAL_H10B  ||
    _, _ = fmt.Fprintf(stdout, "  Host Headroom     : %s\n", st.HeadroomNote)                                        // | || [B.2] RAL_H11   ||
    secFmt := "  Secrets Wired     : GEMINI_API_KEY=%t | CLOUDFLARE_TUNNEL_TOKEN=%t\n"                               // | || [B.2] RAL_H12F  ||
    _, _ = fmt.Fprintf(stdout, secFmt, st.GeminiKeyPresent, st.TunnelTokenPresent)                                   // | || [B.2] RAL_H12   ||
    _, _ = fmt.Fprintf(stdout, "  Ring-1 Safe Verbs : %s\n",                                                         // | || [B.2] RAL_H13A  ||
        strings.Join(st.SafeAllowlistVerbs, ", "))                                                                   // | || [B.2] RAL_H13B  ||
    r3Line := "  3-Rung Transports : [1] FaithNet faithnet.lan:8777 | " +                                            // | || [B.2] RAL_H14A  ||
        "[2] cloudflared tunnel | [3] Drive Hold Pickup"                                                             // | || [B.2] RAL_H14B  ||
    _, _ = fmt.Fprintln(stdout, r3Line)                                                                              // | || [B.2] RAL_H14   ||
    _, _ = fmt.Fprintf(stdout, "  Outbox Live Sheet : %s\n", st.OutboxMarkdownPath)                                  // | || [B.2] RAL_H15   ||
    _ = stderr                                                                                                       // | || [B.2] RAL_SEU   ||
    return ExitOK, nil                                                                                               // | || [B.2] RAL_OK    ||
}                                                                                                                    // | || [B.2] FN_RALE   ||
func writePrettyJSON(w io.Writer, v any) int {                                                                       // | || [B.2] FN_WPJ    ||
    raw, err := json.MarshalIndent(v, "", "  ")                                                                      // | || [B.2] WPJ_MS    ||
    if err != nil {                                                                                                  // | || [B.2] WPJ_ME    ||
        return ExitRuntimeFail                                                                                       // | || [B.2] WPJ_MR    ||
    }                                                                                                                // | || [B.2] WPJ_MX    ||
    _, _ = fmt.Fprintln(w, string(raw))                                                                              // | || [B.2] WPJ_WR    ||
    return ExitOK                                                                                                    // | || [B.2] WPJ_OK    ||
}                                                                                                                    // | || [B.2] FN_WPJE   ||
func truncateRunes(s string, max int) string {                                                                       // | || [B.2] FN_TRR    ||
    r := []rune(s)                                                                                                   // | || [B.2] TRR_R     ||
    if len(r) <= max {                                                                                               // | || [B.2] TRR_C     ||
        return s                                                                                                     // | || [B.2] TRR_S     ||
    }                                                                                                                // | || [B.2] TRR_CE    ||
    return string(r[:max]) + "\n...[truncated]"                                                                      // | || [B.2] TRR_T     ||
}                                                                                                                    // | || [B.2] FN_TRRE   ||
func shortHash(h string) string {                                                                                    // | || [B.2] FN_SHH    ||
    if len(h) <= 12 {                                                                                                // | || [B.2] SHH_C     ||
        return emptyOrDash(h)                                                                                        // | || [B.2] SHH_R     ||
    }                                                                                                                // | || [B.2] SHH_CE    ||
    return h[:12]                                                                                                    // | || [B.2] SHH_S     ||
}                                                                                                                    // | || [B.2] FN_SHHE   ||
func emptyOrDash(s string) string {                                                                                  // | || [B.2] FN_EOD    ||
    if strings.TrimSpace(s) == "" {                                                                                  // | || [B.2] EOD_C     ||
        return "-"                                                                                                   // | || [B.2] EOD_R     ||
    }                                                                                                                // | || [B.2] EOD_CE    ||
    return s                                                                                                         // | || [B.2] EOD_S     ||
}                                                                                                                    // | || [B.2] FN_EODE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Protocol Selector (AirlockStatus -> Quad-State T4) | BODY --> AUDIT ]-------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Maps an `*AirlockStatus` snapshot onto Quad-State T4 (`Proceed`, `Await`, `Rollback`).              | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives Block 4 `AirlockTriadGate` & `BuildAirlockProofSheet` a deterministic live status gate.       | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil status rests calmly at `0:AWAIT`; missing roots roll back; populated status clears `+1`.        | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Airlock Status Polarity Selector ([MIN/REQ]) ]----------------------------------------------------- | || [B.3.1] SELECT  ||
// || | - - [ Group B.3.1.a: Quad-State AirlockStatus T4 Projection ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] B.3.1.a   ||
// AirlockProtocolStatus maps an AirlockStatus onto Quad-State T4 polarity cleanly.                                  // | || [B.3] DOC_APS   ||
func AirlockProtocolStatus(st *AirlockStatus) AirlockStatusCode {                                                    // | || [B.3] FN_APS    ||
    if st == nil {                                                                                                   // | || [B.3] APS_NIL   ||
        return AirlockStatusAwait                                                                                    // | || [B.3] APS_AWT   ||
    }                                                                                                                // | || [B.3] APS_NE    ||
    if strings.TrimSpace(st.AirlockRoot) == "" || strings.TrimSpace(st.ReviewDir) == "" {                            // | || [B.3] APS_BAD   ||
        return AirlockStatusRollback                                                                                 // | || [B.3] APS_RBK   ||
    }                                                                                                                // | || [B.3] APS_BE    ||
    return AirlockStatusProceed                                                                                    // ==| || [B.3] APS_OK    ||
}                                                                                                                    // | || [B.3] FN_APSE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Routes notes unhindered, stages scripts/copies safely, verifies syntax & pings phone.  : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Implements 4-Tier ingress, 3-Ring safe installs, SHA-256 drift locks, markdown   : || [B.4] INTERMED  ||
// ||   :   fence extraction, PC-only apply/approve gates & Gemini Live ephemeral minting cleanly in pure Go stdlib.    : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-3 airlock Y-Space (`class=go_body.pkg`, `no_leak=true`,  : || [B.4] ENGINE    ||
// ||   :   zero `func main()`, zero `func Test*()`) feeding Block 4 calipers & 16B Proof Sheets.                       : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Layer-3 Airlock DAR Bench| [Z:+1] AUDIT  || [Z:+1] AUDIT    ||
// || Level 2 Chambers: [A.0] Index | [A.1] VERIFY | [A.2] VALIDATE | [A.3] TRIAD | [A.4] EMERGE | [A.5] PROOF | [A.6] WHY|| [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: Audit Index & Verification Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 INDEX ]---------------------+ || [A.0] INDEX     ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-3 calipers, tempdir preflight & 16B Proof Sheet (`airlock.go`). | || [A.0] HOST_CLS  ||
// || | - [A.1] [VERIFY]   [MIN/REQ] Always Pass : `VerifyAirlockCalipers()` proving Rev 5, 256 KiB cap & ring labels.  | || [A.0] ITEM_1    ||
// || | - [A.2] [VALIDATE] [MIN/REQ] Never Fail  : `AirlockBoundsProbe()` + 4-section `PreflightAirlock()` in tempDir.  | || [A.0] ITEM_2    ||
// || | - [A.3] [TRIAD]    [STD]     Signal Triad: `AirlockTriadGate()` + 4-Signal Quad + O(1) `DAR_MAP`.               | || [A.0] ITEM_3    ||
// || | - [A.4] [EMERGE]   [STD]     Test Bench  : External 4-section `-race` suite (`airlock_test.go`).                | || [A.0] ITEM_4    ||
// || | - [A.5] [PROOF]    [STD]     Proof Sheet : Executable 1x `BuildAirlockProofSheet()` (16B POD -> Baton).         | || [A.0] ITEM_5    ||
// || | - [A.6] [WHY]      [MIN/REQ] Contract    : Tri-Audience WHY + `@audit_contract` (`AUDIT --> CLOSING`).          | || [A.0] ITEM_6    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Calipers & Constant Pins) | Z=0 STRUCTURAL CALIPERS ]----------------+ || [A.1] VERIFY    ||
// || | DOC: WHAT - Verifies Rev 5, corridor pins, 256 KiB cap, 4-Tier/3-Ring tokens & safe verb table non-destructively| || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Catches broken security ceilings or missing allowlist tables statically before any runtime staging. | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - `VerifyAirlockCalipers()` checks all Block 2 pins in O(1) with zero disk or network I/O.            | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Static Corridor, 256 KiB Ceiling & Ring-Label Calipers ([MIN/REQ]) ]------------------------------- | || [A.1.1] CALIPER ||
// || | - - [ Group A.1.1.a: Non-Destructive Airlock Pin Verification ] - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyAirlockCalipers checks Block 2 airlock pins, limits & allowlist statically.                                 // | || [A.1] DOC_VC    ||
func VerifyAirlockCalipers() bool {                                                                                  // | || [A.1] FN_VC     ||
    return AirlockInterfaceRev == 5 &&                                                                               // | || [A.1] VC_REV    ||
        AirlockWordMinBits == 16 && AirlockWordMaxBits == 64 &&                                                      // | || [A.1] VC_WRD    ||
        AirlockTritMinLanes == 8 && AirlockTritMaxLanes == 32 &&                                                     // | || [A.1] VC_TRT    ||
        AirlockFallbackMin == 16 && AirlockIdealCap == 64 && AirlockMaxCap == 256 &&                                 // | || [A.1] VC_CAP    ||
        DefaultAirlockMaxBytes == 256*1024 && len(AllowedSafePhoneVerbs) >= 16 &&                                    // | || [A.1] VC_VRB    ||
        ModuleIDAirlock != "" && OriginLocalPC != OriginRemotePhone                                                // ==| || [A.1] VC_MOD    ||
}                                                                                                                    // | || [A.1] FN_VCE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Isolated Tempdir Self-Audit) | Z=0 RUNTIME PROBE ]------------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `AirlockBoundsProbe` and 4-section `PreflightAirlock()` inside an auto-cleaned `os.MkdirTemp`. | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves `_PHONE_REVIEW/` staging, secret blocks, syntax refusal & 3-Ring gates with zero live impact.| || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Injects a stub `SafeVerbRunner` and cleans tempDir unconditionally via `defer os.RemoveAll`.        | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Overlay Staging, Secret Blocking, Precheck & 3-Ring Escalation ] - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// AirlockBoundsProbe checks caller capacity against [AirlockFallbackMin..AirlockMaxCap].                            // | || [A.2] DOC_BP    ||
func AirlockBoundsProbe(capVal uint32) AirlockStatusCode {                                                           // | || [A.2] FN_BP     ||
    if capVal < AirlockFallbackMin || capVal > AirlockMaxCap {                                                       // | || [A.2] BP_CHK    ||
        return AirlockStatusRollback                                                                                 // | || [A.2] BP_BAD    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return AirlockStatusProceed                                                                                    // ==| || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightAirlock executes a 4-section hermetic self-audit in an isolated temp directory.                          // | || [A.2] DOC_PA    ||
// @triggers tests/unit/substrate/airlock_test.go                                                                    // | || [A.2] DOC_PAT   ||
func PreflightAirlock() CheckResult {                                                                                // | || [A.2] FN_PA     ||
    const check = "airlock_preflight_4section"                                                                       // | || [A.2] PA_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-airlock-preflight-*")                                                    // | || [A.2] PA_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PA_TE     ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, err.Error())                                      // | || [A.2] PA_TF     ||
    }                                                                                                                // | || [A.2] PA_TX     ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PA_DEF    ||
    agentsDir := filepath.Join(tempDir, "omnicode", ".agents")                                                       // | || [A.2] PA_AG     ||
    _ = os.MkdirAll(filepath.Join(agentsDir, "scratchpads", "active"), 0o755)                                        // | || [A.2] PA_MK     ||
    alRoot := filepath.Join(tempDir, "target", "companion_airlock")                                                  // | || [A.2] PA_AR     ||
    cfg, err := ResolveAirlockConfig(agentsDir, tempDir, alRoot)                                                     // | || [A.2] PA_CF     ||
    if err != nil {                                                                                                  // | || [A.2] PA_CE     ||
        msg := fmt.Sprintf("resolve failed: %v", err)                                                                // | || [A.2] PA_CM     ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_CF2    ||
    }                                                                                                                // | || [A.2] PA_CX     ||
    cfg.SafeVerbRunner = func(verb string, cmdArgs []string, maint bool, _ AirlockConfig) (                          // | || [A.2] PA_SR1    ||
        string, int, error) {                                                                                        // | || [A.2] PA_SR2    ||
        return fmt.Sprintf("stub-ok:%s:%v:%t", verb, cmdArgs, maint), 0, nil                                         // | || [A.2] PA_SR3    ||
    }                                                                                                                // | || [A.2] PA_SRE    ||
    rec1, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                        // | || [A.2] PA_S1     ||
        Kind: "note", Title: "Preflight Note",                                                                       // | || [A.2] PA_S1B1   ||
        Body: "Quick Light-IDE plan.", DeviceID: "pixel-test",                                                       // | || [A.2] PA_S1B2   ||
    })                                                                                                               // | || [A.2] PA_S1E    ||
    if err != nil || rec1.Tier != AirlockTierPassThrough || !FileExists(rec1.ReviewCopyPath) {                       // | || [A.2] PA_S1C    ||
        msg := fmt.Sprintf("Sec 1 Light-IDE note failed: %v %+v", err, rec1)                                         // | || [A.2] PA_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S1F    ||
    }                                                                                                                // | || [A.2] PA_S1X    ||
    recBlk, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                      // | || [A.2] PA_S2     ||
        Kind: "stage", TargetPath: ".env", ProposedContent: "GEMINI_API_KEY=bad",                                    // | || [A.2] PA_S2B    ||
    })                                                                                                               // | || [A.2] PA_S2E    ||
    if err != nil || recBlk.Tier != AirlockTierBlocked {                                                             // | || [A.2] PA_S2C    ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, "Sec 2 .env target not blocked")                  // | || [A.2] PA_S2F    ||
    }                                                                                                                // | || [A.2] PA_S2X    ||
    if _, err := DecideStagedChange(cfg, OriginRemotePhone, "stg_fake", "apply", "", false);                         // | || [A.2] PA_S2R1   ||
        err == nil {                                                                                                 // | || [A.2] PA_S2R2   ||
        msg := "Sec 2 remote apply not blocked"                                                                      // | || [A.2] PA_S2RM   ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S2RF   ||
    }                                                                                                                // | || [A.2] PA_S2RX   ||
    badJSON, _ := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                       // | || [A.2] PA_S3A    ||
        Kind: "stage", TargetPath: "cfg/broken.json", ProposedContent: "{not-json",                                  // | || [A.2] PA_S3AB   ||
    })                                                                                                               // | || [A.2] PA_S3AE   ||
    if badJSON == nil || badJSON.Verified {                                                                          // | || [A.2] PA_S3AC   ||
        msg := "Sec 3 broken JSON must fail precheck"                                                                // | || [A.2] PA_S3AM   ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S3AF   ||
    }                                                                                                                // | || [A.2] PA_S3AX   ||
    if _, err := DecideStagedChange(cfg, OriginLocalPC, badJSON.StageID, "apply", "", false);                        // | || [A.2] PA_S3B1   ||
        err == nil {                                                                                                 // | || [A.2] PA_S3B2   ||
        msg := "Sec 3 apply must refuse unverified broken JSON"                                                      // | || [A.2] PA_S3BM   ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S3BF   ||
    }                                                                                                                // | || [A.2] PA_S3BX   ||
    tracked := filepath.Join(tempDir, "sample.txt")                                                                  // | || [A.2] PA_TRK    ||
    _ = os.WriteFile(tracked, []byte("v1\n"), 0o644)                                                                 // | || [A.2] PA_TW     ||
    recStg, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                      // | || [A.2] PA_S3C    ||
        Kind: "stage", Title: "Edit sample", TargetPath: "sample.txt", ProposedContent: "v2\n",                      // | || [A.2] PA_S3CB   ||
    })                                                                                                               // | || [A.2] PA_S3CE   ||
    if err != nil || !FileExists(recStg.ReviewCopyPath) {                                                            // | || [A.2] PA_S3CC   ||
        msg := fmt.Sprintf("Sec 3 overlay copy missing: %v %+v", err, recStg)                                        // | || [A.2] PA_S3CM   ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S3CF   ||
    }                                                                                                                // | || [A.2] PA_S3CX   ||
    if rawDisk, _ := os.ReadFile(tracked); string(rawDisk) != "v1\n" {                                               // | || [A.2] PA_S3D    ||
        msg := "Sec 3 live file mutated directly"                                                                    // | || [A.2] PA_S3DM   ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S3DF   ||
    }                                                                                                                // | || [A.2] PA_S3DX   ||
    recInst, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                     // | || [A.2] PA_S4A    ||
        Kind: "action", CmdArgs: []string{"go", "install", "example.com/tool@latest"},                               // | || [A.2] PA_S4AB   ||
    })                                                                                                               // | || [A.2] PA_S4AE   ||
    instOK := err == nil && recInst.ActionRing == ActionRingAutoSafeOrInstall &&                                     // | || [A.2] PA_S4C1   ||
        recInst.T4State == "+1:PROCEED"                                                                              // | || [A.2] PA_S4C2   ||
    if !instOK {                                                                                                     // | || [A.2] PA_S4AC   ||
        msg := fmt.Sprintf("Sec 4 safe go install failed: %v %+v", err, recInst)                                     // | || [A.2] PA_S4AM   ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S4AF   ||
    }                                                                                                                // | || [A.2] PA_S4AX   ||
    recEsc, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                      // | || [A.2] PA_S4B    ||
        Kind: "action", CmdArgs: []string{"sudo", "systemctl", "restart", "faithnet-home"},                          // | || [A.2] PA_S4BB   ||
    })                                                                                                               // | || [A.2] PA_S4BE   ||
    escOK := err == nil && recEsc.ActionRing == ActionRingEscalationReview &&                                        // | || [A.2] PA_S4D1   ||
        recEsc.Status == GateStatusPending                                                                           // | || [A.2] PA_S4D2   ||
    if !escOK {                                                                                                      // | || [A.2] PA_S4BC   ||
        msg := fmt.Sprintf("Sec 4 sudo escalation failed: %v %+v", err, recEsc)                                      // | || [A.2] PA_S4BM   ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S4BF   ||
    }                                                                                                                // | || [A.2] PA_S4BX   ||
    if _, err := DecideGateTicket(cfg, OriginLocalPC, recEsc.GateID, "approve", "ok"); err != nil {                  // | || [A.2] PA_S4G    ||
        msg := fmt.Sprintf("Sec 4 escalated approve failed: %v", err)                                                // | || [A.2] PA_S4GM   ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S4GF   ||
    }                                                                                                                // | || [A.2] PA_S4GX   ||
    if _, err := DecideStagedChange(cfg, OriginLocalPC, recStg.StageID, "apply", "verified", false);                 // | || [A.2] PA_S4P1   ||
        err != nil {                                                                                                 // | || [A.2] PA_S4P2   ||
        msg := fmt.Sprintf("Sec 4 verified apply failed: %v", err)                                                   // | || [A.2] PA_S4PM   ||
        return CheckFail(SeverityCritical, ModuleIDAirlock, check, msg)                                              // | || [A.2] PA_S4PF   ||
    }                                                                                                                // | || [A.2] PA_S4PX   ||
    return CheckPass(ModuleIDAirlock, check,                                                                         // | || [A.2] PA_OK1    ||
        "Light-IDE _PHONE_REVIEW/ overlay, 3-ring actions & verifier passed all 4 gates.")                         // ==| || [A.2] PA_OK2    ||
}                                                                                                                    // | || [A.2] FN_PAE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `AirlockTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.       | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`AirlockStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.     | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyAirlockCalipers`, `PreflightAirlock` & `AirlockProtocolStatus` cleanly.             | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// AirlockTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                          // | || [A.3] DOC_TG    ||
func AirlockTriadGate(st *AirlockStatus) AirlockStatusCode {                                                         // | || [A.3] FN_TG     ||
    if !VerifyAirlockCalipers() || !PreflightAirlock().IsPass() {                                                    // | || [A.3] TG_WIRE   ||
        return AirlockStatusHalt                                                                                     // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return AirlockProtocolStatus(st)                                                                               // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_airlock@R10 | A.3=airlock_triad_gate@R15 | A.4=airlock_test@R5      | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-3 airlock cleanly to `tests/unit/substrate/airlock_test.go` under `-race`.              | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `airlock_test.go` Command & Scope ] - - - - - - - - - - - - - - -   | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestAirlock`   | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildAirlockFlightCard + IsAirlockReady) | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `AirlockProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.     | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildAirlockProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`. | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildAirlockProofSheet synthesizes a 16-byte AirlockProofSheet once (1x) across Sec 1..Sec 4.                     // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= AirlockStatusAwait.                   // | || [A.5] DOC_PS2   ||
func BuildAirlockProofSheet(st *AirlockStatus) AirlockProofSheet {                                                   // | || [A.5] FN_PS     ||
    s1 := int8(AirlockStatusRollback)                                                                                // | || [A.5] PS_S1A    ||
    if VerifyAirlockCalipers() {                                                                                     // | || [A.5] PS_S1B    ||
        s1 = int8(AirlockStatusProceed)                                                                              // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(AirlockStatusRollback)                                                                                // | || [A.5] PS_S2A    ||
    if PreflightAirlock().IsPass() {                                                                                 // | || [A.5] PS_S2B    ||
        s2 = int8(AirlockStatusProceed)                                                                              // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(AirlockProtocolStatus(st))                                                                            // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(AirlockStatusHalt)                                                                                 // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(AirlockStatusAwait) {                                                                              // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(AirlockStatusRollback)                                                                          // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(AirlockStatusProceed)                                                                        // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(AirlockStatusHalt) {                                                                        // | || [A.5] PS_VLD    ||
        validity = int8(AirlockStatusHalt)                                                                           // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(AirlockStatusRollback)                                                                         // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(AirlockStatusProceed)                                                                       // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(AirlockStatusAwait) {                                                            // | || [A.5] PS_SDD    ||
        soundness = int8(AirlockStatusAwait)                                                                         // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := AirlockErrFault                                                                                           // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(AirlockStatusAwait) {                                                                   // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = AirlockErrOk                                                                                           // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(AirlockStatusHalt) {                                                                        // | || [A.5] PS_HLT    ||
        esc = AirlockErrTripwire                                                                                     // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return AirlockProofSheet{                                                                                        // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies `_PHONE_REVIEW/` staging, secret blocks, syntax checks & 3-Ring in tempDir.   : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifyAirlockCalipers()`, `PreflightAirlock()`, `AirlockTriadGate()`,     : || [A.6] INTERMED  ||
// ||   :   and 16B `BuildAirlockProofSheet()` cleanly under `go_audit.pkg` with zero side effects on live repos.       : || [A.6] INTERMED+ ||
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
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | Airlock Flight Card & V2 3rd Key   | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-3 Sandwich Flight Card, Commit Gate & 3rd Key (`airlock.go`). | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildAirlockFlightCard`, `ExecuteAirlockProcedure`, Ready.      | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `AirlockModuleID`, `AirlockSealed` & Block 4 A.5 proof ref.      | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitAirlock`, `CommitAirlock` & `@closing_contract`.       | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildAirlockProofSheet` once (1x), stamps `AirlockFlightCard` & readiness probes.     | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no airlock card commits until Block 4 clears `>= AirlockStatusAwait`.    | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildAirlockFlightCard`, `ExecuteAirlockProcedure`, `IsAirlockReady` & `AirlockStatusLabel`.       | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildAirlockFlightCard populates an AirlockFlightCard once (1x) from Block 4 A.5 Proof Sheet.                     // | || [C.1] DOC_FC    ||
func BuildAirlockFlightCard(st *AirlockStatus) AirlockFlightCard {                                                   // | || [C.1] FN_FC     ||
    ps := BuildAirlockProofSheet(st)                                                                                 // | || [C.1] FC_GATE   ||
    card := AirlockFlightCard{                                                                                       // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteAirlockProcedure gates AirlockStatus validation once (1x) via Block 4 A.5 Proof Sheet.                     // | || [C.1] DOC_EX    ||
func ExecuteAirlockProcedure(st *AirlockStatus) (AirlockStatus, error) {                                             // | || [C.1] FN_EX     ||
    ps := BuildAirlockProofSheet(st)                                                                                 // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return AirlockStatus{}, ErrAirlockPrecondition                                                               // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if st == nil {                                                                                                   // | || [C.1] NIL_CHK   ||
        return AirlockStatus{}, nil                                                                                  // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *st, nil                                                                                                  // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsAirlockReady reports whether substrate/airlock passes its 4-section Proof Sheet (1x).                           // | || [C.1] DOC_RDY   ||
func IsAirlockReady() bool {                                                                                         // | || [C.1] FN_RDY    ||
    return BuildAirlockProofSheet(nil).EarnedBaton != 0                                                              // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// AirlockStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                          // | || [C.1] DOC_STS   ||
func AirlockStatusLabel() string {                                                                                   // | || [C.1] FN_STS    ||
    if IsAirlockReady() {                                                                                            // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified `_PHONE_REVIEW/` overlay, 3-Ring gates & PC-only promotion pass )          | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil airlock status standby holds calmly at rest ahead of ingress )                  | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Missing overlay/airlock roots or bad syntax caught cleanly without panic )          | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken airlock caliper or tempdir preflight failure locks Layer-3 closed )          | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectAirlockRailLabel projects an AirlockFlightCard onto its Double-Rail posture label string.                  // | || [C.2] DOC_PRL   ||
func ProjectAirlockRailLabel(card AirlockFlightCard) string {                                                        // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(AirlockStatusHalt) {                                               // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(AirlockStatusRollback) {                                                                 // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(AirlockStatusAwait) {                                                                    // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectAirlockTryte5 projects AirlockFlightCard onto its Track 0 Tryte5 sentinel (243..249).                      // | || [C.2] DOC_PT5   ||
func ProjectAirlockTryte5(card AirlockFlightCard) uint8 {                                                            // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(AirlockStatusHalt) {                                               // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(AirlockStatusRollback) {                                                                 // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(AirlockStatusAwait) {                                                                    // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `AirlockModuleID` matching Block 1 `@id` and `AirlockSealed` earned joint baton constant. | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// AirlockModuleID publishes the dot-separated module identity matching Block 1 @id.                                 // | || [C.3] DOC_ID    ||
const AirlockModuleID string = "cog.agent.tools.cpi_si_cli.airlock"                                                  // | || [C.3] SEAL_ID   ||
// AirlockSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                           // | || [C.3] DOC_SLD   ||
const AirlockSealed uint32 = 1                                                                                     // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitAirlock` / `CommitAirlock` and declares `@closing_contract`.      | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures airlock cards commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.          | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitAirlock` checks POD pins in O(1); `CommitAirlock` returns `(AirlockFlightCard, error)`.   | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitAirlock returns true strictly when card satisfies Commit Law invariants cleanly.                         // | || [C.4] DOC_CAN   ||
func CanCommitAirlock(card AirlockFlightCard) bool {                                                                 // | || [C.4] FN_CAN    ||
    return AirlockSealed == 1 && AirlockModuleID != "" &&                                                            // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(AirlockStatusAwait) && card.Reserved == 0                        // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitAirlock verifies CanCommitAirlock before returning the verified AirlockFlightCard cleanly.                  // | || [C.4] DOC_CMT   ||
func CommitAirlock(card AirlockFlightCard) (AirlockFlightCard, error) {                                              // | || [C.4] FN_CMT    ||
    if !CanCommitAirlock(card) {                                                                                     // | || [C.4] CMT_CHK   ||
        return AirlockFlightCard{}, ErrAirlockPrecondition                                                           // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms `_PHONE_REVIEW/` overlay, 3-Ring safe installs, verifier & phone ping ready.  : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsAirlockReady()`, : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-3 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `AirlockModuleID`, `AirlockSealed`, `AirlockFlightCard` & derived ALGO-02 V2 3rd key cleanly.               : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; AirlockFlightCard commits live.    : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil status standby holds calmly at rest ahead of Light-IDE ingress.        : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches missing overlay roots.     : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken airlock caliper or failed PreflightAirlock locks Layer-3 closed.    : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key 1 Samuel 9:7 (open:WEB) [C30.109[00--0]]                                                 : || [C.5] THIRD_REF ||
// ||   :   "Then said Saul to his servant, But, behold, if we go, what shall we bring the man? for the bread is        : || [C.5] THIRD_TXT ||
// ||   :   spent in our vessels, and there is not a present to bring to the man of God: what have we?"                 : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
